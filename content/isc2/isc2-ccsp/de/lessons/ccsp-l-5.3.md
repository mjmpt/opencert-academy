---
id: ccsp-l-5.3
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-5.3
lang: de
title: Betriebliche Kontrollen und Standards umsetzen
summary: 'Wie Betriebsstandards für den Cloud-Betrieb greifen: ITIL- und ISO/IEC-20000-1-Service-Management-Prozesse (Change-, Incident-, Problem-,
  Release-, Configuration-, Service-Level-, Availability-, Capacity-, Continuity- und Information-Security-Management) sowie Rahmenwerke wie NIST,
  ISO, COBIT, COSO, CIS Controls und HIPAA.'
origin: ai-draft
sources:
- url: https://www.iso.org/standard/70636.html
  title: ISO/IEC 20000-1 Service management
  checked: 2026-11-24
  expect:
  - 20000-1
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls
  checked: 2026-11-24
  expect:
  - cis controls
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
  title: NIST SP 800-53 Rev. 5
  checked: 2026-11-24
  expect:
  - security and privacy controls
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
Ein Managed Service Provider betreibt Cloud-Plattformen für 40 Kunden. Kunden fordern Nachweise für einen reifen Betrieb: wie Änderungen gesteuert werden, wie Vorfälle und Probleme behandelt werden, wie Service Levels gemessen werden und welchen Rahmenwerken der Anbieter folgt. Einige Kunden stammen aus dem Gesundheitswesen und fragen nach HIPAA; ein börsennotierter Kunde fragt nach Kontrollen für die Finanzberichterstattung. Der Sicherheitsmanager des Anbieters muss belegen, dass der Betrieb anerkannten Standards folgt.
:::

## Was Sie wissen müssen

### Service-Management-Standards

**ITIL** (ein Rahmenwerk aus Praktiken) und **ISO/IEC 20000-1** (eine zertifizierbare Norm für Service-Management-Systeme) definieren Prozesse für den Betrieb von IT-Diensten. Die für den Cloud-Sicherheitsbetrieb wichtigsten Prozesse:

| Prozess | Zweck | Sicherheitsbezug |
|---|---|---|
| Change Management (Change Enablement) | Änderungen bewerten, genehmigen und einplanen | Verhindert unautorisierte und riskante Änderungen |
| Continuity Management | Dienste bei Störungen am Laufen halten | BC- und DR-Pläne und -Tests |
| Information Security Management | Vertraulichkeit, Integrität, Verfügbarkeit schützen | Sicherheitsrichtlinien, Risikomanagement, Kontrollen |
| Continual Service Improvement | Dienste anhand von Messungen verbessern | Lehren aus Vorfällen und Audits |
| Incident Management | Dienst nach Unterbrechungen schnell wiederherstellen | Einheitliche Behandlung von Sicherheitsvorfällen |
| Problem Management | Grundursachen finden und beseitigen | Verhindert wiederkehrende Vorfälle |
| Release and Deployment Management | Releases planen und steuern | Getestete, freigegebene Releases mit Rollback |
| Configuration Management | Genaue Datensätze von Configuration Items (CMDB) pflegen | Wissen, was existiert; Baseline für Sicherheit |
| Service Level Management | Service Levels vereinbaren und messen | SLAs enthalten Sicherheits- und Verfügbarkeitsziele |
| Availability Management | Sicherstellen, dass Dienste Verfügbarkeitsziele erfüllen | Redundanz und Überwachung |
| Capacity Management | Ausreichende Kapazität sicherstellen | Ausfälle vermeiden, Missbrauch erkennen |

### Kontrollrahmenwerke

- **NIST**-Publikationen (SP 800-53 Kontrollen, Cybersecurity Framework) liefern Kontrollkataloge und Zielvorgaben.
- **ISO/IEC 27001 und 27002** definieren ein ISMS und Kontrollen.
- **COBIT** ist ein Governance- und Management-Rahmenwerk für Unternehmens-IT, das IT-Ziele mit Geschäftszielen und Kontrollzielen verknüpft.
- **COSO** bietet ein internes Kontrollrahmenwerk, das häufig für Kontrollen der Finanzberichterstattung eingesetzt wird (relevant für SOX-Compliance).
- **CIS Controls** priorisieren praxisnahe Schutzmaßnahmen in Implementation Groups.
- **HIPAA** (Vereinigte Staaten) legt Sicherheits- und Datenschutzanforderungen für geschützte Gesundheitsinformationen fest, mit administrativen, physischen und technischen Schutzmaßnahmen sowie Business Associate Agreements.

Organisationen ordnen häufig einen Satz umgesetzter Kontrollen mehreren Rahmenwerken zu, sodass ein Nachweis vielen Audits dient.

### Sicherheit in den Betrieb integrieren

Sicherheit ist kein separates Silo: Der Change-Prozess prüft die Sicherheitsauswirkung, das Incident Management umfasst Sicherheitsvorfälle mit spezifischen Schritten, das Configuration Management speist das Schwachstellenmanagement, und Service-Level-Berichte enthalten Sicherheitskennzahlen.

### Auswählen, was übernommen wird

