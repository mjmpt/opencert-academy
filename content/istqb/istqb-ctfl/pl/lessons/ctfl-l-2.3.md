---
id: ctfl-l-2.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.3]
lang: pl
title: "Testowanie konserwacyjne: wyzwalacze, zakres i analiza wpływu"
summary: "Podsumuj, kiedy i dlaczego testowanie konserwacyjne jest wykonywane w systemach produkcyjnych, rozróżnij wyzwalacze modyfikacji, migracji i wycofania oraz stosuj analizę wpływu do bezpiecznego określania zakresu regresji."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Testing Throughout the Software Development Lifecycle
      - Waterfall, Agile, DevOps
  - url: https://dora.dev/capabilities/version-control/
    title: "Version Control (DORA)"
    checked: '2026-12-30'
    expect: [version control, configuration, traceability]
  - url: https://dora.dev/capabilities/deployment-automation/
    title: "Deployment Automation (DORA)"
    checked: '2026-12-30'
    expect: [deployment automation, automated]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Migracja i wycofanie starszego systemu w MetroTransit
MetroTransit utrzymuje system kart taryfowych działający przez całą dobę na 180 stacjach. W ciągu najbliższych sześciu miesięcy zespół stanie przed trzema różnymi zdarzeniami: wdrożeniem awaryjnej poprawki po wygaśnięciu certyfikatu TLS, przeniesieniem głównej bazy danych pasażerów ze starzejącego się klastra lokalnego do zarządzanej bazy w chmurze oraz wycofaniem dziesięcioletniego portalu raportowania kiosków. Ze względu na wymagania audytu publicznego jego dane historyczne muszą pozostać czytelne przez siedem lat. Żadne z tych zdarzeń nie jest budową nowego produktu, ale pominięcie ukierunkowanych testów konserwacyjnych grozi zatrzymaniem porannych bramek dla dojeżdżających.
:::

## Zakres testowania konserwacyjnego i różnice

Po wdrożeniu oprogramowania do produkcji praca inżynierska skupia się na **utrzymywaniu** działających systemów: poprawianiu defektów (korekcyjne), dostosowaniu do nowych środowisk lub przepisów (adaptacyjne), poprawie wydajności lub łatwości utrzymania (doskonalące) albo bezpiecznym wycofaniu usług z końca cyklu życia. **Testowanie konserwacyjne** ocenia:

1. **Same zmiany**, sprawdzając poprawność poprawki, aktualizacji, skryptu migracji lub procedury wycofania.
2. **Niezmienione części systemu**, które mogą ucierpieć wskutek niezamierzonych efektów ubocznych, czyli testuje regresję.

W przeciwieństwie do budowy nowego systemu testowanie konserwacyjne często odbywa się przy niepełnej lub nieaktualnej dokumentacji, ograniczonej dostępności środowisk odpowiadających skali danych produkcyjnych, silnych wymaganiach dostępności i aktywnie korzystających klientach. Dlatego zakres testów trzeba dobrać, równoważąc **ryzyko zmiany**, **rozmiar istniejącego systemu** i **wielkość zmiany**.

## Trzy wyzwalacze testowania konserwacyjnego

CTFL v4.0.1 grupuje wszystkie zdarzenia rozpoczynające testowanie konserwacyjne w **trzy wyzwalacze**: **modyfikacje**, **migracje** i **wycofania**.

### 1. Modyfikacje

Modyfikacje obejmują **planowane ulepszenia** (funkcje w wydaniu), **zmiany korekcyjne** (planowane poprawki błędów), **zmiany awaryjne** (pilne poprawki krytycznych awarii lub aktywnych podatności) oraz **zmiany środowiska operacyjnego**, na przykład poprawki bezpieczeństwa systemu operacyjnego, aktualizacje bibliotek lub rotację certyfikatów TLS.

Zakres zależy od pilności. Planowane kwartalne ulepszenie funkcji może przejść pełną analizę, projektowanie i cykle regresji. Awaryjna poprawka płatności o 2:00 w nocy skupia się na odtworzeniu i potwierdzeniu poprawki oraz kontroli dymnej i regresji obszarów wysokiego ryzyka, a potem, jeśli zabrakło czasu, na szerszej walidacji.

