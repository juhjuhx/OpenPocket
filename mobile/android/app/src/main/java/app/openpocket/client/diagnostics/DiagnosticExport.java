package app.openpocket.client.diagnostics;

import java.io.BufferedOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.Enumeration;
import java.util.HashMap;
import java.util.Map;
import java.util.zip.CRC32;
import java.util.zip.ZipEntry;
import java.util.zip.ZipFile;

/**
 * Bounded, verifiable diagnostic export (R33.10 F07 / D04).
 *
 * The bridge hands out a ZIP over loopback with an X-Diagnostic-SHA256 header.
 * This class never trusts that header: it stages the bytes app-privately,
 * computes the digest itself, refuses redirects, refuses to follow the response
 * anywhere but the exact origin it was given, and validates the archive
 * (per-entry CRC via full read, uncompressed budget, entry cap, and the embedded
 * SHA256SUMS manifest) before anything is copied to the user's document.
 *
 * Deliberately free of Android imports so the whole contract is unit-testable
 * on a plain JVM.
 */
public final class DiagnosticExport {

    public static final long MAX_DOWNLOAD_BYTES = 32L * 1024 * 1024;
    public static final long MAX_UNCOMPRESSED_BYTES = 64L * 1024 * 1024;
    public static final int MAX_ENTRIES = 64;
    /** The manifest is input like any other entry, so it gets a cap too. */
    public static final long MAX_MANIFEST_BYTES = 1L * 1024 * 1024;
    public static final String DIGEST_HEADER = "X-Diagnostic-SHA256";
    private static final String MANIFEST = "SHA256SUMS";

    private DiagnosticExport() {}

    /** Outcome of a staging fetch. `ok` is true only when the bytes were
     *  received completely AND matched the declared digest. */
    public static final class Staged {
        public final boolean ok;
        public final String reason;      // user-facing, null when ok
        public final String digest;      // computed SHA256, null when !ok
        public final long size;

        private Staged(boolean ok, String reason, String digest, long size) {
            this.ok = ok; this.reason = reason; this.digest = digest; this.size = size;
        }
        static Staged fail(String why) { return new Staged(false, why, null, 0); }
    }

