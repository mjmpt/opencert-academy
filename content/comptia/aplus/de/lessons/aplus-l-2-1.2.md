---
id: aplus-l-2-1.2
exam: aplus
lang: de
title: "Windows-Befehlszeilentools für den Technikeralltag"
summary: "So navigieren Sie im Dateisystem, verwalten Dateien, prüfen Datenträger, reparieren Systemdateien, verwalten Gruppenrichtlinien, fragen Netzwerke ab und fahren Rechner über Eingabeaufforderung und PowerShell herunter, inklusive passender Parameter und Sicherheitsprüfungen."
---

## Szenario

Der PC einer extern arbeitenden Person zeigt nach einem fehlgeschlagenen Update merkwürdige Fehler: Einige Einstellungsfenster öffnen sich nicht, eine neue Richtlinie für verbundene Netzlaufwerke ist nicht angekommen, und die Person muss einen Ordner mit Projektdateien inklusive aller Unterordner und Zeitstempel auf ein USB-Laufwerk kopieren. Sie sind über eine Fernwartungssitzung verbunden, in der nur eine Eingabeaufforderung zur Verfügung steht, weil die Einstellungen-App ständig abstürzt. Die Befehlszeile ist bei solchen Tickets oft der schnellste und zuverlässigste Weg zur Lösung.

## Was Sie wissen müssen

### Befehle mit den richtigen Rechten ausführen

Viele Befehle erfordern eine Eingabeaufforderung mit Administratorrechten. Klicken Sie mit der rechten Maustaste auf **Terminal**, **Eingabeaufforderung** oder **PowerShell** und wählen Sie **Als Administrator ausführen**. Die Titelleiste zeigt dann „Administrator“. Verwenden Sie erhöhte Rechte nur bei Bedarf und schließen Sie das Fenster danach wieder.

Hilfe zu jedem Befehl erhalten Sie mit `command /?` (Eingabeaufforderung) oder `Get-Help command` (PowerShell).

### Navigation und Dateien

| Befehl | Funktion | Beispiel |
|---|---|---|
| `cd` | Verzeichnis wechseln | `cd C:\Users\ana\Documents` |
| `dir` | Dateien und Ordner auflisten | `dir /a` (inklusive versteckter Objekte) |
| `md` / `mkdir` | Verzeichnis erstellen | `md C:\Temp\Logs` |
| `rmdir` / `rd` | Verzeichnis entfernen | `rd /s C:\Temp\Old` (samt Inhalt) |
| `copy` | Dateien kopieren | `copy report.docx D:\` |
| `xcopy` | Dateien und Ordner kopieren | `xcopy C:\Proj D:\Proj /e /h` |
| `robocopy` | Robustes Kopieren mit Wiederholung, Spiegelung und Protokollierung | siehe unten |
| `del` | Dateien löschen | `del *.tmp` |

Verwenden Sie Laufwerksbuchstaben zum Wechseln des Laufwerks (`D:`) und `..`, um eine Ordnerebene nach oben zu gehen. Pfade mit Leerzeichen benötigen Anführungszeichen.

**robocopy** ist das bevorzugte Werkzeug für große oder wichtige Kopiervorgänge. Nützliche Schalter: `/e` (alle Unterordner einschließlich leerer), `/copy:DAT` (Daten, Attribute, Zeitstempel), `/r:2 /w:5` (zweimal wiederholen, 5 Sekunden warten), `/log:` (Protokoll schreiben) und `/mir` (Spiegeln, wodurch Dateien am Ziel **gelöscht** werden, die in der Quelle nicht vorhanden sind; mit Vorsicht verwenden).

### Datenträgerbefehle

- `chkdsk C: /f` prüft und behebt Dateisystemfehler; `/r` sucht zusätzlich nach fehlerhaften Sektoren.
- `format E: /fs:NTFS /q` formatiert ein Volume (löscht vorhandene Daten).
- `diskpart` verwaltet Datenträger, Partitionen und Volumes interaktiv (mächtig und destruktiv; prüfen Sie immer zuerst mit `list disk`, dass Sie den richtigen Datenträger gewählt haben).

### Systemreparatur

- `sfc /scannow` prüft geschützte Systemdateien und ersetzt beschädigte Dateien aus einer zwischengespeicherten Kopie.
- `DISM /Online /Cleanup-Image /RestoreHealth` repariert den Windows-Komponentenspeicher, den `sfc` verwendet. Führen Sie zuerst DISM aus, wenn `sfc` Dateien nicht reparieren kann, und starten Sie `sfc` danach erneut.

### Gruppenrichtlinien

- `gpupdate /force` wendet alle Richtlinien sofort neu an, statt auf die nächste Aktualisierung zu warten.
- `gpresult /r` zeigt an, welche Richtlinien auf Computer und Benutzende angewendet wurden; `gpresult /h report.html` erstellt einen vollständigen Bericht.

### Netzwerkbefehle

`ipconfig`, `ping`, `tracert`, `pathping`, `nslookup`, `netstat`, `hostname` und `net use` (Netzlaufwerke verbinden, zum Beispiel `net use Z: \\fs01\projects`). `net user` verwaltet lokale Konten.

### Informations- und Sitzungsbefehle

- `winver` zeigt die Windows-Version an.
- `whoami` zeigt den aktuellen Benutzernamen; `whoami /groups` zeigt Gruppenmitgliedschaften.
- `hostname` zeigt den Computernamen.
- `shutdown /r /t 0` startet sofort neu; `shutdown /s /t 60` fährt in 60 Sekunden herunter; `shutdown /a` bricht ein geplantes Herunterfahren ab.

### PowerShell-Entsprechungen

PowerShell führt diese Befehle ebenfalls aus und ergänzt Cmdlets wie `Get-ChildItem` (ähnlich wie `dir`), `Copy-Item`, `Get-Service`, `Restart-Service`, `Get-Process` und `Test-NetConnection`. Die Ausgabe besteht aus Objekten, die sich filtern und sortieren lassen.

### Eingabeaufforderung, PowerShell und Terminal

**Windows Terminal** ist in Windows 11 der Standard-Konsolenhost und öffnet Tabs für Eingabeaufforderung, PowerShell und WSL-Distributionen. Die Eingabeaufforderung (`cmd.exe`) führt klassische Befehle und Batchdateien aus. **PowerShell** führt dieselben externen Befehle sowie Cmdlets nach dem Muster Verb-Substantiv aus, und ihre Pipeline übergibt Objekte statt reinem Text, sodass Sie mit `Where-Object` filtern und mit `Select-Object` Felder auswählen können. Einige klassische Befehle verhalten sich in PowerShell wegen Aliasen anders: `dir` verweist auf `Get-ChildItem` und `del` auf `Remove-Item`, sodass alte Schalter wie `/s` dort nicht funktionieren. Wenn eine Anleitung einen Befehl nennt, prüfen Sie, für welche Shell er geschrieben wurde. Für wiederkehrende Korrekturen speichern Sie Befehle in einem Skript, testen es auf einem PC und legen es mit Kommentaren in der Skriptbibliothek des Teams ab, statt lange Befehle bei jedem Ticket aus dem Gedächtnis neu einzutippen.

## So funktioniert es in der Praxis

Behebung auf dem PC der extern arbeitenden Person über eine Administrator-Eingabeaufforderung:

```text
C:\> whoami
contoso\it.support
C:\> DISM /Online /Cleanup-Image /RestoreHealth
The restore operation completed successfully.
C:\> sfc /scannow
Windows Resource Protection found corrupt files and successfully repaired them.
C:\> gpupdate /force
Computer Policy update has completed successfully.
User Policy update has completed successfully.
C:\> gpresult /r
    Applied Group Policy Objects
        Drive Mappings - Projects
