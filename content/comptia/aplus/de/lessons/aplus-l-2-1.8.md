---
id: aplus-l-2-1.8
exam: aplus
lang: de
title: "Gängige Betriebssystemtypen und ihre Einsatzbereiche"
summary: "Wie sich Windows, macOS, Linux, ChromeOS, iOS, iPadOS und Android unterscheiden, welche Dateisysteme sie verwenden, was Hersteller-Lebenszyklen für den Support bedeuten und wie Sie Kompatibilität zwischen Plattformen sicherstellen."
---

## Szenario

Eine ehrenamtliche IT-Kraft übernimmt bei einer gemeinnützigen Organisation eine gemischte Infrastruktur: Windows-Desktops im Büro, zwei MacBooks für die ehrenamtliche Designarbeit, Chromebooks im Schulungsraum, einen Linux-Server für die Website sowie verschiedene iPhones und Android-Smartphones. Eine neue Mitarbeiterin fragt, warum ihr auf dem Mac formatierter USB-Stick kein 6 GB großes Video speichern kann, und der Vorstand möchte wissen, ob die alten Windows-10-PCs und ein Android-Tablet, das „keine Updates mehr bekommt“, ein Problem darstellen. Sie benötigen ein klares Bild jedes Betriebssystems, seiner Dateisysteme und seines Support-Lebenszyklus.

## Was Sie wissen müssen

### Desktop- und Laptop-Betriebssysteme

- **Windows**: das am weitesten verbreitete Desktop-Betriebssystem in Unternehmen. Breite Hardware- und Softwareunterstützung, Domänen- und Cloud-Verwaltung, Dateisystem NTFS.
- **macOS**: Apples Desktop-Betriebssystem, das ausschließlich auf Apple-Hardware läuft. Stark im Design- und Medienbereich. Verwendet **APFS**. Verwaltung per MDM.
- **Linux**: Open-Source-Kernel mit vielen **Distributionen** (Ubuntu, Debian, Fedora, Red Hat Enterprise Linux). Verbreitet auf Servern, Entwickler-Workstations und eingebetteten Geräten. Verwendet ext4, XFS oder Btrfs. Software stammt aus Paket-Repositories.
- **ChromeOS**: Googles schlankes, cloudzentriertes Betriebssystem für Chromebooks. Einfach zu verwalten, automatische Updates, führt Web- und Android-Apps sowie auf vielen Modellen Linux-Apps aus.

### Mobile Betriebssysteme

- **iOS** (iPhone) und **iPadOS** (iPad): Apples mobile Betriebssysteme, geschlossenes App-Ökosystem über den App Store, starke Standardverschlüsselung, Verwaltung per MDM.
- **Android**: Googles Open-Source-Mobilbetriebssystem, das von vielen Geräteherstellern genutzt wird. Wann Updates erscheinen, hängt vom Gerätehersteller ab. Dateibasierte Verschlüsselung auf modernen Geräten. Arbeitsprofile trennen geschäftliche und persönliche Apps.

### Dateisysteme

| Dateisystem | Genutzt von | Hinweise |
|---|---|---|
| NTFS | Windows | Berechtigungen, Verschlüsselung (EFS), Komprimierung, große Dateien |
| ReFS | Windows Server, Pro for Workstations | Ausfallsicheres Dateisystem für große Speicher |
| FAT32 | Wechselmedien, ältere Geräte | Maximale Dateigröße 4 GB; sehr weitreichend kompatibel |
| exFAT | Wechselmedien | Große Dateien; funktioniert unter Windows und macOS |
| APFS | macOS, iOS | Snapshots, Verschlüsselung, für SSDs optimiert |
| ext4 | Linux | Standard bei vielen Distributionen |
| XFS | Linux | Hohe Leistung; häufig auf Servern |

Der USB-Stick der Mitarbeiterin war mit FAT32 formatiert und kann daher keine Dateien ab 4 GB speichern. Eine Neuformatierung als **exFAT** löst das Problem und erhält die Lesbarkeit unter Windows und macOS (Inhalt vorher sichern).

### Lebenszyklen der Hersteller

Jede Betriebssystemversion besitzt einen Supportzeitraum. Nach dem **End of Life (EOL)** stellt der Hersteller keine Sicherheitsupdates mehr bereit. Der Betrieb von EOL-Systemen erhöht das Risiko und kann gegen Compliance-Vorgaben verstoßen. Prüfen Sie die Lebenszyklus-Seiten der Hersteller und planen Sie Upgrades oder Ersatzbeschaffungen vor dem EOL. Android-Geräte erhalten häufig keine Updates mehr, sobald der Supportzeitraum des Herstellers endet, selbst wenn neuere Android-Versionen existieren.

### Kompatibilitätsfragen

- Anwendungen werden für ein bestimmtes Betriebssystem entwickelt; plattformübergreifende Apps und Web-Apps verringern das Problem.
- Unterschiede bei Dateisystemen betreffen Wechselmedien und freigegebene Laufwerke.
- Verschiedene Betriebssysteme benötigen unterschiedliche Verwaltungswerkzeuge, wobei moderne MDM/UEM-Plattformen die meisten davon abdecken können.
- Benutzende, die zwischen Plattformen wechseln, benötigen Unterstützung bei Tastenkürzeln, Speicherorten und Einstellungen.

