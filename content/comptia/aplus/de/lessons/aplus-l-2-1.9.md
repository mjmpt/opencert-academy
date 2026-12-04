---
id: aplus-l-2-1.9
exam: aplus
lang: de
title: "Betriebssysteme installieren und aktualisieren"
summary: "So planen und führen Sie Betriebssysteminstallationen und Upgrades durch: Startmethoden, Neuinstallation im Vergleich zum In-Place-Upgrade, Image-Bereitstellung, Partitionierung, Wahl des Dateisystems, Treiber sowie Prüfungen davor und danach."
---

## Szenario

Eine Schule muss während der Ferien 40 Labor-PCs von Windows 10 auf Windows 11 umstellen. Zwölf PCs bestehen die Hardwareprüfung nicht, auf acht PCs befinden sich Lehrkraftdaten, die erhalten bleiben müssen, und die übrigen können vollständig gelöscht werden. Außerdem gibt es für die Robotik-AG einen neuen Linux-PC. Sie müssen PC für PC entscheiden, ob ein In-Place-Upgrade, eine Neuinstallation oder ein neues Image sinnvoll ist, wie das jeweilige Installationsmedium gestartet wird und was danach zu prüfen ist.

## Was Sie wissen müssen

### Vor der Installation

- **Hardwarekompatibilität**: Prüfen Sie die Anforderungen des Betriebssystems (für Windows 11: kompatible 64-Bit-CPU auf der Liste unterstützter Prozessoren, 4 GB RAM, 64 GB Speicherplatz, UEFI mit Secure Boot-Fähigkeit, TPM 2.0, kompatible Grafik). Die App **PC Health Check** oder ein Verwaltungstool zeigt die Gründe bei einer fehlgeschlagenen Prüfung an.
- **Anwendungs- und Treiberkompatibilität**: Stellen Sie sicher, dass benötigte Anwendungen und Treiber unter dem neuen Betriebssystem funktionieren.
- **Datensicherung**: Sichern Sie Benutzerdaten und erstellen Sie bei Upgrades nach Möglichkeit ein Abbild.
- **Lizenzierung** und **Aktivierung**.
- **Stromversorgung**: Schließen Sie Laptops an das Netzteil an; Upgrades können fehlschlagen, wenn der Akku leer läuft.

### Installationsarten

| Art | Was passiert | Wann einsetzen |
|---|---|---|
| In-Place-Upgrade | Installiert die neue Version über die alte und behält Apps, Einstellungen und Dateien | Unterstützte Hardware, zu erhaltende Daten, gleiche Architektur |
| Neuinstallation (Clean Install) | Löscht die Partition und installiert das System frisch | Neuanfang, Malware-Bereinigung, Architekturwechsel |
| Image-Bereitstellung | Spielt ein vorbereitetes Standard-Image auf | Viele identische PCs |
| Remote-Netzwerkinstallation | Startet über das Netzwerk (PXE) und installiert von einem Server | Schulungsräume und große Rollouts |
| Wiederherstellungspartition / Zurücksetzen | Installiert über das Wiederherstellungs-Image des Geräts oder „Diesen PC zurücksetzen“ neu | Rückkehr in einen bekannten, funktionierenden Zustand |
| Reparaturinstallation | In-Place-Neuinstallation derselben Version | Beschädigte Systemdateien beheben und Daten behalten |
| Zero-Touch / Provisioning | Das Gerät richtet sich bei der ersten Anmeldung über Cloud-Dienste selbst ein | Neue Unternehmensgeräte |

### Startmethoden

Installationsprogramme können von **USB-Sticks**, über das **Netzwerk (PXE)**, von **internen Wiederherstellungspartitionen**, **externen Laufwerken**, **optischen Medien** oder eingebundenen ISO-Dateien (für Upgrades direkt aus Windows heraus) gestartet werden. Ändern Sie die Startreihenfolge oder nutzen Sie das einmalige Boot-Menü (häufig F12, F11 oder Esc). Verwenden Sie den UEFI-Startmodus mit GPT-Datenträgern.

### Partitionierung und Dateisysteme

- **GPT** ist der moderne Partitionsstil und für den UEFI-Start erforderlich; **MBR** ist veraltet.
- Windows Setup erstellt die EFI-Systempartition, die Microsoft Reserved Partition, die Windows-Partition und eine Wiederherstellungspartition.
- Wählen Sie **NTFS** für Windows, **ext4** oder **XFS** für Linux und **APFS** für macOS.
- Lassen Sie Platz für Wiederherstellungspartitionen und löschen Sie diese nicht, sofern keine andere Wiederherstellungsmethode vorhanden ist.

### Treiber und Updates

Installieren Sie nach der Einrichtung Chipsatz-, Speicher-, Netzwerk- und Grafiktreiber (viele liefert Windows Update) und anschließend alle Betriebssystem-Updates. Integrieren Sie bei der Image-Bereitstellung die Treiber in das Image oder nutzen Sie Treiberpakete des Herstellers. **DISM** wartet Windows-Images und fügt Treiber sowie Updates offline hinzu.

### Überlegungen zu Upgrades

- In-Place-Upgrades behalten Anwendungen bei, übernehmen aber auch bestehende Probleme.
- Architekturwechsel (von 32-Bit auf 64-Bit) erfordern eine Neuinstallation.
- Prüfen Sie den freien Speicherplatz: Funktionsupgrades benötigen mehrere Dutzend Gigabyte freien Platz.
- Rollback: Nach einem Upgrade behält Windows die vorherige Version für eine begrenzte Zeit bei.

