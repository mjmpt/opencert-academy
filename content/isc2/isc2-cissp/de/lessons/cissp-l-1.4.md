---
id: cissp-l-1.4
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-1.4
lang: de
title: 'Recht, Regulierung und Compliance: Datenschutz, Sicherheitsvorfälle, geistiges Eigentum, grenzüberschreitende Daten'
summary: 'Die rechtlichen Themen, die ein CISSP kennen muss: Datenschutzgesetze wie die DSGVO, Meldepflichten bei Vorfällen, geistiges Eigentum,
  Lizenzierung, Import- und Exportregeln sowie grenzüberschreitender Datenverkehr.'
origin: ai-draft
sources:
- url: https://commission.europa.eu/law/law-topic/data-protection_en
  title: Data protection (European Commission)
  checked: 2026-11-23
  expect:
  - data protection
- url: https://www.nist.gov/privacy-framework
  title: Privacy Framework (NIST)
  checked: 2026-11-23
  expect:
  - privacy framework
- url: https://csrc.nist.gov/glossary/term/personally_identifiable_information
  title: Personally identifiable information (NIST CSRC glossary)
  checked: 2026-11-23
  expect:
  - personally identifiable information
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
Ein Softwareunternehmen mit Hauptsitz in Kanada betreibt seine Kundensupport-Plattform in Irland, speichert Backups in den Vereinigten Staaten und verkauft an Einzelhandelskunden in Deutschland und Brasilien. Ein ehemaliger Entwickler wechselt zu einem Wettbewerber und nimmt Quellcode mit. Gleichzeitig legt ein fehlkonfigurierter Speicher-Bucket Kontaktdaten von Kunden offen. Der Chefjustiziar stellt dem Sicherheitsmanager in einer Sitzung drei Fragen: Welche Gesetze gelten, wen muss das Unternehmen bis wann benachrichtigen und wie schützen wir unser eigenes geistiges Eigentum? Aufgabe des Managers ist es nicht, Rechtsberatung zu leisten, sondern Pflichten zu erfassen, die Rechtsabteilung einzubinden und sicherzustellen, dass Kontrollen und Verfahren diese erfüllen.
:::

## Was Sie wissen müssen

### Warum eine ganzheitliche Sicht nötig ist

Pflichten der Informationssicherheit entstehen aus mehreren Richtungen zugleich: Straf- und Zivilrecht, Datenschutzrecht, branchenspezifische Vorschriften, Verträge und Industriestandards. Gesetze greifen je nach Standort der Organisation, der betroffenen Person, der Daten oder des Dienstes. Eine ganzheitliche Sicht bedeutet, all diese Anforderungen gemeinsam zu identifizieren und Konflikte mit der Rechtsabteilung zu klären, statt jedes Land oder jede Regel isoliert zu betrachten. Von einem CISSP wird erwartet, die Konzepte zu kennen und zu erkennen, wann juristischer Rat einzuholen ist, nicht Gesetze selbst auszulegen.

### Rechtssysteme

| System | Grundgedanke | Beispiele |
|---|---|---|
| Kontinentaleuropäisches Recht (Civil Law) | Geschriebene Gesetze sind die Hauptquelle; Gerichte wenden Gesetzbücher an | Großteil Kontinentaleuropas, Lateinamerika |
| Fallrecht (Common Law) | Präzedenzfälle aus Gerichtsentscheidungen prägen das Recht | Vereinigte Staaten, Vereinigtes Königreich, Kanada (außer Quebec) |
| Religiöses Recht | Regeln leiten sich aus religiösen Texten ab | Mehrere Länder im Nahen Osten |
| Gewohnheitsrecht (Customary Law) | Örtliche Tradition, die als Recht anerkannt ist | Teile Afrikas und Asiens |
| Mischsysteme | Kombination aus den genannten Systemen | Viele Länder |

Innerhalb von Common-Law-Staaten wird das Recht weiter unterteilt in Strafrecht (der Staat klagt an, Beweis jenseits begründeter Zweifel), Zivilrecht (private Parteien, überwiegende Wahrscheinlichkeit) und Verwaltungs- oder Regulierungsrecht (Behörden setzen Regeln durch).

### Computerkriminalität und grenzüberschreitende Zusammenarbeit

Gesetze gegen Computerkriminalität bestehen in fast jedem Land. Die Budapester Konvention des Europarats über Computerkriminalität ist der wichtigste internationale Vertrag zur Angleichung von Straftatbeständen und zur Beschleunigung der Zusammenarbeit. Grenzüberschreitende Ermittlungen hängen dennoch von Rechtshilfeersuchen ab, sodass die Beweissicherung langsam sein kann. Zuordnung und Zuständigkeit sind schwierig, wenn Angreifer, Opfer und Server in drei verschiedenen Ländern sitzen.

