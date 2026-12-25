---
id: itil-l-4.6
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.6]
lang: de
title: "Das Modell der kontinuierlichen Verbesserung"
summary: "Das Modell der kontinuierlichen Verbesserung und seine Rolle im gesamten Value System erklären."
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

:::brief Wiederkehrende Fehler im Telekommunikationshandel
Ein Telekommunikationshändler veranstaltet jeden Herbst einen großen „Service-Exzellenz-Schub“. Teams beheben hektisch die lauteste Beschwerde aus der Führung, erklären die Arbeit am Tag der Einführung für abgeschlossen und lösen sich auf. **Sechs Monate** später kehren dieselben Checkout- und SIM-Bereitstellungsfehler zurück: Niemand hat eine Ausgangsbaseline gemessen, niemand hat geprüft, ob Livekennzahlen sich verbessert haben, und niemand war dafür verantwortlich, den Gewinn zu halten. An die Stelle jährlicher Sondereinsätze muss dauerhafte **kontinuierliche Verbesserung** treten. Das **ITIL-Modell der kontinuierlichen Verbesserung** bildet dafür eine geschlossene, wiederholbare Schleife im gesamten Value System.
:::

## Die sieben Schritte des Modells der kontinuierlichen Verbesserung

Das Modell bietet eine strukturierte Abfolge, die von einer einzelnen Helpdesk-Warteschlange bis zur Unternehmenstransformation reicht:

```oca-walkthrough
{
  "id": "itil-l-4-6-ci-model",
  "mode": "flow",
  "platform": "ITIL (Version 5) Continual Improvement Model",
  "title": "Die sieben Schritte von der Vision bis zu dauerhaftem Fortschritt",
  "caption": "Strategische Vision und ehrliche Baseline führen zu messbaren Zielen. Liveergebnisse belegen die Änderung; bestätigte Gewinne werden im Alltag verankert.",
  "trademark": "Schematische Darstellung des Service Managements. ITIL ist eine eingetragene Marke von PeopleCert. OpenCert Academy ist weder mit PeopleCert verbunden noch von PeopleCert unterstützt.",
  "nodes": [
    { "id": "vis", "role": "Schritt 1", "label": "Was ist die Vision?" },
    { "id": "now", "role": "Schritt 2", "label": "Wo stehen wir jetzt?" },
    { "id": "tgt", "role": "Schritt 3", "label": "Wo wollen wir hin?" },
    { "id": "plan", "role": "Schritte 4–5", "label": "Planen und handeln" },
    { "id": "chk", "role": "Schritte 6–7", "label": "Prüfen und den Schwung erhalten" }
  ],
  "edges": [
    { "from": "vis", "to": "now", "label": "Ziele ausrichten" },
    { "from": "now", "to": "tgt", "label": "Baseline und Lücke" },
    { "from": "tgt", "to": "plan", "label": "verantwortete Maßnahmen" },
    { "from": "plan", "to": "chk", "label": "Liveprüfung -> wiederholen" }
  ],
  "steps": [
    { "label": "1. Strategische Absicht klären (Was ist die Vision?)", "note": "Verbinden Sie die Verbesserung mit Vision, Auftrag, Zielen und Stakeholderwert, damit lokale Änderungen die Strategie nicht unterlaufen.", "activeNodes": ["vis"], "states": { "vis": "Vision abgestimmt" }, "badge": "Verhindert, nur der lautesten Beschwerde nachzujagen" },
    { "label": "2. Eine ehrliche Baseline messen (Wo stehen wir jetzt?)", "note": "Erfassen Sie aktuelle Ergebnisse, Kosten, Risiken und Erfahrungen objektiv vor jeder Änderung. Ohne Baseline ist Fortschritt nicht belegbar.", "activeNodes": ["vis", "now"], "activeEdge": "vis->now", "states": { "now": "Baseline dokumentiert" }, "badge": "Meinungen ohne Baseline belegen keine Verbesserung" },
    { "label": "3. Messbare Ziele setzen (Wo wollen wir hin?)", "note": "Legen Sie konkrete, messbare Ziele (CSFs und KPIs) und einen realistischen Zeitraum fest, die echte Wertverbesserung bedeuten.", "activeNodes": ["now", "tgt"], "activeEdge": "now->tgt", "states": { "tgt": "Messbares Ziel" }, "badge": "Ziele sind prüfbare Hypothesen" },
    { "label": "4. Plan erstellen und handeln (Schritte 4 und 5)", "note": "Priorisieren Sie konkrete Maßnahmen mit Verantwortlichen und Finanzierung. Setzen Sie sie iterativ über normale Governance- und Change-Verfahren um.", "activeNodes": ["tgt", "plan"], "activeEdge": "tgt->plan", "states": { "plan": "Iterativ umgesetzt" }, "badge": "Das Einführungsdatum allein belegt nichts" },
    { "label": "5. Ergebnisse prüfen und Schwung erhalten (Schritte 6 und 7)", "note": "Vergleichen Sie Livekennzahlen mit der Baseline (Hat es funktioniert?). Verankern Sie bestätigte Gewinne im Alltag oder passen Sie Ziel und Maßnahmen an und starten den nächsten Zyklus.", "activeNodes": ["plan", "chk"], "activeEdge": "plan->chk", "states": { "chk": "Bestätigt und verankert" }, "badge": "Schließt die Schleife und hält alte Fehler fern" }
  ]
}
```

