---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: pl
title: "Planowanie i zarządzanie harmonogramem: opracowanie i ustalenie bazowe"
summary: "Przygotuj harmonogram dla wybranego podejścia, oszacuj zadania i ustal bazę planu."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scenariusz projektu
Zarząd portu planuje rozbudowę terminalu obejmującą prace budowlane, zakup dźwigów oraz nowy system operacyjny. Prace budowlane podlegają oknom pogodowym i tabelom pływów. Produkcja dźwigów ma zająć 30 tygodni. Zespół oprogramowania pracuje w przyrostach zwinnych, lecz musi zintegrować się ze sztywnymi datami uruchomienia. Kierownik programu musi zbudować jeden harmonogram szanujący predykcyjny szkielet, oszacować zadania na dowodach, skoordynować prace z operacjami portowymi oraz sąsiednim projektem pogłębiania i ustalić bazę harmonogramu, aby późniejsze odchylenia miały wobec czego uczciwie się mierzyć.
:::

## Budowanie i bazowanie harmonogramu projektu

### Przygotowanie harmonogramu podąża za podejściem rozwojowym

**Przygotowanie harmonogramu podąża za podejściem rozwojowym**: Przygotowanie harmonogramu zaczyna się od podejścia wybranego dla każdego komponentu. Prace budowlane dostają sieć predykcyjną wspartą ograniczeniami pływów i pogody. Dźwigi dostają kamienie milowe zakupów odliczane wstecz od czasu produkcji. Przyrosty oprogramowania dostają plany iteracji przypięte do dat integracji zamiast udawania, że zakres funkcji jest stały na kwartały naprzód. Spójność hybrydowa bierze się ze szwów: wydarzenia integracji oprogramowania wyrównują się z datami dostawy dźwigów i gotowości nabrzeża w szkielecie. Jeden artefakt harmonogramu niesie wszystkie trzy rytmy z ich różnymi horyzontami planistycznymi, szczegółowy w bliskim terminie i na poziomie kamieni milowych dalej. Wymuszanie jednolitej szczegółowości wszędzie marnuje wysiłek planowania na odległe oprogramowanie i niedostatecznie zabezpiecza prace zależne od pogody, gdzie daty nie wybaczają.

Oceń przygotowanie po tym, czy rytm harmonogramu każdego komponentu odpowiada jego podejściu, a szwy wyrównują się z datami szkieletu.

### Szacowanie wykorzystuje punkty odniesienia, historię i trzy punkty

**Szacowanie wykorzystuje punkty odniesienia, historię i trzy punkty**: Szacunki zadań łączą czasy trwania czynności, zależności, kamienie milowe i tam, gdzie to właściwe, punkty historyjek, zakotwiczone w danych historycznych oraz punktach odniesienia. Zespół portowy porównuje montaż dźwigów z dwoma porównywalnymi terminalami i stosuje szacunki trzypunktowe tam, gdzie niepewność jest szeroka. Pakiet o optymistycznym 10, najbardziej prawdopodobnym 14 i pesymistycznym 18 tygodniach szacuje się jako `(10 + 4 * 14 + 18) / 6`, co daje 14 tygodni. Historyczne wskaźniki przestojów przez pływy korygują czasy prac budowlanych zamiast zostawiać pogodę jako słowne zastrzeżenie. Szacunki zapisane z ich podstawą pozwalają późniejsze odchylenie zdiagnozować jako błąd szacowania, opóźnienie wykonania albo zmianę zakresu, czyli trzy przyczyny wymagające trzech różnych reakcji.

Oceń szacunki po tym, czy podstawa, źródło historyczne i wartości trzypunktowe są zapisane dla każdego istotnego zadania.

### Zależności i koordynacja ujawniają realne ograniczenia

**Zależności i koordynacja ujawniają realne ograniczenia**: Tworzenie harmonogramu oznacza układanie kolejności według zależności, w tym zewnętrznych: przekazania kanału przez projekt pogłębiania, zamknięć nabrzeży przez operacje portowe oraz przekładek mediów należących do miasta. Spotkania koordynacyjne z operacjami ustalają okna zamknięć, zanim sieć stwardnieje wokół życzeń. Montaż czeka zarówno na dostawę statkiem dźwigów, jak i na równoległe wzmocnienie nabrzeża. Linia bazowa umieszcza obu poprzedników w 36. tygodniu. Poślizg na którejkolwiek gałęzi może wtedy przesunąć start montażu, więc przypisz każdej gałęzi właściciela i monitoruj obie. Wczesna uczciwość w sprawie zależności zamienia późniejsze niespodzianki w monitorowane ryzyka ze wskazanymi już właścicielami.

