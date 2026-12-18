# R33.10 v18 closure evidence

Built after the Controller's second defect round. The v18 binary is the only
APK any measurement in this directory refers to: the APK digest is recorded in
every row of `cycles.tsv` and `resource30.tsv`, and the earlier v16/v17 runs
are kept in `g11-v17/` rather than being reattributed here.

`app.apk` sha256 `8ab722b3f8b60c091dcdd6ed809327e89e883916e7778e62fef775d27fc6b3a6`,
versionCode 18, `r33.10-owner-candidate-v18`. The installed `base.apk` on the
device hashes to the same digest.

## What changed from v17 (product source, hence a new versionCode)

- F07 `DiagnosticExport`: `readAllBytes` (API 33) replaced with a bounded
  manifest read; explicit CRC32 computed in the same loop as the SHA-256;
  uncompressed budget enforced on measured bytes; duplicate ZIP names and
  self-contradicting manifest lines rejected; `MainActivity` reports a failed
  partial-document cleanup instead of silently leaving a truncated file.
- F08 `TestG05SendRefusedWhenNotReady`: no longer accepts a 200 that merely
  carried a session/taskID; requires the documented 502 and the
  ROUTER_REJECTED event.
- F09 `NativeLogDrain`: `stop()` no longer flushes under the lock (a stalled
  sink could make the stop unbounded); the join is re-checked against a
  deadline; flush/close failures are counted in `closeErrors()`.
- F11 `build.gradle`: `verifyPackagedApk` fails when there is no release APK,
  verifies the packaged bytes' SHA-256 rather than just the entry name, and
  requires the required set and `native_inventory` to agree. The inventory was
  resynced from disk (the bridge entry was stale by 17 bytes).

## `e2e/`

| file | what it shows |
| --- | --- |
| `status.json` | mode=runtime, 84 catalog models, 11 eligible, ready=true |
| `messages-V18-ALPHA.json`, `messages-V18-BETA.json` | two distinct bridge turns, both `outcome=succeeded` with the fixture reply |
| `messages-ui-turn.json` | a third turn typed into the WebView composer and sent with the UI button |
| `tasks-after-ui.json` | the journal view listing all three as `succeeded` |
| `diagnostic-export-saf-v18.zip` | the archive written through the Android document picker |
| `negative-paths.txt` | refusal contract and health classification on the live bridge |

## `cycles.tsv` — corrected lifecycle

20/20 cycles. Each row records the APK digest, the app PID, the bridge PID, and
residue computed as the difference against the PID set that existed before the
cycle. The bridge counts as up only when the socket is in `TCP_LISTEN` (state
0A) on port 8787 — the previous script matched any row mentioning the port, so
a `TIME_WAIT` could have been read as a live listener. Result: 20/20 listening,
15–16 s, mean 15.7 s, zero residue in every cycle.

## `resource30.tsv` — corrected resource window

Three memory figures per sample instead of one: `app_rss_kb` (the app process
only), `tree_rss_kb` (app plus its native children), `native_rss_kb` (PRoot,
OpenCode and the bridge). A turn counts only when the terminal outcome is
`succeeded` **and** the journal contains the assistant message; a curl that
merely exits 0 does not increment `turns_ok`. Failures are counted separately
in `turns_failed`.

## `*.sh`

The exact scripts that produced the two tables above, so the numbers can be
reproduced rather than trusted.

## Observed transient during the resource run

The corrected sampler counts a turn only when the terminal outcome is
`succeeded` and the journal carries an assistant message. That stricter rule
caught one real failure the old script would have counted as a turn:

    cr-b18-B18-15  state=failed  error="runtime connection failed"
    created 12:37:11Z  updated 12:37:30Z  session=""  (never admitted)

The turn was refused before a session existed: the bridge could not reach
`opencode serve` at that moment. It is recorded here rather than retried away,
because a burn-in that only reports successes is not measuring the thing it
claims to measure. The remaining turns in the run succeeded, and the failure is
visible in `turns_failed` in `resource30.tsv` at t=900 and later samples.

## Visible failure and recovery after the system restart

The emulated system restarted at ~20:47. When the app was restarted afterwards,
`opencode serve` bound 127.0.0.1:4096 but the bridge process never appeared,
because the runtime health probe could not connect in time:

    Runtime 沒有回應認證請求：health failed: Failed to connect to /127.0.0.1:4096

The UI showed that message with `重試` and `停止` buttons rather than a spinner
or a blank screen. This is the F06 contract doing its job: a failure the user
can see, with the action that retries it.

