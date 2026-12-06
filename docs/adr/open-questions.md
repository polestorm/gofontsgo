# Pytania otwarte

Pytania 1–5 rozstrzygnięte 2026-12-06: ADR 0002; pytanie 6 rozstrzygnięte tego samego dnia: ADR 0003. Zostają w
pliku dla historii. Otwartych pytań nie ma.

1. **Źródła krojów** — z wydań upstream (Noto: `notofonts/latin-greek-cyrillic`, wydanie z TTF statycznymi;
   Encode Sans i JetBrains Mono: `google/fonts` albo wydania autorów, katalog `ofl/…`) czy z jednego `google/fonts` dla wszystkich? Ten sam
   Noto Sans co w xml.pro (SHA-256 w `xml.pro/internal/shop/fonts`) — ustalić, z którego wydania pochodzi.
2. **Encode Sans** — w `google/fonts` bywa tylko jako font zmienny; czy są statyczne instancje 300/400/600/700
   u autora (Impallari Type), czy generujemy je sami (to już zmiana pliku → klauzula Reserved Font Name, sprawdzić
   OFL.txt rodziny)?
3. **Nazwa** — `gofontsgo` czy węższa (`gooflfontsgo`)? Zakres to tylko kroje OFL.
4. **Publikacja** — publiczne od v0.1.0? Redystrybucja OFL jest dozwolona; wpis w `polestorm/README.md` dopiero
   przy upublicznieniu.
5. **Adapter dla `gopdfgo`** — zostaje po stronie wywołującego (jedna pętla), czy `gopdfgo/htmlpdf` przyjmie
   interfejs `NamedFont`?
6. **Nazwa szerokości Encode Sans w PDF** (etap 2, wyszło 2026-12-06) — `htmlpdf.Font` ma tylko `Name` (do
   komunikatów) i `Data`, więc silnik bierze nazwę rodziny z pliku, a pliki Encode Sans we wszystkich
   szerokościach mówią „Encode Sans” (nameID 16; nameID 1: „Encode Sans SmCnd”, „Encode Sans Cnd”). Sprawdzić
   w `tools/pdfcheck`, którą nazwą HTML wybiera szerokość w `htmlpdf`; jeśli nie „Encode Sans Semi Condensed”,
   `PDFFonts` dokumentuje nazwę z pliku albo `gopdfgo` dostaje pole nazwy rodziny (decyzja w `gopdfgo`). Pliku
   nie zmieniamy (Reserved Font Name).

## Ustalenia do pytań 1 i 2 (2026-12-06, przed decyzją z ADR 0002)

- `google/fonts` ma **tylko fonty zmienne** dla Noto Sans, Noto Sans Mono, JetBrains Mono i zwykłego Encode Sans
  (`NotoSans[wdth,wght].ttf`, `JetBrainsMono[wght].ttf`, `EncodeSans[wdth,wght].ttf`); statyczne pliki ma tylko
  dla Encode Sans Condensed i Semi Condensed (z `impallari/Encode-Sans`, commit `370cdcc`, wersja sprzed 2020).
  Jedno źródło `google/fonts` dla wszystkich odpada przy regule „tylko statyczne” (ADR 0001 pkt 4).
- **Noto w xml.pro pochodzi z `notofonts/notofonts.github.io`, wariant `unhinted/ttf`**: SHA-256 NotoSans-Regular,
  NotoSans-Bold i NotoSansMono-Regular zgodne bajt w bajt z plikami z gałęzi `main` (commit `bfc31afe57`,
  2026-12-06); wersje w tablicy `name`: Noto Sans 2.015, Noto Sans Mono 2.014 (najnowsze wydania w
  `notofonts/latin-greek-cyrillic`). Ten sam katalog ma pliki pojedynczo, więc `tools/fetchfonts` nie musi
  pobierać archiwów wydań (117 MB i 32 MB).
- **JetBrains Mono**: statyczne TTF w repozytorium autora, `fonts/ttf/`, tag `v2.304` (`cd5227b`).
- **Encode Sans**: statyczne instancje są u autorów w dwóch wersjach: (a) `thundernixon/Encode-Sans`, commit
  `6407de8` (źródło fontu zmiennego w `google/fonts`, 2020), `fonts/EncodeSans/static/`, 45 plików: 5 szerokości ×
  9 grubości, wszystkie w rodzinie „Encode Sans” (np. `EncodeSans-SemiCondensedRegular.ttf`); (b)
  `impallari/Encode-Sans` (2017), 45 plików w osobnych rodzinach („Encode Sans Condensed” …), te same co w
  `google/fonts`. Licencja Encode Sans ma **Reserved Font Name „Encode Sans”**, więc własne instancje z fontu
  zmiennego wymagałyby zmiany nazwy kroju — odpadają.