Oceń sieć po tym, czy zależności zewnętrzne niosą właścicieli oraz daty potwierdzone przez tych właścicieli.

### Bazowanie zamraża odniesienie, wobec którego mierzy się odchylenia

**Bazowanie zamraża odniesienie, wobec którego mierzy się odchylenia**: Ustalenie linii bazowej harmonogramu zapisuje zatwierdzone daty jako odniesienie dla wyników, po uzgodnieniu przez interesariuszy kamieni milowych i własności zapasu czasu. Baza portowa obejmuje tydzień dostawy dźwigów, bramkę gotowości nabrzeża oraz wydarzenia integracji oprogramowania, zwersjonowane i przekazane operacjom oraz sąsiedniemu projektowi. Realizacja zarządza następnie wobec linii bazowej za pomocą planu zarządzania harmonogramem określającego rytm aktualizacji, progi odchyleń i ścieżki zmian. Bez linii bazowej każda rozmowa o prognozie renegocjuje to, co obiecano. Z nią poślizg jest liczbą z przyczyną, zużycie zapasu czasu jest widoczną wspólną własnością, a warianty odzyskiwania dają się wycenić wobec pierwotnego zobowiązania.

Oceń bazowanie po tym, czy zatwierdzone daty kamieni milowych są zwersjonowane, udostępnione stronom zależnym i objęte kontrolą zmian.

## Mapowanie ścieżki krytycznej i kamieni milowych

Zbuduj i zbazuj harmonogram rozbudowy terminalu dla prac budowlanych, dźwigów i przyrostów oprogramowania.

1. Zaplanuj rytm każdego komponentu według podejścia, ze szczegółowym bliskim horyzontem i poziomem kamieni milowych dalej.
2. Oszacuj istotne zadania z punktów odniesienia i historii, stosując wartości trzypunktowe tam, gdzie niepewność jest szeroka.
3. Ułóż zależności obejmujące przekazanie pogłębiania, zamknięcia nabrzeży i przekładki mediów z datami potwierdzonymi przez właścicieli.
4. Prześledź łańcuch dźwigów, aby znaleźć poprzednika narzucającego tempo, i skoncentruj tam rezerwę oraz uwagę.
5. Uzgodnij kamienie milowe i własność zapasu czasu z interesariuszami, a następnie zbazuj i zwersjonuj harmonogram.
6. Opublikuj plan zarządzania harmonogramem: rytm aktualizacji, progi odchyleń i ścieżkę zmian.

```text
wyciąg z linii bazowej harmonogramu
prace budowlane przy nabrzeżu: sieć predykcyjna, okna pływowe, kamień milowy w tygodniu 40
żurawie: produkcja kończy się w tygodniu 30, transport w tygodniu 36
równoległe wzmocnienie nabrzeża: gotowe w tygodniu 36
montaż w tygodniach 36 do 42, następnie uruchomienie do tygodnia 44
bramka uruchomienia: tydzień 48, wspólna z operacjami portu
oprogramowanie: przyrost co 3 tygodnie, integracja w tygodniu 44
przykład trzech punktów: (10 + 4x14 + 18) / 6 = 14 tygodni
linia bazowa wersja 1.0, powiadomiono zależny projekt pogłębiania
```

Wyciąg z bazy pokazuje planowanie hybrydowe działające jako jeden artefakt. Szczegółowość zwinnego oprogramowania pozostaje w bliskim horyzoncie, podczas gdy jego wydarzenie integracyjne spina się z łańcuchem dźwigów, dzięki czemu żadna ze stron nie udaje, że rytm drugiej nie istnieje. Wyliczenie trzypunktowe jest zapisane ze swoimi danymi wejściowymi, czyniąc czternastotygodniowy szacunek audytowalnym, gdy nadejdą wykonania. Powiadomienie sąsiedniego projektu pogłębiania przy bazowaniu zmienia koordynację z późniejszego odkrycia w zarządzaną zależność.

| Komponent | Rytm | Główna kotwica |
|---|---|---|
| Prace budowlane | Sieć predykcyjna | Kamień milowy pływów tydzień 40 |
| Dźwigi | Kamienie milowe zakupów | Transport i gotowość nabrzeża tydzień 36 |
| Oprogramowanie | Przyrosty co 3 tygodnie | Integracja tydzień 44 |

## Pułapki realizacyjne do obserwacji

