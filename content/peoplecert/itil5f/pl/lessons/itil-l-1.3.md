---
id: itil-l-1.3
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.3]
lang: pl
title: "Oferty usługowe i interakcje usługowe"
summary: "Wyjaśnij oferty usługowe oraz interakcje łączące dostawcę, konsumenta i partnerów."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Eskalacja operacji w miejscu pracy
Kierownicy biur regionalnych eskalują powracający problem z tygodnia wypłat: pracownicy nie mogą zalogować się do współdzielonych drukarek, zgłoszenia krążą między działem administracji obiektów, zespołem tożsamości IT i zewnętrznym dostawcą druku, a dostawca twierdzi, że umowa obejmuje wyłącznie naprawę sprzętu. Każda grupa twierdzi, że obsłużyła własną kolejkę, ale pracownicy regionalni nadal nie mogą na czas wydrukować dokumentów płacowych. Twoim zadaniem jest określić jasną **ofertę usługi** i naprawić wadliwe **interakcje usługowe** między zespołami.
:::




:::predict Przed sprawdzeniem: Dostawca drukarek naprawia urządzenie w cztery godziny, zgodnie z SLA, ale regionalny pracownik czeka dwa dni, bo zgłoszenie krąży między IT i administracją bez identyfikatora drukarki. Kto odpowiada za poprawę całego doświadczenia?
**Wewnętrzny dostawca usługi i wskazany właściciel usługi.** Dostawca zewnętrzny zrealizował swój zakres. Koordynacja zdolności, przekazań i wyniku użytkownika należy do organizacji oferującej usługę miejsca pracy.
:::


## Co trzeba wiedzieć

### Oferta określa wartość i granice

Oferta usługowa to określony zestaw możliwości i wyników udostępnianych konsumentowi wraz z jawnymi granicami. Przydatny opis wskazuje konsumenta, wynik, objęte możliwości, wyłączenia i warunki realizacji wartości. Granice mają znaczenie, ponieważ umowa obejmująca same urządzenia i wynik dotyczący miejsca pracy to różne oferty o różnych kosztach. Większość sporów o odpowiedzialność zaczyna się od niejasnego opisu oferty.

Zapisz ofertę tak, aby nowy pracownik mógł ocenić, czy prośba mieści się w zakresie. Jeśli dwie rozsądne osoby dochodzą do przeciwnych wniosków, potrzebne jest kolejne zdanie o granicach, a nie kolejne spotkanie.

### Interakcje tworzą i konsumują wartość

Wartość realizuje się przez interakcje. Dostawca udostępnia możliwości, konsument wykorzystuje je we własnej pracy, a partnerzy mogą dostarczać elementy pośrednie. Każda interakcja może zwiększyć jasność albo wprowadzić tarcie: dobry formularz pomaga, powtarzające się resetowanie hasła podkopuje zaufanie, a milczące opóźnienie dostawcy przerywa cały łańcuch. Interakcje usługowe obejmują prośby, incydenty, zmiany, porady i samo korzystanie z usługi, więc rekord powinien pokazywać rzeczywistą ścieżkę użytkownika.

Mapuj przekazania, a nie tylko stan końcowy. Przekazywanie zgłoszeń między zespołami jest błędem interakcji, nawet gdy każdy zespół ostatecznie dobrze wykona własne zadanie. Właściwa odpowiedź naprawia przekazanie albo wskazuje jego właściciela.

### Oferty są pakowane dla potrzeb konsumenta

Oferta usługowa jest projektowana wokół potrzeby konsumenta, a nie wewnętrznego katalogu dostawcy. Pakiet określa, które możliwości są dostarczane razem, które są opcjonalne i co musi zapewnić sam konsument. Dobre pakowanie pozwala osiągnąć wynik przez spójny zestaw działań, dóbr i uprawnień dostępu. Złe zmusza konsumentów do składania usługi z fragmentów, a potem obwiniania dostawcy, gdy całość jest niekompletna. Scenariusze egzaminacyjne sprawdzają tę kwestię, pytając, kto odpowiada za złożony wynik, gdy jego części pochodzą od wielu dostawców.

Oceniaj kompletność pakietu z punktu widzenia wyniku konsumenta, a nie porządek w katalogu dostawcy.

### Konsument i dostawca to role, a nie budynki

Ten sam zespół może być dostawcą w jednej relacji i konsumentem w innej. Usługa biurowa korzysta z usług sieciowych i tożsamości, a jednocześnie zapewnia pracownikom wyniki związane z miejscem pracy. Takie spojrzenie na role zapobiega nieporozumieniom, gdy zespoły wewnętrzne rozliczają się, finansują lub są od siebie zależne. Role wyjaśniają też, kto może zaakceptować ryzyko, kto ocenia doświadczenie i z kim trzeba się skonsultować przed zmianą. Budynki i nazwy działów się zmieniają, a role w konkretnej interakcji pozostają użyteczne.

