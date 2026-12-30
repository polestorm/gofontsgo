# Requirements: API and process

Status: accepted

| Id | Requirement |
|---|---|
| API-001 | Every accepted requirement in `requirements/` has a test that refers to it (`REQ:`), and every reference names an existing requirement; `TestRequirementsCovered` checks this. |
| API-002 | The module has no `require` section and builds with `CGO_ENABLED=0`; library code imports only the standard library and its own packages; no package imports `unsafe`; a family package (any but `fonts`, `fonts/…` and `internal/…`) imports only `embed` and `github.com/polestorm/gofontsgo/fonts`, so importing one family does not pull in another one's data (K5); package `fonts` imports neither `os` nor `net/…` (it gets the data from the family packages; the HTTP server is in `fonts/fontserver`, ADR 0003). Checked by `TestImports` and CI. |
| API-003 | The public API of every library package is kept in `api/<package>.txt` (exported declarations, without comments); `TestAPISnapshot` compares it with the code, and a change needs `-update-api`. |
| API-004 | Errors are of type `*fonts.Error` with a stable code (`errors.Is` compares codes); the set of codes in the code and in `docs/errors.md` is the same (`TestErrorCatalog`). |
