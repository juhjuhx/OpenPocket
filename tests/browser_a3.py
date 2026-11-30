"""Gate A3 Closure browser E2E: real browser + real Go bridge + fixture runtime.

Fixture runtime only; browser, HTTP transport, journal and refresh are real.
Run from repo root with repo-local Go on PATH.
"""
import json
import os
import subprocess
import threading
import time
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
WORKSPACE = str(ROOT / ".gate-a1" / "workspace")
FIX_PORT, BRIDGE_PORT = 49381, 8896
sessions = {}
counter = [0]
fail_next = {"value": False}


class Runtime(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def reply(self, obj, code=200):
        data = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def session_id(self):
        parts = self.path.split("/")
        return parts[3] if len(parts) > 3 else ""

    def do_GET(self):
        sid = self.session_id()
        if self.path == "/api/model":
            return self.reply({"data": [{"id": "free", "providerID": "opencode", "enabled": True,
                "status": "active", "cost": [{"input": 0, "output": 0, "cache": {"read": 0, "write": 0}}],
                "capabilities": {"tools": True}}]})
        if self.path == "/api/session/" + sid:
            return self.reply({"data": {"id": sid, "location": {"directory": WORKSPACE}}})
        if self.path.startswith("/api/session/" + sid + "/message"):
            st = sessions.get(sid, {"messages": []})
            return self.reply({"cursor": {"next": "", "previous": ""}, "data": st["messages"]})
        if self.path.endswith("/permission"):
            return self.reply({"data": []})
        return self.reply({"error": "not found"}, 404)

    def do_POST(self):
        n = int(self.headers.get("Content-Length", 0))
        raw = self.rfile.read(n)
        body = json.loads(raw or b"{}")
        if self.path == "/api/session":
            counter[0] += 1
            sid = "ses_browser_%d" % counter[0]
            sessions[sid] = {"messages": []}
            return self.reply({"data": {"id": sid, "location": {"directory": WORKSPACE}}})
        sid = self.session_id()
        if self.path == "/api/session/" + sid + "/prompt":
            adm = body.get("id") or ("msg_auto_%d" % counter[0])
            turn = len([m for m in sessions[sid]["messages"] if m.get("type") == "user"]) + 1
            sessions[sid]["messages"] = [
                {"id": "msg_idle_%d" % turn, "type": "idle", "outcome": "succeeded"},
                {"id": "msg_reply_%d" % turn, "type": "assistant", "text": "OPENPOCKET_A3_TURN%d_OK" % turn},
                {"id": adm, "type": "user"},
            ] + sessions[sid]["messages"]
            if fail_next["value"]:
                fail_next["value"] = False
                return self.reply({"error": "injected 502 after runtime accepted"}, 502)
            return self.reply({"data": {"id": adm, "sessionID": sid, "type": "user", "delivery": "steer"}})
        if self.path.endswith("/interrupt"):
            return self.reply({"interrupted": True})
        return self.reply({"error": "not found"}, 404)


def wait_terminal(page, bridge_port, want_text, want_turns):
    for _ in range(80):
        tasks = page.request.get("http://127.0.0.1:%d/pocket/tasks" % bridge_port).json()
        if tasks.get("tasks") and tasks["tasks"][0]["state"] == "succeeded" and tasks["tasks"][0]["turns"] == want_turns:
            break
        time.sleep(0.15)
    try:
        page.locator(".message.assistant", has_text=want_text).first.wait_for(timeout=10000)
    except Exception:
        raise


def main():
    (ROOT / ".gate-a1" / "journal.json").unlink(missing_ok=True)
    env = os.environ.copy()
    env["PATH"] = str(ROOT / ".toolchain" / "go" / "bin") + ":" + env.get("PATH", "")
    env.update({"POCKET_PORT": str(BRIDGE_PORT), "POCKET_RUNTIME_URL": "http://127.0.0.1:%d" % FIX_PORT,
        "POCKET_ENABLE_LIVE": "yes", "POCKET_RUNTIME_AGENT": "plan", "POCKET_REPO_ROOT": str(ROOT),
        "POCKET_RUNTIME_WORKSPACE": WORKSPACE})
    env.pop("POCKET_RUNTIME_AUTH", None)
    fixture = ThreadingHTTPServer(("127.0.0.1", FIX_PORT), Runtime)
    threading.Thread(target=fixture.serve_forever, daemon=True).start()
    binary = ROOT / ".toolchain" / "a3-browser-bin"
    subprocess.run(["go", "build", "-trimpath", "-o", str(binary), "."], cwd=ROOT, env=env, check=True)
    bridge = subprocess.Popen([str(binary)], cwd=ROOT, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        for _ in range(40):
            try:
                urllib.request.urlopen("http://127.0.0.1:%d/pocket/status" % BRIDGE_PORT, timeout=1).read()
                break
            except Exception:
                time.sleep(0.25)
        exe = os.environ.get("CHROMIUM_PATH", str(Path.home() /
            "Library/Caches/ms-playwright/chromium-1248/chrome-mac-arm64/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing"))
        with sync_playwright() as p:
            browser = p.chromium.launch(executable_path=exe, args=["--no-sandbox"])
            page = browser.new_page(viewport={"width": 1280, "height": 900})
            errors = []
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.goto("http://127.0.0.1:%d/" % BRIDGE_PORT, wait_until="load")
            page.locator("#send:not([disabled])").wait_for(timeout=10000)

            def send(text):
                page.locator("#prompt").fill(text)
                page.locator("#send").click()

            send("第一輪")
            wait_terminal(page, BRIDGE_PORT, "OPENPOCKET_A3_TURN1_OK", 1)
            send("第二輪")
            wait_terminal(page, BRIDGE_PORT, "OPENPOCKET_A3_TURN2_OK", 2)
            tasks = page.request.get("http://127.0.0.1:%d/pocket/tasks" % BRIDGE_PORT).json()["tasks"]
            assert len(tasks) == 1 and tasks[0]["turns"] == 2, tasks

            # Real browser refresh: task and both turns come from durable journal.
            page.reload(wait_until="load")
            page.locator("#send:not([disabled])").wait_for(timeout=10000)
            page.locator("button[data-page=tasks]").first.click()
            page.get_by_role("heading", name="任務紀錄").wait_for(timeout=5000)
            assert page.locator(".list-row").count() >= 1
            page.get_by_role("button", name="開啟").first.click()
            send("第三輪")
            wait_terminal(page, BRIDGE_PORT, "OPENPOCKET_A3_TURN3_OK", 3)

            # Unknown result: runtime accepted but bridge saw 502, then resume recovers.
            fail_next["value"] = True
            send("第四輪")
            for _ in range(40):
                if page.locator("#resume").is_visible():
                    break
                time.sleep(0.15)
            page.locator("#resume").dispatch_event("click")
            for _ in range(60):
                tasks = page.request.get("http://127.0.0.1:%d/pocket/tasks" % BRIDGE_PORT).json()
                if tasks.get("tasks") and tasks["tasks"][0]["state"] == "succeeded":
                    break
                time.sleep(0.15)
            assert tasks["tasks"][0]["state"] == "succeeded", tasks
            assert not errors, errors
            browser.close()
    finally:
        bridge.terminate()
        try:
            bridge.wait(timeout=5)
        except Exception:
            bridge.kill()
        fixture.shutdown()
        (ROOT / ".gate-a1" / "journal.json").unlink(missing_ok=True)
    print("PASS A3 closure browser E2E: three turns, refresh restore, unknown-result recovery via resume; real browser + real bridge + fixture runtime")


if __name__ == "__main__":
    main()
