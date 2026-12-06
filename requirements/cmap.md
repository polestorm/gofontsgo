# Wymagania: tablica cmap i pokrycie znaków

Status: przyjęte

| Id | Wymaganie |
|---|---|
| CMAP-001 | Parser czyta katalog tablic sfnt (TrueType `0x00010000`, `true`, OpenType `OTTO`) i wybiera podtablicę Unicode: (3,10) albo (0,4) w formacie 12, w drugiej kolejności (3,1) albo (0,3) w formacie 4; inne wersje sfnt to `SFNT_HEADER`, brak tych par to `CMAP_MISSING`, same pary w innych formatach to `CMAP_FORMAT`. |
| CMAP-002 | Format 4: segmenty, `idDelta` (modulo 65536), `idRangeOffset` (z adresowaniem względem pola), ostatni segment kończy się na U+FFFF; format 12: grupy sekwencyjne. Znak jest pokryty, gdy prowadzi do glifu różnego od 0. Przy odczycie sprawdzany jest każdy numer glifu względem `maxp.numGlyphs`, więc wyszukiwanie nie wychodzi poza dane. Pliki z obiema podtablicami czytamy z formatu 12 (bez porównania z formatem 4). |
| CMAP-003 | Wrogi plik (obcięty, nachodzące albo powtórzone tablice, długości poza plikiem, segmenty i grupy nierosnące, numery glifów poza `maxp`) kończy się błędem ze stałym kodem z `docs/errors.md`, bez paniki; praca ograniczona rozmiarem pliku i liczbą znaków BMP (65 536). Testy: `TestHostileFiles`, `FuzzCmap`; kampania fuzzingu ≥ 24 h rdzenia przed v0.1.0 (K3, etap 3). |
| CMAP-004 | `Covers(face, runes)` zwraca znaki niepokryte, w kolejności podania, każdy raz; zestawy `Polish` (ĄĆĘŁŃÓŚŹŻ ąćęłńóśźż), `Latin1` (U+0020–U+007E, U+00A0–U+00FF), `Punctuation` („ ” “ ‚ ‘ ’ « » – — …), `Currency` ($ £ ¥ €) są eksportowane jako `CharSet` z niezmiennym tekstem (`Runes` daje kopię). |
| CMAP-005 | Każda rodzina deklaruje zestawy, które pokrywa (`Family.CharSets`), co najmniej `Polish`; Noto Sans i Encode Sans także `Punctuation` i `Currency`; `TestCoverage` sprawdza deklarację na każdym pliku rodziny (K2). |

Status: szkic

| Id | Wymaganie |
|---|---|
| CMAP-006 | Wynik parsera zgodny z czarną skrzynką (inny czytnik `cmap`, uruchomiony w narzędziu poza modułem) na każdym osadzonym pliku: ta sama mapa znak → glif. |
