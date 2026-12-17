# Backup i procedura awaryjna — v1.1

Status: uzgodniona procedura do końcowej recenzji; praktyczny test odtworzenia jeszcze niewykonany. Bez zmian kodu/ustawień w PR #1.

## Zasady
Nie usuwaj istniejących wydań/tagów. Nie resetuj main ani nie wyłączaj zabezpieczeń w celu szybkiej naprawy. Przy awarii zgłoś RELEASE BLOCKED, wstrzymaj publikacje i ustal Last Known Good — wersję potwierdzoną przez właściciela na podstawie rzeczywistych testów. Sam sukces CI ani Latest Release nie dowodzą sprawności. Wybór punktu odzyskania i jego znane ograniczenia zapisuj w PROJECT_STATUS.md.

## A. Przywrócenie aplikacji na Windows
1. Zamknij aplikację i wszystkie jej instancje. Nie uruchamiaj automatycznej aktualizacji w trakcie odzyskiwania.
2. Zrób prywatną kopię folderu konfiguracji Dota2Academy w profilu użytkownika (m.in. %APPDATA%\Dota2Academy oraz, jeśli istnieje, %LOCALAPPDATA%\Dota2Academy). Może zawierać token STRATZ. Nie wysyłaj go agentom, na GitHub ani współdzielony dysk. Nie nadpisuj ustawień starszymi w ciemno. Trzymaj tę kopię oddzielnie i bezpiecznie.
3. W lokalnym backupie znajdź EXE wersji uznanej za sprawną. Zweryfikuj poleceniem PowerShell Get-FileHash -Algorithm SHA256 <ścieżka> i porównaj z raportem/manifestem backupu.
4. Zachowaj obecny EXE. Starszy skopiuj do osobnego zapisywalnego folderu, testuj w odizolowanym profilu lub środowisku Windows z zachowaniem oryginalnej konfiguracji. Sam osobny folder EXE nie izoluje profilu. Nie przyjmuj nowszej aktualizacji w czasie odzyskiwania. Sprawdź start, funkcje i kompatybilność ustawień; dostępność zewnętrznych usług nie jest gwarantowana.
5. Po akceptacji użytkownika przejdź na wybrany sprawny build; gdy potrzebna naprawa dla automatycznego aktualizatora, postępuj wg C. Starszy numer nie jest normalnie proponowany przez updater.

## B. Praktyczny test odzyskania repozytorium

Nie używaj aktywnego repo ani stabilnego profilu aplikacji. Użyj nowej nieistniejącej ścieżki docelowej i niezależnej kopii, najlepiej z drugiego nośnika. Test nie zapisuje na GitHub. W PowerShell po przejściu do folderu kompletnej kopii:
```powershell
git --git-dir=repository.git fsck --full
git --git-dir=repository.git bundle verify repository.bundle
git bundle list-heads repository.bundle
git clone repository.bundle restored-dota2-academy
git -C restored-dota2-academy fsck --full
git -C restored-dota2-academy log -1
git -C restored-dota2-academy tag --list
git -C restored-dota2-academy rev-parse HEAD
git clone --mirror repository.bundle restored-mirror.git
git --git-dir=restored-mirror.git fsck --full
git --git-dir=restored-mirror.git show-ref
```
Porównaj tagi, gałęzie, SHA, historię i integralność z manifestem kopii. W zwykłym klonie sprawdź oczekiwany tag/commit (np. checkout --detach v0.5.6 tylko w tym klonie). Z zainstalowanymi narzędziami Go, Node i jeśli potrzeba Python uruchom w odzyskanym klonie:
```powershell
go test ./...
node --check knowledge.js
node scripts/knowledge_test.cjs
go build -trimpath -o RecoveryTest.exe .
```
Na Windows x64 sprawdź wynikowy EXE; gdzie środowisko nie jest Windows, odrębnie wykonaj test Windows. Jeśli testujemy pełny proces wydania z osadzonymi danymi Valve, użyj zatwierdzonej migawki lub procesu opisanego w workflow i odnotuj zależności sieciowe. Nie oczekuj identycznego hasha nowej kompilacji, jeżeli dane/narzędzia nie są identyczne; oryginalny release EXE zachowujemy oddzielnie i porównujemy jego hash z manifestem. Nie uruchamiaj RecoveryTest.exe w stabilnym profilu. Zapisz wyniki, wersje narzędzi, SHA odtworzonego commita, testy, build i ograniczenia; właściciel potwierdza. Brak narzędzi lub błąd oznacza niezaliczony/niepełny test, nie PASS.

