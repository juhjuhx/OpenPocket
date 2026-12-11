package app.openpocket.client.runtime;

import android.content.Context;
import android.system.Os;
import android.system.OsConstants;
import android.util.Log;

import com.github.luben.zstd.ZstdInputStream;

import org.apache.commons.compress.archivers.tar.TarArchiveEntry;
import org.apache.commons.compress.archivers.tar.TarArchiveInputStream;

import java.io.BufferedOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.Base64;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.TimeUnit;

/** Experimental Runtime Host. No mock runtime; no product UI; no root. */
public final class OpenPocketRuntime {
    public static final String TAG = "OpenPocketRuntime";
    public static final String STATE_UNPREPARED = "UNPREPARED";
    public static final String STATE_PREPARING = "PREPARING";
    public static final String STATE_READY = "READY";
    public static final String STATE_FAILED = "FAILED";
    private static volatile String state = STATE_UNPREPARED;
    private static Process process;
    private static int runtimePid = -1;
    private static int bridgePid = -1;

    // RG339-04 / I09: bounded native log capture for the REAL runtime process.
    // The runtime's stdout/stderr are merged into one pipe; a dedicated daemon
    // thread drains it continuously so the pipe can never fill and block the
    // runtime. Content is app-private, size-capped and never leaves the device
    // except inside the redacted diagnostics ZIP.
    private static final long NATIVE_LOG_MAX_BYTES = 1L << 20; // 1 MiB
    private static final int NATIVE_LOG_MAX_LINE = 4096;
    private static volatile Thread nativeLogThread;
    private static volatile boolean nativeLogStop;
    private static File nativeLogFile;

    public static File nativeLogFile(Context c) {
        return new File(new File(c.getFilesDir(), "diagnostics"), "runtime-native.log");
    }

    // RG3310-03: the file sink is best-effort; the pipe is not. A sink failure
    // (ENOSPC, unreadable directory, failed rotation) must degrade to discarding
    // bytes, never to closing the child's pipe: closing it delivers EPIPE/SIGPIPE
    // to the runtime and kills the session. Reopen attempts back off so a full
    // volume is retried instead of hot-spinning.
    private static final long NATIVE_LOG_REOPEN_BASE_MS = 2000;
    private static final int NATIVE_LOG_REOPEN_MAX_STEP = 15;

    private static final class NativeLogSink {
        private OutputStream os;
        private long written;
        private long dropped;
        private long nextReopenAt;
        private int failures;

        void open(File f) {
            try {
                os = new BufferedOutputStream(new FileOutputStream(f, false));
                written = 0;
            } catch (Exception e) {
                os = null;
                scheduleReopen();
                Log.w(TAG, "native log sink unavailable; discarding: " + brief(e));
            }
        }

        private void scheduleReopen() {
            failures++;
            nextReopenAt = System.currentTimeMillis()
                    + NATIVE_LOG_REOPEN_BASE_MS * Math.min(failures, NATIVE_LOG_REOPEN_MAX_STEP);
        }

        /** Writes one chunk; any sink error degrades to discard, never throws. */
        void write(byte[] b, int n, File f) {
            if (os == null) {
                if (System.currentTimeMillis() >= nextReopenAt) open(f);
                if (os == null) { dropped += n; return; }
            }
            try {
                if (written + n > NATIVE_LOG_MAX_BYTES) {
                    close();
                    open(f);
                    if (os == null) { dropped += n; return; }
                }
                os.write(b, 0, n);
                written += n;
            } catch (Exception e) {
                close();
                scheduleReopen();
                dropped += n;
                Log.w(TAG, "native log write failed; discarding: " + brief(e));
            }
        }

        void close() {
            OutputStream o = os;
            os = null;
            if (o != null) {
                try { o.flush(); } catch (Exception ignored) { }
                try { o.close(); } catch (Exception ignored) { }
            }
        }
    }

