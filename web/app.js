const $ = s => document.querySelector(s), el = (tag, text, cls, attrs) => { const n = document.createElement(tag); if (text !== undefined)
    n.textContent = text; if (cls)
    n.className = cls; if (attrs) for (const k of Object.keys(attrs)) { const v = attrs[k]; if (v === true) n.setAttribute(k, ''); else if (v !== false && v !== undefined && v !== null) n.setAttribute(k, String(v)); } return n; };
const read = (k, d) => { try {
    return JSON.parse(localStorage.getItem(k)) ?? d;
}
catch (_e) {
    return d;
} }, save = (k, v) => { try {
    localStorage.setItem(k, JSON.stringify(v));
}
catch (_e) { } };
const tasks = [['✎', '寫作與整理', '摘要、改寫、翻譯與文稿', '幫我整理以下內容：', 'write'], ['▤', '閱讀文件', '選取本機資料，整理成可交付內容', '幫我整理以下文件：', 'document'], ['⌘', '完成一項工作', '將想法變成可執行的任務', '幫我規劃並完成這項工作：', 'work'], ['⌕', '研究與分析', '建立問題、證據與行動方案', '幫我研究以下主題：', 'research']];
let page = 'chat', intent = 'chat', live = false, busy = false, ready = false, readyForSubmission = false, readinessReason = '', pollFailures = 0, session = '', files = [], active = 0, convs = read('pocket-r1-conversations', []), previewURL, previewVersion = 0, providerConfigured = false, settingsState = null;
if (!Array.isArray(convs) || !convs.length)
    convs = [{ title: '新任務', messages: [] }];
convs = convs.filter(c => c && typeof c.title === 'string' && Array.isArray(c.messages)).slice(0, 50);
for(const cv of convs) cv.messages=cv.messages.filter(m=>m&&typeof m.text==='string'&&['user','assistant','notice'].includes(m.type)).slice(-100);
if (!convs.length)
    convs = [{ title: '新任務', messages: [] }];
function button(text, fn, cls, type) { let b = el('button', text, cls); b.type = type || 'button'; if (fn) b.addEventListener('click', fn); return b; }
function content() { const c = el('div', undefined, 'content'); $('#view').replaceChildren(c); return c; }
function title(c, k, t, desc) { c.append(el('h1', t, 'subhead')); if (desc) c.append(el('p', desc, 'muted')); }
function row(parent, name, description, action) { const r = el('div', undefined, 'list-row'), i = el('div', name, 'item'); i.append(el('small', description)); r.append(i); if (action)
    r.append(action); parent.append(r); }
function notice(c, t) { c.append(el('div', t, 'notice')); }
function current() { return convs[active]; }
function statusName(cv) { return ({ draft: '草稿', prepared: '已準備', submitting: '準備中', queued: '已送出', admitted: '已受理 · 等待模型', running: '處理中', awaiting_permission: '待核准', stop_requested: '停止請求中', done: '已完成', succeeded: '已完成', failed: '需處理', interrupted: '已停止', unknown: '狀態待確認', preview: '預覽草稿' })[cv.state] || '草稿'; }
function uid(prefix) { return prefix + '-' + (crypto.randomUUID ? crypto.randomUUID() : Date.now().toString(36) + Math.random().toString(36).slice(2)); }
function taskID(cv) { if (!cv.taskID) cv.taskID = uid('task'); return cv.taskID; }
function requestID(cv) { if (!cv.requestID) cv.requestID = uid('req'); return cv.requestID; }
const terminalStates = ['done', 'succeeded', 'failed', 'interrupted'];
function setIntent(v) { intent = v; current().intent = v; $('#task-context').textContent = '工作類型：' + ({ chat: '一般對話', write: '寫作整理', document: '文件工作', work: '執行任務', research: '研究分析' }[v] || '一般對話'); if (!live)
    save('pocket-r1-conversations', convs); }
function exportText(name, text) { const u = URL.createObjectURL(new Blob([text], { type: 'text/plain;charset=utf-8' })); const a = el('a'); a.href = u; a.download = name; a.click(); setTimeout(() => URL.revokeObjectURL(u), 1000); }
function updateRecent() { let r = $('#recent'); r.replaceChildren(); convs.forEach((cv, i) => r.append(button(cv.title, async () => { if (busy)
    return; files = []; renderAttachments(); active = i; session = cv.session || ''; $('#prompt').value = ''; setIntent(current().intent || 'chat'); show('chat'); if (live && session && !current().messages.length) { await resumeTask(current()); render(); } setBusy(false); $('#rail').classList.remove('open'); }))); }
