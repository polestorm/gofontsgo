# Changelog

Release tags are signed (SSH key, `git tag -v`) from v0.1.0 on.

## Unreleased

- All text of the repository (comments, design records, requirements) is in English; no code changes.
- The repository is public (ADR 0005).

## v0.1.0 — 2026-12-30

First release.


- Repository set up (stage 0): requirements with a coverage test, import rules, CI.
- Stage 1: packages `notosans`, `notosansmono`, `encodesans` (three widths), `jetbrainsmono` with unchanged
  upstream files, manifests and licences; `fonts` with `Family`, `Face`, `Covers`, character sets and `Error`;
  `tools/fetchfonts`.
- Stage 2: `fonts.CSS`, `fonts.CSSDataURL`, `fonts.PDFFonts`; package `fonts/fontserver` (`Handler`, `CSS`,
  `Name`); Encode Sans split into `encodesans`, `encodesanssemicondensed`, `encodesanscondensed` (ADR 0003);
  `tools/pdfcheck` and `tools/size`.
