---
id: ccsp-l-2.3b
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.3
lang: de
title: Datenverschleierung, Tokenisierung und Data Loss Prevention
summary: 'Wie Sie die Exposition sensibler Daten in der Cloud reduzieren: Maskierung, Anonymisierung und Pseudonymisierung, Tokenisierung mit
  Vaults oder formatwahrender Verschlüsselung sowie DLP für Daten in motion, at rest und in use.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/188/final
  title: NIST SP 800-188, De-Identifying Government Data Sets
  checked: 2026-11-24
  expect:
  - de-identif
- url: https://csrc.nist.gov/pubs/sp/800/38/g/upd1/final
  title: NIST SP 800-38G, Format-Preserving Encryption
  checked: 2026-11-24
  expect:
  - format-preserving
- url: https://csrc.nist.gov/glossary/term/data_loss_prevention
  title: Data loss prevention (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - data loss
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
Ein Online-Reisebüro speichert Reisepassnummern, Kartennummern und Reisehistorien. Entwickler möchten Produktionsdaten in Testumgebungen haben, „um Fehler zu reproduzieren“, das Analyseteam benötigt fünf Jahre Buchungsdaten für Bedarfsprognosen, und das Zahlungsteam muss den Umfang seines Karten-Compliance-Audits reduzieren. Im letzten Monat hat ein Mitarbeiter eine Tabelle mit Reisepassnummern von 2.000 Kunden per E-Mail an eine private Adresse gesendet. Die Cloud-Sicherheitsleitung muss Kontrollen für Verschleierung, Tokenisierung und DLP entwerfen.
:::

## Was Sie wissen müssen

### Verschleierungstechniken

| Technik | Funktionsweise | Umkehrbar? | Typischer Einsatz |
|---|---|---|---|
| Maskierung (statisch) | Ersetzt Werte in einer Kopie (Testdaten) durch realistische fiktive oder gekürzte Werte | Nein | Test- und Entwicklungsumgebungen |
| Maskierung (dynamisch) | Zeigt bei Abfrage anhand der Benutzerrolle nur Teilwerte an | Darunterliegende Daten unverändert | Support-Masken, Berichte |
| Anonymisierung | Entfernt oder transformiert Identifikatoren, sodass Personen mit angemessenem Aufwand nicht re-identifiziert werden können | Nein | Open Data, breite Analysen |
| Pseudonymisierung | Ersetzt Identifikatoren durch Pseudonyme; Re-Identifizierung mit getrennt gehaltenen Informationen möglich | Ja, mit dem Schlüssel oder der Zuordnungstabelle | Analysen, Forschung |
| Generalisierung und Aggregation | Verringert Detailtiefe (Altersgruppen, Regionen) | Nein | Statistiken |

Anonymisierte Daten können aus dem Anwendungsbereich von Datenschutzgesetzen wie der DSGVO herausfallen, doch echte Anonymisierung ist schwierig: Kombinationen von Merkmalen (Postleitzahl, Geburtsdatum, Geschlecht) können Personen re-identifizieren. Pseudonymisierte Daten bleiben unter der DSGVO personenbezogene Daten. NIST SP 800-188 behandelt De-Identifizierungsverfahren und das Risiko der Re-Identifizierung.

### Tokenisierung

**Tokenisierung** ersetzt einen sensiblen Wert (etwa eine Kartennummer) durch ein Token ohne verwertbare Bedeutung. Zwei gängige Ansätze:

- **Vault-basierte Tokenisierung**: Ein Token-Dienst speichert die Zuordnung zwischen Tokens und echten Werten in einem geschützten Vault; nur der Vault kann detokenisieren.
- **Vaultless (kryptografische) Tokenisierung**: Nutzt **formatwahrende Verschlüsselung** (NIST SP 800-38G, FF1), sodass das Token dasselbe Format wie das Original (16 Ziffern) besitzt und mit dem Schlüssel umgekehrt werden kann.

Tokenisierung verringert die Anzahl der Systeme, die echte Kartendaten verarbeiten, und verkleinert damit den PCI-DSS-Geltungsbereich: Systeme, die ausschließlich Tokens sehen, können aus den meisten Anforderungen herausfallen, sofern sie nicht detokenisieren können.

### Data Loss Prevention

**DLP** erkennt und verhindert die unbefugte Offenlegung sensibler Daten:

- **Data in motion**: E-Mail-Gateways, Web-Proxys und Cloud Access Security Broker prüfen ausgehenden Datenverkehr.
- **Data at rest**: Scans von Speichern, Datenbanken und SaaS-Repositories finden sensible Daten am falschen Ort.
- **Data in use**: Endpoint-Agenten und Browser-Kontrollen unterbinden das Kopieren auf USB, das Drucken oder das Hochladen in nicht genehmigte Apps.

DLP stützt sich auf **Klassifizierung** und **Erkennungsregeln** (Muster wie Kartennummern mit Prüfsummenvalidierung, Reisepassformate, Schlüsselwörter, Fingerabdrücke bestimmter Dokumente, ML-Klassifikatoren). Zu den Aktionen zählen Blockieren, Warnen, Quarantäne, Verschlüsseln und Alarmieren. Feinabstimmung ist entscheidend: Bei zu vielen Fehlalarmen suchen Benutzer nach Umgehungswegen.

### Risiko der Re-Identifizierung messen

Prüfen Sie vor der Freigabe pseudonymisierter oder „anonymisierter“ Daten, wie leicht sich Datensätze wieder Personen zuordnen lassen. Zählen Sie, wie viele Datensätze jede Kombination von Quasi-Identifikatoren (Altersgruppe, Region, Geschlecht) teilen: Kombinationen, die nur bei sehr wenigen Datensätzen vorkommen, sind riskant. Techniken wie k-Anonymität (jede Kombination tritt mindestens k-mal auf), das Unterdrücken seltener Werte und das Hinzufügen von Rauschen senken das Risiko. Berücksichtigen Sie, wer die Daten erhält und über welche weiteren Daten diese Empfänger verfügen könnten; ein Datensatz, der für ein internes Team unbedenklich ist, eignet sich möglicherweise nicht für eine öffentliche Freigabe. Dokumentieren Sie die Bewertung und wiederholen Sie sie, wenn sich der Datensatz oder seine Empfänger ändern.

### Tokens in Protokollen und Analysen

Sobald Systeme Tokens verwenden, behalten Sie dies nachgelagert bei: Protokolle, Analysetabellen und Support-Werkzeuge sollten Tokens speichern, keine echten Werte. Detokenisierungsanfragen sollten selten, autorisiert und protokolliert sein und nur von einer kleinen Zahl von Systemen mit geschäftlicher Notwendigkeit kommen, etwa für Rückerstattungen oder Chargebacks.

## So funktioniert es in der Praxis

Das Konzept der Sicherheitsleitung:

1. **Testdaten**: Eine Maskierungs-Pipeline erstellt jede Nacht Testdatensätze: Namen werden durch fiktive Namen ersetzt, Reisepassnummern durch synthetische Werte mit gültigem Format, Kartennummern durch Testkartenbereiche, und Daten werden zeitlich verschoben. Produktionsdaten gelangen niemals in Testkonten.
2. **Analysen**: Buchungsdaten werden pseudonymisiert: Kunden-IDs durch Keyed Hashes ersetzt, Reisepassnummern entfernt, Geburtsdaten auf das Jahr verallgemeinert. Den Schlüssel für die Pseudonyme verwaltet das Datenschutzteam in einem separaten KMS-Schlüssel.
3. **Zahlungen**: Ein vom Zahlungsdienstleister betriebener Vault-basierter Tokenisierungsdienst gibt Tokens an das Buchungssystem zurück. Nur die Umgebung des Zahlungsdienstleisters sieht Kartennummern; die Cloud-Plattform des Reisebüros verarbeitet ausschließlich Tokens und entfernt damit den Großteil aus dem PCI-DSS-Geltungsbereich.
4. **DLP**: E-Mail- und Web-DLP-Regeln für Reisepass- und Kartenmuster mit Prüfsummenvalidierung; Blockieren ausgehender E-Mails mit mehr als 10 Treffern; Warnung und Protokollierung darunter; wöchentliche Speicherscans; Endpoint-DLP blockiert Uploads von Dateien mit der Kennzeichnung „Restricted“ in persönliche Cloud-Speicher.

Beschreibung einer DLP-Regel:

```
Regel: passport-numbers-external
Erkennung: Reisepassnummernmuster (Länderformate) in Nähe von "passport" oder einem Staatsangehörigkeitsfeld
Schwellenwert: 10 oder mehr Treffer in einer Nachricht oder Datei
Kanal: Ausgehende E-Mails und Web-Uploads an nicht-unternehmenseigene Domains
Aktion: Blockieren, Absender und Sicherheitsteam benachrichtigen, 1 Jahr protokollieren
Ausnahmen: Genehmigte Partner-Domains von Fluggesellschaften mit verschlüsselter Übertragung
```

Der Vorfall mit der Tabelle würde nun blockiert und gemeldet.

### Die richtige Technik wählen

Fragen Sie, wofür die Daten verwendet werden sollen. Wenn niemand jemals den echten Wert benötigt (Testdaten), maskieren Sie ihn unumkehrbar. Wenn ein vertrauenswürdiger Prozess Datensätze verknüpfen muss, aber keine Identitäten sehen darf (Analysen), pseudonymisieren Sie mit einem getrennt verwalteten Schlüssel. Wenn ein Geschäftsprozess gelegentlich den echten Wert benötigt (Rückerstattungen), tokenisieren Sie und schränken Sie die Detokenisierung ein. Wenn die Daten nicht abfließen dürfen, überwachen Sie die Ausgänge mit DLP.

:::predict Das Analyseteam fordert Buchungsdaten aus fünf Jahren an, darunter seltene Kombinationen aus Region und Geburtsjahr. Was muss geprüft werden, bevor der Export als anonym bezeichnet wird?

Bewerten Sie das Risiko einer Reidentifizierung anhand der Kombinationen indirekter Kennzeichen und der wahrscheinlich verfügbaren Zusatzdaten der Empfänger. Seltene Kombinationen können Personen identifizieren, selbst wenn direkte Kennungen entfernt wurden. Verringern Sie den Detailgrad, unterdrücken Sie riskante Datensätze, fassen Sie Ergebnisse zusammen oder behandeln Sie den Export mit passenden Zugriffs- und Aufbewahrungskontrollen als pseudonymisiert. Dokumentieren Sie Methode und Annahmen und wiederholen Sie die Bewertung, wenn sich Felder, Empfänger oder externe Datenquellen ändern. Erstellen Sie für die Fehlersuche in Produktionsumgebungen separat maskierte Testdaten, statt echte Kennungen zu exportieren. Die Bezeichnung „anonym“ ist eine Schlussfolgerung, die Nachweise braucht, und ersetzt keine Bewertung des Verknüpfungsrisikos. Die für die Daten verantwortliche Person sollte Zielgruppe und erforderliche Analyseentscheidungen benennen. So lässt sich feststellen, ob genaue Datumsangaben und detaillierte Standorte nötig sind oder gruppierte Werte genügen. Bewahren Sie die Bewertung mit der Exportfreigabe auf, geben Sie die Transformationsversion an und beschränken Sie den Zugriff auf die geprüften Empfänger. Wird der Datensatz aktualisiert, bewerten Sie ihn erneut, denn neue Einträge können verändern, welche Kombinationen selten sind.
:::

:::warning Häufige Fehler
- **Produktionsdaten in Testumgebungen kopieren.** Testumgebungen sind schwächer geschützt. Maskieren Sie zuerst.
- **Pseudonymisierte Daten als anonym bezeichnen.** Sie bleiben personenbezogene Daten; schützen Sie sie weiterhin.
- **Schwache Anonymisierung.** Kombinationen von Merkmalen ermöglichen die Re-Identifizierung von Personen. Bewerten Sie das Re-Identifizierungsrisiko.
- **Tokenisierungssysteme, die viele Apps zur Detokenisierung aufrufen können.** Die Reduzierung des Geltungsbereichs geht verloren. Beschränken Sie die Detokenisierung.
- **DLP-Regeln ohne Prüfsummen oder Kontext.** Fehlalarme frustrieren Benutzer. Validieren Sie Muster.
- **DLP nur bei E-Mails einsetzen.** Daten fließen auch über Web-Uploads, SaaS-Freigaben und Endpoints ab.
:::

:::exam-lens Prüfungsschwerpunkt
- Maskierung, Anonymisierung, Pseudonymisierung und Generalisierung unterscheiden.
- Vault-basierte und formatwahrende Tokenisierung sowie deren Auswirkung auf den Compliance-Geltungsbereich erklären.
- DLP für Data in motion, at rest und in use mit Erkennung und Aktionen gestalten.
- Die Technik anhand des Verwendungszwecks der Daten auswählen.
:::

## Zusammenfassung

- Verschleierung reduziert die Exposition: Maskierung für Tests, Pseudonymisierung für Analysen, Anonymisierung nur mit Sorgfalt.
- Tokenisierung hält echte Werte an wenigen Orten und kann den PCI-DSS-Geltungsbereich verkleinern.
- DLP überwacht Datenabflüsse über E-Mail, Web, SaaS und Endpoints.
- Erkennungsqualität und Feinabstimmung entscheiden darüber, ob DLP funktioniert.
- Wählen Sie die Techniken danach aus, wie die Daten verwendet werden.
