package app.openpocket.probe;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;

import android.content.Context;
import android.util.Log;

import androidx.test.ext.junit.runners.AndroidJUnit4;
import androidx.test.platform.app.InstrumentationRegistry;

import org.junit.Test;
import org.junit.runner.RunWith;

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.util.Base64;
import java.util.concurrent.Callable;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

/** Real runtime + real Go bridge on the same device. No mock, no model inference. */
@RunWith(AndroidJUnit4.class)
public class ProbeRuntimeE2ETest {
    private static final String TAG = "OpenPocketProbeE2E";

    private static String offMain(Callable<String> job) throws Exception {
        AtomicReference<String> out = new AtomicReference<>("");
        CountDownLatch latch = new CountDownLatch(1);
        new Thread(() -> {
            try { out.set(job.call()); } catch (Exception e) { out.set("error: " + e); }
            finally { latch.countDown(); }
        }, "probe-e2e").start();
        assertTrue("worker timeout", latch.await(15, TimeUnit.MINUTES));
        return out.get();
    }

    private static void log(String checkpoint, String detail) {
        Log.i(TAG, "CHECKPOINT " + checkpoint + " :: " + detail);
    }

    private static boolean waitHttp(String url, String auth, int expected, long seconds) {
        long end = System.nanoTime() + seconds * 1_000_000_000L;
        while (System.nanoTime() < end) {
            String r = ProbeRuntime.http("GET", url, auth, null);
            if (r.startsWith("HTTP " + expected)) return true;
            try { Thread.sleep(1000); } catch (InterruptedException ignored) { break; }
        }
        return false;
    }

    private static String waitClosed(String url, long seconds) {
        long end = System.nanoTime() + seconds * 1_000_000_000L;
        String last = "";
        while (System.nanoTime() < end) {
            last = ProbeRuntime.http("GET", url, null, null);
            if (last.contains("failed")) return last;
            try { Thread.sleep(500); } catch (InterruptedException ignored) { break; }
        }
        return last;
    }

