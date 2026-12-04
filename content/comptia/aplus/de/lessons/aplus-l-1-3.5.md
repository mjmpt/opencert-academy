---
id: aplus-l-1-3.5
exam: aplus
lang: de
title: "Netzteile: Auswahl, Einbau und Schutz der PC-Stromversorgung"
summary: "Wie Sie ein Netzteil nach Leistung, Anschlüssen, Formfaktor und Effizienz auswählen, es sicher austauschen und wie Überspannungsschutzgeräte sowie USV-Anlagen die Hardware schützen."
---

## Szenario

Der Test-PC eines Spielestudios schaltet sich ohne Vorwarnung ab, sobald ein Benchmark startet. Danach lässt er sich normal einschalten, und die Ereignisprotokolle zeigen „Kernel-Power 41: Das System wurde neu gestartet, ohne dass es zuvor ordnungsgemäß heruntergefahren wurde“. Letzten Monat baute das Team eine neue, deutlich schnellere Grafikkarte in dasselbe Gehäuse ein, behielt aber das ursprüngliche 450-W-Netzteil bei. Zwei Schreibtische weiter startete ein Druckserver während eines kurzen Stromflackerns neu. Sie müssen das Netzteil passend dimensionieren und austauschen sowie einen Schutz für den Server empfehlen.

## Was Sie wissen müssen

### Aufgaben des Netzteils

Ein **Netzteil (PSU)** wandelt Wechselstrom aus der Steckdose in die Gleichspannungen um, die PC-Komponenten benötigen: **+12 V** (CPU, GPU, Laufwerksmotoren), **+5 V** und **+3,3 V** (Logik, manche Laufwerke und USB). Moderne Komponenten beziehen nahezu ihre gesamte Leistung über die +12-V-Schiene. Desktop-Netzteile akzeptieren Eingangsspannungen von etwa 100 bis 240 V; ältere Modelle hatten einen manuellen 115/230-V-Umschalter, der zum örtlichen Stromnetz passen muss.

### Ein Netzteil auswählen

- **Wattleistung**: Addieren Sie die maximale Leistungsaufnahme von CPU und GPU (laut Herstellerangaben) plus rund 100 W für Board, Speicher, Laufwerke und Lüfter und rechnen Sie 20 bis 30 Prozent Reserve hinzu. Die Angabe „empfohlenes Netzteil“ eines GPU-Herstellers berücksichtigt das restliche System bereits.
- **Anschlüsse**: 24-Pin-ATX-Hauptstecker, 4+4- oder 8-Pin-EPS-CPU-Stromversorgung, PCIe-Strom (6-Pin, 8-Pin oder der neuere 12V-2x6-Hochleistungsstecker), SATA-Strom und gelegentlich Molex.
- **Formfaktor**: ATX für die meisten Desktops, SFX für Small-Form-Factor-Gehäuse und proprietäre Einheiten in vielen Business-PCs großer Hersteller.
- **Effizienz**: 80-PLUS-Zertifizierungen (Bronze, Gold, Platinum, Titanium) stehen für geringere Verlustwärme.
- **Modulare Kabel**: Voll- und teilmodulare Netzteile erlauben es, nur benötigte Kabel anzuschließen, was den Luftstrom verbessert.
- **Redundante Netzteile**: Server verfügen oft über zwei im laufenden Betrieb austauschbare (Hot-Swap) Einheiten, von denen jede das System allein versorgen kann und die an getrennte Stromkreise angeschlossen sind.

### Anzeichen für Netzteilprobleme

| Symptom | Mögliche Ursache |
|---|---|
| Abschaltung unter Last, normal im Leerlauf | Netzteil zu schwach oder defekt |
| Überhaupt kein Strom, keine Lüfter | Defektes Netzteil, Netzschalter aus, schlechtes Kabel |
| Verbrannter Geruch, Surren | Defektes Netzteil: sofort außer Betrieb nehmen |
| Zufällige Neustarts, ausfallende USB-Geräte | Instabile Spannungen |
| Lüfter drehen, aber kein POST | Fehlendes CPU-Stromkabel, Board- oder Netzteildefekt |

### Laptops und USB-C-Stromversorgung

Laptops nutzen externe Netzteile mit Watt-Angabe; viele laden über **USB-C Power Delivery**, das in neueren Revisionen Spannungen bis 20 V oder mehr aushandelt. Ein Ladegerät mit zu geringer Leistung lädt unter Last nur langsam oder gar nicht.

### Geräte schützen

- **Überspannungsschutz (Surge Protector)** nimmt Spannungsspitzen auf. Die Schutzleistung wird in Joule angegeben; ersetzen Sie das Gerät nach einer großen Überspannung oder wenn die Schutzanzeige erlischt.
- **Netzfilter (Line Conditioner)** glätten Störungen und kleinere Spannungsschwankungen.
- **Unterbrechungsfreie Stromversorgungen (USV)** liefern bei Stromausfällen und Unterspannungen Batteriestrom, um kurze Ausfälle zu überbrücken oder ein sauberes Herunterfahren zu ermöglichen. Bauarten: **Standby** (Offline, schaltet bei Stromausfall auf Batterie um), **Line-Interactive** (regelt Spannungen ohne Batterienutzung nach) und **Online/Doppelwandler** (versorgt durchgehend über den Wechselrichter; höchster Schutz, eingesetzt für Server).
- **Stromverteilerleisten (PDUs)** verteilen Strom in Racks, teilweise mit Überwachungsfunktionen.

