---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: pl
title: "Podstawy testowania statycznego: produkty pracy, wartość i różnice względem testowania dynamicznego"
summary: "Rozpoznaj produkty pracy odpowiednie do przeglądów ręcznych i automatycznej analizy statycznej, wyjaśnij ekonomiczną i jakościową wartość testowania statycznego oraz odróżnij je od testowania dynamicznego na egzaminie ISTQB CTFL v4.0."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Static Testing]
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect: [static analysis, source code, false positive]
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Vulnerability Scanning Tools (OWASP)"
    checked: '2026-12-30'
    expect: [dynamic, automated, vulnerabilities]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Defekt reguły rozliczeń wykryty przed napisaniem kodu
Podczas dopracowywania sprintu dla regionalnej platformy fakturowania tester czyta roboczą historyjkę użytkownika dotyczącą zaokrąglania podatku VAT. Jeden akapit mówi, że podatek jest zaokrąglany w górę przy połowie dla każdej pozycji, a przypis określa zaokrąglanie do najbliższej parzystej wartości dla całej faktury. Nie napisano jeszcze kodu aplikacji ani nie przygotowano środowiska testowego. Wykrycie sprzeczności podczas dopracowywania backlogu kosztuje piętnaście minut rozmowy zamiast wielu dni diagnozowania różnic o grosze w tysiącach faktur produkcyjnych.
:::

## Co definiuje testowanie statyczne

Testowanie statyczne ocenia produkt pracy bez uruchamiania testowanego oprogramowania. Zamiast podawać dane i obserwować wyniki działania, zespół bezpośrednio bada artefakty na dwa uzupełniające się sposoby: ręcznie, w ramach przeglądów, oraz przy wsparciu narzędzi do analizy statycznej.

Przeglądy ręczne wykorzystują osąd człowieka do oceny jasności, poprawności, kompletności, spójności, czytelności i testowalności. Analiza statyczna wykorzystuje automatyczne narzędzia, które analizują ustrukturyzowane artefakty, takie jak kod źródłowy, szablony infrastruktury, schematy API lub modele formalne, według zestawów reguł. Sprawdzanie pisowni i analizatory czytelności również należą do analizy statycznej, ponieważ automatycznie badają strukturę dokumentu bez uruchamiania programu.

Testowanie statyczne wspiera **weryfikację**, czyli sprawdzanie zgodności produktu pracy z określonymi wymaganiami i standardami, oraz **walidację**, czyli sprawdzanie, czy produkt pracy zaspokaja rzeczywiste potrzeby interesariuszy. Testerzy często współpracują z właścicielami produktu, analitykami biznesowymi i programistami podczas mapowania przykładów, wspólnego pisania historyjek i dopracowywania backlogu. Weryfikują wówczas zgodność elementów backlogu z Definition of Ready zespołu i obecność sprawdzalnych kryteriów akceptacji przed rozpoczęciem kodowania.

W nowoczesnych potokach dostarczania analiza statyczna jest automatycznie uruchamiana w CI przy każdym pull requeście. Zespoły konfigurują lintery, kontrolery typów, analizatory złożoności i skanery SAST, aby natychmiast wskazywały defekty, problemy z łatwością utrzymania i słabości bezpieczeństwa po zatwierdzeniu kodu.

## Produkty pracy podlegające testowaniu statycznemu (FL-3.1.1)

Prawie każdy czytelny produkt pracy można poddać testowaniu statycznemu, choć przegląd ręczny i automatyczna analiza mają różne wymagania dotyczące formatu artefaktu. Przeglądy obejmują praktycznie każdy artefakt, który człowiek może przeczytać i zinterpretować. Analiza statyczna wymaga formalnej struktury lub składni możliwej do niezawodnego parsowania przez reguły oprogramowania.

