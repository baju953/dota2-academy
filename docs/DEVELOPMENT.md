# Rozwój, integracja i dystrybucja — v1.1

Status: uzgodniona koncepcja, dokument do końcowej recenzji; nie jest wdrożonym CI/CD. Security Gate pozostaje CLOSED.

## Mapa techniczna
- index.html: główny interfejs, CSS, draft, timery, meta i część wspólnych funkcji; bardzo wysokie ryzyko konfliktów.
- knowledge.js: poradniki, dane edukacyjne i widoki; wysokie ryzyko.
- main.go: osadzanie zasobów i trasy lokalnego serwera; wysokie ryzyko ze względu na zależności.
- stratz.go: GraphQL STRATZ; knowledge.go, valve_bundle.go: dane Valve; portraits.go: portrety.
- updater.go, update_wait_* i .github/workflows/: krytyczne dla dystrybucji.
- scripts/knowledge_test.cjs, *_test.go: testy. Oceny ryzyka są jakościowe, nie pomiarami.
- Modularizacja dużych plików to przyszła osobno zatwierdzana zmiana. Przeprowadzamy ją sekwencyjnie w przebudowywanych plikach, nie razem z innymi funkcjami.

## Dotychczasowy proces (wydanie v0.5.6)
Workflow release.yml uruchamia się ręcznie lub po push na main obejmującym updater.go lub release.yml. Zawiera testy Windows/Go/JS, pobranie danych Valve, build i publikację. Nie jest obowiązkową bramką PR. Zwykłe PR funkcjonalne nie mogą zmieniać updatera ani workflow bez uzgodnienia. Nie uruchamiaj workflow publikacji ręcznie bez zgody. Repo publiczne; updater pobiera anonimowo releases/latest i EXE z tego samego repo. Zmiana widoczności na prywatną wymaga wcześniejszej migracji dystrybucji, osobnego testu aktualizacji i akceptacji; nie osadzaj tokenu GitHub w EXE. Nie wykonujemy tej migracji teraz.

## Etap zabezpieczeń: CI i RC bez publikacji

Po scaleniu konfiguracji CI: ci.yml uruchamia testy Go na Linux/Windows, JS i próbę kompilacji Windows przy PR do main i push na main. Jedna kontrola Safety Gate kończy się błędem, jeśli dowolny wymagany job nie przeszedł. Wymaga późniejszego ustawienia required status checks przez właściciela i potwierdzenia testami pozytywnymi/negatywnymi. release.yml zastępuje dotychczasową publikację ręcznym buildem RC tylko z main, contents: read, artefakt z manifestem SHA-256, bez publikacji w Releases. Stabilna publikacja celowo nie jest jeszcze skonfigurowana; istniejące wydania i updater pozostają dostępne. Nie uruchamiać starych workflow ani nie publikować ręcznie. Bez zmian numeru wersji lub logiki aplikacji. Kandydat nie jest jeszcze izolowany i nie może być uruchamiany w stabilnym profilu. Dowody w #3.

## Docelowy proces (wymaga dalszego wdrożenia)

1. DEVELOPMENT — zatwierdzone Issue, rezerwacja, własna gałąź od zweryfikowanego SHA. Development build tylko jako oddzielny artefakt testowy, bez publikacji w Releases i bez wpływu na stabilny profil.
2. PULL REQUEST — przegląd zakresu, diff, testy Go i JS, Windows, kontrole bezpieczeństwa i regresji, bez dostępu do sekretów/publikacji. CI na PR ma minimalne uprawnienia (preferowane contents: read). Nie wykonuj niezaufanego kodu w kontekście uprzywilejowanym, np. pull_request_target z checkoutem obcej gałęzi i sekretami. Przed włączeniem required checks potwierdź dokładne nazwy, działanie na sukcesie i celowej kontrolowanej porażce oraz brak publikacji.
3. INTEGRATION — uzgodniona kolejność scalania, świeży main/merge result, testy połączonego kodu i wszystkich dotkniętych kontraktów. Jeśli baza/HEAD zmieni się po testach, powtórz testy na nowym SHA. Nie scalaj przy błędzie, niejasnym konflikcie, braku wymaganych dowodów lub blokadzie. Przy wspólnym wydaniu testuj wynik integracji, nie tylko osobne gałęzie.
4. RELEASE CANDIDATE — koordynator ustala docelowy wyższy numer wersji oraz konkretny SHA. Buduj jeden kandydat EXE z przypiętego commita, osadź migawkę Valve i zachowaj manifest: commit, wersja, run/artifact ID, rozmiar, SHA-256, wyniki testów i źródła danych. Artefakt w CI oraz niezależnej kopii; zweryfikuj dostępność przed akceptacją. Wszelkie zmiany kodu lub ponowna kompilacja tworzą nowego RC wymagającego nowych testów/zgody.
5. USER ACCEPTANCE — właściciel testuje dokładny artefakt RC na Windows, w odizolowanym środowisku testowym, i potwierdza jego SHA-256 oraz zakres testów i ograniczenia. Sprawdź smoke test (start, lokalny UI, język, moduły, zamykanie), regresje, dane API przy odpowiednim uprawnieniu oraz zachowanie aktualizatora w bezpiecznym teście. Przed publikacją potwierdź backup i brak RELEASE BLOCKED.
6. STABLE RELEASE — osobny kontrolowany proces z minimalnymi niezbędnymi uprawnieniami zapisu, jawna zgoda właściciela dotycząca wersji, SHA commita i SHA-256 EXE. Pobierz zaakceptowany artefakt, zweryfikuj manifest i hash; opublikuj dokładnie te bajty jako Dota2_Academy.exe. Nie kompiluj ani nie pobieraj ponownie zmiennych danych Valve na etapie publikacji. Nie nadpisuj istniejących wydań. Sprawdź opublikowaną sumę, tag, pobieranie i działanie aktualizatora; po wydaniu backup i raport. Jeśli artefakt wygasł lub hash jest inny — STOP, nowy RC i akceptacja.

