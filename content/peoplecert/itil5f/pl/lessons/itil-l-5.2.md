---
id: itil-l-5.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.2]
lang: pl
title: "Mapowanie i zarządzanie strumieniem wartości"
summary: "Wyjaśnij cel mapowania i zarządzania, relację między nimi oraz elementy użytecznej mapy."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Przegląd oczekiwania na wózek przy wypisie ze szpitala
Po zimie z długim oczekiwaniem na wózki w oddziale ratunkowym zespół szpitala narysował proces wypisu pacjenta na tablicy w sali konferencyjnej: dwanaście pól i trzy strzałki. Nikt nie zapisał rzeczywistego czasu pracy, czasu oczekiwania w kolejce, właścicieli kroków ani częstotliwości, z jaką apteka odsyłała podsumowania wypisu na oddziały z powodu brakujących podpisów dawkowania. Dwa miesiące później tablica była nieaktualna, a wąskie gardła się przesunęły. Przekształcenie statycznego plakatu w silnik operacyjny wymaga połączenia **mapowania strumienia wartości** z bieżącym **zarządzaniem strumieniem wartości**.
:::




:::predict Przed sprawdzeniem: Dlaczego mapowanie strumienia wartości osobno zapisuje aktywny czas pracy i czas oczekiwania w kolejce dla każdego kroku?
W wielu przepływach IT i usług większość całkowitego czasu zajmuje oczekiwanie na przekazanie. Połączenie pracy i oczekiwania w jedną liczbę ukrywa kolejki i skłania do przyspieszania wpisywania danych zamiast usuwania opóźnień i poprawek.
:::


## Co trzeba wiedzieć

### Mapowanie uwidacznia przepływ i pozwala go mierzyć

Mapowanie strumienia wartości zapisuje etapy, przez które przechodzi zapotrzebowanie, kolejki między etapami, przekazania pracy oraz czas realizacji i oczekiwania na każdym etapie. Dobra mapa osobno mierzy czas pracy i czas oczekiwania, ponieważ oczekiwanie zwykle dominuje w całkowitym czasie przepływu i ukrywa się przy przekazaniach. Zaznacza też pętle ponownej pracy, gdy brakujące informacje powodują cofnięcie zadania. Celem jest lepsze podejmowanie decyzji: wysiłek doskonalący należy skierować na zmierzone ograniczenie, a nie na najgłośniejszą skargę.

Oceniając mapę, sprawdź, czy zapisano czasy, kolejki i osoby odpowiedzialne. Schemat z samymi polami, bez pomiarów, wyraża opinię, a nie przedstawia mapę stanu obecnego.

### Zarządzanie podtrzymuje doskonalenie strumienia po sporządzeniu mapy

Zarządzanie strumieniem wartości to ciągła dyscyplina polegająca na przeglądaniu wskaźników przepływu, usuwaniu przeszkód i dostosowywaniu strumienia w miarę zmian zapotrzebowania i przepustowości. Mapowanie odpowiada na pytania: gdzie jesteśmy teraz i dokąd chcemy dojść. Zarządzanie odpowiada na pytania: jak strumień działa w tym tygodniu, co się zmieniło i które ograniczenie należy teraz usunąć. Zespoły, które mapują proces tylko raz i później nim nie zarządzają, zwykle obserwują, jak ograniczenie przenosi się na kolejny etap, podczas gdy ich usprawnienia nadal dotyczą poprzedniego.

Wybierz odpowiedź odnoszącą się do zarządzania, gdy scenariusz dotyczy cotygodniowych przeglądów, przemieszczających się wąskich gardeł albo mapy, która przestała odzwierciedlać rzeczywistość.

### Elementy użytecznej mapy strumienia wartości

Użyteczna mapa pokazuje zdarzenie wyzwalające, wszystkie kolejne etapy, osobę odpowiedzialną za każdy etap, wielkość kolejek lub czas oczekiwania, czas pracy, przekazania wraz z ich wskaźnikami niepowodzeń oraz końcową miarę wyniku. Oznacza etapy wspierające i dostawców zewnętrznych równie starannie jak etapy wewnętrzne. Daty i źródła danych mają znaczenie, ponieważ mapa narysowana z pamięci w styczniu może prowadzić do błędnych decyzji w czerwcu. Ostatnim elementem jest zestaw miar: całkowity czas przepływu, przepustowość, wskaźnik ponownej pracy i jakość wyniku.

