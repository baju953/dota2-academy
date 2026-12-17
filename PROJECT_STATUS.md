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

## Zabezpieczenia
- main i backup/v0.5.6-2026-12-17 zgłoszone jako protected przez GitHub API. Szczegóły reguł wymagają wglądu administratora.
- Osiem wersji v0.4.0, v0.5.0–v0.5.6 zachowanych w Releases i tagach.
- Użytkownik potwierdził lokalny backup 8 EXE z SHA-256, 8 ZIP kodu, mirror Git i pełny zweryfikowany bundle, zero błędów. To nie jest backup ustawień repo, lokalnego profilu, Issues ani PR. Kopia na drugim nośniku pozostaje do potwierdzenia.
- v0.5.6 jest ostatnim wydaniem, nie certyfikowanym w pełni sprawnym buildem. Wyboru ostatniej sprawnej wersji dokonuje właściciel po testach.

## Priorytety do uzgodnienia
1. Weryfikacja rzeczywistych matchupów STRATZ v0.5.6.
2. Bezpieczna organizacja współpracy dwóch agentów i testy przed scaleniem.
3. Dalsze funkcje według decyzji właściciela. Żaden podział kompetencji nie został zatwierdzony.
