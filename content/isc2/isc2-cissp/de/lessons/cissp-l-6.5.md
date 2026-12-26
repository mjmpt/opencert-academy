---
id: cissp-l-6.5
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-6.5
lang: de
title: Sicherheitsaudits durchführen oder begleiten
summary: Interne, externe und Drittanbieter-Audits von der Planung bis zum Bericht, Auditnachweise und Stichproben, die Unabhängigkeit des Auditors
  sowie die Verwendung von SOC 1-, SOC 2- und SOC 3-Berichten und Typ-I- sowie Typ-II-Prüfungen.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/audit
  title: Audit (NIST CSRC glossary)
  checked: 2026-11-25
  expect:
  - audit
- url: https://csrc.nist.gov/pubs/sp/800/53/a/r5/final
  title: SP 800-53A Rev. 5, Assessing Security and Privacy Controls (NIST)
  checked: 2026-11-25
  expect:
  - assessing security and privacy controls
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
Ein Softwareunternehmen verkauft eine Cloud-HR-Plattform an große Arbeitgeber. Jeder Unternehmenskunde sendet einen Sicherheitsfragebogen mit 300 Fragen, und zwei von ihnen möchten eigene Auditoren vor Ort schicken. Der Vertriebsleiter schätzt, dass das Unternehmen pro Jahr eine Vollzeitstelle für die Beantwortung von Fragebögen aufwendet. Gleichzeitig verlässt sich das Unternehmen selbst auf einen Cloud-Hosting-Anbieter und einen Lohnabrechnungsdienstleister und hat deren Auditberichte noch nie geprüft. Der CISO schlägt zwei Änderungen vor: eine unabhängige SOC 2 Typ II-Prüfung beauftragen, um Kunden einen einzigen vertrauenswürdigen Bericht zu geben, und damit beginnen, die SOC-Berichte der eigenen kritischen Lieferanten zu prüfen.
:::

## Was Sie wissen müssen

### Was ein Audit ist

Ein **Audit** ist eine unabhängige Überprüfung und Untersuchung von Aufzeichnungen und Aktivitäten, um zu bewerten, ob Kontrollen angemessen sind, die Einhaltung festgelegter Richtlinien und Verfahren sicherzustellen und Änderungen zu empfehlen. Drei Grundgedanken definieren es: **Unabhängigkeit** des Auditors, **Kriterien**, gegen die geprüft wird (ein Standard, eine Vorschrift, ein Vertrag oder eine interne Richtlinie), und **Nachweise (Evidence)**, die jede Schlussfolgerung stützen.

### Auditarten

| Art | Durchgeführt von | Für wen | Beispiel |
|---|---|---|---|
| Internes Audit | Die interne Revisionsfunktion der Organisation | Management und Prüfungsausschuss des Vorstands | Prüfung der Zugriffsverwaltung gegen die Richtlinie |
| Externes Audit | Ein von der Organisation beauftragter externer Auditor | Die Organisation und oft auch externe Parteien | Jahresabschlussprüfung; Zertifizierungsaudit |
| Drittanbieter-Audit | Eine unabhängige Partei im Auftrag einer anderen Partei | Kunden, Aufsichtsbehörden, Partner | Vor-Ort-Prüfung eines Kunden im Rahmen des Prüfrechts; behördliche Inspektion; von Kunden genutzte SOC-Prüfung |

Sicherheitsteams **führen** sowohl Audits **durch** (interne Audits, Lieferantenaudits) als auch **begleiten** sie (Unterstützung von Auditoren, die die Organisation prüfen).

### Der Auditprozess

1. **Planung**: Ziele, Kriterien, Umfang und Zeitplan festlegen; den Bereich verstehen; Risiken bewerten, um den Aufwand gezielt zu steuern.
2. **Prüfungshandlungen vor Ort (Fieldwork)**: Nachweise durch Einsicht in Dokumente und Konfigurationen, Interviews, Beobachtung und erneute Ausführung von Kontrollen (Re-Performance) sammeln.
3. **Analyse**: Nachweise mit den Kriterien abgleichen; Abweichungen und deren Ursachen identifizieren.
4. **Berichterstattung**: Feststellungen, ihre Bedeutung und Empfehlungen; Stellungnahmen des Managements mit Verantwortlichen und Fristen.
5. **Nachverfolgung (Follow-up)**: Verifizieren, dass vereinbarte Maßnahmen umgesetzt wurden.

