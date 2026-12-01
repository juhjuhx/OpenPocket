package app.openpocket.probe;

import android.content.Context;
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
public final class ProbeRuntime {
    public static final String TAG = "OpenPocketProbe";
    private static Process process;

    private ProbeRuntime() {}

    public static String version() { return "2.4.2"; }

    static File home(Context c) { return new File(c.getFilesDir(), "home"); }
    static File rootfs(Context c) { return new File(c.getFilesDir(), "runtime-core/rootfs"); }

    public static synchronized String prepare(Context c) {
        File marker = new File(c.getFilesDir(), "runtime-core/.installed-r06");
        File root = rootfs(c);
        if (marker.exists() && new File(root, "bin/sh").isFile()) return "ready";
        File archive = new File(c.getFilesDir(), "runtime-core/rootfs.tar.zst");
        archive.getParentFile().mkdirs();
        try (InputStream in = c.getAssets().open("runtime/rootfs.tar.zst");
             OutputStream out = new BufferedOutputStream(new FileOutputStream(archive))) {
            byte[] buf = new byte[1 << 16];
            int n;
            while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
        } catch (Exception e) {
            return "asset copy failed: " + brief(e);
        }
        root.mkdirs();
        try (InputStream zin = new ZstdInputStream(new FileInputStream(archive));
             TarArchiveInputStream tar = new TarArchiveInputStream(zin)) {
            byte[] buf = new byte[1 << 16];
            TarArchiveEntry entry;
            while ((entry = tar.getNextTarEntry()) != null) {
                File dest = new File(root, entry.getName());
                String canonical = dest.getCanonicalPath();
                if (!canonical.startsWith(root.getCanonicalPath() + File.separator)) {
                    throw new IllegalStateException("unsafe tar entry " + entry.getName());
                }
                if (entry.isDirectory()) { dest.mkdirs(); continue; }
                dest.getParentFile().mkdirs();
                try (OutputStream os = new BufferedOutputStream(new FileOutputStream(dest))) {
                    int n;
                    while ((n = tar.read(buf)) > 0) os.write(buf, 0, n);
                }
                if ((entry.getMode() & 0111) != 0) dest.setExecutable(true, false);
            }
        } catch (Exception e) {
            return "rootfs extraction failed: " + brief(e);
        }
        try { marker.createNewFile(); } catch (Exception ignored) {}
        Log.i(TAG, "rootfs prepared at " + root);
        return "prepared";
    }

    public static synchronized String start(Context c) {
        if (process != null && process.isAlive()) return "already running";
        File nd = new File(c.getApplicationInfo().nativeLibraryDir);
        File home = home(c);
        File tmp = new File(c.getCacheDir(), "probe-tmp");
        File root = rootfs(c);
        home.mkdirs(); tmp.mkdirs();
        File proot = new File(nd, "libproot.so");
        File bin = new File(nd, "libopencode2_bin.so");
        if (!proot.isFile() || !bin.isFile()) return "native libs missing";
        if (!new File(root, "bin/sh").isFile()) return "rootfs not prepared";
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
        cmd.add("serve"); cmd.add("--hostname"); cmd.add("127.0.0.1");
        cmd.add("--port"); cmd.add("4096");
        try {
            ProcessBuilder pb = new ProcessBuilder(cmd);
            pb.directory(home); pb.redirectErrorStream(true);
            pb.environment().clear(); pb.environment().putAll(env);
            process = pb.start();
            Log.i(TAG, "started " + process);
            return "started " + process;
        } catch (Exception e) {
            return "start failed: " + brief(e);
        }
    }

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
        p.destroy();
        try { if (!p.waitFor(5, TimeUnit.SECONDS)) p.destroyForcibly(); } catch (Exception ignored) {}
        process = null;
        return "stopped";
    }

    private static Process bridgeProcess;

    /** Same-device Go Bridge, executed as a static ARM64 ELF inside the same PRoot user space. */
    public static synchronized String startBridge(Context c) {
        if (bridgeProcess != null && bridgeProcess.isAlive()) return "bridge already running";
        File nd = new File(c.getApplicationInfo().nativeLibraryDir);
        File home = home(c);
        File root = rootfs(c);
        File repo = new File(home, "repo");
        File ws = new File(repo, "workspace");
        repo.mkdirs(); ws.mkdirs();
        File lib = new File(nd, "libopenpocket_bridge.so");
        File proot = new File(nd, "libproot.so");
        if (!lib.isFile() || !proot.isFile()) return "bridge binary missing";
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
        cmd.add("/opt/androc/lib/" + lib.getName());
        try {
            ProcessBuilder pb = new ProcessBuilder(cmd);
            pb.directory(home); pb.redirectErrorStream(true);
            pb.environment().clear(); pb.environment().putAll(env);
            bridgeProcess = pb.start();
            Log.i(TAG, "bridge started " + bridgeProcess);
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
        p.destroy();
        try { if (!p.waitFor(5, TimeUnit.SECONDS)) p.destroyForcibly(); } catch (Exception ignored) {}
        bridgeProcess = null;
        return "bridge stopped";
    }

    private static String password(Context c) {
        String pw = c.getSharedPreferences("probe", Context.MODE_PRIVATE).getString("pw", null);
        if (pw == null) {
            byte[] b = new byte[24]; new SecureRandom().nextBytes(b);
            pw = Base64.getUrlEncoder().withoutPadding().encodeToString(b);
            c.getSharedPreferences("probe", Context.MODE_PRIVATE).edit().putString("pw", pw).apply();
        }
        return pw;
    }
    private static String brief(Exception e) {
        String s = String.valueOf(e.getMessage());
        return s.length() > 180 ? s.substring(0, 180) : s;
    }
}
