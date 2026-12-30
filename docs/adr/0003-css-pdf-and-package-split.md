# 0003 CSS and PDF, Encode Sans widths in PDF, package split

Status: accepted · 2026-12-06 (a technical decision in stage 2, within ADR 0001 and 0002; settles question 6)

## Context

1. **Question 6.** `htmlpdf.Font` has only `Name` (for messages) and `Data`, and the Encode Sans files of every
   width say "Encode Sans". Measured on 2026-12-06 (`tools/pdfcheck`, gopdfgo v0.1.1, the width of a word from
   `pdftotext -bbox` compared with a PDF made with the right file alone; raw output `docs/results/pdfcheck.txt`):
   - `Options.Fonts` + `font-family: "Encode Sans Semi Condensed"` — the engine does not know that name and
     takes the normal-width face (245 pt instead of 227 pt on the sample word);
   - `Options.Fonts` + `font-family: "Encode Sans"` + `font-stretch: semi-condensed | condensed` — the right
     file for every width and weight (9 of 9);
   - the `@font-face` rules of `CSSDataURL` in the page's `<style>` + the module's names — the right file
     (9 of 9).
2. **Size (K5).** Measured by `tools/size` on 2026-12-06 (`docs/results/size.md`): package `fonts` with `Handler`
   imported `net/http`, so every program using the module grew by 1.74 MB, also one that only makes PDF (more
   than one typeface). Package `encodesans` with three widths embedded 1.46 MB even when a program used one.

## Decision

1. **The family names stay as in ADR 0002** ("Encode Sans Semi Condensed" etc.) — they work in browsers and in
   `htmlpdf` through the module's CSS rules. Who passes the files through `PDFFonts`/`Options.Fonts` picks the
   width with `font-family: "Encode Sans"` and `font-stretch`; the package documentation and the README say so.
   `tools/pdfcheck` guards both ways for every `gopdfgo` version. Files unchanged, `gopdfgo` unchanged.
2. **The font server in a package of its own, `fonts/fontserver`** (`Handler`, `CSS(prefix, …)`, `Name`).
   Package `fonts` imports neither `os` nor `net/…` (`TestImports`); a program pays for `net/http` only when it
   serves fonts. This moves the functions of ADR 0001 point 3 (`Handler`, `CSSURL` → `fontserver.Handler`,
   `fontserver.CSS`) without changing what they do.
3. **`fonts.CSS(url, families...)`** — `@font-face` rules with the address given by the caller's function (e.g.
   a CDN, another server); `CSSDataURL` and `fontserver.CSS` are cases of it.
4. **One package per Encode Sans width**: `encodesans`, `encodesanssemicondensed`, `encodesanscondensed` (like the
   `google/fonts` directories), each with `Family`, its own manifest and a copy of `OFL.txt`.
5. **K5 threshold**: a program with one family grows by its files and at most 64 KiB (`TestOverhead` in
   `tools/size`); measured 16.5–26.6 KB.
