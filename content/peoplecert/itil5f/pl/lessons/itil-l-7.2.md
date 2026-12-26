---
id: itil-l-7.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.2]
lang: pl
title: "ITIL, PRINCE2 i zarządzanie projektami"
summary: "Wyjaśnij, dlaczego zarządzanie projektami ma znaczenie w ITIL oraz jak PRINCE2 uzupełnia cykl życia produktu i usługi."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks", "What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Rozczarowanie systemem obsługi spraw po uruchomieniu
Rada miejska prowadzi dziewięciomiesięczną modernizację systemu obsługi spraw jako projekt o stałym budżecie. Projekt realizuje każdy kamień milowy na czas i w budżecie, zamyka radę projektu i kończy pracę. Trzy miesiące później operacje pierwszej linii zmagają się z przepływami pracy niezgodnymi z grafikami zmian, wsparcie nie ma szkolenia odciętego pod koniec, by utrzymać koszty, a nikt nie potrafi potwierdzić, czy zrealizowano oszczędności obiecane w uzasadnieniu biznesowym. Projekt osiągnął rezultaty rzeczowe, lecz usługa nie osiągnęła wyników, bo **zarządzanie projektami (PRINCE2)** i **zarządzanie usługami (ITIL)** rozdzielono na etapie przekazania.
:::




:::predict Przed sprawdzeniem: Kierownik projektu PRINCE2 dostarcza platformę płacową dwa tygodnie przed terminem i 5% poniżej budżetu, ale pomija szkolenie service desk i próby wycofania. Czy przy zamknięciu projektu można uznać, że osiągnięto pełną wartość?
**Nie.** Terminowe i oszczędne dostarczenie oprogramowania potwierdza wykonanie produktu projektu, nie wartość usługi. Właściciel usługi musi zaakceptować gotowość operacyjną, a przegląd korzyści po uruchomieniu porównać wyniki z poziomem bazowym.
:::


## Co musisz wiedzieć

### Projekty są sposobem realizacji wielu zmian

Zarządzanie projektami ma znaczenie w ITIL, ponieważ nowe lub zmienione produkty i usługi rzadko powstają wyłącznie w ramach rutynowych operacji. Projekt to tymczasowa organizacja z określonym rezultatem, budżetem, harmonogramem i nadzorem, które przypisują zadania oraz pozwalają zaakceptować ryzyko w ramach ograniczonego przedsięwzięcia. Działania w cyklu życia ITIL, takie jak rozpoznanie, projektowanie, budowanie i przekazanie, często są realizowane jako projekty lub przedsięwzięcia o podobnym charakterze. Bez dyscypliny projektowej rozmywają się finansowanie, obowiązki i kryteria odbioru, a usługi przejmują niedokończone zmiany.

Gdy scenariusz obejmuje ograniczone finansowanie, termin lub decyzję o uruchomieniu, zarządzanie projektami ma zastosowanie, nawet w organizacji działającej zgodnie z ITIL.

### PRINCE2 zapewnia kontrolę etapów i rozliczalność

PRINCE2 to uporządkowana metodyka zarządzania projektami. Obejmuje zdefiniowane tematy, takie jak organizacja, plany, ryzyko i postępy, procesy od przygotowania projektu do jego zamknięcia oraz zarządzanie przez wyjątki w ramach uzgodnionych tolerancji. Granice etapów wymuszają podejmowanie decyzji o kontynuacji, korekcie lub zatrzymaniu na podstawie dowodów. Role rozdzielają kierowanie, zarządzanie i realizację, dzięki czemu odpowiedzialność jest jasna. W kontekście ITIL dyscyplina PRINCE2 chroni zmiany w usługach przed niejasnym sponsorem i rozszerzaniem zakresu w trakcie prac.

Dopasuj terminy PRINCE2 do ich funkcji: tolerancje wyznaczają granice wyjątków, bramki etapów dostarczają dowodów do decyzji o kontynuacji, a zamknięcie potwierdza przekazanie odpowiedzialności właścicielowi usługi.

### Projekty kończą się przekazaniem, a usługi potwierdzają wartość

Uzupełnianie się podejść widać przy przekazaniu. Zamknięcie projektu PRINCE2 przenosi produkty, dokumentację, potrzeby szkoleniowe i gotowość operacyjną do zakresu odpowiedzialności właściciela usługi. Następnie praktyki ITIL obsługują usługę, mierzą wyniki i doświadczenia, zarządzają pojawiającymi się incydentami i problemami oraz zasilają ciągłe doskonalenie. Przeglądy korzyści po uruchomieniu sprawdzają, czy uzasadnienie biznesowe projektu było trafne. Przypadek rady miejskiej zawiódł dokładnie na tym styku: zaakceptowano wyniki bez gotowości operacyjnej i pomiarów korzyści, więc wartość wyciekła po zamknięciu projektu.

