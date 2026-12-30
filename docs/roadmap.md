# Roadmap

Estimates of 2026-12-06, in hours of work with the assistant.

| Stage | Scope | Estimate | State |
|---|---|---|---|
| 0 | repository by the family rules: `README.md`, `NOTICE`, `docs/` (CHANGELOG, provenance, testing, test-log, errors), `requirements/` with a coverage test, CI; acceptance of ADR 0001 | 2–3 h | done 2026-12-06 (skeleton, API-001 and API-002 with tests, CI); ADR 0001 accepted |
| 1 | fonts from their sources (manifest, `tools/fetchfonts`), packages `notosans`, `notosansmono`, `encodesans` (three widths), `jetbrainsmono` with `//go:embed`, `cmap` parser (formats 4, 12), `Covers` and character sets, `TestCoverage` | 4–6 h | done 2026-12-06 (ADR 0002; 15 faces, `cmap` parser, `TestCoverage`, `tools/fetchfonts`) |
| 2 | `CSSDataURL`, `Handler` + `CSSURL`, `PDFFonts`; `tools/pdfcheck` with `gopdfgo/htmlpdf`; `tools/size` | 3–4 h | done 2026-12-06 (ADR 0003: question 6, `fonts/fontserver`, one package per Encode Sans width) |
| 3 | fuzzing of the `cmap` parser (M5 Pro / M6), comparison with alternatives (README), v0.1.0 with a signed tag | 2–3 h + queue | done: v0.1.0 on 2026-12-30 (signed tag; private repository, ADR 0004) |
| 4 | consumers move to the module (separate tasks in their repositories): ksefbridge (`internal/invoicepdf`, GUI), at most dev.xml.pro — production xml.pro is not migrated (owner's decision of 2026-12-30) | 1–2 h each | — |

Order: 1 before 2. Consumers depend on the signed tag v0.1.0, not on a pseudo-version (family rules).
