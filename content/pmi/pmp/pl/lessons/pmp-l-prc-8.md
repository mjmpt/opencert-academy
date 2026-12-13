---
id: pmp-l-prc-8
exam: pmp
lang: pl
title: "Planowanie i zarządzanie harmonogramem: opracowanie i ustalenie bazowe"
summary: "Przygotuj harmonogram zgodnie z wybranym podejściem, oszacuj zadania i ustal plan bazowy."
---

## Scenariusz

Zarząd portu planuje rozbudowę terminalu obejmującą roboty budowlane, zakup suwnic i nowy system operacyjny. Roboty budowlane zależą od okien pogodowych i tabel pływów. Czas realizacji suwnic wynosi osiemnaście miesięcy. Zespół programistyczny pracuje w iteracjach agile, ale musi integrować system w ustalonych terminach odbioru technicznego. Kierownik programu musi opracować jeden harmonogram, który respektuje predykcyjne ramy, opiera szacunki zadań na dowodach, koordynuje prace z operacjami portowymi i sąsiednim projektem pogłębiania oraz ustala plan bazowy, aby późniejsze odchylenia można było rzetelnie mierzyć.

## Co trzeba wiedzieć

### Przygotowanie harmonogramu zależy od podejścia do wytwarzania

**Przygotowanie harmonogramu zależy od podejścia do wytwarzania**: Przygotowanie harmonogramu rozpoczyna się od wybranego podejścia dla każdego komponentu. Roboty budowlane otrzymują predykcyjną sieć zależności uwzględniającą pływy i pogodę. Kamienie milowe zakupów suwnic wyznacza się wstecz od czasu realizacji produkcji. Przyrosty oprogramowania otrzymują plany iteracji zakotwiczone w terminach integracji, zamiast zakładać, że zakres funkcji jest ustalony na kwartały naprzód. Spójność podejścia hybrydowego zapewniają punkty styku: zdarzenia integracji oprogramowania są zgodne z terminami dostawy suwnic i gotowości nabrzeża w głównym harmonogramie. Jeden artefakt harmonogramu obejmuje wszystkie trzy rytmy i ich różne horyzonty planowania, ze szczegółami dla najbliższego okresu oraz poziomem kamieni milowych dla dalszych terminów. Wymuszanie jednakowego poziomu szczegółowości wszędzie marnuje wysiłek na odległe prace programistyczne i niedostatecznie zabezpiecza roboty zależne od pogody, których terminy są nieubłagane.

Oceniaj przygotowanie, sprawdzając, czy rytm harmonogramu każdego komponentu odpowiada jego podejściu, a punkty styku są zgodne z terminami w głównym harmonogramie.

### Szacowanie wykorzystuje wartości porównawcze, historię i trzy punkty

**Szacowanie wykorzystuje wartości porównawcze, historię i trzy punkty**: Szacunki zadań łączą czas trwania działań, zależności, kamienie milowe oraz, tam gdzie to właściwe, punkty historyjek. Powinny opierać się na danych historycznych i wartościach porównawczych. Zespół portowy porównuje montaż suwnic z dwoma podobnymi terminalami i stosuje szacunki trzypunktowe tam, gdzie niepewność jest duża. Dla pakietu o czasie optymistycznym 10 tygodni, najbardziej prawdopodobnym 14 tygodni i pesymistycznym 18 tygodni szacunek wynosi (10 + 4 razy 14 + 18) podzielone przez 6, czyli 14 tygodni. Historyczne wskaźniki przestojów związanych z pływami korygują czas robót budowlanych, zamiast pozostawiać pogodę jako ustne zastrzeżenie. Zapisanie podstawy szacunków pozwala później rozpoznać, czy odchylenie wynika z błędu szacowania, opóźnienia realizacji czy zmiany zakresu. Każda z tych trzech przyczyn wymaga innej reakcji.

Oceniaj szacunki, sprawdzając, czy dla każdego istotnego zadania zapisano podstawę, źródło historyczne i wartości trzech punktów.

### Zależności i koordynacja ujawniają rzeczywiste ograniczenia