### Auditnachweise und Stichproben

Nachweise müssen **ausreichend** (genügend Umfang) und **geeignet** (relevant und zuverlässig) sein. Von Systemen erzeugte oder direkt vom Auditor beschaffte Nachweise sind in der Regel zuverlässiger als Aussagen der geprüften Personen. Läuft eine Kontrolle tausendfach ab, nutzen Auditoren **Stichproben (Sampling)**: Sie prüfen eine Auswahl von Fällen, etwa 25 Zugriffsanfragen aus 3.000, und ziehen Rückschlüsse auf die gesamte Grundgesamtheit. Der Stichprobenumfang hängt davon ab, wie häufig die Kontrolle ausgeführt wird und wie viel Sicherheit erforderlich ist.

### Ein Audit gut begleiten

- Umfang, Zeitplan und Nachweisanforderungen frühzeitig abstimmen.
- Einen Koordinator benennen und ein Protokoll über Anfragen und Antworten führen.
- Nachweise nach Möglichkeit direkt aus Systemen mit Datumsangabe bereitstellen.
- Die gestellte Frage beantworten; kein unzusammenhängendes Material anbieten und nicht spekulieren.
- Feststellungen nach dem Bericht bis zum Abschluss verfolgen.

### SOC-Berichte

Die **System and Organization Controls (SOC)**-Berichte der AICPA sind für Dienstleistungsorganisationen ein gängiger Weg, ihren Kunden Sicherheit (Assurance) zu geben.

| Bericht | Fokus | Zielgruppe |
|---|---|---|
| SOC 1 | Kontrollen mit Relevanz für die Finanzberichterstattung der Kunden | Management und Wirtschaftsprüfer der Kunden |
| SOC 2 | Kontrollen für die Trust Services Criteria: Sicherheit, Verfügbarkeit, Verarbeitungsintegrität, Vertraulichkeit, Datenschutz | Kunden und Partner unter NDA |
| SOC 3 | Zusammenfassung einer SOC 2-Prüfung zur allgemeinen Nutzung | Öffentlichkeit; Marketing |

Jeder SOC 1- und SOC 2-Bericht kann sein:

- **Typ I**: das Urteil des Auditors über die **Ausgestaltung (Design)** der Kontrollen zu einem **Stichtag**;
- **Typ II**: das Urteil des Auditors über die Ausgestaltung und die **operative Wirksamkeit** über einen **Zeitraum**, üblicherweise sechs bis zwölf Monate.

Typ II bietet wesentlich stärkere Aussagekraft, da er zeigt, dass die Kontrollen über die Zeit hinweg tatsächlich funktioniert haben.

### Den SOC-Bericht eines Lieferanten nutzen

Einen SOC 2-Bericht zu lesen bedeutet mehr, als nur zu prüfen, ob er existiert. Prüfen Sie den **Umfang (Scope)** (welche Dienste und Standorte), den **Zeitraum**, das **Prüfungsurteil (Opinion)** (uneingeschränkt oder mit Abweichungen), die aufgeführten **Abweichungen (Exceptions)** bei den Tests und die **Complementary User Entity Controls (CUECs)**: die Kontrollen, die der Kunde selbst betreiben muss, damit die Kontrollen des Anbieters wirken, etwa die Verwaltung eigener Benutzerzugriffe. Prüfen Sie auch **Subservice-Organisationen**, auf die der Anbieter angewiesen ist, und ob diese einbezogen oder ausgeklammert (carved out) sind.

## So funktioniert es in der Praxis

### Das SOC 2-Projekt

```text
Monat 1-2   Vorbereitung: Trust Services Criteria wählen (Sicherheit, Verfügbarkeit,
            Vertraulichkeit); Kontrollen zuordnen; Lücken schließen; Richtlinien sammeln
Monat 3     SOC 2 Typ I-Prüfung (Ausgestaltung zu einem Stichtag) -> früher Bericht
            für wartende Kunden
Monat 4-9   Beobachtungszeitraum: Kontrollen laufen; Nachweise fortlaufend gesammelt
Monat 10    SOC 2 Typ II-Fieldwork: Auditor zieht Stichproben aus Zugriffsanfragen,
            Änderungen, Vorfällen und Backups über den gesamten Zeitraum
Monat 11    Bericht veröffentlicht; Fragebögen mit "siehe SOC 2-Bericht" plus kurzem
            Bridge Letter für die Lücke bis zum nächsten Zeitraum beantwortet
```

