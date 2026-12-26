---
id: itil-l-3.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.3]
lang: pl
title: "Działania związane z pozyskiwaniem i budową"
summary: "Wyjaśnij pozyskiwanie i budowę ofert, w tym wybór między wytwarzaniem, zakupem i współpracą."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Decyzja o wymianie oprogramowania floty logistycznej
Regionalna firma logistyczna musi wymienić przestarzałe oprogramowanie do planowania tras w dwunastu zajezdniach. Finanse analizują trzy różne propozycje: standardowe narzędzie SaaS z najniższą opłatą licencyjną w pierwszym roku, własną budowę od podstaw oraz platformę regionalnego partnera dostosowaną do trzech wyspecjalizowanych zajezdni łańcucha chłodniczego. Rozsądne **Pozyskanie i budowa** wymaga oceny całkowitego kosztu cyklu życia (w tym integracji, szkoleń, wsparcia i warunków wyjścia), ochrony standardowych ścieżek aktualizacji przez dyscyplinę konfiguracji oraz potwierdzenia **operacyjności** przed przejściem.
:::




:::predict Przed sprawdzeniem: Dlaczego należy unikać rozległej modyfikacji gotowego produktu, gdy standardowa konfiguracja i niewielka zmiana procesu zapewniają ten sam wynik?
Rozległa modyfikacja może zablokować standardową ścieżkę aktualizacji, zwiększyć koszt testów regresji po każdej poprawce dostawcy i osłabić jego wsparcie. Tani zakup zmienia się wtedy w stałe zadłużenie utrzymaniowe.
:::


## Co trzeba wiedzieć

### Pozyskanie lub budowa to decyzja o wartości

Działania związane z pozyskiwaniem i budową tworzą lub zapewniają elementy oferty potrzebne do osiągnięcia wyniku: oprogramowanie, urządzenia, usługi dostawców, konfigurację, dane i dokumentację. Decyzja porównuje dopasowanie do wyniku, całkowity koszt w okresie użytkowania, czas uzyskania wartości, ryzyko, wymagane umiejętności oraz możliwość późniejszego wyjścia lub zmiany. Sama cena licencji wprowadza w błąd, ponieważ koszty wsparcia, integracji, szkoleń i wymiany często są większe. W scenariuszach egzaminacyjnych te koszty bywają ukryte na widoku.

Każdą wzmiankę o koszcie uwzględniaj w decyzji. Szkolenia, integracja i warunki wyjścia powinny znaleźć się obok ceny nagłówkowej w tabeli porównawczej.

### Konfiguracja chroni dopasowanie standardowego produktu

Przy zakupie standardowego produktu konfiguracja dostosowuje ustawienia, przepływy pracy i dane do lokalnych potrzeb, nie zmieniając podstawowego rozwiązania. Nadmierne dostosowanie może zniszczyć możliwość aktualizacji i wartość wsparcia dostawcy. Zapis projektu powinien określać, które lokalne zasady są naprawdę istotne, które nawyki można zmienić i gdzie produkt musi pozostać standardowy. Dzięki temu decyzje zakupowe pozostają ekonomiczne w całej flocie.

Przy lokalnych różnicach preferuj konfigurację, chyba że przepis prawny lub kluczowy wynik wymaga głębszej zmiany. Opcje zakładające dostosowanie wszystkiego zwykle sygnalizują ryzyko kosztów i wsparcia.

### Wyniki budowy muszą potwierdzać gotowość do przekazania

Prace budowlane dają więcej niż skonfigurowaną usługę. Obejmują dowody testów, mechanizmy monitorowania, procedury wdrożenia i wycofania oraz dokumentację operacyjną, na której oprze się przekazanie. Gdy zespoły traktują te materiały jak formalność, operatorzy przejmują niepotwierdzoną ofertę i odkrywają braki już w użyciu. Działania związane z pozyskiwaniem i budową mają więc jawne kryteria zakończenia, uzgodnione z etapem przekazania. Gotowość potwierdzają artefakty, a nie deklaracje na spotkaniu.

Oceniaj kompletność budowy przez pryzmat materiałów do przekazania: przetestowanego wycofania, pulpitów, instrukcji operacyjnych i gotowości wsparcia, a nie tylko list funkcji.

