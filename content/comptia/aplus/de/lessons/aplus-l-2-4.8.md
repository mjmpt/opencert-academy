---
id: aplus-l-2-4.8
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.8]
lang: de
title: "Grundlagen der Skripterstellung für Support-Techniker"
summary: "Wofür Skripte im IT-Support eingesetzt werden, wie sich gängige Skripttypen (Batch, PowerShell, Bash, Python, JavaScript, VBScript) unterscheiden, grundlegende Skriptkonzepte wie Variablen, Schleifen und Bedingungen sowie die Risiken beim Ausführen von Skripten."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/powershell/scripting/overview
    title: "What is PowerShell (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["powershell"]
  - url: https://www.man7.org/linux/man-pages/man1/bash.1.html
    title: "bash(1) Linux manual page"
    checked: 2026-11-24
    expect: ["bash"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/robocopy
    title: "robocopy (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["robocopy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Jeden Montag verbringt ein Helpdesk-Techniker eine Stunde damit, den freien Speicherplatz auf 40 PCs zu prüfen, einen hängenden Druckdienst auf zwei Druckservern neu zu starten und einen Protokollordner auf den Dateiserver zu kopieren. Eine erfahrene Kollegin schlägt vor: „Schreiben Sie doch ein Skript dafür.“ Der Techniker hat noch nie ein Skript geschrieben und befürchtet, etwas kaputt zu machen. Diese Lektion erklärt, was Skripte leisten können, welche Haupttypen es gibt und wie Sie sie sicher einsetzen.
:::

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
# Warnung, wenn das Root-Dateisystem zu mehr als 90 Prozent belegt ist
use=$(df / --output=pcent | tail -1 | tr -dc '0-9')
if [ "$use" -gt 90 ]; then
  echo "$(hostname): root file system ${use}% full"
fi
```

### Umfang und Fehlerverhalten vor der Planung prüfen

Verfolgen Sie vor einem unbeaufsichtigten Skriptstart seine Eingaben und Auswirkungen. Bestätigen Sie, welche Computer, Konten, Dateien, Dienste und Ziele es erreichen kann. Eine aus einer Datei gelesene Liste kann ein stillgelegtes oder produktives System enthalten, das der Autor nicht erwartet hat. Prüfen Sie, ob das Skript Fehler meldet und ein aussagekräftiges Protokoll hinterlässt. Ein geplanter Task, der still endet, kann eine fehlgeschlagene Kopie wie einen Erfolg aussehen lassen. Bestätigen Sie, dass der Ausgabeort genehmigt und ausreichend gegen unbefugten Zugriff geschützt ist.

Führen Sie eine geprüfte Kopie auf einer kleinen Testgruppe aus und vergleichen Sie die Ergebnisse mit dem manuellen Ablauf. Verwenden Sie bei unterstützten PowerShell-Befehlen `-WhatIf`, um Änderungen vor der Ausführung vorzuschauen. Prüfen Sie das erwartete Ergebnis und einen Fehlerfall, etwa einen offline befindlichen PC oder eine nicht verfügbare Freigabe. Verwenden Sie ein Dienstkonto mit nur den für die Aufgabe benötigten Rechten und dokumentieren Sie Eigentümer und Zweck. Speichern Sie dessen Kennwort nicht im Skript.

Eine sichere Skriptverteilung hat eine klare Abbruchbedingung. Ändert der Test einen unerwarteten Dienst, schreibt an ein falsches Ziel oder erzeugt unvollständige Protokolle, stoppen Sie und korrigieren Sie das Skript, bevor Sie die Zielgruppe erweitern. Bewahren Sie die genehmigte Version im gemeinsamen Repository auf und fügen Sie einen Änderungsvermerk hinzu. So wird aus einer routinemäßigen Montagsaufgabe kein Vorfall über mehrere Geräte.

### Vorhandene Skripte lesen

Sie werden häufig auf Skripte stoßen, die von anderen geschrieben wurden: Anmeldeskripte, geplante Wartungsaufträge, Installationsskripte von Herstellern. Lesen Sie ein Skript, bevor Sie es ausführen oder ändern, von oben bis unten durch, stellen Sie fest, was es verändert (Dateien, Registrierung, Dienste, Konten), prüfen Sie, woher es seine Eingaben bezieht, und achten Sie auf fest einprogrammierte Passwörter oder Pfade. Fragen Sie den Verantwortlichen, falls etwas unklar ist. Diese Gewohnheit hilft auch bei Sicherheitsvorfällen, da Angreifer häufig Skripte verwenden und das Erkennen verdächtiger Befehle zur Arbeit eines Technikers gehört.

Fangen Sie klein an: Automatisieren Sie eine wiederkehrende Aufgabe, lassen Sie das Skript einige Wochen lang parallel zum manuellen Ablauf laufen und vergleichen Sie die Ergebnisse. Wenn sich das Skript als zuverlässig erweist, lösen Sie den manuellen Schritt ab und vermerken Sie in der Team-Dokumentation, dass die Aufgabe nun automatisiert ist und wo ihre Protokolle liegen.

Teilen Sie das Skript mit dem Team und erklären Sie es in einer kurzen Vorführung, damit andere es sicher ausführen, prüfen und pflegen können.

```oca-lab
{
  "id": "aplus-l-2-4-8-script-review-branch",
  "type": "branch",
  "title": "Das Montagswartungsskript prüfen",
  "prompt": "Prüfen Sie Umfang, Berechtigungen und nachvollziehbare Ergebnisse, bevor Sie das Skript für Geräte planen.",
  "start": "review",
  "nodes": {
    "review": {
      "prompt": "Das Skript eines Kollegen prüft Speicherplatz auf 40 PCs, startet den Druckwarteschlangendienst auf zwei Servern neu und kopiert Protokolle. Es wurde noch nicht getestet. Was ist der sicherste nächste Schritt?",
      "choices": [
        {
          "label": "Skript lesen und Zielliste, Befehle, Ausgabeort und Rechte bestätigen; anschließend auf zwei PCs testen und Protokoll mit der manuellen Prüfung vergleichen.",
          "next": "schedule",
          "verdict": "best",
          "outcome": "Umfang und Ergebnis werden vor breiter Nutzung geprüft",
          "explain": "Das Skript kann viele Geräte und Dienste beeinflussen. Ein kleiner Test mit aussagekräftigem Protokoll deckt Ziel- und Berechtigungsprobleme auf, bevor der Task breit geplant wird."
        },
        {
          "label": "Es als Domänenadministrator auf allen 40 PCs ausführen und am nächsten Morgen prüfen, ob sich Benutzer beschweren.",
          "verdict": "avoid",
          "outcome": "Produktion wird mit zu hohen Rechten zum ersten Test",
          "explain": "Ein breiter Start kann einen Fehler vervielfachen. Ein Administratorkonto hat mehr Zugriff als eine Routineprüfung benötigt. Prüfen und testen Sie zuerst mit begrenzten Rechten."
        }
      ]
    },
    "schedule": {
      "prompt": "Der Test auf zwei PCs funktioniert. Das Protokoll zeigt Speicherwerte, Dienststatus und Kopierfehler. Was sollte vor der wöchentlichen Planung noch geschehen?",
      "choices": [
        {
          "label": "Die geprüfte Version vom Verantwortlichen freigeben lassen, Zweck und Dienstkonto dokumentieren, einen Zeitplan mit begrenzten Rechten einrichten und die Protokolle nach dem ersten Lauf prüfen.",
          "verdict": "best",
          "outcome": "Die Automatisierung hat Verantwortliche und nachvollziehbare Ergebnisse",
          "explain": "Freigabe, Zuständigkeit, begrenzte Rechte und Protokollprüfung machen die Routinewartung wartbar und spätere Fehler leichter untersuchbar."
        },
        {
          "label": "Die Protokolle löschen, um Speicherplatz zu sparen, und das Kennwort des Dienstkontos im Skript speichern, damit es nicht erneuert werden muss.",
          "verdict": "avoid",
          "outcome": "Fehlernachweise und Kennwortschutz gehen verloren",
          "explain": "Protokolle zeigen, ob die Aufgabe erfolgreich war. Kennwörter dürfen nicht im Klartext in Skripten stehen. Nutzen Sie das genehmigte Verfahren für Zugangsdaten und Dienstkonten."
        }
      ]
    }
  },
  "trademark": "Illustrative Übung zur Skriptsicherheit. PowerShell ist eine Marke der Microsoft Corporation. OpenCert Academy ist nicht mit Microsoft oder CompTIA verbunden und wird von diesen nicht unterstützt."
}
```

:::warning Häufige Fehler
- **Skripte aus dem Internet ausführen**, ohne sie zu lesen.
- **Zuerst in der Produktivumgebung testen.**
- **Passwörter fest im Skript hinterlegen.**
- **Keine Protokollierung**, sodass Fehler unbemerkt bleiben.
- **Umfassende Admin-Konten verwenden**, um geplante Skripte auszuführen.
- **Die Ausführungsrichtlinie komplett deaktivieren**, statt Skripte zu signieren.
:::

:::predict Ein per E-Mail angehängtes Skript enthält einen codierten PowerShell-Befehl und fordert Sie auf, den Endpunktschutz vor der Ausführung zu deaktivieren. Der Absender behauptet, damit Festplattenwarnungen auf allen PCs zu beheben. Sollten Sie den Schutz deaktivieren und das Skript auf einem produktiven Gerät testen?
Nein. Führen Sie das Skript nicht aus und deaktivieren Sie den Schutz nicht. Bewahren Sie Nachricht und Skript nach Richtlinie auf und melden Sie sie dem Sicherheitsteam. Prüfen Sie einen legitimen Wartungsbedarf über einen getrennten, vertrauenswürdigen Kanal beim bekannten Skriptverantwortlichen. Ist die Aufgabe berechtigt, nutzen Sie ein geprüftes und freigegebenes Skript, testen es in einer kontrollierten Umgebung und verteilen es mit begrenzten Rechten und Protokollierung.
:::

:::exam-lens Prüfungsschwerpunkt
- Erkennen Sie Skriptdateitypen: .bat, .ps1, .vbs, .sh, .js, .py.
- Erklären Sie Einsatzszenarien: Automatisierung, Neustarts, Laufwerkszuordnung, Installationen, Sicherungen, Datenerfassung, Updates.
- Beherrschen Sie Grundkonzepte: Variablen, Datentypen, Bedingungen, Schleifen, Kommentare, Umgebungsvariablen.
- Erkennen Sie Risiken: unbeabsichtigte Änderungen, Abstürze, Malware, Umgang mit Zugangsdaten, Ausführungsrichtlinie.
:::

## Zusammenfassung

- Skripte machen wiederkehrende Aufgaben schnell und konsistent.
- Wählen Sie die Sprache passend zur Plattform: Batch oder PowerShell unter Windows, Bash unter Linux und macOS, Python plattformübergreifend.
- Variablen, Bedingungen und Schleifen sind die zentralen Bausteine.
- Testen Sie auf einem einzelnen Gerät, protokollieren Sie Ergebnisse und speichern Sie niemals Passwörter in Skripten.
- Lesen und verstehen Sie Skripte, bevor Sie sie ausführen.
