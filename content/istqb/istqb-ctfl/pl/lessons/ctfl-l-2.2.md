---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: pl
title: "Poziomy i rodzaje testów, testowanie potwierdzające i regresyjne"
summary: "Odróżnij pięć poziomów testów CTFL v4.0.1, klasyfikuj cztery podstawowe rodzaje testów na różnych poziomach oraz rozróżniaj testowanie potwierdzające i regresyjne w procesach CI i wydań."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect: [unit test, integration test, system test, regression, hermetic]
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [black box testing, functional]
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [white box testing, internal]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Awaria w szczycie sezonu w PeakGear Commerce
PeakGear Commerce aktualizuje mikrousługę rezerwacji zapasów przed zimową wyprzedażą. Wszystkie testy jednostkowe programistów przechodzą, ale podczas testów obciążeniowych sklep traci 12% zamówień przy komunikacji z zewnętrznym API ERP magazynu. Kierownicy pytają, dlaczego testy „przeszły”, skoro kontrakt API zawiódł, czy testy wydajności należą do poziomu jednostkowego czy systemowego i dlaczego po zmianie jednej linii zespół ponownie uruchamia stare kontrole zakupu. Rozdzielenie **poziomów testów**, **rodzajów testów**, **testowania potwierdzającego** i **testowania regresji** wyjaśnia sytuację.
:::

## Pięć poziomów testów CTFL v4.0.1

**Poziomy testów** to grupy działań testowych organizowane i zarządzane razem. Każdy poziom ma odrębne cechy: **obiekt testów, cele, podstawę testów, typowe defekty lub awarie oraz podejście i odpowiedzialności**. Poziomy często **nakładają się w czasie**. Na przykład testy komponentów i planowanie testów akceptacyjnych mogą przebiegać równolegle w sprintach Agile.

**CTFL v4.0.1 określa pięć poziomów testów**, jawnie rozdzielając integrację komponentów i integrację systemów:

| Poziom | Obiekt testów | Główny cel | Typowa podstawa testów | Typowy wykonawca |
|---|---|---|---|---|
| **1. Testowanie komponentów** *(jednostkowe)* | Pojedyncze moduły, klasy i funkcje w izolacji | Weryfikacja logiki, obliczeń i obsługi błędów, wczesne wykrywanie defektów | Szczegółowy projekt, kod, specyfikacje komponentów i modele danych | Programiści, zwykle z frameworkami i harnessami testów jednostkowych |
| **2. Testowanie integracji komponentów** *(integracja jednostek)* | Interfejsy i interakcje między komponentami wewnętrznymi | Wykrywanie niezgodności interfejsów, formatów i kolejności wywołań przez strategie top-down, bottom-up lub big-bang | Projekt oprogramowania i systemu, diagramy sekwencji, wewnętrzne kontrakty API | Programiści, często z atrapami sąsiednich komponentów |
| **3. Testowanie systemowe** | Kompletny, zintegrowany system lub produkt | Walidacja zachowania end-to-end, przepływów funkcjonalnych i cech niefunkcjonalnych w reprezentatywnym środowisku | Specyfikacje systemu, historyjki użytkownika, analiza ryzyka i dokumentacja architektury | Niezależny zespół testów lub QA w zespole, czasem z symulacją podsystemów zewnętrznych |
| **4. Testowanie integracji systemów** | Interfejsy między testowanym systemem a **systemami i usługami zewnętrznymi** | Weryfikacja wymiany danych, uwierzytelniania, ponowień i limitów czasu z zewnętrznym ERP, bramką płatności lub API partnera | Specyfikacje interfejsów, schematy OpenAPI i komunikatów, SLA i protokoły sieciowe | Zespół testowy lub specjaliści integracji w środowisku podobnym do produkcyjnego |
| **5. Testowanie akceptacyjne** | Kompletny system z perspektywy użytkownika, biznesu i operacji | Walidacja i gotowość do wdrożenia, budowanie zaufania interesariuszy | Procesy biznesowe, potrzeby użytkowników, umowy, regulacje i procedury operacyjne | Użytkownicy docelowi, właściciele produktu, operacje, klienci i regulatorzy |

### Odmiany testowania akceptacyjnego

CTFL v4.0.1 omawia sześć typowych odmian testowania akceptacyjnego zależnych od osoby oceniającej gotowość:

