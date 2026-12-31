---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: pl
title: "Podejścia do testowania oparte na współpracy: historyjki użytkownika, kryteria akceptacji i ATDD"
summary: "Przejście od wykrywania do zapobiegania defektom przez wspólne pisanie historyjek użytkownika (3C i INVEST), rozróżnianie kryteriów akceptacji opartych na scenariuszach i regułach oraz wyprowadzanie pozytywnych, negatywnych i niefunkcjonalnych przypadków ATDD przed programowaniem."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect: [working software, customer collaboration]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: [Product Backlog, Definition of Done, Scrum Team]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [traceability, requirements]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Trzy role i dwa znaczenia „natychmiastowego zwrotu”
Właściciel produktu prosi o *„natychmiastowe zwroty za anulowane zamówienia”*. Programiści rozumieją to jako asynchroniczny webhook zwrotu wysyłany w ciągu pięciu minut. Testerzy zakładają, że środki muszą pojawić się synchronicznie, zanim zniknie animacja przycisku, a obsługa klienta oczekuje także zwrotów częściowych. Pisanie testów dopiero *po* programowaniu gwarantuje dodatkową pracę. Wspólne spotkanie przedstawicieli biznesu, programowania i testowania *przed* implementacją wyjaśnia reguły i przekształca wspólne przykłady w testy wykonywalne.
:::

## Zapobieganie defektom przez współpracę

Testowanie czarnoskrzynkowe, białoskrzynkowe i oparte na doświadczeniu skupia się przede wszystkim na **wykrywaniu defektów**, gdy istnieje już specyfikacja lub kompilacja. **Podejścia do testowania oparte na współpracy** dodają jeszcze silniejsze narzędzie: **zapobieganie defektom**. Wczesne połączenie przedstawicieli biznesu, programistów i testerów w celu doprecyzowania wymagań oraz wspólnego zapisywania konkretnych przykładów usuwa niejednoznaczność, zanim powstanie błędny kod.

Zmiana ta wynika bezpośrednio z zasad Agile, takich jak **współpraca z klientem**, oraz ze wspólnej odpowiedzialności **Scrum Team** za **Product Backlog**. Nie eliminuje potrzeby późniejszego testowania. Zmniejsza liczbę nieporozumień, które inaczej zostałyby wykryte dopiero po implementacji i wymagały kosztownych poprawek.

## Wspólne tworzenie historyjek użytkownika (FL-4.5.1)

**Historyjka użytkownika** opisuje odrębną funkcję wartościową dla użytkownika lub nabywcy systemu. Powszechny szablon obejmuje **kto**, **co** i **dlaczego**:

> *„Jako [rola] chcę [cel/funkcję], aby [wynikająca wartość biznesowa dla tej roli]”.*

Na przykład: *„Jako powracający klient chcę samodzielnie anulować niewysłane zamówienie, aby poprawiać błędy zakupowe bez czekania na pomoc techniczną”.* Szablon pomaga opisać cel i wartość. Sam w sobie nie określa wszystkich reguł, wyjątków ani warunków akceptacji. Zespół doprecyzowuje je w rozmowie.

### Trzy C każdej historyjki użytkownika

**3C** Rona Jeffriesa przypominają zespołom, że zapisane zgłoszenie nigdy nie stanowi całego wymagania:

| C | Znaczenie | Praktyczny artefakt lub działanie |
|---|---|---|
| **Card (karta)** | Zwięzły nośnik opisujący historyjkę | Karta indeksowa, karteczka samoprzylepna lub element Product Backlog w systemie śledzenia |
| **Conversation (rozmowa)** | Bieżący dialog objaśniający rzeczywisty sposób użycia oprogramowania | Doprecyzowanie backlogu, mapowanie przykładów, burza mózgów, mapa myśli, ustnie lub w dokumencie |
| **Confirmation (potwierdzenie)** | Konkretne warunki dowodzące ukończenia historyjki | **Kryteria akceptacji** używane do walidacji i testów akceptacyjnych |

