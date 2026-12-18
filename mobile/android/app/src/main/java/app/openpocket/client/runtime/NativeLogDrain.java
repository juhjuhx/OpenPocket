package app.openpocket.client.runtime;

import java.io.BufferedOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * Bounded native log drain for one runtime child process (R33.10 F09 / D03).
 *
 * Contract:
 *  - The child's stdout/stderr pipe is drained continuously until EOF, so the
 *    runtime can never block on a full pipe and never receives EPIPE because of
 *    a logging failure.
 *  - The file sink is strictly best-effort. A sink error (ENOSPC, missing
 *    directory, failed rotation) degrades to discarding bytes with exponential
 *    backoff; it never closes the pipe.
 *  - Stop state is per-instance, not static: a stop request for one runtime
 *    process cannot affect a later process in the same app process, and an
 *    in-process restart always gets a fresh drain.
 *  - Stopping is bounded: {@link #stop(long)} joins the drain thread with a
 *    timeout and reports whether it ended. A drain that cannot stop because the
 *    child still holds the pipe is reported, not silently abandoned.
 *  - Byte accounting distinguishes written bytes from dropped bytes and from
 *    bytes read after the stop request, so a truncated log is never mistaken
 *    for a complete one.
 *
 * Deliberately free of Android imports so the whole contract is unit-testable
 * on a plain JVM.
 */
public final class NativeLogDrain {

    public static final long MAX_BYTES = 1L << 20; // 1 MiB per file
    public static final int CHUNK = 4096;
    static final long REOPEN_BASE_MS = 2000;
    static final int REOPEN_MAX_STEP = 15;

    private final InputStream pipe;
    private final File file;
    private final Thread thread;
    private final Object lock = new Object();

    private volatile boolean stopRequested;
    private volatile boolean finished;
    private volatile long written;
    private volatile long dropped;
    private volatile long afterStop;
    private volatile long sinkErrors;
    private volatile long closeErrors;

    private OutputStream os;
    private long fileBytes;
    private int failures;
    private long nextReopenAt;

    public NativeLogDrain(Process process, File file) {
        this(process.getInputStream(), file, "opencode-native-log");
    }

    NativeLogDrain(InputStream pipe, File file, String name) {
        this.pipe = pipe;
        this.file = file;
        this.thread = new Thread(this::run, name);
        this.thread.setDaemon(true);
    }

    public void start() { thread.start(); }

    /** Request a stop and wait at most {@code millis} for the drain to end.
     *  <p>The flush is deliberately NOT done here: a stalled sink (a full disk
     *  or a wedged FUSE mount) can block a flush indefinitely, and doing it
     *  under the lock would make the stop itself unbounded. The drain thread
     *  flushes on its own way out, and a stop that times out still leaves a
     *  daemon thread that finishes when the child exits.
     *  @return true when the drain thread has ended within the budget. */
    public boolean stop(long millis) {
        stopRequested = true;
        if (millis <= 0) return finished;
        long deadline = System.currentTimeMillis() + millis;
        try {
            thread.join(millis);
            // join can return early on a spurious wakeup; only report success
            // when the thread really ended or the budget is spent.
            while (!finished && System.currentTimeMillis() < deadline) {
                thread.join(Math.max(1, deadline - System.currentTimeMillis()));
            }
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        return finished;
    }

    public boolean isFinished() { return finished; }
    /** Bytes actually written to the log file. */
    public long writtenBytes() { return written; }
    /** Bytes discarded because the sink was unavailable. */
    public long droppedBytes() { return dropped; }
    /** Bytes read after the stop request; they are intentionally not logged. */
    public long bytesAfterStop() { return afterStop; }
    /** Number of sink failures observed (each schedules a backoff reopen). */
    public long sinkErrors() { return sinkErrors; }
    /** Flush/close failures while releasing the sink: the log tail is short. */
    public long closeErrors() { return closeErrors; }

    private void run() {
        openSink();
        byte[] buf = new byte[CHUNK];
        int n;
        try {
            // Read to EOF regardless of the stop request: the pipe belongs to
            // the child, and abandoning it early would block the runtime.
            while ((n = pipe.read(buf)) != -1) {
                if (stopRequested) { afterStop += n; continue; }
                writeChunk(buf, n);
            }
        } catch (Exception e) {
            // A broken pipe means the child is gone; that is a normal end.
        } finally {
            closeSink();
            finished = true;
        }
    }

    private void openSink() {
        synchronized (lock) {
            try {
                File parent = file.getParentFile();
                if (parent != null) parent.mkdirs();
                os = new BufferedOutputStream(new FileOutputStream(file, false));
                fileBytes = 0;
            } catch (Exception e) {
                os = null;
                scheduleReopen();
            }
        }
    }

    private void scheduleReopen() {
        failures++;
        sinkErrors++;
        nextReopenAt = System.currentTimeMillis() + REOPEN_BASE_MS * Math.min(failures, REOPEN_MAX_STEP);
    }

    private void writeChunk(byte[] b, int n) {
        synchronized (lock) {
            if (os == null) {
                if (System.currentTimeMillis() >= nextReopenAt) openSinkLocked();
                if (os == null) { dropped += n; return; }
            }
            try {
                if (fileBytes + n > MAX_BYTES) {
                    closeSinkLocked();
                    openSinkLocked();
                    if (os == null) { dropped += n; return; }
                }
                os.write(b, 0, n);
                fileBytes += n;
                written += n;
            } catch (Exception e) {
                closeSinkLocked();
                scheduleReopen();
                dropped += n;
            }
        }
    }

    /** openSink without re-taking the lock; callers already hold it. */
    private void openSinkLocked() {
        try {
            File parent = file.getParentFile();
            if (parent != null) parent.mkdirs();
            os = new BufferedOutputStream(new FileOutputStream(file, false));
            fileBytes = 0;
        } catch (Exception e) {
            os = null;
            scheduleReopen();
        }
    }

    private void closeSink() {
        synchronized (lock) { closeSinkLocked(); }
    }

    private void closeSinkLocked() {
        OutputStream o = os;
        os = null;
        if (o != null) {
            // Flush and close errors are counted, not swallowed: a sink that
            // fails on the way out means the tail of the log is missing, and
            // the caller should be able to see that in the diagnostics rather
            // than discovering a short log later.
            try { o.flush(); } catch (Exception e) { closeErrors++; }
            try { o.close(); } catch (Exception e) { closeErrors++; }
        }
    }
}
