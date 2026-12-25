---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: pl
title: "Planowanie i zarządzanie harmonogramem: analiza i kontrola"
summary: "Realizuj plan zarządzania harmonogramem, analizuj odchylenia i odzyskuj ścieżkę krytyczną."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenariusz projektu
Na koniec statusowego 30. tygodnia zespół modernizacji terminalu przegląda dwa opóźnienia ścieżek. Produkcja dźwigów ma zakończyć się w 30. tygodniu. Transport statkiem zajmuje następnie sześć tygodni. Wzmocnienie i gotowość nabrzeża jest równoległym poprzednikiem, również planowanym do ukończenia w 36. tygodniu, lecz jego najnowsza prognoza to tydzień 38, czyli dwa tygodnie opóźnienia. Montaż może ruszyć dopiero po zakończeniu zarówno transportu, jak i gotowości nabrzeża, po czym trwa sześć tygodni, a następnie dwa tygodnie zajmuje uruchomienie. Prace pogłębiarskie i stanowiskowe tworzą osobną ścieżkę 42-tygodniową, a przekazanie ma trzy dni robocze opóźnienia. Zatwierdzona zewnętrzna bramka uruchomienia to tydzień 48. Przyjmij pięć dni roboczych w tygodniu, powiązania koniec-start, brak wyprzedzeń ani opóźnień oraz brak wyrównywania zasobów w tym uproszczonym modelu. Kierownik projektu musi odróżnić zapas ścieżki sieciowej od marginesu do bramki.
:::

## Analizowanie odchyleń i kontrolowanie harmonogramu

### Analiza ścieżki krytycznej pokazuje, gdzie opóźnienie naprawdę uderza

**Analiza ścieżki krytycznej pokazuje, gdzie opóźnienie naprawdę uderza**: Analiza odchyleń harmonogramu zaczyna się od logiki sieciowej, a nie od najgłośniej opóźnionego zadania. Kolejność zależności jest jednoznaczna: produkcja dźwigów kończy się w 30. tygodniu, następnie transport statkiem biegnie do 36. tygodnia. Wzmocnienie i gotowość nabrzeża jest równoległym poprzednikiem z bazowym ukończeniem w 36. tygodniu oraz bieżącą prognozą na tydzień 38. Montaż czeka na obu poprzedników, więc startuje w 38. tygodniu, kończy się w 44. tygodniu, a uruchomienie kończy się w 46. tygodniu. Zatwierdzona ścieżka bazowa wynosiła `30 + 6 + 6 + 2 = 44 tygodnie` (montaż do 42. tygodnia, uruchomienie do 44. tygodnia, zewnętrzna bramka w 48. tygodniu). Opóźniona gałąź gotowości nabrzeża steruje teraz prognozą w 46. tygodniu. Transport statkiem ma dwa tygodnie, czyli 10 dni roboczych, zapasu względnego w sieci wobec gotowości nabrzeża. Bieżąca prognoza nadal spełnia bramkę 48. tygodnia z dwoma tygodniami, czyli 10 dniami roboczymi, marginesu do bramki. Dotychczasowe opóźnienie zużyło połowę pierwotnego 20-dniowego roboczego marginesu. Nie przesunęło jeszcze zewnętrznej bramki. Kolejne 10 dni roboczych opóźnienia zrównałoby prognozę ukończenia z bramką; każde dalsze opóźnienie naruszyłoby ją bez naprawy albo zatwierdzonej zmiany bramki. Trzydniowe opóźnienie pogłębiania leży na innej ścieżce i nie zmienia tej prognozy sterującej, dopóki jego zapas pozostaje dodatni.

Oceń analizę po tym, czy wpływ opóźnienia jest wyliczany przez sieć, ścieżka po ścieżce.

### Zapas czasu jest wspólną własnością wydawaną świadomie

