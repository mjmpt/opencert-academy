# Informacja o prywatności: wersja przeglądarkowa

Wersja 2026-12-26. Niniejsza informacja dotyczy przeglądarkowej wersji OpenCert Academy, czyli wersji witryny działającej w przeglądarce i przechowującej postępy na Twoim urządzeniu.

> **W skrócie.**
>
> - **Nie ma konta** ani logowania. Jeśli wybierzesz pseudonim, zostanie on zapisany tylko w tej przeglądarce.
> - Twoje **postępy pozostają w przeglądarce** na Twoim urządzeniu. Nigdy nie są nam wysyłane i nie możemy ich zobaczyć.
> - **Bez reklam, analityki, śledzenia, plików cookie i skryptów stron trzecich.**
> - Witryna jest hostowana w usłudze **GitHub Pages**. Jak każdy dostawca hostingu, GitHub otrzymuje Twój adres IP, gdy przeglądarka wczytuje stronę (sekcja 4).
> - W dowolnym momencie możesz samodzielnie **zapisać, przenieść i usunąć** swoje postępy na stronie Moje postępy.

## 1. Kto prowadzi witrynę

OpenCert Academy to projekt open source. Witryna składa się ze zwykłych plików publikowanych z repozytorium projektu w serwisie GitHub. Nie mamy własnego serwera ani bazy danych, a witryna nie ma systemu kont.

## 2. Co pozostaje na Twoim urządzeniu

Witryna zapisuje kilka elementów w pamięci przeglądarki. Pozostają one na Twoim urządzeniu i nigdy nie są wysyłane do nas ani do nikogo innego.

| Element | Zawartość | Jak długo |
|---|---|---|
| `oca:progress` | Lekcje oznaczone jako ukończone, egzaminy próbne (wyświetlone pytania, Twoje odpowiedzi, wynik, daty), ostatnio wybrany kurs oraz data ostatniego zapisania kopii zapasowej. Plany nauki, ścieżki nauki, historia powtórek, ukończone laboratoria i projekty, zakładki i notatki | Do czasu usunięcia |
| `oca:labs` | Identyfikatory laboratoriów i daty ich ukończenia | Do czasu ich usunięcia |
| `oca:sim:<id>` | Miejsce w niedokończonym egzaminie próbnym, aby odświeżenie strony niczego nie utraciło | Do ukończenia egzaminu, maksymalnie 2 dni |
| `oca:nickname`, `oca:rail` | Opcjonalny pseudonim i układ paska bocznego | Do czasu ich usunięcia |
| `oca:theme`, `oca:lang` | Wybrany wygląd i język | Do czasu ich usunięcia |
| `oca:persist` | Informacja, czy przeglądarka zgodziła się zachować pamięć witryny | Do czasu usunięcia |
| `oca:risk` | Informacja, że ostrzeżenie o pamięci zostało już pokazane na tej karcie | Do zamknięcia karty |
| `oca-pages`, `oca-assets` | Kopie stron, plików z pytaniami, czcionek i obrazów, dzięki którym witryna oraz zapisane do użytku offline kursy otwierają się bez połączenia | Do czasu ich usunięcia lub zastąpienia nowszymi kopiami przez witrynę |

Witryna prosi przeglądarkę o trwałe przechowywanie tych danych ("persistent storage"). Decyzję podejmuje przeglądarka, która mimo to może je usunąć, na przykład w oknie prywatnym albo po wyczyszczeniu danych przeglądania.

## 3. Plik kopii zapasowej

Na stronie Moje postępy możesz zapisać postępy do pliku (`opencert-progress-<date>.json`) i wczytać je w innej przeglądarce lub na innym urządzeniu. Plik tworzy przeglądarka i zapisuje go w wybranym przez Ciebie miejscu. Nie jest on przesyłany. Każda osoba mająca ten plik może odczytać Twoje postępy, więc przechowuj go tak jak każdy inny plik osobisty.

Plik zawiera zakładki i notatki. Pseudonim i odpowiedzi z niedokończonego egzaminu próbnego pozostają w pierwotnej przeglądarce.

## 4. Hosting: GitHub Pages

Witryna jest udostępniana przez GitHub Pages, usługę GitHub, Inc. Gdy przeglądarka prosi o stronę, GitHub otrzymuje żądanie, w tym Twój adres IP i tekst user-agent przeglądarki. GitHub informuje, że ze względów bezpieczeństwa rejestruje adresy IP osób odwiedzających witryny GitHub Pages. GitHub przetwarza te dane zgodnie z własnym oświadczeniem o prywatności (docs.github.com, "GitHub General Privacy Statement"). Nie otrzymujemy tych logów i nie korzystamy z żadnej usługi analitycznej GitHub ani innego podmiotu.

Service worker umożliwiający działanie witryny offline odczytuje wyłącznie pliki z tej witryny. Witryna nie wczytuje niczego z innych domen: czcionki, obrazy i skrypty pochodzą z tego samego adresu.

## 5. Linki i zgłoszenia problemów

Lekcje zawierają linki do dokumentacji dostawców, na przykład stron Microsoft, AWS lub Cisco. Te witryny mają własne zasady prywatności.

Linki "Report a problem" otwierają nowe zgłoszenie w repozytorium projektu w serwisie GitHub, z wypełnioną nazwą pytania lub lekcji. Żadne dane nie są wysyłane, dopóki samodzielnie nie prześlesz zgłoszenia, będąc zalogowanym na własne konto GitHub. Zgłoszenia są publiczne: nie podawaj danych osobowych. Obowiązuje tam oświadczenie GitHub o prywatności.

## 6. Danych, których nie zbieramy

Nie zbieramy ani nie przechowujemy żadnych danych osobowych na Twój temat. Oznacza to brak konta, adresu e-mail, adresu IP, statystyk użycia, plików cookie i fingerprintingu. Nie sprzedajemy danych, nie wyświetlamy reklam ani nie wykorzystujemy Twoich danych do trenowania modeli sztucznej inteligencji.

## 7. Twoje wybory i prawa

Ponieważ nie przechowujemy Twoich danych osobowych, nie mamy niczego, co moglibyśmy Ci przekazać, poprawić lub usunąć. Wszystko, co witryna przechowuje, znajduje się na Twoim urządzeniu i pod Twoją kontrolą:

- **Wyświetl i przenieś**: zapisz kopię zapasową na stronie Moje postępy.
- **Usuń**: użyj opcji "Clear progress" na stronie Moje postępy albo wyczyść dane witryny w ustawieniach przeglądarki.
- **Zachowaj**: regularnie zapisuj kopię zapasową. Wyczyszczenie danych przeglądarki trwale usunie Twoje postępy, chyba że masz kopię zapasową.

W sprawie danych przechowywanych przez GitHub o Twojej wizycie skontaktuj się z GitHub zgodnie z jego oświadczeniem o prywatności. W każdej chwili możesz też skontaktować się z organem ochrony danych.

## 8. Dzieci

Kursy przygotowują do zawodowych certyfikatów IT. Witryna nie zbiera danych od nikogo, niezależnie od wieku.

## 9. Zmiany w tej informacji

Jeśli przeglądarkowa wersja zacznie przetwarzać dane w nowy sposób, najpierw zaktualizujemy tę informację. Wersja podana u góry wskazuje, która informacja obowiązuje.

## 10. Pytania

Pytania dotyczące tej informacji możesz zadać w repozytorium projektu w serwisie GitHub (za pomocą linku "Report a problem" u dołu każdej strony). Zgłoszenia są publiczne, więc nie podawaj danych osobowych.
