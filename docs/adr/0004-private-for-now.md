# 0004 Repozytorium na razie prywatne

Status: przyjęta · 2026-12-06 (decyzja właściciela z 2026-12-06: „na razie może być prywatny, bo inne publiczne
chyba z niego nie korzystają”). Zastępuje ADR 0002 pkt 4 („publiczne od v0.1.0”).

## Kontekst

Sprawdzone 2026-12-06: żaden moduł w `~/Documents/Projects` poza samym `gofontsgo` (i jego narzędziami
w `tools/`) nie wymaga `github.com/polestorm/gofontsgo`. Pierwsi konsumenci (xml.pro, ksefbridge) są prywatni
i mogą pobierać prywatny moduł (`GOPRIVATE`, jak przy innych prywatnych modułach rodziny).

## Decyzja

1. `github.com/polestorm/gofontsgo` zostaje prywatne, także po v0.1.0. Bez tematu `gogo` i bez wpisu
   w `polestorm/README.md` do decyzji o upublicznieniu.
2. Repozytorium dalej spełnia reguły rodziny dla repozytoriów publicznych (README z porównaniem, metodologia,
   surowe wyniki, podpisane tagi), więc upublicznienie nie wymaga przeróbek: wystarczy zmiana widoczności,
   temat i wpis w `polestorm/README.md`.
3. Powód do powrotu: gdy publiczny moduł (np. `gopdfgo`, jego przykłady albo narzędzie) zechce importować
   `gofontsgo`, ten musi stać się publiczny wcześniej.
