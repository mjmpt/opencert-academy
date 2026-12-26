---
id: aplus-l-1-3.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.5]
lang: de
title: "Netzteile: Auswahl, Einbau und Schutz der PC-Stromversorgung"
summary: "Wie Sie ein Netzteil nach Leistung, Anschlüssen, Formfaktor und Effizienz auswählen, es sicher austauschen und wie Überspannungsschutzgeräte sowie USV-Anlagen die Hardware schützen."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/uninterruptible_power_supply
    title: "Uninterruptible power supply (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["uninterruptible power supply"]
  - url: https://www.usb.org/usb-charger-pd
    title: "USB Charger (USB Power Delivery), USB-IF"
    checked: 2026-11-24
    expect: ["power delivery"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
  - url: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/event-id-41-restart
    title: "Troubleshooting Event ID 41 (Microsoft Learn)"
    checked: 2026-12-26
    expect: ["Event ID 41", "power supply"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Der Test-PC eines Spielestudios schaltet sich ohne Vorwarnung ab, sobald ein Benchmark startet. Danach lässt er sich normal einschalten, und die Ereignisprotokolle zeigen „Kernel-Power 41: Das System wurde neu gestartet, ohne dass es zuvor ordnungsgemäß heruntergefahren wurde“. Letzten Monat baute das Team eine neue, deutlich schnellere Grafikkarte in dasselbe Gehäuse ein, behielt aber das ursprüngliche 450-W-Netzteil bei. Zwei Schreibtische weiter startete ein Druckserver während eines kurzen Stromflackerns neu. Sie müssen das Netzteil passend dimensionieren und austauschen sowie einen Schutz für den Server empfehlen.
:::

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
Maximale CPU-Leistung:     125 W
GPU-Leistung:              320 W (Hersteller empfiehlt ein Netzteil mit 750 W)
Board, RAM, SSDs, Lüfter:  ca. 100 W
Gesamtschätzung:           ca. 545 W
Mit 30 Prozent Reserve:    ca. 710 W. Auswahl 750 bis 850 W, 80 PLUS Gold,
                           mit nativen 12V-2x6- oder 2 x 8-Pin-PCIe-Kabeln
```

**Netzteil austauschen:**

```text
1. Rechner herunterfahren, Netzteil ausschalten, Netzkabel ziehen und Einschalttaste gemäß Handbuch drücken
2. ESD-Armband anlegen und Kabelführung fotografieren
3. 24-Pin-, CPU-8-Pin-, PCIe- und SATA-Stromanschlüsse trennen
4. Netzteil hinten am Gehäuse abschrauben und herausnehmen
5. Neues Netzteil mit dem Lüfter zur vorgesehenen Lüftungsöffnung einbauen
6. Nur freigegebene Kabel verwenden und jeden GPU-Anschluss über ein eigenes PCIe-Kabel versorgen
7. Einschalten, Benchmark ausführen und Temperaturen sowie Stabilität beobachten
```

Prüfen Sie danach das Ereignisprotokoll: Treten unter Last keine neuen Ereignisse vom Typ Kernel-Power 41 mehr auf, war die Maßnahme erfolgreich.

**Druckserver schützen:** eine Line-Interactive-USV, dimensioniert für den Server und seinen Switch, mit installiertem Shutdown-Agenten und einem Test der Abschaltsequenz. Notieren Sie das Einbaudatum des USV-Akkus; Akkus müssen in der Regel alle paar Jahre ersetzt werden.

### Den lastabhängigen Neustart diagnostizieren

Kernel-Power 41 dokumentiert, dass Windows nicht ordnungsgemäß heruntergefahren wurde. Der Eintrag beschreibt das Ergebnis des Neustarts, identifiziert aber für sich allein kein defektes Netzteil. Hier sprechen der Zeitpunkt während eines Benchmarks und der kürzliche GPU-Wechsel für die Stromversorgung. Auch Überhitzung, ein lockerer Anschluss oder ein anderer Fehler können ähnliche Symptome auslösen. Erfassen Sie Ereigniszeit, Arbeitslast, GPU-Modell, Netzteilschild, Anschlüsse und Temperaturwerte. Vergleichen Sie Herstellerempfehlung der GPU mit Leistung und Anschlüssen des Netzteils. Stabilität im Leerlauf belegt keine ausreichende Leistung unter Last.

Schätzen Sie die Gesamtlast anhand der Bauteilwerte. Im Beispiel ergeben CPU mit 125 W, GPU mit 320 W und etwa 100 W für den Rest zusammen rund 545 W. Mit 30 Prozent Reserve liegt der Planungswert bei etwa 710 W. Die GPU-Empfehlung von 750 W spricht für ein geeignetes Gerät mit 750 bis 850 W. Die Herstellerempfehlung berücksichtigt den Rest des Systems bereits. Prüfen Sie vor der Bestellung Formfaktor und native GPU-Anschlüsse. Kabelform und Wattzahl allein belegen keine Kompatibilität.

Verwenden Sie nach dem Austausch nur Kabel, die mit genau diesem Netzteilmodell geliefert oder dafür freigegeben wurden. Modulare Kabel sind netzteilseitig nicht universell. Prüfen Sie den Sitz der Anschlüsse, starten Sie normal und wiederholen Sie dann die fehlerauslösende Last. Beobachten Sie Temperatur, Stabilität und Ereignisse. Ein erfolgreicher Start allein schließt einen lastabhängigen Fehler nicht aus.

Beim Druckserver begrenzt ein Überspannungsschutz Spannungsspitzen, bietet aber keine Überbrückungszeit. Eine konfigurierte und getestete USV kann ein geordnetes Herunterfahren ermöglichen. Prüfen Sie Last in VA und Watt, beziehen Sie notwendige Netzwerkgeräte ein und testen Sie Herunterfahren und Wiederanlauf in einem geplanten Zeitfenster. Schließen Sie den Laserdrucker nicht an die Computer-USV-Ausgänge an, da die Fixiereinheit hohe Last verursachen kann.

:::predict Der PC bleibt im Leerlauf eingeschaltet und startet beim Benchmark sofort neu. Die Temperaturen sind normal, die neue GPU hat zwei Strombuchsen und das Netzteil versorgt beide über ein geteiltes Kabel. Der GPU-Hersteller empfiehlt eine höhere Netzteilkapazität als installiert. Was ist zuerst zu prüfen?
Vergleichen Sie Kapazität und freigegebene Anschlussanforderungen des installierten Netzteils mit den GPU-Herstellerangaben. Planen Sie dann ein passend dimensioniertes Gerät mit den erforderlichen nativen Kabeln. Normale Temperaturen machen Überhitzung weniger wahrscheinlich; Leistungsabweichung und geteiltes Kabel sind direkte Hinweise. Kernel-Power 41 bleibt ein Symptomprotokoll, keine Bauteildiagnose.
:::

### Ein Netzteil testen

Ein **Netzteiltester** wird an den 24-Pin-Stecker und weitere Anschlüsse gesteckt und zeigt an, ob jede Spannungsschiene innerhalb der Toleranz liegt. Ein **Multimeter** kann einzelne Spannungen prüfen. Der einfachste Test vor Ort ist der Austausch: Probieren Sie ein bekanntermaßen funktionierendes Netzteil aus. Läuft das System mit dem Ersatz stabil, war das ursprüngliche Netzteil die Ursache.

:::warning Häufige Fehler
- **Die GPU aufrüsten, ohne das Netzteil zu prüfen.** Abschaltungen unter Last sind die Folge.
- **Adapter nutzen, um fehlende PCIe-Stecker zu erzeugen.** Sie können Kabel überlasten; beschaffen Sie ein Netzteil mit den passenden Anschlüssen.
- **Ein Netzteil öffnen, um es zu reparieren.** Kondensatoren können eine lebensgefährliche Ladung halten.
- **Einen Laserdrucker an eine USV anschließen.** Die Stromaufnahme der Fixiereinheit kann die USV überlasten; nutzen Sie stattdessen einen Überspannungsschutz.
- **Das Alter des USV-Akkus ignorieren.** Ein gealterter Akku versagt womöglich beim ersten echten Stromausfall.
:::

:::exam-lens Prüfungsschwerpunkt
- Ein Netzteil nach Wattleistung, Anschlüssen, Formfaktor, Effizienz und Eingangsspannung auswählen.
- Symptome eines unterdimensionierten oder defekten Netzteils erkennen.
- Ein Netzteil sicher austauschen und die richtigen Kabel anschließen.
- Überspannungsschutz, Netzfilter und USV-Typen vergleichen; redundante Netzteile kennen.
:::

## Zusammenfassung

- Dimensionieren Sie das Netzteil anhand der Leistungsaufnahme von CPU und GPU plus Reserve.
- Achten Sie auf passende Anschlüsse: 24-Pin, CPU 8-Pin, PCIe und SATA-Strom.
- Öffnen Sie niemals ein Netzteil; tauschen Sie es aus.
- Verwenden Sie Überspannungsschutz für alle Geräte und eine USV für Server sowie Netzwerktechnik.
- Überprüfen Sie Reparaturen durch Lasttests und Ereignisprotokolle.
