package app.openpocket.client.diagnostics;

import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertNotNull;
import static org.junit.Assert.assertNull;
import static org.junit.Assert.assertTrue;

import org.junit.After;
import org.junit.Before;
import org.junit.Test;

import java.io.BufferedReader;
import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.util.zip.ZipEntry;
import java.util.zip.ZipOutputStream;

/**
 * R33.10 F07 native SAF export contract, exercised on a plain JVM.
 *
 * Covers the paths the Controller listed: valid export, invalid digest,
 * truncation, malformed ZIP, redirect, and a bridge that is unavailable. The
 * Android SAF document write itself is covered by the device acceptance run;
 * everything that decides success/failure is covered here.
 */
public class DiagnosticExportTest {

    private ServerSocket server;
    private Thread serverThread;
    private File staging;

    @Before
    public void setUp() throws Exception {
        staging = File.createTempFile("diag-test-", ".zip");
    }

    @After
    public void tearDown() throws Exception {
        if (server != null) server.close();
        if (serverThread != null) serverThread.join(2000);
        if (staging != null) staging.delete();
    }

    // ---------------------------------------------------------------- helpers

    /** Minimal single-shot HTTP/1.1 server: no external test framework, works
     *  on the plain JVM unit-test classpath. */
    private void serve(final int status, final byte[] body,
                       final String digestHeader, final String location) throws Exception {
        server = new ServerSocket(0, 1, java.net.InetAddress.getByName("127.0.0.1"));
        final ServerSocket bound = server;
        serverThread = new Thread(() -> {
            try (Socket s = bound.accept()) {
                BufferedReader r = new BufferedReader(new InputStreamReader(s.getInputStream(), StandardCharsets.US_ASCII));
                String line;
                while ((line = r.readLine()) != null && !line.isEmpty()) { /* drain request */ }
                StringBuilder head = new StringBuilder();
                head.append("HTTP/1.1 ").append(status).append(status == 200 ? " OK" : " Moved").append("\r\n");
                if (digestHeader != null) head.append(DiagnosticExport.DIGEST_HEADER).append(": ").append(digestHeader).append("\r\n");
                if (location != null) head.append("Location: ").append(location).append("\r\n");
                head.append("Content-Length: ").append(body == null ? 0 : body.length).append("\r\n");
                head.append("Connection: close\r\n\r\n");
                OutputStream o = s.getOutputStream();
                o.write(head.toString().getBytes(StandardCharsets.US_ASCII));
                if (body != null) o.write(body);
                o.flush();
            } catch (IOException ignored) {}
        });
        serverThread.setDaemon(true);
        serverThread.start();
        // Give the listener a moment to bind before the client connects.
        Thread.sleep(50);
    }

    private String url(String path) {
        return "http://127.0.0.1:" + server.getLocalPort() + path;
    }

    private static byte[] zipOf(java.util.Map<String, String> entries) throws Exception {
        ByteArrayOutputStream bos = new ByteArrayOutputStream();
        try (ZipOutputStream z = new ZipOutputStream(bos)) {
            for (java.util.Map.Entry<String, String> e : entries.entrySet()) {
                z.putNextEntry(new ZipEntry(e.getKey()));
                z.write(e.getValue().getBytes(StandardCharsets.UTF_8));
                z.closeEntry();
            }
        }
        return bos.toByteArray();
    }

    /** A sound diagnostic archive: payload files plus a matching manifest. */
    private static byte[] validArchive() throws Exception {
        java.util.Map<String, String> payload = new java.util.LinkedHashMap<>();
        payload.put("runtime-health.json", "{\"live\":true}");
        payload.put("build-identity.json", "{\"product\":\"OpenPocket Lite\"}");
        StringBuilder sums = new StringBuilder();
        for (java.util.Map.Entry<String, String> e : payload.entrySet()) {
            sums.append(sha256Hex(e.getValue().getBytes(StandardCharsets.UTF_8))).append("  ").append(e.getKey()).append("\n");
        }
        payload.put("SHA256SUMS", sums.toString());
        return zipOf(payload);
    }

    private static byte[] resourceBytes(String path) throws Exception {
        try (java.io.InputStream in = DiagnosticExportTest.class.getResourceAsStream(path)) {
            assertNotNull("fixture missing: " + path, in);
            java.io.ByteArrayOutputStream bos = new java.io.ByteArrayOutputStream();
            byte[] buf = new byte[4096];
            int n;
            while ((n = in.read(buf)) > 0) bos.write(buf, 0, n);
            return bos.toByteArray();
        }
    }

    private static String sha256Hex(byte[] b) throws Exception {
        return DiagnosticExport.hex(MessageDigest.getInstance("SHA-256").digest(b));
    }

    private static byte[] bodyBytes(File f) throws Exception {
        try (java.io.InputStream in = new java.io.FileInputStream(f)) {
            return in.readAllBytes();
        }
    }