W swoim rozumowaniu uwzględnij cały cykl życia po uruchomieniu. Odbiór przez operacje i pomiar korzyści powinny znaleźć się w odpowiedzi.

### Nadzór łączy decyzje projektowe i usługowe

Wspólny nadzór zapobiega sytuacji, w której projekt i obszar usługowy optymalizują działania kosztem siebie nawzajem. Decyzje inwestycyjne zestawiają koszt projektu z wynikami usługi w całym okresie jej życia. Rejestry ryzyka przekazują ryzyka projektowe do zarządzania problemami i dostawcami, gdy ma to zastosowanie. Wnioski z ciągłego doskonalenia w operacjach kształtują kolejne założenia projektowe. ITIL współdziała z PRINCE2 i innymi metodykami nadzoru oraz zarządzania projektami, aby pomagać organizacjom odpowiedzialnie wdrażać zmiany, przy czym każda metodyka wykonuje zadanie, do którego została przeznaczona.

Wybieraj opcje łączące nadzór nad projektem z wynikami usługi, gotowością operacyjną i przeglądem korzyści po projekcie.

Weryfikacja wymaga nowej obserwacji, a nie pamięci o właśnie wprowadzonej zmianie. Otwórz ponownie rekord zgłoszenia dotyczącego modernizacji systemu zarządzania sprawami rady miejskiej i porównaj w tych samych polach wartości przed zmianą, wykonaną czynność i wartości po zmianie. Sprawdź również trwałość rozwiązania, a nie tylko natychmiastowy wynik: ustawienie zapisane w niewłaściwym miejscu, rola przyznana niewłaściwej grupie lub dokument połączony z niewłaściwym rekordem usługi przejdą pobieżną kontrolę, ale zawiodą podczas kolejnego audytu lub incydentu. Sprawdź też powiązane rekordy. Jeśli zmienił się rekord dostawcy, potwierdź, że rekord konsumenta usługi nadal wskazuje aktywną umowę. Jeśli zmieniła się mapa strumienia wartości, potwierdź, że właściciel i aktualna liczba kroków nadal odpowiadają tablicy zespołu. Jeśli zaktualizowano przewodnik po praktykach, potwierdź, że lokalna procedura wskazuje nową wersję, a nie pobraną kopię, za którą nikt już nie odpowiada. Zapisz dokładne źródło, z którego skorzystano, datę oraz pole potwierdzające powodzenie, aby osoba kontrolująca mogła powtórzyć sprawdzenie bez ponownego proszenia Cię o zalogowanie. Ten nawyk zamienia wiarygodnie brzmiącą odpowiedź w dowód, a dowody są tym, co premiują opcje egzaminacyjne, gdy dwa wybory wydają się pomocne, ale tylko jeden odpowiada określonemu celowi, zakresowi i ograniczeniu.

## Jak to działa w praktyce

Połącz projekt w stylu PRINCE2 z przekazaniem usługi i przeglądem korzyści dla modernizacji realizowanej przez radę miejską.

1. Zapisz uzasadnienie biznesowe w kategoriach wyników usługi, wskazując miary, za które ktoś będzie odpowiadać po uruchomieniu.
2. Oceniaj bramki etapów na podstawie dowodów: gotowości, szkoleń, wsparcia i warunków dostawców, a nie samych dat.
3. Określ granice tolerancji, aby wyjątki były eskalowane, zanim po cichu pochłoną budżet.
4. Zamknij projekt, przekazując produkty, instrukcje operacyjne, materiały szkoleniowe i otwarte ryzyka właścicielowi usługi.
5. W uzgodnionych terminach po uruchomieniu sprawdzaj korzyści względem wartości bazowych zapisanych na początku.
6. Przekazuj wnioski operacyjne do kolejnych założeń projektowych w ramach ciągłego doskonalenia.

