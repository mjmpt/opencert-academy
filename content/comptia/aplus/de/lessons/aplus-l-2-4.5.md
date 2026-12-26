---
id: aplus-l-2-4.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.5]
lang: de
title: "Umwelteinflüsse und lokale Umgebungskontrollen"
summary: "Wie Temperatur, Luftfeuchtigkeit, Belüftung und Stromversorgung IT-Geräte beeinflussen, wie USV-Anlagen, Überspannungsschutz und Luftqualitätskontrollen sie schützen und wie Elektronik, Akkus und Toner gemäß lokalen Vorschriften entsorgt werden."
origin: ai-draft
sources:
  - url: https://environment.ec.europa.eu/topics/waste-and-recycling/waste-electrical-and-electronic-equipment-weee_en
    title: "Waste from electrical and electronic equipment (European Commission)"
    checked: 2026-11-24
    expect: ["weee"]
  - url: https://environment.ec.europa.eu/topics/waste-and-recycling/batteries_en
    title: "Batteries (European Commission)"
    checked: 2026-11-24
    expect: ["batteries"]
  - url: https://csrc.nist.gov/glossary/term/uninterruptible_power_supply
    title: "Uninterruptible power supply (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["uninterruptible power supply"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein kleines Fertigungsunternehmen betreibt seinen Server, ein NAS und das Netzwerk-Rack in einem Abstellraum direkt neben der Werkstatt. Im Sommer erreicht der Raum 35 °C, und ein feiner Staub aus der Werkstatt legt sich über alles. Das NAS ist in diesem Jahr zweimal ausgefallen, die USV piept mehrmals pro Woche, und in der Ecke steht ein Stapel alter Monitore, Akkus und Tonerkartuschen, die darauf warten, „dass sich jemand darum kümmert“. Der Eigentümer fragt, was zuerst behoben werden muss.
:::

## Was Sie wissen müssen

### Temperatur und Luftfeuchtigkeit

Elektronik erzeugt Wärme und fällt bei Hitze schneller aus. Halten Sie Technikräume innerhalb der Betriebsgrenzwerte des Herstellers; viele Organisationen zielen an der Luftansaugung der Geräte auf etwa 18 bis 27 °C ab. Achten Sie auf **Hot Spots** in der Nähe von Racks und geschlossenen Schränken.

Auch die **Luftfeuchtigkeit** spielt eine Rolle:
- **Zu niedrige** Luftfeuchtigkeit erhöht statische Aufladung und das ESD-Risiko.
- **Zu hohe** Luftfeuchtigkeit verursacht Kondensation und Korrosion.
Halten Sie die relative Luftfeuchtigkeit in einem moderaten Bereich und vermeiden Sie schnelle Schwankungen.

### Belüftung und Luftstrom

- Geräte saugen Luft vorne an und blasen sie hinten wieder aus. Ordnen Sie Racks in größeren Räumen in Reihen mit **Warmgang und Kaltgang** an.
- Verwenden Sie **Blindblenden** in leeren Rack-Einheiten, damit warme Abluft nicht wieder angesaugt wird.
- Halten Sie Lüftungsschlitze und Filter sauber; stapeln Sie Geräte nicht direkt aufeinander.
- Kleine Räume benötigen eine eigene Kühlung und nicht nur eine offene Tür.

### Luftqualität

Staub, Rauch und Partikel verstopfen Lüfter und Kühlkörper, und mancher Staub ist elektrisch leitfähig. Nutzen Sie **Luftfilter**, geschlossene Gehäuse und eine regelmäßige Reinigung mit Druckluft oder einem Elektronikstaubsauger. Halten Sie Technikräume nach Möglichkeit fern von Werkstätten, Küchen und Druckern.

### Stromschutz

| Gerät | Schützt vor |
|---|---|
| Überspannungsschutz | Spannungsspitzen und Überspannungen (angegeben in Joule) |
| Netzfilter / Spannungsstabilisator (Line Conditioner) | Störsignalen und kleineren Spannungsschwankungen |
| Unterbrechungsfreie Stromversorgung (USV) | Stromausfällen, Spannungsabfällen und Einbrüchen; gibt Zeit zum Herunterfahren |
| Generator | Längeren Stromausfällen (mit einer USV zur Überbrückung der Anlaufzeit) |
| Power Distribution Unit (PDU) | Verteilt Strom in Racks, teilweise mit Überwachungsfunktion |

