#!/usr/bin/env bash
# Fetch the standard Loghub test logs (P1-M4.1). Nothing downloaded here is committed.
#
# Usage: scripts/fetch_loghub.sh [2k|linux|hdfs|all]   (default: 2k)
#   2k     HDFS + Linux 2,000-line samples with ground-truth templates (~1.3 MB)
#   linux  full Linux log, ~25.5k lines (232 kB download)
#   hdfs   HDFS 100k and 1M line slices (186.6 MB download, ~350 MB on disk)
#   all    everything above
#
# Output goes to $LOGHUB_DIR (default: <repo>/data/loghub). Files are never
# converted: Loghub logs use CRLF, and compression tests need the exact bytes.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="${LOGHUB_DIR:-$ROOT/data/loghub}"
ZENODO="${ZENODO_BASE:-https://zenodo.org/records/8196385/files}"
GITHUB="${GITHUB_BASE:-https://raw.githubusercontent.com/logpai/loghub/dd61d0952749ee7963bde24220d1be5ede023033}"
HDFS_MD5="${HDFS_MD5:-76a24b4d9a6164d543fb275f89773260}"
LINUX_MD5="${LINUX_MD5:-6d1802d7778126f21c001c6aa7b6b106}"

die() { echo "error: $*" >&2; exit 1; }
need() { command -v "$1" >/dev/null 2>&1 || die "'$1' is not installed"; }

md5of() {
  if command -v md5sum >/dev/null 2>&1; then md5sum "$1" | cut -d' ' -f1
  else md5 -q "$1"; fi
}
sha256of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1
  else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# download URL DEST
download() {
  echo "downloading $1"
  curl -fL --progress-bar --retry 3 --retry-delay 5 -o "$2.part" "$1" || die "download failed: $1"
  mv "$2.part" "$2"
}

# archive URL DEST MD5: reuse a verified copy, otherwise download and verify.
archive() {
  if [[ -f "$2" && "$(md5of "$2")" == "$3" ]]; then
    echo "using cached $2"; return
  fi
  download "$1" "$2"
  local got; got="$(md5of "$2")"
  if [[ "$got" != "$3" ]]; then
    rm -f "$2"
    die "checksum mismatch for $1 (want $3, got $got)"
  fi
}

# sample NAME SHA256: one 2k file from the Loghub GitHub repo.
sample() {
  local name="$1" dest="$OUT/2k/$1" dir="${1%%_*}"
  if [[ ! -f "$dest" || "$(sha256of "$dest")" != "$2" ]]; then
    download "$GITHUB/$dir/$name" "$dest"
    [[ -n "${GITHUB_BASE:-}" || "$(sha256of "$dest")" == "$2" ]] || die "checksum mismatch for $name"
  fi
}

fetch_2k() {
  mkdir -p "$OUT/2k"
  sample HDFS_2k.log                  7c967000980c086ed55fa6544ba4f05fe66d44622795e890c68caf8bbb635035
  sample HDFS_2k.log_structured.csv   729df59774e3dde934044028546d2a55d5e3d4370b9d12fcebbe4c087b2bf7b4
  sample HDFS_2k.log_templates.csv    a07307511f67c9dc1f41ae730ae60dcce8360f2c72742f0b8a3a9cf1a403d1db
  sample Linux_2k.log                 b3e20bc1afe732ab1bf3ed1de4bf9c809e4194e02f7dea911d918e5342e8e173
  sample Linux_2k.log_structured.csv  7c86d7b0ecb961a25f00d9475a154df97613b9974f31ce142a146caa2017c71e
  sample Linux_2k.log_templates.csv   60ed088e0aa899a467c66863c30e2ae460d7bc1def1a65bff70ec47a668df0f7
}

fetch_linux() {
  need tar
  mkdir -p "$OUT/archives"
  local tgz="$OUT/archives/Linux.tar.gz" member
  archive "$ZENODO/Linux.tar.gz?download=1" "$tgz" "$LINUX_MD5"
  member="$(tar -tzf "$tgz" | grep -E '(^|/)Linux\.log$' | sed -n 1p)" || die "Linux.log not found in archive"
  tar -xzOf "$tgz" "$member" > "$OUT/linux_full.log.part"
  mv "$OUT/linux_full.log.part" "$OUT/linux_full.log"
}

fetch_hdfs() {
  need unzip
  mkdir -p "$OUT/archives"
  local zip="$OUT/archives/HDFS_v1.zip" list member labels
  archive "$ZENODO/HDFS_v1.zip?download=1" "$zip" "$HDFS_MD5"
  list="$(unzip -Z1 "$zip")"
  member="$(grep -E '(^|/)HDFS\.log$' <<<"$list" | sed -n 1p)" || die "HDFS.log not found in archive"
  echo "slicing first 1,000,000 lines of $member"
  # awk reads the whole stream, so unzip is never killed by a closed pipe.
  unzip -p "$zip" "$member" | LC_ALL=C awk 'NR <= 1000000' > "$OUT/hdfs_1m.log.part"
  mv "$OUT/hdfs_1m.log.part" "$OUT/hdfs_1m.log"
  LC_ALL=C awk 'NR <= 100000' "$OUT/hdfs_1m.log" > "$OUT/hdfs_100k.log.part"
  mv "$OUT/hdfs_100k.log.part" "$OUT/hdfs_100k.log"
  # Block-level anomaly labels, needed for Phase 2/3 evaluation.
  if labels="$(grep -E '(^|/)anomaly_label\.csv$' <<<"$list" | sed -n 1p)"; then
    unzip -p "$zip" "$labels" > "$OUT/hdfs_anomaly_label.csv"
  else
    echo "warning: anomaly_label.csv not found in archive" >&2
  fi
}

need curl
case "${1:-2k}" in
  2k)    fetch_2k ;;
  linux) fetch_linux ;;
  hdfs)  fetch_hdfs ;;
  all)   fetch_2k; fetch_linux; fetch_hdfs ;;
  -h|--help) sed -n '2,13p' "${BASH_SOURCE[0]}"; exit 0 ;;
  *)     die "unknown target '$1' (use 2k, linux, hdfs or all)" ;;
esac

echo; echo "line counts in $OUT:"
find "$OUT" -name '*.log' -type f | sort | while read -r f; do
  printf '  %10d  %s\n' "$(awk 'END { print NR }' "$f")" "${f#"$OUT"/}"
done
