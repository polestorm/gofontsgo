# 0002 Źródła krojów, nazwa, publikacja, połączenie z gopdfgo

Status: przyjęta · 2026-12-06 (decyzja właściciela z 2026-12-06: „wybierz prostszą wersję” — przyjęte
rekomendacje do pytań 1–5 z `open-questions.md`; ustalenia, na których się opierają, są tam w sekcji
„Ustalenia do pytań 1 i 2”).

## Decyzja

1. **Źródłem każdej rodziny jest repozytorium jej autorów**, plik po pliku, adres przypięty do pełnego commitu;
   manifest ma jedną sumę SHA-256 na plik, `tools/fetchfonts` pobiera pliki pojedynczo (bez archiwów wydań):

   | Rodzina | Repozytorium | Commit | Katalog |
   |---|---|---|---|
   | Noto Sans, Noto Sans Mono | `notofonts/notofonts.github.io` | `bfc31afe577504bc57290a92d067747a4331e3a3` | `fonts/NotoSans/unhinted/ttf/`, `fonts/NotoSansMono/unhinted/ttf/` |
   | Encode Sans (trzy szerokości) | `thundernixon/Encode-Sans` | `6407de854a4dc3bfbe2160a11c5b57f5a1baf3bc` | `fonts/EncodeSans/static/` |
   | JetBrains Mono | `JetBrains/JetBrainsMono` | `cd5227bd1f61dff3bbd6c814ceaf7ffd95e947d9` (tag `v2.304`) | `fonts/ttf/` |

   Noto z tego źródła to te same bajty co w xml.pro i ksefbridge (sprawdzone 2026-12-06), więc przejście
   konsumentów nie zmienia ich PDF-ów. `google/fonts` odpada: ma te rodziny tylko jako fonty zmienne.
2. **Encode Sans z jednej wersji (`thundernixon`, 2020)** we wszystkich trzech szerokościach: spójne metryki
   i ten sam wygląd co font zmienny w Google Fonts, z którego GUI korzysta dziś. W plikach wszystkie szerokości
   należą do rodziny „Encode Sans”; moduł nadaje w `@font-face` i w `PDFFonts` nazwy „Encode Sans”, „Encode Sans
   Semi Condensed”, „Encode Sans Condensed” (nazwa w CSS jest nasza, plik zostaje bez zmian, więc Reserved Font
   Name nie wchodzi w grę). Wersja `impallari` (2017) odpada: starsza i inna niż font zmienny.
3. **Nazwa zostaje `gofontsgo`.** Zakres v0.1.0 to kroje OFL; krój na innej wolnej licencji wymagałby tylko
   zmiany opisu.
4. *(Zastąpione przez ADR 0004 z 2026-12-06: na razie prywatne.)* **Publiczne od v0.1.0**: wtedy pełne README z porównaniem z pomiarów etapu 3, repozytorium publiczne
   z tematem `gogo`, wpis w `polestorm/README.md` — nie wcześniej.
5. **Połączenie z `gopdfgo` po stronie wywołującego**: `PDFFonts` zwraca `[]fonts.NamedFont`, konsument
   przepisuje je na `[]htmlpdf.Font` pętlą; `gopdfgo` bez zmian. Adapter wraca pod rozwagę przy trzecim
   konsumencie.