Keine Organisation benötigt jedes Rahmenwerk. Wählen Sie nach Pflichten und Zielgruppe: ISO/IEC 27001, wenn Kunden eine Zertifizierung verlangen, SOC 2 für nordamerikanische SaaS-Kunden, NIST für US-Regierungsaufträge, HIPAA bei Verarbeitung US-amerikanischer Gesundheitsdaten, COSO- und SOX-Kontrollen für börsennotierte Unternehmen, CIS Controls als praxisnahen Einstieg für kleinere Teams, ITIL oder ISO/IEC 20000-1 für strukturiertes Service Management. Bauen Sie einen Kontrollkatalog auf, ordnen Sie ihn den benötigten Rahmenwerken zu und halten Sie Nachweise vor, die mehrere Audits zugleich bedienen.

### Sicherheitsvorfälle im Service Management

Sicherheitsvorfälle folgen dem allgemeinen Vorfallsprozess mit zusätzlichen Schritten: Beweissicherung, Einbindung von Rechtsabteilung und Datenschutz, Entscheidungen zur Meldung an Aufsichtsbehörden und Kunden sowie forensische Analyse. Definieren Sie Schweregradkriterien, die neben den Dienstauswirkungen auch Sicherheitsauswirkungen (Datenoffenlegung, Kompromittierung von Privilegien) erfassen, damit ein stiller Datendiebstahl nicht als niedrige Priorität eingestuft wird, weil die Dienste weiterlaufen.

### Configuration Items in der Cloud

Cloud-Ressourcen ändern sich ständig, daher ist eine von Hand gepflegte CMDB stets falsch. Befüllen Sie sie automatisch über Cloud-Inventar-APIs und Infrastructure as Code, verknüpfen Sie jedes Element mit einem Verantwortlichen und einem Dienst und nutzen Sie sie zur Abgrenzung von Schwachstellenscans, Vorfallsauswirkungen und Änderungsrisiken.

## So funktioniert es in der Praxis

Das Betriebsmodell des Anbieters:

1. **ISO/IEC-20000-1-Zertifizierung** für den verwalteten Cloud-Dienst, neben ISO/IEC 27001, in einem kombinierten Managementsystem.
2. **Change Management**: Alle Kundenänderungen laufen über ein Ticket mit Risikobewertung; Standardänderungen sind vorab genehmigt; ein Change Advisory Board tagt wöchentlich für normale Änderungen; Notfalländerungen werden innerhalb von zwei Arbeitstagen überprüft.
3. **Incident und Problem Management**: Mit Kunden vereinbarte Schweregraddefinitionen; Sicherheitsvorfälle folgen einem zusätzlichen Playbook mit Kundenbenachrichtigungsfristen; Problem-Datensätze für jeden schwerwiegenden Vorfall mit Grundursache und Maßnahmen.
4. **Configuration Management**: CMDB automatisch aus Cloud-APIs und IaC befüllt, mit Schwachstellenscanning verknüpft.
5. **Service Levels**: Monatliche Berichte je Kunde mit Verfügbarkeit, Reaktionszeiten bei Vorfällen, Änderungserfolgsquote und Patch-Konformität.
6. **Rahmenwerk-Zuordnung**: Ein Kontrollkatalog, zugeordnet zu ISO/IEC 27001, NIST SP 800-53, CIS Controls und für Kunden im Gesundheitswesen zu HIPAA-Schutzmaßnahmen; Finanzkunden erhalten einen SOC-1-Bericht auf Basis COSO-basierter Kontrollziele.

Auszug aus der Zuordnungstabelle:

```
Kontrolle: Privilegierter Zugriff mit MFA und JIT
ISO/IEC 27001 Annex A: 5.15, 5.18, 8.2, 8.5
NIST SP 800-53: AC-2, AC-6, IA-2
CIS Controls: 5, 6
HIPAA: 164.312(a)(1) Zugriffskontrolle, 164.312(d) Authentifizierung
Nachweis: monatlicher JIT-Bericht, Export der MFA-Richtlinie
```

### Betriebliche Reife messen

Kunden beurteilen den Betrieb nach Ergebnissen: Änderungserfolgsquote, mittlere Wiederherstellungszeit, wiederkehrende Vorfälle, SLA-Einhaltung und Audit-Befunde. Verfolgen und teilen Sie diese Kennzahlen und nutzen Sie kontinuierliche Verbesserung, um sie über die Zeit zu steigern.

:::predict Nachweis prüfen: Ein Anbieter verwalteter Dienste meldet eine hohe Verfügbarkeit, doch seine Erfolgsquote bei Änderungen ist gesunken und derselbe Vorfall ist zweimal erneut aufgetreten. Welche betrieblichen Nachweise sollte die Sicherheitsleitung anfordern?

