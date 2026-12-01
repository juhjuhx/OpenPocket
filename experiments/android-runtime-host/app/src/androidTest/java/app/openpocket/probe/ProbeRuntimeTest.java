package app.openpocket.probe;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertTrue;

import android.content.Context;
import android.util.Log;

import androidx.test.ext.junit.runners.AndroidJUnit4;
import androidx.test.platform.app.InstrumentationRegistry;

import org.junit.Test;
import org.junit.runner.RunWith;

import java.io.File;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

/** Instrumentation test against the real installer and real rootfs asset. No mock runtime. */
@RunWith(AndroidJUnit4.class)
public class ProbeRuntimeTest {
    private static final String TAG = "OpenPocketProbeTest";

    private static String prepareOffMain(final Context c) throws Exception {
        final AtomicReference<String> result = new AtomicReference<>("");
        final CountDownLatch latch = new CountDownLatch(1);
        new Thread(() -> {
            try { result.set(ProbeRuntime.prepare(c)); }
            finally { latch.countDown(); }
        }, "probe-prepare-test").start();
        assertTrue("prepare worker timeout", latch.await(14, TimeUnit.MINUTES));
        return result.get();
    }

    @Test(timeout = 900000)
    public void prepareColdInstallReachesReady() throws Exception {
        Context c = InstrumentationRegistry.getInstrumentation().getTargetContext();
        String result = prepareOffMain(c);
        Log.i(TAG, "prepare result=" + result);
        assertTrue("prepare failed: " + result, result.contains("prepared") || result.contains("ready"));
        assertEquals("state", ProbeRuntime.STATE_READY, ProbeRuntime.state());
        File root = ProbeRuntime.rootfs(c);
        assertTrue("sh missing", existsNoFollow(new File(root, "bin/sh")));
        assertTrue("busybox missing", existsNoFollow(new File(root, "bin/busybox")));
        assertTrue("musl loader missing", existsNoFollow(new File(root, "lib/ld-musl-aarch64.so.1")));
        assertTrue("node missing", existsNoFollow(new File(root, "usr/bin/node")));
        assertTrue("python3 missing", existsNoFollow(new File(root, "usr/bin/python3")));
        assertTrue("double-nested rootfs", !new File(root, "rootfs").exists());
        assertTrue("marker missing", new File(c.getFilesDir(), "runtime-core/.installed-r06").isFile());
    }

    private static boolean existsNoFollow(File f) {
        return java.nio.file.Files.exists(f.toPath(), java.nio.file.LinkOption.NOFOLLOW_LINKS);
    }

    @Test(timeout = 900000)
    public void prepareWarmReuseIsReady() throws Exception {
        Context c = InstrumentationRegistry.getInstrumentation().getTargetContext();
        if (!ProbeRuntime.STATE_READY.equals(ProbeRuntime.state())) prepareOffMain(c);
        assertEquals("state before", ProbeRuntime.STATE_READY, ProbeRuntime.state());
        assertEquals("warm result", "ready", ProbeRuntime.prepare(c));
    }
}
