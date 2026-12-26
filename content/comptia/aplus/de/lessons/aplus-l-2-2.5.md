---
id: aplus-l-2-2.5
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.5]
lang: de
title: "Windows-Sicherheitseinstellungen: Defender, Firewall, Konten, Berechtigungen und Verschlüsselung"
summary: "So konfigurieren Sie Windows Security (Defender Antivirus, Firewall), Benutzer und Gruppen, NTFS- und Freigabeberechtigungen, UAC, Als Administrator ausführen, BitLocker und EFS sowie Active Directory-Grundlagen für eine sichere Windows-Arbeitsstation."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/defender-endpoint/microsoft-defender-antivirus-windows
    title: "Microsoft Defender Antivirus in Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["microsoft defender antivirus"]
  - url: https://learn.microsoft.com/en-us/windows/security/application-security/application-control/user-account-control/
    title: "User Account Control (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["user account control"]
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/data-protection/bitlocker/
    title: "BitLocker overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["bitlocker"]
  - url: https://learn.microsoft.com/en-us/windows/win32/fileio/file-security-and-access-rights
    title: "File security and access rights (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["access rights"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Audit der Windows-PCs einer kleinen Anwaltskanzlei ergab folgende Mängel: drei Benutzer mit lokalen Administratorrechten „um Drucker zu installieren“, deaktiviertes BitLocker auf zwei Laptops, abgeschalteter Defender-Echtzeitschutz auf einem PC „weil er langsam war“, eine Firewall-Regel, die sämtlichen eingehenden Datenverkehr zulässt, und ein freigegebener Ordner, bei dem „Everyone“ Vollzugriff hat. Sie haben einen Tag Zeit, diese Punkte zu beheben, ohne die Arbeit der Mitarbeitenden zu unterbrechen.
:::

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

:::warning Häufige Fehler
- **Benutzern Adminrechte geben, um ein einzelnes Problem zu lösen.** Lösen Sie stattdessen die konkrete Aufgabe.
- **Virenschutz für bessere Leistung abschalten.** Nutzen Sie dokumentierte Ausschlüsse nur sparsam.
- **Firewall-Regeln für „Alle zulassen“.** Öffnen Sie nur bestimmte Ports für bestimmte Quellen.
- **Verweigern-Berechtigungen (Deny) breit einsetzen.** Sie überschreiben Gruppen-Zulassungen und machen Zugriffsrechte unübersichtlich.
- **BitLocker aktivieren, ohne den Wiederherstellungsschlüssel zu sichern.**
- **Annehmen, dass kopierte Dateien ihre Berechtigungen behalten.**
:::

:::exam-lens Prüfungsschwerpunkt
- Konfigurieren Sie Defender Antivirus, Firewall und Funktionen von Windows Security.
- Verwalten Sie lokale Benutzer und Gruppen, UAC und Als Administrator ausführen.
- Wenden Sie NTFS- und Freigabeberechtigungen an und bestimmen Sie effektiven Zugriff, Vererbung sowie das Verhalten beim Verschieben und Kopieren.
- Nutzen Sie BitLocker, BitLocker To Go und EFS; beherrschen Sie die AD-Grundlagen (Domäne, OU, GPO, Ordnerumleitung).
:::

## Zusammenfassung

- Lassen Sie Defender und den Manipulationsschutz aktiviert; setzen Sie Ausschlüsse sparsam ein.
- Benutzer sollten Standardbenutzer sein; UAC bleibt eingeschaltet.
- Effektiver Netzwerkzugriff = strengere Regel aus Freigabe- und NTFS-Berechtigungen.
- BitLocker verschlüsselt Volumes; EFS verschlüsselt Dateien; sichern Sie Wiederherstellungsschlüssel.
- Gruppenrichtlinien setzen Einstellungen auf Domänen-PCs durch.

## Befunde der Kanzlei diagnostizieren

Betrachten Sie das Audit als zusammenhängende Symptome. Ermitteln Sie zuerst Gerät, Konto und Zuständigkeit der jeweiligen Einstellung. Prüfen Sie, ob eine Richtlinie sie erzwingt und ob eine Änderung die Arbeit unterbrechen könnte. Dokumentieren Sie den Ist-Zustand. Eine weit gefasste Firewall-Regel kann beispielsweise eine Geschäftsanwendung unterstützen. Ermitteln Sie deren verantwortliche Person und testen Sie eine genehmigte, engere Regel, bevor Sie die bestehende entfernen.

Klären Sie bei Mitgliedern der Gruppe Administrators, welche Druckaufgabe erhöhte Rechte erfordert. Wenn nur gedruckt werden muss, stellen Sie den Drucker über ein genehmigtes Verfahren bereit und setzen Sie die Konten auf Standardbenutzer zurück. Prüfen Sie den Druck nach Ab- und erneuter Anmeldung. Ermitteln Sie beim freigegebenen Ordner die fachlich zuständige Person und die vorgesehenen Lese- und Bearbeitungsrollen. Ersetzen Sie den allgemeinen Zugriff durch Rollengruppen und testen Sie mit einem passenden Konto. Für Netzwerkzugriffe gelten Freigabe- und NTFS-Berechtigungen. Prüfen Sie Gruppenmitgliedschaft und Vererbung, bevor Sie eine Einzel-Ausnahme hinzufügen.

