---
id: aplus-l-2-1.10
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.10]
lang: de
title: "macOS-Funktionen und Tools für Support-Techniker"
summary: "So installieren und entfernen Sie Apps, verwalten Einstellungen, sichern mit Time Machine, verschlüsseln mit FileVault, nutzen Spotlight, Finder, Terminal, Disk Utility, Keychain, Mission Control und iCloud und bearbeiten typische macOS-Supportaufgaben."
origin: ai-draft
sources:
  - url: https://support.apple.com/guide/mac-help/back-up-your-mac-with-time-machine-mh35860/mac
    title: "Back up your Mac with Time Machine (Apple Support)"
    checked: 2026-11-24
    expect: ["time machine"]
  - url: https://support.apple.com/guide/mac-help/protect-data-on-your-mac-with-filevault-mh11785/mac
    title: "Protect data on your Mac with FileVault (Apple Support)"
    checked: 2026-11-24
    expect: ["filevault"]
  - url: https://support.apple.com/guide/terminal/welcome/mac
    title: "Terminal User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["terminal"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Architekturbüro, das bisher nur Windows einsetzte, stellt zwei Designer ein, die mit MacBooks arbeiten werden. Der Helpdesk, der an Windows gewöhnt ist, erhält die ersten macOS-Tickets: Backups einrichten, Laufwerksverschlüsselung aktivieren, die Design-Apps installieren, eine verschwundene Datei finden und einen Mac beheben, der ständig nach dem WLAN-Passwort fragt. Die meisten Windows-Konzepte haben ein Gegenstück unter macOS; entscheidend ist zu wissen, wo Apple sie ablegt.
:::

## Was Sie wissen müssen

### Navigation unter macOS

- **Finder**: der Dateimanager, vergleichbar mit dem File Explorer. Die Seitenleiste zeigt Favoriten, iCloud Drive, Orte und Netzwerkfreigaben.
- **Dock**: Anwendungsstarter und laufende Apps am unteren Bildschirmrand.
- **Menüleiste**: die Menüs der aktiven App am oberen Rand sowie Statussymbole (WLAN, Akku, Control Center).
- **Spotlight** (Command + Leertaste): durchsucht Apps, Dateien, Einstellungen und mehr.
- **Mission Control**: zeigt alle offenen Fenster und **Spaces** (mehrere Schreibtische).
- **System Settings** (früher System Preferences): das Gegenstück zu Windows-Einstellungen und Systemsteuerung.
- **Gesten**: Wischgesten mit mehreren Fingern auf dem Trackpad wechseln Spaces, öffnen Mission Control und mehr.

### Anwendungen installieren und entfernen

- **App Store**: die verwaltete Quelle; Apps werden automatisch aktualisiert.
- **DMG-Dateien** (Disk Image): öffnen und die App anschließend in den Ordner **Applications** ziehen.
- **PKG-Dateien**: Installationspakete, die einen Installationsassistenten ausführen, häufig bei Apps, die Treiber oder Dienste installieren.
- **Deinstallieren**: die App aus Applications in den Papierkorb ziehen oder das Deinstallationsprogramm des Herstellers nutzen, falls eines mitgeliefert wird (bei Apps mit Treibern oder Hintergrunddiensten).
- **Gatekeeper** prüft, ob heruntergeladene Apps von Apple signiert und beglaubigt (notarized) sind; unsignierte Apps werden standardmäßig blockiert.

### Backup und Verschlüsselung

- **Time Machine** sichert den gesamten Mac auf ein externes Laufwerk oder unterstützten Netzwerkspeicher und behält stündliche Backups für den letzten Tag, tägliche für den letzten Monat und wöchentliche für frühere Monate, bis der Datenträger voll ist. Einzelne Dateien oder der gesamte Mac lassen sich wiederherstellen.
- **FileVault** verschlüsselt das Startvolume. Bewahren Sie den Wiederherstellungsschlüssel sicher auf; in Unternehmen hinterlegt MDM ihn zentral.

### Datenträger- und Systemtools

- **Disk Utility**: Datenträger prüfen (First Aid), löschen, formatieren (APFS, Mac OS Extended, exFAT) und partitionieren.
- **Activity Monitor**: wie der Task-Manager; CPU, Arbeitsspeicher, Energie, Festplatte und Netzwerk pro Prozess; sofortiges Beenden.
- **Console**: Systemprotokolle.
- **Terminal**: Befehlszeile (standardmäßig zsh-Shell). Viele Linux-ähnliche Befehle funktionieren: `ls`, `cd`, `ps`, `top`.
- **Force Quit** (Command + Option + Esc): eingefrorene Apps schließen.
- **Boot Camp**: ermöglichte älteren Intel-Macs das native Ausführen von Windows; Macs mit Apple Silicon nutzen stattdessen Virtualisierung.