Wspólne pisanie historyjek często wykorzystuje **burzę mózgów** i **mapowanie myśli**. Zestawienie **trzech perspektyw**, nazywane „Three Amigos”, obejmuje **biznes**, **programowanie** i **testowanie**. Biznes wyjaśnia wartość, programiści oceniają wykonalność i ograniczenia, a testerzy wskazują brakujące ścieżki negatywne oraz luki w testowalności. Celem jest wspólny model tego, co system ma robić, zanim poszczególne role zaczną opierać się na różnych założeniach.

### Kryteria jakości INVEST

Dobre historyjki użytkownika spełniają kryteria akronimu **INVEST** (Bill Wake):

| Litera | Właściwość | Praktyczne pytanie podczas doprecyzowania |
|---|---|---|
| **I** | **Independent (niezależna)** | Czy można ją zbudować i wydać bez czekania na inną, nierozpoczętą historyjkę? |
| **N** | **Negotiable (negocjowalna)** | Czy opisuje wynik, nie przesądzając przedwcześnie szczegółów interfejsu ani kodu? |
| **V** | **Valuable (wartościowa)** | Czy przynosi wyraźną korzyść użytkownikowi końcowemu lub nabywcy? |
| **E** | **Estimable (możliwa do oszacowania)** | Czy zespół rozumie zakres na tyle, by oszacować nakład pracy? |
| **S** | **Small (mała)** | Czy jest na tyle ograniczona, by ukończyć ją w jednej iteracji? |
| **T** | **Testable (testowalna)** | Czy interesariusze potrafią jasno opisać, jak sprawdzić wynik pozytywny i negatywny? |

Właściwość **Testable** zawiera ważny sygnał ostrzegawczy. Jeśli interesariusze nie potrafią opisać testu historyjki, zwykle jest ona **niejasna**, **nie wskazuje rzeczywistej wartości dla użytkownika** albo interesariusze potrzebują pomocy w zapisaniu konkretnych kontroli. Testowalność nie oznacza, że testy już istnieją. Oznacza, że można określić obserwowalne warunki powodzenia i niepowodzenia.

:::predict Element Product Backlog brzmi: „Ulepszyć buforowanie bazy danych, aby zwiększyć skalowalność”. Które właściwości INVEST są najsłabsze?
Nie spełnia **Valuable**, ponieważ nie wskazuje korzyści dla użytkownika ani biznesu, oraz **Testable**, ponieważ „zwiększyć skalowalność” nie określa mierzalnego progu wyniku pozytywnego. Może też nie spełniać **Small** i **Estimable**, dopóki zakres nie zostanie zawężony do konkretnego celu opóźnienia lub przepustowości.
:::

## Formaty kryteriów akceptacji (FL-4.5.2)

**Kryteria akceptacji** definiują dokładne warunki, które implementacja historyjki użytkownika musi spełnić, aby interesariusze ją zaakceptowali. W testowaniu są **warunkami testowymi** wyprowadzonymi z etapu **Conversation**.

Kryteria akceptacji mają pięć konkretnych zastosowań:

1. **Określają zakres**: wyjaśniają, co należy do historyjki, a co powinno trafić do późniejszego zgłoszenia.
2. **Budują zgodę interesariuszy**: uzgadniają jeden jednoznaczny cel biznesu, programistów i testerów.
3. **Obejmują scenariusze pozytywne i negatywne**: opisują oczekiwaną ścieżkę poprawną, obsługę błędów i reguły odrzucania.
4. **Ukierunkowują testy akceptacyjne**: stanowią bezpośrednią podstawę testów akceptacyjnych historyjki i ATDD.
5. **Ułatwiają planowanie i szacowanie**: ujawniają ukrytą złożoność przed zobowiązaniem się zespołu do pracy w sprincie.

### Formaty zorientowane na scenariusze i reguły

Zespoły zwykle zapisują kryteria akceptacji w jednym z dwóch standardowych stylów. Można też użyć innego formatu, o ile pozostaje jasny i jednoznaczny:

