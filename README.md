# Dota 2 Academy Desktop Assistant — 0.4.0

Windows x64, niezależna aplikacja, bez integracji z grą. Trzy moduły: Draft & Item Advisor, Match Timers, Meta Tracker. Źródło statystyk: https://stratz.com/api (GraphQL). Token należy wygenerować samodzielnie i wkleić do aplikacji; nie należy go umieszczać w kodzie ani repozytorium. Program zapisuje token w folderze profilu użytkownika (`os.UserConfigDir()/Dota2Academy/stratz-token`), bez szyfrowania. W ustawieniach można go usunąć. Żądania HTTPS trafiają tylko do API STRATZ; token nie jest zwracany do UI ani publikowany. Cache w pamięci na 30 minut, ponowne pobieranie przy uruchomieniu, odświeżaniu, zmianie filtra i co 30 minut. Brak danych nie jest uzupełniany fikcyjnymi statystykami.

Draft: tygodniowe WR ogólne i wg pozycji, pary z `matchUp` (wszystkie rangi); minimum 100 meczów na pozycji i 30 na parę, współczynnik shrinkage n/(n+200), ocena = WR pozycji + 0.6*średnia korekta kontry + 0.4*średnia korekta synergii. Porównanie tylko wspólnych tygodni, nie prognoza zwycięstwa. Item Advisor: popularność pełnych zakupów wg bohatera i pozycji, nie przyczynowa skuteczność ani rekomendacja przeciw konkretnej drużynie. Meta: pozycje, WR, liczby meczów i zwycięstw; bez filtrów rang/patcha w tej wersji. Dostęp i zgodność rzeczywistego schematu GraphQL wymagają testu z tokenem. Nie obiecujemy identycznych statystyk co witryna STRATZ.

Timery: zachowano kolorowe ikony SVG i 9 automatycznych timerów, bez Neutral Tier/Madstone; czasy są odziedziczone z v0.2. Portrety pochodzą z CDN Valve i wymagają dostępu do sieci (fallback inicjały). Nie ustalono przyczyny problemu z kolorami na komputerze użytkownika; w CSS wzmocniono kolory i zachowano wyłączenie forced-colors.

## Budowanie i publikacja
`go test ./...`

`GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w -H windowsgui' -o Dota2_Academy.exe .`

Repozytorium publiczne `baju953/dota2-academy`, GitHub Releases. Workflow buduje wydanie po zmianie wersji lub ręcznym uruchomieniu. Wymaga uprawnień do zapisu kodu i workflow. Publikowany plik musi nazywać się `Dota2_Academy.exe`, z metadanymi SHA-256. Weryfikacja sumy kontrolnej i kopia poprzedniego pliku, bez podpisu cyfrowego. Nie publikować tokenów. Nie zastępować assetów istniejących wydań. W tej sesji nie udało się opublikować wydania ze względu na brak uprawnień. Testy wykonano na Linux i symulowanych odpowiedziach API, nie na Windows i nie na żywych statystykach STRATZ.

## Portrety v0.3.1

Automatyczny cache 127 kluczy z listy aplikacji w katalogu użytkownika `Dota2Academy/portraits` (Windows: `%LOCALAPPDATA%`). Pierwsze pobranie z oficjalnego CDN Valve wymaga internetu. Kolejne uruchomienia oraz aktualizacje zachowują pliki. Brakujące portrety można ponowić w menu Portrety. Wersja nie zawiera pobranych z CDN grafik; testy z lokalnym serwerem HTTP obejmują walidację PNG, zapis i odczyt offline.

## v0.4.0

- Item Guide: 187 pozycji sklepowych (w tym komponenty), 12 kategorii, wyszukiwanie po nazwie i poradach PL/EN/RU. Opisy to ręcznie opracowane wskazówki edukacyjne, nie wyniki STRATZ; nie obejmują jeszcze neutralnych i nagród specjalnych. Mechaniki konsultowano z https://www.dota2.com/patches/7.42 oraz https://www.dota2.com/patches/7.42a, katalogiem https://oopsdota.com/en/items/ i opisami zmian. Dokładne wartości liczbowe w grze są rozstrzygające; katalog nie aktualizuje sam porad wraz z patchem. Ikony przedmiotów: oficjalny CDN Valve, fallback inicjały; rzeczywiste pobieranie nie było dostępne w środowisku testowym.
- Odświeżono wszystkie widoki. Przełącznik PL/EN/RU w nagłówku, zapis języka w lokalnym profilu. Nazwy bohaterów i przedmiotów pozostają po angielsku. Część komunikatów technicznych API i zapowiedzi głosowych może nadal zawierać polski tekst.
- Zachowano STRATZ, cache portretów, timery i aktualizator v0.3.1. Testy Go i Chromium na kontrolowanych odpowiedziach API; nie testowano połączeń z rzeczywistym STRATZ, CDN i aktualizacji Windows.