    /** Drains the runtime pipe forever; bounded by NATIVE_LOG_MAX_BYTES rotation. */
    private static void startNativeLogDrain(final Context c, final Process p) {
        nativeLogStop = false;
        nativeLogFile = nativeLogFile(c);
        nativeLogFile.getParentFile().mkdirs();
        final File file = nativeLogFile;
        Thread t = new Thread(() -> {
            final NativeLogSink sink = new NativeLogSink();
            sink.open(file);
            byte[] buf = new byte[NATIVE_LOG_MAX_LINE];
            int n;
            // Read to EOF even after a stop request: the pipe belongs to the
            // child, and abandoning it early would block the runtime instead.
            try (InputStream is = p.getInputStream()) {
                while ((n = is.read(buf)) != -1) {
                    if (nativeLogStop) {
                        sink.close();
                        sink.dropped += n;
                        continue;
                    }
                    sink.write(buf, n, file);
                }
            } catch (Exception e) {
                Log.w(TAG, "native log drain stopped: " + brief(e));
            } finally {
                sink.close();
                if (sink.dropped > 0) Log.i(TAG, "native log dropped bytes: " + sink.dropped);
            }
        }, "opencode-native-log");
        t.setDaemon(true);
        nativeLogThread = t;
        t.start();
    }

    /** Stops the drain thread; the pipe closes when the process exits. */
    private static void stopNativeLogDrain() {
        nativeLogStop = true;
        Thread t = nativeLogThread;
        if (t != null) t.interrupt();
        nativeLogThread = null;
    }

    private OpenPocketRuntime() {}

    public static String version() { return "2.4.2"; }
    public static String state() { return state; }

    /** Androc-compatible PRoot temp/loader paths; avoids the baked-in Termux tmp path. */
    private static void addProotEnv(Context c, File nd, Map<String, String> env) {
        File tmp = new File(c.getCacheDir(), "tmp/musl");
        if (!tmp.isDirectory()) tmp.mkdirs();
        env.put("PROOT_TMP_DIR", tmp.getAbsolutePath());
        env.put("PROOT_LOADER", new File(nd, "libproot_loader.so").getAbsolutePath());
    }

    public static File home(Context c) { return new File(c.getFilesDir(), "home"); }
    public static File rootfs(Context c) { return new File(c.getFilesDir(), "runtime-core/rootfs"); }

