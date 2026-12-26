---
id: cissp-l-2.1
exam: isc2-cissp
exam_version: Exam outline effective 2024-04-15
objective_ids:
- cissp-2.1
lang: de
title: Informationen und Assets identifizieren und klassifizieren
summary: Inventare, Datenklassifizierungsschemata, Sicherheitskategorisierung und wer über die Einstufung entscheidet.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/fips/199/final
  title: FIPS 199, Standards for Security Categorization (NIST)
  checked: 2026-11-23
  expect:
  - security categorization
- url: https://csrc.nist.gov/pubs/sp/800/60/v1/r1/final
  title: SP 800-60 Vol. 1 Rev. 1, Mapping Types of Information to Security Categories (NIST)
  checked: 2026-11-23
  expect:
  - information types
- url: https://www.cisecurity.org/controls
  title: CIS Critical Security Controls (CIS)
  checked: 2026-11-23
  expect:
  - controls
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
Ein Beratungsunternehmen fusioniert mit einem kleineren Wettbewerber. Innerhalb eines Monats teilen Mitarbeitende beider Seiten Dokumente über vier verschiedene Werkzeuge. Ein Partner sendet eine Kundenliste per E-Mail an eine private Adresse, „weil das Werkzeug langsam ist“. Ein Junior-Analyst kann nicht erkennen, ob eine Tabelle mit Gehaltsbändern öffentlich, intern oder streng vertraulich ist, da beide Unternehmen unterschiedliche Bezeichnungen verwendet haben. Der neue Sicherheitsmanager wird beauftragt, ein einheitliches Schema zu schaffen, das Mitarbeitende in Sekunden anwenden können, das alle Informationen und jedes speichernde Asset abdeckt und den Eigentümern zeigt, welchen Schutz jede Stufe erfordert.
:::

## Was Sie wissen müssen

### Warum klassifizieren

Die Klassifizierung stuft Informationen und Assets nach dem Schaden ein, den Offenlegung, Veränderung oder Verlust verursachen würden, sodass der Schutz verhältnismäßig bleibt. Ohne sie erhält entweder alles maximalen Schutz (teuer und langsam) oder nichts (gefährlich). Klassifizierung unterstützt zudem gesetzliche Pflichten, da Vorgaben für personenbezogene, Finanz- oder Gesundheitsdaten an der Art der Daten hängen.

### Asset-Identifikation zuerst

Sie können nicht klassifizieren, was Sie nicht gefunden haben. Bauen Sie ein Inventar auf für:

- Informations-Assets: Datenbanken, Dokumente, Quellcode, Protokolle, Backups, geistiges Eigentum.
- Systeme und Geräte, die diese verarbeiten: Server, Laptops, Telefone, Cloud-Dienste, SaaS-Konten, IoT.
- Personen und Räumlichkeiten, soweit relevant.
- Software und Lizenzen.

Jedes Asset benötigt einen **Eigentümer** (eine Geschäftsrolle, die dafür rechenschaftspflichtig ist), einen Standort, einen Verwalter (Custodian), der es betreibt, und eine Klassifizierung. Die CIS Controls beginnen genau deshalb mit Inventaren von Unternehmens-Assets und Software.

### Typische Klassifizierungsschemata

| Sektor | Beispielstufen (niedrigste bis höchste) |
|---|---|
| Privatwirtschaft | Öffentlich, Intern, Vertraulich, Streng vertraulich |
| US-Regierung | Unclassified, Confidential, Secret, Top Secret |
| Gesundheitswesen oder Finanzen | Oft ergänzt um regulierte Kategorien wie geschützte Gesundheitsdaten oder Karteninhaberdaten |
| Informationsaustausch (Traffic Light Protocol) | White oder Clear, Green, Amber, Red |

Halten Sie die Anzahl der Stufen gering, meist drei bis fünf. Mehr Stufen führen zu mehr Fehlern. Definieren Sie jede Stufe mit einer klaren Beschreibung, Beispielen und Handhabungsregeln.

### Wer entscheidet

Der **Dateneigentümer** entscheidet über die Klassifizierung, da er den geschäftlichen Wert und die gesetzlichen Pflichten kennt. Der **Verwalter (Custodian)** wendet die Kontrollen an. Die Sicherheit definiert das Schema und prüft dessen Wirksamkeit. Nutzende gehen entsprechend der Kennzeichnung mit den Informationen um.

### Wie die Stufe festgelegt wird

Berücksichtigen Sie:

