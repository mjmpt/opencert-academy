---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: de
title: "Schätzverfahren, Testpriorisierung, Testpyramide und Testquadranten"
summary: "Schätzen Sie den Testaufwand mit Verhältnissen, Extrapolation, Wideband Delphi und Drei-Punkt-PERT, priorisieren Sie Tests nach Risiko, Abdeckung und Anforderungen und wenden Sie Testpyramide sowie Testquadranten an."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Google SRE Book: Testing for Reliability"
    checked: '2026-12-30'
    expect: ["unit test", "integration test", "system test", "regression"]
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: ["continuous delivery", "changing requirements", "regular intervals"]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief QA-Aufwand für eine neue Version eines Logistik-Routenoptimierers schätzen und ordnen
Ein Frachtunternehmen bereitet eine größere Version seiner Plattform zur Routenoptimierung vor. Die Leitung fragt, wie viele Personenstunden für Tests nötig sind und welche Tests zuerst laufen sollen, falls sich das Freigabefenster halbiert. Historische Daten zeigen, dass frühere Versionen auf drei Entwicklungsstunden zwei Teststunden benötigten. Erfahrene Ingenieure sind sich uneinig, wie lange die Prüfung der neuen Gefahrgut-Routing-Engine dauert. Strukturierte Schätzung, klare Priorisierungsregeln, Testpyramide und Testquadranten liefern nachvollziehbare Zahlen und eine begründbare Ausführungsreihenfolge.
:::

## Testaufwand mit vier Verfahren schätzen

Die **Schätzung des Testaufwands** sagt voraus, wie viel Testarbeit nötig ist, um die Ziele eines Projekts oder Releases zu erreichen (FL-5.1.4, K3). Jede Schätzung beruht auf Annahmen und enthält Unsicherheit. Nennen Sie deshalb immer auch die Annahmen. Eine einfache Regel verbessert die Genauigkeit: **Kleine Aufgaben lassen sich leichter schätzen als große.** Teilen Sie breite Vorhaben wie „Abrechnungsneufassung testen“ zunächst in konkrete kleinere Testaufgaben.

CTFL v4.0 behandelt vier Verfahren aus den Gruppen **metrikenbasiert** (historische oder beobachtete Daten) und **expertenbasiert** (Erfahrung von Menschen):

| Verfahren | Kategorie | Vorgehen | Beispiel |
|---|---|---|---|
| **Verhältnisse** | Metrikenbasiert | Aus früheren internen Projekten werden Standardverhältnisse abgeleitet und auf bekannte Schätzwerte des neuen Projekts angewendet. | Historisches Verhältnis Entwicklung zu Test ist `3:2`. Bei 600 Personentagen Entwicklungsaufwand ergibt sich `600*(2/3)=400` Personentage Testaufwand. |
| **Extrapolation** | Metrikenbasiert | Frühe Messwerte des *aktuellen* Projekts werden gesammelt und rechnerisch auf den verbleibenden Aufwand hochgerechnet. Besonders passend für iterative SDLCs. | Die Tests benötigten in den letzten drei Sprints 38, 42 und 40 Stunden. Für den nächsten Sprint ergibt sich im Mittel `(38+42+40)/3=40` Stunden. |
| **Wideband Delphi** | Expertenbasiert | Experten schätzen zunächst unabhängig. Danach vergleichen sie Ergebnisse, besprechen Abweichungen außerhalb vereinbarter Grenzen und schätzen erneut unabhängig, bis ein Konsens entsteht. **Planning Poker** ist eine verbreitete agile Variante mit Karten. | Fünf Tester schätzen eine Sicherheitsmigration einzeln auf `4, 6, 8, 8, 21` Stunden. Nach einer Diskussion über den zusätzlichen Aufwand für den Penetrationstest konvergiert die zweite anonyme Runde bei `13` Stunden. |
| **Drei-Punkt-Schätzung (PERT)** | Expertenbasiert | Pro Aufgabe werden optimistischer (`a`), wahrscheinlichster (`m`) und pessimistischer (`b`) Wert erfasst. Der gewichtete Mittelwert ist `E=(a+4*m+b)/6`, die Standardabweichung `SD=(b-a)/6`. | Für `a=6`, `m=9`, `b=18` Stunden ergibt sich `E=(6+4*9+18)/6=10` Stunden und `SD=(18-6)/6=2` Stunden, also `10±2` Personenstunden (`8` bis `12`). |

Die **Standardabweichung (`SD`)** ist der besondere Vorteil der Drei-Punkt-Schätzung. Anders als eine einzelne Zahl zeigt `SD=(b-a)/6` die Breite des Unsicherheitsbereichs. Zwei Aufgaben können denselben Erwartungswert (`E=10` Stunden) haben. Eine Aufgabe mit `a=8, m=10, b=12` (`SD=0.67`) ist viel besser vorhersehbar als eine mit `a=2, m=8, b=26` (`SD=4`).

