#!/bin/bash
export PATH=/Volumes/B003/OpenPocket-Dev/toolchains/android-sdk/platform-tools:$PATH
D=/Volumes/B003/OpenPocket-Dev/OpenPocket/evidence/v17
: > $D/cycles.tsv
for i in $(seq 1 20); do
  T0=$(date +%s)
  adb -s emulator-5554 shell am force-stop app.openpocket.client >/dev/null 2>&1
  sleep 2
  adb -s emulator-5554 shell am start -n app.openpocket.client/.MainActivity >/dev/null 2>&1
  sleep 8
  adb -s emulator-5554 shell input tap 540 721 >/dev/null 2>&1
  OK=""
  for t in $(seq 1 30); do
    P=$(adb -s emulator-5554 shell "cat /proc/net/tcp | grep -c ':2253 '" 2>/dev/null | tr -d '\r')
    if [ "$P" != "0" ]; then OK="bridge"; break; fi
    ANR=$(adb -s emulator-5554 shell "dumpsys window 2>/dev/null | grep -c 'Application Not Responding'" 2>/dev/null | tr -d '\r')
    [ "$ANR" != "0" ] && adb -s emulator-5554 shell input keyevent KEYCODE_BACK >/dev/null 2>&1
    sleep 5
  done
  T1=$(date +%s)
  adb -s emulator-5554 shell am force-stop app.openpocket.client >/dev/null 2>&1
  sleep 2
  LEFT=$(adb -s emulator-5554 shell "ps -A | grep -cE 'libopencode2_bin|libopenpocket_bridge|libproot'" 2>/dev/null | tr -d '\r')
  echo -e "$i\t$((T1-T0))\t${OK:-timeout}\t$LEFT" >> $D/cycles.tsv
  echo "cycle $i $((T1-T0))s ${OK:-timeout} leftover=$LEFT"
done
echo DONE > $D/cycles.done
