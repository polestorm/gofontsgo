# 0005 The repository is public

Status: accepted · 2027-01-01 (owner's decision of 2027-01-01: "the history may stay, make the repository
public"). Replaces ADR 0004.

## Decision

1. `github.com/polestorm/gofontsgo` is public from 2027-01-01, with the `gogo` topic and an entry in the project
   table of `polestorm/README.md`.
2. The history stays as it is. Earlier commits name the private applications that use the module; the current
   files call them "two private consumer applications". Rewriting the history would move the signed tag v0.1.0,
   which the family rules forbid.
3. The first CI run of the full matrix (Linux, macOS, Windows; Go 1.26 and stable) happens after the change of
   visibility, since public repositories have free Actions minutes. The owner does not start paid runs in private
   repositories.
