---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: pl
title: "Testowanie przejść między stanami: diagramy, tabele stanów i kryteria pokrycia"
summary: "Modeluj cykle życia systemu za pomocą stanów, zdarzeń, warunków ochronnych i działań, przekładaj diagramy stanów na tabele ujawniające niepoprawne przejścia oraz porównuj pokrycie wszystkich stanów, poprawnych przejść (0-switch), wszystkich przejść i sekwencji wieloprzejściowych."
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
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Podwójny zwrot pieniędzy wywołany niedozwolonym przejściem stanu
Sklep internetowy modeluje zamówienia przechodzące ze stanu `Draft` do `Paid`, `Shipped` i `Delivered`, a działanie `Cancel` jest dostępne przed wysyłką. Po przekroczeniu limitu czasu w aplikacji mobilnej klient dwukrotnie naciska **Cancel**, gdy pracownik magazynu oznaczył już paczkę jako `Shipped`. Interfejs API nie blokuje anulowania w stanie `Shipped`, więc system zwraca całą kwotę, mimo że paczka jedzie już do odbiorcy. Testowanie przejść między stanami mapuje ścieżki poprawne i zabronione, aby błędy cyklu życia pojawiły się przed wydaniem.
:::

## Elementy modeli przejść między stanami (FL-4.2.4)

Wiele komponentów oprogramowania zachowuje się różnie zależnie od **historii**, a nie tylko bieżących danych wejściowych. Identyczne wywołanie `cancel()` powinno zadziałać dla zamówienia `Paid` i zakończyć się niepowodzeniem dla zamówienia `Delivered`. **Testowanie przejść między stanami** modeluje takie zachowanie za pomocą czterech pojęć:

- **Stan**: warunek lub tryb, w którym system oczekuje na zdarzenia, np. `Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`.
- **Zdarzenie**: zewnętrzny lub wewnętrzny bodziec mogący rozpocząć przejście, np. `pay`, `ship`, `deliver`, `cancel`.
- **Warunek ochronny**: warunek logiczny w nawiasach kwadratowych (`[guard]`), który musi być prawdziwy, aby przejście nastąpiło, np. `[payment approved]`, `[stock reserved]`.
- **Działanie**: operacja wykonywana podczas przejścia, zapisywana po ukośniku (`/action`), np. `/charge card` lub `/send receipt`.

Standardowa składnia etykiety przejścia łączy te elementy:

```text
event [guard condition] / action
```

Warunki ochronne i działania są opcjonalne. Pomiń je, jeśli nie występują lub nie wnoszą wartości do celu testu. Przejścia modeluje się jako **natychmiastowe** zmiany ze stanu źródłowego do docelowego.

### Interaktywny przewodnik po cyklu życia zamówienia