| Produkt pracy | Przegląd ręczny | Analiza statyczna | Typowe wykrywane defekty |
|---|---|---|---|
| Specyfikacje wymagań i historyjki użytkownika | Tak | Ograniczona, czytelność, pisownia, reguły formatu | Niejednoznaczność, sprzeczności, brak kryteriów akceptacji, niesprawdzalne stwierdzenia |
| Kod źródłowy i testy jednostkowe | Tak | Tak, lintery, SAST, kontrola typów | Niezadeklarowane zmienne, nieosiągalny kod, wysoka złożoność, punkty wstrzyknięcia |
| Modele architektury i projektu | Tak | Tak, jeśli używają formalnej składni modelowania | Słaby podział na moduły, nieefektywne schematy danych, zerwane kontrakty interfejsów |
| Plany, przypadki i karty testów | Tak | Ograniczona, zgodność szablonu i gramatyka | Brak pokrycia podstawy testów, niejasne wyniki oczekiwane, duplikaty |
| Elementy backlogu i umowy | Tak | Ograniczona, pisownia i sprawdzanie struktury | Braki zakresu, sprzeczne zobowiązania prawne lub SLA, nierealistyczne założenia |
| Skompilowane pliki wykonywalne osób trzecich | Nie, trudne do interpretacji | Zwykle nie, często zabraniają tego licencje | Nieodpowiednie cele standardowego testowania statycznego |
| Zaszyfrowane dane lub nieprzejrzyste pliki binarne | Nie | Nie | Brak czytelności dla człowieka i dopuszczalnej analizy struktury |

Przy pytaniu egzaminacyjnym o możliwość statycznego testowania dokumentu zastosuj dwa kryteria. Czy kompetentny interesariusz może go przeczytać i ocenić? Jeśli tak, można go przeglądać. Czy ma formalną składnię, którą parser może legalnie analizować? Jeśli tak, można też przeprowadzić analizę statyczną. Nieprzejrzyste pliki wykonywalne osób trzecich nie spełniają żadnego warunku: człowiek nie może ich łatwo przeczytać, a licencja często zabrania inżynierii wstecznej lub analizy narzędziowej.

:::predict Zespół przejmuje nieutrzymywane SDK płatności innego dostawcy, udostępniane wyłącznie jako podpisana biblioteka binarna z restrykcyjną umową licencyjną zakazującą dekompilacji. Jaką technikę testowania statycznego zastosować do samego SDK?
Ani przegląd ręczny, ani analiza statyczna nie są odpowiednie dla tego binarnego SDK. Recenzenci nie potrafią wiarygodnie interpretować skompilowanego kodu maszynowego, a warunki prawne zabraniają dekompilacji i analizy pliku. Zespół powinien statycznie testować własny kod opakowujący i kontrakty integracji, a wobec SDK stosować testy dynamiczne, takie jak testy integracji API i kontraktów.
:::

## Praktyczna wartość testowania statycznego (FL-3.1.2)

Zespoły czasem wahają się przed zaplanowaniem formalnych przeglądów lub utrzymywaniem reguł analizy statycznej, bo działania te wymagają widocznego nakładu pracy na początku. W rzeczywistych projektach testowanie statyczne zwykle przynosi znaczne oszczędności harmonogramu, liczby defektów i wysiłku utrzymania.

