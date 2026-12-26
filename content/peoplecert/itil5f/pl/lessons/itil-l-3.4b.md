---
id: itil-l-3.4b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: pl
title: "Działania związane z eksploatacją, dostarczaniem i wsparciem"
summary: "Wyjaśnij eksploatację, dostarczanie i wspieranie usług po ich przekazaniu."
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

:::brief Przegląd usługi wodociągowej w tygodniu burzowym
Regionalny zakład wodociągowy obsługuje alerty wycieków, powiadomienia SMS dla mieszkańców i wysyłanie ekip naprawczych na jednej platformie cyfrowej. Podczas tygodnia silnych burz ruch alertów potraja się. Serwery platformy utrzymują dostępność 99.98%, ale dwie nieskoordynowane kolejki wysyłkowe kierują do ekip terenowych zduplikowane naprawy, a niejasne szablony SMS wywołują falę ponownych telefonów od mieszkańców. Wyjaśnienie, dlaczego „zielony pulpit serwera 100%” współistniał ze złością klientów, wymaga rozdzielenia działań **Eksploatuj**, **Dostarczaj** i **Wspieraj**.
:::




:::predict Przed sprawdzeniem: Podczas zimowej awarii zespół przywraca bazę danych w 20 minut, lecz mieszkańcy przez dwie godziny nie dostają informacji i przeciążają infolinię. Które dwie czynności na żywej usłudze rozeszły się?
**Działanie operacyjne** szybko przywróciło komponent techniczny, lecz **wsparcie i komunikacja z odbiorcami** nie pomogły osobom dotkniętym awarią. Przywracanie technologii i wspieranie użytkowników to odrębne obowiązki, które muszą działać równolegle.
:::


## Co trzeba wiedzieć

### Eksploatacja utrzymuje działanie zdolności

Eksploatacja obejmuje codzienne utrzymywanie zdolności: monitorowanie, przepustowość, niezawodność, bezpieczeństwo i rutynową administrację. Należą do niej miary dostępności, aktualizowanie oprogramowania, weryfikacja kopii zapasowych i kontrole wyników dostawców. Eksploatacja jest niezbędna i często niewidoczna, gdy działa prawidłowo. Jej miary opisują kondycję platformy. To ważne dowody, ale nie cała historia usługi.

Gdy scenariusz chwali dostępność w tygodniu słabych wyników, uznaj dostępność za dowód eksploatacji i poszukaj obok dowodów dostarczania oraz wsparcia.

### Dostarczanie zapewnia wynik odbiorcy

Dostarczanie to bieżące zapewnianie odbiorcom wyniku usługi: poprawne wysyłanie alertów, pojedyncza koordynacja zleceń, zrozumiałe wiadomości i dotrzymywanie obiecanych terminów. Miary dostarczania obejmują terminowość, dokładność i doświadczenie w warunkach zwykłych oraz szczytowych. Zduplikowane zlecenia i niejasne szablony oznaczają niepowodzenie dostarczania, nawet jeśli serwery działają bez zarzutu.

Oceniaj dostarczanie na podstawie rekordów wyników odbiorców, a nie liczby działań wewnętrznych. Jedno poprawne zlecenie dostarczone ekipie na czas jest ważniejszym dowodem niż pulpit pełen zielonych wskaźników platformy.

### Granice między eksploatacją, dostarczaniem i wsparciem

Eksploatacja utrzymuje zdolność: przepustowość, dostępność i kondycję platformy. Dostarczanie zapewnia odbiorcom wartość: udostępnienie, realizację i przekazanie wyniku. Wsparcie pomaga ludziom osiągnąć cel i odzyskać możliwość działania po awarii. Pomieszanie tych obowiązków prowadzi do typowych błędów, na przykład do optymalizacji zespołu wsparcia pod kątem obsługi zgłoszeń, gdy usterki dostarczania wciąż je powodują. Jasne granice pozwalają mierzyć to, za co odpowiada dana działalność: kondycję, otrzymanie wyniku i jakość odzyskiwania sprawności.

Klasyfikuj pracę według jej przedmiotu: działająca zdolność, wynik odbiorcy albo osoba potrzebująca pomocy. Każdy z tych obszarów ma inne miary.

### Wnioski ze wsparcia muszą trafiać do projektowania

Zespoły wsparcia jako pierwsze słyszą szczerą wersję każdej historii o usłudze. Jeśli zgłoszenia, skargi i obejścia pozostają wyłącznie w miarach wsparcia, projektowanie i budowa powtórzą te same usterki w kolejnym wydaniu. Uporządkowane ścieżki przekazywania kierują powtarzające się tematy do zarządzania problemami i pozycji zaległości produktu wraz z dowodami. Punkt wsparcia staje się wtedy czujnikiem cyklu życia, a nie miejscem gromadzenia jego usterek. Odbiorcy widzą poprawki zamiast samych wyjaśnień.

Śledź, ile tematów ze wsparcia staje się pozycjami zaległości. Organizacja wsparcia, której wnioski nigdy nie trafiają do projektowania, zamyka drogę do nauki.

### Wsparcie przywraca sprawność i udziela wskazówek

Wsparcie pomaga odbiorcom odzyskać wartość, gdy coś zawodzi lub ich dezorientuje. Obejmuje obsługę incydentów, realizację wniosków, wskazówki, obejścia i rzetelną komunikację aż do rozwiązania. Jakość wsparcia wpływa na zaufanie równie mocno jak pierwotna usterka. Jasna wiadomość podczas burzy może podtrzymać zaufanie, gdy ekipy naprawcze pracują. Dlatego szablony komunikatów są częścią gotowości wsparcia.