### Budowa od początku wymaga zdolności do eksploatacji

Budowa obejmuje programowanie, konfigurację, testy, dokumentację, materiały szkoleniowe i gotowość operacyjną. Zdolność do eksploatacji oznacza, że przed przekazaniem istnieją monitorowanie, procedury wsparcia, kontrola dostępu, kopie zapasowe i obsługa znanych awarii. Budowa, której nie da się wspierać, stanie się źródłem incydentów z ustaloną datą uruchomienia. Myślenie cyklem życia ocenia więc wyniki budowy przez obciążenie operacyjne, które tworzą, a nie wyłącznie przez kompletność funkcji.

Zapytaj, co otrzyma zespół wsparcia przy przekazaniu. Instrukcje operacyjne, miary i przeszkolony personel są wynikami budowy, a nie dodatkami do etapu przekazania.


## Jak to działa w praktyce

Porównaj trzy opcje planowania tras w jednym zapisie decyzji zrozumiałym dla finansów i operacji.

1. Oceń każdą opcję względem zasad wyników, uwzględniając różnice między oddziałami i prawne ograniczenia czasu jazdy.
2. Zsumuj koszty w przewidywanym okresie użytkowania: licencję lub budowę, integrację, szkolenia, wsparcie i wyjście.
3. Oceń głębokość dostosowania standardowego produktu pod kątem wpływu na aktualizacje i wsparcie.
4. Określ wymagane umiejętności wewnętrzne i partnerskie oraz wyceń działania rekrutacyjne lub szkoleniowe.
5. Przetestuj wiodącą opcję w jednym oddziale i zmierz wyniki, doświadczenie oraz obciążenie wsparcia.
6. Podpisz umowę dopiero wtedy, gdy gotowość do przekazania, zdolność do eksploatacji i warunki wyjścia znajdą się w tym samym rekordzie.

```text
zapis wyjścia z etapu Pozyskanie i budowa (platforma planowania tras):
- Model pozyskania: standardowy rdzeń SaaS skonfigurowany dla 9 zajezdni + moduł łańcucha chłodniczego partnera dla 3 zajezdni
- Koszt cyklu życia: model TCO dla 3 lat (licencje + integracja API + szkolenia + klauzula eksportu danych przy wyjściu)
- Dostosowanie: odrzucono 12 z 14 dziwactw starszych arkuszy; skonfigurowano 2 ustawowe zasady łańcucha chłodniczego
- Operacyjność: progi alertów, przetestowane wycofanie (< 15 min) i runbooki zajezdni zweryfikowane w pilotażu
- Reguła bramki: przejście dla wielu zajezdni otwiera się dopiero po 14-dniowym pilotażu potwierdzającym operacyjność i SLA wysyłki
```

Rekord zastępuje wybieranie wyłącznie według ceny oceną uwzględniającą cykl życia. Najtańsza licencja może przegrać po uwzględnieniu integracji i kosztu wyjścia. Opcja partnerska jest uczciwie oceniana, ponieważ jawnie określono zakres dostosowania i warunki wsparcia. Operacje bardziej ufają dowodom z pilotażu niż pokazom dostawcy.

| Wybór | Mocna strona | Ukryty koszt do wyceny |
|---|---|---|
| Zakup standardowego produktu | Szybkość i wsparcie dostawcy | Braki w dopasowaniu i warunki wyjścia |
| Budowa rozwiązania własnego | Dokładne dopasowanie zasad | Umiejętności, wsparcie, długoterminowa opieka |
| Dostosowanie przez partnera | Lokalna wiedza | Zależność i prawa do zmian |