### Open Source und Lizenzierung

Linux und viele darauf laufende Werkzeuge sind **Open Source**: Der Quellcode ist öffentlich und die Lizenz erlaubt Nutzung, Untersuchung und Anpassung unter bestimmten Bedingungen. Gängige Lizenzen sind die GPL, die bei Weitergabe der Software eine Veröffentlichung der Änderungen verlangt, sowie permissive Lizenzen wie MIT und Apache, die eine freiere Nachnutzung erlauben. Open Source bedeutet nicht ohne Support: Unternehmen verkaufen Support-Abonnements für Enterprise-Distributionen. Closed-Source-Betriebssysteme (proprietär) wie Windows und macOS werden von ihren Herstellern über Endbenutzer-Lizenzverträge lizenziert. Bei der Wahl eines Betriebssystems für eine Kundschaft beeinflusst die Lizenz die Kosten, Supportoptionen und Änderungsrechte.

### Eine gemischte Umgebung betreuen

Standardisieren Sie in gemischten Umgebungen dort, wo es hilft: ein MDM/UEM-Tool für Windows, macOS, iOS und Android, ein Passwortmanager, ein auf jeder Plattform verfügbarer Cloud-Speicherdienst und ein einheitliches Dokumentationsformat. Halten Sie pro Plattform ein kurzes Merkblatt für Standardaufgaben wie Netzlaufwerke verbinden, WLAN einrichten und Einstellungen finden bereit.

## So funktioniert es in der Praxis

Betriebssysteminventar für die gemeinnützige Organisation aufbauen:

```text
Device              OS / version          Support status       Action
Office PCs (6)      Windows 10            End of support       Upgrade to 11 or replace (check TPM/CPU)
Design MacBooks (2) macOS (current)       Supported            Enroll in MDM, enable FileVault
Classroom (10)      ChromeOS              Check auto-update    Replace units past their update date
Web server          Ubuntu LTS            Supported            Keep apt updates; plan next LTS upgrade
Phones (mixed)      iOS / Android         Varies               Replace Android tablet without updates
```

Auf dem Linux-Server Updates einspielen:

```text
$ sudo apt update
$ sudo apt upgrade
```

Den USB-Stick unter Windows (nach vorheriger Sicherung) als exFAT formatieren:

```text
C:\> format E: /fs:exFAT /q /v:SHARED
```

### Ein Betriebssystem für einen Anwendungsfall wählen

| Bedarf | Typische Wahl | Begründung |
|---|---|---|
| Büro-PCs in einer Domäne | Windows Pro oder Enterprise | Verwaltung, Anwendungsunterstützung |
| Design- und Medienarbeit | macOS | Kreativsoftware, Hardware-Integration |
| Gemeinsamer Schulungsraum oder Kiosk | ChromeOS | Einfach, wartungsarm, Cloud-Anmeldung |
| Web- und Dateiserver | Linux | Stabil, Open Source, geringer Ressourcenbedarf |
| Smartphones für Außendienst | iOS oder Android mit MDM | Verwaltete Apps, Fernlöschung |

Berücksichtigen Sie bei Ihrer Empfehlung die benötigten Anwendungen, die vorhandenen Verwaltungstools, die Kenntnisse des Supportteams sowie die Gesamtkosten über die Lebensdauer des Geräts einschließlich Support und Ersatzbeschaffung bei Supportende.

## Häufige Fehler

- **FAT32 für große Dateien verwenden.** Die 4-GB-Grenze blockiert große Videos und Datenträgerabbilder.
- **EOL-Betriebssysteme ohne Plan weiterbetreiben.** Fehlende Sicherheitsupdates bedeuten steigendes Risiko.
- **Annehmen, dass Android-Updates bei allen Geräten direkt von Google kommen.** Der Gerätehersteller entscheidet.
- **App-Kompatibilität ignorieren**, wenn eine Person auf ein anderes Betriebssystem wechselt.
- **Ein Laufwerk formatieren, ohne es vorher zu sichern.**

## Prüfungsschwerpunkt

- Ordnen Sie Windows, macOS, Linux, ChromeOS, iOS, iPadOS und Android ihren typischen Einsatzbereichen zu.
- Kennen Sie die Dateisysteme NTFS, ReFS, FAT32, exFAT, APFS, ext4, XFS und ihre Grenzen.
- Erklären Sie Hersteller-Lebenszyklen, EOL und Einschränkungen bei Updates.
- Erkennen Sie Kompatibilitätsprobleme zwischen Betriebssystemen.

## Zusammenfassung

- Jedes Betriebssystem hat eine typische Rolle: Windows für Business-Desktops, Linux für Server, ChromeOS für einfache gemeinsam genutzte Geräte, iOS und Android für Mobilgeräte.
- exFAT ist die plattformübergreifende Wahl für große Dateien auf Wechselmedien.
- EOL bedeutet keine Sicherheitsupdates mehr; planen Sie rechtzeitig voraus.
- Der Zeitpunkt von Android-Updates hängt vom Gerätehersteller ab.
- Prüfen Sie Anwendungs- und Verwaltungskompatibilität, bevor Sie Plattformen mischen.
