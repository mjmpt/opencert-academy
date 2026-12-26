---
id: itil-l-3.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: pl
title: "Działania związane z przekazaniem"
summary: "Wyjaśnij prace związane z bezpiecznym przekazaniem ofert do użycia na żywo."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Awaria przejścia na system planowania egzaminów
Sieć szkół przenosi usługę planowania egzaminów na nową platformę podczas letniej przerwy. Testy funkcjonalne oprogramowania przeszły w maju, webinaria dla nauczycieli zakończyły się w czerwcu, a dostawca oznaczył system jako „Gotowy” w lipcu. W sierpniu, rano podczas rejestracji, w przeniesionych danych brakuje dziesiątek sal egzaminacyjnych, dostępność dla kandydatów korzystających z czytników ekranu zawodzi, a service desk nadal czyta skrypty rozwiązywania problemów dla wycofanego systemu. **Przejście** zawiodło, bo zaliczenie testów funkcji to tylko jeden element bezpiecznego przeniesienia całej usługi do eksploatacji.
:::




:::predict Przed sprawdzeniem: Dostawca zaliczył 100% testów funkcjonalnych, więc sponsor uważa, że service desk nie potrzebuje nowych skryptów ani prób wycofania przed uruchomieniem. Jakich dwóch obszarów gotowości brakuje?
**Gotowości ludzi i procesu oraz kontroli ryzyka przejścia.** Trzeba zaktualizować skrypty i przećwiczyć obsługę stanowiska oraz sprawdzić właściciela i warunek uruchomienia wycofania. Testy funkcjonalne nie dowodzą, że wsparcie odzyska użytkowników ani że można bezpiecznie wrócić.
:::


## Co trzeba wiedzieć

### Przekazanie wprowadza usługę do użycia na żywo

Działania związane z przekazaniem przygotowują ludzi, procesy, informacje, technologię i partnerów do pracy na żywo. Testy wydania są tylko jednym elementem. Pozostałe to kontrole migracji danych, ukończenie szkoleń, gotowość wsparcia, komunikacja, plan wycofania i wsparcie w początkowym okresie eksploatacji. Każdy element chroni przed innym rodzajem awarii. Brak danych o salach to problem gotowości informacji, nieaktualne skrypty dotyczą gotowości procesu, a nieprzetestowana dostępność oznacza brak gotowości z perspektywy odbiorców.

W scenariuszu rozpisz gotowość według wymiarów, zamiast przyjmować pojedyncze potwierdzenie „gotowe”. Brakujący element wskazuje lukę w przekazaniu sprawdzaną w pytaniu.

### Bramki gotowości chronią termin uruchomienia

Bramka gotowości sprawdza dowody względem uzgodnionych kryteriów przed dopuszczeniem wydania. Kryteria mogą obejmować progi liczby usterek, uzgodnienie danych, obsadę przeszkolonego wsparcia, wysłaną komunikację, przećwiczone wycofanie oraz potwierdzoną wydolność dostawcy przy szczytowym popycie. Bramki nie są biurokracją, jeśli kryteria odpowiadają znanym trybom awarii. Powstrzymują optymizm przed bezpośrednim przekształceniem się w ryzyko podczas tygodnia zapisów.

Gdy scenariusz łączy presję kalendarza z gotowością, wybieraj dowody z bramki. Sama data to tylko nadzieja z przypiętym terminem.

### Przekazanie uczy się z wczesnych danych z eksploatacji

Wsparcie w początkowym okresie jest potrzebne, ponieważ warunki rzeczywiste zawsze ujawniają coś, czego nie wykryły środowiska testowe. Wolumeny, zachowania użytkowników i czasy reakcji dostawcy w środowisku produkcyjnym różnią się od prób. Zespoły przekazania, które monitorują pierwsze tygodnie i codziennie je przeglądają, mogą skorygować szkolenia, progi i przepustowość, zanim drobne luki utrwalą się jako nawyki. Ta nauka zasila ciągłe doskonalenie i często kieruje pracę z powrotem do projektowania lub budowy dla następnego wydania.

Szukaj miar intensywnego wsparcia, codziennych wczesnych przeglądów i poprawek przekazywanych do budowy lub projektu. Sama odwaga nie jest wsparciem w początkowym okresie.

### Wsparcie w początkowym okresie zamyka pętlę

Wsparcie w początkowym okresie zapewnia wzmożoną uwagę po przekazaniu: dodatkową obsadę, szybkie ustalanie priorytetów usterek, codzienne kontrole wyników i jasną ścieżkę eskalacji do zespołów budujących. Ustalenia zasilają doskonalenie, a czasem kierują pracę z powrotem do projektowania lub budowy. Bez takiego wsparcia typowy szum po przekazaniu podważa zaufanie użytkowników, a pracownicy odtwarzają nieformalne procesy dokładnie wtedy, gdy nowa usługa najbardziej potrzebuje rzetelnego użycia.

Dopasuj intensywność wczesnego wsparcia do ryzyka i nowości. Platforma używana raz w roku podczas zapisów wymaga w tym okresie intensywnej obsady, a później można ją zmniejszyć.


