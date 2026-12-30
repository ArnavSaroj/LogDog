#!/usr/bin/env bash
# Offline test for fetch_loghub.sh using tiny local archives (needs zip).
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/src/preprocessed" "$tmp/base"

fail() { echo "FAIL: $*" >&2; exit 1; }
md5() { md5sum "$1" | cut -d' ' -f1; }

awk 'BEGIN { for (i = 1; i <= 1000005; i++) printf "line %d\r\n", i }' > "$tmp/src/HDFS.log"
printf 'BlockId,Label\n' > "$tmp/src/preprocessed/anomaly_label.csv"
printf 'a\r\nb\r\n' > "$tmp/src/Linux.log"
(cd "$tmp/src" && zip -qr "$tmp/base/HDFS_v1.zip" HDFS.log preprocessed)
tar -czf "$tmp/base/Linux.tar.gz" -C "$tmp/src" Linux.log

run() {
  LOGHUB_DIR="$tmp/out" ZENODO_BASE="file://$tmp/base" \
  HDFS_MD5="${H:-$(md5 "$tmp/base/HDFS_v1.zip")}" LINUX_MD5="$(md5 "$tmp/base/Linux.tar.gz")" \
    bash "$here/fetch_loghub.sh" "$@"
}

run hdfs >/dev/null
run linux >/dev/null
[[ "$(wc -l < "$tmp/out/hdfs_1m.log")" -eq 1000000 ]] || fail "1M slice line count"
[[ "$(wc -l < "$tmp/out/hdfs_100k.log")" -eq 100000 ]] || fail "100k slice line count"
cmp -s <(head -n 1000000 "$tmp/src/HDFS.log") "$tmp/out/hdfs_1m.log" || fail "bytes changed"
cmp -s "$tmp/src/Linux.log" "$tmp/out/linux_full.log" || fail "linux bytes changed"
[[ -f "$tmp/out/hdfs_anomaly_label.csv" ]] || fail "labels missing"

rm -rf "$tmp/out"
if H=00000000000000000000000000000000 run hdfs >/dev/null 2>&1; then fail "bad checksum accepted"; fi
[[ ! -f "$tmp/out/hdfs_1m.log" ]] || fail "output written despite bad checksum"
echo "PASS"