Aby odzyskać na nowe repo, przed przesłaniem sprawdź adres remote, uprawnienia, refs i brak sekretów. Nie używaj push --mirror na istniejącym repozytorium — może usunąć cudze refs. Wydania EXE, Issues, PR, ustawienia i sekrety GitHub nie odtwarzają się automatycznie z bundle. Przy odtworzeniu ustaw ochronę gałęzi i zweryfikuj uprawnienia przed udostępnieniem pracy agentom. ZIP to migawka kodu, nie historia Git.

## C. Naprawa po opublikowaniu błędnej wersji
1. Zgłoś RELEASE BLOCKED z dowodem. Właściciel akceptuje punkt odzyskania i zakres wycofania.
2. Nowa gałąź z aktualnego main; odwróć wadliwe commity przez revert albo przywróć uzgodnione pliki z konkretnego tagu. Nie cofaj historii main i nie nadpisuj niepowiązanych poprawek. Zweryfikuj kompatybilność danych lokalnych.
3. Pull Request, testy i wspólna akceptacja. Koordynator przygotowuje numer wyższy od ostatniego wydania (Recovery Build), aby istniejący updater mógł go pobrać. Zachowaj zgodność wersji backendu i UI. Nie pomijaj kontroli bezpieczeństwa nawet w awarii.
4. Wygeneruj RC, testuj na Windows w izolacji, zapisz SHA-256. Po naprawie, ponownych testach i akceptacji właściciela zdejmij blokadę. Opublikuj dokładnie zaakceptowany artefakt (bez ponownej kompilacji) zgodnie z docs/DEVELOPMENT.md. Nie zastępuj plików istniejącego wydania. Weryfikacja pobierania i raport.
5. Backup po wydaniu i aktualizacja Last Known Good wyłącznie po potwierdzeniu właściciela.

## D. Cykliczne i rozszerzone kopie

Przed publikacją: zachowaj obecne działające wydania, komplet Git i stan projektu, oraz dokładny RC z manifestem (wersja, SHA commita, SHA-256, rozmiar i identyfikator artefaktu). Po zaakceptowanym wydaniu: dodaj nowy tag, EXE i sumę, źródła i pełną historię; sprawdź odczyt kopii. Zatrzymaj publikację, jeśli wymagany backup przed wydaniem nie jest dostępny lub poprawny.

Zakres:
- mirror Git i pełny bundle, ZIP źródeł wydań, oryginalne EXE i SHA-256, manifest refs/tagów i raport fsck/verify;
- eksport Issues, PR, opisów, komentarzy, recenzji, etykiet/statusów i potrzebnych załączników (w zakresie dostępnych uprawnień, bez sekretów), mapowanie numerów i linków; historia tekstowa może wymagać odtworzenia ręcznego, nie obiecujemy wiernego importu;
- ustawienia repo: widoczność, domyślna gałąź, reguły branch/tag, checks, ustawienia Actions i uprawnień oraz środowisk publikacji. Eksport API lub udokumentowane zrzuty właściciela tam, gdzie integracja zwraca 403. Nie kopiuj wartości sekretów, tokenów ani danych logowania; zachowaj tylko instrukcję bezpiecznego odtworzenia/rotacji i nazwy potrzebnych ustawień, jeśli bezpieczne;
- prywatna kopia lokalnej konfiguracji użytkownika oddzielnie od wspólnego backupu, kontrola dostępu. Nie udostępniaj jej agentom.

Co najmniej jedna lokalna kopia i druga niezależna kopia (np. zewnętrzny nośnik lub prywatny dysk chmurowy). Gałąź backup w tym samym repo nie jest niezależnym backupem. Przechowuj wersjonowane kopie, nie nadpisuj jedynej działającej. Wykonaj próbę odzyskania wg B, powtarzaj po istotnych zmianach procesu i okresowo zgodnie z uzgodnioną polityką. Raportuj braki i status Security Gate. Wcześniejszy skrypt obejmuje osiem konkretnych wydań, nie przyszłe automatycznie; rozszerzenie skryptu/eksportu wymaga osobnego zadania i testu.

## E. Stan obecny
Użytkownik potwierdził 8/8 EXE i ZIP, mirror Git, poprawny bundle, 0 błędów (2026-12-17). Nie potwierdzono jeszcze drugiej niezależnej kopii, rozszerzonego eksportu ani próbnej kompilacji odzyskanego repo. Szczegóły reguł ochrony przez integrację GitHub niedostępne (403). Nie ma zatwierdzonego Last Known Good. Nie utożsamiaj opisanej procedury z wykonanym testem.