### Geistiges Eigentum

| Art | Schützt | Hinweise |
|---|---|---|
| Urheberrecht (Copyright) | Originäre Ausdrucksform einschließlich Quellcode | Entsteht in den meisten Ländern automatisch mit der Schöpfung |
| Patent | Erfindungen für eine begrenzte Dauer | Erfordert Anmeldung und Offenlegung |
| Markenrecht (Trademark) | Namen, Logos und Kennzeichen im Geschäftsverkehr | Eingetragen und regelmäßig verlängert |
| Geschäftsgeheimnis (Trade Secret) | Vertrauliche Geschäftsinformationen | Nur geschützt, solange geheim gehalten; daher sind Zugriffskontrolle und Verträge entscheidend |
| Lizenzierung | Nutzungsrechte am geistigen Eigentum anderer | Umfasst Open-Source-Lizenzen und Software-Lizenzbedingungen |

Für Sicherheitsmanager bestimmen Geschäftsgeheimnisse und Urheberrecht die meisten Kontrollen: Vertraulichkeitsvereinbarungen, Data Loss Prevention, Überwachung ausscheidender Mitarbeitender sowie Lizenz-Compliance-Prüfungen zur Vermeidung von Urheberrechtsverletzungen.

### Privatsphäre und Datenschutz

Datenschutzgesetze regeln personenbezogene Daten, auch Personally Identifiable Information (PII) genannt. Zentrale Grundgedanken vieler Rechtsordnungen:

- Rechtmäßige, faire und transparente Verarbeitung zu einem festgelegten Zweck.
- Datenminimierung und begrenzte Speicherfristen.
- Rechte betroffener Personen wie Auskunft und Berichtigung.
- Sicherheit der Verarbeitung und Meldepflichten bei Datenschutzverletzungen.
- Beschränkungen für die Übermittlung von Daten in andere Länder, sofern keine geeigneten Garantien bestehen.

Die Datenschutz-Grundverordnung (DSGVO, engl. GDPR) in der Europäischen Union gilt auch für Organisationen außerhalb der EU, wenn sie Waren oder Dienstleistungen für Personen in der EU anbieten. Brasiliens LGPD, Kaliforniens CCPA und CPRA sowie viele andere nationale Gesetze folgen ähnlichen Mustern. HIPAA regelt Gesundheitsdaten bei betroffenen US-Einrichtungen und ihren Geschäftspartnern. PCI DSS ist kein Gesetz, sondern ein vertraglicher Industriestandard für Kartendaten. SOX beeinflusst Kontrollen der Finanzberichterstattung bei börsennotierten US-Unternehmen.

### Grenzüberschreitende Datenflüsse

Die Übermittlung personenbezogener Daten zwischen Rechtsräumen erfordert einen rechtmäßigen Übermittlungsmechanismus, etwa einen Angemessenheitsbeschluss, Standardvertragsklauseln oder verbindliche interne Datenschutzvorschriften nach dem EU-Modell. Gesetze zur Datenlokalisierung können Kopien oder eine Verarbeitung innerhalb eines Landes verlangen. Ein Sicherheitsmanager verfolgt, wo Daten gespeichert, verarbeitet und gesichert werden und wer aus dem Ausland darauf zugreifen kann.

### Meldepflicht bei Sicherheitsvorfällen

Viele Gesetze verlangen innerhalb einer festgelegten Frist eine Meldung an eine Aufsichtsbehörde, an betroffene Personen oder an beide. Die DSGVO setzt eine Frist von 72 Stunden für die Meldung an die Aufsichtsbehörde nach Bekanntwerden einer Verletzung des Schutzes personenbezogener Daten, sofern voraussichtlich ein Risiko besteht. Andere Gesetze legen andere Fristen und Schwellenwerte fest. Die praktische Lehre lautet Vorbereitung: Fristen kennen, einen juristisch geleiteten Entscheidungsweg festlegen und Kontaktdaten von Aufsichtsbehörden bereithalten.

### Verträge und Industriestandards

Vertragsklauseln binden die Organisation ebenso stark wie manche Gesetze. Kundenverträge können bestimmte Kontrollen, Prüfrechte, eine Vorfallmeldung innerhalb von 24 Stunden oder eine bestimmte Verschlüsselung vorschreiben. Industriestandards wie PCI DSS begründen Pflichten über Händlerverträge und ziehen Geldstrafen der Kartenorganisationen nach sich.