function show(p) { cancelPoll(); page = p; document.querySelectorAll('[data-page]').forEach(b => { let yes = b.dataset.page === p; b.classList.toggle('active', yes); b.setAttribute('aria-current', yes ? 'page' : 'false'); }); $('#crumb').textContent = ({ chat: 'OpenPocket', tasks: '任務紀錄', files: '工作區', tools: '工具與技能', settings: '設定' }[p]); $('#compose').hidden = p !== 'chat'; $('#rail').classList.remove('open'); render(); }
function render() { let c = content(); if (page === 'chat') {
    const messages = convs[active].messages;
    if (!messages.length) {
        c.classList.add('welcome');
        c.append(el('h1', '開始一項工作'), el('p', '輸入訊息，或選擇工作類型。模型與執行狀態會顯示在上方。', 'intro'), el('div', '快速開始', 'section-title'));
        let list = el('div', undefined, 'shortcuts');
        for (const [glyph, name, desc, prompt, kind] of tasks) {
            const b = button('', () => { setIntent(kind); $('#prompt').value = prompt; if (kind === 'document')
                $('#file').click(); $('#prompt').focus(); }, 'shortcut');
            let txt = el('div');
            txt.append(el('strong', name), el('small', desc));
            b.append(el('span', glyph, 'glyph'), txt, el('span', '↗', 'arrow'));
            list.append(b);
        }
        c.append(list);
    }
    else {
        const summary = el('div', undefined, 'task-status');
        summary.append(el('strong', statusName(current())), el('span', routeName(current()) || '尚未選定模型'));
        c.append(summary);
        for (const m of messages) {
            let n = el('div', undefined, 'message ' + (m.type === 'user' ? 'user' : 'assistant'));
            if (m.type !== 'user')
                n.append(el('span', m.type === 'notice' ? 'SYSTEM' : 'OPENPOCKET', 'role'));
            n.append(document.createTextNode(m.text));
            if (m.type === 'assistant') {
                const a = el('div', undefined, 'actions');
                a.append(button('儲存為 Markdown', () => exportText('openpocket-output.md', m.text), 'outline'));
                n.append(a);
            }
            c.append(n);
        }
        if (live && current().state === 'awaiting_permission' && current().session) {
            notice(c, '有待核准動作。未核准前不會自動繼續；拒絕不會擴張 Agent 權限。');
            api('permissions?session=' + encodeURIComponent(current().session)).then(j => {
                for (const p of (j.permissions || [])) {
                    const rowEl = el('div', undefined, 'list-row');
                    rowEl.append(el('div', (p.action || '動作') + ' · ' + ((p.resources || []).join(', ') || p.id || ''), 'item'));
                    const act = el('div', undefined, 'actions');
                    act.append(button('核准', () => replyPermission(current(), p, 'approve'), 'outline'));
                    act.append(button('拒絕', () => replyPermission(current(), p, 'deny'), 'outline'));
                    rowEl.append(act); c.append(rowEl);
                }
            }).catch(() => {});
        }
        if (busy)
            notice(c, current().state==='unknown'?'狀態待確認。可停止或重新查詢，無自動重送。':'任務處理中。可停止，無自動重送。');
        if (!live)
            notice(c, '目前為介面預覽。此處不會生成假 AI 回覆。');
        $('#view').scrollTop = $('#view').scrollHeight;
    }
}
else if (page === 'tasks') {
    title(c, 'TASKS', '任務紀錄', '查看工作狀態與已完成的成果。');
    for (const [i, cv] of convs.entries()) {
        row(c, cv.title, statusName(cv) + (routeName(cv) ? ' · ' + routeName(cv) : '') + (cv.awaitingPermission ? ' · 有待核准動作' : ''), button('開啟', async () => { if (busy)
            return; files = []; renderAttachments(); active = i; session = cv.session || ''; $('#prompt').value = ''; setIntent(cv.intent || 'chat'); show('chat'); if (live && session && !current().messages.length) { await resumeTask(current()); render(); } setBusy(false); }, 'outline'));
    }
    if (live)
        notice(c, '任務由本機 durable journal 讀取；重新整理或 Bridge 重啟後會重新對帳，不自動重送。');
}
else if (page === 'files') {
    title(c, 'WORKSPACE', '你的檔案', '本機選取與預覽，不會自動上傳。');
    c.append(button('＋ 加入檔案', () => $('#file').click(), 'outline'));
    if (!files.length)
        notice(c, '尚未加入檔案。圖片與文字可在裝置內預覽，PDF/Office 解析與 Runtime 附件傳輸留待後續整合。');
    for (const f of files) {
        row(c, f.name, `${Math.ceil(f.size / 1024)} KB · ${f.type || '檔案'}`, button('預覽', () => preview(f), 'outline'));
        if ((f.type.startsWith('text/') || /\.(md|txt|csv|json|log)$/i.test(f.name)) && f.size <= 8192)
            c.append(button('引用文字', async () => { let t; try { t=await f.text(); } catch (_e) { alert('無法讀取檔案'); return; } if(!files.includes(f)) return; if (!confirm('將此文件內容加入訊息？送出時會傳至所選 AI 服務。'))
                return; const next = $('#prompt').value + '\n\n[文件 ' + f.name + ']\n' + t; if (new TextEncoder().encode(next).length > 16000) {
                alert('文字超過本版限制');
                return;
            } $('#prompt').value = next; files = files.filter(x => x !== f); renderAttachments(); show('chat'); }, 'outline'));
        c.append(button('移除 ' + f.name, () => { files = files.filter(x => x !== f); render(); renderAttachments(); }));
    }
}
else if (page === 'tools') {
    title(c, 'COMMANDS', '工具與技能', '能力由 OpenCode 實際提供；已註冊不等於已授權。');
    // R34-07: the page reads the real runtime registry from the settings
    // snapshot. There is no static candidate list any more, and a failed read
    // is shown as a failure rather than as an empty success.
    const j = settingsState || {};
    const reg = j.registry_status || {};
    const label = { available: '已讀取', empty: '目錄為空', rejected: '讀取失敗', unknown: '未確認', not_probed: '未探測' };
    const pillCls = st => st === 'available' ? 'ok' : (st === 'rejected' ? 'warn' : 'muted');
    const section = (titleText, statusKey, items, idKey, nameKey, emptyText, rejectedText) => {
        const st = reg[statusKey] || 'not_probed';
        const head = el('div', undefined, 'list-row');
        head.append(el('div', titleText, 'item'));
        head.append(el('span', label[st] || '未確認', 'pill ' + pillCls(st)));
        c.append(head);
        if (st === 'rejected') { notice(c, rejectedText); return; }
        if (st === 'not_probed' || st === 'unknown') { notice(c, '尚未取得此目錄；請重新檢查 Runtime。'); return; }
        if (!Array.isArray(items) || !items.length) { notice(c, emptyText); return; }
        for (const it of items) {
            const name = it[nameKey] || it[idKey] || '';
            const sub = it.mode ? ('模式：' + it.mode) : (it[idKey] || '');
            row(c, name, sub, el('span', '已註冊', 'pill'));
        }
    };
    section('Agent', 'agents', j.agents, 'id', 'name',
        'Runtime 未回報任何 Agent。', '無法讀取 Agent 目錄；請確認 Runtime 認證後重新檢查。');
    section('Skill', 'skills', j.skills, 'id', 'name',
        'Runtime 未回報任何 Skill。', '無法讀取 Skill 目錄；這不代表沒有技能。');
    section('網路搜尋', 'websearch', j.websearch_providers, 'id', 'name',
        '尚未註冊網路搜尋提供者。', '無法讀取網路搜尋目錄。');
    notice(c, '已註冊或已讀取目錄不代表工具已獲授權或會執行成功；實際執行需經核准與成本政策檢查。');
    c.append(button('重新檢查 Runtime', async () => { await fetchProviderSettings(); render(); }, 'outline'));
}
else {
    // RG339-02: render() has no `j` parameter. The settings view binds the
    // last fetched settings snapshot explicitly so it can never ReferenceError.
    const j = settingsState || {};
    title(c, 'PREFERENCES', '設定', '連線、模型與裝置。');
    row(c, '外觀', '原生字體 · 低動效 · 深淺模式', button('切換', theme, 'outline'));
    row(c, 'AI 路由', live ? 'Runtime 目錄中零價格模型，預設自動選擇' : '尚未連接 Runtime', el('span', '自動', 'pill'));
    row(c, 'Provider 授權', providerLabel(j), button('連線詳情', openProviderSettings, 'outline'));
    if (live) {
        const technical = el('details', undefined, 'settings-group'); technical.append(el('summary', 'Runtime 技術詳情')); c.append(technical);
        row(technical, 'Runtime 版本', j.binary_version_observed || '未觀測', el('span', j.binary_version_observed ? 'observed' : 'not_measured', 'pill'));
        // F06/F12: row() takes (name, descriptionText, actionNode). Passing a
        // span as the description rendered "[object HTMLSpanElement]" in the
        // settings view; state now goes in the text slot and only the pill is
        // a node.
        const stateRow = (name, v, good, bad) => row(technical, name,
            typeof v === 'string' && v ? v : '未觀測',
            el('span', v === good ? '正常' : (v === bad ? '異常' : '未觀測'),
                'pill ' + (v === good ? 'ok' : (v === bad ? 'warn' : 'muted'))));
        stateRow('Bridge 程序', j.bridge_process_state, 'reachable', 'missing');
        stateRow('Bridge 端口', j.bridge_port_state, 'reachable', 'closed');
        stateRow('Bridge 認證', j.bridge_auth_state, 'reachable', 'rejected');
        stateRow('Runtime 程序', j.runtime_process_state, 'reachable', 'rejected');
        stateRow('Runtime 端口', j.runtime_port_state, 'reachable', 'rejected');
        stateRow('Runtime 認證', j.runtime_auth_state, 'reachable', 'rejected');
        stateRow('Journal', j.journal_state, 'ok', 'error');
        stateRow('Catalog', j.catalog_state, 'available', 'unavailable');
        row(technical, '合規模型', (Number.isFinite(j.eligible_model_count) ? j.eligible_model_count : 0) + ' 個',
            el('span', j.eligible_model_count > 0 ? '正常' : '未觀測', 'pill ' + (j.eligible_model_count > 0 ? 'ok' : 'muted')));
        row(technical, '可提交', readyFlag(j) ? '是' : '否',
            el('span', readyFlag(j) ? '正常' : '未就緒', 'pill ' + (readyFlag(j) ? 'ok' : 'warn')));
        if (j.last_error_code) row(technical, '最後錯誤', j.last_error_code + ' · ' + j.last_error_stage, el('span', '異常', 'pill warn'));
        if (j.last_probe_at) row(technical, '最後探測', j.last_probe_at, el('span', '已探測', 'pill muted'));
        row(c, '診斷匯出', '下載脫敏 ZIP (建置身分、catalog、health、request trace)', button('匯出 ZIP', () => { window.location.href = '/pocket/diagnostics'; }, 'outline'));
        row(c, '複製摘要', '複製脫敏後的診斷摘要到剪貼簿', button('複製', async () => {
            const summary = 'OpenPocket 診斷摘要\n' +
                'Catalog: ' + j.catalog_state + ' (' + j.catalog_model_count + ' 個模型, 合規 ' + j.eligible_model_count + ' 個)\n' +
                'Runtime: ' + j.runtime_auth_state + ' / ' + j.runtime_port_state + '\n' +
                'Bridge: ' + j.bridge_process_state + ' / ' + j.bridge_port_state + '\n' +
                'Journal: ' + j.journal_state + '\n' +
                '可提交: ' + j.ready_for_submission + '\n' +
                '最後錯誤: ' + (j.last_error_code || '-') + ' · ' + (j.last_error_stage || '-') + '\n' +
                '最後探測: ' + (j.last_probe_at || '-');
            try {
                await navigator.clipboard.writeText(summary);
                alert('診斷摘要已複製到剪貼簿');
            } catch (e) {
                alert('複製失敗: ' + e.message);
            }
        }, 'outline'));
    }

    row(c, '資料儲存', live ? '任務與受理身分保存於本機 durable journal；附件只存在記憶體' : '預覽對話保存在此瀏覽器；附件只存在記憶體');
    notice(c, '本機 Runtime 認證與上游模型授權是獨立狀態。模型目錄可讀不代表推論成功。');
    const dlg = document.createElement('dialog'); dlg.id = 'provider-settings'; c.append(dlg);
    c.append(button('清除本機預覽紀錄', () => { if (!live && confirm('清除本機預覽對話？')) {
        convs = [{ title: '新任務', messages: [] }];
        active = 0;
        files = []; renderAttachments(); $('#prompt').value = ''; setIntent('chat'); setBusy(false);
        save('pocket-r1-conversations', convs);
        updateRecent();
        render();
    } }, 'outline'));
} }
function renderAttachments() { let c = $('#attachments'); c.replaceChildren(); for (const f of files)
    c.append(button(f.name + ' ×', () => { files = files.filter(x => x !== f); renderAttachments(); if (page === 'files')
        render(); }, 'pill')); }
