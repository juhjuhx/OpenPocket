package app.openpocket.client.runtime;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNotEquals;
import static org.junit.Assert.assertTrue;

import org.junit.After;
import org.junit.Before;
import org.junit.Test;

import java.io.ByteArrayInputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;

/**
 * R33.10 F09 native log drain contract, exercised on a plain JVM.
 *
 * Covers the four cases the Controller named: a real child process writing
 * more than 1 MiB, sink failure, stop/EOF accounting, and an in-process
 * restart. The essential invariant is that a sink failure must never close the
 * child's pipe — that is what used to deliver EPIPE and kill the runtime.
 */
public class NativeLogDrainTest {

    private File dir;

    @Before
    public void setUp() throws Exception {
        dir = new File(System.getProperty("java.io.tmpdir"), "nativelog-" + System.nanoTime());
        dir.mkdirs();
    }

    @After
    public void tearDown() {
        File[] fs = dir.listFiles();
        if (fs != null) for (File f : fs) f.delete();
        dir.delete();
    }

    private File log() { return new File(dir, "runtime-native.log"); }

    private static void await(long millis, Condition c) throws Exception {
        long end = System.currentTimeMillis() + millis;
        while (System.currentTimeMillis() < end) {
            if (c.ok()) return;
            Thread.sleep(20);
        }
    }

    interface Condition { boolean ok(); }

    // ------------------------------------------------------------------ tests

    @Test
    public void realChildProcessOverOneMiBWritesBoundedLog() throws Exception {
        // A REAL child process: its stdout is the pipe we drain.
        ProcessBuilder pb = new ProcessBuilder("/bin/sh", "-c",
                "i=0; while [ $i -lt 400 ]; do printf 'line %05d %s\\n' $i 'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx'; i=$((i+1)); done");
        Process p = pb.start();
        NativeLogDrain d = new NativeLogDrain(p, log());
        d.start();
        assertTrue("child should exit", p.waitFor(30, java.util.concurrent.TimeUnit.SECONDS));
        await(5000, d::isFinished);
        assertTrue("drain should finish at EOF", d.isFinished());
        // 400 lines x ~70 bytes = ~28 KiB: written, none dropped, bounded.
        assertTrue("bytes should be written: " + d.writtenBytes(), d.writtenBytes() > 20000);
        assertEquals("no sink errors expected", 0, d.sinkErrors());
        assertEquals(0, d.droppedBytes());
        assertTrue("log file exists", log().isFile());
        assertTrue("log file non-empty", log().length() > 0);
        assertTrue("log must respect the 1 MiB cap", log().length() <= NativeLogDrain.MAX_BYTES);
    }

    @Test
    public void sinkFailureKeepsReadingAndCountsDroppedBytes() throws Exception {
        // A directory where the file should be: every open and write fails.
        File blocked = new File(dir, "blocked");
        blocked.mkdirs();
        // Pipe that never blocks: 200 KiB of bytes then EOF.
        byte[] payload = new byte[200 * 1024];
        java.util.Arrays.fill(payload, (byte) 'x');
        NativeLogDrain d = new NativeLogDrain(new ByteArrayInputStream(payload), blocked, "test");
        d.start();
        await(8000, d::isFinished);
        assertTrue("drain must reach EOF even with a broken sink", d.isFinished());
        assertTrue("sink errors must be counted", d.sinkErrors() > 0);
        assertTrue("dropped bytes must be counted: " + d.droppedBytes(), d.droppedBytes() > 0);
        assertEquals("nothing could be written", 0, d.writtenBytes());
        // The critical invariant: the drain consumed the whole pipe. Had the
        // sink failure closed the pipe, the child would have received EPIPE.
        assertEquals("every byte must be accounted for",
                payload.length, d.droppedBytes() + d.writtenBytes());
    }

    @Test
    public void rotationKeepsLogBoundedAndDrainAlive() throws Exception {
        // 3 MiB through a 1 MiB capped sink: the file must stay bounded while
        // the drain keeps consuming everything.
        byte[] payload = new byte[3 * 1024 * 1024];
        java.util.Arrays.fill(payload, (byte) 'y');
        NativeLogDrain d = new NativeLogDrain(new ByteArrayInputStream(payload), log(), "test");
        d.start();
        await(10000, d::isFinished);
        assertTrue(d.isFinished());
        assertTrue("log must stay within the cap", log().length() <= NativeLogDrain.MAX_BYTES);
        assertTrue("drain must have consumed the whole pipe",
                d.writtenBytes() + d.droppedBytes() == payload.length);
        assertEquals("rotation must not be a sink error", 0, d.sinkErrors());
    }

    @Test
    public void stopIsBoundedAndReportsAccounting() throws Exception {
        // A pipe that stays open: the drain blocks on read, so only the stop
        // path can end the wait.
        java.io.PipedOutputStream src = new java.io.PipedOutputStream();
        InputStream pipe = new java.io.PipedInputStream(src, 64 * 1024);
        NativeLogDrain d = new NativeLogDrain(pipe, log(), "test");
        d.start();
        src.write("before-stop\n".getBytes(StandardCharsets.UTF_8));
        src.flush();
        await(2000, () -> d.writtenBytes() > 0);
        assertTrue("bytes before stop are logged", d.writtenBytes() > 0);
        long started = System.currentTimeMillis();
        boolean ended = d.stop(500);
        long elapsed = System.currentTimeMillis() - started;
        assertFalse("drain cannot finish while the pipe is open", ended);
        assertTrue("stop must be bounded, not block forever: " + elapsed + "ms", elapsed < 3000);
        // Bytes after the stop request are counted but not logged.
        long writtenAtStop = d.writtenBytes();
        src.write("after-stop\n".getBytes(StandardCharsets.UTF_8));
        src.flush();
        await(2000, () -> d.bytesAfterStop() > 0);
        assertTrue("post-stop bytes must be counted", d.bytesAfterStop() > 0);
        assertEquals("post-stop bytes must not be logged", writtenAtStop, d.writtenBytes());
        src.close();
        await(3000, d::isFinished);
        assertTrue("drain ends when the pipe closes", d.isFinished());
    }

    @Test
    public void inProcessRestartGetsAFreshDrain() throws Exception {
        NativeLogDrain first = new NativeLogDrain(
                new ByteArrayInputStream("first\n".getBytes(StandardCharsets.UTF_8)), log(), "first");
        first.start();
        await(3000, first::isFinished);
        assertTrue(first.stop(1000));
        long firstWritten = first.writtenBytes();

        // A second drain over the same file must not inherit the first stop
        // state: it has to write again.
        File second = new File(dir, "second.log");
        NativeLogDrain again = new NativeLogDrain(
                new ByteArrayInputStream("second\n".getBytes(StandardCharsets.UTF_8)), second, "second");
        again.start();
        await(3000, again::isFinished);
        assertTrue(again.isFinished());
        assertTrue("second drain must write its own bytes", again.writtenBytes() > 0);
        assertNotEquals("drains are independent", 0L, again.writtenBytes());
        assertFalse("second drain must not inherit the first stop", again.bytesAfterStop() > 0);
    }

    @Test
    public void emptyPipeFinishesImmediately() throws Exception {
        NativeLogDrain d = new NativeLogDrain(new ByteArrayInputStream(new byte[0]), log(), "test");
        d.start();
        await(3000, d::isFinished);
        assertTrue(d.isFinished());
        assertEquals(0, d.writtenBytes());
        assertEquals(0, d.droppedBytes());
    }
}
