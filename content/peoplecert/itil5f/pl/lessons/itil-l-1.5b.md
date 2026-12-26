---
id: itil-l-1.5b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: pl
title: "Klienci, użytkownicy, sponsorzy i partnerzy"
summary: "Rozróżnij klienta, użytkownika, sponsora i partnera przy podejmowaniu decyzji dotyczących relacji usługowych."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Spór o zasoby obliczeniowe na uczelni
Uczelnia prowadzi usługę obliczeń wysokiej wydajności używaną codziennie przez doktorantów, finansowaną z budżetów wydziałów, sponsorowaną przez zastępcę rektora i współprowadzoną z zewnętrznym partnerem chmurowym. Aby ograniczyć wydatki kwartalne, kierownictwo z dnia na dzień zmniejsza limity przestrzeni. Sponsor chwali oszczędność, doktoranci tracą aktywne zadania symulacyjne i kupują niezatwierdzoną prywatną przestrzeń chmurową, a partner chmurowy zgłasza naruszenie klauzuli minimalnego zobowiązania. Przed podjęciem kompromisu dotyczącego usługi trzeba oddzielić głosy **klienta**, **użytkownika**, **sponsora** i **partnera**.
:::




:::predict Przed sprawdzeniem: Dysponent budżetu wydziału, czyli klient, usuwa wieczorny czat wsparcia bez konsultacji z doktorantami, czyli użytkownikami pracującymi nocą na klastrze. Po dwóch miesiącach badacze kupują nieautoryzowaną moc obliczeniową z kart laboratoryjnych. Jaki błąd popełniono?
Decyzja budżetowa przeważyła nad doświadczeniem użytkownika bez jawnej oceny kompromisu ani planu ograniczenia skutków. Klient ma uprawnienia budżetowe, lecz pominięcie rzeczywistych zadań użytkowników prowadzi do obejść, które osłabiają kontrolę kosztów i ład.
:::


## Co trzeba wiedzieć

### Klient, użytkownik i sponsor pełnią różne role

Użytkownik bezpośrednio korzysta z usługi i doświadcza jej jakości podczas wykonywania zadań. Klient to organizacja lub grupa wybierająca i finansująca usługę oraz oceniająca jej wartość w kontekście budżetu. Sponsor wspiera inwestycję i ponosi odpowiedzialność organizacyjną za decyzję o jej podjęciu. W małej organizacji jedna osoba może pełnić wszystkie trzy role, ale w dużych role te są rozdzielone, a scenariusze egzaminacyjne celowo to wykorzystują.

Zapytaj, czyj osąd opisuje scenariusz. Skarga użytkownika na szybkość i obawa klienta o całkowity koszt mogą być jednocześnie uzasadnione, choć wymagają innych działań.

### Partnerzy i dostawcy zewnętrzni działają na różnych warunkach

Dostawca zewnętrzny zapewnia dobra lub usługi na podstawie umowy określającej świadczenia. Partner współpracuje bliżej na rzecz wspólnego wyniku, często prowadząc wspólne planowanie i dzieląc ryzyko. Rozróżnienie wpływa na eskalację, przejrzystość i uprawnienia do zmian. Traktowanie partnera jak odległego dostawcy ogranicza wspólne rozwiązywanie problemów, a traktowanie dostawcy jak partnera może tworzyć zobowiązania, na które nie ma finansowania.

Szukaj w scenariuszu wskazówek w treści umowy. Określone świadczenia i kary sygnalizują warunki dla dostawcy zewnętrznego. Wspólne cele i planowanie oznaczają relację partnerską. Właściwe działanie wynika z faktycznego typu relacji.

### Nacisk na role zmienia się w cyklu życia

Te same osoby mogą pełnić role sponsora, klienta i użytkownika, lecz ich znaczenie zmienia się w czasie. Na etapie inwestycji dominują sponsor i klient, podejmujący decyzje o finansowaniu i wymaganiach. Podczas eksploatacji największy wpływ mają użytkownicy poprzez doświadczenie, adopcję i informację zwrotną. Partnerzy i dostawcy zewnętrzni przez cały czas pozostają w określonych pozycjach umownych. Zarządzanie relacją dostosowuje fora i miary do aktualnych potrzeb zamiast traktować relację jako niezmienną od dnia podpisania.