W scenariuszu najpierw ustal role w danej interakcji. Dostawca jest dostawcą przy naprawie urządzenia i jednocześnie konsumentem przy korzystaniu z danych dostępowych. Każda z tych ról wiąże się z innymi obowiązkami.

Weryfikacja wymaga nowej obserwacji, a nie przypomnienia sobie właśnie wykonanej zmiany. Otwórz ponownie rekord zgłoszenia dotyczącego opisu wspólnej oferty dla miejsca pracy i porównaj w tych samych polach wartość przed zmianą, wykonaną czynność i wartość po zmianie. Sprawdź trwałość rezultatu, a nie tylko natychmiastowy efekt: ustawienie zapisane w niewłaściwym miejscu, rola przyznana złej grupie lub dokument podłączony do błędnego rekordu usługi mogą przejść pobieżną kontrolę, ale zawiodą podczas audytu albo incydentu. Sprawdź powiązane rekordy. Po zmianie rekordu dostawcy potwierdź, że rekord konsumenta usługi nadal wskazuje aktywną umowę. Po zmianie mapy strumienia wartości upewnij się, że właściciel i aktualna liczba kroków zgadzają się z tablicą zespołu. Po aktualizacji przewodnika praktyki sprawdź, czy lokalna procedura odwołuje się do nowej wersji, a nie do pobranej kopii, za którą nikt już nie odpowiada. Zapisz dokładne źródło, datę i pole potwierdzające sukces, aby kolejna osoba mogła powtórzyć kontrolę bez proszenia cię o ponowne logowanie. Dzięki temu wiarygodnie brzmiąca odpowiedź staje się dowodem, a dowody rozstrzygają pytania, gdy dwie odpowiedzi wydają się pomocne, ale tylko jedna odpowiada wskazanemu celowi, zakresowi i ograniczeniom.

## Jak to działa w praktyce

Przygotuj opis oferty i ścieżkę interakcji dla wspólnej usługi biurowej, a następnie sprawdź je na przykładzie awarii w tygodniu naliczania płac.

1. Wskaż grupę konsumentów, wynik i miesięczne warunki, w których wynik ma największe znaczenie.
2. Wymień objęte możliwości i dwa najczęściej kwestionowane wyłączenia prostym językiem.
3. Rozrysuj ścieżkę prośby od użytkownika biura przez service desk, zespół tożsamości, zespół sieci i dostawcę.
4. Przy każdym przekazaniu wskaż właściciela i dowody przekazywane wraz ze zgłoszeniem.
5. Zmień typ zgłoszenia, które krąży między zespołami, w jedną odpowiedzialną ścieżkę z limitem czasu eskalacji.
6. Opublikuj opis w miejscu dostępnym dla zgłaszających i dostawców oraz połącz go z rekordem usługi.

```text
Opublikowany zapis oferty (logowanie i druk w biurach regionalnych):
- Konsument:         pracownicy biur regionalnych
- Wynik:             pracownicy logują się i drukują dokumenty płacowe bez opóźnień
- W zakresie:        diagnozowanie tożsamości, dostęp do kolejki druku, wysłanie serwisu sprzętu dostawcy
- Poza zakresem:     prywatne drukarki domowe (poza zakresem usługi)
- Właściciel przekazania: Service Desk odpowiada za komunikację z użytkownikiem i zegary eskalacji od początku do końca
```

Opis rozstrzyga spór z dostawcą, oddzielając naprawę urządzeń od szerszego wyniku dotyczącego miejsca pracy. Właściciel przekazania odpowiada za ścieżkę użytkownika, nawet gdy naprawę wykonują zespoły specjalistyczne. Scenariusze egzaminacyjne nagradzają takie rozdzielenie, bo pokazuje ono, gdzie spoczywa odpowiedzialność, nie negując pracy partnerów.

| Element | Pytanie, na które odpowiada | Skutek braku |
|---|---|---|
| Granice oferty | Co jest objęte, a co wyłączone? | Spory o zakres i przekazywanie zgłoszeń |
| Ścieżka interakcji | Jak przepływa wartość? | Utrata dowodów i czasu przy przekazaniach |
| Perspektywa ról | Kto tutaj dostarcza, a kto konsumuje? | Odpowiedzialność przypisana do budynków |

:::warning Typowe błędy dotyczące oferty usługi i interakcji
- **Publikowanie ofert bez jawnych wykluczeń**: niejasne granice zamieniają każdy przypadek brzegowy w spór między działami.
- **Rysowanie bloków bez przekazań**: nawet szybkie zespoły zawodzą konsumentów, gdy zgłoszenia krążą między kolejkami i tracą kontekst.
- **Mylenie nazw z organigramu z rolami w interakcji**: zespół może świadczyć usługę dla innego zespołu, a jednocześnie korzystać z usług sieciowych lub tożsamości.
- **Pozwalanie, by wąska umowa dostawcy określała wynik konsumenta**: zapisy o sprzęcie nie zastępują odpowiedzialności za usługę od początku do końca.
:::


