---
id: aplus-l-2-4.8
exam: aplus
lang: de
title: "Grundlagen der Skripterstellung für Support-Techniker"
summary: "Wofür Skripte im IT-Support eingesetzt werden, wie sich gängige Skripttypen (Batch, PowerShell, Bash, Python, JavaScript, VBScript) unterscheiden, grundlegende Skriptkonzepte wie Variablen, Schleifen und Bedingungen sowie die Risiken beim Ausführen von Skripten."
---

## Szenario

Jeden Montag verbringt ein Helpdesk-Techniker eine Stunde damit, den freien Speicherplatz auf 40 PCs zu prüfen, einen hängenden Druckdienst auf zwei Druckservern neu zu starten und einen Protokollordner auf den Dateiserver zu kopieren. Eine erfahrene Kollegin schlägt vor: „Schreiben Sie doch ein Skript dafür.“ Der Techniker hat noch nie ein Skript geschrieben und befürchtet, etwas kaputt zu machen. Diese Lektion erklärt, was Skripte leisten können, welche Haupttypen es gibt und wie Sie sie sicher einsetzen.

## Was Sie wissen müssen

### Warum Skripte einsetzen

Skripte automatisieren wiederkehrende Aufgaben, sodass sie jedes Mal identisch, schneller und mit weniger Fehlern ablaufen. Häufige Einsatzgebiete:

- **Grundlegende Automatisierung**: routinemäßige Wartung und Bereinigung.
- **Neustarten von Rechnern oder Diensten** nach Zeitplan oder nach einer Prüfung.
- **Erneutes Verbinden von Netzlaufwerken** und Installieren von Druckern bei der Anmeldung.
- **Unbeaufsichtigte Installation von Anwendungen** (Silent Install).
- **Automatisierte Sicherungen** und Dateikopien.
- **Sammeln von Informationen und Daten**: Inventar, Speicherplatz, installierte Software.
- **Anstoßen von Updates**.

### Skriptdateitypen

| Erweiterung | Sprache | Läuft auf | Typischer Einsatz |
|---|---|---|---|
| `.bat` / `.cmd` | Windows-Batch | Windows-Eingabeaufforderung | Einfache Abfolgen von Befehlen |
| `.ps1` | PowerShell | Windows (und PowerShell 7 auf macOS, Linux) | Windows-Administration, Objekte, Remoting |
| `.sh` | Bash oder andere Shells | Linux, macOS | Linux- und macOS-Administration |
| `.py` | Python | Jedes Betriebssystem mit installiertem Python | Plattformübergreifende Automatisierung, Datenverarbeitung |
| `.js` | JavaScript | Browser, Node.js, Windows Script Host | Webseiten, Automatisierung |
| `.vbs` | VBScript | Windows (veraltet) | Ältere Anmeldeskripte; wird abgelöst |

### Grundlegende Konzepte

- **Variablen** speichern Werte: `$freeGB = 12` (PowerShell), `FREE=12` (Bash).
- **Datentypen**: Zeichenketten (Strings), Ganzzahlen (Integers), Gleitkommazahlen, Wahrheitswerte (Booleans: true/false), Arrays oder Listen.
- **Bedingungen** treffen Entscheidungen: `if ($freeGB -lt 10) { ... }`.
- **Schleifen** wiederholen Aktionen: `foreach ($pc in $computers) { ... }`, `for i in 1 2 3; do ...; done`.
- **Kommentare** erklären den Code: `#` in PowerShell, Bash und Python; `REM` oder `::` in Batch; `//` in JavaScript; `'` in VBScript.
- **Umgebungsvariablen** enthalten Systemwerte: `%USERNAME%` (Batch), `$env:USERNAME` (PowerShell), `$HOME` (Bash).

### Risiken und sichere Praxis

- **Unbeabsichtigte Änderungen**: Ein Skript kann innerhalb von Sekunden viele Dateien oder Einstellungen löschen oder verändern.
- **Browser- oder Systemabstürze** durch Skripte, die zu viele Ressourcen verbrauchen.
- **Malware**: Skripte aus unbekannten Quellen können Schadcode enthalten. Führen Sie keine Skripte aus, die Sie nicht verstehen.
- **Unsicherer Umgang mit Zugangsdaten**: Speichern Sie niemals Passwörter im Klartext in Skripten; nutzen Sie sichere Anmeldeinformationsspeicher oder verwaltete Identitäten.
- **Ausführungsrichtlinie (Execution Policy)**: Die PowerShell-Ausführungsrichtlinie steuert, welche Skripte laufen dürfen; Organisationen erlauben oft nur signierte Skripte.

Sichere Praxis: Testen Sie zuerst in einer Laborumgebung oder auf einem einzelnen Gerät, nutzen Sie `-WhatIf`, wo verfügbar, fügen Sie Protokollierung hinzu, verwalten Sie Skripte mit Kommentaren in einer Versionskontrolle oder einer freigegebenen Bibliothek und lassen Sie Skripte vor dem breiten Einsatz prüfen.

### Skripte und Sicherheitswerkzeuge

Sicherheitswerkzeuge beobachten Skripte genau, weil auch Angreifer sie nutzen. Endpoint-Schutzlösungen können ein legitimes Skript blockieren, wenn es Dateien herunterlädt, viele Registrierungsschlüssel ändert oder kodierte Befehle ausführt. Wenn ein von Ihnen geschriebenes Skript blockiert wird, deaktivieren Sie den Schutz nicht: Signieren Sie das Skript, lassen Sie es vom Sicherheitsteam prüfen und nutzen Sie bei Zustimmung eine genehmigte Ausnahme. Die PowerShell-Protokollierung (Script-Block- und Transkriptionsprotokolle) zeichnet auf, welche Skripte gelaufen sind, was bei Fehlersuche und Vorfallsuntersuchungen hilft. Halten Sie Skripte lesbar: Vermeiden Sie kodierte oder komprimierte Befehle in Ihrer eigenen Arbeit, da sie für Prüfer und Werkzeuge genau wie Malware aussehen.

