---
id: ccsp-l-2.5
exam: isc2-ccsp
exam_version: Exam outline effective 2026-08-01
objective_ids:
- ccsp-2.5
lang: de
title: 'Datenklassifizierung: Richtlinien, Mapping und Kennzeichnung'
summary: 'Wie Sie Datenklassifizierung in der Cloud planen und umsetzen: Klassifizierungsrichtlinien und -stufen, Zuordnung von Daten zu Klassifizierungen
  und Kontrollen, Kennzeichnung und Tagging von Ressourcen und Dokumenten sowie Automatisierung der Durchsetzung.'
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/53/r5/final
  title: NIST SP 800-53 Rev. 5
  checked: 2026-11-24
  expect:
  - security and privacy controls
- url: https://cloudsecurityalliance.org/research/cloud-controls-matrix
  title: CSA Cloud Controls Matrix
  checked: 2026-11-24
  expect:
  - cloud controls matrix
- url: https://csrc.nist.gov/pubs/sp/800/122/final
  title: NIST SP 800-122
  checked: 2026-11-24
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
Ein Ingenieurbüro hat ermittelt, wo seine sensiblen Daten liegen. Nun muss es entscheiden, wie jeder Datensatz zu schützen ist: Konstruktionszeichnungen für Verteidigungskunden, Personalakten von Mitarbeitenden, Finanzergebnisse vor der Veröffentlichung und Marketingmaterial. Derzeit entscheidet jedes Team selbst, sodass ein öffentlicher Marketing-Bucket und ein Bucket mit Verteidigungszeichnungen dieselben Einstellungen aufweisen. Der CISO fordert ein Klassifizierungsschema, das Mitarbeitende anwenden können und das Cloud-Kontrollen automatisch durchsetzen können.
:::

## Was Sie wissen müssen

### Klassifizierungsrichtlinie

Eine **Datenklassifizierungsrichtlinie** definiert Stufen, Kriterien für deren Zuweisung, Verantwortlichkeiten der Eigentümer und die erforderlichen Kontrollen je Stufe. Halten Sie das Schema so einfach, dass es nutzbar bleibt. Ein gängiges vierstufiges Schema:

| Stufe | Kriterien | Beispiele | Mindestkontrollen |
|---|---|---|---|
| Public | Für die öffentliche Freigabe bestimmt | Marketingseiten, Pressemitteilungen | Integritätskontrollen, Freigabe vor Veröffentlichung |
| Internal | Geringe Auswirkungen bei Offenlegung | Interne Verfahren, Organigramme | Authentifizierung, Standardverschlüsselung |
| Confidential | Erheblicher Schaden bei Offenlegung | Kundendaten, Verträge, Finanzdaten | Need-to-know-Zugriff, kundenseitig verwaltete Schlüssel wo erforderlich, Protokollierung, DLP |
| Restricted | Schwerer Schaden, gesetzliche oder vertragliche Pflichten | Gesundheitsdaten, Verteidigungszeichnungen, Karteninhaberdaten, M&A-Pläne | Strenger Zugriff mit Genehmigung, CMEK oder HYOK, isolierte Konten, erweiterte Protokollierung, DLP-Blockierung |

Die Kriterien berücksichtigen üblicherweise Auswirkungen auf **Vertraulichkeit**, **Integrität** und **Verfügbarkeit**, gesetzliche und vertragliche Anforderungen sowie das Datenvolumen (ein Datensatz im Vergleich zu einer Million).

### Rollen

- **Dateneigentümer** (Data Owner): verantwortlich für die Daten und deren Klassifizierung (meist eine fachliche Rolle).
- **Datenverwalter** (Data Custodian): betreibt Systeme, die Daten speichern und schützen (häufig IT oder Cloud-Team).
- **Data Steward**: pflegt Datenqualität und Metadaten.
- **Benutzer**: gehen entsprechend dem jeweiligen Label mit den Daten um.

### Daten-Mapping