    // ------------------------------------------------------------------ tests

    @Test
    public void validArchiveStagesAndValidates() throws Exception {
        byte[] zip = validArchive();
        serve(200, zip, sha256Hex(zip), null);
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertTrue("valid archive must stage: " + st.reason, st.ok);
        assertEquals(zip.length, st.size);
        assertEquals(sha256Hex(zip), st.digest);
        assertNull("valid archive must validate", DiagnosticExport.validate(staging));
    }

    @Test
    public void declaredDigestMismatchFailsClosed() throws Exception {
        byte[] zip = validArchive();
        // Header advertises a different (well-formed) digest than the bytes.
        serve(200, zip, sha256Hex("something else".getBytes()), null);
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertFalse("digest mismatch must fail", st.ok);
        assertNotNull(st.reason);
        assertTrue(st.reason.contains("digest mismatch"));
    }

    @Test
    public void missingDigestHeaderFailsClosed() throws Exception {
        byte[] zip = validArchive();
        serve(200, zip, null, null);
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertFalse("no digest header must fail", st.ok);
        assertTrue(st.reason.contains("digest header"));
    }

    @Test
    public void truncatedArchiveIsRejectedByValidation() throws Exception {
        byte[] zip = validArchive();
        byte[] cut = new byte[zip.length / 2];
        System.arraycopy(zip, 0, cut, 0, cut.length);
        // The digest matches the truncated bytes (a lying or broken bridge), so
        // only archive validation can catch it.
        serve(200, cut, sha256Hex(cut), null);
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertTrue("staging of the declared bytes succeeds", st.ok);
        assertNotNull("truncated archive must not validate", DiagnosticExport.validate(staging));
    }

    @Test
    public void malformedZipIsRejected() throws Exception {
        byte[] junk = "this is not a zip archive".getBytes(StandardCharsets.UTF_8);
        serve(200, junk, sha256Hex(junk), null);
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertTrue(st.ok);
        String problem = DiagnosticExport.validate(staging);
        assertNotNull("non-zip must not validate", problem);
        assertTrue(problem.contains("corrupt"));
    }

