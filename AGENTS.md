# Dota2 Academy — proponowany protokół współpracy v1.0

Status: PROJEKT do zatwierdzenia przez właściciela projektu po konsultacji z oboma agentami. Nie przydziela kompetencji ani nie zezwala na autonomiczną publikację. Po zatwierdzeniu należy jawnie zmienić status.

## Zasady
- GitHub jest wspólnym źródłem prawdy o kodzie, zadaniach i decyzjach. Na początku sesji przeczytaj ten plik, PROJECT_STATUS.md, odpowiednie Issues, otwarte PR i aktualny stan main.
- Przed pracą zapisz w Issue identyfikator agenta, SHA bazowy, zakres, planowane pliki, zależności i kryteria akceptacji. Właściciel lub uzgodniony koordynator przydziela zadanie. Etykieta agenta jest umowna, nie dowodzi odrębnej tożsamości GitHub.
- Jedno zadanie = jedna gałąź np. agent-a/123-draft lub agent-b/124-guide. Nie pracuj bezpośrednio na main ani na backup/*. Nie używaj force push, nie usuwaj tagów, nie nadpisuj wydań.
- Rezerwuj wspólne pliki (szczególnie index.html, knowledge.js, main.go, updater.go oraz .github/workflows/) w uzgodnionym zakresie. Konflikt zakresu zatrzymuje rozpoczęcie kolidującej zmiany. Nie zastępuj całych plików starymi kopiami.
- Przed zapisem odczytaj aktualny SHA gałęzi/pliku. Przed scaleniem sprawdź aktualny main, diff, konflikty i testy na połączonym kodzie. Rozwiązanie konfliktów semantycznych wymaga uzgodnienia z autorami.
- Otwórz Pull Request z opisem, testami, ograniczeniami i linkiem do Issue. Nie scalaj własnej pracy bez uzgodnionej akceptacji. Jeśli agenci mają tę samą tożsamość GitHub, recenzja tekstowa nie jest niezależnym formalnym approval; decyzję podejmuje właściciel.
- Numer stabilnej wersji, updater.go i workflow publikacji zmienia wyłącznie uzgodniony koordynator wydania. Nie publikuj bez wyraźnej zgody właściciela. Nie oznaczaj builda jako sprawnego bez odpowiednich testów.
- Testy syntetyczne, testy live i test użytkownika są odrębnymi poziomami dowodu. Nie wymyślaj statystyk. Dane Valve i STRATZ mają jawne źródło, okres i ograniczenia.
- Zachowaj PL/EN/RU oraz angielskie nazwy bohaterów i przedmiotów. Bez integracji z klientem gry, pamięcią, ekranem lub automatyzacją rozgrywki bez odrębnego potwierdzenia dopuszczalności i zgody.
- Nigdy nie zapisuj tokenów, danych prywatnych ani sekretów w repozytorium lub logach. Repozytorium jest obecnie publiczne.
- Dokumentuj zmiany i przekaż stan pracy w PR/Issue. Nie zakładaj, że drugi agent widzi czat lub działa w tle.
- Zasady odzyskiwania: docs/RECOVERY.md. Architektura i proces wydawniczy: docs/DEVELOPMENT.md.
