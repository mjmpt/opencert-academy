---
id: aplus-l-1-5.2
exam: aplus
lang: de
title: "Fehlerbehebung bei Mainboards, RAM, CPU und Stromversorgung"
summary: "Wie Sie PCs diagnostizieren, die sich nicht einschalten lassen, den POST nicht bestehen, überhitzen, neu starten oder Bluescreens anzeigen, mithilfe von Signal- und LED-Codes, POST-Karten, Temperaturprüfungen, Speichertests und Komponententausch."
---

## Szenario

An einem Vormittag landen drei PCs auf der Werkbank. Beim ersten leuchten weder LEDs noch drehen sich Lüfter. Der zweite schaltet sich ein, seine Lüfter laufen auf voller Drehzahl, doch der Bildschirm bleibt schwarz und das Board gibt drei lange Signaltöne aus. Der dritte startet bis Windows, führt aber mehrmals am Tag mit einem Bluescreen einen Neustart durch und fühlt sich am Luftauslass heiß an. Jeder Fall erfordert einen eigenen Diagnosepfad durch Stromversorgung, Arbeitsspeicher, CPU und Mainboard.

## Was Sie wissen müssen

### Einschalten und POST

Wenn Sie den Netzschalter drücken, startet das Netzteil (PSU) und meldet dem Mainboard „Power Good“. Die Firmware führt den **Power-On Self-Test (POST)** aus, der CPU, Arbeitsspeicher, Grafik und wichtige Geräte prüft, bevor der Bootloader geladen wird. Schlägt der POST fehl, meldet die Firmware dies über:

- **Signaltöne (Beep Codes)**: Muster aus kurzen und langen Tönen über einen Lautsprecher.
- **Diagnose-LEDs**: Auf vielen Boards leuchten kleine LEDs mit der Beschriftung CPU, DRAM, VGA und BOOT an der fehlerhaften Stelle auf.
- **POST-Code-Anzeigen**: Ein zweistelliger Hexadezimalcode direkt auf dem Board.
- **POST-Karten**: Steck- oder USB-Karten, die Codes auf Boards ohne eigene Anzeige darstellen.

Die Codes unterscheiden sich je nach Firmware-Hersteller; schlagen Sie diese daher immer im Handbuch des Boards nach.

### Häufige Symptome und wahrscheinliche Ursachen

| Symptom | Wahrscheinliche Ursachen |
|---|---|
| Kein Strom, keine Lüfter, keine LEDs | Steckdose oder Steckerleiste, Netzschalter am Netzteil, Netzkabel, Netzteil, Anschluss des Einschaltknopfs am Gehäuse |
| Lüfter drehen, kein Bild, keine Signaltöne | Fehlendes CPU-Stromkabel, CPU- oder Board-Defekt, Arbeitsspeicher sitzt nicht richtig |
| Signalton- oder LED-Code für Speicher | RAM sitzt nicht fest, falscher Steckplatz, defektes Modul |
| Schaltet sich nach wenigen Minuten ab | Überhitzung: Kühler sitzt nicht richtig, defekter CPU-Lüfter, ausgetrocknete Wärmeleitpaste, blockierte Lüftungsschlitze |
| Zufällige Neustarts oder Bluescreens | Überhitzung, defekter RAM, ausfallendes Netzteil, Treiberprobleme |
| Falsche Uhrzeit und falsches Datum, Einstellungen zurückgesetzt | Leere CMOS-Batterie |
| Verbrannter Geruch, aufgeblähte Kondensatoren | Defektes Bauteil: sofort ausschalten und ersetzen |
| Schleifendes oder lautes Lüftergeräusch | Verschleißendes Lüfterlager |

### Überhitzung

CPUs drosseln bei Hitze ihre Leistung und schalten beim Erreichen des Temperaturlimits ab. Prüfen Sie Temperaturen in der Firmware oder mit Überwachungssoftware. Ursachen sind durch Staub verstopfte Kühlkörper und Filter, defekte Lüfter, ein nicht richtig sitzender Kühler sowie alte oder fehlende Wärmeleitpaste. Laptops sind wegen kleiner Lüfter und schmaler Lüftungsschlitze besonders anfällig. Reinigen Sie mit Druckluft (halten Sie Lüfter dabei fest, damit sie nicht überdrehen), ersetzen Sie defekte Lüfter und tragen Sie neue Wärmeleitpaste auf.

### Speicherfehler

Defekter RAM verursacht POST-Fehler, Bluescreens mit speicherbezogenen Stoppcodes, Anwendungsabstürze und beschädigte Dateien. Testen Sie mit der **Windows-Speicherdiagnose** (`mdsched.exe`) oder dem Herstellertool, oder bauen Sie Module aus und testen Sie jeweils nur eines. Deaktivieren Sie Übertaktungsprofile für den Speicher (XMP/EXPO), wenn Sie Instabilitäten untersuchen.

### Bluescreens

Ein **Stoppfehler** (Bluescreen) zeigt einen Stoppcode wie `MEMORY_MANAGEMENT`, `IRQL_NOT_LESS_OR_EQUAL` oder `WHEA_UNCORRECTABLE_ERROR`. Die Bug-Check-Code-Referenz von Microsoft erklärt jeden Code. Speicherabbilddateien unter `C:\Windows\Minidump` helfen dabei, den beteiligten Treiber oder die Komponente zu bestimmen. Hardwarebezogene Codes (WHEA) weisen oft auf CPU-, Speicher- oder Stromversorgungsprobleme hin.

### Austausch mit bekanntermaßen funktionierenden Teilen