### 2. Migracje

Migracja przenosi system, bazę danych lub zestaw danych **z jednej platformy operacyjnej, środowiska lub wersji do innej**. Przykładem jest przeniesienie bazy pasażerów MetroTransit z lokalnego Oracle do PostgreSQL w chmurze, przejście klienta desktopowego na Linux albo aktualizacja bramek na stacjach do nowej wersji środowiska wykonawczego.

Testowanie migracji obejmuje **oba środowiska i połączenie między nimi**:
- **Testy operacyjne nowego środowiska**: konfiguracja, łączność, opóźnienia, kontrola dostępu i przełączanie awaryjne.
- **Testy migrowanego oprogramowania na nowej platformie**: regresja funkcjonalna i niefunkcjonalna.
- **Testy konwersji i integralności danych**: liczba wierszy, sumy kontrolne, kodowanie znaków, przesunięcia stref czasowych, zasady zaokrąglania, integralność kluczy obcych i próby wycofania migracji ze starszych magazynów danych.

### 3. Wycofanie

Gdy aplikacja lub komponent osiąga **koniec życia**, wycofanie wymaga ostrożnego testowania, a nie tylko wyłączenia serwera. Testy wycofania sprawdzają:
- **Migrację lub archiwizację danych**: rekordy historyczne, takie jak siedmioletnie dzienniki audytowe MetroTransit, trafiają poprawnie do archiwum i pozostają czytelne oraz możliwe do pobrania na żądanie regulatora lub audytora.
- **Procedury odtwarzania i pobierania**: zespół rzeczywiście odzyskuje zarchiwizowane rekordy, zamiast zakładać, że kopie zapasowe działają.
- **Bezpieczne współistnienie i przełączenie**: w okresie, gdy stare i nowe systemy działają równolegle, testy potwierdzają, że osierocone zadania, webhooki i źródła rozliczeń nie zapisują do wycofanej usługi ani nie pozostawiają uszkodzonych integracji.

| Wyzwalacz | Przykład MetroTransit | Główny zakres testów | Ukryte ryzyko pominięcia |
|---|---|---|---|
| **Modyfikacja** | Awaryjny certyfikat TLS lub poprawka bezpieczeństwa, albo planowana zmiana strefy taryfowej | Zmienione zachowanie i regresja powiązanych przepływów | Poprawka psuje ponowienia odczytu karty lub po cichu uwierzytelnianie API |
| **Migracja** | Przeniesienie bazy pasażerów z klastra lokalnego do chmury | Działanie nowej platformy, integralność konwersji i regresja | Obcięte ułamki opłat, zmiany stref czasowych lub wolne zapytania |
| **Wycofanie** | Wyłączenie starszego portalu raportowania kiosków | Archiwizacja, pobieranie i odtwarzanie na potrzeby audytu, czyste odłączenie zależności | Nieczytelne archiwa zgodności lub awarie zadań rozliczeniowych |

:::exam-lens Szybkie klasyfikowanie wyzwalaczy
Dopasuj wyzwalacz do **czasownika** w scenariuszu:
- *„Poprawiono, zaktualizowano, awaryjnie naprawiono, ulepszono lub zaktualizowano system operacyjny/bibliotekę”* oznacza **modyfikację**.
- *„Przeniesiono z platformy A na platformę B albo skonwertowano dane do nowego systemu”* oznacza **migrację**.
- *„Wycofano, zamknięto, wyłączono lub zarchiwizowano aplikację po końcu jej życia”* oznacza **wycofanie**.
:::

## Analiza wpływu: bezpieczne ustalanie zakresu testów

Zmiany konserwacyjne dotykają działających systemów z wieloletnimi zależnościami. Testowanie wszystkiego od zera rzadko jest praktyczne, ale sprawdzenie wyłącznie zmienionych linii pomija uszkodzonych odbiorców zależnych. **Analiza wpływu** ocenia, które części oprogramowania, dane, testy i połączone systemy mogą zostać objęte zmianą, zanim zespół ustali zakres i harmonogram testów.