Die verknüpften Änderungsnachweise, Vorfallchronologien, Problemprüfungen und den Status der Korrekturmaßnahmen für den wiederholten Fehler anfordern. Die Verfügbarkeit allein kann eine riskante Verschlechterung des Betriebs verdecken, solange Benutzer noch keinen längeren Ausfall erlebt haben. Der Anbieter sollte belegen, ob die Änderungen genehmigt waren, ob die Konfigurationsnachweise mit den bereitgestellten Ressourcen übereinstimmten und ob eine Ursachenanalyse zu einer überprüften Verbesserung geführt hat. Die Nachweise den einschlägigen Dienstverwaltungs- und Sicherheitskontrollen zuordnen, statt für jedes Rahmenwerk eine eigene unbelegte Behauptung aufzustellen. Der Anbieter soll im nächsten Wartungsfenster eine korrigierte Änderung vorführen und die Vorfallrate mit der des vorherigen Wartungsfensters vergleichen.
:::

```oca-lab
{
  "id": "ccsp-5-3-service-evidence",
  "type": "branch",
  "title": "Nachweise zum Dienst prüfen",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Ein Kunde fragt, ob die betrieblichen Kontrollen des Anbieters einen wiederholten Änderungsfehler abdecken. Was prüfen Sie zuerst?",
      "choices": [
        {
          "label": "Die Änderung, den Vorfall, den Problembericht und die zugeordneten Kontrollenachweise nachverfolgen.",
          "verdict": "best",
          "outcome": "Die Prüfung verknüpft den Fehler mit verantworteten Prozessen.",
          "explain": "Verknüpfte Nachweise zeigen Genehmigung, Auswirkungen, Wiederholung und Korrekturmaßnahmen.",
          "next": "improve"
        },
        {
          "label": "Dem Kunden die Namen der Rahmenwerke ohne Nachweise senden.",
          "verdict": "avoid",
          "outcome": "Der Kunde kann die Umsetzung der Kontrolle nicht überprüfen.",
          "explain": "Die Bezeichnung eines Rahmenwerks belegt nicht, dass dieser Vorfall bearbeitet wurde."
        }
      ]
    },
    "improve": {
      "prompt": "In der Problemprüfung ist eine Maßnahme zur Aktualisierung der Änderungsprüfliste vermerkt. Wie wird die Nachweislücke geschlossen?",
      "choices": [
        {
          "label": "Die Maßnahme als abgeschlossen markieren, sobald die Prüfliste veröffentlicht ist.",
          "verdict": "avoid",
          "outcome": "Die Maßnahme verändert den Betrieb möglicherweise nicht.",
          "explain": "Die Veröffentlichung allein belegt weder Anwendung noch Wirksamkeit."
        },
        {
          "label": "Eine verantwortliche Person benennen und die Anwendung sowie Ergebnisse bei späteren Änderungen überprüfen.",
          "verdict": "best",
          "outcome": "Die Verbesserung wird verantwortlich nachverfolgt.",
          "explain": "Eine spätere Stichprobe kann zeigen, ob das Wiederholungsrisiko gesunken ist."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Sicherheit außerhalb des Change-Prozesses.** Riskante Änderungen schlüpfen durch. Binden Sie die Sicherheitsprüfung ins Change Management ein.
- **Vorfälle ohne Problem Management geschlossen.** Derselbe Fehler wiederholt sich. Ermitteln Sie Grundursachen.
- **Veraltete CMDB.** Schwachstellen und Abhängigkeiten werden übersehen. Befüllen Sie sie automatisch.
- **Getrennte Nachweise für jedes Rahmenwerk.** Der Audit-Aufwand vervielfacht sich. Ordnen Sie Kontrollen einmal vielen Rahmenwerken zu.
- **SLAs ohne Sicherheitskennzahlen.** Kunden erkennen die Sicherheitsleistung nicht. Berichten Sie darüber.
- **HIPAA oder SOX als rein technisch behandeln.** Sie umfassen administrative und Governance-Anforderungen.

- **Schweregrad nur nach Dienstauswirkung festlegen.** Ein stiller Datendiebstahl wirkt geringfügig. Beziehen Sie Sicherheitsauswirkungen in Schweregraddefinitionen ein.
- **Rahmenwerke ohne Grund übernehmen.** Aufwand fließt in irrelevante Nachweise. Wählen Sie Rahmenwerke nach Pflichten und Zielgruppe.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären Sie ITIL- und ISO/IEC-20000-1-Prozesse und deren Sicherheitsrelevanz.
- Ordnen Sie NIST, ISO, COBIT, COSO, CIS Controls und HIPAA richtig ein und erkennen Sie, was jedes adressiert.
- Integrieren Sie Sicherheit in Service-Management-Prozesse.
- Ordnen Sie Kontrollen mehreren Rahmenwerken für effiziente Compliance zu.
:::

## Zusammenfassung

- Service-Management-Standards geben dem Cloud-Betrieb Struktur.
- Change-, Incident-, Problem- und Configuration Management tragen einen Großteil der betrieblichen Sicherheit.
- Kontrollrahmenwerke bieten Kataloge und Governance-Modelle; ordnen Sie Kontrollen über sie hinweg zu.
- Sicherheitskennzahlen gehören in das Service-Level-Reporting.
- Kontinuierliche Verbesserung steigert die Reife im Zeitverlauf.
- Befüllen Sie die CMDB automatisch aus Cloud-Inventar und IaC.