Dimensionieren Sie eine USV in VA und Watt oberhalb der Last und verbinden Sie ihren USB- oder Netzwerkanschluss, damit der Server bei niedrigem Akkustand automatisch herunterfährt.

### Elektrische Sicherheit

Öffnen Sie niemals ein Netzteil. Seine Kondensatoren können auch nach dem Ziehen des Netzsteckers gefährliche Spannungen speichern. Tauschen Sie defekte Netzteile aus, statt sie zu reparieren. Trennen Sie den PC vom Stromnetz und schalten Sie das Netzteil aus, bevor Sie im Gehäuse arbeiten.

### Unterspannungen, Spannungseinbrüche und Stromqualität

Nicht jedes Stromproblem ist ein vollständiger Ausfall. Ein **Spannungseinbruch (Sag)** oder eine **Unterspannung (Brownout)** ist ein Absinken der Spannung, das PCs zum Neustart bringen oder gerade geschriebene Daten auf dem Datenträger beschädigen kann. Eine **Spannungsspitze (Spike)** ist ein sehr kurzes Hochspannungsereignis, oft durch Blitzschlag oder das Schalten großer Lasten. Line-Interactive- und Online-USVs gleichen Spannungseinbrüche aus, ohne die Batterie zu beanspruchen.

## So funktioniert es in der Praxis

**Ersatz für den Studio-PC dimensionieren:**

```text
CPU maximum power:            125 W
GPU board power:              320 W (vendor recommends a 750 W PSU)
Board, RAM, SSDs, fans:       ~100 W
Total estimate:               ~545 W
With 30 percent headroom:     ~710 W -> choose 750 to 850 W, 80 PLUS Gold,
                              with native 12V-2x6 or 2 x 8-pin PCIe cables
```

**Netzteil austauschen:**

```text
1. Shut down, switch PSU off, unplug the cord; press power button to drain
2. ESD strap on; photograph cable routing
3. Disconnect 24-pin, CPU 8-pin, PCIe, SATA power
4. Unscrew PSU from the case back, remove
5. Fit new PSU, fan facing the correct direction for the case's vent
6. Connect cables; use separate PCIe cables for each GPU input rather than one split cable
7. Power on, run the benchmark, watch temperatures and stability
```

Prüfen Sie danach das Ereignisprotokoll: Treten unter Last keine neuen Ereignisse vom Typ Kernel-Power 41 mehr auf, war die Maßnahme erfolgreich.

**Druckserver schützen:** eine Line-Interactive-USV, dimensioniert für den Server und seinen Switch, mit installiertem Shutdown-Agenten und einem Test der Abschaltsequenz. Notieren Sie das Einbaudatum des USV-Akkus; Akkus müssen in der Regel alle paar Jahre ersetzt werden.

### Ein Netzteil testen

Ein **Netzteiltester** wird an den 24-Pin-Stecker und weitere Anschlüsse gesteckt und zeigt an, ob jede Spannungsschiene innerhalb der Toleranz liegt. Ein **Multimeter** kann einzelne Spannungen prüfen. Der einfachste Test vor Ort ist der Austausch: Probieren Sie ein bekanntermaßen funktionierendes Netzteil aus. Läuft das System mit dem Ersatz stabil, war das ursprüngliche Netzteil die Ursache.

## Häufige Fehler

- **Die GPU aufrüsten, ohne das Netzteil zu prüfen.** Abschaltungen unter Last sind die Folge.
- **Adapter nutzen, um fehlende PCIe-Stecker zu erzeugen.** Sie können Kabel überlasten; beschaffen Sie ein Netzteil mit den passenden Anschlüssen.
- **Ein Netzteil öffnen, um es zu reparieren.** Kondensatoren können eine lebensgefährliche Ladung halten.
- **Einen Laserdrucker an eine USV anschließen.** Die Stromaufnahme der Fixiereinheit kann die USV überlasten; nutzen Sie stattdessen einen Überspannungsschutz.
- **Das Alter des USV-Akkus ignorieren.** Ein gealterter Akku versagt womöglich beim ersten echten Stromausfall.

## Prüfungsschwerpunkt

- Ein Netzteil nach Wattleistung, Anschlüssen, Formfaktor, Effizienz und Eingangsspannung auswählen.
- Symptome eines unterdimensionierten oder defekten Netzteils erkennen.
- Ein Netzteil sicher austauschen und die richtigen Kabel anschließen.
- Überspannungsschutz, Netzfilter und USV-Typen vergleichen; redundante Netzteile kennen.

## Zusammenfassung

- Dimensionieren Sie das Netzteil anhand der Leistungsaufnahme von CPU und GPU plus Reserve.
- Achten Sie auf passende Anschlüsse: 24-Pin, CPU 8-Pin, PCIe und SATA-Strom.
- Öffnen Sie niemals ein Netzteil; tauschen Sie es aus.
- Verwenden Sie Überspannungsschutz für alle Geräte und eine USV für Server sowie Netzwerktechnik.
- Überprüfen Sie Reparaturen durch Lasttests und Ereignisprotokolle.
