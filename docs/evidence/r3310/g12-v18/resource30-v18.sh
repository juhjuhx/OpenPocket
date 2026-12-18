#!/bin/bash
# R33.10 TASK B corrected resource sampler.
#
# Fixes over resource30-v17.sh:
#  * A turn only counts when the terminal outcome is `succeeded` AND the
#    journal shows the assistant reply — a curl that merely exits 0 proves
#    nothing, because the bridge admits turns it may never finish.
#  * Memory is reported three ways: the app process (VmRSS), the complete
#    process tree (app + PRoot + OpenCode + bridge), and the native children
#    separately. Reporting only app RSS understates what the runtime holds.
#  * The APK digest and request IDs are recorded, so a sample series can be
#    tied to one binary.
export PATH=/Volumes/B003/OpenPocket-Dev/toolchains/android-sdk/platform-tools:$PATH
DEV=emulator-5554
PKG=app.openpocket.client
D=/Volumes/B003/OpenPocket-Dev/OpenPocket/evidence/v18
mkdir -p "$D"
PORT=38790
adb -s $DEV forward tcp:$PORT tcp:8787 >/dev/null 2>&1

APK_SHA=$(adb -s $DEV shell "sha256sum $(adb -s $DEV shell pm path $PKG | tr -d '\r' | sed 's/package://')" 2>/dev/null | awk '{print $1}' | tr -d '\r')
BR=$(adb -s $DEV shell "cat /data/data/$PKG/shared_prefs/runtime.xml" | grep -o 'name="bridge">[^<]*' | cut -d'>' -f2)

echo -e "t_s\tapp_rss_kb\ttree_rss_kb\tnative_rss_kb\tcpu_pct\tfds\tthreads\tnative_children\tturns_ok\tturns_failed\tapk_sha\tload" > "$D/resource30.tsv"
RUN=$(date +%H%M%S)   # request IDs must be unique per run: reusing one replays
TURNS_OK=0           # the previous run's recorded outcome instead of testing
TURNS_FAIL=0         # this one.


turn() {   # $1 = tag ; echoes ok|failed
  local tag="$1" req="cr-b18-$RUN-$1"
  local body
  body=$(curl -s -m 40 -u "pocket:$BR" -H 'Content-Type: application/json' \
      -d "{\"text\":\"Reply with exactly: $tag\",\"clientRequestID\":\"$req\"}" \
      "http://127.0.0.1:$PORT/pocket/send" 2>/dev/null)
  local sid
  sid=$(echo "$body" | sed -n 's/.*"session":"\([^"]*\)".*/\1/p')
  if [ -z "$sid" ]; then echo failed; return; fi
  # Wait for a terminal outcome, then require it to be `succeeded` and require
  # the assistant message to be present.
  local i out
  for i in $(seq 1 40); do
    out=$(curl -s -m 20 -u "pocket:$BR" "http://127.0.0.1:$PORT/pocket/messages?session=$sid" 2>/dev/null)
    # "admitted" is not terminal; keep waiting for a real outcome.
    echo "$out" | grep -q '"pending":false' && ! echo "$out" | grep -q '"outcome":"admitted"' && break
    sleep 3
  done
  local oc
  oc=$(echo "$out" | sed -n 's/.*"outcome":"\([^"]*\)".*/\1/p')
  if [ "$oc" = "succeeded" ] && echo "$out" | grep -q '"type":"assistant"'; then
    echo ok
  else
    echo failed
  fi
}

for i in $(seq 1 31); do
  TS=$((i*60))
  PID=$(adb -s $DEV shell "pidof $PKG" 2>/dev/null | tr -d '\r')
  LOAD=$(uptime | awk -F'load averages: ' '{print $2}' | tr ' ' '/')
  if [ -z "$PID" ]; then
    echo -e "$TS\tNA\tNA\tNA\tNA\tNA\tNA\tNA\t$TURNS_OK\t$TURNS_FAIL\t$APK_SHA\t$LOAD" >> "$D/resource30.tsv"
    sleep 60; continue
  fi
  APP_RSS=$(adb -s $DEV shell "cat /proc/$PID/status 2>/dev/null | awk '/VmRSS/{print \$2}'" | tr -d '\r')
  # Complete process tree: the app plus every native child it spawned.
  TREE=$(adb -s $DEV shell "for p in $PID \$(ps -A -o PID,PPID | awk '\$2==$PID{print \$1}'); do cat /proc/\$p/status 2>/dev/null | awk '/VmRSS/{print \$2}'; done" | tr -d '\r')
  TREE_RSS=$(echo "$TREE" | awk '{s+=$1} END{print (s?s:0)}')
  NATIVE_RSS=$(adb -s $DEV shell "for p in \$(ps -A -o PID,NAME | grep -E 'libopencode2_bin|libopenpocket_bridge|libproot' | awk '{print \$1}'); do cat /proc/\$p/status 2>/dev/null | awk '/VmRSS/{print \$2}'; done" | tr -d '\r')
  NATIVE_RSS=$(echo "$NATIVE_RSS" | awk '{s+=$1} END{print (s?s:0)}')
  CPU=$(adb -s $DEV shell "top -b -n 1 -p $PID 2>/dev/null | tail -1" | awk '{print $9}' | tr -d '\r')
  FD=$(adb -s $DEV shell "ls /proc/$PID/fd 2>/dev/null | wc -l" | tr -d '\r')
  TH=$(adb -s $DEV shell "ls /proc/$PID/task 2>/dev/null | wc -l" | tr -d '\r')
  NC=$(adb -s $DEV shell "ps -A | grep -cE 'libopencode2_bin|libopenpocket_bridge|libproot'" | tr -d '\r')
  if [ $((i % 5)) -eq 0 ]; then
    R=$(turn "B18-$i")
    if [ "$R" = "ok" ]; then TURNS_OK=$((TURNS_OK+1)); else TURNS_FAIL=$((TURNS_FAIL+1)); fi
  fi
  echo -e "$TS\t$APP_RSS\t$TREE_RSS\t$NATIVE_RSS\t$CPU\t$FD\t$TH\t$NC\t$TURNS_OK\t$TURNS_FAIL\t$APK_SHA\t$LOAD" >> "$D/resource30.tsv"
  sleep 60
done
echo DONE > "$D/resource30.done"