Dopasuj dominującą rolę do etapu cyklu życia. Kwestie finansowania należą do sponsorów, a codzienna wartość jest widoczna dla użytkowników.

### Wpływ na zakup to nie doświadczenie z użytkowania

Sponsorzy i klienci wpływają na popyt, finansowanie i kryteria akceptacji. Użytkownicy współtworzą wartość przez codzienną praktykę i informację zwrotną. Decyzja zadowalająca sponsora, ale utrudniająca zadania użytkownikom, ujawni się później poprzez obejścia, ukryte zakupy lub niską adopcję. Zarządzanie relacją zbiera więc dowody z obu poziomów i jawnie rozstrzyga kompromisy, gdy są sprzeczne, zamiast pozwalać, by sam najgłośniejszy płatnik decydował o doświadczeniu.

Gdy zadowolenie sponsora i doświadczenie użytkowników są sprzeczne, szukaj odpowiedzi, która pokazuje oba zestawy miar i przypisuje kompromis odpowiedzialnemu właścicielowi. Ciche pomijanie opinii użytkowników prowadzi do problemów z adopcją.

Weryfikacja wymaga nowej obserwacji, a nie przypomnienia sobie właśnie wykonanej zmiany. Otwórz ponownie rekord zgłoszenia dotyczącego interesariuszy usługi obliczeniowej dla badań i porównaj w tych samych polach wartość przed zmianą, wykonaną czynność i wartość po zmianie. Sprawdź trwałość rezultatu, a nie tylko natychmiastowy efekt: ustawienie zapisane w niewłaściwym miejscu, rola przyznana złej grupie lub dokument podłączony do błędnego rekordu usługi mogą przejść pobieżną kontrolę, ale zawiodą podczas audytu albo incydentu. Sprawdź powiązane rekordy. Po zmianie rekordu dostawcy potwierdź, że rekord konsumenta usługi nadal wskazuje aktywną umowę. Po zmianie mapy strumienia wartości upewnij się, że właściciel i aktualna liczba kroków zgadzają się z tablicą zespołu. Po aktualizacji przewodnika praktyki sprawdź, czy lokalna procedura odwołuje się do nowej wersji, a nie do pobranej kopii, za którą nikt już nie odpowiada. Zapisz dokładne źródło, datę i pole potwierdzające sukces, aby kolejna osoba mogła powtórzyć kontrolę bez proszenia cię o ponowne logowanie. Dzięki temu wiarygodnie brzmiąca odpowiedź staje się dowodem, a dowody rozstrzygają pytania, gdy dwie odpowiedzi wydają się pomocne, ale tylko jedna odpowiada wskazanemu celowi, zakresowi i ograniczeniom.

## Jak to działa w praktyce

Przygotuj zapis decyzji interesariuszy dotyczącej zmiany limitu przestrzeni, tak aby każda rola wypowiadała się we własnym zakresie.

1. Zapisz wpływ na użytkowników w kategoriach zadań, wskazując dotknięte grupy i zachowania omijające proces.
2. Zapisz wpływ na koszty klienta i uzasadnienie sponsora w kategoriach budżetowych.
3. Wskaż klauzulę partnera dotyczącą zmiany oraz wymagane zgody lub powiadomienia.
4. Przypisz decyzję o kompromisie wskazanemu właścicielowi usługi i zapewnij sponsorowi wgląd.
5. Przed datą zmiany wybierz sposób ograniczenia wpływu na użytkowników, zanim skargi osiągną szczyt.
6. Opublikuj zapis, aby późniejsze przeglądy pokazały, która ocena danej roli wpłynęła na decyzję.

