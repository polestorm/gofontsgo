# Testy i pomiary

Każda liczba z datą, commitem i sposobem pomiaru.

| Data | Commit | Wynik | Sposób |
|---|---|---|---|
| 2026-12-06 | (przed pierwszym commitem) | etap 0: 2 przyjęte wymagania z testem (API-001, API-002), reszta szkic; brak kodu biblioteki | `go vet ./...`, `go test ./...` (Go 1.26.6, darwin/arm64) |
| 2026-12-06 | (przed pierwszym commitem) | etap 1: 13 przyjętych wymagań z testem, 7 szkiców; 15 plików fontów (4,4 MB) + 3 OFL.txt zgodne z manifestem; pokrycie: wszystkie kroje Polish, Punctuation, Currency; Latin1 wszystkie poza Noto Sans Mono (brak U+00AD) | `go test ./...`; `tools/fetchfonts -write` |
| 2026-12-06 | (przed pierwszym commitem) | `FuzzCmap` 60 s, `-parallel 2`: 10,2 mln wykonań, 0 błędów | `go test -fuzz=FuzzCmap -fuzztime=60s -parallel 2 ./fonts` (Mac właściciela, kontrola, nie kampania) |
| 2026-12-06 | po `4b730df` (zmiany etapu 2 przed commitem) | etap 2: 18 przyjętych wymagań z testem, 2 szkice; `pdfcheck` 33/33 (tekst 15 krojów, wybór 9 krojów Encode Sans obiema drogami, ADR 0003); rozmiar: sam `fonts` +16,6 KB, rodzina = pliki + 16,5–26,6 KB, `fontserver` +1,75 MB (`net/http`) | `tools/pdfcheck` (gopdfgo v0.1.1, pdftotext 26.10.0), `tools/size` (go1.26.6 darwin/arm64); `docs/results/` |
| 2026-12-06 | po `3957190` (zmiany etapu 3 przed commitem) | CMAP-006: parser `cmap` i `x/image/font/sfnt` (v0.48.0, czarna skrzynka) zgodne na 1 112 064 punktach kodowych × 15 plików; pokrycie: gofontsgo 14/15 krojów wszystkie cztery zestawy, gofont 12/12 | `tools/compare`; `docs/results/compare.md` |
