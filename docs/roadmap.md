# Plan

Szacunki z 2026-12-06, w godzinach pracy z asystentem.

| Etap | Zakres | Szacunek | Stan |
|---|---|---|---|
| 0 | repozytorium według reguł rodziny: `README.md`, `NOTICE`, `docs/` (CHANGELOG, provenance, testing, test-log, errors), `requirements/` z testem pokrycia, CI; przyjęcie ADR 0001 | 2–3 h | wykonany 2026-12-06 (szkielet, API-001 i API-002 z testami, CI); ADR 0001 przyjęta |
| 1 | pobranie krojów ze źródeł (manifest, `tools/fetchfonts`), pakiety `notosans`, `notosansmono`, `encodesans` (trzy szerokości), `jetbrainsmono` z `//go:embed`, parser `cmap` (formaty 4, 12), `Covers` i zestawy znaków, `TestCoverage` | 4–6 h | wykonany 2026-12-06 (ADR 0002; 15 krojów, parser `cmap`, `TestCoverage`, `tools/fetchfonts`) |
| 2 | `CSSDataURL`, `Handler` + `CSSURL`, `PDFFonts`; `tools/pdfcheck` z `gopdfgo/htmlpdf`; `tools/size` | 3–4 h | wykonany 2026-12-06 (ADR 0003: pytanie 6, `fonts/fontserver`, pakiet na szerokość Encode Sans) |
| 3 | fuzzing parsera `cmap` (M5 Pro / M6), porównanie z alternatywami (README), v0.1.0 z podpisanym tagiem | 2–3 h + kolejka | w toku 2026-12-06: porównanie z `gofont` w README, CMAP-006, API-003 wykonane; kampania `FuzzCmap` 24 h rdzenia na M6 przeszła bez błędów 2026-12-07 (`docs/test-log.md`); v0.1.0 z podpisanym tagiem czeka na zgodę właściciela; repozytorium zostaje prywatne (ADR 0004) |
| 4 | przejście konsumentów (osobne zadania w ich repozytoriach): ksefbridge (`internal/invoicepdf`, GUI), xml.pro (sklep #328) | 1–2 h każdy | — |

Kolejność: 1 przed 2. Etap 4 w ksefbridge może ruszyć na pseudo-wersji po etapie 2.