### Prüfung des Berichts des Hosting-Anbieters

```text
Bericht: SOC 2 Typ II, Zeitraum 1. Jan. bis 31. Dez., Sicherheit + Verfügbarkeit
Urteil: uneingeschränkt
Abweichungen: 2 von 25 stichprobenartig geprüften Austritten nach 3 Tagen deaktiviert (Ziel 1 Tag)
  -> Anbieter nach Behebungsstatus fragen
Complementary User Entity Controls: Kunde verwaltet eigene Konsolenbenutzer und MFA
  -> bestätigen, dass unser Prozess dies abdeckt
Subservice: Rechenzentrums-Colocation ausgeklammert -> Bericht dieses Anbieters anfordern
```

### Prüfen, ob ein Lieferantenbericht den Dienst abdeckt

Ein Lohnabrechnungsdienstleister schickt dem Unternehmen, das die HR-Plattform betreibt, einen SOC 2 Type II-Bericht. Der Titel wirkt passend. Bei Prüfung der Dienstbeschreibung stellt die zuständige Person für Beschaffung jedoch fest, dass der Bericht die inländische Lohnabrechnungsplattform des Dienstleisters abdeckt, nicht aber den separaten Identitätsdienst für die Beschäftigten des Unternehmens. Der Berichtszeitraum endete zwei Monate vor der aktuellen Prüfung. Bei einer geprüften Stichprobe zur Berechtigungsprüfung gibt es außerdem eine Ausnahme. Der Bericht führt MFA in der Verantwortung des Kunden als ergänzende Kontrolle der nutzenden Organisation auf. Die prüfende Person dokumentiert die Lücke im Geltungsbereich, die zeitliche Lücke, die Ausnahme und die Verantwortung des Kunden in der Lieferantenbewertung. Die Beschaffungsverantwortung bittet den Dienstleister um Nachweise zur Absicherung des Identitätsdienstes und um einen Status zur Ausnahme bei der Berechtigungsprüfung. Intern überprüft das Unternehmen seinen eigenen MFA-Ablauf. Diese Prüfung behandelt die Einschätzung der prüfenden Stelle nicht als pauschale Garantie für jeden Dienst des Lieferanten. Sie ordnet die Nachweise dem tatsächlich genutzten Dienst und den Kontrollen zu, die der Kunde weiterhin selbst betreiben muss. Bericht und Bewertungsnotizen bleiben beim Lieferantendatensatz, damit eine spätere Verlängerung dieselbe Dienstgrenze und offene Punkte vergleichen kann.

:::predict Der Type II-Bericht des Lohnabrechnungsdienstleisters deckt dessen inländische Lohnabrechnungsplattform ab. Die HR-Plattform ist jedoch auch von einem separaten, nicht einbezogenen Identitätsdienst abhängig. Kann die Beschaffung den Bericht als Absicherung für beide Dienste behandeln?
Nein. Den angegebenen Geltungsbereich des Berichts dokumentieren und geeignete Nachweise zum Identitätsdienst anfordern. Außerdem Zeitraum, Ausnahmen und ergänzende Kontrollen der nutzenden Organisation prüfen und die kundeneigene MFA-Kontrolle intern verifizieren. Ein unabhängiger Bericht stützt Schlussfolgerungen nur für die Dienste und Kontrollen, die er tatsächlich umfasst.
:::