**Zapas czasu jest wspólną własnością wydawaną świadomie**: Zapas czasu trzeba raportować względem nazwanego odniesienia. Dla ścieżki dźwigów i nabrzeża prognoza z 46. tygodnia wypada na 10 dni roboczych przed bramką z 48. tygodnia. Gałąź transportu statkiem kończy się w 36. tygodniu, na dwa tygodnie przed gotowością nabrzeża w 38. tygodniu, więc ma 10 dni roboczych zapasu względnego w sieci. Te liczby są odrębne: jedna to przestrzeń przed bramką, a druga to przestrzeń przed możliwością startu następnika. Dla ścieżki stanowiska bazowe ukończenie w 42. tygodniu plus trzy dni robocze opóźnienia daje tydzień 42,6. Ma ona 27 dni roboczych do bramki z 48. tygodnia i 17 dni roboczych względem sterującego ukończenia w 46. tygodniu. Opóźnienie zużywa trzy dni robocze z każdej z miar zapasu stanowiska. Cotygodniowe aktualizowanie obu porównań pokazuje, kiedy ścieżka staje się sterująca i czy bramka pozostaje osiągalna. Zapas jest wyliczoną własnością tej sieci i podanych ograniczeń, a nie rezerwą, którą każdy zespół może wydawać niezależnie.

Oceń zarządzanie zapasem po tym, czy zużycie jest śledzone według ścieżek z uzgodnionymi progami obserwacji.

### Warianty odzyskania są wyceniane wobec bramki

**Warianty odzyskania są wyceniane wobec bramki**: Odzyskanie zagrożonej bramki oznacza wybór między zmianą kolejności prac, dołożeniem zasobów, etapowaniem zakresu a zaakceptowanym przesunięciem daty, z których każde jest wycenione w kosztach, ryzyku i skutkach jakościowych. Ponieważ bieżącą prognozą jest tydzień 46, kierownik nie powinien opisywać bramki jako już przesuniętej. Warianty powinny pokazywać, czy chronią część albo całość pozostałych 10 dni roboczych. Zespół może zbadać drugą zmianę dla gotowości nabrzeża, wczesne przygotowanie inżynieryjne i inspekcyjne nienaruszające logiki startu albo etapowane uruchomienie, jeśli pozwalają na to kryteria akceptacji. Każdy wariant potrzebuje sprawdzenia zasobów, dodatkowego kosztu, skutków jakościowych i bezpieczeństwa oraz jasnej prognozy ukończenia. Szybkie równoległe prowadzenie (fast tracking) nie może po prostu rozpocząć montażu przed ukończeniem obu wymaganych poprzedników. Skracanie (crashing) prac krytycznych bez wyceny ryzyka jakościowego na wiązaniu betonu nabrzeża powtarza pierwotny błąd w nowej postaci. Wycenione warianty pozwalają operacjom portowym wybrać świadomie między pieniędzmi, zakłóceniem etapowania i przesunięciem daty.

Oceń odzyskiwanie po tym, czy warianty podają wpływ na bramkę, koszt i ryzyko jakościowe przed poproszeniem o wybór.

### Realizacja planu utrzymuje odchylenie widoczne co tydzień

**Realizacja planu utrzymuje odchylenie widoczne co tydzień**: Realizacja harmonogramu według planu zarządzania oznacza cotygodniowe aktualizacje z rzeczywistych startów i zakończeń, przeliczenie sieci oraz raportowanie odchyleń wobec progów bazowych. Dwutygodniowe odchylenie prognozy gotowości nabrzeża przekracza pięciodniowy roboczy próg eskalacji w planie zarządzania harmonogramem. W 30. tygodniu zespół zapisuje prognozowane ukończenie w 38. tygodniu, sprawdza założenia transportu oraz zasobów i eskaluje pozostałe 10 dni roboczych marginesu do bramki. Cotygodniowe przeliczanie wyłapuje też zmiany logiki: jeśli poprzednik skończy się wcześniej poza kolejnością, następników nie wciąga się automatycznie do przodu bez sprawdzenia zasobów. Dyscyplina tworzy harmonogram pozostający narzędziem prognozowania zamiast rytuału raportowego, a każda decyzja naprawcza aktualizuje linię bazową wyłącznie przez kontrolę zmian, zachowując pierwotny zapis odchylenia do wniosków z doświadczeń.

Oceń realizację po tym, czy cotygodniowe przeliczanie uruchamia decyzje naprawcze w ciągu jednego cyklu od przekroczenia progu.

## Bezpieczne stosowanie skracania i prowadzenia równoległego

Przeanalizuj odchylenie harmonogramu terminalu w trzydziestym tygodniu i przygotuj wycenione warianty odzyskania dla bramki uruchomienia.

