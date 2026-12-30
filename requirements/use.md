# Requirements: use in HTML and PDF

Status: accepted

| Id | Requirement |
|---|---|
| USE-001 | `fonts.CSS(url, families...)` gives one `@font-face` rule per face with `font-family`, `font-style`, `font-weight`, `font-display: swap` and `src: url("…") format("truetype")` (or `"opentype"` for OTF with CFF); the name and the address are CSS strings with escapes, so they cannot close the rule; the output is deterministic. `CSSDataURL` gives the address `data:font/ttf;base64,…` (or `font/otf`). |
| USE-002 | `fontserver.Handler(families...)` serves every file under `fontserver.Name` (the file name with a content hash), with `Content-Type` `font/ttf` or `font/otf`, `Cache-Control: public, max-age=31536000, immutable`, `ETag` (`If-None-Match` → 304), `X-Content-Type-Options: nosniff` and `Range` support; an unknown path is 404; methods other than `GET` and `HEAD` are 405. |
| USE-003 | `fontserver.CSS(prefix, families...)` gives `@font-face` rules with the addresses that `Handler` mounted at that prefix serves (compatible with a CSP of `default-src 'self'`). |
| USE-004 | `PDFFonts(families...)` returns `[]NamedFont{Name, Data}` in the shape of `htmlpdf.Font`; `tools/pdfcheck` (a separate module) makes a PDF with `gopdfgo/htmlpdf` in every face and checks with `pdftotext` that a text with Polish letters, quotation marks and currency signs is in it as the same text, and that the widths of Encode Sans can be chosen both ways of ADR 0003 (K4). |
| USE-005 | A program that imports one family grows by the size of its files and at most 64 KiB; package `fonts` does not pull in `net/http`; the `tools/size` measurement is kept in `docs/results/size.md` (K5, ADR 0003). |
