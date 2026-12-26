"""CPU-only, local model service. Never sends lyrics over the network."""
import json
import os
import re
import sys
import time
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path


# The Mac launcher owns this process and passes a pipe whose write end
# closes automatically on app exit/crash. No PID polling or unrelated
# process termination. This is armed before loading the model.
if sys.platform == "darwin" and os.environ.get("SPOTVERSE_PARENT_FD") == "3":
    import threading
    def watch_parent():
        try:
            os.read(3, 1)
        except OSError:
            pass
        os._exit(0)
    threading.Thread(target=watch_parent, daemon=True).start()

os.environ["OPENBLAS_NUM_THREADS"] = "1"
os.environ["OMP_NUM_THREADS"] = "2"
os.environ["MKL_NUM_THREADS"] = "2"
import ctranslate2
import sentencepiece as spm
import py3langid

ROOT = Path(__file__).resolve().parent
MODEL = ROOT / "model"
CODES = set("af am ar ast az ba be bg bn br bs ca ceb cs cy da de el en es et fa ff fi fr fy ga gd gl gu ha he hi hr ht hu hy id ig ilo is it ja jv ka kk km kn ko lb lg ln lo lt lv mg mk ml mn mr ms my ne nl no ns oc or pa pl ps pt ro ru sd si sk sl so sq sr ss su sv sw ta th tl tn tr uk ur uz vi wo xh yi yo zh zu".split())

def build():
    tokenizer = spm.SentencePieceProcessor(model_file=str(MODEL / "sentencepiece.bpe.model"))
    translator = ctranslate2.Translator(str(MODEL), device="cpu", compute_type="int8",
                                        inter_threads=1, intra_threads=2)
    return tokenizer, translator

def source_lang(lines):
    text = " ".join(line for line in lines if line)
    return py3langid.classify(text[:12000])[0] if text else "en"

def translate(engine, lines, source, target):
    if source == "auto":
        source = source_lang(lines)
    if source not in CODES or target not in CODES:
        raise ValueError("Unsupported language")
    if target == source:
        return lines
    tokenizer, translator = engine
    result = list(lines)
    ordered = {}
    for i, line in enumerate(lines):
        if line.strip():
            ordered.setdefault(line, []).append(i)
    unique = list(ordered)
    for begin in range(0, len(unique), 24):
        batch = unique[begin:begin + 24]
        tokens = [["__" + source + "__"] + tokenizer.encode(s, out_type=str) + ["</s>"] for s in batch]
        outputs = translator.translate_batch(tokens, target_prefix=[["__" + target + "__"]] * len(batch),
                                             beam_size=2, max_input_length=240, max_decoding_length=160)
        for line, output in zip(batch, outputs):
            words = output.hypotheses[0]
            if words and words[0] == "__" + target + "__":
                words = words[1:]
            text = tokenizer.decode(words)
            for i in ordered[line]:
                result[i] = text
    return result

def main():
    start = time.perf_counter()
    engine = build()
    if sys.argv[1:] == ["--check"]:
        fixtures = ["When the night comes, I follow the moon.", "The sky is blue."]
        result = translate(engine, fixtures, "auto", "ar")
        if len(result) != len(fixtures) or not re.search(r"[\u0600-\u06ff]", result[0]):
            raise RuntimeError("Unexpected translation result")
        return
    if sys.argv[1:] == ["--benchmark"]:
        lines = [
            "شو بدك مني يا ليل؟ قلبي موجوع وما عم بنام.",
            "قبل ما تروح، ضل شوي، يمكن بكرا ما نتلاقى.",
            "على باب البيت ضلّيت ناطر، واحترق صوتي من الغنا.",
            "كل ما قول خلص نسيتك، بترجع صورتك عالبال.",
            "يمكن لو نسامح بعضنا، يرجع الفرح ولو شوي.",
            "خبّيت حكيي تحت المطر، وخفت الهوا يحكي عنّي.",
        ]
        load = time.perf_counter() - start
        t0, c0 = time.perf_counter(), time.process_time()
        out = translate(engine, lines, "auto", "en")
        wall0, cpu0 = time.perf_counter()-t0, time.process_time()-c0
        t1, c1 = time.perf_counter(), time.process_time()
        long = translate(engine, [s+" "+str(i) for i in range(24) for s in lines][:100], "auto", "en")
        print(json.dumps({"load_s":load,"six_wall_s":wall0,"six_cpu_s":cpu0,"song_wall_s":time.perf_counter()-t1,"song_cpu_s":time.process_time()-c1,"samples":out,"song_lines":len(long),"cpus":os.cpu_count()}))
        return
    port = int(sys.argv[1])
    class Handler(BaseHTTPRequestHandler):
        def log_message(self, fmt, *args):
            pass
        def reply(self, status, value):
            data = json.dumps(value, ensure_ascii=False).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(data)))
            if sys.platform == "darwin" and os.environ.get("SPOTVERSE_WORKER_NONCE"):
                self.send_header("X-SpotVerse-Worker", os.environ["SPOTVERSE_WORKER_NONCE"])
            self.end_headers()
            self.wfile.write(data)
        def do_GET(self):
            if self.path == "/languages":
                self.reply(200, [{"code":code} for code in sorted(CODES)])
            else:
                self.reply(404, {"error":"not found"})
        def do_POST(self):
            if self.path != "/translate":
                self.reply(404, {"error":"not found"})
                return
            try:
                self.connection.settimeout(4)
                size = int(self.headers.get("Content-Length", "0"))
                if not 0 < size <= 192000:
                    raise ValueError("Invalid request size")
                task = json.loads(self.rfile.read(size))
                lines = task["q"]
                if not isinstance(lines, list) or len(lines)>700 or any(not isinstance(x,str) or len(x)>1500 for x in lines):
                    raise ValueError("Invalid lyrics")
                self.reply(200, {"translatedText":translate(engine,lines,task["source"],task["target"])})
            except (ValueError, KeyError, TypeError):
                self.reply(400, {"error":"Unsupported language or invalid request"})
            except (OSError, RuntimeError):
                pass
    HTTPServer(("127.0.0.1",port),Handler).serve_forever()

if __name__ == "__main__":
    main()