Eine USV, die häufig piept, schaltet wegen Spannungseinbrüchen oder Ausfällen auf Batteriebetrieb um oder warnt vor einem alternden Akku. Prüfen Sie ihr Ereignisprotokoll und das Alter des Akkus (Akkus halten meist nur wenige Jahre). Schließen Sie Laserdrucker nicht an eine USV an, da ihre Fixiereinheiten zu viel Strom ziehen.

### Überwachung

Umgebungssensoren melden Temperatur, Luftfeuchtigkeit, Wasseraustritt und Türstatus und senden Warnmeldungen per E-Mail oder an ein Überwachungssystem. Viele USV-Geräte und PDUs besitzen Netzwerkkarten mit Protokollierung.

### Entsorgung und Umwelt

Elektronikschrott enthält gefährliche Stoffe und wertvolle Metalle. Befolgen Sie die örtlichen Vorschriften:

- **Elektro- und Elektronikgeräte**: Nutzen Sie zertifizierte E-Schrott-Entsorger oder Rücknahmeprogramme der Hersteller (zum Beispiel gemäß EU-WEEE-Vorgaben).
- **Akkus und Batterien**: getrennt sammeln; Lithium-Ionen-Akkus stellen im Restmüll eine Brandgefahr dar.
- **Toner- und Tintenpatronen**: über Rücknahmeprogramme der Hersteller zurückgeben.
- **Monitore und ältere Displays**: Einige enthalten gefährliche Stoffe und erfordern spezialisiertes Recycling.
- **Datenträger**: Daten vor der Entsorgung sicher löschen oder physisch zerstören.
- Prüfen Sie das **Sicherheitsdatenblatt (SDB / SDS)** für Chemikalien und Verbrauchsmaterialien.

### Energieeffizienz

Wählen Sie effiziente Geräte (Netzteile mit hohem Wirkungsgrad), passende Energiespareinstellungen und Virtualisierung, um die Zahl physischer Server zu verringern. Geringerer Energieverbrauch senkt Kosten und Abwärme.

### Reaktion auf Umgebungsalarme

Legen Sie vorab fest, was bei einer Sensorwarnung geschieht. Bei hoher Temperatur: Klimagerät prüfen, Last durch Abschalten nicht wesentlicher Systeme reduzieren, ein Ticket beim Gebäudemanagement eröffnen und, falls die Temperatur weiter steigt, Server geordnet herunterfahren, bevor sie überhitzen. Bei Wasseraustritt: Stromzufuhr zu betroffenen Geräten trennen, sofern dies gefahrlos möglich ist, und die Haustechnik verständigen. Bei längeren Stromausfällen: der Abschaltreihenfolge der USV folgen (Anwendungen, dann Server, dann Speicher, dann Netzwerk). Halten Sie diese Schritte in einem kurzen Runbook fest, das auch für Bereitschaftspersonal erreichbar ist, wenn das Netzwerk ausgefallen ist.

## So funktioniert es in der Praxis

```text
Priorität 1: Hitze und Staub (Geräteausfälle)
  - Rack in einen saubereren Raum verlegen oder abgedichteten Schrank mit gefilterter Kühlung nutzen
  - Kleines separates Klimagerät installieren; Ziel etwa 22 °C an der Luftansaugung
  - Blindblenden montieren; Filter monatlich reinigen
  - Temperatur- und Feuchtigkeitssensor mit E-Mail-Warnung hinzufügen
Priorität 2: Stromversorgung (USV piept)
  - USV-Protokoll: 14 Umschaltungen auf Batterie in einem Monat, Akku 5 Jahre alt
  - Akku ersetzen; Elektrofachkraft die Zuleitung auf Spannungseinbrüche prüfen lassen (Werkstattmaschinen)
  - Automatisches Herunterfahren von Server und NAS bei niedrigem Akkustand konfigurieren
Priorität 3: E-Schrott-Ecke
  - Bestand aufnehmen; alle Laufwerke sicher löschen oder zerstören
  - Akkus nur gemäß freigegebener Handhabungsanleitung getrennt halten; zertifizierte Abholung organisieren
  - Toner über das Herstellerprogramm zurückgeben; Abholbelege aufbewahren
```

### Planung für Wachstum

Prüfen Sie beim Hinzufügen neuer Geräte, ob Kühl- und Stromkapazität die zusätzliche Last noch abdecken. Ein kleines Rack mit einigen Servern, einem NAS und Switches kann mehr Wärme abgeben, als eine Büroklimaanlage abführen kann. Addieren Sie die Leistungsaufnahme der Geräte, prüfen Sie Nennleistung und Laufzeit der USV und lassen Sie Leistungsreserve. Dokumentieren Sie die Temperaturverläufe des Raums nach jeder Erweiterung.

