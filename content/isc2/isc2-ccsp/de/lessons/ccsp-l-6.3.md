---
id: ccsp-l-6.3
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-6.3
lang: de
title: Audit-Prozesse und -Methoden für die Cloud
summary: 'Wie Audits sich an Cloud-Umgebungen anpassen: interne und externe Audit-Kontrollen, Herausforderungen für die Nachweisführung bei Virtualisierung
  und Cloud, SOC-, SSAE- und ISAE-Berichte samt Geltungsbereichsbeschränkungen, Gap-Analyse, Audit-Planung, ISMS, Richtlinien, Stakeholder und
  stark regulierte Branchen.'
origin: ai-draft
sources:
- url: https://www.iso.org/standard/27001
  title: ISO/IEC 27001
  checked: 2026-11-24
  expect:
  - '27001'
- url: https://cloudsecurityalliance.org/star
  title: CSA STAR
  checked: 2026-11-24
  expect:
  - star
- url: https://www.pcisecuritystandards.org/standards/
  title: PCI Security Standards
  checked: 2026-11-24
  expect:
  - pci dss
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
Ein börsennotiertes Versicherungsunternehmen betreibt die Schadenbearbeitung in der Cloud. Der externe Abschlussprüfer benötigt Sicherheit über die allgemeinen IT-Kontrollen, die interne Revision plant ein Cloud-Sicherheitsaudit, und eine Aufsichtsbehörde fragt, wie das Unternehmen einen Anbieter prüft, den es nicht vor Ort besuchen kann. Der Cloud Security Manager muss dabei helfen, Audits zu planen, die in der Cloud funktionieren: welche Nachweise verwendet werden, wie Anbieterberichte zu lesen sind und wie Lücken geschlossen werden.
:::

## Was Sie wissen müssen

### Internes und externes Audit

- **Internes Audit (Interne Revision)** ist innerhalb der Organisation unabhängig von der operativen Leitung und berichtet dem Vorstand oder Prüfungsausschuss; es prüft, ob Kontrollen funktionieren, und berät zu Verbesserungen.
- **Externes Audit** wird von unabhängigen Gesellschaften durchgeführt, etwa Wirtschaftsprüfern oder Zertifizierungsstellen, und liefert Testate, Berichte oder Zertifikate.

Beide benötigen Nachweise sowohl über Kontrollen, die das Unternehmen selbst betreibt, als auch über Kontrollen, die der Anbieter betreibt.

### Herausforderungen für die Nachweisführung bei Virtualisierung und Cloud

Prüfer können Rechenzentren oder Hypervisoren des Anbieters nicht besichtigen, die Infrastruktur ändert sich ständig, Ressourcen sind kurzlebig und Verantwortlichkeiten sind geteilt. Lösungen: auf unabhängige Anbieterberichte stützen, kundenseitige Nachweise automatisiert erfassen (Konfigurationsexporte, Protokolle, Ergebnisse von Policy as Code), Kontrollen über einen Zeitraum statt einmalig prüfen und die Aufteilung der geteilten Verantwortung pro Dienst verstehen.

### Audit-Berichte

| Bericht | Standard | Inhalt |
|---|---|---|
| SOC 1 | SSAE 18 (USA), ISAE 3402 (international) | Kontrollen mit Relevanz für die Finanzberichterstattung der Kunden |
| SOC 2 | AICPA Trust Services Criteria | Sicherheit, Verfügbarkeit, Verarbeitungsintegrität, Vertraulichkeit, Datenschutz |
| SOC 3 | Dieselben Kriterien wie SOC 2 | Kurzer öffentlicher Bericht |
| Type I / Type II | | Konzeption zu einem Stichtag / Wirksamkeit im Betrieb über einen Zeitraum |
| ISO/IEC 27001-Zertifikat | ISO/IEC 27001 | Zertifiziertes ISMS für einen definierten Geltungsbereich |
| CSA STAR | CCM | Cloud-spezifische Selbstauskunft oder Bewertung durch Dritte |

**Einschränkungen des Geltungsbereichs**: Berichte decken definierte Dienste, Standorte und Zeiträume ab; **Carve-outs** schließen Unterdienstleister aus; **Complementary User Entity Controls (CUECs)** führen auf, was Kunden selbst umsetzen müssen. Lesen Sie diese Punkte, bevor Sie sich auf einen Bericht verlassen.

### Gap-Analyse

Eine **Gap-Analyse** vergleicht aktuelle Kontrollen mit einem Zielzustand (einem Standard, einer Vorschrift, einer Baseline) mithilfe von Kontrollanalysen, Baselines sowie **Risk and Control Self-Assessments**. Sie liefert eine Liste von Lücken mit Risikobewertungen und Maßnahmenplänen.

