---
id: itil-l-6.1
exam: itil5f
objective_ids: [itil-6.1]
lang: pl
title: "AI w cyklu życia produktu i usługi"
summary: "Zdefiniuj AI, dojrzałość AI, GenAI i agentic AI oraz wyjaśnij, jak AI wspiera działania w cyklu życia i automatyzację."
---

## Scenariusz

Sprzedawca detaliczny testuje copilot wsparcia, który podsumowuje incydenty, tworzy projekty artykułów bazy wiedzy i na podstawie wcześniejszych rekordów sugeruje prawdopodobne przyczyny. Początkowe wyniki poprawiają jakość pierwszej odpowiedzi, ale to samo narzędzie wpisuje też do zgłoszeń przekonująco brzmiące błędne odpowiedzi, gdy dane źródłowe są ubogie. Właściciel usługi ustala zasady, które określają, gdzie AI może przygotowywać projekty, gdzie może działać, a gdzie decyzję musi podjąć człowiek. Praktyczna nauka jest taka: AI wspiera konkretne działania w cyklu życia, a wartość zależy od jakości danych, sposobu nadzoru i dojrzałości wykorzystania, a nie wyłącznie od modelu.

## Co trzeba wiedzieć

### Podstawowe terminy związane z AI używane w ITIL (Version 5)

Sztuczna inteligencja obejmuje systemy wykonujące zadania, których przebieg zależy od kontekstu, takie jak klasyfikowanie zgłoszenia, przewidywanie awarii lub podsumowywanie rekordu. Generatywna AI tworzy nowe treści, na przykład projekty tekstów, kodu lub podsumowań, na podstawie wzorców z danych treningowych. Agentic AI idzie dalej: agenci planują działania wieloetapowe, wywołują narzędzia i dążą do celu, wymagając ograniczonego kierowania przez człowieka na każdym etapie. Dojrzałość AI opisuje, jak niezawodnie organizacja korzysta z tych możliwości, od eksperymentów po rutynowe wykorzystanie objęte nadzorem. Rozróżnienie tych czterech pojęć zapobiega przypisywaniu generatorowi projektów autonomicznego działania.

Dopasuj termin do możliwości opisanej w scenariuszu. Tworzenie projektów tekstu jest generatywne. Łączenie wywołań narzędzi w dążeniu do celu ma charakter agentic. Niezawodność rutynowego wykorzystania określa dojrzałość.

### Gdzie AI wspiera działania w cyklu życia

AI może wspierać odkrywanie przez grupowanie zapotrzebowania i wykrywanie pojawiających się wzorców w zgłoszeniach i opiniach. Na etapie projektowania może podsumowywać warianty i modelować skutki. Podczas tworzenia i przejścia może przygotowywać treści, testy i informacje o wydaniu do weryfikacji przez człowieka. W eksploatacji może klasyfikować zdarzenia, korelować je i przewidywać pogorszenie usługi, zanim zauważą je konsumenci. Copiloty wspierają dostarczanie i obsługę, gromadząc kontekst dla pracowników. W każdym przypadku wskazana osoba pozostaje odpowiedzialna za decyzję wpływającą na konsumentów, umowy lub rekordy.

Dla każdej czynności cyklu życia wskaż wsparcie AI oraz decyzję, która nadal należy do człowieka. AI przygotowuje dowody i projekty. Ludzie odpowiadają za zobowiązania i wyjątki.

### Automatyzacja z zabezpieczeniami, bez rezygnacji z odpowiedzialności

AI wykorzystywana w całym łańcuchu wartości działa najlepiej w ramach zaprojektowanych zabezpieczeń: zatwierdzonych źródeł danych, progów ufności, kolejek do weryfikacji wyników o niskiej ufności oraz ścieżek audytowych obejmujących polecenia, źródła i działania. Automatyzację należy zacząć tam, gdzie błędy są tanie i odwracalne, na przykład od podsumowań, a następnie rozszerzać ją w miarę gromadzenia dowodów. W opisanym przypadku sprzedawcy błędne podsumowania trafiały do rekordów, ponieważ projekty dodawano do oficjalnych zgłoszeń bez progów weryfikacji. Zabezpieczenia zmieniły to samo narzędzie z obciążenia w mierzalne wsparcie poddawane wyrywkowej kontroli jakości.

