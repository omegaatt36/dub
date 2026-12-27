# Filesystem and scale tests

Run the volume probe on a writable test volume. It uses a new temporary directory and removes it after the test.

```sh
DUB_TEST_VOLUME=/Volumes/Test go test -count=1 -v ./tests/scale
go test -run '^$' -bench '^BenchmarkDirectory$' -benchtime=1x -benchmem ./tests/scale
```

The probe swaps two files twice and checks their contents and journal state.
A volume without stable identity must reject the preview. Check the log for this result.
The weekly workflow tests disposable APFS, case-sensitive APFS, ext4, and Btrfs volumes.
Use a separate test share for SMB or NFS. Do not disconnect a volume during this test.

The benchmark creates up to 100,000 empty files. Each swap changes two names in the full directory.
Render includes server-side HTML generation and response buffering. It excludes browser layout.
The RSS value is the process high-water mark. Run one case per process to compare RSS.
Allocation counts include transient objects.

```sh
go test -run '^$' -bench '^BenchmarkDirectory$/^10000$/^Render$' -benchtime=1x ./tests/scale
```

## Local reference

One iteration on Apple M4, macOS arm64, Go 1.27.5. Times are in milliseconds.
Use repeated measurements on the same machine for performance decisions.

| Files | Scan | Filter | Preview | Render | Swap |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1,000 | 1.69 | 0.18 | 3.86 | 3.47 | 24.63 |
| 10,000 | 23.65 | 1.52 | 44.93 | 27.25 | 53.93 |
| 50,000 | 114.15 | 7.09 | 260.78 | 177.13 | 171.38 |
| 100,000 | 304.01 | 17.69 | 626.14 | 418.46 | 257.14 |
