---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: pl
title: "Testowanie tabel decyzyjnych: pełne, skrócone, o ograniczonym i rozszerzonym wejściu"
summary: "Modeluj złożone reguły biznesowe z wieloma warunkami za pomocą tabel decyzyjnych o ograniczonym i rozszerzonym wejściu, usuwaj niewykonalne reguły, minimalizuj zbędne kolumny i obliczaj pokrycie wykonalnych reguł."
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Niezauważona kolizja promocji podczas świątecznych zakupów
Zespół sklepu internetowego definiuje trzy osobne reguły promocji: członkowie programu lojalnościowego otrzymują 10% rabatu, zamówienia o wartości co najmniej `$100` kwalifikują się do darmowej wysyłki, a produkty z błyskawicznej wyprzedaży nie łączą się z rabatem dla członków. Nikt nie zestawia wszystkich trzech zasad w jednym miejscu. W weekend premiery członek programu kupuje elektronikę z wyprzedaży za `$120` i otrzymuje zarówno zakazany rabat, jak i darmową wysyłkę ekspresową. Marża spada, aż dział finansowy wstrzymuje promocje. Tabele decyzyjne zamieniają zawiłe reguły opisowe w jednoznaczną macierz, która ujawnia brakujące lub sprzeczne kombinacje.
:::

## Kiedy stosować testowanie tabel decyzyjnych (FL-4.2.3)

Partycjonowanie równoważności i analiza wartości brzegowych dobrze sprawdzają pojedyncze pola i zakresy. Oprogramowanie biznesowe często łączy jednak **wiele współdziałających warunków**, aby ustalić wykonywane działania. **Testowanie tabel decyzyjnych** to technika czarnoskrzynkowa przeznaczona do wymagań, w których wyniki zależą od kombinacji warunków.

Każda tabela decyzyjna porządkuje logikę w wierszach i kolumnach:

- **Górne wiersze (warunki)**: dane wejściowe, flagi lub predykaty biznesowe sprawdzane przed podjęciem działania.
- **Dolne wiersze (działania)**: wynikowe dane wyjściowe, obliczenia, uprawnienia lub aktualizacje stanu.
- **Kolumny (reguły decyzyjne)**: każda kolumna określa jedną unikatową kombinację wartości warunków i dokładne działania, które należy wykonać.

Tabele decyzyjne pomagają też w **testowaniu statycznym** podczas analizy wymagań. Puste komórki działań ujawniają pominięcia, powtarzające się reguły z różnymi wynikami wskazują sprzeczności, a niewykonalne kolumny ujawniają nieprecyzyjny opis.

### Standardowa notacja tabel CTFL v4.0

| Sekcja | Symbol | Znaczenie |
|---|---|---|
| **Warunek** | `T` | Warunek jest prawdziwy (spełniony) |
| **Warunek** | `F` | Warunek jest fałszywy (niespełniony) |
| **Warunek** | `-` | **Nieistotne** ("bez znaczenia"): wartość nie wpływa na wynik działania |
| **Warunek** | `N/A` | **Niewykonalne**: warunek nie może logicznie wystąpić ani mieć zastosowania w tej regule |
| **Działanie** | `X` | Działanie należy wykonać |
| **Działanie** | *(puste)* | Działania **nie należy** wykonywać |

Zespoły mogą przyjąć własne symbole, takie jak `Y`/`N` lub `Yes`/`No`, o ile legenda pozostaje jednoznaczna.

## Tabele decyzyjne o ograniczonym i rozszerzonym wejściu

Tabele decyzyjne mają dwa układy, zależnie od tego, czy wiersze zawierają wyłącznie flagi logiczne, czy kategorie wielowartościowe:

| Cecha | Tabela decyzyjna o ograniczonym wejściu | Tabela decyzyjna o rozszerzonym wejściu |
|---|---|---|
| **Wartości warunków** | Wyłącznie logiczne (`T`, `F` oraz `-` lub `N/A`) | Wiele wartości (zakresy, partycje, kody, np. `Gold`, `Silver`, `Guest`) |
| **Wartości działań** | Wyłącznie logiczne (`X` lub puste) | Wiele wartości (np. rabat `0%`, `10%`, `20%` albo poziom wysyłki `Standard`, `Express`) |
| **Liczba reguł pełnej tabeli** | `2^n` dla `n` warunków logicznych | Iloczyn liczby wartości (`k1 * k2 * ... * kn`) |
| **Najlepsze zastosowanie** | Binarne flagi polityk, bramki kwalifikacji, kontrole dostępu | Ceny progowe, przedziały podatkowe, macierze wysyłki |

Na przykład **tabela rozszerzona** dla wysyłki może zawierać jeden wiersz `Order total` z wartościami `< $50`, `$50 to $99`, `>= $100` zamiast trzech osobnych wierszy logicznych. Tabele rozszerzone pozostają zwarte, gdy dane wejściowe mają czytelne partycje równoważności.

## Przykład: pełna i skrócona tabela decyzyjna

