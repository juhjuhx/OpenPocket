# D03 continuous bounded native/bridge log capture (2026-12-10)

Draft fix (uncommitted OpenPocketRuntime.java, RG3310-02): native log drain rotates
by truncation-reopen instead of break, so a full log never blocks the runtime child
pipe. Reviewed: rotation closes/reopens writer while pipe stays open; dropped-byte
count logged; stop path unchanged.

Verified this session:
- :app:compileDebugJavaWithJavac PASS with JAVA_HOME=/opt/homebrew/opt/openjdk@17 (gradle).
- Fresh go test ./... PASS, go test -race ./... PASS, go vet clean (see files).
- Live Android app showed the drain correctly stopping with the OLD break behavior
  ("native log drain stopped: read interrupted") on runtime termination; rotation path
  needs device long-run (30min burn-in, D06-DEVICE) to observe a rotation event.