Jeśli wariant odpowiedzi egzaminacyjnej wymienia elementy mapy, wybierz pełny zestaw: etapy, osoby odpowiedzialne, oczekiwanie, przekazania, ponowną pracę i wskaźniki wyniku, każdy powiązany ze źródłem danych.

### Projektowanie stanu przyszłego wynika ze zmierzonego ograniczenia

Po zmierzeniu stanu obecnego zespół projektuje stan przyszły, który usuwa blokujące ograniczenie, zabezpiecza je kryteriami wejścia i limitami pracy oraz określa oczekiwane skrócenie czasu przepływu. Małe, odwracalne zmiany sprawdzone w rzeczywistym strumieniu są lepsze niż szeroko zakrojone przeprojektowanie wymyślone na warsztatach. Każda zmiana stanu przyszłego otrzymuje osobę odpowiedzialną i termin przeglądu, dzięki czemu mapa staje się narzędziem zarządzania, a nie tylko analizy. Wypisy ze szpitala usprawniły się dopiero wtedy, gdy zmierzono i poprawiono jakość podsumowań na etapie oddziału, ograniczając ich zwroty, które ponownie zapełniały kolejkę.

Każde twierdzenie dotyczące stanu przyszłego powiąż ze zmierzoną wartością stanu obecnego. Korzyści bez pomiarów są tylko nadziejami, a odpowiedzi egzaminacyjne rzadko przedkładają nadzieje nad dowody.

Weryfikacja wymaga nowej obserwacji, a nie pamięci o właśnie wprowadzonej zmianie. Otwórz ponownie rekord zgłoszenia dotyczącego strumienia wypisów ze szpitala i porównaj w tych samych polach wartość początkową, podjęte działanie i wartość końcową. Sprawdź również trwałość zmiany, a nie tylko jej bezpośredni rezultat: ustawienie zapisane w niewłaściwym miejscu, rola przyznana niewłaściwej grupie lub dokument połączony z niewłaściwym rekordem usługi mogą przejść pobieżną kontrolę, ale zawiodą podczas kolejnego audytu lub incydentu. Sprawdź też powiązane rekordy. Jeśli zmienił się rekord dostawcy, potwierdź, że rekord konsumenta usługi nadal wskazuje aktualną umowę. Jeśli zmieniła się mapa strumienia wartości, potwierdź, że osoba odpowiedzialna i bieżące liczby etapów nadal zgadzają się z tablicą zespołu. Jeśli zaktualizowano przewodnik po praktyce, potwierdź, że lokalna procedura wskazuje nową wersję, a nie pobraną kopię, za którą nikt już nie odpowiada. Zapisz dokładne sprawdzone źródło, datę i pole potwierdzające powodzenie, aby osoba kontrolująca mogła powtórzyć weryfikację bez proszenia cię o ponowne logowanie. Ten nawyk zamienia wiarygodnie brzmiącą odpowiedź w dowód, a to właśnie dowody są premiowane w odpowiedziach egzaminacyjnych, gdy dwa warianty wydają się pomocne, ale tylko jeden odpowiada wskazanemu celowi, zakresowi i ograniczeniu.

## Jak to działa w praktyce

Zbuduj mapę stanu obecnego dla wypisów ze szpitala, a następnie zaprojektuj stan przyszły i zarządzaj nim.

1. Prześledź dwadzieścia niedawnych wypisów od początku do końca i na podstawie zapisów systemowych zmierz każdy etap oraz kolejkę.
2. Na mapie każdego etapu dodaj osoby odpowiedzialne, liczbę nieudanych przekazań i przyczyny zwrotów.
3. Opublikuj stan obecny, rozdzielając całkowity czas przepływu na czas pracy i czas oczekiwania dla każdego etapu.
4. Zaprojektuj stan przyszły wokół etapu z najdłuższym oczekiwaniem i ustal dla niego kryteria wejścia.
5. Wyznacz osobę odpowiedzialną za strumień i cotygodniowy przegląd śledzący całkowity czas przepływu, przepustowość i ponowną pracę.
6. Aktualizuj mapę po każdej zmianie, aby kolejna decyzja o ograniczeniu opierała się na aktualnych pomiarach.

