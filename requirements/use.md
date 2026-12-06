# Wymagania: użycie w HTML i PDF

Status: szkic

| Id | Wymaganie |
|---|---|
| USE-001 | `CSSDataURL(families...)` daje blok `@font-face` na każdy krój z `font-family`, `font-weight`, `font-style` i `src: url(data:font/ttf;base64,…) format("truetype")` (albo `font/otf`, `"opentype"`); wynik deterministyczny (ta sama kolejność, te same bajty). |
| USE-002 | `Handler(families...)` serwuje każdy plik pod nazwą zawierającą skrót treści, z `Content-Type` `font/ttf` lub `font/otf`, `Cache-Control: public, max-age=31536000, immutable` i `ETag`; nieznana ścieżka to 404; tylko `GET` i `HEAD`. |
| USE-003 | `CSSURL(prefix, families...)` daje `@font-face` z adresami zgodnymi z `Handler` pod tym samym prefiksem (zgodne z CSP `default-src 'self'`). |
| USE-004 | `PDFFonts(families...)` zwraca `[]NamedFont{Name, Data}` w kształcie `htmlpdf.Font`; `tools/pdfcheck` (osobny moduł) robi PDF z `gopdfgo/htmlpdf` i sprawdza, że tekst z polskimi literami jest w nim jako tekst (K4). |
| USE-005 | Program importujący jedną rodzinę rośnie o rozmiar jej plików i nie więcej niż ustalony narzut; pomiar `tools/size` zapisany w `docs/results/` (K5). |
