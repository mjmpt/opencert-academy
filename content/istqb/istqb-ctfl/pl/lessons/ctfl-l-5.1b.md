---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: pl
title: "Techniki szacowania, priorytetyzacja testów, piramida testów i kwadranty testowania"
summary: "Szacowanie nakładu testów za pomocą proporcji, ekstrapolacji, Wideband Delphi i trzypunktowej estymacji PERT; priorytetyzacja zestawów testów według ryzyka, pokrycia i wymagań; stosowanie piramidy testów i kwadrantów testowania."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Google SRE Book: Testing for Reliability"
    checked: '2026-12-30'
    expect: ["unit test", "integration test", "system test", "regression"]
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: ["continuous delivery", "changing requirements", "regular intervals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szacowanie i ustalanie kolejności testów QA dla wydania optymalizatora tras logistycznych
Przewoźnik przygotowuje duże wydanie platformy do optymalizacji tras dyspozytorskich. Kierownictwo zadaje dwa pilne pytania: ile osobogodzin testerów będzie potrzebne i które testy należy uruchomić najpierw, jeśli okno wydania skróci się o połowę? Dane historyczne wskazują, że w poprzednich wydaniach na każde 3 godziny programowania przypadały 2 godziny testowania, ale starsi inżynierowie znacznie różnią się w ocenie czasu potrzebnego na weryfikację nowego silnika trasowania materiałów niebezpiecznych. Połączenie uporządkowanego szacowania, jawnych reguł priorytetyzacji, piramidy testów i kwadrantów testowania daje interesariuszom uczciwe liczby oraz uzasadnioną kolejność wykonania.
:::

## Cztery techniki dokładnego szacowania nakładu testów

**Szacowanie nakładu testów** przewiduje ilość pracy testowej potrzebnej do osiągnięcia celów projektu lub wydania (FL-5.1.4, K3). Każda estymata opiera się na założeniach i zawiera niepewność, dlatego należy zawsze podawać założenia razem z liczbą. Praktyczna zasada od razu poprawia dokładność: **małe zadania łatwiej oszacować niż duże**. Przed przypisaniem godzin należy podzielić szerokie inicjatywy („przetestować przebudowę rozliczeń”) na mniejsze, konkretne zadania testowe.

ISTQB CTFL v4.0 opisuje cztery techniki szacowania, podzielone na **oparte na metrykach** (dane historyczne lub obserwowane) i **oparte na wiedzy ekspertów**:

| Technika | Kategoria | Zasada działania | Przykład |
|---|---|---|---|
| **Proporcje** | Oparta na metrykach | Wyznacza standardowe proporcje na podstawie wcześniejszych projektów (najlepiej własnych), a następnie stosuje je do znanej estymaty nowego projektu. | Historyczna proporcja programowania do testowania wynosi `3:2`. Jeśli programowanie zajmie 600 osobodni, estymowany nakład testów to `600*(2/3)=400` osobodni. |
| **Ekstrapolacja** | Oparta na metrykach | Zbiera pomiary na początku *bieżącego* projektu i matematycznie przewiduje pozostały nakład. Dobrze pasuje do iteracyjnych SDLC. | Testowanie zajęło 38, 42 i 40 godzin w ostatnich trzech sprintach. Ekstrapolowana estymata na kolejny sprint to średnia: `(38+42+40)/3=40` godzin. |
| **Wideband Delphi** | Oparta na wiedzy ekspertów | Iteracyjna technika uzgadniania: eksperci szacują niezależnie, porównują wyniki, omawiają wartości poza ustalonym zakresem, a następnie ponownie szacują w odosobnieniu, aż osiągną zgodę. **Planning Poker** to popularny wariant Agile wykorzystujący karty. | Pięciu testerów niezależnie szacuje migrację zabezpieczeń (`4, 6, 8, 8, 21` godzin). Po omówieniu dodatkowej konfiguracji testu penetracyjnego druga anonimowa runda zbiega się do `13` godzin. |
| **Estymacja trzypunktowa (PERT)** | Oparta na wiedzy ekspertów | Dla zadania zbiera wartości optymistyczną (`a`), najbardziej prawdopodobną (`m`) i pesymistyczną (`b`). Oblicza średnią ważoną `E=(a+4*m+b)/6` i odchylenie standardowe `SD=(b-a)/6`. | Dla `a=6`, `m=9`, `b=18` godzin: `E=(6+4*9+18)/6=10` godzin, `SD=(18-6)/6=2` godziny. Wynik to `10±2` osobogodziny (`8` do `12`). |

Pamiętaj, że **odchylenie standardowe (`SD`)** jest szczególną zaletą estymacji trzypunktowej: w odróżnieniu od pojedynczej liczby pokazuje szerokość przedziału niepewności. Dwa zadania mogą mieć tę samą oczekiwaną estymatę (`E=10` godzin), ale zadanie z `a=8, m=10, b=12` (`SD=0.67`) jest znacznie bardziej przewidywalne niż zadanie z `a=2, m=8, b=26` (`SD=4`).

:::predict Załóżmy, że estymaty zadania testów migracji wynoszą `a=5`, `m=8` i `b=23` osobogodziny. Jakie są oczekiwany nakład `E` i błąd pomiaru `SD`?
`E=(5+4*8+23)/6=60/6=10` osobogodzin, a `SD=(23-5)/6=18/6=3` osobogodziny. Podaj estymatę jako `10±3` osobogodziny (`7` do `13`). Zwróć uwagę, że pesymistyczna wartość podnosi `E` (`10`) ponad wartość najbardziej prawdopodobną (`8`).
:::

## Laboratorium praktyczne: popraw estymator PERT w Pythonie

Uzupełnij funkcje `pert_expected` i `pert_sd` w pliku `estimate_pert.py`, stosując średnią ważoną i wzory na odchylenie standardowe z CTFL v4.0. Kliknij **Run & Check**, aby zweryfikować wyniki dla dwóch przypadków estymacji.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Oblicz nakład PERT i odchylenie standardowe dla trzech punktów",
  "prompt": "Zmień pert_expected tak, aby obliczała (a+4*m+b)/6, a pert_sd tak, aby obliczała (b-a)/6. Oba przypadki testowe mają wypisać oczekiwane liczby całkowite.",
  "trademark": "ISTQB jest zarejestrowanym znakiem towarowym International Software Testing Qualifications Board. OpenCert Academy jest niezależną organizacją, która nie jest powiązana z ISTQB ani przez nie popierana.",
  "hint": "W pert_expected użyj (a+4*m+b)/6, a w pert_sd użyj (b-a)/6. Zachowaj int(...) wokół zwracanych wartości.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Zastąp oba obliczenia TODO wzorami PERT na średnią ważoną i odchylenie standardowe."
    }
  ],
  "tests": [
    {
      "name": "Oblicza dokładnie średnią ważoną PERT i SD",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "Przypadek 1 (E=10, SD=2) i przypadek 2 (E=12, SD=4) są zgodne ze wzorami PERT.",
      "failMsg": "Oczekiwany wynik '10 2 12 4'. Sprawdź (a+4*m+b)/6 oraz (b-a)/6."
    },
    {
      "name": "Dzieli (b-a) przez 6 przy obliczaniu odchylenia standardowego",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "Wzór na odchylenie standardowe odpowiada SD=(b-a)/6.",
      "failMsg": "W funkcji pert_sd zastosuj (b-a)/6."
    }
  ]
}
```

## Priorytetyzacja przypadków testowych przy małej ilości czasu

Po zebraniu przypadków i procedur testowych w zestawy zespół musi ustalić kolejność ich wykonania (FL-5.1.5, K3). W praktyce dominują trzy strategie:

1. **Priorytetyzacja oparta na ryzyku**: najpierw uruchamia przypadki testowe dotyczące najwyższych poziomów ryzyka, określonych przez analizę ryzyka produktu. W aplikacji logistycznej testy ograniczeń przewozu materiałów niebezpiecznych przez tunele poprzedzają kontrolę kosmetycznego koloru pinezki na mapie.
2. **Priorytetyzacja oparta na pokryciu**: porządkuje przypadki według uzyskiwanego pokrycia, na przykład instrukcji lub gałęzi. W wariancie **priorytetyzacji dodatkowego pokrycia** pierwszy wybrany przypadek daje największe łączne pokrycie, a każdy kolejny dodaje najwięcej *wcześniej niepokrytych* linii lub gałęzi.
3. **Priorytetyzacja oparta na wymaganiach**: stosuje priorytety wymagań ustalone przez interesariuszy biznesowych, uruchamiając testy wymagań krytycznych dla misji przed testami ulepszeń o mniejszej wartości.

Rzeczywiste harmonogramy nakładają dwa praktyczne ograniczenia, które mogą **zmienić** czysty porządek priorytetów:

- **Zależności**: jeśli przypadek o wysokim priorytecie zależy od przypadku o niższym priorytecie (na przykład zatwierdzenie przesyłki wymaga wcześniejszego utworzenia prawidłowego konta przewoźnika), najpierw trzeba wykonać test warunku wstępnego.
- **Dostępność zasobów**: jeśli specjalistyczne środowisko, urządzenie lub ekspert jest dostępny tylko we wtorek rano, zależne przypadki należy uruchomić w tym oknie bez względu na samą pozycję w rankingu.

## Piramida testów: równowaga między szybkością, izolacją i zakresem

**Piramida testów** (spopularyzowana pierwotnie przez Mike’a Cohna) pomaga rozdzielać wysiłek automatyzacji według warstw testów o różnej szczegółowości (FL-5.1.6, K1):

- **Dolna warstwa (testy jednostkowe/komponentów)**: małe, dobrze izolowane i szybkie kontrole pojedynczej funkcji, klasy lub modułu. Każdy test obejmuje wąski fragment, dlatego tworzy się ich **wiele** i uruchamia w kilka sekund przy każdym commicie.
- **Środkowa warstwa (testy usług, integracji komponentów i API)**: testy o umiarkowanej szybkości i zakresie, które weryfikują kontrakty i logikę biznesową między usługami lub bazami danych, bez sterowania pełną przeglądarką graficzną.
- **Górna warstwa (testy interfejsu i end-to-end)**: duże, wolne i słabiej izolowane kontrole, które przechodzą przez cały system tak jak użytkownik końcowy. Ponieważ każdy test end-to-end obejmuje wiele funkcji, jest wolniejszy i bardziej kruchy, należy utrzymywać ich **niewiele** i skupiać się na podstawowych przepływach.

W miarę przechodzenia od podstawy do wierzchołka **maleje szczegółowość** (test obejmuje więcej połączonego kodu), **maleje izolacja** (więcej zależności zewnętrznych może przerwać wykonanie), a **rośnie czas wykonania**. Odwrócenie piramidy i nadmiar wolnych testów interfejsu tworzą „rożek lodowy”, opóźniają informację zwrotną i zwiększają koszt utrzymania.

## Kwadranty testowania: mapowanie typów testów Agile na ich cel

Zaproponowane przez Briana Maricka i spopularyzowane przez Lisę Crispin i Janet Gregory **kwadranty testowania** pomagają zespołom Agile przedstawić poziomy i typy testów na dwóch osiach (FL-5.1.7, K2): czy test jest **zorientowany na technologię**, czy **zorientowany na biznes**, oraz czy **wspiera zespół** (ukierunkowuje dalszy rozwój), czy **krytykuje produkt** (ocenia gotowe działanie względem oczekiwań).

| Kwadrant | Orientacja i cel | Typowe poziomy i typy testów | Tendencja do automatyzacji |
|---|---|---|---|
| **Q1** | **Technologia**, **wspiera zespół** | Testy komponentów (jednostkowe) i integracji komponentów | Należy je automatyzować i bezpośrednio integrować z CI |
| **Q2** | **Biznes**, **wspiera zespół** | Testy funkcjonalne, przykłady, testy historyjek użytkownika, prototypy UX, testy API i symulacje (weryfikacja kryteriów akceptacji) | Automatyczne lub ręczne, zależnie od kontekstu |
| **Q3** | **Biznes**, **krytykuje produkt** | Testowanie eksploracyjne, testy użyteczności, testy akceptacyjne użytkownika (UAT) | Zorientowane na użytkownika i często wykonywane ręcznie |
| **Q4** | **Technologia**, **krytykuje produkt** | Testy dymne i testy niefunkcjonalne *z wyjątkiem* użyteczności (wydajność, obciążenie, bezpieczeństwo, niezawodność, przenośność) | Często automatyczne przy użyciu specjalistycznych narzędzi |

W typowych pytaniach egzaminacyjnych pojawia się różnica między Q3 i Q4: **testy użyteczności należą do Q3** (krytyka z perspektywy biznesu wymagająca ludzkiej oceny), a **pozostałe testy niefunkcjonalne** (obciążenie, bezpieczeństwo, przeciążenie, zgodność) należą do **Q4** (krytyka z perspektywy technologii).

:::warning Etykiety kwadrantów opisują cel, a nie sztywną kolejność listy kontrolnej
Zespoły nie kończą najpierw całego Q1, by dopiero potem przejść do Q2, Q3 i Q4. Zespoły Agile stale wykonują kontrole Q1 i Q2 podczas tworzenia historyjek, sprawdzają użyteczność w Q3, gdy dostępne są kolejne fragmenty, i regularnie uruchamiają kontrole dymne oraz niefunkcjonalne Q4 w potokach CI i staging.
:::

:::exam-lens O co często pyta CTFL v4.0 w sekcjach 5.1.4 do 5.1.7
Spodziewaj się co najmniej jednego **obliczenia K3** dotyczącego trzypunktowego PERT (`E=(a+4*m+b)/6` i `SD=(b-a)/6`) albo proporcji lub ekstrapolacji. W temacie **priorytetyzacji (K3)** może pojawić się mała tabela przypadków z ograniczeniami ryzyka, pokrycia i zależności, z której trzeba wyprowadzić prawidłową kolejność z uwzględnieniem warunków wstępnych. W **piramidzie testów** wyższe warstwy oznaczają *mniejszą izolację, mniejszą szczegółowość, wolniejsze wykonanie i mniej testów*. W **kwadrantach testowania** pamiętaj: **Q1 = technologia/wsparcie**, **Q2 = biznes/wsparcie**, **Q3 = biznes/krytyka (w tym użyteczność)**, **Q4 = technologia/krytyka (dymne i niefunkcjonalne poza użytecznością)**.
:::
