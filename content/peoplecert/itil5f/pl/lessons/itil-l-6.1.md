---
id: itil-l-6.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.1]
lang: pl
title: "AI w cyklu życia produktu i usługi"
summary: "Zdefiniuj AI, dojrzałość AI, GenAI i agentic AI oraz wyjaśnij, jak AI wspiera działania w cyklu życia i automatyzację."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI-enabled environments", "manage digital products and services"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["automate work, enhance decision-making", "designing, delivering, managing, and improving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Przegląd pilota asystenta wsparcia w handlu detalicznym
Service desk sprzedawcy detalicznego testuje asystenta AI, który podsumowuje przychodzące incydenty, tworzy szkice artykułów wiedzy i sugeruje prawdopodobne przyczyny na podstawie dawnych zgłoszeń. Średni czas czytania zgłoszenia zauważalnie spada, ale gdy historia jest skąpa, asystent tworzy pewnie brzmiące, zmyślone rozwiązania i wpisuje je bezpośrednio do aktywnych zgłoszeń. Przekształcenie AI z ryzykownego pokazu w niezawodną zdolność cyklu życia wymaga jasnego słownictwa (**AI**, **GenAI**, **Agentic AI**, **dojrzałość AI**) i jawnych zabezpieczeń operacyjnych.
:::




:::predict Przed sprawdzeniem: Dyrektor kupuje licencje na najnowszy model AI i twierdzi, że firma osiągnęła wysoką dojrzałość AI. Dlaczego to nie odpowiada definicji dojrzałości?
Dojrzałość AI jest zdolnością organizacji, a nie zakupem oprogramowania. Wymaga rutynowego, nadzorowanego użycia w strumieniach wartości, zatwierdzonych standardów danych, przeszkolonych pracowników, próbek jakości, jasnej odpowiedzialności człowieka i obsługi incydentów.
:::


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
karta zabezpieczeń operacyjnych asystenta handlu detalicznego:
- Zakres:        wewnętrzne podsumowania zgłoszeń i szkice bazy wiedzy (odnośniki do źródeł obowiązkowe)
- Automatycznie: tylko podgląd szkicu do odczytu; brak bezpośrednich zapisów do zamkniętych pól zgłoszenia
- Bramka kontroli: agent sprawdza każdą odpowiedź widoczną dla klienta i aktualizację oficjalnego rekordu
- KPI jakości:   cotygodniowa próbka dokładności + zaoszczędzone minuty + przyczyny luk danych
- Kontrola:      wskazany właściciel usługi, pełny dziennik promptów/działań, udokumentowany wyłącznik
```

Zapamiętaj schemat: wsparcie, próg, dowody. AI zasługuje na szerszy zakres zastosowań, gdy jej działanie jest mierzone i odbywa się w ramach zabezpieczeń, czynność po czynności. Schemat ten chroni również łańcuch wartości: eksploatacja i obsługa zyskują na szybkości dzięki podsumowaniom i klasyfikacji, a odpowiedzialność za decyzje zmieniające rekordy, zobowiązania lub wyniki dla konsumentów pozostaje po stronie wskazanych osób.

| Czynność w cyklu życia | Przykład wsparcia AI | Kontrola pozostająca po stronie człowieka |
|---|---|---|
| Odkrywanie | Grupowanie zapotrzebowania i wykrywanie pojawiających się wzorców awarii | Wybór wzorców, które staną się finansowanymi zadaniami |
| Projektowanie i tworzenie | Przygotowywanie specyfikacji, testów i informacji o wydaniu | Zatwierdzanie treści przed ich oficjalnym opublikowaniem |
| Eksploatacja i obsługa | Klasyfikowanie, korelowanie zdarzeń i podsumowywanie rekordów | Odpowiedzialność za decyzje dotyczące konsumentów i wyjątki |

:::warning Typowe błędy wdrażania AI w zarządzaniu usługami
- **Pozwalanie, by szkice bez kontroli zapisywały oficjalne rekordy**: modele generatywne proponują, a odpowiedzialni ludzie sprawdzają i zatwierdzają.
- **Mylenie GenAI z Agentic AI**: tworzenie tekstu jest generatywne; łączenie wywołań narzędzi dla osiągnięcia celu jest agentowe i wymaga ściślejszych granic uprawnień.
- **Pomijanie odnośników do źródeł**: niezweryfikowane szkice spowalniają agentów wsparcia i podkopują zaufanie.
- **Uznawanie udanego pilota za dojrzałą eksploatację**: pokazy nie zapewniają stałego próbkowania dokładności, właściciela ani ścieżek odzyskiwania po błędach.
:::

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-6.1
- W pytaniach scenariuszowych wyraźnie odróżniaj **AI**, **generatywną AI (GenAI)**, **Agentic AI** i **dojrzałość AI**.
- Dopasowuj każdy etap cyklu życia (Rozpoznaj, Zaprojektuj, Buduj, Eksploatuj/Dostarczaj/Wspieraj) do realistycznych **zastosowań AI**, zachowując **odpowiedzialność człowieka** za zobowiązania i rekordy.
- Przed rozszerzeniem automatyzacji wymagaj **zabezpieczeń**: progów pewności, kolejek kontroli ludzkiej, odnośników do źródeł, dzienników audytu, próbkowania dokładności, wskazanego właściciela i wyłącznika.
:::

## Podsumowanie

- Copilot wsparcia w handlu detalicznym: zacznij od wskazanego wyniku, wyznacz osobę odpowiedzialną i sprawdź rekord potwierdzający rezultat.
- **Podstawowe terminy związane z AI używane w ITIL (Version 5)**: sztuczna inteligencja obejmuje systemy wykonujące zadania, których przebieg zależy od kontekstu, takie jak klasyfikowanie zgłoszenia, przewidywanie awarii lub podsumowywanie rekordu.
- **Gdzie AI wspiera działania w cyklu życia**: AI może wspierać odkrywanie przez grupowanie zapotrzebowania i wykrywanie pojawiających się wzorców w zgłoszeniach i opiniach.
- **Automatyzacja z zabezpieczeniami, bez rezygnacji z odpowiedzialności**: AI wykorzystywana w całym łańcuchu wartości działa najlepiej w ramach zaprojektowanych zabezpieczeń: zatwierdzonych źródeł danych, progów ufności, kolejek do weryfikacji wyników o niskiej ufności oraz ścieżek audytowych obejmujących polecenia, źródła i działania.
- **Dojrzałość AI rośnie dzięki rutynowemu wykorzystaniu pod nadzorem**: niedojrzałe wykorzystanie AI polega na testowaniu kolejnych narzędzi bez wspólnych zasad dotyczących danych, miar jakości i osoby odpowiedzialnej.
- Zamknij zgłoszenie dopiero wtedy, gdy nowa kontrola potwierdzi osiągnięcie celu, a dowód zostanie zapisany w rekordzie.
