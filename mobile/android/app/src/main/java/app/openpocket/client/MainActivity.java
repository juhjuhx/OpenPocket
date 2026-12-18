package app.openpocket.client;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.Typeface;
import android.net.Uri;
import android.os.Bundle;
import android.text.InputType;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.webkit.HttpAuthHandler;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.ScrollView;
import android.widget.TextView;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

import app.openpocket.client.diagnostics.DiagnosticExport;
import app.openpocket.client.runtime.OpenPocketRuntime;

/**
 * OpenPocket workbench host.
 *
 * Two entry modes, both loopback-first:
 *  - Standalone: the device prepares and runs the pinned OpenCode 2.4.2 runtime
 *    and the on-device Go bridge, then loads the existing workbench over
 *    127.0.0.1:8787 with native HTTP authentication.
 *  - Connected: an existing private HTTPS workbench, as before.
 *
 * No JavaScript bridge, no file access, no TLS bypass. The bridge credential is
 * held by this Activity and handed to the WebView through the platform's HTTP
 * auth callback only after the challenge is confirmed to come from the local
 * bridge realm.
 */
public class MainActivity extends Activity {

    /** Loopback origin served by the on-device Go bridge. */
    private static final String LOCAL_ORIGIN = "http://127.0.0.1:8787";
    private static final String LOCAL_HOST = "127.0.0.1";
    private static final String LOCAL_REALM = "OpenPocket local";
    private static final int LOCAL_PORT = 8787;

    // Material 1 palette shared with the web workbench.
    private static final int WARM_WHITE = 0xFFF6F5EF;
    private static final int MOSS = 0xFF5F7350;
    private static final int INK = 0xFF2C2C28;
    private static final int MUTED = 0xFF6E6E66;

    private static final int PICK = 101;
    private static final int SAVE_DIAG = 102;
    private static final String DIAG_PATH = "/pocket/diagnostics";

    private WebView web;
    private Uri remoteOrigin;
    private android.webkit.ValueCallback<Uri[]> files;
    private String pendingDiagUrl;
    private LinearLayout root;
    private TextView statusView;
    private ProgressBar progress;
    private Button retry;
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private boolean standaloneStarted;
    /** True when built with the trial productFlavor (app.openpocket.client.trial). */
    private final boolean trialMode = BuildConfig.APPLICATION_ID.endsWith(".trial");

    @Override
    protected void onCreate(Bundle state) {
        super.onCreate(state);
        if (state != null) standaloneStarted = state.getBoolean("standaloneStarted");
        if (standaloneStarted && OpenPocketRuntime.bridgeRunning()) {
            showWorkbench();
        } else {
            standaloneStarted = false;
            showModes();
        }
    }

    @Override
    protected void onSaveInstanceState(Bundle out) {
        super.onSaveInstanceState(out);
        out.putBoolean("standaloneStarted", standaloneStarted);
    }

    // ---------------------------------------------------------------- modes

    private void showModes() {
        LinearLayout l = column();
        l.setGravity(Gravity.CENTER_VERTICAL);
        String brandText = trialMode ? "◒ OpenPocket (Trial)" : "◒ OpenPocket";
        TextView brand = text(brandText, 26, INK);
        brand.setTypeface(Typeface.DEFAULT_BOLD);
        l.addView(brand);
        l.addView(text("任務優先的本機工作台" + (trialMode ? " · Trial" : ""), 14, MUTED));

        LinearLayout local = card();
        local.addView(text("在本機執行", 18, INK));
        local.addView(text("OpenCode 2.4.2 直接在這台裝置上執行。不需要連回電腦。", 13, MUTED));
        Button start = button("開始本機工作台");
        start.setOnClickListener(v -> startStandalone());
        local.addView(start);
        l.addView(local);

        LinearLayout remote = card();
        remote.addView(text("連接私人工作台", 18, INK));
        remote.addView(text("連到你自己的 HTTPS 遠端工作台。", 13, MUTED));
        Button connect = button("輸入位址");
        connect.setOnClickListener(v -> showConnect());
        remote.addView(connect);
        l.addView(remote);

        setContentView(scroll(l));
    }

