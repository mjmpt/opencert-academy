---
id: aplus-l-1-5.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-5.3]
lang: de
title: "Fehlerbehebung bei Speicherlaufwerken und RAID-Arrays"
summary: "Wie Sie fehlende Laufwerke, Boot-Gerätefehler, langsame oder laute Laufwerke, S.M.A.R.T.-Warnungen, Datenverlust und herabgestufte RAID-Arrays diagnostizieren und sicher wiederherstellen."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/chkdsk
    title: "chkdsk (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["chkdsk"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/storage-spaces/overview
    title: "Storage Spaces overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["storage spaces"]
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
Der Desktop-PC eines Architekten zeigt nach einem Stromausfall am Wochenende „No bootable device found“. Das Büro-NAS sendet per E-Mail die Warnung, dass sein RAID-5-Array „degraded“ (herabgestuft) ist. Und ein Benutzer klagt, sein Laptop sei sehr langsam geworden, mit 100 Prozent Datenträgerauslastung im Task-Manager und einem leisen Klickgeräusch. Speicherfehler bergen das Risiko eines Datenverlusts; daher ist die Reihenfolge Ihrer Maßnahmen genauso wichtig wie die eigentliche Behebung.
:::

## Was Sie wissen müssen

### Zuerst die Daten schützen

Bevor Sie Reparaturwerkzeuge auf einem Laufwerk ausführen, das die einzige Kopie wichtiger Daten enthält, prüfen Sie die Sicherungen. Ein ausfallendes Laufwerk kann bei starker Reparaturaktivität vollständig versagen. Gibt es keine Sicherung und fällt das Laufwerk aus, kopieren Sie zuerst die wichtigsten Daten oder brechen Sie ab und senden Sie es an einen Datenrettungsdienst.

### Häufige Symptome

| Symptom | Wahrscheinliche Ursachen |
|---|---|
| „No bootable device“ / „Operating system not found“ | Falsche Startreihenfolge, getrenntes oder defektes Laufwerk, beschädigter Bootloader, falscher BIOS-Modus (UEFI vs. Legacy) |
| Laufwerk wird in der Firmware nicht erkannt | Loses Daten- oder Stromkabel, defektes Laufwerk, deaktivierter Port, M.2-Steckplatz teilt Lanes mit SATA-Ports |
| Laufwerk in der Firmware sichtbar, nicht aber in Windows | Nicht initialisiert oder keine Partition, kein Laufwerksbuchstabe, fehlender Speichertreiber (RAID/NVMe) |
| Klick- oder Schleifgeräusch (HDD) | Mechanischer Defekt: sofort sichern |
| Langsame Leistung, 100 Prozent Datenträgerauslastung | Ausfallendes Laufwerk, fast volles Laufwerk, zu wenig RAM mit starkem Paging, Schadsoftware |
| S.M.A.R.T.-Warnung | Laufwerk meldet bevorstehenden Ausfall: bald ersetzen |
| Lese-/Schreibfehler, beschädigte Dateien | Defekte Sektoren, Dateisystemschaden, defektes Kabel |
| Stark verlängerte Lese-/Schreibzeiten | Ausfallende HDD oder überhitzende SSD mit Drosselung |

### S.M.A.R.T.

Laufwerke erfassen **S.M.A.R.T.**-Attribute wie neu zugewiesene Sektoren, schwebende Sektoren, Fehlerzähler, Temperatur und bei SSDs den Abnutzungsgrad (Wear Level). Firmware oder Werkzeuge warnen, wenn Schwellenwerte überschritten werden. Eine Warnung bedeutet, dass Sie jetzt den Austausch einplanen sollten. Unter Windows zeigt `Get-PhysicalDisk` einen grundlegenden Integritätsstatus; Herstellertools liefern Details.

### Dateisystemreparatur

**chkdsk** prüft und repariert NTFS-Dateisysteme. `chkdsk C: /f` behebt Fehler (erfordert exklusiven Zugriff und läuft beim Systemlaufwerk daher beim nächsten Neustart); `/r` sucht zusätzlich nach defekten Sektoren und stellt lesbare Daten wieder her, was deutlich länger dauert. Vermeiden Sie `/r` auf einem mechanisch offensichtlich ausfallenden Laufwerk; kopieren Sie Daten zuerst herunter.

### Startprobleme

Wird das Laufwerk erkannt, Windows startet aber nicht, nutzen Sie die **Windows-Wiederherstellungsumgebung (Windows Recovery Environment, WinRE)** von einem Installationsmedium: **Starthilfe (Startup Repair)** oder die Eingabeaufforderung mit `bootrec` und `bcdboot`, um Startdateien neu zu erstellen. Prüfen Sie, ob der Bootmodus in der Firmware (UEFI) zur Einrichtung des Datenträgers (GPT) passt.

### RAID-Ausfälle