Testen Sie das Runbook einmal jährlich, zum Beispiel indem Sie an einem Wochenende einen Ausfall der Kühlung simulieren, und aktualisieren Sie es mit den gewonnenen Erkenntnissen. Nehmen Sie Rufnummern für Gebäudetechnik, Elektrofachbetrieb und Kältefachbetrieb sowie den Standort des Hauptschalters für die Stromabschaltung auf.

Bewahren Sie ein gedrucktes Exemplar des Runbooks und der Kontaktliste an der Innenseite der Technikraumtür auf, weil die digitale Kopie bei genau dem Ausfall, den sie beschreibt, möglicherweise nicht erreichbar ist. Prüfen Sie bei jeder Änderung des Runbooks, ob der Ausdruck dem aktuellen Stand entspricht.

Notieren Sie das Datum des letzten Tests auf dem gedruckten Exemplar.

Behandeln Sie einen Alarm als Hinweis für eine Untersuchung, nicht als Diagnose. Vergleichen Sie den Messwert mit seinem Verlauf und mit dem Standort des Sensors. Ein einzelner hoher Wert nahe einer warmen Abluftstelle beschreibt nicht unbedingt die Ansaugluft aller Geräte. Steigende Ansaugtemperaturen an mehreren Sensoren sprechen eher für ein umfassenderes Kühlproblem. Prüfen Sie vor einer Änderung an der Gebäudetechnik, ob ein Sensor einen veralteten Wert oder einen Kommunikationsfehler meldet. Dokumentieren Sie Zeit, Ort, Messwert und Maßnahmen im Ticket, damit Facility Management die Daten mit Kühlungs- und Stromereignissen abgleichen kann.

Beachten Sie für jedes Gerät die vom Hersteller genannten Betriebsgrenzen. Der allgemeine Zielwert in dieser Lektion dient der Planung. Er erlaubt keine Überschreitung eines Produktlimits oder einer Gebäuderegel. Steigt die Temperatur weiter, folgen Sie dem freigegebenen Runbook und Eskalationsweg. Nehmen Sie keine elektrischen Arbeiten vor, bewegen Sie kein beladenes Rack und ändern Sie keine Gebäudekühlung ohne Berechtigung. Bitten Sie Facility Management, Raum und Gerätelast zu bewerten, und dokumentieren Sie jede vorübergehende Betriebsentscheidung.

Treten Alarm und Gerätesymptom gemeinsam auf, trennen Sie mögliche Ursachen, bevor Sie mehrere Dinge zugleich ändern. Ein USV-Alarm kann etwa mit einem Stromereignis oder einem Akkuzustand zusammenhängen. Ereignisprotokoll und Status helfen, die Ursache einzugrenzen. Ein warmes Rack kann außerdem blockierten Luftstrom oder verschmutzte Filter haben. Sichern Sie Messwerte und Zeitangaben, prüfen Sie dokumentierte Anzeigen und nehmen Sie jeweils nur eine genehmigte Änderung vor. So bleibt nachvollziehbar, ob sie geholfen hat.

Auch die Entsorgung braucht eine verantwortliche Person. Bewahren Sie ausgemusterte Geräte in einem kontrollierten Bereich auf, bis eine genehmigte Abholung organisiert ist. Verfolgen Sie jedes Gerät, das Datenträger enthalten könnte. Bereinigung oder Vernichtung muss zur Richtlinie und zum Zustand des Geräts passen. Trennen Sie Akkus nach lokalen Regeln von allgemeiner Elektronik und legen Sie Abholbelege zum Asset-Eintrag. Ist der richtige Weg unklar, sichern Sie das Gerät und fragen Sie Facility Management oder die Umweltstelle, statt zu raten.

