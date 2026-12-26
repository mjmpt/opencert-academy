---
id: itil-l-6.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.2]
lang: pl
title: "Nadzór nad AI i zdolności organizacji"
summary: "Wyjaśnij nadzór nad AI i wykorzystaj ocenę zdolności do odpowiedzialnego rozwijania zastosowań AI w systemie wartości."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Przegląd ryzyka AI w banku regionalnym
Trzy działy regionalnego banku szybko wdrożyły asystentów AI bez wspólnego nadzoru. W ciągu dziewięćdziesięciu dni obsługa klienta wysłała bez przeglądu listy kredytowe napisane przez AI, zakupy wkleiły poufne umowy dostawców do niezatwierdzonego publicznego narzędzia, a marketing ogłosił ogromne oszczędności czasu bez śladu audytowego. Dyrektor ds. ryzyka odrzuca zarówno całkowity zakaz AI, jak i pełną swobodę, włączając **zarządzanie AI** i **ocenę zdolności AI ITIL** bezpośrednio do istniejącego systemu wartości ITIL.
:::




:::predict Przed sprawdzeniem: Dlaczego zewnętrznych dostawców modeli AI należy objąć istniejącymi praktykami zarządzania dostawcami i bezpieczeństwa informacji zamiast zakupami z kart zespołów?
Dostawcy przetwarzają dane organizacji, określają warunki dostępności i cen oraz wprowadzają obowiązki retencji i zgodności jak strategiczni dostawcy technologii. Istniejące praktyki pozwalają egzekwować umowy, granice danych i ścieżki obsługi incydentów.
:::


## Co trzeba wiedzieć

### Nadzór nad AI ukierunkowuje i kontroluje jej wykorzystanie

Nadzór nad AI to system odpowiedzialności, polityk, mechanizmów kontroli ryzyka i dowodów, który określa sposób wyboru, wdrażania i monitorowania AI w produktach i usługach. Łączy decyzje dotyczące AI z nadzorem organizacyjnym, tak aby tempo wdrażania nie wyprzedzało nadzoru, odpowiedzialności, zarządzania ryzykiem i zaufania. Poziomy nadzoru przypisują przypadki użycia do kategorii według potencjalnych szkód: tworzenie projektu wewnętrznego podsumowania wymaga łagodniejszej kontroli niż działania wpływające na klientów, pieniądze lub dokumentację podlegającą regulacjom. Nadzór nie funkcjonuje w odosobnieniu. Jest częścią istniejącego nadzoru nad usługami, zarządzania dostawcami i ciągłego doskonalenia.

Wybieraj warianty dotyczące nadzoru, które wskazują osoby odpowiedzialne, poziomy ryzyka, zasady dotyczące danych i dowody przeglądów. Odrzucaj zarówno całkowite zakazy, jak i nieograniczone zezwolenia.

### Model zdolności AI ocenia gotowość do zwiększania skali

Model zdolności AI ITIL pomaga organizacji ocenić, które elementy jej zdolności do pracy z AI są mocne, a które słabe, zanim rozszerzy ona wykorzystanie AI. Ocena dotyczy praktycznej zdolności do stosowania AI w rzeczywistych strumieniach wartości: przywództwa i odpowiedzialności, jakości danych i zasad dostępu, kontrolowanych narzędzi, kompetentnych pracowników oraz pomiaru wyników i ryzyka. Jednostki oceniają swoje obecne zdolności, wskazują najsłabszy element i poprawiają go przed szerszym wdrożeniem. Ocena zdolności przekłada rozmowy o dojrzałości na uporządkowany plan inwestycji.

Użyj pojęcia zdolności, gdy scenariusz pyta, co należy poprawić przed rozszerzeniem AI. Tempo wyznacza najsłabszy oceniony element, a nie najmocniejszy.

### Nadzór jest częścią systemu wartości

Działania związane z nadzorem nad AI są rozłożone w całym systemie wartości. Zasady przewodnie utrzymują wykorzystanie AI w zgodzie z wartością i akceptowanym poziomem ryzyka. Nadzór ustanawia politykę i progi eskalacji. Działania łańcucha wartości stosują kontrole tam, gdzie AI wspiera pracę, od odkrywania po obsługę. Praktyki zarządcze obejmują szczegóły: kontrole dostawców modeli, przeglądy bezpieczeństwa przepływów danych oraz ciągłe doskonalenie, które wyrywkowo ocenia jakość wyników AI i wycofuje nieskuteczne zastosowania. Takie rozmieszczenie zapobiega przekształceniu nadzoru w centralne wąskie gardło, które zespoły próbują omijać.

