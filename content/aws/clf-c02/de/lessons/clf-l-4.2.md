---
id: clf-l-4.2
exam: clf-c02
lang: de
title: "Abrechnung und Kostenmanagement: Budgets, Cost Explorer, Pricing Calculator, Organizations und Tags"
summary: "Kosten vor dem Aufbau schätzen, vor Budgetüberschreitungen warnen, im Nachhinein analysieren und eine gemeinsame Rechnung mit AWS Organizations und Cost Allocation Tags auf viele Konten und Projekte aufteilen."
---

## Szenario

Die IT-Abteilung einer Universität hostet Projekte für 30 Forschungsgruppen auf AWS. Jede Gruppe besitzt ein eigenes Konto und eigene Fördermittel. Im letzten Monat ließ eine Gruppe über ein langes Wochenende ein GPU-Cluster laufen und verbrauchte ihr gesamtes Quartalsbudget in vier Tagen. Niemand bemerkte es, bis die Rechnung eintraf. Der IT-Leiter erhält ein Ticket von der Finanzabteilung: „Geben Sie jeder Gruppe vor Projektstart eine Schätzung, eine Warnung, bevor das Geld ausgeht, einen monatlichen Bericht darüber, wer was ausgegeben hat, und eine einzige Rechnung, die wir fair aufteilen können.“

## Was Sie wissen müssen

### Vorher, währenddessen und danach

Kostenwerkzeuge lassen sich in eine einfache Zeitachse einordnen. Merken Sie sich, welches Tool wohin gehört.

| Zeitpunkt | Frage | Werkzeug |
|---|---|---|
| **Vor** dem Aufbau | Was wird das kosten? | **AWS Pricing Calculator** |
| **Während** des Monats | Drohen wir das Budget zu überschreiten? | **AWS Budgets** |
| **Nach** dem Zeitraum | Wohin floss das Geld, und wie ist der Trend? | **AWS Cost Explorer** |
| **Detail** für Analysen | Jede Einzelposition für eigene Berichte | **AWS Cost and Usage Report** und Datenexporte |
| **Struktur** | Wie gruppieren wir Konten und teilen die Rechnung auf? | **AWS Organizations**, Cost Allocation Tags, Cost Categories |

### AWS Pricing Calculator

**AWS Pricing Calculator** erstellt eine **Schätzung** für eine geplante Architektur. Sie fügen Dienste hinzu, wählen Regionen und geben die erwartete Nutzung ein, und das Tool zeigt monatliche und jährliche Kosten an. Sie können Positionen gruppieren, die Schätzung speichern und einen Link teilen. Da öffentliche Preise verwendet werden, funktioniert es, bevor irgendeine Ressource existiert. Jedem Forschungsantrag wird eine Schätzung beigefügt.

### AWS Budgets

Mit **AWS Budgets** legen Sie einen Kosten- oder Nutzungsbetrag fest und erhalten **Warnungen** per E-Mail oder Amazon SNS, wenn tatsächliche oder **prognostizierte** Ausgaben einen Schwellenwert überschreiten, etwa 80 Prozent des Monatsbetrags. Zu den Budgettypen zählen Kosten-, Nutzungs-, Savings-Plans- und Reserved-Instance-Budgets. **Budget Actions** können automatisch reagieren, beispielsweise indem sie eine restriktive IAM-Richtlinie anwenden oder bestimmte EC2-Instances stoppen. Eine Prognosewarnung hätte das GPU-Cluster bereits am ersten Tag erkannt.

### AWS Cost Explorer

**Cost Explorer** zeigt vergangene Kosten und Nutzung in Diagrammen und Tabellen, mit Filtern und Gruppierungen nach Dienst, Konto, Region, Tag und weiteren Kriterien. Der Dienst prognostiziert zukünftige Ausgaben und bietet Empfehlungen für Right-Sizing und Savings Plans. Nutzen Sie ihn für Fragen wie „Warum ist die Rechnung gestiegen?“ und „Welches Konto oder Tag hat am meisten ausgegeben?“.

### Detaillierte Abrechnungsdaten

Der **AWS Cost and Usage Report (CUR)** liefert die detailliertesten Kosten- und Nutzungsdaten, Zeile für Zeile, in einen S3-Bucket. Teams fragen ihn mit Amazon Athena ab oder laden ihn für eigene Berichte in ein BI-Werkzeug wie Amazon Quick.

### AWS Organizations und Consolidated Billing

**AWS Organizations** fasst Konten unter einem **Management Account** zusammen.

- **Consolidated Billing** bietet eine einzige Rechnung und eine Zahlungsmethode für alle Mitgliedskonten. Die Nutzung wird für Mengenrabattstufen zusammengeführt, und Rabatte aus Reserved Instances und Savings Plans können geteilt werden.
- **Organizational Units (OUs)** gruppieren Konten, beispielsweise „Research“ und „Teaching“.
- **Service Control Policies (SCPs)** legen die maximal zulässigen Berechtigungen für Konten in einer OU fest, zum Beispiel „keine GPU-Instance-Typen in der OU Teaching“.

### Cost Allocation Tags

Ein **Tag** ist eine Kennzeichnung aus Schlüssel und Wert, etwa `project=genomics-lab`. Um Tags in der Abrechnung zu nutzen, **aktivieren** Sie sie als **Cost Allocation Tags** in der Billing-and-Cost-Management-Konsole. Aktivierte Tags erscheinen im Cost Explorer und im Cost and Usage Report. Es gibt zwei Arten:

- **AWS-generierte** Tags wie `aws:createdBy`.
- **Benutzerdefinierte** Tags, die Sie selbst erstellen und zuweisen.

Tags gelten nicht rückwirkend für vergangene Kosten, aktivieren Sie sie also frühzeitig. **Cost Categories** gruppieren Kosten nach Regeln, etwa alle Konten und Tags, die zu einer Fakultät gehören.

## So funktioniert es in der Praxis

Der IT-Leiter richtet die Kostenkontrollen ein.

```text
Struktur
  Management Account: uni-billing (keine Workloads)
  OU Research: 30 Gruppenkonten
  OU Teaching: Kurskonten
  SCP auf Teaching: GPU-Instance-Familien verweigern
Tags (als Cost Allocation Tags aktiviert)
  project, grant-id, owner
Pro Gruppe
  Pricing-Calculator-Schätzung dem Antrag beigefügt
  Monatliches Kostenbudget = Förderbetrag / 12
    Warnung 1: tatsächlich > 50 Prozent  -> Gruppenleitung
    Warnung 2: Prognose > 100 Prozent    -> Gruppenleitung und IT
    Aktion: bei tatsächlich 100 Prozent Richtlinie deny-new-instances anwenden
Monatlich
  Cost-Explorer-Bericht gruppiert nach Konto und grant-id
  CUR in S3, Athena-Abfrage für die Aufteilung in der Finanzabteilung
```

### Ein Budget über die CLI erstellen

```text
aws budgets create-budget --account-id 111122223333 --budget file://budget.json --notifications-with-subscribers file://alerts.json
```

Die Budgetdatei legt Betrag, Zeiteinheit (monatlich) und Kostenfilter fest. Die Warnungsdatei nennt Schwellenwerte, ob sie für tatsächliche oder prognostizierte Kosten gelten, sowie die E-Mail- oder SNS-Abonnenten. In der Konsole bietet **Budgets** und dann **Create budget** Vorlagen, darunter ein **Zero spend budget**, das warnt, sobald überhaupt erste Kosten anfallen.

### Den GPU-Vorfall neu durchspielen

Mit der neuen Einrichtung startet das GPU-Cluster am Freitagabend. Bis Samstagmorgen überschreitet die Prognose 100 Prozent des Monatsbudgets, sodass Gruppenleitung und IT eine E-Mail erhalten. Reagiert niemand, wendet die Budget Action die Deny-Richtlinie an, sobald die tatsächlichen Ausgaben das Budget erreichen, und neue Instances können nicht mehr starten. Das Wochenende kostet nur noch einen Bruchteil des früheren Betrags.

### Die Rechnung aufteilen

Die Finanzabteilung erhält eine konsolidierte Rechnung. Der nach `grant-id` gruppierte Cost-Explorer-Bericht zeigt den Anteil jeder Förderung, und die CUR-Abfrage liefert die Einzelpositionen, die Prüfer verlangen. Ressourcen ohne Tag erscheinen als „No tag“, und der IT-Leiter geht ihnen jeden Monat nach.

## Häufige Fehler

- **Cost Explorer einsetzen, um Budgetüberschreitungen zu verhindern.** Er analysiert vergangene Ausgaben; Budgets warnt und greift ein, bevor das Geld aufgebraucht ist.
- **Vom Pricing Calculator tatsächliche Kosten erwarten.** Er schätzt geplante Kosten; tatsächliche Kosten stehen im Cost Explorer und auf der Rechnung.
- **Ressourcen taggen, die Tags aber nie aktivieren.** Nur aktivierte Cost Allocation Tags erscheinen in Abrechnungswerkzeugen.
- **Workloads im Management Account betreiben.** Nutzen Sie es ausschließlich für Abrechnung und Governance.
- **Annehmen, Consolidated Billing führe Konten zusammen.** Die Konten bleiben getrennt; nur Abrechnung und Rabatte werden gebündelt.

## Prüfungsschwerpunkt

- Pricing Calculator, Budgets, Cost Explorer oder den Cost and Usage Report für eine beschriebene Anforderung wählen.
- Consolidated Billing, Mengenrabatte und geteilte Einsparungen in AWS Organizations erklären.
- Wissen, dass Cost Allocation Tags aktiviert werden müssen, um in Abrechnungswerkzeugen zu erscheinen.
- Budgetwarnungen für tatsächliche und prognostizierte Ausgaben sowie Budget Actions erkennen.
- SCPs als Möglichkeit identifizieren, einzuschränken, was Konten in einer Organisation tun dürfen.

## Zusammenfassung

- Pricing Calculator schätzt vor dem Aufbau; Budgets warnt während des Monats; Cost Explorer analysiert danach.
- Der Cost and Usage Report liefert die detailliertesten Daten auf Einzelpositionsebene.
- AWS Organizations bietet eine gemeinsame Rechnung, gebündelte Mengenrabatte und geteilte Nachlässe über Konten hinweg.
- Aktivierte Cost Allocation Tags teilen Kosten nach Projekt, Team oder Förderung auf.
- SCPs und Budget Actions ergänzen Leitplanken, die überhöhte Ausgaben vor der Rechnung stoppen.