- Ein **herabgestuftes (degraded)** Array hat ein Laufwerk (oder zwei bei RAID 6) verloren und funktioniert noch, allerdings ohne volle Redundanz.
- Ein **ausgefallenes (failed)** Array hat mehr Laufwerke verloren, als es verkraften kann; die Daten sind nicht verfügbar.
- Das **Wiederherstellen (Rebuilding)** schreibt Daten oder Parität auf ein Ersatzlaufwerk. Rebuilds dauern lange und belasten die verbleibenden Laufwerke.

Vorgehen: Identifizieren Sie das ausgefallene Laufwerk (Controller-Software, NAS-Dashboard, Laufwerks-LEDs), bestätigen Sie Sicherungen, ersetzen Sie es durch ein kompatibles Laufwerk, lassen Sie den Rebuild durchlaufen und überwachen Sie ihn. Halten Sie für wichtige Arrays ein Ersatzlaufwerk bereit.

### Umgang mit dem alten Laufwerk

Defekte oder ersetzte Laufwerke können noch lesbare Daten enthalten. Werfen Sie sie nicht in eine Schublade oder in den Müll. Notieren Sie die Seriennummer, bewahren Sie das Laufwerk bis zur Entsorgung an einem verschlossenen Ort auf und vernichten oder bereinigen Sie es gemäß der Richtlinie zur Datenvernichtung: sicher löschen, wenn das Laufwerk noch funktioniert und die Richtlinie eine Wiederverwendung erlaubt, oder physisch zerstören (Schreddern, Bohren, Entmagnetisieren bei HDDs) und ein Vernichtungszertifikat des Entsorgers aufbewahren. Prüfen Sie bei Leasing- oder Garantielaufwerken, die zurückgesendet werden müssen, ob der Hersteller eine Option „Keep Your Drive“ anbietet, mit der Sie defekte Laufwerke mit sensiblen Daten behalten dürfen.

## So funktioniert es in der Praxis

**Desktop-PC: „No bootable device“.**

```text
1. Firmware aufrufen: Wird die SSD aufgeführt? -> ja, aber die Startreihenfolge zeigt USB zuerst und
   der Bootmodus wechselte nach dem Zurücksetzen durch den Stromausfall auf Legacy (CMOS-Batterie schwach)
2. Bootmodus auf UEFI und SSD an erste Stelle setzen, speichern -> Windows startet
3. CMOS-Batterie ersetzen; Einstellungen im Ticket dokumentieren
```

**NAS: herabgestuftes RAID 5.**

```text
1. Dashboard: Laufwerk 3 Status „Failed“, Array „Degraded“
2. Bestätigen, dass die Sicherung der letzten Nacht abgeschlossen wurde
3. NAS-geeignetes Laufwerk mit identischer Kapazität bestellen; Laufwerk 3 per Hot-Swap tauschen
4. Rebuild startet: geschätzt 14 Stunden; schwere Jobs vermeiden; auf Fehler achten
5. S.M.A.R.T.-Werte der übrigen Laufwerke prüfen; Austausch planen, falls eines Warnungen zeigt
```

**Laptop: langsam und klickend.**

```text
PS> Get-PhysicalDisk | Select FriendlyName, MediaType, HealthStatus
FriendlyName   MediaType HealthStatus
ST1000LM035    HDD       Warning
```

Prüfen Sie vor weiteren Lesezugriffen, ob eine verifizierte Sicherung vorhanden ist. Enthält das Laufwerk die einzige Kopie wichtiger Daten, beenden Sie die Arbeit und wenden Sie sich an das Datenrettungsteam. Gibt es Schleifgeräusche, schalten Sie das Laufwerk aus. Vermeiden Sie wiederholte Starts und lange Scans wie `chkdsk /r` bei einem vermuteten mechanischen Defekt. Ersetzen Sie das Laufwerk nach der genehmigten Datenrettung, stellen Sie Betriebssystem und Dateien wieder her und prüfen Sie sie gemeinsam mit dem Benutzer.

Auf Linux-Systemen bestätigt `lsblk`, welche Datenträger und Partitionen der Kernel erkennt, und `dmesg` zeigt I/O-Fehler ausfallender Laufwerke.

### Optionen zur Datenrettung

Wurden Dateien gelöscht oder ging eine Partition auf einem gesunden Laufwerk verloren, kann Wiederherstellungssoftware sie oft retten, solange nichts Neues auf den Speicherplatz geschrieben wurde. Verwenden Sie das Laufwerk nicht weiter und stellen Sie die Daten auf einem anderen Datenträger wieder her. Bei physisch defekten Laufwerken arbeiten professionelle Datenrettungsdienste in Reinräumen und sind teuer, was ein weiterer Grund für gute Sicherungen ist.

Prüfen Sie nach jeder Speicherreparatur, dass der Sicherungsauftrag für dieses System noch in derselben Nacht erfolgreich läuft. Ein ersetztes Laufwerk, ein neu aufgebautes Array oder ein neu installiertes Betriebssystem kann den Sicherungsagenten unbemerkt beeinträchtigen oder die geschützten Pfade verändern, und der nächste Ausfall ist der falsche Zeitpunkt, um das festzustellen.

