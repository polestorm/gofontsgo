# Wymagania: pliki fontów

Status: przyjęte

| Id | Wymaganie |
|---|---|
| FILE-001 | Każdy plik katalogu rodziny (poza `*.go` i `manifest.json`) ma wpis w jej `manifest.json`: nazwa, adres `raw.githubusercontent.com` przypięty do pełnego commitu, SHA-256; test liczy SHA-256 pliku na dysku i bajtów osadzonych w programie i porównuje z manifestem; plik bez wpisu albo wpis bez pliku jest błędem; `Family.Source` wskazuje repozytorium i commit plików krojów (K1, `TestManifest`). |
| FILE-002 | `tools/fetchfonts` pobiera każdy plik z adresu z manifestu i sprawdza SHA-256; różnica kończy narzędzie błędem (K1). |
| FILE-003 | Pliki są niezmienione: bez podzbiorów, konwersji i zmiany nazw kroju (klauzula Reserved Font Name OFL nie wchodzi w grę); wynika z FILE-001 i FILE-002. |
| FILE-004 | Każda rodzina ma obok plików `OFL.txt` z kopią licencji i notą praw autorskich ze źródła; `Family.License` zwraca ten tekst; `NOTICE` wymienia każdą rodzinę z autorami i licencją (K6, test). |
| FILE-005 | Tylko statyczne TTF/OTF: plik z tablicą `fvar` nie przechodzi testu, a WOFF, WOFF2 i kolekcje TTC kończą odczyt błędem `SFNT_HEADER` (ADR 0001 pkt 4); waga i kursywa opisane w pakiecie rodziny zgadzają się z tablicą `OS/2` pliku (`TestStaticFaces`). |