    // ------------------------------------------------------------ standalone

    private void startStandalone() {
        standaloneStarted = true;
        LinearLayout l = column();
        l.setGravity(Gravity.CENTER_VERTICAL);
        TextView title = text("正在啟動本機 Runtime", 20, INK);
        title.setTypeface(Typeface.DEFAULT_BOLD);
        l.addView(title);
        statusView = text("準備 Runtime 檔案…", 14, MUTED);
        statusView.setPadding(0, dp(16), 0, dp(16));
        l.addView(statusView);
        progress = new ProgressBar(this);
        progress.setIndeterminate(true);
        l.addView(progress);
        retry = button("重試");
        retry.setVisibility(View.GONE);
        retry.setOnClickListener(v -> startStandalone());
        l.addView(retry);
        Button stop = button("停止");
        stop.setOnClickListener(v -> {
            stopStandalone();
            showModes();
        });
        l.addView(stop);
        setContentView(scroll(l));
        worker.execute(this::bootStandalone);
    }

    /** Prepare → OpenCode → bridge → authenticated readiness, in that order. */
    private void bootStandalone() {
        if (trialMode && OpenPocketRuntime.bridgeRunning()) {
            fail("試用版偵測到本機工作台已在執行，請先停止後再啟動。");
            return;
        }
        status("準備 Runtime 檔案…");
        String prepared = OpenPocketRuntime.prepare(this);
        if (!prepared.contains("prepared") && !prepared.contains("ready")) {
            fail("Runtime 準備失敗：" + prepared);
            return;
        }
        status("啟動 OpenCode Runtime…");
        String started = OpenPocketRuntime.start(this);
        if (!started.startsWith("started") && !started.contains("already running")) {
            fail("Runtime 啟動失敗：" + started);
            return;
        }
        status("等待 Runtime 認證就緒…");
        String health = waitForRuntime(90);
        if (!health.startsWith("HTTP 200")) {
            fail("Runtime 沒有回應認證請求：" + health);
            return;
        }
        status("啟動本機工作台服務…");
        String bridge = OpenPocketRuntime.startBridge(this);
        if (!bridge.contains("started") && !bridge.contains("already running")) {
            fail("工作台服務啟動失敗：" + bridge);
            return;
        }
        status("確認工作台認證…");
        String ready = waitForBridge(60);
        if (!ready.startsWith("HTTP 200")) {
            fail("工作台認證未通過：" + ready);
            return;
        }
        runOnUiThread(this::showWorkbench);
    }

    private String waitForRuntime(int seconds) {
        String last = "no response";
        for (int i = 0; i < seconds; i++) {
            last = OpenPocketRuntime.health(this);
            if (last.startsWith("HTTP 200")) return last;
            sleep(1000);
        }
        return last;
    }

    private String waitForBridge(int seconds) {
        String last = "no response";
        for (int i = 0; i < seconds; i++) {
            last = OpenPocketRuntime.bridgeReady(this);
            if (last.startsWith("HTTP 200")) return last;
            sleep(1000);
        }
        return last;
    }

    private void status(String s) {
        runOnUiThread(() -> {
            if (statusView != null) statusView.setText(s);
        });
    }

    private void fail(String message) {
        runOnUiThread(() -> {
            if (statusView != null) statusView.setText(message);
            if (progress != null) progress.setVisibility(View.GONE);
            if (retry != null) retry.setVisibility(View.VISIBLE);
        });
    }

    private void showWorkbench() {
        if (web == null) {
            web = buildWebView();
        }
        setContentView(web);
        web.loadUrl(LOCAL_ORIGIN + "/");
    }

    private void stopStandalone() {
        standaloneStarted = false;
        worker.execute(() -> {
            OpenPocketRuntime.stopBridge();
            OpenPocketRuntime.stop();
        });
        if (web != null) {
            web.destroy();
            web = null;
        }
    }

    // -------------------------------------------------------------- webview

