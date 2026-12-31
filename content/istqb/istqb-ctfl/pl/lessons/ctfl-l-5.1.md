---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: pl
title: "Planowanie testów, wkład w planowanie iteracji oraz kryteria wejścia i wyjścia"
summary: "Tworzenie planu testów obejmującego zakres, harmonogram, ryzyko i podejście; wyjaśnianie wkładu testerów w planowanie wydania i iteracji; porównywanie kryteriów wejścia (Definition of Ready) i wyjścia (Definition of Done)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: ["Definition of Done", "Product Backlog", "Increment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Spór o gotowość do wydania u regionalnego przewoźnika kolejowego
Operator kolei podmiejskiej planuje kwartalną aktualizację aplikacji biletowej, która doda naliczanie limitu opłat przy zbliżeniowym wejściu do pojazdu oraz walidację biletów offline. Trzy tygodnie przed wdrożeniem lider programistów ogłasza zakończenie zamrażania funkcji i prosi QA o zgodę na produkcję. Lider testów odmawia: sprzęt walidatorów do staging dotarł dwa dni wcześniej, trzy kluczowe historyjki API nie mają uzgodnionych kryteriów akceptacji, a automatyzacja regresji synchronizacji offline jeszcze się nie uruchomiła. Oba zespoły pracowały intensywnie, ale nie miały wspólnego planu wskazującego, co musi być gotowe przed rozpoczęciem testów ani co pozwala je zakończyć.
:::

## Dlaczego plan testów powstaje przed rozpoczęciem wykonania

**Plan testów** zapisuje cele testowania, dostępne zasoby, harmonogram, ryzyko oraz ogólne podejście do projektu testowego lub wydania. Jego przygotowanie zmusza zespół do wczesnego rozważenia praktycznych pytań, gdy można jeszcze zatrudnić specjalistów, zapewnić sprzęt, uzgodnić zakres lub zmienić kamienie milowe.

W ISTQB CTFL v4.0 (cel FL-5.1.1, K2) plan testów spełnia cztery główne funkcje:

1. **Zapisuje środki i harmonogram realizacji celów testowych.** Zamiast polegać na ustnych ustaleniach, zespół dokumentuje działania w każdej fazie, osoby odpowiedzialne oraz terminy gotowości środowisk i danych.
2. **Pokazuje zgodność testowania z polityką i strategią.** Plan projektu opisuje, jak konkretna inicjatywa realizuje standardy organizacji, lub dokumentuje i uzasadnia odstępstwa, na przykład pominięcie macierzy zgodności, gdy aplikacja działa tylko na jednej wersji sprzętu kiosku.
3. **Uzgadnia oczekiwania interesariuszy.** Kierownicy produktu, programiści, osoby odpowiedzialne za zgodność, operacje i dostawcy mogą inaczej rozumieć „przetestowane”, jeśli plan nie określa rezultatów, kamieni milowych i raportowania.
4. **Sprawdza, czy działania testowe spełnią uzgodnione kryteria.** Powiązanie poziomów testów, celów pokrycia i obsady z kryteriami wejścia i wyjścia pozwala ocenić, czy harmonogram wspiera wymagany poziom jakości.

Sam proces tworzenia planu często daje tyle samo korzyści co gotowy dokument. W projekcie Waterfall może to być jeden zatwierdzony dokument według szablonu zgodnego z ISO/IEC/IEEE 29119-3. W zespole Agile planowanie jest lżejsze i ciągłe: elementy planu mogą znajdować się na wspólnej wiki, tablicy wydania lub w konfiguracji CI i zmieniać się wraz z wiedzą o produkcie i ryzyku. W obu przypadkach nie można pominąć samego planowania.

## Elementy kompletnego planu testów

Zakres i format zależą od kontekstu, ale kompleksowy plan zwykle opisuje siedem obszarów. Taka lista kontrolna zapobiega przeoczeniom, jak zaplanowanie godzin wykonania testów bez uwzględnienia anonimizacji danych testowych lub odświeżania środowiska.