Captured alongside this file:

    e2e/ui-failure-state.xml      the rendered failure state
    e2e/listen-ports-failure.txt  only 127.0.0.1:4096 listening; no bridge
    e2e/procs-failure.txt         app + libproot + libopencode2_bin, no bridge

Tapping `重試` recovered: the bridge appeared within 40 s, the catalog probe
settled at 84 models / 11 eligible, and `ready_for_submission` returned to true.

The cause of the stall was host and guest load, not the product: the guest load
average was 29-52 for about 20 minutes while the host was at 10-18, with the
emulator alone consuming ~100% of a host core. The retry succeeded once the
load fell to about 1.

## Final 30-minute resource window (v18)

31 samples at 60 s intervals, t=60..1860 s, on the installed v18 APK
(`8ab722b3…b3a6`, stamped on every row):

    app RSS      217880 .. 219288 KB   delta   1408 KB
    tree RSS     229828 .. 232592 KB   delta   2764 KB
    native RSS   274704 .. 291844 KB   delta  17140 KB
    FDs          239 constant
    threads      50 constant
    native children 3 constant
    turns        6 succeeded, 0 failed

The three memory columns are reported separately on purpose. App RSS alone
(≈218 MB) understates what the runtime holds: the complete tree is ≈230 MB and
the native children alone are ≈275-292 MB, because PRoot maps the rootfs
outside the app's own accounting. Reporting only the app figure would have
made the process look smaller than it is.

The native figure rose 17 MB over the window and did not come back down. That
is recorded rather than smoothed away: it is not a leak proven by a 30-minute
window, but it is the one number that moved, and it is the number to watch in a
longer run.

## Two earlier resource runs, kept on purpose

`resource30-interrupted.tsv` — the first run, stopped at t=1200 s because the
emulated Android system restarted underneath it (new system_server, fresh
BOOT_COMPLETED, guest load 29-52). NA rows after that point carry no
information. `resource30-interruption.txt` records the evidence.

`resource30-replay-collision.tsv` — the second run, invalidated by a defect in
the script itself: it reused request IDs, so a later turn replayed an earlier
run's recorded `failed` outcome instead of being tested. The fix is that request
IDs now carry a per-run stamp and the wait loop refuses `admitted` as terminal.
Both files stay so the series that was rejected is visible next to the one that
was kept.

## Freeze

Controller independently verified v18 and froze it for private Owner UAT:
Controller freeze decision:
[issuecomment-7641612228](https://github.com/juhjuhx/OpenPocket/issues/1#issuecomment-7641612228) (supersedes issuecomment-7624091462).
`RELEASE_READY=NO`.

Independently confirmed by the Controller: APK SHA256 `8ab722b3…b3a6`, v2
signature and content digest, same test signer, 24 unique entries with clean
CRC, all 17 native assets and the rootfs exact hash match, SAF ZIP CRC and 5/5
internal SHA256SUMS, three distinct request IDs across 18/18 trace stages,
three successful fixture response JSONs, product source and delivery SHA
reconciled, CI success.

Evidence index for this directory:

    README.md                        this file
    cycles.tsv                       20/20 lifecycle, TCP_LISTEN, per-cycle PIDs
    lifecycle-v18.sh                 the script that produced it
    resource30.tsv                   accepted 30-minute window, 31 samples
    resource30-v18.sh                the sampler that produced it
    resource30-interrupted.tsv       rejected: emulated system restarted mid-run
    resource30-interruption.txt      why it was rejected
    resource30-replay-collision.tsv  rejected: script reused request IDs
    e2e/status.json                  bridge status at the start of the round
    e2e/tasks-after-ui.json          task records incl. the UI-driven turn
    e2e/messages-V18-ALPHA.json      turn 1, API
    e2e/messages-V18-BETA.json       turn 2, API
    e2e/messages-ui-turn.json        turn 3, typed and sent through the UI
    e2e/diagnostic-export-saf-v18.zip  real SAF export, 6 entries, manifest 5/5
    e2e/negative-paths.txt           refusal and health-field observations
    e2e/ui-failure-state.xml         the rendered 重試/停止 failure state
    e2e/listen-ports-failure.txt     only 4096 listening while the bridge was absent
    e2e/procs-failure.txt            app + PRoot + OpenCode, no bridge

Both rejected resource runs stay in this directory on purpose. A series that
was rejected is more useful next to the accepted one than deleted, because the
reason it was rejected is the thing that would otherwise be repeated.