    @Test
    public void manifestMismatchIsRejected() throws Exception {
        java.util.Map<String, String> payload = new java.util.LinkedHashMap<>();
        payload.put("runtime-health.json", "{\"live\":true}");
        // Manifest claims a digest that the payload does not have.
        payload.put("SHA256SUMS", sha256Hex("other".getBytes()) + "  runtime-health.json\n");
        byte[] zip = zipOf(payload);
        serve(200, zip, sha256Hex(zip), null);
        assertTrue(DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging).ok);
        String problem = DiagnosticExport.validate(staging);
        assertNotNull(problem);
        assertTrue(problem.contains("manifest digest mismatch"));
    }

    @Test
    public void manifestOmittingAnEntryIsRejected() throws Exception {
        java.util.Map<String, String> payload = new java.util.LinkedHashMap<>();
        payload.put("a.json", "{}");
        payload.put("b.json", "{}");
        payload.put("SHA256SUMS", sha256Hex("{}".getBytes()) + "  a.json\n");
        byte[] zip = zipOf(payload);
        serve(200, zip, sha256Hex(zip), null);
        assertTrue(DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging).ok);
        String problem = DiagnosticExport.validate(staging);
        assertNotNull(problem);
        assertTrue("uncovered entry must be caught: " + problem, problem.contains("does not cover"));
    }

    @Test
    public void redirectIsRefusedNotFollowed() throws Exception {
        byte[] zip = validArchive();
        serve(302, null, null, "http://127.0.0.1:1/elsewhere");
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertFalse("redirect must be refused", st.ok);
        assertTrue("must say the redirect was refused: " + st.reason, st.reason.contains("redirect refused"));
    }

    @Test
    public void unavailableBridgeFails() throws Exception {
        // Nothing is listening on this port.
        DiagnosticExport.Staged st = DiagnosticExport.stage(
                "http://127.0.0.1:1/pocket/diagnostics", null, staging);
        assertFalse(st.ok);
        assertNotNull(st.reason);
    }

    @Test
    public void oversizeResponseFails() throws Exception {
        byte[] big = new byte[(int) (DiagnosticExport.MAX_DOWNLOAD_BYTES + 4096)];
        serve(200, big, sha256Hex(big), null);
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertFalse("oversize must fail", st.ok);
        assertTrue(st.reason.contains("budget"));
    }

    @Test
    public void copyWritesExactlyTheStagedBytes() throws Exception {
        byte[] zip = validArchive();
        serve(200, zip, sha256Hex(zip), null);
        assertTrue(DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging).ok);
        File dest = File.createTempFile("diag-dest-", ".zip");
        try {
            DiagnosticExport.copy(staging, new FileOutputStream(dest));
            assertArrayEqualsBytes(zip, bodyBytes(dest));
        } finally {
            dest.delete();
        }
    }

    private static void assertArrayEqualsBytes(byte[] want, byte[] got) {
        assertEquals("length", want.length, got.length);
        for (int i = 0; i < want.length; i++) {
            if (want[i] != got[i]) throw new AssertionError("byte " + i + " differs");
        }
    }

    // ------------------------------------------------- Controller F07 round 2

    /** A well-formed archive whose stored CRC for one entry is wrong.
     *
     *  This is the Controller's counterexample: java.util.zip.ZipFile does not
     *  verify the stored CRC, so reading the entry reaches EOF without error.
     *  Only an explicit CRC32 computed in the same read loop catches it. */
    @Test
    public void corruptEntryCrcIsRejected() throws Exception {
        byte[] zip = resourceBytes("/bad-crc.zip");
        serve(200, zip, sha256Hex(zip), null);
        DiagnosticExport.Staged st = DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging);
        assertTrue("bytes themselves are what was declared: " + st.reason, st.ok);
        String problem = DiagnosticExport.validate(staging);
        assertNotNull("a wrong stored CRC must not validate", problem);
        assertTrue(problem, problem.contains("CRC"));
    }

    @Test
    public void duplicateArchiveEntryIsRejected() throws Exception {
        // Prebuilt fixture: two STORED entries sharing one name (ZipOutputStream
        // will not create this, so the bytes are committed as a test resource).
        byte[] zip = resourceBytes("/duplicate-name.zip");
        serve(200, zip, sha256Hex(zip), null);
        assertTrue(DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging).ok);
        String problem = DiagnosticExport.validate(staging);
        assertNotNull("duplicate names are ambiguous", problem);
        assertTrue(problem, problem.contains("duplicate"));
    }

    @Test
    public void duplicateManifestEntryWithConflictingDigestIsRejected() throws Exception {
        String body = "{\"live\":true}";
        String good = sha256Hex(body.getBytes(StandardCharsets.UTF_8));
        String bad = good.substring(0, 63) + (good.endsWith("0") ? "1" : "0");
        java.util.Map<String, String> payload = new java.util.LinkedHashMap<>();
        payload.put("runtime-health.json", body);
        payload.put("SHA256SUMS", good + "  runtime-health.json\n" + bad + "  runtime-health.json\n");
        byte[] zip = zipOf(payload);
        serve(200, zip, sha256Hex(zip), null);
        assertTrue(DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging).ok);
        assertNotNull("a self-contradicting manifest proves nothing",
                DiagnosticExport.validate(staging));
    }

    @Test
    public void manifestLargerThanCapIsRejected() throws Exception {
        StringBuilder huge = new StringBuilder();
        String filler = "0".repeat(64) + "  filler\n";
        while (huge.length() < DiagnosticExport.MAX_MANIFEST_BYTES + 4096) huge.append(filler);
        java.util.Map<String, String> payload = new java.util.LinkedHashMap<>();
        payload.put("SHA256SUMS", huge.toString());
        byte[] zip = zipOf(payload);
        serve(200, zip, sha256Hex(zip), null);
        assertTrue(DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging).ok);
        assertNotNull("an oversized manifest must be refused",
                DiagnosticExport.validate(staging));
    }

    /** The declared size in the central directory is attacker-controlled, so the
     *  budget must be measured, not read off the header. */
    @Test
    public void measuredUncompressedBudgetIsEnforced() throws Exception {
        java.util.Map<String, String> payload = new java.util.LinkedHashMap<>();
        // Highly compressible payload: small on the wire, large uncompressed.
        payload.put("big.txt", "A".repeat((int) (DiagnosticExport.MAX_UNCOMPRESSED_BYTES + 4096)));
        payload.put("SHA256SUMS", sha256Hex(payload.get("big.txt").getBytes(StandardCharsets.UTF_8)) + "  big.txt\n");
        byte[] zip = zipOf(payload);
        assertTrue("wire form stays under the download budget", zip.length < DiagnosticExport.MAX_DOWNLOAD_BYTES);
        serve(200, zip, sha256Hex(zip), null);
        assertTrue(DiagnosticExport.stage(url("/pocket/diagnostics"), null, staging).ok);
        String problem = DiagnosticExport.validate(staging);
        assertNotNull("measured bytes over budget must be refused", problem);
        assertTrue(problem.contains("budget"));
    }

    @Test
    public void parseManifestRejectsRepeatedNameWithDifferentDigest() {
        String a = "a".repeat(64);
        String b = "b".repeat(64);
        assertNull(DiagnosticExport.parseManifest(a + "  x\n" + b + "  x\n"));
        assertNotNull("identical repeats are harmless",
                DiagnosticExport.parseManifest(a + "  x\n" + a + "  x\n"));
    }
}
