# Stan projektu — 2026-12-17

Punkt odniesienia: v0.5.6, commit 6c37b950f70a8d9acacd697a86f8aad0997fb6fe. GitHub Actions run 50143361899 zakończony sukcesem, wydanie opublikowane. Nie oznacza to potwierdzenia wszystkich funkcji na komputerze użytkownika.

## Produkt
Windows x64, Go + osadzony HTML/CSS/JS, lokalny serwer HTTP. PL/EN/RU; nazwy Dota po angielsku. Bez integracji z klientem gry.

| Moduł | Stan |
|---|---|
| Draft Assistant | POS tylko użytkownika; ranking par vs/with ze STRATZ, do dwóch ulubionych i dwóch pozostałych. v0.5.6 poprawia odczyt okresów i diagnostykę. Live matchupy wymagają potwierdzenia. |
| Item Advisor | Dane zakupów STRATZ; nie dowodzą skuteczności przyczynowej ani kontry składu. Dalsze testy. |
| Match Timers | Zaimplementowane ręczne/automatyczne timery; aktualność czasów w patchu wymaga kontroli. |
| Meta Tracker | Dane pozycji i WR STRATZ. |
| Hero Guide | Dane Valve; niski priorytet przeprojektowania. |
| Item Guide | Statystyki Valve, porady, formatowanie tooltipów. |
| Neutral Item Guide | 48 artefaktów puli 7.42a, migawka danych i ikon w wydaniu. |
| Counter Guide | 26 zagadnień sytuacyjnych; nie pełna baza statystyczna matchupów. |
| Interactive Map | Schemat/prototyp, nie rzeczywista mapa. |
| AI Coach | Placeholder. |

## Wydania
- Latest Release: v0.5.6, SHA jak wyżej, EXE SHA-256 53856c2f0c4fe8c1612c2b3b9e4619c21914bfe4efe2722bc87ff52e58db502a.
- Last Known Good: NIEUSTALONY. Właściciel wskaże wersję po testach, z opisem znanych ograniczeń. Nie utożsamiamy poprawnej kompilacji ze sprawnym buildem.
- Development Build / Release Candidate / Recovery Build: brak zatwierdzonego aktywnego wydania tego typu.
- Osiem wersji v0.4.0, v0.5.0–v0.5.6 zachowanych w Releases i tagach.
- RELEASE BLOCKED: publikacja nowych stabilnych wersji niedozwolona w fazie zabezpieczeń bez odrębnej zgody właściciela. Brak aktywnego Issue wydania; nie oznacza gotowości do publikacji.

## Security Gate — CLOSED

Statusy: PASS = dowód wykonania; PARTIAL = część dowodów lub dokumentacja; PENDING = brak realizacji/potwierdzenia. Wszystkie poniższe kryteria są obowiązkowe przed programowaniem równoległym. Nie istnieje automatyczny wynik procentowy ryzyka. Przy każdym przyszłym PASS zapisz odnośnik do dowodu, datę, SHA/wersję (jeśli dotyczy), zakres weryfikacji i osobę akceptującą. Rejestr nie może zawierać prywatnych danych. Zmiana kryteriów wymaga wspólnej recenzji i zgody właściciela.