### Konten, Passwörter und iCloud

- **Keychain Access** speichert Passwörter, Zertifikate und Schlüssel. Wiederkehrende WLAN-Passwortabfragen lassen sich oft beheben, indem Sie den alten WLAN-Eintrag in Keychain löschen und sich erneut verbinden.
- **iCloud** synchronisiert Dateien (iCloud Drive), Fotos, Passwörter und Einstellungen und bietet Find My für verlorene Geräte.
- **Apple Account** (früher Apple ID) meldet bei iCloud und dem App Store an. Firmen-Macs sollten im MDM registriert sein, damit sie ohne Abhängigkeit von privaten Apple Accounts verwaltet werden können.

### Wichtige Einstellungen

| Aufgabe | Bereich in System Settings |
|---|---|
| Monitore und Anordnung | Displays |
| Netzwerk und WLAN | Network, Wi-Fi |
| Drucker | Printers & Scanners |
| Datenschutz und App-Berechtigungen | Privacy & Security |
| Benutzer und Gruppen | Users & Groups |
| Updates | General > Software Update |
| Bedienungshilfen | Accessibility |
| Time Machine | General > Time Machine |

### Umstieg von Windows auf macOS

Benutzer, die das System wechseln, stellen meist dieselben Fragen. Die Command-Taste übernimmt die meisten Aufgaben von Strg unter Windows (Command + C, V, Z, S). Der Rechtsklick erfolgt per Klick mit zwei Fingern auf das Trackpad oder mit Control + Klick. Bildschirmfotos erstellen Sie mit Command + Shift + 3, 4 oder 5. Die grüne Schaltfläche schaltet ein Fenster in den Vollbildmodus, und die Fensteroptionen bieten Kachelanordnung. Netzlaufwerke werden im Finder über **Connect to Server** eingebunden und lassen sich zu den **Login Items** hinzufügen, sodass sie bei der Anmeldung automatisch wieder verbunden werden. Drucker funktionieren meist über AirPrint ohne Herstellertreiber. Ein einseitiges Merkblatt mit diesen Punkten am ersten Tag verhindert viele Tickets.

### Updates und Supportstatus

Apple unterstützt jede macOS-Version über einen begrenzten Zeitraum mit Sicherheitsupdates, in der Regel die aktuelle Version und die beiden vorherigen. Ältere Macs können irgendwann das neueste macOS nicht mehr installieren. Erfassen Sie die macOS-Version und das Modelljahr im Bestandsverzeichnis und planen Sie den Austausch von Macs, die keine Sicherheitsupdates mehr erhalten.

## So funktioniert es in der Praxis

Einrichtung des MacBooks eines Designers:

```text
1. Im Unternehmens-MDM registrieren (automatisierte Registrierung oder Profilinstallation)
2. System Settings > General > Software Update: Updates installieren
3. Privacy & Security > FileVault: aktivieren; Wiederherstellungsschlüssel im MDM hinterlegen
4. Design-Apps über das vom MDM verteilte Hersteller-PKG installieren; prüfen, ob Gatekeeper sie akzeptiert
5. Externe SSD anschließen; Time Machine: Backup-Volume hinzufügen, Backups verschlüsseln
6. Drucker unter Printers & Scanners einrichten; Dateiserver verbinden: Finder > Go > Connect to Server
   smb://fs01.firm.local/projects
7. Spotlight testen: Command + Leertaste, Projektnamen eingeben
```

Wiederholte WLAN-Abfrage beheben:

```text
- Keychain Access > nach der SSID suchen > den alten Eintrag löschen
- System Settings > Wi-Fi > Netzwerk ignorieren > mit dem aktuellen Passwort neu verbinden
```

Im Terminal freien Speicherplatz und laufende Prozesse prüfen:

```text
$ df -h
$ top -o cpu
```

### Häufige Mac-Supportmeldungen eingrenzen

Wählen Sie anhand des Symptoms die nächste Prüfung, statt mehrere Einstellungen gleichzeitig zu ändern. Fragt ein Mac wiederholt nach dem WLAN-Kennwort, bestätigen Sie, dass sich der Benutzer mit dem vorgesehenen Netzwerk und den aktuellen Zugangsdaten verbindet. Entfernen Sie das veraltete Netzwerkkennwort aus dem Schlüsselbund, wählen Sie das Netzwerk in den WLAN-Einstellungen aus und ignorieren Sie es dort. Verbinden Sie sich anschließend erneut. Erscheint die Abfrage wieder, prüfen Sie vor dem Löschen weiterer Zugangsdaten, ob ein verwaltetes WLAN-Profil oder der Access Point andere Einstellungen vorgibt. Notieren Sie Netzwerkname und Ergebnis, aber niemals das Kennwort im Ticket.