### Speichernachweise im Zusammenhang lesen

Die verschiedenen Werkzeuge beantworten unterschiedliche Fragen. Die Firmware-Erkennung zeigt, ob das Gerät vor dem Laden des Betriebssystems sichtbar ist. Die Datenträgerverwaltung oder `Get-PhysicalDisk` zeigt, was Windows nach dem Start erkennt. `lsblk` listet Blockgeräte und Partitionen unter Linux auf; Kernelmeldungen können I/O-Fehler sichtbar machen. Keines dieser Werkzeuge bestätigt allein, dass die Dateien des Benutzers intakt sind oder eine Sicherung wiederhergestellt werden kann. Formulieren Sie die Frage genau: Fehlt der Datenträger, ist er ohne nutzbares Volume vorhanden, wird er erkannt, ist aber nicht gesund, oder ist er gesund und lediglich die Startkonfiguration falsch?

:::predict Auf dem Laptop klickt eine HDD und der Integritätsstatus lautet `Warning`. Was ist der sicherere erste Schritt: `chkdsk /r` ausführen oder lesbare Benutzerdaten schützen und den Laufwerktausch planen?
Schützen Sie die lesbaren Daten und planen Sie den Austausch. Geräusch und Warnung zusammen sprechen für einen wahrscheinlich ausfallenden Datenträger. Ein Reparaturscan kann zusätzliche Lesezugriffe auf einer mechanisch ausfallenden Platte verursachen und ersetzt keine Sicherung. Prüfen Sie nach Austausch und Wiederherstellung, ob der Benutzer die benötigten Dateien öffnen kann und die geplante Sicherung erfolgreich läuft.
:::

Prüfen Sie bei einem herabgestuften RAID-Array die Schachtidentität, bevor Sie ein Laufwerk anfassen. Gleichen Sie die Anzeige der Verwaltungssoftware mit der physischen LED und, falls vorhanden, der Seriennummer ab. Wird das falsche Laufwerk entfernt, kann das Array seine Fehlertoleranz überschreiten. Bestätigen Sie eine aktuelle Sicherung, ersetzen Sie nur das eindeutig identifizierte ausgefallene Mitglied und überwachen Sie den Rebuild bis zum Abschluss. Eine Zeitschätzung belegt keinen Abschluss. Prüfen Sie, ob das Array wieder einen fehlerfreien Zustand meldet, bevor Sie den normalen Betrieb aufnehmen.

Notieren Sie im Ticket den geprüften Sicherungssatz samt Zeitpunkt, das betroffene Laufwerk oder den Schacht und den Zustand nach der Reparatur. RAID kann einen Dienst nach dem Ausfall eines Mitglieds verfügbar halten, bewahrt aber keine frühere Version nach versehentlichem Löschen oder einem Ransomware-Angriff. Für eine Sicherung ist ein separater, bekannter Wiederherstellungspfad erforderlich.

:::warning Häufige Fehler
- **Reparaturwerkzeuge vor der Datensicherung ausführen.** Reparaturen können einem angeschlagenen Laufwerk den Rest geben.
- **Ein RAID-Laufwerk durch ein kleineres oder inkompatibles Modell ersetzen.** Der Rebuild schlägt fehl.
- **Das falsche Laufwerk aus einem herabgestuften Array ziehen.** Das kann aus „herabgestuft“ einen Totalausfall machen. Prüfen Sie Schachtnummern und LEDs.
- **S.M.A.R.T.-Warnungen ignorieren.** Sie sind ein frühes Warnsignal für einen Ausfall.
- **Annehmen, RAID schütze vor Löschung oder Ransomware.** Das tut es nicht.
:::

:::exam-lens Prüfungsschwerpunkt
- Diagnostizieren Sie Boot-Gerätefehler, fehlende Laufwerke, Geräusche, langsame Leistung und S.M.A.R.T.-Warnungen.
- Setzen Sie `chkdsk`, Wiederherstellungswerkzeuge und Firmware-Einstellungen angemessen ein.
- Erkennen Sie herabgestufte und ausgefallene RAID-Zustände und tauschen Sie ein defektes Laufwerk sicher aus.
- Schützen Sie Daten vor Reparaturversuchen.
:::

## Zusammenfassung

- Zuerst sichern, danach reparieren.
- Prüfen Sie bei Startfehlern die Erkennung in der Firmware, die Startreihenfolge und den Bootmodus.
- S.M.A.R.T.-Warnungen und Klickgeräusche bedeuten einen baldigen Austausch.
- Herabgestufte Arrays erfordern einen zügigen, sorgfältigen Austausch und Rebuild.
- RAID bietet Redundanz, ersetzt aber keine Datensicherung.