    private WebView buildWebView() {
        WebView v = new WebView(this);
        WebSettings s = v.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        s.setMixedContentMode(WebSettings.MIXED_CONTENT_NEVER_ALLOW);
        v.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                return !isWorkbenchUrl(request.getUrl());
            }

            @Override
            public void onReceivedHttpAuthRequest(WebView view, HttpAuthHandler handler, String host, String realm) {
                // Local mode: only the on-device bridge and only its dedicated
                // realm. Any other challenge is cancelled so the credential never
                // reaches a different loopback listener.
                if (standaloneStarted) {
                    if (!LOCAL_HOST.equals(host) || !LOCAL_REALM.equals(realm)) {
                        handler.cancel();
                        return;
                    }
                    handler.proceed("pocket", OpenPocketRuntime.bridgeSecret(MainActivity.this));
                    return;
                }
                // Connected mode: the user supplies the remote password, as before.
                if (remoteOrigin == null || !remoteOrigin.getHost().equalsIgnoreCase(host)) {
                    handler.cancel();
                    return;
                }
                showRemoteAuthPrompt(handler, host);
            }
        });
        // R33.8 P0-10: diagnostics ZIP is delivered by the bridge with a
        // Content-Disposition attachment. WebView's DownloadListener fires on
        // user tap; we stream the SAME loopback-authenticated bytes to a SAF
        // user-chosen destination. No JS bridge, no root, no run-as.
        v.setDownloadListener((url, userAgent, contentDisposition, mimeType, contentLength) -> {
            // T11: Only allow exact local origin + diagnostics path. Reject
            // userinfo, query, redirect, and any non-loopback host/port.
            if (!isDiagnosticsUrl(Uri.parse(url)) || !standaloneStarted) return;
            pendingDiagUrl = url.toString();
            Intent create = new Intent(Intent.ACTION_CREATE_DOCUMENT);
            create.addCategory(Intent.CATEGORY_OPENABLE);
            create.setType("application/zip");
            create.putExtra(Intent.EXTRA_TITLE, diagnosticName());
            try {
                startActivityForResult(create, SAVE_DIAG);
            } catch (Exception e) {
                pendingDiagUrl = null;
                toast("無法開啟儲存對話：" + brief(e));
            }
        });
        v.setWebChromeClient(new WebChromeClient() {
            @Override
            public boolean onShowFileChooser(WebView view, android.webkit.ValueCallback<Uri[]> callback,
                                             FileChooserParams params) {
                if (files != null) files.onReceiveValue(null);
                files = callback;
                try {
                    startActivityForResult(params.createIntent(), PICK);
                    return true;
                } catch (Exception e) {
                    files.onReceiveValue(null);
                    files = null;
                    return false;
                }
            }
        });
        return v;
    }

    /** Diagnostics ZIP must come from the exact local loopback origin:
     *  http://127.0.0.1:8787/pocket/diagnostics — no userinfo, no query,
     *  no redirect target, no cross-origin. */
    private boolean isDiagnosticsUrl(Uri u) {
        if (u == null) return false;
        if (!"http".equals(u.getScheme())) return false;
        if (!LOCAL_HOST.equals(u.getHost())) return false;
        int port = u.getPort() == -1 ? 80 : u.getPort();
        if (port != LOCAL_PORT) return false;
        if (!DIAG_PATH.equals(u.getPath())) return false;
        if (u.getUserInfo() != null) return false;
        if (u.getQuery() != null && !u.getQuery().isEmpty()) return false;
        if (u.getFragment() != null && !u.getFragment().isEmpty()) return false;
        return true;
    }

    /** The workbench is same-origin loopback; everything else leaves the app. */
    private boolean isWorkbenchUrl(Uri u) {
        if (u == null) return false;
        if ("http".equals(u.getScheme())) {
            int port = u.getPort() == -1 ? 80 : u.getPort();
            return LOCAL_HOST.equals(u.getHost()) && port == LOCAL_PORT && u.getUserInfo() == null;
        }
        if ("https".equals(u.getScheme()) && remoteOrigin != null) {
            int port = u.getPort() == -1 ? 443 : u.getPort();
            int want = remoteOrigin.getPort() == -1 ? 443 : remoteOrigin.getPort();
            return remoteOrigin.getHost().equalsIgnoreCase(u.getHost()) && port == want && u.getUserInfo() == null;
        }
        return false;
    }

    // --------------------------------------------------------------- remote

    private void showConnect() {
        LinearLayout l = column();
        l.setGravity(Gravity.CENTER_VERTICAL);
        l.addView(text("連接私人工作台", 20, INK));
        EditText field = new EditText(this);
        field.setHint("https://your-private-host:8787");
        field.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        l.addView(field);
        Button connect = button("連接");
        connect.setOnClickListener(v -> {
            Uri u = Uri.parse(field.getText().toString().trim());
            if (!"https".equals(u.getScheme()) || u.getHost() == null || u.getUserInfo() != null
                || u.getQuery() != null || u.getFragment() != null
                || !(u.getPath() == null || u.getPath().isEmpty() || u.getPath().equals("/"))) {
                field.setError("請輸入 HTTPS 服務位址");
                return;
            }
            remoteOrigin = u;
            standaloneStarted = false;
            if (web == null) web = buildWebView();
            setContentView(web);
            web.loadUrl(u.toString());
        });
        l.addView(connect);
        setContentView(scroll(l));
    }

    private void showRemoteAuthPrompt(HttpAuthHandler handler, String host) {
        EditText p = new EditText(this);
        p.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        new AlertDialog.Builder(this)
            .setTitle("私人工作台密碼")
            .setView(p)
            .setPositiveButton("登入", (d, w) -> handler.proceed("pocket", p.getText().toString()))
            .setNegativeButton("取消", (d, w) -> handler.cancel())
            .setOnCancelListener(d -> handler.cancel())
            .show();
    }

    // ------------------------------------------------------------ diagnostics

    private String diagnosticName() {
        java.text.SimpleDateFormat f = new java.text.SimpleDateFormat("yyyyMMdd-HHmmss", java.util.Locale.US);
        return "OpenPocket-Diagnostics-" + f.format(new java.util.Date()) + ".zip";
    }

    private void toast(String msg) {
        runOnUiThread(() -> android.widget.Toast.makeText(this, msg, android.widget.Toast.LENGTH_LONG).show());
    }

    private String brief(Exception e) {
        String m = e.getMessage();
        return m == null ? e.getClass().getSimpleName() : m;
    }

    /** Bridge diagnostics are staged app-privately, verified, then copied out.
     *  Nothing reaches the user's SAF document until the bytes have been proven
     *  to be the archive the bridge declared; every failure path removes both
     *  the staging file and the partial destination. */
    private void saveDiagnostics(String url, Uri dest) {
        worker.execute(() -> {
            java.io.File staged = null;
            boolean copied = false;
            try {
                // Re-validate at connect time: the listener's check is not
                // enough once the value has travelled through an Intent.
                if (!isDiagnosticsUrl(Uri.parse(url))) {
                    toast("診斷匯出失敗：來源不是本機診斷端點");
                    return;
                }
                staged = java.io.File.createTempFile("diag-", ".zip", getCacheDir());
                DiagnosticExport.Staged st = DiagnosticExport.stage(
                        url, OpenPocketRuntime.bridgeAuthorization(this), staged);
                if (!st.ok) {
                    toast("診斷匯出失敗：" + st.reason);
                    return;
                }
                String problem = DiagnosticExport.validate(staged);
                if (problem != null) {
                    toast("診斷匯出失敗：" + problem);
                    return;
                }
                java.io.OutputStream out = getContentResolver().openOutputStream(dest, "wt");
                if (out == null) {
                    toast("診斷匯出失敗：無法寫入所選位置");
                    return;
                }
                DiagnosticExport.copy(staged, out);
                copied = true;
                toast("診斷已匯出：" + st.size + " bytes · SHA " + st.digest.substring(0, 12) + "…（已驗證）");
            } catch (Exception e) {
                toast("診斷匯出失敗：" + brief(e));
            } finally {
                if (staged != null && !staged.delete()) staged.deleteOnExit();
                if (!copied && !discardPartialDocument(dest)) {
                    // A failed export that also failed to clean up would leave a
                    // truncated file where a valid archive is expected. Say so
                    // rather than letting the user find it later.
                    android.util.Log.w("OpenPocket", "diagnostics: partial document left behind at " + dest);
                    toast("診斷匯出失敗：且未能刪除部分檔案，請手動移除");
                }
            }
        });
    }

    /** Remove a partially written SAF document so a failed export leaves no
     *  truncated file that could be mistaken for a valid archive.
     *  @return true when nothing is left behind, false when cleanup failed. */
    private boolean discardPartialDocument(Uri dest) {
        try {
            android.provider.DocumentsContract.deleteDocument(getContentResolver(), dest);
            return true;
        } catch (Exception e) {
            // A document provider may refuse deletion. Verify rather than assume.
            try {
                getContentResolver().delete(dest, null, null);
                return true;
            } catch (Exception ignored) {
                return false;
            }
        }
    }

    // ------------------------------------------------------------- lifecycle

    @Override
    protected void onActivityResult(int request, int result, Intent data) {
        super.onActivityResult(request, result, data);
        if (request == PICK && files != null) {
            files.onReceiveValue(WebChromeClient.FileChooserParams.parseResult(result, data));
            files = null;
        }
        if (request == SAVE_DIAG) {
            String url = pendingDiagUrl;
            pendingDiagUrl = null;
            if (result != RESULT_OK || data == null || data.getData() == null || url == null) {
                toast("診斷匯出已取消");
                return;
            }
            saveDiagnostics(url, data.getData());
        }
    }

    @Override
    public void onBackPressed() {
        if (web != null && web.canGoBack()) {
            web.goBack();
            return;
        }
        if (standaloneStarted) {
            stopStandalone();
            showModes();
            return;
        }
        if (web != null) {
            web.destroy();
            web = null;
            showModes();
            return;
        }
        super.onBackPressed();
    }

    @Override
    protected void onDestroy() {
        if (files != null) {
            files.onReceiveValue(null);
            files = null;
        }
        if (web != null) {
            web.destroy();
            web = null;
        }
        // Rotation and system-initiated recreation must not tear down the runtime:
        // the owned processes live in the app process, not in this Activity. Only
        // a real finish (user left the workbench) stops them.
        if (isFinishing() && standaloneStarted) stopStandalone();
        worker.shutdownNow();
        super.onDestroy();
    }

    // ----------------------------------------------------------------- views

    private LinearLayout column() {
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.VERTICAL);
        l.setBackgroundColor(WARM_WHITE);
        l.setPadding(dp(24), dp(32), dp(24), dp(24));
        return l;
    }

    private LinearLayout card() {
        LinearLayout c = new LinearLayout(this);
        c.setOrientation(LinearLayout.VERTICAL);
        c.setPadding(dp(20), dp(20), dp(20), dp(20));
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        p.topMargin = dp(16);
        c.setLayoutParams(p);
        return c;
    }

    private TextView text(String s, int size, int color) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(size);
        t.setTextColor(color);
        return t;
    }

    private Button button(String label) {
        Button b = new Button(this);
        b.setText(label);
        b.setTextColor(Color.WHITE);
        b.setBackgroundColor(MOSS);
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
        p.topMargin = dp(12);
        b.setLayoutParams(p);
        return b;
    }

    private ScrollView scroll(View child) {
        ScrollView s = new ScrollView(this);
        s.setBackgroundColor(WARM_WHITE);
        s.addView(child);
        return s;
    }

    private int dp(int v) {
        return (int) TypedValue.applyDimension(TypedValue.COMPLEX_UNIT_DIP, v, getResources().getDisplayMetrics());
    }

    private void sleep(int ms) {
        try { Thread.sleep(ms); } catch (InterruptedException ignored) { Thread.currentThread().interrupt(); }
    }
}