## Warum Baseline und ehrliche Zielprüfung entscheidend sind

Drei Prüfpunkte trennen kontinuierliche Verbesserung vom jährlichen Verbesserungstheater:

| Modellschritt | Diszipliniertes Vorgehen | Folge beim Überspringen |
|---|---|---|
| **Schritt 2: Baseline (Wo stehen wir jetzt?)** | Datierte, überprüfbare Kennzahlen zu Wiederherstellungszeit, Fehlerquote, Beschwerden und Kosten aufnehmen | Nach dem Start lässt sich nicht belegen, ob die Leistung besser wurde |
| **Schritt 6: Prüfen (Haben wir das Ziel erreicht?)** | Liveleistung nach der Eingewöhnung messen und mit Baseline und Ziel vergleichen | Teams feiern den Projektstart, obwohl Kundenprobleme bleiben |
| **Schritt 7: Schwung erhalten (Wie halten wir den Fortschritt?)** | Bestätigte Änderungen in Verfahren übernehmen, Gewinne teilen und offene Punkte im **Continual Improvement Register (CIR)** führen | Alte Gewohnheiten kehren innerhalb von **sechs Monaten** nach Auflösung des Teams zurück |

Schritt 6 kann zeigen, dass ein Ziel unrealistisch oder durch neue Marktbedingungen überholt ist. Es mit dokumentierten Belegen anzupassen ist disziplinierte Weiterentwicklung. Die Messlatte still zu verschieben oder ohne Vergleich Erfolg zu melden, verstößt gegen das Modell.

### Den Checkout-Fehler durch alle sieben Schritte führen

Die verantwortliche Person für den Telekommunikationshandel ersetzt herbstliche Notfallaktionen durch stetige Verbesserung und führt wiederkehrende Checkout- und SIM-Bereitstellungsfehler durch alle Schritte:

1. **Was ist die Vision?** Zuverlässige Self-Service-Bestellungen unterstützen, damit Kundinnen und Kunden SIM-Karten aktivieren, ohne den Support zu überlasten.
2. **Wo stehen wir jetzt?** Zwei Wochen Telemetrie vor einer Codeänderung messen: **11,4 %** Checkout-Fehler, bei **38 %** der Bereitstellungen Verzögerungen über **zwei Stunden** und **620** wöchentliche Supportanrufe wegen missverständlicher Fehlercodes.
3. **Wo wollen wir hin?** Ein messbares **90-Tage-Ziel** setzen: Fehler unter **3 %**, Bereitstellung in weniger als **15 Minuten** bei **98 %** der Bestellungen und halb so viele Bereitstellungsanrufe, ohne höheres Betrugsrisiko.
4. **Wie kommen wir dorthin?** Drei Maßnahmen im **CIR** priorisieren: Adressprüfung korrigieren, Fehler bei Zahlungswiederholung verständlicher machen und Statusmeldungen automatisieren. Jede erhält eine verantwortliche Person und ein Change-Fenster.
5. **Handeln:** Korrekturen iterativ in normalen Change-Enablement-Fenstern ausrollen und Fehlerprotokolle nach jeder Version prüfen, statt auf einen großen Herbststart zu warten.
6. **Haben wir das Ziel erreicht?** Liveverkehr **vier Wochen** danach messen: Fehler sinken auf **2,7 %**, Bereitstellungsanrufe um **54 %**. Die datierte Baseline aus Schritt 2 belegt den Gewinn.
7. **Wie halten wir den Schwung?** Checkout-Runbook und Regressionstests aktualisieren, bestätigte Ergebnisse mit dem Einzelhandel teilen und SIM-Tauschprüfung als nächsten CIR-Punkt priorisieren.

### Zielabweichungen mit Belegen behandeln

Nach Schritt 6 werden Baseline, Ziel und neue Messwerte zusammen betrachtet. Ein niedrigerer Fehleranteil ist erst dann ein belastbarer Fortschritt, wenn Zeitraum, Stichprobe und Messquelle mit der Ausgangsmessung vergleichbar sind. Wurden die Checkout-Fehler beispielsweise vor der Änderung zwei Wochen lang aus Live-Telemetrie erhoben, muss auch die Nachmessung vergleichbare Bestellarten und Lastzeiten abdecken. Sonst kann ein ruhigerer Zeitraum wie eine Verbesserung aussehen.

Erreicht die Maßnahme das Ziel nicht, wird nicht automatisch die Umsetzung als Erfolg verbucht. Die verantwortliche Person prüft, ob die Maßnahme unwirksam war, eine Abhängigkeit fehlte oder sich die Bedingungen verändert haben. Ein geändertes Ziel erhält eine dokumentierte Begründung und einen neuen Prüfzeitpunkt. So bleibt die ursprüngliche Baseline sichtbar, und die Organisation kann unterscheiden, ob sich das Ergebnis verbessert oder lediglich die Messlatte verschoben hat.

