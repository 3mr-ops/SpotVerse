#!/usr/bin/env python3
"""Package an exact committed Windows x64 Preview. Never builds or publishes.

Use the executable that was actually validated; the required JSON validation
array and Markdown release notes must describe that candidate, not an earlier
build. The caller supplies the exact source SHA and a new output directory.
"""
from __future__ import annotations

import argparse
import hashlib
import json
from pathlib import Path
import re
import struct
import subprocess
import tempfile
import zipfile


def require(condition: bool, message: str) -> None:
    if not condition:
        raise ValueError(message)


def unpack(data: bytes, fmt: str, offset: int) -> tuple:
    return struct.unpack_from("<" + fmt, data, offset)


def resources(data: bytes, base: int, length: int, rva: int) -> dict:
    """Extract the app-owned numeric resource leaves, keyed type/name/lang."""
    result = {}

    def visit(offset: int, path: tuple[int, ...]) -> None:
        require(offset + 16 <= length, "resource directory outside section")
        named, numeric = unpack(data, "HH", base + offset + 12)
        require(named == 0 and offset + 16 + numeric * 8 <= length,
                "unexpected resource directory layout")
        for i in range(numeric):
            name, value = unpack(data, "II", base + offset + 16 + i * 8)
            key = path + (name,)
            require(name < (1 << 31), "unexpected named resource")
            if value & (1 << 31):
                require(len(key) < 3, "unexpected resource directory depth")
                visit(value & 0x7fffffff, key)
            else:
                require(len(key) == 3 and value + 16 <= length,
                        "unexpected resource leaf")
                address, size = unpack(data, "II", base + value)
                start = address - rva
                require(0 <= start <= start + size <= length,
                        "resource payload outside section")
                require(key not in result, "duplicate resource leaf")
                result[key] = data[base + start:base + start + size]

    visit(0, ())
    return result


def coff_resources(data: bytes) -> dict:
    machine, count = unpack(data, "HH", 0)
    require(machine == 0x8664 and count == 1 and data[20:28].rstrip(b"\0") == b".rsrc",
            "expected original x64 Windows COFF resource")
    size, base = unpack(data, "II", 36)
    require(base + size <= len(data), "COFF section outside file")
    return resources(data, base, size, 0)


def pe_resources(data: bytes) -> dict:
    require(data[:2] == b"MZ", "not a Windows executable")
    pe, = unpack(data, "I", 0x3c)
    require(data[pe:pe + 4] == b"PE\0\0", "invalid PE signature")
    machine, count = unpack(data, "HH", pe + 4)
    optsize, = unpack(data, "H", pe + 20)
    opt = pe + 24
    require(machine == 0x8664 and unpack(data, "H", opt)[0] == 0x20b,
            "not a Windows x64 PE32+ executable")
    require(unpack(data, "H", opt + 68)[0] == 2, "expected GUI executable")
    require(unpack(data, "I", opt + 108)[0] >= 3, "PE resource entry missing")
    root, length = unpack(data, "II", opt + 112 + 2 * 8)
    for i in range(count):
        section = opt + optsize + i * 40
        virtual_size, va, raw_size, file_offset = unpack(data, "4I", section + 8)
        if va <= root < va + virtual_size:
            local = root - va
            require(length <= raw_size - local and file_offset + raw_size <= len(data),
                    "PE resource section outside file")
            return resources(data, file_offset + local, length, root)
    raise ValueError("PE resource section missing")


def version_resource_matches(items: dict, version: str) -> bool:
    a, b, c = map(int, version.split("."))
    blob = items[(16, 1, 0x409)]
    sig = blob.index(struct.pack("<I", 0xfeef04bd))
    expected = ((a << 16) | b, c << 16) * 2
    return (unpack(blob, "4I", sig + 8) == expected and
            blob.count((version + ".0").encode("utf-16le")) == 2)