    /**
     * Fetch the archive into {@code staging}, verifying as it goes.
     * Redirects are refused rather than followed; the declared digest must
     * match the computed one; the byte count is bounded.
     */
    public static Staged stage(String url, String authorization, File staging) {
        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL(url).openConnection();
            conn.setConnectTimeout(5000);
            conn.setReadTimeout(20000);
            conn.setInstanceFollowRedirects(false);
            if (authorization != null) conn.setRequestProperty("Authorization", authorization);
            int code = conn.getResponseCode();
            if (code != 200) {
                return Staged.fail(code >= 300 && code < 400
                        ? "redirect refused (HTTP " + code + ")"
                        : "HTTP " + code);
            }
            String declared = conn.getHeaderField(DIGEST_HEADER);
            if (declared == null || !declared.trim().matches("[0-9a-fA-F]{64}")) {
                return Staged.fail("missing or malformed digest header");
            }
            MessageDigest md = MessageDigest.getInstance("SHA-256");
            long total = 0;
            try (InputStream in = conn.getInputStream();
                 OutputStream out = new BufferedOutputStream(new FileOutputStream(staging, false))) {
                byte[] buf = new byte[16384];
                int n;
                while ((n = in.read(buf)) > 0) {
                    total += n;
                    if (total > MAX_DOWNLOAD_BYTES) return Staged.fail("exceeds download budget");
                    md.update(buf, 0, n);
                    out.write(buf, 0, n);
                }
                out.flush();
            }
            if (total == 0) return Staged.fail("empty response");
            String computed = hex(md.digest());
            if (!computed.equalsIgnoreCase(declared.trim())) {
                return Staged.fail("digest mismatch (computed " + computed.substring(0, 12) + ")");
            }
            return new Staged(true, null, computed, total);
        } catch (Exception e) {
            return Staged.fail(brief(e));
        } finally {
            if (conn != null) conn.disconnect();
        }
    }

    /** Validate a staged archive. Returns null when sound, else the reason. */
    public static String validate(File archive) {
        if (archive == null || !archive.isFile()) return "no staged archive";
        try (ZipFile zf = new ZipFile(archive)) {
            Enumeration<? extends ZipEntry> en = zf.entries();
            Map<String, String> sums = new HashMap<>();
            java.util.Set<String> seen = new java.util.HashSet<>();
            long uncompressed = 0;
            int count = 0;
            while (en.hasMoreElements()) {
                ZipEntry e = en.nextElement();
                if (++count > MAX_ENTRIES) return "too many archive entries";
                if (e.isDirectory()) continue;
                // Duplicate names make the manifest ambiguous: two different
                // payloads can claim the same name and only the last one would
                // be checked. Refuse the archive outright.
                if (!seen.add(e.getName())) return "duplicate archive entry: " + e.getName();
                MessageDigest md = MessageDigest.getInstance("SHA-256");
                CRC32 crc = new CRC32();
                long read = 0;
                // Reading every entry to EOF is what makes the platform verify
                // the stored CRC; a truncated or corrupt entry throws here.
                // The CRC is computed explicitly as well, because a stream that
                // reaches EOF does not by itself prove the stored CRC was
                // checked by this code path.
                try (InputStream in = zf.getInputStream(e)) {
                    byte[] buf = new byte[16384];
                    int n;
                    while ((n = in.read(buf)) > 0) {
                        // Budget on MEASURED bytes, not on the declared size:
                        // a hostile archive can declare a tiny size and then
                        // stream far more.
                        uncompressed += n;
                        if (uncompressed > MAX_UNCOMPRESSED_BYTES) {
                            return "uncompressed size over budget";
                        }
                        md.update(buf, 0, n);
                        crc.update(buf, 0, n);
                        read += n;
                    }
                }
                if (e.getSize() >= 0 && read != e.getSize()) {
                    return "entry length mismatch: " + e.getName();
                }
                if (e.getCrc() >= 0 && crc.getValue() != e.getCrc()) {
                    return "entry CRC mismatch: " + e.getName();
                }
                sums.put(e.getName(), hex(md.digest()));
            }
            ZipEntry manifestEntry = zf.getEntry(MANIFEST);
            if (manifestEntry == null) return "manifest missing";
            String manifest = readBounded(zf, manifestEntry);
            if (manifest == null) return "manifest over budget";
            Map<String, String> declared = parseManifest(manifest);
            if (declared == null) return "manifest malformed";
            if (declared.isEmpty()) return "manifest empty";
            for (Map.Entry<String, String> d : declared.entrySet()) {
                String actual = sums.get(d.getKey());
                if (actual == null) return "manifest lists a missing entry: " + d.getKey();
                if (!actual.equalsIgnoreCase(d.getValue())) return "manifest digest mismatch: " + d.getKey();
            }
            for (String name : sums.keySet()) {
                if (MANIFEST.equals(name)) continue;
                if (!declared.containsKey(name)) return "manifest does not cover: " + name;
            }
            return null;
        } catch (Exception e) {
            return "archive corrupt (" + brief(e) + ")";
        }
    }

    /**
     * Read a manifest entry with a hard byte cap. The cap matters because the
     * manifest is attacker-influenced input like every other entry; reading it
     * unbounded would defeat the archive budget. Returns null when over cap.
     */
    static String readBounded(ZipFile zf, ZipEntry entry) throws Exception {
        try (InputStream in = zf.getInputStream(entry)) {
            java.io.ByteArrayOutputStream bos = new java.io.ByteArrayOutputStream();
            byte[] buf = new byte[8192];
            int n;
            while ((n = in.read(buf)) > 0) {
                if (bos.size() + n > MAX_MANIFEST_BYTES) return null;
                bos.write(buf, 0, n);
            }
            return new String(bos.toByteArray(), StandardCharsets.UTF_8);
        }
    }

    /**
     * Parse "&lt;sha256&gt;  &lt;name&gt;" lines. Returns null on malformed input,
     * including a name that appears twice with conflicting digests: a manifest
     * that contradicts itself cannot be used to prove anything.
     */
    static Map<String, String> parseManifest(String text) {
        Map<String, String> out = new HashMap<>();
        for (String line : text.split("\n")) {
            String t = line.trim();
            if (t.isEmpty()) continue;
            String[] parts = t.split("\\s+", 2);
            if (parts.length != 2) return null;
            if (!parts[0].matches("[0-9a-fA-F]{64}")) return null;
            String name = parts[1];
            String digest = parts[0].toLowerCase();
            String prior = out.put(name, digest);
            if (prior != null && !prior.equals(digest)) return null;
        }
        return out;
    }

    /** Copy exactly the staged bytes to the destination and close it. */
    public static void copy(File staged, OutputStream dest) throws Exception {
        try (InputStream in = new java.io.FileInputStream(staged); OutputStream o = dest) {
            byte[] buf = new byte[16384];
            int n;
            while ((n = in.read(buf)) > 0) o.write(buf, 0, n);
            o.flush();
        }
    }

    public static String hex(byte[] b) {
        StringBuilder sb = new StringBuilder(b.length * 2);
        for (byte x : b) sb.append(Character.forDigit((x >> 4) & 0xF, 16)).append(Character.forDigit(x & 0xF, 16));
        return sb.toString();
    }

    static String brief(Exception e) {
        String m = e.getMessage();
        return m == null ? e.getClass().getSimpleName() : m;
    }
}
