---
id: ctfl-l-4.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.1]
lang: pl
title: "Przegląd technik testowania: kategorie czarnoskrzynkowe, białoskrzynkowe i oparte na doświadczeniu"
summary: "Poznaj wpływ systematycznych technik testowania na analizę i projektowanie testów, rozróżniaj kategorie czarnoskrzynkowe, białoskrzynkowe i oparte na doświadczeniu oraz dobieraj ich kombinacje do kontekstu projektu."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Testowanie kalkulatora zdolności kredytowej metodą prób i błędów oraz w sposób uporządkowany
Zespół fintech wdraża kalkulator zdolności kredytowej, który przyjmuje dochód wnioskodawcy, ocenę kredytową, procent wkładu własnego, okres kredytowania i rodzaj nieruchomości. Matematycznie niemożliwe jest przetestowanie każdej kombinacji wartości liczbowych. Przypadkowe klikanie sprawdza kilka typowych ścieżek i pomija przypadek brzegowy, w którym kredyt dla weterana bez wkładu własnego napotyka maksymalny próg wskaźnika zadłużenia do dochodu. Systematyczne techniki testowania zastępują zgadywanie niewielkim, uzasadnionym zestawem przypadków testowych, bezpośrednio powiązanym z mierzalnymi elementami pokrycia.
:::

## Dlaczego istnieją systematyczne techniki testowania

Testowanie wyczerpujące jest niemożliwe w przypadku nietrywialnego oprogramowania. Techniki testowania pomagają testerom rozwiązać dwa podstawowe problemy w zdyscyplinowany i powtarzalny sposób:

- **Analiza testów ("co testować")**: wyodrębnienie testowalnych **warunków testowych** i zdefiniowanie jawnych **elementów pokrycia** na podstawie podstawy testów lub projektu wewnętrznego.
- **Projektowanie testów ("jak testować")**: wybór konkretnych **danych testowych** i złożenie stosunkowo małego, lecz wystarczającego zestawu **przypadków testowych**, które sprawdzają te elementy pokrycia.

Zamiast wymyślać pięćdziesiąt losowych scenariuszy, z których każdy sprawdza tę samą regułę, pozostawiając inną gałąź nietkniętą, technika strukturalna eliminuje nadmiarowe testy i zapewnia czytelne kryterium zakończenia zwane **pokryciem**: odsetek zidentyfikowanych elementów pokrycia wykonanych przez zestaw testów.

Standard **ISO/IEC/IEEE 29119-4** porządkuje formalne techniki testowania oprogramowania stosowane w branży. Sylabus CTFL v4.0 dzieli podstawowe techniki na trzy uzupełniające się kategorie: **czarnoskrzynkowe**, **białoskrzynkowe** i **oparte na doświadczeniu**. Następnie omawia podejścia oparte na współpracy, które skupiają się na zapobieganiu defektom przed napisaniem kodu.

## Porównanie trzech kategorii technik testowania (FL-4.1.1)

Każda kategoria przedstawia obiekt testowania z innej perspektywy, opiera się na innych artefaktach i ujawnia inne rodzaje defektów.

