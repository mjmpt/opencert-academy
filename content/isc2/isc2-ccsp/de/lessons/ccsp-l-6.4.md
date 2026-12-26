---
id: ccsp-l-6.4
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-6.4
lang: de
title: Cloud- und Unternehmensrisikomanagement
summary: 'Wie die Cloud in das Unternehmensrisikomanagement eingebettet wird: Bewertung der Risikoprogramme von Anbietern, Datenrollen (Owner,
  Controller, Custodian, Processor, Steward), regulatorische Transparenzanforderungen, Risikobehandlung, Risiko-Frameworks, Risikokennzahlen sowie
  Bewertung des Risikoumfelds.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/37/r2/final
  title: NIST SP 800-37 Rev. 2, Risk Management Framework
  checked: 2026-11-24
  expect:
  - risk management framework
- url: https://csrc.nist.gov/pubs/sp/800/30/r1/final
  title: NIST SP 800-30 Rev. 1
  checked: 2026-11-24
  expect:
  - risk assessment
- url: https://www.iso.org/standard/27001
  title: ISO/IEC 27001
  checked: 2026-11-24
  expect:
  - '27001'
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
Der Enterprise-Risk-Ausschuss einer Bank prüft Cloud-Risiken erstmals als eines der zehn größten Unternehmensrisiken. Die Mitglieder fragen: Wie risikobehaftet sind unsere Anbieter, wer trägt die Verantwortung für Cloud-Datenrisiken, was müssen wir gegenüber Aufsichtsbehörden und Investoren offenlegen, wie messen wir Cloud-Risiken und bewegen wir uns innerhalb unseres Risikoappetits? Der Cloud Security Manager bereitet die Unterlagen für den Ausschuss vor.
:::

## Was Sie wissen müssen

### Risikomanagementprogramme von Anbietern bewerten

Bewerten Sie, wie Anbieter ihre eigenen Risiken steuern: ihre Kontrollen, Methoden, Richtlinien, ihr Risikoprofil und ihren Risikoappetit anhand von Prüfberichten, Fragebögen, Vertragsbedingungen, Vorfallhistorie und finanzieller Stabilität. Ein Anbieter mit hohem Risikoappetit (der etwa Funktionen mit begrenzten Tests freigibt) passt möglicherweise nicht zu einem konservativen Kunden.

### Datenrollen

| Rolle | Verantwortung |
|---|---|
| Data Owner | Fachliche Gesamtverantwortung für die Daten, Klassifizierung und Zugriffsentscheidungen |
| Data Controller (Verantwortlicher) | Entscheidet über Zwecke und Mittel der Verarbeitung personenbezogener Daten (rechtliche Rolle) |
| Data Custodian | Betreibt und schützt die Daten im Auftrag des Owners (häufig die IT) |
| Data Processor (Auftragsverarbeiter) | Verarbeitet personenbezogene Daten im Auftrag eines Verantwortlichen (häufig der Anbieter) |
| Data Steward | Steuert Datenqualität, Metadaten und Nutzung |

Klare Rollen bedeuten, dass jedes Risiko einen eindeutig verantwortlichen Eigentümer hat.

### Regulatorische Transparenzanforderungen

- **Meldepflichten bei Datenschutzverletzungen** verlangen die Information von Behörden und betroffenen Personen innerhalb festgelegter Fristen.
- **Sarbanes-Oxley (SOX)** verpflichtet börsennotierte US-Unternehmen zur Aufrechterhaltung und Bestätigung interner Kontrollen über die Finanzberichterstattung, einschließlich IT-Kontrollen für in der Cloud gehostete Finanzsysteme.
- **DSGVO** verlangt Transparenz gegenüber betroffenen Personen, Verzeichnisse von Verarbeitungstätigkeiten sowie Meldungen bei Datenschutzverletzungen.
- Wertpapieraufsichtsbehörden erwarten zunehmend die Offenlegung wesentlicher Cybersicherheitsvorfälle und der Risikomanagementpraxis.

### Risikobehandlung