```oca-lab
{
  "id": "itil-l-3-3-acquire-branch",
  "type": "branch",
  "title": "Zarządzaj wyborem: zbudować, kupić czy współpracować przy planowaniu tras",
  "prompt": "Podejmij dwie kolejne decyzje w etapach Pozyskaj i zbuduj, które chronią wartość całego cyklu życia i gotowość operacyjną.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Krok 1: Dostawca gotowego SaaS ma najniższą opłatę licencyjną w pierwszym roku, ale kierownicy zajezdni żądają przepisania 14 podstawowych modułów dostawcy, aby oprogramowanie naśladowało każdy nietypowy element starych arkuszy. Co powinien zalecić właściciel usługi?",
      "choices": [
        {
          "label": "Porównaj całkowity koszt cyklu życia (integracja, szkolenia, wsparcie, wyjście), skonfiguruj standardowy produkt tylko dla rzeczywistych wymagań prawnych lub wyników i przetestuj go w jednej zajezdni przed wdrożeniem w całej flocie",
          "outcome": "Chroni dopasowanie standardu i wartość cyklu życia",
          "verdict": "best",
          "explain": "Konfiguracja zachowuje wsparcie dostawcy i przyszłe aktualizacje, a zarazem pozwala uczciwie ocenić całkowity koszt. Pilotaż w jednej zajezdni ujawni braki dopasowania operacyjnego przed zobowiązaniem wielu zajezdni.",
          "next": "a2"
        },
        {
          "label": "Od razu podpisz najtańszą licencję SaaS na pierwszy rok i dopłać dostawcy za głębokie dostosowanie wszystkich 14 starszych przepływów zajezdni",
          "outcome": "Niszczy ścieżkę aktualizacji i ukrywa koszt cyklu życia",
          "verdict": "avoid",
          "explain": "Głębokie dostosowanie standardowego produktu utrudnia przyszłe aktualizacje, zwiększa stałe opłaty wsparcia i niweluje przewagę kosztową zakupu standardowego oprogramowania."
        }
      ]
    },
    "a2": {
      "prompt": "Krok 2: Programowanie kończy funkcje optymalizacji tras dwa tygodnie przed terminem, ale alerty monitoringu, runbooki wsparcia zajezdni i procedury wycofania nie zostały jeszcze zbudowane ani przetestowane. Inżynieria chce przejść do etapu Przejście w następny poniedziałek. Jak zdecydować?",
      "choices": [
        {
          "label": "Natychmiast zatwierdź Przejście, bo wszystkie funkcje przeszły testy jednostkowe, a wsparcie może napisać runbooki po uruchomieniu",
          "outcome": "Przekazuje nieoperacyjną usługę do etapu Przejście",
          "verdict": "avoid",
          "explain": "Wydanie z kompletem funkcji, ale bez monitoringu, runbooków, kontroli dostępu i przetestowanego wycofania zmienia dzień uruchomienia w generator incydentów."
        },
        {
          "label": "Wstrzymaj bramkę wyjścia, aż wraz z funkcjami zostaną sprawdzone artefakty operacyjności: pulpity monitoringu, przetestowane wycofanie, runbooki wsparcia i przeszkolone przekazanie do service desk",
          "outcome": "Wymusza wbudowaną operacyjność",
          "verdict": "best",
          "explain": "Rezultaty Pozyskania i budowy od początku obejmują operacyjność i gotowość do przejścia, a nie tylko działający kod lub skonfigurowane ekrany."
        }
      ]
    }
  }
}
```

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-3.3
- Oceniaj decyzje **Zbuduj, Kup lub Współpracuj** według **całkowitego kosztu cyklu życia** (licencja/budowa, integracja, szkolenia, wsparcie i **warunki wyjścia**), dopasowania, szybkości, umiejętności i ryzyka, nigdy tylko ceny pierwszego roku.
- Preferuj **konfigurację** zamiast rozległego dostosowywania, by chronić standardowe aktualizacje produktu i wsparcie dostawcy.
- Traktuj **artefakty operacyjności** (monitoring, przetestowane wycofanie, runbooki, bezpieczeństwo, przeszkolone wsparcie) jako obowiązkowe **kryteria wyjścia z etapu Pozyskanie i budowa** przed rozpoczęciem przejścia.
:::

### Operacyjność jest obowiązkowym wynikiem budowy

Niezależnie od tego, czy organizacja kupuje, buduje, czy współpracuje z partnerem, praca nie kończy się wtedy, gdy kompiluje się kod. Przed przejściem do produkcji zaprojektuj i sprawdź operacyjność w ramach pozyskiwania i budowy:

- **Telemetria i alerty:** automatyczne kontrole kondycji, progi opóźnień i alerty o błędach kanału dyspozycji muszą być widoczne na wspólnych pulpitach operacyjnych.
- **Przetestowane wdrożenie i wycofanie:** udokumentowane kroki awaryjne należy przećwiczyć w środowisku testowym, aby błędne wydanie tabeli tras można było odwrócić w minuty, zamiast zatrzymać magazyny na noc.
- **Dowody bezpieczeństwa, dostępu i odtwarzania:** potrzebne są kontrole dostępu oparte na rolach dla magazynów, potwierdzone ćwiczenia kopii zapasowej i odtwarzania oraz instrukcje znanych błędów dla pierwszej linii.
- **Przeszkolone przekazanie wsparcia:** pracownicy service desk i koordynatorzy magazynów powinni przejść typowe awarie dyspozycji przed rozpoczęciem pilotażu w pierwszym magazynie.

### Bramkowanie wdrożenia w 12 magazynach pilotażem w jednym miejscu

Nie podpisuj umowy na wszystkie 12 magazynów wyłącznie na podstawie obietnic dostawcy. Właściciel usługi planowania tras ustala mierzalną bramkę zakończenia budowy. Pilotaż jednego magazynu powinien potwierdzić telemetrię GPS, obsługę wyjątków łańcucha chłodniczego, alerty operacyjne oraz możliwość wycofania w mniej niż 15 minut. Dopiero 14-dniowy pilotaż, który spełnia kryteria operacyjności i SLA dyspozycji, otwiera przejście dla pozostałych magazynów. Jeśli brak alertów lub niejasne wyjątki ujawnią się podczas pilotażu, poprawki pozostają tańsze, zanim zależy od systemu kolejnych 11 magazynów.

### Zależności partnerskie i warunki wyjścia przed podpisaniem umowy

Gdy organizacja korzysta z regionalnego dostawcy, na przykład dla trasowania łańcucha chłodniczego w 3 z 12 magazynów, granice handlowe i operacyjne trzeba ustalić przed integracją kodu:

- **Zakres dostosowania:** określ, które zasady łańcucha chłodniczego konfiguruje się w module partnera, a które wymagałyby kodu niestandardowego. Ustal, kto utrzymuje rozszerzenia po aktualizacji interfejsów API platformy.
- **Wspólne incydenty i zmiany:** zdefiniuj czasy reakcji i współwłasność triage, gdy alert temperatury zawiedzie między podstawowym planistą SaaS a modułem partnera.
- **Wyjście i przenośność danych:** wymagaj standardowych formatów eksportu historii tras, udokumentowanych okresów wycofywania API i stawek pomocy przy zmianie dostawcy. Nie pozwól, by koszty wyjścia tworzyły nieuzasadnione uzależnienie w czwartym roku.

### Sprawdzenie operacyjności w ćwiczeniu awarii

Lista kontrolna sama nie dowodzi operacyjności. Przed zamknięciem etapu budowy zespół powinien przeprowadzić ćwiczenie w środowisku testowym: zasymulować uszkodzony import harmonogramu magazynu, potwierdzić alert telemetrii w ciągu 5 minut, odnaleźć właściwą instrukcję znanego błędu, sprawdzić zapis działania operatora w logu kontroli dostępu i wycofać tabelę tras do poprzedniej wersji w czasie krótszym niż 15 minut. Dopiero przejście takiego ćwiczenia pokazuje, że usługa jest możliwa do eksploatacji i wsparcia przed przekazaniem.


## Podsumowanie

- **Pozyskanie lub budowa to decyzja o wartości**: Działania te tworzą lub zapewniają elementy oferty potrzebne do osiągnięcia wyniku, takie jak oprogramowanie, urządzenia, usługi dostawców, konfiguracja, dane i dokumentacja.
- **Konfiguracja chroni dopasowanie standardowego produktu**: Dostosowuje ustawienia, przepływy pracy i dane do lokalnych potrzeb bez zmiany podstawowego rozwiązania.
- **Wyniki budowy muszą potwierdzać gotowość do przekazania**: Obejmują dowody testów, monitorowanie, procedury wdrożenia i wycofania oraz dokumentację operacyjną.
- **Budowa od początku wymaga zdolności do eksploatacji**: Obejmuje programowanie, konfigurację, testy, dokumentację, szkolenia i gotowość operacyjną.
