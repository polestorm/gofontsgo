# Requirements: font files

Status: accepted

| Id | Requirement |
|---|---|
| FILE-001 | Every file of a family directory (except `*.go` and `manifest.json`) has an entry in its `manifest.json`: name, `raw.githubusercontent.com` address pinned to a full commit, SHA-256; the test computes the SHA-256 of the file on disk and of the bytes embedded in the program and compares them with the manifest; a file without an entry or an entry without a file is an error; `Family.Source` names the repository and commit of the face files (K1, `TestManifest`). |
| FILE-002 | `tools/fetchfonts` downloads every file from the address in the manifest and checks its SHA-256; a difference makes the tool fail (K1). |
| FILE-003 | The files are unchanged: no subsetting, no conversion and no renaming of the typeface (the Reserved Font Name clause of the OFL does not come into play); follows from FILE-001 and FILE-002. |
| FILE-004 | Every family has next to its files an `OFL.txt` with a copy of the licence and the copyright notice from the source; `Family.License` returns that text; `NOTICE` names every family with its authors and licence (K6, test). |
| FILE-005 | Static TTF/OTF only: a file with an `fvar` table fails the test, and WOFF, WOFF2 and TTC collections end reading with `SFNT_HEADER` (ADR 0001 point 4); the weight and style given in the family package agree with the file's `OS/2` table (`TestStaticFaces`). |
