---
id: ctfl-l-1.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.3]
lang: de
title: "Die sieben Testprinzipien bei praktischen Abwägungen im Engineering"
summary: "Alle sieben Testprinzipien von CTFL v4.0.1 auf praktische Releasefragen anwenden, von unmöglichem vollständigem Testen bis zum Trugschluss der Fehlerfreiheit."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Fundamentals of Testing]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect: [unit test, regression, release]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "Risk Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [risk management]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Streit um die Releasebereitschaft bei ParcelFlow
ParcelFlow will nächsten Freitag eine Frachtpreis-Engine für mehrere Spediteure ausliefern. Ein VP verlangt eine „100-prozentige Garantie, dass kein Bug übrig ist“. Eine QA-Leitung will exakt dieselben 300 manuellen Smoke-Tests der letzten 18 Monate wiederholen. Eine Product Managerin feiert einen leeren Defekt-Tracker, obwohl drei Pilotlager beklagen, dass der neue Bildschirm für Paketetiketten doppelt so viele Scans pro Palette erzwingt. Jedes Argument in diesem Besprechungsraum verletzt eines der sieben grundlegenden Testprinzipien.
:::

## Warum sieben allgemeine Leitlinien jede Teststrategie prägen

Jahrzehnte der Softwarelieferung haben sieben praktische Regeln hervorgebracht, die für sequenzielle, Agile-, DevOps-, eingebettete und Websysteme gelten. Sie sind keine starren Verfahren oder Werkzeug-Checklisten, sondern Leitplanken gegen aussichtslose Garantien und veraltete Gewohnheiten. In der CTFL-v4.0-Prüfung beschreiben Szenariofragen oft eine realistische Teamentscheidung und fragen, welches Prinzip darin erkennbar ist oder verletzt wird.

| Nr. | Prinzip nach CTFL v4.0.1 | Bedeutung in der Praxis | Häufiger Fehler bei Missachtung |
|---|---|---|---|
| 1 | **Testen zeigt das Vorhandensein, nicht die Abwesenheit von Defekten** | Bestandene Tests senken das Risiko, beweisen aber keine Fehlerfreiheit | Nach einer grünen Testsuite „keine Bugs“ versprechen |
| 2 | **Vollständiges Testen ist unmöglich** | Jede Eingabekombination und jeder Pfad sind außer in trivialen Fällen nicht testbar | Wochen mit trivialen Kombinationen verbringen und wichtige Abläufe übersehen |
| 3 | **Frühes Testen spart Zeit und Geld** | Frühe statische und dynamische Tests verhindern teure Nacharbeit | Anforderungen erst beim letzten Staging-Freeze prüfen |
| 4 | **Defekte häufen sich an bestimmten Stellen** | Ein kleiner Teil der Module enthält meist die meisten Defekte oder verursacht die meisten Fehler | Testzeit gleichmäßig auf wenig riskante und anfällige Komponenten verteilen |
| 5 | **Tests nutzen sich ab** | Unveränderte Wiederholungen verlieren ihre Wirkung beim Finden **neuer** Defekte | Dasselbe unveränderte Regressionstestpaket ausführen und neue Bugs erwarten |
| 6 | **Testen ist kontextabhängig** | Strategie hängt von Risiko, Domäne, SDLC, Vorschriften und Team ab | Ein Testprotokoll für Medizinprodukte auf einen internen Prototyp kopieren |
| 7 | **Trugschluss der Fehlerfreiheit** | Auch spezifikationskonforme, defektfreie Software kann Nutzerbedürfnisse oder Geschäftsziele verfehlen | Validierung auslassen, weil alle Anforderungstests bestanden wurden |

## Prinzipien 1 bis 4 im Detail

### 1. Testen zeigt das Vorhandensein, nicht die Abwesenheit von Defekten

Meldet die Testsuite von ParcelFlow 42 Fehler, ist das ein eindeutiger Nachweis für Defekte. Meldet sie keinen Fehler, ist die **Wahrscheinlichkeit gesunken**, dass schwerwiegende Defekte unentdeckt bleiben. Mathematisch beweisen lässt sich dennoch nicht, dass keine Defekte vorhanden sind. Eine ungetestete Eingabe, Race Condition oder Besonderheit einer Spediteur-API kann nach dem Start weiterhin Probleme bereiten. Verantwortungsvolle Testberichte nennen verbleibende Risiken und Abdeckungsumfang statt absoluter Sicherheit.

