# Loghub datasets

Source: <https://github.com/logpai/loghub>. Full logs: <https://zenodo.org/records/8196385>.
Datasets are never committed (`data/` is gitignored).

## Get them

1. Install `bash`, `curl`, `tar`, `unzip` and `make` (on Windows, use WSL).
2. From the repo root run `make data-2k` (about 1.3 MB).
3. Run `make data-linux` (232 kB).
4. Run `make data-hdfs` (186.6 MB download; keep about 350 MB free).
5. Check the printed line counts: `hdfs_100k.log` is 100000 and `hdfs_1m.log` is 1000000.

`make data` does steps 2 to 4. Without `make`: `bash scripts/fetch_loghub.sh all`.

## Exact links

| File | Link | Checksum |
|---|---|---|
| HDFS_v1.zip | <https://zenodo.org/records/8196385/files/HDFS_v1.zip?download=1> | md5 `76a24b4d9a6164d543fb275f89773260` |
| Linux.tar.gz | <https://zenodo.org/records/8196385/files/Linux.tar.gz?download=1> | md5 `6d1802d7778126f21c001c6aa7b6b106` |
| HDFS 2k | <https://github.com/logpai/loghub/tree/dd61d0952749ee7963bde24220d1be5ede023033/HDFS> | sha256 in the script |
| Linux 2k | <https://github.com/logpai/loghub/tree/dd61d0952749ee7963bde24220d1be5ede023033/Linux> | sha256 in the script |

## If a download fails

Download the archive in a browser from the link above, put it in
`data/loghub/archives/` under the name in the table, and run the same command
again. The script verifies it and skips the download.

## Output in `data/loghub/`

| File | Use |
|---|---|
| `2k/*_2k.log` + `_structured.csv`, `_templates.csv` | Parser accuracy (P1-M2.1) |
| `hdfs_100k.log` | Lossless round-trip (P1-M2.2) |
| `hdfs_1m.log` | Storage and throughput benchmarks (P1-M4.2), search (P1-M2.3) |
| `linux_full.log` | Second log format |
| `hdfs_anomaly_label.csv` | Anomaly labels (Phase 2/3) |

The HDFS slices are the first N lines of `HDFS.log`.

## Notes

- **Linux has only about 25.5k lines**, so it cannot give a 100k or 1M set. The
  1M benchmark uses HDFS. Do not repeat Linux lines to pad it: that inflates the
  compression ratio.
- **Line endings are CRLF** in the samples. Keep the `\r` so reconstruction is
  byte-for-byte.
- `.gitignore` ignores `*.log`, so a small test fixture needs another extension
  (for example `testdata/sample.txt`).

## Licence and citation

The Zenodo record lists CC BY 4.0 and describes the data as free for research or
academic use. Cite the Loghub paper (ISSRE 2023, arXiv:2008.06448) in the report.
