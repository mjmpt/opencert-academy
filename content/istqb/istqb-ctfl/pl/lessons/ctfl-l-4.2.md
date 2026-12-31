---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: pl
title: "Partycjonowanie równoważności i analiza wartości brzegowych (2-wartościowa i 3-wartościowa)"
summary: "Dziel dane wejściowe i wyjściowe na rozłączne klasy równoważności, obliczaj pokrycie EP i Each Choice oraz projektuj testy 2-wartościowej i 3-wartościowej analizy wartości brzegowych wraz z obliczeniami pokrycia."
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
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest unit testing framework (Python Docs)"
    checked: '2026-12-30'
    expect:
      - test case
      - test suite
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Błąd o jeden przy minimalnej wartości zamówienia objętej kuponem
Usługa płatności detalicznej przyznaje 10-procentowy rabat lojalnościowy dla całkowitych kwot zamówienia od `$10` do `$50` włącznie. Zamówienia poniżej `$10` nie otrzymują rabatu, a zamówienia powyżej `$50` kwalifikują się do innego poziomu. Programista omyłkowo zapisuje `if total < 50:` zamiast `if total <= 50:`. Szybki test z kwotą `$25` przechodzi, ale każdy klient składający zamówienie dokładnie na `$50` otrzymuje niewłaściwy poziom rabatu. Partycjonowanie równoważności systematycznie grupuje zakresy, a analiza wartości brzegowych skupia się na granicach, gdzie często kryją się błędy o jeden.
:::

## Podstawy partycjonowania równoważności (FL-4.2.1)

**Partycjonowanie równoważności (EP)** dzieli dane na podzbiory zwane **partycjami równoważności**. Przyjmuje się, że obiekt testowania obsługuje każdego członka partycji w ten sam sposób. Jeśli test reprezentatywnej wartości ujawni defekt, powinna go również ujawnić każda inna wartość z tej samej partycji. Testowanie jednej wartości na partycję zapewnia więc szerokie pokrycie przy niewielkiej liczbie powtórzeń.

Partycje mogą opisywać niemal każdy element danych: dane wejściowe i wyjściowe użytkownika, parametry konfiguracji, stany wewnętrzne, przedziały czasowe czy pola API. Mogą być:

- **Ciągłe lub dyskretne** (zakresy temperatur a całkowite ilości)
- **Uporządkowane lub nieuporządkowane** (wieki wyrażone liczbowo a kody metod płatności, takie jak `CARD`, `BANK`, `CASH`)
- **Skończone lub nieskończone** (poprawne kody statusu HTTP a wszystkie liczby całkowite większe niż `100`)

Poprawne partycjonowanie podlega dwóm regułom matematycznym: partycje muszą być **niepuste** i **nie mogą na siebie zachodzić**. Każda wartość z dziedziny należy dokładnie do jednej partycji.

### Partycje poprawne i niepoprawne

- **Partycje poprawne** zawierają wartości, które według specyfikacji oprogramowanie powinno przyjąć i normalnie przetworzyć.
- **Partycje niepoprawne** zawierają wartości, które należy odrzucić, zignorować lub obsłużyć ścieżką błędu, a także wartości, których przetwarzania specyfikacja nie definiuje. Zespoły powinny jawnie uzgodnić definicję poprawności dla każdej funkcji. Jedna organizacja może uznać zero za niepoprawną ilość, a inna za prawidłowe polecenie wyczyszczenia koszyka.

### Przykład EP: całkowita ilość zamówienia (od 1 do 100)

Załóżmy, że API magazynu przyjmuje całkowitą wartość `quantity` z zakresu od `1` do `100` włącznie. Zamówienia od `1` do `10` mają standardową wysyłkę, zamówienia od `11` do `100` wysyłkę hurtową, a wartości spoza zakresu `1..100` są odrzucane.

| Identyfikator partycji | Zakres lub wartości | Poprawność | Oczekiwane zachowanie | Przykładowa wartość reprezentatywna |
|---|---|---|---|---|
| **P1** | `< 1` (np. `0`, `-5`) | Niepoprawna | Zwróć `400 Bad Request` | `0` |
| **P2** | Od `1` do `10` | Poprawna | Przyjmij ze standardową wysyłką | `5` |
| **P3** | Od `11` do `100` | Poprawna | Przyjmij z wysyłką hurtową | `42` |
| **P4** | `> 100` (np. `101`, `500`) | Niepoprawna | Zwróć `400 Bad Request` | `150` |