## Jak to działa w praktyce

Odtwórz plan przekazania w szkole, stosując bramki gotowości, które wykryłyby sierpniowe problemy.

1. Uzgodnij zmigrowane dane o salach, pracownikach i egzaminach, uzyskując zatwierdzenie każdego sekretariatu.
2. Przeprowadź kontrole dostępności i obciążenia szczytowego przy rzeczywistych wolumenach zapisów oraz z użyciem narzędzi asystujących.
3. Przeszkol pracowników wsparcia na nowych skryptach i przećwicz najczęstsze incydenty podczas zapisów.
4. Potwierdź obsadę dostawcy na okres zapisów, w tym czasy eskalacji i kontakty.
5. Przećwicz powrót do poprzedniego procesu planowania oraz warunek uruchomienia tej decyzji.
6. Zapewnij codzienną obsadę wsparcia w początkowym okresie zapisów, a potem zmniejsz ją w oparciu o miary wyników.

```text
odtworzona lista gotowości do przejścia (planowanie egzaminów):
- Bramka danych:      uzgodniono 100% tabel sal i kandydatów, podpisali je sekretarze szkół
- Szczyt i dostęp:    test obciążenia przy 2x szczytowej rejestracji + zaliczony czytnik ekranu
- Bramka wsparcia:    nowe skrypty help desk aktywne; przećwiczono 10 najczęstszych incydentów
- Bramka wycofania:   przećwiczony wyzwalacz powrotu + właściciel usługi uprawniony do decyzji go/no-go
- Wczesne życie:     codzienna odprawa ELS podczas tygodnia rejestracji; ograniczenie dopiero po 5 stabilnych dniach
```

Odtworzony plan traktuje gotowość jako dowody z różnych wymiarów. Dane, ludzie, procesy, technologia i obsługa partnerów warunkują termin. Wsparcie w początkowym okresie zamienia pierwszy tydzień zapisów w nadzorowaną naukę zamiast publicznej porażki, chroniąc zaufanie do usługi używanej przez szkoły w najbardziej wymagającym czasie.

| Obszar gotowości | Dowód | Zapobiega sierpniowej awarii |
|---|---|---|
| Informacje | Uzgodnione dane sal i egzaminów | Brakujące rekordy sal |
| Ludzie | Przeszkolone wsparcie i szkoły | Błędne odpowiedzi pomocy technicznej |
| Proces | Aktualne skrypty i wycofanie | Powrót do starych obejść |
| Partnerzy | Potwierdzona obsada szczytowa | Opóźnienia eskalacji do dostawcy |

:::warning Antywzorce przejścia, które psują tydzień uruchomienia
- **Mylenie testów oprogramowania z gotowością usługi**: nieprzetestowana migracja danych, nieaktualne skrypty wsparcia i niepotwierdzone obciążenie dostawcy pogrążają działające technicznie wydania.
- **Pozwalanie, by data uruchomienia przeważyła nad niezaliczonymi bramkami**: termin kalendarzowy bez dowodów gotowości zamienia nadzieję w publiczną awarię.
- **Szkolenie użytkowników końcowych z pominięciem service desk**: pracownicy z wczorajszymi skryptami tracą zaufanie użytkowników w pierwszej godzinie.
- **Pisanie planów wycofania bez przećwiczenia wyzwalaczy**: nieprzetestowane wycofanie staje się zgadywaniem pod presją szczytu.
- **Kończenie uwagi przy go-live**: pominięcie wsparcia wczesnego życia pozostawia początkowe tarcia bez reakcji, aż personel wróci do ukrytych arkuszy.
:::

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne przejścia dla celu itil-3.4
- Odróżniaj **testy budowy/funkcji** od **gotowości do przejścia** obejmującej ludzi, procesy, przeniesione dane, technologię i partnerów.
- Uzależniaj go-live od **obiektywnych dowodów gotowości**, a nie samej presji kalendarza; wymagaj też **przećwiczonego planu wycofania** ze wskazanym wyzwalaczem i właścicielem.
- Stosuj **wsparcie wczesnego życia (ELS)** dopasowane do ryzyka i szczytowego użycia, by ustabilizować usługę i przekazać dowody operacyjne do projektu oraz ciągłego doskonalenia.
:::

## Podsumowanie

- **Przekazanie wprowadza usługę do użycia na żywo**: Przygotowuje ludzi, procesy, informacje, technologię i partnerów do eksploatacji.
- **Bramki gotowości chronią termin uruchomienia**: Przed wydaniem sprawdzają dowody względem uzgodnionych kryteriów.
- **Przekazanie uczy się z wczesnych danych z eksploatacji**: Warunki rzeczywiste ujawniają coś, czego nie wykryły środowiska testowe.
- **Wsparcie w początkowym okresie zamyka pętlę**: Zapewnia wzmożoną uwagę po przekazaniu, dodatkową obsadę, szybkie ustalanie priorytetów usterek, codzienne kontrole wyników i eskalację do zespołów budujących.
