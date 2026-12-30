# 0001 Scope and acceptance criteria

Status: accepted · 2026-12-06 (prepared in the ksefbridge session; owner's decision of 2026-12-06 that the
module is made; accepted unchanged by the owner's decision of 2026-12-06 at the end of stage 0). The open
questions in `open-questions.md` are settled in stage 1.

## Context

The family's programs print PDF in pure Go (`gopdfgo/htmlpdf`, without system fonts) and serve HTML pages from a
local server, often without internet access (a customer's VM) and with a CSP of `default-src 'self'`. Both need a
font embedded in the program. Today xml.pro and ksefbridge each keep a copy of Noto Sans with a hand-written
base64 `@font-face` and a list of `htmlpdf.Font`. More typefaces (Encode Sans, its widths for the ksefbridge GUI)
would multiply the copies. Choosing a typeface also needs to know whether it has Polish letters — Orbitron (the
StormHorizon logo font) does not.

## Decision

1. **Module `github.com/polestorm/gofontsgo`**, without dependencies, without cgo, meant to be published.
2. **One package per typeface family** (`notosans`, `notosansmono`, `encodesans`, `jetbrainsmono`, …), each with
   its own `//go:embed`. A program carries only the faces of the packages it imports (Noto Sans Regular + Bold
   ≈ 0.86 MB).
3. **A shared package `fonts`** with types and operations, without embedded data:
   - `Family{Name, Faces []Face, License, Source}`, `Face{Weight, Style, FileName, Data}`;
   - `CSSDataURL(families...)` — `@font-face` with `data:` (a self-contained page, e.g. the input of
     `ksefview` to PDF);
   - `Handler(families...)` + `CSSURL(prefix, families...)` — the font as an HTTP resource with a long cache
     (GUI: the browser downloads it once, the page is lighter than with base64; compatible with CSP `'self'`);
   - `PDFFonts(families...) []NamedFont{Name, Data}` — the shape of `htmlpdf.Font` without depending on
     `gopdfgo` (one-line conversion by the caller; a possible adapter belongs in `gopdfgo`, not here);
   - `Covers(face, runes)` / character sets (`Polish`, `Latin1`, `Currency` …) — reading the `cmap` table of
     TTF/OTF with a small parser of our own (formats 4 and 12).
4. **Static TTF/OTF only** (no variable fonts, no WOFF2): `gopdfgo` has variable fonts and WOFF2 as "should"
   (`gopdfgo/docs/scope.md`), and browsers read TTF.
5. **Unchanged files**, with the OFL licence and a manifest of origin (address, commit / release, SHA-256);
   `tools/fetchfonts` reproduces and checks them.
6. The first typefaces — the set proven in xml.pro: **Noto Sans** (Regular, Bold, Italic, BoldItalic) and **Noto
   Sans Mono** (documents, invoices, e-SF PDF; today copies in `xml.pro/internal/esfpdf/fonts` and
   `internal/shop/fonts`), **Encode Sans** (300–600; GUI), **Encode Sans Semi Condensed** (400–600; dense
   tables), **Encode Sans Condensed** (400, 600; numbers and dates), **JetBrains Mono** (400; fixed width).
   Orbitron is dropped (no Polish letters, owner's decision of 2026-12-06).

Later changes: point 3 — `Handler` and `CSSURL` moved to `fonts/fontserver` (ADR 0003); point 1 — the
repository stays private for now (ADR 0004).

## Acceptance criteria for v0.1.0

| # | Criterion | Measured by | ROADIE |
|---|---|---|---|
| K1 | every file matches the manifest (SHA-256), `tools/fetchfonts` reproduces it from the source | test, tool | R |
| K2 | every face covers its declared character set (Noto Sans, Encode Sans: Polish letters, „”, –, …, €); every face declares a set and a test checks it on the file | `TestCoverage` | D |
| K3 | `cmap` from a hostile file: an error with a stable code, no panic; fuzzing of the parser ≥ 24 core-hours | tests, M5 Pro / M6 queue | I |
| K4 | a PDF from `gopdfgo/htmlpdf` with a font of the module contains the Polish letters (a test in `tools/`, a separate module, so the library gets no dependency) | `tools/pdfcheck` | R |
| K5 | no dependencies, `CGO_ENABLED=0`, importing one family does not pull in another one's data (binary size measured) | CI, `TestImports`, `tools/size` | E |
| K6 | every licence file (OFL.txt) next to its family, NOTICE with the list of typefaces and their authors | review, test | O |
| K7 | README and documentation by the family rules; comparison with `golang.org/x/image/font/gofont` (Go fonts, BSD), `go-opentype/fonts`, a hand-made copy + base64 | review | O |

## Out of scope for v0.1.0

Font subsetting (the PDF engine does it), text shaping, rendering, looking up system fonts, icons.
