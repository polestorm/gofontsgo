# 0001 Zakres i kryteria gotowości

Status: przyjęta · 2026-12-06 (przygotowana w sesji ksefbridge; decyzja Michała z 2026-12-06, że moduł powstaje;
przyjęta bez zmian decyzją właściciela z 2026-12-06 na końcu etapu 0). Pytania otwarte z
`open-questions.md` rozstrzygamy w etapie 1.

## Kontekst

Programy rodziny drukują PDF w czystym Go (`gopdfgo/htmlpdf`, bez czcionek systemu) i serwują strony HTML
z lokalnego serwera, często bez dostępu do internetu (VM klienta) i z CSP `default-src 'self'`. Oba potrzebują
fontu wbudowanego w program. Dziś xml.pro i ksefbridge trzymają po kopii Noto Sans z ręcznie pisanym
`@font-face` w base64 i listą `htmlpdf.Font`. Kolejne kroje (Encode Sans, szerokości Encode Sans dla GUI ksefbridge) mnożyłyby
kopie. Wybór kroju wymaga też wiedzy, czy ma polskie znaki — Orbitron (logo StormHorizon) ich nie ma.

## Decyzja

1. **Moduł `github.com/polestorm/gofontsgo`**, bez zależności, bez cgo, przeznaczony do publikacji.
2. **Pakiet na rodzinę krojów** (`notosans`, `notosansmono`, `encodesans`, `jetbrainsmono`, …), każdy z własnym `//go:embed`. Program
   dostaje w `.exe` tylko kroje z pakietów, które importuje (Noto Sans Regular + Bold ≈ 0,86 MB).
3. **Wspólny pakiet `fonts`** z typami i operacjami, bez osadzonych danych:
   - `Family{Name, Faces []Face, License, Source}`, `Face{Weight, Style, FileName, Data}`;
   - `CSSDataURL(families...)` — `@font-face` z `data:` (strona samowystarczalna, np. wejście `ksefview`
     do PDF);
   - `Handler(families...)` + `CSSURL(prefix, families...)` — font jako zasób HTTP z długim cache
     (GUI: przeglądarka pobiera raz, strona lżejsza niż z base64; zgodne z CSP `'self'`);
   - `PDFFonts(families...) []NamedFont{Name, Data}` — kształt zgodny z `htmlpdf.Font` bez zależności od
     `gopdfgo` (konwersja w jednej linii u wywołującego; ewentualny adapter w `gopdfgo`, nie tutaj);
   - `Covers(face, runes)` / zestawy znaków (`Polish`, `Latin1`, `Currency` …) — odczyt tablicy `cmap` TTF/OTF
     własnym małym parserem (formaty 4 i 12).
4. **Tylko statyczne TTF/OTF** (bez fontów zmiennych i WOFF2): `gopdfgo` ma fonty zmienne i WOFF2 w „powinien”
   (`gopdfgo/docs/scope.md`), a przeglądarki czytają TTF.
5. **Pliki niezmienione**, z licencją OFL i manifestem pochodzenia (adres, commit / wydanie, SHA-256);
   `tools/fetchfonts` odtwarza i sprawdza.
6. Pierwsze kroje — zestaw sprawdzony w xml.pro: **Noto Sans** (Regular, Bold, Italic, BoldItalic) i **Noto Sans
   Mono** (dokumenty, faktury, PDF e-SF; dziś kopie w `xml.pro/internal/esfpdf/fonts` i `internal/shop/fonts`),
   **Encode Sans** (300–600; GUI), **Encode Sans Semi Condensed** (400–600; gęste tabele), **Encode Sans
   Condensed** (400, 600; liczby i daty), **JetBrains Mono** (400; stała szerokość). Orbitron odpada (brak polskich
   znaków, decyzja Michała 2026-12-06).

## Kryteria gotowości v0.1.0

| # | Kryterium | Gdzie mierzone | ROADIE |
|---|---|---|---|
| K1 | każdy plik zgodny z manifestem (SHA-256), `tools/fetchfonts` odtwarza go ze źródła | test, narzędzie | R |
| K2 | każdy krój pokrywa zadeklarowany zestaw znaków (Noto Sans, Encode Sans: polskie litery, „”, –, …, €); każdy krój deklaruje zestaw, a test sprawdza go na pliku | `TestCoverage` | D |
| K3 | `cmap` z wrogiego pliku: błąd ze stałym kodem, bez paniki; fuzzing parsera ≥ 24 h rdzenia | testy, kolejka M5 Pro / M6 | I |
| K4 | PDF z `gopdfgo/htmlpdf` z fontem z modułu zawiera polskie znaki (test w `tools/`, osobny moduł, żeby nie dokładać zależności) | `tools/pdfcheck` | R |
| K5 | zero zależności, `CGO_ENABLED=0`, import jednej rodziny nie wciąga danych innych (pomiar rozmiaru binarki) | CI, `TestImports`, `tools/size` | E |
| K6 | każdy plik licencji (OFL.txt) przy swojej rodzinie, NOTICE z listą krojów i ich autorów | przegląd, test | O |
| K7 | README i dokumentacja według reguł rodziny; porównanie z `golang.org/x/image/font/gofont` (Go fonts, BSD), `go-opentype/fonts`, ręczną kopią + base64 | przegląd | O |

## Poza zakresem v0.1.0

Podzbiory fontów (robi je silnik PDF), kształtowanie tekstu, rysowanie, szukanie fontów systemu, ikony.
