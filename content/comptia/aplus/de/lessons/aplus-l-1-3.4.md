---
id: aplus-l-1-3.4
exam: aplus
lang: de
title: "Motherboards, CPUs und Erweiterungskarten: Auswahl und Einbau"
summary: "Wie Motherboard-Formfaktoren, Sockel, Chipsätze und Erweiterungssteckplätze zusammenspielen, wie Sie eine CPU samt Kühlung einbauen, wie Sie Erweiterungskarten ergänzen und welche Firmware-Einstellungen (UEFI, Secure Boot, TPM, Virtualisierung) Sie als Technikerin oder Techniker konfigurieren."
---

## Szenario

Ein Designstudio möchte zwei ältere Desktop-PCs für ein 3D-Rendering-Projekt neu aufbauen. Geplant sind jeweils ein neues Motherboard, eine neue CPU, ein Kühler und eine Grafikkarte in den vorhandenen Gehäusen, wobei Netzteil und Laufwerke weiterverwendet werden sollen. Beim ersten Teststart meldet das Windows-11-Setup, dass der PC die Anforderungen nicht erfüllt, und die Virtualisierungssoftware zeigt an, dass Hardware-Virtualisierung deaktiviert ist. Sie müssen prüfen, ob die Komponenten zusammenpassen, sie korrekt einbauen und die richtigen Firmware-Optionen einstellen.

## Was Sie wissen müssen

### Motherboard-Formfaktoren

| Formfaktor | Abmessungen | Typischer Einsatz |
|---|---|---|
| ATX | 305 x 244 mm | Große Desktops, die meisten Erweiterungssteckplätze |
| microATX (mATX) | Bis 244 x 244 mm | Kleinere Desktops, weniger Steckplätze |
| Mini-ITX | 170 x 170 mm | Small-Form-Factor-PCs, ein Erweiterungssteckplatz |

Das Gehäuse muss den Formfaktor des Boards unterstützen (Position der Abstandshalter und I/O-Blende). Ein ATX-Board passt nicht in ein Mini-ITX-Gehäuse.

### Sockel, CPUs und Chipsätze

Der **CPU-Sockel** muss zum Prozessor passen. Intel verwendet **LGA**-Sockel (Pins im Sockel); aktuelle AMD-Desktop-CPUs nutzen ebenfalls LGA (AM5), während ältere AMD-CPUs **PGA** (Pins an der CPU) nutzten. Der **Chipsatz** bestimmt Ausstattungsmerkmale wie die Anzahl der USB-Ports, PCIe-Lanes und Übertaktungsunterstützung. Prüfen Sie die CPU-Kompatibilitätsliste des Motherboards; für neuere CPUs kann ein BIOS-Update nötig sein.

Wichtige CPU-Merkmale:
- **Kerne und Threads**: Mehr Kerne helfen beim Multitasking und Rendering. **Simultaneous Multithreading** (Hyper-Threading bei Intel) führt zwei Threads pro Kern aus.
- **Taktrate** und **Cache**.
- **Virtualisierungsunterstützung**: Intel VT-x, AMD-V (SVM). Muss für Hypervisoren in der Firmware aktiviert sein.
- **Integrierte Grafik**: Einige CPUs enthalten eine GPU.
- **Architektur**: **x86-64** bei den meisten PCs; **ARM** in Smartphones, Tablets, vielen Laptops und Apple-Silicon-Macs.

### Erweiterungssteckplätze und -karten

**PCI-Express (PCIe)**-Steckplätze gibt es in den Längen x1, x4, x8 und x16; Grafikkarten nutzen x16. PCIe-Generationen (3.0, 4.0, 5.0) verdoppeln jeweils die Bandbreite und sind abwärtskompatibel. Typische Karten sind Grafik- (GPU), Netzwerk- (10 GbE, WLAN), Speichercontroller-, Capture-, Soundkarten und NVMe-Adapter. Leistungsstarke GPUs benötigen zusätzliche **PCIe-Stromanschlüsse** vom Netzteil (6-Pin, 8-Pin oder 12V-2x6).

### Kühlung

CPUs benötigen einen **Kühlkörper** mit **Lüfter** oder eine **Flüssigkeitskühlung** (Pumpe, Radiator, Lüfter). Eine dünne Schicht **Wärmeleitpaste** schließt mikroskopische Lücken zwischen CPU und Kühler; bei vielen Kühlern ist sie bereits ab Werk aufgetragen. Gehäuselüfter führen Luft von vorn nach hinten und von unten nach oben. Unzureichende Kühlung führt zu **thermischer Drosselung (Thermal Throttling)** und Notabschaltungen.

### Firmware: BIOS und UEFI

**UEFI** hat das klassische BIOS abgelöst. Einstellungen, die Technikerinnen und Techniker vornehmen:

- **Boot-Reihenfolge** und **Boot-Modus** (UEFI statt Legacy/CSM).
- **Secure Boot**: Es werden nur vertrauenswürdige, signierte Bootloader gestartet.
- **TPM** (Trusted Platform Module): ein Sicherheitschip, der häufig als Firmware-TPM in der CPU integriert ist (Intel PTT, AMD fTPM). Windows 11 verlangt TPM 2.0 sowie UEFI mit Secure-Boot-Fähigkeit.
- **Virtualisierung**: VT-x/AMD-V und IOMMU (VT-d/AMD-Vi).
- **Firmware-Passwörter**, Lüfterkurven, XMP/EXPO-Speicherprofile und **USB-Berechtigungen**.
- **Firmware-Updates**: nur bei stabiler Stromversorgung und mit exakt der für das Board bestimmten Datei durchführen.

