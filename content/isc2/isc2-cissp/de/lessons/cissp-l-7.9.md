---
id: cissp-l-7.9
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-7.9
lang: de
title: Change-Management-Prozesse verstehen und daran mitwirken
summary: Wie Änderungen beantragt, bewertet, genehmigt, getestet, umgesetzt, dokumentiert und überprüft werden, die Arten von Änderungen, die
  Rolle des Change Advisory Board und wo Sicherheit in jedem Schritt eingebunden ist.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/configuration_control
  title: Configuration control (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - configuration control
- url: https://csrc.nist.gov/pubs/sp/800/128/upd1/final
  title: SP 800-128, Guide for Security-Focused Configuration Management (NIST)
  checked: 2026-11-25
  expect:
  - configuration management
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
Ein Ausfall am Freitagabend legt den Checkout eines Online-Händlers für drei Stunden lahm. Die Ursache: Ein Netzwerktechniker änderte eine Firewall-Regel, um einem Entwickler beim Testen eines neuen Zahlungsanbieters zu helfen. Die Änderung wurde nicht protokolliert, niemand sonst hat sie überprüft, sie wurde direkt in der Produktion vorgenommen, und die alte Regel zum Schutz der Datenbank wurde versehentlich entfernt. Als der Techniker versuchte, sie rückgängig zu machen, konnte er sich nicht an die genaue vorherige Einstellung erinnern. Am Montag bittet der CIO die Leitungen von Sicherheit und Betrieb zu erklären, wie Änderungen gehandhabt werden sollten und wie sich die Sicherheit einbringt. Die Antwort ist ein Change-Management-Prozess, der schnell genug für die Nutzung und streng genug ist, um wirksam zu sein.
:::

## Was Sie wissen müssen

### Warum Change Management

Die meisten Ausfälle und viele Sicherheitsvorfälle folgen auf eine Änderung. **Change Management** macht Änderungen sichtbar, überprüfbar und umkehrbar. NIST nennt die verwandte Disziplin **Configuration Control** (Konfigurationskontrolle): den Prozess zur Steuerung von Änderungen an Hardware, Firmware, Software und Dokumentation, sodass Systeme vor, während und nach der Umsetzung vor unzulässigen Änderungen geschützt sind. Für die Sicherheit ist das aus zwei Gründen wichtig: Ungeprüfte Änderungen können Lücken öffnen, und nicht dokumentierte Änderungen machen es unmöglich, legitime Änderungen von denen eines Angreifers zu unterscheiden.

### Der Änderungsprozess

| Schritt | Was passiert | Rolle der Sicherheit |
|---|---|---|
| Antrag (Request) | Ein Antragsteller beschreibt Änderung, Grund, betroffene Systeme und Zeitplan | Anträge müssen im System sein; keine "Änderungen auf dem Flur" |
| Bewertung (Assess) | Auswirkung, Risiko, Abhängigkeiten, Ressourcen, Rollback-Plan | Sicherheitsauswirkungsanalyse bei Änderungen an Kontrollen oder Daten |
| Genehmigung (Approve) | Die zuständige Instanz genehmigt risikobasiert | Sicherheitsprüfer oder CAB-Mitglied für relevante Änderungen |
| Testen (Test) | Änderung in einer Nicht-Produktionsumgebung getestet | Prüfen, ob Kontrollen weiterhin greifen; keine neue Exposition |
| Planen und kommunizieren | Änderungsfenster gewählt; betroffene Nutzer informiert | Konflikte mit Sicherheitsereignissen oder Change-Freezes vermeiden |
| Umsetzung (Implement) | Änderung durch autorisiertes Personal gemäß Plan durchgeführt | Funktionstrennung: Ausführender ist nicht alleiniger Genehmigender |
| Verifizierung (Verify) | Bestätigen, dass die Änderung funktioniert hat und nichts kaputt ging | Sicherheitseinstellungen und Überwachung verifizieren |
| Dokumentation (Document) | Aufzeichnungen aktualisiert: Konfiguration, CMDB, Diagramme | Baselines aktualisiert, damit Drift-Erkennung genau bleibt |
| Überprüfung (Review) | Nachbetrachtung nach Umsetzung, besonders bei fehlgeschlagenen oder Notfalländerungen | Erkenntnisse zu Sicherheitsauswirkungen |

### Arten von Änderungen

- **Standardänderungen**: risikoarme, wiederholbare, vorab genehmigte Änderungen mit dokumentiertem Verfahren, etwa das Hinzufügen eines Benutzers zu einer Standardgruppe oder das Ausrollen eines Routine-Patches. Sie laufen schnell durch.
- **Normale Änderungen**: fallweise bewertet und genehmigt, bei höherem Risiko oft durch ein **Change Advisory Board (CAB)**.
- **Notfalländerungen**: dringend erforderlich, um einen Dienst wiederherzustellen oder eine aktive Bedrohung zu beheben. Sie nutzen einen verkürzten Genehmigungsweg, oft ein Notfall-CAB aus wenigen Personen, und werden danach dokumentiert und überprüft. Notfall bedeutet nicht undokumentiert.

### Das Change Advisory Board

Ein CAB bringt Betrieb, Anwendungsverantwortliche, Sicherheit und Fachbereichsvertreter zusammen, um wesentliche Änderungen zu prüfen. Es prüft Risiko, Timing, Ressourcen und Konflikte. Ein CAB sollte sich auf riskante Änderungen konzentrieren; muss es jede triviale Änderung genehmigen, werden Mitarbeitende es umgehen.

### Sicherheitsauswirkungsanalyse

Bei Änderungen, die sicherheitsrelevante Teile eines Systems berühren, fragt eine **Sicherheitsauswirkungsanalyse (Security Impact Analysis)**: Beeinflusst die Änderung eine Kontrolle, legt sie eine neue Schnittstelle frei, verändert sie Datenflüsse, ändert sie Zugriffsrechte oder erfordert sie neue Überwachung? NIST SP 800-128 macht dies zu einem Standardschritt des sicherheitsorientierten Konfigurationsmanagements.

### Rollback-Pläne

Jede Änderung braucht einen Weg zurück: eine gespeicherte Konfiguration, einen Snapshot, eine vorherige Version des Codes oder ein dokumentiertes manuelles Verfahren. Der Plan enthält einen Entscheidungszeitpunkt: Wenn die Änderung bis dahin nicht funktioniert, wird zurückgerollt.

### Erkennung unautorisierter Änderungen

Change Management arbeitet mit Konfigurationsüberwachung zusammen. File Integrity Monitoring, Erkennung von Konfigurationsdrift und Cloud-Audit-Logs zeigen Änderungen; der Abgleich mit genehmigten Änderungsdatensätzen deckt unautorisierte Änderungen auf, die Fehler oder Angriffe sein können.

### Change Management in DevOps

In automatisierten Pipelines wandern viele Kontrollen in die Pipeline selbst: Änderungen erfolgen als Code, werden in Pull Requests durch Peers geprüft, automatisch getestet, per Richtlinie genehmigt und mit automatischem Rollback bereitgestellt. Die Prinzipien bleiben gleich: Sichtbarkeit, Prüfung, Testen und Nachvollziehbarkeit.

### Kennzahlen für das Change Management

Nützliche Kennzahlen zeigen, ob der Prozess das Unternehmen schützt, ohne es auszubremsen: der Prozentsatz der Änderungen, die Vorfälle verursacht haben, die Anzahl der Notfalländerungen im Vergleich zu normalen Änderungen, die Anzahl erkannter unautorisierter Änderungen und die durchschnittliche Zeit vom Antrag bis zur Umsetzung. Ein steigender Anteil an Notfalländerungen signalisiert oft schlechte Planung, während eine lange Genehmigungszeit dazu führt, dass der Prozess umgangen wird.

## So funktioniert es in der Praxis

### Wie die Firewall-Änderung hätte ablaufen sollen

```text
Antrag:     CHG-8812 Test-IPs des Zahlungsanbieters für Staging-API freigeben (nicht Produktion)
Bewertung:  Sicherheitsprüfung vermerkt: nur Staging; Datenbankregel muss unverändert bleiben;
            Regel läuft nach 14 Tagen ab
Genehmigung: Netzwerkleitung + Sicherheitsprüfer (normale Änderung, mittleres Risiko)
Test:       Regel in Staging-Firewall angewendet; Entwickler bestätigt Konnektivität
Umsetzung:  Dienstag 19:00-Fenster; Techniker wendet an; zweiter Techniker prüft den Diff
Verifizierung: Zahlungstest funktioniert; Scan bestätigt, dass Datenbank nicht aus dem Internet erreichbar ist
Dokumentation: Firewall-Regel-Baseline aktualisiert; Regel hat Verantwortlichen und Ablaufdatum
Überprüfung: keine erforderlich (erfolgreich, kein Vorfall)
Rollback:   gespeicherte Konfiguration von vor der Änderung; Wiederherstellungsbefehl dokumentiert
```

### Nach dem Ausfall

Der Händler ergänzt eine automatisierte Erkennung: Jede Firewall-Änderung ohne passendes Ticket löst innerhalb von Minuten einen Alarm im SOC aus. Standardänderungen werden erweitert, damit Routinearbeiten schnell ablaufen, was die wichtigste Ausrede für das Umgehen des Prozesses beseitigt.

:::predict Ein Firewall-Update stellte während eines Ausfalls den Dienst wieder her. Im Notfallticket fehlt jedoch der endgültige Regelsatz, und die üblicherweise prüfende Person war nicht verfügbar. Was sollte als Nächstes geschehen?
Die umsetzende Person sollte die tatsächliche Konfiguration und Belege zum Ausfall anhängen, die betroffenen Dienste benennen und zeitnah eine nachträgliche Prüfung durch die befugte verantwortliche Person anfordern. Das Team sollte die aktive Regel mit dem erforderlichen Mindestzugriff vergleichen, überflüssige Zugriffe entfernen und Folgeaufgaben sowie Genehmigung dokumentieren.
:::

Ein Änderungsdatensatz ist nur dann nützlich, wenn er den tatsächlichen Umfang beschreibt und Prüfenden genügend Informationen für eine Entscheidung gibt. Beim Firewall-Wechsel sollte der Antrag den geschäftlichen Bedarf, Quelle und Ziel, Dienst, verantwortliche Person, Dauer und abhängige Systeme nennen. Bei der Sicherheitsprüfung ist festzustellen, ob der vorgeschlagene Zugriff weiter reicht als nötig und ob seine Nutzung protokolliert werden kann. Ein Testplan sollte das erwartete Ergebnis und die prüfende Person benennen. Ein Rollback-Plan muss im selben Änderungsfenster umsetzbar sein und eine bekannte Konfigurationsversion sowie die Befugnis zur Wiederherstellung festlegen. Nach der Umsetzung ist die aktive Konfiguration mit dem genehmigten Antrag abzugleichen und durch Belege zu ergänzen. Erzwingt ein Ausfall eine Notfallmaßnahme, sind der Grund und die tatsächlich vorgenommene Änderung so bald wie möglich zu dokumentieren. Eine spätere Prüfung sollte sowohl die Wiederherstellung des Dienstes als auch die Einhaltung der Richtlinien kontrollieren. So begrenzt das Änderungsmanagement Risiken und ermöglicht zugleich notwendige Arbeiten.

:::warning Häufige Fehler
- **Nicht dokumentierte Änderungen.** Sie verursachen Ausfälle und verbergen Angriffe.
- **Kein Rollback-Plan.** Ohne den vorherigen Zustand dauert die Wiederherstellung Stunden.
- **CAB für alles.** Langsame, bürokratische Prozesse werden umgangen; nutzen Sie Standardänderungen.
- **Notfall als Ausrede.** Auch Notfalländerungen brauchen Aufzeichnungen und eine Überprüfung.
- **Sicherheitsauswirkungen ignorieren.** Änderungen an Kontrollen, Zugriffen und Datenflüssen brauchen einen Sicherheitsblick.
- **Baselines und Dokumentation nicht aktualisieren.** Drift-Erkennung meldet dann genehmigte Änderungen oder übersieht echte.
:::

:::exam-lens Prüfungsschwerpunkt
- Die Schritte des Change Managements in die richtige Reihenfolge bringen und jeden erklären.
- Standard-, normale und Notfalländerungen unterscheiden.
- Die Rolle des CAB und die Rolle der Sicherheit im Change Management beschreiben.
- Sicherheitsauswirkungsanalyse und Rollback-Planung erklären.
- Change Management mit Konfigurationsmanagement und der Erkennung unautorisierter Änderungen verknüpfen.
:::

## Zusammenfassung

- Change Management macht Änderungen sichtbar, geprüft, getestet und umkehrbar.
- Schritte: Antrag, Bewertung, Genehmigung, Testen, Umsetzung, Verifizierung, Dokumentation und Überprüfung.
- Standardänderungen sind vorab genehmigt; normale Änderungen werden bewertet; Notfalländerungen sind schnell, aber dennoch dokumentiert.
- Die Sicherheit wirkt durch Auswirkungsanalyse, Genehmigungen und Verifizierung mit.
- Jede Änderung braucht einen Rollback-Plan mit einem Entscheidungszeitpunkt.
- Vergleichen Sie erkannte Änderungen mit genehmigten Datensätzen, um unautorisierte Änderungen zu finden.