**Niepoprawne partycje powinny pozostać rozdzielone**. Nie łącz `< 1` i `> 100` w jedną ogólną klasę niepoprawnych danych. Testowanie wyłącznie `0` nie potwierdzi, że istnieje kontrola odrzucająca wartości przekraczające górny limit.

### Pomiar pokrycia EP i Each Choice

W EP każda zidentyfikowana partycja, poprawna i niepoprawna, jest **elementem pokrycia**:

```text
EP Coverage (%) = (Number of exercised partitions / Total number of identified partitions) * 100
```

Jeśli zestaw testów wykonuje `5` i `42` z powyższej tabeli (pokrywając P2 i P3, a pomijając P1 i P4), pokrycie EP wynosi `2 / 4 * 100 = 50%`. **Pokrycie EP na poziomie 100%** wymaga przetestowania co najmniej raz każdej poprawnej i niepoprawnej partycji.

Gdy funkcja ma **wiele niezależnych parametrów**, na przykład `quantity` z 4 partycjami i `region` z 3 partycjami, najprostszym łącznym kryterium jest **pokrycie Each Choice**. Wymaga ono, by każda partycja każdego parametru pojawiła się w co najmniej jednym przypadku testowym. W powyższym przykładzie wystarczą **4 przypadki testowe**, by osiągnąć 100% pokrycia Each Choice (w czwartym powtarza się jedną wartość regionu), zamiast testować wszystkie `4 * 3 = 12` par. Each Choice **nie weryfikuje kombinacji parametrów**. Gdy interakcje niosą ryzyko, zastosuj tabele decyzyjne lub podejście parami.

:::predict Formularz rezerwacji biletów przyjmuje liczbę pasażerów od 1 do 6 włącznie (liczby całkowite) oraz klasę miejsca `Economy`, `Business` lub `First`. Ile **minimalnie** przypadków testowych zapewni 100% pokrycia Each Choice z uwzględnieniem poprawnych i niepoprawnych liczb pasażerów?
Liczba pasażerów ma **3 partycje**: niepoprawną dolną (`< 1`), poprawną (`1..6`) i niepoprawną górną (`> 6`). Klasa miejsca ma **3 poprawne partycje** (oraz 1 niepoprawną, jeśli możliwe są niepoprawne kody). Pomijając niepoprawną klasę miejsca, **3 przypadki testowe** obejmą równolegle wszystkie 3 partycje liczby pasażerów i wszystkie 3 klasy, na przykład `(0, Economy)`, `(3, Business)` i `(8, First)`. W praktyce unikaj łączenia dwóch niepoprawnych danych w jednym przypadku testowym, jeśli pierwsza kontrola może zamaskować drugą.
:::

## Analiza wartości brzegowych (FL-4.2.2)

**Analiza wartości brzegowych (BVA)** skupia dane testowe na krawędziach partycji równoważności. Programiści często mylą operatory relacyjne (`<` zamiast `<=`, `>` zamiast `>=`), popełniają błędy indeksowania o jeden albo całkowicie pomijają kontrolę granicy.

BVA stosuje się **wyłącznie do partycji uporządkowanych**, których elementy mają znaczącą kolejność i dla których każda wartość pośrednia między dwoma członkami partycji również należy do tej partycji. Można stosować BVA do kwot liczbowych, wieku, długości ciągów znaków i dat kalendarzowych, ale **nie** do nieuporządkowanych zbiorów, takich jak kody krajów czy kolory.

### Dwuwartościowa a trójwartościowa BVA

CTFL v4.0 definiuje dwa warianty BVA. Różnią się elementami pokrycia przypisanymi do każdej granicy:

| Cecha | Dwuwartościowa BVA | Trójwartościowa BVA |
|---|---|---|
| **Elementy pokrycia na granicę** | **2 elementy**: sama wartość brzegowa i jej **najbliższy sąsiad** w sąsiedniej partycji | **3 elementy**: wartość brzegowa oraz **obaj** bezpośredni sąsiedzi, po jednym wewnątrz i na zewnątrz |
| **Czy obejmuje elementy niebrzegowe?** | Nie. Każdy element leży bezpośrednio na krawędzi partycji | Tak. Obejmuje wewnętrznego sąsiada każdej granicy |
| **Rygor** | Standardowy, mniejsza liczba testów | Wyższy, wykrywa mutacje relacyjne pomijane przez dwuwartościową BVA |
| **Wzór pokrycia** | `(Exercised 2-value items / Total 2-value items) * 100` | `(Exercised 3-value items / Total 3-value items) * 100` |

### Obliczenie dla zakresu całkowitego `[10, 50]`

Rozważmy próg kodu promocyjnego dla liczb całkowitych. Wartości `< 10` są niepoprawne lub niekwalifikujące się, wartości od `10` do `50` włącznie kwalifikują się, a wartości `> 50` są poza poziomem promocji. Dolna granica poprawnej partycji wynosi `10`, a górna `50`.

Wypiszmy dokładnie każdy element pokrycia:

| Punkt brzegowy | Elementy pokrycia dwuwartościowej BVA | Elementy pokrycia trójwartościowej BVA |
|---|---|---|
| Dolna krawędź (`10`, sąsiednia niepoprawna `9`) | `9`, `10` | `9`, `10`, `11` |
| Górna krawędź (`50`, sąsiednia niepoprawna `51`) | `50`, `51` | `49`, `50`, `51` |
| **Łączna liczba unikatowych elementów pokrycia** | **4 elementy**: `{9, 10, 50, 51}` | **6 elementów**: `{9, 10, 11, 49, 50, 51}` |

Obliczmy przykładowe wyniki pokrycia:

- Załóżmy, że zestaw testów wykonuje `{10, 25, 50}`.
  - W **dwuwartościowej BVA** wykonano elementy `{10, 50}` (`25` nie jest elementem brzegowym). Pokrycie = `2 / 4 * 100 = 50%`.
  - W **trójwartościowej BVA** wykonano elementy `{10, 50}` (`25` nie jest granicą ani sąsiadem). Pokrycie = `2 / 6 * 100 = 33.3%`.
- Załóżmy, że zestaw testów wykonuje `{9, 10, 50, 51}`.
  - W **dwuwartościowej BVA** pokrycie wynosi `4 / 4 * 100 = 100%`.
  - W **trójwartościowej BVA** pokrycie wynosi `4 / 6 * 100 = 66.7%` (brakuje `11` i `49`).

### Dlaczego trójwartościowa BVA wykrywa błędy pomijane przez dwuwartościową BVA

Załóżmy, że specyfikacja mówi: *"Przyznaj kupon, gdy `amount <= 10`."*

Programista omyłkowo zapisuje `if amount == 10:` zamiast `if amount <= 10:`.

- **Dwuwartościowa BVA** wybiera `10` (granicę warunku `<= 10`) oraz `11` (najbliższego sąsiada w `> 10`).
  - Wejście `10`: oczekiwane przyznanie, rzeczywiste przyznanie (PASS).
  - Wejście `11`: oczekiwane odrzucenie, rzeczywiste odrzucenie (PASS).
  - Defekt **pozostaje niewykryty**.
- **Trójwartościowa BVA** wybiera `9`, `10` i `11`.
  - Wejście `9`: oczekiwane przyznanie, rzeczywiste **odrzucenie** (FAIL: defekt wykryty od razu).

Zapamiętaj ten przypadek: gdy niewłaściwy operator zmienia test zakresu w test równości (lub przesuwa granicę o dwa), dwuwartościowa BVA może przejść bez wykrycia, podczas gdy trójwartościowa BVA sprawdzi wewnętrznego sąsiada.

:::warning Uwzględnij precyzję danych przy wyznaczaniu sąsiadów
"Najbliższy sąsiad" zależy od **przyrostu typu danych**. Dla całkowitych dolarów sąsiadem poniżej `10` jest `9`. Dla waluty zaokrąglanej do dwóch miejsc po przecinku najbliższym sąsiadem poniżej `10.00` jest `9.99`, a nie `9.00`. Przed wyborem wartości brzegowych zawsze sprawdzaj typ i precyzję danych w specyfikacji.
:::

