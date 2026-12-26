---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: pl
title: "Pojęcia zarządzania produktem i usługą"
summary: "Zdefiniuj produkt, usługę oraz zarządzanie produktami i usługami w prostych kategoriach operacyjnych."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Przegląd zarządczy
Kierownik service desk rozpoczyna kwartalny przegląd po tym, jak trzy działy opisują tę samą platformę płacową na sprzeczne sposoby. Zespół inżynieryjny nazywa ją produktem, bo tworzy i wydaje kod. Wsparcie mówi o usłudze, bo pracownicy polegają na niej w każdym cyklu wypłat. Finanse pytają, dlaczego licencje na oprogramowanie są w jednym budżecie, a dyżury w innym. Twoim celem jest ustalenie wspólnego języka operacyjnego, który łączy to, co powstaje, wartość doświadczaną przez konsumentów oraz odpowiedzialność za decyzje w całym cyklu życia, od utworzenia do wycofania.
:::




:::predict Przed sprawdzeniem: Czy uptime 99,95% i 10 000 logowań dziennie dowodzą wysokiej wartości, jeśli pracownicy stale stosują ręczne obejścia, by uniknąć błędów rozliczeń?
**Nie.** Uptime jest technicznym wynikiem produktu, a liczba logowań może wynikać z obowiązku. Wartość zależy od tego, czy odbiorca osiąga pożądany wynik przy akceptowalnym koszcie, ryzyku i doświadczeniu.
:::


## Co trzeba wiedzieć

### Produkt, usługa i wynik

Produkt to namacalna lub cyfrowa oferta udostępniana przez organizację, na przykład aplikacja, urządzenie albo zarządzana platforma. Usługa to sposób dostarczania wartości konsumentowi przez bieżącą pracę, wsparcie i dostęp do możliwości, których konsument nie musi sam posiadać ani obsługiwać. Zarządzanie produktami i usługami obejmuje cały okres od pomysłu do wycofania obu rodzajów oferty. Wydanie, dyżur wsparcia i decyzja o dalszym użytkowaniu należą więc do jednej rozmowy zarządczej, nawet jeśli odpowiadają za nie różne zespoły.

Najpierw nazwij ofertę, a potem wynik, który umożliwia. Aplikacja płacowa jest produktem. Terminowa i prawidłowa wypłata każdego miesiąca jest wynikiem. Usługa obejmuje hosting, wsparcie, kontrolę dostępu i odtwarzanie działania, które chronią ten wynik. Odpowiedzi egzaminacyjne celowo zamieniają te poziomy, więc przypisuj każde kolejne pojęcie do właściwego poziomu.

### Zarządzanie przez cały okres

Zarządzanie nie jest jednorazową akceptacją podczas uruchomienia. Obejmuje decyzję, co zbudować lub kupić, zaprojektowanie i przekazanie oferty, jej eksploatację i wsparcie, wyciąganie wniosków z użytkowania oraz wycofanie lub zastąpienie, gdy wartość spada. Tworzenie wartości jest częścią tej pracy, ponieważ koszty, ryzyko, doświadczenie i zrównoważony charakter zmieniają się na każdym etapie. Tani start może oznaczać kosztowne wsparcie przez wiele lat, a sprawna obsługa może chronić wartość długo po odejściu zespołu wdrożeniowego.

Myślenie o cyklu życia zapobiega częstemu podziałowi, w którym twórcy oceniają sukces w dniu uruchomienia, a operatorzy przejmują wszystkie konsekwencje. Zapytaj, kto po wydaniu odpowiada za wynik, jakie miary co miesiąc potwierdzają wartość i jaka decyzja doprowadziłaby do wycofania oferty. Te trzy pytania wcześnie ujawniają brak odpowiedzialności.

### Dobra, usługi i zasoby jako całość

Wiele ofert łączy dobra i usługi. Laptop jest dobrem, a jego przygotowanie, naprawa i dystrybucja oprogramowania to usługi wokół niego. Podobnie działa pojemność chmurowa: konsument wynajmuje dostęp i kompetencje, zamiast posiadać każdy serwer. Zasoby, takie jak ludzie, pieniądze, obiekty i informacje, są zużywane lub wykorzystywane podczas zarządzania, a każdy ma koszt i ograniczenia. Jawne zapisanie zasobów zapobiega planom opartym na założeniu nieograniczonego czasu ekspertów lub bezpłatnej dostępności dostawcy.

