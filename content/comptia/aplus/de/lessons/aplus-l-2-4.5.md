---
id: aplus-l-2-4.5
exam: aplus
lang: de
title: "Umwelteinflüsse und lokale Umgebungskontrollen"
summary: "Wie Temperatur, Luftfeuchtigkeit, Belüftung und Stromversorgung IT-Geräte beeinflussen, wie USV-Anlagen, Überspannungsschutz und Luftqualitätskontrollen sie schützen und wie Elektronik, Akkus und Toner gemäß lokalen Vorschriften entsorgt werden."
---

## Szenario

Ein kleines Fertigungsunternehmen betreibt seinen Server, ein NAS und das Netzwerk-Rack in einem Abstellraum direkt neben der Werkstatt. Im Sommer erreicht der Raum 35 °C, und ein feiner Staub aus der Werkstatt legt sich über alles. Das NAS ist in diesem Jahr zweimal ausgefallen, die USV piept mehrmals pro Woche, und in der Ecke steht ein Stapel alter Monitore, Akkus und Tonerkartuschen, die darauf warten, „dass sich jemand darum kümmert“. Der Eigentümer fragt, was zuerst behoben werden muss.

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
  - Akkus in separaten feuerfesten Behälter legen; zertifizierte Abholung buchen
  - Toner über das Herstellerprogramm zurückgeben; Abholbelege aufbewahren
```

### Planung für Wachstum

Prüfen Sie beim Hinzufügen neuer Geräte, ob Kühl- und Stromkapazität die zusätzliche Last noch abdecken. Ein kleines Rack mit einigen Servern, einem NAS und Switches kann mehr Wärme abgeben, als eine Büroklimaanlage abführen kann. Addieren Sie die Leistungsaufnahme der Geräte, prüfen Sie Nennleistung und Laufzeit der USV und lassen Sie Leistungsreserve. Dokumentieren Sie die Temperaturverläufe des Raums nach jeder Erweiterung.

Testen Sie das Runbook einmal jährlich, zum Beispiel indem Sie an einem Wochenende einen Ausfall der Kühlung simulieren, und aktualisieren Sie es mit den gewonnenen Erkenntnissen. Nehmen Sie Rufnummern für Gebäudetechnik, Elektrofachbetrieb und Kältefachbetrieb sowie den Standort des Hauptschalters für die Stromabschaltung auf.

Bewahren Sie ein gedrucktes Exemplar des Runbooks und der Kontaktliste an der Innenseite der Technikraumtür auf, weil die digitale Kopie bei genau dem Ausfall, den sie beschreibt, möglicherweise nicht erreichbar ist. Prüfen Sie bei jeder Änderung des Runbooks, ob der Ausdruck dem aktuellen Stand entspricht.

Notieren Sie das Datum des letzten Tests auf dem gedruckten Exemplar.

## Häufige Fehler

- **Serverräume, die gleichzeitig als Abstellraum oder Werkstatt dienen.**
- **USV-Alarme ignorieren**, bis der Akku während eines Ausfalls versagt.
- **Keine Umgebungsüberwachung**, sodass Hitzeprobleme erst nach Ausfällen auffallen.
- **Laserdrucker an USV-Ausgängen betreiben.**
- **Akkus und Elektronik im Restmüll entsorgen.**
- **Geräte recyceln, ohne ihre Datenträger zu bereinigen.**

## Prüfungsschwerpunkt

- Erklären Sie die Auswirkungen von Temperatur, Luftfeuchtigkeit, Belüftung und Luftqualität auf Geräte.
- Wählen Sie den passenden Stromschutz: Überspannungsschutz, Netzfilter, USV, Generator, PDU.
- Nutzen Sie Umgebungsüberwachung und Wartung.
- Entsorgen Sie Geräte, Akkus und Verbrauchsmaterialien gemäß lokalen Vorschriften und Sicherheitsdatenblättern.

## Zusammenfassung

- Halten Sie Geräte kühl, bei moderater Luftfeuchtigkeit und in sauberer Luft.
- Sorgen Sie für geordneten Luftstrom: von vorne nach hinten, mit Blindblenden und sauberen Filtern.
- Schützen Sie die Stromversorgung mit Überspannungsschutz und USV-Anlagen; tauschen Sie USV-Akkus rechtzeitig aus.
- Überwachen Sie Temperatur, Luftfeuchtigkeit und Stromversorgung mit Warnmeldungen.
- Recyceln Sie E-Schrott, Akkus und Toner nach dem Bereinigen von Daten über zugelassene Wege.
