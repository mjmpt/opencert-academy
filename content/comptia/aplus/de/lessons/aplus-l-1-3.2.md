---
id: aplus-l-1-3.2
exam: aplus
lang: de
title: "Arbeitsspeicher installieren: Typen, Formfaktoren, Kanäle und Kompatibilität"
summary: "Wie Sie den passenden Arbeitsspeicher auswählen und einbauen: DDR-Generationen, die Formfaktoren DIMM und SODIMM, Single-, Dual- und Mehrkanalkonfigurationen, ECC- und gepufferte Module sowie die Überprüfung des Ergebnisses."
---

## Szenario

Die Workstation eines Videocutters hat 16 GB RAM in zwei Steckplätzen und friert beim Exportieren von 4K-Projekten ein. Der Task-Manager zeigt eine Speicherauslastung von 98 Prozent. Der PC verfügt über vier DIMM-Steckplätze. Ein Kollege hat zwei „übrige 8-GB-Riegel“ aus einem alten PC mitgebracht und schlägt vor, sie einzubauen. Gleichzeitig bittet eine Entwicklerin um mehr Arbeitsspeicher für ihren Laptop, damit sie mehrere virtuelle Maschinen ausführen kann. Sie müssen entscheiden, welchen Speicher jedes Gerät aufnehmen kann und wie Sie ihn einbauen, damit er tatsächlich hilft.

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

Der PC des Cutters verwendet DDR4-3200 in zwei von vier Steckplätzen. Die „übrigen“ Riegel stellen sich als DDR3 heraus und passen nicht. Bestellen Sie zwei passende 16-GB-DDR4-3200-Module, um 48 GB zu erreichen, oder ersetzen Sie alle vier Steckplätze durch 4 x 16 GB für 64 GB.

**Einbau.**

```text
1. Shut down, switch off the PSU, unplug the power cord
2. Press the power button to drain residual power; ESD strap on
3. Open the slot latches, align the notch, press firmly until latches click
4. Close the case, power on; firmware may retrain memory on first boot (slow start)
5. Check firmware setup and Task Manager: total, speed, slots used
6. Enable the XMP/EXPO profile in firmware only if the modules and board support it
7. Run Windows Memory Diagnostic (mdsched.exe) if there are any errors
```

Der Laptop der Entwicklerin besitzt 16 GB verlöteten Speicher und einen freien SODIMM-Steckplatz für DDR5. Der Einbau eines 16-GB-DDR5-SODIMM-Moduls ergibt 32 GB, was für zwei bis drei kleine VMs neben ihren Entwicklungswerkzeugen ausreicht. Beachten Sie, dass ungleiche Speichermengen pro Kanal teilweise im Single-Channel-Modus laufen können.

### Fehlerbehebung nach dem Speichereinbau

Wenn der PC nach dem Einbau von Arbeitsspeicher nicht startet, sind die häufigsten Ursachen ein nicht vollständig eingerastetes Modul, eine falsche Steckplatzreihenfolge oder ein inkompatibles Modul. Viele Boards melden einen Speicherfehler über einen **POST-Code**, eine **LED** oder eine **Pieptonfolge**, die im Handbuch beschrieben ist. Setzen Sie die Module einzeln neu ein und testen Sie zuerst mit einem einzelnen, bekanntermaßen funktionierenden Modul. Wenn das System startet, aber weniger Speicher als eingebaut anzeigt, prüfen Sie, ob das Betriebssystem eine 32-Bit-Version ist (die den nutzbaren Speicher auf etwa 4 GB begrenzt), ob das Board die Modulkapazität unterstützt und ob eine integrierte Grafikeinheit einen Teil des RAMs reserviert. Zufällige Abstürze und Bluescreens nach einer Aufrüstung deuten auf defekten oder instabilen Speicher hin: Deaktivieren Sie XMP/EXPO und führen Sie einen Speichertest durch.

### Änderung dokumentieren

Aktualisieren Sie den Inventareintrag mit der neuen Gesamtkapazität, den Teilenummern der Module und dem Datum. Wenn die Aufrüstung ein Leistungsticket gelöst hat, notieren Sie die Speicherauslastung im Task-Manager vor und nach dem Umbau bei derselben Aufgabe, zum Beispiel bei einem 4K-Export. Dieser Nachweis hilft, ähnliche Aufrüstungen für andere Benutzer zu begründen.

## Häufige Fehler

- **DDR-Generationen mischen.** Sie passen mechanisch nicht; prüfen Sie zuerst den Typ.
- **Falsche Steckplätze nutzen.** Module im selben Kanal verlieren die Dual-Channel-Bandbreite.
- **Unterschiedliche Kits mischen.** Abweichende Marken oder Timings können langsamer laufen oder instabil sein.
- **Erwarten, dass RAM alles löst.** Wenn CPU oder Datenträger der Engpass sind, hilft mehr RAM nicht.
- **Verlöteten Speicher vergessen.** Viele dünne Laptops lassen sich überhaupt nicht aufrüsten.
- **ESD-Schutz weglassen.** Statische Entladung kann Module ohne sichtbare Spuren beschädigen.

## Prüfungsschwerpunkt

- Arbeitsspeicher nach Typ (DDR4, DDR5), Formfaktor (DIMM, SODIMM) und Kapazität für ein Szenario auswählen.
- Single-, Dual- und Mehrkanalspeicher konfigurieren.
- ECC, gepufferten Speicher und virtuellen Arbeitsspeicher erklären.
- Einen Einbau in der Firmware und im Betriebssystem überprüfen und ein fehlgeschlagenes Upgrade beheben.

## Zusammenfassung

- Prüfen Sie vor dem Kauf den vorhandenen Typ, die Geschwindigkeit, die Steckplätze und die maximale Kapazität.
- DDR-Generationen sind nicht untereinander austauschbar.
- Aufeinander abgestimmte Paare in den richtigen Steckplätzen bieten Dual-Channel-Leistung.
- ECC und gepufferter Speicher sind für Server und Workstations gedacht.
- Überprüfen Sie das Ergebnis mit dem Task-Manager oder `Get-CimInstance Win32_PhysicalMemory` und testen Sie anschließend.
