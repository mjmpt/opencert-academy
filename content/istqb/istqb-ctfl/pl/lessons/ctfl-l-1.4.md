---
id: ctfl-l-1.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.4]
lang: pl
title: "Działania procesu testowego, produkty testowe, identyfikowalność i role"
summary: "Powiąż siedem podstawowych działań testowych, dostosuj proces testowy do kontekstu projektu, uporządkuj produkty pracy, utrzymuj dwukierunkową identyfikowalność i rozróżnij zarządzanie testami od ról testowych."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - configuration management
      - control
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python Documentation)"
    checked: '2026-12-30'
    expect:
      - test fixture
      - test case
      - test suite
      - test runner
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Uruchomienie subskrypcji w wielu regionach przez CloudNote
CloudNote wdraża wielopoziomowe rozliczenia dla firm w Ameryce Północnej i UE. Cztery zespoły pracują równolegle: backend rozliczeń, administracyjny interfejs WWW, tożsamość SSO i generowanie faktur PDF. W połowie cyklu wydania zmienia się w Jira reguła zwolnienia podatkowego, ale nikt nie wie, które automatyczne zestawy testów obejmują tę regułę, które dane i konfiguracje środowiska testowego są nadal poprawne ani czy lider testów, czy starszy SDET odpowiada za zmianę kryteriów zakończenia i raportowanie ryzyka szczątkowego. Powtarzalny proces testowy, jasne produkty testowe i identyfikowalność zamieniają chaos w przewidywalne wydanie.
:::

## Siedem podstawowych działań testowych

Testowanie różni się zależnie od dziedziny i cyklu życia, ale dojrzałe procesy zwykle organizują pracę w **siedem głównych grup działań testowych**. Diagramy często pokazują je w kolejności, jednak w rzeczywistych zespołach są **iteracyjne i równoległe**. Monitorowanie i kontrola testów trwają od rozpoczęcia do zamknięcia prac, a analiza i projektowanie testów dla kolejnych historyjek mogą przebiegać równolegle z wykonaniem testów bieżącej kompilacji.

1. **Planowanie testów**: określa cele testów, dobiera podejście do kontekstu projektu, przydziela zasoby i harmonogram oraz wyznacza kryteria wejścia i wyjścia w granicach projektu.
2. **Monitorowanie i kontrola testów**: *monitorowanie* stale porównuje rzeczywisty postęp z planem, uwzględniając znalezione defekty, pokrycie i blokady środowiska. *Kontrola* podejmuje działania korygujące, gdy pojawią się odchylenia, na przykład zmienia priorytety ryzykownych funkcji, przesuwa testerów lub eskaluje opóźnienie środowiska testowego.
3. **Analiza testów**: bada **podstawę testów**, taką jak wymagania, historyjki, specyfikacje API i rejestry ryzyka, aby wskazać testowalne funkcje, wykryć niejasności i anomalie, określić **warunki testowe** („co testować”) oraz ocenić testowalność. Często stosuje uporządkowane techniki testowania.
4. **Projektowanie testów**: rozwija warunki testowe w przypadki testowe wysokiego poziomu i karty testów („jak testować”), wskazuje potrzebne **dane testowe**, projektuje **środowisko testowe** i wymaganą infrastrukturę lub narzędzia oraz określa **elementy pokrycia**.
5. **Implementowanie testów**: tworzy lub pozyskuje konkretne **produkty testowe** niezbędne do wykonania: szczegółowe skrypty ręczne lub automatyczne, logicznie uporządkowane zestawy testów, przygotowane dane, sprawdzone środowiska oraz atrapy i konfiguracje pomocnicze.
6. **Wykonywanie testów**: uruchamia zestawy na obiekcie testów ręcznie lub przez zautomatyzowane narzędzia CI, porównuje wyniki rzeczywiste z oczekiwanymi, zapisuje wyniki, bada anomalie, na przykład niestabilne przekroczenia czasu sieci wobec rzeczywistych defektów, zgłasza potwierdzone defekty i śledzi postęp.
7. **Zakończenie testów**: następuje w punktach kontrolnych, takich jak wdrożenie wydania, koniec sprintu lub zamknięcie projektu. Zespół archiwizuje wielokrotnego użytku produkty testowe, przekazuje zatwierdzone zasoby zespołom utrzymania, zapisuje nierozwiązane defekty jako żądania zmian lub pozycje backlogu, podsumowuje wnioski do przyszłych usprawnień i publikuje **raport z zakończenia testów**.