**Daten-Mapping** verknüpft jeden Datensatz mit seiner Klassifizierung, seinem Eigentümer, seinem Standort, den Systemen und den erforderlichen Kontrollen und baut auf Datenflüssen und Ermittlungsergebnissen auf. Außerdem überführt es Daten zwischen Schemata, etwa von den Kategorien eines übernommenen Unternehmens in die eigenen oder von regulatorischen Kategorien (Gesundheitsdaten, personenbezogene Daten) in interne Stufen.

### Kennzeichnung und Tagging

- **Ressourcen-Tags und -Labels** auf Cloud-Ressourcen (Konten, Buckets, Datenbanken, VMs) enthalten Klassifizierung, Eigentümer und Umgebung. Richtlinien können diese nutzen: öffentlichen Zugriff auf alles verweigern, das als Confidential oder Restricted getaggt ist; CMEK für Restricted vorschreiben.
- **Dokument-Labels** (in Office-Suiten und SaaS) markieren Dateien und E-Mails, teils mit sichtbaren Markierungen und eingebetteten Metadaten, die DLP- und IRM-Werkzeuge auslesen.
- **Spalten- und Feld-Labels** (Policy Tags) in Datenbanken und Data Warehouses schränken sensible Felder ein.

Labels sollten bei der Erstellung angebracht, wo möglich vererbt (das Label eines Buckets gilt für seine Objekte), durch Ermittlung überprüft und vor dem Entfernen durch Unbefugte geschützt werden.

### Automatisierung und Durchsetzung

Klassifizierung entfaltet nur Wirkung, wenn Kontrollen ihr folgen: Policy-as-Code, die nicht konforme Ressourcen blockiert, Standard-Labels für neue Konten entsprechend ihrem Zweck, automatische DLP-Regeln je Label und Posture-Prüfungen, die tatsächliche Einstellungen mit den geforderten Kontrollen jeder Stufe abgleichen.

### Klassifizierung für Benutzer einfach gestalten

Menschen klassifizieren Daten korrekt, wenn es wenig Aufwand erfordert. Bieten Sie Standard-Labels nach Speicherort an (alles im HR-System ist standardmäßig Confidential), schlagen Sie Labels auf Basis der Inhaltserkennung automatisch vor, halten Sie Label-Namen kurz und eindeutig und zeigen Sie die Bedeutung jedes Labels in einem Tooltip an. Erlauben Sie Benutzern, ein Label ohne Genehmigung hochzustufen, und verlangen Sie für eine Herabstufung eine Begründung. Überwachen Sie die Label-Nutzung: Ein Team, das alles als Public oder alles als Restricted einstuft, benötigt Unterstützung statt Sanktionen.

### Klassifizierung in der Cloud-Umgebung

Wenden Sie Klassifizierung auf mehreren Ebenen an: dem Konto oder Projekt (welche Art von Daten dort liegen darf), der Ressource (Bucket, Datenbank) und dem Inhalt (Dokumente, Felder). Höhere Ebenen legen die Obergrenze fest: Ein für Internal-Daten freigegebenes Projekt sollte keine Restricted-Daten enthalten, und Posture-Prüfungen können warnen, wenn die Ermittlung eine Abweichung feststellt. Dieser mehrschichtige Ansatz ermöglicht es, die meisten Kontrollen auf Kontoebene durchzusetzen, was einfacher ist, als jedes Objekt korrekt zu kennzeichnen.

## So funktioniert es in der Praxis

Die Umsetzung des Ingenieurbüros:

1. **Richtlinie** mit den vier oben genannten Stufen, genehmigt durch die Geschäftsleitung; für jede Datendomäne benannte Eigentümer.
2. **Kontostruktur**: Restricted-Daten (Verteidigungszeichnungen) liegen ausschließlich in dedizierten Konten mit Netzwerkisolierung, HYOK-Verschlüsselung und freigegebenem Personal; Confidential-Daten in regulären Produktionskonten mit CMEK.
3. **Tags**: Jede Ressource muss die Tags `classification`, `owner` und `env` tragen; Ressourcen ohne diese Tags werden bei der Erstellung per Richtlinie blockiert.

