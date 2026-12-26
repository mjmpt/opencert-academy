---
id: cissp-l-1.7
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.7
lang: de
title: 'Anforderungen an die Business Continuity: Umfang, Business Impact Analysis, MTD, RTO und RPO'
summary: Wie Sie ein BC-Programm starten, eine Business Impact Analysis durchführen und deren Ergebnisse in Wiederherstellungsziele übersetzen.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/34/r1/upd1/final
  title: SP 800-34 Rev. 1, Contingency Planning Guide (NIST)
  checked: 2026-11-23
  expect:
  - contingency planning
  - business impact analysis
- url: https://csrc.nist.gov/glossary/term/business_impact_analysis
  title: Business impact analysis, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - business impact analysis
- url: https://csrc.nist.gov/glossary/term/maximum_tolerable_downtime
  title: Maximum tolerable downtime, glossary (NIST CSRC)
  checked: 2026-11-23
  expect:
  - maximum tolerable downtime
- url: https://csrc.nist.gov/glossary/term/recovery_time_objective
  title: Recovery time objective (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - recovery time objective
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Szenario
Ein Online-Händler verlor im vergangenen Jahr sein Hauptrechenzentrum durch eine Überschwemmung für fünf Tage. Der Ausfall kostete Umsätze, löste Vertragsstrafen bei Lieferpartnern aus und beschädigte das Vertrauen. Der Vorstand verlangt nun einen Kontinuitätsplan, doch niemand kann sagen, wie lange jeder Prozess tatsächlich ausfallen darf, welche Systeme zuerst wiederhergestellt werden müssen oder wie viel Datenverlust das Unternehmen verkraften kann. Der Sicherheitsmanager wird beauftragt, die erste Phase zu leiten: den Umfang festlegen, eine Business Impact Analysis durchführen und deren Ergebnisse in messbare Kontinuitätsanforderungen überführen.
:::

## Was Sie wissen müssen

### Begriffe, die häufig verwechselt werden

- **Business Continuity (BC)**: Aufrechterhaltung kritischer Geschäftsprozesse oder deren schnelle Wiederherstellung während und nach einer Störung.
- **Business Continuity Plan (BCP)**: das dokumentierte Vorgehen für die Geschäftsseite einschließlich Personal, Räumlichkeiten, Lieferanten und Prozessen.
- **Disaster Recovery (DR)**: Wiederherstellung von IT-Diensten und Daten nach einem Katastrophenfall. DR ist ein Teilbereich von BC.
- **Continuity of Operations (COOP)**: der im Behördenumfeld gebräuchliche Begriff für eine vergleichbare Planung.
- **Krisenmanagement**: Führungsentscheidungen und Kommunikation während eines schwerwiegenden Ereignisses.

### Der Planungsprozess

NIST SP 800-34 beschreibt einen Notfallplanungsprozess. Ein paralleler Ablauf findet sich in ISO 22301. Die Schritte sind:

1. **Richtlinie und Governance**: Die Leitung verpflichtet sich, weist Rollen zu und genehmigt den Umfang.
2. **Umfang und Planungsteam**: Auswahl von Geschäftseinheiten, Standorten und Diensten sowie Bildung eines Teams aus Fachbereichen, IT, Gebäudemanagement, Rechtsabteilung, Personalwesen und Kommunikation.
3. **Business Impact Analysis (BIA)**.
4. **Auswahl der Wiederherstellungsstrategie**.
5. **Planentwicklung**.
6. **Schulung, Tests und Übungen**.
7. **Wartung**: Aktualisierung nach Änderungen.

### Business Impact Analysis

Die BIA identifiziert kritische Prozesse und misst, was bei deren Ausfall geschieht. Für jeden Prozess erheben Sie:

- Die Abhängigkeiten: Personen, Anwendungen, Daten, Lieferanten, Räumlichkeiten, Versorgungsinfrastruktur.
- Die Auswirkungen im Zeitverlauf: finanzielle Verluste, gesetzliche Strafen, Auswirkungen auf die Sicherheit von Menschen, Reputationsverlust, Kundenabwanderung.
- Die maßgeblichen Zeitgrenzen.

Die zentralen Ergebnisse sind Zeit- und Datenverlustziele.

| Begriff | Bedeutung | Wer legt ihn fest |
|---|---|---|
| Maximum tolerable downtime (MTD), auch maximum tolerable period of disruption (MTPD) | Der längste Ausfall, bevor das Überleben der Organisation oder zentrale Ziele gefährdet sind | Geschäftsverantwortliche anhand der Auswirkungsanalyse |
| Recovery time objective (RTO) | Die Zielzeit bis zur Wiederherstellung eines Prozesses oder Systems nach einer Störung | Unterhalb der MTD festgelegt |
| Recovery point objective (RPO) | Der maximal akzeptable Datenverlust, gemessen als Zeitspanne zurück bis zur letzten gültigen Kopie | Geschäftsverantwortliche |
| Work recovery time (WRT) | Zeit zur Datenprüfung und Wiederaufnahme des Normalbetriebs nach Rückkehr der Systeme | Betrieb |
| Minimum business continuity objective (MBCO) | Das während der Wiederherstellung mindestens akzeptable Leistungsniveau | Geschäftsverantwortliche |

Eine Grundbeziehung: RTO plus WRT müssen innerhalb der MTD liegen. Beträgt die MTD 24 Stunden, überschreiten eine RTO von 20 Stunden und eine WRT von 8 Stunden das Limit.

### Priorisierung

Ordnen Sie Prozesse nach ihrer Auswirkung und der kürzesten MTD. Kritische Prozesse werden zuerst wiederhergestellt. Abhängigkeiten sind entscheidend: Ein Bestellsystem benötigt Datenbank, Identitätsdienst, Netzwerk und Zahlungsgateway. Eine Wiederherstellung in der falschen Reihenfolge kostet wertvolle Zeit. Erfassen Sie außerdem Single Points of Failure und kritische Lieferanten.

### Risikoanalyse als Eingangsgröße

Die BIA zeigt, was wichtig ist. Die Risikoanalyse zeigt, was passieren kann. Zusammen prägen sie die Wahl der Strategien. Häufige Bedrohungen sind Naturereignisse, Stromausfälle, Cyberangriffe, Lieferantenausfälle, Pandemien und menschliches Versagen.

### Anforderungen, keine Lösungen

Kontinuitätsanforderungen sind Aussagen wie: „Bestellungen müssen innerhalb von vier Stunden nach einem Ausfall wieder angenommen werden, mit höchstens 15 Minuten Verlust an Transaktionen.“ Wie diese Ziele erreicht werden (Hot Site, Cloud-Region-Failover, manuelle Überbrückung), wird in der Strategiephase festgelegt, die in der Domäne Security Operations behandelt wird. In dieser Phase geht es darum, die Anforderungen korrekt zu ermitteln und abzustimmen.

### Rollen

Die Geschäftsleitung sponsert das Programm und genehmigt Budgets. Ein BC-Koordinator leitet die Planung. Prozessverantwortliche liefern Auswirkungsdaten und unterzeichnen die Zielwerte. Die IT liefert Angaben zur Wiederherstellungsfähigkeit. Die Rechtsabteilung berät zu Verpflichtungen. Die Kommunikation bereitet Meldungen für Mitarbeitende, Kunden und Aufsichtsbehörden vor.

## So funktioniert es in der Praxis

### Durchführung einer BIA für den Online-Händler

1. Befragen Sie Prozessverantwortliche mit einem kurzen Fragebogen: Was tun Sie, wer hängt davon ab, was passiert nach 1 Stunde, 4 Stunden, 24 Stunden, 3 Tagen, einer Woche.
2. Dokumentieren Sie Abhängigkeiten und manuelle Ausweichverfahren.
3. Schätzen Sie den Schaden für jedes Zeitintervall ab.
4. Vereinbaren Sie MTD, RTO und RPO pro Prozess.
5. Konsolidieren Sie die Ergebnisse und legen Sie sie der Geschäftsleitung zur Genehmigung vor.

Ein Ergebnis könnte wie folgt aussehen.

| Prozess | Schaden nach 4 h | Schaden nach 24 h | MTD | RTO | RPO | Zentrale Abhängigkeiten |
|---|---|---|---|---|---|---|
| Web-Bestellannahme | 120.000 | 900.000 | 24 h | 4 h | 15 min | Bestell-DB, Zahlungsgateway, Identitätsdienst |
| Lagerkommissionierung | 40.000 | 450.000 | 48 h | 12 h | 1 h | Lagersystem, Handscanner |
| Lohnabrechnung | 0 | 5.000 | 7 Tage | 3 Tage | 24 h | HR-System, Bankanbindung |
| Marketing-Website | 2.000 | 10.000 | 7 Tage | 2 Tage | 24 h | Webhosting |

Währungseinheiten dienen hier nur zur Veranschaulichung. Entscheidend ist die Struktur: Die Bestellannahme erhält die kürzesten Zielwerte und damit die kostenintensivste Wiederherstellungsstrategie.

### Zeitrechnung prüfen

```
Prozess:     Web-Bestellannahme
MTD:         24 h
RTO:         4 h  (Systeme wiederhergestellt)
WRT:         3 h  (Bestellungen abgleichen, testen, wieder öffnen)
Prüfung:     4 h + 3 h = 7 h, liegt unter 24 h. Puffer ist akzeptabel.
RPO 15 min:  erfordert Replikation oder Log-Shipping mindestens alle 15 min
```

Ein RPO von 15 Minuten schließt nächtliche Bandsicherungen als alleinigen Schutz aus. Es erfordert Replikation.

### Verknüpfung mit nachfolgenden Schritten

Die genehmigten Zielwerte fließen in die Auswahl der Wiederherstellungsstrategie, den Disaster-Recovery-Plan, Lieferantenverträge (Service Level Agreements müssen zur RTO passen) und das Testprogramm ein. Überprüfen Sie die BIA jährlich sowie bei Prozessänderungen.

### Auswirkungen in eine Wiederherstellungsanforderung überführen

Die verantwortliche Person für den Schaden bearbeitet den Zahlungsablauf mit den beteiligten Personen, Daten, Lieferanten und unterstützenden Diensten. Die Grenze von sechs Stunden ist eine geschäftliche Toleranz und wird daher zu einem RTO von höchstens sechs Stunden. Die Grenze von fünfzehn Minuten für Transaktionen wird zu einem RPO von höchstens fünfzehn Minuten. Anschließend prüft das Team die Abhängigkeiten: Ein Zahlungsdienst kann bereit sein, während Identitätsdienste, Netzwerkverbindungen oder ein Abwicklungspartner noch nicht verfügbar sind. Bei einer Wiederherstellungsübung sollten der gesamte Geschäftsprozess gemessen, die tatsächliche Wiederherstellungszeit und der wiederhergestellte Datenstand festgehalten und Korrekturmaßnahmen zugewiesen werden, wenn eines der beiden Ziele verfehlt wird.

:::predict Das Schadensteam kann höchstens sechs Stunden auf seinen Zahlungsdienst verzichten und kann maximal Transaktionen der letzten fünfzehn Minuten wiederherstellen. Welche Wiederherstellungsziele sollte das Team festhalten?
Das RTO auf höchstens sechs Stunden und das RPO auf höchstens fünfzehn Minuten festlegen. Bestätigen, dass die geschäftlich verantwortliche Person beide Ziele akzeptiert und der Wiederherstellungsentwurf sie erreichen kann. Diese Werte beschreiben unterschiedliche Grenzen: die verstrichene Wiederherstellungszeit und das Alter der wiederherstellbaren Daten.
:::

:::warning Häufige Fehler
- **Die BIA überspringen und zuerst Technik kaufen.** Am Ende haben Sie eine Hot Site für die Lohnabrechnung und keinen Schutz für die Bestellannahme.
- **RTO und MTD verwechseln.** Die RTO ist ein Zielwert, der unterhalb der MTD liegt, um einen Puffer zu lassen.
- **Die IT die Zielwerte festlegen lassen.** Der Fachbereich verantwortet Auswirkung und Toleranz. Die IT berät zur Machbarkeit.
- **Abhängigkeiten ignorieren.** Eine wiederhergestellte Anwendung ohne Identitätsdienst oder DNS ist weiterhin ausgefallen.
- **Personal und Räumlichkeiten vergessen.** Ein Plan, der Server wiederherstellt, aber keine Arbeitsplätze oder kein Personal dafür vorsieht, scheitert.
- **Den Plan als abgeschlossen betrachten.** Veränderungen im Geschäft machen alte BIAs unbrauchbar.
:::

:::exam-lens Prüfungsschwerpunkt
- Definieren Sie BC, DR, BIA, MTD, RTO, RPO und WRT und rechnen Sie mit ihnen.
- Wissen Sie, dass die BIA vor der Strategieauswahl steht und Geschäftsverantwortliche die Zielwerte festlegen.
- Priorisieren Sie Prozesse nach Auswirkung und kürzester tolerierbarer Ausfallzeit unter Berücksichtigung von Abhängigkeiten.
- Erkennen Sie die Verpflichtung der Geschäftsleitung und die Festlegung des Umfangs als erste Schritte.
- Wählen Sie Antworten, die Anforderungen aus geschäftlichen Auswirkungen ableiten, nicht aus technischen Vorlieben.
:::

## Zusammenfassung

- Kontinuitätsplanung beginnt mit der Verpflichtung der Geschäftsleitung, dem Umfang und einem bereichsübergreifenden Team.
- Die BIA ermittelt kritische Prozesse, Abhängigkeiten und die Folgen eines Ausfalls im Zeitverlauf.
- Die MTD ist das Limit, die RTO das Wiederherstellungsziel darunter, das RPO der zulässige Datenverlust und die WRT der Arbeitsaufwand nach Wiederherstellung der Systeme.
- Geschäftsverantwortliche genehmigen die Zielwerte, und die IT zeigt auf, was technisch umsetzbar ist.
- Anforderungen stehen an erster Stelle. Wiederherstellungsstrategien und DR-Pläne folgen danach.
- Überprüfen und testen Sie Kontinuitätsanforderungen in einem regelmäßigen Turnus.