Przyporządkuj kontrolę AI do odpowiedniego miejsca w systemie wartości. Polityka należy do nadzoru. Realizacja odbywa się w działaniach łańcucha wartości i praktykach. Uczenie się należy do ciągłego doskonalenia.

### Dowody podtrzymują zaufanie do wykorzystania AI

Wiarygodne wykorzystanie AI pozostawia dowody: wykazy przypadków użycia, decyzje o poziomie ryzyka, wyrywkowe pomiary dokładności, rekordy incydentów związanych z awariami AI i okresowe przeglądy zdolności. Dowody pozwalają kierownictwu rozszerzać zakres tam, gdzie wyniki są stabilne, i ograniczać go tam, gdzie nie są. W opisanym przypadku bank zastąpił improwizację poszczególnych jednostek rejestrem przypadków użycia, przeglądami zależnymi od poziomu ryzyka i kwartalnymi dowodami zdolności. Deklaracje oszczędności czasu utrzymały się tylko tam, gdzie potwierdziły je pomiary wyrywkowe, a dwa zastosowania wysokiego ryzyka wróciły do tworzenia projektów przez ludzi, dopóki jakość danych się nie poprawiła.

Wybieraj odpowiedzi wymagające rejestrów, pomiarów wyrywkowych i przeglądów zamiast odpowiedzi opartych na dobrych intencjach lub deklaracjach dostawców.

Weryfikacja wymaga nowej obserwacji, a nie pamięci o właśnie wprowadzonej zmianie. Otwórz ponownie rekord zgłoszenia dotyczącego wdrożenia nadzoru nad AI w banku i porównaj w tych samych polach wartość początkową, podjęte działanie i wartość końcową. Sprawdź również trwałość zmiany, a nie tylko jej bezpośredni rezultat: ustawienie zapisane w niewłaściwym miejscu, rola przyznana niewłaściwej grupie lub dokument połączony z niewłaściwym rekordem usługi mogą przejść pobieżną kontrolę, ale zawiodą podczas kolejnego audytu lub incydentu. Sprawdź też powiązane rekordy. Jeśli zmienił się rekord dostawcy, potwierdź, że rekord konsumenta usługi nadal wskazuje aktualną umowę. Jeśli zmieniła się mapa strumienia wartości, potwierdź, że osoba odpowiedzialna i bieżące liczby etapów nadal zgadzają się z tablicą zespołu. Jeśli zaktualizowano przewodnik po praktyce, potwierdź, że lokalna procedura wskazuje nową wersję, a nie pobraną kopię, za którą nikt już nie odpowiada. Zapisz dokładne sprawdzone źródło, datę i pole potwierdzające powodzenie, aby osoba kontrolująca mogła powtórzyć weryfikację bez proszenia cię o ponowne logowanie. Ten nawyk zamienia wiarygodnie brzmiącą odpowiedź w dowód, a to właśnie dowody są premiowane w odpowiedziach egzaminacyjnych, gdy dwa warianty wydają się pomocne, ale tylko jeden odpowiada wskazanemu celowi, zakresowi i ograniczeniu.

## Jak to działa w praktyce

Ustanów nadzór nad AI i punkt odniesienia dla zdolności jednostek biznesowych banku wdrażających asystentów.

1. Zarejestruj każdy przypadek użycia AI wraz z osobą odpowiedzialną, czynnością cyklu życia, wykorzystywanymi danymi i poziomem ryzyka.
2. Ustal zasady zatwierdzania dla każdego poziomu: co może działać automatycznie, co wymaga przeglądu, a co zatwierdzenia przez kierownictwo.
3. Oceń zdolności każdej jednostki w zakresie odpowiedzialności, danych, narzędzi, kompetencji i pomiarów.
4. W pierwszej kolejności sfinansuj poprawę najsłabszego elementu i wstrzymaj szersze wdrożenie do czasu poprawy wyników.
5. Wyrywkowo oceniaj jakość wyników i zapisuj incydenty AI w zwykłych rekordach zarządzania usługami.
6. Co kwartał przeglądaj rejestr: wycofuj nieskuteczne zastosowania, rozszerzaj sprawdzone i publikuj dowody.

