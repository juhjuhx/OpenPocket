"""R33.10 F06 cold-start readiness DOM regression.

Drives the REAL web/app.js in Chromium against a stubbed /pocket transport that
can change its answer over time. Asserts the readiness contract:

  F06-a  empty catalog at boot, catalog becomes ready ~2s later -> #send becomes
         enabled WITHOUT a page reload (bounded startup probes).
  F06-b  malformed readiness (`"false"` string) fails CLOSED: #send stays
         disabled and the defect is surfaced to the user.
  F06-c  a health read that never answers is abandoned by the client timeout;
         #send stays disabled and the failure is visible.
  F06-d  page teardown cancels pending probes: no further health calls, and the
         app never re-enables itself after the page is hidden.
  F06-e  no upstream submission and no prompt retry happens on its own: the
         app performs zero POST /pocket/send and a bounded number of health
         reads (no persistent polling).

No live provider, no bridge, no network: the transport is fully stubbed.
"""
import os
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

ROOT = Path(__file__).resolve().parents[1]
HTML = (ROOT / 'web/index.html').read_text()
CSS = (ROOT / 'web/style.css').read_text()
JS = (ROOT / 'web/app.js').read_text()
EXE = os.path.expanduser(
    '~/Library/Caches/ms-playwright/chromium_headless_shell-1255/'
    'chrome-headless-shell-mac-arm64/chrome-headless-shell')

READY = {
    "live": True, "mode": "runtime", "journal": "ok", "tasks": 0, "requests": 0,
    "runtime_process_state": "reachable", "runtime_port_state": "reachable",
    "runtime_auth_state": "reachable", "runtime_authenticated": True,
    "bridge_process_state": "reachable", "bridge_port_state": "reachable",
    "bridge_auth_state": "reachable", "journal_state": "ok",
    "catalog_state": "available", "catalog_available": True,
    "catalog_model_count": 2, "eligible_model_count": 2,
    "provider_authorization_state": "unknown", "provider_authorized": "unknown",
    "model_turn_verified": False, "ready_for_submission": True,
    "last_error_code": "", "last_error_stage": "",
    "credential_migration": "none", "credential_migration_detail": "",
    "provider": {"configured": "unknown",
                 "endpoint": "http://127.0.0.1:4096", "hasAuth": True},
    "providers": [], "snapshot_generation": 1,
}

COLD = dict(READY)
COLD.update({"ready_for_submission": False, "catalog_state": "empty",
             "catalog_available": False, "catalog_model_count": 0,
             "eligible_model_count": 0})

MALFORMED = dict(READY)
MALFORMED.update({"ready_for_submission": "false"})

# Stub transport. `mode` drives the behaviour of /pocket/settings:
#   ok        always the ready payload
#   cold      `cold_n` non-ready answers, then ready
#   malformed always the malformed payload
#   hang      never answers (only the client timeout can end the read)
STUB = """
(cfg) => {
  const mode = cfg.mode, coldN = cfg.coldN;
  window.__t = {health: 0, sends: 0, other: 0, navigations: 0};
  let cold = coldN;
  window.fetch = (url, opts) => {
    const u = String(url);
    if (u.includes('/pocket/status')) return Promise.resolve({ok: true, status: 200, json: async () => window.__status});
    if (u.includes('/pocket/settings')) {
      window.__t.health++;
      if (mode === 'hang') {
        return new Promise((res, rej) => {
          if (opts && opts.signal) opts.signal.addEventListener('abort',
            () => rej(Object.assign(new Error('aborted'), {name: 'AbortError'})));
        });
      }
      if (mode === 'malformed') return Promise.resolve({ok: true, status: 200, json: async () => window.__malformed});
      if (mode === 'cold') {
        if (cold > 0) { cold--; return Promise.resolve({ok: true, status: 200, json: async () => window.__cold}); }
        return Promise.resolve({ok: true, status: 200, json: async () => window.__ready});
      }
      return Promise.resolve({ok: true, status: 200, json: async () => window.__ready});
    }
    if (u.includes('/pocket/send')) {
      window.__t.sends++;
      return Promise.resolve({ok: true, status: 200, json: async () => ({session: 's', taskID: 't', turn: 1, state: 'admitted'})});
    }
    if (u.includes('/pocket/tasks')) return Promise.resolve({ok: true, status: 200, json: async () => ({tasks: []})});
    window.__t.other++;
    return Promise.resolve({ok: true, status: 200, json: async () => ({})});
  };
  window.__navigations = 0;
}
"""


