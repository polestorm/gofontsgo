# Testy i pomiary

Każda liczba z datą, commitem i sposobem pomiaru.

| Data | Commit | Wynik | Sposób |
|---|---|---|---|
| 2026-12-06 | (przed pierwszym commitem) | etap 0: 2 przyjęte wymagania z testem (API-001, API-002), reszta szkic; brak kodu biblioteki | `go vet ./...`, `go test ./...` (Go 1.26.6, darwin/arm64) |
| 2026-12-06 | (przed pierwszym commitem) | etap 1: 13 przyjętych wymagań z testem, 7 szkiców; 15 plików fontów (4,4 MB) + 3 OFL.txt zgodne z manifestem; pokrycie: wszystkie kroje Polish, Punctuation, Currency; Latin1 wszystkie poza Noto Sans Mono (brak U+00AD) | `go test ./...`; `tools/fetchfonts -write` |
| 2026-12-06 | (przed pierwszym commitem) | `FuzzCmap` 60 s, `-parallel 2`: 10,2 mln wykonań, 0 błędów | `go test -fuzz=FuzzCmap -fuzztime=60s -parallel 2 ./fonts` (Mac właściciela, kontrola, nie kampania) |