## So funktioniert es in der Praxis

### Aufbau eines Pflichtenregisters

Ein einfaches Register macht das Gesamtbild sichtbar. Für das kanadische Unternehmen könnte es wie folgt beginnen.

| Pflichtenquelle | Gilt wegen | Wesentliche Pflichten | Verantwortlich | Kontrolle oder Nachweis |
|---|---|---|---|---|
| DSGVO (GDPR) | Kunden und betroffene Personen in Deutschland und Irland | Rechtsgrundlage, 72-Stunden-Meldung an Behörde, Übermittlungsgarantien | Datenschutzbeauftragter (DPO) | Verzeichnis von Verarbeitungstätigkeiten, Vorfall-Runbook, hinterlegte SCCs |
| LGPD | Brasilianische Kunden | Bearbeitung von Betroffenenrechten, Vorfallmeldung | Datenschutzbeauftragter (DPO) | Anfragenverfolgung, Meldevorlage |
| PIPEDA und Provinzrecht | Kanadischer Hauptsitz | Schutzmaßnahmen, Aufzeichnung von Vorfällen | Privacy Officer | Vorfallprotokoll |
| Kundenverträge | Einzelhandelskunden | Verschlüsselung, 24-Stunden-Meldung | Account Security Lead | Nachweispakete |
| Recht auf Geschäftsgeheimnisse | Quellcode | Angemessene Geheimhaltungsmaßnahmen | Leiter Entwicklung | NDAs, Zugriffsüberprüfungen im Repo, DLP |

### Anwendung des Registers auf beide Vorfälle

Beim ausscheidenden Entwickler sichern Sie Beweise (Zugriffsprotokolle, Repository-Historie, Geräteabbilder) unter Wahrung der Beweismittelkette, prüfen Arbeitsvertrag und NDA und überlassen der Rechtsabteilung die Entscheidung über Zivilklage oder Strafanzeige. Beim offengelegten Bucket grenzen Sie die betroffenen Daten ein, entscheiden gemeinsam mit der Rechtsabteilung, wer in welchem Land bis wann informiert werden muss, korrigieren die Konfiguration und dokumentieren die Entscheidung. Ergebnis der Arbeit des Managers sind eine Zeitleiste und Fakten, kein Rechtsgutachten.

```
T+0h   Offenlegung durch Scanner-Warnung entdeckt
T+1h   Bucket gesperrt, Schnappschuss der Protokolle gesichert
T+4h   Rechtsabteilung und DPO eingebunden, Datenfelder identifiziert
T+24h  Umfang: 18.000 Kontaktdatensätze, EU-Bewohner enthalten
T+48h  Entscheidung: irische Behörde benachrichtigen; Mitteilung an Betroffene entworfen
T+70h  Meldung eingereicht (innerhalb der 72h-Frist)
```

:::predict Belege: Der Kundensupport arbeitet in Irland, Sicherungskopien liegen in den Vereinigten Staaten, Kunden leben in Deutschland und Brasilien, und bei einer Speicherexposition wurden Kontaktdaten offengelegt. Wer sollte die Meldepflichten bestimmen, und was sollte die Sicherheit zuerst tun?
Der Sicherheitsmanager sollte die Fakten sichern, die betroffenen Daten und Standorte ermitteln, die Exposition eindämmen und unverzüglich die Datenschutzberatung sowie den Vorfallprozess der Organisation einbeziehen. Die Rechtsberatung sollte anhand bestätigter Fakten das anwendbare Recht, Meldeschwellen, Empfänger und Fristen bestimmen. Der Manager sollte nicht annehmen, dass allein der Hauptsitz des Unternehmens darüber entscheidet, welche Vorschriften gelten, und keine Meldefrist zusagen, bevor die maßgeblichen Pflichten geprüft wurden. Mit demselben sorgfältigen Vorgehen lässt sich ein vermuteter Vorfall von einem bestätigten Zugriff unterscheiden und eine korrekte Kommunikation unterstützen. Halten Sie einen Zeitablauf fest, dokumentieren Sie Entscheidungen und stimmen Sie Meldungen über zuständige Verantwortliche ab, damit betroffene Personen einheitliche und belegbare Informationen erhalten.
:::