    public static synchronized String prepare(Context c) {
        // TAR entries carry a "rootfs/" prefix; extract into runtime-core/ so the
        // result is runtime-core/rootfs/... (same layout as the Androc reference).
        File staging = new File(c.getFilesDir(), "runtime-core");
        File marker = new File(staging, ".installed-r06");
        File root = rootfs(c);
        if (STATE_READY.equals(state) || (marker.exists() && requiredFilesPresent(root))) {
            state = STATE_READY;
            return "ready";
        }
        if (STATE_PREPARING.equals(state)) return "preparing";
        state = STATE_PREPARING;
        final long attempt = System.nanoTime();
        diag("PREPARE_ENTER", attempt, 0, 0, staging.getAbsolutePath(), attempt);
        File archive = new File(staging, "rootfs.tar.zst");
        staging.mkdirs();
        try (InputStream in = c.getAssets().open("runtime/rootfs.tar.zst");
             OutputStream out = new BufferedOutputStream(new FileOutputStream(archive))) {
            byte[] buf = new byte[1 << 16];
            int n;
            while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
            diag("ASSET_OPENED", attempt, 0, archive.length(), archive.getName(), System.nanoTime());
        } catch (Exception e) {
            state = STATE_FAILED;
            diag("PREPARE_ERROR", attempt, 0, 0, "asset copy: " + brief(e), System.nanoTime());
            return "asset copy failed: " + brief(e);
        }
        final String stagingCanonical;
        try { stagingCanonical = staging.getCanonicalPath(); }
        catch (Exception e) {
            state = STATE_FAILED;
            diag("PREPARE_ERROR", attempt, 0, 0, brief(e), System.nanoTime());
            return "staging path failed: " + brief(e);
        }
        long entries = 0, written = 0, lastLog = System.nanoTime();
        try (InputStream zin = new ZstdInputStream(new FileInputStream(archive));
             TarArchiveInputStream tar = new TarArchiveInputStream(zin)) {
            diag("DECODER_READY", attempt, 0, 0, "", System.nanoTime());
            byte[] buf = new byte[1 << 16];
            TarArchiveEntry entry;
            while ((entry = tar.getNextTarEntry()) != null) {
                entries++;
                File dest = new File(staging, entry.getName());
                if (!within(dest, stagingCanonical)) {
                    throw new IllegalStateException("unsafe tar entry " + entry.getName());
                }
                if (entries == 1) diag("TAR_FIRST_ENTRY", attempt, entries, written, entry.getName(), System.nanoTime());
                if (entry.isDirectory()) { dest.mkdirs(); continue; }
                File parent = dest.getParentFile();
                if (parent != null) parent.mkdirs();
                if (entry.isSymbolicLink()) {
                    // Guest semantics: absolute link target is relative to the rootfs
                    // itself, relative target is relative to the link's directory.
                    // Validation resolves both against staging; the link itself keeps
                    // the raw target so PRoot can translate guest absolute paths.
                    String link = entry.getLinkName();
                    File resolved = link.startsWith(File.separator)
                        ? new File(staging, link.substring(1))
                        : new File(parent, link);
                    if (!within(resolved, stagingCanonical)) {
                        throw new IllegalStateException("unsafe symlink target " + link);
                    }
                    dest.delete();
                    java.nio.file.Files.deleteIfExists(dest.toPath());
                    Os.symlink(link, dest.getAbsolutePath());
                } else if (entry.isLink()) {
                    // GNU tar hardlink targets are relative to the archive root.
                    File target = new File(staging, entry.getLinkName());
                    if (!within(target, stagingCanonical)) {
                        throw new IllegalStateException("unsafe hardlink target " + entry.getLinkName());
                    }
                    java.nio.file.Files.deleteIfExists(dest.toPath());
                    try {
                        Os.link(target.getAbsolutePath(), dest.getAbsolutePath());
                    } catch (Exception linkErr) {
                        // Android app-private storage can deny linkat() with EACCES.
                        // Materialize the same bytes instead of skipping the entry;
                        // inode sharing is an optimization, not tar data semantics.
                        diag("TAR_LINK_FALLBACK", attempt, entries, written,
                            entry.getLinkName() + " : " + brief(linkErr), System.nanoTime());
                        try (InputStream is = new FileInputStream(target);
                             OutputStream os = new BufferedOutputStream(new FileOutputStream(dest))) {
                            int n;
                            while ((n = is.read(buf)) > 0) { os.write(buf, 0, n); written += n; }
                        }
                    }
                } else {
                    java.nio.file.Files.deleteIfExists(dest.toPath());
                    try (OutputStream os = new BufferedOutputStream(new FileOutputStream(dest))) {
                        int n;
                        while ((n = tar.read(buf)) > 0) { os.write(buf, 0, n); written += n; }
                    }
                    if ((entry.getMode() & 0111) != 0) dest.setExecutable(true, false);
                }
                long now = System.nanoTime();
                if (entries % 250 == 0 || now - lastLog > 5_000_000_000L) {
                    diag("TAR_PROGRESS", attempt, entries, written, entry.getName(), now);
                    lastLog = now;
                }
            }
            diag("TAR_COMPLETE", attempt, entries, written, "", System.nanoTime());
        } catch (Exception e) {
            state = STATE_FAILED;
            diag("PREPARE_ERROR", attempt, entries, written, brief(e), System.nanoTime());
            deleteTree(staging);
            return "rootfs extraction failed: " + brief(e);
        }
        if (!requiredFilesPresent(root)) {
            state = STATE_FAILED;
            diag("PREPARE_ERROR", attempt, entries, written, "required files missing", System.nanoTime());
            deleteTree(staging);
            return "rootfs verification failed: required files missing";
        }
        try { marker.createNewFile(); } catch (Exception ignored) {}
        state = STATE_READY;
        diag("REQUIRED_FILES_VERIFIED", attempt, entries, written, "", System.nanoTime());
        diag("ROOTFS_READY", attempt, entries, written, "", System.nanoTime());
        return "prepared";
    }

    private static boolean within(File f, String stagingCanonical) throws Exception {
        String p = f.getCanonicalPath();
        return p.equals(stagingCanonical) || p.startsWith(stagingCanonical + File.separator);
    }

    /** Only clears this Runtime staging scope; never touches home/repo/journal/credentials. */
    private static void deleteTree(File f) {
        if (java.nio.file.Files.isSymbolicLink(f.toPath()) || f.isFile()) { f.delete(); return; }
        File[] kids = f.listFiles();
        if (kids != null) for (File k : kids) deleteTree(k);
        f.delete();
    }