1. **Wczesne wykrywanie defektów w SDLC**: przeglądy wychwytują błędne wymagania, wady projektu i niejasne kryteria akceptacji, zanim powstanie kod. Stosuje to zasadę wczesnego testowania i zapobiega przechodzeniu defektów do dalszej implementacji oraz artefaktów testowych.
2. **Wykrywanie defektów niewidocznych w testach dynamicznych**: uruchomienie programu nie ujawni problemów w niewykonywalnych dokumentach, takich jak umowy lub diagramy architektury. W kodzie wykonywalnym testy dynamiczne mogą nie wykryć martwych gałęzi, odstępstw od standardów kodowania ani wzorców architektury niezgodnych z projektem.
3. **Ocena jakości i większe zaufanie**: interesariusze sprawdzają, czy specyfikacje odpowiadają rzeczywistym potrzebom użytkowników. Czyste kontrole statyczne zwiększają zaufanie do wymagań i kodu, zanim zostaną zarezerwowane kosztowne środowiska systemowe.
4. **Wspólne rozumienie i lepsza komunikacja**: udział różnych ról, programistów, testerów, analityków biznesowych, inżynierów operacyjnych i specjalistów bezpieczeństwa, tworzy wspólny język i wcześniej ujawnia ukryte założenia.
5. **Niższy całkowity koszt projektu i mniej poprawek**: niejasność usunięta podczas dopracowywania wymagań kosztuje minuty, w porównaniu z przepisywaniem zintegrowanych usług, migracją błędnych danych i ponownym testowaniem systemu. Analiza automatyczna szybciej i mniejszym nakładem znajduje konkretne błędy kodowania niż pełny zestaw testów dynamicznych.

:::warning Alerty analizy statycznej wymagają oceny człowieka
Narzędzia analizy statycznej często zgłaszają **fałszywe alarmy**, gdy wzorzec kodu wygląda ryzykownie składniowo, choć kontekst jego działania jest bezpieczny. Blokowanie każdego ostrzeżenia bez analizy uczy programistów ignorować narzędzie. Zespoły powinny dostrajać reguły, oznaczać znane problemy starszego kodu i kierować uwagę człowieka na kategorie o wysokiej wadze.
:::

## Testowanie statyczne a dynamiczne (FL-3.1.3)

Testowanie statyczne i dynamiczne mają wspólny cel: znajdowanie defektów i poprawę jakości oprogramowania. Są **uzupełniające się**, a nie wymienne. Dojrzała strategia jakości łączy oba podejścia, ponieważ każde wykrywa inne klasy problemów.

| Wymiar | Testowanie statyczne | Testowanie dynamiczne |
|---|---|---|
| **Czy wymagane jest wykonanie?** | Nie, produkt pracy nie jest uruchamiany | Tak, oprogramowanie trzeba skompilować, wdrożyć lub uruchomić |
| **Jak ujawniają się defekty** | Defekt jest znajdowany bezpośrednio w artefakcie | Powodowana jest awaria, a późniejsze debugowanie lokalizuje defekt |
| **Zakres artefaktów** | Produkty wykonywalne i niewykonywalne | Tylko wykonywalne oprogramowanie |
| **Trudno dostępne ścieżki** | Łatwo sprawdza rzadkie obsługi błędów i martwy kod | Wymaga konkretnych danych i stanów środowiska, by dotrzeć do ścieżki |
| **Mierzone cechy jakościowe** | Niewykonawcze, czytelność, łatwość utrzymania, złożoność i zgodność ze standardami | Cechy działania, wydajność, pamięć, współbieżność i użyteczność |
| **Potrzebne dane wejściowe** | Produkt pracy, standardy, listy kontrolne i reguły analizy | Wykonywalna kompilacja, środowisko, dane i przypadki testowe |

Częstym źródłem nieporozumień jest rozróżnienie tego, co testowanie statyczne znajduje **bezpośrednio**, od tego, co testowanie dynamiczne ujawnia **pośrednio**. Gdy recenzent czyta `if (discount > 100)` i zauważa błąd logiki, identyfikuje sam defekt. Gdy automatyczny test end-to-end stosuje kupon i otrzymuje ujemną sumę faktury, obserwuje **awarię**. Inżynier musi potem debugować system, by powiązać awarię z odpowiednim defektem.

### Defekty łatwiejsze lub tańsze do znalezienia statycznie