| ID | Kryterium | Status | Dowód / warunek zaliczenia |
|---|---|---|---|
| SG-01 | Kompletny lokalny backup | PASS | Raport użytkownika 2026-12-17: 8/8 EXE zweryfikowane SHA-256, 8/8 ZIP, mirror Git, fsck i pełny bundle zweryfikowane, 0 błędów. Dotyczy kopii na ten dzień. |
| SG-02 | Ochrona main aktywna | PASS | GitHub API potwierdza protected=true; zmiany przez PR #1, #4, #5. Szczegóły osobno SG-04. |
| SG-03 | Ochrona backup/* aktywna | PASS | GitHub API potwierdza protected=true dla istniejącej gałęzi backup/v0.5.6-2026-12-17, SHA bez zmian. Szczegóły osobno SG-04. |
| SG-04 | Pełna weryfikacja reguł ochrony | PARTIAL | Szczegóły API zwracają 403; właściciel sprawdza reguły main i backup/* (PR, brak bypass/force push/usuwania, lock backup) i późniejsze obowiązkowe checks. |
| SG-05 | Zatwierdzony regulamin | PASS | PR #1 scalony 09b2d799e4e6f68e00dd558e7eb5d8103ee68963. Właściciel zatwierdził ustalenia i odwołał kolejną recenzję PR #1. |
| SG-06 | Procedura odzyskiwania | PASS | docs/RECOVERY.md zatwierdzony w ramach PR #1 przez właściciela; praktyczny test osobno SG-08. |
| SG-07 | Druga niezależna kopia i rozszerzony backup | PENDING | Potwierdzić drugi nośnik, manifesty, eksport Issues/PR/ustawień bez sekretów i politykę kopii przed/po wydaniu. |
| SG-08 | Test odzyskiwania, historii i kompilacji | PENDING | Odtworzenie w nowym folderze z niezależnej kopii, porównanie refs/SHA, fsck, testy, kompilacja; log i rezultat. |
| SG-09 | Rezerwacje zadań i plików | PARTIAL | Protokół w AGENTS.md; rejestr #2 utworzony, statusy i symulacja jeszcze do weryfikacji. |
| SG-10 | Obowiązkowe testy PR | PARTIAL | CI działa: PR #4 run 50165906947 i PR #5 run 50167495233 PASS. Negatywna próba i required checks nadal do wykonania. |
| SG-11 | Testy kodu zintegrowanego | PARTIAL | Main po PR #4: run 50166383023 PASS. Negatywna próba i weryfikacja ostatniego SHA po kolejnych merge do wykonania. |
| SG-12 | Rozdzielenie kompilacji i publikacji | PARTIAL | CI i RC bez publikacji wdrożone. Przygotowana odrębna ochrona promocji tego samego artefaktu; wymaga konfiguracji środowiska stable-release, testów i akceptacji. |
| SG-13 | Izolacja środowiska testowego | PARTIAL | PR #5 run 50167495233 PASS na Windows/Linux: dwa rzeczywiste procesy, profile, porty, token i updater odizolowane. Wymaga ręcznego testu RC na komputerze właściciela i potwierdzenia konfiguracji/cache. |
| SG-14 | Procedura RELEASE BLOCKED | PARTIAL | Protokół w AGENTS.md i docs/DEVELOPMENT.md; symulacja i techniczna kontrola publikacji do wykonania. |
| SG-15 | Last Known Good | PENDING | Właściciel akceptuje konkretną wersję/SHA/EXE po testach; opis ograniczeń i punkt odzyskania. |
| SG-16 | Minimalne uprawnienia | PENDING | Zweryfikować rzeczywiste możliwości obu integracji i ograniczenia publikacji/admin; udokumentować pozostałe ryzyko. |
| SG-17 | Próbna współpraca | PENDING | Dokumentacyjne zadania i symulacje kolizji rezerwacji, konfliktów, utraty sesji, przekazania, zatrzymania integracji i wydania. |
| SG-18 | Ostateczna zgoda właściciela | PENDING | Wszystkie SG-01–17 PASS, obaj agenci recenzują dowody, właściciel jawnie otwiera Gate. |

## Organizacja
- Etap 0: konsultacje zakończone. Etap 1: dokumentacja PR #1 scalona; właściciel zakończył dalsze konsultacje. Etap 2: rozpoczęcie przygotowań w #3. Etapy 3–5 nieuruchomione.
- Rejestr rezerwacji: Issue #2. Nie ma przydziału kompetencji ani aktywnych zatwierdzonych zadań programistycznych.
- Repo publiczne; bez zmian widoczności. Obecny updater wymaga dostępnych publicznie wydań.
- Weryfikacja szczegółów ochrony przez API niedostępna (403). Nie przypisujemy integracji praw administracyjnych na podstawie ogólnej informacji o repo.
- Dokumenty nie zmieniają kodu, ustawień ani workflow i nie oznaczają wdrożenia zabezpieczeń opisanych jako docelowe.

## Następne kroki
1. PR #1 scalony; rejestr rezerwacji #2 i rejestr bezpieczeństwa #3 utworzone.
2. Etap 2: sekwencyjne przygotowanie zabezpieczeń w #3, bez publikacji stabilnego wydania.
3. Po spełnieniu właściwych kryteriów — symulacje i dalsze etapy. Weryfikacja rzeczywistych matchupów STRATZ pozostaje zadaniem produktowym do późniejszego zatwierdzenia.