```oca-lab
{
  "id": "aplus-l-2-4-5-environment-triage",
  "type": "branch",
  "title": "Einen Alarm im Geräteraum einordnen",
  "prompt": "Wählen Sie anhand der dokumentierten Belege die nächste sichere und sinnvolle Maßnahme.",
  "start": "heat",
  "nodes": {
    "heat": {
      "prompt": "Der Ansaugsensor zeigt über mehrere Messungen einen Anstieg. Außerdem findet eine Fachkraft einen staubigen Filter. Was sollte zuerst geschehen?",
      "choices": [
        {"label": "Messwerte dokumentieren, das freigegebene Kühlungs-Runbook prüfen und Facility Management kontaktieren. Nicht benötigte Last nur nach Freigabe reduzieren.", "next": "ups", "verdict": "best", "outcome": "Das belegte Kühlungsrisiko untersuchen", "explain": "Der Trend an der Ansaugseite und der staubige Filter stützen eine Untersuchung der Kühlung. Befugnisse und Eskalationsregeln gelten weiterhin."},
        {"label": "Das beladene Rack bewegen und ohne Rücksprache mit Facility Management den Gebäudethermostat verstellen.", "verdict": "avoid", "outcome": "Unkontrollierte Änderungen an der Anlage vornehmen", "explain": "Die Belege erlauben weder das Bewegen des beladenen Racks noch das Ändern der Gebäudesteuerung. Folgen Sie dem Runbook und kontaktieren Sie Facility Management."}
      ]
    },
    "ups": {
      "prompt": "Das USV-Protokoll zeigt wiederholte Umschaltungen auf Akkubetrieb und einen alten Akku. Was ist der nächste Schritt?",
      "choices": [
        {"label": "Ereignisprotokoll sichern, den dokumentierten Status prüfen und die zuständige Fachkraft oder Elektrofachkraft um Bewertung und freigegebenes Austauschverfahren bitten.", "verdict": "best", "outcome": "Belege sichern und sicher eskalieren", "explain": "Das Protokoll begründet eine Untersuchung, weist aber keine einzelne Ursache nach. Öffnen Sie die USV nicht und nutzen Sie den freigegebenen Serviceweg."},
        {"label": "Das USV-Gehäuse öffnen, um Akku und interne Leitungen zu prüfen.", "verdict": "avoid", "outcome": "Eine unsichere Wartungsgrenze überschreiten", "explain": "Die Sicherheitsanleitung untersagt das Öffnen des USV-Akkufachs ohne entsprechende Schulung und Berechtigung. Eskalieren Sie nach dem freigegebenen Verfahren."}
      ]
    }
  },
  "trademark": "Illustrative Fehlerdiagnose in einem Geräteraum."
}
```

:::warning Häufige Fehler
- **Serverräume, die gleichzeitig als Abstellraum oder Werkstatt dienen.**
- **USV-Alarme ignorieren**, bis der Akku während eines Ausfalls versagt.
- **Keine Umgebungsüberwachung**, sodass Hitzeprobleme erst nach Ausfällen auffallen.
- **Laserdrucker an USV-Ausgängen betreiben.**
- **Akkus und Elektronik im Restmüll entsorgen.**
- **Geräte recyceln, ohne ihre Datenträger zu bereinigen.**
:::

:::predict Mehrere Temperatursensoren zeigen einen steigenden Ansaugtrend, und das USV-Protokoll verzeichnet wiederholte Umschaltungen auf Akkubetrieb. Welche Belege steuern die erste Reaktion, und was bleibt der zuständigen Fachkraft für Facility Management oder Elektrik vorbehalten?
Dokumentieren Sie Messwerte, Sensororte, Zeitangaben und USV-Ereignisse. Folgen Sie dem Runbook und melden Sie das Kühlungsproblem an Facility Management. Die Elektrofachkraft bewertet Versorgung und USV-Serviceweg. Öffnen Sie die USV nicht und ändern Sie Gebäudesteuerungen nicht aufgrund eines Alarms allein.
:::

:::exam-lens Prüfungsschwerpunkt
- Erklären Sie die Auswirkungen von Temperatur, Luftfeuchtigkeit, Belüftung und Luftqualität auf Geräte.
- Wählen Sie den passenden Stromschutz: Überspannungsschutz, Netzfilter, USV, Generator, PDU.
- Nutzen Sie Umgebungsüberwachung und Wartung.
- Entsorgen Sie Geräte, Akkus und Verbrauchsmaterialien gemäß lokalen Vorschriften und Sicherheitsdatenblättern.
:::

## Zusammenfassung

- Halten Sie Geräte kühl, bei moderater Luftfeuchtigkeit und in sauberer Luft.
- Sorgen Sie für geordneten Luftstrom: von vorne nach hinten, mit Blindblenden und sauberen Filtern.
- Schützen Sie die Stromversorgung mit Überspannungsschutz und USV-Anlagen; tauschen Sie USV-Akkus rechtzeitig aus.
- Überwachen Sie Temperatur, Luftfeuchtigkeit und Stromversorgung mit Warnmeldungen.
- Recyceln Sie E-Schrott, Akkus und Toner nach dem Bereinigen von Daten über zugelassene Wege.
