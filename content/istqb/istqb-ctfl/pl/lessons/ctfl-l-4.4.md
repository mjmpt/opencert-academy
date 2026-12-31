---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: pl
title: "Techniki testowania oparte na doświadczeniu: zgadywanie błędów, testowanie eksploracyjne i listy kontrolne"
summary: "Rozróżniaj zgadywanie błędów i ataki na błędy, prowadź ustrukturyzowane sesyjne testowanie eksploracyjne za pomocą zakresów i omówień oraz projektuj zwięzłe, wartościowe listy kontrolne uzupełniające formalne testowanie czarnoskrzynkowe i białoskrzynkowe."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - defect
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - penetration testing
      - security
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Błąd, którego nie wymieniała żadna specyfikacja
Narzędzie do przesyłania dokumentów przechodzi wszystkie testy partycjonowania równoważności, wartości brzegowych i gałęzi jednostkowych. Kilka minut po uruchomieniu wersji beta doświadczony inżynier QA przeciąga do pola plik PDF o zerowej długości nazwany `Q4 report (final)%.pdf`, traci połączenie Wi-Fi w trakcie przesyłania, a potem łączy się ponownie. Pasek postępu zawiesza się na 99%, a folder roboczy użytkownika zostaje zablokowany. Formalne specyfikacje rzadko wymieniają niestabilne sieci mobilne lub nazwy plików z kodowaniem procentowym. Techniki oparte na doświadczeniu uwzględniają takie przypadki celowo.
:::

## Przegląd technik opartych na doświadczeniu

**Techniki testowania oparte na doświadczeniu** wykorzystują wiedzę dziedzinową testera, intuicję, znajomość wcześniejszych defektów i umiejętności badawcze do projektowania oraz wykonywania testów. Nie zastępują technik czarnoskrzynkowych ani białoskrzynkowych. **Uzupełniają** je, ujawniając nieoczekiwane tryby awarii pomijane przez modele systematyczne i kontrole struktury kodu.

| Technika | Główny mechanizm | Poziom struktury | Główna zaleta | Główne ograniczenie |
|---|---|---|---|---|
| **Zgadywanie błędów** | Przewidywanie prawdopodobnych pomyłek i tworzenie ukierunkowanych **ataków na błędy** | Niski (lub oparty na listach taksonomii błędów) | Szybko trafia w typowe pułapki programistyczne i wcześniejsze grupy usterek | Silnie zależy od pamięci testera o wcześniejszych awariach |
| **Testowanie eksploracyjne** | **Jednoczesne** projektowanie, wykonywanie i ocena testów podczas poznawania systemu | Niski do umiarkowanego (wyższy w przypadku sesji z zakresem) | Przydatne przy skąpej specyfikacji, szybkich zmianach i napiętych terminach | Trudniejsze do identycznego powtórzenia, zależy od umiejętności testera |
| **Testowanie oparte na listach kontrolnych** | Przechodzenie przez wybraną listę warunków lub pytań opartych na doświadczeniu | Umiarkowany | Powtarzalne wytyczne bez powolnych, szczegółowych skryptów | Ryzyko nieaktualności, nadmiernego rozrostu lub niespójnej głębokości przy zbyt ogólnych punktach |

## Zgadywanie błędów i ataki na błędy (FL-4.4.1)

**Zgadywanie błędów** przewiduje, gdzie najprawdopodobniej pojawią się pomyłki, defekty i awarie. Opiera się na trzech głównych źródłach wiedzy:

1. **Wcześniejszym działaniu aplikacji** (obszary z powracającymi regresjami lub delikatne starsze moduły).
2. **Typowych pomyłkach programistów** (pętle z błędem o jeden, odwołania do null, założenia dotyczące stref czasowych, brak kontroli autoryzacji).
3. **Awariach obserwowanych w podobnych aplikacjach** (incydenty branżowe, zachowanie przeglądarek, ponowienia webhooków płatniczych, wyścigi przy równoczesnym zapisie).

### Typowe kategorie ataków na błędy

Sylabus CTFL v4.0 wyróżnia sześć powtarzających się kategorii, w których testy oparte na zgadywaniu błędów często ujawniają defekty:

| Kategoria | Typowe przypadki do sprawdzenia |
|---|---|
| **Dane wejściowe** | Niepoprawne odrzucenie prawidłowych danych, pusty ciąg, brak wymaganego parametru, nieoczekiwany Unicode lub emoji, spacje na początku lub końcu |
| **Dane wyjściowe** | Obcięte zaokrąglenie dziesiętne, błędne kodowanie znaków, nieprawidłowy format daty zależny od regionu, nieaktualne podsumowanie z pamięci podręcznej |
| **Logika** | Brak `else` lub przypadku domyślnego, odwrócony warunek logiczny, niewłaściwy operator (`&&` zamiast `||`), pominięta kontrola stanu |
| **Obliczenia** | Dzielenie przez zero, przepełnienie liczby całkowitej, dryf precyzji zmiennoprzecinkowej (`0.1 + 0.2`), niewłaściwy składnik wzoru podatkowego |
| **Interfejsy** | Niezgodna liczba lub typ parametrów, zamienione argumenty, wygasły token API, niewłaściwa obsługa ponowień HTTP `429` lub limitu czasu |
| **Dane** | Niezainicjowana wartość domyślna, zduplikowany klucz główny, osierocony klucz obcy, uszkodzona migracja z null na zero |