- **Jednolita szczegółowość wszędzie.** Odległe oprogramowanie przeplanowane, prace pogodowe niedostatecznie zabezpieczone, wysiłek zmarnowany w obie strony.
- **Szacunki bez podstawy.** Niemożliwe do zdiagnozowania odchylenie marnuje później rozmowę o odzyskiwaniu planu.
- **Założone zależności zewnętrzne.** Niepotwierdzone daty przekazania od sąsiadów stają się krytycznymi niespodziankami.
- **Rezerwa rozłożona po równo.** Poprzednicy narzucający tempo potrzebują ochrony, a nie równych udziałów dla wszystkich zadań.
- **Brak linii bazowej.** Poślizg staje się opinią, ponieważ niczego nie ustalono do porównań.

:::predict Zadanie C ma 6 dni **zapasu całkowitego (total float)** oraz 2 dni **zapasu swobodnego (free float)**. Opóźnia się o 4 dni. Czy przesuwa się data zakończenia projektu?
Nie. Ponieważ 4-dniowy poślizg mieści się w 6-dniowym **zapasie całkowitym** zadania C, ogólna data zakończenia projektu pozostaje nienaruszona, choć przekracza 2-dniowy **zapas swobodny** i opóźnia bezpośrednie zadanie następujące o 2 dni.
:::

:::warning Obserwuj również ścieżki bliskie krytycznym
Ścieżka mająca zaledwie 1 lub 2 dni zapasu może stać się nową ścieżką krytyczną po drobnym opóźnieniu dostawcy. Monitoruj zarówno czynności o zerowym zapasie, jak i czynności bliskie krytycznym w każdym cyklu raportowym.
:::

### Weryfikacja założeń zależności i buforów harmonogramu

Przed opublikowaniem zbazowanego harmonogramu podważ optymistyczne czasy trwania historycznymi danymi zespołu oraz szacunkami trzypunktowymi tam, gdzie niepewność jest wysoka. Zweryfikuj, czy wyprzedzenia, opóźnienia, zewnętrzne kamienie milowe dostawców oraz okna zatwierdzeń regulacyjnych znajdują się jawnie na diagramie sieciowym, aby wyliczona ścieżka krytyczna odzwierciedlała rzeczywiste ograniczenia operacyjne.

### Zamknięcie decyzji o zapasie bez przesuwania niewłaściwej daty

Dla sprawdzenia zapasu planista harmonogramu jest właścicielem obliczeń sieciowych, a właściciel czynności potwierdza rzeczywiste zakończenie. Zapisz sześć dni zapasu całkowitego zadania osobno od jego dwóch dni zapasu swobodnego przed zatwierdzeniem jakiejkolwiek reakcji naprawczej. Czterodniowy poślizg zużywa oba dni zapasu swobodnego, więc bezpośredni następnik prognozowany jest o dwa dni później. Ten sam poślizg mieści się w sześciodniowym zapasie całkowitym zadania, pozostawiając dwa dni zapasu całkowitego; przy podanych założeniach sieciowych nie przesuwa to daty zakończenia projektu. Kierownik projektu powinien zaktualizować prognozę następnika, przeliczyć ścieżkę i powiadomić tamtego właściciela, lecz nie powinien raportować końca projektu jako spóźnionego o cztery dni.

Dowodem akceptacji jest datowany wyciąg harmonogramu pokazujący daty bazowe i prognozowane, obie wartości zapasu, czterodniowe odchylenie oraz wynikową datę następnika. Planista zapisuje obliczenie; właściciel zadania potwierdza czas rzeczywisty i pozostały; właściciel następnika potwierdza wpływ na przekazanie. Kierownik sprawdza następnie pozostałe ścieżki i ograniczenia przed opublikowaniem statusu, ponieważ osobne ograniczenie lub zmieniona logika mogłyby zmienić prognozę ukończenia. To rozróżnienie odpowiada również przypadkowi harmonogramu terminalu z lekcji 8b, gdzie 10 dni roboczych zapasu względnego w sieci dla dostawy statkiem i 10-dniowy margines do bramki są różnymi miarami. Cotygodniowa aktualizacja powinna zachowywać linię bazową, pokazywać, który zapas został zużyty, i przypisywać decyzję naprawczą tylko wtedy, gdy przeliczona prognoza zagraża zatwierdzonej bramce.

:::exam-lens Co sprawdza zakres ECO z lipca 2026
- Przygotowywać rytmy harmonogramu dla każdego podejścia ze spójnymi szwami na jednym artefakcie.
- Szacować z historii i punktów odniesienia, z zapisanymi wartościami trzypunktowymi.
- Potwierdzać zależności zewnętrzne z właścicielami i datami przed bazowaniem.
- Bazować zatwierdzone kamienie milowe pod kontrolą zmian wraz z planem zarządzania.
:::