Przejdź przez poprawne przejścia w cyklu życia zamówienia sklepu internetowego:

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Maszyna stanów cyklu życia zamówienia",
  "title": "Poprawne stany i przejścia zamówienia w sklepie internetowym",
  "caption": "Prześledź, jak zdarzenia, warunki ochronne i działania prowadzą zamówienie ze stanu Draft do Delivered lub Cancelled.",
  "trademark": "ISTQB jest zarejestrowanym znakiem towarowym International Software Testing Qualifications Board. OpenCert Academy jest niezależną organizacją, która nie jest powiązana z ISTQB ani przez nie popierana.",
  "nodes": [
    {"id": "draft", "label": "Draft", "sub": "Utworzono koszyk"},
    {"id": "paid", "label": "Paid", "sub": "Autoryzowano środki"},
    {"id": "shipped", "label": "Shipped", "sub": "Przekazano przewoźnikowi"},
    {"id": "delivered", "label": "Delivered", "sub": "Potwierdzono odbiór"},
    {"id": "cancelled", "label": "Cancelled", "sub": "Zamknięto zamówienie"}
  ],
  "steps": [
    {"label": "Draft -> Paid", "note": "Zdarzenie: submit_payment [card approved] / capture_funds. Przenosi zamówienie ze stanu Draft do Paid i blokuje ceny pozycji.", "activeNodes": ["draft", "paid"]},
    {"label": "Paid -> Shipped", "note": "Zdarzenie: dispatch [inventory picked] / notify_carrier. Po wysyłce standardowe anulowanie przez klienta nie jest już dozwolone.", "activeNodes": ["paid", "shipped"]},
    {"label": "Shipped -> Delivered", "note": "Zdarzenie: confirm_delivery / close_invoice. Kończy cykl realizacji zamówienia.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Draft -> Cancelled", "note": "Zdarzenie: cancel / release_cart. Porzucone lub wycofane nieopłacone zamówienia zostają poprawnie zakończone bez potrzeby zwrotu pieniędzy.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Paid -> Cancelled", "note": "Zdarzenie: cancel [before pickup] / issue_refund. Przed wysyłką cofa płatność i przywraca towar do magazynu.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## Diagramy stanów a tabele stanów

**Diagram stanów** szybko pokazuje interesariuszom poprawne ścieżki. Jego martwym punktem jest to, czego nie przedstawia: łatwo przeoczyć przejścia zabronione, bo nie ma ich na diagramie jako strzałek.

**Tabela stanów** jest równoważnym zapisem tabelarycznym. Jej **wiersze** przedstawiają bieżące stany, **kolumny** zdarzenia (w razie potrzeby także warianty warunków ochronnych), a **komórki** wynikowy stan docelowy i działania. Co ważne, **puste komórki jawnie ujawniają niepoprawne przejścia**, które należy odrzucić lub bezpiecznie zignorować.

| Bieżący stan \ Zdarzenie | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *(niepoprawne)* | *(niepoprawne)* | Cancelled / `release_cart` |
| **Paid** | *(niepoprawne)* | Shipped / `notify_carrier` | *(niepoprawne)* | Cancelled / `issue_refund` |
| **Shipped** | *(niepoprawne)* | *(niepoprawne)* | Delivered / `close_invoice` | *(niepoprawne)* |
| **Delivered** | *(niepoprawne)* | *(niepoprawne)* | *(niepoprawne)* | *(niepoprawne)* |
| **Cancelled** | *(niepoprawne)* | *(niepoprawne)* | *(niepoprawne)* | *(niepoprawne)* |

Tabela stanów szybko pokazuje liczbę przypadków:

- **Łącznie stanów**: `5` (`Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`).
- **Poprawne przejścia**: `5` wypełnionych komórek (`Draft->Paid`, `Draft->Cancelled`, `Paid->Shipped`, `Paid->Cancelled`, `Shipped->Delivered`).
- **Niepoprawne przejścia**: `15` pustych komórek (`5 * 4 = 20` wszystkich komórek minus `5` poprawnych).

Przypadek testowy utworzony na podstawie modelu stanów zwykle jest **sekwencją zdarzeń**, która zaczyna się w stanie początkowym i na każdym etapie sprawdza stan wynikowy oraz działania. Jeden przypadek testowy często obejmuje wiele kolejnych przejść, na przykład `Draft -> Paid -> Shipped -> Delivered` pokrywa 3 poprawne przejścia w jednym przepływie end-to-end.

:::warning Testuj tylko jedno niepoprawne przejście w każdym przypadku testowym
Podczas sprawdzania niepoprawnych przejść umieszczaj **tylko jedną próbę niepoprawnego zdarzenia** w każdym przypadku testowym. Jeśli połączysz dwie niepoprawne próby, awaria lub uszkodzenie zamówienia przy pierwszej może uniemożliwić ustalenie, czy druga kontrola działa. Izolowanie przejść zapobiega **maskowaniu defektów**, gdy jeden defekt ukrywa inny.
:::

## Porównanie kryteriów pokrycia

CTFL v4.0 skupia się na trzech formalnych kryteriach pokrycia, uporządkowanych od najsłabszego do najsilniejszego:

| Kryterium pokrycia | Elementy pokrycia | Wzór | Siła i typowe zastosowanie |
|---|---|---|---|
| **Pokrycie wszystkich stanów** | Każdy odrębny stan | `(States visited / Total states) * 100` | **Najsłabsze**: można odwiedzić wszystkie stany, pomijając poprawne strzałki |
| **Pokrycie poprawnych przejść** *(0-switch)* | Każde pojedyncze poprawne przejście | `(Valid transitions exercised / Total valid transitions) * 100` | **Najczęściej stosowane**: gwarantuje 100% pokrycia wszystkich stanów |
| **Pokrycie wszystkich przejść** | Każda komórka tabeli stanów (poprawna i niepoprawna) | `((Valid + attempted invalid transitions) / Total table cells) * 100` | **Najsilniejsze z trzech**: gwarantuje pokrycie wszystkich stanów i poprawnych przejść; poziom bazowy dla systemów krytycznych dla misji lub bezpieczeństwa |

### Obliczenie pokrycia dla tabeli zamówień

Załóżmy, że zespół wykonuje **dwa** przypadki testowe rozpoczynające się w stanie `Draft`:

- **TC1**: `submit_payment` -> `dispatch` -> `confirm_delivery` (odwiedza `Draft`, `Paid`, `Shipped`, `Delivered`; obejmuje 3 poprawne przejścia).
- **TC2**: `cancel` (odwiedza `Draft`, `Cancelled`; obejmuje 1 poprawne przejście: `Draft->Cancelled`).

Zmierzmy każde kryterium:

1. **Pokrycie wszystkich stanów**: odwiedzono `{Draft, Paid, Shipped, Delivered, Cancelled}` = `5 / 5 * 100 = 100%`.
2. **Pokrycie poprawnych przejść (0-switch)**: objęto `4` z `5` poprawnych przejść (brakuje `Paid->Cancelled`!). Pokrycie = `4 / 5 * 100 = 80%`.
3. **Pokrycie wszystkich przejść**: objęto `4` poprawne i `0` niepoprawnych = `4 / 20 * 100 = 20%`.

Aby zwiększyć **pokrycie poprawnych przejść do 100%**, dodaj **TC3**: `submit_payment` -> `cancel` (`Draft->Paid->Cancelled`). Obejmuje ono brakujące przejście `Paid->Cancelled`. Po dodaniu TC3 pokrycie poprawnych przejść wynosi `5 / 5 = 100%`, a wszystkich przejść `5 / 20 = 25%`. Osiągnięcie **100% pokrycia wszystkich przejść** wymaga dodatkowo próby wykonania każdej z 15 pustych komórek, zwykle w jednym odizolowanym negatywnym przypadku testowym na komórkę. Należy potwierdzić komunikat o błędzie i sprawdzić, czy zamówienie pozostało w poprzednim stanie.

:::predict Dlaczego pokrycie 0-switch (poprawnych przejść) jest ściśle silniejsze niż pokrycie wszystkich stanów?
Każde poprawne przejście wprowadza do stanów lub z nich wychodzi. Aby osiągnąć 100% pokrycia poprawnych przejść w spójnym modelu, testy muszą przejść każdą strzałką, co nieuchronnie odwiedzi każdy stan co najmniej raz. Odwrotna zależność nie zachodzi. Jak pokazują TC1 i TC2, odwiedzono wszystkie 5 stanów, ale nie przetestowano istotnej ścieżki zwrotu pieniędzy `Paid->Cancelled`.
:::

### Poza 0-switch: krótka uwaga o sekwencjach 1-switch

W szerszej literaturze testowej, poza trzema głównymi kryteriami CTFL v4.0, **0-switch** oznacza testowanie pojedynczych poprawnych przejść (`A -> B`), a **1-switch** testowanie **par kolejnych przejść** (`A -> B -> C`). Testy sekwencji 1-switch wykrywają subtelne defekty pozostałości stanu, na przykład gdy przejście zamówienia `Draft -> Paid -> Cancelled` nie czyści flagi kuponu przed nową płatnością. Na egzaminie CTFL v4.0 pamiętaj, że **pokrycie poprawnych przejść odpowiada pokryciu 0-switch**. Obliczaj trzy kryteria z sylabusa: wszystkie stany, poprawne przejścia i wszystkie przejścia.

## Wskazówka praktyczna: uważaj na zduplikowane strzałki zależne od warunku ochronnego

Gdy dwa przejścia mają ten sam stan źródłowy i nazwę zdarzenia, ale **wzajemnie wykluczające się warunki ochronne**, na przykład `submit_payment [card valid]` -> `Paid` oraz `submit_payment [card declined]` -> `PaymentFailed`, traktuj je jako **dwa odrębne poprawne przejścia** zarówno na diagramie, jak i w tabeli stanów. Rozdziel nagłówek kolumny lub jawnie wypisz każdy warunek ochronny, aby żadna gałąź nie zniknęła podczas obliczania pokrycia.

:::exam-lens Kontrole egzaminacyjne CTFL v4.0 dla FL-4.2.4
- Zapamiętaj standardową składnię: **`event [guard] / action`**.
- **Diagramy stanów** nie pokazują wzrokowo niepoprawnych przejść; **tabele stanów** ujawniają je jako puste komórki.
- **Zapobiegaj maskowaniu defektów**, testując **jedno niepoprawne przejście na przypadek testowy**, bez łączenia niepoprawnych skoków.
- Pamiętaj o hierarchii: **100% wszystkich przejść** oznacza **100% poprawnych przejść (0-switch)**, a to oznacza **100% wszystkich stanów**.
- Sprawdź, czy pytanie dotyczy minimalnej **liczby przypadków testowych** (sekwencji zdarzeń rozpoczynających się w stanie początkowym), czy **łącznej liczby elementów pokrycia** (stanów lub przejść).
:::