### Audit-Planung

Die Planung definiert Ziele, Geltungsbereich (Systeme, Anbieter, Standorte, Zeitraum), Kriterien (Rahmenwerke), Methodik (Interviews, Dokumentenprüfung, Tests, automatisierte Nachweise), Ressourcen, Zeitplan und Berichterstattung. Berücksichtigen Sie in der Cloud frühzeitig die Beschaffung von Anbieternachweisen und klären Sie mit den Prüfern, welche Anbieterberichte anerkannt werden.

### ISMS, Kontrollen und Richtlinien

Ein **Informationssicherheits-Managementsystem (ISMS)** (zum Beispiel nach ISO/IEC 27001) liefert die Struktur, die Audits prüfen: Risikobewertung, Richtlinien, Kontrollen, Überwachung, interne Audits und Managementbewertung. Richtlinien bestehen auf mehreren Ebenen: **organisatorische** (allgemeine Sicherheitsrichtlinie), **funktionale** (Zugriffskontrolle, Verschlüsselung, Incident Response) und **Cloud-Computing-Richtlinien** (freigegebene Anbieter, Datenablage, Leitplanken für Konten).

### Stakeholder und stark regulierte Branchen

Binden Sie Stakeholder frühzeitig ein: Fachverantwortliche, IT, Anbieterverantwortliche, Rechtsabteilung, Compliance und Prüfer. Stark regulierte Branchen stellen zusätzliche Anforderungen: **NERC CIP** für das nordamerikanische Verbundstromnetz, **HIPAA und HITECH** für US-Gesundheitsdaten, **PCI DSS** für Kartendaten sowie sektorale Finanzaufsichtsbehörden. Ein **verteiltes IT-Modell** über mehrere Länder hinweg bedeutet, dass Audits mehrere Rechtsräume und deren Vorschriften berücksichtigen müssen.

### Automatisierung als Audit-Nachweis nutzen

Prüfer akzeptieren zunehmend automatisierte Nachweise, wenn sie darauf vertrauen können, wie diese erzeugt werden: Ergebnisse aus Policy as Code, Konfigurationsexporte über APIs und Dashboards für kontinuierliche Compliance. Stimmen Sie mit den Prüfern ab, wie die Werkzeuge funktionieren, wer sie ändern darf und wie Ergebnisse aufbewahrt werden, und stellen Sie Skripte oder Tools unter Änderungskontrolle. Automatisierte Nachweise decken jede einzelne Ressource statt nur einer Stichprobe ab, was häufig Lücken aufdeckt, die manuelle Stichproben übersehen würden. Bewahren Sie von Menschen geprüfte Nachweise für Kontrollen auf, die Tools nicht erfassen können, etwa Zugriffsüberprüfungen und Managementfreigaben.

### Ein Praxisbeispiel: einen Bericht prüfen, bevor man ihm vertraut
Wenn ein SOC 2 Type 2-Bericht eines Anbieters eintrifft, sollte ein Prüfer vier Dinge kontrollieren, bevor er ihn ablegt. Erstens den Berichtszeitraum: Zwölf Monate sind üblich, und ein Bericht, der vor einem Jahr endete, hinterlässt eine Lücke, die ein Bridge Letter schließen sollte. Zweitens den Geltungsbereich: welche Dienste und Regionen enthalten sind. Drittens die Ausnahmen (Exceptions): getestete Kontrollen, die fehlgeschlagen sind, sowie die Stellungnahme des Anbieters. Viertens die Complementary User Entity Controls, die auflisten, was der Kunde selbst umsetzen muss, etwa die Überprüfung von Benutzerzugriffen. Diese Kundenkontrollen wandern anschließend in das eigene Kontrollset und den Audit-Plan des Kunden.

## So funktioniert es in der Praxis

Die Unterstützung der Audits durch den Manager:

1. **Anbieternachweise**: SOC 1 Type II für den Abschlussprüfer (die Schadenbearbeitung wirkt sich auf den Jahresabschluss aus), SOC 2 Type II und ISO/IEC 27001-Zertifikat für die interne Revision, abgeglichen mit den genutzten Regionen und Diensten; CUECs in das unternehmenseigene Kontrollset übernommen.
2. **Kundenseitige Nachweise**: automatisierte monatliche Exporte von IAM-Rollen, MFA-Status, Verschlüsselungseinstellungen, Protokollierungskonfiguration und Richtlinienkonformität; Change-Tickets verknüpft mit Infrastruktur-Commits.
3. **Gap-Analyse** gegen die Cloud-Sicherheitsrichtlinie des Unternehmens und ISO/IEC 27001: 11 Lücken gefunden (zum Beispiel keine vierteljährliche Zugriffsüberprüfung bei einem SaaS, fehlende Wiederherstellungstests von Backups bei zwei Systemen), jeweils mit zuständiger Person.
4. **Audit-Plan** für die interne Revision: Geltungsbereich Schadenplattform und zwei SaaS-Dienste, Zeitraum der letzten 12 Monate, Kriterien Unternehmensrichtlinie und CCM, Stichprobentests für Änderungen, Zugriffsüberprüfungen und Vorfälle.
5. **Antwort an die Aufsichtsbehörde**: Das Unternehmen erläutert das Abstützen auf unabhängige Berichte, sein vertragliches Prüf- und Informationsrecht, das eigene kontinuierliche Monitoring sowie seinen Exit-Plan.