Każdy etap zatrzymuje proces przy błędzie; testy live i manualne nie są zastępowane deklaracją CI. Wdrożenie ma rozdzielić automatyczne testy, budowanie i publikację (w tym usunąć dotychczasowe niekontrolowane wyzwalanie stabilnej publikacji). Zabezpieczenie publikacji i ograniczenie dostępu do workflow/sekretów sprawdzamy w praktyce; same wpisy w dokumentacji nie są techniczną blokadą. Jeśli wymagane mechanizmy GitHub nie są dostępne w danym planie lub przy integracji, przed startem ustal z właścicielem bezpieczny alternatywny mechanizm i dowód jego skuteczności; nie obchodź Gate.

## Testy i kryteria

Podstawowe testy w odpowiednim środowisku:
```sh
go test ./...
node --check knowledge.js
node scripts/knowledge_test.cjs
```
Uruchom również testy Windows, kontrolę składni osadzonego JS i adekwatne regresje UI/kontraktów. Build wydania osadza migawkę Valve generowaną przez scripts/build_valve_bundle.py; nie pobieraj danych ani nie publikuj bez potrzeby przy każdym PR. Aktualizator sprawdza SHA-256; to nie podpis cyfrowy. Testy syntetyczne, live API i użytkownika raportuj osobno. Nie wypisuj kluczy ani prywatnych konfiguracji w logach. Testy live tylko z zatwierdzonym, ograniczonym dostępem; lokalny token użytkownika nie trafia do publicznego CI.

### Izolacja wersji testowych
Przed uruchomieniem RC na komputerze użytkownika musimy mieć zweryfikowany mechanizm:
- osobny katalog EXE i osobny profil konfiguracji, cache, ustawień, ulubionych, logów i tokenów; samo skopiowanie EXE do innego folderu nie wystarcza;
- lokalny serwer HTTP wyłącznie loopback, oddzielny port/instancja i jednoznaczne oznaczenie trybu testowego; kontrola żądań i brak ingerencji w stabilną instancję;
- updater w trybie testowym nie pobiera ani nie instaluje stabilnych wydań i nie modyfikuje stabilnego EXE; test aktualizacji na sztucznym/lokalnym celu lub oddzielnym profilu, bez naruszania działającej aplikacji;
- porównanie przed/po plików stabilnego EXE i konfiguracji (hash, ścieżki, brak zmian), test równoległych instancji/portów i zamknięcia. Brak automatycznej migracji danych bez osobnego testu.
Wykorzystaj odizolowane środowisko Windows, jeżeli aplikacja nie zapewnia jeszcze takich mechanizmów. Docelowy tryb testowy wymaga odrębnie zatwierdzonej implementacji. Nie twierdzimy, że v0.5.6 jest już odizolowana.

## RELEASE BLOCKED
Każdy agent zgłasza blokadę zgodnie z AGENTS.md. Zapis w Issue wydania zawiera identyfikator, SHA/wersję, dowód, zakres, oczekiwaną naprawę i stan. Integracja zależna i publikacja zatrzymane. Weryfikuj brak aktywnej blokady bezpośrednio przed publikacją. Usunięcie tylko po udokumentowanym rozwiązaniu, ponownych testach i akceptacji właściciela. W docelowym procesie preferuj techniczne wymuszenie (kontrola stanu wydania, chronione uprawnienia/środowisko, weryfikacja artefaktu), ale do czasu udowodnienia nie przypisuj mu statusu PASS. Symuluj blokadę i próbę publikacji bez wypuszczenia rzeczywistego wydania.