Wybieraj warianty łączące automatyzację z progami, weryfikacją i audytem. Odrzucaj warianty usuwające nadzór człowieka nad decyzjami wpływającymi na konsumentów.

### Dojrzałość AI rośnie dzięki rutynowemu wykorzystaniu pod nadzorem

Niedojrzałe wykorzystanie AI polega na testowaniu kolejnych narzędzi bez wspólnych zasad dotyczących danych, miar jakości i osoby odpowiedzialnej. W miarę wzrostu dojrzałości organizacja standaryzuje zatwierdzone narzędzia, szkoli pracowników, mierzy dokładność i zaoszczędzony czas oraz wykorzystuje błędy do poprawy jakości danych i poleceń. Przy wyższym poziomie dojrzałości wsparcie AI staje się częścią zwykłych strumieni wartości, z osobami odpowiedzialnymi, wskaźnikami i ścieżkami obsługi incydentów związanych z awarią samego wsparcia. Dojrzałość jest więc cechą organizacji, a nie wersji modelu. Zakup lepszego modelu nie zastępuje działań związanych z nadzorem i danymi.

Oceniaj twierdzenia o dojrzałości na podstawie dowodów istnienia standardów, pomiarów i odpowiedzialności. Sam sukces pilotażu nie dowodzi dojrzałego, rutynowego wykorzystania.

Weryfikacja wymaga nowej obserwacji, a nie pamięci o właśnie wprowadzonej zmianie. Otwórz ponownie rekord zgłoszenia dotyczącego copilota wsparcia w handlu detalicznym i porównaj w tych samych polach wartość początkową, podjęte działanie i wartość końcową. Sprawdź również trwałość zmiany, a nie tylko jej bezpośredni rezultat: ustawienie zapisane w niewłaściwym miejscu, rola przyznana niewłaściwej grupie lub dokument połączony z niewłaściwym rekordem usługi mogą przejść pobieżną kontrolę, ale zawiodą podczas kolejnego audytu lub incydentu. Sprawdź też powiązane rekordy. Jeśli zmienił się rekord dostawcy, potwierdź, że rekord konsumenta usługi nadal wskazuje aktualną umowę. Jeśli zmieniła się mapa strumienia wartości, potwierdź, że osoba odpowiedzialna i bieżące liczby etapów nadal zgadzają się z tablicą zespołu. Jeśli zaktualizowano przewodnik po praktyce, potwierdź, że lokalna procedura wskazuje nową wersję, a nie pobraną kopię, za którą nikt już nie odpowiada. Zapisz dokładne sprawdzone źródło, datę i pole potwierdzające powodzenie, aby osoba kontrolująca mogła powtórzyć weryfikację bez proszenia cię o ponowne logowanie. Ten nawyk zamienia wiarygodnie brzmiącą odpowiedź w dowód, a to właśnie dowody są premiowane w odpowiedziach egzaminacyjnych, gdy dwa warianty wydają się pomocne, ale tylko jeden odpowiada wskazanemu celowi, zakresowi i ograniczeniu.

## Jak to działa w praktyce

Ustal zabezpieczenia dla copilota wsparcia obejmującego działania w cyklu życia usługi handlu detalicznego.

1. Sporządź wykaz miejsc, w których copilot tworzy projekty, podsumowuje, klasyfikuje lub wykonuje działania, osobno dla każdej czynności.
2. Ustal progi ufności: automatycznie akceptuj tylko odwracalne wyniki o niskim ryzyku i wysokiej ufności, a pozostałe kieruj do weryfikacji.
3. Wymagaj odnośników do źródeł w każdym projekcie, aby pracownicy mogli szybko zweryfikować lub odrzucić sugestię.
4. Co tydzień wyrywkowo sprawdzaj dokładność zweryfikowanych wyników i zapisuj błędy wraz z przyczynami związanymi z jakością danych.
5. Rozszerzaj automatyzację krok po kroku, gdy wyrywkowe pomiary potwierdzają utrzymanie dokładności i oszczędności czasu.
6. Wyznacz osobę odpowiedzialną za copilota, ścieżkę zgłaszania incydentów oraz przełącznik awaryjny należący do wskazanej osoby.

```text
wsparcie: projekt podsumowania zgłoszenia (ze źródłem)
automatyczna akceptacja: niskie ryzyko, wysoka ufność, możliwość odwrócenia
kolejka weryfikacji: niska ufność lub wpływ na konsumenta
pomiar: wyrywkowa kontrola dokładności, zaoszczędzone minuty, przyczyny błędów
zabezpieczenie: osoba odpowiedzialna, dziennik audytowy, przełącznik awaryjny
```

