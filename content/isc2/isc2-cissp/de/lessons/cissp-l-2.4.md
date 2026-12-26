---
id: cissp-l-2.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.4
lang: de
title: Den Datenlebenszyklus und Datenrollen verwalten
summary: Datenrollen (Owner, Controller, Custodian, Processor, User, Subject), Erhebung, Speicherort, Pflege, Aufbewahrung, Remanenz und Vernichtung.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/glossary/term/data_steward
  title: Data steward (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - steward
- url: https://csrc.nist.gov/pubs/sp/800/88/r1/final
  title: SP 800-88 Rev. 1, Guidelines for Media Sanitization (NIST)
  checked: 2026-11-23
  expect:
  - media sanitization
- url: https://csrc.nist.gov/glossary/term/object_reuse
  title: Object reuse (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - object reuse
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
Ein Versicherungsunternehmen speichert Schadensakten von Kunden in einem Kernsystem, Kopien davon in einem Data Warehouse, Auszüge auf Laptops von Analysten und Anhänge in E-Mails. Ein Kunde verlangt nach Datenschutzrecht die Löschung seiner Daten. Niemand kann sagen, wo alle Kopien liegen, wem welche Kopie gehört oder wie lange sie aufbewahrt werden darf. Gleichzeitig möchte ein Team für maschinelles Lernen ein Modell auf historischen Schadensfällen trainieren. Der Sicherheitsmanager wird beauftragt, den Datenlebenszyklus abzubilden, die Rollen zu benennen, die in jeder Phase entscheiden, und Kontrollen festzulegen, damit Daten von der Entstehung bis zur Vernichtung geschützt sind.
:::

## Was Sie wissen müssen

### Der Datenlebenszyklus

Daten durchlaufen mehrere Phasen. Verschiedene Autoren benennen sie leicht unterschiedlich, doch die Abfolge ist stabil.

| Phase | Was geschieht | Typische Kontrollen |
|---|---|---|
| Erstellen oder erheben | Daten werden erzeugt, erfasst oder empfangen | Nur das Erforderliche erheben, klassifizieren, kennzeichnen, Zweck und Rechtsgrundlage dokumentieren |
| Speichern | Daten werden in einem System abgelegt | Verschlüsselung, Zugriffskontrolle, Backup, Standortregeln |
| Nutzen | Daten werden gelesen, verarbeitet oder verändert | Least Privilege, Überwachung, Maskierung, Integritätsprüfungen |
| Teilen | Daten gelangen intern oder extern an andere | Verträge, sichere Kanäle, DLP, Rechteverwaltung |
| Archivieren | Daten werden zur späteren Einsicht vorgehalten | Günstigerer Speicher mit Schutz, Aufbewahrungsfrist, Zugriffsbeschränkungen |
| Vernichten | Daten werden gelöscht und Datenträger bereinigt | Zugelassene Bereinigung, Verifizierung, Nachweise |

Sicherheitsanforderungen gelten in jeder Phase und verändern sich, wenn Daten wandern. Archivierte Daten bleiben schutzbedürftig. Geteilte Daten verlassen Ihre direkte Kontrolle, sodass Verträge und technische Maßnahmen an Bedeutung gewinnen.

### Datenrollen

| Rolle | Aufgabe |
|---|---|
| Dateneigentümer (Data Owner, im Datenschutzrecht mit Nuancen vergleichbar mit dem Controller) | Leitende Geschäftsrolle, die über Klassifizierung, Zugriffsrechte und Aufbewahrungsdauer entscheidet |
| Data Steward | Kümmert sich im Auftrag des Eigentümers um alltägliche Datenqualität, Definitionen und Richtlinienumsetzung |
| Datenverwalter (Data Custodian) | Betreibt die Systeme und setzt technische Kontrollen wie Backups und Zugriffseinstellungen um |
| Verantwortlicher (Data Controller) | Entscheidet im Datenschutzrecht über Zwecke und Mittel der Verarbeitung personenbezogener Daten |
| Auftragsverarbeiter (Data Processor) | Verarbeitet personenbezogene Daten im Auftrag des Verantwortlichen auf vertraglicher Grundlage |
| Betroffene Person (Data Subject) | Die Person, auf die sich die personenbezogenen Daten beziehen |
| Datennutzer (Data User) | Person oder System, die im Rahmen erteilter Rechte mit den Daten arbeitet |

Im Datenschutzrecht trägt der Verantwortliche die rechtliche Hauptpflicht und muss mit jedem Auftragsverarbeiter einen Vertrag schließen. Ein Cloud-Anbieter, der Daten Ihrer Kunden speichert, ist typischerweise Auftragsverarbeiter. Rechenschaftspflichtig bleibt der Verantwortliche.

### Datenzustände

Der Schutz unterscheidet sich je nach Zustand.

| Zustand | Bedeutung | Kontrollen |
|---|---|---|
| Im Ruhezustand (At Rest) | Auf Datenträger, Band oder in einer Datenbank gespeichert | Verschlüsselung, Zugriffskontrolle, sichere Lagerung |
| Bei Übertragung (In Transit) | Bewegung über ein Netzwerk | TLS, VPN, sicherer Dateitransfer |
| In Verwendung (In Use) | In den Arbeitsspeicher geladen und verarbeitet | Speicherschutz, sichere Enklaven, Maskierung, Kontrollen auf Anwendungsebene |

### Datenminimierung und Datenqualität

Erheben und speichern Sie nur das Erforderliche. Weniger Daten bedeuten weniger Schutzaufwand, weniger Umfang bei rechtlichen Auskunftsersuchen und geringeren Schaden bei einer Sicherheitsverletzung. Datenqualität (Genauigkeit, Vollständigkeit, Konsistenz) ist eine Frage der Integrität. Fehlerhafte Daten führen zu Fehlentscheidungen, auch in automatisierten Systemen.

### Techniken zur De-Identifizierung

| Technik | Grundgedanke | Hinweise |
|---|---|---|
| Maskierung | Teile eines Werts verbergen (etwa nur letzte vier Ziffern zeigen) | Nützlich für Anzeigen und Testdaten |
| Tokenisierung | Wert durch ein zufälliges Token ersetzen; Zuordnung liegt in einem sicheren Vault | Gängig bei Kartennummern, nur über den Vault umkehrbar |
| Pseudonymisierung | Identifikatoren durch Pseudonyme ersetzen, separaten Schlüssel aufbewahren | Bleibt nach vielen Gesetzen personenbezogenes Datum |
| Anonymisierung | Identifizierbarkeit entfernen, sodass eine Re-Identifizierung nach vernünftigem Ermessen ausgeschlossen ist | Schwer erreichbar, Verknüpfungsrisiko prüfen |
| Aggregation | Gruppen statt Einzelpersonen ausweisen | Kleine Gruppen können weiterhin Einzelne erkennbar machen |
| Verschlüsselung | Daten ohne Schlüssel unlesbar machen | Schützt die Vertraulichkeit, Daten bleiben aber personenbezogen |

### Datenkartierung und -erkennung

Sie können den Lebenszyklus von Daten nicht steuern, die Sie nicht finden. Eine Datenlandkarte (Data Map) hält fest, wo jeder Datentyp liegt, wem er gehört, welche Flüsse bestehen und welche Systeme sowie Anbieter ihn berühren. Discovery-Werkzeuge durchsuchen Ablagen nach Mustern, und Datenflussdiagramme zeigen Übermittlungen. Solche Karten unterstützen Datenschutzanfragen, Vorfallreaktion und Aufbewahrung.

### Object Reuse und Restdaten

Wenn Speicherplatz oder Arbeitsspeicher neu vergeben wird, dürfen frühere Inhalte nicht an den nächsten Nutzenden gelangen. Kontrollen umfassen das Bereinigen von Arbeits- und Datenspeicher vor der Wiederverwendung sowie die Verschlüsselung von Volumes, sodass alte Inhalte unlesbar bleiben.

### Lebenszyklus-Governance

Richtlinien legen Aufbewahrungsfristen je Datentyp, Genehmigungswege für Ausnahmen und Nachweise der Vernichtung fest. Legal Holds setzen die Vernichtung aus, wenn ein Rechtsstreit oder eine Untersuchung droht. Schriftgutverwaltung und Sicherheit arbeiten zusammen, damit sowohl Aufbewahrungs- als auch Löschpflichten erfüllt werden.

## So funktioniert es in der Praxis

### Kartierung der Schadensdaten eines Kunden

1. Daten identifizieren: Name des Anspruchstellers, Adresse, Verletzungsdetails, Bankverbindung, Fotos.
2. Datenfluss nachverfolgen: Webformular zum Kernsystem, nächtlicher Extrakt ins Data Warehouse, Ad-hoc-Exporte an Analysten, E-Mail-Anhänge an Gutachter und Werkstätten.
3. Eigentümer und Rollen zuweisen.

| Element | Eigentümer | Steward | Verwalter |
|---|---|---|---|
| Stammdaten der Schäden | Chief Claims Officer | Leitung Schadensdaten | Plattformteam |
| Data-Warehouse-Kopie | Chief Claims Officer | Leitung Analysedaten | Data Engineering |
| E-Mail-Anhänge | Einzelne Sachbearbeitende | Leitung Schadensdaten | Messaging-Team |

4. Lebenszykluskontrollen an jedem Punkt anwenden: Verschlüsselung im Ruhezustand im Kernsystem und Warehouse, DLP für E-Mail, keine Extrakte auf Laptops außer in einen verwalteten sicheren Arbeitsbereich, Aufbewahrungsfristen von sieben Jahren nach Abschluss des Falls sofern gesetzlich nichts anderes gilt, sowie Löschjobs, die auch Kopien erfassen.

### Beantwortung des Löschersuchens

Das Datenschutzteam prüft, ob gesetzliche Pflichten eine weitere Aufbewahrung vorschreiben. Soweit eine Löschung zulässig ist, leitet die Datenlandkarte die Entfernung aus Kernsystem, Data Warehouse und Analysten-Arbeitsbereich. Backups laufen turnusmäßig aus, und ein Vermerk hält fest, dass die Daten nicht zur Nutzung wiederhergestellt werden. Das Team antwortet fristgerecht mit einem Protokoll der Maßnahmen.

### Maschinelles Lernen sicher ermöglichen

Statt Rohdaten zu kopieren, erstellen Sie einen de-identifizierten Trainingsdatensatz.

```
Quelle:         Schadens-Data-Warehouse, abgeschlossene Fälle 2015-2024
Transformation: Namen, Adressen und Bankdaten entfernen
                Schadens-ID durch zufälliges Token ersetzen
                Alter in 10-Jahres-Spannen verallgemeinern; Postleitzahl kürzen
Prüfung:        Test auf Re-Identifizierungsrisiko; Mindestgruppengröße 10
Umgebung:       Isolierter Analyse-Arbeitsbereich, kein Internet, protokollierter Zugriff
Aufbewahrung:   Trainingssatz 12 Monate nach Modellfreigabe löschen
Freigabe:       Dateneigentümer und Datenschutzbeauftragter
```

Die Dokumentation der Entscheidung belegt die gebotene Sorgfalt und dient als Grundlage für spätere Audits.

### Prüfpunkte im Lebenszyklus

| Prüfpunkt | Frage |
|---|---|
| Erhebung | Benötigen wir dieses Feld, und haben wir eine Rechtsgrundlage? |
| Speicherung | Sind die Daten klassifiziert, verschlüsselt und gesichert? |
| Weitergabe | Gibt es einen Vertrag und einen sicheren Übertragungsweg? |
| Aufbewahrung | Läuft die Frist und wird sie überwacht? |
| Vernichtung | Ist die Methode zugelassen und das Ergebnis dokumentiert? |

:::predict Nachweis: Ein Mitarbeiter möchte vor seinem Ausscheiden einen Kundendatenexport auf ein privates Gerät kopieren. Der Datensatz enthält regulierte Daten, hat ein genehmigtes Aufbewahrungsdatum und das Gerät wird nicht verwaltet. Was sollte der Dateneigentümer zuerst entscheiden?
Die Kopie auf das private Gerät zunächst untersagen. Der Datensatz ist reguliert und das Gerät wird nicht verwaltet. Daher sollte der Eigentümer vor jeder Übertragung den rechtmäßigen Zweck und den Empfänger bestätigen. Gibt es einen berechtigten Bedarf, sollen nur die erforderlichen Felder über einen genehmigten, verwalteten Arbeitsbereich mit namentlich beschränktem Zugriff und Protokollierung übermittelt werden. Die Entscheidung und den Umgang mit der Aufbewahrung im Ticket festhalten.
:::

### Durchgearbeitetes Beispiel: Die Entscheidung anwenden

Der Dateneigentümer sollte die nicht verwaltete Kopie untersagen, den Geschäftszweck und den berechtigten Empfänger bestätigen und anschließend einen genehmigten Übertragungsweg vorgeben. Entscheidungen zu Klassifizierung, rechtmäßiger Nutzung, Aufbewahrung, Zugriff und Löschung fallen in die Verantwortlichkeit des Dateneigentümers. Der Systemeigentümer betreibt die Plattform und kann Kontrollen umsetzen, darf aber keinen neuen Datenzweck eigenständig genehmigen. Im Ticket sollten Datensatz, anfragende Person, Zweck, Empfänger und benötigter Termin stehen. Der Eigentümer prüft, ob die Anfrage zur dokumentierten Klassifizierung und Aufbewahrungsregel passt. Ist der Zweck berechtigt, kann das Team einen verwalteten Arbeitsbereich verwenden, in dem nur namentlich benannte Mitarbeitende Zugriff haben und die Überwachung aktiviert ist. Fehlt ein berechtigter Zweck, wird die Anfrage abgelehnt und der Grund dokumentiert. Am Aufbewahrungsdatum wendet die zuständige Stelle das genehmigte Löschverfahren an und bewahrt den Erledigungsnachweis auf. Anhand dieser kurzen Entscheidungsspur kann ein Prüfer die geschäftliche Befugnis mit dem technischen Umgang verknüpfen. Außerdem verhindert sie, dass eine erfolgreiche Dateiübertragung als Beleg für ihre Angemessenheit gilt.

:::warning Häufige Fehler
- **Den Systemeigentümer für den Dateneigentümer halten.** Der Fachbereich entscheidet über die Daten, die IT betreibt das System.
- **Kopien vergessen.** Extrakte, Backups und E-Mail-Anhänge existieren außerhalb des Hauptsystems.
- **Pseudonymisierte Daten für anonym halten.** Existiert ein Schlüssel, bleiben es nach den meisten Gesetzen personenbezogene Daten.
- **Übermäßige Aufbewahrung.** Daten endlos aufzubewahren erhöht Schaden bei Vorfällen und rechtliche Risiken.
- **Den Zustand „In Use“ übergehen.** Daten im Arbeitsspeicher und in Analysewerkzeugen sind auf andere Weise exponiert.
- **Keine Vernichtungsnachweise.** Prüfer werden einen Beleg verlangen.
:::

:::exam-lens Prüfungsschwerpunkt
- Benennen Sie die Lebenszyklusphasen und ordnen Sie jeweils Kontrollen zu.
- Unterscheiden Sie Data Owner, Steward, Custodian, Controller, Processor und Data Subject.
- Erkennen Sie Schutzmethoden für Daten im Ruhezustand, bei Übertragung und in Verwendung.
- Wählen Sie Maskierung, Tokenisierung, Pseudonymisierung oder Anonymisierung passend zum Bedarf.
- Wenden Sie Regeln zu Datenminimierung, Kartierung und Aufbewahrung auf ein Szenario an.
:::

## Zusammenfassung

- Daten durchlaufen Entstehung, Speicherung, Nutzung, Weitergabe, Archivierung und Vernichtung.
- Rollen regeln Entscheidungsrechte: Owner und Controller entscheiden, Steward leitet an, Custodian betreibt, Processor handelt vertraglich.
- Schützen Sie Daten im Ruhezustand, bei Übertragung und in Verwendung mit passenden Kontrollen.
- Minimierung, Kartierung und Aufbewahrungssteuerung reduzieren Risiko und Kosten.
- Verfahren zur De-Identifizierung unterscheiden sich in Schutzwirkung und rechtlicher Einordnung.
- Belegen Sie die Vernichtung und beachten Sie Legal Holds.