W scenariuszach oddziel usunięcie technicznej przyczyny od wsparcia osób, których dotyczy problem. Właściwa odpowiedź często obejmuje oba działania, w kolejności widocznej dla odbiorcy.


## Jak to działa w praktyce

Przeprowadź przegląd tygodnia burzowego dla eksploatacji, dostarczania i wsparcia, a następnie usuń przyczynę zdublowanych zleceń.

1. Potwierdź dane eksploatacyjne: dostępność, zapas przepustowości i wyniki dostawcy podczas szczytu burzy.
2. Zmierz dane dostarczania: dokładność alertów, odsetek zduplikowanych zleceń, skargi na niejasne wiadomości i realizację wizyt.
3. Przejrzyj dane wsparcia: czas oczekiwania na kontakt, jasność szablonów, aktualizacje o rozwiązaniu i ponowne kontakty.
4. Ustal, że przyczyną zduplikowanych zleceń są dwie kolejki, i przypisz jednej kolejce właściciela oraz regułę łączenia.
5. Przeredaguj szablony dla mieszkańców na warunki burzowe, podając prosty następny krok i termin.
6. Ustal progi trybu szczytowego, tak aby przed kolejną burzą równocześnie zmieniały obsadę, szablony i zasady kolejek.

```text
wyzwalacz trybu burzowego dla zakładu wodociągowego (liczba alertów > 2x bazowej):
- Eksploatuj: sprawdź pojemność automatycznego skalowania i przepustowość bramki SMS dostawcy
- Dostarczaj: wymuś jedną połączoną kolejkę wysyłkową ekip z regułą usuwania duplikatów
- Wspieraj: włącz proste szablony SMS o burzy (następny krok + ETA) + dodatkowy grafik telefoniczny
- Dowód: dokładność napraw przy pierwszej wizycie utrzymana; liczba telefonów o status spada o połowę
```

Przegląd uwzględnia eksploatację, nie pozwalając jej przesądzić o pełnej ocenie. Dowody dostarczania wskazują szkody dla odbiorców, a dowody wsparcia ujawniają szkody dla zaufania. Jednoczesna poprawa kolejek i szablonów pokazuje, dlaczego podczas szczytowych zdarzeń te trzy działania wymagają jednego kierownika dyżurnego zamiast trzech osobnych raportów.

| Działanie | Najważniejsze pytanie | Dowody z tygodnia burzowego |
|---|---|---|
| Eksploatacja | Czy zdolności działają? | Platforma pozostała dostępna |
| Dostarczanie | Czy wynik dociera do ludzi? | Zduplikowane zlecenia i pominięte wizyty |
| Wsparcie | Czy ludzie otrzymują pomoc w odzyskaniu sprawności? | Niejasne szablony i ponowne telefony |

:::warning Antywzorce bieżącej eksploatacji
- **Raportowanie dostępności serwera jako pełnego sukcesu usługi**: klienci doświadczają wykonanych wizyt i jasnych informacji, a nie zielonych wykresów CPU.
- **Uznawanie zajętości za dostawę**: wysyłanie zduplikowanych zadań ekipom zwiększa aktywność, ale pogarsza rzeczywiste wyniki.
- **Naprawianie przyczyn technicznych bez aktualizacji komunikatów wsparcia**: jasne szablony dla mieszkańców podtrzymują zaufanie, gdy ekipy są jeszcze w drodze.
- **Traktowanie wsparcia jak ślepej uliczki dla zgłoszeń**: powtarzające się incydenty i obejścia muszą zasilać zarządzanie problemami i backlog projektu.
:::

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne usługi na żywo dla celu itil-3.4
- Rozdziel **Eksploatację** (zdrowie i pojemność działającej zdolności), **Dostarczanie** (dokładne i terminowe przekazanie wyniku konsumentowi) oraz **Wsparcie** (przywracanie działania i prowadzenie ludzi przez incydenty i wnioski).
- Oceniaj **Dostarczanie** według dokładności i terminowości wyniku konsumenta, nigdy wyłącznie według wewnętrznej liczby działań lub dostępności serwera.
- Powtarzające się tematy **Wsparcia** i obejścia kieruj z powrotem do backlogów **Zarządzania problemami** oraz **Projektowania/Budowy** jako stałe dane wejściowe cyklu życia.
:::

## Podsumowanie

- **Eksploatacja utrzymuje działanie zdolności**: Obejmuje codzienne monitorowanie, przepustowość, niezawodność, bezpieczeństwo i rutynową administrację.
- **Dostarczanie zapewnia wynik odbiorcy**: Oznacza bieżące zapewnianie wyniku, na przykład poprawne alerty, pojedynczą koordynację zleceń i zrozumiałe wiadomości.
- **Granice między eksploatacją, dostarczaniem i wsparciem**: Eksploatacja utrzymuje zdolność, dostarczanie przekazuje wartość odbiorcom, a wsparcie pomaga ludziom i przywraca im sprawność.
- **Wnioski ze wsparcia muszą trafiać do projektowania**: Zespoły wsparcia jako pierwsze słyszą szczerą wersję każdej historii o usłudze.
- **Wsparcie przywraca sprawność i udziela wskazówek**: Pomaga odbiorcom odzyskać wartość, gdy coś zawodzi lub ich dezorientuje.