**Zależności i koordynacja ujawniają rzeczywiste ograniczenia**: Opracowanie harmonogramu wymaga ustalenia kolejności na podstawie zależności, w tym zewnętrznych: przekazania kanału przez projekt pogłębiania, zamknięć nabrzeża na potrzeby operacji portowych oraz zmian przebiegu instalacji należących do miasta. Spotkania koordynacyjne z operacjami ustalają okna zamknięć, zanim sieć zależności zostanie oparta na życzeniowych założeniach. Łańcuch zależności montażu suwnic nie pozostawia marginesu: produkcja, transport morski, wzmocnienie nabrzeża, montaż i odbiór techniczny. Przedstawienie tego łańcucha ujawnia, że prace przy nabrzeżu wyznaczają tempo, więc tam należy skupić uwagę kierownictwa i rezerwę, zamiast rozdzielać je równomiernie. Wczesne uczciwe określenie zależności zamienia późniejsze niespodzianki w monitorowane ryzyka z przypisanymi właścicielami.

Oceniaj sieć zależności, sprawdzając, czy zależności zewnętrzne mają właścicieli i potwierdzone przez nich terminy.

### Plan bazowy ustala punkt odniesienia do pomiaru odchyleń

**Plan bazowy ustala punkt odniesienia do pomiaru odchyleń**: Ustalenie planu bazowego harmonogramu polega na zapisaniu zatwierdzonych terminów jako punktu odniesienia do oceny wyników, po uzgodnieniu kamieni milowych i odpowiedzialności za rezerwy czasowe przez interesariuszy. Plan bazowy portu obejmuje tydzień dostawy suwnic, bramkę gotowości nabrzeża i zdarzenia integracji oprogramowania. Ma numer wersji i jest przekazywany zespołowi operacji oraz sąsiedniemu projektowi. Podczas realizacji prace prowadzi się w odniesieniu do planu bazowego, zgodnie z planem zarządzania harmonogramem określającym częstotliwość aktualizacji, progi odchyleń i ścieżki wprowadzania zmian. Bez planu bazowego każda rozmowa o prognozie ponownie otwiera negocjacje dotyczące obietnic. Z planem bazowym opóźnienie ma wartość i przyczynę, wykorzystanie rezerwy czasowej jest widoczne jako wspólny zasób, a opcje naprawcze można wycenić względem pierwotnego zobowiązania.

Oceniaj ustalenie planu bazowego, sprawdzając, czy zatwierdzone terminy kamieni milowych mają wersje, są udostępnione stronom zależnym i podlegają kontroli zmian.

Weryfikacja wymaga świeżej obserwacji, a nie pamięci o właśnie wykonanym działaniu. Otwórz ponownie zapis planu bazowego harmonogramu wraz z szacunkami i zależnościami, a następnie porównaj w tych samych polach wartość przed zmianą, podjętą decyzję i wartość po zmianie. Sprawdź również trwałość rezultatu, a nie tylko natychmiastowy efekt: ustalenie zapisane w niewłaściwym miejscu, zmieniona data, która nie trafiła do wspólnego harmonogramu, albo notatka interesariusza przypisana do niewłaściwej grupy mogą przejść pobieżną kontrolę, a zawieść przy kolejnym przeglądzie. Sprawdź też powiązane elementy. Jeśli zmienił się plan, upewnij się, że odpowiedni rejestr, backlog lub lista komunikacyjna wskazuje aktualną wersję. Zapisz dokładne źródło, datę i pole potwierdzające powodzenie, tak aby recenzent mógł powtórzyć kontrolę bez odtwarzania toku rozumowania. Ten nawyk zamienia wiarygodnie brzmiącą odpowiedź w dowód, a w pytaniach scenariuszowych dowody pomagają wybrać właściwą odpowiedź, gdy dwie opcje wydają się pomocne, ale tylko jedna pasuje do określonego celu, ograniczenia i etapu cyklu życia projektu.

## Jak to działa w praktyce

Opracuj i ustal plan bazowy harmonogramu rozbudowy terminalu, obejmującego roboty budowlane, suwnice i przyrosty oprogramowania.

1. Zaplanuj rytm każdego komponentu zgodnie z podejściem, stosując szczegóły dla najbliższego okresu i kamienie milowe dla dalszych terminów.
2. Oszacuj istotne zadania na podstawie wartości porównawczych i historii, a przy dużej niepewności zapisz trzy wartości.
3. Ułóż zależności, w tym przekazanie kanału po pogłębianiu, zamknięcia nabrzeża i zmiany przebiegu instalacji, z terminami potwierdzonymi przez właścicieli.
4. Prześledź łańcuch montażu suwnic, znajdź poprzednik wyznaczający tempo i skup tam rezerwę oraz uwagę.
5. Uzgodnij kamienie milowe i odpowiedzialność za rezerwę czasową z interesariuszami, a następnie ustal plan bazowy i nadaj harmonogramowi wersję.
6. Opublikuj plan zarządzania harmonogramem: częstotliwość aktualizacji, progi odchyleń i ścieżkę wprowadzania zmian.