| Format | Struktura | Najlepsze zastosowanie | Przykład: samodzielne anulowanie zamówienia |
|---|---|---|---|
| **Zorientowany na scenariusze** (np. Given/When/Then z BDD) | `Given` [warunek wstępny/kontekst], `When` [działanie/zdarzenie], `Then` [oczekiwany wynik] | Przepływy użytkownika, zachowanie zależne od stanu, wykonywalna automatyzacja BDD | **Given** zamówienie ma status `Paid` i nie zostało wysłane, **When** klient klika `Cancel order`, **Then** status zmienia się na `Cancelled`, a pełny zwrot zostaje zlecony |
| **Zorientowany na reguły** (lista punktowana lub tabela wejście-wyjście) | Reguły weryfikacji albo zwięzła macierz warunku i wyniku | Reguły walidacji, formuły biznesowe, tabele parametrów i reguły obejmujące wiele pól | Anulować można tylko zamówienia ze statusem `Draft` lub `Paid`; zamówienia `Shipped` lub `Delivered` zwracają komunikat kierujący użytkownika do zwrotów |

Zespoły często łączą oba formaty w jednej historyjce: zwięzła lista reguł określa granice polityki, a dwa lub trzy scenariusze Given/When/Then opisują kluczowe przepływy od początku do końca. Scenariusze są przydatne, gdy wynik zależy od kontekstu lub wcześniejszego stanu. Reguły są wygodne, gdy trzeba sprawdzić wiele warunków albo wartości wejściowych. Żaden format nie jest automatycznie lepszy. Wybór powinien ułatwiać wspólne zrozumienie i późniejszą weryfikację.

## Acceptance Test-Driven Development (ATDD) (FL-4.5.3)

**ATDD** to praktyka współpracy typu **test-first**, w której członkowie zespołu reprezentujący różne perspektywy (klientów/biznesu, programistów i testerów) tworzą przypadki testowe akceptacji **przed implementacją historyjki użytkownika**. Przykłady pomagają ustalić oczekiwane zachowanie, a później mogą stać się wykonywalnymi testami i żywą dokumentacją.

### Przebieg ATDD krok po kroku

1. **Warsztat specyfikacyjny**: biznes, programiści i testerzy wspólnie analizują historyjkę oraz piszą albo doprecyzowują kryteria akceptacji. Brakujące reguły, sprzeczności i niejasne sformułowania rozstrzyga się podczas rozmowy.
2. **Tworzenie przypadków testowych (przykładów)**: cały zespół albo sam tester przekształca kryteria w konkretne przypadki. W ATDD przykład i test są często tym samym artefaktem. Techniki takie jak klasy równoważności, analiza wartości brzegowych, tabele decyzyjne, przejścia stanów i zgadywanie błędów pomagają dobrać reprezentatywne wartości bez niepotrzebnego rozrostu zestawu.
3. **Strategiczne uporządkowanie przypadków**:
   - Zacznij od przypadków **pozytywnych**, które potwierdzają zwykłe działanie poprawnej ścieżki.
   - Dodaj przypadki **negatywne**, sprawdzające odrzucenia, nieprawidłowe stany, uprawnienia i błędy na granicach.
   - Uwzględnij odpowiednie kontrole jakości **niefunkcjonalnej**, na przykład limity czasu odpowiedzi, dostępność lub reguły użyteczności.
4. **Ograniczenie zakresu i usunięcie powtórzeń**: zapisuj testy w języku zrozumiałym dla wszystkich interesariuszy, z warunkami wstępnymi, danymi wejściowymi i warunkami końcowymi. Każda cecha historyjki powinna być objęta testami, **żaden test nie może wykraczać poza zakres historyjki** i **żadne dwa testy nie powinny redundantnie sprawdzać dokładnie tej samej cechy**.
5. **Implementacja i automatyzacja**: gdy testy zapisano w formacie frameworka automatyzacji, na przykład Gherkin/Cucumber albo specyfikacji tabelarycznej, programiści tworzą kod produkcyjny i elementy automatyzacji. Testy akceptacyjne stają się **wykonywalnymi wymaganiami**, które utrzymują aktualną śledzalność między regułami biznesowymi a działającym oprogramowaniem.

### Opracowany przykład ATDD: realizacja kuponu w sklepie internetowym

**Historyjka użytkownika**: *„Jako zalogowany klient chcę zastosować procentowy kod promocyjny podczas realizacji zamówienia, aby otrzymać należny rabat od wartości produktów”.*