### Ustrukturyzowane zgadywanie błędów z użyciem ataków

**Ataki na błędy** zmieniają intuicyjne próby w praktykę, którą można powtarzać. Testerzy tworzą lub przyjmują pisemną **listę prawdopodobnych pomyłek, defektów i awarii**, zbudowaną na podstawie:

- Własnego doświadczenia testowego i doświadczenia zespołu
- Historycznych rejestrów defektów oraz analiz powdrożeniowych incydentów produkcyjnych
- Publicznej wiedzy o typowych awariach, na przykład wzorców bezpieczeństwa OWASP przy testach penetracyjnych i przeglądach zabezpieczeń

Dla każdej pozycji listy tester projektuje ukierunkowane przypadki, które mają wywołać konkretną pomyłkę lub ujawnić odpowiadającą jej awarię. Na przykład atak na błędy dla selektora dat systematycznie sprawdza 29 lutego w latach przestępnych i zwykłych, luki przy wiosennym przejściu na czas letni oraz zmianę dnia o północy UTC.

:::predict Zespół stale wykrywa błędy produkcyjne powodowane nieaktualną pamięcią podręczną przeglądarki po wdrożeniach. Jak zamienić tę historię w atak na błędy?
Dodaj do listy konkretny atak dotyczący unieważniania pamięci podręcznej, na przykład: *"Otwórz aplikację przed wdrożeniem, wprowadź zmianę formatu danych API, a następnie wyślij formularz bez wymuszenia odświeżenia strony"*. Każde większe wydanie jawnie wykonuje ten atak, zmieniając wcześniejsze doświadczenia w ustrukturyzowane zapobieganie problemom.
:::

## Testowanie eksploracyjne i testowanie sesyjne (FL-4.4.2)

Podczas **testowania eksploracyjnego** tester **jednocześnie projektuje, wykonuje i ocenia testy**, aktywnie poznając zachowanie oprogramowania. Zamiast korzystać z niezmiennego skryptu krok po kroku, każda obserwacja wpływa na następny eksperyment. Tester może przesłać duży plik CSV, zauważyć powolny wskaźnik podglądu i od razu sprawdzić anulowanie w trakcie przesyłania albo otwarcie drugiej karty przeglądarki dla tego samego rekordu.

Testowanie eksploracyjne jest najbardziej wartościowe, gdy:

- Specyfikacje są **nieobecne, niekompletne lub szybko się zmieniają**
- Testowanie odbywa się pod **dużą presją czasu**
- Zespół chce **uzupełnić formalny zestaw skryptów** świeżym badaniem wykonywanym przez człowieka

Skuteczność w dużym stopniu zależy od **doświadczonych testerów**, którzy łączą wiedzę dziedzinową z analitycznym myśleniem, ciekawością i kreatywnością. Testerzy często wykorzystują formalne techniki w trakcie eksploracji, na przykład zauważają pole całkowite i od razu sprawdzają jego wartości brzegowe.

### Ustrukturyzowane badanie w testowaniu sesyjnym

Nieskrępowana eksploracja może stracić kierunek lub utrudnić interesariuszom ocenę zakresu wykonanych testów. **Testowanie sesyjne** zapewnia lekką strukturę bez ograniczania zdolności adaptacji:

1. **Zakres testów**: zwięzła deklaracja misji określająca jasne **cele testowania** (traktowane jako ogólne warunki testowe).
2. **Ograniczenie czasowe**: ustalony czas, zwykle od 45 do 90 minut, zapewniający nieprzerwane skupienie.
3. **Arkusz sesji testowej**: krótkie notatki o sprawdzonych krokach, wykonanych elementach pokrycia, otwartych pytaniach, znalezionych defektach i podziale czasu.
4. **Omówienie**: krótka rozmowa po sesji, podczas której tester przekazuje interesariuszom, na przykład programistom lub właścicielowi produktu, ustalenia, ryzyka i pomysły na dalsze działania.

| Element zakresu | Konkretny przykład (moduł kuponów przy kasie) |
|---|---|
| **Cel / zakres** | Pole kodu promocyjnego i ponowne obliczanie sumy koszyka w mobilnej witrynie |
| **Zasoby / narzędzia** | Dwa konta testowe (gość, członek programu), wygasłe, prawidłowe i łączone kody, ograniczanie przepustowości sieci |
| **Misja / cel** | Znajdź błędy zaokrągleń, problemy podwójnego wysłania i niejasne komunikaty odmowy przy dodawaniu lub usuwaniu kodów promocyjnych |
| **Ograniczenie czasu** | 60 minut (oraz 10 minut omówienia z programistą płatności) |