| Cecha | Czarnoskrzynkowe (oparte na specyfikacji) | Białoskrzynkowe (oparte na strukturze) | Oparte na doświadczeniu |
|---|---|---|---|
| **Główna podstawa** | Określone zachowanie zewnętrzne (wymagania, historyjki użytkownika, specyfikacje API, modele) | Struktura i przetwarzanie wewnętrzne (kod źródłowy, przepływ sterowania, architektura) | Wiedza testera, intuicja dziedzinowa, wcześniejsze defekty i umiejętność badania |
| **Czy odwołują się do implementacji wewnętrznej?** | Nie | Tak | Nie jest to konieczne, mogą uwzględniać wskazówki zewnętrzne lub wewnętrzne |
| **Kiedy można tworzyć testy** | Gdy istnieje specyfikacja lub wymagania, czyli już na wczesnym etapie SDLC | Dopiero po przygotowaniu projektu wewnętrznego lub kodu źródłowego | W dowolnym momencie, szczególnie przy napiętym harmonogramie lub skąpej dokumentacji |
| **Odporność na refaktoryzację** | Wysoka. Testy pozostają aktualne, gdy zmienia się kod, ale wymagane zachowanie jest stałe | Niższa. Zmiany struktury lub gałęzi wewnętrznych często wymagają aktualizacji testów | Umiarkowana. Zależy od zdolności adaptacji ludzi i uczenia się na kolejnych defektach |
| **Obiektywna miara pokrycia** | Tak (partycje, wartości brzegowe, reguły decyzyjne, stany i przejścia) | Tak (instrukcje, gałęzie, ścieżki) | Ograniczona (punkty list kontrolnych, realizacja zakresu testów, notatki z sesji) |
| **Martwy punkt** | Niezaimplementowane lub nieudokumentowane gałęzie obronne i martwy kod | Defekty pominięcia, czyli wymagania, których programiści nie zakodowali | Silna zależność od umiejętności konkretnego testera i trudniejsza identyczna powtarzalność |
| **Techniki CTFL v4.0** | Partycjonowanie równoważności, analiza wartości brzegowych, tabele decyzyjne, przejścia między stanami | Testowanie instrukcji, testowanie gałęzi | Zgadywanie błędów, testowanie eksploracyjne, testowanie oparte na listach kontrolnych |

### Techniki testowania czarnoskrzynkowego (oparte na specyfikacji)

Techniki czarnoskrzynkowe wyprowadzają testy wyłącznie z **określonego zachowania** obiektu testowania, bez wglądu w jego kod ani architekturę wewnętrzną. Testy zależą tylko od danych wejściowych, warunków wstępnych i oczekiwanych wyników zewnętrznych. Zachowują więc wartość nawet po całkowitym przepisaniu implementacji. Na przykład zastąpienie starszego modułu wyceny w Pythonie skompilowaną usługą w Rust nie unieważnia testów partycji równoważności, wartości brzegowych ani tabel decyzyjnych, o ile reguły wyceny pozostają niezmienione.

Testy czarnoskrzynkowe wymagają jedynie jasnej specyfikacji, dlatego zespoły mogą je projektować na wczesnym etapie SDLC, jeszcze przed rozpoczęciem kodowania. Wspiera to praktykę wczesnego testowania i wytwarzanie oprogramowania sterowane testami.

### Techniki testowania białoskrzynkowego (oparte na strukturze)

Techniki białoskrzynkowe wyprowadzają testy przez analizę **struktury i przetwarzania wewnętrznego** obiektu testowania. Przykłady to grafy przepływu sterowania wewnątrz funkcji, warunki i gałęzie, pętle oraz wewnętrzne przepływy danych. Ponieważ trzeba znać wewnętrzną strukturę oprogramowania, testy można projektować dopiero wtedy, gdy istnieje projekt lub implementacja.

Główną zaletą jest kompletność w odniesieniu do tego, co rzeczywiście zbudowano. Kontrole pokrycia białoskrzynkowego ujawniają martwe gałęzie, mało widoczne procedury awaryjne i niewykonane ścieżki błędów, nawet gdy dokumentacja wymagań jest niejasna lub nieaktualna. Odpowiadający temu martwy punkt to **defekty pominięcia**. Jeśli programista całkowicie zapomni zaimplementować wymagany rabat lojalnościowy, pokrycie istniejącego kodu gałęziami nadal może wynosić 100%, ponieważ brakujący kod nie istnieje i nie da się go zmierzyć.

### Techniki testowania oparte na doświadczeniu

Techniki oparte na doświadczeniu wykorzystują **wiedzę, intuicję i rozpoznawanie wzorców** doświadczonych testerów. Testerzy korzystają z wcześniejszego zachowania aplikacji, typowych pomyłek programistów w danym języku oraz trybów awarii obserwowanych w podobnych systemach.

Skuteczność tych technik w dużym stopniu zależy od wiedzy testera, dlatego są mniej powtarzalne niż formalne metody czarnoskrzynkowe i białoskrzynkowe. Mimo to regularnie wykrywają subtelne, nieoczekiwane błędy pomijane przez formalne modele, takie jak nietypowe znaki Unicode, wyścigi po dwukrotnym kliknięciu, uszkodzenie danych przy użyciu przycisku Wstecz w przeglądarce czy mylące komunikaty o błędach. Techniki te **uzupełniają** testowanie oparte na specyfikacji i strukturze, ale go nie zastępują.