Gdy scenariusz wspomina czas pracowników, opłaty dostawcy lub jakość danych, traktuj te informacje jako fakty zarządcze, a nie tło. Dobra odpowiedź zwykle chroni ograniczony zasób, wskazuje jego właściciela i nazywa zaakceptowany kompromis.

Weryfikacja wymaga nowej obserwacji, a nie przypomnienia sobie właśnie wykonanej zmiany. Otwórz ponownie rekord zgłoszenia dotyczącego przeglądu produktu i usługi i porównaj w tych samych polach wartość przed zmianą, wykonaną czynność i wartość po zmianie. Sprawdź również trwałość rezultatu, a nie tylko natychmiastowy efekt: ustawienie zapisane w niewłaściwym miejscu, rola przyznana złej grupie lub dokument podłączony do błędnego rekordu usługi mogą przejść pobieżną kontrolę, ale zawiodą podczas audytu albo incydentu. Sprawdź też powiązane rekordy. Po zmianie rekordu dostawcy potwierdź, że rekord konsumenta usługi nadal wskazuje aktywną umowę. Po zmianie mapy strumienia wartości upewnij się, że właściciel i aktualna liczba kroków zgadzają się z tablicą zespołu. Po aktualizacji przewodnika praktyki sprawdź, czy lokalna procedura odwołuje się do nowej wersji, a nie do pobranej kopii, za którą nikt już nie odpowiada. Zapisz dokładne źródło, datę i pole potwierdzające sukces, aby kolejna osoba mogła powtórzyć kontrolę bez proszenia cię o ponowne logowanie. Dzięki temu wiarygodnie brzmiąca odpowiedź staje się dowodem. To dowody rozstrzygają pytania egzaminacyjne, gdy dwie odpowiedzi wydają się pomocne, ale tylko jedna odpowiada wskazanemu celowi, zakresowi i ograniczeniom.

## Jak to działa w praktyce

Przeprowadź przegląd jako krótkie ćwiczenie na zgłoszeniu. Kierownik ma przygotować jedną stronę użyteczną dla finansów i wsparcia, więc każde zdanie musi mieć jasny podmiot i sprawdzalne twierdzenie.

1. Otwórz rekord usługi i zapisz osobno nazwę oferty, grupę konsumentów i wynik.
2. Wymień elementy produktu oddzielnie od bieżących elementów usługi doświadczanych przez użytkowników.
3. Zapisz główne zasoby zużywane co miesiąc oraz osobę odpowiedzialną za ludzi, pieniądze, dostawcę i informacje.
4. Wskaż bieżące oznaki wartości: osiągnięty wynik, poniesiony koszt, przyjęte ryzyko i zgłoszone doświadczenia.
5. Wskaż osobę decydującą o kontynuacji, zmianie lub wycofaniu i zapisz w rekordzie datę kolejnego przeglądu.
6. Na koniec połącz stronę z aktywnym zgłoszeniem, aby kolejna osoba oceniała dowody, a nie opinie.

```text
oferta: platforma płacowa
produkt: aplikacja płacowa, moduł raportowy, dzierżawa hostingu
usługa: wsparcie cyklu wypłat, administracja dostępami, odtwarzanie po incydencie
wynik: pracownicy otrzymują prawidłową wypłatę w dniu wypłaty
zasoby: dyżur wsparcia 0.5 FTE, opłata licencyjna dostawcy, jakość danych HR
właściciel decyzji: właściciel usługi płacowej
następny przegląd cyklu życia: koniec kwartału
```

Notatka rozdziela poziomy, które wcześniej zlewały się podczas przeglądu. Finanse widzą koszt produktu i koszt usługi w osobnych wierszach. Wsparcie widzi, jaki wynik chroni dyżur. Wiersz właściciela kończy nawyk uznawania, że popularność sama dowodzi wartości. Osoba kontrolująca może teraz ocenić, czy zmiana kosztu lub ryzyka uzasadnia inną decyzję.

| Poziom | Przykład | Pytanie zarządcze |
|---|---|---|
| Produkt | Aplikacja płacowa i raporty | Co dokładnie zbudowano lub kupiono? |
| Usługa | Wsparcie, odtwarzanie, pomoc z dostępem | Jaki wynik jest chroniony każdego tygodnia? |
| Wynik | Prawidłowa wypłata w dniu wypłaty | Jaką wartość użytkownicy zauważyliby w razie awarii? |
| Zasób | Czas specjalistów, opłaty dostawcy | Jaki ograniczony nakład utrudnia dostarczanie? |

