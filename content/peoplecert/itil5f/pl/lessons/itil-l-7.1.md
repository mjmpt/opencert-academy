---
id: itil-l-7.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.1]
lang: pl
title: "ITIL i DevOps"
summary: "Wyjaśnij, jak ITIL i DevOps wzajemnie się uzupełniają w całym cyklu życia produktu i usługi."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Impas między potokiem wydań a radą zmian
Zespół inżynierii produktu cyfrowego buduje i testuje oprogramowanie kilka razy dziennie przez zautomatyzowane potoki CI/CD, ale wydania czekają bezczynnie trzy tygodnie na comiesięczny ręczny podpis Change Advisory Board (CAB). Operacje sprzeciwiają się szybszym wdrożeniom, bo inżynieria wysyła wydania bez pulpitów monitoringu, runbooków wsparcia ani przetestowanych planów wycofania. Impas można zakończyć, uznając, że **ITIL i DevOps wzajemnie się uzupełniają** w jednym wspólnym cyklu życia produktu i usługi.
:::




:::predict Przed sprawdzeniem: Zespół automatyzuje ciągłe wdrażanie do 20 publikacji tygodniowo, ale awarie zakupów klientów się podwajają, bo pominięto budżety błędów i pulpity monitorowania. Której części partnerstwa DevOps i ITIL zabrakło?
**Ładu usługi ITIL i celów niezawodności.** SLO, budżety błędów, standardy operacyjności i informacja zwrotna z zarządzania problemami definiują progi, które pipeline musi potwierdzić. Automatyzacja przyspiesza powtarzalną budowę i wdrożenie, ale sama nie określa akceptowalnego ryzyka.
:::


## Co musisz wiedzieć

### Jeden cykl życia, uzupełniające się mocne strony

ITIL i DevOps uzupełniają się, gdy są stosowane w ramach jednego cyklu życia produktu i usługi. DevOps wnosi szybkie informacje zwrotne, zautomatyzowane potoki kompilacji i testów, infrastrukturę jako kod oraz silne poczucie odpowiedzialności zespołu produktowego za wyniki. ITIL wnosi cele usługi, nadzór, dyscyplinę w zakresie dostawców i ryzyka oraz uporządkowane praktyki dotyczące incydentów, problemów, zmian i ciągłego doskonalenia. Żadne z tych podejść nie zastępuje drugiego. DevOps bez dyscypliny usługowej szybko dostarcza rozwiązania, które tworzą dług techniczny w operacjach. ITIL bez informacji zwrotnych z DevOps nadzoruje powolny potok, który uczy się zbyt późno.

Wybieraj uzupełnianie się zamiast zastępowania. Opcje egzaminacyjne, które wymuszają wybór między ITIL a DevOps, zwykle opisują pułapkę, a nie prawidłową odpowiedź.

### Gdzie praktyki łączą się ze sobą

Praktyki ITIL łączą się z rutynowymi działaniami DevOps w konkretnych punktach. Zarządzanie zmianami korzysta z dowodów z potoku, takich jak zautomatyzowane testy, wzajemny przegląd i historia wdrożeń, zamiast zbierać podpisy. Zarządzanie incydentami przekazuje do rejestru prac produktowych dane o przyczynach awarii, a zarządzanie problemami przekształca powtarzające się incydenty w poprawki inżynieryjne. Cele poziomu usługi wyznaczają cele niezawodności, które potoki sprawdzają w testach. Przeglądy ciągłego doskonalenia łączą wskaźniki dostarczania z wynikami usługi, aby poprawiać jednocześnie szybkość i stabilność, zamiast poświęcać jedno na rzecz drugiego.

W scenariuszu wskaż punkt połączenia: dowody z potoku przekazywane do decyzji o zmianie, dane o incydentach przekazywane do rejestru prac albo cele usługi uwzględniane w testach potoku.

### Wspólna odpowiedzialność zamiast barier przy przekazywaniu pracy