:::predict Eine Migrations-Testaufgabe hat Schätzwerte `a=5`, `m=8` und `b=23` Personenstunden. Wie hoch sind erwarteter Aufwand `E` und Messfehler `SD`?
`E=(5+4*8+23)/6=60/6=10` Personenstunden und `SD=(23-5)/6=18/6=3` Personenstunden. Berichten Sie `10±3` Personenstunden (`7` bis `13`). Der pessimistische Wert verschiebt `E` (`10`) über den wahrscheinlichsten Wert (`8`).
:::

## Praxisübung: Drei-Punkt-PERT-Schätzer in Python korrigieren

Vervollständigen Sie `pert_expected` und `pert_sd` in `estimate_pert.py` mit dem gewichteten arithmetischen Mittel und der Standardabweichung nach CTFL v4.0. Wählen Sie **Run & Check**, um die Ausgabe für zwei Schätzfälle zu prüfen.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Drei-Punkt-PERT-Aufwand und Standardabweichung berechnen",
  "prompt": "Passen Sie pert_expected so an, dass (a+4*m+b)/6 berechnet wird, und pert_sd so, dass (b-a)/6 berechnet wird. Beide Testfälle sollen die erwarteten Ganzzahlwerte ausgeben.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "hint": "Verwenden Sie (a+4*m+b)/6 in pert_expected und (b-a)/6 in pert_sd. Belassen Sie int(...) um die Rückgabewerte.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Ersetzen Sie beide TODO-Berechnungen durch die Formeln für gewichteten PERT-Mittelwert und Standardabweichung."
    }
  ],
  "tests": [
    {
      "name": "Berechnet gewichteten PERT-Mittelwert und SD korrekt",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "Fall 1 (E=10, SD=2) und Fall 2 (E=12, SD=4) entsprechen den PERT-Formeln.",
      "failMsg": "Erwartete Ausgabe '10 2 12 4'. Prüfen Sie (a+4*m+b)/6 und (b-a)/6."
    },
    {
      "name": "Teilt (b-a) für die Standardabweichung durch 6",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "Die Standardabweichungsformel entspricht SD=(b-a)/6.",
      "failMsg": "Verwenden Sie (b-a)/6 in pert_sd."
    }
  ]
}
```

## Testfälle bei knappem Zeitbudget priorisieren

Sind Testfälle und -verfahren zu Testsuiten zusammengestellt, muss das Team ihre Ausführungsreihenfolge festlegen (FL-5.1.5, K3). Drei Verfahren sind in der Praxis verbreitet:

1. **Risikobasierte Priorisierung:** Zuerst laufen Testfälle für die höchsten Produktrisiken. In der Logistik-App werden Einschränkungen für Gefahrgut in Tunneln vor kosmetischen Prüfungen der Kartenmarkierungen getestet.
2. **Abdeckungsbasierte Priorisierung:** Testfälle werden nach ihrer Codeabdeckung geordnet, etwa Statement- oder Branch-Abdeckung. Bei der verfeinerten **Priorisierung nach zusätzlicher Abdeckung** erreicht der erste Testfall die höchste Gesamtabdeckung. Danach wird jeweils der Testfall ausgewählt, der die meisten bisher nicht abgedeckten Zeilen oder Zweige hinzufügt.
3. **Anforderungsbasierte Priorisierung:** Die Reihenfolge folgt den von Fachbeteiligten festgelegten Prioritäten. Tests für geschäftskritische Anforderungen laufen vor Tests für weniger wichtige Erweiterungen.

Zwei praktische **Einschränkungen** können eine reine Prioritätsreihenfolge übersteuern:

- **Abhängigkeiten:** Hängt ein hoch priorisierter Test von einem niedriger priorisierten ab, etwa wenn für die Freigabe einer Sendung zuerst ein gültiges Frachtkonto angelegt werden muss, muss der Voraussetzungstest zuerst laufen.
- **Verfügbarkeit von Ressourcen:** Stehen eine spezialisierte Umgebung, ein Gerät oder ein Experte nur am Dienstagvormittag bereit, müssen abhängige Testfälle in dieses Zeitfenster gelegt werden, unabhängig von ihrer Rangfolge.

## Testpyramide: Geschwindigkeit, Isolation und Umfang ausbalancieren

Die **Testpyramide**, bekannt gemacht durch Mike Cohn, hilft, den Automatisierungsaufwand auf Testebenen mit unterschiedlicher Granularität zu verteilen (FL-5.1.6, K1):

- **Basis (Unit-/Komponententests):** Kleine, eng isolierte und schnelle Prüfungen einer Funktion, Klasse oder eines Moduls. Weil jeder Test einen kleinen Ausschnitt abdeckt, gibt es **viele** davon. Sie laufen bei jedem Commit in Sekunden.
- **Mittlere Ebene (Service-, Komponentenintegrations- und API-Tests):** Tests mit mittlerer Geschwindigkeit und Reichweite prüfen Verträge und Geschäftslogik über mehrere Dienste oder Datenbanken hinweg, ohne einen vollständigen grafischen Browser zu bedienen.
- **Spitze (UI- und End-to-End-Tests):** Große, langsame und weniger isolierte Prüfungen durchlaufen das System wie ein Endbenutzer. Da jeder End-to-End-Test viel Funktionalität abdeckt und oft langsam und empfindlich ist, gibt es davon **wenige**, konzentriert auf zentrale Abläufe.

Von der Basis zur Spitze **sinkt die Granularität** (jeder Test umfasst mehr gemeinsamen Code), **nimmt die Isolation ab** (mehr externe Abhängigkeiten können den Lauf stören) und **steigt die Laufzeit**. Eine umgedrehte Pyramide, auch „Eistüte“, mit vielen langsamen UI-Prüfungen verzögert Rückmeldungen und erhöht den Wartungsaufwand.

## Testquadranten: Zweck agiler Testarten zuordnen

Die von Brian Marick vorgeschlagenen und von Lisa Crispin und Janet Gregory verbreiteten **Testquadranten** ordnen Testebenen und -arten entlang zweier Achsen (FL-5.1.7, K2): **technologieorientiert** oder **geschäftsorientiert** sowie **teamunterstützend** (leitet die Entwicklung) oder **produktkritisch** (bewertet fertiges Verhalten anhand von Erwartungen).

| Quadrant | Ausrichtung und Zweck | Typische Testebenen und -arten | Automatisierung |
|---|---|---|---|
| **Q1** | **Technologieorientiert**, **unterstützt das Team** | Komponenten- (Unit-)Tests und Komponentenintegrationstests | Sollte automatisiert und direkt in CI integriert sein |
| **Q2** | **Geschäftsorientiert**, **unterstützt das Team** | Funktionstests, Beispiele, User-Story-Tests, UX-Prototypen, API-Tests, Simulationen zur Prüfung von Akzeptanzkriterien | Je nach Kontext automatisiert oder manuell |
| **Q3** | **Geschäftsorientiert**, **bewertet das Produkt** | Explorative Tests, Usability-Tests, Benutzerakzeptanztests (UAT) | Benutzerorientiert und oft manuell |
| **Q4** | **Technologieorientiert**, **bewertet das Produkt** | Smoke-Tests und nichtfunktionale Tests außer Usability, etwa Performance, Last, Sicherheit, Zuverlässigkeit und Portabilität | Häufig mit Spezialwerkzeugen automatisiert |

Die typische Prüfungsfalle bei Q3 und Q4: **Usability-Tests gehören zu Q3**, weil die geschäftsorientierte Bewertung eine menschliche Perspektive braucht. **Alle anderen nichtfunktionalen Tests** wie Last, Sicherheit, Stresstests und Kompatibilität gehören zu **Q4**, der technologieorientierten Produktbewertung.

:::warning Quadranten beschreiben den Zweck, keine feste Checklistenreihenfolge
Teams schließen nicht erst Q1 und danach Q2, Q3 und Q4 nacheinander ab. Agile Teams führen Q1- und Q2-Prüfungen beim Entwickeln von Stories kontinuierlich aus, prüfen Usability in Q3, sobald nutzbare Ausschnitte vorliegen, und wiederholen Q4-Smoke- und nichtfunktionale Tests in CI- und Staging-Pipelines.
:::

:::exam-lens Was CTFL v4.0 zu Abschnitt 5.1.4 bis 5.1.7 abfragt
Rechnen Sie mit mindestens einer **K3-Aufgabe** zu Drei-Punkt-PERT (`E=(a+4*m+b)/6` und `SD=(b-a)/6`), Verhältnissen oder Extrapolation. Bei der **Priorisierung (K3)** kann eine kleine Tabelle mit Testfällen, Risiko, Abdeckung und Abhängigkeiten verlangt werden. Geben Sie eine gültige Reihenfolge unter Beachtung der Voraussetzungen an. Bei der **Testpyramide** gilt: höhere Ebenen bedeuten geringere Isolation und Granularität, längere Laufzeit und weniger Tests. Für die **Testquadranten** merken Sie sich **Q1 = technologie/teamunterstützend**, **Q2 = geschäftlich/teamunterstützend**, **Q3 = geschäftlich/produktkritisch (mit Usability)** und **Q4 = technologie/produktkritisch (Smoke und nichtfunktional außer Usability)**.
:::