Prüfen Sie BitLocker für jedes betroffene Volume. Bestätigen Sie nach Organisationsverfahren, dass der Wiederherstellungsschlüssel sicher hinterlegt werden kann. Ein Status „Schutz aus“ belegt ein Risiko, aber nicht, dass die Verschlüsselung ohne Vorbereitung aktiviert werden kann. Prüfen Sie Gerätebereitschaft, Speicherziel und Auswirkungen auf Nutzende. Kontrollieren Sie danach den Schutzstatus und die Verfügbarkeit des Schlüssels für autorisierten Support. Schreiben Sie den Schlüssel nicht ins Ticket.

Untersuchen Sie auch die Leistungsbeschwerde zu Defender. Tritt die Verlangsamung bei einer Anwendung, während eines Scans oder systemweit auf? Prüfen Sie Schutzstatus und letzte Änderungen. Aktivieren Sie den Schutz wieder und diagnostizieren Sie die Ursache mit genehmigten Schritten und Herstellerhinweisen. Ein Ausschluss muss eng begrenzt, begründet, zugewiesen und überprüft sein.

### Worked Example: weitreichende eingehende Firewall-Regel

Im Ticket stehen `Firewall rule: Allow all inbound`, `Profile: Public`, `Remote address: Any`. Die Person sagt, eine Fallverwaltungsanwendung benötige Zugriff auf einen freigegebenen Ordner. Daraus folgt nicht, dass die Anwendung alle eingehenden Verbindungen braucht. Ein freigegebener Ordner wird normalerweise als Clientverbindung genutzt. Leiten Sie aus der Aussage keinen Bedarf für die breite Regel ab.

Fragen Sie die Anwendungsverantwortlichen nach Host und Dienst. Dokumentieren Sie die aktuelle Regel und testen Sie den Arbeitsablauf. Planen Sie bei einer Serverkomponente ein Wartungsfenster. Ersetzen Sie die breite Regel nur durch eine genehmigte, eng begrenzte Regel, wenn der nötige Datenverkehr bekannt ist. Andernfalls entfernen Sie die unnötige Regel und testen die Anwendung. Prüfen Sie das Public-Profil, ähnliche Regeln und den Vorher-/Nachher-Zustand. Bei einem Fehler stellen Sie nur die dokumentierte vorherige Konfiguration wieder her.

:::predict Welchen Befund sollten Sie vor Abschluss mit einem repräsentativen Benutzerkonto prüfen, und welche zwei Berechtigungsebenen beeinflussen den Zugriff auf eine Netzwerkfreigabe?
Testen Sie, ob die vorgesehene Person nach Entfernen von `Everyone` die benötigte Datei bearbeiten kann. Für den Netzwerkzugriff gelten Freigabe- und NTFS-Berechtigungen. Das strengere effektive Ergebnis ist maßgeblich.
:::

### Geführte Entscheidungsübung

Der Entscheidungsbaum übt eine sichere erste Reaktion auf ein Zugriffsproblem. Er ändert keine Windows-Einstellungen.

```oca-lab
{
  "id": "aplus-2-2-5-permission-triage",
  "type": "branch",
  "start": "complaint",
  "nodes": {
    "complaint": {
      "prompt": "Eine Person kann nach der Zugriffsprüfung eine freigegebene Fallakte nicht bearbeiten. Was prüfen Sie zuerst?",
      "choices": [
        {
          "label": "Person, Dateipfad und vorgesehene Rolle bestätigen, dann Gruppenmitgliedschaft und beide Berechtigungsebenen prüfen",
          "next": "inspect",
          "outcome": "Vergleichen Sie den Bedarf mit gruppenbasierten Freigabe- und NTFS-Rechten, bevor Sie etwas ändern.",
          "verdict": "best",
          "explain": "So erfassen Sie Umfang und Belege zur Diagnose des effektiven Zugriffs."
        },
        {
          "label": "Everyone Full Control wiederherstellen, damit die Arbeit weitergeht",
          "outcome": "Der breite Zugriff ist zurück, aber der Audit-Befund bleibt bestehen und das Risiko steigt.",
          "verdict": "avoid",
          "explain": "Lösen Sie ein begrenztes Zugriffsproblem nicht mit uneingeschränkten Rechten."
        }
      ]
    },
    "inspect": {
      "prompt": "Die Person ist in der richtigen Rollengruppe. Die Freigabe erlaubt Change, NTFS jedoch nur Read. Was folgt?",
      "choices": [
        {
          "label": "Nur auf der Freigabe Vollzugriff erteilen",
          "outcome": "Die Datei lässt sich weiterhin nicht bearbeiten.",
          "explain": "NTFS erlaubt weiterhin nur Lesen. Der Vollzugriff auf der Freigabe geht zudem über den Antrag hinaus.",
          "verdict": "avoid"
        },
        {
          "label": "Datenverantwortliche Person bestätigt die nötige Bearbeitungsrolle; passende Gruppenberechtigung anpassen und erneut testen",
          "outcome": "Die genehmigte Rolle erhält nur den nötigen Zugriff und die Aufgabe wird geprüft.",
          "verdict": "best",
          "explain": "Der Netzwerkzugriff wird durch die strengere Freigabe- oder NTFS-Berechtigung begrenzt."
        }
      ]
    }
  },
  "title": "Zugriff auf eine freigegebene Datei prüfen"
}
```