// F06: readiness is a STRICT boolean contract. Only a literal JSON `true`
// enables submission. A string ("false"), a number, a missing field or a
// malformed body all fail closed: a runtime that reports something we do not
// understand must never be treated as submit-ready.
function readyFlag(j) { return j !== null && typeof j === 'object' && j.ready_for_submission === true; }
function readinessText(j) {
    if (!j || typeof j !== 'object') return 'Runtime 健康狀態無法解析';
    if (j.ready_for_submission === true) return '';
    const why = j.catalog_state === 'not_probed' ? 'Runtime 未連接或未認證'
        : j.catalog_state === 'empty' ? '無合規模型可用'
            : j.eligible_model_count === 0 ? '無合規模型可發送'
                : j.runtime_auth_state === 'rejected' ? 'Runtime 認證被拒絕'
                    : j.runtime_auth_state === 'timeout' ? 'Runtime 認證逾時'
                        : 'Runtime 尚未就緒';
    // A non-boolean readiness field is itself a defect worth surfacing.
    return j.ready_for_submission === undefined ? why + '（未回報可提交狀態）'
        : typeof j.ready_for_submission !== 'boolean' ? why + '（可提交狀態格式錯誤）'
            : why;
}
let healthAbort = null, healthGen = 0;
// One health read. Returns true when the snapshot was applied, false when it
// was superseded by a newer generation or cancelled by page teardown.
async function readHealth(gen) {
    if (healthAbort) healthAbort.abort();
    const controller = new AbortController();
    healthAbort = controller;
    const timer = setTimeout(() => controller.abort(), 8000);
    try {
        const r = await fetch('/pocket/settings', { signal: controller.signal, cache: 'no-store' });
        const j = await r.json();
        if (gen !== healthGen) return false;
        if (!r.ok) throw new Error((j && j.error) || ('HTTP ' + r.status));
        settingsState = j;
        providerConfigured = j.provider_authorization_state === 'authorized' || j.provider_authorized === 'authorized';
        readyForSubmission = readyFlag(j);
        readinessReason = readinessText(j);
        renderProviderSettings(j);
        syncSendState();
        if (page === 'settings') render();
        return true;
    } catch (e) {
        if (gen !== healthGen) return false;
        // Never keep a stale "ready" state after a failed or cancelled read.
        providerConfigured = false;
        readyForSubmission = false;
        readinessReason = e && e.name === 'AbortError' ? 'Runtime 健康檢查逾時' : '無法讀取 Runtime 健康狀態';
        syncSendState();
        return false;
    } finally {
        clearTimeout(timer);
        if (healthAbort === controller) healthAbort = null;
    }
}
// Explicit recheck: user-visible retry and the post-turn refresh path.
async function fetchProviderSettings() {
    healthGen++;
    return readHealth(healthGen);
}
// Bounded startup probing: a cold runtime answers "not ready" for a while and
// then becomes ready. Probe a few times with backoff, then stop. No permanent
// polling — an exhausted window leaves the send gate closed and the retry
// affordance visible.
const STARTUP_PROBE_DELAYS = [0, 1500, 3000, 5000, 8000];
let probeTimer = null, probeGen = 0;
function cancelStartupProbes() {
    probeGen++;
    if (probeTimer) { clearTimeout(probeTimer); probeTimer = null; }
    if (healthAbort) { healthAbort.abort(); healthAbort = null; }
}
async function startupProbes() {
    const myGen = ++probeGen;
    for (let i = 0; i < STARTUP_PROBE_DELAYS.length; i++) {
        if (i) {
            await new Promise(res => { probeTimer = setTimeout(res, STARTUP_PROBE_DELAYS[i]); });
            probeTimer = null;
        }
        if (myGen !== probeGen) return; // cancelled by teardown or an explicit recheck
        await readHealth(++healthGen);
        if (readyForSubmission || myGen !== probeGen) return;
    }
}
async function apiPostForm(path, body) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 30000);
    try {
        let r = await fetch('/pocket/' + path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body), signal: controller.signal });
        let j = await r.json();
        clearTimeout(timer);
        if (!r.ok) throw new Error((j && j.error) || ('HTTP ' + r.status));
        return j;
    } catch (_e) {
        clearTimeout(timer);
        throw _e;
    }
}
async function apiDelete(path) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), 30000);
    try {
        let r = await fetch('/pocket/' + path, { method: 'DELETE', signal: controller.signal });
        let j = await r.json();
        clearTimeout(timer);
        if (!r.ok) throw new Error((j && j.error) || ('HTTP ' + r.status));
        return j;
    } catch (_e) {
        clearTimeout(timer);
        throw _e;
    }
}
async function fetchProviders() { try {
    const j = await api('providers');
    return (j && j.providers) || [];
} catch (_e) { return []; } }
async function fetchProviderModels(id) {
    const j = await api('providers/' + id + '/models');
    return (j && j.models) || [];
}
function renderProviderSettings(j) { const d = $('#provider-settings'); if (!d) return; d.replaceChildren(); if (!j) { d.append(el('p', '無法讀取 Provider 狀態。', 'muted')); return; }
    const runtimeConfigured = j.runtime_auth_state === 'reachable';
    d.append(el('h3', 'Runtime 授權', 'dialog-title'));
    const statusRow = el('div', undefined, 'list-row');
    statusRow.append(el('div', '本機 Runtime', 'item'));
    statusRow.append(el('div', runtimeConfigured ? '本機 Runtime 已認證。' : '本機 Runtime 未認證。' + (readinessReason ? ' · ' + readinessReason : ' 本版僅供本機預覽，不會發送模型請求。'), runtimeConfigured ? 'ok' : 'muted'));
    d.append(statusRow);
    const rows = [];
    if (j.runtime_auth_state === 'reachable') { rows.push(['Runtime 連接：已通過','ok']); } else if (j.runtime_auth_state === 'rejected') { rows.push(['Runtime 認證：被拒絕','muted']); } else { rows.push(['Runtime 連接：未測試','muted']); }
    rows.push(['Provider 授權：' + providerLabel(j), 'muted']);
    if (j.catalog_available) { rows.push(['模型目錄：可用（' + (j.catalog_model_count || 0) + ' 個模型）','ok']); } else { rows.push(['模型目錄：不可用','muted']); }
    rows.push(['提交能力：' + (readyFlag(j) ? '可提交（未必可生成）' : '不可提交（' + readinessReason + ')'), readyFlag(j) ? 'ok' : 'muted']);
    rows.push(['模型推論：' + (j.model_turn_verified === true ? '已觀測成功' : '尚未驗證'), j.model_turn_verified === true ? 'ok' : 'muted']);
    if (j.credential_migration === 'failed') { rows.push(['舊憑證遷移：失敗（Provider 資料已停用）','muted']); } else if (j.credential_migration === 'complete') { rows.push(['舊憑證遷移：已清除','ok']); }
    if (j.runtime_status_detail) { d.append(el('p', 'Runtime 狀態：' + j.runtime_status_detail, 'muted')); }
    if (j.credential_migration_detail) { d.append(el('p', '遷移狀態：' + j.credential_migration_detail, 'muted')); }
    rows.forEach(([label, cls]) => {
        const row = el('div', undefined, 'list-row');
        row.append(el('div', label, 'item'));
        row.append(el('div', cls, cls === 'ok' ? 'ok' : 'notice'));
        d.append(row);
    });
    d.append(el('hr', undefined, 'dialog-sep'));
    d.append(el('h4', '提供者授權', 'dialog-subtitle'));
    d.append(el('p', 'OpenCode 是唯一提供者與代理來源；任意 BYOK 端點註冊已停用。', 'muted'));
    d.append(el('hr', undefined, 'dialog-sep'));
    // R34-03: real native device-authorization controls. Every control maps to a
    // bridge endpoint that relays the pinned runtime's OAuth integration; the
    // credential itself never leaves the runtime's private HOME.
    d.append(el('p', '匿名免費模式無需登入；需要授權時使用 OpenCode 原生裝置登入。登入成功與推論成功分開表示。', 'muted'));
    if (oauthAttempt) {
        d.append(el('p', '登入進行中：' + (oauthStatus || 'pending') + (oauthURL ? ' · ' + oauthURL : ''), 'muted'));
        if (oauthInstructions) d.append(el('p', oauthInstructions, 'muted'));
        const rowEl = el('div', undefined, 'actions');
        rowEl.append(button('複製登入網址', async () => {
            try { await navigator.clipboard.writeText(oauthURL); alert('已複製登入網址，請在系統瀏覽器開啟並完成授權'); }
            catch (e) { alert('複製失敗：' + e.message); }
        }, 'outline'));
        rowEl.append(button('我已完成授權', () => completeOAuth(), 'outline'));
        rowEl.append(button('取消登入', () => cancelOAuth(), 'outline'));
        d.append(rowEl);
    } else {
        d.append(button('登入 OpenCode', () => startOAuth(), 'outline'));
    }
    d.append(button('重新整理模型', async () => { await fetchProviderSettings(); renderProviderSettings(settingsState); }, 'outline'));
    d.append(button('關閉', () => d.close(), 'outline')); }