- **Testowanie akceptacyjne użytkownika (UAT)**: rzeczywiści lub reprezentatywni użytkownicy biznesowi sprawdzają dopasowanie codziennych przepływów do potrzeb operacyjnych.
- **Operacyjne testowanie akceptacyjne (OAT)**: zespoły operacyjne i SRE sprawdzają kopie zapasowe, odtwarzanie po awarii, przełączanie awaryjne, alerty monitorowania, zadania konserwacyjne i poprawki bezpieczeństwa.
- **Kontraktowe testowanie akceptacyjne**: potwierdza zgodność dostarczonych elementów z kryteriami akceptacji zapisanymi w umowie dostawcy lub klienta.
- **Regulacyjne testowanie akceptacyjne**: wykazuje zgodność z przepisami prawa, normami branżowymi lub wymaganiami bezpieczeństwa, na przykład HIPAA, PCI DSS lub regułami lotniczymi.
- **Testowanie alfa**: prowadzą je potencjalni lub obecni użytkownicy albo niezależna grupa w **organizacji dostawcy** przed szerokim wydaniem.
- **Testowanie beta**: prowadzą je klienci lub użytkownicy zewnętrzni we **własnych lokalizacjach**, w warunkach rzeczywistych.

:::exam-lens Integracja komponentów a integracja systemów
Zwróć uwagę na **granicę** wskazaną w pytaniu. Testowanie wywołań między dwiema wewnętrznymi klasami PeakGear (`OrderService` -> `DiscountCalculator`) to **testowanie integracji komponentów**. Testowanie komunikacji gotowej platformy handlowej PeakGear z **zewnętrznym** ERP magazynu lub operatorem płatności to **testowanie integracji systemów**.
:::

## Cztery główne rodzaje testów i ich zastosowanie na poziomach

**Poziomy testów** określają *gdzie i w jakim zakresie* testujesz, a **rodzaje testów** grupują działania według badanych **cech jakościowych**. Większość rodzajów można stosować na **każdym poziomie**, choć niektóre szczególnie pasują do określonych poziomów, na przykład użyteczność do systemowego i akceptacyjnego.

1. **Testowanie funkcjonalne** ocenia, *co* oprogramowanie powinno robić. Sprawdza **kompletność funkcjonalną, poprawność funkcjonalną i adekwatność funkcjonalną**. Przykładowo weryfikuje prawidłowe naliczanie podatku od sprzedaży w różnych stanach oraz blokowanie ujemnej ilości.
2. **Testowanie niefunkcjonalne** ocenia, *jak dobrze* oprogramowanie działa w realistycznych warunkach, a nie tylko czy funkcja istnieje. Obejmuje wydajność, niezawodność, bezpieczeństwo, użyteczność, zgodność, łatwość utrzymania i przenośność. Sprawdzenie, czy PeakGear wytrzyma 5000 równoczesnych kupujących w czasie wyprzedaży, jest testem niefunkcjonalnym.
3. **Testowanie czarnoskrzynkowe** wyprowadza testy z **zewnętrznej dokumentacji** (wymagań, historyjek, specyfikacji API i przepływów użytkownika), **bez sprawdzania wewnętrznej struktury ani kodu źródłowego**. Refaktoryzacja wewnętrzna nie zmienia oczekiwań, jeśli kontrakty zewnętrzne pozostają takie same.
4. **Testowanie białoskrzynkowe** wyprowadza testy ze **szczegółów implementacji wewnętrznej**, takich jak gałęzie kodu, grafy przepływu sterowania, schematy baz danych lub architektura systemu. Sprawdzanie pokrycia każdej gałęzi `if/else` w `DiscountCalculator` jest testowaniem białoskrzynkowym.

### Łączenie poziomów i rodzajów w macierzy

Rodzaje i poziomy testów nie wykluczają się. Tworzą **siatkę**:

| Poziom | Funkcjonalne | Niefunkcjonalne | Czarnoskrzynkowe | Białoskrzynkowe |
|---|---|---|---|---|
| **Komponent** | Kalkulator podatku zwraca 8% dla przykładowego kodu ZIP | Mikrotest sprawdza wykonanie pętli poniżej 1 ms | Wartości graniczne z dokumentacji funkcji | 100% pokrycia gałęzi logiki podatkowej |
| **System** | Kupujący kończy zakup zapisaną kartą | Test obciążeniowy utrzymuje 5000 RPS poniżej 300 ms p95 | Scenariusz zakupu end-to-end z historyjki | Logi potwierdzają uruchomienie ścieżki wyłącznika obwodu dla ponowień |
| **Akceptacja** | Kierownik magazynu zatwierdza zwrot zbiorczy | Audyt dostępności czytnika ekranu spełnia WCAG | Lista kontrolna przepływu biznesowego wykonywana przez użytkowników UAT | Rzadko stosowane, zwykle skupia się na wartości zewnętrznej |