### Image-Vorbereitung

Ein Standard-Image wird auf einem Referenz-PC oder einer VM erstellt: Installieren Sie das Betriebssystem, Updates, Standardanwendungen und Einstellungen, **verallgemeinern** Sie das System anschließend mit **Sysprep** (`sysprep /generalize /oobe /shutdown`), wodurch maschinenspezifische Daten wie die Sicherheits-ID (SID) des Computers entfernt werden, und erfassen Sie es in einer WIM-Datei. Jeder bereitgestellte PC erhält beim ersten Start eine eigene Identität. Halten Sie Images schlank und allgemein und verteilen Sie abteilungsspezifische Apps anschließend über das Verwaltungstool, sodass ein einziges Image für alle genügt und nicht bei jeder App-Änderung neu gebaut werden muss. Erstellen oder warten Sie das Image regelmäßig mit DISM, damit neue PCs nicht mit monatelangem Update-Rückstand starten.

## So funktioniert es in der Praxis

Plan für das Schullabor:

```text
12 PCs bestehen Hardwareprüfung nicht (kein TPM 2.0, alte CPU) -> auf unterstütztem OS bleiben,
                                                                   bis Ersatzbudget genehmigt ist;
                                                                   nach Supportende isolieren
 8 PCs mit Lehrkraftdaten -> Profile auf Dateiserver sichern, In-Place-Upgrade über
                             eingebundene ISO (setup.exe), Apps anschließend prüfen
20 Labor-PCs ohne Daten   -> PXE-Boot, Standard-Image für Windows 11 mit Apps und Treibern anwenden
Linux-PC der Robotik-AG   -> USB-Installer, UEFI-Modus, ext4, Updates aktivieren
```

Aktivieren Sie TPM und Secure Boot zuerst in der Firmware, wenn diese auf unterstützter Hardware lediglich abgeschaltet sind; viele „Fehler“ sind nur deaktivierte Einstellungen.

Führen Sie nach jeder Installation eine Checkliste durch:

```text
- Aktivierungsstatus: Einstellungen > System > Aktivierung
- Geräte-Manager: keine unbekannten Geräte
- Windows Update: vollständig gepatcht
- Domänenbeitritt / MDM-Registrierung; Richtlinien angewendet (gpresult /r)
- BitLocker aktiv; Wiederherstellungsschlüssel hinterlegt
- Benötigte Apps starten; Drucker und Netzlaufwerke verfügbar
- Benutzerdaten wiederherstellen und gemeinsam mit dem Benutzer testen
```

### Umgang mit fehlgeschlagenen Upgrades

Wenn ein Upgrade zurückgesetzt wird, protokolliert Windows die Ursache in den Setup-Protokollen (`C:\$WINDOWS.~BT\Sources\Panther`) und der Updateverlauf zeigt einen Fehlercode an. Häufige Ursachen sind inkompatible Treiber, Sicherheitssoftware, die das Setup blockiert, zu wenig freier Speicherplatz sowie angeschlossene externe Geräte während des Setups. Trennen Sie nicht benötigte Peripheriegeräte, deinstallieren oder aktualisieren Sie problematische Treiber, geben Sie Speicherplatz frei und versuchen Sie es erneut. Schlagen wiederholte Versuche fehl, sichern Sie die Daten und führen Sie eine Neuinstallation durch.

Führen Sie eine Übersicht darüber, welche PCs ein Upgrade erhalten haben, neu bespielt oder zurückgestellt wurden und warum, damit das Ersatzbudget und die verbleibende Arbeit nach den Ferien für die Schulleitung transparent sind.

Teilen Sie diese Liste der Schulleitung zusammen mit den geplanten Austauschterminen für jeden verbleibenden PC mit.

## Häufige Fehler

- **Backups vor einem Upgrade auslassen.** Die meisten Upgrades gelingen, aber nicht alle.
- **Im Legacy-BIOS-Modus installieren** auf UEFI-Hardware; Secure Boot und moderne Funktionen funktionieren dann nicht.
- **Die Wiederherstellungspartition löschen**, um Speicherplatz zu sparen.
- **Treiber im Image vergessen.** Besonders Netzwerktreiber, da der PC sonst keine Updates abrufen kann.
- **PCs, die die Anforderungen nicht erfüllen, per Umgehungslösung aktualisieren.** Sie erhalten unter Umständen keine Updates und werden nicht unterstützt.

## Prüfungsschwerpunkt

- Wählen Sie zwischen Neuinstallation, In-Place-Upgrade, Image-Bereitstellung, Netzwerkinstallation, Wiederherstellungspartition, Reparaturinstallation und Zero-Touch-Provisioning.
- Wählen Sie Startmethoden, Partitionsstile (GPT/MBR) und Dateisysteme aus.
- Prüfen Sie vor der Installation die Kompatibilität von Hardware, Anwendungen und Treibern sowie Datensicherungen und Lizenzierung.
- Führen Sie die Prüfungen nach der Installation durch.

## Zusammenfassung

- Prüfen Sie zuerst die Anforderungen und erstellen Sie eine Datensicherung.
- In-Place-Upgrades behalten Daten bei; Neuinstallationen beginnen frisch; Images skalieren.
- Starten Sie für modernes Windows im UEFI-Modus mit GPT.
- Installieren Sie Treiber und Updates und prüfen Sie anschließend Aktivierung, Richtlinien und Apps.
- Lesen Sie bei einem Upgrade-Rollback die Setup-Protokolle.
