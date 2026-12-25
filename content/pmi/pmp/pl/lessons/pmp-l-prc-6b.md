---
id: pmp-l-prc-6b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: pl
title: "Planowanie i zarządzanie finansami: kontrola wydatków i prognozowanie"
summary: "Monitoruj odchylenia finansowe, współpracuj z ładem zarządczym i prognozuj koszt końcowy za pomocą wartości wypracowanej."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/blog/earned-value-management
    title: "Earned Value Management: Reading the Numbers (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at completion (EAC)", "Cost Performance Index (CPI)"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at Completion (EAC)", "To Complete Performance Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenariusz projektu
W osiemnastym miesiącu projektu laboratorium comiesięczne raportowanie pokazuje kłopoty. Prace zaplanowane do ukończenia na ten moment miały kosztować 100 000 w tym okresie, faktycznie wypracowały wartość 85 000, podczas gdy wydano 95 000. Całkowity budżet po ukończeniu wynosi 400 000 dla mierzonego zakresu. Zmaterializowało się ryzyko gruntowe i zmieniły się ceny sprzętu. Komitet finansowy pyta, czy projekt potrzebuje więcej pieniędzy, kto je uruchamia oraz czy obecne wyniki się poprawią, czy też muszą zostać uczciwie ujęte w prognozie. Kierownik projektu musi monitorować odchylenia przez ład zarządczy, zarządzać rezerwami według ich zasad i przedstawić prognozę, na podstawie której komitet może działać.
:::

## Kontrolowanie wydatków i prognozowanie ukończenia

### Analiza odchyleń rozdziela skutki kosztów, harmonogramu i zakresu

**Analiza odchyleń rozdziela skutki kosztów, harmonogramu i zakresu**: Monitorowanie odchyleń finansowych zaczyna się od rozłożenia odchylenia na przyczyny. Odchylenie kosztów (CV) porównuje wartość wypracowaną z kosztem rzeczywistym: 85 000 wypracowanej minus 95 000 wydanej daje minus 10 000, co oznacza, że wykonana praca kosztowała więcej, niż wypracowała. Odchylenie harmonogramu (SV) porównuje wartość wypracowaną z planowaną: 85 000 minus 100 000 daje minus 15 000, co oznacza, że wykonano mniej prac, niż planowano. Te dwa odchylenia opowiadają różne historie. Przekroczenie wydatków przy pełnym wykonaniu sugeruje problem cen lub wydajności. Niedowydanie przy niskim wykonaniu sugeruje opóźnienie. Tutaj oba są ujemne, wskazując, że problemy gruntowe spowolniły pracę, kosztując przy tym dodatkowo, czyli złożoną przyczynę wymagającą różnych reakcji dla odzyskania kosztów i odzyskania harmonogramu. Raportowanie jednej wymieszanej czerwonej liczby ukrywa, za którą dźwignię pociągnąć.

Oceń analizę odchyleń po tym, czy odchylenia kosztów i harmonogramu obliczono osobno ze wskazaniem przyczyn.

### Wskaźniki zamieniają odchylenia w porównywalne sygnały wydajności

**Wskaźniki zamieniają odchylenia w porównywalne sygnały wydajności**: Wskaźnik wydajności kosztowej (CPI) dzieli wartość wypracowaną przez koszt rzeczywisty: `85 000 / 95 000` równa się około `0,8947` (w skrócie `0,895`), więc każda wydana jednostka wypracowuje około 0,89 planowanej wartości. Wskaźnik wydajności harmonogramu (SPI) dzieli wartość wypracowaną przez planowaną: `85 000 / 100 000` równa się `0,850`. Wskaźniki poniżej jedności potwierdzają historię odchyleń w formie ilorazu dobrze porównywalnego między okresami i pakietami. Trend liczy się równie mocno jak poziom: trzy miesiące CPI w pobliżu 0,89 ustalają wzorzec mało prawdopodobny do samonaprawy bez interwencji, co uzasadnia prognozowanie na bieżącej wydajności zamiast liczenia na odwrócenie trendu. Ład zarządczy otrzymuje wskaźniki wraz z przyczynami odchyleń, dzięki czemu komitet widzi zarówno poziom wydajności, jak i stojące za nim powody.