Optionen: **vermeiden (avoid)**, **mindern (mitigate)**, **übertragen (transfer)**, **teilen (share)**, **akzeptieren (accept)**. Entscheidungen müssen zum **Risikoappetit** der Organisation (wie viel Risiko sie einzugehen bereit ist) und zur **Risikotoleranz** (akzeptable Abweichung) passen und auf der passenden Ebene genehmigt werden.

### Risiko-Frameworks

Verbreitete Rahmenwerke: **ISO 31000** (Grundsätze des Unternehmensrisikomanagements), **ISO/IEC 27005** (Informationssicherheitsrisiken), **NIST SP 800-37** Risk Management Framework (Categorize, Select, Implement, Assess, Authorize, Monitor), **NIST SP 800-30** für Risikobewertungen, **COSO ERM** sowie die **CSA**-Leitlinien für die Cloud. Wählen Sie ein primäres Framework und ordnen Sie weitere diesem zu.

### Kennzahlen für das Risikomanagement

Key Risk Indicators (KRIs) zeigen, ob Risiken steigen: Anteil kritischer Befunde über dem SLA, Anzahl risikoreicher Anbieter ohne aktuelle Prüfberichte, Anteil von Restricted-Daten mit kundenseitig verwalteten Schlüsseln, privilegierte Konten ohne phishing-resistente MFA, mittlere Erkennungszeit sowie Anbieterkonzentration (Anteil kritischer Dienste bei einem einzigen Anbieter).

### Bewertung des Risikoumfelds

Betrachten Sie Risiken aus den Perspektiven **Dienst** (Kritikalität, Daten), **Anbieter** (Stabilität, Nachweise, Standort), **Infrastruktur** (Architektur, Resilienz) und **Geschäft** (Strategie, Regulierung, Markt).

### Risikostufen für Drittanbieter

Nicht jeder Dienstleister benötigt dieselbe Prüftiefe. Stufen Sie Anbieter nach den verarbeiteten Daten und der Kritikalität ihres Dienstes ein: Kritische Anbieter (Kernsysteme, Restricted-Daten) erhalten vollständige Bewertungen, Vertragsprüfungen und jährliche Nachweise; mittlere Anbieter erhalten Fragebögen und Zertifikate; Anbieter mit geringem Risiko erhalten Basisprüfungen. Überprüfen Sie die Einstufung, sobald sich Dienst oder Daten ändern. Eine solche Abstufung lenkt den Aufwand dorthin, wo das Risiko am höchsten ist, und hält das Programm tragfähig.

### Taktung der Risikoberichterstattung

Berichten Sie Cloud-Risiken vierteljährlich an den Risikoausschuss mit KRIs, Top-Risiken, Veränderungen seit dem letzten Bericht und anstehenden Entscheidungen. Eskalieren Sie umgehend, sobald ein KRI bei einem kritischen Risiko seinen Schwellenwert überschreitet. Verwenden Sie dieselben Skalen und Formate wie für andere Unternehmensrisiken, damit Cloud-Risiken vergleichbar bleiben und gemeinsam priorisiert werden können, und protokollieren Sie Ausschussbeschlüsse, sodass akzeptierte Risiken eine klare Freigabeinstanz und ein Prüfdatum besitzen.

### Konzentration und Exit

Aufsichtsbehörden im Finanzsektor betrachten die Abhängigkeit von wenigen Cloud-Anbietern zunehmend als systemisches Risiko. Messen Sie, wie viele kritische Dienste von jedem Anbieter abhängen, pflegen Sie Exit-Strategien für kritische ausgelagerte Dienste und testen Sie Teile davon, etwa den Datenexport, regelmäßig.

