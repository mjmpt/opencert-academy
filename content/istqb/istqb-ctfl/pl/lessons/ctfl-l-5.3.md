---
id: ctfl-l-5.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.3]
lang: pl
title: "Monitorowanie, sterowanie, zakończenie, metryki i raportowanie testów"
summary: "Łączenie danych monitorowania z dyrektywami sterującymi, przypominanie siedmiu kategorii metryk, porównywanie raportów postępu i zakończenia testów oraz dobór kanałów komunikacji do odbiorców."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://docs.gitlab.com/ci/testing/unit_test_reports/
    title: "Unit test reports (GitLab Docs)"
    checked: '2026-12-30'
    expect: ["unit test", "junit", "pipeline", "report"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Zmiana sygnałów w połowie sprintu w zespole SaaS obsługującym listy płac
W połowie dwutygodniowego sprintu wykres wykonania automatycznych testów wzrasta z 40% do 75%, więc kierownictwo zakłada, że wydanie wyprzedza harmonogram. Panel CI pokazuje jednak 14 nowych, poważnych defektów obliczania podatków oczekujących na analizę, dwie niedziałające od nocy środowiska oraz brak wykonania skryptów wysokiego ryzyka dotyczących podatków stanowych. Testerzy wybrali szybkie ścieżki poprawne. Sam procent wykonania wyglądał zachęcająco, ale słabe metryki i raportowanie ukryły ryzyko wydania.
:::

## Monitorowanie, sterowanie i zakończenie

Trzy powiązane działania zarządcze utrzymują zgodność testowania z celami projektu na każdym etapie cyklu życia:

- **Monitorowanie testów** stale zbiera faktyczne dane o postępie testów, jakości produktu, ryzyku, defektach i wykorzystaniu zasobów. Porównuje rzeczywiste działania z planem testów i sprawdza spełnienie kryteriów wyjścia, na przykład celów pokrycia ryzyka, wymagań lub kryteriów akceptacji. Monitorowanie dostarcza informacji do decyzji, ale samo nie zmienia planu.
- **Sterowanie testami** reaguje na dane monitorowania przez wydawanie **dyrektyw sterujących**, czyli konkretnych wskazówek i korekt prowadzących do skutecznego i sprawnego testowania. Można zmienić priorytet testów, gdy zidentyfikowane ryzyko staje się aktywnym problemem, ponownie sprawdzić kryteria wejścia obiektu testowego po kolejnych poprawkach, skorygować harmonogram po opóźnieniu środowiska, przydzielić specjalistów do wąskiego gardła albo poprosić kierownictwo o zmianę kryteriów wyjścia, jeśli zakres naprawdę się zmienił.
- **Zakończenie testów** przypada na koniec kamienia milowego, iteracji, poziomu testów lub projektu. Zespół gromadzi i archiwizuje produkty pracy związane z testowaniem, potwierdza obsługę albo odroczenie defektów, zapisuje wnioski dla kolejnych wydań, ocenia przebieg względem pierwotnego planu i przygotowuje raport końcowy.

Przykładowo panel może wykazać spadek liczby wykonanych testów, co jest informacją z monitorowania. Decyzja o przeniesieniu dwóch testerów do obszaru opóźnionego stanowi dyrektywę sterującą. Po zakończeniu cyklu archiwizuje się wyniki, zapisuje pozostałe defekty i ocenia, czy spełniono kryteria wyjścia. Bez monitorowania sterowanie jest zgadywaniem. Bez sterowania monitorowanie sprowadza się do wykresów, na które nikt nie reaguje.

## Metryki używane w testowaniu

Aby monitorować obiektywnie, zespoły zbierają ilościowe **metryki testowe**, a nie polegają wyłącznie na intuicji (FL-5.3.1, K1). CTFL v4.0 wskazuje siedem grup:

| Kategoria | Pytanie | Przykładowe pomiary |
|---|---|---|
| **Postęp projektu** | Czy praca projektu idzie zgodnie z planem? | Ukończenie zadań, wykorzystanie zasobów, nakład względem budżetu |
| **Postęp testów** | Jak daleko zaszły planowane działania? | Odsetek wykonanych przypadków, wyniki pozytywne/negatywne/zablokowane, automatyzacja |
| **Jakość produktu** | Czy oprogramowanie spełnia cele jakościowe? | Dostępność, średni czas odpowiedzi, niezawodność, średni czas między awariami |
| **Defekty** | Jaka jest liczba, tendencja i skuteczność wykrywania? | Wykryte i naprawione defekty, gęstość, DDP, otwarte defekty według ważności |
| **Ryzyko** | Ile ryzyka produktu pozostaje bez reakcji? | Ryzyko rezydualne, nieprzetestowane obszary wysokiego ryzyka, ograniczone ryzyko krytyczne |
| **Pokrycie** | Jak dokładnie sprawdzono podstawę testów lub kod? | Pokrycie wymagań, historyjek, kryteriów akceptacji, instrukcji i gałęzi |
| **Koszt** | Czy budżet testów jest wykorzystywany ekonomicznie? | Koszt testowania, koszt wykrytego defektu, koszt jakości: zapobiegania, oceny i awarii |

Typową pułapką jest poleganie na **pojedynczej efektownej metryce**. Wykonanie 75% testów niewiele mówi, jeśli obejmują niskie ryzyko, a nie uruchomiono testów podatków stanowych. Należy łączyć metryki postępu z **ryzykiem**, **defektami** i **pokryciem**, aby pokazać, czy wykonana praca obejmuje ważne obszary. Podobnie sama liczba „znalezionych błędów” bez uwzględnienia ważności i **procentu wykrywania defektów** (DDP), czyli udziału błędów wykrytych przed wydaniem wobec tych zgłoszonych przez klientów, może nagradzać rejestrowanie błahych literówek i ukrywać awarie produkcyjne. Metryka jest użyteczna, gdy pomaga podjąć decyzję, a nie wtedy, gdy tylko wygląda dobrze na wykresie.

:::predict Zespół chwali się pokryciem instrukcji kodu 92% w automatycznych testach jednostkowych CI, lecz co miesiąc klienci zgłaszają błędne potrącenia z list płac. Jakie dwa spojrzenia metryczne mogłyby ujawnić problem?
Po pierwsze, **pokrycie wymagań i ryzyka** może być niepełne, jeśli reguły podatkowe i przypadki brzegowe nie zostały przetestowane. Po drugie, **metryki defektów**, takie jak DDP i liczba defektów, które przedostały się na produkcję, pokazują, czy testy wykrywają istotne błędy zamiast tylko wykonywać kod bez mocnych asercji.
:::

## Raport postępu a raport zakończenia testów

Raportowanie przekształca metryki w informacje dopasowane do decyzji ludzi (FL-5.3.2, K2). CTFL v4.0 wyróżnia dwa główne raporty. W ISO/IEC/IEEE 29119-3 raport postępu nazywa się też raportem stanu testów.

| Cecha | Raport postępu testów | Raport zakończenia testów |
|---|---|---|
| **Kiedy powstaje** | Okresowo podczas monitorowania i sterowania (codziennie, co sprint lub tydzień) | Raz po zakończeniu projektu, wydania, poziomu lub cyklu, najlepiej po spełnieniu kryteriów wyjścia |
| **Cel** | Wspiera **sterowanie**: wcześnie wykrywa odchylenia wymagające korekt zakresu, obsady, planu lub harmonogramu | Podsumowuje pracę, ocenia jakość względem celów i kryteriów wyjścia, wspiera kolejne cykle |
| **Dane** | Narzędzia śledzenia, CI, rejestr defektów, dzienniki środowiska | Zebrane raporty postępu, końcowy backlog defektów, pokrycie i retrospektywa |
| **Treść** | Okres, postęp względem planu, odchylenia, przeszkody i obejścia, metryki, zmiany ryzyka, testy planowane na następny okres | Podsumowanie dla kierownictwa, ocena względem planu, odchylenia, przeszkody, metryki, nierozwiązane ryzyko i defekty, **wnioski** |
| **Forma** | Częsty, często lekki lub nieformalny | Sformalizowany szablon, archiwizowany po kamieniu milowym |

Oba raporty zawierają metryki, przeszkody i odchylenia, więc egzamin sprawdza ich **różnice**. Raport postępu ma określony okres sprawozdawczy i pokazuje odchylenia od planu, bieżące blokady oraz działania zaplanowane na najbliższy okres. Taka informacja wspiera bieżące sterowanie i pozwala odbiorcom reagować, zanim opóźnienie lub ryzyko narosną. Tylko raport postępu opisuje testy planowane na *następny okres*. Raport zakończenia podsumowuje cały zakończony wysiłek, ocenia osiągnięcie celów i kryteriów wyjścia, wykazuje nierozwiązane ryzyko oraz defekty przenoszone do dalszej pracy, a także dokumentuje **wnioski z doświadczeń**. Te wnioski mogą poprawić przyszłe estymaty, planowanie zasobów i proces testowania. Raport końcowy powinien odróżniać wynik testowania od oceny jakości produktu, ponieważ samo zakończenie zaplanowanych testów nie oznacza automatycznie, że ryzyko produktu jest akceptowalne.

## Dopasowanie komunikacji stanu do odbiorców

Nawet dokładny raport zawodzi, jeśli ma niewłaściwy format, częstotliwość lub nadmiar niezrozumiałego żargonu (FL-5.3.3, K2). Główne kanały to:

1. **Komunikacja ustna**: daily, rozmowy przy biurku, krótkie spotkania i przeglądy sprintu. Jest szybka i interaktywna, ale decyzje trzeba zapisać.
2. **Panele**: widoki potoków CI/CD, raporty testów JUnit, tablice Kanban i wykresy spalania sprintu. Zapewniają bieżącą przejrzystość, jeśli odbiorcy rozumieją znaczenie kolorów.
3. **Kanały elektroniczne**: wątki czatu, wiadomości i e-mail. Dobre dla pracy asynchronicznej i eskalacji, ale mogą być hałaśliwe.
4. **Dokumentacja online**: wiki, wersjonowane podsumowania i strony gotowości wydania jako wspólne źródło defektów, decyzji ryzyka i dowodów.
5. **Raporty formalne**: ustrukturyzowane dokumenty postępu i zakończenia według ISO/IEC/IEEE 29119-3 lub szablonów regulowanych branż.

Dobór kanału i szczegółowości zależy od **potrzeb odbiorców**, strategii testów organizacji, obowiązków regulacyjnych i struktury zespołu:

- **Współpracownicy, programiści i testerzy** korzystają z bieżących paneli CI, krótkich ustaleń ustnych i bezpośrednich odnośników do nieudanych logów testów. Mogą wtedy szybko znaleźć przyczynę problemu.
- **Właściciele produktu i interesariusze biznesowi** potrzebują informacji o gotowości funkcji, otwartych defektach widocznych dla użytkowników, pozostałym ryzyku produktu i spełnieniu kryteriów akceptacji. Surowe ślady stosu lub liczba testów jednostkowych zwykle nie odpowiadają na ich pytania.
- **Kierownictwo i rady zarządzające wydaniem** potrzebują zwięzłych trendów: decyzji go/no-go względem kryteriów wyjścia, odchyleń kosztu i harmonogramu, krytycznego ryzyka oraz dowodów zgodności z regulacjami.
- **Zespoły rozproszone lub pracujące w różnych strefach czasowych** częściej opierają się na pisemnych podsumowaniach elektronicznych, dokumentacji online i raportach formalnych. Nie mogą polegać na rozmowach przy biurku, które nie docierają do osób śpiących w innej strefie czasowej.

:::warning Metryki mają pomagać w diagnozie, nie karać
Premie oparte bezpośrednio na liczbie defektów lub szybkości testowania zniekształcają zachowania: programiści przestają jawnie zgłaszać błędy, a testerzy rozbudowują zestawy, aby zwiększyć liczbę pozytywnych wyników. Każdą metrykę przedstawiaj jako dowód wspierający decyzje o ograniczeniu ryzyka i usprawnieniu dostarczania.
:::

## Przykład raportu dla sprintu płacowego

Uczciwy raport zastępuje mylący nagłówek „75% wykonano” informacjami, na które można zareagować:

- **Stan względem planu**: 75% przypadków wykonanych, ale opóźnienie w obszarze wysokiego ryzyka, bo skrypty podatków stanowych (0%) blokują dwa środowiska.
- **Metryki**: 14 nowych poważnych defektów podatkowych, średnia naprawa 36 godzin, pokrycie wymagań kluczowych obliczeń 22%.
- **Przeszkody i obejście**: nocne zadania synchronizacji staging DB nie powiodły się; DevOps odtwarza migawkę do 13:00, a testerzy lokalnie sprawdzają obliczenia bez stanu.
- **Nowe ryzyko**: opóźnione testy podatków stanowych zwiększają ryzyko złych potrąceń kwartalnych; potrzebne są szybkie odtworzenie środowiska i zmiana priorytetów.
- **Następny okres i dyrektywa**: wstrzymać kontrole interfejsu o niskim ryzyku, skierować dwóch testerów do podatków po przywróceniu staging i ocenić gotowość 48 godzin przed wdrożeniem.

:::exam-lens Rozróżnienia z sekcji 5.3
**Monitorowanie testów** zbiera informacje, a **sterowanie testami** wydaje korekty. Zmiana kolejności, przydział zasobów i rewizja kryteriów to sterowanie. Raport postępu wskazuje **testy na następny okres**, raport zakończenia zawiera **wnioski i ocenę kryteriów wyjścia**. Komunikację należy dopasować do odbiorców i ich rozmieszczenia geograficznego.
:::