## Interaktywne laboratorium Python: generowanie zbiorów BVA

Popraw poniższe funkcje `bva_2(low, high)` i `bva_3(low, high)`, tak aby zwracały dokładne listy elementów pokrycia dla dwuwartościowej i trójwartościowej BVA zamkniętej całkowitej partycji `[10, 50]`. Kliknij **Run & Check**, aby sprawdzić kod w przeglądarce.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "Generowanie elementów pokrycia BVA 2-wartościowej i 3-wartościowej",
  "prompt": "Popraw bva_2 i bva_3 tak, aby dla zamkniętego zakresu całkowitego [10, 50] zwracały posortowane elementy 2-wartościowe [9, 10, 50, 51] oraz 3-wartościowe [9, 10, 11, 49, 50, 51].",
  "trademark": "ISTQB jest zarejestrowanym znakiem towarowym International Software Testing Qualifications Board. OpenCert Academy jest niezależną organizacją, niepowiązaną z ISTQB ani przez ISTQB niezatwierdzoną.",
  "hint": "bva_2 zwraca [low-1, low, high, high+1]. bva_3 dodaje wewnętrznych sąsiadów low+1 i high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Zastąp oba komentarze TODO i zwróć pełne listy wartości brzegowych."
    }
  ],
  "tests": [
    {
      "name": "Wyświetla dokładne listy BVA 2-wartościowej i 3-wartościowej",
      "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]",
      "okMsg": "Zbiory BVA 2-wartościowy (4 elementy) i 3-wartościowy (6 elementów) pasują do [10, 50].",
      "failMsg": "Oczekiwane wyjście:\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"
    },
    {
      "name": "Oblicza dynamicznie wewnętrznych sąsiadów",
      "mustMatch": "low\\s*\\+\\s*1",
      "failMsg": "Użyj low+1 i high-1 wewnątrz bva_3 zamiast wpisywać liczby na stałe."
    },
    {
      "name": "Nie zawiera zakodowanej na stałe listy wynikowej",
      "mustNotMatch": "\\[9,\\s*10,\\s*11",
      "failMsg": "Wyznaczaj listy z parametrów low i high, zamiast wpisywać wartości dosłownie."
    }
  ]
}
```

## Unikanie podwójnego liczenia wspólnych granic

Gdy dwie **poprawne** partycje całkowite stykają się bezpośrednio, na przykład `P1 = 1..10` i `P2 = 11..20`, ich wartości brzegowe nakładają się w trójwartościowej BVA:

- Maksimum P1 (`10`) generuje `{9, 10, 11}` w trójwartościowej BVA.
- Minimum P2 (`11`) generuje `{10, 11, 12}` w trójwartościowej BVA.
- **Unikatowy** zbiór elementów pokrycia na styku to `{9, 10, 11, 12}` (4 unikatowe wartości, nie 6).

Zawsze usuwaj powtórzenia wartości brzegowych przed obliczeniem mianownika procentu pokrycia BVA, ponieważ każda wartość w przestrzeni wejściowej jest liczona raz jako odrębny element pokrycia.

:::exam-lens Szybkie kontrole obliczeń dla CTFL v4.0 FL-4.2.1 i FL-4.2.2
- Przy pytaniach o pokrycie EP licz **wszystkie** partycje poprawne i niepoprawne. Sprawdź, czy podane wartości należą do tej samej partycji; duplikaty liczą się tylko raz.
- Sprawdź, czy dane są **uporządkowane**: BVA nie stosuje się do kolorów, nazw systemów operacyjnych ani metod płatności.
- Dla **dwuwartościowej** i **trójwartościowej BVA** sprawdź, o którą metodę pyta treść. Defekt `if x == 10` wymaga sprawdzenia wewnętrznego sąsiada (`9`).
- Zawsze sprawdź **precyzję** (`1` dla liczb całkowitych, `0.01` dla centów, `0.1` dla dziesiątych części) przed obliczeniem sąsiednich wartości.
:::