```text
rejestr przypadków użycia AI w banku (przegląd zarządzania Q2):
- UC-01 Podsumowania operacji wewnętrznych: poziom niski | właściciel kierownik operacji | dokładność 96% -> rozszerzyć dostęp
- UC-02 Kontrola klauzul zakupowych:       poziom średni | właściciel dział prawny | zatwierdzony punkt końcowy wymuszony -> monitorować
- UC-03 Listy kredytowe dla klientów:      poziom wysoki | właściciel dyrektor kredytowy | obowiązkowa akceptacja człowieka aktywna
- UC-04 Asystent doradztwa hipotecznego:   wstrzymany | słabe dane + brak próbkowania -> poprawić dane przed skalowaniem
```

Przykład banku pokazuje nadzór jako czynnik wspierający, a nie hamulec. Zasady zależne od poziomu ryzyka pozwalają szybko tworzyć projekty o niskim ryzyku, podczas gdy zastosowania wpływające na klientów budują zaufanie na podstawie dowodów zdolności. Ocena zdolności wyznacza kolejność działań: popraw najsłabszy element, potwierdź poprawę pomiarami wyrywkowymi, a następnie rozszerz zakres. Taka kolejność odzwierciedla ciągłe doskonalenie i utrzymuje rozwój AI wewnątrz systemu wartości, a nie obok niego.

| Element nadzoru | Decyzja, którą kontroluje | Tworzone dowody |
|---|---|---|
| Poziomy ryzyka i zatwierdzenia | Zakres nadzoru potrzebny dla danego przypadku użycia | Zapisane decyzje o poziomie ryzyka dla każdego przypadku użycia |
| Ocena zdolności | Którą słabość poprawić przed zwiększeniem skali | Wyniki początkowej oceny i finansowane działania |
| Monitorowanie i doskonalenie | Czy utrzymać, rozszerzyć czy zakończyć wykorzystanie AI | Pomiary jakości i trendy incydentów |

## Podsumowanie

- Wdrożenie nadzoru nad AI w banku: zacznij od wskazanego wyniku, wyznacz osobę odpowiedzialną i sprawdź rekord potwierdzający rezultat.
- **Nadzór nad AI ukierunkowuje i kontroluje jej wykorzystanie**: nadzór nad AI to system odpowiedzialności, polityk, mechanizmów kontroli ryzyka i dowodów, który określa sposób wyboru, wdrażania i monitorowania AI w produktach i usługach.
- **Model zdolności AI ocenia gotowość do zwiększania skali**: model zdolności AI ITIL pomaga organizacji ocenić, które elementy jej zdolności do pracy z AI są mocne, a które słabe, zanim rozszerzy ona wykorzystanie AI.
- **Nadzór jest częścią systemu wartości**: działania związane z nadzorem nad AI są rozłożone w całym systemie wartości.
- **Dowody podtrzymują zaufanie do wykorzystania AI**: wiarygodne wykorzystanie AI pozostawia dowody: wykazy przypadków użycia, decyzje o poziomie ryzyka, wyrywkowe pomiary dokładności, rekordy incydentów związanych z awariami AI i okresowe przeglądy zdolności.
- Zamknij zgłoszenie dopiero wtedy, gdy nowa kontrola potwierdzi osiągnięcie celu, a dowód zostanie zapisany w rekordzie.