- Gesetzliche und regulatorische Pflichten (personenbezogene Daten, Gesundheit, Zahlungsverkehr, Exportkontrolle).
- Vertragliche Pflichten (Vertraulichkeitsklauseln mit Kunden).
- Geschäftswert und Wettbewerbssensibilität.
- Auswirkungen eines Verlusts von Vertraulichkeit, Integrität oder Verfügbarkeit.
- Alter: Der Wert von Daten kann über die Zeit sinken, und es sollte Regeln zur Herabstufung geben.
- Aggregation: Eine Sammlung kann sensibler sein als jedes einzelne Element.

Die US-Bundesverwaltung nutzt FIPS 199, um potenzielle Auswirkungen (niedrig, mittel, hoch) getrennt für Vertraulichkeit, Integrität und Verfügbarkeit zu bewerten, und übernimmt den höchsten Wert als Gesamtkategorie. NIST SP 800-60 hilft bei der Zuordnung von Informationstypen zu Auswirkungsstufen. Zivile Organisationen können dieselbe Methode ohne die staatlichen Geheimhaltungsstufen übernehmen.

### Klassifizierung von Assets versus Informationen

Systeme übernehmen die höchste Klassifizierung der Informationen, die sie verarbeiten. Ein Server, auf dem sowohl öffentliche als auch streng vertrauliche Daten liegen, wird als streng vertraulich behandelt, sofern die Daten nicht getrennt werden. Backups und Kopien behalten die Klassifizierung der Quelle.

### Kategorisierung und Kritikalität

Klassifizierung betrachtet die Sensibilität. Kritikalität betrachtet, wie wichtig ein Asset für den Betrieb ist. Eine öffentliche Website kann eine geringe Vertraulichkeit, aber eine hohe Kritikalität für die Verfügbarkeit aufweisen. Beides fließt in Schutzmaßnahmen und Wiederherstellungsprioritäten ein.

### Kennzeichnung und Markierung

Kennzeichnungen sollten sichtbar und möglichst maschinenlesbar sein: Kopfzeilen in Dokumenten, Dateimetadaten, Tags im E-Mail-Betreff, Datenbankspalten-Tags, Cloud-Ressourcen-Tags. Werkzeuge zur automatischen Erkennung und Kennzeichnung können Ablagen nach Mustern wie Kartennummern oder nationalen Kennnummern durchsuchen und Stufen vorschlagen. Standardregeln helfen: Ungekennzeichnete Informationen werden bis zur Prüfung als intern behandelt.

### Überprüfung und Neuklassifizierung

Überprüfen Sie Kennzeichnungen, wenn sich der Verwendungszweck oder der Wert der Daten ändert sowie nach einem festen Zeitplan. Eine Herabstufung bedarf der Genehmigung des Eigentümers, und eine Aufhebung der Klassifizierung wird dokumentiert. Fehler in beide Richtungen kosten Geld: Überklassifizierung bremst die Arbeit, Unterklassifizierung gefährdet Daten.

## So funktioniert es in der Praxis

### Aufbau des Schemas für das fusionierte Unternehmen

1. Inventarisieren Sie die Informationstypen: Kundenergebnisse, personenbezogene Kundendaten, interne Finanzen, Personalakten, Marketingmaterial, Quellcode interner Werkzeuge, Preismodelle.
2. Definieren Sie vier Stufen mit Beispielen.

| Stufe | Definition | Beispiele |
|---|---|---|
| Öffentlich | Zur Veröffentlichung freigegeben | Marketingbroschüren, veröffentlichte Berichte |
| Intern | Täglicher Geschäftsgebrauch, geringer Schaden bei Offenlegung | Interne Verfahren, Besprechungsnotizen |
| Vertraulich | Spürbarer Schaden bei Offenlegung, Weitergabe nur bei Bedarf | Kundenergebnisse, Gehaltsbänder, Preismodelle |
| Streng vertraulich | Schwerer Schaden oder gesetzliche Pflichten | Personenbezogene Kundendaten, Fusionspläne, Zugangsdaten |

3. Weisen Sie pro Informationstyp Eigentümer zu und lassen Sie diese die Stufen bestätigen.
4. Erfassen Sie den Eintrag im Asset-Inventar.

```
Asset-ID:         DOC-2026-0873
Beschreibung:     Tabelle der Gehaltsbänder, alle Berater
Eigentümer:       Chief People Officer
Verwalter:        HR-Systemteam
Speicherort:      HR-Cloud-Laufwerk /compensation
Klassifizierung:  Vertraulich
Auswirkungsstufe: C: Mittel  I: Mittel  A: Niedrig  -> insgesamt Mittel
Prüfdatum:        2027-06-30
Markierung:       Kopfzeile + Dateimetadaten + Ordner-Tag
```

5. Versehen Sie Cloud-Ressourcen und Laufwerke mit Tags, sodass Data-Loss-Prevention-Regeln und Zugriffskontrollen der Kennzeichnung folgen.

### Beantwortung der Frage des Analysten