```
Richtlinie: require-classification-tag
Gilt für: Speicher-Buckets, Datenbanken, VM-Instanzen
Regel: deny create if tag "classification" not in [public, internal, confidential, restricted]
Regel: deny public access if classification in [confidential, restricted]
Regel: require customer-managed key if classification = restricted
```

4. **Dokumente**: Vertraulichkeitslabels der Office-Suite mit denselben Namen; Restricted-Labels wenden Verschlüsselung an und blockieren externe Freigaben.
5. **Mapping**: Die Datenlandkarte zeigt jeden Datensatz mit seiner Stufe und seinem Eigentümer; Ermittlungs-Scans vergleichen Inhalte mit Labels und melden Abweichungen („HR-Daten in einem als Internal gekennzeichneten Bucket gefunden“).
6. **Schulung**: Ein 20-minütiges Modul mit Beispielen je Abteilung.

Innerhalb eines Quartals tragen alle 900 Buckets Tags, und Marketing- sowie Verteidigungs-Buckets weisen sehr unterschiedliche, richtliniengesteuerte Einstellungen auf.

### Neuklassifizierung

Klassifizierungen ändern sich: Finanzergebnisse werden nach der Veröffentlichung öffentlich, Verträge werden nach Ablauf weniger sensibel, und Aggregationen können sensibler sein als einzelne Datensätze. Legen Sie fest, wer eine Klassifizierung ändern darf (der Eigentümer), verlangen Sie eine Protokollierung der Änderung und überprüfen Sie Klassifizierungen regelmäßig.

:::predict Das Vorfallteam stellt fest, dass ein freigegebener Cloud-Ordner personenbezogene Datensätze enthält und keine aktuell zuständige zugriffsverantwortliche Person hat. Was sollte die Datenschutzverantwortliche zuerst festlegen?
Die Verantwortliche sollte den Datenumfang, den rechtmäßigen Geschäftszweck, die rechenschaftspflichtige Serviceverantwortung und die Gruppe autorisierter Empfänger festlegen. Bis diese Angaben bestätigt sind, sollte der Zugriff eingeschränkt werden. Das Team sollte relevante Belege sichern, Meldepflichten und vertragliche Pflichten bewerten und einen Prüftermin festlegen. Eine allgemeine Richtlinienerklärung klärt nicht, wer diesen konkreten Datensatz verwenden darf.
:::

```oca-lab
{
  "id": "ccsp-2-5-privacy-review",
  "type": "branch",
  "title": "Einen freigegebenen Kundendatensatz prüfen",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Ein Ordner enthält Kundendatensätze, und die geschäftlich verantwortliche Person hat das Unternehmen verlassen. Was ist die erste Entscheidung zur Zugriffskontrolle?",
      "choices": [
        {
          "label": "Daten, Zweck und rechenschaftspflichtige Nachfolgeperson feststellen und den Zugriff bis zum Abschluss der Prüfung einschränken.",
          "verdict": "best",
          "outcome": "Der Datensatz hat eine festgelegte verantwortliche Person und einen definierten Prüfungsumfang.",
          "explain": "Klassifizierung und Verantwortlichkeit bestimmen einen angemessenen Umgang.",
          "next": "recipient"
        },
        {
          "label": "Die bestehende breite Gruppe beibehalten, weil der Ordner intern ist.",
          "verdict": "avoid",
          "outcome": "Nicht erforderlicher Zugriff bleibt ohne Zustimmung einer verantwortlichen Person bestehen.",
          "explain": "Ein interner Speicherort begründet keinen berechtigten Informationsbedarf."
        }
      ]
    },
    "recipient": {
      "prompt": "Die Nachfolgeperson bestätigt, dass ein Partner für den Abgleich vier Felder benötigt, während der Ordner zwölf enthält. Was sollte die verantwortliche Person genehmigen?",
      "choices": [
        {
          "label": "Nur die vier benötigten Felder über den genehmigten geschützten Kanal bereitstellen und die Löschbedingungen dokumentieren.",
          "verdict": "best",
          "outcome": "Die Übertragung entspricht dem Zweck und den Kontrollen für Empfänger.",
          "explain": "Datenminimierung und Nutzungsbedingungen begrenzen die nachgelagerte Offenlegung."
        },
        {
          "label": "Alle zwölf Felder senden, um eine spätere Anfrage zu vermeiden.",
          "verdict": "avoid",
          "outcome": "Bei der Übertragung werden Daten außerhalb des bestätigten Zwecks offengelegt.",
          "explain": "Praktikabilität rechtfertigt keine sachfremden Felder."
        }
      ]
    }
  }
}
```