Oceń raportowanie wskaźników po tym, czy CPI i SPI są obliczone, ujęte w trendzie i wyjaśnione przyczynami.

### Prognozowanie uczciwie stosuje wydajność do pozostałych prac

**Prognozowanie uczciwie stosuje wydajność do pozostałych prac**: Szacowanie kosztu końcowego rzutuje bieżącą wydajność na pozostałą pracę. Szacunek przy ukończeniu (EAC) z użyciem wskaźnika kosztowego to budżet po ukończeniu (BAC) podzielony przez niezaokrąglony CPI: `400 000 / (85 000 / 95 000)` wynosi w przybliżeniu `447 059`. Szacunek do ukończenia (ETC) to ta prognoza minus dotychczasowe wydatki: `447 059 − 95 000` wynosi około `352 059`. Odchylenie przy ukończeniu (VAC) wynosi `400 000 − 447 059`, czyli około `-47 059`, co oznacza prognozowane przekroczenie budżetu przy bieżącej wydajności. Prognoza podaje swoje założenie wprost: przyszłe prace biegną z wykazaną wydajnością kosztową. Jeśli ryzyko gruntowe już minęło, a pozostała praca ma inny profil kosztowy, zbuduj udokumentowany oddolny szacunek do ukończenia (ETC) i oblicz EAC jako koszt rzeczywisty plus to ETC. Dla tego przypadku podziel BAC przez dokładny iloraz `85 000 / 95 000` (ok. `0,8947`), co daje EAC około `447 059 $`. Odejmij AC od EAC, otrzymując ETC około `352 059 $`. Ten scenariusz oparty na wynikach zakłada, że przyszłe prace utrzymają zaobserwowany CPI. Alternatywa oddolna musi wycenić zaakceptowany pozostały zakres, otwarte zamówienia zakupu, indeksację, testy oraz zamknięcie. Porównaj metody i wyjaśnij, dlaczego jedna lepiej oddaje pozostałą pracę. Każda zmiana linii bazowej nadal wymaga zatwierdzenia przez kontrolę zmian.

Oceń prognozowanie po tym, czy EAC, ETC i VAC są obliczone z podaniem założenia wydajności.

### Rezerwy i ład zarządczy zamieniają prognozy w decyzje

**Rezerwy i ład zarządczy zamieniają prognozy w decyzje**: Monitorowana przez ład zarządczy prognoza wyzwala decyzje o rezerwach według zasad. Wycenione ryzyko gruntowe czerpie z rezerwy na nieprzewidziane zdarzenia (contingency reserve, 420 tys. $ ujętej wewnątrz linii bazowej 6,2 mln $) utrzymywanej dokładnie na ten cel, uruchamianej przez radę projektu z dołączonym zapisem odchylenia. Pozostałe prognozowane przekroczenie poza rezerwą na nieprzewidziane zdarzenia jest pytaniem o rezerwę zarządczą (management reserve, 250 tys. $ wyłączonej z linii bazowej) kierowanym do komitetu finansowego albo decyzją o ograniczeniu zakresu i dodatkowym finansowaniu. Kierownik projektu przedstawia wskaźniki, prognozę, salda rezerw i warianty razem: sfinansować przekroczenie, ograniczyć zakup sprzętu lub zmienić kolejność prac dla odzyskania wydajności. Kontrola finansowa kończy się nadzorowaną decyzją, a nie czerwonym wykresem rozesłanym bez następstw. To domknięcie odróżnia zarządzanie finansami od ich raportowania.

Oceń zamknięcie po tym, czy uruchomienia rezerw i decyzje finansowe są zapisane w powiązaniu z prognozą, która je wywołała.

## Interpretowanie odchyleń za pomocą wartości wypracowanej

Przedstaw komitetowi finansowemu odchylenia laboratorium, wskaźniki, prognozę oraz decyzję o rezerwach.

