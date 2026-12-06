# Wymagania: API i proces

Status: przyjęte

| Id | Wymaganie |
|---|---|
| API-001 | Każde przyjęte wymaganie z `requirements/` ma test, który się na nie powołuje (`REQ:`), a każde odwołanie wskazuje istniejące wymaganie; sprawdza to `TestRequirementsCovered`. |
| API-002 | Moduł bez sekcji `require`, buduje się z `CGO_ENABLED=0`; kod biblioteki importuje tylko bibliotekę standardową i własne pakiety; żaden pakiet nie importuje `unsafe`; pakiet rodziny (każdy poza `fonts`, `fonts/…` i `internal/…`) importuje tylko `embed` i `github.com/polestorm/gofontsgo/fonts`, więc import jednej rodziny nie wciąga danych innej (K5); pakiet `fonts` nie importuje `os` ani `net/…` (dane dostaje od pakietów rodzin, serwer HTTP jest w `fonts/fontserver`, ADR 0003). Sprawdza `TestImports` i CI. |

| API-004 | Błędy mają typ `*fonts.Error` ze stałym kodem (`errors.Is` porównuje kody); zbiór kodów w kodzie i w `docs/errors.md` jest ten sam (`TestErrorCatalog`). |
| API-003 | Publiczne API każdego pakietu biblioteki zapisane we wzorcu `api/<pakiet>.txt` (deklaracje eksportowane, bez komentarzy); `TestAPISnapshot` porównuje wzorzec z kodem, zmiana wymaga `-update-api`. |