// R34-03 OAuth client state. One attempt at a time; polling stops on a
// terminal status or when the dialog closes.
let oauthAttempt = '', oauthStatus = '', oauthURL = '', oauthInstructions = '', oauthTimer = null;
function oauthStop() { if (oauthTimer) { clearInterval(oauthTimer); oauthTimer = null; } }
async function startOAuth() {
    try {
        const j = await apiPostForm('provider/opencode/connect', { methodID: 'device' });
        oauthAttempt = j.attemptID || ''; oauthStatus = 'pending';
        oauthURL = j.url || ''; oauthInstructions = j.instructions || '';
        renderProviderSettings(settingsState);
        oauthStop();
        oauthTimer = setInterval(async () => {
            if (!oauthAttempt) { oauthStop(); return; }
            try {
                const st = await api('provider/opencode/connect/status?attemptID=' + encodeURIComponent(oauthAttempt));
                oauthStatus = st.status || 'unknown';
                if (['complete', 'failed', 'expired', 'cancelled'].includes(oauthStatus)) {
                    oauthStop();
                    if (oauthStatus === 'complete') await fetchProviderSettings();
                }
                renderProviderSettings(settingsState);
            } catch (_e) { oauthStop(); }
        }, 3000);
    } catch (e) { alert('無法開始登入：' + e.message); }
}
async function completeOAuth() {
    if (!oauthAttempt) return;
    try {
        const j = await apiPostForm('provider/opencode/connect/complete', { attemptID: oauthAttempt });
        oauthStatus = j.status || 'complete';
        oauthStop();
        await fetchProviderSettings();
        renderProviderSettings(settingsState);
        alert('授權結果：' + oauthStatus + '（登入成功不等於推論已驗證）');
        if (['complete', 'failed', 'expired'].includes(oauthStatus)) { oauthAttempt = ''; oauthURL = ''; oauthInstructions = ''; }
        renderProviderSettings(settingsState);
    } catch (e) { alert('完成授權失敗：' + e.message); }
}
async function cancelOAuth() {
    if (!oauthAttempt) return;
    try { await apiPostForm('provider/opencode/connect/cancel', { attemptID: oauthAttempt }); } catch (_e) { }
    oauthStop();
    oauthAttempt = ''; oauthStatus = ''; oauthURL = ''; oauthInstructions = '';
    renderProviderSettings(settingsState);
}
async function openProviderSettings() { if (page !== 'settings') show('settings'); await fetchProviderSettings(); renderProviderSettings(settingsState); const dlg = $('#provider-settings'); if (dlg && !dlg.open) dlg.showModal(); }
document.addEventListener('close', (e) => { if (e.target && e.target.id === 'provider-settings') oauthStop(); }, true);
async function preview(f) { const version=++previewVersion; $('#preview-title').textContent = f.name; let b = $('#preview-body'); b.replaceChildren(); if (previewURL)
    URL.revokeObjectURL(previewURL); previewURL = undefined; if (!$('#preview').open) $('#preview').showModal(); if (/^image\/(png|jpeg|gif|webp|bmp)$/.test(f.type) && f.size <= 20 * 1024 * 1024) {
    previewURL = URL.createObjectURL(f);
    let img = el('img');
    img.src = previewURL;
    img.alt = f.name;
    b.append(img);
}
else if ((f.type.startsWith('text/') || /\.(md|txt|csv|json|log)$/i.test(f.name)) && f.size <= 1024 * 1024) {
    try { const text=await f.text(); if(version===previewVersion && $('#preview').open) b.append(el('pre',text)); } catch (_e) {if(version===previewVersion && $('#preview').open) b.append(el('p','無法讀取檔案。','muted'));}
}
else
    b.append(el('p', '此格式尚未內建預覽，原檔未上傳。', 'muted')); }
