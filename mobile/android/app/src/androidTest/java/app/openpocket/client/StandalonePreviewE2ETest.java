package app.openpocket.client;

import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertTrue;

import android.content.Context;
import android.util.Log;

import androidx.test.ext.junit.runners.AndroidJUnit4;
import androidx.test.platform.app.InstrumentationRegistry;

import org.junit.Test;
import org.junit.runner.RunWith;

import java.util.concurrent.Callable;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.TimeUnit;

import app.openpocket.client.runtime.OpenPocketRuntime;

/**
 * Product-path acceptance for the Android Standalone Preview.
 *
 * Every step runs the real pinned runtime and the real on-device Go bridge on
 * this device: no mocks, no remote Mac bridge, no probe-only shortcuts.
 */
@RunWith(AndroidJUnit4.class)
public class StandalonePreviewE2ETest {

    private static final String TAG = "OpenPocketE2E";
    private static final String BASE = "http://127.0.0.1:8787";
    private static final String LOCAL_REALM = "OpenPocket local";

    private final Context ctx = InstrumentationRegistry.getInstrumentation().getTargetContext();

    private void log(String checkpoint, String detail) {
        Log.i(TAG, "CHECKPOINT " + checkpoint + " :: " + detail);
    }

    private <T> T offMain(Callable<T> job) throws Exception {
        ExecutorService ex = Executors.newSingleThreadExecutor();
        try {
            Future<T> f = ex.submit(job);
            return f.get(20, TimeUnit.MINUTES);
        } finally {
            ex.shutdownNow();
        }
    }

    private String waitFor(String url, String auth, int expected, int seconds) {
        String last = "no response";
        for (int i = 0; i < seconds; i++) {
            last = OpenPocketRuntime.http("GET", url, auth, null);
            if (last.startsWith("HTTP " + expected)) return last;
            try { Thread.sleep(1000); } catch (InterruptedException e) { Thread.currentThread().interrupt(); }
        }
        return last;
    }

    /** Waits until the bridge socket answers at all (401 is the expected first answer). */
    private String waitForChallenge(String url, int seconds) {
        String last = "no response";
        for (int i = 0; i < seconds; i++) {
            last = OpenPocketRuntime.http("GET", url, null, null);
            if (last.contains("HTTP 401")) return last;
            try { Thread.sleep(1000); } catch (InterruptedException e) { Thread.currentThread().interrupt(); }
        }
        return last;
    }

    private String waitClosed(String url, int seconds) {
        String last = "";
        for (int i = 0; i < seconds; i++) {
            last = OpenPocketRuntime.http("GET", url, null, null);
            if (last.contains("failed")) return last;
            try { Thread.sleep(500); } catch (InterruptedException e) { Thread.currentThread().interrupt(); }
        }
        return last;
    }

