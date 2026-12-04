---
id: aplus-l-2-2.5
exam: aplus
lang: de
title: "Windows-Sicherheitseinstellungen: Defender, Firewall, Konten, Berechtigungen und Verschlüsselung"
summary: "So konfigurieren Sie Windows Security (Defender Antivirus, Firewall), Benutzer und Gruppen, NTFS- und Freigabeberechtigungen, UAC, Als Administrator ausführen, BitLocker und EFS sowie Active Directory-Grundlagen für eine sichere Windows-Arbeitsstation."
---

## Szenario

Ein Audit der Windows-PCs einer kleinen Anwaltskanzlei ergab folgende Mängel: drei Benutzer mit lokalen Administratorrechten „um Drucker zu installieren“, deaktiviertes BitLocker auf zwei Laptops, abgeschalteter Defender-Echtzeitschutz auf einem PC „weil er langsam war“, eine Firewall-Regel, die sämtlichen eingehenden Datenverkehr zulässt, und ein freigegebener Ordner, bei dem „Everyone“ Vollzugriff hat. Sie haben einen Tag Zeit, diese Punkte zu beheben, ohne die Arbeit der Mitarbeitenden zu unterbrechen.

## Was Sie wissen müssen

### Die App Windows Security

**Windows Security** bündelt zentrale Schutzfunktionen:

- **Viren- und Bedrohungsschutz**: Microsoft Defender Antivirus mit Echtzeitschutz, cloudbasiertem Schutz, automatischer Übermittlung von Beispielen, Scans (Schnell-, Voll-, benutzerdefinierter Scan, Defender Offline) und **Manipulationsschutz (Tamper Protection)**, der verhindert, dass Apps oder Benutzer den Schutz abschalten. **Überwachter Ordnerzugriff** schützt Ordner vor Ransomware, indem nicht vertrauenswürdige Apps am Ändern von Dateien gehindert werden.
- **Firewall und Netzwerkschutz**: Windows Defender Firewall pro Profil (Domäne, Privat, Öffentlich).
- **App- und Browsersteuerung**: SmartScreen-Reputationsprüfungen für Apps, Dateien und Websites.
- **Gerätesicherheit**: Kernisolierung (Speicherintegrität), Sicherheitsprozessor (TPM), Secure Boot.

In Unternehmen werden diese Einstellungen meist über Gruppenrichtlinien oder MDM gesteuert.

### Benutzer und Gruppen

- **Lokale Konten** existieren nur auf einem einzelnen PC; **Domänen-** oder **Cloud-Konten** stammen aus einem Verzeichnis.
- Integrierte Gruppen: **Administrators** (Vollzugriff), **Users** (Standardbenutzer), **Guests** (eingeschränkt; Gastkonto standardmäßig deaktiviert), **Power Users** (veraltet, in modernen Windows-Versionen ohne zusätzliche Rechte).
- Standardbenutzer können die meiste Software nicht installieren und keine Systemeinstellungen ändern; das begrenzt Malware.

### Benutzerkontensteuerung (UAC)

UAC führt selbst Administratoren zunächst mit Standardrechten aus, bis eine Erhöhung der Rechte erforderlich ist, und fragt dann nach Bestätigung (Administratoren) oder Anmeldeinformationen (Standardbenutzer). **Als Administrator ausführen** erteilt genau einem Programm Administratorrechte. Deaktivieren Sie UAC nicht.

### Berechtigungen

- **NTFS-Berechtigungen**: Full Control, Modify, Read & Execute, List Folder Contents, Read, Write. Sie werden von übergeordneten Ordnern geerbt, sofern die Vererbung nicht unterbrochen wird. Ein explizites Verweigern (Deny) überschreibt ein Zulassen (Allow).
- **Freigabeberechtigungen**: Full Control, Change, Read; sie gelten nur beim Zugriff über das Netzwerk.
- Die **effektive** Berechtigung über das Netzwerk ist die jeweils strengere aus Freigabe- und NTFS-Berechtigungen.
- Beim Verschieben einer Datei innerhalb desselben NTFS-Volumes bleiben die Berechtigungen erhalten; beim Kopieren oder Verschieben auf ein anderes Volume übernimmt die Datei die Berechtigungen des Zielordners.