Findet ein Benutzer eine Datei nicht, prüfen Sie Speicherort im Finder und angemeldetes Konto, bevor Sie einen Spotlight-Fehler annehmen. Klären Sie, ob die Datei lokal, auf einer Netzwerkfreigabe oder in iCloud Drive liegen soll. Bestätigen Sie Netzwerkverbindung und Synchronisierungsstatus und suchen Sie dann am erwarteten Ort. Synchronisierung und Sicherung erfüllen unterschiedliche Aufgaben: iCloud kann Dateien auf mehreren Geräten bereitstellen, Time Machine bietet einen separaten Wiederherstellungsweg. Bestätigen Sie, dass das Sicherungsziel verbunden ist und eine aktuelle Sicherung abgeschlossen wurde, bevor Sie einen Mac löschen oder neu zuweisen.

Notieren Sie bei einer Anwendung, die sich nicht öffnen lässt, ob sie aus dem App Store, als DMG des Herstellers oder über ein PKG-Installationspaket stammt. Prüfen Sie die Quelle und den erwarteten Signatur- oder Notarisierungsstatus. Verwenden Sie für Apps, die Treiber oder Hintergrunddienste installieren, das Deinstallationsprogramm des Herstellers. Prüfen Sie vor Reparatur oder Entfernung, ob die Anwendung Benutzerdaten lokal speichert und wie diese geschützt sind. Bestätigen Sie bei einem Firmen-Mac die MDM-Registrierung und Ablage des FileVault-Wiederherstellungsschlüssels als Teil der Geräteübergabe und nicht erst nach dem Ausscheiden des Benutzers.

### Einen Mac wiederherstellen

**macOS Recovery** (Einschaltknopf gedrückt halten bei Apple Silicon; Command + R bei Intel) bietet Disk Utility, die Wiederherstellung aus Time Machine, die Neuinstallation von macOS und Terminal. Nutzen Sie diese Umgebung, wenn ein Mac nicht normal startet oder vor der Neuzuweisung gelöscht werden muss. Bei Firmen-Macs kann das MDM das Gerät auch aus der Ferne sperren oder löschen.

:::warning Häufige Fehler
- **FileVault-Schlüssel nur beim Benutzer lassen.** Hinterlegen Sie diese im MDM.
- **Apps in den Papierkorb ziehen**, die Hintergrunddienste oder Treiber installiert haben; verwenden Sie das Deinstallationsprogramm des Herstellers.
- **Gatekeeper umgehen** für unbekannte Apps.
- **Sich auf iCloud als Backup verlassen.** Synchronisation ist kein Backup; nutzen Sie Time Machine oder ein verwaltetes Backup.
- **Private Apple Accounts auf Firmengeräten** ohne MDM, was die spätere Neuzuweisung erschwert.
:::

:::predict Der Mac einer Designerin fragt nach jedem Neustart erneut nach dem WLAN-Kennwort. Der Netzwerkname ist korrekt, und der Schlüsselbund enthält einen alten Kennworteintrag für diese SSID. Sollten Sie zuerst macOS neu installieren?
Nein. Entfernen Sie den veralteten WLAN-Zugang aus dem Schlüsselbund, ignorieren Sie das Netzwerk in den WLAN-Einstellungen und verbinden Sie sich mit dem aktuellen Kennwort erneut. Erscheint die Abfrage wieder, prüfen Sie vor umfassenderen Änderungen verwaltete Netzwerkeinstellungen und Access Point. Bestätigen Sie die Verbindung nach einem Neustart und dokumentieren Sie das Ergebnis ohne das Kennwort offenzulegen.
:::

:::exam-lens Prüfungsschwerpunkt
- Installieren und entfernen Sie Apps mit App Store, DMG- und PKG-Dateien.
- Nutzen Sie Time Machine für Backups und FileVault für die Verschlüsselung.
- Verwenden Sie Finder, Spotlight, Mission Control, Dock, Terminal, Disk Utility, Activity Monitor, Keychain und Force Quit.
- Konfigurieren Sie in System Settings Monitore, Netzwerk, Drucker, Datenschutz, Benutzer und Updates.
:::

## Zusammenfassung

- System Settings ist die Steuerzentrale unter macOS.
- Apps stammen aus dem App Store, aus DMG- oder PKG-Dateien; Gatekeeper prüft Signaturen.
- Time Machine sichert; FileVault verschlüsselt; MDM hinterlegt die Schlüssel.
- Keychain behebt viele wiederkehrende Passwortabfragen.
- macOS Recovery repariert, stellt wieder her oder installiert neu.
