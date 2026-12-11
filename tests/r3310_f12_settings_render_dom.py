#!/usr/bin/env python3
"""R33.10 F12: the settings view must render state as text, never as nodes.

Regression: row(name, description, action) takes description as TEXT. Passing
a span there stringified it and the delivered v16 build showed
"[object HTMLSpanElement]" for the Bridge/Runtime/Journal/Catalog rows.
"""
import asyncio, json, os, sys
from playwright.async_api import async_playwright

EXE = os.path.expanduser(
    '~/Library/Caches/ms-playwright/chromium_headless_shell-1255/'
    'chrome-headless-shell-mac-arm64/chrome-headless-shell')
BASE = 'http://127.0.0.1:8811/'
STATUS = {
    "mode": "runtime", "live": True, "ready_for_submission": True,
    "catalog_state": "available", "catalog_model_count": 84,
    "eligible_model_count": 11, "bridge_process_state": "reachable",
    "bridge_port_state": "reachable", "bridge_auth_state": "reachable",
    "runtime_process_state": "reachable", "runtime_port_state": "reachable",
    "runtime_auth_state": "reachable", "journal_state": "ok",
    "binary_version_observed": "2.4.2", "last_probe_at": "2026-12-11T10:25:19Z",
}


async def main():
    async with async_playwright() as p:
        b = await p.chromium.launch(executable_path=EXE)
        pg = await b.new_page()
        await pg.add_init_script("""
          window.__st = %s;
          window.fetch = async (u) => {
            const s = String(u);
            if (s.includes('/pocket/status') || s.includes('/pocket/settings'))
              return new Response(JSON.stringify(window.__st),
                {status: 200, headers: {'Content-Type': 'application/json'}});
            if (s.includes('/pocket/tasks'))
              return new Response(JSON.stringify({tasks: []}),
                {status: 200, headers: {'Content-Type': 'application/json'}});
            return new Response('{}', {status: 200,
              headers: {'Content-Type': 'application/json'}});
          };
        """ % json.dumps(STATUS))
        await pg.goto(BASE, wait_until='load')
        await pg.wait_for_timeout(2500)
        await pg.evaluate(
            "[...document.querySelectorAll('button')]"
            ".find(b => b.textContent.trim().includes('設定'))?.click()")
        await pg.wait_for_timeout(1200)
        body = await pg.evaluate("document.querySelector('#view').innerText")
        await b.close()

    fails = []
    if '[object HTMLSpanElement]' in body:
        fails.append('settings view stringified an element node')
    for label, want in [('Bridge 程序', 'reachable'), ('Runtime 認證', 'reachable'),
                        ('Journal', 'ok'), ('Catalog', 'available')]:
        if label not in body:
            fails.append('missing row: ' + label)
        elif want not in body:
            fails.append('row %s does not show state %s' % (label, want))
    if '11 個' not in body:
        fails.append('eligible model count not rendered')
    if fails:
        print('FAIL F12 settings render:')
        for f in fails:
            print(' -', f)
        print('\n--- view ---\n' + body[:1200])
        return 1
    print('PASS F12 settings render: state shown as text, no [object ...] leak, '
          'rows and counts present.')
    return 0


if __name__ == '__main__':
    sys.exit(asyncio.run(main()))