### Verschlüsselung

- **BitLocker** verschlüsselt ganze Volumes und nutzt das TPM zum Schutz der Schlüssel. Speichern Sie den **Wiederherstellungsschlüssel** im Verzeichnis oder in der Cloud. **BitLocker To Go** verschlüsselt Wechseldatenträger.
- **Encrypting File System (EFS)** verschlüsselt einzelne Dateien und Ordner für einen bestimmten Benutzer auf NTFS. Geht das Benutzerzertifikat verloren, ist der Zugriff verloren; sichern Sie die Schlüssel.

### Grundlagen zu Active Directory

Domänencontroller verwalten Benutzer, Gruppen und Computer in **Organisationseinheiten (OUs)**. **Gruppenrichtlinienobjekte (GPOs)**, die mit OUs verknüpft sind, verteilen Einstellungen wie Passwortregeln, Firewall-Konfigurationen und Laufwerkszuordnungen. Benutzer können sich mit ihrem Domänenkonto an jedem Domänen-PC anmelden, und **Ordnerumleitung** oder servergespeicherte Profile halten ihre Dateien verfügbar.

### Überwachung und Überprüfung von Einstellungen

Sicherheitseinstellungen driften mit der Zeit auseinander, wenn Ausnahmen gemacht werden. Aktivieren Sie die Überwachung für Anmeldeereignisse sowie für Zugriffe auf sensible Ordner und prüfen Sie regelmäßig das Sicherheitsereignisprotokoll oder das SIEM. Nützliche Ereignis-IDs sind 4624 (erfolgreiche Anmeldung), 4625 (fehlgeschlagene Anmeldung) und 4732 (Mitglied zu einer sicherheitsaktivierten lokalen Gruppe hinzugefügt). Planen Sie eine vierteljährliche Überprüfung der Mitgliedschaften in der lokalen Gruppe Administrators, der Firewall-Regeländerungen und des BitLocker-Status auf allen PCs anhand der Berichte des Verwaltungstools. Jede Ausnahme, etwa ein Defender-Ausschluss, braucht einen Verantwortlichen, eine Begründung und ein Überprüfungsdatum im Ticketsystem.

### Lokale Konten im Vergleich zu Microsoft- und Arbeitskonten

Windows unterstützt lokale Konten, Microsoft-Konten (private Cloud-Konten) sowie Geschäfts-, Schul- oder Unikonten aus Microsoft Entra ID oder einer Domäne. Firmen-PCs sollten Arbeitskonten verwenden, damit Richtlinien, MFA und die Deaktivierung beim Austritt zentral gesteuert werden. Private Microsoft-Konten auf Firmen-PCs können Daten in privaten Cloud-Speicher synchronisieren und damit gegen Datenschutzvorgaben verstoßen.

## So funktioniert es in der Praxis

Die Audit-Punkte beheben:

```text
1 Lokale Adminrechte
  - Die drei Benutzer aus Administrators entfernen:
    PS> Remove-LocalGroupMember -Group "Administrators" -Member "LAWOFFICE\jdoe"
  - Drucker per Richtlinie bereitstellen, sodass Benutzer keine Adminrechte benötigen
2 BitLocker deaktiviert
  - Einstellungen > Datenschutz und Sicherheit > Geräteverschlüsselung (oder Systemsteuerung > BitLocker)
  - Aktivieren, Wiederherstellungsschlüssel im Verzeichnis sichern:
    PS> manage-bde -status C:
3 Defender-Echtzeitschutz deaktiviert
  - Aktivieren; Manipulationsschutz einschalten
  - „Langsam“ untersuchen: eng begrenzten Ausschluss für den Ordner der Kanzleidatenbank
    nur dann anlegen, wenn der Hersteller dies dokumentiert
4 Firewall-Regel lässt allen eingehenden Verkehr zu
  - wf.msc > Eingehende Regeln: „Allow all“ löschen; gezielte Regeln behalten (RDP nur aus dem IT-Subnetz)
5 Freigabe mit Everyone: Full Control
  - Freigabeberechtigungen: Authenticated Users: Change
  - NTFS: Partners: Modify; Associates: Modify; Reception: Read
  - Everyone entfernen; effektiven Zugriff für ein Testkonto prüfen
```

