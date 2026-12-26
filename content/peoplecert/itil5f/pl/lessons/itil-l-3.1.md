---
id: itil-l-3.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.1]
lang: pl
title: "Cykl życia produktu i usługi"
summary: "Wyjaśnij cykl życia, jego etapy i iteracyjne wykorzystanie w decyzjach zarządczych."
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

:::brief Przegląd cyklu życia platformy transportowej
Organ transportu publicznego prowadzi platformę informacji pasażerskiej, uruchomioną pięć lat temu jako mały pilotaż miejski. Dziś rozkłady autobusów na żywo, alerty o zakłóceniach, odnośniki do biletów i komunikaty o dostępności pochodzą od czterech różnych dostawców, lecz nikt nie potrafi wskazać etapu cyklu życia właściwego dla każdej funkcji. Aktualizacje rozkładu wymagają szybkich cotygodniowych wydań, a zmiany dostępności i zakupów od dostawców wymagają pełnych zapewnień. Bez wspólnego **cyklu życia produktu i usługi** oraz jasnych pętli iteracji każde rutynowe wydanie przypomina doraźny kryzys.
:::




:::predict Przed sprawdzeniem: Kierownik transportu chce poddawać każdą cotygodniową aktualizację rozkładu autobusów temu samemu ośmiotygodniowemu komitetowi co wielomilionową wymianę dostawcy biletów. Jaką zasadę cyklu życia narusza?
**Dopasowanie szybkości iteracji do ryzyka i odwracalności.** Cotygodniowe aktualizacje są częste, niskiego ryzyka i łatwe do cofnięcia, więc powinny korzystać z szybkiej, ustandaryzowanej pętli. Długa kontrola jest właściwa dla zmian trudnych do odwrócenia.
:::


## Co trzeba wiedzieć

### Etapy cyklu życia wynikają z wartości, nie z dat projektu

Cykl życia produktu i usługi obejmuje okres od rozpoznania potrzeby, przez projektowanie, budowę lub pozyskanie, przekazanie do eksploatacji, działanie, dostarczanie i wsparcie, aż po doskonalenie i wycofanie. W praktyce etapy mogą się nakładać, ponieważ informacje zwrotne z eksploatacji mogą uruchomić przeprojektowanie, gdy usługa nadal działa. Decyzje zakupowe, kadrowe i zarządcze różnią się zależnie od etapu, więc błędne jego rozpoznanie prowadzi do niewłaściwych zatwierdzeń i miar. Stabilna usługa potrzebuje miar operacyjnych, a nowa oferta dowodów z rozpoznania i projektowania.

Przed oceną pilności umieść scenariusz w cyklu życia. Prośba o wycofanie zduplikowanego kanału alertów wymaga innego rodzaju decyzji niż prośba o zbadanie popytu na nowy kanał.

### Iteracje odbywają się wewnątrz cyklu życia

Iteracja oznacza powtarzanie pracy etapowej w krótkich cyklach z wykorzystaniem informacji zwrotnych, zamiast jednorazowego przechodzenia przez długi ciąg etapów. Po uzyskaniu danych z eksploatacji można wrócić do rozpoznania. Projekt można dostroić po wnioskach z przekazania. Prace budowlane można prowadzić przyrostowo, tak by klienci wcześniej testowali rozwiązanie. Iteracje nie usuwają etapów. Powtarzają je w skali dostosowanej do ryzyka i szybkości napływu informacji. Cotygodniowe wydania rozkładu wymagają szybkich cykli wewnętrznych w ramach stabilnej eksploatacji.

Wybierz iteracje, gdy informacja zwrotna napływa często, a zmiany można łatwo cofnąć. Pełniejsze zapewnienie jakości wybierz wtedy, gdy ryzyko, regulacje lub koszt odwrócenia zmiany są wysokie. Odpowiedzi egzaminacyjne sprawdzają dopasowanie osądu do sytuacji.

### Odpowiedzialność za cykl życia trwa po zakończeniu projektu

Projekty się kończą, produkty i usługi trwają. Cykl życia wymaga właściciela, który zachowuje odpowiedzialność niezależnie od granic projektów: za jakość wyników, doświadczenie odbiorców, wyniki dostawców i termin wycofania. Bez tej ciągłości każdy projekt optymalizuje własny rezultat, a nikt nie odpowiada za starzejącą się usługę, narastające obejścia ani decyzję o jej wycofaniu. Myślenie cyklem życia przypisuje długofalową odpowiedzialność konkretnej roli, nawet jeśli dostarczanie organizowane jest jako szereg projektów tymczasowych.

Zapytaj, kto odpowiada za ofertę po zamknięciu projektu. Brak właściciela to problem, któremu ma zapobiegać koncepcja cyklu życia.

### Cykl życia zapobiega usługom bez właściciela