Eine sorgfältige Prüfung unterscheidet außerdem zwischen Richtlinie und Beleg. Die Richtlinie kann Zugriffsprüfungen vorschreiben. Die Belege zeigen, ob die Prüfung für diesen Datensatz stattgefunden hat und ob veraltete Zugriffsrechte entfernt wurden. Die verantwortliche Person sollte den Genehmigungsnachweis, die Empfängerliste und das datierte Prüfergebnis aufbewahren. Stellt ein Anbieter eine Kontrolle bereit, prüft der Kunde weiterhin, ob der Beleg den relevanten Service und Zeitraum abdeckt. Ändert sich die Datennutzung, darf die ursprüngliche Genehmigung nicht als dauerhafte Erlaubnis gelten. Zweck, Empfänger und Aufbewahrungsentscheidung sind zu aktualisieren, anschließend ist die Änderung den betroffenen Teams mitzuteilen. Dadurch bleiben Datenschutzanforderungen mit dem regulären Cloudbetrieb verbunden und spätere Prüfungen lassen sich direkter durchführen.

:::warning Häufige Fehler
- **Zu viele Stufen.** Mitarbeitende können sie nicht unterscheiden und wählen zufällig. Bleiben Sie bei drei bis fünf Stufen.
- **Klassifizierung ohne Kontrollen.** Labels allein verändern nichts. Verknüpfen Sie jede Stufe mit durchgesetzten Kontrollen.
- **IT als Eigentümer der Klassifizierung.** Die Fachseite kennt die Auswirkungen. Machen Sie Dateneigentümer verantwortlich.
- **Labels, die Benutzer beliebig entfernen können.** Der Schutz entfällt. Beschränken Sie Herabstufungen.
- **Kein Prozess zur Neuklassifizierung.** Daten bleiben über- oder untergeschützt. Überprüfen Sie regelmäßig und erlauben Sie kontrollierte Änderungen.
- **Aggregation ignorieren.** Viele interne Datensätze zusammen können vertraulich sein. Berücksichtigen Sie das Volumen.

- **Nur neue Daten klassifizieren.** Alte Speicher behalten unbekannte Daten. Verbinden Sie die Klassifizierung mit der Ermittlung bestehender Daten.

- **Unterschiedliche Schemata je Geschäftsbereich.** Kontrollen lassen sich unternehmensweit nicht automatisieren. Nutzen Sie ein einheitliches Schema und ordnen Sie lokale Kategorien diesem zu.
:::

:::exam-lens Prüfungsschwerpunkt
- Eine Klassifizierungsrichtlinie mit Stufen, Kriterien, Rollen und Kontrollen erstellen.
- Daten Klassifizierungen, Eigentümern, Standorten und Kontrollen zuordnen.
- Labels und Tags auf Ressourcen, Dokumente und Felder anwenden und per Richtlinie durchsetzen.
- Neuklassifizierung und Aggregationseffekte steuern.
:::

## Zusammenfassung

- Ein einfaches, durchgesetztes Klassifizierungsschema steuert verhältnismäßige Kontrollen.
- Dateneigentümer legen die Klassifizierung fest; Datenverwalter setzen Kontrollen um.
- Daten-Mapping verknüpft Datensätze mit Stufen, Eigentümern und Schutzmaßnahmen.
- Tags und Labels ermöglichen es Cloud-Richtlinien und DLP, die Klassifizierung automatisch durchzusetzen.
- Überprüfen und klassifizieren Sie neu, wenn sich Daten und deren Wert ändern.
- Machen Sie die Klassifizierung durch Standardwerte und Vorschläge einfach und setzen Sie sie in Schichten durch: Konto, Ressource und Inhalt.