1. Przelicz sieć na podstawie wykonań i oblicz długości ścieżek, aby wskazać ścieżkę krytyczną.
2. Przypisz opóźnienie nabrzeża i opóźnienie pogłębiania do ich ścieżek oraz osobno określ skutki dla bramki.
3. Śledź zużycie zapasu według ścieżek i obejmij ścieżki bliskie krytycznym statusem obserwacji.
4. Wyceń warianty odzyskania: praca nocna, przygotowanie równoległe, etapowane uruchomienie, przesunięcie daty.
5. Przedstaw warianty operacjom portowym z podaniem skutków dla kosztów, ryzyka, jakości i zapasu.
6. Zapisz wybrane odzyskanie, aktualizuj prognozy co tydzień i zachowaj nienaruszony bazowy zapis odchylenia.

```text
kontrola ścieżki krytycznej (obliczenia)
data stanu: koniec tygodnia 30; zatwierdzona bramka uruchomienia: tydzień 48
kalendarz: 5 dni roboczych w tygodniu; zależności koniec-początek; bez wyprzedzeń i opóźnień; bez poziomowania zasobów
produkcja żurawi: koniec w tygodniu 30; transport: 6 tygodni, koniec w tygodniu 36
wzmocnienie/gotowość nabrzeża: bazowo koniec w tygodniu 36; bieżąca prognoza: tydzień 38, opóźnienie 2 tygodnie
montaż czeka na transport i gotowość nabrzeża; trwa 6 tygodni, od tygodnia 38 do 44
uruchomienie: 2 tygodnie; obecny koniec ścieżki kontrolującej: tydzień 46
bazowa ścieżka kontrolująca: 30 + max(6 transport, 6 gotowość nabrzeża) + 6 montaż + 2 uruchomienie = 44 tygodnie
zapas bazowej bramki: 48 - 44 = 4 tygodnie = 20 dni roboczych
bieżący zapas bramki: 48 - 46 = 2 tygodnie = 10 dni roboczych; dotychczasowe opóźnienie zużyło 10 z 20 dni
kolejne 10 dni roboczych doprowadza do tygodnia 48; każde dalsze opóźnienie przekracza bramkę bez odzyskania czasu lub zmiany
zapas gałęzi transportu względem nabrzeża: tydzień 38 - tydzień 36 = 2 tygodnie = 10 dni roboczych
ścieżka nabrzeża: bazowo tydzień 42 + 3 dni robocze = prognoza tydzień 42.6
zapas ścieżki nabrzeża do bramki: 48 - 42.6 = 5.4 tygodnia = 27 dni roboczych
zapas ścieżki nabrzeża względem ścieżki kontrolującej: 46 - 42.6 = 3.4 tygodnia = 17 dni roboczych
```

Wyliczenie pokazuje, że opóźnienie nabrzeża zużywa połowę pierwotnego marginesu do bramki, pozostawiając zewnętrzny kamień milowy 48. tygodnia nienaruszonym. Transport statkiem i gotowość nabrzeża są równoległymi poprzednikami, więc dwutygodniowa różnica między ich bieżącymi prognozami zakończenia stanowi zapas względny w sieci dla transportu. Ścieżka stanowiska ma 27 dni roboczych do bramki i 17 dni roboczych względem bieżącego ukończenia w 46. tygodniu. Wartości te pozwalają radzie operacyjnej przetestować, które opóźnienie stałoby się sterujące jako następne. Każda propozycja odzyskania nadal wymaga przeglądu zasobów i jakości przed zobowiązaniem.

| Ścieżka | Długość | Skutek dla bramki |
|---|---|---|
| Transport i gotowość nabrzeża, równolegle | Transport tydzień 36, nabrzeże gotowe tydzień 38 | Gałąź transportu ma 10 dni roboczych zapasu względnego |
| Montaż i uruchomienie | Start tydzień 38, koniec tydzień 46 | Pozostaje 10 dni roboczych do bramki w 48. tygodniu |
| Prace na stanowisku | Baza tydzień 42, prognoza tydzień 42,6 | 17 dni roboczych zapasu względnego, 27 do bramki |
| Przyrosty oprogramowania | Wyrównane do integracji | Chronione przez wariant etapowania |

## Typowe błędy do uniknięcia

