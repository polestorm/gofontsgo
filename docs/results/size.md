# Binary size

Measured by `tools/size` (`cd tools/size && go run . -root ../.. -o ../../docs/results/size.md`) with go1.26.6 on darwin/arm64, `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`. A program that imports only `fmt` is 1641346 bytes; each row is a program that also imports the packages named. Payload is the size of the files the package embeds (fonts and OFL.txt); overhead is growth minus payload. Fingerprint of the case list: 4049f0640fdf.

| Case | Binary | Growth | Payload | Overhead |
|---|---:|---:|---:|---:|
| fonts only | 1658002 | 16656 | 0 | 16656 |
| notosans | 3424930 | 1783584 | 1756952 | 26632 |
| notosansmono | 2054402 | 413056 | 393056 | 20000 |
| encodesans | 2318626 | 677280 | 651147 | 26133 |
| encodesanssemicondensed | 2153506 | 512160 | 492159 | 20001 |
| encodesanscondensed | 1988370 | 347024 | 330499 | 16525 |
| jetbrainsmono | 1938818 | 297472 | 278299 | 19173 |
| fonts/fontserver + jetbrainsmono | 3966098 | 2324752 | 278299 | 2046453 |