### Weitere Bestandteile des Motherboards

- **Header** für Frontpanel-Taster und -LEDs, USB, Audio und Lüfter.
- **CMOS-Batterie** (CR2032) hält die Echtzeituhr und einige Einstellungen aufrecht. Eine leere Batterie führt zu falscher Uhrzeit und verlorenen Einstellungen.
- **Stromanschlüsse**: 24-Pin-ATX-Hauptstromanschluss und 4+4- oder 8-Pin-CPU-Stromversorgung.

## So funktioniert es in der Praxis

Bauschritte für jeden Studio-PC:

```text
1. Confirm compatibility: case supports ATX; PSU wattage covers CPU + GPU; PSU has the GPU power cables
2. ESD strap, board on its antistatic bag
3. Install CPU: lift socket lever, align triangle marker, lower gently, close lever
4. Install memory and M.2 SSD on the board before mounting it
5. Mount cooler (check paste), connect CPU fan to CPU_FAN header
6. Fit I/O shield and standoffs, mount board, connect 24-pin and 8-pin CPU power
7. Connect front-panel headers per the manual
8. Install GPU in the top x16 slot, connect PCIe power cables
9. First boot into firmware setup
```

Ändern Sie im UEFI-Setup:

```text
Boot mode:            UEFI (CSM disabled)
Secure Boot:          Enabled
TPM / PTT / fTPM:     Enabled
Intel VT-x / AMD SVM: Enabled
XMP/EXPO:             Profile 1 (after confirming stability)
```

Prüfen Sie das Ergebnis unter Windows mit `tpm.msc` (TPM-Status) und **Systeminformationen** (`msinfo32`), wo BIOS-Modus UEFI, Secure-Boot-Status Ein und Virtualisierungsunterstützung angezeigt werden. Der Reiter „Leistung“ im Task-Manager zeigt „Virtualisierung: Aktiviert“.

### Eine GPU auswählen und die Stromversorgung prüfen

Rendering- und KI-Arbeitslasten profitieren von einer dedizierten GPU mit ausreichend **Videospeicher (VRAM)**. Prüfen Sie vor der Bestellung die Länge der Karte im Vergleich zum Gehäuse, ihre Bauhöhe in Steckplätzen (viele belegen zwei oder drei Slots) und die vom Hersteller empfohlene Netzteilleistung. Addieren Sie die Leistungsaufnahme von CPU und GPU sowie rund 100 W für das übrige System und planen Sie 20 bis 30 Prozent Reserve ein. Falls das vorhandene Netzteil nicht ausreicht oder nicht über die passenden Stecker verfügt, tauschen Sie es aus, statt Adapter zu verwenden.

### Nach dem Zusammenbau

Installieren Sie die Chipsatz-, Grafik- und Netzwerktreiber der Motherboard- und GPU-Hersteller und führen Sie anschließend Windows Update aus. Kontrollieren Sie die Temperaturen unter Last mit dem Herstellerprogramm oder einem Überwachungstool: Eine CPU, die innerhalb weniger Minuten ihr Temperaturlimit erreicht, deutet auf einen nicht richtig sitzenden Kühler oder einen am falschen Header angeschlossenen Lüfter hin. Erfassen Sie BIOS-Version, Komponenten und Seriennummern im Inventarsystem und speichern Sie ein Foto der Kabelführung für die nächste Technikerin oder den nächsten Techniker, die das Gehäuse öffnen.

## Häufige Fehler

- **CPU und Sockel passen nicht zusammen**, oder ein Board benötigt vorab ein BIOS-Update zur Unterstützung der neuen CPU.
- **Verbogene Sockel-Pins.** Gehen Sie mit LGA-Sockeln vorsichtig um und lassen Sie die Schutzkappe bis zum Einbau aufgesetzt.
- **Den 8-Pin-CPU-Stromanschluss vergessen.** Das Board führt keinen POST durch.
- **Zu viel oder gar keine Wärmeleitpaste.** Beides führt zu Überhitzung.
- **Legacy/CSM-Modus aktiviert lassen.** Secure Boot und Windows-11-Prüfungen schlagen fehl.
- **Virtualisierung in der Firmware deaktiviert lassen.** Hypervisoren melden fehlende Hardwareunterstützung.

## Prüfungsschwerpunkt

- Motherboard-Formfaktoren, Sockel, Chipsätze, Steckplätze und Anschlüsse identifizieren.
- Eine CPU nach Sockel, Kernen, Architektur (x86-64 oder ARM) und Virtualisierungsunterstützung auswählen.
- Erweiterungskarten einbauen und Stromanforderungen bestätigen.
- Firmware konfigurieren: Boot-Optionen, UEFI, Secure Boot, TPM, Virtualisierung, Passwörter und Updates.
- Kühlungsoptionen und die Rolle der Wärmeleitpaste erklären.

## Zusammenfassung

- Der Formfaktor des Boards muss zum Gehäuse passen; der Sockel muss zur CPU passen.
- PCIe-Steckplätze sind abwärtskompatibel; GPUs benötigen oft zusätzliche Stromversorgung.
- Korrekte Kühlung mit passender Wärmeleitpaste verhindert Drosselung.
- UEFI-Einstellungen steuern Secure Boot, TPM und Virtualisierung, die alle für Windows 11 und Hypervisoren nötig sind.
- Prüfen Sie das System mit `msinfo32`, `tpm.msc` und dem Task-Manager.
