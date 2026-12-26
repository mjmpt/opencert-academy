---
id: itil-l-4.6
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.6]
lang: pl
title: Model ciągłego doskonalenia
summary: Wyjaśnij model ciągłego doskonalenia i jego rolę w całym systemie wartości.
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["continual improvement model's step-by-step approach", "Continual improvement"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Powtarzający się cykl awarii w telekomunikacyjnym handlu detalicznym
Sprzedawca usług telekomunikacyjnych organizuje co jesień duży „zryw doskonałości usług”. Zespoły gorączkowo poprawiają najgłośniejszą skargę członka zarządu, ogłaszają sukces przy uruchomieniu i się rozwiązują. Sześć miesięcy później wracają te same awarie płatności i aktywacji, bo nikt nie zmierzył punktu wyjścia, nie sprawdził zmiany bieżących miar ani nie odpowiadał za utrzymanie poprawy. Zastąpienie corocznych zrywów stałym **Ciągłym doskonaleniem** wymaga użycia **Modelu ciągłego doskonalenia ITIL** jako zamkniętej, powtarzalnej pętli w całym systemie wartości.
:::




:::predict Przed sprawdzeniem: Zespół pomija pomiar początkowej liczby błędów provisioningu, by oszczędzić dwa tygodnie, a po wdrożeniu nowego formularza ogłasza dużą poprawę, bo formularz wygląda czyściej. Które dwa kroki Modelu Ciągłego Doskonalenia pominięto?
**Krok 2, „Gdzie jesteśmy teraz?”, oraz krok 6, „Czy dotarliśmy tam?”.** Bez poziomu bazowego i późniejszego porównania z celem wrażenia z dnia uruchomienia nie dowodzą mierzalnej poprawy.
:::


## Co trzeba wiedzieć

### Doskonalenie jest stałym elementem

Ciągłe doskonalenie w systemie wartości sprawia, że wszystkie pozostałe jego elementy się uczą. Dowody z operacji, od konsumentów, dostawców i z audytów trafiają do procesu doskonalenia, a uzgodnione działania wracają do ładu organizacyjnego, działań łańcucha wartości i praktyk. Stały element nie oznacza gorączkowego tempa. Oznacza, że doskonalenie ma właścicieli, miary, regularny rytm i rejestr działań, który przetrwa zakończenie projektów. Coroczne zrywy zawodzą, bo między nimi wiedza zanika, a usługi nadal się zmieniają.

W scenariuszu szukaj właściciela pętli doskonalenia i rytmu przeglądów. Brak regularności zwykle lepiej wyjaśnia powtarzające się niepowodzenia niż brak wysiłku.

### Model zaczyna się od zamiaru i rzeczywistości

Model ciągłego doskonalenia zaczyna się od wyjaśnienia, dlaczego doskonalenie jest ważne: jakiej wizji, misji, celom i strategii służy. Następnie ustala stan obecny na podstawie wiarygodnych miar i określa stan docelowy, do którego warto dążyć. Pominięcie punktu odniesienia uniemożliwia weryfikację twierdzeń o postępie, a pominięcie zamiaru prowadzi do lokalnie efektywnych zmian, które szkodzą całości. Ustalenie kolejno zamiaru, punktu odniesienia i celu zapobiega pozorowaniu doskonalenia.

Oceniaj plany doskonalenia, sprawdzając, czy zapisano zarówno punkt odniesienia, jak i cel. Opinie bez punktu odniesienia nie dowodzą postępu.

### Kontrola może zmienić cel, a nie tylko plan

Etap sprawdzania w modelu doskonalenia porównuje bieżące wyniki z punktem odniesienia i celem. Czasami uczciwy wniosek jest taki, że sam cel był błędny, ponieważ oparto go na benchmarkach, nieaktualnych danych lub warunkach, które uległy zmianie. Zmiana celu wraz z zapisanym uzasadnieniem to zdyscyplinowane dostosowanie, a nie porażka. Model zabrania ogłaszania sukcesu bez porównania oraz cichego przesuwania poprzeczki bez dowodów. Cele są hipotezami, które można zmienić na podstawie dowodów.

Odróżniaj zaplanowane dostosowanie, udokumentowane i poparte dowodami, od przesuwania poprzeczki. W obu przypadkach model wymaga porównania.

### Działania, realizacja i sprawdzanie zamykają pętlę

Po określeniu stanu docelowego planowanie doskonalenia wybiera działania według priorytetów oraz przypisuje im właścicieli i zasoby. Realizacja odbywa się w ramach zwykłego ładu organizacyjnego, a sprawdzanie porównuje nowe miary z punktem odniesienia w rzeczywistych warunkach. Wyniki zasilają kolejny cykl, w którym stan obecny jest już inny, a cel można zaktualizować. Pętla powtarza się na poziomie usługi, praktyki i organizacji, łącząc drobne sukcesy z intencją strategiczną.

Wybieraj dowody zamknięcia pętli zamiast komunikatów o uruchomieniu. Sprawdzona miara poprawiająca się w kierunku celu świadczy o doskonaleniu. Samo zakończenie projektu nie.

Weryfikacja wymaga nowej obserwacji, a nie pamięci o właśnie wprowadzonej zmianie. Otwórz ponownie rekord zgłoszenia dotyczący pętli doskonalenia u operatora telekomunikacyjnego i porównaj wcześniejszą wartość, podjęte działanie oraz nową wartość w tych samych polach. Sprawdź również trwałość zmiany, nie tylko jej bezpośredni rezultat: ustawienie zapisane w niewłaściwym miejscu, rola przyznana niewłaściwej grupie lub dokument połączony z niewłaściwym rekordem usługi przejdą pobieżną kontrolę, ale zawiodą podczas następnego audytu lub incydentu. Sprawdź też powiązane rekordy. Jeśli zmienił się rekord dostawcy, potwierdź, że rekord odbiorcy usługi nadal wskazuje obowiązującą umowę. Jeśli zmieniła się mapa strumienia wartości, potwierdź, że właściciel i aktualna liczba kroków nadal odpowiadają tablicy zespołu. Jeśli zaktualizowano przewodnik po praktykach, sprawdź, czy lokalna procedura wskazuje nową wersję, a nie pobraną kopię, za którą nikt już nie odpowiada. Zapisz dokładne sprawdzone źródło, datę i pole potwierdzające powodzenie, aby audytor mógł powtórzyć kontrolę bez proszenia Cię o ponowne logowanie. Ten nawyk zamienia wiarygodnie brzmiącą odpowiedź w dowód, a to właśnie dowody są nagradzane w odpowiedziach egzaminacyjnych, gdy dwie opcje wydają się pomocne, ale tylko jedna odpowiada określonemu celowi, zakresowi i ograniczeniu.

## Jak to działa w praktyce

Skonfiguruj pętlę ciągłego doskonalenia dla jednej usługi, stosując sekwencję modelu.

1. W jednym akapicie opisz wizję i cele, którym służy doskonalenie, oraz powiąż je ze strategią.
2. Ustal punkt odniesienia dla bieżących miar rezultatów, kosztów, ryzyka i doświadczeń, wraz z datami i źródłami.
3. Określ stan docelowy za pomocą mierzalnych poziomów rezultatów i horyzontu przeglądu.
4. Zaplanuj działania według priorytetów, przypisz właścicieli i zasoby oraz uwzględnij zależności od praktyk i partnerów.
5. Realizuj działania w ramach zwykłego ładu organizacyjnego i po ustabilizowaniu zmian ponownie mierz wyniki w rzeczywistych warunkach.
6. Porównaj nowe wyniki z punktem odniesienia, zmień cele i przenieś działania, które nadal są potrzebne, do kolejnego cyklu.



Pętla zmienia doskonalenie z okresowych zrywów w codzienną praktykę operacyjną. Dyscyplina ustalania punktu odniesienia kończy spory o to, czy sytuacja się poprawiła. Zmiana celu pozwala zachować realistyczne ambicje, gdy zmieniają się warunki. Ta sama sekwencja sprawdza się przy naprawie kolejki zgłoszeń i przy zmianie portfela, dlatego scenariusze egzaminacyjne sprawdzają kolejność działań, a nie rozmiar zmiany.

| Etap modelu | Kluczowe pytanie | Objaw pominięcia etapu |
|---|---|---|
| Dlaczego i stan obecny | Dlaczego doskonalimy i gdzie jesteśmy? | Projekty będące tylko hasłami, brak punktu odniesienia |
| Stan docelowy | Jak wygląda pożądany wynik? | Niekończąca się aktywność bez celu |
| Planowanie i realizacja | Kto co zrobi i do kiedy? | Dobre intencje bez właścicieli |
| Sprawdzenie i dostosowanie | Czy wyniki się zmieniły? | Powrót tych samych niepowodzeń |


```oca-walkthrough
{
  "id": "itil-l-4-6-ci-model",
  "mode": "flow",
  "platform": "ITIL (Version 5) Continual Improvement Model",
  "title": "Siedem kroków Ciągłego doskonalenia: od wizji do utrzymania tempa",
  "caption": "Doskonalenie zaczyna się od wizji strategicznej i uczciwej bazy, sprawdza rzeczywistą zmianę względem celu i utrwala korzyści w codziennej pracy przed następnym cyklem.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    {
      "id": "vis",
      "role": "Krok 1",
      "label": "Jaka jest wizja?"
    },
    {
      "id": "now",
      "role": "Krok 2",
      "label": "Gdzie jesteśmy teraz?"
    },
    {
      "id": "tgt",
      "role": "Krok 3",
      "label": "Gdzie chcemy być?"
    },
    {
      "id": "plan",
      "role": "Kroki 4–5",
      "label": "Zaplanuj i działaj"
    },
    {
      "id": "chk",
      "role": "Kroki 6–7",
      "label": "Sprawdź i utrzymaj tempo"
    }
  ],
  "edges": [
    {
      "from": "vis",
      "to": "now",
      "label": "uzgodnij cele"
    },
    {
      "from": "now",
      "to": "tgt",
      "label": "luka względem bazy"
    },
    {
      "from": "tgt",
      "to": "plan",
      "label": "przypisane działania"
    },
    {
      "from": "plan",
      "to": "chk",
      "label": "sprawdź na żywo -> powtórz"
    }
  ],
  "steps": [
    {
      "label": "1. Ustal zamiar strategiczny (Jaka jest wizja?)",
      "note": "Powiąż doskonalenie bezpośrednio z wizją, misją i celami biznesowymi oraz wartością dla interesariuszy, aby lokalne poprawki nie osłabiły szerszej strategii.",
      "activeNodes": [
        "vis"
      ],
      "states": {
        "vis": "Wizja uzgodniona"
      },
      "badge": "Nie pozwala ślepo gonić za najgłośniejszą skargą"
    },
    {
      "label": "2. Zmierz uczciwy poziom bazowy (Gdzie jesteśmy teraz?)",
      "note": "Przed zmianą obiektywnie oceń obecne wyniki, koszty, ryzyko i doświadczenie. Bez poziomu bazowego nie da się udowodnić postępu.",
      "activeNodes": [
        "vis",
        "now"
      ],
      "activeEdge": "vis->now",
      "states": {
        "now": "Poziom bazowy zapisany"
      },
      "badge": "Bez poziomu bazowego opinie nie potwierdzą poprawy"
    },
    {
      "label": "3. Ustal mierzalny stan docelowy (Gdzie chcemy być?)",
      "note": "Określ konkretne, mierzalne cele (CSF i KPI) oraz realistyczny horyzont, które odzwierciedlają rzeczywistą poprawę wartości.",
      "activeNodes": [
        "now",
        "tgt"
      ],
      "activeEdge": "now->tgt",
      "states": {
        "tgt": "Mierzalny cel"
      },
      "badge": "Cele są jawnymi hipotezami do sprawdzenia"
    },
    {
      "label": "4. Zbuduj plan i podejmij działanie (kroki 4 i 5)",
      "note": "Ustal priorytet konkretnych działań, wskaż właścicieli i finansowanie, a potem realizuj je iteracyjnie w ramach zwykłego zarządzania i praktyk zmian.",
      "activeNodes": [
        "tgt",
        "plan"
      ],
      "activeEdge": "tgt->plan",
      "states": {
        "plan": "Zrealizowano iteracyjnie"
      },
      "badge": "Sama data uruchomienia nie dowodzi poprawy"
    },
    {
      "label": "5. Sprawdź wyniki i utrzymaj tempo (kroki 6 i 7)",
      "note": "Porównaj bieżące miary po zmianie z poziomem bazowym (Czy dotarliśmy do celu?). Utrwal potwierdzone zyski w codziennych procedurach albo zmień cele lub działania i zasil następną pętlę (Jak utrzymamy tempo?).",
      "activeNodes": [
        "plan",
        "chk"
      ],
      "activeEdge": "plan->chk",
      "states": {
        "chk": "Zweryfikowano i utrwalono"
      },
      "badge": "Zamyka pętlę i zapobiega powrotowi dawnych awarii"
    }
  ]
}
```

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-4.6
- Znaj kolejno wszystkie **siedem kroków** Modelu ciągłego doskonalenia:
  1. *Jaka jest wizja?*
  2. *Gdzie jesteśmy teraz?*
  3. *Gdzie chcemy być?*
  4. *Jak tam dotrzemy?*
  5. *Podejmij działanie*
  6. *Czy dotarliśmy?*
  7. *Jak utrzymać tempo?*
- Wymagaj **dowodów bazowych** przed zmianą i **zweryfikowanego porównania wyniku na żywo** po niej, zamiast świętować dzień uruchomienia.
- Korzystaj z utrzymywanego **Rejestru ciągłego doskonalenia (CIR)** ze wskazanymi właścicielami i regularnym rytmem przeglądu, aby zachować poprawę w całym systemie wartości.

### Rozróżnianie podobnych odpowiedzi egzaminacyjnych dla itil-4.6

Pytania egzaminacyjne o Model ciągłego doskonalenia sprawdzają kolejność kroków i dyscyplinę dowodową:
- Odrzucaj odpowiedzi przechodzące od skargi bezpośrednio do rozwiązania („Podejmij działanie”) bez ustalenia dopasowania strategicznego (**Krok 1**) lub zmierzenia obiektywnego **poziomu bazowego** (**Krok 2**).
- Odrzucaj odpowiedzi ogłaszające koniec doskonalenia w dniu go-live lub na podstawie subiektywnych wrażeń; wymagaj pomiaru po wdrożeniu względem poziomu bazowego (**Krok 6: Czy dotarliśmy?**).
- Preferuj odpowiedzi utrwalające potwierdzone poprawy w codziennych standardach i zasilające następną pętlę przez priorytetyzowany **Rejestr ciągłego doskonalenia** (**Krok 7: Jak utrzymać tempo?**).
:::

## Podsumowanie

- Pętla doskonalenia operatora telekomunikacyjnego: zacznij od określonego rezultatu, wyznacz właściciela i sprawdź rekord potwierdzający wynik.
- **Doskonalenie jest stałym elementem**: Ciągłe doskonalenie w systemie wartości sprawia, że wszystkie pozostałe jego elementy się uczą.
- **Model zaczyna się od zamiaru i rzeczywistości**: Zaczyna się od wyjaśnienia, dlaczego doskonalenie jest ważne i jakiej wizji, misji, celom oraz strategii służy.
- **Kontrola może zmienić cel, a nie tylko plan**: Etap sprawdzania porównuje bieżące wyniki z punktem odniesienia i celem.
- **Działania, realizacja i sprawdzanie zamykają pętlę**: Po określeniu stanu docelowego planowanie wybiera działania według priorytetów oraz przypisuje im właścicieli i zasoby.
- Zamknij zgłoszenie dopiero wtedy, gdy nowa kontrola potwierdzi cel, a dowody zostaną zapisane w rekordzie.
