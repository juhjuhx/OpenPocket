"""Gate A3 browser E2E: real browser + real Go bridge + fixture runtime.

The runtime is a local fixture (not a live provider). Browser, HTTP transport,
journal persistence and refresh recovery are real. Run from repo root.
"""
import json
import os
import subprocess
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
WORKSPACE = str(ROOT / ".gate-a1" / "workspace")
FIX_PORT, BRIDGE_PORT = 49377, 8898
sent = {"prompted": False}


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

    def do_GET(self):
        if self.path == "/api/model":
            return self.reply({"data": [{"id": "free", "providerID": "opencode", "enabled": True,
                "status": "active", "cost": [{"input": 0, "output": 0, "cache": {"read": 0, "write": 0}}],
                "capabilities": {"tools": True}}]})
        if self.path == "/api/session/ses_browser":
            return self.reply({"data": {"id": "ses_browser", "location": {"directory": WORKSPACE}}})
        if self.path.startswith("/api/session/ses_browser/message"):
            if not sent["prompted"]:
                return self.reply({"data": []})
            return self.reply({"cursor": {"next": "", "previous": ""}, "data": [
                {"id": "msg_idle", "type": "idle", "outcome": "succeeded"},
                {"id": "msg_reply", "type": "assistant", "text": "OPENPOCKET_A3_BROWSER_OK"},
                {"id": "msg_adm", "type": "user"}]})
        return self.reply({"error": "not found"}, 404)

    def do_POST(self):
        n = int(self.headers.get("Content-Length", 0))
        self.rfile.read(n)
        if self.path == "/api/session":
            return self.reply({"data": {"id": "ses_browser", "location": {"directory": WORKSPACE}}})
        if self.path == "/api/session/ses_browser/prompt":
            sent["prompted"] = True
            return self.reply({"data": {"id": "msg_adm", "sessionID": "ses_browser",
                "type": "user", "delivery": "steer"}})
        if self.path == "/api/session/ses_browser/interrupt":
            return self.reply({"interrupted": True})
        return self.reply({"error": "not found"}, 404)


def main():
    (ROOT / ".gate-a1" / "journal.json").unlink(missing_ok=True)
    env = os.environ.copy()
    env.update({"POCKET_PORT": str(BRIDGE_PORT), "POCKET_RUNTIME_URL": f"http://127.0.0.1:{FIX_PORT}",
        "POCKET_ENABLE_LIVE": "yes", "POCKET_RUNTIME_AGENT": "plan", "POCKET_REPO_ROOT": str(ROOT),
        "POCKET_RUNTIME_WORKSPACE": WORKSPACE})
    env.pop("POCKET_RUNTIME_AUTH", None)
    fixture = ThreadingHTTPServer(("127.0.0.1", FIX_PORT), Runtime)
    threading.Thread(target=fixture.serve_forever, daemon=True).start()
    binary = ROOT / ".toolchain" / "a3-browser-bin"
    subprocess.run(["go", "build", "-trimpath", "-o", str(binary), "."], cwd=ROOT, env=env, check=True)
    bridge = subprocess.Popen([str(binary)], cwd=ROOT, env=env,
        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    try:
        for _ in range(40):
            try:
                import urllib.request
                urllib.request.urlopen(f"http://127.0.0.1:{BRIDGE_PORT}/pocket/status", timeout=1).read()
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
            page.goto(f"http://127.0.0.1:{BRIDGE_PORT}/", wait_until="load")
            page.locator('#send:not([disabled])').wait_for(timeout=10000)
            page.locator("#prompt").fill("請回覆 A3 瀏覽器恢復測試")
            page.locator("#send").click()
            for _ in range(60):
                tasks = page.request.get(f'http://127.0.0.1:{BRIDGE_PORT}/pocket/tasks').json()
                state = tasks['tasks'][0]['state'] if tasks.get('tasks') else ''
                if state in ("admitted", "running", "succeeded", "done"):
                    break
                time.sleep(0.2)
            assert state in ("admitted", "running", "succeeded", "done"), state
            # Real browser refresh: task list must come from the durable journal.
            page.reload(wait_until="load")
            page.locator('#send:not([disabled])').wait_for(timeout=10000)
            page.locator("button[data-page=tasks]").first.click()
            page.get_by_role("heading", name="任務紀錄").wait_for(timeout=5000)
            assert page.locator(".list-row").count() >= 1, "no persisted task after refresh"
            page.get_by_role("button", name="開啟").first.click()
            page.locator('.message.assistant').first.wait_for(timeout=10000)
            assert "OPENPOCKET_A3_BROWSER_OK" in page.locator(".message.assistant").first.inner_text()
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
    print("PASS A3 browser E2E: real browser + real bridge + fixture runtime; task persisted, refresh restored, correlated reply shown")


if __name__ == "__main__":
    main()