C:\> robocopy "C:\Users\ana\Projects\Harbor" "E:\Harbor" /e /copy:DAT /r:2 /w:5 /log:C:\Temp\harbor-copy.log
    Total    Copied   Skipped  Mismatch    FAILED    Extras
 Dirs :  42       42         0         0         0         0
Files : 618      618         0         0         0         0
C:\> shutdown /r /t 60 /c "Restart to finish repairs"
```

Nach dem Neustart öffnet sich die Einstellungen-App und das verbundene Netzlaufwerk erscheint. Das robocopy-Protokoll wird dem Ticket als Nachweis angehängt, dass alle Dateien kopiert wurden.

### Sicherheitsgewohnheiten auf der Befehlszeile

Befehle führen genau das aus, was Sie eingeben, ohne Papierkorb. Bevor Sie etwas Destruktives ausführen (`del`, `rd /s`, `format`, `diskpart clean`, `robocopy /mir`), prüfen Sie den aktuellen Pfad mit `cd`, listen Sie die betroffenen Dateien mit `dir` auf und überprüfen Sie die Laufwerksbuchstaben doppelt, da diese sich zwischen Windows und Wiederherstellungsumgebungen unterscheiden können. Testen Sie Kopiervorgänge zuerst mit einem kleinen Ordner und bewahren Sie Protokolle auf. In PowerShell akzeptieren viele Cmdlets `-WhatIf`, um zu zeigen, was passieren würde, ohne es auszuführen, was vor umfangreichen Änderungen eine gute Gewohnheit ist.

## Häufige Fehler

- **Reparaturbefehle ohne erhöhte Rechte ausführen.** Sie schlagen mit „Zugriff verweigert“ oder dem Hinweis auf fehlende Administratorrechte fehl.
- **`robocopy /mir` in falscher Richtung einsetzen.** Es löscht Dateien am Ziel; vertauschen Sie Quelle und Ziel, verlieren Sie Daten.
- **In diskpart den falschen Datenträger formatieren oder bereinigen.** Bestätigen Sie immer mit `list disk` und `detail disk`.
- **Nur `sfc` ausführen.** Wenn der Komponentenspeicher beschädigt ist, führen Sie zuerst DISM aus.
- **Anführungszeichen vergessen**, wenn Pfade Leerzeichen enthalten.

## Prüfungsschwerpunkt

- Wählen Sie den richtigen Befehl für eine Aufgabe: Navigation, Kopieren, Datenträgerprüfung, Reparatur, Richtlinien, Netzwerk und Herunterfahren.
- Kennen Sie zentrale Schalter: `chkdsk /f /r`, `sfc /scannow`, `gpupdate /force`, `gpresult /r`, `shutdown /r /s /t /a`, `robocopy /e /mir`, `xcopy /e`.
- Wissen Sie, welche Befehle eine Administrator-Eingabeaufforderung erfordern.
- Nutzen Sie die Hilfe (`/?`), um die Syntax nachzuschlagen.

## Zusammenfassung

- Führen Sie Befehle nur bei Bedarf als Administrator aus; prüfen Sie die Titelleiste.
- `robocopy` ist die robuste Wahl für große Kopiervorgänge; `/mir` löscht überzählige Dateien am Ziel.
- DISM repariert den Komponentenspeicher; `sfc` repariert Systemdateien.
- `gpupdate` wendet Richtlinien an; `gpresult` zeigt, was angewendet wurde.
- Prüfen Sie Pfade und Datenträger doppelt, bevor Sie destruktive Befehle ausführen.
