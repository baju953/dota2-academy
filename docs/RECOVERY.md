# Procedura awaryjna (projekt)

## Zasady
Nie usuwaj istniejących wydań/tagów. Nie resetuj main ani nie wyłączaj zabezpieczeń w celu szybkiej naprawy. W przypadku awarii wstrzymaj publikacje i ustal ostatnią wersję potwierdzoną przez użytkownika. Sam sukces CI nie jest dowodem działania wszystkich funkcji.

## A. Przywrócenie aplikacji na Windows
1. Zamknij aplikację i wszystkie jej instancje. Nie uruchamiaj automatycznej aktualizacji w trakcie odzyskiwania.
2. Zrób prywatną kopię folderu konfiguracji Dota2Academy w profilu użytkownika (m.in. %APPDATA%\Dota2Academy oraz, jeśli istnieje, %LOCALAPPDATA%\Dota2Academy). Może zawierać token STRATZ. Nie wysyłaj go agentom ani na GitHub. Nie nadpisuj ustawień starszymi w ciemno.
3. W lokalnym backupie znajdź EXE wersji uznanej za sprawną. Zweryfikuj poleceniem PowerShell Get-FileHash -Algorithm SHA256 <ścieżka> i porównaj z raportem/manifestem backupu.
4. Zachowaj obecny EXE, a starszy skopiuj do osobnego zapisywalnego folderu. Uruchom i przetestuj bez przyjmowania nowszej aktualizacji. Zgodność konfiguracji i dostępność zewnętrznych usług nie są gwarantowane.
5. Jeśli potrzebna jest naprawa dla automatycznego aktualizatora, postępuj wg C. Starszy numer nie jest normalnie proponowany przez updater.

## B. Odzyskanie repozytorium z niezależnego backupu
W PowerShell, po przejściu do folderu kompletnej kopii:
```powershell
git --git-dir=repository.git fsck --full
git --git-dir=repository.git bundle verify repository.bundle
git clone repository.bundle restored-dota2-academy
git -C restored-dota2-academy log -1
git -C restored-dota2-academy tag --list
```
Użyj nowej nieistniejącej ścieżki docelowej. Aby odzyskać wszystkie refs (w tym osobne gałęzie), użyj alternatywnie git clone --mirror repository.bundle restored-mirror.git. To odtworzenie lokalne, bez zapisu do GitHub. Przed przesłaniem na nowe repo sprawdź adres remote, uprawnienia, refs i brak sekretów. Nie używaj push --mirror na istniejącym repozytorium — może usunąć cudze refs. Wydania EXE, Issues, PR, ustawienia i sekrety GitHub nie odtwarzają się automatycznie z bundle. Zachowaj kopie EXE oddzielnie i odtwórz ustawienia ochrony ręcznie. ZIP to migawka kodu, nie historia Git.

## C. Naprawa po opublikowaniu błędnej wersji
1. Właściciel akceptuje punkt odzyskania oraz zakres wycofania.
2. Nowa gałąź z aktualnego main; odwróć wadliwe commity przez revert albo przywróć uzgodnione pliki z konkretnego tagu. Nie cofaj historii main i nie nadpisuj niepowiązanych poprawek. Zweryfikuj kompatybilność danych lokalnych.
3. Pull Request, testy i wspólna akceptacja. Koordynator przygotowuje nowy numer wyższy od ostatniego wydania, aby istniejący updater mógł go pobrać. Zachowaj zgodność wersji backendu i UI.
4. Zbuduj i przetestuj EXE na Windows, sprawdź metadane SHA-256, opis naprawy i po akceptacji opublikuj. Nie zastępuj plików istniejącego wydania.

## D. Cykliczne kopie
Po każdym zaakceptowanym wydaniu: mirror Git lub pełny bundle, EXE z SHA-256, kod ZIP i raport z tagami/commitami. Przechowuj lokalną kopię i drugą niezależną kopię (np. zewnętrzny dysk lub prywatny dysk chmurowy). Okresowo wykonuj test odtworzenia do nowego folderu. Eksportuj również potrzebne Issues/PR i ustawienia, nie sekrety. Aktualizuj zakres narzędzia backupu — wcześniejszy skrypt obejmuje osiem konkretnych wydań, nie przyszłe automatycznie.