Rozważmy reguły płatności w sklepie internetowym z **trzema warunkami logicznymi** (`n = 3`). W **pełnej, nieskróconej tabeli decyzyjnej** powstaje `2^3 = 8` kolumn:

- **C1**: Czy klient należy do programu lojalnościowego?
- **C2**: Czy zamówienie zawiera **towar niebezpieczny lub ponadgabarytowy**?
- **C3**: Czy wartość zamówienia przed rabatem wynosi **`>= $100`**?

Reguły biznesowe:
1. Towary niebezpieczne lub ponadgabarytowe **nigdy** nie kwalifikują się do darmowej wysyłki ani rabatów ekspresowych. Obowiązuje opłata za wysyłkę, ale kwalifikujący się członkowie nadal otrzymują rabat 10%.
2. Zamówienia bez towarów niebezpiecznych o wartości **`>= $100`** otrzymują **darmową wysyłkę**.
3. Członkowie programu lojalnościowego otrzymują **rabat 10%** niezależnie od wartości zamówienia.

### Pełna tabela decyzyjna o ograniczonym wejściu (8 reguł)

| Warunek / działanie | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1: Członek programu?** | T | T | T | T | F | F | F | F |
| **C2: Towar niebezpieczny/ponadgabarytowy?** | T | T | F | F | T | T | F | F |
| **C3: Wartość >= $100?** | T | F | T | F | T | F | T | F |
| **A1: Zastosuj rabat 10%** | X | X | X | X | | | | |
| **A2: Przyznaj darmową wysyłkę** | | | X | | | | X | |
| **A3: Nalicz standardową wysyłkę** | X | X | | X | X | X | | X |

Przyjrzyjmy się parom kolumn o identycznych wynikach:

- **R1 i R2** wykonują `A1` i `A3` niezależnie od C3 (`T` lub `F`). Można je połączyć w jedną regułę, ustawiając `C3 = -`.
- **R5 i R6** wykonują wyłącznie `A3` niezależnie od C3 (`T` lub `F`). Można je połączyć w jedną regułę, również z `C3 = -`.

### Skrócona (zminimalizowana) tabela decyzyjna (6 reguł)

| Warunek / działanie | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1: Członek programu?** | T | T | T | F | F | F |
| **C2: Towar niebezpieczny/ponadgabarytowy?** | T | F | F | T | F | F |
| **C3: Wartość >= $100?** | `-` | T | F | `-` | T | F |
| **A1: Zastosuj rabat 10%** | X | X | X | | | |
| **A2: Przyznaj darmową wysyłkę** | | X | | | X | |
| **A3: Nalicz standardową wysyłkę** | X | | X | X | | X |

Połączenie kolumn, w których warunek nie wpływa na wynik, zmniejsza liczbę przypadków testowych z **8 do 6**, bez utraty kompletności logicznej. Formalne algorytmy minimalizacji algebraicznej wykraczają poza zakres sylabusa CTFL v4.0, więc na egzaminie łącz oczywiste pary wzrokowo.

### Obsługa kombinacji niewykonalnych

Załóżmy teraz, że w **innej** funkcji płatności dodajemy regułę dziedzinową: *"Konto gościa nie może mieć poziomu członkostwa lojalnościowego."* Jeśli C1 oznacza `Zalogowany użytkownik?`, a C2 `Aktywny poziom lojalnościowy?`, kombinacja `(C1 = F, C2 = T)` jest **logicznie niemożliwa**, czyli **niewykonalna**.

- Oznacz niewykonalną komórkę warunku jako `N/A` albo **usuń całą kolumnę** podczas budowania wykonywalnego zestawu testów.
- Kolumn **niewykonalnych nie wliczaj** do mianownika pokrycia, ponieważ żadne prawidłowe dane wejściowe testu nie mogą ich wywołać.

:::predict Tabela polityki zaczyna się od 4 warunków logicznych (`2^4 = 16` pełnych kolumn). Analiza wykazuje, że 4 kolumny są logicznie niewykonalne. Jaki wynik pokrycia uzyskano, jeśli zestaw testów wykonuje 9 różnych wykonalnych kolumn?
Pokrycie liczy wyłącznie **wykonalne kolumny** w mianowniku: `16-4 = 12` wykonalnych kolumn. Wynik wynosi zatem `9 / 12 * 100 = 75%` (a nie `9 / 16 = 56.25%`).
:::

## Obliczanie pokrycia i wzrost wykładniczy

W testowaniu tabel decyzyjnych **elementami pokrycia** są kolumny zawierające **wykonalne** kombinacje warunków:

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

**Pokrycie na poziomie 100%** oznacza wykonanie co najmniej jednego przypadku testowego dla każdej wykonalnej kolumny, niezależnie od tego, czy jest to pełna tabela wykonalna, czy jej prawidłowo skrócona postać.

Warto zwrócić uwagę na praktyczne ograniczenie: pełna tabela rośnie **wykładniczo** wraz z liczbą warunków logicznych (`2^n`).