    private static boolean requiredFilesPresent(File root) {
        // sh is a symlink to /bin/busybox: host-side isFile() follows it and fails.
        return existsNoFollow(new File(root, "bin/sh"))
            && existsNoFollow(new File(root, "bin/busybox"))
            && existsNoFollow(new File(root, "lib/ld-musl-aarch64.so.1"))
            && existsNoFollow(new File(root, "usr/bin/node"))
            && existsNoFollow(new File(root, "usr/bin/python3"));
    }

    private static boolean existsNoFollow(File f) {
        return java.nio.file.Files.exists(f.toPath(), java.nio.file.LinkOption.NOFOLLOW_LINKS);
    }

    private static void diag(String tag, long attempt, long entries, long bytes, String detail, long now) {
        Log.i(TAG, tag + " attempt=" + attempt + " entries=" + entries + " bytes=" + bytes
            + " elapsed_ms=" + ((now - attempt) / 1_000_000) + " last=" + detail);
    }

    public static synchronized String start(Context c) {
        if (process != null && process.isAlive()) return "already running";
        File nd = new File(c.getApplicationInfo().nativeLibraryDir);
        File home = home(c);
        File tmp = new File(c.getCacheDir(), "runtime-tmp");
        File root = rootfs(c);
        home.mkdirs(); tmp.mkdirs();
        File proot = new File(nd, "libproot.so");
        File bin = new File(nd, "libopencode2_bin.so");
        if (!proot.isFile() || !bin.isFile()) return "native libs missing";
        if (!STATE_READY.equals(state) || !existsNoFollow(new File(root, "bin/sh"))) return "rootfs not prepared";
        String pw = password(c);
        Map<String, String> env = new HashMap<>();
        env.put("HOME", home.getAbsolutePath());
        env.put("PATH", "/bin:/usr/bin:/sbin:/opt/androc/lib");
        env.put("TMPDIR", tmp.getAbsolutePath());
        env.put("XDG_CONFIG_HOME", new File(home, ".config").getAbsolutePath());
        env.put("XDG_DATA_HOME", new File(home, ".local/share").getAbsolutePath());
        env.put("XDG_CACHE_HOME", new File(home, ".cache").getAbsolutePath());
        env.put("XDG_STATE_HOME", new File(home, ".local/state").getAbsolutePath());
        env.put("LD_LIBRARY_PATH", nd.getAbsolutePath());
        env.put("OPENCODE_SERVER_USERNAME", "opencode");
        env.put("OPENCODE_SERVER_PASSWORD", pw);
        env.put("OPENCODE_DISABLE_AUTOUPDATE", "1");
        addProotEnv(c, nd, env);
        StringBuilder script = new StringBuilder();
        for (Map.Entry<String, String> e : env.entrySet()) {
            script.append("export ").append(e.getKey()).append("='")
                  .append(e.getValue().replace("'", "'\\''")).append("'; ");
        }
        File pidFile = new File(c.getCacheDir(), "runtime.pid");
        pidFile.delete();
        script.insert(0, "echo $$ > '" + pidFile.getAbsolutePath() + "'; ");
        script.append("exec \"$@\"");
        List<String> cmd = new ArrayList<>();
        cmd.add("/system/bin/sh"); cmd.add("-c"); cmd.add(script.toString());
        cmd.add("opencode"); cmd.add(proot.getAbsolutePath());
        cmd.add("--kill-on-exit"); cmd.add("-r"); cmd.add(root.getAbsolutePath());
        cmd.add("-b"); cmd.add(home.getAbsolutePath() + ":" + home.getAbsolutePath());
        cmd.add("-b"); cmd.add(nd.getAbsolutePath() + ":/opt/androc/lib");
        cmd.add("-b"); cmd.add("/dev:/dev"); cmd.add("-b"); cmd.add("/proc:/proc");
        cmd.add("-b"); cmd.add("/sys:/sys"); cmd.add("-b"); cmd.add("/system:/system");
        cmd.add("-w"); cmd.add(home.getAbsolutePath());
        cmd.add("/opt/androc/lib/" + bin.getName());
        cmd.add("serve"); cmd.add("--hostname"); cmd.add("127.0.0.1");
        cmd.add("--port"); cmd.add("4096");
        try {
            ProcessBuilder pb = new ProcessBuilder(cmd);
            pb.directory(home); pb.redirectErrorStream(true);
            pb.environment().clear(); pb.environment().putAll(env);
            process = pb.start();
            runtimePid = readPid(pidFile);
            startNativeLogDrain(c, process);
            Log.i(TAG, "started " + process + " pid=" + runtimePid);
            return "started " + process;
        } catch (Exception e) {
            return "start failed: " + brief(e);
        }
    }

