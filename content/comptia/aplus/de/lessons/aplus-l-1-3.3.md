---
id: aplus-l-1-3.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-3.3]
lang: de
title: "Speichergeräte: HDD, SSD, NVMe, RAID und Wechselmedien"
summary: "Wie Sie Festplatten, SATA- und NVMe-Solid-State-Laufwerke sowie Wechselspeicher auswählen und einbauen, wie RAID-Level Kapazität gegen Redundanz abwägen und wie Sie ein neues Laufwerk unter Windows vorbereiten."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
    title: "Storage Spaces overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["storage spaces"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/diskpart
    title: "diskpart (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["diskpart"]
  - url: https://www.man7.org/linux/man-pages/man8/lsblk.8.html
    title: "lsblk(8) Linux manual page"
    checked: 2026-11-24
    expect: ["lsblk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein kleines Ingenieurbüro hat drei Speicheranfragen. Eine CAD-Workstation startet nur langsam von einer 2-TB-Festplatte. Der Büro-Dateiserver benötigt mehr Speicherplatz und soll den Ausfall eines einzelnen Laufwerks überstehen. Und ein Projektleiter möchte ein externes Laufwerk, um Projektarchive zu einem Kundenstandort mitzunehmen. Sie müssen die richtigen Laufwerkstypen auswählen, über ein RAID-Level entscheiden sowie die Laufwerke einbauen und vorbereiten.
:::

## Was Sie wissen müssen

### Festplatten (HDD)

**HDDs** speichern Daten auf rotierenden Magnetscheiben, die von beweglichen Schreib-Lese-Köpfen ausgelesen werden. Die Drehzahl wird in **U/min (RPM)** angegeben: 5.400 U/min (Laptops, geringer Stromverbrauch), 7.200 U/min (Desktops), 10.000 und 15.000 U/min (ältere Enterprise-Laufwerke). Übliche Formfaktoren sind **3,5 Zoll** (Desktops, Server, NAS) und **2,5 Zoll** (Laptops). HDDs bieten die niedrigsten Kosten pro Terabyte und eignen sich für Massenspeicher und Backups, sind aber langsamer und stoßempfindlicher als SSDs.

### Solid-State-Laufwerke (SSD)

**SSDs** verwenden Flash-Speicher ohne bewegliche Teile: Sie sind schneller, leiser und stoßfester.

- **SATA-SSDs** nutzen die SATA-Schnittstelle (bis etwa 600 MB/s) im 2,5-Zoll- oder M.2-Format.
- **NVMe-SSDs** nutzen PCIe-Lanes und das NVMe-Protokoll für deutlich höhere Geschwindigkeiten (mehrere GB/s). Sie erscheinen meist als **M.2**, gelegentlich als Erweiterungskarte oder im U.2-Format in Servern.

**M.2** ist ein Formfaktor, kein Protokoll. Ein M.2-Steckplatz kann NVMe, SATA oder beides unterstützen; Kerben (**M-Key**, **B+M-Key**) und Längencodes (2242, 2260, 2280) müssen zum Steckplatz passen. **mSATA** ist ein älterer kompakter Formfaktor für SATA-SSDs.

### RAID

**RAID** (Redundant Array of Independent Disks) fasst mehrere Laufwerke für höhere Leistung, Redundanz oder beides zusammen.

| Level | Mindestanzahl Laufwerke | Nutzbare Kapazität | Übersteht | Hinweise |
|---|---|---|---|---|
| RAID 0 (Striping) | 2 | 100 % | Keine Ausfälle | Schnell, keine Redundanz |
| RAID 1 (Spiegelung) | 2 | 50 % | 1 Ausfall | Einfach, gut für Betriebssystemlaufwerke |
| RAID 5 (Striping mit Parität) | 3 | (n-1) Laufwerke | 1 Ausfall | Guter Kompromiss; langsame Rebuilds bei großen Laufwerken |
| RAID 6 (doppelte Parität) | 4 | (n-2) Laufwerke | 2 Ausfälle | Sicherer für große Arrays |
| RAID 10 (Spiegel + Stripe) | 4 | 50 % | 1 pro Spiegelpaar | Schnell und redundant, teuer |

RAID ist kein Backup. Es schützt vor dem Ausfall eines Laufwerks, nicht aber vor versehentlichem Löschen, Ransomware oder Feuer. RAID kann als **Hardware-RAID** (eigener Controller), **Software-RAID** (Betriebssystemfunktionen wie Windows Speicherplätze oder Linux mdadm) oder integriert in ein NAS umgesetzt sein.

### Wechselmedien

- **USB-Sticks** sowie **externe SSDs oder HDDs** über USB oder Thunderbolt.
- **Speicherkarten**: SD, microSD, CFexpress, genutzt in Kameras und Smartphones.
- **Optische Datenträger** (CD, DVD, Blu-ray): heute selten, aber noch für manche Archive und ältere Installationen im Einsatz.

Wählen Sie für einen Kundenbesuch mit sensiblen Archiven eine verschlüsselte externe SSD (Hardwareverschlüsselung oder BitLocker To Go).

## So funktioniert es in der Praxis

**CAD-Workstation.** Bauen Sie eine 1-TB-NVMe-SSD in den freien M.2-2280-Steckplatz ein (prüfen Sie, ob das Board NVMe in diesem Steckplatz unterstützt). Klonen Sie die HDD oder installieren Sie Windows neu auf der SSD und behalten Sie die HDD als Datenlaufwerk. Setzen Sie die SSD in der Firmware-Bootreihenfolge an die erste Stelle.

**Dateiserver.** Vier 8-TB-Laufwerke im RAID 6 bieten 16 TB nutzbare Kapazität und überstehen zwei Ausfälle; RAID 5 würde 24 TB liefern, verkraftet aber nur einen Ausfall, und der Rebuild eines 8-TB-Laufwerks dauert lange, während das Array gefährdet ist. Wählen Sie RAID 6 und halten Sie Backups an einem anderen Ort vor.

**Ein neues Datenlaufwerk unter Windows vorbereiten.** Das grafische Werkzeug heißt **Datenträgerverwaltung** (`diskmgmt.msc`): als **GPT** initialisieren, ein Volume erstellen, mit NTFS formatieren, einen Laufwerksbuchstaben zuweisen. Dieselben Schritte mit diskpart:

```text
C:\> diskpart
DISKPART> list disk
DISKPART> select disk 2
DISKPART> convert gpt
DISKPART> create partition primary
DISKPART> format fs=ntfs quick label=Data
DISKPART> assign letter=D
```

Achten Sie sehr genau darauf, den richtigen Datenträger auszuwählen; `clean` und `format` zerstören vorhandene Daten.

Unter Linux listet `lsblk` Blockgeräte auf, damit Sie das neue Laufwerk vor dem Partitionieren eindeutig bestätigen können:

```text
$ lsblk
NAME        SIZE TYPE MOUNTPOINT
nvme0n1     1.8T disk
|-nvme0n1p1 512M part /boot/efi
`-nvme0n1p2 1.8T part /
sda         7.3T disk
```

### Diagnose vor dem Austausch eines Laufwerks

Nutzen Sie die zum Symptom passenden Hinweise, statt jede Verlangsamung oder fehlende Datei als Laufwerksausfall zu behandeln. Erfassen Sie bei der CAD-Workstation Modell, Schnittstelle, Zustandsbericht und aktuelle Ereignisse des Startlaufwerks. Hohe Auslastung einer HDD spricht für ein SSD-Upgrade. Zunehmende neu zugewiesene Sektoren oder zeitweiliges Verschwinden bedeuten: Daten schützen und Austausch planen. Ein Klon eines ausfallenden Laufwerks darf nicht die einzige Kopie sein.

Prüfen Sie beim Dateiserver zuerst den Array-Zustand in der Verwaltung und vergleichen Sie ihn mit den erfassten Seriennummern. „Degraded“ bedeutet, dass die Redundanz bereits beansprucht ist. Bestätigen Sie vor dem Ausbau das ausgefallene Mitglied und die Kompatibilität des Ersatzlaufwerks. Prüfen Sie, ob ein Backup lesbar ist. Ein gesundes RAID belegt nicht, dass ein Backup verfügbar ist. Überwachen Sie Rebuild und Warnmeldungen. Ein verfügbarer Share beweist keinen abgeschlossenen Rebuild.

Vergleichen Sie vor der Initialisierung eines Windows-Datenlaufwerks die Größe aus `list disk` mit Etikett und Ticket, da sich Datenträgernummern ändern können. Wird ein vorhandenes Volume erwartet, halten Sie an und prüfen Sie es: Initialisierung und Formatierung verändern Datenträgerstrukturen. Bestätigen Sie danach in der Datenträgerverwaltung Bezeichnung, Kapazität, Buchstaben und Dateisystem und erstellen sowie öffnen Sie eine kleine Testdatei.

:::predict Der Serveralarm zeigt `Array state: Degraded`, Schacht 3 ist als ausgefallen markiert und der letzte Backupauftrag war erfolgreich, wurde aber noch nicht auf Wiederherstellung getestet. Was muss der Techniker vor dem Ausbau prüfen?
Ordnen Sie Schacht 3 dem erfassten Laufwerk zu und bestätigen Sie das unterstützte Austauschverfahren des Arrays sowie die Wiederherstellbarkeit des Backups. Ein erfolgreicher Auftragsstatus beweist keine Wiederherstellbarkeit. Dokumentieren Sie den aktuellen Systemzustand und entfernen Sie kein anderes Mitglied allein aufgrund der Datenträgerreihenfolge.
:::

### Partitionsstile und Dateisysteme

Neue Laufwerke müssen mit einem Partitionsstil **initialisiert** werden. **GPT** (GUID Partition Table) ist der moderne Standard, unterstützt Laufwerke größer als 2 TB sowie zahlreiche Partitionen und ist erforderlich, um Windows im UEFI-Modus zu starten. **MBR** (Master Boot Record) ist der ältere Stil und auf 2 TB sowie vier primäre Partitionen begrenzt. Die Wahl des Dateisystems hängt vom Betriebssystem und Einsatzzweck ab: **NTFS** für interne Windows-Laufwerke (Berechtigungen, Verschlüsselung, große Dateien), **exFAT** für Wechsellaufwerke, die zwischen Windows und macOS ausgetauscht werden, **FAT32** für kleine oder sehr alte Geräte (4-GB-Dateigrößenlimit), **ext4** oder **XFS** unter Linux und **APFS** unter macOS.

### Laufwerksgesundheit prüfen

Prüfen Sie vor der Weiterverwendung oder Inbetriebnahme eines Laufwerks dessen Zustand. Laufwerke liefern **S.M.A.R.T.**-Daten (Self-Monitoring, Analysis and Reporting Technology) wie neu zugewiesene Sektoren, Abnutzungsgrad bei SSDs und Betriebsstunden. Windows zeigt den Grundstatus über `Get-PhysicalDisk | Select FriendlyName, HealthStatus, MediaType` an, und Hersteller-Tools liefern weitere Details. Ein Laufwerk mit steigenden neu zugewiesenen Sektoren oder einem niedrigen SSD-Restlebensdauerwert sollte vor einem Ausfall ersetzt werden. Richten Sie beim Dateiserver Benachrichtigungen ein, damit ein ausgefallenes oder herabgestuftes Array eine E-Mail sendet, denn ein Array mit einem defekten Laufwerk zeigt den Benutzern kein sichtbares Symptom, bis ein zweites Laufwerk ausfällt.

Erfassen Sie Laufwerksmodelle, Seriennummern und das RAID-Layout im Inventarsystem, damit ein ausgefallenes Laufwerk im Ernstfall schnell zugeordnet und ersetzt werden kann.

:::warning Häufige Fehler
- **Eine SATA-M.2-SSD in einen reinen NVMe-Steckplatz einbauen** (oder umgekehrt). Prüfen Sie das Handbuch.
- **RAID als Backup betrachten.** Löschungen und Ransomware übertragen sich sofort über das gesamte Array.
- **RAID 5 für große Laufwerke wählen**, ohne die Rebuild-Dauer und das Risiko zu berücksichtigen.
- **In diskpart den falschen Datenträger auswählen.** Prüfen Sie Größe und Nummer immer zuerst mit `list disk`.
- **MBR auf Laufwerken über 2 TB nutzen.** MBR kann die volle Kapazität nicht adressieren; nutzen Sie GPT.
- **Unverschlüsselte Kundendaten auf Wechsellaufwerken transportieren.** Setzen Sie Verschlüsselung ein.
:::

:::exam-lens Prüfungsschwerpunkt
- HDDs, SATA-SSDs und NVMe-SSDs vergleichen und passend zum Anwendungsfall auswählen.
- Formfaktoren erkennen: 2,5 Zoll, 3,5 Zoll, M.2 (Kerbe und Länge), mSATA.
- Ein RAID-Level (0, 1, 5, 6, 10) nach Kapazität und Ausfalltoleranz auswählen.
- Wechselmedien passend zur Aufgabe wählen und ein Laufwerk vorbereiten (initialisieren, partitionieren, formatieren).
:::

## Zusammenfassung

- HDDs sind günstig pro TB; SSDs sind schnell; NVMe ist die schnellste gängige Option.
- M.2 ist ein Formfaktor, der SATA oder NVMe unterstützen kann.
- RAID 1, 5, 6 und 10 bieten Redundanz; RAID 0 tut dies nicht; keines ersetzt Backups.
- Initialisieren Sie neue Datenträger als GPT und formatieren Sie sie mit dem passenden Dateisystem.
- Verschlüsseln Sie Wechsellaufwerke, die sensible Daten enthalten.
