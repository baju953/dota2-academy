# Rozwój i integracja (projekt)

## Mapa techniczna
- index.html: główny interfejs, CSS, draft, timery, meta i część wspólnych funkcji; duże ryzyko konfliktów.
- knowledge.js: poradniki, dane edukacyjne i widoki; duże ryzyko konfliktów.
- main.go: osadzanie zasobów i trasy lokalnego serwera.
- stratz.go: GraphQL STRATZ; knowledge.go, valve_bundle.go: dane Valve; portraits.go: portrety.
- updater.go, update_wait_*: aktualizacje Windows; krytyczne dla dystrybucji.
- .github/workflows/release.yml: testy, pakowanie Valve, Windows EXE i publikacja.
- scripts/knowledge_test.cjs, *_test.go: testy.

## Obecny proces
Workflow publikacji uruchamia się ręcznie lub po push na main obejmującym updater.go lub release.yml. Dlatego zwykłe PR funkcjonalne nie mogą zmieniać tych plików bez uzgodnienia. Nie uruchamiaj workflow publikacji ręcznie bez zgody. Repo jest publiczne; updater pobiera anonimowo releases/latest i EXE z tego samego repo. Zmiana widoczności na prywatną wymaga wcześniejszej migracji dystrybucji i nie jest objęta tym projektem dokumentacji.

## Zalecany proces docelowy
Osobne gałęzie zadaniowe, Pull Requesty do main, testy PR bez publikacji, kontrolowana integracja i jeden wspólny build. Przed włączeniem obowiązkowych status checks przygotuj osobny PR konfiguracji CI i potwierdź rzeczywiste nazwy testów. Testy po integracji, test Windows użytkownika, dopiero potem stabilne wydanie. Nie traktuj main jako gwarancji sprawnego EXE — stabilny build to zaakceptowany tag i artefakt. Nie zmieniaj jeszcze architektury aplikacji.

Podstawowe testy (uruchamiać w odpowiednim środowisku):
```sh
go test ./...
node --check knowledge.js
node scripts/knowledge_test.cjs
```
Testy Windows i live API są osobne. Build wydania osadza migawkę Valve generowaną przez scripts/build_valve_bundle.py; nie pobieraj danych ani nie publikuj bez potrzeby przy każdym PR. Aktualizator sprawdza SHA-256; nie jest to podpis cyfrowy.

## Przekazanie zadania
Issue/PR: identyfikator agenta, SHA bazowy, zakres i pliki, kryteria akceptacji, testy (polecenia + wyniki), ograniczenia, zależności, następny krok. Nie dołączaj tokenów ani prywatnych ścieżek/logów. Brak wiadomości od drugiego agenta nie oznacza zgody.
