---
id: cissp-l-6.5
exam: isc2-cissp
lang: de
title: "Sicherheitsaudits durchführen oder begleiten"
summary: "Interne, externe und Drittanbieter-Audits von der Planung bis zum Bericht, Auditnachweise und Stichproben, die Unabhängigkeit des Auditors sowie die Verwendung von SOC 1-, SOC 2- und SOC 3-Berichten und Typ-I- sowie Typ-II-Prüfungen."
---

## Szenario

Ein Softwareunternehmen verkauft eine Cloud-HR-Plattform an große Arbeitgeber. Jeder Unternehmenskunde sendet einen Sicherheitsfragebogen mit 300 Fragen, und zwei von ihnen möchten eigene Auditoren vor Ort schicken. Der Vertriebsleiter schätzt, dass das Unternehmen pro Jahr eine Vollzeitstelle für die Beantwortung von Fragebögen aufwendet. Gleichzeitig verlässt sich das Unternehmen selbst auf einen Cloud-Hosting-Anbieter und einen Lohnabrechnungsdienstleister und hat deren Auditberichte noch nie geprüft. Der CISO schlägt zwei Änderungen vor: eine unabhängige SOC 2 Typ II-Prüfung beauftragen, um Kunden einen einzigen vertrauenswürdigen Bericht zu geben, und damit beginnen, die SOC-Berichte der eigenen kritischen Lieferanten zu prüfen.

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

## Häufige Fehler

- **Einen Typ-I-Bericht als Nachweis für den laufenden Betrieb behandeln.** Er deckt nur die Ausgestaltung zu einem einzigen Zeitpunkt ab.
- **SOC-Berichte von Lieferanten abheften, ohne sie zu lesen.** Abweichungen und User Entity Controls sind entscheidend.
- **Ausgeklammerte Subservice-Organisationen ignorieren.** Ein Teil des Dienstes liegt möglicherweise außerhalb des Berichts.
- **Auditoren, die ihre eigene Arbeit prüfen.** Unabhängigkeit verleiht dem Audit seinen Wert.
- **Aussagen statt Systemnachweisen liefern.** Auditoren benötigen zuverlässige, datierte Nachweise.
- **Auditfeststellungen nicht bis zum Abschluss verfolgen.** Die Nachverfolgung gehört zum Auditzyklus.

## Prüfungsschwerpunkt

- Interne, externe und Drittanbieter-Audits unterscheiden und wissen, wer sich auf welches verlässt.
- Den Auditprozess, die Qualität von Nachweisen und Stichproben beschreiben.
- SOC 1, SOC 2 und SOC 3 sowie Typ I und Typ II vergleichen.
- Erklären, wie man den SOC-Bericht eines Lieferanten prüft, einschließlich User Entity Controls und Subservice-Organisationen.
- Beschreiben, wie man ein Audit effektiv begleitet.

## Zusammenfassung

- Ein Audit ist unabhängig, nutzt definierte Kriterien und stützt sich auf ausreichende, geeignete Nachweise.
- Interne, externe und Drittanbieter-Audits dienen unterschiedlichen Zielgruppen.
- Stichproben ermöglichen es Auditoren, häufig ausgeführte Kontrollen effizient zu testen.
- SOC 1 deckt Kontrollen für die Finanzberichterstattung ab, SOC 2 die Trust Services Criteria, SOC 3 eine öffentliche Zusammenfassung.
- Typ I bewertet die Ausgestaltung zu einem Stichtag; Typ II bewertet die operative Wirksamkeit über einen Zeitraum.
- Prüfen Sie Lieferantenberichte auf Umfang, Zeitraum, Abweichungen, User Entity Controls und Subservice-Organisationen.
