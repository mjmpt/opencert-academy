---
id: itil-l-7.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.2]
lang: de
title: "ITIL, PRINCE2 und Projektmanagement"
summary: "Erklären, warum Projektmanagement in ITIL wichtig ist und wie PRINCE2 den Produkt- und Servicelebenszyklus ergänzt."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks", "What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Enttäuschung nach dem Start eines Fallmanagementsystems
Ein Stadtrat führt über **neun Monate** ein Upgrade des Fallmanagementsystems als Projekt mit festem Budget durch. Das Projekt erreicht jeden Meilenstein pünktlich und innerhalb des Budgets, schließt sein Projektgremium und löst sich auf. **Drei Monate** später haben Frontline-Teams Schwierigkeiten mit Abläufen, die nicht zu den Schichtplänen passen. Dem Support fehlt eine Schulung, die spät aus dem Budget gestrichen wurde, um „im Kostenrahmen“ zu bleiben. Niemand kann belegen, ob die versprochenen Einsparungen des Business Case erreicht wurden. Das Projekt lieferte seine Outputs erfolgreich, doch der Service verfehlte die Ergebnisse, weil **Projektmanagement (PRINCE2)** und **Service Management (ITIL)** an der Übergabe getrennt waren.
:::

## Warum Projektmanagement und PRINCE2 ITIL ergänzen

Neue Angebote, Plattformwechsel und umfangreiche regulatorische Änderungen lassen sich selten allein durch den täglichen Betrieb umsetzen. Sie brauchen eine **temporäre Projektorganisation** mit begrenzter Finanzierung, klaren Meilensteinen und formeller Risikosteuerung. Genau das bietet **PRINCE2** ergänzend zum fortlaufenden ITIL-Produkt- und Servicelebenszyklus:

| Übergabe | PRINCE2-Fokus | ITIL-Fokus | Warum beides nötig ist |
|---|---|---|---|
| **Initiierung und Business Case** | Projektauftrag, Tragfähigkeit des Business Case, Rollen für Lenken, Managen und Liefern sowie Toleranzen für Kosten, Zeit, Umfang, Qualität, Risiko und Nutzen | Nachfrage entdecken, aktuelle Servicekennzahlen als Baseline aufnehmen, messbare Ergebnisse definieren | Finanzierung mit realen Ausgangswerten und Ergebnissen nach dem Start verbinden |
| **Kontrollierte Lieferung** | **Management by stages**, **manage by exception** innerhalb der Toleranzen und Fortsetzungsprüfung an Phasengrenzen | **Design, Acquire/Build und Transition**, Betriebsbereitschaft, Runbooks, Schulung und Lieferantenabdeckung | Umfangsdrift begrenzen, ohne Betriebsfähigkeit aus Budgetgründen zu streichen |
| **Übergabe und Abschluss** | **Closing a project:** Outputs, Dokumentation, offene Risiken und Lessons Learned formell übergeben | Abnahme durch **Service Owner**, Early Life Support, Incident-/Problembehandlung und laufender Betrieb | Verhindern, dass unvollständige Outputs bei unvorbereiteten Supportteams landen |
| **Nutzenrealisierung** | Zuständigkeit für den **Benefits Review Plan** nach Projektende übertragen | Liveergebnisse, Erfahrung und Kosten mit Baseline vergleichen und **Continual Improvement** speisen | Monate nach Auflösung des Projekts belegen, ob der erwartete Wert eintrat |

## Die Übergabe nach dem Go-live absichern

Der häufigste Fehler zwischen Projekt- und Serviceteams passiert bei **Projektabschluss**. Ein Projekt endet, wenn seine **Outputs** (konfigurierte Software, migrierte Daten, Runbooks und geschulte Mitarbeitende) in den Livebetrieb übernommen wurden. **Wert und Nutzen** entstehen aber erst *nach* dem Abschluss, wenn Menschen den geänderten Service über Monate mit ITIL Practices nutzen.

Wer im achten Monat Schulung, Monitoring oder Support-Runbooks streicht, um ein Projekt „im Budget“ zu halten, verlagert versteckte Kosten in den Betrieb. Werden **Betriebsbereitschaftsprodukte zu verpflichtenden PRINCE2-Phasentor-Artefakten** und vom empfangenden **Service Owner** mitunterzeichnet, schließt sich diese Lücke dauerhaft.

### PRINCE2-Toleranzen und Phasentore schützen Betriebsfähigkeit

Im Upgrade des Fallmanagementsystems verstärken sich **Management by exception** in PRINCE2 und die ITIL-Verantwortung für den Lebenszyklus:

- Bei der Initiierung stützt sich der **Business Case** auf ITIL-**Discover**-Baselines: aktuelle durchschnittliche Fallbearbeitungszeit, Überstunden des Personals und Nacharbeits-Fehlerrate statt optimistische Anbieterannahmen.
- An jeder **Phasengrenze** prüft der empfangende **Service Owner** Betriebsbereitschaftsprodukte: Vereinbarkeit mit Schichtplänen, geschultes Supportpersonal, getestete Rollbackverfahren und abgestimmte migrierte Daten. Erst danach wird die Fortsetzung bis zum endgültigen Cutover genehmigt.
- Drohen im achten Monat Kostendruck und gestrichene Schulung, verhindern **PRINCE2-Toleranzen**, dass Training still entfernt wird, um „im Budget“ zu erscheinen. Eine Überschreitung von Umfangs- oder Qualitätstoleranzen löst einen ausdrücklichen **Exception Report** an das Project Board aus. Dort werden Einsparungen beim Bau gegen mehrjährige Supportfolgen abgewogen.
- Bei **Closing a project** gehen Restrisiken, bekannte Fehler und **Benefits Review Plan** an den Service Owner. Der Wert wird **90 und 180 Tage** nach dem Start geprüft.