```oca-walkthrough
{
  "id": "itil-l-1-3-interactions",
  "mode": "flow",
  "platform": "ITIL (Version 5) Service Interactions",
  "title": "Eliminuj krążące zgłoszenia dzięki odpowiedzialnej ścieżce interakcji usługowej",
  "caption": "Wartość przepływa, gdy role, dowody przekazania i jeden właściciel ścieżki użytkownika łączą dostawcę, zespoły wewnętrzne i zakontraktowanych dostawców.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    {
      "id": "user",
      "role": "Konsument",
      "label": "Personel regionalny"
    },
    {
      "id": "desk",
      "role": "Właściciel przekazania",
      "label": "Service Desk"
    },
    {
      "id": "idteam",
      "role": "Dostawca wewnętrzny",
      "label": "Zespół tożsamości"
    },
    {
      "id": "vendor",
      "role": "Dostawca zewnętrzny",
      "label": "Dostawca drukarek"
    }
  ],
  "edges": [
    {
      "from": "user",
      "to": "desk",
      "label": "jedno przyjęcie zgłoszenia"
    },
    {
      "from": "desk",
      "to": "idteam",
      "label": "kontrola uwierzytelnienia"
    },
    {
      "from": "idteam",
      "to": "vendor",
      "label": "wysłanie serwisu urządzenia"
    }
  ],
  "steps": [
    {
      "label": "1. Konsument korzysta z jasno określonej oferty",
      "note": "Pracownicy regionalni zgłaszają problem z logowaniem do drukarki w tygodniu wypłat przez jedną opublikowaną ofertę miejsca pracy, zamiast zgadywać, czy kontaktować się z IT czy administracją obiektów.",
      "activeNodes": [
        "user",
        "desk"
      ],
      "activeEdge": "user->desk",
      "states": {
        "user": "Obsługa wypłat zablokowana",
        "desk": "Odpowiada za ścieżkę użytkownika"
      },
      "badge": "Service Desk odpowiada za ścieżkę konsumenta od początku do końca"
    },
    {
      "label": "2. Ustrukturyzowane dowody przechodzą przez przekazanie wewnętrzne",
      "note": "Service Desk raz zapisuje identyfikator użytkownika, drukarki i kod błędu logowania, a następnie przekazuje je zespołowi tożsamości z określonym czasem eskalacji.",
      "activeNodes": [
        "desk",
        "idteam"
      ],
      "activeEdge": "desk->idteam",
      "states": {
        "idteam": "Weryfikuje identyfikator/SSO"
      },
      "badge": "Jasne dowody przekazania zapobiegają ponownemu zadawaniu pytań sfrustrowanym pracownikom"
    },
    {
      "label": "3. Zakontraktowany dostawca naprawia sprzęt w określonym zakresie",
      "note": "Po potwierdzeniu przez zespół tożsamości poprawności danych dostępowych usterka urządzenia trafia do naprawy zgodnie z umową, a Service Desk śledzi całkowity czas przywrócenia pracy biura.",
      "activeNodes": [
        "idteam",
        "vendor"
      ],
      "activeEdge": "idteam->vendor",
      "states": {
        "vendor": "Naprawia sprzęt"
      },
      "badge": "Umowa dotycząca urządzenia wspiera ofertę; dostawca usługi odpowiada za wynik konsumenta"
    }
  ]
}
```

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-1.3
- Określ **ofertę usługi** z jasnym wskazaniem konsumenta, wyniku, objętych możliwości i **jawnych wykluczeń**.
- Pamiętaj, że **wartość powstaje podczas interakcji usługowych**; krążenie zgłoszeń i utrata dowodów przy przekazaniu to błędy interakcji wymagające odpowiedzialnego właściciela.
- Przypisuj role **dostawcy**, **konsumenta** i **partnera** do konkretnej interakcji, zamiast traktować je jako stałe nazwy działów.
:::

## Podsumowanie

- **Opis wspólnej oferty dla miejsca pracy**: Zacznij od wskazanego wyniku, wskaż właściciela i sprawdź rekord potwierdzający rezultat.
- **Oferta określa wartość i granice**: Użyteczny opis wskazuje konsumenta, wynik, objęte możliwości, wyłączenia i warunki realizacji wartości.
- **Interakcje tworzą i konsumują wartość**: Dostawca udostępnia możliwości, konsument stosuje je we własnej pracy, a partnerzy mogą dostarczać elementy pośrednie.
- **Oferty są pakowane dla potrzeb konsumenta**: Oceniaj kompletność pakietu z punktu widzenia jego wyniku.
- Zamknij zgłoszenie dopiero, gdy nowa kontrola potwierdzi cel, a dowód zostanie zapisany w rekordzie.
