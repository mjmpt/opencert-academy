---
id: ccsp-l-2.4
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.4
lang: de
title: 'Datenermittlung: strukturierte, unstrukturierte und semistrukturierte Daten'
summary: 'Wie Sie sensible Daten in Cloud-Umgebungen auffinden: Ermittlungsansätze für strukturierte, semistrukturierte und unstrukturierte Daten,
  Metadaten- und Inhaltsanalyse, Kenntnis des Speicherorts sowie Nutzung der Ermittlungsergebnisse.'
origin: ai-draft
sources:
- url: https://cloudsecurityalliance.org/research/guidance
  title: CSA Security Guidance
  checked: 2026-11-24
  expect:
  - security guidance
- url: https://csrc.nist.gov/pubs/sp/800/122/final
  title: NIST SP 800-122, Guide to Protecting the Confidentiality of PII
  checked: 2026-11-24
  expect:
  - personally identifiable information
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
Nach einer Übernahme übernimmt ein Gesundheitsunternehmen 40 Cloud-Konten, 900 Speicher-Buckets, 120 Datenbanken und drei SaaS-Dateifreigabe-Mandanten. Niemand weiß, wo Patientendaten liegen. Die Datenschutzbeauftragte muss der Aufsichtsbehörde innerhalb von 90 Tagen melden, welche Systeme Gesundheitsinformationen enthalten, und der CISO möchte Kontrollen nur dort anwenden, wo sie benötigt werden. Die Cloud-Sicherheitsleitung muss eine Datenermittlung über die gesamte Umgebung durchführen.
:::

## Was Sie wissen müssen

### Warum Ermittlung an erster Stelle steht

Klassifizierung, Verschlüsselung, Zugriffskontrolle, Aufbewahrung und Reaktion auf Sicherheitsvorfälle hängen davon ab zu wissen, wo sich sensible Daten befinden. Die Ermittlung (Discovery) findet sie, misst ihren Umfang und zeigt, wo sie gespeichert sind und wer darauf zugreifen kann. In der Cloud breiten sich Daten schnell aus: Täglich entstehen neue Buckets, Exporte, Backups, Notebooks und SaaS-Freigaben, weshalb die Ermittlung kontinuierlich erfolgen muss.

### Datentypen

| Typ | Beschreibung | Beispiele | Ermittlungsansatz |
|---|---|---|---|
| Strukturiert | Festes Schema, Zeilen und Spalten | Relationale Datenbanken, Data Warehouses | Schema- und Spaltennamenanalyse, Stichproben von Werten, Musterabgleich |
| Semistrukturiert | Selbstbeschreibende, aber flexible Struktur | JSON, XML, Protokolle, NoSQL-Dokumente, Parquet | Schlüssel und Werte parsen, Musterabgleich auf Feldern |
| Unstrukturiert | Kein vordefiniertes Modell | Dokumente, E-Mails, Bilder, Audio, Freitext | Inhaltsprüfung, OCR für Bilder, ML-Klassifikatoren |

Semistrukturierte Daten sind in Cloud-Protokollen und Ereignisströmen weit verbreitet und enthalten oft personenbezogene Daten in unerwarteten Feldern.

### Ermittlungsmethoden

- **Metadatenbasiert**: Prüfung von Namen, Labels, Tags, Eigentümern, Schemata und Dateitypen. Schnell, übersieht aber falsch beschriftete Daten.
- **Inhaltsbasiert**: Untersuchung des eigentlichen Inhalts mithilfe von Mustern (reguläre Ausdrücke mit Validierung), Wörterbüchern und Schlüsselwörtern sowie **ML-Klassifikatoren** für Dokumente. Genauer, aber kostenintensiver.
- **Labelbasiert**: Nutzung vorhandener Klassifizierungslabels, die von Benutzern oder Werkzeugen vergeben wurden.
- **Stichprobenverfahren**: Prüfung einer Stichprobe von Zeilen oder Dateien zur Abschätzung des Inhalts, danach vollständiger Scan bei hohem Risiko.

Cloud-native Ermittlungsdienste und Werkzeuge für Data Security Posture Management verbinden sich über APIs mit Speichern, Datenbanken und SaaS, erstellen **Datenprofile** (Arten sensibler Daten, Mengen, Risikobewertungen) und bilden Zugriffspfade ab.

### Datenstandort

Die Ermittlung erfasst außerdem, **wo** sich Daten befinden: Konto, Dienst, Region und Land. Dies beantwortet Fragen zur Datenresidenz, deckt Kopien in unerwarteten Regionen auf und speist die Datenlandkarte. Der Standort ist entscheidend für rechtliche Zuständigkeiten, Übermittlungsregeln und Meldepflichten bei Vorfällen.

### Umgang mit Ermittlungsergebnissen

Die Ergebnisse steuern die nächsten Schritte: Klassifizierungslabels bestätigen und anwenden, Daten am falschen Ort verschieben oder löschen, Zugriffe einschränken, mit geeigneten Schlüsseln verschlüsseln, Aufbewahrungsfristen festlegen und die Datenspeicher in die Überwachung aufnehmen. Verfolgen Sie Feststellungen bis zum Abschluss wie Schwachstellen.

