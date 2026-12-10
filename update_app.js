const fs = require('fs');
let content = fs.readFileSync('/Users/huang/Desktop/OpenPocket/web/app.js', 'utf8');

// Change 1: Add readinessReason variable
content = content.replace(
  'let page = \'chat\', intent = \'chat\', live = false, busy = false, ready = false, pollFailures = 0, session = \'\', files = [], active = 0, convs = read(\'pocket-r1-conversations\', []), previewURL, previewVersion = 0, providerConfigured = false;',
  'let page = \'chat\', intent = \'chat\', live = false, busy = false, ready = false, readyForSubmission = false, readinessReason = \'\', pollFailures = 0, session = \'\', files = [], active = 0, convs = read(\'pocket-r1-conversations\', []), previewURL, previewVersion = 0, providerConfigured = false;'
);

// Change 2: Update fetchProviderSettings
content = content.replace(
  '        providerConfigured = !!j.runtime_configured;',
  '        providerConfigured = j.runtime_auth_state === \'reachable\'; readyForSubmission = !!j.ready_for_submission; readinessReason = j.ready_for_submission ? \'\' : (j.catalog_state === \'not_probed\' ? \'Runtime 未連接或未認證\' : j.catalog_state === \'empty\' ? \'無合規模型可用\' : j.eligible_model_count === 0 ? \'無合規模型可發送\' : j.runtime_auth_state === \'rejected\' ? \'Runtime 認證被拒絕\' : \'Runtime 尚未就緒\');'
);

// Change 3: Update renderProviderSettings
content = content.replace(
  '    const runtimeConfigured = !!j.runtime_configured;',
  '    const runtimeConfigured = j.runtime_auth_state === \'reachable\';'
);

content = content.replace(
  "    statusRow.append(el('div', runtimeConfigured ? '本機 Runtime 已配置。' : '本機 Runtime 未配置。本版僅供本機預覽，不會發送模型請求。', runtimeConfigured ? 'ok' : 'muted'));",
  "    statusRow.append(el('div', runtimeConfigured ? '本機 Runtime 已認證。' : '本機 Runtime 未認證。' + (readinessReason ? ' · ' + readinessReason : ' 本版僅供本機預覽，不會發送模型請求。'), runtimeConfigured ? 'ok' : 'muted'));"
);

content = content.replace(
  '    if (j.runtime_authenticated) { rows.push([\'Runtime 認證：已通過\',\'ok\']); } else { rows.push([\'Runtime 認證：未通過\',\'muted\']); }',
  '    if (j.runtime_auth_state === \'reachable\') { rows.push([\'Runtime 連接：已通過\',\'ok\']); } else if (j.runtime_auth_state === \'rejected\') { rows.push([\'Runtime 認證：被拒絕\',\'muted\']); } else { rows.push([\'Runtime 連接：未測試\',\'muted\']); }'
);

content = content.replace(
  '    if (j.provider_authorized) { rows.push([\'Provider 授權：已授權\',\'ok\']); } else { rows.push([\'Provider 授權：未授權（僅 OpenCode Runtime）\',\'muted\']); }',
  '    rows.push([\'Provider 授權：未授權（僅 OpenCode Runtime，任意 BYOK 已停用\',\'muted\']);'
);

content = content.replace(
  '    if (j.catalog_available) { rows.push([\'模型目錄：可用（\' + (j.catalog_model_count || 0) + \' 個模型\') ,\'ok\']); } else { rows.push([\'模型目錄：不可用\',\'muted\']); }',
  '    if (j.catalog_state === \'available\') { rows.push([\'模型目錄：可用（\' + (j.catalog_model_count || 0) + \' 個模型，合規 \' + (j.eligible_model_count || 0) + \' 個\') ,\'ok\']); } else if (j.catalog_state === \'empty\') { rows.push([\'模型目錄：空（0 個模型）\',\'muted\']); } else { rows.push([\'模型目錄：未測試\',\'muted\']); }'
);

content = content.replace(
  '    if (j.model_turn_verified) { rows.push([\'模型 Turn：已驗證\',\'ok\']); } else { rows.push([\'模型 Turn：未驗證\',\'muted\']); }',
  '    rows.push([\'模型 Turn：\' + (j.ready_for_submission ? \'可提交\' : \'不可提交（\' + readinessReason + \')\') + \'\', j.ready_for_submission ? \'ok\' : \'muted\']);'
);

// Change 5: Update setBusy
content = content.replace(
  "$('#send').disabled = v || !ready || current().state === 'unknown';",
  "$('#send').disabled = v || !readyForSubmission || current().state === 'unknown'; $('#send').title = !readyForSubmission && !v ? (readinessReason || 'Runtime 尚未就緒') : '';"
);

// Change 6: Update form submit guard
content = content.replace(
  'if (!text || busy || !ready || current().state === \'unknown\')',
  'if (!text || busy || !readyForSubmission || current().state === \'unknown\')'
);

// Change 7: Update footnote
content = content.replace(
  "$('#footnote').textContent = live ? (v ? 'Runtime 工作中 · 不自動重送' : 'OpenCode Runtime · 自動路由') : '預覽模式 · 尚未連接 AI Runtime';",
  "$('#footnote').textContent = live ? (v ? 'Runtime 工作中 · 不自動重送' : (readyForSubmission ? 'OpenCode Runtime · 自動路由 · 可提交' : 'OpenCode Runtime · 不可提交：' + readinessReason)) : '預覽模式 · 尚未連接 AI Runtime';"
);

fs.writeFileSync('/Users/huang/Desktop/OpenPocket/web/app.js', content);
console.log('web/app.js updated for T06');
