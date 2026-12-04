---
id: aplus-l-2-1.3
exam: aplus
lang: de
title: "Windows-Werkzeuge: Task-Manager, MMC-Snap-Ins und Systemprogramme"
summary: "So nutzen Sie Task-Manager, Ereignisanzeige, Geräte-Manager, Datenträgerverwaltung, Aufgabenplanung, Dienste, Leistungsüberwachung, Computerverwaltung, Systeminformationen, Ressourcenmonitor und den Registrierungs-Editor zur Diagnose und Behebung von Windows-Problemen."
---

## Szenario

Eine Finanzanalystin berichtet, dass ihr PC „jeden Nachmittag langsamer wird“ und dass ein Scanner nach einem Windows-Update nicht mehr funktioniert. Außerdem piept der PC um 15:00 Uhr mit einem Pop-up eines alten Backup-Programms, das niemand mehr nutzt. Sie haben vor Ort 30 Minuten Zeit. Windows bringt integrierte Werkzeuge mit, die zeigen, was läuft, was fehlgeschlagen ist, welches Gerät ein Treiberproblem hat und was zeitgesteuert gestartet wird, sodass Sie die Ursache ohne zusätzliche Installationen finden können.

## Was Sie wissen müssen

### Task-Manager (Strg + Umschalt + Esc)

- **Prozesse**: CPU-, Arbeitsspeicher-, Datenträger- und Netzwerknutzung pro App; nicht reagierende Aufgaben beenden.
- **Leistung**: Diagramme für CPU, Arbeitsspeicher, Datenträger, Netzwerk und GPU; Betriebszeit; Speichersteckplätze und Geschwindigkeit; Virtualisierungsstatus.
- **App-Verlauf**: Ressourcenverbrauch von Apps über einen Zeitraum.
- **Autostart-Apps**: Programme aktivieren oder deaktivieren, die bei der Anmeldung starten, und deren Startauswirkung prüfen.
- **Benutzer**: angemeldete Benutzende und deren Ressourcenverbrauch.
- **Details**: Prozess-IDs, Priorität und weitere Angaben.
- **Dienste**: Dienste schnell starten und beenden.

### Microsoft Management Console (MMC) Snap-Ins

| Werkzeug | Befehl | Verwendung |
|---|---|---|
| Ereignisanzeige | `eventvwr.msc` | System-, Anwendungs- und Sicherheitsprotokolle; Fehler und Warnungen |
| Datenträgerverwaltung | `diskmgmt.msc` | Datenträger initialisieren, partitionieren, formatieren, Laufwerksbuchstaben zuweisen, Volumes erweitern |
| Aufgabenplanung | `taskschd.msc` | Geplante Aufgaben anzeigen, erstellen und deaktivieren |
| Geräte-Manager | `devmgmt.msc` | Hardwaregeräte, Treiber aktualisieren, vorherigen Treiber wiederherstellen, deaktivieren |
| Zertifikat-Manager | `certmgr.msc` | Benutzerzertifikate |
| Lokale Benutzer und Gruppen | `lusrmgr.msc` | Lokale Konten und Gruppen (nicht in Home) |
| Leistungsüberwachung | `perfmon.msc` | Leistungsindikatoren, Datensammlersätze, Berichte |
| Gruppenrichtlinien-Editor | `gpedit.msc` | Lokale Richtlinien (ab Pro) |
| Dienste | `services.msc` | Starttyp, Status, Wiederherstellung, Anmeldekonto |
| Computerverwaltung | `compmgmt.msc` | Vereint viele der genannten Werkzeuge in einem Fenster |

### Weitere Hilfsprogramme

- **Systeminformationen** (`msinfo32`): Hardware, Firmware-Modus, Secure-Boot-Status, Treiber, Softwareumgebung.
- **Ressourcenmonitor** (`resmon`): detaillierte CPU-, Arbeitsspeicher-, Datenträger- und Netzwerknutzung pro Prozess, einschließlich der Dateien, die ein Prozess liest.
- **Systemkonfiguration** (`msconfig`): Startoptionen wie den abgesicherten Modus und selektiven Start zur Diagnose.
- **Datenträgerbereinigung** (`cleanmgr`): entfernt temporäre Dateien, alte Updatedateien und den Inhalt des Papierkorbs.
- **Laufwerke defragmentieren und optimieren** (`dfrgui`): defragmentiert HDDs und sendet TRIM an SSDs.
- **Registrierungs-Editor** (`regedit`): die Einstellungsdatenbank. Bearbeiten Sie sie nur mit klaren Anweisungen und einer Sicherung (exportieren Sie zuerst den Schlüssel).

### Grundlagen der Ereignisanzeige

Protokolle sind in **Windows-Protokolle** (Anwendung, Sicherheit, Setup, System) und **Anwendungs- und Dienstprotokolle** unterteilt. Jedes Ereignis besitzt eine Ebene (Informationen, Warnung, Fehler, Kritisch), eine Quelle und eine Ereignis-ID. Filtern Sie nach Ebene und Zeitraum, um herauszufinden, was rund um den Problemzeitpunkt passiert ist. Der **Zuverlässigkeitsverlauf** (`perfmon /rel`) zeigt eine Zeitachse mit Abstürzen, fehlgeschlagenen Updates und Installationen und bietet oft den schnellsten Überblick.

### Remotezugriff auf dieselben Werkzeuge