### Interaktywny przewodnik: przepływ procesu testowego CTFL

Przejdź przez wszystkie siedem działań, aby zobaczyć, jak planowanie, ciągłe monitorowanie i kontrola, zadania inżynierskie oraz zakończenie łączą się w cyklu wydania.

```oca-walkthrough
{
  "id": "ctfl-l-1-4-process-flow",
  "mode": "flow",
  "title": "Działania procesu testowego CTFL v4.0.1",
  "caption": "Iteracyjny przepływ łączący planowanie testów, ciągłe monitorowanie i kontrolę, analizę, projektowanie, implementację, wykonywanie i zakończenie.",
  "trademark": "Schemat poglądowy zgodny z terminologią sylabusa ISTQB CTFL v4.0.1. OpenCert Academy jest niezależną organizacją, niepowiązaną z ISTQB ani przez ISTQB niezatwierdzoną.",
  "nodes": [
    {"id": "plan", "label": "1. Test Planning", "sub": "Cele, zakres, podejście"},
    {"id": "mon", "label": "2. Monitoring & Control", "sub": "Śledzenie postępu, korekta planu"},
    {"id": "an", "label": "3. Test Analysis", "sub": "Co testować (warunki)"},
    {"id": "des", "label": "4. Test Design", "sub": "Jak testować (przypadki, dane)"},
    {"id": "imp", "label": "5. Test Implementation", "sub": "Zestawy, atrapy, środowiska"},
    {"id": "exe", "label": "6. Test Execution", "sub": "Uruchamianie testów, defekty"},
    {"id": "comp", "label": "7. Test Completion", "sub": "Raport, archiwum, usprawnienia"}
  ],
  "steps": [
    {"label": "Zaplanuj zakres wydania", "note": "Przed rozpoczęciem wykonania określ cele testów CloudNote, priorytety ryzyka, harmonogram, kryteria wejścia i wyjścia oraz role zespołu.", "activeNodes": ["plan"]},
    {"label": "Stale monitoruj i koryguj", "note": "Przez cały cykl życia śledź postęp testów względem planu i uruchamiaj działania kontrolne, gdy zmieniają się ryzyka lub blokady.", "activeNodes": ["mon"]},
    {"label": "Przeanalizuj podstawę testów", "note": "Przejrzyj historyjki rozliczeniowe, specyfikacje VAT i schematy OpenAPI, aby wcześnie znaleźć niejasności i wyprowadzić priorytetowe warunki testowe.", "activeNodes": ["an", "mon"]},
    {"label": "Zaprojektuj przypadki i dane", "note": "Przekształć warunki testowe w przypadki, eksploracyjne karty testów, elementy pokrycia, definicje danych testowych i wymagania środowiskowe.", "activeNodes": ["des", "mon"]},
    {"label": "Zaimplementuj wykonywalne produkty testowe", "note": "Przygotuj skrypty automatyczne, procedury ręczne, konfiguracje, atrapy i uporządkowane zestawy testów gotowe do niezawodnego wykonania.", "activeNodes": ["imp", "mon"]},
    {"label": "Wykonaj testy i zapisz wyniki", "note": "Uruchom zaplanowane zestawy w CI i na środowisku testowym, porównaj wyniki, przeanalizuj anomalie i zgłoś odtwarzalne defekty.", "activeNodes": ["exe", "mon"]},
    {"label": "Zamknij testy i zapisz wnioski", "note": "Opublikuj raport z zakończenia, zamknij lub odrocz pozostałe defekty, zarchiwizuj zestawy regresji i przekaż wnioski do kolejnego cyklu.", "activeNodes": ["comp"]}
  ]
}
```

## Dostosowanie procesu testowego do kontekstu projektu

Testowanie nie odbywa się w próżni. Formalność, kolejność i zakres dokumentacji siedmiu działań zależą od **czynników kontekstowych**:

- **Interesariusze**: sponsorzy, właściciele produktu, osoby odpowiedzialne za zgodność i użytkownicy końcowi mają różne potrzeby oraz tolerancję ryzyka.
- **Członkowie zespołu**: liczebność, umiejętności, znajomość domeny i dostępne narzędzia wpływają na wybór między automatyzacją a eksploracją ręczną.
- **Domena biznesowa**: awionika krytyczna dla bezpieczeństwa lub księgi bankowe wymagają mocniejszych dowodów i identyfikowalności niż wewnętrzna strona do planowania wydarzeń.
- **Czynniki techniczne**: architektura systemu, API stron trzecich, rodzaje oprogramowania i dostępne pipeline'y CI/CD kształtują środowiska testowe i szybkość wykonania.
- **Ograniczenia projektu**: zakres, budżet, harmonogram i rytm wydań określają, które działania nakładają się na siebie lub są skracane.
- **Czynniki organizacyjne**: struktura firmy, zasady zarządzania, obowiązki regulacyjne i wybrany model SDLC, na przykład sekwencyjny, Agile lub DevOps.

W wydaniu podatkowym CloudNote dla UE dwutygodniowy sprint Scrum lekko traktuje planowanie testów w ramach planowania sprintu, a warunki testowe zapisuje bezpośrednio w zgłoszeniach Jira. Coroczny audyt SOC 2 wymaga natomiast formalnych raportów z zakończenia i archiwizowanych dzienników wykonania.

## Porządkowanie produktów pracy testowej według działań

Każde działanie testowe tworzy konkretne produkty pracy, określane łącznie jako **produkty testowe**. Utrzymywanie ich pod kontrolą wersji i konfiguracji zapobiega wykonywaniu nieaktualnych skryptów na zaktualizowanych kompilacjach.

| Działanie testowe | Przykładowe produkty testowe | Przykład rozliczeń CloudNote |
|---|---|---|
| **Planowanie testów** | Plan i harmonogram testów, rejestr ryzyka, kryteria wejścia i wyjścia | Plan testów rozliczeń UE z macierzą ryzyka VAT i progami decyzji o wydaniu |
| **Monitorowanie i kontrola testów** | Raporty postępu testów, dyrektywy, informacje o ryzyku | Cotygodniowy wykres spalania zablokowanych testów SSO i dyrektywa o zmianie przydziału |
| **Analiza testów** | Priorytetowe warunki testowe, raporty defektów podstawy testów | Lista reguł zwolnienia VAT i zgłoszenie braku specyfikacji zaokrąglania |
| **Projektowanie testów** | Przypadki i karty testowe, elementy pokrycia, wymagania dotyczące danych i środowiska | Wartości brzegowe faktur z kwotami 0 EUR i 99.99 EUR oraz odwrotnym obciążeniem w UE |
| **Implementowanie testów** | Procedury i skrypty testowe, zestawy, dane, harmonogram wykonania, elementy środowiska, takie jak atrapy, sterowniki i konfiguracje | Zestawy Python `unittest` z atrapami webhooków Stripe i przygotowanymi konfiguracjami tenantów |
| **Wykonywanie testów** | Dzienniki testów i raporty defektów | Dzienniki wyników JUnit z CI i zgłoszenie błędu o zduplikowanej pozycji podatkowej PDF |
| **Zakończenie testów** | Raport z zakończenia, działania usprawniające, udokumentowane wnioski, żądania zmian | Podsumowanie wydania wskazujące pokrycie ryzyka 94% i odroczony błąd starszego eksportu |

:::exam-lens Analiza, projektowanie i implementowanie testów
Zapamiętaj skrót przydatny w pytaniach CTFL:
- **Analiza** określa „co testować”, czyli warunki testowe wynikające z podstawy testów.
- **Projektowanie** określa „jak testować”, czyli przypadki, karty, elementy pokrycia oraz definicje danych i środowiska.
- **Implementowanie** oznacza „zbuduj i przygotuj”, czyli skrypty, zestawy, harmonogram, wypełnione dane i skonfigurowane środowiska.
:::