    /** Runs the real ARM64 OpenCode ELF under PRoot; returns actual stdout+exit code. */
    public static String versionCheck(Context c) {
        File nd = new File(c.getApplicationInfo().nativeLibraryDir);
        File home = home(c);
        File tmp = new File(c.getCacheDir(), "runtime-tmp");
        File root = rootfs(c);
        home.mkdirs(); tmp.mkdirs();
        File proot = new File(nd, "libproot.so");
        File bin = new File(nd, "libopencode2_bin.so");
        if (!proot.isFile() || !bin.isFile()) return "native libs missing";
        if (!STATE_READY.equals(state) || !existsNoFollow(new File(root, "bin/sh"))) return "rootfs not prepared";
        Map<String, String> env = new HashMap<>();
        env.put("HOME", home.getAbsolutePath());
        env.put("PATH", "/bin:/usr/bin:/sbin:/opt/androc/lib");
        env.put("TMPDIR", tmp.getAbsolutePath());
        env.put("XDG_CONFIG_HOME", new File(home, ".config").getAbsolutePath());
        env.put("XDG_DATA_HOME", new File(home, ".local/share").getAbsolutePath());
        env.put("XDG_CACHE_HOME", new File(home, ".cache").getAbsolutePath());
        env.put("XDG_STATE_HOME", new File(home, ".local/state").getAbsolutePath());
        env.put("LD_LIBRARY_PATH", nd.getAbsolutePath());
        env.put("OPENCODE_DISABLE_AUTOUPDATE", "1");
        addProotEnv(c, nd, env);
        StringBuilder script = new StringBuilder();
        for (Map.Entry<String, String> e : env.entrySet()) {
            script.append("export ").append(e.getKey()).append("='")
                  .append(e.getValue().replace("'", "'\\''")).append("'; ");
        }
        script.append("exec \"$@\"");
        List<String> cmd = new ArrayList<>();
        cmd.add("/system/bin/sh"); cmd.add("-c"); cmd.add(script.toString());
        cmd.add("opencode"); cmd.add(proot.getAbsolutePath());
        cmd.add("--kill-on-exit"); cmd.add("-r"); cmd.add(root.getAbsolutePath());
        cmd.add("-b"); cmd.add(home.getAbsolutePath() + ":" + home.getAbsolutePath());
        cmd.add("-b"); cmd.add(nd.getAbsolutePath() + ":/opt/androc/lib");
        cmd.add("-b"); cmd.add("/dev:/dev"); cmd.add("-b"); cmd.add("/proc:/proc");
        cmd.add("-b"); cmd.add("/sys:/sys"); cmd.add("-b"); cmd.add("/system:/system");
        cmd.add("-w"); cmd.add(home.getAbsolutePath());
        cmd.add("/opt/androc/lib/" + bin.getName());
        cmd.add("--version");
        try {
            ProcessBuilder pb = new ProcessBuilder(cmd);
            pb.directory(home); pb.redirectErrorStream(true);
            pb.environment().clear(); pb.environment().putAll(env);
            Process p = pb.start();
            java.io.InputStream is = p.getInputStream();
            StringBuilder out = new StringBuilder();
            byte[] buf = new byte[4096];
            long deadline = System.nanoTime() + 90_000_000_000L;
            while (System.nanoTime() < deadline) {
                while (is.available() > 0) {
                    int n = is.read(buf);
                    if (n < 0) break;
                    out.append(new String(buf, 0, n, StandardCharsets.UTF_8));
                }
                if (!p.isAlive()) break;
                Thread.sleep(50);
            }
            while (is.available() > 0) {
                int n = is.read(buf);
                if (n < 0) break;
                out.append(new String(buf, 0, n, StandardCharsets.UTF_8));
            }
            if (p.isAlive()) p.destroyForcibly();
            int rc = p.waitFor();
            String s = out.toString().trim();
            if (s.length() > 400) s = s.substring(0, 400);
            return "exit=" + rc + " output=" + s;
        } catch (Exception e) { return "version failed: " + brief(e); }
    }

    /** Internal HTTP probe for instrumentation; no new exported endpoint is added. */
    public static String http(String method, String url, String auth, String body) {
        return http(method, url, auth, body, 12000);
    }