Odpowiedzialność w stylu DevOps oznacza, że zespoły produktowe biorą usługi do eksploatacji, zapewniając monitoring, instrukcje operacyjne i gotowość do wsparcia. Odpowiedzialność za usługę w ITIL oznacza, że wyznaczony właściciel śledzi wyniki, doświadczenia i ciągłe doskonalenie w różnych zespołach i u różnych dostawców. Takie połączenie usuwa barierę, przez którą programiści ogłaszają zakończenie pracy, a operacje dziedziczą niespodziewane problemy. Dyżury, bezobwiniające przeglądy i wspólnie ustalone cele usługi urzeczywistniają wspólny model. Nadzór zapewnia wtedy osiąganie wyników i kontrolę ryzyka, nie odtwarzając bariery w postaci dokumentacji.

Wybieraj opcje zakładające wspólną odpowiedzialność, wspólne cele i pętle informacji zwrotnych. Odrzucaj modele przekazywania pracy, w których każda strona optymalizuje wyłącznie swój etap.

### Automatyzacja służy nadzorowanym wynikom

Automatyzacja potoku doskonale sprawdza się przy powtarzalnych czynnościach: kompilacji, testowaniu, wdrażaniu i wycofywaniu zmian. Nadzór ITIL określa, jakie wyniki automatyzacja ma potwierdzić przed wydaniem oraz które ryzyka wymagają ludzkiej oceny. Zautomatyzowane dowody pozwalają zarządzaniu zmianami działać w tempie potoku przy zachowaniu jakości audytowej. Praktyki niezawodności, takie jak budżety błędów, przekładają cele usługi na decyzje o wydaniu. To połączenie działa, gdy automatyzacja dostarcza dowody, a nadzór określa progi, zamiast gdy każda ze stron przypisuje sobie całość zadania.

Każde twierdzenie o automatyzacji powiąż z nadzorowanym wynikiem, który ona potwierdza. Szybkość poparta dowodami to wzorzec uzupełniania się tych podejść.

Weryfikacja wymaga nowej obserwacji, a nie pamięci o właśnie wprowadzonej zmianie. Otwórz ponownie rekord zgłoszenia dotyczącego opóźnienia wydania w zespole programistycznym i porównaj w tych samych polach wartości przed zmianą, wykonaną czynność i wartości po zmianie. Sprawdź również trwałość rozwiązania, a nie tylko natychmiastowy wynik: ustawienie zapisane w niewłaściwym miejscu, rola przyznana niewłaściwej grupie lub dokument połączony z niewłaściwym rekordem usługi przejdą pobieżną kontrolę, ale zawiodą podczas kolejnego audytu lub incydentu. Sprawdź też powiązane rekordy. Jeśli zmienił się rekord dostawcy, potwierdź, że rekord konsumenta usługi nadal wskazuje aktywną umowę. Jeśli zmieniła się mapa strumienia wartości, potwierdź, że właściciel i aktualna liczba kroków nadal odpowiadają tablicy zespołu. Jeśli zaktualizowano przewodnik po praktykach, potwierdź, że lokalna procedura wskazuje nową wersję, a nie pobraną kopię, za którą nikt już nie odpowiada. Zapisz dokładne źródło, z którego skorzystano, datę oraz pole potwierdzające powodzenie, aby osoba kontrolująca mogła powtórzyć sprawdzenie bez ponownego proszenia Cię o zalogowanie. Ten nawyk zamienia wiarygodnie brzmiącą odpowiedź w dowód, a dowody są tym, co premiują opcje egzaminacyjne, gdy dwa wybory wydają się pomocne, ale tylko jeden odpowiada określonemu celowi, zakresowi i ograniczeniu.

## Jak to działa w praktyce

Połącz potok DevOps z praktykami ITIL dla jednej usługi cyfrowej.

1. Z właścicielem usługi określ cele usługi i budżety błędów, zanim rozpoczną się prace nad potokiem.
2. Włączaj dowody z potoku, takie jak testy, przeglądy i historia wdrożeń, do decyzji podejmowanych w ramach zarządzania zmianami.
3. Przekazuj informacje o incydentach i powtarzających się awariach do rejestru prac produktowych wraz z danymi o ich przyczynach.
4. Uwzględnij monitoring, instrukcje operacyjne i testy wycofania w kryteriach ukończenia każdego wydania.
5. Omawiaj wskaźniki dostarczania wraz z wynikami usługi podczas jednego forum ciągłego doskonalenia.
6. Wyznacz właściciela usługi odpowiedzialnego za wyniki w obszarach budowania, eksploatacji i współpracy z dostawcami.

