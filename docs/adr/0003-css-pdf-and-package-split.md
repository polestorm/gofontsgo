# 0003 CSS i PDF, szerokości Encode Sans w PDF, podział pakietów

Status: przyjęta · 2026-12-06 (decyzja techniczna w etapie 2, w ramach ADR 0001 i 0002; rozstrzyga pytanie 6)

## Kontekst

1. **Pytanie 6.** `htmlpdf.Font` ma tylko `Name` (do komunikatów) i `Data`, a pliki Encode Sans we wszystkich
   szerokościach mówią „Encode Sans”. Pomiar 2026-12-06 (`tools/pdfcheck`, gopdfgo v0.1.1, szerokość słowa
   z `pdftotext -bbox` porównana z PDF zrobionym z jednym właściwym plikiem; surowy wynik
   `docs/results/pdfcheck.txt`):
   - `Options.Fonts` + `font-family: "Encode Sans Semi Condensed"` — silnik nie zna tej nazwy i bierze krój
     zwykłej szerokości (245 pt zamiast 227 pt na próbnym słowie);
   - `Options.Fonts` + `font-family: "Encode Sans"` + `font-stretch: semi-condensed | condensed` — właściwy plik
     dla każdej szerokości i wagi (9 z 9);
   - reguły `@font-face` z `CSSDataURL` w `<style>` strony + nazwy modułu — właściwy plik (9 z 9).
2. **Rozmiar (K5).** Pomiar `tools/size` 2026-12-06 (`docs/results/size.md`): pakiet `fonts` z `Handler`
   importował `net/http`, więc każdy program z modułem rósł o 1,74 MB, także taki, który tylko robi PDF (więcej
   niż jeden krój). Pakiet `encodesans` z trzema szerokościami osadzał 1,46 MB, choćby program używał jednej.

## Decyzja

1. **Nazwy rodzin zostają jak w ADR 0002** („Encode Sans Semi Condensed” itd.) — działają w przeglądarce
   i w `htmlpdf` przez reguły CSS modułu. Kto podaje pliki przez `PDFFonts`/`Options.Fonts`, wybiera szerokość
   przez `font-family: "Encode Sans"` i `font-stretch`; mówią to dokumentacja pakietów i README. `tools/pdfcheck`
   pilnuje obu dróg przy każdej wersji `gopdfgo`. Pliki bez zmian, `gopdfgo` bez zmian.
2. **Serwer fontów w osobnym pakiecie `fonts/fontserver`** (`Handler`, `CSS(prefix, …)`, `Name`). Pakiet `fonts`
   nie importuje `os` ani `net/…` (`TestImports`); program płaci za `net/http` tylko wtedy, gdy serwuje fonty.
   To zmienia miejsce funkcji z ADR 0001 pkt 3 (`Handler`, `CSSURL` → `fontserver.Handler`, `fontserver.CSS`),
   nie ich działanie.
3. **`fonts.CSS(url, families...)`** — reguły `@font-face` z adresem z funkcji wywołującego (np. CDN, inny
   serwer); `CSSDataURL` i `fontserver.CSS` są jej przypadkami.
4. **Pakiet na szerokość Encode Sans**: `encodesans`, `encodesanssemicondensed`, `encodesanscondensed` (jak
   katalogi `google/fonts`), każdy z `Family`, własnym manifestem i kopią `OFL.txt`.
5. **Próg K5**: program z jedną rodziną rośnie o jej pliki i najwyżej 64 KiB (`TestOverhead` w `tools/size`);
   zmierzono 16,5–26,6 KB.
