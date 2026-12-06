# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich przez `REQ: PREFIKS-nnn`; test
`TestRequirementsCovered` (`internal/project`) sprawdza pokrycie w obie strony. Mechanizm przeniesiony z `gozipgo`
(przez `gonbpratesgo`).

| Prefiks | Plik | Zakres | Etap | Status |
|---|---|---|---|---|
| `API` | `api.md` | proces, zależności, importy, stabilność API, kody błędów | 0, 1, 2 | przyjęte (API-001, API-002, API-004), API-003 szkic |
| `FILE` | `files.md` | pliki fontów: manifest, sumy, niezmienione pliki, licencje, NOTICE | 1 | przyjęte |
| `CMAP` | `cmap.md` | odczyt tablicy `cmap`, pokrycie znaków, zestawy znaków, wrogie pliki | 1, 3 | przyjęte (CMAP-001…005), CMAP-006 szkic |
| `USE` | `use.md` | `CSS`, `CSSDataURL`, `fontserver`, `PDFFonts`, rozmiar binarki | 2 | przyjęte |

## Szkic a wymaganie przyjęte

Plik ma wiersz `Status: szkic` albo `Status: przyjęte` (dokładnie te słowa, nic więcej w wierszu); wiersz dotyczy
tabel pod nim, do następnego takiego wiersza. Szkice zapisano przy zakładaniu repozytorium (2026-12-06), żeby
sesja etapu znała zamiar; etap zaczyna się od przeglądu swoich szkiców (ze specyfikacją OpenType w ręku dla
`CMAP`) i zmiany statusu. `TestRequirementsCovered` wymaga testu tylko dla wymagań przyjętych, ale odwołanie
`REQ:` do nieistniejącego identyfikatora jest błędem zawsze. Identyfikator raz przyjęty nie zmienia znaczenia;
wymaganie wycofane zostaje w pliku z dopiskiem.
