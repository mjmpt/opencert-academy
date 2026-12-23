---
id: cc-l-5.4
exam: isc2-cc
exam_version: exam outline effective 2026-09-01
objective_ids:
- cc-5.4
lang: de
title: 'Asset-Schutz: Inventar, Verantwortlichkeit, physische Sicherheit und sicherer Umgang'
summary: 'Wie eine Organisation ihre Assets schützt: ein Inventar aufbauen und pflegen, Verantwortliche benennen, Assets bewerten und klassifizieren, sie physisch schützen (Standorte, Räume, Geräte) und von der Beschaffung bis zur Entsorgung sicher damit umgehen.'
sources:
- url: https://csrc.nist.gov/glossary/term/asset
  title: Asset (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - asset
- url: https://www.nist.gov/cyberframework
  title: Cybersecurity Framework (NIST)
  checked: 2026-11-24
  expect:
  - cybersecurity framework
---

:::brief Ausgemusterte Serverlaufwerke warten auf sichere Entsorgung
Eine Ingenieurberatung kann die Auditfrage eines Kunden nicht beantworten: „Wie viele Laptops enthalten unsere Projektdaten, und wo befinden sie sich?“ Die Finanzabteilung führt eine Einkaufsliste, die IT hat ein Verzeichnis von Computern, und das Gebäudemanagement pflegt eine eigene Liste für Zutrittsausweise. Während des Audits wird ein Laptop in einem Taxi gefunden, ohne dass festgehalten ist, wem er gehörte, und die Tür des Serverraums steht mit einem Feuerlöscher verkeilt offen. Die Geschäftsführung bittet die Sicherheitsbeauftragte, den Asset-Schutz unter Kontrolle zu bringen.
:::

## Assets mit Inventar, Eigentümerschaft, physischem Schutz und Entsorgung sichern

### Was ein Asset ist

Ein **Asset** ist alles, was für die Organisation von Wert ist: Hardware (Laptops, Server, Telefone, Netzwerkgeräte), Software und Lizenzen, Daten, Cloud-Ressourcen, Gebäude, Mitarbeitende und sogar die Reputation. Sie können nicht schützen, wovon Sie gar nicht wissen, dass Sie es besitzen; daher bildet Asset-Management das Fundament vieler weiterer Kontrollen. Das NIST Cybersecurity Framework ordnet Asset-Management früh in der Funktion **Identify** ein.

### Asset-Inventar

Ein **Inventar** erfasst Assets mit den wichtigsten Angaben:

- Eindeutige Kennung (Inventarnummer, Seriennummer).
- Typ, Modell und Konfiguration.
- **Eigentümer (Owner)** als verantwortliche Person oder Team sowie **Benutzer (User)** für die tägliche Nutzung.
- Standort (physisch oder Cloud-Region).
- Klassifizierung der enthaltenen Daten und Kritikalität.
- Status (auf Lager, im Einsatz, in Reparatur, entsorgt) sowie zugehörige Daten.

Inventare sollten nach Möglichkeit **automatisiert** über Discovery-Tools, Endgeräteverwaltung und Cloud-APIs gepflegt und regelmäßig mit Einkäufen und Netzwerkscans **abgeglichen** werden. Unbekannte Geräte im Netzwerk oder **Schatten-IT** wie nicht genehmigte Cloud-Dienste stellen ein Risiko dar.

### Verantwortlichkeit und Wert

Jedes Asset braucht einen **Verantwortlichen (Owner)**, der seine Klassifizierung festlegt, Zugriffe genehmigt und Risiken akzeptiert. Assets werden nach ihrer Bedeutung für das Geschäft bewertet (Wiederbeschaffungskosten, Schaden bei Verlust oder Offenlegung). Wert und Klassifizierung bestimmen, wie stark ein Asset geschützt wird.

### Physische Sicherheit

Physische Kontrollen schützen Assets vor Diebstahl, Beschädigung und unbefugtem Zugriff.

- **Gelände und Perimeter**: Zäune, Beleuchtung, Tore, Wachpersonal, Schilder (abschreckend).
- **Gebäudezutritt**: Ausweisleser, Empfang, Besucheranmeldung und Begleitung, **Personenschleusen (Mantraps)** (zwei Türen, von denen sich jeweils nur eine öffnen lässt) gegen Tailgating.
- **Sicherheitsbereiche**: Server- und Archivräume verschlossen mit Zutritt nur für namentlich benannte Personen, protokolliertem Zutritt, Kameras und Alarmen bei offengehaltenen Türen.
- **Umgebungskontrollen**: für Elektronik geeignete Branderkennung und Brandbekämpfung, Temperatur- und Luftfeuchtigkeitsregelung, Wassersensoren, USV und Notstromgeneratoren.
- **Gerätesicherheit**: Kabelschlösser, abschließbare Schränke, Clean-Desk-Richtlinie, Blickschutzfilter, Bildschirmsperre bei Abwesenheit.

Physische Sicherheit umfasst auch die **Sicherheit von Menschen**: Personenschutz hat immer Vorrang, sodass Türen im Notfall das Verlassen ermöglichen müssen (**Fail-Safe**), während bestimmte Sicherheitstüren bei Stromausfall verschlossen bleiben (**Fail-Secure**).

### Sicherer Umgang über den Asset-Lebenszyklus

1. **Beschaffung**: bei vertrauenswürdigen Lieferanten kaufen, Integrität prüfen, vor der Nutzung im Inventar erfassen.
2. **Bereitstellung**: anhand einer sicheren Baseline konfigurieren, verschlüsseln, Eigentümer und Benutzer zuweisen.
3. **Nutzung und Wartung**: patchen, überwachen, Reparaturen nachverfolgen. Reparaturdienstleister müssen Regeln zum Umgang mit Daten einhalten; Laufwerke bei Bedarf ausbauen oder bereinigen.
4. **Weitergabe und Transport**: Übergaben zwischen Personen und Standorten protokollieren; für sensible Datenträger sicheren Transport nutzen.
5. **Verlust oder Diebstahl**: sofort melden; aus der Ferne sperren oder löschen; Datenoffenlegung bewerten.
6. **Ausmusterung**: Speicher bereinigen oder vernichten, Inventar aktualisieren, Zertifikate aufbewahren.

### Mobile Geräte und mobiles Arbeiten

Laptops und Telefone verlassen das Gebäude. **Mobile Device Management (MDM)** kann Verschlüsselung, Bildschirmsperren und Updates erzwingen, Geräte orten und aus der Ferne löschen. Mitarbeitende müssen wissen, wie sie ein verlorenes Gerät schnell melden.

### Umgang mit Datenträgern

Wechseldatenträger (USB-Sticks, externe Festplatten, Sicherungsbänder) sollten mit ihrer Klassifizierung beschriftet, verschlüsselt, sicher aufbewahrt und bei Weitergabe protokolliert werden. Viele Organisationen schränken USB-Speicher per Richtlinie und technischer Kontrolle ein oder blockieren ihn ganz.

### Listen kritischer Assets

Nicht jedes Asset hat dieselbe Bedeutung. Organisationen führen eine kompakte Liste **kritischer Assets**: jene Systeme und Daten, deren Ausfall den Betrieb stoppen oder schweren Schaden verursachen würde. Bei der Beratung könnten dies der Projektdateiserver, der E-Mail-Dienst und das Finanzsystem sein. Kritische Assets erhalten die stärksten Kontrollen, die kürzesten Wiederherstellungsziele in der Business-Impact-Analyse und höchste Priorität bei einem Vorfall. Diese Liste verbindet Asset-Management mit Kontinuitätsplanung und Risikobewertung.

### Lieferkette und Hardware-Integrität

Assets können schon vor ihrer Ankunft kompromittiert werden. Der Einkauf von Hardware und Software bei autorisierten Lieferanten, die Prüfung auf unversehrte Verpackungen sowie das Verifizieren von Software-Downloads über veröffentlichte Hashes oder Signaturen verringern das Risiko manipulierter Geräte oder bösartiger Updates.

### Software- und Lizenz-Assets

Auch Software ist ein Asset. Das Erfassen installierter Software und Lizenzen hilft, nicht genehmigte oder nicht mehr unterstützte Programme ohne Sicherheitsupdates zu erkennen, und vermeidet rechtliche Risiken durch unlizenzierte Kopien.

```oca-lab
{
  "id": "cc-l-5-4-asset-disposal",
  "type": "branch",
  "title": "Sicheren Entsorgungsweg für ausgemusterte Datenträger wählen",
  "prompt": "Die Finanzabteilung mustert drei Laufwerke mit vertraulichen Gehaltsdaten aus. Entscheiden Sie über das Vorgehen.",
  "trademark": "Browser-Simulation gemäß dem ISC2 Certified in Cybersecurity (CC) Exam Outline. ISC2 und Certified in Cybersecurity sind Marken von ISC2, Inc. OpenCert Academy steht in keiner Verbindung zu ISC2.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Die Laufwerke enthalten vertrauliche Daten und werden nicht weiterverwendet. Was leitet die Entsorgung?",
      "choices": [
        {
          "label": "Klassifizierungsrichtlinie mit freigegebener Bereinigung oder physischer Zerstörung samt Nachweis befolgen",
          "next": "inventory",
          "verdict": "best",
          "outcome": "Daten sind nicht wiederherstellbar und der Vorgang ist prüffähig dokumentiert",
          "explain": "Die Entsorgungsmethode muss der Datensensibilität entsprechen und Belege erzeugen."
        },
        {
          "label": "Laufwerke schnell formatieren und in den normalen Elektroschrott geben",
          "verdict": "avoid",
          "outcome": "Vertrauliche Gehaltsdaten bleiben potenziell wiederherstellbar",
          "explain": "Einfaches Formatieren bereinigt sensible Datenträger nicht sicher."
        }
      ]
    },
    "inventory": {
      "prompt": "Der Dienstleister liefert ein Vernichtungszertifikat. Was schließt den Lebenszyklus ab?",
      "choices": [
        {
          "label": "Asset-Inventar aktualisieren und das Vernichtungszertifikat für Audits ablegen",
          "verdict": "best",
          "outcome": "Bestandsdaten, Entsorgungsstatus und Nachweise stimmen überein",
          "explain": "Ein gepflegtes Inventar belegt den Verbleib aller ausgemusterten Assets."
        },
        {
          "label": "Die Laufwerke weiter als aktiv im Inventar führen",
          "verdict": "avoid",
          "outcome": "Prüfer können reale Bestände nicht mit den Aufzeichnungen abgleichen",
          "explain": "Das Inventar muss den tatsächlichen Status bis zur Außerbetriebnahme spiegeln."
        }
      ]
    }
  }
}
```

## Bereinigungsmethode an Sensibilität und Weiterverwendung anpassen

Der Plan der Sicherheitsbeauftragten:

```text
Inventar
  - Einheitliches Asset-Register; Endgeräteverwaltung speist Laptops automatisch ein
  - Inventaretiketten auf aller Hardware; monatlicher Abgleich: Einkäufe vs. Register
    vs. im Netzwerk sichtbare Geräte
  - Cloud-Ressourcen über Anbieter-APIs erfasst; Owner-Tag verpflichtend
Verantwortlichkeit: jedes Asset hat Owner + User; Klassifizierung der Projektdaten vermerkt
Physisch
  - Serverraum: Ausweiszutritt für 4 benannte Personen, Zutrittsprotokoll, Kamera,
    Türalarm wenn > 30 Sek. offen (Feuerlöscher entfernt)
  - Anmeldung am Empfang, Besucherausweise, Begleitung; monatliche Clean-Desk-Prüfungen
Geräte
  - MDM auf Laptops und Telefonen: Verschlüsselung, PIN, Remote-Wipe, Ortung
  - Verlorenes Gerät: Meldung an IT binnen 1 Stunde; Remote-Wipe; Vorfallsticket
Ausmusterung: zertifizierte Bereinigung oder Schreddern; Zertifikat am Asset-Eintrag verknüpft
```

### Antwort an den Kunden

Zwei Monate später weist das Register 142 Laptops aus, von denen 37 den Projektordner des Kunden synchronisieren, inklusive Benutzer und letzter Rückmeldung. Der Taxi-Laptop wird über die Seriennummer einem ehemaligen Mitarbeiter zugeordnet; seine Festplatte war verschlüsselt, sodass der Vorfall als Verlust ohne Datenoffenlegung abgeschlossen wird.

### Schatten-IT aufdecken

Beim Abgleich fallen neun Geräte im Netzwerk auf, die nicht im Register stehen, darunter ein privates NAS, das ein Team zum Teilen großer Dateien gekauft hatte. Es wird durch eine genehmigte, verwaltete Freigabe ersetzt.

:::predict Warum reicht das Leeren des Papierkorbs vor einer Gerätespende nicht aus?
Einfaches Löschen lässt Daten meist wiederherstellbar; vor Weiterverwendung oder Entsorgung ist sichere Bereinigung oder Zerstörung nötig.
:::

:::warning Ausgemusterte Geräte nicht nur durch einfaches Dateilöschen entsorgen
- **Getrennte Listen** in Finanzen, IT und Gebäudemanagement, die nie übereinstimmen.
- **Assets ohne Verantwortliche.**
- **Cloud- und Software-Assets** im Inventar vergessen.
- **Starke digitale Kontrollen bei schwachen physischen Kontrollen**, etwa offene Serverraumtüren.
- **Das Inventar nur einmal im Jahr aktualisieren.**
:::

:::exam-lens Passende physische Kontrollen und Entsorgungsarten wählen
- Erklären, warum ein Asset-Inventar grundlegend ist und welche Angaben es enthält.
- Asset-Verantwortlichkeit, Bewertung und Klassifizierung beschreiben.
- Physische Sicherheitskontrollen für Standorte, Räume und Geräte beschreiben.
- Sicheren Umgang über den gesamten Asset-Lebenszyklus einschließlich Verlust und Entsorgung beschreiben.

Wichtige Erkenntnisse:

- Zu Assets zählen Hardware, Software, Daten, Cloud-Ressourcen, Gebäude und Menschen.
- Ein genaues, automatisiertes und abgeglichenes Inventar bildet die Grundlage weiterer Kontrollen.
- Verantwortliche legen die Klassifizierung fest und akzeptieren Risiken.
- Physische Kontrollen verbinden Perimeter, Zutritt, Sicherheitsbereiche, Umgebung und Geräte in mehreren Schichten.
- Gehen Sie von der Beschaffung bis zur bereinigten Entsorgung sicher mit Assets um.
:::
