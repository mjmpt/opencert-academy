---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: pl
title: "Testowanie w modelach SDLC: podejścia test-first i potoki DevOps"
summary: "Wyjaśnij, jak cykle sekwencyjne, iteracyjne i przyrostowe kształtują testowanie, przypomnij dobre praktyki wspólne dla SDLC, odróżnij TDD, ATDD i BDD oraz oceń korzyści i ryzyka DevOps dla testowania."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Software Development Life Cycle (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - software development life cycle
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Continuous Integration (DORA)"
    checked: '2026-12-30'
    expect:
      - continuous integration
      - automated
      - trunk
  - url: https://dora.dev/capabilities/test-automation/
    title: "Test Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - test automation
      - automated tests
      - feedback
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - responding to change
      - customer collaboration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Dwa modele dostarczania w jednej firmie fintech, LedgerLink
LedgerLink rozwija dwa bardzo różne produkty. Główna bramka rozliczeń przelewów jest wydawana dwa razy w roku pod ścisłym nadzorem bankowym, w sekwencyjnym cyklu z bramkami faz. Z kolei internetowa aplikacja do faktur dla klientów jest wdrażana wiele razy dziennie przez potok CI/CD. Nowo awansowany dyrektor ds. inżynierii próbuje narzucić obu zespołom te same ceremonie sprintowe, harmonogramy regresji i ręczne formularze akceptacji. Aplikacja webowa zwalnia, a zespół rozliczeń obawia się braku wymaganych regulacyjnie bramek końcowych. Zrozumienie, jak wybór SDLC zmienia testowanie, pozwala uniknąć takiego niedopasowania.
:::

## Jak wybrany model SDLC kształtuje testowanie

Model **cyklu życia wytwarzania oprogramowania (SDLC)** opisuje etapy, ich kolejność i częstotliwość uzyskiwania informacji zwrotnej, które prowadzą od pomysłu do wdrożonego oprogramowania. To, czy zespół stosuje model **sekwencyjny** (na przykład Waterfall lub model V), **iteracyjny** (na przykład prototypowanie lub Spiral) czy **przyrostowy/zwinny** (na przykład Scrum lub Kanban), bezpośrednio wpływa na sześć aspektów testowania:

- **Zakres i terminy działań testowych**: w modelach sekwencyjnych dynamiczne wykonywanie testów skupia się zwykle pod koniec projektu, po zakończeniu faz. W modelach iteracyjnych i przyrostowych testy są wykonywane stale w każdym krótkim cyklu.
- **Szczegółowość dokumentacji testowej**: projekty z bramkami faz zwykle prowadzą szczegółowe plany testów przygotowane z wyprzedzeniem, macierze śledzenia i formalne raporty końcowe. Zespoły zwinne preferują lekką, aktualizowaną dokumentację, wspólne kryteria historyjek użytkownika oraz automatyczne, wykonywalne kontrole.
- **Dobór technik i podejścia testowego**: sekwencyjne dostarczanie wymagające wysokiego poziomu zapewnienia jakości kładzie nacisk na formalne projektowanie oparte na specyfikacji i pełne dowody audytowe. Szybko zmieniające się zespoły przyrostowe częściej korzystają z kontroli opartych na ryzyku, testów eksploracyjnych i automatycznej ochrony regresyjnej.
- **Zakres automatyzacji testów**: częste wydania sprawiają, że rozbudowana automatyzacja jest niezbędna, aby zestawy regresyjne działały minuty, a nie dni. Przy jednorazowych lub rzadko zmienianych kompilacjach mniejsza inwestycja w automatyzację może być uzasadniona.
- **Rola i obowiązki testera**: w zespołach sekwencyjnych dedykowane zespoły testowe często pracują w odrębnych fazach po przekazaniu produktu. W zespołach Agile i DevOps testerzy są częścią zespołów wielofunkcyjnych, wspólnie analizują wymagania i wspierają programistów w praktykach jakościowych.

| Styl SDLC | Rytm dostarczania | Termin wykonania testów dynamicznych | Typowa dokumentacja | Strategia regresji |
|---|---|---|---|---|
| **Sekwencyjny (Waterfall / model V)** | Liniowe fazy, rzadkie duże wydania | Po implementacji odpowiedniej fazy lub kompilacji | Obszerne, formalne plany testów, macierze i akceptacje faz | Ręczna lub zaplanowana automatyczna regresja przed dużym wydaniem |
| **Iteracyjny** | Powtarzane cykle doskonalące cały system lub prototyp | W każdej iteracji, w miarę rozwoju funkcji | Umiarkowana, aktualizowana wraz z dojrzewaniem prototypu | Rozszerzany zestaw regresyjny obejmujący ustabilizowane przepływy |
| **Przyrostowy / Agile (Scrum, Kanban)** | Krótkie, stałe iteracje dostarczające gotowe do wydania przyrosty | Stale w każdym sprincie, poziomy testów nakładają się | Lekka, kryteria akceptacji, aktualizowana dokumentacja | Silnie zautomatyzowana regresja CI przy każdym scaleniu lub nocą |

## Dobre praktyki testowania wspólne dla każdego SDLC

Mimo różnic w rytmie i narzędziach **cztery dobre praktyki testowania dotyczą każdego modelu SDLC**, sekwencyjnego, zwinnego i DevOps:

1. **Każdej czynności związanej z wytwarzaniem oprogramowania odpowiada czynność testowa**, dzięki czemu kontrola jakości obejmuje każdy artefakt, od początkowych wymagań po pakiety wdrożeniowe.
2. **Każdy poziom testów ma właściwe sobie cele testowania**. Na przykład testy komponentów izolują pojedyncze funkcje, a testy akceptacyjne sprawdzają gotowość z perspektywy rzeczywistych użytkowników biznesowych. Ogranicza to luki i niepotrzebne powielanie pracy.
3. **Analiza i projektowanie testów dla danego poziomu zaczynają się podczas odpowiadającej mu czynności wytwórczej**. To konkretne zastosowanie shift left: warunki testów systemowych powstają podczas pisania specyfikacji systemu, a nie dopiero po ukończeniu kodu.
4. **Testerzy uczestniczą w przeglądach produktów pracy, gdy tylko dostępne są ich wersje robocze**, aby wykryć niejasności, brakujące przypadki brzegowe i problemy z testowalnością, zanim zmiany staną się kosztowne.

:::exam-lens Dobre praktyki a wybory zależne od SDLC
Jeśli pytanie CTFL dotyczy praktyki testowania wspólnej dla **wszystkich modeli SDLC**, sprawdź cztery zasady uniwersalne: odpowiadające sobie działania wytwórcze i testowe, cele właściwe dla poziomu, wczesną analizę i projektowanie powiązane z fazami wytwarzania oraz wczesny udział testerów w przeglądach wersji roboczych. Obszerna dokumentacja i ceremonie Scrum zależą od kontekstu, nie są uniwersalne.
:::

## Podejścia test-first: TDD, ATDD i BDD

Trzy popularne podejścia wytwórcze używają testów do **sterowania** programowaniem i projektowaniem, zamiast traktować je jako dodatek pisany po zakończeniu implementacji. Wszystkie realizują zasadę **wczesnego testowania** i **shift left**, ponieważ zespoły definiują wykonywalne oczekiwania *przed* napisaniem kodu produkcyjnego.

### Programowanie sterowane testami (TDD)

**TDD** działa na poziomie programisty i komponentu w krótkiej pętli red-green-refactor:
1. Napisz mały test automatyczny opisujący pożądane zachowanie, który obecnie nie przechodzi (red).
2. Napisz tylko tyle kodu produkcyjnego, aby test zaczął przechodzić (green).
3. Uporządkuj kod przez refaktoryzację, utrzymując wszystkie testy w stanie zaliczonym.

TDD pomaga tworzyć czystszy, bardziej modułowy kod i automatycznie buduje szybki zestaw regresyjnych testów komponentów.

### Programowanie sterowane testami akceptacyjnymi (ATDD)

**ATDD** łączy programistów, testerów i interesariuszy biznesowych (tak zwanych „trzech amigos”) *przed* rozpoczęciem kodowania historyjki użytkownika. Wspólnie wyprowadzają konkretne kryteria akceptacji i wykonywalne testy akceptacyjne opisujące oczekiwane zachowanie funkcji dla rzeczywistych użytkowników. Implementacja jest prowadzona względem tych wspólnych testów, co ogranicza nieporozumienia między oczekiwaniami biznesowymi a kodem.

### Programowanie sterowane zachowaniem (BDD)

**BDD** opisuje oczekiwane zachowanie aplikacji **prostym, uporządkowanym językiem naturalnym** (często w składni Given/When/Then), zrozumiałym i akceptowalnym dla interesariuszy nietechnicznych, właścicieli produktu, testerów i programistów. Takie czytelne scenariusze często można bezpośrednio przekształcić w automatyczne testy akceptacyjne, które stanowią aktualną dokumentację zachowania systemu.

| Podejście | Główny poziom | Główni współpracownicy | Pierwszy zapisany artefakt | Główna korzyść |
|---|---|---|---|---|
| **TDD** | Zachowanie kodu lub komponentu | Programiści | Niezaliczony test jednostkowy lub komponentu | Czysta, modułowa architektura i szybki feedback dla programisty |
| **ATDD** | Historyjka użytkownika lub akceptacja | Biznes, programowanie i testowanie | Wspólne testy akceptacyjne wyprowadzone z kryteriów historyjki | Usuwa błędne rozumienie wymagań przed kodowaniem |
| **BDD** | Zachowanie systemu opisane w terminach domeny | Interesariusze, produkt, programowanie i testowanie | Scenariusze w uporządkowanym języku naturalnym, na przykład Given/When/Then | Wspólne zrozumienie prostym językiem i aktualna dokumentacja |

:::predict Zespół fakturowania LedgerLink chce, aby menedżerowie produktu, analitycy zgodności i inżynierowie uzgodnili po angielsku zasady zatwierdzania faktur przed napisaniem kodu API, a następnie zautomatyzowali te scenariusze. Które podejście test-first pasuje najlepiej?
**Programowanie sterowane zachowaniem (BDD)**, ściśle powiązane ze współpracą ATDD. BDD wykorzystuje scenariusze w języku naturalnym, zrozumiałe dla osób technicznych i nietechnicznych, które narzędzia mogą bezpośrednio automatyzować jako wykonywalne kontrole.
:::

## DevOps i jego wpływ na testowanie

**DevOps** to podejście organizacyjne i kulturowe, które ukierunkowuje wytwarzanie (w tym testowanie) i operacje na wspólne cele dostarczania. Zamiast traktować QA i operacje jako osobne bramki po zakończeniu programowania, DevOps kładzie nacisk na **autonomię zespołów, szybkie pętle informacji zwrotnej, zintegrowane łańcuchy narzędzi, ciągłą integrację (CI) i ciągłe dostarczanie (CD)**.

### Korzyści DevOps dla testowania

- **Szybki feedback o jakości kodu**: automatyczne kompilacje CI przy każdym zatwierdzeniu do trunk uruchamiają testy jednostkowe, komponentów, analizę statyczną i kontrole integracyjne, wykrywając regresje w ciągu minut.
- **Silniejsze shift left**: programiści zgłaszają do scalenia kod lepszej jakości wraz z kontrolami automatycznymi, co zapobiega blokowaniu współpracowników przez uszkodzone kompilacje.
- **Zautomatyzowane potoki dostarczania i powtarzalne środowiska**: infrastruktura jako kod i automatyzacja wdrożeń eliminują różnice typu „u mnie działa” między środowiskiem testowym a produkcyjnym.
- **Widoczność cech niefunkcjonalnych**: potoki automatyczne stale pokazują metryki wydajności, bezpieczeństwa i niezawodności, zamiast czekać na późny cykl testów przed uruchomieniem.
- **Mniejsze ryzyko powtarzających się regresji**: częste uruchamianie automatycznych zestawów regresyjnych ogranicza prawdopodobieństwo, że drobne zmiany uszkodzą dojrzałe funkcje.

### Ryzyka i wyzwania DevOps dla testowania

DevOps nie jest bezkosztowym rozwiązaniem. CTFL wskazuje konkretne kompromisy, którymi zespoły muszą świadomie zarządzać:

- **Koszt konfiguracji i utrzymania potoku**: zaprojektowanie, zabezpieczenie i utrzymanie niezawodnego potoku CI/CD wymaga dedykowanych nakładów inżynierskich.
- **Wymagania narzędzi ciągłej integracji**: zespoły muszą wdrażać, konfigurować i utrzymywać frameworki testów automatycznych, efemeryczne środowiska i rejestry artefaktów.
- **Duży nakład pracy na automatyzację i niestabilność testów**: szybkie i wiarygodne zestawy wymagają zdyscyplinowanego utrzymania. Źle zbudowane testy automatyczne generują fałszywe alarmy i spowalniają każde scalenie.
- **Testy ręczne nadal są potrzebne**: wysoki poziom automatyzacji **nie** eliminuje potrzeby ręcznych testów eksploracyjnych, oceny użyteczności ani oceny złożonych przepływów użytkownika, szczególnie gdy wymagania szybko się zmieniają.

:::warning Zielony potok CI nie oznacza braku testów ręcznych
Zespół fakturowania LedgerLink czasem świętuje pełną automatyzację potoku, pomijając sesje eksploracyjne. Kontrole automatyczne dobrze wykrywają znane regresje, ale do wykrywania nieoczekiwanych problemów w przepływie pracy, niejasnych komunikatów błędów i nieprzewidzianych przypadków brzegowych nadal potrzebni są doświadczeni ludzie.
:::

## Dopasowanie strategii do dwóch produktów LedgerLink

Rozumiejąc, jak SDLC wpływa na testowanie, LedgerLink przestaje narzucać obu produktom jeden sztywny wzorzec. Wydawana dwa razy w roku bramka rozliczeń przelewów zachowuje uporządkowaną identyfikowalność modelu V, formalne raporty zakończenia faz i regulacyjne kontrole akceptacyjne, a jednocześnie przesuwa przeglądy statyczne i analizę testów do etapu tworzenia wymagań. Aplikacja webowa do faktur wykorzystuje TDD, scenariusze BDD, automatyczne bramki regresji CI/CD oraz ukierunkowane testowanie eksploracyjne w krótkich przyrostach. Oba produkty realizują cztery uniwersalne praktyki testowania SDLC, w tempie i zakresie właściwym dla ich kontekstu.
