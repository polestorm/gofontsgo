# gofontsgo — instrukcje dla Claude Code

Projekt: czcionki na wolnej licencji (SIL OFL 1.1) wbudowane w program Go — z licencją, sprawdzonym pokryciem
znaków (polskie litery!) i gotowym użyciem w trzech miejscach: strona HTML serwowana przez Go (`@font-face`),
PDF z `gopdfgo/htmlpdf` (`[]htmlpdf.Font`) i dowolny kod, który chce bajtów fontu. Czyste Go, zero cgo, zero
zależności. Skrót roboczy: *fonts.

Katalog przygotowany 2026-12-06 w sesji ksefbridge (decyzja Michała z 2026-12-06: „gofontsgo — zgoda”). Etapy 0
(szkielet, test pokrycia wymagań, reguły importów, CI), 1 (15 krojów z manifestami, parser `cmap`,
`TestCoverage`, `tools/fetchfonts`) i 2 (CSS, `fonts/fontserver`, `PDFFonts`, `tools/pdfcheck`, `tools/size`;
ADR 0003) wykonane 2026-12-06; **etap 3 w toku**: porównanie z `gofont`, CMAP-006, API-003 zrobione;
kampania `FuzzCmap` (commit `3957190`, M6, 6 × 4 h = 24 h rdzenia) przeszła bez błędów 2026-12-07 (wpis w
`docs/test-log.md`; bez nowych ziaren do `testdata/fuzz`); zostaje v0.1.0 z podpisanym tagiem **po zgodzie właściciela**. Repozytorium
`polestorm/gofontsgo` jest **prywatne** (ADR 0004, zastępuje ADR 0002 pkt 4): bez tematu `gogo` i wpisu
w `polestorm/README.md`, dopóki właściciel nie zdecyduje inaczej. Pytania otwarte 1–5 rozstrzygnięte 2026-12-06 (ADR 0002: źródła krojów, Encode Sans
z `thundernixon`, nazwa zostaje, publiczne od v0.1.0, adapter `gopdfgo` u wywołującego). Zacznij od `README.md`, `docs/roadmap.md`, `docs/adr/0001-scope-and-acceptance.md`,
`docs/adr/open-questions.md`, `requirements/README.md` (wymagania `FILE`, `CMAP`, `USE` są szkicami do przeglądu
na początku swojego etapu).

## Po co

- **Dwóch konsumentów od pierwszego dnia**, obaj trzymają dziś kopie tych samych plików:
  - xml.pro, sklep #328: `xml.pro/internal/shop/fonts/NotoSans-{Regular,Bold}.ttf` + `OFL.txt` — PDF faktury;
  - ksefbridge: `ksefbridge.pro/internal/invoicepdf/fonts/` (te same pliki, SHA-256 zgodne) — PDF faktury;
    a wkrótce GUI ksefbridge w zestawie z xml.pro: Encode Sans w trzech szerokościach i JetBrains Mono
    (`ksefbridge.pro/docs/architecture/settings-v1.md` §3);
  - xml.pro ma też Noto Sans (z Italic) i Noto Sans Mono w `internal/esfpdf/fonts` (PDF e-SF), a GUI pobiera
    Encode Sans z Google Fonts — moduł pozwoli to wbudować.
- Przy okazji wyszedł problem, który moduł ma łapać testem: **Orbitron (logo StormHorizon) nie ma polskich znaków**,
  dlatego odpadł. Moduł podaje pokrycie każdego kroju, a test pilnuje zadeklarowanego zestawu.

## Jak pracujemy

- najpierw test, potem kod; repozytorium `github.com/polestorm/gofontsgo` założone 2026-12-06, prywatne
  (ADR 0004); commit i push tylko na prośbę właściciela;
- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` i nie są tu powtarzane (układ katalogu,
  README z tabelą porównania, ROADIE, Go 1.26, podpisane tagi, czysty rodowód);
- pliki fontów są ładunkiem modułu i **leżą w repozytorium** (licencja OFL na to pozwala), każdy z pochodzeniem
  w manifeście: adres źródła, przypięty commit lub wydanie, SHA-256; `tools/fetchfonts` pobiera je ponownie
  i sprawdza sumy. Pliki niezmienione — bez podzbiorów, bez przekształceń (inaczej wchodzi klauzula
  Reserved Font Name);
- xml.pro i ksefbridge przechodzą na moduł osobnymi zadaniami w ich repozytoriach; tu ich nie edytujemy.