Bestätigen Sie anschließend mit jedem betroffenen Benutzer, dass alle täglichen Arbeitsabläufe weiterhin funktionieren.

### Konten- und Passworteinstellungen

Die lokale Sicherheitsrichtlinie (`secpol.msc`) oder Gruppenrichtlinien legen **Passwortlänge und -komplexität**, **Kontosperrung** nach fehlgeschlagenen Versuchen sowie die **Sperrdauer** fest. Moderne Empfehlungen bevorzugen lange Passphrasen und MFA gegenüber häufigem erzwungenem Passwortwechsel. Benennen Sie ungenutzte integrierte Konten um oder deaktivieren Sie sie, und deaktivieren Sie das Gastkonto. **Windows Hello** mit PIN oder Biometrie bietet Benutzern eine Anmeldung, die an das Gerät gebunden und schwerer durch Phishing angreifbar ist als ein Passwort.

Dokumentieren Sie abschließend die neue Baseline für die Kanzlei: Wer Mitglied der Gruppe Administrators ist und warum, welche Firewall-Regeln bestehen, welche Ordner welchen Gruppen zugewiesen sind und wo BitLocker-Wiederherstellungsschlüssel gespeichert werden. Eine knappe, aktuelle Baseline macht das nächste Audit schnell und lässt jeden Techniker unerwartete Änderungen sofort erkennen.

Legen Sie diese Baseline bei der Netzwerkdokumentation ab und aktualisieren Sie sie im selben Change-Ticket, sobald eine Einstellung bewusst geändert wird.

Teilen Sie die Dokumentation auch mit der Kanzleileitung.

## Häufige Fehler

- **Benutzern Adminrechte geben, um ein einzelnes Problem zu lösen.** Lösen Sie stattdessen die konkrete Aufgabe.
- **Virenschutz für bessere Leistung abschalten.** Nutzen Sie dokumentierte Ausschlüsse nur sparsam.
- **Firewall-Regeln für „Alle zulassen“.** Öffnen Sie nur bestimmte Ports für bestimmte Quellen.
- **Verweigern-Berechtigungen (Deny) breit einsetzen.** Sie überschreiben Gruppen-Zulassungen und machen Zugriffsrechte unübersichtlich.
- **BitLocker aktivieren, ohne den Wiederherstellungsschlüssel zu sichern.**
- **Annehmen, dass kopierte Dateien ihre Berechtigungen behalten.**

## Prüfungsschwerpunkt

- Konfigurieren Sie Defender Antivirus, Firewall und Funktionen von Windows Security.
- Verwalten Sie lokale Benutzer und Gruppen, UAC und Als Administrator ausführen.
- Wenden Sie NTFS- und Freigabeberechtigungen an und bestimmen Sie effektiven Zugriff, Vererbung sowie das Verhalten beim Verschieben und Kopieren.
- Nutzen Sie BitLocker, BitLocker To Go und EFS; beherrschen Sie die AD-Grundlagen (Domäne, OU, GPO, Ordnerumleitung).

## Zusammenfassung

- Lassen Sie Defender und den Manipulationsschutz aktiviert; setzen Sie Ausschlüsse sparsam ein.
- Benutzer sollten Standardbenutzer sein; UAC bleibt eingeschaltet.
- Effektiver Netzwerkzugriff = strengere Regel aus Freigabe- und NTFS-Berechtigungen.
- BitLocker verschlüsselt Volumes; EFS verschlüsselt Dateien; sichern Sie Wiederherstellungsschlüssel.
- Gruppenrichtlinien setzen Einstellungen auf Domänen-PCs durch.