```text
Integrierte Übergabe von PRINCE2 und ITIL (Fallmanagement-Upgrade):
- Business Case:    aktuelle Fallzeit und Kosten messen; Begründung an Live-Serviceergebnisse binden
- Phasentore:       Schulung, Support-Runbooks und Schichtplanpassung verpflichtend prüfen
- Toleranzen:       Kosten-/Zeit-/Umfangsgrenzen lösen Eskalation vor Kürzung der Betriebsfähigkeit aus
- Projektabschluss: Service, offenes Risikoregister und Benefits Review Plan an Service Owner übergeben
- Nach Abschluss:   Nutzen nach 90 und 180 Tagen gegen Baseline prüfen; Lessons in Continual Improvement leiten
```

### Nutzenprüfung 90 Tage nach Projektabschluss durchführen

Drei Monate nach Auflösung des Projektgremiums vergleichen **Service Owner** und Business Sponsor die Ergebnisse mit der vor Projektstart dokumentierten Baseline:

1. **Ergebnisse vergleichen:** Aktuelle Fallbearbeitungszeit und Fehlerraten den Werten aus der Initiierung gegenüberstellen. So wird sichtbar, ob die versprochenen Einsparungen eingetreten sind.
2. **Betriebskosten und Stabilität prüfen:** Warteschlangen der Supporttickets, Konflikte mit Schichtplänen und Überstunden darauf prüfen, ob sie im erwarteten Betriebsbudget blieben oder nach Projektende anstiegen.
3. **An Continual Improvement übergeben:** Verbleibende Reibung aus Early Life Support und der 90-Tage-Prüfung mit benannten Verantwortlichen in das ITIL **Continual Improvement Register (CIR)** eintragen.

### Das „verwaiste Service“-Problem nach dem Projekt verhindern

Wenn sich ein temporäres Projektteam direkt nach dem Go-live auflöst, geht vor allem operative Verantwortung verloren. **Sechs Monate** später kommt eine neue gesetzliche Formularänderung, eine Datenbanklizenz wird fällig oder Schichtmuster ändern sich. Niemand weiß, wer Update oder Finanzierung verantwortet. Die Verbindung von **Closing a project** in PRINCE2 mit **Service Ownership** in ITIL stellt sicher, dass Budgetlinien, Lieferantenverträge, offene bekannte Fehler und Early-Life-Support-Punkte an einen dauerhaften Service Owner gehen, bevor das Project Board den Abschluss freigibt.

### Ähnliche Prüfungsoptionen zu itil-7.2 unterscheiden

Prüfungsfragen testen, ob temporäre Projektlieferung an dauerhafte Serviceverantwortung anschließt:

- **ITIL und PRINCE2 ergänzen sich:** PRINCE2 steuert temporäre Projekte mit Business-Case-Begründung, Management by stages, Toleranzen und Rollen zum Lenken, Managen und Liefern. ITIL steuert den laufenden Produkt- und Servicelebenszyklus.
- Aussagen ablehnen, nach denen **am Tag des Projektabschlusses bereits Wert realisiert ist**, oder Schulung, Runbooks und Rollbacktests still gestrichen werden dürfen, um Budgettoleranzen einzuhalten.
- Antworten bevorzugen, die an Phasentoren die Betriebsbereitschaft durch den **Service Owner** bestätigen lassen, offene Risiken, Dokumentation und Benefits Review Plan formell übergeben und den Nutzen nach dem Start gegen eine Baseline prüfen.

:::predict Vorhersage: Eine PRINCE2-Projektleitung liefert eine neue HR-Lohnplattform **zwei Wochen früher** und **5 % unter Budget**. Sie hat Supportschulung verschoben und Rollbacktests gestrichen, um den Termin zu halten. Kann die Organisation beim Projektabschluss den gesamten Wert als realisiert erklären?
**Nein.** Pünktliche, günstige Software-Outputs belegen nur die Projektlieferung. Ohne Betriebsbereitschaftsabnahme durch den Service Owner und spätere Nutzenprüfung gegen die Ausgangsbaseline ist Wert nicht belegt. Werden Betriebsfähigkeiten gekürzt, geht das Risiko direkt in den täglichen Servicebetrieb über.
:::

:::warning Häufige Fehler an der Projekt-Service-Nahtstelle
- **Wert am Go-live-Tag für realisiert erklären:** Projekte liefern Outputs; der Betrieb realisiert und belegt Nutzen über Zeit.
- **Schulung oder Runbooks fürs Projektbudget kürzen:** Kleine Einsparungen beim Bau können über Jahre Incidentkosten verursachen.
- **Projekt- und Servicegovernance getrennt führen:** Investitionsentscheidungen müssen Baukosten und mehrjährige Betriebskosten abwägen.
- **Baseline vor dem Projekt vergessen:** Ohne Vorhermessung kann die Nutzenprüfung keine Verbesserung belegen.
:::

:::exam-lens ITIL Foundation (Version 5), Checkpoints zu itil-7.2
- **ITIL arbeitet neben PRINCE2**: Projekte liefern begrenzte Änderungen sicher; ITIL steuert den laufenden Produkt- und Servicelebenszyklus.
- PRINCE2-Stärken kennen: **Business-Case-Begründung**, **Management by stages**, **manage by exception über Toleranzen** und klare Rollen für **Lenken, Managen und Liefern**.
- Über den Projektabschluss hinaus auf **formelle Betriebsübergabe an einen benannten Service Owner**, Betriebsbereitschaftsprodukte, **Nutzenprüfung gegen die Baseline** und Lessons Learned in Continual Improvement achten.
:::