### Ein Praxisbeispiel: eine Zeile im Risikoregister
Ein hilfreicher Eintrag im Risikoregister für einen Cloud-Dienst ist konkret formuliert. Zum Beispiel: „Ausfall der Region des Zahlungs-SaaS stoppt Online-Bestellungen; Eintrittswahrscheinlichkeit niedrig, Auswirkung hoch; aktuelle Kontrollen: Multi-Zone-Design des Anbieters und SLA-Gutschriften; Restrisiko oberhalb des Risikoappetits; Behandlung: bis Q3 einen zweiten Zahlungsanbieter anbinden; Eigentümer: Leitung E-Commerce; Prüfung: vierteljährlich.“ Jeder Bestandteil ist überprüfbar. Eigentümer ist eine Führungskraft aus dem Fachbereich, nicht das Sicherheitsteam. Die Maßnahme hat ein Zieldatum. Sobald der zweite Anbieter produktiv ist, wird der Eintrag mit dem neuen Restrisiko und der Begründung aktualisiert, was Prüfern genau die Nachvollziehbarkeit liefert, die sie erwarten.

## So funktioniert es in der Praxis

Die Unterlagen für den Ausschuss:

1. **Top-Cloud-Risiken** mit Eigentümern: Konzentration auf einen Anbieter für das Kernbankgeschäft (CTO), Kompromittierung privilegierter Konten (CISO), Datenabfluss über SaaS (CIO), regulatorische Verstöße gegen Auslagerungsvorschriften (Compliance).
2. **Anbieterrisiko**: 14 kritische Anbieter bewertet; zwei verfügen über keinen aktuellen SOC 2-Bericht und sind als hoch eingestuft.
3. **Risikoappetit**: Die Erklärung der Bank lautet „geringer Appetit auf Verlust von Kundendaten, moderater Appetit auf Betriebsunterbrechungen unter 4 Stunden“; das aktuelle Restrisiko übersteigt den Appetit beim Datenabfluss über SaaS.
4. **Behandlung**: SaaS-Datenabfluss binnen sechs Monaten durch CASB und DLP mindern; Anbieterkonzentration mit Exit-Plan und Multi-Region-Design für zwei Jahre akzeptieren; einen Teil der finanziellen Auswirkung über eine Cyber-Versicherung übertragen.
5. **KRI**-Dashboard:

```
KRI                                              Aktuell  Schwellenwert  Status
Kritische Schwachstellen über SLA                3        0              Rot
Kritische Anbieter ohne aktuelle Nachweise       2        0              Rot
Admins mit phishing-resistenter MFA              92 %     100 %          Gelb
Restricted-Daten mit kundeneigenen Schlüsseln    100 %    100 %          Grün
Anteil kritischer Dienste beim Hauptanbieter     88 %     90 %           Gelb
```

6. **Offenlegung**: Das Verfahren zur Vorfalloffenlegung ist an Datenschutz- und Wertpapiervorschriften ausgerichtet; SOX-IT-Kontrollen für das Cloud-Hauptbuch wurden von der internen Revision geprüft.

### Integration von Cloud-Risiken in das Unternehmensrisiko

Cloud-Risiken dürfen nicht isoliert im Register des Sicherheitsteams verbleiben. Verknüpfen Sie Cloud-Risiken mit Unternehmensrisiken (operative Resilienz, Datenschutz, Drittparteienrisiko), berichten Sie im selben Format und verwenden Sie dieselben Appetit-Aussagen, damit der Vorstand Cloud-Risiken in geschäftlichen Kategorien erkennt.

:::predict Nachweis prüfen: Für einen kritischen Cloud-Anbieter liegt ein aktueller Prüfbericht vor. Die verantwortliche Person für den Dienst meldet jedoch, dass ein Ersatzanbieter die Arbeitslast mehrere Monate lang nicht übernehmen kann. Was sollte die für das Risiko verantwortliche Person dokumentieren?

Das Konzentrations- und Ausstiegsrisiko, die geschäftlichen Auswirkungen der Verzögerung, aktuelle Gegenmaßnahmen, die verantwortliche Person und eine datierte Behandlungsentscheidung dokumentieren. Der Prüfbericht unterstützt die Bewertung der Kontrollen für seinen angegebenen Umfang und Zeitraum. Er beseitigt weder das Abhängigkeitsrisiko noch belegt er, dass ein Ausstieg praktisch möglich ist. Wiederherstellungsannahmen mit der verantwortlichen Person für den Dienst prüfen und Maßnahmen wie getestete Exportverfahren oder einen genehmigten Kontinuitätsplan nachverfolgen. Das verbleibende Risiko in dem für seine Stufe vorgesehenen Rhythmus melden.
:::

