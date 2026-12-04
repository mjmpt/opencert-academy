---
id: aplus-l-2-3.1
exam: aplus
lang: de
title: "Häufige Windows-Betriebssystemprobleme beheben"
summary: "So diagnostizieren und beheben Sie Bluescreens, langsame Leistung, Startfehler, häufige Abschaltungen, nicht startende Dienste, abstürzende Anwendungen, Warnungen wegen geringem Arbeitsspeicher, USB- und Profilprobleme, Zeitabweichungen sowie Update-Fehler unter Windows."
---

## Szenario

Nach einem Wochenende voller Updates füllt sich die Warteschlange des Helpdesks: Ein PC hängt in einer Bluescreen-Schleife, ein anderer benötigt 15 Minuten für die Anmeldung, ein dritter meldet „Die Anmeldung des Dienstes 'Benutzerprofildienst' ist fehlgeschlagen“, eine Buchhaltungsanwendung stürzt beim Start ab und mehrere Nutzende sehen die falsche Uhrzeit, was ihren Zugriff auf das Intranet unterbricht. Jedes Problem hat eine typische Ursache und einen bewährten Satz an Werkzeugen zur Behebung.

## Was Sie wissen müssen

### Häufige Symptome und erste Schritte

| Symptom | Wahrscheinliche Ursachen | Erste Schritte |
|---|---|---|
| Bluescreen (Stoppfehler) | Fehlerhafter Treiber, Hardwaredefekt, beschädigte Systemdateien | Stoppcode notieren; Abgesicherter Modus; Treiber zurücksetzen oder aktualisieren; Arbeitsspeicher und Datenträger prüfen |
| Langsame Leistung | Zu viele Autostart-Apps, wenig RAM, voller Datenträger, Schadsoftware, ausfallendes Laufwerk | Task-Manager, Autostart-Apps, Speicheroptimierung, Scan, Laufwerkszustand prüfen |
| Startfehler / kein Betriebssystem gefunden | Startreihenfolge, beschädigte Startdateien, ausgefallenes Laufwerk | WinRE Starthilfe, Firmware prüfen, `bootrec`, `bcdboot` |
| Häufige Abschaltungen | Überhitzung, Stromversorgung, Schnellstart- oder Treiberprobleme | Temperaturen, Ereignisprotokoll Kernel-Power, Energieeinstellungen |
| Dienste starten nicht | Abhängigkeit fehlgeschlagen, falsches Konto, beschädigte Dateien | `services.msc`, Ereignisanzeige, Registerkarte Abhängigkeiten |
| Anwendungen stürzen ab | Inkompatibles Update, beschädigte Installation, fehlende Laufzeitkomponente | Ereignisanzeige Anwendungsprotokoll, reparieren oder neu installieren, Kompatibilitätsmodus |
| Warnungen wegen wenig Arbeitsspeicher | Zu viele Apps, Speicherleck, zu kleine Auslagerungsdatei | Task-Manager, fehlerhafte App schließen oder aktualisieren, Auslagerungsdatei prüfen |
| USB-Gerät wird nicht erkannt | Treiber, Stromversorgung, Anschluss, Kabel | Anderen Anschluss testen, Geräte-Manager, selektives USB-Energiesparen |
| Profil lädt nicht / temporäres Profil | Beschädigtes Profil, Registrierungsschlüssel, Datenträgerfehler | Als Administrator anmelden, Schlüssel ProfileList prüfen, Profil neu aufbauen |
| Zeitabweichung | Zeitdienst, CMOS-Batterie, falsche Zeitzone | `w32tm /resync`, Zeitzone, Firmware-Uhr |
| Updates schlagen fehl | Beschädigter Komponentenspeicher, wenig Speicherplatz, ausstehender Neustart | Problembehandlung, DISM, sfc, Speicherplatz freigeben |
| Träge Anmeldung | Netzlaufwerkszuordnungen, GPO-Verarbeitung, große Profile | `gpresult`, Ereignisprotokolle, veraltete Zuordnungen entfernen |

### Reparaturwerkzeuge nach Eingriffstiefe geordnet

1. **Neustart** (bereinigt temporäre Zustände).
2. **Abgesicherter Modus (Safe Mode)** (nur Basistreiber), um zu testen, ob ein Treiber oder ein Autostart-Eintrag das Problem verursacht.
3. **Treiber zurücksetzen (Roll back)** im Geräte-Manager oder ein kürzlich installiertes Update **deinstallieren** unter Einstellungen > Windows Update > Updateverlauf.
4. **Systemwiederherstellung (System Restore)** auf einen früheren Wiederherstellungspunkt (behält persönliche Dateien bei, setzt Systemänderungen und nach dem Punkt installierte Apps zurück).
5. **`sfc /scannow`** und **`DISM /RestoreHealth`** zur Reparatur von Systemdateien.
6. **Starthilfe (Startup Repair)** in WinRE bei Startproblemen.
7. **Diesen PC zurücksetzen (Reset this PC)** (Dateien beibehalten oder alles entfernen).
8. **Neues Image aufspielen (Reimage)** aus dem Standard-Image.

Arbeiten Sie von der am wenigsten eingreifenden Option zur tiefgreifendsten und sichern Sie vor einem Zurücksetzen immer die Daten.

### Windows-Wiederherstellungsumgebung (WinRE)

Sie erreichen WinRE, indem Sie beim Auswählen von „Neu starten“ die Umschalttaste gedrückt halten, nach wiederholten fehlgeschlagenen Startvorgängen oder über Installationsmedien. Optionen: Starthilfe, Systemwiederherstellung, Updates deinstallieren, Eingabeaufforderung, UEFI-Firmwareeinstellungen, Starteinstellungen (Abgesicherter Modus) und Diesen PC zurücksetzen.