1. Oblicz osobno odchylenie kosztów i harmonogramu za okres oraz wskaż złożone przyczyny.
2. Wylicz CPI i SPI, zestaw ich trend z trzech miesięcy i dołącz przyczyny do pakietu dla komitetu.
3. Prognozuj EAC, ETC i VAC na bieżącej wydajności, podając założenie w dokumencie.
4. Przedstaw salda rezerwy na nieprzewidziane zdarzenia oraz rezerwy zarządczej wraz z zasadami ich uruchamiania obok prognozy.
5. Zaproponuj nadzorowane warianty: uruchomienie rezerw, ograniczenie zakresu, zmiana kolejności dla poprawy wydajności lub dodatkowe finansowanie, każdy wyceniony.
6. Zapisz decyzję komitetu i odpowiednio zaktualizuj linię bazową oraz plan śledzenia.

```text
pakiet komisji finansowej (wyciąg, miesiąc 18)
PV 100000, EV 85000, AC 95000, BAC 400000
CV -10000 (85000-95000), SV -15000 (85000-100000)
CPI 85000/95000 = 0.895, SPI 85000/100000 = 0.850
EAC 400000/(85000/95000) ≈ 447059, ETC 352059, VAC -47059
wnioskowana decyzja: uruchomić rezerwę na ryzyko gruntu; komisja ma zdecydować o ryzyku rezydualnym
```

Pakiet daje komitetowi arytmetykę możliwą do zaudytowania w kilka minut. Osobne odchylenia pokazują problemy gruntowe jednocześnie spowalniające prace i generujące koszty, co kieruje ku działaniom naprawczym zamiast ogólnych apeli. Prognoza przy wykazanej wydajności pozostaje uczciwa, pozwalając zarazem komitetowi zważyć, czy pozostałe ryzyko uzasadnia założenie mieszane. Salda rezerw obok prognozy zamieniają decyzję w ład zarządczy: rezerwa na nieprzewidziane zdarzenia dla wycenionego ryzyka, które nastąpiło, a osąd komitetu dla reszty.

| Sygnał | Wartość | Znaczenie |
|---|---|---|
| Odchylenie kosztów | -10 000 | Wypracowano mniej, niż wydano |
| CPI | 85 000 / 95 000 ≈ 0,8947 (0,895) | Poniżej 1, nieefektywne koszty |
| Prognozowane przekroczenie | Około 47 059 | VAC przy bieżącej wydajności |

## Typowe błędy do uniknięcia

- **Jedna wymieszana czerwona liczba.** Nierozdzielone odchylenie ukrywa, czy naprawiać koszt, harmonogram, czy oba.
- **Uśrednianie trendów.** Wskaźnik z jednego miesiąca bez trendu zachęca do prognoz opartych na nadziei.
- **Prognoza przy planowanej wydajności.** Zakładanie natychmiastowego odbicia zaniża przekroczenie aż do wyczerpania rezerw.
- **Nieformalne wydawanie rezerw.** Uruchomienia środków bez zapisów ładu zarządczego niszczą logikę rezerw.
- **Raportowanie bez decyzji.** Czerwone wykresy rozsyłane bez wariantów marnują posiedzenie komitetu.

```oca-walkthrough
{
  "id": "pmp-l-prc-6b-evm-control",
  "mode": "flow",
  "platform": "PMI Financial Control",
  "title": "Pętla śledzenia wartości wypracowanej i prognozowania kosztów",
  "caption": "Porównywanie wyników planowanych, wypracowanych i rzeczywistych w celu prognozowania całkowitego kosztu projektu.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "base",
      "label": "Linia bazowa kosztów",
      "sub": "PV i BAC"
    },
    {
      "id": "ev",
      "label": "Pomiar prac",
      "sub": "EV wobec AC"
    },
    {
      "id": "var",
      "label": "Wskaźniki odchyleń",
      "sub": "CPI i SPI"
    },
    {
      "id": "fc",
      "label": "Prognoza i działanie",
      "sub": "EAC, VAC i zmiany"
    }
  ],
  "steps": [
    {
      "label": "1. Bazowanie budżetu",
      "note": "Śledź rozłożoną w czasie wartość planowaną (PV) sumującą się do budżetu po ukończeniu (BAC).",
      "activeNodes": [
        "base"
      ]
    },
    {
      "label": "2. Rejestracja wykonań",
      "note": "Porównuj wartość wypracowaną (EV ukończonych prac) z kosztem rzeczywistym (AC) poniesionym.",
      "activeNodes": [
        "ev"
      ]
    },
    {
      "label": "3. Analiza wskaźników",
      "note": "CPI = EV/AC (< 1 oznacza przekroczenie budżetu); SPI = EV/PV (< 1 oznacza opóźnienie wobec harmonogramu).",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "4. Ponowna prognoza",
      "note": "Oblicz szacunek przy ukończeniu (EAC) i zgłoś działania korygujące, zanim rezerwy się wyczerpią.",
      "activeNodes": [
        "fc"
      ]
    }
  ]
}
```