```text
wyciąg z planu bazowego harmonogramu
roboty przy nabrzeżu: predykcyjna sieć zależności, okna pływów, kamień milowy w tygodniu 40
łańcuch suwnic: produkcja 30 tygodni, transport 6, gotowość nabrzeża w tygodniu 34, montaż w tygodniach 38 do 44
bramka odbioru technicznego: tydzień 48, uzgodniona z operacjami portowymi
oprogramowanie: przyrost co 3 tygodnie, zdarzenie integracji w tygodniu 44
przykład trzech punktów: (10 + 4x14 + 18) / 6 = 14 tygodni
wersja planu bazowego 1.0, powiadomiono zależny projekt pogłębiania
```

Wyciąg z planu bazowego pokazuje, jak planowanie hybrydowe działa jako jeden artefakt. Szczegóły agile dla oprogramowania obejmują najbliższy okres, a zdarzenie integracji jest powiązane z łańcuchem suwnic, więc żadna ze stron nie ignoruje odmiennego rytmu drugiej. Obliczenie trzypunktowe zapisano wraz z danymi wejściowymi, dzięki czemu szacunek czternastu tygodni można skontrolować po uzyskaniu rzeczywistych wyników. Powiadomienie sąsiedniego projektu pogłębiania o planie bazowym zmienia koordynację z późnego odkrycia w zarządzaną zależność.

| Komponent | Rytm | Kluczowy punkt odniesienia |
|---|---|---|
| Roboty budowlane | Predykcyjna sieć zależności | Kamień milowy pływów w tygodniu 40 |
| Suwnice | Kamienie milowe zakupów | Gotowość nabrzeża w tygodniu 34 |
| Oprogramowanie | Przyrosty co 3 tygodnie | Integracja w tygodniu 44 |

## Częste pułapki

- **Jednakowy poziom szczegółowości wszędzie.** Oprogramowanie jest nadmiernie planowane w odległym horyzoncie, roboty zależne od pogody są niedostatecznie zabezpieczone, a wysiłek marnuje się na oba sposoby.
- **Szacunki bez podstawy.** Późniejsze odchylenia stają się niemożliwe do zdiagnozowania, co marnuje czas na rozmowę o działaniach naprawczych.
- **Założone zależności zewnętrzne.** Niepotwierdzone terminy przekazania od sąsiednich zespołów stają się krytycznymi niespodziankami.
- **Rezerwa rozdzielona równomiernie.** Poprzedniki wyznaczające tempo wymagają ochrony, a nie równych udziałów dla wszystkich zadań.
- **Brak planu bazowego.** Opóźnienie staje się kwestią opinii, bo nie ustalono punktu odniesienia do pomiaru.

## Zakres egzaminu

- Przygotuj rytmy harmonogramu dla poszczególnych podejść, łącząc je w jednym artefakcie.
- Szacuj na podstawie historii i wartości porównawczych, zapisując wartości trzypunktowe.
- Przed ustaleniem planu bazowego potwierdź z właścicielami zewnętrzne zależności i terminy.
- Ustal plan bazowy zatwierdzonych kamieni milowych, obejmij go kontrolą zmian i przygotuj plan zarządzania.

## Podsumowanie

- Przygotowanie harmonogramu zależy od podejścia do wytwarzania: przechowuj w jednym rejestrze nazwę właściciela, aktualne dowody i termin kolejnego przeglądu.
- Szacowanie wykorzystuje wartości porównawcze, historię i trzy punkty: przechowuj w jednym rejestrze nazwę właściciela, aktualne dowody i termin kolejnego przeglądu.
- Zależności i koordynacja ujawniają rzeczywiste ograniczenia: przechowuj w jednym rejestrze nazwę właściciela, aktualne dowody i termin kolejnego przeglądu.
- Plan bazowy ustala punkt odniesienia do pomiaru odchyleń: przechowuj w jednym rejestrze nazwę właściciela, aktualne dowody i termin kolejnego przeglądu.
- Pracuj z planem bazowym harmonogramu, szacunkami i zależnościami według stałej kolejności: obserwuj, podejmij decyzję z odpowiednimi osobami, zapisz ją, a potem zweryfikuj na podstawie nowego odczytu.
- Wybierz opcję, która chroni cel projektu i osoby korzystające z jego rezultatu, a nie opcję, która tylko wygląda na aktywne działanie.