```oca-lab
{
  "id": "cissp-104-privacy-branch",
  "type": "branch",
  "title": "Eine grenzüberschreitende Reaktion auf eine Datenexposition koordinieren",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "In einem Support-Speicher wurden Kontaktdaten von Kunden offengelegt. Speicherregion und betroffene Datensätze werden noch bestätigt. Was sollte der Sicherheitsmanager zuerst tun?",
      "choices": [
        {
          "label": "Eine feste Meldefrist allein anhand des Standorts des Hauptsitzes bekannt geben.",
          "verdict": "avoid",
          "outcome": "Die Aussage kann unvollständig oder falsch sein.",
          "explain": "Daten, betroffene Personen und Dienststandorte können beeinflussen, welche Vorschriften gelten."
        },
        {
          "label": "Den Zeitablauf sichern, den Zugriff eindämmen und die Datenschutzberatung mit den bestätigten Fakten einbeziehen.",
          "verdict": "best",
          "outcome": "Eindämmung und rechtliche Bewertung stützen sich auf eine verlässliche Dokumentation.",
          "explain": "Fakten und betroffene Standorte geben Aufschluss über die geltenden Pflichten.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Die Rechtsberatung bestätigt, dass mehr als eine Gerichtsbarkeit gelten kann. Wie sollte das Reaktionsteam Meldungen vorbereiten?",
      "choices": [
        {
          "label": "Dieselbe ungeprüfte Mitteilung sofort an alle Kunden und Aufsichtsbehörden senden.",
          "verdict": "avoid",
          "outcome": "Empfänger könnten unbelegte oder widersprüchliche Angaben erhalten.",
          "explain": "Meldungen müssen mit bestätigten Fakten und rechtlichen Anforderungen übereinstimmen."
        },
        {
          "label": "Die von der Rechtsberatung bestätigten Pflichten und die belegten Vorfallfakten nutzen, um Meldungen über zuständige Verantwortliche abzustimmen.",
          "verdict": "best",
          "outcome": "Die Kommunikation kann korrekt und einheitlich sein.",
          "explain": "Empfänger und Zeitpunkt sollten den geltenden Anforderungen entsprechen."
        }
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Rechtsberatung erteilen.** Beschreiben Sie Fakten und Pflichten und übergeben Sie die rechtliche Auslegung an Juristen.
- **Annehmen, es gelte nur das Recht eines Landes.** Standort der betroffenen Person, Standort des Dienstes und Verträge können mehrere Rechtsordnungen gleichzeitig auslösen.
- **Verträge übersehen.** Eine Kundenklausel kann strenger sein als das Gesetz.
- **Kontrollen für geistiges Eigentum vergessen.** Ausscheidende Mitarbeitende und Auftragnehmer nehmen Geschäftsgeheimnisse mit, wenn Zugriffe nicht rasch enden und Vereinbarungen fehlen.
- **Die Meldefrist verpassen.** Die Frist beginnt mit dem Bekanntwerden, daher sollten Meldevorlagen im Voraus bereitstehen.
- **Backups und Anbieter in Datenkarten ignorieren.** Datenkopien in anderen Ländern begründen Übermittlungspflichten.
:::

:::exam-lens Prüfungsschwerpunkt
- Erkennen Sie, welche Rechtsart oder welches Rechtssystem ein Szenario berührt und wer es durchsetzt.
- Ordnen Sie Arten geistigen Eigentums dem jeweiligen Schutzgegenstand und den nötigen Kontrollen zu.
- Erkennen Sie Datenschutzgrundsätze, Beschränkungen grenzüberschreitender Übermittlungen und Meldepflichten bei Vorfällen.
- Unterscheiden Sie Gesetze von Industriestandards und vertraglichen Pflichten wie PCI DSS.
- Wählen Sie die Antwort, die die Rechtsabteilung einbindet, Beweise sichert und Entscheidungen dokumentiert.
:::

## Zusammenfassung

- Pflichten entstehen aus Straf-, Zivil- und Verwaltungsrecht, Datenschutzregeln, Verträgen und Industriestandards.
- Kennen Sie die wichtigsten Rechtssysteme und wissen Sie, dass grenzüberschreitende Ermittlungen auf Zusammenarbeit beruhen.
- Arten geistigen Eigentums erfordern unterschiedliche Schutzmaßnahmen, wobei Geschäftsgeheimnisse von aktiver Geheimhaltung abhängen.
- Datenschutzgesetze teilen zentrale Prinzipien: Zweckbindung, Minimierung, Betroffenenrechte, Sicherheit und Benachrichtigung.
- Grenzüberschreitende Übermittlungen benötigen einen genehmigten Mechanismus und eine Übersicht der Datenstandorte.
- Führen Sie ein Pflichtenregister, binden Sie Juristen ein und überwachen Sie Meldefristen.
