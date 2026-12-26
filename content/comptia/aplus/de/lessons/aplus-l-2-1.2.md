---
id: aplus-l-2-1.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.2]
lang: de
title: "Windows-Befehlszeilentools für den Technikeralltag"
summary: "So navigieren Sie im Dateisystem, verwalten Dateien, prüfen Datenträger, reparieren Systemdateien, verwalten Gruppenrichtlinien, fragen Netzwerke ab und fahren Rechner über Eingabeaufforderung und PowerShell herunter, inklusive passender Parameter und Sicherheitsprüfungen."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/windows-commands
    title: "Windows commands (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["commands"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/robocopy
    title: "robocopy (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["robocopy"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
    title: "sfc (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["sfc"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/gpupdate
    title: "gpupdate (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["gpupdate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Der PC einer extern arbeitenden Person zeigt nach einem fehlgeschlagenen Update merkwürdige Fehler: Einige Einstellungsfenster öffnen sich nicht, eine neue Richtlinie für verbundene Netzlaufwerke ist nicht angekommen, und die Person muss einen Ordner mit Projektdateien inklusive aller Unterordner und Zeitstempel auf ein USB-Laufwerk kopieren. Sie sind über eine Fernwartungssitzung verbunden, in der nur eine Eingabeaufforderung zur Verfügung steht, weil die Einstellungen-App ständig abstürzt. Die Befehlszeile ist bei solchen Tickets oft der schnellste und zuverlässigste Weg zur Lösung.
:::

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

### Durchgearbeitetes Beispiel: Den Remote-Arbeitsplatz sicher reparieren

Das Ticket vereint eine ausgefallene Einstellungen-App, eine fehlende Laufwerkszuordnungsrichtlinie und das Kopieren eines Projektordners. Prüfen Sie diese Ergebnisse getrennt, damit ein erfolgreicher Befehl nicht zum Schließen des gesamten Tickets führt. Bestätigen Sie zuerst mit `whoami` den Remotecomputer und das verwendete Supportkonto. Die Ausgabe nennt das Konto, belegt aber nicht, dass es erhöht ausgeführt wird. Erfordert die Reparatur Administratorrechte, verwenden Sie die genehmigte erhöhte Sitzung und prüfen Sie Titelleiste oder Sitzungskontext, bevor Sie Reparaturbefehle starten. Erfassen Sie Ticketnummer und betroffenes Gerät vor jeder Änderung.

Das Beispiel führt DISM vor SFC aus. Diese Reihenfolge ist sinnvoll, wenn die Windows-Komponentenreparatur Teil der Aufgabe ist: DISM meldet den erfolgreichen Wiederherstellungsvorgang, danach meldet SFC reparierte geschützte Dateien. Erfassen Sie das genaue Ergebnis, statt nur „Befehle ausgeführt“ zu notieren. Meldet einer der Befehle einen Fehler, dokumentieren Sie ihn und prüfen Sie die genehmigte Reparaturprozedur, bevor Sie fortfahren. Der Start eines Befehls beweist keinen Erfolg. Führen Sie danach `gpupdate /force` aus und prüfen Sie die Ergebnisse für Computer Policy und User Policy. Verwenden Sie anschließend `gpresult /r`, um zu bestätigen, dass die erwartete Richtlinie für Projektlaufwerke unter den angewendeten Objekten steht. Fehlt es, erfassen Sie Benutzer- und Computerbereich sowie Richtlinienausgabe für die Administration. Erstellen Sie nicht manuell eine Zuordnung, die das Richtlinienproblem verdeckt.

Bestätigen Sie vor dem Kopieren Quelle und Ziel anhand des Tickets mit dem Benutzer. Im Beispiel enthält der Quellpfad Anführungszeichen. `/e` nimmt Unterordner auf, `/copy:DAT` bewahrt Daten, Attribute und Zeitstempel, `/r:2 /w:5` begrenzt Wiederholungen und Wartezeiten, und `/log:` schreibt ein Protokoll. Der Befehl verwendet kein `/mir` und fordert somit kein Löschen zusätzlicher Dateien im Ziel an. Prüfen Sie in der Zusammenfassung die Werte für Gesamt, kopiert, übersprungen, Abweichungen, Fehler und Extras. Hier wurden 618 Dateien kopiert, mit 0 Fehlern und 0 Abweichungen. Hängen Sie das Protokoll an und bestätigen Sie den Zielordner, bevor Sie den Neustart ausführen.

Der letzte Befehl plant mit einer Begründung einen Neustart in 60 Sekunden. Geben Sie dem Benutzer Zeit, Arbeit zu speichern, und bestätigen Sie die Freigabe. Prüfen Sie nach dem Neustart die Einstellungen-App, die angewendete Laufwerkszuordnung und den kopierten Ordner. Schließen Sie das Ticket erst, wenn jede Anforderung ein eigenes Ergebnis hat. Ist die Kopie unvollständig, bewahren Sie Protokoll sowie Quell- und Zielpfad und prüfen Sie die gemeldeten Zahlen. Verwenden Sie `/mir` nicht als Abkürzung.