:::predict W połowie projektu `EV = 400 tys. $`, `AC = 500 tys. $`, a `PV = 400 tys. $`. Co wskazują `CPI` i `SPI`?
`CPI = EV / AC = 0,80` (przekroczenie budżetu: wypracowywanie 0,80 $ wartości na każdego wydanego 1,00 $) oraz `SPI = EV / PV = 1,00` (zgodnie z harmonogramem). Skoncentruj działanie korygujące na efektywności kosztowej i natychmiast przelicz ponownie **EAC**.
:::

:::warning Nie zakładaj, że wczesne przekroczenia kosztów naprawią się same
Niski skumulowany wskaźnik CPI jest sygnałem ostrzegawczym, a nie uniwersalną regułą mówiącą, kiedy wydajność się poprawi. Artykuły biblioteki PMI omawiają historyczne obserwacje dotyczące stabilizacji skumulowanego CPI, ale nie dowodzą, że to laboratorium powtórzy ten wzorzec. Porównaj kilka spójnych okresów statusowych, zweryfikuj datę odcięcia kosztów i sprawdź pozostałą pracę przed wyborem prognozy. Jednorazowa faktura za roboty ziemne może obniżyć wynik jednego okresu; powtarzająca się nieefektywność robocizny w porównywalnych pakietach prac uzasadnia inny wniosek.
:::

### Łączenie wartości wypracowanej z rzeczywistością operacyjną

Metryki ilościowe takie jak `CPI`, `SPI` i `EAC` szybko sygnalizują odchylenia, lecz same liczby nigdy nie wyjaśniają przyczyny źródłowej. Łącz trendy odchyleń bezpośrednio ze spostrzeżeniami zespołu, statusem dostawców oraz dziennikami zakresu przed wyborem działań korygujących, aby interwencje usuwały prawdziwe wąskie gardła zamiast maskować objawy.

Oceniając warianty scenariuszowe, najpierw określ, czy zespół działa w środowisku predykcyjnym, adaptacyjnym czy hybrydowym oraz jaki próg ładu zarządczego ma zastosowanie. Następnie porównaj każde proponowane działanie z udokumentowanymi liniami bazowymi, uzgodnieniami interesariuszy oraz zweryfikowanymi dowodami wyników, aby wybrać krok proaktywny i etyczny, który chroni wartość zamiast tymczasowo łatać objawy. Zapisz podjętą decyzję, odpowiedzialnego właściciela oraz datę kolejnego przeglądu we właściwym artefakcie projektu.

:::exam-lens Co sprawdza zakres ECO z lipca 2026
- Rozkładać odchylenie na skutki kosztów i harmonogramu z przyczynami.
- Wyliczać i ujmować w trendzie CPI i SPI z wyjaśnieniami dla ładu zarządczego.
- Prognozować EAC, ETC i VAC na wskazanych założeniach wydajności.
- Kierować uruchomienia rezerw oraz wybory finansowania przez ład zarządczy z zapisami.
:::

## Noty źródłowe

Aktualny [przegląd zarządzania wartością wypracowaną](https://www.pmi.org/blog/earned-value-management) PMI definiuje podstawowe miary i przedstawia EAC jako projekcję przy bieżącej wydajności. [Artykuł praktyczny PMI o wartości wypracowanej](https://www.pmi.org/learning/library/make-earned-value-work-project-6001) omawia pomiar postępu, założenia prognoz oraz historyczne obserwacje CPI. Traktuj obserwacje historyczne jako kontekst do zbadania, a nie gwarancję dotyczącą tego projektu.