- **Najgłośniejsze opóźnienie jako pierwsze.** Uwaga na spotkaniu podąża za głośnością skarg zamiast za logiką sieciową.
- **Zapas wydawany po cichu.** Nieśledzone zużycie zamienia zdrowe ścieżki w krytyczne bez ostrzeżenia.
- **Odzyskiwanie bez wyceny.** Niewycenione skracanie wymienia ryzyko harmonogramu na porażkę jakościową.
- **Aktualizacje wyłącznie miesięczne.** Przekroczenia progów odkryte późno tracą tanie okno odzyskania.
- **Rozmywanie odchylenia zmianą bazy.** Wymazanie pierwotnych dat niszczy rozliczalność i uczenie się.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Monitorowanie ścieżki krytycznej i przebieg kompresji harmonogramu",
  "caption": "Ochrona kamieni milowych przez śledzenie zapasu czasu, odchyleń i kontrolowanych wariantów kompresji.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "Ścieżka krytyczna",
      "sub": "Zapas ścieżki i bramki"
    },
    {
      "id": "var",
      "label": "Odchylenie harmonogramu",
      "sub": "Wykonanie wobec bazy"
    },
    {
      "id": "comp",
      "label": "Warianty kompresji",
      "sub": "Crashing lub Fast Track"
    },
    {
      "id": "upd",
      "label": "Rebazowanie / Monitor",
      "sub": "Kontrole ryzyka i kosztu"
    }
  ],
  "steps": [
    {
      "label": "1. Monitorowanie ścieżki krytycznej",
      "note": "Porównaj najdłuższą prognozowaną ścieżkę z bramką 48. tygodnia; bieżące ukończenie w 46. tygodniu zostawia 10 dni roboczych marginesu bramki.",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. Pomiar odchylenia",
      "note": "W 30. tygodniu zapisz prognozę gotowości nabrzeża w 38. tygodniu wobec jej bazy z 36. tygodnia i odśwież daty ścieżek.",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. Ocena kompresji",
      "note": "Oceniaj skracanie (crashing) lub prowadzenie równoległe (fast tracking) dopiero po sprawdzeniu logiki poprzedników, dostępności zasobów, kosztu i ryzyka poprawek.",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. Aktualizacja i komunikacja",
      "note": "Prognoza to tydzień 46 wobec niezmienionej bramki 48. tygodnia; eskaluj, jeśli prognozowany margines zbliża się do zera.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict Sponsor żąda odzyskania dwóch tygodni przy sztywnym terminie startu. Rozważasz **prowadzenie równoległe (fast tracking)** dwóch kolejnych faz (prowadzenie przeglądu bezpieczeństwa równolegle z kodowaniem funkcji). Jaki kompromis musisz zasygnalizować najpierw?
**Fast tracking** unika natychmiastowego dodatkowego kosztu etatów w porównaniu ze **skracaniem (crashing)**, lecz podnosi ryzyko **poprawek, usterek oraz przeoczonych ustaleń zgodności**. Udokumentuj wzrost ryzyka i uzyskaj podpis sponsora przed przystąpieniem do prac.
:::

:::warning Skracaj wyłącznie czynności na ścieżce krytycznej
Dokładanie nadgodzin lub zasobów do zadania z dużym zapasem czasu wydaje dodatkowe pieniądze bez skrócenia daty zakończenia projektu choćby o jeden dzień.
:::

### Uczciwe komunikowanie wariantów odzyskania

Gdy poślizg na ścieżce krytycznej zagraża zobowiązanemu kamieniowi milowemu, przedstaw sponsorom konkretne alternatywy odzyskania porównujące dodatkowy koszt (**crashing**), podwyższone ryzyko poprawek (**fast tracking**), etapowane wydanie zakresu (**de-scoping**) albo skorygowaną datę bazową. Przejrzyste kompromisy budują trwałe zaufanie i zapobiegają niewykonalnym harmonogramom nadgodzin.

:::exam-lens Co sprawdza zakres ECO z lipca 2026
- Analizować odchylenia przez logikę sieciową oraz wyliczone długości ścieżek.
- Śledzić zapas czasu na ścieżkę jako wspólną własność z progami obserwacji.
- Wyceniać warianty odzyskania wobec bramki z podaniem kosztu i ryzyka jakościowego.
- Aktualizować co tydzień na wykonaniach i utrzymywać bazowe odchylenie widoczne pod kontrolą zmian.
:::

## Nota źródłowa

Artykuł PMI [Scheduling 101](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) opisuje najdłuższą ścieżkę przez sieć czynności oraz potrzebę przeglądania ścieżek o niskim zapasie. Wyliczone czasy trwania i bramka są założeniami dla tego przypadku. Zweryfikuj rzeczywiste kalendarze, powiązania, ograniczenia i przydziały zasobów w zatwierdzonym harmonogramie przed zobowiązaniem się do daty odzyskania.
