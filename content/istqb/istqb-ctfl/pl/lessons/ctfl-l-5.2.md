---
id: ctfl-l-5.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.2]
lang: pl
title: "Zarządzanie ryzykiem: ryzyko projektu i produktu, analiza oraz kontrola"
summary: "Obliczanie poziomu ryzyka na podstawie prawdopodobieństwa i wpływu, rozróżnianie ryzyka projektu od ryzyka produktu, wykorzystywanie analizy ryzyka produktu do ustalania zakresu i dokładności testów oraz wybór reakcji: ograniczanie, akceptacja, transfer i plan awaryjny."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "NIST CSRC Glossary: Risk Management"
    checked: '2026-12-30'
    expect: ["risk management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Priorytetyzacja przy presji terminu w platformie telemedycznej
Dostawca telemedycyny wdraża moduł odnawiania recept dla 40 klinik. Do uruchomienia pozostało pięć dni testów, a QA identyfikuje dwanaście problemów: alert interakcji leków może się nie uruchomić, personel rejestracji może nie rozumieć okna potwierdzenia, dostawca bramy SMS dla staging spóźnia się o dwa dni, a główny inżynier automatyzacji niespodziewanie bierze zwolnienie. Nie da się przetestować każdego ekranu z jednakową dokładnością. Zarządzanie ryzykiem pomaga rozdzielić zagrożenia dostawy od zagrożeń jakości oprogramowania i przeznaczyć ograniczony czas na sytuacje, w których szkody mogą być największe.
:::

## Atrybuty ryzyka i sposób ustalania jego poziomu

W testowaniu oprogramowania **ryzyko** to możliwe przyszłe zdarzenie, zagrożenie lub sytuacja, której wystąpienie wywoła niekorzystny skutek (FL-5.2.1, K1). Gdy problem już wystąpił, nie jest ryzykiem, lecz aktywnym **problemem**, który trzeba obsłużyć.

Ryzyko opisują dwa podstawowe atrybuty:

- **Prawdopodobieństwo ryzyka**: szansa wystąpienia niekorzystnego zdarzenia. Matematycznie jest ściśle między zerem a jednością (0 < p < 1). Prawdopodobieństwo 0 oznacza niemożliwość, a 1 pewność, więc niepewność charakterystyczna dla ryzyka nie występuje.
- **Wpływ ryzyka (szkoda)**: dotkliwość konsekwencji, jeśli ryzyko wystąpi. Może być mierzona stratą finansową, opóźnieniem, zakłóceniem pracy użytkowników, karą regulacyjną, szkodą reputacyjną lub zagrożeniem bezpieczeństwa.

Połączenie prawdopodobieństwa i wpływu wyznacza **poziom ryzyka**, który pomaga określić pilność i zakres reakcji. Wyższy poziom wymaga silniejszego działania i wcześniejszej uwagi. Wpływ może dotyczyć więcej niż jednego obszaru: awaria usługi może równocześnie powodować stratę finansową, przerwę w pracy użytkowników i problem zgodności. Właściciele ryzyka powinni zatem uzgodnić, które skutki mają znaczenie dla danego produktu i jak je oceniać.

Poziom można wyznaczać ilościowo (np. prawdopodobieństwo `0.4` razy koszt awarii `$50,000` daje oczekiwaną ekspozycję `$20,000`), jakościowo (macierz niskiego, średniego i wysokiego prawdopodobieństwa oraz wpływu) lub hybrydowo (skale od 1 do 5, wynik od 1 do 25, następnie przedziały kolorów). W podejściu jakościowym dwie osoby mogą nadać temu samemu zdarzeniu różne oceny, dlatego zespoły powinny uzgodnić definicje poziomów. Sam wynik nie jest decyzją: wskazuje priorytet, a interesariusze wybierają odpowiednią reakcję.

Wykorzystywanie analizy ryzyka i kontroli ryzyka do wyboru, priorytetyzacji i zarządzania działaniami testowymi nazywa się **testowaniem opartym na ryzyku**. W praktyce realizuje ono zasadę, że testowanie wyczerpujące jest niemożliwe: najdokładniej sprawdza się obszary, w których awaria najbardziej szkodzi.

## Ryzyko projektu a ryzyko produktu

ISTQB CTFL v4.0 dzieli ryzyko związane z testowaniem na dwa rodzaje (FL-5.2.2, K2). Pomylenie ich prowadzi do nietrafionych reakcji, bo brak personelu u dostawcy nie rozwiąże się przez dodatkowe testy wartości brzegowych.

| Wymiar | Ryzyko projektu | Ryzyko produktu |
|---|---|---|
| **Główny zakres** | Zarządzanie i kontrola projektu testowego oraz procesu dostarczania | Cechy jakościowe samego oprogramowania, zgodne z ISO/IEC 25010 |
| **Typowe kategorie** | Organizacja (spóźnione produkty pracy, błędne estymaty, cięcia budżetu), ludzie (braki umiejętności, konflikt, rotacja, komunikacja), technika (rozrost zakresu, słabe narzędzia), dostawcy (opóźnienia, niewypłacalność) | Defekty funkcjonalne, niezawodność, wydajność, użyteczność, bezpieczeństwo i łatwość utrzymania |
| **Skutki** | Opóźnienia, przekroczenie budżetu, redukcja zakresu, brak możliwości realizacji celów testowych | Niezadowolenie użytkowników, utrata przychodów lub zaufania, przeciążenie pomocy, koszty utrzymania, kary, a w systemach krytycznych obrażenia lub śmierć |
| **Przykłady telemedyczne** | Spóźniona brama SMS staging; nieobecność inżyniera automatyzacji | Brak alertu interakcji leków; niezrozumiałe okno potwierdzenia |
| **Główny właściciel reakcji** | Kierownik testów, projektu lub dostaw, dział zakupów | Programiści, architekci, właściciel produktu, specjaliści bezpieczeństwa i testerzy |

Niezarządzane **ryzyko projektu może prowadzić do ryzyka produktu**. Jeśli nieobecny inżynier automatyzacji nie zostanie zastąpiony, błąd obliczeń może przejść do produkcji. Mimo tego należy oddzielać oba rodzaje w rejestrze, ponieważ wymagają innych działań ograniczających.

:::predict Startup płatniczy wykrywa rano dwa ryzyka: (1) licencja narzędzia do testów obciążeniowych wygasa trzy dni przed testami sezonu szczytowego, (2) logika zaokrąglania walut może pomijać ułamki centa przy zwrocie. Które jest ryzykiem projektu, a które produktu?
Wygasająca licencja narzędzia to **ryzyko projektu** (techniczne lub dostawcy), które wpływa na harmonogram i możliwość testowania. Błąd zaokrąglania to **ryzyko produktu** (poprawność funkcjonalna), które wpływa na klientów i zgodność finansową.
:::

## Analiza ryzyka produktu: identyfikacja i ocena

Zarządzanie ryzykiem obejmuje ciągłą **analizę ryzyka** (zrozumienie zagrożeń) i **kontrolę ryzyka** (działania i sprawdzanie efektów). Analiza ryzyka produktu buduje wspólną świadomość, aby testowanie obniżało ryzyko rezydualne tam, gdzie jest to najskuteczniejsze. Najlepiej rozpocząć ją podczas zbierania wymagań lub planowania wydania, a nie dopiero po napisaniu kodu.

Analiza ryzyka produktu ma dwa działania (FL-5.2.3, K2):

1. **Identyfikacja ryzyka**: sporządzenie listy możliwych niepowodzeń produktu. Zespół zbiera perspektywy właścicieli produktu, programistów, testerów, pomocy technicznej, osób odpowiedzialnych za zgodność i użytkowników domenowych, używając warsztatów, wywiadów, przeglądu dawnych defektów, list kontrolnych lub diagramów przyczyn i skutków.
2. **Ocena ryzyka**: przypisanie kategorii (np. bezpieczeństwo, wydajność, poprawność rozliczeń), ocen prawdopodobieństwa i wpływu, obliczenie poziomu, uszeregowanie ryzyka i rozważenie reakcji. Kategorie pomagają rozpoznać wspólną strategię ograniczania, na przykład zestaw testów API i przegląd macierzy ról dla błędów autoryzacji.

Ocena ryzyka produktu kształtuje **zakres i dokładność testów** na kilka konkretnych sposobów:

- **Zakres testów**: określa, które funkcje, integracje i przepływy użytkownika trzeba zbadać, a którym obszarom niskiego ryzyka wystarczą krótkie testy dymne.
- **Poziomy i typy testów**: pomaga dobrać poziomy, takie jak komponentowy, integracyjny, systemowy i akceptacyjny, oraz typy, takie jak testy obciążenia dla ryzyka przepustowości albo testy penetracyjne dla ryzyka wstrzyknięcia.
- **Techniki i cele pokrycia**: wysokie ryzyko może uzasadniać dokładniejszą technikę, na przykład trójwartościową analizę wartości brzegowych lub pokrycie gałęzi zamiast samego pokrycia instrukcji.
- **Szacowanie nakładu**: kieruje większą liczbę godzin i przypadków testowych do modułów wysokiego ryzyka niż do statycznych stron informacyjnych.
- **Priorytetyzacja**: pozwala zaplanować najpierw testy najwyższego ryzyka, aby krytyczne defekty ujawniły się, gdy pozostaje czas na poprawki.
- **Działania nietestowe**: może uzasadniać dodatkowe zabezpieczenia poza testowaniem, takie jak przeprojektowanie architektury, formalny audyt kodu, wdrożenie canary lub dodatkowe szkolenie programistów.

Przykładowo ryzyko błędnego alertu interakcji leków może prowadzić do testów decyzji i stanów, niezależnego przeglądu reguł klinicznych oraz większego pokrycia. Ryzyko opóźnionego dostawcy środowiska nie uzasadnia tych samych testów produktu. Wymaga planu dostawy, zastępczego środowiska albo symulacji integracji.

## Kontrola ryzyka produktu: ograniczanie, akceptacja, transfer i plan awaryjny

**Kontrola ryzyka produktu** (FL-5.2.4, K2) łączy **ograniczanie ryzyka** (wykonanie działań zmniejszających poziom) z **monitorowaniem ryzyka** (sprawdzanie skutków, zbieranie nowych danych i wykrywanie nowych zagrożeń). Po ograniczeniu ryzyka należy ponownie ocenić jego prawdopodobieństwo i wpływ. Jeśli zmiana kodu, zależność zewnętrzna albo wynik testu zmienia wcześniejsze założenia, poziom ryzyka i kolejność testów mogą wymagać aktualizacji.

1. **Ograniczanie (redukcja)**: proaktywne obniżenie prawdopodobieństwa, wpływu lub obu. Testowanie ogranicza ryzyko produktu przez wczesne wykrycie defektów. Dodatkowe środki to przydzielenie specjalistów, większa niezależność testerów, przeglądy i analiza statyczna, dokładniejsze techniki i pokrycie, ukierunkowane testy niefunkcjonalne oraz testy regresji.
2. **Akceptacja ryzyka**: świadoma decyzja, by nie inwestować więcej w ograniczanie, bo koszt przewyższa oczekiwaną szkodę albo ryzyko rezydualne mieści się w tolerancji interesariuszy. Akceptację należy udokumentować i zatwierdzić przez osobę odpowiedzialną za skutki.
3. **Transfer ryzyka**: przeniesienie finansowych lub operacyjnych konsekwencji na stronę trzecią, na przykład przez ubezpieczenie od odpowiedzialności cybernetycznej, zewnętrznego operatora płatności lub zapisy odszkodowawcze w umowie. Transfer zwykle zmniejsza wpływ na organizację, ale nie usuwa defektu.
4. **Planowanie awaryjne**: przygotowanie procedury uruchamianej *dopiero po* materializacji ryzyka, na przykład przełącznika funkcji do natychmiastowego wycofania, wyłącznika obwodu dla przeciążonego widżetu rekomendacji albo ręcznej procedury faksowej w aptece po awarii e-recept.

:::warning Testowanie ogranicza ryzyko produktu, ale nie gwarantuje jego braku
Nawet dokładne testowanie oparte na ryzyku pozostawia **ryzyko rezydualne**. Testy wykrywają defekty w sprawdzonych ścieżkach i warunkach, ale nie dowodzą braku awarii dla każdej przyszłej wartości i każdego środowiska. Dla kluczowych ścieżek produkcyjnych łącz ograniczanie ryzyka testami z monitorowaniem oraz jasnymi procedurami wycofania i planami awaryjnymi.
:::

## Interaktywny scenariusz: priorytetyzacja ryzyka produktu w telemedycynie

Przejdź przez dwie powiązane decyzje dotyczące modułu odnawiania recept. Dopasuj reakcję do rodzaju i poziomu ryzyka.

```oca-lab
{
  "id": "ctfl-l-5-2-risk-triage",
  "type": "branch",
  "title": "Priorytetyzacja analizy i kontroli ryzyka produktu",
  "prompt": "Do uruchomienia odnowień recept w 40 klinikach pozostało pięć dni testów. Oceń ryzyko najwyższego poziomu i wybierz najsilniejszą strategię kontroli.",
  "trademark": "ISTQB jest zarejestrowanym znakiem towarowym International Software Testing Qualifications Board. OpenCert Academy jest niezależną organizacją, która nie jest powiązana z ISTQB ani przez nie popierana.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Na tablicy są cztery ryzyka. Które wymaga natychmiastowego ograniczania ryzyka produktu przez dokładniejsze projektowanie i wykonanie testów?",
      "choices": [
        {
          "label": "Dostawca bramy SMS staging dostarczył środowisko testowe z dwudniowym opóźnieniem",
          "verdict": "avoid",
          "outcome": "Błędna klasyfikacja ryzyka projektu jako ryzyka produktu",
          "explain": "Opóźnione środowisko dostawcy to ryzyko projektu (problem dostawcy) zagrażające harmonogramowi. Należy eskalować je do kierownictwa projektu lub tymczasowo zasymulować bramę zamiast przeznaczać czas na testy kliniczne."
        },
        {
          "label": "Alert interakcji leków może po cichu nie zadziałać dla sprzecznych leków (średnie prawdopodobieństwo, katastrofalny wpływ na bezpieczeństwo pacjentów)",
          "next": "control",
          "verdict": "best",
          "outcome": "Najwyższe ryzyko produktu otrzymuje pierwszy priorytet",
          "explain": "Nawet przy średnim prawdopodobieństwie katastrofalna szkoda dla pacjenta oznacza krytyczny poziom ryzyka. Testowanie oparte na ryzyku przyznaje temu zagrożeniu najwyższy priorytet, przegląd specjalistów klinicznych i najszersze pokrycie."
        },
        {
          "label": "Czcionka banera marketingowego jest o 1 piksel węższa na starszym tablecie (małe prawdopodobieństwo, kosmetyczny wpływ)",
          "verdict": "avoid",
          "outcome": "Niskie ryzyko kosmetyczne postawione przed bezpieczeństwem pacjentów",
          "explain": "Małe prawdopodobieństwo i znikomy wpływ dają niski poziom ryzyka. Poświęcenie tu ograniczonych dni przed wydaniem narusza podejście oparte na ryzyku. To przykład ryzyka do udokumentowanej akceptacji lub odroczenia."
        }
      ]
    },
    "control": {
      "prompt": "Programiści poprawili mechanizm alertów interakcji, a do wydania pozostały trzy dni. Który zestaw środków kontroli ryzyka produktu jest najsilniejszy?",
      "choices": [
        {
          "label": "Przenieść ryzyko wyłącznie przez ubezpieczenie dostawcy i pominąć testy regresji, by dotrzymać terminu",
          "verdict": "avoid",
          "outcome": "Niebezpieczne nadmierne poleganie na transferze ryzyka",
          "explain": "Ubezpieczenie może pokryć koszty prawne po szkodzie, ale nie zapobiega podaniu pacjentowi sprzecznych leków. Wysokie ryzyko bezpieczeństwa pacjenta wymaga aktywnego ograniczenia przed wydaniem."
        },
        {
          "label": "Przydzielić niezależnego testera z wiedzą domenową, wykonać analizę statyczną oraz testy tabel decyzyjnych i wartości brzegowych reguł interakcji, ponowić regresję i przygotować wycofanie za pomocą przełącznika funkcji",
          "verdict": "best",
          "outcome": "Wielowarstwowe ograniczanie połączone z planowaniem awaryjnym",
          "explain": "Silna kontrola ryzyka produktu łączy zapobiegawcze kontrole statyczne, ukierunkowane testy dynamiczne o szerokim pokryciu prowadzone przez doświadczonych niezależnych testerów oraz konkretny plan awaryjny (wycofanie i ręczna kontrola kliniczna) na wypadek nieoczekiwanej sytuacji brzegowej na produkcji."
        },
        {
          "label": "Ustnie zaakceptować pozostałe ryzyko na daily, bo programiści ufają swojej poprawce",
          "verdict": "avoid",
          "outcome": "Nieformalna, niezweryfikowana akceptacja ryzyka",
          "explain": "Zaufanie programisty nie jest dowodem testowym. Krytyczne ryzyko dla bezpieczeństwa pacjenta wymaga formalnej weryfikacji i nadzoru kierownictwa, a nie ustnej akceptacji."
        }
      ]
    }
  }
}
```

:::exam-lens Pułapki zarządzania ryzykiem w CTFL v4.0
Najpierw ustal, czy scenariusz opisuje **ryzyko projektu** (dostawa, budżet, obsada, dostawca, narzędzia, rozszerzenie zakresu), czy **ryzyko produktu** (niepowodzenie cechy jakościowej widoczne dla użytkowników lub interesariuszy). Zwracaj uwagę na sformułowania absolutne: prawdopodobieństwo jest między 0 a 1, akceptacja ryzyka wymaga świadomej oceny interesariusza, a transfer przenosi *konsekwencje*, nie usuwa defektu. **Monitorowanie ryzyka** sprawdza skuteczność ograniczania i wykrywa nowe zagrożenia powstałe po późniejszych zmianach kodu.
:::