Testowanie sesyjne zapewnia kierownikom przejrzysty raport postępu, a doświadczonym testerom pozwala badać anomalie od razu po ich zauważeniu.

:::warning Nie myl testowania eksploracyjnego z przypadkowym klikaniem
Przypadkowe klikanie nie ma zakresu, pętli uczenia się, notatek ani omówienia. Skuteczne **testowanie eksploracyjne** to zdyscyplinowane badanie oparte na hipotezach, kierowane jasnym celem i zapisanymi odkryciami.
:::

## Testowanie oparte na listach kontrolnych (FL-4.4.3)

W **testowaniu opartym na listach kontrolnych** testerzy projektują, przygotowują i wykonują testy obejmujące **warunki testowe wybrane z listy kontrolnej**. Listy kontrolne zbierają zdobytą wiedzę o potrzebach użytkowników, częstych usterkach i heurystykach jakości mających zastosowanie do podobnych funkcji, na przykład heurystykach użyteczności lub kontroli dostępności.

Listy kontrolne wspierają testowanie **funkcjonalne** i **niefunkcjonalne**:

- **Lista kontrolna walidacji formularzy**: *"Czy usunięcie białych znaków zachowuje poprawne dane? Czy komunikaty o błędach są dostępne z klawiatury?"*
- **Lista kontrolna bezpieczeństwa wydania**: *"Czy każdy uwierzytelniony punkt końcowy zwraca `403`, gdy użytkownik próbuje uzyskać dostęp do identyfikatora zasobu innego dzierżawcy?"*
- **Lista kontrolna użyteczności**: *"Czy interfejs pokazuje jasne kroki odzyskiwania po niepowodzeniu destrukcyjnego działania?"*

### Zasady tworzenia skutecznych list kontrolnych

Dobrze przygotowane listy kontrolne wymagają dyscypliny redakcyjnej:

- **Formułuj punkty jako bezpośrednie pytania**, które można sprawdzić niezależnie i jednoznacznie. Unikaj ogólnych przypomnień, takich jak *"Przetestuj bezpieczeństwo"*.
- **Wyklucz kontrole automatyczne**: nie zajmuj uwagi testerów regułami, które linters CI lub testy automatyczne niezawodnie egzekwują.
- **Wyklucz kryteria wejścia i wyjścia**: warunki gotowości umieszczaj w planach testów, nie na listach warunków testowych.
- **Pisz zwięźle i aktualizuj**: usuwaj pozycje, które przestają wykrywać defekty, gdy zespół utrwali daną praktykę. Dodawaj punkty dotyczące nowo wykrytych defektów o wysokiej wadze.
- **Unikaj rozrostu listy**: zbyt długa lista powoduje zmęczenie i pobieżne sprawdzanie. Dziel ją według obszaru funkcji lub poziomu ryzyka.

### Równowaga między zmiennością a powtarzalnością

Gdy nie ma szczegółowych przypadków testowych w formie skryptów, listy kontrolne zapewniają praktyczne wskazówki i podstawową spójność między testerami. Jednak **listy wysokiego poziomu pozostawiają pole do interpretacji**: dwie osoby realizujące ten sam punkt (*"Sprawdź zachowanie pustego widoku"*) mogą użyć innych danych i przepływów użytkownika.

- **Zaleta**: większa różnorodność eksploracji często daje zespołowi **szersze łączne pokrycie defektów**.
- **Wada**: **mniejsza powtarzalność** i słabsza możliwość porównywania identycznych kroków między cyklami wydawniczymi.

Jeśli przepisy lub audyt wymagają za każdym razem identycznego wykonania krok po kroku, uzupełnij listy kontrolne formalnymi przypadkami testowymi w formie skryptów.

:::exam-lens Rozpoznawanie technik opartych na doświadczeniu w CTFL v4.0 FL-4.4
- **Jednoczesne projektowanie, wykonywanie i ocenianie** oznacza **testowanie eksploracyjne**.
- **Ograniczenie czasu, zakres testów, arkusz sesji i omówienie** oznaczają **testowanie sesyjne**.
- **Przewidywanie typowych pomyłek i defektów oraz wybrane listy błędów** oznaczają **zgadywanie błędów / ataki na błędy**.
- **Bezpośrednie pytania możliwe do sprawdzenia, regularne porządkowanie, brak kontroli automatycznych i kryteriów wejścia lub wyjścia, większa zmienność pokrycia** oznaczają **testowanie oparte na listach kontrolnych**.
- Pamiętaj: żadna z tych technik nie zastępuje testowania czarnoskrzynkowego ani białoskrzynkowego w kontekstach regulowanych. Uzupełniają formalne podejścia i są przydatne, gdy specyfikacje są niekompletne lub harmonogram napięty.
:::