```text
Wypisy ze szpitala. Tygodniowy przegląd mapy strumienia wartości (VSM)
- Od zlecenia wypisu przez lekarza do zwolnienia łóżka mijało 265 minut. Teraz wystarcza 175 minut.
- Odsetek dokumentów z oddziału, które apteka przyjmuje bez poprawek (%C&A), wzrósł z 62% do 91%.
- Po zakończeniu pracy apteki pacjenci czekają na transport nawet 95 minut przy zmianie personelu o 16:00.
- Odsetek nieplanowanych powrotów do szpitala w ciągu 7 dni nie rośnie. Zespół pilnuje, by nie wypisywać chorych zbyt wcześnie.
```

Zwróć uwagę, jak te elementy zmieniają plakat w narzędzie. Osoby odpowiedzialne sprawiają, że można działać na poszczególnych etapach, pomiary oczekiwania ujawniają rzeczywiste ograniczenie, a cotygodniowy rytm zarządzania pozwala zachować rzetelność mapy, gdy ograniczenie się przesuwa. Ta relacja ma znaczenie na egzaminie: mapowanie służy diagnozie, a zarządzanie podtrzymuje doskonalenie. Scenariusze, które chwalą jednorazowe mapowanie, ale pomijają późniejsze przeglądy przepływu, opisują niepełne zarządzanie strumieniem wartości.

| Element mapy | Co zapisać | Na jakie pytanie odpowiada |
|---|---|---|
| Etapy i osoby odpowiedzialne | Kolejność oraz odpowiedzialny zespół lub dostawca | Dokąd trafia praca i kto odpowiada za każdy etap? |
| Czasy i kolejki | Czas pracy, czas oczekiwania i wielkość kolejki dla każdego etapu | Gdzie faktycznie narasta czas przepływu? |
| Przekazania i ponowna praca | Liczby niepowodzeń i przyczyny zwrotów | Na których etapach pogarsza się jakość? |
| Miary wyniku | Całkowity czas przepływu, przepustowość, jakość wyniku | Czy strumień poprawia się z perspektywy konsumenta? |

## Podsumowanie

- Strumień wypisów ze szpitala: zacznij od wskazanego wyniku, wyznacz osobę odpowiedzialną i sprawdź rekord potwierdzający rezultat.
- **Mapowanie uwidacznia przepływ i pozwala go mierzyć**: mapowanie strumienia wartości zapisuje etapy, przez które przechodzi zapotrzebowanie, kolejki między etapami, przekazania pracy oraz czas realizacji i oczekiwania na każdym etapie.
- **Zarządzanie podtrzymuje doskonalenie strumienia po sporządzeniu mapy**: zarządzanie strumieniem wartości to ciągła dyscyplina polegająca na przeglądaniu wskaźników przepływu, usuwaniu przeszkód i dostosowywaniu strumienia w miarę zmian zapotrzebowania i przepustowości.
- **Elementy użytecznej mapy strumienia wartości**: użyteczna mapa pokazuje zdarzenie wyzwalające, wszystkie kolejne etapy, osobę odpowiedzialną za każdy etap, wielkość kolejek lub czas oczekiwania, czas pracy, przekazania wraz z ich wskaźnikami niepowodzeń oraz końcową miarę wyniku.
- **Projektowanie stanu przyszłego wynika ze zmierzonego ograniczenia**: po zmierzeniu stanu obecnego zespół projektuje stan przyszły, który usuwa blokujące ograniczenie, zabezpiecza je kryteriami wejścia i limitami pracy oraz określa oczekiwane skrócenie czasu przepływu.
- Zamknij zgłoszenie dopiero wtedy, gdy nowa kontrola potwierdzi osiągnięcie celu, a dowód zostanie zapisany w rekordzie.