### Ermittlung in SaaS- und Kollaborationswerkzeugen

SaaS-Dateifreigabe- und Kollaborationsplattformen sind häufig die größte Quelle unverwalteter sensibler Daten: aus Systemen exportierte Tabellen, mit externen Gästen geteilte Dokumente, Dateien in persönlichen Arbeitsbereichen. Nutzen Sie die eigenen Ermittlungs- und DLP-Funktionen des SaaS-Anbieters oder einen Cloud Access Security Broker, der sich über APIs anbindet. Suchen Sie nicht nur nach sensiblen Inhalten, sondern auch nach riskanten Freigaben: öffentliche Links, Freigaben an private E-Mail-Adressen und Dateien von Personen, die das Unternehmen verlassen haben. Stimmen Sie sich vor dem Scannen von Mitarbeiterinhalten mit Rechtsabteilung und Personalabteilung ab, da die Ermittlung personenbezogene Daten berührt und Mitbestimmungs- oder Datenschutzregeln unterliegen kann.

### Ermittlung an die Unternehmensführung berichten

Stellen Sie Ermittlungsergebnisse als Risiko dar, nicht als reine Zählwerte: wie viele sensible Daten an nicht genehmigten Orten liegen, wie viele extern exponiert sind, wie viele keinen Eigentümer haben und wie sich diese Zahlen Monat für Monat entwickeln.

## So funktioniert es in der Praxis

Der 90-Tage-Plan der Sicherheitsleitung:

1. **Bestandsaufnahme** (Woche 1 bis 2): Alle Konten, Buckets, Datenbanken und SaaS-Mandanten samt Eigentümern über Cloud-APIs und die SaaS-Admin-Konsolen auflisten.
2. **Metadaten-Scan** (Woche 2 bis 3): Datenspeicher mit Namen oder Tags, die auf Gesundheitsdaten hinweisen („patients“, „claims“, „lab“), sowie alle Speicher ohne Eigentümer-Tags markieren.
3. **Inhalts-Scan** (Woche 3 bis 8): Cloud-native Ermittlungsprofile für Datenbanken und Buckets; Inhaltsprüfung unstrukturierter Dateien mit Mustern für Patienten-IDs, Versicherungsnummern und Diagnosecodes; OCR für gescannte Überweisungsbriefe.
4. **Ergebnisse**:

| Feststellung | Anzahl | Maßnahme |
|---|---|---|
| Datenbanken mit Patientendaten | 18 | Als Restricted klassifizieren, CMEK, Zugriffsüberprüfung |
| Buckets mit Patientendokumenten | 41 (6 öffentlich geteilte Links) | Öffentliche Links entfernen, in genehmigtes Konto verschieben |
| Protokollströme mit Patienten-IDs | 9 | An der Quelle maskieren, alte Protokolle bereinigen |
| Extern geteilte SaaS-Ordner mit Gesundheitsdaten | 230 | Mit Eigentümern prüfen, nicht benötigte Freigaben widerrufen |
| Kopien in einer nicht genehmigten Region | 3 | Migrieren und löschen |

5. **Kontinuierliche Ermittlung**: wöchentliche Scans neuer Speicher, Alarme bei neuen sensiblen Daten an nicht genehmigten Orten, vierteljährliche Berichterstattung an die Datenschutzbeauftragte.

Der Bericht an die Aufsichtsbehörde führt die 18 Datenbanken, 41 Buckets und die SaaS-Standorte samt ihren Kontrollen und der abgeschlossenen Behebung auf.

### Genauigkeit und Kosten

Inhalts-Scans großer Bestände kosten Geld und Zeit. Priorisieren Sie nach Risiko: Scannen Sie zuerst Speicher mit breitem Zugriff, externer Freigabe oder ohne Eigentümer; nehmen Sie bei großen Speichern mit geringem Risiko Stichproben; und scannen Sie Speicher mit bestätigten sensiblen Daten vollständig. Messen Sie Fehlalarme und passen Sie Muster an, insbesondere bei Kennungen, die anderen Zahlen ähneln.

### Praxisbeispiel: Einen Kundendatenexport eingrenzen

Ein Abrechnungsteam fordert eine wöchentliche Datei an, um fehlgeschlagene Zahlungen abzugleichen. Im Antrag wird der Abgleich als Zweck genannt, zunächst aber das vollständige Kundenprofil angefordert. Die Datenschutzverantwortliche vergleicht jedes angeforderte Feld mit diesem Zweck. Eine Transaktionsreferenz, ein Betrag, ein Zeitstempel und ein Status können den Abgleich unterstützen. Eine Privatanschrift, ein Geburtsdatum und Supportnotizen helfen nicht dabei, den Zahlungsstatus zu klären. Werden diese Angaben entfernt, sinkt das Risiko, ohne dass die Aufgabe beeinträchtigt wird.