```oca-lab
{
  "id": "ccsp-6-4-provider-risk",
  "type": "branch",
  "title": "Abhängigkeit vom Anbieter bewerten",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Ein aktueller Prüfbericht zum Anbieter liegt vor, doch ein Ersatzanbieter kann die Arbeitslast monatelang nicht übernehmen. Was sollte die für das Risiko verantwortliche Person bewerten?",
      "choices": [
        {
          "label": "Das Risiko schließen, weil der Prüfbericht aktuell ist.",
          "verdict": "avoid",
          "outcome": "Die Abhängigkeit bleibt unbehandelt.",
          "explain": "Der Geltungsbereich der Prüfung beseitigt kein Konzentrationsrisiko."
        },
        {
          "label": "Geltungsbereich und Zeitraum des Berichts sowie Auswirkungen von Konzentration und Ausstieg dokumentieren.",
          "verdict": "best",
          "outcome": "Die Kontrollenprüfung und das Abhängigkeitsrisiko sind beide sichtbar.",
          "explain": "Der Bericht belegt nicht, dass ein Umzug der Arbeitslast praktisch möglich ist.",
          "next": "treatment"
        }
      ]
    },
    "treatment": {
      "prompt": "Die verantwortliche Person für den Dienst bestätigt, dass die Exportschritte undokumentiert sind. Welche Behandlungsmaßnahme ist sinnvoll?",
      "choices": [
        {
          "label": "Eine verantwortliche Person damit beauftragen, einen genehmigten Exportplan zu dokumentieren und zu testen.",
          "verdict": "best",
          "outcome": "Die Ausstiegsbereitschaft wird messbar.",
          "explain": "Ein Test kann praktische Lücken vor einer Störung aufdecken."
        },
        {
          "label": "Das Risiko ohne verantwortliche Person oder Prüftermin als akzeptiert dokumentieren.",
          "verdict": "avoid",
          "outcome": "Niemand ist für die Neubewertung verantwortlich.",
          "explain": "Die Behandlung braucht klare Verantwortung und Nachverfolgung."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Cloud-Risiken allein durch die IT steuern lassen.** Fachbereichsverantwortliche müssen Risiken tragen.
- **Unklare Datenrollen.** Niemand ist rechenschaftspflichtig. Definieren Sie Owner, Controller, Custodian, Processor und Steward.
- **Keine Aussage zum Risikoappetit.** Entscheidungen werden uneinheitlich. Stimmen Sie den Appetit mit dem Vorstand ab.
- **KRIs ohne Schwellenwerte.** Zahlen bleiben folgenlos. Legen Sie Schwellenwerte und Maßnahmen fest.
- **Konzentrationsrisiko ignorieren.** Der Ausfall eines Anbieters trifft alles. Messen und planen Sie vor.
- **Risiken ohne Überprüfung akzeptieren.** Rahmenbedingungen ändern sich. Überprüfen Sie akzeptierte Risiken regelmäßig.
:::

:::exam-lens Prüfungsschwerpunkt
- Risikomanagementprogramme von Anbietern bewerten.
- Data Owner, Controller, Custodian, Processor und Steward unterscheiden.
- Transparenzanforderungen (Meldepflicht bei Datenschutzverletzungen, SOX, DSGVO) kennen.
- Risikobehandlung innerhalb des Appetits mithilfe anerkannter Frameworks anwenden.
- Risikokennzahlen nutzen und Risiken nach Dienst, Anbieter, Infrastruktur und Geschäft bewerten.
:::

## Zusammenfassung

- Cloud-Risiko ist Unternehmensrisiko und braucht Verantwortliche aus den Fachbereichen.
- Bewerten Sie die eigenen Risikoprogramme und den Risikoappetit der Anbieter.
- Klare Datenrollen schaffen Rechenschaftspflicht.
- Behandeln Sie Risiken innerhalb eines vereinbarten Appetits mithilfe eines anerkannten Frameworks.
- KRIs mit Schwellenwerten zeigen, ob Cloud-Risiken unter Kontrolle sind.