```oca-walkthrough
{
  "id": "itil-l-5-2-vsm-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Stream Mapping & Management",
  "title": "Strumień wartości wypisu ze szpitala: ukryte oczekiwanie i poprawki",
  "caption": "Oddzielenie czasu pracy od oczekiwania w kolejce oraz poprawek po odesłaniu ujawnia rzeczywiste ograniczenie wypisu, aby cotygodniowy przegląd wskazał właściwy krok.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    {
      "id": "trig",
      "role": "Wyzwalacz",
      "label": "Decyzja o wypisie"
    },
    {
      "id": "ward",
      "role": "Krok 1 (oddział)",
      "label": "Podsumowanie wypisu"
    },
    {
      "id": "pharm",
      "role": "Krok 2 (apteka)",
      "label": "Wydanie leków"
    },
    {
      "id": "trans",
      "role": "Krok 3 (dostawca)",
      "label": "Transport pacjenta"
    },
    {
      "id": "bed",
      "role": "Wynik",
      "label": "Łóżko zwolnione"
    }
  ],
  "edges": [
    {
      "from": "trig",
      "to": "ward",
      "label": "oczekiwanie 25 min"
    },
    {
      "from": "ward",
      "to": "pharm",
      "label": "38% odesłanych podsumowań"
    },
    {
      "from": "pharm",
      "to": "trans",
      "label": "oczekiwanie 95 min"
    },
    {
      "from": "trans",
      "to": "bed",
      "label": "bez błędów i gotowe"
    }
  ],
  "steps": [
    {
      "label": "1. Oprzyj mapę na wyzwalaczu i zmierzonym stanie obecnym",
      "note": "Prześledź 20 ostatnich wypisów na podstawie rzeczywistych znaczników czasu, nie domysłów. Na każdym kroku oddziel minuty pracy od minut oczekiwania w kolejce.",
      "activeNodes": [
        "trig",
        "ward"
      ],
      "activeEdge": "trig->ward",
      "states": {
        "trig": "Akceptacja klinicysty",
        "ward": "Praca 15 min / oczekiwanie 25 min"
      },
      "badge": "Pola bez zmierzonych czasów to opinie, nie mapa"
    },
    {
      "label": "2. Ujawnij zmierzone ograniczenie i pętlę poprawek",
      "note": "Pomiar pokazuje, że 38% podsumowań oddziałowych wraca z apteki z powodu brakujących podpisów, ponownie zapełnia kolejki i dodaje ponad 95 minut opóźnienia w dalszym procesie.",
      "activeNodes": [
        "ward",
        "pharm"
      ],
      "activeEdge": "ward->pharm",
      "states": {
        "pharm": "Znaleziono pętlę poprawek"
      },
      "badge": "Poprawa kompletności danych na oddziale szybko skraca kolejkę apteki"
    },
    {
      "label": "3. Uwzględnij dostawców zewnętrznych i przekazania wspierające",
      "note": "Zewnętrzne planowanie transportu pacjentów ma własnego właściciela i czas oczekiwania, dzięki czemu widać jego ograniczenia obok pracy oddziałów szpitalnych.",
      "activeNodes": [
        "pharm",
        "trans"
      ],
      "activeEdge": "pharm->trans",
      "states": {
        "trans": "Monitorowane SLA dostawcy"
      },
      "badge": "Pominięcie dostawców ukrywa rzeczywiste oczekiwanie konsumenta"
    },
    {
      "label": "4. Co tydzień zarządzaj stanem docelowym, gdy ograniczenia się przesuwają",
      "note": "Właściciel strumienia co tydzień przegląda całkowity czas przepływu, odsetek odesłań i tempo zwalniania łóżek. Aktualizuje mapę, gdy wąskie gardło przesuwa się z apteki do transportu.",
      "activeNodes": [
        "trans",
        "bed"
      ],
      "activeEdge": "trans->bed",
      "states": {
        "bed": "Cotygodniowy przegląd VSM"
      },
      "badge": "Mapowanie raz diagnozuje; zarządzanie stale usprawnia przepływ"
    }
  ]
}
```

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-5.2
- Odróżniaj **mapowanie strumienia wartości** (tworzenie mierzalnej widoczności stanu obecnego i przyszłego) od **zarządzania strumieniem wartości** (bieżący rytm przeglądu miar przepływu i rozwiązywania przesuwających się ograniczeń).
- Pamiętaj o podstawowych elementach mapy: **wyzwalacz**, **kroki i właściciele** (w tym kroki wspierające i dostawcy), **czasy pracy i oczekiwania**, **przekazania i pętle poprawek**, **źródła danych z datą** i **miary wyników**.
- Zmieniaj stan przyszły na podstawie **zmierzonych ograniczeń w szczycie**, sprawdzanych iteracyjnie, a nie statycznych szkiców z tablicy ani średnich z okresów małego ruchu.
:::