```oca-lab
{
  "id": "cissp-65-supplier-report-branch",
  "type": "branch",
  "title": "Geltungsbereich der Lieferantenprüfung beurteilen",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Ein Lohnabrechnungsdienstleister legt einen SOC 2 Type II-Bericht für seine inländische Lohnabrechnungsplattform vor. Ihre HR-Plattform nutzt außerdem einen separaten Identitätsdienst, den der Bericht nicht abdeckt. Wie ist die Lage angemessen zu bewerten?",
      "choices": [
        {
          "label": "Den Bericht als Abdeckung aller Dienste des Dienstleisters behandeln, weil beide Dienste denselben Lieferanten haben.",
          "verdict": "avoid",
          "outcome": "Die Bewertung behauptet eine Absicherung über den Geltungsbereich des Berichts hinaus.",
          "explain": "Eine Lieferantenbeziehung belegt nicht, dass ein ausgelassener Dienst geprüft wurde. Die Schlussfolgerung muss sich am angegebenen Geltungsbereich orientieren."
        },
        {
          "label": "Die Lücke im Geltungsbereich dokumentieren und Nachweise zur Absicherung des Identitätsdienstes anfordern, bevor die Schlussfolgerung erweitert wird.",
          "verdict": "best",
          "outcome": "Die Lieferantenprüfung ordnet die Nachweise den tatsächlich genutzten Diensten zu.",
          "explain": "Der Geltungsbereich des Berichts begrenzt, was dessen Einschätzung belegt. Für die Bewertung der Abhängigkeit werden Nachweise zum separaten Identitätsdienst benötigt.",
          "next": "controls"
        }
      ]
    },
    "controls": {
      "prompt": "Der Bericht führt kundengesteuerte MFA als ergänzende Kontrolle der nutzenden Organisation auf und enthält eine Ausnahme bei der Berechtigungsprüfung. Was sollte der Kunde als Nächstes tun?",
      "choices": [
        {
          "label": "Annehmen, dass die prüfende Stelle die MFA des Kunden getestet hat, und die Ausnahme wegen des uneingeschränkten Gesamturteils schließen.",
          "verdict": "avoid",
          "outcome": "Eine kundeneigene Kontrolle und eine gemeldete Ausnahme bleiben ungeprüft.",
          "explain": "Ergänzende Kontrollen der nutzenden Organisation bleiben Verantwortung des Kunden. Ein Gesamturteil hebt einzelne Ausnahmen aus der Prüfung nicht auf."
        },
        {
          "label": "Den eigenen MFA-Ablauf verifizieren und den Dienstleister nach dem Behebungsstatus der Ausnahme fragen.",
          "verdict": "best",
          "outcome": "Sowohl die Verantwortung des Kunden als auch die des Dienstleisters wird nachverfolgt.",
          "explain": "Der Kunde muss ergänzende Kontrollen betreiben. Vor Abschluss der Lieferantenbewertung braucht die Ausnahme außerdem eine Status- und Auswirkungsprüfung."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Einen Typ-I-Bericht als Nachweis für den laufenden Betrieb behandeln.** Er deckt nur die Ausgestaltung zu einem einzigen Zeitpunkt ab.
- **SOC-Berichte von Lieferanten abheften, ohne sie zu lesen.** Abweichungen und User Entity Controls sind entscheidend.
- **Ausgeklammerte Subservice-Organisationen ignorieren.** Ein Teil des Dienstes liegt möglicherweise außerhalb des Berichts.
- **Auditoren, die ihre eigene Arbeit prüfen.** Unabhängigkeit verleiht dem Audit seinen Wert.
- **Aussagen statt Systemnachweisen liefern.** Auditoren benötigen zuverlässige, datierte Nachweise.
- **Auditfeststellungen nicht bis zum Abschluss verfolgen.** Die Nachverfolgung gehört zum Auditzyklus.
:::

:::exam-lens Prüfungsschwerpunkt
- Interne, externe und Drittanbieter-Audits unterscheiden und wissen, wer sich auf welches verlässt.
- Den Auditprozess, die Qualität von Nachweisen und Stichproben beschreiben.
- SOC 1, SOC 2 und SOC 3 sowie Typ I und Typ II vergleichen.
- Erklären, wie man den SOC-Bericht eines Lieferanten prüft, einschließlich User Entity Controls und Subservice-Organisationen.
- Beschreiben, wie man ein Audit effektiv begleitet.
:::

## Zusammenfassung

- Ein Audit ist unabhängig, nutzt definierte Kriterien und stützt sich auf ausreichende, geeignete Nachweise.
- Interne, externe und Drittanbieter-Audits dienen unterschiedlichen Zielgruppen.
- Stichproben ermöglichen es Auditoren, häufig ausgeführte Kontrollen effizient zu testen.
- SOC 1 deckt Kontrollen für die Finanzberichterstattung ab, SOC 2 die Trust Services Criteria, SOC 3 eine öffentliche Zusammenfassung.
- Typ I bewertet die Ausgestaltung zu einem Stichtag; Typ II bewertet die operative Wirksamkeit über einen Zeitraum.
- Prüfen Sie Lieferantenberichte auf Umfang, Zeitraum, Abweichungen, User Entity Controls und Subservice-Organisationen.