Mit dem eingeführten Schema öffnet der Analyst die Tabelle, sieht die Kennzeichnung „Vertraulich“ und einen Hinweis, dass sie nur mit HR und Abteilungsleitungen geteilt werden darf. Die Gewohnheit des Partners, eine Kundenliste an ein privates Konto zu senden, wird durch eine Data-Loss-Prevention-Regel blockiert, die an das Tag „Streng vertraulich“ gekoppelt ist, und der Vorfall löst ein klärendes Gespräch aus.

### Messung der Umsetzung

Verfolgen Sie den Anteil der gescannten Ablagen, der Assets mit benanntem Eigentümer, der gekennzeichneten Dokumente und der Vorfälle durch falsch gekennzeichnete Daten. Beheben Sie Lücken bei Schulungen oder Werkzeugen.

### Den Bestandseintrag für die Tabellenmappe vervollständigen

Sobald die Personalabteilung die Verantwortung übernimmt, nennt der Datensatz die Tabellenmappe, den Pfad auf dem gemeinsamen Laufwerk, den geschäftlichen Zweck, die verwahrende Person, Systeme und Kopien sowie das Prüfdatum. Die verantwortliche Person bewertet die Auswirkungen auf Vertraulichkeit, Integrität und Verfügbarkeit, einschließlich der Frage, ob die aufgeführten Gehaltsdaten gesetzlichen Vorgaben oder vertraglichen Einschränkungen unterliegen. Anschließend ordnet das Unternehmen diese Entscheidung seinem eigenen Klassifizierungsschema und den Handhabungsregeln zu. Wurde die Tabellenmappe in Werkzeuge für die Zusammenarbeit kopiert, werden diese Speicherorte ebenfalls in den Bestand aufgenommen und für die Kopien gilt dieselbe Klassifizierung. Regelmäßige Abgleiche helfen dann, veraltete Versionen zu erkennen und die Angemessenheit der Zugriffe zu bestätigen.

:::predict Das zusammengeführte Unternehmen findet auf einem gemeinsamen Laufwerk eine Gehaltsmappe. Sie enthält namentlich genannte Beschäftigte und Gehaltsstufen, aber es ist keine geschäftlich verantwortliche Person eingetragen. Was ist die nächstliegende sinnvolle Maßnahme?
Den Zugriff einschränken, bis die zuständige geschäftlich verantwortliche Person aus der Personalabteilung ermittelt ist. Diese Person bewertet dann die Auswirkungen und legt die Klassifizierung fest. Die Tabellenmappe, den Speicherort, die verantwortliche Person und die verwahrende Person im Bestand erfassen. Die IT kann die festgelegten Kontrollen umsetzen, sollte aber die geschäftliche Sensibilität nicht selbst festlegen.
:::

:::warning Häufige Fehler
- **Zu viele Stufen.** Mitarbeitende hören auf, sie anzuwenden.
- **Die IT über die Klassifizierung entscheiden lassen.** Der Geschäftsverantwortliche trifft diese Entscheidung.
- **Einmal klassifizieren und vergessen.** Der Wert von Daten ändert sich.
- **Aggregationen ignorieren.** Die Kombination harmloser Felder kann sensible Profile ergeben.
- **Keine Handhabungsregeln je Stufe.** Eine Kennzeichnung ohne Folgen ist reine Dekoration.
- **Kopien und Backups vergessen.** Sie tragen dieselbe Sensibilität.
:::

:::exam-lens Prüfungsschwerpunkt
- Identifizieren Sie den Dateneigentümer als die Person, die die Klassifizierung festlegt, und den Verwalter als diejenige, die Kontrollen umsetzt.
- Ordnen Sie Assets anhand gesetzlicher Pflichten, ihres Werts und der Auswirkungen einer sinnvollen Stufe zu.
- Wissen Sie, dass Systeme die höchste Klassifizierung der auf ihnen gespeicherten Daten erben.
- Erkennen Sie die Auswirkungsstufen von FIPS 199 und die Rolle des Inventars als ersten Schritt.
- Wählen Sie Kennzeichnungs- und Überprüfungspraktiken, die Klassifizierungen dauerhaft aktuell halten.
:::

## Zusammenfassung

- Klassifizierung passt den Schutz an Sensibilität und gesetzliche Pflichten an.
- Inventar und Eigentümerschaft stehen vor der Kennzeichnung.
- Halten Sie die Anzahl der Stufen klein und klar definiert, jeweils mit eindeutigen Handhabungsregeln.
- Eigentümer entscheiden, Verwalter setzen um, die Sicherheit steuert das Schema.
- Systeme und Backups erben die höchste Klassifizierung, die sie enthalten.
- Überprüfen und reklassifizieren Sie Daten, wenn sich Wert und Nutzung ändern.