:::warning Typowe błędy w audycie i na egzaminie
- **Zrównanie produktu z usługą**: sprawny plik programu nadal może nie działać jako usługa, jeśli zawiedzie wsparcie, nadawanie dostępów lub odtwarzanie działania.
- **Kończenie odpowiedzialności przy uruchomieniu**: zarządzanie cyklem życia obejmuje eksploatację, doskonalenie i ostateczne wycofanie.
- **Pomijanie ograniczonych zasobów**: plany ignorujące dostępność personelu, opłaty dostawców lub jakość informacji zawodzą pod obciążeniem operacyjnym.
- **Uznawanie liczby użyć za wartość**: użytkownicy bez alternatywy mogą generować duży ruch, nawet gdy oferta jest kosztowna i podatna na błędy.
- **Rozmycie odpowiedzialności za decyzję między komitetami**: współpraca jest cenna, ale jedna wskazana osoba musi odpowiadać za decyzję o kontynuacji, zmianie lub wycofaniu.
:::


```oca-walkthrough
{
  "id": "itil-l-1-1-lifecycle",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Lifecycle",
  "title": "Jak zarządzanie produktami i usługami łączy decyzje o budowie z trwałą wartością",
  "caption": "Tworzenie wartości wymaga mierzalnych wyników i jasnej odpowiedzialności od koncepcji do wycofania, nie tylko przy uruchomieniu.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    {
      "id": "plan",
      "role": "Decyduj",
      "label": "Zakres i zasoby"
    },
    {
      "id": "build",
      "role": "Twórz",
      "label": "Wydanie produktu"
    },
    {
      "id": "run",
      "role": "Eksploatuj",
      "label": "Dostarczanie usługi"
    },
    {
      "id": "eval",
      "role": "Nadzoruj",
      "label": "Pomiar i wycofanie"
    }
  ],
  "edges": [
    {
      "from": "plan",
      "to": "build",
      "label": "budżet i właściciel"
    },
    {
      "from": "build",
      "to": "run",
      "label": "przejście"
    },
    {
      "from": "run",
      "to": "eval",
      "label": "miary wyników"
    }
  ],
  "steps": [
    {
      "label": "1. Od początku określ wynik, właściciela i ograniczone zasoby",
      "note": "Przed budową zapisz personel, opłaty dostawców i oczekiwane wyniki, aby plan nie zakładał nieograniczonej dostępności pracowników.",
      "activeNodes": [
        "plan"
      ],
      "states": {
        "plan": "Właściciel i budżet ustalone"
      },
      "badge": "Zapobiega przekazaniu wsparcia bez finansowania"
    },
    {
      "label": "2. Dostarcz produkt i przejdź do działającej usługi",
      "note": "Tania budowa bez monitoringu i runbooków oznacza lata kosztownej pracy wsparcia po uruchomieniu.",
      "activeNodes": [
        "build",
        "run"
      ],
      "activeEdge": "build->run",
      "states": {
        "build": "Aplikacja wydana",
        "run": "Wsparcie aktywne"
      },
      "badge": "Produkt istnieje jako element bieżącej wartości usługi"
    },
    {
      "label": "3. Mierz wyniki i decyduj: kontynuować, doskonalić czy wycofać",
      "note": "Mierz koszty, ryzyko, doświadczenie użytkowników i wyniki, aby zarządzać ofertą przez cały cykl życia.",
      "activeNodes": [
        "run",
        "eval"
      ],
      "activeEdge": "run->eval",
      "states": {
        "eval": "Przegląd kwartalny"
      },
      "badge": "O wartości świadczą wyniki, a nie aplauz po uruchomieniu ani liczba użyć"
    }
  ]
}
```