## Próbna współpraca (etap 3)
Wyłącznie dokumentacja na osobno zatwierdzonych gałęziach i zadaniach, bez uruchamiania publikacji. Przećwicz: dwa niezależne zadania, dwie jednoczesne prośby o ten sam plik (tylko jedna potwierdzona), techniczny konflikt w kontrolowanym pliku dokumentacji, logiczny konflikt wymagań, architektoniczny konflikt jako scenariusz, utratę sesji i przekazanie z zachowaniem SHA, BLOCKED i RELEASE BLOCKED z odmową integracji. Każdy scenariusz ma oczekiwany wynik, dowód i ocenę obu agentów; właściciel akceptuje wynik. Nie wykonuj destrukcyjnych prób na main/backup. Następnie osobno zatwierdzone zadania niskiego ryzyka, bez równoległego programowania przy CLOSED Gate.

## Przekazanie i dokumentacja
Issue/PR: identyfikator agenta, SHA bazowy i bieżący, zakres, pliki, rezerwacja, kryteria akceptacji, testy (polecenia + wyniki), ograniczenia, zależności, następny krok. Aktualizuj PROJECT_STATUS.md przy zmianie dowodów, stanu modułów i wydania; docs/RECOVERY.md przy zmianie odzyskiwania; ten plik przy zmianie procesu; AGENTS.md wyłącznie za wspólną akceptacją regulaminu. Wszelkie zmiany dokumentacji przez PR, nie bezpośrednio main. Nie dołączaj tokenów ani prywatnych ścieżek/logów.

## Wdrożenie zabezpieczeń — PR #5 i przygotowanie dalszych kontroli

Kandydat ma nazwę Dota2_Academy_TEST.exe. Ta nazwa lub flaga --test-profile aktywuje świeży katalog tymczasowy (config, cache, browser), własny port loopback i banner; nie odczytuje STRATZ_TOKEN z otoczenia, aktualizator jest zablokowany, Edge dostaje osobny profil. Nie zmieniaj nazwy kandydata podczas testów; nie kopiuj do folderu stabilnej aplikacji. Jeśli Edge nie otworzy się, adres zapisano w url.txt w katalogu testowym; testuj w osobnym profilu przeglądarki. Po zamknięciu można usunąć własny folder testowy. Tryb nie jest izolacją systemową od złośliwego kodu; do niezaufanych buildów używaj VM/sandboxa. Rzeczywisty test dwóch procesów na Windows/Linux w PR #5 (run 50167495233). Ręczny smoke test nadal konieczny.

Workflow publish.yml: ręczna promocja bez rebuilda, osobne read-only verify i job publish w środowisku stable-release. Przed włączeniem właściciel musi skonfigurować wymaganych reviewerów, ograniczenie do main i sekret środowiskowy STABLE_RELEASE_ENABLED o wartości enabled (nie jest to token; nie dodawać na poziomie repozytorium). Brak tej konfiguracji/sekretu ma zatrzymać publikację. Workflow wymaga OPEN i 18 PASS w PROJECT_STATUS.md, zamkniętego #3, dokładnego SHA main, nowej wersji, poprawnej historii i metadanych artefaktu, jawnego Issue zgody oraz braku aktywnych blokad. Właściciel w treści osobnego otwartego Issue zapisuje dokładnie: STATE: RELEASE_APPROVED, VERSION: vX.Y.Z, COMMIT: pełny SHA, RUN_ID: liczba, ARTIFACT_ID: liczba, SHA256: hash, każde pole w osobnym wierszu. Blokada w komentarzu: RELEASE BLOCKED: identyfikator; zdjęcie blokady po dowodach i zgodzie właściciela: RELEASE UNBLOCKED: ten-sam-identyfikator. Zmiana main po budowie unieważnia RC. Przy tym samym koncie GitHub komentarz nie dowodzi niezależności osoby — konieczna kontrola uprawnień i akceptacja w środowisku. Nie uruchamiać stabilnej publikacji podczas CLOSED Gate. Żaden test nie może tworzyć rzeczywistego wydania. Testy reguł w scripts/test_release_guard.py; nie jest to dowód wdrożenia ustawień administratora.

Recovery rehearsal: workflow recovery-check.yml odtwarza świeżą publiczną kopię Git w runnerze, sprawdza refs i kompiluje odzyskany tag v0.5.6. Nie zastępuje testu niezależnej kopii użytkownika.