Usługi bez właściciela powstają, gdy zespoły budujące rozwiązanie rozchodzą się po jego uruchomieniu, a operatorzy przejmują nieudokumentowane decyzje. Zarządzanie cyklem życia utrzymuje właściciela, miary i kryteria wycofania przypisane do oferty na wszystkich etapach. Ciągłe doskonalenie zasila każdy etap, a ład organizacyjny nadzoruje przejścia, na których gwałtownie rosną koszt i ryzyko. Należy tu również uwzględniać zrównoważony rozwój: wycofanie zduplikowanych kanałów jednocześnie zmniejsza koszt dostawców i dezorientację użytkowników.

Sprawdź, który etap obejmuje bieżącą decyzję i który rekord dowodzi, że oferta jest w nim właściwie umiejscowiona. Brak dowodów dotyczących etapu zwykle oznacza problem z odpowiedzialnością, a nie z nakładem pracy.


## Jak to działa w praktyce

Umieść usługę informacji pasażerskiej w cyklu życia i określ zasady iteracji dla cotygodniowych zmian rozkładu.

1. Umieść każdą bieżącą funkcję na etapie rozpoznania, projektowania, pozyskania lub budowy, przekazania, eksploatacji, dostarczania i wsparcia albo wycofania.
2. Oznacz funkcje bez właścicieli lub miar jako ryzyka cyklu życia w rejestrze.
3. Zdefiniuj cotygodniową pętlę iteracji: kontrola danych rozkładu, małe wydanie, informacja dla użytkowników, obserwacja incydentów.
4. Zdefiniuj wolniejszą pętlę dla zmian dotyczących dostępności i zakupów, które wymagają pełniejszego zapewnienia jakości.
5. Określ kryteria wycofania zduplikowanych kanałów alertów, uwzględniając terminy powiadomienia odbiorców.
6. Opublikuj mapę cyklu życia w rekordzie usługi i przeglądaj ją podczas każdego kwartalnego planowania.

```text
zapis zarządzania cyklem życia platformy transportowej:
- Właściciel usługi: właściciel usługi informacji pasażerskiej (odpowiedzialność obejmuje wielu dostawców)
- Szybka pętla (co tydzień): dane rozkładu -> automatyczne sprawdzenie schematu/wycofania -> przejście -> produkcja
- Pętla z bramką (duża zmiana): zmiany umowy dostępności/dostawcy -> rozpoznanie/projekt -> pełna bramka gotowości
- Pętla informacji zwrotnej: tematy wsparcia + dzienniki pominiętych alertów przeglądane co dwa tygodnie jako dane wejściowe do backlogu projektu
- Wycofanie: duplikatny kanał alertów SMS zaplanowano do wyłączenia w Q3 po powiadomieniu użytkowników
```

Mapa kończy z nawykiem rozpoczynania wszystkiego od nowa. Cotygodniowa zmiana staje się planowaną iteracją w ramach eksploatacji, a nie kwartalnym kryzysem. Wolniejsze decyzje zachowują własną ścieżkę zapewnienia jakości. Odpowiedzialność za etapy przetrwa zmianę dostawców, ponieważ historia oferty znajduje się w rekordzie, a nie w pamięci poszczególnych osób.

| Etap cyklu życia | Typowa decyzja | Wymagane dowody |
|---|---|---|
| Rozpoznanie i projektowanie | Kształt problemu i rozwiązania | Dowody popytu i wykonalności |
| Pozyskanie i budowa | Wytwarzać, kupować czy współpracować | Koszt, ryzyko i testy przydatności |
| Przekazanie | Wdrożenie do użycia na żywo | Gotowość i plan wycofania |
| Eksploatacja i wsparcie | Prowadzenie i doskonalenie | Miary wyniku i doświadczenia |

:::warning Typowe błędne wyobrażenia o cyklu życia
- **Traktowanie cyklu życia jak jednokierunkowego wodospadu**: dowody z bieżącej eksploatacji regularnie wracają do rozpoznania, projektu i budowy.
- **Nadawanie każdej zmianie jednego stałego tempa**: zmiany regulacyjne o dużym ryzyku wymagają pełniejszego zapewnienia niż rutynowe, odwracalne aktualizacje.
- **Kończenie odpowiedzialności po zamknięciu projektu wdrożeniowego**: usługi bez właściciela gromadzą ukryte koszty wsparcia i nie są prawidłowo wycofywane.
- **Pomijanie wycofania**: utrzymywanie równoległych kanałów alertów SMS marnuje budżet dostawcy i dezorientuje pasażerów.
:::