### 2. Vollständiges Testen ist unmöglich

Schon ein einfaches Frachtformular mit zehn Feldern wie Gewicht, Abmessungen, Start- und Zielpostleitzahl, Spediteur, Serviceklasse, Versicherungswert, Gefahrgutkennzeichen, Privatadresse und Abholzeitfenster erzeugt Milliarden Kombinationen. Jede Permutation, Zeitfolge und jeden Netzwerkzustand zu testen, ist außer bei trivialen Lehrbuchbeispielen unpraktisch. Teams verwenden stattdessen **Testverfahren** wie Äquivalenzklassenbildung, Grenzwertanalyse und Entscheidungstabellen, **Testpriorisierung** und **risikobasiertes Testen**, damit Szenarien mit hoher Auswirkung zuerst laufen.

### 3. Frühes Testen spart Zeit und Geld

Eine fehlende Zollgebührenregel lässt sich in einer 20-minütigen Backlog-Verfeinerung in wenigen Minuten klären. Wird sie erst beim Systemintegrationstest entdeckt, müssen Entwickler Datenbankspalten, Preis-Microservices, UI-Bildschirme, API-Dokumentation und automatisierte Testfälle überarbeiten. Werden **statisches Testen** wie Reviews und statische Analyse sowie **dynamisches Testen** wie Unit-Prüfungen und frühe Prototypen möglichst früh begonnen, sinken die Qualitätskosten. Frühe Defekte setzen sich dann nicht in abgeleiteten Arbeitsergebnissen fort.

### 4. Defekte häufen sich an bestimmten Stellen

Erfahrungsdaten aus dem Betrieb veranschaulichen regelmäßig das **Pareto-Prinzip**: Ein kleiner Teil der Module enthält die meisten Defekte oder löst die meisten Produktionsvorfälle aus. Bei ParcelFlow verursacht der alte Spediteur-Tarifadapter, der in sechs Monaten von vier Auftragnehmern 19-mal korrigiert wurde, regelmäßig viermal so viele Bugs wie die statische Lageradresssuche. Sowohl **vorhergesagte Defekthäufungen** in komplexem, kürzlich überarbeitetem oder eng gekoppeltem Code als auch **beobachtete Defekthäufungen** aus historischen Vorfällen sind wichtige Eingaben für risikobasiertes Testen.

:::exam-lens Achten Sie auf die neue Bezeichnung des fünften Prinzips
In älteren CTFL-v3.1-Lernhilfen hieß Prinzip 5 „Pestizid-Paradoxon“. **CTFL v4.0.1** nennt es **„Tests nutzen sich ab“**. Erwarten Sie die aktualisierte Formulierung in Prüfungsfragen. Unveränderte Tests bleiben für automatisierte Regressionstests weiterhin nützlich.
:::

## Prinzipien 5 bis 7 im Detail

### 5. Tests nutzen sich ab

Wie Insekten sich an dasselbe chemische Mittel anpassen, wird Code schnell gegen eine feste Testsammlung widerstandsfähig. Nachdem ParcelFlow 18 Monate lang exakt dieselben 300 manuellen Smoke-Tests ausgeführt hat, wurden alle Bugs behoben, die sich mit genau diesen Eingaben aufdecken ließen. Unveränderte Wiederholungen finden keine **neuen** Defekte mehr. Teams wirken dem entgegen, indem sie Testfälle regelmäßig prüfen und aktualisieren, Testdaten wechseln, neue explorative Charters ergänzen und Tests für geänderte Funktionen und gemeldete Kundenprobleme erstellen.

Es gibt eine wichtige Ausnahme: **Automatisierte Regressionstests** wiederholen bestehende Tests bewusst, um sicherzustellen, dass aktuelle Codeänderungen zuvor funktionierende Funktionen nicht beschädigt haben. Wiederholungen können also nützlich bleiben, wenn das Ziel Regressionserkennung und nicht die Suche nach unbekannten Defekten ist.

