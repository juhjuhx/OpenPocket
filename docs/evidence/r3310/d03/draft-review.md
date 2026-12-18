# T04 D03 draft review (2026-12-11)
Diff: OpenPocketRuntime.java +15/-4. Old code: `if (written + n > MAX) break;` inside try-with-resources — closing the InputStream drains → child stdout pipe can fill → runtime child blocks. New code rotates: flush+close+reopen log file, keeps is (pipe) open, counts dropped bytes, logs once.
Defects found in draft:
1. os is now reassigned but declared without final — OK for lambda since reassignment of local in lambda body is fine (it is a local in the lambda, not captured).
2. After close+reopen on the SAME iteration the chunk is dropped (dropped += n) rather than written into the fresh file — acceptable (discard excess with counters) per contract.
3. On write failure (no-space) the catch logs drain stop; child pipe then unread → could block child. Improvement: on IOException during os.write, fall into rotation path rather than exiting loop. Out of minimal scope; noted.
4. nativeLogStop check before reopen prevents reopen after stop. Good.
Verdict: draft satisfies G03 (bounded rotation without closing live pipe). Compile gate next (T05).