# 0002 Typeface sources, name, publication, link with gopdfgo

Status: accepted · 2026-12-06 (owner's decision of 2026-12-06: "choose the simpler version" — the
recommendations for questions 1–5 of `open-questions.md` accepted; the findings they rest on are there in the
section "Findings for questions 1 and 2").

## Decision

1. **Each family comes from its authors' repository**, file by file, with the address pinned to a full commit;
   the manifest has one SHA-256 per file, and `tools/fetchfonts` downloads the files one by one (no release
   archives):

   | Family | Repository | Commit | Directory |
   |---|---|---|---|
   | Noto Sans, Noto Sans Mono | `notofonts/notofonts.github.io` | `bfc31afe577504bc57290a92d067747a4331e3a3` | `fonts/NotoSans/unhinted/ttf/`, `fonts/NotoSansMono/unhinted/ttf/` |
   | Encode Sans (three widths) | `thundernixon/Encode-Sans` | `6407de854a4dc3bfbe2160a11c5b57f5a1baf3bc` | `fonts/EncodeSans/static/` |
   | JetBrains Mono | `JetBrains/JetBrainsMono` | `cd5227bd1f61dff3bbd6c814ceaf7ffd95e947d9` (tag `v2.304`) | `fonts/ttf/` |

   Noto from this source is the same bytes as in the two private consumer applications (checked 2026-12-06), so moving the
   consumers does not change their PDFs. `google/fonts` is out: it has these families only as variable fonts.
2. **Encode Sans from one version (`thundernixon`, 2020)** in all three widths: consistent metrics and the same
   look as the variable font on Google Fonts that the GUI uses today. Inside the files all widths belong to the
   family "Encode Sans"; the module names them "Encode Sans", "Encode Sans Semi Condensed" and "Encode Sans
   Condensed" in `@font-face` and `PDFFonts` (the CSS name is ours and the file stays unchanged, so the Reserved
   Font Name clause does not come into play). The `impallari` version (2017) is out: older and different from the
   variable font.
3. **The name stays `gofontsgo`.** The scope of v0.1.0 is OFL typefaces; a typeface under another free licence
   would only need a change of the description.
4. *(Replaced by ADR 0004 of 2026-12-06: private for now.)* **Public from v0.1.0**: then a full README with the
   comparison from the stage 3 measurements, a public repository with the `gogo` topic, an entry in
   `polestorm/README.md` — not earlier.
5. **The link with `gopdfgo` is on the caller's side**: `PDFFonts` returns `[]fonts.NamedFont`, the consumer
   turns it into `[]htmlpdf.Font` with a loop; `gopdfgo` unchanged. An adapter is reconsidered with a third
   consumer.
