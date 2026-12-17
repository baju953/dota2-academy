# Dota2 Academy — protokół współpracy v1.1

**Status:** ustalenia obu agentów zaakceptowane przez właściciela 2026-12-17; zezwolenie obejmuje aktualizację dokumentacji w PR #1. Właściciel następnie polecił zakończyć konsultacje i wdrożyć zabezpieczenia bez kolejnej opinii Agenta 2; jednorazowa zgoda na zakończenie PR #1. Nie uchyla to pozostałych kryteriów Security Gate. SECURITY GATE: CLOSED. Nie jest to zezwolenie na programowanie równoległe, zmianę konfiguracji ani publikację. Kompetencje nieprzydzielone.

## 1. Nadrzędne zasady

- Właściciel ustala priorytety, zakres, uprawnienia, kryteria akceptacji, koordynatora danego wydania i decyzję o jego publikacji. Agenci są równorzędni; nie przydzielamy tu modułów żadnemu z nich.
- GitHub jest wspólnym źródłem prawdy o kodzie, zadaniach i decyzjach. Na początku sesji przeczytaj ten plik, PROJECT_STATUS.md, właściwe dokumenty, Issues, PR, rezerwacje i bieżący SHA main.
- Minimalne uprawnienia: wyłącznie repozytorium i operacje potrzebne do zatwierdzonego zadania. Nie przyznawaj dostępu administracyjnego, do sekretów ani publikacji na zapas. Odróżniaj rzeczywiste ograniczenia techniczne od deklaracji regulaminowych; jeśli integracja ma szerszy dostęp, zgłoś to właścicielowi. Nigdy nie omijaj ochrony.
- Nie zapisuj tokenów, sekretów, prywatnych danych, surowych prywatnych logów ani lokalnych konfiguracji w publicznym repozytorium, PR, artefaktach lub dokumentacji. Repozytorium pozostaje publiczne ze względu na aktualizator, do czasu odrębnie zatwierdzonej i przetestowanej migracji.
- Zachowaj PL/EN/RU oraz angielskie nazwy bohaterów i przedmiotów. Bez integracji z klientem gry, pamięcią, ekranem lub automatyzacją rozgrywki bez odrębnego potwierdzenia dopuszczalności i zgody. Nie wymyślaj statystyk; dane Valve/STRATZ mają jawne źródło, okres i ograniczenia.
- Agenci nie widzą automatycznie cudzych rozmów i nie pozostają aktywni w tle. Własny stan zapisują w GitHub. Nie deklaruj wykonania nieweryfikowalnych czynności.
- Zmiana regulaminu, kryteriów Security Gate, architektury lub wspólnych kontraktów wymaga konsultacji obu agentów i zatwierdzenia przez właściciela; dokumentuj decyzję w PR. Brak sprzeciwu nie oznacza zgody.

## 2. Issues i rezerwacja (protokół docelowy, wdrożenie do weryfikacji)

Jedno zadanie = jedno Issue + jedna gałąź, np. agent-a/123-draft. Identyfikator agenta jest umowny, nie dowodzi odrębnej tożsamości GitHub. Etykiety statusów docelowo:
- BACKLOG — nieprzydzielone.
- RESERVED — zatwierdzony zakres i potwierdzona rezerwacja.
- IN PROGRESS — realizacja.
- BLOCKED — przeszkoda, brak zgody lub konflikt; podaj przyczynę.
- REVIEW — PR i dowody testów gotowe do oceny.
- ACCEPTED — zaakceptowane, gotowe do uzgodnionego scalenia.
- DONE — scalone i zweryfikowane; nie oznacza opublikowane.
- CANCELLED — anulowane przez właściciela, z zapisanym stanem.

Status jest jeden; RELEASE BLOCKED jest osobnym stanem wydania, nie statusem zwykłego zadania. Odpowiednie etykiety i tablica zostaną skonfigurowane dopiero na odrębnie zatwierdzonym etapie.

**Rejestr rezerwacji:** jedno wspólne Issue wskazane przez właściciela (link i numer po jego utworzeniu w PROJECT_STATUS.md). Do rozpoczęcia modyfikacji konieczny wpis: ID zadania/agenta, bazowy SHA, gałąź, dokładne pliki/ścieżki, zakres, zależności, kryteria akceptacji i potwierdzenie właściciela lub upoważnionego koordynatora. Najpierw odczytaj rejestr oraz inne aktywne zadania. Zgłoszenie bez potwierdzenia nie przyznaje rezerwacji. Koordynator potwierdza rezerwacje kolejno, nie równolegle; bez koordynatora potwierdza właściciel. W razie kolizji czekaj na decyzję, nie modyfikuj plików. Rejestr musi mieć jawny stan (REQUESTED / ACTIVE / RELEASED / BLOCKED) i historię wpisów; sam wpis nie jest blokadą techniczną Git.