Auch ein bestätigter Gewinn braucht eine dauerhafte Zuständigkeit. Runbooks, Regressionstests und Lieferantenregeln müssen nach der Einführung aktualisiert und später erneut geprüft werden. Der CIR-Eintrag enthält deshalb Ausgangswert, Ziel, Messquelle, verantwortliche Person, Handlung und Prüftermin. Damit kann ein anderes Team die Entscheidung nachvollziehen und prüfen, ob der Gewinn unter normaler Last bestehen bleibt.

## Kontinuierliche Verbesserung im gesamten Value System

Kontinuierliche Verbesserung ist keine Aufgabe eines einzelnen Teams. **Governance**, **Aktivitäten der Wertschöpfungskette**, **Management Practices** und Services liefern Belege für ein priorisiertes **Continual Improvement Register (CIR)**. Benannte Verantwortliche und regelmäßige Prüfung sichern stetige Fortschritte statt unregelmäßiger Krisenaktionen.

Das CIR bleibt eine Arbeitsliste, wenn alle **zwei Wochen** drei Fragen beantwortet werden:

- Welche aktiven CIR-Punkte sind ihrem messbaren Ziel aus Schritt 3 nähergekommen?
- Welche abgeschlossenen Changes müssen noch in Schritt 6 gegen die Baseline aus Schritt 2 geprüft werden?
- Welche Incidenttrends, Auditbefunde oder Kundenbeschwerden verdienen einen neuen priorisierten CIR-Eintrag?

### Die Rückkehr der herbstlichen Verbesserungsschübe verhindern

Zeitlich begrenzte Taskforces umgehen normale Betriebsverantwortung, aktualisieren keine Runbooks und lösen sich nach dem Start auf. Schritt 7 verankert dagegen drei Gewohnheiten:

1. **Bestätigte Änderung standardisieren:** Nach dem Rückgang auf **2,7 %** CI/CD-Regressionstests, Supportskripte und Lieferantenprüfung aktualisieren, damit spätere Releases den Adressfehler nicht einführen.
2. **Vorher-Nachher-Belege teilen:** Die Baseline aus Schritt 2 neben dem in Schritt 6 bestätigten Rückgang der Supportanrufe veröffentlichen. Das schafft Vertrauen und ermutigt Frontline-Teams zu neuen CIR-Ideen.
3. **Veraltete Punkte schließen:** Verschieben sich Marktprioritäten oder wirkt eine Maßnahme nicht, den Eintrag mit dokumentierter Begründung schließen oder neu zuschneiden, statt das Register zu verstopfen.

### Verbesserung mit täglichen Service Practices verbinden

Das Modell ist kein Quartalsworkshop ohne Betriebsbezug. **Incident Management** liefert Fehlerzahlen, **Problem Management** Ursachenmuster, **Change Enablement** sichere Bereitstellungsfenster und **Service Level Management** Rückmeldungen zur Konsumentenerfahrung. So bleibt das **CIR** an Betriebsbelegen ausgerichtet statt an Vermutungen der Führung.

:::predict Vorhersage: Ein Team spart zwei Wochen, indem es die Baseline der Bereitstellungsfehler nicht misst. Nach Einführung eines neuen Bestellbildschirms erklärt es die Änderung zur „großen Verbesserung“, weil Mitarbeitende das Formular übersichtlicher finden. Welche zwei Schritte des Modells wurden verletzt?
**Schritt 2 („Wo stehen wir jetzt?“, Baseline erfassen)** und **Schritt 6 („Haben wir das Ziel erreicht?“, Liveergebnisse objektiv mit Baseline und Ziel vergleichen).** Ein Eindruck am Starttag belegt ohne Vorher-Nachher-Daten keine messbare Verbesserung.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-4.6
- Die **sieben Schritte** in der richtigen Reihenfolge kennen: Vision klären, Istzustand erfassen, Ziel bestimmen, Weg planen, handeln, Ergebnis prüfen und Schwung erhalten.
- **Baselinebelege** vor einer Änderung und danach den **Vergleich bestätigter Liveergebnisse** verlangen, statt nur den Projektstart zu feiern.
- Ein gepflegtes **Continual Improvement Register (CIR)** mit Verantwortlichen und Prüfungsrhythmus nutzen, um Gewinne im gesamten Value System zu erhalten.

### Ähnliche Prüfungsoptionen zu itil-4.6 unterscheiden

- Antworten ablehnen, die von der Beschwerde direkt zur Lösung springen, ohne in **Schritt 1** den strategischen Zweck oder in **Schritt 2** eine objektive Baseline festzulegen.
- Go-live und subjektive Eindrücke sind kein Abschlussbeleg. In **Schritt 6** werden Liveergebnisse nach der Einführung mit der Ausgangsbaseline verglichen.
- Antworten bevorzugen, die bestätigte Gewinne in tägliche Standards übernehmen und über ein priorisiertes **CIR** den nächsten Zyklus beginnen (**Schritt 7**).
:::