Analiza wpływu odpowiada na cztery pytania:
1. **Które komponenty, API, bazy i systemy zewnętrzne zależą od zmienianego artefaktu?** Grafy zależności, historia kontroli wersji i dwukierunkowe powiązania identyfikowalności pokazują bezpośredni i pośredni zasięg.
2. **Które istniejące przypadki testowe i dane nadal są poprawne, wymagają aktualizacji albo powinny zostać wycofane?**
3. **Jakie nowe testy trzeba napisać dla zmienionego zachowania lub skryptu migracji?**
4. **Jak duży zestaw regresyjny trzeba uruchomić, aby utrzymać akceptowalny poziom ryzyka rezydualnego?**

### Kiedy analiza wpływu jest trudna

Nawet doświadczone zespoły napotykają trudności w starszych systemach. CTFL wskazuje typowe przeszkody:
- **Brakujące, nieaktualne lub niepoprawne specyfikacje i dokumentacja**, a wiedza pozostawiona przez dawnych autorów nie została zapisana.
- **Słaba lub zerwana identyfikowalność** między wymaganiami, modułami kodu, schematami baz i przypadkami testowymi.
- **Nieutrzymywane lub słabo udokumentowane testy**, którym nikt nie ufa ani nie rozumie ich celu.
- **Ograniczona wiedza domenowa lub wsparcie narzędzi**, brak map zależności i automatycznych testów kontraktowych albo silne, splątane powiązania.
- **Mała dbałość o łatwość utrzymania podczas pierwotnego projektu**, przez co drobne zmiany nieprzewidywalnie wpływają na niezwiązane moduły.

:::predict MetroTransit wycofuje w przyszłym miesiącu starszy portal raportowania kiosków. Kierownik twierdzi: „Nie trzeba testować, bo usuwamy oprogramowanie, a nie dodajemy funkcje”. Jak odpowiesz w oparciu o zasady testowania konserwacyjnego CTFL?
**Wycofanie jest jawnym wyzwalaczem testowania konserwacyjnego.** Nawet przy zamykaniu aplikacji zespół musi przetestować poprawność archiwizacji lub migracji danych, sprawdzić, czy zarchiwizowane rekordy można odtworzyć i odczytać przez siedmioletni okres audytowy, oraz potwierdzić, że dalsze zadania i integracje partnerów kończą się poprawnie lub przechodzą do usługi zastępczej.
:::

:::warning Awaryjne poprawki również wymagają analizy wpływu
Podczas krytycznej awarii inżynierowie czują presję, by natychmiast wdrożyć jednowierszową poprawkę. Nawet **pięciominutowa kontrola wpływu**, obejmująca bezpośrednich wywołujących, migracje bazy oraz krytyczne testy dymne i potwierdzające, znacząco ogranicza ryzyko przekształcenia jednej awarii w poważniejszy efekt kaskadowy.
:::

## Praktyczna lista kontrolna przed zmianą konserwacyjną

Przed oknem modyfikacji, migracji lub wycofania MetroTransit zespół uzgadnia krótki punkt kontroli gotowości:
- **Określ wyzwalacz**: modyfikacja, migracja lub wycofanie, oraz pilność planowana lub awaryjna.
- **Przeprowadź analizę wpływu** z użyciem różnic kontroli wersji, powiązań identyfikowalności i map zależności, aby określić zmienione obszary i cele regresji.
- **Zaktualizuj artefakty testowe**: odśwież stare dane, popraw asercje i dodaj testy migracji lub prób odtwarzania archiwum.
- **Przećwicz wycofanie i sprawdź obserwowalność** przez zautomatyzowane potoki wdrożeniowe, aby nieoczekiwane regresje można było bezpiecznie cofnąć.
- **Udokumentuj ryzyko rezydualne** dla interesariuszy, jeśli ograniczenia czasu zawężają awaryjną regresję, i zaplanuj dalsze kontrole po ustabilizowaniu systemu.

Traktując modyfikacje, migracje i wycofania z taką samą uporządkowaną dyscypliną jak nowe funkcje oraz opierając decyzje na analizie wpływu i wiarygodnej identyfikowalności, zespoły chronią dostępność bez paraliżowania operacji.