Zapamiętaj schemat: wsparcie, próg, dowody. AI zasługuje na szerszy zakres zastosowań, gdy jej działanie jest mierzone i odbywa się w ramach zabezpieczeń, czynność po czynności. Schemat ten chroni również łańcuch wartości: eksploatacja i obsługa zyskują na szybkości dzięki podsumowaniom i klasyfikacji, a odpowiedzialność za decyzje zmieniające rekordy, zobowiązania lub wyniki dla konsumentów pozostaje po stronie wskazanych osób.

| Czynność w cyklu życia | Przykład wsparcia AI | Kontrola pozostająca po stronie człowieka |
|---|---|---|
| Odkrywanie | Grupowanie zapotrzebowania i wykrywanie pojawiających się wzorców awarii | Wybór wzorców, które staną się finansowanymi zadaniami |
| Projektowanie i tworzenie | Przygotowywanie specyfikacji, testów i informacji o wydaniu | Zatwierdzanie treści przed ich oficjalnym opublikowaniem |
| Eksploatacja i obsługa | Klasyfikowanie, korelowanie zdarzeń i podsumowywanie rekordów | Odpowiedzialność za decyzje dotyczące konsumentów i wyjątki |

## Częste pułapki

- **Przypisywanie projektom roli decyzji.** Wynik generatywny proponuje. Osoby odpowiedzialne podejmują decyzję.
- **Automatyzacja przed rozpoczęciem pomiarów.** Automatyzacja bez pomiarów równie sprawnie skaluje błędy, co sukcesy.
- **Pomijanie odnośników do źródeł.** Projekty, których nie można zweryfikować, spowalniają pracowników i zanieczyszczają rekordy.
- **Uznawanie pilotażu za dojrzałe wykorzystanie.** Dojrzałość wymaga standardów, pomiarów i osób odpowiedzialnych, a nie demonstracji.
- **Pozwalanie agentom na niekontrolowane zapisywanie oficjalnych rekordów.** Ścieżki audytowe i progi zapobiegają niezauważalnemu pogarszaniu jakości danych.

## Na egzaminie

- Zdefiniuj AI, GenAI, agentic AI i dojrzałość AI, nie mieszając zakresów tych pojęć.
- Umieść wsparcie AI we właściwej czynności cyklu życia i wskaż decyzję pozostającą po stronie człowieka.
- Wybieraj zabezpieczenia: progi, kolejki weryfikacji, odnośniki do źródeł i ścieżki audytowe.
- Oceniaj dojrzałość na podstawie rutynowego wykorzystania pod nadzorem i zmierzonych wyników, a nie zakupionych narzędzi.

## Podsumowanie

- Copilot wsparcia w handlu detalicznym: zacznij od wskazanego wyniku, wyznacz osobę odpowiedzialną i sprawdź rekord potwierdzający rezultat.
- **Podstawowe terminy związane z AI używane w ITIL (Version 5)**: sztuczna inteligencja obejmuje systemy wykonujące zadania, których przebieg zależy od kontekstu, takie jak klasyfikowanie zgłoszenia, przewidywanie awarii lub podsumowywanie rekordu.
- **Gdzie AI wspiera działania w cyklu życia**: AI może wspierać odkrywanie przez grupowanie zapotrzebowania i wykrywanie pojawiających się wzorców w zgłoszeniach i opiniach.
- **Automatyzacja z zabezpieczeniami, bez rezygnacji z odpowiedzialności**: AI wykorzystywana w całym łańcuchu wartości działa najlepiej w ramach zaprojektowanych zabezpieczeń: zatwierdzonych źródeł danych, progów ufności, kolejek do weryfikacji wyników o niskiej ufności oraz ścieżek audytowych obejmujących polecenia, źródła i działania.
- **Dojrzałość AI rośnie dzięki rutynowemu wykorzystaniu pod nadzorem**: niedojrzałe wykorzystanie AI polega na testowaniu kolejnych narzędzi bez wspólnych zasad dotyczących danych, miar jakości i osoby odpowiedzialnej.
- Zamknij zgłoszenie dopiero wtedy, gdy nowa kontrola potwierdzi osiągnięcie celu, a dowód zostanie zapisany w rekordzie.
