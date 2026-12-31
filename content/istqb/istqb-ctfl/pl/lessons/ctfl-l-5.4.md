---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: pl
title: "Zarządzanie konfiguracją testware i obieg zarządzania defektami"
summary: "Stosowanie linii bazowych zarządzania konfiguracją, kontroli wersji i identyfikowalności dla spójnego testware oraz tworzenie kompletnych, odtwarzalnych raportów defektów obsługiwanych w jasnym procesie triage."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "NIST CSRC Glossary: Configuration Management"
    checked: '2026-12-30'
    expect: ["configuration management", "control"]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "NIST CSRC Glossary: Traceability"
    checked: '2026-12-30'
    expect: ["traceability", "requirements"]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: About Version Control"
    checked: '2026-12-30'
    expect: ["version control", "revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Niewytłumaczalna awaria portalu wyników laboratoryjnych szpitala
Tester integracji uruchamia regresję na kompilacji `v4.2.1-rc3` i zauważa brak kolumny zakresu referencyjnego w raportach PDF. Zgłasza skrótowo „PDF zepsuty, wysoki priorytet”, bez identyfikatora kompilacji, wersji przeglądarki, ID przykładowego zamówienia ani kroków odtworzenia. Programista pobiera najnowszą gałąź `main` (`v4.2.2-dev`), sprawdza inny raport pacjenta i widzi kolumnę, po czym oznacza zgłoszenie „Nie można odtworzyć”. Dwa dni później szpital odrzuca kandydata do wydania, bo lekarze widzą brak kolumny na danych podobnych do produkcyjnych. W tym samym incydencie zawiodły **zarządzanie konfiguracją** i **zarządzanie defektami**.
:::

## Jak zarządzanie konfiguracją wspiera testowanie

**Zarządzanie konfiguracją (CM)** zapewnia dyscyplinę identyfikowania, kontrolowania i śledzenia produktów pracy podczas wytwarzania i testowania (FL-5.4.1, K2). Kontrolowane produkty pracy to **elementy konfiguracji**: plany i strategie testów, warunki i przypadki testowe, skrypty, zestawy danych, wyniki, logi i raporty, a także testowane komponenty (często **elementy testowane**).

Złożone zasoby, takie jak całe środowisko staging, również są śledzone jako złożone elementy konfiguracji. CM zapisuje każdy składnik środowiska, jego dokładną wersję i relacje między składnikami, na przykład wersję silnika bazy danych, skrót obrazu kontenera, poziom poprawek systemu, ustawienia flag funkcji i wersję atrap usługi.

Po przeglądzie i formalnym zatwierdzeniu element konfiguracji staje się **linią bazową**. Każda późniejsza zmiana przechodzi kontrolowany proces zamiast niejawnej edycji. Zapisy przejść między liniami bazowymi pozwalają **wrócić do wcześniejszej linii bazowej**, by odtworzyć wynik, sprawdzić regresję lub przejść audyt.

CM zapewnia trzy gwarancje:

- **Jednoznaczną identyfikację i kontrolę wersji**: każdy element konfiguracji, w tym każdy element testowany, otrzymuje unikatowy identyfikator i numer wersji, a wszystkie modyfikacje są śledzone w kontroli wersji.
- **Śledzenie zmian i mapowanie relacji**: CM zapisuje, które wersje zmieniono, dlaczego i przez kogo, a także powiązania między artefaktami. Na przykład wymaganie `REQ-214` jest powiązane z przypadkiem testowym `TC-089`, który działa na usłudze `pdf-renderer:4.2.1-rc3` z zestawem danych `lab-panel-v2.json`. Zapewnia to nieprzerwaną **identyfikowalność** w całym procesie testowym.
- **Jednoznaczne odwołania w testware**: przypadki, logi i raporty defektów wskazują dokładne wersje i identyfikatory, a nie „najnowszy staging” ani „arkusz, który John wysłał w zeszłym tygodniu”.

We współczesnych potokach DevOps automatyczne CM integruje się z ciągłą integracją, ciągłym dostarczaniem i ciągłym wdrażaniem. Commity Git oznaczają kod aplikacji i automatyczne skrypty testowe, rejestry kontenerów przypinają niezmienne skróty obrazów, a szablony infrastruktury jako kod odtwarzają na żądanie identyczne, tymczasowe środowiska testowe.

:::predict Tester zmienia skrypt regresji dla przebudowanego przycisku płatności w gałęzi funkcji, ale uruchamia go wobec starszej gałęzi wydania z poprzednim układem. Wszystkie testy zawodzą. Która gwarancja CM zawiodła?
**Zgodność wersji i jednoznaczne odwołania między elementami konfiguracji.** Skrypt testowy i element testowany muszą być wersjonowane razem lub przypięte do pasujących linii bazowych, aby właściwa wersja testware działała na zgodnej kompilacji.
:::

## Proces zarządzania defektem: od wykrycia do zamknięcia

Ponieważ wykrywanie defektów jest jednym z głównych celów testowania, zespoły potrzebują wspólnego **procesu zarządzania defektami**, którego przestrzegają wszyscy interesariusze (FL-5.5.1, K3). Precyzja terminów CTFL ma znaczenie: gdy tester po raz pierwszy zapisuje nieoczekiwaną obserwację, jest ona ściśle rzecz biorąc **anomalią** (ISO/IEC/IEEE 29119-3 określa raporty defektów jako *raporty incydentów*). Podczas triage i analizy anomalia może okazać się rzeczywistym defektem kodu albo fałszywym alarmem spowodowanym błędnymi danymi testowymi, problemem środowiska, nieporozumieniem użytkownika lub niezatwierdzonym żądaniem zmiany.

Anomalie mogą być zgłaszane na każdym etapie SDLC. Podobny proces powinien obejmować wyniki testowania statycznego, np. alerty analizy statycznej i defekty z przeglądów. Proces określa reguły klasyfikacji (ważność, priorytet, komponent, przyczyna) i obieg:

1. **Klasyfikacja**: określ zasady przypisywania ważności, priorytetu, komponentu i kategorii przyczyny głównej.
2. **Zarejestruj (Nowy/Otwarty)**: opisz anomalię, podając wystarczająco dużo szczegółów i dowodów, by można ją było odtworzyć.
3. **Przeanalizuj i sklasyfikuj**: odtwórz zachowanie, wyklucz duplikaty i fałszywe alarmy, przypisz ważność i priorytet oraz powiąż zgłoszenie z wymaganiami lub elementami ryzyka.
4. **Zdecyduj o reakcji**: wybierz naprawę teraz, odroczenie do późniejszego wydania, oznaczenie jako duplikat, odrzucenie jako braku defektu lub działania zgodnego z projektem albo przekształcenie w żądanie zmiany.
5. **Napraw i wykonaj test potwierdzający**: programista usuwa defekt, a tester wykonuje test potwierdzający, czyli ponowny test, na poprawionej kompilacji oraz testy regresji w obszarach, na które mogła wpłynąć zmiana.
6. **Zamknij lub otwórz ponownie**: zamknij zgłoszenie, jeśli test potwierdzający zakończy się powodzeniem. Jeśli awaria nadal występuje, otwórz zgłoszenie ponownie i dołącz nowe dowody.

Raporty defektów służą trzem odrębnym celom:

- Dostarczają programistom i inżynierom dokładnych dowodów potrzebnych do szybkiego zdiagnozowania i usunięcia problemu.
- Zapewniają obiektywne dane do śledzenia jakości produktu pracy, takie jak liczba otwartych defektów, trendy ważności i gęstość defektów.
- Ujawniają wzorce, które wspierają **doskonalenie procesu** w wytwarzaniu i testowaniu, na przykład powtarzające się błędne konfiguracje mogą wskazywać na brak automatyzacji CM albo niejednoznaczne wymagania.

## Elementy kompletnego raportu defektu

Pełny raport CTFL v4.0 skraca czas triage:

| Pole | Cel | Przykład portalu szpitalnego |
|---|---|---|
| **Unikatowy identyfikator** | Jednoznaczne śledzenie między narzędziami, commitami i wydaniami | `DEF-4812` |
| **Tytuł (podsumowanie)** | Krótko opisuje komponent, warunek i awarię | `PDF lab report omits reference-range column for chemistry panels with >12 analytes` |
| **Data, organizacja, autor i rola** | Odpowiedzialność i ścieżka audytu | `2026-12-28`, Clinical IT QA, Maya Chen (Integration Tester) |
| **Obiekt testów i środowisko** | Wersja/kompilacja, system, przeglądarka, baza, konfiguracja i sprzęt | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 na Windows 11, staging `eu-west-2` |
| **Kontekst defektu** | Przypadek, działanie, faza SDLC, technika, lista lub dane | Testy integracji systemu, `TC-PDF-014` (BVA >12 wierszy), `chem-panel-15.json` |
| **Opis i odtworzenie** | Kroki i załączone logi, zrzuty, obrazy lub nagrania | 1. Zaloguj się jako `clinician_qa` 2. Otwórz zamówienie `ORD-9021` 3. Kliknij Export PDF. Załączniki: `def4812-missing-col.png`, `renderer-err.log` |
| **Oczekiwany i rzeczywisty wynik** | Wyjaśnia, dlaczego obserwacja jest niepowodzeniem | Oczekiwany: kolumna zakresu na stronie 1 i poprawne przejście na stronę 2. Rzeczywisty: nagłówek i wartości znikają po przekroczeniu 12 wierszy. |
| **Ważność (wpływ)** | Skala negatywnego wpływu na interesariuszy, działanie i wymagania | `High`: lekarz może błędnie odczytać wynik bez ręcznego sprawdzenia |
| **Priorytet (pilność)** | Pilność naprawy dla biznesu i harmonogramu | `Urgent / P1`: blokuje planowane uruchomienie szpitala |
| **Stan** | Bieżący etap cyklu życia zgłoszenia | `Otwarte`, później `Oczekuje na naprawę`, `Oczekuje na test potwierdzający`, `Ponownie otwarte`, `Zamknięte`, `Odroczone`, `Duplikat` lub `Odrzucone` |
| **Powiązania** | Przypadki, wymagania, ryzyko i inne defekty | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning Nie myl ważności z priorytetem
**Ważność** mierzy techniczny lub interesariuszowy **wpływ** defektu, a **priorytet** wskazuje, **jak szybko** należy go naprawić. Literówka w stopce wewnętrznego panelu może mieć niską ważność i priorytet. Literówka w nazwie firmy na regulowanej stronie startowej może mieć niski wpływ techniczny, ale wysoki priorytet biznesowy. Awaria w rzadko uruchamianym skrypcie migracji jednego klienta może mieć dużą ważność, lecz niski priorytet.
:::

## Interaktywny scenariusz: kompletność raportu i triage defektu

Przeanalizuj incydent portalu laboratoryjnego. Doprowadź zgłoszenie do rozwiązania, nie tracąc czasu ani nie ukrywając defektu blokującego wydanie.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Kompletność raportu defektu i proces triage",
  "prompt": "Tester wysłał krótkie zgłoszenie („PDF nie działa, wysoki priorytet”), a programista na nowszej gałęzi odpowiedział „Nie można odtworzyć”. Poprowadź poprawne triage.",
  "trademark": "ISTQB jest zarejestrowanym znakiem towarowym International Software Testing Qualifications Board. OpenCert Academy jest niezależną organizacją, która nie jest powiązana z ISTQB ani przez nie popierana.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "Jako lider triage widzisz niekompletne zgłoszenie. Co należy zrobić najpierw?",
      "choices": [
        {
          "label": "Od razu zamknąć jako Odrzucone, aby zmniejszyć liczbę otwartych błędów",
          "verdict": "avoid",
          "outcome": "Możliwy poważny defekt kliniczny został po cichu pominięty",
          "explain": "Zamknięcie niezbadanej anomalii w celu poprawienia metryk ukrywa rzeczywiste ryzyko. Brakujące dane oznaczają potrzebę zebrania dowodów, a nie przedwczesnego odrzucenia."
        },
        {
          "label": "Poprosić o brakujące dane CM i odtworzenia: dokładną kompilację i środowisko, dane, ponumerowane kroki, oczekiwany i rzeczywisty wynik oraz logi lub zrzuty",
          "next": "retest",
          "verdict": "best",
          "outcome": "Zebrano odtwarzalne dowody dla dokładnej linii bazowej",
          "explain": "Dobre triage pozostawia anomalię widoczną, zbierając jednoznaczne wersje (`pdf-renderer:4.2.1-rc3`), dane (`chem-panel-15.json`), zachowanie oczekiwane i rzeczywiste oraz logi, aby programiści mogli odtworzyć ten sam błąd."
        },
        {
          "label": "Przypisać zgłoszenie wszystkim programistom backendu i ustawić P0 bez odtwarzania",
          "verdict": "avoid",
          "outcome": "Wiele zespołów traci czas bez informacji umożliwiających działanie",
          "explain": "Eskalowanie priorytetu bez ID kompilacji, kroków i logów marnuje czas zespołów, które nie mogą sprawdzić, czy używają tej samej linii bazowej."
        }
      ]
    },
    "retest": {
      "prompt": "Programiści pobrali linię bazową `pdf-renderer:4.2.1-rc3`, odtworzyli problem z `chem-panel-15.json` i scalili poprawkę do `4.2.1-rc4`. Co pozwala ustawić status Closed?",
      "choices": [
        {
          "label": "Od razu zamknąć po scaleniu pull requesta przez programistę",
          "verdict": "avoid",
          "outcome": "Pominięto test potwierdzający i regresję",
          "explain": "Scalenie kodu nie potwierdza, że defekt zniknął w zbudowanym elemencie testowanym. Zgłoszenie powinno czekać na test potwierdzający poprawkę w docelowym środowisku."
        },
        {
          "label": "Ustawić stan „Oczekuje na test potwierdzający”, ponownie uruchomić `TC-PDF-014` i powiązane testy regresji PDF na `4.2.1-rc4`, a zamknąć dopiero po oczekiwanym wyniku",
          "verdict": "best",
          "outcome": "Zweryfikowane zamknięcie z zachowaną identyfikowalnością",
          "explain": "Test potwierdzający na dokładnej poprawionej linii bazowej dowodzi usunięcia błędu, regresja sprawdza sąsiednie układy, a zapis ID kompilacji zachowuje identyfikowalność CM."
        }
      ]
    }
  }
}
```

:::exam-lens Czego CTFL v4.0 wymaga w sekcjach 5.4 i 5.5
W **zarządzaniu konfiguracją (5.4)** zwracaj uwagę na **element konfiguracji**, **linię bazową** (zatwierdzony element zmieniany tylko przez kontrolę zmian), **powrót w celu odtworzenia** i **identyfikowalność**. W **zarządzaniu defektami (5.5, K3)** zadanie może wymagać wskazania brakujących pól raportu (kompilacja i środowisko, wynik oczekiwany i rzeczywisty, kroki, ważność i priorytet, logi lub powiązania) albo wyboru następnego statusu. Nie zamykaj przed pomyślnym testem potwierdzającym i stosuj spójne triage anomalii w testowaniu dynamicznym i statycznym.
:::
