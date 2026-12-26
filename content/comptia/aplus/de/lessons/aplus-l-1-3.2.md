---
id: aplus-l-1-3.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.2]
lang: de
title: "Arbeitsspeicher installieren: Typen, Formfaktoren, Kanäle und Kompatibilität"
summary: "Wie Sie den passenden Arbeitsspeicher auswählen und einbauen: DDR-Generationen, die Formfaktoren DIMM und SODIMM, Single-, Dual- und Mehrkanalkonfigurationen, ECC- und gepufferte Module sowie die Überprüfung des Ergebnisses."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/whats-new/windows-11-requirements
    title: "Windows 11 requirements (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows 11"]
  - url: https://learn.microsoft.com/en-us/virtualization/hyper-v-on-windows/about/
    title: "Hyper-V on Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["hyper-v"]
  - url: https://www.comptia.org/en-us/certifications/a/core-1-v15/
    title: "CompTIA A+ Core 1 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1201"]
  - url: https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-physicalmemory
    title: "Win32_PhysicalMemory class (Microsoft Learn)"
    checked: 2026-12-26
    expect: ["BankLabel", "Capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Die Workstation eines Videocutters hat 16 GB RAM in zwei Steckplätzen und friert beim Exportieren von 4K-Projekten ein. Der Task-Manager zeigt eine Speicherauslastung von 98 Prozent. Der PC verfügt über vier DIMM-Steckplätze. Ein Kollege hat zwei „übrige 8-GB-Riegel“ aus einem alten PC mitgebracht und schlägt vor, sie einzubauen. Gleichzeitig bittet eine Entwicklerin um mehr Arbeitsspeicher für ihren Laptop, damit sie mehrere virtuelle Maschinen ausführen kann. Sie müssen entscheiden, welchen Speicher jedes Gerät aufnehmen kann und wie Sie ihn einbauen, damit er tatsächlich hilft.
:::

## Was Sie wissen müssen

### Warum Arbeitsspeicher wichtig ist

Im RAM liegen das laufende Betriebssystem, Anwendungen und Daten, mit denen die CPU aktuell arbeitet. Wenn der RAM voll ist, lagert Windows Daten in die **Auslagerungsdatei (Page File)** auf dem Datenträger aus, die wesentlich langsamer ist. Symptome sind eine hohe Speicherauslastung, ständige Datenträgeraktivität und Systemhänger. Mehr RAM hilft bei hoher Speicherauslastung; bei einer durch CPU oder Datenträger begrenzten Aufgabe hilft er nicht.

### DDR-Generationen

Arbeitsspeicher für Desktops und Laptops ist **DDR SDRAM**. Die Generationen sind untereinander nicht kompatibel: Die Position der Kerbe unterscheidet sich, sodass ein Modul einer Generation nicht in den Steckplatz einer anderen passt.

| Generation | Typischer Einsatz | Hinweise |
|---|---|---|
| DDR3 | Ältere PCs | Veraltet; 240-Pin-DIMM |
| DDR4 | Viele aktuelle und neuere PCs | 288-Pin-DIMM, Kerbe weicht von DDR5 ab |
| DDR5 | Neue PCs | 288-Pin-DIMM, Spannungsregelung auf dem Modul, höhere Geschwindigkeiten |

Die Geschwindigkeit wird als Transferrate angegeben (zum Beispiel DDR4-3200 oder DDR5-5600). Das Mischen verschiedener Geschwindigkeiten funktioniert, allerdings laufen dann alle Module mit dem Takt des langsamsten Moduls. Auch Latenzen (CAS-Latenz) beeinflussen die Leistung.

### Formfaktoren

- **DIMM**: Module in voller Größe für Desktops und Server.
- **SODIMM**: kleinere Module für Laptops und Small-Form-Factor-PCs.
- **Verlöteter LPDDR-Speicher** und neuere **CAMM**-Module finden sich in dünnen Laptops; verlöteter Speicher lässt sich nicht aufrüsten.

### Speicherkanäle

Speichercontroller lesen gleichzeitig über mehrere Kanäle, um die Bandbreite zu erhöhen.

- **Single-Channel**: ein Modul oder Module im selben Kanal.
- **Dual-Channel**: aufeinander abgestimmte Module in den richtigen paarigen Steckplätzen (oft Steckplätze 2 und 4 oder A2 und B2; prüfen Sie das Motherboard-Handbuch, das sie häufig farblich markiert).
- **Triple- und Quad-Channel**: auf Workstation- und Serverplattformen.

Der Einbau von Modulen in passenden Paaren mit gleicher Größe und Geschwindigkeit in den vorgesehenen Steckplätzen liefert die beste Leistung.

### ECC, gepufferter Speicher und virtueller Arbeitsspeicher

- **ECC-Speicher (Error-Correcting Code)** erkennt und korrigiert Einzelbitfehler. Er wird in Servern und Workstations eingesetzt, die ihn unterstützen; die meisten Consumer-Boards tun dies nicht.
- **Registered (gepufferter) Speicher** fügt ein Register zwischen Modul und Controller ein, um mehr Module zu unterstützen; er kommt in Servern zum Einsatz.
- **Virtueller Arbeitsspeicher** ist Festplatten- oder SSD-Speicherplatz, der als Überlauf dient (die Auslagerungsdatei unter Windows, Swap unter Linux). Er verhindert Abstürze, ist aber langsam.

### Wie viel RAM benötigt wird

Windows 11 erfordert mindestens 4 GB. In der Praxis eignen sich 8 GB für einfache Büroaufgaben, 16 GB sind ein solider allgemeiner Geschäftsstandard, und 32 GB oder mehr passen für Videobearbeitung, große Tabellenkalkulationen, Softwareentwicklung und virtuelle Maschinen. Jede laufende VM benötigt zusätzlich zum Bedarf des Hosts ihre eigene Speicherzuweisung.

## So funktioniert es in der Praxis

**Vor dem Kauf prüfen.** Öffnen Sie unter Windows **Task-Manager > Leistung > Arbeitsspeicher**. Dort sehen Sie den Gesamtspeicher, die Geschwindigkeit, die belegten Steckplätze und den Formfaktor. Über die Befehlszeile:

```text
PS> Get-CimInstance Win32_PhysicalMemory |
      Select-Object BankLabel, Capacity, Speed, PartNumber
BankLabel  Capacity     Speed PartNumber
BANK 1     8589934592   3200  CT8G4DFRA32A
BANK 3     8589934592   3200  CT8G4DFRA32A
```

Im Geräteprotokoll stehen zwei DDR4-3200-Module in vier Steckplätzen. Die übrigen DDR3-Module passen nicht. Unterstützt das Board die jeweilige Bestückung, ergeben zwei zusätzliche Module mit je 16 GB zusammen mit dem alten Paar 48 GB. Vier neue Module mit je 16 GB ergeben 64 GB. Prüfen Sie vor der Bestellung das Bestückungsschema und die zulässigen Kombinationen.

**Einbau.**

```text
1. Rechner herunterfahren, Netzteil ausschalten und Netzkabel ziehen
2. Einschalttaste gemäß Wartungshandbuch drücken und ESD-Schutz anlegen
3. Verriegelungen öffnen, Kerbe ausrichten und Module bis zum Einrasten einsetzen
4. Gehäuse schließen und starten. Das erste Speichertraining kann länger dauern.
5. Kapazität, Geschwindigkeit und Belegung in Firmware und Task-Manager prüfen
6. XMP/EXPO nur bei Unterstützung durch Module und Board aktivieren
7. Bei Fehlern die Windows-Speicherdiagnose (mdsched.exe) ausführen
```

Der Laptop der Entwicklerin hat 16 GB fest verlöteten Speicher und einen freien DDR5-SODIMM-Steckplatz. Das Wartungshandbuch erlaubt weitere 16 GB. Die insgesamt 32 GB müssen für Host, Entwicklungswerkzeuge und alle aktiven VMs reichen. Prüfen Sie vor einer Zusage den gemeinsamen Spitzenbedarf.

### Fehlerbehebung nach dem Speichereinbau

Wenn der PC nach dem Einbau von Arbeitsspeicher nicht startet, sind die häufigsten Ursachen ein nicht vollständig eingerastetes Modul, eine falsche Steckplatzreihenfolge oder ein inkompatibles Modul. Viele Boards melden einen Speicherfehler über einen **POST-Code**, eine **LED** oder eine **Pieptonfolge**, die im Handbuch beschrieben ist. Setzen Sie die Module einzeln neu ein und testen Sie zuerst mit einem einzelnen, bekanntermaßen funktionierenden Modul. Wenn das System startet, aber weniger Speicher als eingebaut anzeigt, prüfen Sie, ob das Betriebssystem eine 32-Bit-Version ist (die den nutzbaren Speicher auf etwa 4 GB begrenzt), ob das Board die Modulkapazität unterstützt und ob eine integrierte Grafikeinheit einen Teil des RAMs reserviert. Zufällige Abstürze und Bluescreens nach einer Aufrüstung deuten auf defekten oder instabilen Speicher hin: Deaktivieren Sie XMP/EXPO und führen Sie einen Speichertest durch.

### Änderung dokumentieren

Aktualisieren Sie den Inventareintrag mit der neuen Gesamtkapazität, den Teilenummern der Module und dem Datum. Wenn die Aufrüstung ein Leistungsticket gelöst hat, notieren Sie die Speicherauslastung im Task-Manager vor und nach dem Umbau bei derselben Aufgabe, zum Beispiel bei einem 4K-Export. Dieser Nachweis hilft, ähnliche Aufrüstungen für andere Benutzer zu begründen.

### Bestellung mit der tatsächlichen Bestückung abgleichen

Der Anbieter nennt im Angebot „32 GB, zwei Module“. Der Cutter erwartet nach dem Umbau 64 GB. Vergleichen Sie das Angebot mit beiden Einträgen im Inventar. Windows gibt `Capacity` in Bytes an. Teilen Sie 8.589.934.592 durch 1.073.741.824. Das ergibt 8 GiB je Modul. Das Paar entspricht den ursprünglichen 16 GB auf dem Geräteetikett.

:::predict Welche Kapazität sollte beim Start erscheinen, wenn der Techniker beide alten Module ausbaut und nur das angebotene Kit einsetzt?
Erwarten Sie 32 GB. Die Angabe auf dem Kit gilt für beide Module zusammen. Die ausgebauten Module zählen nicht mehr mit. Für die gewünschten 64 GB mit Modulen zu je 16 GB braucht der Techniker vier unterstützte Module und die Freigabe für die Mehrkosten.
:::

Speichern Sie vor dem Umbau die Exporteinstellungen und messen Sie zwei Durchläufe mit demselben Projekt. Prüfen Sie danach zuerst die Speicherangaben in der Firmware. Exportieren Sie dieselben Clips erneut. Vergleichen Sie den Abschluss des Exports, den maximalen Speicherbedarf und die Fehler. Friert der Export weiterhin ein, bleibt das Ticket auch bei korrekter Kapazität offen.

:::warning Häufige Fehler
- **DDR-Generationen mischen.** Sie passen mechanisch nicht; prüfen Sie zuerst den Typ.
- **Falsche Steckplätze nutzen.** Module im selben Kanal verlieren die Dual-Channel-Bandbreite.
- **Unterschiedliche Kits mischen.** Abweichende Marken oder Timings können langsamer laufen oder instabil sein.
- **Erwarten, dass RAM alles löst.** Wenn CPU oder Datenträger der Engpass sind, hilft mehr RAM nicht.
- **Verlöteten Speicher vergessen.** Viele dünne Laptops lassen sich überhaupt nicht aufrüsten.
- **ESD-Schutz weglassen.** Statische Entladung kann Module ohne sichtbare Spuren beschädigen.
:::

:::exam-lens Prüfungsschwerpunkt
- Arbeitsspeicher nach Typ (DDR4, DDR5), Formfaktor (DIMM, SODIMM) und Kapazität für ein Szenario auswählen.
- Single-, Dual- und Mehrkanalspeicher konfigurieren.
- ECC, gepufferten Speicher und virtuellen Arbeitsspeicher erklären.
- Einen Einbau in der Firmware und im Betriebssystem überprüfen und ein fehlgeschlagenes Upgrade beheben.
:::

## Zusammenfassung

- Prüfen Sie vor dem Kauf den vorhandenen Typ, die Geschwindigkeit, die Steckplätze und die maximale Kapazität.
- DDR-Generationen sind nicht untereinander austauschbar.
- Aufeinander abgestimmte Paare in den richtigen Steckplätzen bieten Dual-Channel-Leistung.
- ECC und gepufferter Speicher sind für Server und Workstations gedacht.
- Überprüfen Sie das Ergebnis mit dem Task-Manager oder `Get-CimInstance Win32_PhysicalMemory` und testen Sie anschließend.
