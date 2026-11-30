from pathlib import Path
import os
from playwright.sync_api import sync_playwright
root=Path(__file__).resolve().parents[1]; out=Path(os.environ.get('POCKET_UI_OUTPUT',root/'dist'/'screenshots'));out.mkdir(parents=True,exist_ok=True)
html=(root/'web/index.html').read_text().replace('<link rel="stylesheet" href="style.css">','').replace('<script type="module" src="app.js"></script>','')
css=(root/'web/style.css').read_text();js=(root/'web/app.js').read_text()
# Managed browser blocks navigation. Render real HTML/CSS/JS on about:blank;
# status fetch is a demo fixture, not a real provider or browser transport test.
def init(page):
    page.set_content(html);page.add_style_tag(content=css)
    page.evaluate("window.fetch=async()=>({ok:true,json:async()=>({live:false,mode:'demo'})})")
    page.add_script_tag(content=js)
    page.get_by_role('heading',name='今天要完成什麼？').wait_for(timeout=5000)
    page.wait_for_function("!document.querySelector('#send').disabled")
with sync_playwright() as p:
    browser=p.chromium.launch(executable_path=os.environ.get('CHROMIUM_PATH','/usr/bin/chromium'),args=['--no-sandbox'])
    ctx=browser.new_context(viewport={'width':390,'height':844},device_scale_factor=1,is_mobile=True,has_touch=True,color_scheme='light')
    page=ctx.new_page(); errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
    init(page)
    page.screenshot(path=str(out/'mobile-light.png')); assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
    page.locator('#theme').click();page.wait_for_timeout(200);page.screenshot(path=str(out/'mobile-dark.png'));assert page.locator('html').get_attribute('data-theme')=='dark'
    page.locator('#palette').click();page.locator('#filter').fill('工作區');page.locator('#command-items button').click();page.get_by_role('heading',name='你的檔案').wait_for(timeout=5000)
    page.locator('#file').set_input_files({'name':'test.txt','mimeType':'text/plain','buffer':b'OpenPocket file preview'})
    page.get_by_role('button',name='預覽',exact=True).click();page.locator('#preview').wait_for(state='visible',timeout=5000);page.locator('#preview-body pre').wait_for(timeout=5000);assert page.locator('#preview-body').inner_text()=='OpenPocket file preview';page.locator('#close-preview').click()
    page.screenshot(path=str(out/'mobile-files.png'))
    page.locator('.mobile button[data-page=chat]').click();page.locator('#prompt').fill('<script>alert(1)</script>');page.locator('#send').click();assert page.locator('.message.user').inner_text()=='<script>alert(1)</script>';assert page.locator('.message.assistant').count()==0;page.locator('.mobile button[data-page=tasks]').click();assert page.get_by_role('heading',name='任務紀錄').is_visible();assert page.get_by_text('預覽草稿',exact=True).is_visible();page.screenshot(path=str(out/'mobile-tasks.png'))
    page.locator('.mobile button[data-page=chat]').click();page.locator('#prompt').fill('unfinished draft');page.keyboard.press('Control+n');assert page.locator('#prompt').input_value()=='';assert page.locator('#attachments button').count()==0;assert not errors,errors;ctx.close()
    desktop=browser.new_page(viewport={'width':1440,'height':900},color_scheme='light');init(desktop);desktop.screenshot(path=str(out/'desktop-light.png'));assert desktop.evaluate('document.documentElement.scrollWidth <= innerWidth');desktop.keyboard.press('Control+k');assert desktop.locator('#commands').is_visible();desktop.keyboard.press('Escape');assert not desktop.locator('#commands').is_visible();browser.close()
print('PASS DOM fixture: mobile light/dark, horizontal overflow, command filter, file preview, escaped user text, no fake AI reply, desktop keyboard dialog. Navigation/persistence/live transport NOT TESTED.')
