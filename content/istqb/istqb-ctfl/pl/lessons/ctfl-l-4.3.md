---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: pl
title: "Testowanie białoskrzynkowe: pokrycie instrukcji, pokrycie gałęzi i wartość praktyczna"
summary: "Wyjaśnij testowanie instrukcji i gałęzi na podstawie grafów przepływu sterowania, pokaż, dlaczego 100% pokrycia gałęzi gwarantuje 100% pokrycia instrukcji, ale nie odwrotnie, oceń zalety i martwe punkty testowania białoskrzynkowego oraz przećwicz pełne pokrycie gałęzi w Pythonie."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect:
      - branch coverage
      - statement
      - exit
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect:
      - code coverage
      - branch coverage
      - coverage.py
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

:::brief Panel rozliczeniowy z zielonym pokryciem 100% tuż przed awarią podatkową
Zespół inżynierów SaaS wymaga 100% pokrycia wierszy w CI przed scaleniem pull requestów. Programista tworzy funkcję pomocniczą, która ustawia `tax_rate = 0`, sprawdza `if is_taxable:`, aby pobrać stawkę stanową, i nie ma gałęzi `else`, a następnie dzieli przez `net_amount`. Jeden test jednostkowy przekazuje `is_taxable = True` i `net_amount = 100`, wykonując każdy wiersz kodu i osiągając 100% pokrycia instrukcji. Gdy organizacja non-profit zwolniona z podatku składa zamówienie, nietestowana domyślna gałąź `False` ujawnia na produkcji nieobsłużony błąd zaokrąglania.
:::

## Testowanie instrukcji i pokrycie instrukcji (FL-4.3.1)

Techniki testowania białoskrzynkowego, nazywane też technikami opartymi na strukturze, analizują **strukturę wewnętrzną** kodu, zamiast polegać wyłącznie na specyfikacjach zewnętrznych. W CTFL v4.0 podstawowa wiedza obejmuje dwie techniki kodowe: **testowanie instrukcji** i **testowanie gałęzi**. Dziedziny krytyczne dla bezpieczeństwa i wyspecjalizowane stosują ostrzejsze kryteria, takie jak MC/DC lub pokrycie sieci neuronowej, które wykraczają poza poziom Foundation.

W **testowaniu instrukcji** **elementami pokrycia** są **wykonywalne instrukcje** w obiekcie testowania. Deklaracje, komentarze i puste wiersze nie są wykonywalnymi instrukcjami. Pokrycie mierzy, ile z nich uruchomiono co najmniej raz podczas testów:

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

Gdy zestaw osiąga **100% pokrycia instrukcji**, każda wykonywalna instrukcja została uruchomiona co najmniej raz. Jeśli wiersz zawiera bezwarunkowy błąd składniowy lub logiczny, który zawsze zgłasza wyjątek po wykonaniu, test może ujawnić defekt.

### Czego nadal nie wykrywa 100% pokrycia instrukcji

Osiągnięcie 100% pokrycia instrukcji jest przydatne, ale z dwóch ważnych powodów nie gwarantuje kodu bez defektów:

1. **Defekty zależne od danych**: wiersz `ratio = total / count` może wykonać się poprawnie podczas testu z `count = 4`, dając 100% pokrycia instrukcji, a jednocześnie nie ujawnić dzielenia przez zero przy `count = 0`.
2. **Nietestowane wyniki decyzji**: gdy instrukcja `if` nie ma bloku `else`, pojedynczy test, w którym warunek jest prawdziwy, może wykonać każdy wiersz funkcji, ale **nie sprawdzić, co dzieje się, gdy warunek jest fałszywy**.

