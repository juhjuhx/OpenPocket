package app.openpocket.probe;

import static org.junit.Assert.assertTrue;

import android.content.Context;
import android.util.Log;

import androidx.test.ext.junit.runners.AndroidJUnit4;
import androidx.test.platform.app.InstrumentationRegistry;

import org.junit.Test;
import org.junit.runner.RunWith;

import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.Base64;
import java.util.concurrent.Callable;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

/**
 * Diagnostic reproduction for AUTH_MATRIX none/wrong returning "timeout" instead of HTTP 401.
 * Not a product test: it measures wall time per request and compares default HttpURLConnection
 * (keep-alive pool) against Connection: close, to separate "server hang" from "client 401 handling".
 */
@RunWith(AndroidJUnit4.class)
public class ProbeAuthReproTest {
    private static final String TAG = "OpenPocketAuthRepro";

    private static String offMain(Callable<String> job) throws Exception {
        AtomicReference<String> out = new AtomicReference<>("");
        CountDownLatch latch = new CountDownLatch(1);
        new Thread(() -> {
            try { out.set(job.call()); } catch (Exception e) { out.set("error: " + e); }
            finally { latch.countDown(); }
        }, "probe-auth-repro").start();
        assertTrue("worker timeout", latch.await(10, TimeUnit.MINUTES));
        return out.get();
    }

    private static void log(String checkpoint, String detail) {
        Log.i(TAG, "CHECKPOINT " + checkpoint + " :: " + detail);
    }

    /** Raw request with explicit Connection header control and per-phase timing. */
    private static String timed(String label, String auth, boolean keepAlive, int readTimeoutMs) {
        long t0 = System.nanoTime();
        HttpURLConnection c = null;
        try {
            c = (HttpURLConnection) new URL("http://127.0.0.1:4096/api/model").openConnection();
            c.setConnectTimeout(3000);
            c.setReadTimeout(readTimeoutMs);
            c.setRequestMethod("GET");
            if (!keepAlive) c.setRequestProperty("Connection", "close");
            if (auth != null) c.setRequestProperty("Authorization", auth);
            long t1 = System.nanoTime();
            int code = c.getResponseCode();
            long t2 = System.nanoTime();
            String wa = c.getHeaderField("WWW-Authenticate");
            InputStream is = code >= 400 ? c.getErrorStream() : c.getInputStream();
            String body = "";
            if (is != null) {
                byte[] b = new byte[512];
                int n = is.read(b);
                if (n > 0) body = new String(b, 0, n, StandardCharsets.UTF_8).trim();
                is.close();
            }
            long t3 = System.nanoTime();
            return label + " code=" + code + " www-auth=" + wa + " connect_ms=" + (t1 - t0) / 1_000_000
                    + " response_ms=" + (t2 - t1) / 1_000_000 + " body_ms=" + (t3 - t2) / 1_000_000
                    + " body=" + body;
        } catch (Exception e) {
            long t = System.nanoTime();
            return label + " EXC after_ms=" + (t - t0) / 1_000_000 + " " + e.getClass().getSimpleName() + ": " + e.getMessage();
        } finally {
            if (c != null) c.disconnect();
        }
    }

    @Test(timeout = 600000)
    public void authMatrixTiming() throws Exception {
        Context ctx = InstrumentationRegistry.getInstrumentation().getTargetContext();
        String prep = ProbeRuntime.prepare(ctx);
        log("PREPARE", prep);
        String start = ProbeRuntime.start(ctx);
        log("RUNTIME_START", start);

        String pw = ctx.getSharedPreferences("probe", Context.MODE_PRIVATE).getString("pw", "");
        String correct = "Basic " + Base64.getEncoder().encodeToString(("opencode:" + pw).getBytes(StandardCharsets.UTF_8));
        String wrong = "Basic " + Base64.getEncoder().encodeToString("opencode:wrong-password".getBytes(StandardCharsets.UTF_8));

        // wait until server answers 200 with correct creds (same as E2E)
        long end = System.nanoTime() + 120L * 1_000_000_000L;
        String warm = "";
        while (System.nanoTime() < end) {
            warm = ProbeRuntime.http("GET", "http://127.0.0.1:4096/api/model", correct, null);
            if (warm.startsWith("HTTP 200")) break;
            Thread.sleep(1000);
        }
        log("WARM", warm);

        // Round 1: default HttpURLConnection, keep-alive (same path as ProbeRuntime.http)
        log("R1_CORRECT", timed("correct/keepalive", correct, true, 12000));
        log("R1_NONE", timed("none/keepalive", null, true, 12000));
        log("R1_WRONG", timed("wrong/keepalive", wrong, true, 12000));

        // Round 2: Connection: close, to defeat keep-alive pool reuse
        log("R2_CORRECT", timed("correct/close", correct, false, 12000));
        log("R2_NONE", timed("none/close", null, false, 12000));
        log("R2_WRONG", timed("wrong/close", wrong, false, 12000));

        // Round 3: repeat default path after the server has seen a few 401s
        log("R3_NONE", timed("none/keepalive#2", null, true, 12000));
        log("R3_WRONG", timed("wrong/keepalive#2", wrong, true, 12000));

        log("STOP", ProbeRuntime.stop());
    }
}
