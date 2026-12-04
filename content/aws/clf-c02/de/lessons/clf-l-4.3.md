---
id: clf-l-4.3
exam: clf-c02
lang: de
title: "Technische Ressourcen und AWS-Support-Pläne"
summary: "Die aktuellen AWS-Support-Pläne, Trusted Advisor und AWS Health, Partner und AWS Marketplace, wo Sie Dokumentation und Antworten aus der Community finden und wie Sie Missbrauch melden."
---

## Szenario

Eine Einzelhandelskette betreibt ihr Kassensystem auf AWS. Im letzten Monat musste ein Datenbankproblem um 3 Uhr morgens bis zum Morgen warten, weil das Unternehmen nur Basic Support hatte und bei AWS niemand für einen technischen Fall erreichbar war. Die Filialen verloren vier Stunden lang Kartenzahlungen. Der CTO wünscht sich nun technische Hilfe rund um die Uhr für die Produktion, einen benannten Ansprechpartner bei AWS für Architekturprüfungen vor dem Weihnachtsgeschäft, eine Übersicht über AWS-seitige Vorfälle mit Auswirkungen auf die eigenen Ressourcen sowie eine Liste, wo Entwickler vor dem Eröffnen eines Support-Falls nachsehen sollen. Der Cloud-Manager erhält das Ticket.

## Was Sie wissen müssen

### AWS-Support-Pläne (aktuelles Angebot)

| Plan | Wichtigste Leistungen |
|---|---|
| **Basic** | Für jedes Konto enthalten. Hilfe zu Konto und Abrechnung, Erhöhung von Service Quotas, Dokumentation, Whitepaper, AWS re:Post, grundlegende Trusted-Advisor-Prüfungen, AWS Health Dashboard |
| **AWS Business Support+** | Technische Unterstützung rund um die Uhr (24x7) mit KI-gestützter Hilfe, die Ihre Umgebung kennt, sowie Zugang zu AWS-Technikern. Alle Trusted-Advisor-Prüfungen |
| **AWS Enterprise Support** | Alles oben Genannte plus ein benannter **Technical Account Manager (TAM)**, schnellere Reaktionszeiten bei geschäftskritischen Fällen und inklusive AWS Security Incident Response |
| **AWS Unified Operations** | Die höchste Stufe für unternehmenskritischen Betrieb mit engster Zusammenarbeit |

AWS hat angekündigt, dass die älteren Pläne **Developer**, **Business** und **Enterprise On-Ramp** am 1. Januar 2027 enden. Älteres Lernmaterial, das diese Pläne aufführt, ist für neue Kunden nicht mehr aktuell.

### Den passenden Plan auswählen

| Bedarf | Niedrigster passender Plan |
|---|---|
| Nur Abrechnungsfragen und Quota-Erhöhungen | Basic |
| Technische Supportfälle rund um die Uhr für die Produktion | Business Support+ |
| Ein benannter TAM und proaktive Architekturprüfungen | Enterprise Support |
| Unternehmenskritischer Betrieb mit engster Zusammenarbeit | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** prüft Ihre AWS-Umgebung und gibt Empfehlungen, wenn Möglichkeiten bestehen, Geld zu sparen, Systemverfügbarkeit und Leistung zu verbessern oder Sicherheitslücken zu schließen. Zu den Kategorien gehören Kostenoptimierung, Leistung, Sicherheit, Fehlertoleranz, Service Limits (Quotas) und operative Exzellenz. Basic enthält einen Kernsatz an Prüfungen; Business Support+ und höhere Pläne erhalten alle Prüfungen und können sie über die AWS Support API nutzen.

### AWS Health

**AWS Health** bietet fortlaufende Transparenz über den Zustand Ihrer Ressourcen und der von Ihnen genutzten AWS-Dienste. Das **AWS Health Dashboard** zeigt Ereignisse an, die Ihr Konto betreffen, etwa einen Ausfall in einer AZ, geplante Wartungen oder erforderliche Maßnahmen, sowie den allgemeinen Dienststatus. Die **AWS Health API** ermöglicht automatisierte Reaktionen, zum Beispiel das Weiterleiten von Ereignissen an Amazon EventBridge und weiter in einen Chat-Kanal.

### Antworten finden, bevor Sie einen Fall eröffnen

| Ressource | Was sie bietet |
|---|---|
| **AWS-Dokumentation** und **Whitepaper** | Offizielle Referenz für jeden Dienst sowie Architekturleitfäden |
| **AWS Prescriptive Guidance** | Erprobte Strategien, Leitfäden und Muster für Migrationen und Architekturen |
| **AWS Knowledge Center** | Antworten auf die häufigsten Supportfragen |
| **AWS re:Post** | Fragen und Antworten aus der Community unter Beteiligung von AWS-Experten |
| **AWS Blogs** und **AWS Skill Builder** | Neuigkeiten, Beispiele und Schulungen |

### Partner und Marketplace