```oca-lab
{
  "id": "itil-l-1-1-branch",
  "type": "branch",
  "title": "Rozstrzygnij podział odpowiedzialności za produkt płacowy i usługę",
  "prompt": "Podejmij dwie kolejne decyzje zarządcze, aby określić mierzalną wartość i jasną odpowiedzialność za cykl życia.",
  "trademark": "Illustrative management scenario. ITIL is a registered trademark of PeopleCert.",
  "start": "n1",
  "nodes": {
    "n1": {
      "prompt": "Krok 1: Inżynieria twierdzi, że jej zadanie zarządcze się skończyło, bo aplikacja płacowa ruszyła zgodnie z harmonogramem i wydanie nie miało usterek. Wsparcie zgłasza 40 pilnych zgłoszeń w każdym cyklu wypłat. Co powinien zaproponować kierownik service desk?",
      "choices": [
        {
          "label": "Utwórz jeden wspólny rekord usługi łączący wydania produktu, bieżące wsparcie, ograniczone zasoby i wynik wypłaty, ze wskazanym właścicielem",
          "outcome": "Skuteczne zarządzanie cyklem życia",
          "verdict": "best",
          "explain": "Zarządzanie produktem i usługą obejmuje razem budowę, eksploatację, doskonalenie i wycofanie. Powiązanie wydań z kosztami wsparcia i wynikiem konsumenta likwiduje podział między budową a eksploatacją.",
          "next": "n2"
        },
        {
          "label": "Zatwierdź osobny silos budżetowy, aby inżynieria śledziła miary uruchomień, a wsparcie niezależnie liczyło zgłoszenia",
          "outcome": "Utrwala silosy organizacyjne",
          "verdict": "avoid",
          "explain": "Oddzielenie miar budowy od wyników operacyjnych ukrywa rzeczywisty koszt tanich uruchomień, które generują dużo powtarzalnej pracy wsparcia."
        }
      ]
    },
    "n2": {
      "prompt": "Krok 2: Sześć miesięcy później liczba użyć jest wysoka, bo każdy pracownik musi logować się po odcinek wypłaty, ale ręczne obejścia kosztują 30 godzin pracy miesięcznie i grożą opóźnieniem zgłoszeń. Finanse pytają, czy platforma zapewnia dużą wartość. Jak powinien odpowiedzieć właściciel?",
      "choices": [
        {
          "label": "Uznaj dużą liczbę logowań za dowód wysokiej wartości i odłóż zmiany do następnego roku",
          "outcome": "Myli obowiązkowe użycie z wartością",
          "verdict": "avoid",
          "explain": "Popularność ani obowiązkowe użycie nie dowodzą wartości. Rosnące koszty operacyjne, ręczna praca i ryzyko braku zgodności wskazują na spadek wartości."
        },
        {
          "label": "Przedstaw mierzalne wyniki, koszty, ryzyko i dane o godzinach pracy, aby podjąć decyzję o doskonaleniu lub wymianie",
          "outcome": "Decyzja o cyklu życia oparta na dowodach",
          "verdict": "best",
          "explain": "ITIL Version 5 kładzie nacisk na mierzalną wydajność i świadome decyzje dotyczące kosztów, ryzyka, doświadczenia i zrównoważonego rozwoju, które pomagają zdecydować o kontynuacji, doskonaleniu lub wycofaniu."
        }
      ]
    }
  }
}
```

:::exam-lens ITIL Foundation (Version 5), punkty decyzyjne dla celu itil-1.1
- Przed wyborem odpowiedzi prawidłowo sklasyfikuj przykłady jako produkt, usługę, wynik lub zasób.
- Wybieraj odpowiedzi obejmujące cały cykl życia, od koncepcji do wycofania, zamiast pojedynczego uruchomienia.
- Pamiętaj, że świadome decyzje opierają się na mierzalnych wynikach, kosztach, ryzyku i doświadczeniu, a nie samej popularności.
- Preferuj rozwiązania, które uwzględniają ograniczone zasoby i wskazują osobę odpowiedzialną za decyzję.
:::

## Podsumowanie

- **Przegląd produktu i usługi**: Zacznij od wskazanego wyniku, wskaż właściciela i sprawdź rekord potwierdzający rezultat.
- **Produkt, usługa i wynik**: Produkt to namacalna lub cyfrowa oferta udostępniana przez organizację, na przykład aplikacja, urządzenie albo zarządzana platforma.
- **Zarządzanie przez cały okres**: Zarządzanie nie jest jednorazową akceptacją podczas uruchomienia.
- **Dobra, usługi i zasoby jako całość**: Wiele ofert łączy dobra i usługi.
- Zamknij zgłoszenie dopiero, gdy nowa kontrola potwierdzi cel, a dowód zostanie zapisany w rekordzie.