```text
uzgodnienie wydania łączące DevOps i ITIL:
- Cel usługi:   SLO płatności 99.9% + miesięczny budżet błędów określony przez właściciela usługi
- Dowód potoku: testy automatyczne + skan bezpieczeństwa + przegląd współpracownika + sprawdzone wycofanie
- Zasada zmian: standardowy poziom autoryzuje się automatycznie po przejściu potoku i budżecie błędów > 20%
- Pętla zwrotna: incydenty P1/P2 i rekordy problemów automatycznie łączą się z backlogiem następnego sprintu
```

Przyjrzyj się ponownie temu wzorcowi: DevOps zapewnia szybkie informacje zwrotne poparte dowodami w całym cyklu życia. ITIL zapewnia cele, nadzór i praktyki, które przekształcają te informacje w wiarygodne wyniki usługi. W scenariuszach liczą się punkty połączenia: dowody przekazywane do decyzji o zmianie, awarie do rejestru prac, cele do testów. Scenariusze piętnują bariery przy przekazywaniu pracy i rywalizację procesów, ponieważ oba te zjawiska spowalniają uczenie się, podczas gdy konsumenci odczuwają opóźnienie.

| Zdolność | Wkład DevOps | Wkład ITIL |
|---|---|---|
| Decyzje o wydaniu | Zautomatyzowane testy i dowody wdrożenia | Poziomy ryzyka i nadzór nad zmianami |
| Niezawodność | Obserwowalność i szybkie wycofanie zmian | Cele usługi i budżety błędów |
| Pętle uczenia się | Bezobwiniające przeglądy i szybkie informacje zwrotne | Zarządzanie problemami i ciągłe doskonalenie |

:::warning Typowe antywzorce ITIL i DevOps
- **Traktowanie ITIL i DevOps jako wzajemnie wykluczających się**: żadne nie zastępuje drugiego; obie metody wzmacniają jeden cykl życia.
- **Wymaganie comiesięcznego ręcznego podpisu dla automatycznych wdrożeń o niskim ryzyku**: zamiast tego używaj dowodów z potoku do autoryzacji według poziomu ryzyka.
- **Mierzenie wyłącznie liczby wdrożeń**: wysoka częstotliwość wydań bez miar wyniku konsumenta i stabilności mierzy ruch, a nie wartość.
- **Pozostawianie powtarzających się incydentów w kolejce service desk**: bezpośrednio łącz zarządzanie problemami z backlogami inżynierii produktu.
:::

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-7.1
- Zawsze wybieraj **komplementarność** (wspólne działanie ITIL i DevOps w jednym cyklu życia), a nie zastępowanie jednego drugim.
- Rozpoznawaj konkretne powiązania: **dowody potoku CI/CD zasilają zarządzanie zmianami**, **SLO/budżety błędów sterują wydaniami**, a dane incydentów/problemów trafiają do backlogów produktu.
- Preferuj **wspólną odpowiedzialność** z wbudowaną operacyjnością (monitoring, runbooki, wycofanie) zamiast murów przekazania między budową a eksploatacją.
:::

## Podsumowanie

- Opóźnienie wydania w zespole programistycznym: zacznij od określonego wyniku, wskaż właściciela i sprawdź rekord potwierdzający rezultat.
- **Jeden cykl życia, uzupełniające się mocne strony**: ITIL i DevOps uzupełniają się, gdy są stosowane w ramach jednego cyklu życia produktu i usługi.
- **Gdzie praktyki łączą się ze sobą**: Praktyki ITIL łączą się z rutynowymi działaniami DevOps w konkretnych punktach.
- **Wspólna odpowiedzialność zamiast barier przy przekazywaniu pracy**: Odpowiedzialność w stylu DevOps oznacza, że zespoły produktowe biorą usługi do eksploatacji, zapewniając monitoring, instrukcje operacyjne i gotowość do wsparcia.
- **Automatyzacja służy nadzorowanym wynikom**: Automatyzacja potoku doskonale sprawdza się przy powtarzalnych czynnościach: kompilacji, testowaniu, wdrażaniu i wycofywaniu zmian.
- Zamknij zgłoszenie dopiero wtedy, gdy nowe sprawdzenie potwierdza cel, a dowód został zapisany w rekordzie.