- Das **AWS Partner Network (APN)** umfasst **Systemintegratoren** (Beratungspartner, die Workloads entwerfen, migrieren und betreiben) sowie **Independent Software Vendors (ISVs)**, die Software verkaufen, die auf AWS läuft oder sich in AWS integriert. Partner erhalten Schulungen, Zertifizierungen und weitere Vorteile.
- **AWS Marketplace** ist ein kuratierter digitaler Katalog mit Software, Daten und Diensten von Drittanbietern, die Sie auf AWS finden, kaufen, bereitstellen und verwalten können. Die Gebühren erscheinen auf Ihrer AWS-Rechnung, und der Dienst bietet Werkzeuge für Kostenmanagement, Governance und Berechtigungen.
- **AWS Professional Services** und **AWS Solutions Architects** sind AWS-eigene Experten für größere Projekte und Designberatung.

### Missbrauch melden

Wenn AWS-Ressourcen für Missbrauch genutzt werden, etwa Spam, Port-Scanning, Denial of Service oder illegale Inhalte, melden Sie dies dem **AWS Trust and Safety Team**, unabhängig davon, ob es sich um Ihre eigenen Ressourcen oder die eines anderen Kunden handelt.

## So funktioniert es in der Praxis

Der Cloud-Manager hält die Support-Entscheidung fest.

```text
Anforderung                              Antwort
Technische 24x7-Hilfe für den Checkout   AWS Business Support+ (Minimum)
Benannter Kontakt für Architekturreviews AWS Enterprise Support (TAM)
AWS-seitige Vorfälle für unsere Systeme  AWS Health Dashboard, Events an EventBridge
Prüfungen zu Kosten, Sicherheit, Limits  Trusted Advisor, voller Umfang mit bezahltem Plan
Entscheidung: Enterprise Support für das Produktionskonto
```

### Einen Fall um 3 Uhr morgens eröffnen

Mit dem neuen Plan öffnet der Bereitschaftstechniker das **Support Center**, wählt technischen Support, den Dienst (Amazon RDS) und den Schweregrad, der den Auswirkungen auf die Produktion entspricht. Der Fall lässt sich auch über die CLI eröffnen:

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

Die von diesem Befehl genutzte AWS Support API setzt einen kostenpflichtigen Support-Plan voraus.

### AWS-Health-Ereignisse weiterleiten

Das Team erstellt eine EventBridge-Regel, die AWS-Health-Ereignisse für RDS und EC2 erkennt und an ein SNS-Topic für den Bereitschaftskanal sendet. Wenn AWS eine Wartung auf einem Datenbank-Host plant, sieht das Team dies Tage im Voraus statt erst während des Vorfalls.

### Die erste Anlaufstelle für Entwickler

Bevor Entwickler einen Fall eröffnen, prüfen sie das AWS Health Dashboard auf ein AWS-seitiges Ereignis, danach das Knowledge Center und die AWS-Dokumentation zur Fehlermeldung und anschließend re:Post. Die Architekturprüfung für das Weihnachtsgeschäft wird mit dem TAM vereinbart, der zudem eine gemeinsame Durchsicht der Trusted-Advisor-Ergebnisse organisiert.

## Häufige Fehler

- **Technische Supportfälle im Plan Basic erwarten.** Basic deckt Hilfe zu Konto und Abrechnung ab; technischer Support erfordert einen kostenpflichtigen Plan.
- **Einen TAM in Business Support+ erwarten.** Ein benannter TAM ist ab Enterprise Support enthalten.
- **Alte Plannamen verwenden.** Developer, Business und Enterprise On-Ramp laufen aus; lernen Sie das aktuelle Angebot.
- **Trusted Advisor mit AWS Health verwechseln.** Trusted Advisor prüft Ihre Konfiguration; AWS Health meldet AWS-Ereignisse, die Sie betreffen.
- **Missbrauch nur über einen Supportfall melden.** Missbrauchsmeldungen gehören an das AWS Trust and Safety Team.

## Prüfungsschwerpunkt

- Die aktuellen AWS-Support-Pläne vergleichen und den niedrigsten Plan wählen, der eine Anforderung erfüllt.
- Wissen, was Trusted Advisor prüft und welche Pläne den vollständigen Satz an Prüfungen erhalten.
- Das AWS Health Dashboard und die AWS Health API für Ereignisse erkennen, die Ihre Ressourcen betreffen.
- Dokumentation, Prescriptive Guidance, Knowledge Center und re:Post als Selbsthilferessourcen identifizieren.
- Die Rollen des APN, von Systemintegratoren, ISVs, AWS Marketplace und dem Trust and Safety Team erklären.

## Zusammenfassung

- Aktuelle Pläne: Basic, Business Support+, Enterprise Support und Unified Operations.
- Business Support+ ergänzt technische 24x7-Hilfe; Enterprise Support ergänzt einen benannten TAM.
- Trusted Advisor empfiehlt Verbesserungen für Kosten, Leistung, Sicherheit, Fehlertoleranz und Limits.
- AWS Health zeigt AWS-Ereignisse mit Bezug zu Ihrem Konto an und kann Automatisierungen auslösen.
- Partner, Marketplace, Dokumentation, re:Post und das Trust and Safety Team vervollständigen die Ressourcen.