:::predict Programista sprawdza bloki `catch` wewnętrznej funkcji ponawiania płatności i pisze testy uruchamiające każdą gałąź obsługi błędów, aby opóźnienie przy przekroczeniu czasu nie przekroczyło 50 ms. Jaki poziom i jakie rodzaje testów mają zastosowanie?
**Testowanie komponentów**, czyli pojedynczej funkcji w izolacji. Łączy **testowanie białoskrzynkowe**, wyprowadzone ze struktury gałęzi `catch`, z **testowaniem niefunkcjonalnym**, które sprawdza budżet opóźnienia i wydajność, oraz funkcjonalną obsługą błędów.
:::

## Testowanie potwierdzające a testowanie regresji

Po każdej zmianie kodu, czy to poprawce defektu, czy dodaniu funkcji, dwa różne rodzaje testów chronią jakość wydania:

| Wymiar | Testowanie potwierdzające *(ponowne testowanie)* | Testowanie regresji |
|---|---|---|
| **Główny cel** | Potwierdzić, że **pierwotny defekt został naprawiony** | Sprawdzić, czy zmiana **nie uszkodziła niezmienionych części** oprogramowania lub połączonych systemów |
| **Uruchamiane testy** | Dokładne testy, które wcześniej **nie przeszły**, oraz nowe testy odtwarzające błąd | Wcześniej **zaliczone** testy obszarów objętych zmianą, współdzielonych zależności i krytycznych przepływów |
| **Zakres** | Wąski, ukierunkowany na konkretny rozwiązany defekt | Szerszy, obejmuje zmieniony komponent, sąsiednie moduły i czasem systemy zewnętrzne |
| **Pomoc automatyzacji** | Przydatna, jeśli błąd odtwarza się skryptem, ale weryfikacja bywa jednorazowa i ręczna | **Dobry kandydat do automatyzacji**: zestawy są wielokrotnie uruchamiane i rosną przy kolejnych wydaniach |
| **Rola analizy wpływu** | Zwykle zbędna, bo docelowy defekt jest już znany | Kluczowa do wyboru podzbioru, gdy pełny zestaw przy każdym zatwierdzeniu trwa zbyt długo |

W PeakGear naprawa utraconego zamówienia rezerwacji ERP wywołuje **oba** rodzaje:
1. **Testowanie potwierdzające**: ponownie uruchom dokładny scenariusz przekroczenia czasu ERP, który gubił 12% zamówień, i sprawdź, czy żadne zamówienie nie ginie.
2. **Testowanie regresji**: uruchom szerszy zestaw obejmujący sumy koszyka, łączenie promocji, pobranie płatności, potwierdzenia e-mail i ponowne zapełnianie zapasów, aby poprawka ponowień nie tworzyła duplikatów ani nie spowalniała zakupów.

:::warning Pamiętaj o zasadzie 5 przy rosnących zestawach regresji
Zestawy regresyjne naturalnie rosną z każdym wydaniem, więc ręczne wykonywanie wszystkich testów szybko staje się nieopłacalne. Automatyzuj stabilne testy o dużej wartości w CI/CD, szczególnie w DevOps, i używaj **analizy wpływu** oraz priorytetyzacji ryzyka, aby pogłębiać testy tam, gdzie ostatnie zmiany mogą mieć szeroki zasięg.
:::

:::exam-lens Uważaj na określenie „ponownie testować”
CTFL używa określenia **testowanie potwierdzające** (czasem potocznie ponowne testowanie) wyłącznie dla weryfikacji, czy naprawiono *znany defekt*. Sprawdzanie, czy po tej poprawce działają *inne funkcje*, zawsze jest **testowaniem regresji**. Ponowne uruchomienie zestawu po poprawce środowiska lub systemu operacyjnego, by sprawdzić skutki uboczne, to **testowanie regresji** i część testowania konserwacyjnego, omawianego dalej.
:::

## Spójność poziomów, rodzajów i testów zmian

Jasna terminologia rozwiązuje wątpliwości PeakGear: testy jednostkowe skupiają się na szybkiej, izolowanej logice i precyzji białoskrzynkowej, testy integracji systemów chronią kontrakt z zewnętrznym ERP, niefunkcjonalne testy obciążeniowe mierzą szczytową wydajność w sezonie, testy akceptacyjne potwierdzają gotowość operacyjną, a potoki CI automatycznie wykonują testy potwierdzające i regresyjne po każdej poprawce.