:::predict DISM und SFC melden eine erfolgreiche Reparatur, aber `gpresult /r` führt die Richtlinie für Projektlaufwerke nicht auf. Welche Anforderung ist noch ungeprüft, und welche Nachweise sollte der Techniker als Nächstes sammeln?
Die richtlinienbasierte Laufwerkszuordnung ist noch nicht bestätigt. Sichern Sie das Ergebnis von `gpupdate /force` und die Ausgabe von `gpresult /r`. Lassen Sie die Administration Benutzer-/Computerbereich und Richtlinienanwendung prüfen. Ersetzen Sie die erwartete Richtlinie nicht ohne Freigabe durch eine manuelle Zuordnung.
:::

```oca-lab
{
  "id": "aplus-l-2-1-2-command-evidence",
  "type": "branch",
  "title": "Den nächsten Befehl anhand der Nachweise wählen",
  "prompt": "Wählen Sie anhand der Ticketergebnisse den sicheren nächsten Schritt.",
  "trademark": "Windows und PowerShell sind Marken der Microsoft Corporation. OpenCert Academy ist unabhängig von Microsoft.",
  "start": "policy",
  "nodes": {
    "policy": {
      "prompt": "DISM und SFC melden eine erfolgreiche Reparatur. `gpupdate /force` wird abgeschlossen, aber `gpresult /r` zeigt die erwartete Laufwerkszuordnungsrichtlinie nicht. Was sollte als Nächstes geschehen?",
      "choices": [
        {"label": "Beide Ausgaben sichern und die Administration Richtlinienbereich und -anwendung prüfen lassen.", "verdict": "best", "outcome": "Das ungeklärte Richtlinienergebnis bleibt für die Diagnose erhalten.", "explain": "Ein erfolgreicher Reparaturbefehl bestätigt keine Richtlinienanwendung. Als Nächstes werden Update-Ergebnis und Bericht der angewendeten Richtlinien für den richtigen Benutzer und Computer benötigt."},
        {"label": "Eine manuelle Laufwerkszuordnung erstellen und das Richtlinienticket schließen.", "verdict": "avoid", "outcome": "Ein Workaround würde die ungeprüfte Richtlinienanforderung verdecken.", "explain": "Das Ticket verlangt eine richtlinienbasierte Zuordnung. Ersetzen Sie sie nur dann durch eine manuelle Zuordnung, wenn der Eigentümer dies genehmigt."},
        {"label": "`robocopy /mir` ausführen, um die Richtlinie zu aktualisieren.", "verdict": "avoid", "outcome": "Der Befehl behebt die fehlende Richtlinie nicht und könnte zusätzliche Zieldateien löschen.", "explain": "Robocopy kopiert Dateien, verwaltet aber keine Gruppenrichtlinien. Laut Lektion löscht `/mir` Dateien im Ziel, die in der Quelle fehlen."}
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Reparaturbefehle ohne erhöhte Rechte ausführen.** Sie schlagen mit „Zugriff verweigert“ oder dem Hinweis auf fehlende Administratorrechte fehl.
- **`robocopy /mir` in falscher Richtung einsetzen.** Es löscht Dateien am Ziel; vertauschen Sie Quelle und Ziel, verlieren Sie Daten.
- **In diskpart den falschen Datenträger formatieren oder bereinigen.** Bestätigen Sie immer mit `list disk` und `detail disk`.
- **Nur `sfc` ausführen.** Wenn der Komponentenspeicher beschädigt ist, führen Sie zuerst DISM aus.
- **Anführungszeichen vergessen**, wenn Pfade Leerzeichen enthalten.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie den richtigen Befehl für eine Aufgabe: Navigation, Kopieren, Datenträgerprüfung, Reparatur, Richtlinien, Netzwerk und Herunterfahren.
- Kennen Sie zentrale Schalter: `chkdsk /f /r`, `sfc /scannow`, `gpupdate /force`, `gpresult /r`, `shutdown /r /s /t /a`, `robocopy /e /mir`, `xcopy /e`.
- Wissen Sie, welche Befehle eine Administrator-Eingabeaufforderung erfordern.
- Nutzen Sie die Hilfe (`/?`), um die Syntax nachzuschlagen.
:::

## Zusammenfassung

- Führen Sie Befehle nur bei Bedarf als Administrator aus; prüfen Sie die Titelleiste.
- `robocopy` ist die robuste Wahl für große Kopiervorgänge; `/mir` löscht überzählige Dateien am Ziel.
- DISM repariert den Komponentenspeicher; `sfc` repariert Systemdateien.
- `gpupdate` wendet Richtlinien an; `gpresult` zeigt, was angewendet wurde.
- Prüfen Sie Pfade und Datenträger doppelt, bevor Sie destruktive Befehle ausführen.