### Wo Skripte gespeichert werden

Bewahren Sie Team-Skripte in einem gemeinsamen Repository mit Versionsverlauf, einer kurzen Beschreibung am Anfang jeder Datei (Zweck, Autor, Datum, erforderliche Rechte) und einem Änderungsvermerk bei jeder Aktualisierung auf. Die Versionskontrolle zeigt, wer was geändert hat, und ermöglicht bei einer fehlerhaften Änderung ein schnelles Zurückrollen.

## So funktioniert es in der Praxis

Ein PowerShell-Skript für die Montagsprüfungen:

```text
# Monday-Checks.ps1: prüft Speicherplatz, startet Spooler neu, kopiert Protokolle
$computers = Get-Content "C:\Scripts\pcs.txt"
foreach ($pc in $computers) {
    $disk = Get-CimInstance Win32_LogicalDisk -ComputerName $pc -Filter "DeviceID='C:'"
    $freeGB = [math]::Round($disk.FreeSpace / 1GB, 1)
    if ($freeGB -lt 10) {
        Write-Output "$pc low disk: $freeGB GB free"
    }
}
foreach ($srv in "PRINT01", "PRINT02") {
    Invoke-Command -ComputerName $srv -ScriptBlock { Restart-Service Spooler }
}
robocopy "D:\AppLogs" "\\fs01\logs\$(Get-Date -Format yyyy-MM-dd)" /e /r:2 /w:5
```

Testen Sie es zuerst auf zwei PCs und planen Sie es dann mit der **Aufgabenplanung (Task Scheduler)** unter einem Dienstkonto ein, das nur die benötigten Rechte besitzt. Prüfen Sie jeden Montag die Ausgabe, statt die Kontrollen von Hand durchzuführen.

Dieselbe Prüfung des Speicherplatzes unter Linux in Bash:

```text
#!/bin/bash
# warn when root file system use is above 90 percent
use=$(df / --output=pcent | tail -1 | tr -dc '0-9')
if [ "$use" -gt 90 ]; then
  echo "$(hostname): root file system ${use}% full"
fi
```

### Vorhandene Skripte lesen

Sie werden häufig auf Skripte stoßen, die von anderen geschrieben wurden: Anmeldeskripte, geplante Wartungsaufträge, Installationsskripte von Herstellern. Lesen Sie ein Skript, bevor Sie es ausführen oder ändern, von oben bis unten durch, stellen Sie fest, was es verändert (Dateien, Registrierung, Dienste, Konten), prüfen Sie, woher es seine Eingaben bezieht, und achten Sie auf fest einprogrammierte Passwörter oder Pfade. Fragen Sie den Verantwortlichen, falls etwas unklar ist. Diese Gewohnheit hilft auch bei Sicherheitsvorfällen, da Angreifer häufig Skripte verwenden und das Erkennen verdächtiger Befehle zur Arbeit eines Technikers gehört.

Fangen Sie klein an: Automatisieren Sie eine wiederkehrende Aufgabe, lassen Sie das Skript einige Wochen lang parallel zum manuellen Ablauf laufen und vergleichen Sie die Ergebnisse. Wenn sich das Skript als zuverlässig erweist, lösen Sie den manuellen Schritt ab und vermerken Sie in der Team-Dokumentation, dass die Aufgabe nun automatisiert ist und wo ihre Protokolle liegen.

Teilen Sie das Skript mit dem Team und erklären Sie es in einer kurzen Vorführung, damit andere es sicher ausführen, prüfen und pflegen können.

## Häufige Fehler

- **Skripte aus dem Internet ausführen**, ohne sie zu lesen.
- **Zuerst in der Produktivumgebung testen.**
- **Passwörter fest im Skript hinterlegen.**
- **Keine Protokollierung**, sodass Fehler unbemerkt bleiben.
- **Umfassende Admin-Konten verwenden**, um geplante Skripte auszuführen.
- **Die Ausführungsrichtlinie komplett deaktivieren**, statt Skripte zu signieren.

## Prüfungsschwerpunkt

- Erkennen Sie Skriptdateitypen: .bat, .ps1, .vbs, .sh, .js, .py.
- Erklären Sie Einsatzszenarien: Automatisierung, Neustarts, Laufwerkszuordnung, Installationen, Sicherungen, Datenerfassung, Updates.
- Beherrschen Sie Grundkonzepte: Variablen, Datentypen, Bedingungen, Schleifen, Kommentare, Umgebungsvariablen.
- Erkennen Sie Risiken: unbeabsichtigte Änderungen, Abstürze, Malware, Umgang mit Zugangsdaten, Ausführungsrichtlinie.

## Zusammenfassung

- Skripte machen wiederkehrende Aufgaben schnell und konsistent.
- Wählen Sie die Sprache passend zur Plattform: Batch oder PowerShell unter Windows, Bash unter Linux und macOS, Python plattformübergreifend.
- Variablen, Bedingungen und Schleifen sind die zentralen Bausteine.
- Testen Sie auf einem einzelnen Gerät, protokollieren Sie Ergebnisse und speichern Sie niemals Passwörter in Skripten.
- Lesen und verstehen Sie Skripte, bevor Sie sie ausführen.