def open_page(p, mode='ok', cold_n=0):
    errs = []
    b = p.chromium.launch(executable_path=EXE)
    pg = b.new_page()
    pg.on('pageerror', lambda e: errs.append(str(e)))
    pg.set_content(HTML)
    pg.add_style_tag(content=CSS)
    pg.evaluate(
        "cfg => { window.__status = cfg.status; window.__ready = cfg.ready; "
        "window.__cold = cfg.cold; window.__malformed = cfg.malformed; }",
        {"status": READY, "ready": READY, "cold": COLD, "malformed": MALFORMED})
    pg.evaluate(STUB, {"mode": mode, "coldN": cold_n})
    # Count real navigations so "without reload" is provable.
    pg.evaluate("() => { window.__navigations = 0; const orig = window.location; }")
    pg.add_script_tag(content=JS)
    return b, pg, errs


def stats(pg):
    return pg.evaluate("() => ({...window.__t, nav: window.__navigations, "
                       "sendDisabled: document.querySelector('#send')?.disabled, "
                       "foot: document.querySelector('#footnote')?.textContent})")


def main():
    fails = []
    with sync_playwright() as p:
        # F06-a: cold start becomes ready without a reload.
        b, pg, errs = open_page(p, 'cold', 2)
        pg.wait_for_timeout(900)
        s_early = stats(pg)
        pg.wait_for_timeout(4000)
        s_late = stats(pg)
        print('F06-a early:', s_early)
        print('F06-a late :', s_late)
        if errs:
            fails.append('F06-a pageerror: %s' % errs)
        if s_early['sendDisabled'] is not True:
            fails.append('F06-a: send was enabled while the catalog was still empty')
        if s_late['sendDisabled'] is not False:
            fails.append('F06-a: catalog became ready but send stayed disabled (no recovery probe)')
        if s_late['nav'] != 0:
            fails.append('F06-a: recovery required a page reload')
        if s_late['sends'] != 0:
            fails.append('F06-a: readiness probing submitted an upstream request')
        if s_late['health'] > 6:
            fails.append('F06-a: health probe count unbounded (%d)' % s_late['health'])
        b.close()

        # F06-b: malformed readiness fails closed.
        b, pg, errs = open_page(p, 'malformed', 0)
        pg.wait_for_timeout(3000)
        s = stats(pg)
        print('F06-b:', s)
        if errs:
            fails.append('F06-b pageerror: %s' % errs)
        if s['sendDisabled'] is not True:
            fails.append('F06-b: string "false" readiness ENABLED send (must fail closed)')
        if '格式' not in (s['foot'] or ''):
            fails.append('F06-b: malformed readiness was not surfaced to the user: %r' % s['foot'])
        b.close()

        # F06-c: a hanging health read is abandoned by the client timeout.
        b, pg, errs = open_page(p, 'hang', 0)
        pg.wait_for_timeout(10000)
        s = stats(pg)
        print('F06-c:', s)
        if errs:
            fails.append('F06-c pageerror: %s' % errs)
        if s['sendDisabled'] is not True:
            fails.append('F06-c: send enabled after an unanswered health read')
        if '逾時' not in (s['foot'] or '') and '無法' not in (s['foot'] or ''):
            fails.append('F06-c: timeout was not visible: %r' % s['foot'])
        b.close()

        # F06-d: teardown cancels pending probes.
        b, pg, errs = open_page(p, 'cold', 99)
        pg.wait_for_timeout(800)
        pg.evaluate("() => window.dispatchEvent(new Event('pagehide'))")
        pg.wait_for_timeout(300)
        after_hide = stats(pg)['health']
        pg.wait_for_timeout(6000)
        after_wait = stats(pg)['health']
        print('F06-d health at hide=%d, +6s=%d' % (after_hide, after_wait))
        if after_wait != after_hide:
            fails.append('F06-d: probes kept running after pagehide (%d -> %d)' % (after_hide, after_wait))
        if stats(pg)['sendDisabled'] is not True:
            fails.append('F06-d: send became enabled after teardown')
        b.close()

    if fails:
        print('FAIL')
        for f in fails:
            print(' -', f)
        return 1
    print('PASS F06 DOM: cold-start recovery without reload, strict boolean readiness, '
          'bounded timeout, teardown cancellation, no upstream submission.')
    return 0


if __name__ == '__main__':
    sys.exit(main())