Die meisten MMC-Snap-Ins können sich mit einem anderen Computer verbinden: Klicken Sie in der Computerverwaltung mit der rechten Maustaste auf den obersten Knoten und wählen Sie **Verbindung mit anderem Computer herstellen**. Ereignisanzeige und Dienste beherrschen dies ebenfalls, sodass Sie den PC einer Person prüfen können, ohne deren Sitzung zu unterbrechen, sofern Sie über die nötigen Rechte verfügen und die Firewall Remoteverwaltung zulässt. PowerShell bietet dasselbe über `Get-WinEvent -ComputerName` oder Remoting mit `Invoke-Command`. Die kostenlosen **Sysinternals**-Tools von Microsoft, wie Process Explorer und Autoruns, liefern noch mehr Details zu Prozessen und allem, was automatisch startet.

## So funktioniert es in der Praxis

```text
1. Task-Manager > Leistung: Arbeitsspeicher um 15:00 bei 92 %; Prozesse: "SyncAgentOld.exe" mit 2,1 GB
2. Task-Manager > Autostart-Apps: SyncAgentOld aktiviert, Auswirkung Hoch -> Deaktivieren
3. Aufgabenplanung (taskschd.msc): Aufgabe "OldBackup-Daily 15:00" -> Deaktivieren,
   mit der Leitung abstimmen, danach löschen und das alte Programm deinstallieren
4. Geräte-Manager: "Bildverarbeitungsgeräte" zeigt den Scanner mit gelbem Warnsymbol
   - Eigenschaften > Treiber: Datum von heute (Update hat generischen Treiber installiert)
   - Vorheriger Treiber -> Scanner funktioniert wieder
5. Ereignisanzeige > System: nach Fehlern von heute filtern -> bestätigt Treiberinstallationsereignis
6. Zuverlässigkeitsverlauf: zeigt das Update und den Scannerfehler am selben Tag
7. Dokumentation: Autostart-App und Aufgabe deaktiviert, Treiber zurückgesetzt; beim Hersteller nach aktuellem Treiber fragen
```

### Dienste und Leistungsüberwachung nutzen

Manche Probleme entstehen durch Dienste, die abstürzen oder in der falschen Reihenfolge starten. Prüfen Sie in `services.msc` den **Starttyp** (Automatisch, Automatisch (Verzögerter Start), Manuell, Deaktiviert), den aktuellen Status sowie die Registerkarte **Wiederherstellung**, auf der sich ein Dienst nach einem Fehler automatisch neu starten lässt. Deaktivieren Sie keine Dienste, die Sie nicht kennen; schlagen Sie sie zuerst nach.

Die **Leistungsüberwachung** erfasst Leistungsindikatoren über die Zeit, etwa `% Processor Time`, `Available MBytes` und `Avg. Disk Queue Length`. Ein **Datensammlersatz** kann sie einen Tag lang protokollieren, was hilfreich ist, wenn ein Problem nur zu bestimmten Zeiten auftritt, wie die nachmittägliche Verlangsamung bei der Finanzanalystin. Der integrierte Bericht **Systemleistung** fasst die aktivsten Prozesse und Ressourcen zusammen.

### Wo Sie zuerst nachsehen sollten

| Symptom | Erstes Werkzeug |
|---|---|
| PC ist genau jetzt langsam | Task-Manager, Ressourcenmonitor |
| Zu bestimmten Zeiten langsam | Aufgabenplanung, Leistungsüberwachung |
| Gerät funktioniert nicht | Geräte-Manager |
| Absturz oder Fehlermeldung | Ereignisanzeige, Zuverlässigkeitsverlauf |
| Datenträger voll oder neuer Datenträger | Datenträgerbereinigung, Datenträgerverwaltung |
| Frage zu Firmware oder Secure Boot | Systeminformationen |

Bestätigen Sie vor Ihrer Abreise gemeinsam mit der betroffenen Person, dass sich der PC zu der Tageszeit, zu der das Problem normalerweise auftritt, normal verhält, und setzen Sie sich eine Erinnerung zur Nachfrage im Ticket für den nächsten Nachmittag.

## Häufige Fehler

- **Systemprozesse im Task-Manager beenden.** Das kann Windows zum Absturz bringen; beenden Sie nur bekannte Benutzeranwendungen.
- **Die Registrierung ohne Sicherung bearbeiten.** Exportieren Sie immer zuerst den Schlüssel.
- **Alle Autostart-Apps blind deaktivieren.** Sicherheits- und Treiberprogramme werden möglicherweise benötigt.
- **Den Zuverlässigkeitsverlauf ignorieren.** Er liefert eine schnelle Zeitachse aller Änderungen.
- **`msconfig` im Diagnose- oder abgesicherten Startmodus belassen.** Stellen Sie ihn wieder auf den normalen Systemstart zurück.

## Prüfungsschwerpunkt

- Nutzen Sie die Registerkarten des Task-Managers, um ressourcenintensive Apps zu finden, zu beenden und Startprogramme zu verwalten.
- Wählen Sie das passende MMC-Snap-In für eine Aufgabe: Ereignisanzeige, Datenträgerverwaltung, Aufgabenplanung, Geräte-Manager, Zertifikat-Manager, Lokale Benutzer und Gruppen, Leistungsüberwachung, Gruppenrichtlinien-Editor.
- Setzen Sie Systeminformationen, Ressourcenmonitor, Systemkonfiguration, Datenträgerbereinigung, Laufwerke optimieren und Registrierungs-Editor angemessen ein.

## Zusammenfassung

- Der Task-Manager zeigt, was aktuell Ressourcen verbraucht und was bei der Anmeldung startet.
- Ereignisanzeige und Zuverlässigkeitsverlauf erklären, was passiert ist.
- Der Geräte-Manager behebt Treiberprobleme einschließlich des Zurücksetzens auf den vorherigen Treiber.
- Aufgabenplanung und Dienste steuern, was automatisch ausgeführt wird.
- Erstellen Sie vor Änderungen in der Registrierung eine Sicherung.