Auszug aus der CUEC-Nachverfolgung:

```
Anbieter-SOC-2-CUEC: "Customers are responsible for reviewing user access to their tenant at least quarterly."
Unternehmenskontrolle: AC-REV-03 vierteljährliche SaaS-Zugriffsüberprüfung
Status: umgesetzt für 2 von 3 SaaS-Diensten -> Lücke G-07, verantwortlich: IAM-Leitung, fällig 2026-12-31
```

### Kontinuierliche Audit-Bereitschaft

Statt eines jährlichen Kraftakts sollten Nachweise fortlaufend fließen: Dashboards zum Kontrollstatus, automatisierte Exporte in einem Nachweis-Repository sowie regelmäßige Selbstbewertungen. Prüfer testen dann Stichproben, statt Screenshots hinterherzulaufen.

:::predict Nachweis prüfen: Eine prüfende Person erhält einen Kontrollbericht zur Plattform des Anbieters. Der Kunde verwaltet jedoch Identitätsgenehmigungen und Schlüsselrotation. Der Berichtszeitraum endete vor einer kürzlich erfolgten Dienständerung. Welche Nachweise sollte die prüfende Person anfordern?

Umfang, Zeitraum und Ausnahmen des Berichts sowie ergänzende Kundenkontrollen bestätigen. Anschließend Nachweise zu den Verantwortlichkeiten des Kunden und zur kürzlichen Änderung anfordern. Ein Anbieterbericht belegt weder, dass der Kunde seine eigenen Genehmigungen erteilt hat, noch dass eine spätere Änderung im Geltungsbereich blieb. Die Kontrollverantwortlichen im Modell der geteilten Verantwortung abgleichen und datierte Nachweise für die Lücke nach Ende des Berichtszeitraums prüfen. Dokumentieren, welche Schlussfolgerungen belegt sind und wo zusätzliche Zusicherungen erforderlich sind.
:::

:::warning Häufige Fehler
- **Sich auf einen Anbieterbericht verlassen, ohne den Geltungsbereich zu lesen.** Ihre Dienste oder Regionen könnten ausgeschlossen sein.
- **CUECs ignorieren.** Anbieterkontrollen setzen auf Ihren eigenen Kontrollen auf. Setzen Sie diese um.
- **Nur Stichtagsnachweise sammeln.** Die Cloud verändert sich ständig. Nutzen Sie Nachweise über einen Zeitraum hinweg.
- **Den falschen Bericht für den Zweck wählen.** Abschlussprüfer benötigen SOC 1; Sicherheitsprüfungen benötigen SOC 2 oder ISO.
- **Keine Einbindung von Stakeholdern.** Audits geraten ins Stocken. Binden Sie Verantwortliche frühzeitig ein.
- **Branchenvorschriften vergessen.** Stark regulierte Branchen stellen spezifische Zusatzanforderungen.
:::

:::exam-lens Prüfungsschwerpunkt
- Interne und externe Audits sowie deren Nutzung von Cloud-Nachweisen unterscheiden.
- Herausforderungen für die Nachweisführung bei Virtualisierung und Cloud erläutern.
- SOC 1, 2, 3, Type I und II, SSAE, ISAE, Geltungsbereichsbeschränkungen und CUECs kennen.
- Gap-Analysen durchführen und Audits anhand von ISMS und Richtlinien planen.
- Anforderungen stark regulierter Branchen wie NERC CIP, HIPAA, HITECH und PCI erkennen.
:::

## Zusammenfassung

- Cloud-Audits verbinden Anbieterberichte mit kundenseitigen Nachweisen.
- Lesen Sie Geltungsbereich, Carve-outs und CUECs sorgfältig.
- Gap-Analyse und Audit-Planung strukturieren die Arbeit.
- Ein ISMS und abgestufte Richtlinien geben Prüfern einen klaren Prüfungsrahmen.
- Kontinuierliche Nachweise machen Audits schneller und verlässlicher.