## Dwukierunkowa identyfikowalność podstawy testów i produktów testowych

Gdy w połowie sprintu zmienia się reguła zwolnienia podatkowego CloudNote, zespół musi szybko zobaczyć, co zmieniło się dalej. **Identyfikowalność** tworzy jawne powiązania między elementami **podstawy testów**, takimi jak wymagania, historyjki, ryzyka i klauzule regulacyjne, a wynikowymi **produktami testowymi**, takimi jak warunki, przypadki, skrypty automatyczne, wyniki i defekty.

Dokładna **dwukierunkowa identyfikowalność** daje pięć praktycznych korzyści:

- **Weryfikacja pokrycia**: powiązanie przypadków testowych z wymaganiami potwierdza, że każda kluczowa reguła ma odpowiadające testy.
- **Ocena ryzyka szczątkowego**: powiązanie wyników z rozpoznanymi ryzykami pokazuje, ile ryzyka pozostaje przed uruchomieniem.
- **Analiza wpływu zmiany**: gdy wymaganie się zmienia, powiązania prowadzące do przodu wskazują wszystkie przypadki, konfiguracje i skrypty wymagające aktualizacji.
- **Audyty i zarządzanie IT**: audytorzy zewnętrzni mogą niezależnie sprawdzić, czy wymagane kontrole zostały przetestowane i przeszły.
- **Czytelniejsze raporty dla interesariuszy**: raporty postępu i zakończenia łatwiej zrozumieć, gdy pokazują wynik bezpośrednio dla funkcji lub wymagań biznesowych, a nie niejasną liczbę skryptów.

:::predict Właściciel produktu zmienia zasady anulowania subskrypcji dwa dni przed zamrożeniem kodu. Zespół chce wiedzieć, które testy automatyczne trzeba zaktualizować i czy jakieś wymaganie widoczne dla klientów utraci pokrycie. Jaka praktyka odpowie natychmiast na oba pytania?
**Dwukierunkowa identyfikowalność** podstawy testów, czyli wymagania anulowania, z produktami testowymi: warunkami, przypadkami, skryptami i wynikami. Bez powiązań w obie strony inżynierowie zgadują, które skrypty dotyczą zmiany, i ryzykują wdrożenie nieaktualnych asercji.
:::

## Rola zarządzania testami i rola testowa

CTFL v4.0.1 skupia się na **dwóch głównych rolach**, a nie na sztywnym schemacie stanowisk w firmie. Przydział zależy od kontekstu, wielkości zespołu i zestawu umiejętności.

| Główna rola | Główne zadanie | Podstawowe działania testowe | Kto może ją pełnić |
|---|---|---|---|
| **Rola zarządzania testami** | Ogólna odpowiedzialność za proces, zespół i kierowanie testowaniem | Planowanie, monitorowanie, kontrola i zakończenie testów | Kierownik testów, lider zespołu, menedżer programistów, zespół Scrum wspólnie lub międzyzespołowy lider testów |
| **Rola testowa** | Odpowiedzialność za inżynierski, techniczny aspekt testowania | Analiza, projektowanie, implementowanie i wykonywanie testów | Inżynier QA, analityk testów, SDET, programista lub analityk biznesowy |

Różne osoby mogą pełnić te role w różnym czasie, a w małych zespołach jedna osoba może łączyć obie. W zwinnym zespole CloudNote programiści i testerzy codziennie współpracują w ramach roli testowej, wspólnie monitorują testy sprintu podczas spotkań, a kierownik testów poza zespołem koordynuje zarządzanie wydaniami między zespołami.

:::warning Nazwy ról nie tworzą silosów
Założenie, że planowanie lub zakończenie może prowadzić tylko osoba ze stanowiskiem „kierownik testów”, pozostawia zespoły Agile bez lidera. CTFL definiuje role przez **działania i odpowiedzialność**, a nie tytuły HR lub liczbę osób.
:::

Widoczność siedmiu działań, wersjonowane produkty testowe, aktualne powiązania identyfikowalności i jawny przydział obu ról pomagają nie dopuścić, by nagła zmiana wymagania w połowie sprintu wykoleiła zatwierdzenie wydania.