### 6. Testen ist kontextabhängig

Kein allgemeiner Testplan passt zu jedem Projekt. Für ein Flugsteuerungsmodul in der Avionik sind strenge Nachverfolgbarkeit, formelle Reviews, regulatorische Abnahmenachweise und hohe Testerunabhängigkeit erforderlich. Eine kleine Marketingseite für ein Wochenende braucht eher leichte Prüfungen für responsive Darstellung, Links und Analytics sowie schnelle explorative Tests. Risiko, Compliance-Regeln, Architektur, Teamkenntnisse, Budget und SDLC-Modell prägen, was in der jeweiligen Umgebung „gutes Testen“ bedeutet.

### 7. Trugschluss der Fehlerfreiheit

ParcelFlow behebt jeden in Jira protokollierten Defekt und erfüllt 100 % der Akzeptanzkriterien aus den ursprünglichen Anforderungen. Kann das Release trotzdem scheitern? Ja. Wenn Lagerpersonal laut Anforderungen jede Palette statt einmal zweimal scannen muss oder eine sofortige Funktion für Sammelmanifeste der Konkurrenz fehlt, ist das Produkt **verifiziert**, aber nicht **validiert**. Nutzbaren Wert zu liefern erfordert die Validierung echter Nutzerabläufe und Geschäftsziele, nicht nur einen Defektzähler von null.

:::predict Ein Mobile-Banking-Team liefert eine automatisierte Unit-Testsuite mit 2.500 Tests aus. Sie bleibt neun Monate grün und wird kein einziges Mal geändert, obwohl Sofortüberweisungen ins Ausland hinzukommen. Welches Prinzip erklärt, warum neue Überweisungsbugs in die Produktion gelangen?
**Tests nutzen sich ab** (Prinzip 5). Die vorhandenen 2.500 Tests schützen ältere Funktionen vor Regressionen. Für Auslandsüberweisungen wurden jedoch weder Testszenarien noch Testdaten ergänzt oder aktualisiert. Daher können sie neue Defekte in diesem Bereich nicht erkennen.
:::

:::warning Prinzip 4 ist ein Risikosignal und keine Erlaubnis, alles andere auszulassen
Zusätzliche Abdeckung für defektanfällige Module ist gutes Risikomanagement. Werden Module mit wenigen historischen Defekten vollständig ignoriert, kann dennoch ein schwerwiegender Bug unentdeckt bleiben, wenn eine aktuelle Überarbeitung dort Änderungen einführt. Verteilen Sie den Aufwand nach Codeänderungen oder neuen Vorfällen erneut.
:::

## Interaktives Lab: ParcelFlows Releasebesprechung lösen

Gehen Sie drei realistische Releasefragen aus dem ParcelFlow-Stand-up durch und wählen Sie die Antworten, die den Testprinzipien von CTFL v4.0.1 entsprechen.

