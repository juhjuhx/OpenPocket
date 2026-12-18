#!/bin/bash
# R33.10 TASK B corrected lifecycle script.
#
# Fixes over lifecycle-v17.sh:
#  * The bridge counts as up only when the socket is in LISTEN (state 0A) on
#    the bridge port. The old check matched any row mentioning the port, so a
#    TIME_WAIT or a client connection could be mistaken for a live listener.
#  * Cleanup is scoped: it checks the exact PIDs the run created rather than
#    counting any process whose name matches, so an unrelated leftover from a
#    previous run cannot be read as this cycle's residue.
#  * Each cycle records the app PID, the bridge PID and the APK digest.
export PATH=/Volumes/B003/OpenPocket-Dev/toolchains/android-sdk/platform-tools:$PATH
DEV=emulator-5554
PKG=app.openpocket.client
PORTHEX=2253          # 8787
D=/Volumes/B003/OpenPocket-Dev/OpenPocket/evidence/v18
mkdir -p "$D"
: > "$D/cycles.tsv"

apk_sha() {
  adb -s $DEV shell "sha256sum $(adb -s $DEV shell pm path $PKG | tr -d '\r' | sed 's/package://')" 2>/dev/null | awk '{print $1}' | tr -d '\r'
}
# State 0A is TCP_LISTEN. Anything else on that port is not a listener.
listening() {
  adb -s $DEV shell "cat /proc/net/tcp /proc/net/tcp6 2>/dev/null" 2>/dev/null \
    | awk -v p=":$PORTHEX" '$2 ~ p"$" && $4=="0A" {print "yes"; exit}'
}
pids_of() {
  adb -s $DEV shell "ps -A -o PID,NAME | grep -E 'libopencode2_bin|libopenpocket_bridge|libproot'" 2>/dev/null \
    | awk '{print $1}' | tr -d '\r' | sort | tr '\n' ',' 
}

SHA=$(apk_sha)
echo -e "cycle\tseconds\tresult\tapp_pid\tbridge_pid\tleftover_pids\tapk_sha" > "$D/cycles.tsv"

for i in $(seq 1 20); do
  BEFORE=$(pids_of)
  T0=$(date +%s)
  adb -s $DEV shell am force-stop $PKG >/dev/null 2>&1
  sleep 2
  adb -s $DEV shell am start -n $PKG/.MainActivity >/dev/null 2>&1
  sleep 8
  adb -s $DEV shell input tap 540 721 >/dev/null 2>&1
  OK=""
  for t in $(seq 1 30); do
    if [ "$(listening)" = "yes" ]; then OK="listening"; break; fi
    ANR=$(adb -s $DEV shell "dumpsys window 2>/dev/null | grep -c 'Application Not Responding'" 2>/dev/null | tr -d '\r')
    [ "$ANR" != "0" ] && adb -s $DEV shell input keyevent KEYCODE_BACK >/dev/null 2>&1
    sleep 5
  done
  T1=$(date +%s)
  APP_PID=$(adb -s $DEV shell "pidof $PKG" 2>/dev/null | tr -d '\r' | awk '{print $1}')
  BR_PID=$(adb -s $DEV shell "ps -A -o PID,NAME | grep libopenpocket_bridge" 2>/dev/null | awk '{print $1}' | tr -d '\r' | head -1)
  adb -s $DEV shell am force-stop $PKG >/dev/null 2>&1
  sleep 3
  # Residue this cycle could have created: anything still alive that is not in
  # the set that existed before the cycle started.
  AFTER=$(pids_of)
  LEFT=""
  for p in $(echo "$AFTER" | tr ',' ' '); do
    case ",$BEFORE," in *",$p,"*) ;; *) LEFT="$LEFT$p," ;; esac
  done
  echo -e "$i\t$((T1-T0))\t${OK:-timeout}\t${APP_PID:-none}\t${BR_PID:-none}\t${LEFT:-none}\t$SHA" >> "$D/cycles.tsv"
  echo "cycle $i $((T1-T0))s ${OK:-timeout} app=${APP_PID:-none} bridge=${BR_PID:-none} leftover=${LEFT:-none}"
done
echo DONE > "$D/cycles.done"
