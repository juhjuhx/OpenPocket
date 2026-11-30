"""Gate A3 Closure: bounded long-cycle journal baseline (fixture runtime).

Records task/turn counts, journal bytes, update latency, bridge RSS, FD and
goroutine counts. No performance optimisation is performed here.
"""
import json
import os
import statistics
import subprocess
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
WORKSPACE = str(ROOT / ".gate-a1" / "workspace")
FIX_PORT, BRIDGE_PORT, TURNS = 49382, 8895, 12
adm = {"id": ""}


class Runtime(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def reply(self, obj):
        data = json.dumps(obj).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self.path == "/api/model":
            return self.reply({"data": [{"id": "free", "providerID": "opencode", "enabled": True,
                "status": "active", "cost": [{"input": 0, "output": 0, "cache": {"read": 0, "write": 0}}]}]})
        if self.path == "/api/session/ses_long":
            return self.reply({"data": {"id": "ses_long", "location": {"directory": WORKSPACE}}})
        if self.path.startswith("/api/session/ses_long/message"):
            if not adm["id"]:
                return self.reply({"data": []})
            return self.reply({"cursor": {"next": "", "previous": ""}, "data": [
                {"id": "msg_idle", "type": "idle", "outcome": "succeeded"},
                {"id": "msg_reply", "type": "assistant", "text": "ok"},
                {"id": adm["id"], "type": "user"}]})
        return self.reply({"error": "not found"})

    def do_POST(self):
        n = int(self.headers.get("Content-Length", 0))
        body = json.loads(self.rfile.read(n) or b"{}")
        if self.path == "/api/session":
            return self.reply({"data": {"id": "ses_long", "location": {"directory": WORKSPACE}}})
        if self.path == "/api/session/ses_long/prompt":
            adm["id"] = body.get("id", "msg_auto")
            return self.reply({"data": {"id": adm["id"], "sessionID": "ses_long", "delivery": "steer"}})
        return self.reply({"error": "not found"})


def get(url):
    with urllib.request.urlopen(url, timeout=10) as r:
        return json.load(r)


def post(url, body):
    data = json.dumps(body).encode()
    req = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=10) as r:
        return json.load(r)


def proc_stat(pid, fd):
    if fd:
        out = subprocess.run(["lsof", "-p", str(pid)], capture_output=True, text=True).stdout
        return len(out.splitlines()) - 1
    out = subprocess.run(["ps", "-o", "rss=", "-p", str(pid)], capture_output=True, text=True).stdout.strip()
    return int(out or 0)


def main():
    journal = ROOT / ".gate-a1" / "journal.json"
    journal.unlink(missing_ok=True)
    env = os.environ.copy()
    env["PATH"] = str(ROOT / ".toolchain" / "go" / "bin") + ":" + env.get("PATH", "")
    env.update({"POCKET_PORT": str(BRIDGE_PORT), "POCKET_RUNTIME_URL": "http://127.0.0.1:%d" % FIX_PORT,
        "POCKET_ENABLE_LIVE": "yes", "POCKET_RUNTIME_AGENT": "plan", "POCKET_REPO_ROOT": str(ROOT),
        "POCKET_RUNTIME_WORKSPACE": WORKSPACE})
    env.pop("POCKET_RUNTIME_AUTH", None)
    fixture = ThreadingHTTPServer(("127.0.0.1", FIX_PORT), Runtime)
    threading.Thread(target=fixture.serve_forever, daemon=True).start()
    binary = ROOT / ".toolchain" / "a3-long-bin"
    subprocess.run(["go", "build", "-trimpath", "-o", str(binary), "."], cwd=ROOT, env=env, check=True)
    bridge = subprocess.Popen([str(binary)], cwd=ROOT, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    lines = []
    try:
        for _ in range(40):
            try:
                get("http://127.0.0.1:%d/pocket/status" % BRIDGE_PORT); break
            except Exception:
                time.sleep(0.25)
        base = get("http://127.0.0.1:%d/pocket/debug" % BRIDGE_PORT)
        lines.append("baseline goroutines=%d rss_kb=%d fd=%d" % (
            base["goroutines"], proc_stat(bridge.pid, False), proc_stat(bridge.pid, True)))
        latencies = []
        for i in range(1, TURNS + 1):
            t0 = time.monotonic()
            try:
                send = post("http://127.0.0.1:%d/pocket/send" % BRIDGE_PORT,
                    {"text": "turn-%d" % i, "clientRequestID": "req-long-%d" % i,
                     "taskID": "task-long", "session": ("" if i == 1 else "ses_long"), "turn": i})
            except Exception as e:
                print("DEBUG send", i, getattr(e, "read", lambda: b"")().decode()[:300]); raise
            latencies.append((time.monotonic() - t0) * 1000)
            assert send["state"] == "admitted", send
            for _ in range(20):
                msgs = get("http://127.0.0.1:%d/pocket/messages?session=ses_long" % BRIDGE_PORT)
                if msgs["task"]["state"] == "succeeded":
                    break
                time.sleep(0.05)
            assert msgs["task"]["state"] == "succeeded", msgs
            if i in (1, 6, TURNS):
                dbg = get("http://127.0.0.1:%d/pocket/debug" % BRIDGE_PORT)
                lines.append("turn=%d journal_bytes=%d update_ms=%.1f goroutines=%d rss_kb=%d fd=%d" % (
                    i, journal.stat().st_size, latencies[-1], dbg["goroutines"],
                    proc_stat(bridge.pid, False), proc_stat(bridge.pid, True)))
        time.sleep(1)
        final = get("http://127.0.0.1:%d/pocket/debug" % BRIDGE_PORT)
        tasks = get("http://127.0.0.1:%d/pocket/tasks" % BRIDGE_PORT)["tasks"]
        lines.append("final tasks=%d turns=%d requests=%d journal_bytes=%d" % (
            len(tasks), tasks[0]["turns"], get("http://127.0.0.1:%d/pocket/status" % BRIDGE_PORT)["requests"], journal.stat().st_size))
        lines.append("latency_ms mean=%.1f p50=%.1f max=%.1f" % (
            statistics.mean(latencies), statistics.median(latencies), max(latencies)))
        lines.append("after_idle goroutines=%d rss_kb=%d fd=%d" % (
            final["goroutines"], proc_stat(bridge.pid, False), proc_stat(bridge.pid, True)))
        assert len(tasks) == 1 and tasks[0]["turns"] == TURNS, tasks
        assert final["goroutines"] <= base["goroutines"] + 20, (base, final)
        out = ROOT / "docs/evidence/r3-a3-closure-metrics.txt"
        out.write_text("# Gate A3 closure long-cycle baseline (%d turns)\n\n" % TURNS + "\n".join(lines) + "\n", encoding="utf-8")
        print("\n".join(lines))
    finally:
        bridge.terminate()
        try:
            bridge.wait(timeout=5)
        except Exception:
            bridge.kill()
        fixture.shutdown()
        journal.unlink(missing_ok=True)
        binary.unlink(missing_ok=True)


if __name__ == "__main__":
    main()