function theme() { const d = document.documentElement; d.dataset.theme = d.dataset.theme === 'dark' ? 'light' : 'dark'; save('pocket-theme', d.dataset.theme); }
function makeNew() { if (busy || !ready)
    return; if (current().state === 'unknown' && !confirm('上一項任務可能仍在 Runtime 執行。先在 Runtime 確認，再建立新任務。確定建立？'))
    return; session = ''; files = []; renderAttachments(); convs.unshift({ title: '新任務', messages: [] }); convs = convs.slice(0, 50); active = 0; setIntent('chat'); updateRecent(); show('chat'); $('#prompt').value = ''; setBusy(false); $('#prompt').focus(); }
function persist() { if (!live) {
    convs = convs.slice(0, 50);
    for (const cv of convs)
        cv.messages = cv.messages.slice(-100);
    save('pocket-r1-conversations', convs);
} updateRecent(); }
async function api(path, body) { const controller = new AbortController(); const timer = setTimeout(() => controller.abort(), 30000); try {
    let r = await fetch('/pocket/' + path, { ...(body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }), signal: controller.signal });
    let j = await r.json();
    if (!r.ok) {
        let e = new Error(j.error || 'Runtime error');
        e.session = j.session;
        e.status = r.status;
        throw e;
    }
    return j;
}
finally {
    clearTimeout(timer);
} }
// RG339-01: the send gate must be recomputed from the CURRENT readiness
// snapshot, not only when busy flips. fetchProviderSettings calls this after
// every health refresh so a ready runtime actually enables #send.
function routeName(cv) { return cv?.providerID && cv?.modelID ? cv.providerID + '/' + cv.modelID : ''; }
// R34-ROUTE: an explicit choice is canonical providerID/modelID from the
// backend's eligible list. "Auto" is the empty value. The UI never grants
// authority — the bridge revalidates every requested model before routing.
function requestedModel() { const s = $('#model-select'); return s ? s.value : ''; }
function refreshModelOptions() {
    const s = $('#model-select'); if (!s) return;
    const chosen = s.value;
    const keys = Array.isArray(settingsState?.eligible_models) ? settingsState.eligible_models : [];
    s.replaceChildren();
    s.append(el('option', '自動選擇模型', undefined, { value: '' }));
    for (const k of keys) s.append(el('option', k, undefined, { value: k }));
    s.value = keys.includes(chosen) ? chosen : '';
    const cv = current();
    if (cv && cv.requestedModel && keys.includes(cv.requestedModel)) s.value = cv.requestedModel;
}
function providerLabel(j) { const v = j?.provider_authorization_state || j?.provider_authorized; return ({authorized:'已授權（仍需推論驗證）',anonymous:'匿名免費模式（仍需推論驗證）',needs_auth:'需要登入',rejected:'授權被拒絕',not_connected:'未連接'})[v] || '尚未確認'; }
function syncSendState() {
    refreshModelOptions();
    const route = routeName(current());
    $('#route-label').textContent = route || '自動選擇模型';
    $('#connection-label').textContent = route ? route + (current().agentID ? ' · ' + current().agentID : '') + ' · ' + statusName(current()) : (live ? providerLabel(settingsState) : 'Runtime 尚未連接');
    const blocked = !readyForSubmission;
    // A nonterminal request stays unsendable even after the local busy flag is
    // released by the observation cap; otherwise the same turn could be
    // submitted twice while the runtime is still working on it.
    const nonterminal = !terminalStates.includes(current().state) && !!current().requestID && !!current().session;
    $('#send').disabled = busy || blocked || current().state === 'unknown' || nonterminal;
    $('#send').title = blocked && !busy ? (readinessReason || 'Runtime 尚未就緒') : (nonterminal ? '此任務尚未終止，請先對帳或停止' : '');
    $('#new').disabled = busy || !ready;
    // Stop is available for a known active request regardless of polling busy,
    // but never for a terminal one.
    $('#stop').hidden = !live || !current().session || terminalStates.includes(current().state) || !current().requestID;
    $('#footnote').textContent = live
        ? (busy ? 'Runtime 工作中 · 不自動重送'
            : (readyForSubmission ? 'OpenCode Runtime · 自動路由 · 可提交'
                : 'OpenCode Runtime · 不可提交：' + readinessReason + ' · 點此重新檢查'))
        : '預覽模式 · 尚未連接 AI Runtime';
    // Visible recovery affordance: an un-ready live runtime can always be
    // re-checked on demand, without reloading the page.
    const retryable = live && !busy && !readyForSubmission;
    $('#footnote').dataset.retry = retryable ? '1' : '';
    $('#footnote').style.cursor = retryable ? 'pointer' : '';
}
function setBusy(v) { busy = v; if (!v)
    $('#resume').hidden = true; syncSendState(); }