| Część planu | Pytania | Przykład: aplikacja biletowa |
|---|---|---|
| **Kontekst testowania** | Co jest w zakresie, poza zakresem, jakie są cele i podstawa testów? | W zakresie: limity opłat i walidacja QR offline. Poza zakresem: oprogramowanie sprzętowe bramek. Podstawa: taryfa v3.2 i uwagi PCI DSS. |
| **Założenia i ograniczenia** | Co musi być prawdziwe i jakie limity ograniczają realizację? | Terminale staging mają odpowiadać produkcyjnemu oprogramowaniu; okno trwa sześć tygodni do zmiany jesiennego rozkładu. |
| **Interesariusze** | Kto uczestniczy, jakie ma role, czy potrzebne jest szkolenie lub rekrutacja? | Lider QA, programiści iOS/Android, architekt bezpieczeństwa oraz dwóch kontraktowych testerów dostępności wymagających szkolenia czytnika ekranu. |
| **Komunikacja** | Jak często i jakimi kanałami przekazywany jest stan? | Codzienna analiza defektów o 09:30 na czacie, panel CI testów dymnych, cotygodniowe podsumowanie dla dyrektorów operacyjnych. |
| **Rejestr ryzyka** | Jakie ryzyka produktu i projektu zagrażają jakości, harmonogramowi lub zgodności? | Produkt: podwójne obciążenie po utracie sieci. Projekt: spóźniona dostawa certyfikowanych kart NFC. |
| **Podejście testowe** | Jakie poziomy, typy, techniki, produkty pracy, niezależność, kryteria, metryki, dane i środowiska są potrzebne? | Kontrole kontraktów API w CI, EP i BVA limitów opłat, niezależny test penetracyjny, syntetyczne profile pasażerów. |
| **Budżet i harmonogram** | Ile pracy i pieniędzy przeznaczono oraz kiedy są kamienie milowe? | 480 godzin testerów, budżet farmy urządzeń w chmurze `$14,000`, UAT od 12 do 19 października. |

Część **podejście testowe** jest operacyjnym rdzeniem planu. Łączy ogólną strategię testów organizacji (wytyczne dotyczące automatyzacji, niezależności i narzędzi) z ryzykiem bieżącego wydania. To również właściwe miejsce na opisanie odstępstw od polityki lub strategii oraz osoby zatwierdzającej.

:::predict Czy krótka, stale aktualizowana strona Confluence zamiast podpisanego, 40-stronicowego PDF może być prawidłowym planem testów według CTFL v4.0?
Tak. Definicję planu wyznacza jego treść i cel, a nie format ani liczba stron. Wystarczy, że obejmuje cele, zakres, podejście, ryzyko, kryteria, role, komunikację i harmonogram. Lekki dokument lub uporządkowana tablica połączona z konfiguracją CI może dobrze działać w iteracyjnym środowisku DevOps.
:::

## Wkład testerów w planowanie wydania i iteracji

W iteracyjnym i zwinnym SDLC planowanie obejmuje dwa powiązane horyzonty (FL-5.1.2, K1): **planowanie wydania** patrzy na wiele iteracji naprzód, w stronę gotowego przyrostu produktu lub ważnego kamienia milowego, a **planowanie iteracji** skupia się na pracy, którą zespół zobowiąże się dostarczyć w nadchodzącym sprincie.

Testerzy nie powinni czekać, aż planowanie się skończy i ktoś przekaże im listę zgłoszeń. Opóźnia to testowanie i ukrywa niejasności do chwili, gdy istnieje już kod. Bezpośredni udział testerów w obu horyzontach przesuwa zapobieganie defektom na wcześniejszy etap:

- **Podczas planowania wydania** testerzy pomagają przekształcać backlog produktu w jasne, testowalne historyjki i konkretne kryteria akceptacji. Współpracują z właścicielami produktu i architektami, aby wcześniej ujawnić ryzyko produktu i projektu, szacują testowanie elementów backlogu, pomagają ustalić podejście testowe wydania oraz planują działania obejmujące wiele iteracji, takie jak pomiary wydajności, przeglądy bezpieczeństwa i zatwierdzenia regulacyjne.
- **Podczas planowania iteracji** testerzy analizują pojedyncze historyjki dokładniej. Oceniają ryzyko każdej z nich, kwestionują nietestowalne sformułowania („szybka płatność”, „intuicyjne komunikaty błędów”), dzielą pracę na zadania programistyczne i testowe (przygotowanie danych, kontrole automatyczne, sesje eksploracyjne, audyty dostępności), szacują nakład i wyjaśniają wymagania funkcjonalne oraz niefunkcjonalne przed rozpoczęciem programowania.

Dla historyjki o limicie opłat w aplikacji kolejowej tester podczas planowania wydania pyta, czy limit dzienny zeruje się o północy czasu lokalnego, czy o 03:00 przy zmianie doby usługowej. Odpowiedź zapobiega przebudowie architektury trzy sprinty później. Podczas planowania iteracji tester rozbija pracę na konkretne zadania: testy jednostkowe i brzegowe dla 02:59:59 oraz 03:00:00, syntetyczne sekwencje wejść obejmujące zmianę czasu letniego i sprawdzenie synchronizacji offline dla dwóch wejść w odwrotnej kolejności.

## Kryteria wejścia i wyjścia: kontrola jakości na obu krańcach

Każdy poziom i działanie testowe powinny mieć jawne **kryteria wejścia** i **kryteria wyjścia** (FL-5.1.3, K2). Kryteria wejścia opisują warunki wymagane do odpowiedzialnego rozpoczęcia działania. Kryteria wyjścia określają, co musi być spełnione przed uznaniem działania za zakończone.