```oca-lab
{
  "id": "itil-l-6-2-aigov-branch",
  "type": "branch",
  "title": "Ustanowienie warstwowego nadzoru nad AI i gotowości organizacji",
  "prompt": "Podejmij dwie kolejne decyzje dotyczące nadzoru, aby ograniczyć ryzyko związane z AI i nie blokować uzasadnionej wartości biznesowej.",
  "trademark": "Illustrative governance exercise. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Krok 1: Okazuje się, że jeden zespół wkleił umowy z dostawcami do niezatwierdzonego publicznego narzędzia, a drugi wysłał klientom listy przygotowane przez AI bez weryfikacji. Jaki model nadzoru powinien wprowadzić dyrektor ds. ryzyka?",
      "choices": [
        {
          "label": "Utwórz centralny rejestr przypadków użycia AI z jawnymi poziomami ryzyka (wewnętrzne projekty niskiego ryzyka oraz materiały dla klientów lub treści regulowane wysokiego ryzyka), zatwierdzonymi zasadami dotyczącymi danych, wskazanymi właścicielami i wyrywkowymi kontrolami jakości w ramach istniejących praktyk systemu wartości",
          "outcome": "Zrównoważony nadzór nad AI, który umożliwia działanie",
          "verdict": "best",
          "explain": "Nadzór oparty na poziomach ryzyka chroni dane regulowane i klientów, a zarazem pozwala szybko korzystać z pomocy AI przy zadaniach wewnętrznych niskiego ryzyka. Ogranicza zarówno nieodpowiedzialne ujawnianie danych, jak i obchodzenie zasad przez ukryte użycie AI.",
          "next": "g2"
        },
        {
          "label": "Wprowadź bezterminowy, ogólnofirmowy zakaz korzystania ze wszystkich narzędzi AI, dopóki nowy, odrębny dział AI nie będzie ręcznie zatwierdzać każdego promptu",
          "outcome": "Powoduje ukryte użycie AI i blokuje wartość",
          "verdict": "avoid",
          "explain": "Całkowite zakazy i centralne wąskie gardła związane z zatwierdzaniem każdego promptu skłaniają zespoły do korzystania z niezatwierdzonych narzędzi prywatnych i blokują bezpieczne, możliwe do zweryfikowania korzyści produktywności."
        }
      ]
    },
    "g2": {
      "prompt": "Krok 2: Jednostka biznesowa chce w przyszłym miesiącu rozszerzyć użycie swojego asystenta AI na regulowane doradztwo hipoteczne. Ocena zdolności AI według ITIL wykazuje dobre narzędzia i zaangażowane kierownictwo, ale słabą jakość danych i brak wyrywkowych kontroli dokładności. Co powinno przesądzić o rozszerzeniu zastosowania?",
      "choices": [
        {
          "label": "Zatwierdź natychmiastowe rozszerzenie, ponieważ testy porównawcze dostawcy oprogramowania wykazują dokładność 96%, a kierownictwo popiera projekt",
          "outcome": "Rozszerza użycie mimo najsłabszego elementu zdolności",
          "verdict": "avoid",
          "explain": "Wyniki dostawcy nie zastępują własnej oceny jakości danych i wyrywkowych kontroli dokładności. Rozszerzenie użycia przy słabych danych zwielokrotnia ryzyko naruszeń zgodności w obszarze regulowanym."
        },
        {
          "label": "Wstrzymaj rozszerzenie na regulowane doradztwo, sfinansuj poprawę najsłabszych ocenionych elementów zdolności (jakości danych i kontroli wyników), a zakres zwiększaj dopiero wtedy, gdy bieżące dowody potwierdzą bezpieczne działanie",
          "outcome": "Rozwój zdolności oparty na dowodach",
          "verdict": "best",
          "explain": "Model zdolności AI według ITIL dostosowuje tempo wdrażania do najsłabszego ocenionego elementu (odpowiedzialności, danych, narzędzi, umiejętności lub pomiarów). Najpierw go wzmacnia, a dopiero potem rozszerza użycie na przypadki o wyższym ryzyku."
        }
      ]
    }
  }
}
```

:::exam-lens ITIL Foundation (Version 5), punkty kontrolne dla celu itil-6.2
- Pamiętaj, że **zarządzanie AI integruje się z istniejącym systemem wartości ITIL** (polityki w Zarządzaniu, realizacja w Łańcuchu wartości i Praktykach, przeglądy jakości w Ciągłym doskonaleniu); nie działa w odosobnieniu.
- Stosuj **poziomy ryzyka** i **rejestr przypadków użycia AI** (właściciel, dane, poziom ryzyka, próbka dokładności, kryteria wycofania) zamiast całkowitych zakazów lub niekontrolowanych uprawnień.
- Przed skalowaniem stosuj **model zdolności AI ITIL**: na podstawie rzeczywistych dowodów wewnętrznych rozpoznaj i wzmocnij **najsłabszy element zdolności**, nie opieraj się wyłącznie na pokazach dostawców.
:::