    /**
     * Same probe with an explicit read timeout. The first 401 after a cold server start can take
     * several seconds under PRoot on an emulator (measured 3.7 s warm, >12 s on a freshly booted
     * emulator); a timeout here must surface as a failure, not as "not 200".
     */
    public static String http(String method, String url, String auth, String body, int readTimeoutMs) {
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL(url).openConnection();
            conn.setRequestMethod(method);
            conn.setConnectTimeout(3000); conn.setReadTimeout(readTimeoutMs);
            if (auth != null) conn.setRequestProperty("Authorization", auth);
            if (body != null) {
                conn.setDoOutput(true);
                conn.setRequestProperty("Content-Type", "application/json");
                conn.getOutputStream().write(body.getBytes(StandardCharsets.UTF_8));
            }
            int code = conn.getResponseCode();
            java.io.InputStream is = code < 400 ? conn.getInputStream() : conn.getErrorStream();
            StringBuilder sb = new StringBuilder();
            if (is != null) {
                byte[] buf = new byte[4096]; int n;
                while ((n = is.read(buf)) > 0 && sb.length() < 2000) sb.append(new String(buf, 0, n, StandardCharsets.UTF_8));
                if (sb.length() > 1200) sb.setLength(1200);
            }
            String challenge = conn.getHeaderField("WWW-Authenticate");
            return "HTTP " + code + (challenge == null ? "" : " challenge=" + challenge)
                + " body=" + sb.toString().trim();
        } catch (Exception e) { return "http failed: " + brief(e); }
        finally { if (conn != null) conn.disconnect(); }
    }

    public static boolean running() { return process != null && process.isAlive(); }
    public static boolean bridgeRunning() { return bridgeProcess != null && bridgeProcess.isAlive(); }

    public static String health(Context c) {
        HttpURLConnection conn = null;
        try {
            URL url = new URL("http://127.0.0.1:4096/api/model");
            conn = (HttpURLConnection) url.openConnection();
            conn.setConnectTimeout(2000); conn.setReadTimeout(4000);
            String auth = Base64.getEncoder().encodeToString(
                ("opencode:" + password(c)).getBytes(StandardCharsets.UTF_8));
            conn.setRequestProperty("Authorization", "Basic " + auth);
            int code = conn.getResponseCode();
            return "HTTP " + code;
        } catch (Exception e) {
            return "health failed: " + brief(e);
        } finally { if (conn != null) conn.disconnect(); }
    }

    public static synchronized String stop() {
        if (process == null) return "not running";
        Process p = process;
        terminateOwned(p, runtimePid);
        killOwnedByCmdline("libopencode2_bin.so");
        stopNativeLogDrain();
        process = null;
        runtimePid = -1;
        return "stopped";
    }

    /** Kills only processes owned by our UID whose cmdline matches our own ELF token. */
    private static void killOwnedByCmdline(String token) {
        int uid = Os.getuid();
        int me = Os.getpid();
        File[] procs = new File("/proc").listFiles();
        if (procs == null) return;
        List<Integer> victims = new ArrayList<>();
        for (File d : procs) {
            String n = d.getName();
            if (!d.isDirectory() || !n.matches("\\d+")) continue;
            int pid;
            try { pid = Integer.parseInt(n); } catch (Exception ignored) { continue; }
            if (pid == me) continue;
            try {
                String status = readAll(new File(d, "status"));
                boolean mine = false;
                for (String line : status.split("\\n")) {
                    if (line.startsWith("Uid:")) {
                        String[] p = line.trim().split("\\s+");
                        if (p.length > 1 && Integer.parseInt(p[1]) == uid) mine = true;
                        break;
                    }
                }
                if (!mine) continue;
                if (readAll(new File(d, "cmdline")).replace('\0', ' ').contains(token)) victims.add(pid);
            } catch (Exception ignored) {}
        }
        for (int pid : victims) { try { Os.kill(pid, OsConstants.SIGTERM); } catch (Exception ignored) {} }
        try { Thread.sleep(500); } catch (InterruptedException ignored) {}
        for (int pid : victims) { try { Os.kill(pid, OsConstants.SIGKILL); } catch (Exception ignored) {} }
        if (!victims.isEmpty()) Log.i(TAG, "terminated owned tracees=" + victims);
    }

    private static String readAll(File f) throws Exception {
        StringBuilder sb = new StringBuilder();
        try (java.io.BufferedReader r = new java.io.BufferedReader(new java.io.FileReader(f))) {
            String line;
            while ((line = r.readLine()) != null && sb.length() < 8192) sb.append(line).append('\n');
        }
        return sb.toString();
    }

    /** Terminates only descendants of our own Process; never scans or kills other apps. */
    private static void terminateOwned(Process p, int pid) {
        signalDescendants(pid, OsConstants.SIGTERM, 3);
        p.destroy();
        try {
            if (!p.waitFor(3, TimeUnit.SECONDS)) {
                signalDescendants(pid, OsConstants.SIGKILL, 3);
                p.destroyForcibly();
                p.waitFor(3, TimeUnit.SECONDS);
            }
        } catch (Exception ignored) {}
        signalDescendants(pid, OsConstants.SIGKILL, 3);
    }

    private static int readPid(File f) {
        long end = System.nanoTime() + 2_000_000_000L;
        while (System.nanoTime() < end) {
            try (java.io.BufferedReader r = new java.io.BufferedReader(new java.io.FileReader(f))) {
                String s = r.readLine();
                if (s != null && s.trim().length() > 0) return Integer.parseInt(s.trim());
            } catch (Exception ignored) {}
            try { Thread.sleep(50); } catch (InterruptedException ignored) { break; }
        }
        return -1;
    }

    private static void signalDescendants(int pid, int sig, int depth) {
        if (depth <= 0 || pid <= 0) return;
        File f = new File("/proc/" + pid + "/task/" + pid + "/children");
        if (!f.isFile()) return;
        String line = "";
        try (java.io.BufferedReader r = new java.io.BufferedReader(new java.io.FileReader(f))) {
            String s = r.readLine();
            if (s != null) line = s.trim();
        } catch (Exception ignored) { return; }
        for (String part : line.split("\\s+")) {
            if (part.isEmpty()) continue;
            try {
                int child = Integer.parseInt(part);
                signalDescendants(child, sig, depth - 1);
                Os.kill(child, sig);
            } catch (Exception ignored) {}
        }
    }

    private static Process bridgeProcess;

    /** Same-device Go Bridge, executed as a static ARM64 ELF inside the same PRoot user space. */
    public static synchronized String startBridge(Context c) {
        if (bridgeProcess != null && bridgeProcess.isAlive()) return "bridge already running";
        File nd = new File(c.getApplicationInfo().nativeLibraryDir);
        File home = home(c);
        File repo = new File(home, "repo");
        File ws = new File(repo, "workspace");
        repo.mkdirs(); ws.mkdirs();
        // Static CGO_ENABLED=0 ELF needs no PRoot; running it directly keeps the
        // bridge process identical to the one we own and can terminate.
        File lib = new File(nd, "libopenpocket_bridge.so");
        if (!lib.isFile()) return "bridge binary missing";
        String auth = "Basic " + Base64.getEncoder().encodeToString(
            ("opencode:" + password(c)).getBytes(StandardCharsets.UTF_8));
        Map<String, String> env = new HashMap<>();
        env.put("HOME", home.getAbsolutePath());
        env.put("PATH", "/bin:/usr/bin:/sbin:/opt/androc/lib");
        env.put("LD_LIBRARY_PATH", nd.getAbsolutePath());
        env.put("OPENCODE_DISABLE_AUTOUPDATE", "1");
        env.put("POCKET_RUNTIME_URL", "http://127.0.0.1:4096");
        env.put("POCKET_RUNTIME_AUTH", auth);
        env.put("POCKET_RUNTIME_AGENT", "plan");
        env.put("POCKET_REPO_ROOT", repo.getAbsolutePath());
        env.put("POCKET_RUNTIME_WORKSPACE", ws.getAbsolutePath());
        env.put("POCKET_ENABLE_LIVE", "yes");
        env.put("POCKET_PORT", "8787");
        // Local-auth mode: the WebView reaches the bridge only with this
        // credential. It is a separate secret from the OpenCode runtime
        // password and is never written into the web assets or the runtime
        // child process.
        env.put("POCKET_LOCAL_AUTH", "required");
        env.put("POCKET_LOCAL_PASSWORD", bridgeSecret(c));
        addProotEnv(c, nd, env);
        List<String> cmd = new ArrayList<>();
        cmd.add(lib.getAbsolutePath());
        try {
            ProcessBuilder pb = new ProcessBuilder(cmd);
            pb.directory(home); pb.redirectErrorStream(true);
            // RG339-04: the bridge log must live in app-private storage and stay
            // bounded. The old code appended forever to the external cache.
            File bridgeLog = new File(new File(c.getFilesDir(), "diagnostics"), "bridge.log");
            bridgeLog.getParentFile().mkdirs();
            if (bridgeLog.length() > (1L << 20)) {
                File rotated = new File(bridgeLog.getParentFile(), "bridge.log.1");
                if (rotated.exists()) rotated.delete();
                bridgeLog.renameTo(rotated);
            }
            pb.redirectOutput(ProcessBuilder.Redirect.appendTo(bridgeLog));
            pb.environment().clear(); pb.environment().putAll(env);
            bridgeProcess = pb.start();
            bridgePid = -1; // direct ELF: the Process itself is the listener
            Log.i(TAG, "bridge started " + bridgeProcess + " log=" + bridgeLog.getAbsolutePath());
            // Auth value is never logged.
            return "bridge started";
        } catch (Exception e) { return "bridge start failed: " + brief(e); }
    }

    public static String bridgeHealth(Context c) {
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL("http://127.0.0.1:8787/pocket/status").openConnection();
            conn.setConnectTimeout(2000); conn.setReadTimeout(4000);
            int code = conn.getResponseCode();
            return "HTTP " + code;
        } catch (Exception e) { return "bridge health failed: " + brief(e); }
        finally { if (conn != null) conn.disconnect(); }
    }

    public static synchronized String stopBridge() {
        if (bridgeProcess == null) return "bridge not running";
        Process p = bridgeProcess;
        terminateOwned(p, bridgePid);
        bridgeProcess = null;
        bridgePid = -1;
        return "bridge stopped";
    }

    private static String password(Context c) {
        String pw = c.getSharedPreferences("runtime", Context.MODE_PRIVATE).getString("pw", null);
        if (pw == null) {
            byte[] b = new byte[24]; new SecureRandom().nextBytes(b);
            pw = Base64.getUrlEncoder().withoutPadding().encodeToString(b);
            c.getSharedPreferences("runtime", Context.MODE_PRIVATE).edit().putString("pw", pw).apply();
        }
        return pw;
    }

    /**
     * Credential for the on-device Go bridge, distinct from the OpenCode runtime
     * password. Generated once per install with 32 bytes of SecureRandom entropy
     * and kept in app-private storage. Never logged, never placed in a URL, never
     * written into web assets.
     */
    public static String bridgeSecret(Context c) {
        String s = c.getSharedPreferences("runtime", Context.MODE_PRIVATE).getString("bridge", null);
        if (s == null || s.length() < 24) {
            byte[] b = new byte[32]; new SecureRandom().nextBytes(b);
            s = Base64.getUrlEncoder().withoutPadding().encodeToString(b);
            c.getSharedPreferences("runtime", Context.MODE_PRIVATE).edit().putString("bridge", s).apply();
        }
        return s;
    }

    /** Basic credential the WebView must present to the bridge. Never logged. */
    public static String bridgeAuthorization(Context c) {
        return "Basic " + Base64.getEncoder().encodeToString(
            ("pocket:" + bridgeSecret(c)).getBytes(StandardCharsets.UTF_8));
    }

    /** Confirms the bridge answers an authenticated request; used before showing the workbench. */
    public static String bridgeReady(Context c) {
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL("http://127.0.0.1:8787/pocket/status").openConnection();
            conn.setConnectTimeout(2000); conn.setReadTimeout(6000);
            conn.setRequestProperty("Authorization", bridgeAuthorization(c));
            int code = conn.getResponseCode();
            if (code != 200) return "HTTP " + code;
            java.io.InputStream is = conn.getInputStream();
            byte[] buf = new byte[2048];
            int n = is.read(buf);
            return "HTTP " + code + " body=" + (n > 0 ? new String(buf, 0, n, StandardCharsets.UTF_8).trim() : "");
        } catch (Exception e) {
            return "bridge ready check failed: " + brief(e);
        } finally { if (conn != null) conn.disconnect(); }
    }

    private static String brief(Exception e) {
        String s = String.valueOf(e.getMessage());
        return s.length() > 180 ? s.substring(0, 180) : s;
    }
}
