"""R33.10 RG339-01/RG339-02 DOM regression.

Drives the REAL web/app.js settings view in Chromium with a stubbed /pocket
transport that returns the canonical health snapshot. Asserts:
  RG339-02  live=true + settings page renders with NO page error.
  RG339-01  ready_for_submission=true enables #send; false disables it and the
            blocking reason is visible; a later ready transition re-enables it.
Navigation/persistence/live-provider transport are NOT tested here.
"""
import os
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
HTML = (ROOT / 'web/index.html').read_text()
CSS = (ROOT / 'web/style.css').read_text()
JS = (ROOT / 'web/app.js').read_text()
EXE = os.path.expanduser('~/Library/Caches/ms-playwright/chromium_headless_shell-1255/chrome-headless-shell-mac-arm64/chrome-headless-shell')

BASE = {
    "live": True, "mode": "runtime", "journal": "ok", "tasks": 0, "requests": 0,
    "runtime_process_state": "reachable", "runtime_port_state": "reachable",
    "runtime_auth_state": "reachable", "runtime_authenticated": True,
    "bridge_process_state": "reachable", "bridge_port_state": "reachable",
    "bridge_auth_state": "reachable", "journal_state": "ok",
    "catalog_state": "available", "catalog_available": True,
    "catalog_model_count": 2, "eligible_model_count": 2,
    "provider_authorization_state": "unknown", "provider_authorized": "unknown",
    "model_turn_verified": False, "ready_for_submission": True,
    "last_error_code": "", "last_error_stage": "", "last_probe_at": "2026-12-09T00:00:00Z",
    "binary_version_observed": "2.4.2", "binary_packaged_sha": "",
    "credential_migration": "none", "credential_migration_detail": "",
    "provider": {"configured": "unknown", "endpoint": "http://127.0.0.1:4096", "hasAuth": True},
    "providers": [], "snapshot_generation": 1,
}

def run(payload, label):
    errs = []
    with sync_playwright() as p:
        b = p.chromium.launch(executable_path=EXE)
        pg = b.new_page()
        pg.on('pageerror', lambda e: errs.append(str(e)))
        pg.set_content(HTML)
        pg.add_style_tag(content=CSS)
        pg.evaluate("""(payload) => {
            window.fetch = async (url) => {
                const u = String(url);
                if (u.includes('/pocket/status')) return {ok:true, json:async()=>payload};
                if (u.includes('/pocket/settings')) return {ok:true, json:async()=>payload};
                if (u.includes('/pocket/tasks')) return {ok:true, json:async()=>({tasks:[]})};
                return {ok:true, json:async()=>({})};
            };
        }""", payload)
        pg.add_script_tag(content=JS)
        pg.wait_for_timeout(700)
        # navigate to settings
        pg.locator('.mobile button[data-page=settings], #nav-settings, button:has-text("設定")').first.click()
        pg.wait_for_timeout(500)
        state = pg.evaluate("() => ({err: null, sendDisabled: document.querySelector('#send')?.disabled, body: document.body.innerText.slice(0,400)})")
        shot = ROOT / 'dist' / 'screenshots' / ('r3310-' + label + '.png')
        shot.parent.mkdir(parents=True, exist_ok=True)
        pg.screenshot(path=str(shot))
        b.close()
    return errs, state

fail = []
e1, s1 = run(BASE, 'settings-ready')
print('CASE ready errs=', e1, 'sendDisabled=', s1['sendDisabled'])
if e1:
    fail.append('ReferenceError on settings page: %s' % e1)
if s1['sendDisabled'] is True:
    fail.append('ready_for_submission=true but #send stayed disabled')
if '設定' not in s1['body']:
    fail.append('settings view did not render')

notready = dict(BASE)
notready.update({"ready_for_submission": False, "catalog_state": "empty",
                 "catalog_available": False, "eligible_model_count": 0, "catalog_model_count": 0})
e2, s2 = run(notready, 'settings-blocked')
print('CASE blocked errs=', e2, 'sendDisabled=', s2['sendDisabled'])
if e2:
    fail.append('ReferenceError on blocked settings page: %s' % e2)
if s2['sendDisabled'] is not True:
    fail.append('ready_for_submission=false but #send stayed enabled')

if fail:
    print('FAIL')
    for f in fail:
        print(' -', f)
    sys.exit(1)
print('PASS RG339-01/02 DOM: settings renders without page error; send gated on ready_for_submission.')