function applyState(cv, j) { const t = j.task || {}; let s = t.state || j.state || ''; cv.providerID = t.providerID || j.providerID || cv.providerID || ''; cv.modelID = t.modelID || j.modelID || cv.modelID || ''; cv.agentID = t.agentID || j.agentID || cv.agentID || '';  if (s === 'succeeded') s = 'done'; if (!s) s = 'unknown'; cv.state = s; cv.outcome = j.outcome || t.outcome || ''; cv.taskID = t.taskID || cv.taskID; cv.requestID = t.requestID || cv.requestID; cv.turn = t.turn || cv.turn || 1; cv.turns = Math.max(cv.turns || 0, cv.turn); cv.awaitingPermission = s === 'awaiting_permission'; }
// R34-06 F06D: one watcher identity for the active view. Every scheduled poll
// carries the generation it was created under; a reply whose generation,
// session or requestID no longer match is discarded instead of mutating a
// conversation the user has since navigated away from.
const POLL_INTERVAL = 1200, POLL_FAIL_INTERVAL = 3500, POLL_MAX_FAILURES = 5;
const WAIT_HINT_MS = 45000, OBSERVE_CAP_MS = 120000;
let pollGen = 0, pollTimer = null, pollStartedAt = 0, waitHintShown = false;
function cancelPoll() {
    pollGen++;
    if (pollTimer) { clearTimeout(pollTimer); pollTimer = null; }
}
function pollIdentity(cv) { return { gen: pollGen, cv, session: cv.session || '', requestID: cv.requestID || '' }; }
function identityCurrent(id) {
    return id.gen === pollGen && current() === id.cv &&
        (id.cv.session || '') === id.session && (id.cv.requestID || '') === id.requestID;
}
function schedulePoll(id, delay) {
    if (pollTimer) clearTimeout(pollTimer);
    const gen = id.gen;
    pollTimer = setTimeout(() => {
        pollTimer = null;
        if (gen !== pollGen) return;
        poll();
    }, delay);
}
async function resumeTask(cv) { if (!cv.session) return cv; try {
    const r = await api('resume', { session: cv.session, taskID: cv.taskID, requestID: cv.requestID });
    cv.taskID = r.taskID || cv.taskID; cv.requestID = r.requestID || cv.requestID; cv.turn = r.turn || cv.turn; cv.state = r.state === 'succeeded' ? 'done' : (r.state || cv.state);
    const j = await api('messages?session=' + encodeURIComponent(cv.session));
    cv.messages = j.messages.filter(x => x.type === 'user' || x.type === 'assistant').filter(x => x.text);
    for (const x of j.messages) if (x.type === 'assistant' && x.error) cv.messages.push({ type: 'notice', text: 'Runtime 錯誤：' + x.error });
    applyState(cv, j);
} catch (e) { cv.state = 'unknown'; cv.messages.push({ type: 'notice', text: '對帳失敗：' + e.message + '。未重送任務。' }); } return cv; }
async function replyPermission(cv, p, decision) { const sid = cv.session; try {
    const r = await api('permission/reply', { session: sid, requestID: p.id, decision });
    cv.state = r.state === 'succeeded' ? 'done' : (r.state || cv.state);
    await resumeTask(cv);
    if (cv === current() && ['running', 'admitted', 'queued', 'prepared', 'submitting', 'awaiting_permission'].includes(cv.state)) {
        session = sid; setBusy(true); startPoll();
    }
} catch (e) { cv.state = 'unknown'; cv.messages.push({ type: 'notice', text: '權限回覆結果待確認：' + e.message + '。未重送任務。' }); }
if (page === 'chat' || page === 'tasks') render(); }
function startPoll() {
    cancelPoll();
    const cv = current();
    if (!cv.session) return;
    pollStartedAt = Date.now(); waitHintShown = false; pollFailures = 0;
    poll();
}
async function poll() {
    const id = pollIdentity(current());
    if (!id.session || !busy) return;
    let j;
    try {
        j = await api('messages?session=' + encodeURIComponent(id.session));
    } catch (e) {
        if (!identityCurrent(id)) return;
        pollFailures++;
        current().state = 'unknown';
        const msg = { type: 'notice', text: '讀取狀態失敗：' + e.message + '。未重送任務。' };
        if (current().messages.at(-1)?.type === 'notice')
            current().messages[current().messages.length - 1] = msg;
        else
            current().messages.push(msg);
        if (page === 'chat' || page === 'tasks') render();
        if (pollFailures < POLL_MAX_FAILURES) { schedulePoll(id, POLL_FAIL_INTERVAL); return; }
        // Observation budget exhausted: stop automatic polling, release the
        // local busy flag, but keep the request active and reconcilable.
        setBusy(false);
        $('#footnote').textContent = '狀態待確認 · 不自動重送';
        $('#resume').hidden = false;
        return;
    }
    if (!identityCurrent(id)) return; // stale reply from a superseded view
    pollFailures = 0;
    current().messages = j.messages.filter(x => x.type === 'user' || x.type === 'assistant').filter(x => x.text);
    for (const x of j.messages) if (x.type === 'assistant' && x.error) current().messages.push({ type: 'notice', text: 'Runtime 錯誤：' + x.error });
    applyState(current(), j);
    // Outcome comes from the backend request result only; an unrelated trailing
    // idle must never be read as this request's outcome.
    if (!j.pending && current().outcome && current().outcome !== 'succeeded')
        current().messages.push({ type: 'notice', text: 'Runtime 結束：' + current().outcome });
    setBusy(j.pending);
    if (page === 'chat' || page === 'tasks') render();
    if (!j.pending) { cancelPoll(); return; }
    const elapsed = Date.now() - pollStartedAt;
    if (!waitHintShown && elapsed >= WAIT_HINT_MS) {
        waitHintShown = true;
        $('#footnote').textContent = '仍在等待模型回應 · 可停止或稍後重新對帳';
    }
    if (elapsed >= OBSERVE_CAP_MS) {
        // The UI observation window closed. This is not proof the runtime died.
        setBusy(false);
        $('#footnote').textContent = '狀態待確認 · 可重新查詢或停止';
        $('#resume').hidden = false;
        return;
    }
    schedulePoll(id, POLL_INTERVAL);
}
$('#form').addEventListener('submit', async (e) => { e.preventDefault(); const text = $('#prompt').value.trim(); if (!text || busy || !readyForSubmission || current().state === 'unknown')
    return; if (new TextEncoder().encode(text).length > 16000) {
    alert('訊息超過 16000 bytes，請縮短');
    return;
} if (live && files.length) {
    convs[active].messages.push({ type: 'notice', text: '附件僅供本機預覽。請使用「引用文字」明確加入文字內容，移除附件後再傳送。' });
    render();
    return;
} if (convs[active].title === '新任務')
    convs[active].title = text.slice(0, 32); if (live && (terminalStates.includes(current().state) || !current().requestID)) { current().requestID = uid('req'); current().turn = (current().turns || current().turn || 0) + 1; if (!current().taskID) taskID(current()); } current().state = live ? 'queued' : 'preview'; convs[active].messages.push({ type: 'user', text }); $('#prompt').value = ''; persist(); render(); if (!live)
    return; pollFailures = 0; setBusy(true); try {
    const requested = requestedModel();
    current().requestedModel = requested;
    let j = await api('send', { text, session, intent, clientRequestID: requestID(current()), taskID: taskID(current()), turn: current().turn || 1, requestedModel: requested });
    session = j.session || session; current().session = session; current().taskID = j.taskID || current().taskID; current().requestID = j.requestID || current().requestID; current().turn = j.turn || current().turn;
    applyState(current(), j);
    startPoll();
}
catch (err) {
    convs[active].messages.push({ type: 'notice', text: err.message });
    if (err.session) {
        session = err.session;
        startPoll();
    }
    else {
        current().state = (!err.status || err.status === 502) ? 'unknown' : 'failed';
        if (current().state === 'unknown')
            current().messages.push({ type: 'notice', text: '送出結果不明。請先在 Runtime 確認，勿重送。' });
        setBusy(false);
    }
    render();
} });
// R34-06: resume reconciles exactly once using the SAME request identity, then
// restarts a single watcher only if the backend still reports it pending.
$('#resume').onclick = async () => {
    $('#resume').hidden = true;
    cancelPoll();
    const cv = current();
    try {
        await resumeTask(cv);
        render();
        if (!terminalStates.includes(cv.state) && cv.session) { setBusy(true); startPoll(); }
        else { setBusy(false); }
    } catch (e) {
        cv.messages.push({ type: 'notice', text: '重新對帳失敗：' + e.message + '。未重送任務。' });
        render();
    }
};
$('#stop').onclick = async () => {
    const cv = current();
    if (!cv.session) return;
    const btn = $('#stop');
    if (btn.disabled) return;
    btn.disabled = true;
    try {
        // Always send the current request identity so a stale turn cannot be
        // interrupted and a terminal one is answered from the journal.
        const r = await api('stop', { session: cv.session, requestID: cv.requestID });
        if (r.reused) {
            $('#footnote').textContent = '停止已在處理或已終止 · 請重新對帳';
        } else if (r.interrupted === false) {
            // interrupted=false means no active process was cancelled; it is not
            // proof the task stopped.
            $('#footnote').textContent = '已送出停止請求 · 尚待終止證據';
        } else {
            $('#footnote').textContent = '已請求停止，等待 Runtime 回報';
        }
        cv.state = 'stop_requested';
        syncSendState();
        render();
        setBusy(true); startPoll();
    } catch (e) {
        $('#footnote').textContent = e.message;
    } finally {
        btn.disabled = false;
    }
};
$('#attach').onclick = () => $('#file').click();
$('#file').onchange = e => { const next = [...files, ...e.target.files]; if (next.length > 20 || next.reduce((n, f) => n + f.size, 0) > 64 * 1024 * 1024) {
    alert('最多 20 個檔案、共 64 MiB');
    e.target.value = '';
    return;
} files = next; e.target.value = ''; renderAttachments(); if (page === 'files')
    render(); };