```oca-walkthrough
{
  "id": "itil-l-3-1-lifecycle-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Product and Service Lifecycle",
  "title": "Iteracyjne etapy cyklu życia produktu i usługi",
  "caption": "Etapy nakładają się i powtarzają pod wpływem informacji zwrotnej z eksploatacji i ryzyka; nie biegną raz po sztywnej linii prostej.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    {
      "id": "disc",
      "role": "Etap 1",
      "label": "Rozpoznaj i zaprojektuj"
    },
    {
      "id": "build",
      "role": "Etap 2",
      "label": "Pozyskaj i zbuduj"
    },
    {
      "id": "trans",
      "role": "Etap 3",
      "label": "Przejście"
    },
    {
      "id": "ops",
      "role": "Etap 4",
      "label": "Eksploatuj, dostarczaj i wspieraj"
    },
    {
      "id": "ret",
      "role": "Etap 5",
      "label": "Doskonal lub wycofaj"
    }
  ],
  "edges": [
    {
      "from": "disc",
      "to": "build",
      "label": "zatwierdzony zakres"
    },
    {
      "from": "build",
      "to": "trans",
      "label": "wydanie gotowe do eksploatacji"
    },
    {
      "from": "trans",
      "to": "ops",
      "label": "bramka gotowości"
    },
    {
      "from": "ops",
      "to": "ret",
      "label": "dowody z eksploatacji"
    }
  ],
  "steps": [
    {
      "label": "1. Rozpoznaj rzeczywisty popyt i określ ograniczenia",
      "note": "Zanim zatwierdzisz wydatki na inżynierię lub zakupy, zweryfikuj popyt pasażerów, przepisy o dostępności i zakres finansowania.",
      "activeNodes": [
        "disc"
      ],
      "states": {
        "disc": "Popyt i projekt określone"
      },
      "badge": "Miary niewłaściwego etapu prowadzą do błędnych akceptacji"
    },
    {
      "label": "2. Pozyskaj lub zbuduj przyrosty gotowe do eksploatacji",
      "note": "Aktualizuj dane rozkładowe lub pozyskuj moduły partnerów z monitoringiem, runbookami i kryteriami wycofania od pierwszego dnia.",
      "activeNodes": [
        "disc",
        "build"
      ],
      "activeEdge": "disc->build",
      "states": {
        "build": "Przyrost zbudowany"
      },
      "badge": "Projekty się kończą, odpowiedzialność za cykl życia trwa"
    },
    {
      "label": "3. Bezpiecznie przeprowadź usługę do eksploatacji",
      "note": "Dopasuj poziom zapewnienia do ryzyka: szybkie automatyczne kontrole dla odwracalnych cotygodniowych aktualizacji rozkładu, dokładniejsze bramki gotowości dla dużych zmian dostępności lub umów.",
      "activeNodes": [
        "build",
        "trans",
        "ops"
      ],
      "activeEdge": "trans->ops",
      "states": {
        "trans": "Bramka zaliczona",
        "ops": "Usługa działa"
      },
      "badge": "Tempo iteracji odpowiada odwracalności i ryzyku"
    },
    {
      "label": "4. Wykorzystaj informacje z eksploatacji do iteracji lub wycofania zduplikowanych kanałów",
      "note": "Dowody operacyjne wracają do Rozpoznaj/Zaprojektuj, by wspierać doskonalenie, albo uruchamiają zaplanowane wycofanie nakładających się starszych kanałów alertów.",
      "activeNodes": [
        "ops",
        "ret"
      ],
      "activeEdge": "ops->ret",
      "states": {
        "ret": "Iteruj lub wycofaj"
      },
      "badge": "Wycofanie zbędnych kanałów ogranicza koszty i dezorientację użytkowników"
    }
  ]
}
```

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-3.1
- Przed wyborem miar lub akceptacji umieść scenariusz na właściwym etapie **cyklu życia produktu i usługi**: rozpoznanie, projekt, pozyskanie/budowa, przejście, eksploatacja/dostawa/wsparcie, doskonalenie/wycofanie.
- Rozumiej **iteracyjny postęp**: etapy powtarzają się w pętlach informacji zwrotnej dopasowanych do **ryzyka, szybkości informacji zwrotnej i kosztu odwrócenia**.
- Utrzymuj **wskazanego właściciela cyklu życia** i jawne **kryteria wycofania** długo po zamknięciu początkowych projektów budowy.
:::

## Podsumowanie

- **Etapy cyklu życia wynikają z wartości, nie z dat projektu**: Cykl życia produktu i usługi obejmuje okres od rozpoznania potrzeby przez projektowanie, budowę lub pozyskanie, przekazanie, eksploatację, dostarczanie i wsparcie, aż po doskonalenie i wycofanie.
- **Iteracje odbywają się wewnątrz cyklu życia**: Oznaczają powtarzanie pracy etapowej w krótkich cyklach z wykorzystaniem informacji zwrotnych.
- **Odpowiedzialność za cykl życia trwa po zakończeniu projektu**: Projekty się kończą, produkty i usługi trwają.
- **Cykl życia zapobiega usługom bez właściciela**: Powstają, gdy zespoły budujące rozwiązanie rozchodzą się po uruchomieniu, a operatorzy przejmują nieudokumentowane decyzje.
