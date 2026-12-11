#!/bin/bash
export PATH=/Volumes/B003/OpenPocket-Dev/toolchains/android-sdk/platform-tools:$PATH
D=/Volumes/B003/OpenPocket-Dev/OpenPocket/evidence/v17
echo -e "t_s\tvmsize_kb\trss_kb\tcpu_pct\tfds\tthreads\tnative_children\trx_kb\ttx_kb\tturns\tload" > $D/resource30.tsv
TURNS=0
for i in $(seq 1 31); do
  TS=$((i*60))
  PID=$(adb -s emulator-5554 shell "pidof app.openpocket.client" 2>/dev/null | tr -d '\r')
  if [ -z "$PID" ]; then echo -e "$TS\tNA\tNA\tNA\tNA\tNA\tNA\tNA\tNA\t$TURNS\t$(uptime | awk -F'load averages: ' '{print $2}')" >> $D/resource30.tsv; sleep 60; continue; fi
  ST=$(adb -s emulator-5554 shell "cat /proc/$PID/status 2>/dev/null | grep -E 'VmSize|VmRSS'" | tr -d '\r')
  VS=$(echo "$ST" | awk '/VmSize/{print $2}'); RS=$(echo "$ST" | awk '/VmRSS/{print $2}')
  CPU=$(adb -s emulator-5554 shell "top -b -n 1 -p $PID 2>/dev/null | tail -1" | awk '{print $9}' | tr -d '\r')
  FD=$(adb -s emulator-5554 shell "ls /proc/$PID/fd 2>/dev/null | wc -l" | tr -d '\r')
  TH=$(adb -s emulator-5554 shell "ls /proc/$PID/task 2>/dev/null | wc -l" | tr -d '\r')
  NC=$(adb -s emulator-5554 shell "ps -A | grep -cE 'libopencode2_bin|libopenpocket_bridge|libproot'" | tr -d '\r')
  IO=$(adb -s emulator-5554 shell "cat /proc/$PID/io 2>/dev/null" | tr -d '\r')
  RX=$(echo "$IO" | awk '/rchar/{print int($2/1024)}'); TX=$(echo "$IO" | awk '/wchar/{print int($2/1024)}')
  # exercise a real turn every 5 minutes
  if [ $((i % 5)) -eq 0 ]; then
    BR=$(adb -s emulator-5554 shell "cat /data/data/app.openpocket.client/shared_prefs/runtime.xml" | grep -o 'name="bridge">[^<]*' | cut -d'>' -f2)
    adb -s emulator-5554 forward tcp:38787 tcp:8787 >/dev/null 2>&1
    curl -s -m 30 -u "pocket:$BR" -H 'Content-Type: application/json' \
      -d "{\"Text\":\"Reply with exactly: BURNIN-$i\",\"ClientRequestID\":\"cr-burnin-$i\"}" \
      http://127.0.0.1:38787/pocket/send > /dev/null 2>&1 && TURNS=$((TURNS+1))
  fi
  echo -e "$TS\t$VS\t$RS\t$CPU\t$FD\t$TH\t$NC\t$RX\t$TX\t$TURNS\t$(uptime | awk -F'load averages: ' '{print $2}')" >> $D/resource30.tsv
  sleep 60
done
echo DONE > $D/resource30.done