```text
zintegrowany styk zarządzania PRINCE2 i ITIL (modernizacja obsługi spraw):
- Business case:    bazowy czas i koszt obecnego cyklu spraw; uzasadnienie projektu powiązane z wynikami działającej usługi
- Bramki etapowe:   szkolenie, runbooki wsparcia i dopasowanie do grafiku zmian jako obowiązkowe produkty bramki
- Tolerancje:       progi kosztu/czasu/zakresu uruchamiają eskalację wyjątku przed cięciem operacyjności
- Zamknięcie projektu: formalne przekazanie usługi, otwarty rejestr ryzyk i plan przeglądu korzyści właścicielowi usługi
- Po zamknięciu:    przegląd korzyści po 90 dniach i 180 dniach względem bazy; wnioski trafiają do Ciągłego doskonalenia
```

Wzorzec egzaminacyjny dotyczy pracy na styku. PRINCE2 kontroluje ograniczone przedsięwzięcie projektowe za pomocą etapów, tolerancji i rozliczalnych ról. ITIL zapewnia, że zmieniona usługa trafia do zarządzanego cyklu życia z właścicielem, miarami i doskonaleniem. Odpowiedzi kończące się na uruchomieniu pomijają sens połączenia tych podejść, ponieważ wartość pojawia się dopiero wtedy, gdy operacje obsługują zmianę, a dowody dotyczące korzyści potwierdzają założenia.

| Obszar | Podejście PRINCE2 | Podejście ITIL w cyklu życia |
|---|---|---|
| Rozpoczęcie zmiany | Uzasadnienie biznesowe, role, tolerancje | Rozpoznanie zapotrzebowania i oczekiwanych wyników |
| Realizacja zmiany | Plany etapów i kontrola wyjątków | Działania związane z projektowaniem, budowaniem i przekazaniem |
| Potwierdzenie wartości | Raport zamknięcia i wnioski | Eksploatacja, pomiar wyników i ciągłe doskonalenie |

:::warning Typowe awarie na styku projektu i usługi
- **Ogłaszanie realizacji wartości w dniu go-live**: projekty dostarczają produkty, a bieżąca eksploatacja usługi realizuje i potwierdza korzyści w czasie.
- **Cięcie szkoleń lub runbooków dla utrzymania budżetu projektu**: oszczędność groszy przy budowie kosztuje później lata obsługi incydentów.
- **Prowadzenie zarządzania projektem i usługą w oddzielnych światach**: wspólne uzasadnienie inwestycji musi uwzględniać łącznie koszt budowy i wieloletnie koszty operacyjne.
- **Brak bazowego pomiaru sprzed projektu**: bez miar początkowych przegląd korzyści po zamknięciu nie potwierdzi poprawy wyników.
:::

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-7.2
- Rozpoznawaj, że **ITIL współdziała z PRINCE2** i innymi ramami zarządzania projektami: projekty bezpiecznie dostarczają ograniczone zmiany, a ITIL zarządza bieżącym cyklem życia produktu i usługi.
- Znaj główne atuty **PRINCE2**: **uzasadnienie w business case**, **zarządzanie etapami**, **zarządzanie przez wyjątki z tolerancjami** oraz **jasne role kierowania, zarządzania i dostarczania**.
- Wykraczaj poza zamknięcie projektu: wymagaj **formalnego przekazania operacyjnego wskazanemu właścicielowi usługi**, **produktów gotowości operacyjnej**, **przeglądu korzyści po uruchomieniu względem poziomu bazowego** i **przekazania wniosków operacyjnych do Ciągłego doskonalenia**.
:::

## Podsumowanie

- Modernizacja systemu zarządzania sprawami rady miejskiej: zacznij od określonego wyniku, wskaż właściciela i sprawdź rekord potwierdzający rezultat.
- **Projekty są sposobem realizacji wielu zmian**: Zarządzanie projektami ma znaczenie w ITIL, ponieważ nowe lub zmienione produkty i usługi rzadko powstają wyłącznie w ramach rutynowych operacji.
- **PRINCE2 zapewnia kontrolę etapów i rozliczalność**: PRINCE2 to uporządkowana metodyka zarządzania projektami. Obejmuje zdefiniowane tematy, takie jak organizacja, plany, ryzyko i postępy, procesy od przygotowania projektu do jego zamknięcia oraz zarządzanie przez wyjątki w ramach uzgodnionych tolerancji.
- **Projekty kończą się przekazaniem, a usługi potwierdzają wartość**: Uzupełnianie się podejść widać przy przekazaniu.
- **Nadzór łączy decyzje projektowe i usługowe**: Wspólny nadzór zapobiega sytuacji, w której projekt i obszar usługowy optymalizują działania kosztem siebie nawzajem.
- Zamknij zgłoszenie dopiero wtedy, gdy nowe sprawdzenie potwierdza cel, a dowód został zapisany w rekordzie.