### Profile

Ein Benutzerprofil enthält die Einstellungen und Dateien einer Person. Kann Windows es nicht laden, erstellt es unter Umständen ein **temporäres Profil**, und die Person sieht einen leeren Desktop. Der Registrierungsschlüssel `HKLM\SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList` führt Profile auf; ein Profileintrag mit der Endung `.bak` weist häufig auf das Problem hin. Standardlösungen sind das Korrigieren des Eintrags oder das Anlegen eines neuen Profils mit anschließendem Kopieren der Daten. Sichern Sie den alten Profilordner immer zuerst.

### Update-Probleme im Detail

Wenn Windows Update wiederholt fehlschlägt, notieren Sie den Fehlercode aus dem Updateverlauf. Geben Sie zunächst Speicherplatz frei, da Funktionsupdates mehrere Dutzend Gigabyte benötigen. Führen Sie die Windows-Update-Problembehandlung aus, gefolgt von `DISM /Online /Cleanup-Image /RestoreHealth` und `sfc /scannow`. Ausstehende Neustarts können neue Installationen blockieren, starten Sie also neu und versuchen Sie es erneut.

## So funktioniert es in der Praxis

**Bluescreen-Schleife nach Updates.**

```text
- Stoppcode: DRIVER_IRQL_NOT_LESS_OR_EQUAL, Datei "netdrv64.sys"
- WinRE > Problembehandlung > Erweiterte Optionen > Starteinstellungen > Abgesicherter Modus -> startet
- Geräte-Manager > Netzwerkadapter > Treiber von gestern > Vorheriger Treiber
- Normal neu starten -> stabil; Treiberupdates für dieses Gerät pausieren; an Hersteller melden
```

**Zeitabweichung.**

```text
C:\> w32tm /query /status
Source: Local CMOS Clock
C:\> w32tm /config /syncfromflags:domhier /update
C:\> w32tm /resync
```

Die PCs synchronisierten sich mit ihrer eigenen lokalen Uhr statt mit der Domäne. Nach der Korrektur funktioniert die Intranet-Anmeldung wieder, weil Kerberos nur einen geringen Zeitunterschied toleriert.

**Buchhaltungsanwendung stürzt ab.** Das Anwendungsprotokoll zeigt nach dem Update einen .NET-Laufzeitfehler. Reparieren Sie die App unter Einstellungen > Apps > Installierte Apps > Ändern > Reparieren, wodurch die fehlende Laufzeitkomponente neu installiert wird.

**Langsame Anmeldung.** `gpresult /h` zeigt die Zuordnung eines Netzlaufwerks zu einem stillgelegten Server, die auf Timeouts wartet. Entfernen Sie die Zuordnung aus der GPO; die Anmeldezeit sinkt auf 30 Sekunden.

### Absturzinformationen auslesen

Windows protokolliert Abstürze an mehreren Stellen: im Systemprotokoll der Ereignisanzeige (BugCheck-Ereignis 1001 nach einem Bluescreen), in Speicherabbilddateien unter `C:\Windows\Minidump` sowie in der Zeitachse des Zuverlässigkeitsverlaufs. Der Stoppcode und die im Speicherabbild genannte Treiberdatei weisen meist direkt auf die Ursache hin. Suchen Sie den Stoppcode in Microsofts Bugcheck-Referenz und den Dateinamen des Treibers, um den Hersteller zu ermitteln. Wiederkehrende Abstürze mit wechselnden Stoppcodes deuten auf Hardwareprobleme hin, insbesondere beim Arbeitsspeicher oder bei der Stromversorgung.

Verfassen Sie nach einer Welle von Update-Tickets einen kurzen Eintrag in der Wissensdatenbank mit der Update-Nummer, dem Symptom und der Lösung und informieren Sie das Team. Die nächste Fachkraft, die denselben Stoppcode sieht, behebt ihn dann in Minuten, statt wieder von vorn anzufangen.

Verknüpfen Sie diesen Eintrag direkt aus dem Ticket.

## Häufige Fehler

- **Sofort zu „Diesen PC zurücksetzen“ springen**, bevor Treiber-Rollback, Update-Deinstallation oder Systemwiederherstellung versucht wurden.
- **Profilordner ohne Datensicherung löschen.**
- **Den Stoppcode ignorieren.** Er grenzt die Suche sofort ein.
- **Den Start im abgesicherten Modus in msconfig aktiviert lassen.**
- **Die Uhrzeit auf jedem PC manuell korrigieren**, statt die Zeitquelle zu berichtigen.

## Prüfungsschwerpunkt

- Bluescreens, Langsamkeit, Startprobleme, Abschaltungen, Dienstfehler, App-Abstürze, wenig Arbeitsspeicher, USB-Probleme, Profilfehler, Zeitabweichungen und Update-Fehler diagnostizieren.
- Maßnahmen in einer sinnvollen Reihenfolge wählen: Neustart, Abgesicherter Modus, Rollback, Systemwiederherstellung, Reparaturwerkzeuge, Starthilfe, Zurücksetzen, neues Image.
- WinRE, Ereignisanzeige, Zuverlässigkeitsverlauf, sfc, DISM und w32tm einsetzen.

## Zusammenfassung

- Notieren Sie Symptom und Stoppcode, bevor Sie etwas ändern.
- Nutzen Sie zuerst die am wenigsten eingreifende Maßnahme; sichern Sie vor einem Zurücksetzen.
- Der abgesicherte Modus isoliert Treiber und Autostart-Einträge.
- Profile, Zeitsynchronisierung und veraltete Laufwerkszuordnungen verursachen viele Anmeldeprobleme.
- WinRE bietet Reparaturoptionen, wenn Windows nicht mehr startet.