:::predict Rozważ funkcję z trzema wierszami: `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. Jakie pokrycie instrukcji daje wywołanie z `amount = 20`?
**Pokrycie instrukcji wynosi 100%.** Przy `amount = 20` wykonuje się każdy wykonywalny wiersz. Jednak nie sprawdzono niejawnej ścieżki `False` (dla `amount >= 50`), więc połowa logiki decyzji pozostaje nietestowana.
:::

## Testowanie gałęzi i pokrycie gałęzi (FL-4.3.2)

Aby rygorystycznie modelować wyniki decyzji, testerzy białoskrzynkowi przedstawiają kod jako **graf przepływu sterowania (CFG)**, w którym węzły oznaczają podstawowe bloki instrukcji, a skierowane krawędzie możliwe przekazania sterowania.

**Gałąź** to **przekazanie sterowania między dwoma węzłami** grafu przepływu sterowania. Gałęzie występują w dwóch formach:

- **Gałęzie bezwarunkowe**: prosty przepływ z jednego bloku do następnego bez decyzji.
- **Gałęzie warunkowe**: przejścia zależne od wyniku decyzji, na przykład:
  - Wyniki `True` i `False` instrukcji `if ... then` lub `if ... else`
  - Poszczególne ramiona `case` (oraz domyślne) bloku `switch` lub `match`
  - Decyzje o **wejściu do pętli lub kontynuowaniu jej** albo **wyjściu z pętli**

W **testowaniu gałęzi** **elementami pokrycia** są **gałęzie** grafu przepływu sterowania:

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

Gdy zestaw osiąga **100% pokrycia gałęzi**, co najmniej raz wykonano każde bezwarunkowe i warunkowe przekazanie sterowania.

### Dlaczego 100% pokrycia gałęzi oznacza 100% pokrycia instrukcji

Pytania egzaminacyjne często sprawdzają matematyczną **relację zawierania** między tymi miarami:

> **100% pokrycia gałęzi gwarantuje 100% pokrycia instrukcji, ale 100% pokrycia instrukcji NIE gwarantuje 100% pokrycia gałęzi.**

Wynika to bezpośrednio ze struktury przepływu sterowania. Każda osiągalna instrukcja wykonywalna znajduje się w węźle CFG, do którego prowadzi co najmniej jedna gałąź. Jeśli testy przechodzą **każdą gałęzią**, nieuchronnie wchodzą do **każdego węzła**, a więc wykonują **każdą osiągalną instrukcję**. Zależność odwrotna nie zachodzi, gdy warunek nie ma bloku `else`. Pusta gałąź nie zawiera dodatkowej instrukcji do wykonania, więc pokrycie instrukcji może wynosić 100%, podczas gdy pokrycie gałęzi zatrzymuje się na 50%.

### Przykład porównujący pokrycie instrukcji i gałęzi

Rozważmy małą funkcję rabatową z dwiema niezależnymi instrukcjami `if`, bez bloków `else`:

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Policzmy wyniki warunkowych decyzji:
- Decyzja **D1** (`amount >= 100`): gałąź `D1_T` (do S3) oraz `D1_F` (pominięcie S3, przejście do S4).
- Decyzja **D2** (`is_member`): gałąź `D2_T` (do S5) oraz `D2_F` (pominięcie S5, przejście do S6).
- Łącznie są **4** gałęzie warunkowe (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Dane wejściowe przypadku testowego | Wykonane instrukcje (z 6) | Pokrycie instrukcji | Wykonane gałęzie (z 4) | Pokrycie gałęzi |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66,7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **TC1 + TC2 łącznie** | S1 do S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

Macierz jasno pokazuje obie reguły:
- **1 przypadek testowy** (`TC1`) wystarcza do **100% pokrycia instrukcji**.
- **2 przypadki testowe** (`TC1` i `TC2`) to **minimum** wymagane do **100% pokrycia gałęzi**.
- Nawet przy 100% pokryciu gałęzi pewne konkretne **kombinacje ścieżek**, takie jak `(120, False)` i `(80, True)`, pozostają niewykonane. Dlatego testowanie gałęzi nie wykryje każdego błędu wymagającego określonej sekwencji wielu gałęzi.

### Podsumowanie pokrycia instrukcji i gałęzi

| Wymiar | Pokrycie instrukcji | Pokrycie gałęzi |
|---|---|---|
| **Element pokrycia** | Wykonywalne instrukcje | Przejścia przepływu sterowania (warunkowe i bezwarunkowe) |
| **Czy testuje niejawną pustą gałąź `else`?** | Nie | Tak |
| **Czy obejmuje drugą miarę?** | Nie, jest słabsze | Tak, 100% gałęzi oznacza 100% instrukcji |
| **Czy gwarantuje wykrywanie błędów zależnych od danych, np. `/ 0`?** | Nie | Nie |
| **Czy gwarantuje wszystkie kombinacje ścieżek?** | Nie | Nie |
| **Typowe narzędzia** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Interaktywne laboratorium Python: osiąganie 100% pokrycia gałęzi

Poniższy skrypt śledzi, czy obie decyzje (`amount >= 100` i `is_member`) przyjęły zarówno wartość `True`, jak i `False`. Lista `cases` zawiera obecnie tylko jeden przypadek testowy, który daje **2 z 4 gałęzi (50%)**. Dodaj jeden minimalny przypadek testowy, aby wykonać wszystkie **4 gałęzie (100%)**.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Osiąganie 100% pokrycia gałęzi przy minimalnych danych testowych",
  "prompt": "Dodaj jeden przypadek testowy do listy cases, aby zarówno amount >= 100, jak i is_member przyjęły wartości True i False, a wydruk wynosił: 4 100",
  "trademark": "ISTQB jest zarejestrowanym znakiem towarowym International Software Testing Qualifications Board. OpenCert Academy jest niezależną organizacją, która nie jest powiązana z ISTQB ani przez nie popierana.",
  "hint": "Zachowaj [120, True] i dodaj [80, False] do cases, aby każda decyzja warunkowa przyjęła wynik True i False.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Usuń komentarz TODO po dodaniu drugiego przypadku testowego do cases."
    }
  ],
  "tests": [
    {
      "name": "Osiąga 4 z 4 gałęzi (100%)",
      "expectOutput": "4 100",
      "okMsg": "Wykonano wszystkie 4 gałęzie warunkowe (100% pokrycia gałęzi).",
      "failMsg": "Oczekiwany wynik to '4 100'. Dodaj przypadek testowy, w którym amount < 100 oraz is_member ma wartość False."
    },
    {
      "name": "Korzysta z funkcji hit_member",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "Wywołaj hit_member(c[1]) zamiast wpisywać covered = 4."
    }
  ]
}
```