    @Test(timeout = 1200000)
    public void runtimeClosure() throws Exception {
        Context c = InstrumentationRegistry.getInstrumentation().getTargetContext();
        String wrong = "Basic " + Base64.getEncoder().encodeToString(("opencode:wrong-password").getBytes(StandardCharsets.UTF_8));
        File repo = new File(ProbeRuntime.home(c), "repo");
        File ws = new File(repo, "workspace");
        ws.mkdirs();

        // 1. Prepare (cold or warm) and actual version execution.
        String prep = offMain(() -> ProbeRuntime.prepare(c));
        log("ROOTFS_READY", prep + " state=" + ProbeRuntime.state());
        assertEquals("state", ProbeRuntime.STATE_READY, ProbeRuntime.state());
        String ver = offMain(() -> ProbeRuntime.versionCheck(c));
        log("OPENCODE_VERSION", ver);
        assertTrue("version output: " + ver, ver.contains("2.4.2"));

        // 2. Start server + auth matrix.
        String start = offMain(() -> ProbeRuntime.start(c));
        log("RUNTIME_START", start);
        assertTrue("server did not start", ProbeRuntime.running());
        String pw = c.getSharedPreferences("probe", Context.MODE_PRIVATE).getString("pw", null);
        assertTrue("password missing", pw != null && pw.length() > 8);
        String auth = "Basic " + Base64.getEncoder().encodeToString(("opencode:" + pw).getBytes(StandardCharsets.UTF_8));
        assertTrue("health timeout", waitHttp("http://127.0.0.1:4096/api/model", auth, 200, 120));
        String ok = ProbeRuntime.http("GET", "http://127.0.0.1:4096/api/model", auth, null);
        // 401 cold path can exceed the default 12 s read timeout on a freshly booted emulator
        // (server behaviour verified separately in ProbeAuthReproTest: always 401 + UnauthorizedError).
        String noAuth = ProbeRuntime.http("GET", "http://127.0.0.1:4096/api/model", null, null, 45000);
        String badAuth = ProbeRuntime.http("GET", "http://127.0.0.1:4096/api/model", wrong, null, 45000);
        log("AUTH_MATRIX", "correct=" + ok + " | none=" + noAuth + " | wrong=" + badAuth);
        assertTrue("correct auth rejected", ok.startsWith("HTTP 200"));
        // Must be an explicit 401 UnauthorizedError; a timeout or reset is NOT acceptable evidence.
        assertTrue("missing auth must yield HTTP 401, got: " + noAuth, noAuth.startsWith("HTTP 401") && noAuth.contains("UnauthorizedError"));
        assertTrue("wrong auth must yield HTTP 401, got: " + badAuth, badAuth.startsWith("HTTP 401") && badAuth.contains("UnauthorizedError"));

        // 3. Session list/create via real OpenCode API (no prompt, no inference).
        String before = ProbeRuntime.http("GET", "http://127.0.0.1:4096/api/session", auth, null);
        log("SESSION_LIST_BEFORE", before);
        assertTrue("session list failed", before.startsWith("HTTP 200"));
        String body = "{\"location\":{\"directory\":\"" + ws.getAbsolutePath()
            + "\"},\"agent\":\"plan\",\"model\":{\"id\":\"hy4-flash-free\",\"providerID\":\"opencode\"},\"title\":\"R08-CLOSURE\"}";
        String created = ProbeRuntime.http("POST", "http://127.0.0.1:4096/api/session", auth, body);
        log("SESSION_CREATE", created);
        assertTrue("session create failed", created.startsWith("HTTP 200") && created.contains("ses_"));
        int si = created.indexOf("ses_");
        String tail = created.substring(si);
        int se = tail.indexOf('"');
        String sid = se > 0 ? tail.substring(0, se) : tail;

        // 4. Same-device Go bridge and both auth boundaries.
        String bs = offMain(() -> ProbeRuntime.startBridge(c));
        log("BRIDGE_START", bs + " pidAlive=" + ProbeRuntime.bridgeRunning());
        assertTrue("bridge not running", ProbeRuntime.bridgeRunning());
        assertTrue("bridge health timeout", waitHttp("http://127.0.0.1:8787/pocket/status", null, 200, 90));
        String bh = ProbeRuntime.http("GET", "http://127.0.0.1:8787/pocket/status", null, null);
        log("BRIDGE_STATUS", bh);
        assertTrue("bridge status failed", bh.startsWith("HTTP 200"));
        String tasks = ProbeRuntime.http("GET", "http://127.0.0.1:8787/pocket/tasks", null, null);
        log("BRIDGE_TASKS", tasks);
        assertTrue("bridge tasks failed", tasks.startsWith("HTTP 200"));

        // 5. Stop bridge + runtime, confirm ports released, then restart and re-read.
        log("STOP_BRIDGE", ProbeRuntime.stopBridge());
        assertFalse("bridge still alive", ProbeRuntime.bridgeRunning());
        log("STOP_RUNTIME", ProbeRuntime.stop());
        assertFalse("runtime still alive", ProbeRuntime.running());
        String bc = waitClosed("http://127.0.0.1:8787/pocket/status", 10);
        String rc = waitClosed("http://127.0.0.1:4096/api/model", 10);
        log("PORTS_CLOSED", "bridge=" + bc + " | runtime=" + rc);
        assertTrue("bridge port still open: " + bc, bc.contains("failed"));
        assertTrue("runtime port still open: " + rc, rc.contains("failed"));

        String start2 = offMain(() -> ProbeRuntime.start(c));
        log("RUNTIME_RESTART", start2);
        assertTrue("runtime restart failed", waitHttp("http://127.0.0.1:4096/api/model", auth, 200, 120));
        String after = ProbeRuntime.http("GET", "http://127.0.0.1:4096/api/session", auth, null);
        log("SESSION_AFTER_RESTART", after);
        assertTrue("session lost after restart", after.contains(sid));
        String bs2 = offMain(() -> ProbeRuntime.startBridge(c));
        log("BRIDGE_RESTART", bs2);
        assertTrue("bridge restart health failed", waitHttp("http://127.0.0.1:8787/pocket/status", null, 200, 90));
        String tasks2 = ProbeRuntime.http("GET", "http://127.0.0.1:8787/pocket/tasks", null, null);
        log("BRIDGE_TASKS_AFTER_RESTART", tasks2);
        assertTrue("bridge tasks after restart failed", tasks2.startsWith("HTTP 200"));

        // 6. Final stop.
        log("FINAL_STOP_BRIDGE", ProbeRuntime.stopBridge());
        log("FINAL_STOP_RUNTIME", ProbeRuntime.stop());
        assertFalse(ProbeRuntime.bridgeRunning());
        assertFalse(ProbeRuntime.running());

        // 7. Journal v2 persisted by the bridge and still parseable after stop/restart.
        // (connectedDebugAndroidTest uninstalls the APK afterwards, so this must be asserted in-test.)
        File journal = new File(repo, ".gate-a1/journal.json");
        assertTrue("journal missing: " + journal, journal.isFile());
        String raw = new String(java.nio.file.Files.readAllBytes(journal.toPath()), StandardCharsets.UTF_8);
        org.json.JSONObject j = new org.json.JSONObject(raw);
        log("JOURNAL_FILE", journal.getAbsolutePath() + " bytes=" + raw.length() + " schemaVersion=" + j.optInt("schemaVersion", -1)
            + " tasks=" + (j.optJSONObject("tasks") == null ? "null" : j.optJSONObject("tasks").length())
            + " requests=" + (j.optJSONObject("requests") == null ? "null" : j.optJSONObject("requests").length())
            + " updatedAt=" + j.optString("updatedAt", ""));
        assertEquals("journal schema", 2, j.optInt("schemaVersion", -1));
        assertTrue("journal tasks map", j.optJSONObject("tasks") != null);
        assertTrue("journal requests map", j.optJSONObject("requests") != null);
        assertTrue("journal updatedAt", !j.optString("updatedAt", "").isEmpty());
    }
}