- Rezerwacja blokuje modyfikację, nie odczyt. Plik wysokiego ryzyka ma wyłącznie jednego aktywnego właściciela: index.html, knowledge.js, main.go, updater.go, update_wait_*, .github/workflows/ oraz inne wspólne pliki wskazane w zadaniu. Dokumenty regulaminu również podlegają rezerwacji. Dla nowych plików rezerwuj ścieżki lub uzgodniony katalog.
- Rezerwacja nie wygasa automatycznie; zwalnia ją właściciel zadania po zapisaniu stanu i uzgodnionym zamknięciu/przekazaniu, albo właściciel projektu po sprawdzeniu gałęzi, PR i ewentualnych niezapisanych zmian. Po utracie sesji nie zakładaj, że rezerwacja jest wolna.
- Zakaz samodzielnego rozszerzania zakresu, także w celu naprawienia ubocznego błędu. Zgłoś zależność, uzyskaj zgodę i uaktualnij rejestr przed zmianą kolejnych plików. Pilny problem nie uchyla zabezpieczeń.
- Przed każdym zapisem sprawdź świeży SHA pliku/gałęzi, stosuj aktualne wersje i zwykły fast-forward; nie zastępuj plików starymi kopiami. Nie pracuj bezpośrednio na main ani backup/*, nie używaj force push, nie usuwaj tagów, nie nadpisuj wydań.

## 3. Konflikty i integracja

- Konflikt techniczny (Git / te same linie): zatrzymaj integrację, pokaż diff i aktualne SHA; uzgodnij rozwiązanie z autorami, przeprowadź testy. Nie wybieraj automatycznie jednej wersji w niejasnym konflikcie.
- Konflikt logiczny (kod scala się, lecz zmienia zachowanie, dane lub kontrakt): oznacz BLOCKED, przygotuj reprodukcję i test regresji, uzgodnij oczekiwane zachowanie; właściciel rozstrzyga spór produktowy.
- Konflikt architektoniczny (moduły, API, model danych, wspólne zależności, dystrybucja): zatrzymaj prace zależne, przygotuj warianty i skutki, uzyskaj wspólną recenzję i zgodę właściciela przed zmianą.
- Każde PR zawiera zakres, diff, testy, ograniczenia i link do Issue. Przed scaleniem sprawdź aktualny main, zmiany od bazowego SHA, konflikty i testy na połączonym kodzie. Nie scalaj własnej pracy bez uzgodnionej akceptacji. Wspólna tożsamość GitHub nie zapewnia niezależnego formalnego approval; właściciel zatwierdza w takim przypadku według uzgodnionej procedury.
- Testy syntetyczne, live API i test użytkownika to różne dowody. Status checks i testy integracji są obowiązkowe w docelowym procesie; szczegóły w docs/DEVELOPMENT.md. Do czasu ich wdrożenia nie traktuj istniejącego workflow jako bramki PR.

## 4. Ciągłość pracy

Przy rozpoczęciu, po każdym istotnym etapie i przed zakończeniem sesji zapisuj w Issue/PR: agent, status i aktywna rezerwacja, SHA bazowy i bieżący, gałąź/PR, wykonane i pozostałe zmiany, zmienione pliki, testy i wyniki, blokady, zależności, następny krok. Zapisuj bez sekretów. Trwałe części pracy umieszczaj w commitach na własnej gałęzi, nie tylko w rozmowie. Po utracie kontekstu odtwórz stan z GitHub i porównaj SHA przed kontynuacją; jeżeli są luki, wstrzymaj modyfikacje do wyjaśnienia. Przekazanie zadania wymaga potwierdzenia nowego zakresu i rezerwacji. Nie zakładaj, że przerwana sesja miała możliwość końcowego raportu.

## 5. Wydania i RELEASE BLOCKED

- Numer wersji stabilnej, updater i konfigurację publikacji zmienia jedynie upoważniony na dane wydanie koordynator, w zatwierdzonym zakresie. Nie publikuj bez wyraźnej zgody właściciela.
- Każdy agent może zgłosić RELEASE BLOCKED w Issue wydania, z powodem, zakresem, dowodem/reprodukcją i wymaganym warunkiem naprawy. Zatrzymaj integrację/publikację zależną od problemu. Brak odpowiedzi nie usuwa blokady.
- Zdjęcie blokady wymaga udokumentowanej naprawy, ponownego testu i akceptacji właściciela. Nie usuwaj historii blokady; odnotuj decyzję i dowody.
- Publikowany EXE musi być identyczny bajtowo z zaakceptowanym artefaktem (SHA-256); nie kompiluj ponownie podczas publikacji. Backup przed i po wydaniu, patrz docs/RECOVERY.md. Rozróżniaj Latest Release i Last Known Good.

## 6. Security Gate i etapy

Źródło statusu i dowodów: PROJECT_STATUS.md. Każde kryterium obowiązkowe wymaga realnego dowodu wykonania, nie samego opisu. Właściciel zatwierdza otwarcie bramki po recenzji obu agentów. Brak dowodu lub regresja bezpieczeństwa zamyka bramkę; zgłoszenie krytyczne zatrzymuje zależne prace do rozstrzygnięcia.

0. Konsultacje — uzgodnione.
1. Dokumentacja — wspólne ustalenia zaakceptowane; właściciel zakończył dalsze konsultacje PR #1.
2. Weryfikacja i wdrożenie osobno zatwierdzonych zabezpieczeń.
3. Próbna współpraca dokumentacyjna, z symulacją rezerwacji, konfliktów, przekazania i blokady integracji.
4. Kontrolowane zadania niskiego ryzyka, wyłącznie po osobnej zgodzie właściciela i potwierdzeniu odpowiednich zabezpieczeń; przy zamkniętej bramce nie jest to równoległe programowanie.
5. Pełna równoległa współpraca wyłącznie przy OPEN Security Gate i po ostatecznej zgodzie właściciela.

Właściciel zezwolił Agentowi 1 na sekwencyjne przygotowanie uzgodnionych zabezpieczeń. Zakaz równoległego programowania i publikacji stabilnej wersji pozostaje. Zadania produktowe i istotne decyzje wykraczające poza zabezpieczenia wymagają osobnej zgody.
