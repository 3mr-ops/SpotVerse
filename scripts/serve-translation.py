import logging
import os
from pathlib import Path
import sys


def main():
    port, profile = sys.argv[1:]
    bundle = Path(__file__).resolve().parent
    runtime = Path(profile) / "translation"
    os.environ.update({
        "ARGOS_CHUNK_TYPE": "MINISBD",
        "ARGOS_PACKAGES_DIR": str(bundle / "models"),
        "XDG_DATA_HOME": str(runtime / "data"),
        "XDG_CACHE_HOME": str(runtime / "cache"),
        "XDG_CONFIG_HOME": str(runtime / "config"),
    })
    os.chdir(runtime.parent)
    sys.argv[1:] = [
        "--host", "127.0.0.1",
        "--port", port,
        "--load-only", "en,ar,de,es",
        "--threads", "2",
        "--disable-web-ui",
    ]
    from libretranslate.main import main as serve

    logging.getLogger("argostranslate.utils").setLevel(logging.WARNING)
    serve()


if __name__ == "__main__":
    main()