Der schnellste Test auf der Werkbank ist oft der **Austausch gegen bekanntermaßen funktionierende Teile (Known-Good Parts)**: ein intaktes Netzteil, ein einzelnes intaktes Speichermodul, eine andere Steckdose. Reduzieren Sie das System auf das Minimum (Board, CPU mit Kühler, ein RAM-Modul, Netzteil) und fügen Sie Komponenten schrittweise wieder hinzu, bis der Fehler wieder auftritt.

### Laptop-spezifische Prüfungen

Laptops besitzen einen eigenen Strompfad: Netzteil, DC-Buchse oder USB-C-Port, Ladeschaltung und Akku. Wenn ein Laptop sich nicht einschalten lässt, testen Sie ihn nur mit Netzteil und abgeklemmtem Akku (sofern herausnehmbar) und anschließend nur mit dem Akku. Leuchtet die Lade-LED nicht auf, deutet das auf Netzteil oder Buchse hin. Viele Laptops verfügen über ein kleines Reset-Loch oder eine Tastenkombination für einen **Embedded-Controller-Reset**, der einen hängenden Energiezustand zurücksetzt.

## So funktioniert es in der Praxis

**PC 1: kein Strom.**

```text
- Steckdose mit einem anderen Gerät testen; Steckerleiste umgehen
- Prüfen, ob der Netzschalter am Netzteil auf Ein (I) steht und das Kabel fest sitzt
- Anschluss für den Gehäuse-Einschalter prüfen; die beiden Power-Pins kurz mit einem Schraubendreher brücken
- Intaktes Testnetzteil anschließen -> PC schaltet ein: ursprüngliches Netzteil ist defekt
```

**PC 2: drei lange Signaltöne, kein Bild.** Das Handbuch nennt drei lange Signaltöne als Speicherfehler.

```text
- Ausschalten, beide Module in den empfohlenen Steckplätzen (A2, B2) neu einsetzen
- Piept weiterhin -> jeweils nur ein Modul testen
- Modul 2 schlägt fehl; Modul 1 startet -> Modul 2 ersetzen, mdsched.exe über Nacht ausführen
```

**PC 3: Bluescreens und Hitze.**

```text
- Zuverlässigkeitsüberwachung (perfmon /rel) zeigt wiederholt „Windows wurde nicht ordnungsgemäß heruntergefahren“
  mit Stoppcode WHEA_UNCORRECTABLE_ERROR
- Firmware zeigt 98 °C CPU-Temperatur unter Last
- Innen: Kühlkörper mit Staub zugesetzt, CPU-Lüfter läuft mit niedriger Drehzahl
- Reinigen, Lüfter tauschen, Wärmeleitpaste erneuern -> 70 °C unter Last, keine Abstürze mehr
```

Notieren Sie die Temperaturen vor und nach der Maßnahme im Ticket.

### Ereignisprotokolle auf Stromereignisse prüfen

Wenn ein PC ohne Vorwarnung neu startet, protokolliert Windows nach dem nächsten Start das **Kernel-Power-Ereignis 41** im Systemprotokoll. Es besagt lediglich, dass das Herunterfahren nicht sauber erfolgte; schauen Sie daher auf die Einträge unmittelbar davor: Stand das System unter Last, gab es eine Temperaturwarnung oder hat eine USV ein Stromereignis gemeldet? Die Kombination aus Ereignisprotokoll, Temperaturwerten und der Beschreibung des Benutzers grenzt die Ursache meist auf Stromversorgung, Hitze oder einen Treiber ein.

Unabhängig von der Ursache schließen Sie das Ticket mit Nachweisen: dem beobachteten Code, dem ersetzten Teil und dem Ergebnis eines Lasttests oder Speichertests über Nacht nach der Reparatur.

## Häufige Fehler

- **Die Codes ignorieren.** Signaltöne und LEDs weisen direkt auf den fehlerhaften Bereich hin.
- **Zuerst das Mainboard tauschen.** Es ist das teuerste und zeitaufwendigste Teil; testen Sie zuerst Netzteil und Arbeitsspeicher.
- **Mit Druckluft ausblasen, ohne den Lüfter festzuhalten.** Ein überdrehender Lüfter kann Spannung erzeugen oder beschädigt werden.
- **Die CMOS-Batterie vergessen**, wenn sich Uhrzeit zurücksetzt und Einstellungen verloren gehen.
- **Einen PC mit aufgeblähten Kondensatoren oder verbranntem Geruch weiterbetreiben.** Schalten Sie ihn ab und ersetzen Sie das Teil.

## Prüfungsschwerpunkt

- Diagnostizieren Sie fehlende Stromversorgung, fehlenden POST, Signaltöne, LED-Codes und POST-Karten-Codes.
- Erkennen Sie Überhitzung, defekte Lüfter, fehlerhaften RAM, ein ausfallendes Netzteil und eine leere CMOS-Batterie anhand der Symptome.
- Nutzen Sie Speicherdiagnosen und Stoppcodes, um Ursachen von Bluescreens zu finden.
- Wenden Sie den Austausch mit bekanntermaßen funktionierenden Teilen an.

## Zusammenfassung

- POST-Fehler werden über Signaltöne, LEDs und Codes gemeldet; schlagen Sie diese im Handbuch nach.
- Überhitzung verursacht Drosselung, Abschaltungen und Abstürze; reinigen Sie Kühler und setzen Sie sie neu auf.
- Testen Sie RAM Modul für Modul und mit Diagnosewerkzeugen.
- Stoppcodes und Minidumps verweisen auf defekte Hardware oder Treiber.
- Tauschen Sie erst bekanntermaßen funktionierende Komponenten probeweise aus, bevor Sie das Mainboard ersetzen.