Program CTFL v4.0 wskazuje klasy defektów, w których testowanie statyczne jest szybsze, pewniejsze lub ma lepsze pokrycie:
- **Defekty wymagań**: sprzeczności, niejasności, pominięcia, duplikaty, nieścisłości i niespójności w historyjkach i specyfikacjach.
- **Defekty projektu**: słaby podział na moduły, silne powiązania, zależności cykliczne i nieefektywne struktury baz widoczne na diagramach i schematach.
- **Konkretne defekty kodowania**: niezdefiniowane lub niezadeklarowane zmienne, nieosiągalny kod, powielone bloki logiki i nadmierna złożoność cyklomatyczna.
- **Odstępstwa od standardów**: naruszenia konwencji nazewnictwa, formatowania, szablonów dokumentacji i wymaganych wzorców API.
- **Niepoprawne specyfikacje interfejsów**: niezgodna liczba parametrów, niekompatybilne typy i odwrócona kolejność argumentów.
- **Niektóre podatności bezpieczeństwa**: wzorce przepełnienia bufora, wpisane na stałe sekrety, konkatenacja ciągów SQL i niebezpieczna deserializacja.
- **Luki pokrycia podstawy testów**: brak testów dla kryterium akceptacji, klauzuli regulacyjnej lub warunku brzegowego.

Testowanie dynamiczne nadal jest niezbędne do walidacji zachowania pod realistycznym obciążeniem, kontroli blokad bazy przy współbieżnym ruchu, pomiaru opóźnień, renderowania przeglądarki i integracji z usługami osób trzecich bez dostępu do kodu źródłowego.

### Łączenie obu podejść w jednym procesie

Rozważ pull request dodający pętlę ponowień dla zewnętrznego API podatkowego. Automatyczna analiza statyczna wskazuje wpisany na stałe limit czasu, nieosiągalny blok `catch` i niezalogowaną zmienną wyjątku. Recenzent zauważa brak w specyfikacji: logika ponowień ignoruje nagłówki HTTP `429 Retry-After`. Po poprawkach dynamiczne testy integracji uruchamiają atrapę API zwracającą `429`, `503` i opóźnione odpowiedzi, aby potwierdzić, że rzeczywiste opóźnienia ponowień mieszczą się w granicach SLA. Żadna technika samodzielnie nie wykrywa sprawnie wszystkich czterech defektów.

:::exam-lens Rozpoznawanie sformułowań statycznych i dynamicznych w CTFL v4.0
- Słowa takie jak *nieosiągalny kod*, *naruszenie standardu kodowania*, *niejednoznaczne wymaganie*, *wykryte bezpośrednio*, *niewykonywalny dokument* i *łatwość utrzymania* wskazują **testowanie statyczne**.
- *Awaria podczas działania*, *czas odpowiedzi*, *obciążenie*, *wykonany przypadek testowy* i *wymaga debugowania do znalezienia defektu* wskazują **testowanie dynamiczne**.
- **Testowanie statyczne wykrywa defekty bezpośrednio**, natomiast **testowanie dynamiczne powoduje awarie**, które trzeba przeanalizować, by znaleźć defekt.
- Przeglądy wymagają jedynie zrozumiałości dla człowieka, a analiza statyczna wymaga formalnej składni i prawnego pozwolenia na badanie artefaktu.
:::

## Praktyczna lista wdrażania testowania statycznego

Zespół może wprowadzić testowanie statyczne stopniowo, bez blokowania dostarczania:
- Włącz formatowanie automatyczne, lintowanie i reguły SAST w CI, aby podstawowe kontrole składni i bezpieczeństwa działały przed zaangażowaniem recenzentów.
- Dodaj pięciominutową kontrolę wymagań podczas dopracowania backlogu, aby wcześniej znaleźć sprzeczności, brakujące przypadki negatywne i niesprawdzalne sformułowania.
- Utrzymuj małe różnice pull requestów, aby recenzenci mogli dokładnie oceniać logikę i kontrakty interfejsów.
- Łącz ustalenia statyczne z ukierunkowanymi testami dynamicznymi, gdy poprawność zależy od czasu działania, współbieżności, usług zewnętrznych lub przepływów użytkownika.