```text
Zapis kompromisu interesariuszy (zmiana limitu przestrzeni badawczej):
- Użytkownicy (doktoranci): przerwane aktywne zadania -> potrzebna ścieżka migracji archiwum w ciągu 30 dni
- Klient (wydziały):      potrzebne przewidywalne poziomy refakturowania przestrzeni dla laboratoriów
- Sponsor (zastępca rektora): wymaga redukcji kwartalnych kosztów przestrzeni o 12%
- Partner (dostawca chmury): klauzula minimalnego zobowiązania wymaga powiadomienia 45 dni przed obniżeniem poziomu
- Właściciel odpowiedzialny: właściciel usługi badawczej koordynuje etapowe wdrożenie bez utraty zadań
```

Zapis zapobiega mieszaniu ról podczas napiętego przeglądu. Zadowolenie sponsora jest prawdziwym dowodem, ale nie unieważnia porażki użytkowników przy wykonywaniu zadań. Warunki partnera sprawdza się, zanim zobowiązania staną się nieodwracalne. Odpowiedzialny właściciel może jawnie rozstrzygnąć kompromis i sfinansować ograniczenie skutków, póki użytkownicy ufają usłudze.

| Rola | Według czego ocenia | Typowe uprawnienie decyzyjne |
|---|---|---|
| Użytkownik | Wykonanie zadań i doświadczenie | Zgłasza, przyjmuje usługę, stosuje obejścia |
| Klient | Wartość wyniku względem kosztu | Wybiera i finansuje usługę |
| Sponsor | Dopasowanie strategiczne i odpowiedzialność | Wspiera inwestycję |
| Partner | Warunki wspólnego wyniku | Udziela zgody zgodnie z warunkami partnerstwa |

:::warning Pułapki mieszania ról w decyzjach zarządczych
- **Pozwalanie płatnikowi mówić w imieniu codziennych użytkowników**: zgoda kierownictwa lub budżetu nie dowodzi, że zadania użytkowników nadal się udają.
- **Pozwalanie użytkownikom samodzielnie zobowiązywać budżet instytucji**: frustracja użytkownika jest ważnym dowodem, ale za finansowanie odpowiada klient i sponsor.
- **Ignorowanie wiążących klauzul partnera**: współpraca nadal podlega umownym zasadom powiadamiania, pojemności i zgody, które trzeba sprawdzić przed ogłoszeniem terminów.
- **Łączenie sponsora z właścicielem usługi**: sponsor wspiera finansowanie, a właściciel usługi zarządza ryzykiem operacyjnym i kompromisami.
:::

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne interesariuszy dla celu itil-1.5
- Odróżniaj **użytkownika** (korzysta codziennie), **klienta** (określa wymagania i płaci) oraz **sponsora** (zatwierdza budżet i wspiera inwestycję strategiczną).
- Oddzielaj **dostawcę** (realizuje określone świadczenia umowne) od **partnera** (wspólne planowanie i współodpowiedzialność za wynik).
- Gdy cele kosztowe sponsora kolidują z doświadczeniem użytkownika, wybierz odpowiedź ujawniającą oba rodzaje dowodów, sprawdzającą klauzule partnera i przypisującą kompromis oraz działania łagodzące odpowiedzialnemu właścicielowi.
:::

## Podsumowanie

- **Zapis interesariuszy usługi obliczeniowej dla badań**: Zacznij od wskazanego wyniku, wskaż właściciela i sprawdź rekord potwierdzający rezultat.
- **Klient, użytkownik i sponsor pełnią różne role**: Użytkownik bezpośrednio korzysta z usługi i doświadcza jej jakości podczas wykonywania zadań.
- **Partnerzy i dostawcy zewnętrzni działają na różnych warunkach**: Dostawca zewnętrzny zapewnia dobra lub usługi na podstawie umowy z określonymi świadczeniami.
- **Nacisk na role zmienia się w cyklu życia**: Te same osoby mogą pełnić role sponsora, klienta i użytkownika, lecz ich znaczenie zmienia się w czasie.
- **Wpływ na zakup to nie doświadczenie z użytkowania**: Sponsorzy i klienci wpływają na popyt, finansowanie i kryteria akceptacji.
- Zamknij zgłoszenie dopiero, gdy nowa kontrola potwierdzi cel, a dowód zostanie zapisany w rekordzie.