Anschließend prüft die Verantwortliche den Zielort. Ein freigegebener Ordner mit weitreichendem Zugriff für die Abteilung ist nicht allein deshalb geeignet, weil er praktisch ist. Die Datei sollte an einen geschützten Speicherort gehen, auf den die namentlich festgelegten Mitglieder des Abrechnungsteams zugreifen können. Für die Übertragung ist der von der Organisation genehmigte Schutz zu verwenden. Erhält ein Partner die Datei, müssen die Vereinbarung und die dokumentierten Anweisungen die zulässige Nutzung, die Weitergabe, die Löschung und die Meldung von Vorfällen festlegen. Eine technische Maßnahme kann weder einen unklaren Zweck noch einen nicht autorisierten Empfänger ausgleichen.

Bevor der wiederkehrende Export aktiviert wird, sind eine verantwortliche Person und ein Ablauf- oder Prüftermin festzulegen. Die verantwortliche Person bestätigt, dass die Felder weiterhin erforderlich sind, wenn sich der Abgleichsprozess ändert. Zugriffsprotokolle und ein Beispielsexport belegen, dass die tatsächliche Ausgabe dem genehmigten Entwurf entspricht. Wird ein neues Feld hinzugefügt, wiederholt das Team die Prüfung, statt anzunehmen, dass die frühere Entscheidung auch dafür gilt. So werden Datenminimierung, Zugriffskontrolle und Lebenszyklussteuerung in einem regelmäßigen Arbeitsablauf verbunden.

:::predict Ein Supportexport enthält Kundennamen, Kontokennungen und ein Freitextfeld. Was sollte die Datenschutzverantwortliche verlangen, bevor der Export weitergegeben wird?
Die Verantwortliche sollte jedes Feld klassifizieren, Empfänger und Zweck bestätigen, nicht erforderliche Felder entfernen und eine genehmigte geschützte Übertragung mit festgelegter Aufbewahrungsfrist nutzen. Das Freitextfeld muss besonders geprüft werden, weil Mitarbeitende dort vertrauliche Angaben eingetragen haben könnten, die das Schema nicht erkennt. Die Entscheidung ist zu dokumentieren und es ist sicherzustellen, dass der Zugriff endet, sobald der geschäftliche Bedarf entfällt.
:::

:::warning Häufige Fehler
- **Sich nur auf Namen und Tags verlassen.** Sensible Daten verbergen sich in „temp“- und „export“-Buckets. Prüfen Sie den Inhalt.
- **Semistrukturierte Protokolle ignorieren.** Personenbezogene Daten in Protokollen verbreiten sich stark. Scannen Sie Protokollspeicher.
- **Einmalige Ermittlung.** Täglich entstehen neue Daten. Machen Sie die Ermittlung kontinuierlich.
- **Den Standort nicht erfassen.** Fragen zur Datenresidenz bleiben unbeantwortet. Erfassen Sie Region und Land.
- **Feststellungen ohne Eigentümer.** Niemand behebt sie. Weisen Sie Eigentümer zu und verfolgen Sie die Behebung.
- **Alles vollständig in voller Tiefe scannen.** Die Kosten explodieren. Priorisieren Sie nach Risiko und arbeiten Sie mit Stichproben.

- **Scannen ohne rechtliche Prüfung.** Die Prüfung von Postfächern oder Dateien von Mitarbeitenden erfordert unter Umständen eine Rechtsgrundlage und Abstimmung. Vereinbaren Sie den Umfang zuerst mit Rechts- und Personalabteilung.
- **Ermittlungswerkzeuge mit weitreichenden Schreibrechten.** Ein kompromittierter Scanner könnte Daten verändern oder löschen. Geben Sie der Ermittlung nur Lesezugriff.

- **Backups und Snapshots ignorieren.** Sie enthalten Kopien sensibler Daten, die bei Scans produktiver Speicher übersehen werden. Beziehen Sie diese in den Umfang ein oder verlassen Sie sich auf deren Ablauf.
:::

:::exam-lens Prüfungsschwerpunkt
- Strukturierte, semistrukturierte und unstrukturierte Daten sowie deren Ermittlungsansätze unterscheiden.
- Metadaten-, Inhalts-, Label- und Stichprobenmethoden angemessen einsetzen.
- Den Datenstandort für Datenresidenz und rechtliche Zuständigkeit erfassen.
- Ermittlungsergebnisse in Klassifizierung, Schutz und Behebung überführen.
:::

## Zusammenfassung

- Die Ermittlung zeigt Ihnen, wo sensible Daten liegen, bevor Sie sie schützen.
- Strukturierte, semistrukturierte und unstrukturierte Daten erfordern unterschiedliche Techniken.
- Kombinieren Sie Metadaten- und Inhaltsprüfung und priorisieren Sie nach Risiko.
- Erfassen Sie, wo Daten gespeichert sind.
- Führen Sie die Ermittlung kontinuierlich durch und verfolgen Sie Feststellungen bis zum Abschluss.
- Beziehen Sie SaaS- und Kollaborationswerkzeuge in die Ermittlung ein, suchen Sie neben sensiblen Inhalten auch nach riskanten Freigaben und berichten Sie Ergebnisse an die Unternehmensführung als Risikotrends statt als reine Zählwerte.