| Warunki logiczne (`n`) | Kolumny pełnej tabeli (`2^n`) | Praktyczne ograniczenie |
|---|---|---|
| 3 | 8 | Bezpośrednio przetestuj wszystkie wykonalne kolumny |
| 4 | 16 | Usuń niewykonalne reguły i połącz nieistotne warunki |
| 6 | 64 | Mocno minimalizuj i nadaj priorytet regułom wysokiego ryzyka |
| 10 | 1,024 | Podziel na niezależne podtabele lub wybieraj przypadki według ryzyka |

Podział dużej tabeli na mniejsze, spójne tabele, na przykład osobne dla cen i wysyłki, ułatwia utrzymanie testów i zachowuje dobre pokrycie.

## Interaktywne laboratorium: ocena reguł rabatów i wysyłki

Użyj poniższego ewaluatora polityk, aby zasymulować, jak współdziałające reguły biznesowe prowadzą do decyzji **ALLOW** lub **DENY**. Ewaluacja stosuje zasadę **deny-overrides**: każda aktywna jawna reguła `DENY` nadpisuje regułę `ALLOW`, a niepasujące żądania domyślnie otrzymują niejawne `DENY`. Przełącz pola wyboru tak, aby każde żądanie płatności otrzymało oczekiwaną decyzję.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Ewaluator reguł decyzyjnych rabatu i wysyłki przy kasie",
  "prompt": "Skonfiguruj reguły tak, aby członkowie programu lojalnościowego otrzymywali rabat i darmową wysyłkę standardowych zamówień, duże zamówienia gości miały darmową wysyłkę, a towary niebezpieczne i rabaty dla gości pozostawały zablokowane.",
  "trademark": "ISTQB jest zarejestrowanym znakiem towarowym International Software Testing Qualifications Board. OpenCert Academy jest niezależną organizacją, niepowiązaną z ISTQB ani przez ISTQB niezatwierdzoną.",
  "rules": [
    {
      "id": "r1-member-discount",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    },
    {
      "id": "r2-member-free-ship",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r3-guest-large-free-ship",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r4-block-hazardous-free",
      "effect": "DENY",
      "subject": "*",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "enabled": false
    },
    {
      "id": "r5-legacy-guest-discount",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Członek programu kupuje standardowy koszyk (rabat 10%)",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Aktywna reguła lojalnościowa r1 przyznaje członkowi rabat 10%."
    },
    {
      "label": "Członek programu wysyła standardowy koszyk >= $100 (darmowa wysyłka)",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Włącz r2, aby kwalifikujące się zamówienia członków otrzymały darmową wysyłkę standardową."
    },
    {
      "label": "Gość kupuje standardowy koszyk >= $100 (darmowa wysyłka)",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Włącz r3, aby przyznać darmową wysyłkę standardową kwalifikującym się koszykom gości."
    },
    {
      "label": "Członek programu prosi o darmową wysyłkę koszyka z towarem niebezpiecznym",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "expect": "DENY",
      "explain": "Włącz r4, aby jawna reguła DENY nadpisała przywileje wysyłki dla towarów niebezpiecznych."
    },
    {
      "label": "Gość prosi o rabat lojalnościowy 10% na standardowy koszyk",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "DENY",
      "explain": "Wyłącz błędnie skonfigurowaną starą regułę r5, aby goście nie mogli korzystać z rabatów członkowskich."
    }
  ]
}
```

Zwróć uwagę, że jawna reguła `DENY` dla koszyków z towarami niebezpiecznymi blokuje darmową wysyłkę, nawet jeśli pasuje reguła `ALLOW` dla poziomu klienta. Odpowiada to sposobowi, w jaki silniki polityk zapisują wiersze wyjątków w skróconych tabelach decyzyjnych.

:::warning Nie łącz reguł o różnych skutkach ubocznych
Przed połączeniem dwóch kolumn sprawdź, czy zgadza się **każdy wiersz działania**, w tym logowanie, powiadomienia audytowe i komunikaty o błędach. Połączenie kolumn, które mają ten sam główny wynik, ale różnią się wysłaniem alertu e-mail, może ukryć defekt.
:::

:::exam-lens Pułapki tabel decyzyjnych w CTFL v4.0 FL-4.2.3
- Pełna tabela dla `n` warunków logicznych ma **`2^n`** kolumn. Sprawdź obliczenie przed odjęciem reguł niewykonalnych.
- **Wyklucz reguły niewykonalne** z mianownika pokrycia. Pamiętaj, że skrócona reguła `-` może oznaczać połączenie dwóch kolumn, gdy ustalasz, które przypadki testowe odpowiadają regułom.
- Odróżniaj tabele o **ograniczonym wejściu** (`T`/`F`, `X`/puste) od tabel o **rozszerzonym wejściu** (wiele wartości, zakresy lub nazwane wyniki).
- Tabele decyzyjne pomagają **wykrywać luki i sprzeczności w wymaganiach**, więc przydają się zarówno w przeglądach statycznych, jak i przy projektowaniu testów dynamicznych.
:::