:::predict Wewnętrznie zrefaktoryzowano mikrousługę płatności, zastępując zagnieżdżone pętle biblioteką strumieniową. Kontrakt API pozostał identyczny. Która kategoria istniejących testów nadal nadaje się do bezpośredniego użycia bez zmian?
**Testy czarnoskrzynkowe** można nadal stosować bezpośrednio, ponieważ zależą wyłącznie od określonego zachowania zewnętrznego, a nie od implementacji wewnętrznej. Natomiast testy białoskrzynkowe ściśle związane ze strukturą kodu lub atrapami funkcji prywatnych często trzeba zaktualizować po refaktoryzacji. Pokrycie trzeba też ponownie zmierzyć dla nowego przepływu sterowania.
:::

## Jak dobierać i łączyć techniki do kontekstu

Nie ma jednej techniki odpowiedniej dla każdego ryzyka i artefaktu. Doświadczeni testerzy łączą techniki, biorąc pod uwagę dostępne informacje, dominujące ryzyka i etap dostarczania oprogramowania.

| Scenariusz projektu | Najlepsza kategoria główna | Techniki uzupełniające | Dlaczego to połączenie działa |
|---|---|---|---|
| Dobrze udokumentowany silnik rabatów przy kasie | **Czarnoskrzynkowe** (tabele decyzyjne, EP, BVA) | **Białoskrzynkowe** (pokrycie gałęzi) oraz **zgadywanie błędów** | Reguły decyzyjne obejmują kombinacje, BVA wykrywa progi przesunięte o jeden, pokrycie gałęzi ujawnia ukryty kod obronny, a zgadywanie błędów sprawdza nieaktualne kupony |
| Starsza biblioteka narzędziowa ze starą dokumentacją i złożonymi rozgałęzieniami | **Białoskrzynkowe** (testowanie instrukcji i gałęzi) | **Testowanie eksploracyjne** | Testy białoskrzynkowe tworzą obiektywną siatkę bezpieczeństwa dla rzeczywistych ścieżek kodu, a eksploracyjne sprawdzają scenariusze z praktyki |
| Nowy prototyp interfejsu konsumenckiego, mało specyfikacji i napięty termin | **Oparte na doświadczeniu** (testowanie eksploracyjne i listy kontrolne) | Lekkie **czarnoskrzynkowe** (EP kluczowych formularzy) | Jednoczesne poznawanie i testowanie ujawnia istotne problemy użyteczności i przepływu pracy bez czekania na obszerną specyfikację |
| Sterownik stanów urządzenia medycznego o krytycznym znaczeniu dla bezpieczeństwa | **Czarnoskrzynkowe** (testowanie przejść między stanami, wszystkie przejścia) | **Białoskrzynkowe** (ścisłe pokrycie gałęzi i ścieżek) | Weryfikuje wymagane sekwencje stanów, bezpiecznie sprawdza przejścia niepoprawne i potwierdza, że żadna logika bezpieczeństwa nie pozostała niewykonana |
| Walidator danych wejściowych wysokowolumenowego interfejsu REST API | **Czarnoskrzynkowe** (EP i trójwartościowa BVA) | **Ataki na błędy** (wstrzyknięcia, nadmiernie duże ładunki) | Systematyczne testy zakresów sprawdzają zgodność z kontraktem, a ataki na błędy badają odporność zabezpieczeń |

### Czynniki wpływające na wybór techniki

Decydując, ile czasu poświęcić na każdą kategorię w projekcie, uwzględnij następujące praktyczne czynniki:

- **Rodzaj i krytyczność komponentu**: funkcje regulowane, finansowe i krytyczne dla bezpieczeństwa wymagają rygorystycznych modeli czarnoskrzynkowych oraz obiektywnych celów pokrycia białoskrzynkowego.
- **Jakość i dostępność podstawy testów**: kompletne, jednoznaczne specyfikacje sprzyjają tabelom decyzyjnym, modelom stanów i BVA. Przy skąpej specyfikacji zespoły częściej korzystają z testowania eksploracyjnego, list kontrolnych i warsztatów współpracy.
- **Dostęp do kodu źródłowego i projektu**: zamknięte binaria dostawcy ograniczają zespół do podejść czarnoskrzynkowych i opartych na doświadczeniu. Kod tworzony wewnętrznie pozwala używać narzędzi do pomiaru pokrycia białoskrzynkowego.
- **Wiedza i umiejętności zespołu**: modelowanie formalne wymaga szkolenia, a testowanie eksploracyjne zależy od dobrej znajomości domeny, ciekawości i umiejętności analitycznych.
- **Etap SDLC i presja czasu**: wczesne planowanie sprzyja projektowaniu czarnoskrzynkowemu, testy jednostkowe kontroli białoskrzynkowej, a krótkie okna wydania listom kontrolnym uporządkowanym według ryzyka i ograniczonym czasowo zakresom testów eksploracyjnych.
- **Przewidywane typowe rodzaje defektów**: błędy przesunięcia o jeden wskazują na BVA, złożone kombinacje reguł biznesowych na tabele decyzyjne, błędy przepływu w cyklu życia na przejścia między stanami, a pominięte odzyskiwanie po błędzie na pokrycie gałęzi i ataki na błędy.

:::warning Wysokie pokrycie w jednej kategorii nie dowodzi niskiego ryzyka
Osiągnięcie 100% pokrycia partycji równoważności oznacza, że każdą klasę danych wejściowych sprawdzono raz. Nie mówi nic o precyzji wartości brzegowych, interakcjach wielu parametrów ani ukrytych ścieżkach kodu wewnętrznego. Z kolei 100% pokrycia gałęzi niczego nie gwarantuje w odniesieniu do brakujących wymagań. Łącz kategorie celowo, aby każda uzupełniała martwe punkty pozostałych.
:::

:::exam-lens Kluczowe rozróżnienia CTFL v4.0 FL-4.1.1
- **Czarnoskrzynkowe = oparte na specyfikacji**: bazują na *określonym zachowaniu* i są niezależne od *implementacji wewnętrznej*. Zachowują aktualność po refaktoryzacji kodu, jeśli zachowanie się nie zmieni.
- **Białoskrzynkowe = oparte na strukturze**: bazują na *strukturze i przetwarzaniu wewnętrznym*. Najpierw musi istnieć projekt lub kod. Nie wykrywają automatycznie brakujących wymagań (defektów pominięcia).
- **Oparte na doświadczeniu**: w dużej mierze zależą od *wiedzy i umiejętności testera*. Uzupełniają techniki czarnoskrzynkowe i białoskrzynkowe, ale nie zastępują w pełni wymagań dotyczących pokrycia regulowanego.
- **Analiza testów a projektowanie testów**: analiza testów odpowiada na pytanie **co testować** (warunki testowe), a projektowanie testów na pytanie **jak testować** (przypadki testowe, dane testowe i elementy pokrycia).
:::

## Zastosowanie trzech perspektyw do jednej funkcji

Wróćmy do kalkulatora zdolności kredytowej z początkowego scenariusza. Zastosowanie wszystkich trzech kategorii tworzy niewielki zestaw testów o dużej wartości zamiast setek przypadkowych kliknięć:

1. **Czarnoskrzynkowe**: podziel dochód wnioskodawcy, ocenę kredytową i okres kredytowania na partycje (EP); sprawdź dokładne progi, takie jak ocena kredytowa 619/620/621 (BVA); powiąż rodzaj nieruchomości z regułami kwalifikacji wkładu własnego (tabela decyzyjna).
2. **Białoskrzynkowe**: podczas testów jednostkowych uruchom narzędzie do pomiaru pokrycia modułu amortyzacji. Sprawdź, czy wykonano każdą gałąź, w tym obsługę zerowego oprocentowania i korekty rachunku escrow w roku przestępnym.
3. **Oparte na doświadczeniu**: przeprowadź 45-minutową sesję eksploracyjną. Sprawdź odświeżenie przeglądarki w trakcie składania wniosku, wklejanie symboli walut, międzynarodowy przecinek dziesiętny i nieaktualne stawki odsetek z pamięci podręcznej.

Każda warstwa ujawnia usterki pominięte przez pozostałe dwie, zmieniając ograniczony czas testowania w szeroko zakrojone, mierzalne zaufanie.
