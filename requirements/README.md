# Requirements

Every requirement has an id `PREFIX-nnn`. Tests refer to them with `REQ: PREFIX-nnn`; the test
`TestRequirementsCovered` (`internal/project`) checks the coverage both ways. The mechanism comes from `gozipgo`
(through `gonbpratesgo`).

| Prefix | File | Scope | Stage | Status |
|---|---|---|---|---|
| `API` | `api.md` | process, dependencies, imports, API stability, error codes | 0, 1, 2, 3 | accepted |
| `FILE` | `files.md` | font files: manifest, sums, unchanged files, licences, NOTICE | 1 | accepted |
| `CMAP` | `cmap.md` | reading the `cmap` table, character coverage, character sets, hostile files | 1, 3 | accepted |
| `USE` | `use.md` | `CSS`, `CSSDataURL`, `fontserver`, `PDFFonts`, binary size | 2 | accepted |

## Draft and accepted requirements

A file has a line `Status: draft` or `Status: accepted` (exactly these words, nothing else on the line); the line
applies to the tables below it, up to the next such line. The drafts were written when the repository was set up
(2026-12-06), so that the session of each stage knew the intent; a stage began by reviewing its drafts (with the
OpenType specification at hand for `CMAP`) and changing their status. `TestRequirementsCovered` asks for a test
only for accepted requirements, but a `REQ:` reference to an id that does not exist is always an error. An id,
once accepted, never changes its meaning; a withdrawn requirement stays in its file with a note.