def sha(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def file_record(path: Path) -> dict:
    with path.open("rb") as stream:
        return {"name": path.name, "bytes": path.stat().st_size,
                "sha256": hashlib.file_digest(stream, "sha256").hexdigest()}


def git(repo: Path, *args: str) -> bytes:
    return subprocess.check_output(["git", "-C", str(repo), *args])


def verify_candidate(repo: Path, exe: Path, go: Path, expected_commit: str, channel: str) -> tuple:
    require(re.fullmatch(r"[0-9a-f]{40}", expected_commit) is not None, "full source SHA required")
    require(git(repo, "rev-parse", "HEAD").decode().strip() == expected_commit,
            "checkout is not the validated candidate")
    require(not git(repo, "status", "--porcelain"), "candidate checkout must be clean")
    tree = git(repo, "rev-parse", "HEAD^{tree}").decode().strip()
    version = json.loads(git(repo, "show", "HEAD:mygo.json"))["version"]
    require(re.fullmatch(r"\d+\.\d+\.\d+", version) is not None, "invalid project version")
    for path in ("internal/app/update.go", "scripts/Build-VyneroSetup.ps1", "scripts/VyneroSetup.iss"):
        require(version.encode() in git(repo, "show", "HEAD:" + path),
                f"project version missing in {path}")
    version_json = json.loads(git(repo, "show", "HEAD:resources/brand/windows-resources.json"))
    win = version_json["RT_VERSION"]["#1"]["0409"]
    require(all(v == version + ".0" for v in win["fixed"].values()) and
            all(win["info"]["0409"][name] == version + ".0" for name in ("FileVersion", "ProductVersion")),
            "Windows resource JSON version mismatch")
    metadata = subprocess.check_output([str(go), "version", "-m", str(exe)], text=True)
    require("\tpath\tvinyl\n" in metadata, "not the Vynero app executable")
    # Official signed portable builds pin the reviewed public key. Do not
    # accidentally publish an unkeyed or not-native-qualified stable build.
    if channel == "stable":
        public_key = git(repo, "show", "HEAD:resources/brand/windows-update-public-key.txt").decode().strip()
        require(re.fullmatch(r"[A-Za-z0-9+/]{43}=", public_key) is not None, "invalid public update key")
        release_key_source = git(repo, "show", "HEAD:internal/app/update_portable_release_windows_amd64.go").decode()
        require('portableUpdatePublicKey = "' + public_key + '"' in release_key_source and
                'portableUpdateInstallValidated = "1"' in release_key_source,
                "release-only verification key or native qualification does not match source")
        require("\tbuild\t-tags=vynero_signed_release\n" in metadata,
                "stable signed portable installer requires the native-qualified release build tag")
        require(public_key.encode() in exe.read_bytes(), "pinned public key absent from executable")
    preview_flag = "main.previewBuild=1" in metadata
    require(preview_flag == (channel == "preview"), "executable profile flag does not match the release channel")
    for field in ("GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0", "vcs.modified=false",
                  "vcs.revision=" + expected_commit):
        require("\tbuild\t" + field + "\n" in metadata, f"build metadata missing: {field}")
    payload = exe.read_bytes()
    expected = coff_resources(git(repo, "show", "HEAD:rsrc_windows_amd64.syso"))
    actual = pe_resources(payload)
    require(expected == actual, "linked resources differ from the committed COFF, including icons")
    require(version_resource_matches(actual, version), "embedded version mismatch")
    require(len([key for key in actual if key[0] == 3]) == 8 and
            (14, 1, 0) in actual, "expected established eight-size icon resources")
    return version, tree, payload


def source_tree(repo: Path) -> dict[str, str]:
    entries = {}
    for line in git(repo, "ls-tree", "-r", "-z", "HEAD").split(b"\0"):
        if not line:
            continue
        metadata, raw_path = line.split(b"\t", 1)
        mode, kind, oid = metadata.decode().split()
        require(kind == "blob" and mode in ("100644", "100755"),
                "source tree contains non-regular file or submodule; audit it before packaging")
        path = raw_path.decode("utf-8")
        require(not re.search(r"(^|/)(\.git(/|$)|\.env($|\.)|.+\.(test\.exe|pfx|p12|pem|key|log)$)", path, re.I)
                and not re.search(r"resource[-_]qa|resource[-_]subdivision|vynero[-_]resource[-_]fixture", path, re.I),
                f"unexpected private or diagnostic file in source tree: {path}")
        entries[path] = oid
    return entries


def package(args) -> dict:
    repo, exe, go, out = (Path(getattr(args, name)).resolve() for name in ("repo", "exe", "go", "out"))
    version, tree, payload = verify_candidate(repo, exe, go, args.commit, args.channel)
    require(not out.exists() and out.parent.is_dir() and repo not in out.parents,
            "output must be a new directory outside the clean repository")
    validations = json.loads(Path(args.validation_json).read_text(encoding="utf-8"))
    require(isinstance(validations, list) and validations and
            all(isinstance(s, str) and s.strip() for s in validations),
            "provide a nonempty JSON array of actual validation results")
    notes = Path(args.notes).read_text(encoding="utf-8").strip()
    require(notes and version in notes, "provide reviewed release notes for this version")
    # The source archive is generated from HEAD, not working files. Rehash
    # each member as a Git blob to check exact bytes and complete membership.
    expected = source_tree(repo)
    prefix = f"Vynero-{version}-source/"
    with tempfile.TemporaryDirectory(dir=out.parent, prefix="vynero-release-") as temporary:
        stage = Path(temporary) / "complete"
        stage.mkdir()
        source = stage / f"Vynero-{version}-exact-source.zip"
        subprocess.run(["git", "-C", str(repo), "archive", "--format=zip", "--prefix=" + prefix,
                        "-o", str(source), "HEAD"], check=True)
        binary = stage / (f"Vynero-{version}-windows-x64-PREVIEW.zip" if args.channel == "preview" else f"Vynero-{version}-windows-x64.zip")
        notice_paths = ["LICENSE", "SOURCE-PROVENANCE.md"] + sorted(p for p in expected if p.startswith("licenses/"))
        require(len(notice_paths) > 25, "license notices unexpectedly missing")
        preview = args.channel == "preview"
        exe_name = "VyneroPreview.exe" if preview else "Vynero.exe"
        notice_name = "PREVIEW.txt" if preview else "RELEASE.txt"
        tag = f"v{version}-preview" if preview else f"v{version}"
        source_url = (f"https://github.com/3mr-ops/Vynero/releases/download/{tag}/{source.name}" if preview else
                      f"https://github.com/3mr-ops/Vynero/archive/refs/tags/{tag}.zip")
        description = ("Windows x64 portable prerelease. This uses the isolated Preview profile. " if preview else
                       "Windows x64 portable official release. This uses the existing normal Vynero profile; the isolated Preview profile stays separate. ")
        preview_txt = (notes + "\n\n" + description + "Extract the complete archive to a new folder, "
                       f"quit any other running Vynero, then start {exe_name}. Windows WebView2 is required. "
                       "Unsigned portable executable; no signed installer or Mac package.\n\n"
                       f"Source: {args.commit}\n"
                       f"Source tree: {tree}\n"
                       f"Exact tagged source: {source_url}\n"
                       f"Executable SHA256: {sha(payload)}\n")
        with zipfile.ZipFile(source) as source_zip:
            actual = set(i.filename for i in source_zip.infolist() if not i.is_dir())
            require(actual == {prefix + p for p in expected}, "source archive membership differs from git tree")
            require(len(actual) == sum(not i.is_dir() for i in source_zip.infolist()), "duplicate source archive path")
            for path, oid in expected.items():
                blob = source_zip.read(prefix + path)
                actual_oid = hashlib.sha1(f"blob {len(blob)}\0".encode() + blob, usedforsecurity=False).hexdigest()
                require(actual_oid == oid, f"source archive differs from Git blob: {path}")
            package_files = {path: source_zip.read(prefix + path) for path in notice_paths}
            package_files[notice_name] = preview_txt.encode("utf-8")
            package_files[exe_name] = payload
            # A future signed portable updater verifies its old and new
            # managed file inventories before allowing any replacement.
            if not preview:
                inventory = {"version": version, "files": {name: sha(data) for name, data in package_files.items()}}
                package_files[".vynero-package.json"] = (json.dumps(inventory, sort_keys=True, indent=2) + "\n").encode("utf-8")
            with zipfile.ZipFile(binary, "w", zipfile.ZIP_DEFLATED, compresslevel=6) as outzip:
                for name, data in package_files.items():
                    outzip.writestr(name, data)
            with zipfile.ZipFile(binary) as outzip:
                require(outzip.testzip() is None and len(outzip.namelist()) == len(package_files),
                        "portable archive integrity failed")
                require(outzip.read(exe_name) == payload, "portable executable differs")
                for path in notice_paths:
                    require(outzip.read(path) == source_zip.read(prefix + path), f"portable notice differs: {path}")
        assets = [file_record(binary), file_record(source)]
        manifest = {"version": version, "channel": args.channel, "platform": "windows-x64",
                    "sourceCommit": args.commit, "sourceTree": tree,
                    "executableSHA256": sha(payload), "executableBytes": len(payload),
                    "assets": assets, "validation": validations}
        (stage / "release-manifest.json").write_text(json.dumps(manifest, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
        (stage / "SHA256SUMS.txt").write_text("".join(f'{a["sha256"]}  {a["name"]}\n' for a in assets), encoding="ascii")
        stage.rename(out)
    return manifest


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--channel", choices=("preview", "stable"), default="preview")
    parser.add_argument("--repo", required=True)
    parser.add_argument("--exe", required=True)
    parser.add_argument("--go", required=True)
    parser.add_argument("--commit", required=True)
    parser.add_argument("--out", required=True)
    parser.add_argument("--notes", required=True)
    parser.add_argument("--validation-json", required=True)
    print(json.dumps(package(parser.parse_args()), indent=2, ensure_ascii=False))


if __name__ == "__main__":
    main()