$('#close-preview').onclick = () => $('#preview').close();
$('#preview').addEventListener('close', () => { previewVersion++; $('#preview-body').replaceChildren(); if (previewURL)
    URL.revokeObjectURL(previewURL); previewURL = undefined; });
$('#new').onclick = makeNew;
$('#menu').onclick = () => $('#rail').classList.toggle('open');
$('#theme').onclick = theme;
$('#connection').onclick = openProviderSettings;
document.querySelectorAll('[data-page]').forEach(b => b.onclick = () => show(b.dataset.page));
const commands = [['新任務', makeNew], ['對話', () => show('chat')], ['任務紀錄', () => show('tasks')], ['工作區', () => show('files')], ['工具與技能', () => show('tools')], ['設定', () => show('settings')], ['切換外觀', theme], ['加入檔案', () => $('#file').click()]];
function fillCommands() { const f = $('#filter').value.toLowerCase(); $('#command-items').replaceChildren(...commands.filter(x => x[0].toLowerCase().includes(f)).map(([n, fn]) => button(n, () => { $('#commands').close(); fn(); }))); }
function palette() { if ($('#commands').open)
    return; $('#filter').value = ''; fillCommands(); $('#commands').showModal(); $('#filter').focus(); }
$('#palette').onclick = palette;
$('#close-command').onclick = () => $('#commands').close();
$('#filter').oninput = fillCommands;
document.addEventListener('keydown', e => { if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault();
    palette();
} if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'n') {
    e.preventDefault();
    makeNew();
} });
$('#prompt').addEventListener('keydown', e => { if ((e.metaKey || e.ctrlKey) && e.key === 'Enter' && !e.isComposing) {
    e.preventDefault();
    $('#form').requestSubmit();
} });
document.documentElement.dataset.theme = read('pocket-theme', matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light');
setIntent(current().intent || 'chat');
updateRecent();
render();
setBusy(false);
$('#footnote').addEventListener('click', () => { if ($('#footnote').dataset.retry !== '1') return; cancelStartupProbes(); fetchProviderSettings(); });
window.addEventListener('pagehide', () => { cancelStartupProbes(); cancelPoll(); });
document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'hidden') { cancelStartupProbes(); cancelPoll(); return; }
    // Foreground: reconcile once, then restart a single watcher only when the
    // backend still says this request is pending. Never resend the prompt.
    const cv = current();
    if (live && cv.session && !terminalStates.includes(cv.state)) {
        resumeTask(cv).then(() => {
            render();
            if (!terminalStates.includes(cv.state)) { setBusy(true); startPoll(); }
            else setBusy(false);
        });
    }
});
api('status').then(async j => { live = j.live; if (live) {
    try {
        const t = await api('tasks');
        convs = (t.tasks || []).map(x => ({ title: x.taskID.slice(0, 32), messages: [], state: x.state === 'succeeded' ? 'done' : x.state, outcome: x.outcome || '', taskID: x.taskID, requestID: x.requestID || '', session: x.session || '', turn: x.turn || 1, turns: x.turns || x.turn || 1, providerID: x.providerID || '', modelID: x.modelID || '', awaitingPermission: !!x.awaitingPermission }));
        active = 0;
        for (const cv of convs) if (cv.session && !['succeeded', 'failed', 'interrupted', 'done'].includes(cv.state)) await resumeTask(cv);
        if (!convs.length) convs = [{ title: '新任務', messages: [] }];
    }
    catch (e) { convs = [{ title: '新任務', messages: [] }]; }
    setIntent('chat');
    updateRecent();
    render();
} $('#runtime-label').textContent = live ? 'Runtime 已設定' : '介面預覽'; ready = true; setBusy(false); await startupProbes(); }).catch(() => { ready = true; setBusy(false); $('#footnote').textContent = '無法連接服務 · 僅本機預覽'; });