| Wymiar | Kryteria wejścia | Kryteria wyjścia |
|---|---|---|
| **Główne pytanie** | Czy możemy rozpocząć test bez marnowania pracy? | Czy zebraliśmy dość dowodów, by odpowiedzialnie zakończyć test? |
| **Odpowiednik Agile** | **Definition of Ready (DoR)** dla historyjek wchodzących do programowania lub testowania | **Definition of Done (DoD)** określająca obiektywny próg jakości przyrostu gotowego do wydania |
| **Zakres** | Gotowość danych wejściowych, ludzi, narzędzi, danych, środowisk i stabilność kompilacji | Dokładność testów, poziom ryzyka rezydualnego, stan defektów i ukończenie produktów pracy |
| **Typowe przykłady** | Zatwierdzone testowalne wymagania, gotowe środowisko, załadowane zanonimizowane dane, pomyślne testy dymne, sprawdzone przypadki | Osiągnięte pokrycie wymagań lub kodu, brak otwartych defektów krytycznych, zakończone przeglądy statyczne, przechodząca regresja, zarejestrowane defekty |
| **Skutek pominięcia** | Częste przestoje, poprawki, wyższy koszt testów i nieprzewidywalne opóźnienia | Niezweryfikowane ryzyko przechodzi do następnego poziomu lub na produkcję, powodując kosztowne poprawki i awarie |

Kryteria wyjścia często zapisuje się na dwa uzupełniające sposoby:

- **Miary dokładności** określają progi liczbowe, takie jak pokrycie instrukcji lub gałęzi, dopuszczalna gęstość defektów, maksymalna liczba nierozwiązanych defektów według ważności albo odsetek rozwiązanych nieudanych testów.
- **Kryteria binarne (tak/nie)** dotyczą jednoznacznych punktów ukończenia: wykonania każdego planowanego przypadku, przeprowadzenia przeglądów statycznych, zarejestrowania wszystkich anomalii albo pomyślnego przejścia regresji w CI.

Subtelna zasada z sylabusa CTFL mówi, że **wyczerpanie czasu lub budżetu również może być kryterium wyjścia**. Zakończenie wcześniej z powodu terminu regulacyjnego lub końca finansowania jest dopuszczalne zawodowo tylko wtedy, gdy interesariusze jawnie ocenią luki w pokryciu i nierozwiązane defekty, zrozumieją ryzyko rezydualne i formalnie zaakceptują dalsze działanie bez testów.

:::warning Nie traktuj Definition of Ready jak sztywnej ściany biurokratycznej
W Scrum i podobnych ramach **Definition of Done** jest formalnym zobowiązaniem chroniącym jakość przyrostu. **Definition of Ready** to pomocnicza, wspólna lista kontrolna stosowana podczas doprecyzowania backlogu. Jeśli zespół odmawia współpracy nad pilną historyjką tylko dlatego, że jedno pole jest puste, kryteria wejścia szkodzą przepływowi pracy. Używaj ich do ujawniania ryzyka i inicjowania rozmowy, a nie jako wymówki.
:::

## Zastosowanie kryteriów do sporu o aplikację kolejową

Spór o wydanie aplikacji kolejowej pokazuje praktyczną wartość planowania. Gdyby zespoły uzgodniły lekki plan testów wydania sześć tygodni wcześniej, trzy kwestie wyszłyby na jaw:

1. **Nie spełniono kryteriów wejścia do testów systemowych.** Brak kryteriów akceptacji trzech historyjek API oznaczał niekompletną podstawę testów, a późna dostawa walidatorów NFC oznaczała niegotowe środowisko. Zespół zgłosiłby ryzyko projektu zamiast udawać, że prace przebiegają zgodnie z planem.
2. **Zakres regresji offline nie spełniał kryteriów wyjścia.** Automatyzacja synchronizacji nie została uruchomiona, więc dowody jakości nie obejmowały kluczowego przepływu. Termin wydania nie zastępuje kryteriów jakości.
3. **Decyzja o wydaniu wymaga jawnego uzgodnienia ryzyka rezydualnego.** Jeśli nie da się naprawić braków w pozostałym czasie, kierownictwo musi otrzymać informacje o ograniczeniach, defektach i ryzyku oraz podjąć świadomą decyzję.

:::exam-lens Najważniejsze punkty celu FL-5.1
Plan testów opisuje cele, zakres, zasoby, ryzyko, podejście i terminy. Testerzy uczestniczą w planowaniu wydania i iteracji, by ujawniać niejasności oraz ryzyko przed implementacją. **Kryteria wejścia** pozwalają rozpocząć pracę, a **kryteria wyjścia** pozwalają uznać ją za ukończoną. DoR może wspierać gotowość historyjek, a DoD definiuje jakość przyrostu. Koniec budżetu lub czasu może zatrzymać testowanie, ale wymaga świadomej akceptacji ryzyka rezydualnego.
:::
