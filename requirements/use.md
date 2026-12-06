# Wymagania: użycie w HTML i PDF

Status: przyjęte

| Id | Wymaganie |
|---|---|
| USE-001 | `fonts.CSS(url, families...)` daje regułę `@font-face` na każdy krój z `font-family`, `font-style`, `font-weight`, `font-display: swap` i `src: url("…") format("truetype")` (albo `"opentype"` dla OTF z CFF); nazwa i adres są łańcuchami CSS z ucieczkami, więc nie mogą zamknąć reguły; wynik deterministyczny. `CSSDataURL` podaje adres `data:font/ttf;base64,…` (albo `font/otf`). |
| USE-002 | `fontserver.Handler(families...)` serwuje każdy plik pod `fontserver.Name` (nazwa pliku ze skrótem treści), z `Content-Type` `font/ttf` lub `font/otf`, `Cache-Control: public, max-age=31536000, immutable`, `ETag` (z `If-None-Match` → 304), `X-Content-Type-Options: nosniff`, z obsługą `Range`; nieznana ścieżka to 404; metody inne niż `GET` i `HEAD` to 405. |
| USE-003 | `fontserver.CSS(prefix, families...)` daje `@font-face` z adresami, które `Handler` zamontowany pod tym prefiksem obsługuje (zgodne z CSP `default-src 'self'`). |
| USE-004 | `PDFFonts(families...)` zwraca `[]NamedFont{Name, Data}` w kształcie `htmlpdf.Font`; `tools/pdfcheck` (osobny moduł) robi PDF z `gopdfgo/htmlpdf` każdym krojem i sprawdza `pdftotext`, że tekst z polskimi literami, cudzysłowami i walutami jest w nim jako ten sam tekst, a szerokości Encode Sans dają się wybrać obiema drogami z ADR 0003 (K4). |
| USE-005 | Program importujący jedną rodzinę rośnie o rozmiar jej plików i najwyżej 64 KiB; pakiet `fonts` nie wciąga `net/http`; pomiar `tools/size` zapisany w `docs/results/size.md` (K5, ADR 0003). |