    @Test(timeout = 1_800_000)
    public void standalonePreviewClosure() throws Exception {
        offMain(() -> {
            // ---- runtime -------------------------------------------------
            String prepared = OpenPocketRuntime.prepare(ctx);
            log("ROOTFS_READY", "prepared=" + prepared + " state=" + OpenPocketRuntime.state());
            assertTrue(prepared, prepared.contains("prepared") || prepared.contains("ready"));
            assertTrue(OpenPocketRuntime.STATE_READY.equals(OpenPocketRuntime.state()));

            String version = OpenPocketRuntime.versionCheck(ctx);
            log("OPENCODE_VERSION", version);
            assertTrue(version, version.contains("2.4.2"));

            String started = OpenPocketRuntime.start(ctx);
            log("RUNTIME_START", started);
            assertTrue(started, OpenPocketRuntime.running());

            String runtimeAuth = "Basic " + android.util.Base64.encodeToString(
                ("opencode:" + runtimePassword()).getBytes(java.nio.charset.StandardCharsets.UTF_8),
                android.util.Base64.NO_WRAP);

            // ---- runtime authentication ---------------------------------
            String correct = waitFor("http://127.0.0.1:4096/api/model", runtimeAuth, 200, 120);
            String none = OpenPocketRuntime.http("GET", "http://127.0.0.1:4096/api/model", null, null);
            String wrong = OpenPocketRuntime.http("GET", "http://127.0.0.1:4096/api/model",
                "Basic " + android.util.Base64.encodeToString("opencode:wrong-password".getBytes(
                    java.nio.charset.StandardCharsets.UTF_8), android.util.Base64.NO_WRAP), null);
            log("AUTH_MATRIX", "correct=" + head(correct) + " | none=" + head(none) + " | wrong=" + head(wrong));
            assertTrue(correct, correct.startsWith("HTTP 200"));
            assertFalse("no-credential request must not be served", none.startsWith("HTTP 200"));
            assertFalse("wrong-credential request must not be served", wrong.startsWith("HTTP 200"));

            // ---- bridge + local authentication --------------------------
            String bridge = OpenPocketRuntime.startBridge(ctx);
            log("BRIDGE_START", bridge);
            assertTrue(bridge, OpenPocketRuntime.bridgeRunning());

            String localAuth = OpenPocketRuntime.bridgeAuthorization(ctx);

            // Unauthenticated: must be challenged with the dedicated realm.
            String unauth = waitForChallenge(BASE + "/pocket/status", 90);
            log("BRIDGE_AUTH_MISSING", unauth);
            assertTrue("bridge must challenge unauthenticated callers: " + unauth,
                unauth.contains("HTTP 401"));
            assertTrue("bridge must use its own realm: " + unauth, unauth.contains(LOCAL_REALM));

            String wrongLocal = OpenPocketRuntime.http("GET", BASE + "/pocket/status",
                "Basic " + android.util.Base64.encodeToString("pocket:wrong-password".getBytes(
                    java.nio.charset.StandardCharsets.UTF_8), android.util.Base64.NO_WRAP), null);
            log("BRIDGE_AUTH_WRONG", wrongLocal);
            assertTrue("wrong credential must be rejected: " + wrongLocal, wrongLocal.contains("HTTP 401"));

            // The shell is public so a WebView can load it before being challenged.
            String shell = OpenPocketRuntime.http("GET", BASE + "/", null, null);
            log("WORKBENCH_SHELL", head(shell));
            assertTrue(shell, shell.startsWith("HTTP 200"));

            // Authenticated: the real workbench API answers.
            String ready = waitFor(BASE + "/pocket/status", localAuth, 200, 60);
            log("BRIDGE_AUTH_VERIFIED", ready);
            assertTrue(ready, ready.startsWith("HTTP 200"));
            assertTrue("status must report journal/live", ready.contains("journal"));

            String script = OpenPocketRuntime.http("GET", BASE + "/app.js", localAuth, null);
            log("WORKBENCH_ASSET", head(script));
            assertTrue(script, script.startsWith("HTTP 200"));

            // ---- session lifecycle --------------------------------------
            // A mutating endpoint must be behind the same credential, and must
            // answer without a credential.
            String postUnauth = OpenPocketRuntime.http("POST", BASE + "/pocket/stop", null,
                "{\"session\":\"ses_none\"}");
            log("WORKBENCH_POST_UNAUTH", postUnauth);
            assertTrue("mutating endpoint must be authenticated: " + postUnauth,
                postUnauth.contains("HTTP 401"));
            String postAuth = OpenPocketRuntime.http("POST", BASE + "/pocket/stop", localAuth,
                "{\"session\":\"ses_none\"}");
            log("WORKBENCH_POST_AUTH", head(postAuth));
            assertFalse("authenticated POST must reach the handler: " + postAuth,
                postAuth.contains("HTTP 401"));

            String before = OpenPocketRuntime.http("GET", BASE + "/pocket/tasks", localAuth, null);
            log("TASKS_BEFORE", head(before));
            assertTrue(before, before.startsWith("HTTP 200"));

            String create = OpenPocketRuntime.http("POST", "http://127.0.0.1:4096/api/session", runtimeAuth,
                "{\"location\":{\"directory\":\"" + OpenPocketRuntime.home(ctx).getAbsolutePath() + "\"},"
                    + "\"agent\":\"plan\",\"title\":\"R09-PREVIEW\"}");
            log("SESSION_CREATE", head(create));
            assertTrue(create, create.startsWith("HTTP 200") && create.contains("ses_"));
            String sid = extract(create, "ses_");

            // ---- R10: a real, registered, non-inference POST --------------
            // Register a task in the durable journal WITHOUT submitting a
            // prompt: an unsupported intent is refused before admission.
            // This exercises the same authenticated bridge channel (same
            // endpoint, same credential) used by the WebView's fetch().
            String noInfID = "r10noinf" + System.currentTimeMillis();
            String noInfBody = "{\"text\":\"R10 本機資料操作驗收\",\"clientRequestID\":\"" + noInfID + "\","
                + "\"intent\":\"__r10_no_inference__\",\"turn\":1}";
            String noInf = OpenPocketRuntime.http("POST", BASE + "/pocket/send", localAuth, noInfBody);
            log("WORKBENCH_POST_NOINFER", head(noInf));
            assertFalse("must not be challenged: " + noInf, noInf.contains("HTTP 401"));
            assertFalse("no inference may be triggered: " + noInf, noInf.contains("\"state\":\"admitted\""));

            // The journal state change must be observable through the
            // authenticated read API with the real schema.
            String tasksAfter = OpenPocketRuntime.http("GET", BASE + "/pocket/tasks", localAuth, null);
            log("TASKS_AFTER_POST", head(tasksAfter));
            assertTrue(tasksAfter, tasksAfter.startsWith("HTTP 200"));
            assertTrue("journal must contain the new request", tasksAfter.contains(noInfID));
            assertTrue("journal must report the refused state", tasksAfter.contains("failed"));

            // A valid 2xx POST on the same registered endpoint: replay the
            // exact payload with the same clientRequestID. The server answers
            // from the durable journal (idempotency contract) with 200 and
            // the real request schema. No prompt is submitted twice, no model
            // is called.
            String replay = OpenPocketRuntime.http("POST", BASE + "/pocket/send", localAuth, noInfBody);
            log("WORKBENCH_POST_REAL", head(replay));
            assertTrue("registered POST must return 200: " + replay, replay.startsWith("HTTP 200"));
            assertTrue("replay must be served from the journal", replay.contains("\"reused\":true"));
            assertTrue("response must carry the task schema", replay.contains("requestID"));
            assertTrue("response must carry the journal state", replay.contains("state"));
            assertTrue("persisted state must be failed", replay.contains("\"state\":\"failed\""));
            assertFalse("no inference may be triggered", replay.contains("admitted"));

            // ---- restart keeps the session ------------------------------
            OpenPocketRuntime.stopBridge();
            OpenPocketRuntime.stop();
            assertFalse("runtime must exit", OpenPocketRuntime.running());

            String bridgePort = waitClosed(BASE + "/pocket/status", 20);
            String runtimePort = waitClosed("http://127.0.0.1:4096/api/model", 20);
            log("PORTS_CLOSED", "bridge=" + bridgePort + " | runtime=" + runtimePort);
            assertTrue("bridge port must be released: " + bridgePort, bridgePort.contains("failed"));
            assertTrue("runtime port must be released: " + runtimePort, runtimePort.contains("failed"));

            String restarted = OpenPocketRuntime.start(ctx);
            log("RUNTIME_RESTART", restarted);
            String back = waitFor("http://127.0.0.1:4096/api/session", runtimeAuth, 200, 120);
            log("SESSION_AFTER_RESTART", head(back));
            assertTrue(back, back.startsWith("HTTP 200"));
            assertTrue("session must survive a restart", back.contains(sid));

            OpenPocketRuntime.startBridge(ctx);
            String bridgeBack = waitFor(BASE + "/pocket/status", localAuth, 200, 90);
            log("BRIDGE_RESTART", bridgeBack);
            assertTrue(bridgeBack, bridgeBack.startsWith("HTTP 200"));

            // ---- final stop ---------------------------------------------
            String stopBridge = OpenPocketRuntime.stopBridge();
            String stopRuntime = OpenPocketRuntime.stop();
            log("FINAL_STOP", "bridge=" + stopBridge + " runtime=" + stopRuntime);
            assertFalse(OpenPocketRuntime.running());
            assertFalse(OpenPocketRuntime.bridgeRunning());
            return null;
        });
    }

    /** The runtime credential is app-private; the test reads it the same way the host does. */
    private String runtimePassword() {
        return ctx.getSharedPreferences("runtime", Context.MODE_PRIVATE).getString("pw", "");
    }

    private static String head(String s) {
        return s.length() > 240 ? s.substring(0, 240) : s;
    }

    private static String extract(String body, String prefix) {
        int i = body.indexOf(prefix);
        assertNotNull(body, i);
        int end = i + prefix.length();
        while (end < body.length() && "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_".indexOf(body.charAt(end)) >= 0) {
            end++;
        }
        return body.substring(i, end);
    }
}
