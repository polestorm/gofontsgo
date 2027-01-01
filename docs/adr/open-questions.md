# Open questions

Questions 1–5 were settled on 2026-12-06 by ADR 0002, and question 6 on the same day by ADR 0003. They stay in
this file for the record. There are no open questions.

1. **Typeface sources** — from upstream releases (Noto: `notofonts/latin-greek-cyrillic`, a release with static
   TTF; Encode Sans and JetBrains Mono: `google/fonts` or the authors' releases, directory `ofl/…`) or from
   `google/fonts` alone for all? Establish which release the Noto Sans in the consumer applications comes from
   (by its SHA-256).
2. **Encode Sans** — `google/fonts` sometimes has it only as a variable font; are there static instances
   300/400/600/700 from the author (Impallari Type), or do we make them ourselves (that changes the file → the
   Reserved Font Name clause; check the family's OFL.txt)?
3. **Name** — `gofontsgo` or a narrower one (`gooflfontsgo`)? The scope is OFL typefaces only.
4. **Publication** — public from v0.1.0? Redistribution under the OFL is allowed; the entry in
   `polestorm/README.md` only when public.
5. **Adapter for `gopdfgo`** — stays on the caller's side (one loop), or does `gopdfgo/htmlpdf` accept a
   `NamedFont` interface?
6. **The name of the Encode Sans widths in PDF** (stage 2, came up on 2026-12-06) — `htmlpdf.Font` has only `Name`
   (for messages) and `Data`, so the engine takes the family name from the file, and the Encode Sans files of
   every width say "Encode Sans" (nameID 16; nameID 1: "Encode Sans SmCnd", "Encode Sans Cnd"). Check with
   `tools/pdfcheck` which name selects the width in HTML in `htmlpdf`; if it is not "Encode Sans Semi
   Condensed", `PDFFonts` documents the name from the file, or `gopdfgo` gets a family name field (a decision in
   `gopdfgo`). The file is not changed (Reserved Font Name).

## Findings for questions 1 and 2 (2026-12-06, before the decision of ADR 0002)

- `google/fonts` has **only variable fonts** for Noto Sans, Noto Sans Mono, JetBrains Mono and the normal Encode
  Sans (`NotoSans[wdth,wght].ttf`, `JetBrainsMono[wght].ttf`, `EncodeSans[wdth,wght].ttf`); it has static files
  only for Encode Sans Condensed and Semi Condensed (from `impallari/Encode-Sans`, commit `370cdcc`, a version
  from before 2020). `google/fonts` alone for all is out under the "static only" rule (ADR 0001 point 4).
- **The Noto in the consumer applications comes from `notofonts/notofonts.github.io`, variant `unhinted/ttf`**: the SHA-256 of
  NotoSans-Regular, NotoSans-Bold and NotoSansMono-Regular match the files on branch `main` byte for byte
  (commit `bfc31afe57`, 2026-12-06); versions in the `name` table: Noto Sans 2.015, Noto Sans Mono 2.014 (the
  latest releases in `notofonts/latin-greek-cyrillic`). The same directory has the files one by one, so
  `tools/fetchfonts` need not download the release archives (117 MB and 32 MB).
- **JetBrains Mono**: static TTF in the author's repository, `fonts/ttf/`, tag `v2.304` (`cd5227b`).
- **Encode Sans**: static instances exist at the authors' in two versions: (a) `thundernixon/Encode-Sans`, commit
  `6407de8` (the source of the variable font in `google/fonts`, 2020), `fonts/EncodeSans/static/`, 45 files: 5
  widths × 9 weights, all in the family "Encode Sans" (e.g. `EncodeSans-SemiCondensedRegular.ttf`); (b)
  `impallari/Encode-Sans` (2017), 45 files in separate families ("Encode Sans Condensed" …), the same as in
  `google/fonts`. The Encode Sans licence has the **Reserved Font Name "Encode Sans"**, so our own instances made
  from the variable font would need a new typeface name — they are out.