**Kryteria akceptacji zorientowane na reguły**:
- Aktywne kody zmniejszają wartość produktów, bez kosztu dostawy, dla koszyków o wartości co najmniej `$50.00`.
- Wygasłe kody i koszyki poniżej `$50.00` są odrzucane z jasnym uzasadnieniem, a kwoty pozostają bez zmian.
- Do zamówienia można zastosować tylko jeden kod promocyjny.
- Przy normalnym obciążeniu walidacja odpowiada w ciągu 500 ms.

**Wyprowadzone przypadki ATDD (kolejno: pozytywne, negatywne, niefunkcjonalne)**:

| ID | Typ | Zastosowana technika | Given (warunek wstępny) | When (dane wejściowe/działanie) | Then (warunek końcowy/oczekiwany wynik) |
|---|---|---|---|---|---|
| **AT-1** | Pozytywny | EP (poprawne) | Zalogowany użytkownik, suma `$100.00`, aktywny kod 10% `SAVE10` | Zastosowanie `SAVE10` | Pokazany rabat `$10.00`; suma zmienia się na `$90.00`; dostawa bez zmian |
| **AT-2** | Pozytywny (brzegowy) | 2-wartościowa BVA | Zalogowany użytkownik, suma dokładnie `$50.00`, aktywny `SAVE10` | Zastosowanie `SAVE10` | Pokazany rabat `$5.00`; suma zmienia się na `$45.00` |
| **AT-3** | Negatywny | 2-wartościowa BVA | Zalogowany użytkownik, suma `$49.99`, aktywny `SAVE10` | Zastosowanie `SAVE10` | Odrzucenie z komunikatem o minimalnym zakupie; suma pozostaje `$49.99` |
| **AT-4** | Negatywny | EP (niepoprawne) | Zalogowany użytkownik, suma `$100.00`, wygasły kod `OLD20` | Zastosowanie `OLD20` | Odrzucenie z komunikatem o wygaśnięciu; rabat pozostaje `$0.00` |
| **AT-5** | Negatywny | Reguła/zgadywanie błędów | Zalogowany użytkownik, koszyk `$100.00`, zastosowany `SAVE10` | Próba zastosowania drugiego kodu `BONUS5` | Odrzucenie lub prośba o potwierdzenie zastąpienia; rabaty nigdy się nie sumują |
| **AT-6** | Niefunkcjonalny | Test wydajności | Zalogowany użytkownik, koszyk `$100.00`, aktywny `SAVE10` | Wysłanie kodu promocyjnego | Odpowiedź z rabatem wyświetla się w ciągu `500 ms` |

Przykład spełnia zasady ATDD: interesariusze mogą odczytać każdy wiersz, a precyzyjna granica czarnoskrzynkowa (`$50.00` wobec `$49.99`) pozwala uniknąć błędu o jeden cent jeszcze przed programowaniem. Żaden test nie powiela innej reguły i żaden nie wychodzi poza zakres historyjki o kuponie. Na przykład zwroty kart podarunkowych należą do osobnej historyjki.

:::warning Nie zamieniaj warsztatu ATDD w rozbudowany skrypt klikania po interfejsie
Zapisuj testy akceptacji wokół **zachowania biznesowego**: warunków wstępnych, danych wejściowych i oczekiwanych warunków końcowych. Unikaj kruchych selektorów CSS i współrzędnych pikseli. Powiązanie wykonywalnych wymagań z detalami układu interfejsu powoduje kosztowne poprawki za każdym razem, gdy przesunie się przycisk.
:::

:::exam-lens Pułapki egzaminu CTFL v4.0 w rozdziale 4.5
- **Zapobieganie defektom a ich wykrywanie**: podejścia oparte na współpracy zapobiegają defektom dzięki wspólnemu rozumieniu, w odróżnieniu od technik skupionych wyłącznie na wykrywaniu.
- **3C**: **Card**, **Conversation**, **Confirmation**. Kryteria akceptacji stanowią **Confirmation**.
- **INVEST**: **Independent, Negotiable, Valuable, Estimable, Small, Testable**.
- **Formaty kryteriów akceptacji**: zorientowane na scenariusze (`Given/When/Then`) oraz na reguły (lista punktowana lub tabela wejście-wyjście).
- **Kolejność i higiena ATDD**: najpierw warsztat specyfikacyjny, następnie testy **pozytywne**, **negatywne** i **niefunkcjonalne**. Bez duplikatów i poza zakresem historyjki.
:::