```oca-lab
{
  "id": "ctfl-l-1-3-principles",
  "type": "branch",
  "title": "ParcelFlow-Releasefragen: sieben Prinzipien anwenden",
  "prompt": "Treffen Sie Release- und Teststrategieentscheidungen im Einklang mit den sieben Testprinzipien von CTFL v4.0.1.",
  "trademark": "ISTQB ist eine eingetragene Marke des International Software Testing Qualifications Board. OpenCert Academy ist unabhängig und weder mit ISTQB verbunden noch von ISTQB unterstützt.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "Ein VP verlangt vor dem Start am Freitag eine Garantie für „null Defekte in der gesamten Frachtpreis-Engine“. Wie sollten Sie antworten?",
      "choices": [
        {
          "label": "Alle möglichen Eingabekombinationen für alle Spediteure testen, bis unmöglich noch Defekte übrig sein können",
          "verdict": "avoid",
          "outcome": "Verletzt Prinzipien 1 und 2",
          "explain": "Vollständiges Testen ist bei nichttrivialen Systemen unmöglich. Tests können die vollständige Abwesenheit von Defekten nie beweisen."
        },
        {
          "label": "Aktuelle Abdeckung, bekannte offene Risiken und Restrisiko melden und statt null Bugs zu versprechen risikobasiert priorisieren",
          "next": "d2",
          "verdict": "best",
          "outcome": "Entspricht Prinzipien 1 und 2",
          "explain": "Testen weist Defekte nach und senkt die Risikowahrscheinlichkeit. Risikobasiertes Testen setzt begrenzten Aufwand dort ein, wo ein Fehler den größten Schaden verursacht."
        }
      ]
    },
    "d2": {
      "prompt": "Der alte Spediteur-Tarifadapter verursachte 62 % der Produktionsbugs des letzten Quartals, die statische Postleitzonentabelle 2 %. Das manuelle Smoke-Testpaket wurde seit 18 Monaten nicht geändert. Welche Anpassung hilft am meisten?",
      "choices": [
        {
          "label": "Dasselbe Smoke-Testpaket unverändert lassen und die Teststunden aus Fairness gleichmäßig auf beide Module aufteilen",
          "verdict": "avoid",
          "outcome": "Missachtet Prinzipien 4 und 5",
          "explain": "Gleicher Aufwand ignoriert die Defekthäufung. Ein unverändertes manuelles Paket verliert durch Abnutzung seine Wirkung bei der Suche nach neuen Defekten."
        },
        {
          "label": "Den Tarifadapter mit mehr risikobasierten Tests prüfen, automatisierte Regressionstests weiter ausführen und frische Tests sowie explorative Charters ergänzen",
          "next": "d3",
          "verdict": "best",
          "outcome": "Entspricht Prinzipien 4 und 5",
          "explain": "Die Defekthäufung begründet mehr Aufmerksamkeit für anfällige Module. Neue Testdaten und Charters wirken der Testabnutzung entgegen, während automatisierte Regressionstests weiterhin nützlich bleiben."
        }
      ]
    },
    "d3": {
      "prompt": "Der Defekt-Tracker zeigt für die schriftlichen Spezifikationen keine offenen Bugs. Pilotlager melden jedoch, dass der Etikettenbildschirm ihre Scanzeit pro Palette verdoppelt. Wie sollte die Leitung die Releasebereitschaft bewerten?",
      "choices": [
        {
          "label": "Sofort ausliefern, weil null verifizierte Spezifikationsdefekte den Geschäftserfolg garantieren",
          "verdict": "avoid",
          "outcome": "Gerät in den Trugschluss der Fehlerfreiheit (Prinzip 7)",
          "explain": "Alle Defekte anhand schriftlicher Spezifikationen zu beheben, rettet kein Release, das reale Nutzer ausbremst oder betriebliche Ziele verfehlt."
        },
        {
          "label": "Anhalten, Arbeitsabläufe mit Lagerpersonal validieren und Anforderungen vor dem vollständigen Rollout anpassen",
          "verdict": "best",
          "outcome": "Vermeidet Prinzip 7 durch Validierung",
          "explain": "Verifikation prüft die Einhaltung der Spezifikation. Validierung stellt sicher, dass der erstellte Ablauf tatsächliche Stakeholderbedürfnisse und Wettbewerbserwartungen erfüllt."
        }
      ]
    }
  }
}
```

## Prinzipien als Plausibilitätsprüfung bei der Planung verwenden

Prüfen Sie einen verdächtig klingenden Projektplan anhand der sieben Prinzipien, bevor Sie zustimmen. Ein Versprechen von Perfektion kollidiert mit Prinzip 1. Die Forderung, „jede Kombination“ zu testen, widerspricht Prinzip 2. Verspätete Reviews stehen im Konflikt mit Prinzip 3. Gleiche Testbudgets für unterschiedlich große Codebasen missachten Prinzip 4. Unveränderte manuelle Suites widersprechen Prinzip 5. Starre Vorlagen für ungleiche Produkte ignorieren Prinzip 6. Und eine leere Bugliste ohne Nutzervalidierung zu feiern, lädt zu Prinzip 7 ein. Nutzen Sie die sieben Prinzipien als schnelle Prüflinsen bei Sprintplanung, Reviews der Teststrategie und Releasefreigaben.