## Szersza wartość i ograniczenia testowania białoskrzynkowego (FL-4.3.3)

Testowanie białoskrzynkowe przynosi trzy konkretne korzyści inżynierskie, których samo testowanie czarnoskrzynkowe nie zapewnia:

1. **Działa także przy słabych lub nieaktualnych specyfikacjach**: analizując rzeczywistą implementację, testerzy mogą sprawdzać gałęzie, pętle i procedury obsługi błędów, nawet gdy dokumentacja wymagań nie nadąża za kodem.
2. **Zapewnia obiektywny pomiar pokrycia**: same testy czarnoskrzynkowe nie pokazują, jaka część kodu źródłowego została wykonana. Narzędzia wskazują konkretne niewykonane wiersze i gałęzie, co pomaga zaplanować testy zwiększające zaufanie.
3. **Może być stosowane statycznie podczas próbnego przejścia**: zespoły nie muszą czekać na wykonywalną kompilację. Analiza pseudokodu, schematów przepływu projektu lub kodu, którego nie da się jeszcze skompilować, pozwala stosować rozumowanie białoskrzynkowe podczas testowania statycznego.

Testowanie białoskrzynkowe ma jednak istotny martwy punkt strukturalny: **defekty pominięcia**. Jeśli wymaganie mówi *"nalicz 5% dopłaty za zamówienia międzynarodowe"*, a programista całkowicie zapomni napisać tę instrukcję `if`, narzędzia pokażą 100% pokrycia kodu, który istnieje. Dlatego techniki białoskrzynkowe i czarnoskrzynkowe muszą współtworzyć jedną strategię testowania.

:::warning Dążenie do 100% pokrycia bez istotnych asercji tworzy pozory
Test, który wykonuje każdą gałąź, ale nie sprawdza wartości zwracanych, wyjątków ani skutków ubocznych, osiąga 100% pokrycia gałęzi i 0% wykrywania defektów. Używaj pokrycia kodu do znajdowania **nietestowanych obszarów**, nigdy jako zamiennika dobrych asercji i kontroli czarnoskrzynkowych opartych na ryzyku.
:::

:::exam-lens Najważniejsze zagadnienia CTFL v4.0 z rozdziału 4.3
- **Pokrycie gałęzi obejmuje pokrycie instrukcji**: 100% gałęzi oznacza 100% instrukcji; 100% instrukcji **nie** gwarantuje 100% gałęzi.
- Pamiętaj o **defektach pominięcia**: testowanie białoskrzynkowe sprawdza to, co **istnieje** w kodzie, więc może nie wykryć **brakujących wymagań**.
- Pamiętaj o **zastosowaniu statycznym**: rozumowanie białoskrzynkowe można stosować do próbnego przejścia przez pseudokod lub niegotowy kod w trakcie przeglądów.
- W pytaniach CFG o minimalną liczbę testów sprawdź, czy bloki `if` są **sekwencyjne** (często wystarczą 2 testy: wszystko T i wszystko F), czy **zagnieżdżone** (policz każde odrębne ramię gałęzi).
:::
