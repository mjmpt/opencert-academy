---
id: aplus-l-2-3.1
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.1]
lang: de
title: "Häufige Windows-Betriebssystemprobleme beheben"
summary: "So diagnostizieren und beheben Sie Bluescreens, langsame Leistung, Startfehler, häufige Abschaltungen, nicht startende Dienste, abstürzende Anwendungen, Warnungen wegen geringem Arbeitsspeicher, USB- und Profilprobleme, Zeitabweichungen sowie Update-Fehler unter Windows."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/troubleshoot/windows-client/performance/stop-error-or-blue-screen-error-troubleshooting
    title: "Advanced troubleshooting for stop or blue screen errors (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["stop error"]
  - url: https://learn.microsoft.com/en-us/windows-hardware/manufacture/desktop/windows-recovery-environment--windows-re--technical-reference
    title: "Windows Recovery Environment technical reference (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows re"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/sfc
    title: "sfc (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["sfc"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Nach einem Wochenende voller Updates füllt sich die Warteschlange des Helpdesks: Ein PC hängt in einer Bluescreen-Schleife, ein anderer benötigt 15 Minuten für die Anmeldung, ein dritter meldet „Die Anmeldung des Dienstes 'Benutzerprofildienst' ist fehlgeschlagen“, eine Buchhaltungsanwendung stürzt beim Start ab und mehrere Nutzende sehen die falsche Uhrzeit, was ihren Zugriff auf das Intranet unterbricht. Jedes Problem hat eine typische Ursache und einen bewährten Satz an Werkzeugen zur Behebung.
:::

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

:::warning Häufige Fehler
- **Sofort zu „Diesen PC zurücksetzen“ springen**, bevor Treiber-Rollback, Update-Deinstallation oder Systemwiederherstellung versucht wurden.
- **Profilordner ohne Datensicherung löschen.**
- **Den Stoppcode ignorieren.** Er grenzt die Suche sofort ein.
- **Den Start im abgesicherten Modus in msconfig aktiviert lassen.**
- **Die Uhrzeit auf jedem PC manuell korrigieren**, statt die Zeitquelle zu berichtigen.
:::

:::exam-lens Prüfungsschwerpunkt
- Bluescreens, Langsamkeit, Startprobleme, Abschaltungen, Dienstfehler, App-Abstürze, wenig Arbeitsspeicher, USB-Probleme, Profilfehler, Zeitabweichungen und Update-Fehler diagnostizieren.
- Maßnahmen in einer sinnvollen Reihenfolge wählen: Neustart, Abgesicherter Modus, Rollback, Systemwiederherstellung, Reparaturwerkzeuge, Starthilfe, Zurücksetzen, neues Image.
- WinRE, Ereignisanzeige, Zuverlässigkeitsverlauf, sfc, DISM und w32tm einsetzen.
:::

## Zusammenfassung

- Notieren Sie Symptom und Stoppcode, bevor Sie etwas ändern.
- Nutzen Sie zuerst die am wenigsten eingreifende Maßnahme; sichern Sie vor einem Zurücksetzen.
- Der abgesicherte Modus isoliert Treiber und Autostart-Einträge.
- Profile, Zeitsynchronisierung und veraltete Laufwerkszuordnungen verursachen viele Anmeldeprobleme.
- WinRE bietet Reparaturoptionen, wenn Windows nicht mehr startet.

## Anmeldeverzögerungen anhand von Belegen diagnostizieren

Bei einem Ticket über eine lange Anmeldung notieren Sie, ob die Verzögerung vor oder nach dem Anzeigen des Desktops auftritt. Fragen Sie, ob ein oder alle Konten auf demselben PC betroffen sind. So unterscheiden Sie ein Profil- oder Benutzer-Richtlinienproblem von einem geräteweiten Startproblem. Löschen Sie kein Profil und deaktivieren Sie keine Sicherheitssoftware, nur um eine schnellere Anmeldung zu testen.

In diesem Fall bleibt der Desktop nach der Anmeldung mehrere Minuten leer. Danach erscheint er mit einem getrennten Projektlaufwerk. Ein Richtlinienbericht zeigt eine Zuordnung zu einem außer Betrieb genommenen Dateiserver. Im Systemprotokoll gibt es keine wiederholten Startfehler, und ein Testkonto meldet sich am selben PC schnell an. Die Belege sprechen für die Verarbeitung der Benutzerrichtlinie und die veraltete Zuordnung. Erfassen Sie Bericht und Zuordnungsnamen im Ticket. Bitten Sie die zuständige Person, die Zuordnung zu korrigieren oder zu entfernen. Vergleichen Sie danach die Anmeldezeit. Bleibt die Verzögerung bestehen, behalten Sie die bisherigen Belege und prüfen weitere Ursachen, statt die Änderung vorschnell als Lösung zu melden.

Das ist eine Diagnosefolge und kein Auftrag, jeden langsamen PC zu verändern. Vergleichen Sie betroffene und nicht betroffene Konten und notieren Sie, seit wann das Symptom besteht. Begann es nach einem Treiber- oder Windows-Update, prüfen Sie, ob weitere Geräte mit derselben Änderung betroffen sind. Ein geräteübergreifendes Muster spricht für eine gemeinsame Ursache.

Bei einem Bluescreen-Ticket erfassen Sie Stoppcode, gegebenenfalls genannten Treiber, Absturzzeit und ob der abgesicherte Modus startet. Ein wiederholbarer Stoppcode nach einem Treiberupdate macht ein Rollback prüfenswert. Ein Treiberdateiname allein beweist jedoch keinen Fehler. Bewahren Sie Speicherabbild- und Ereignisdetails für eine Eskalation auf.

:::predict Welcher Befund spricht in diesem Fall am stärksten für eine Verzögerung durch eine Benutzerrichtlinie?
Belege: Ein Konto wartet bei der Anmeldung mehrere Minuten, ein Testkonto meldet sich am selben PC schnell an, und der Richtlinienbericht des betroffenen Kontos nennt eine Laufwerkszuordnung zu einem stillgelegten Server. Diese Zuordnung kann die Verarbeitung der Benutzerrichtlinie verzögern. Vergleichen Sie die Anmeldung erneut, nachdem die zuständige Person die Zuordnung entfernt oder korrigiert hat, und halten Sie das Ergebnis im Ticket fest.
:::

```oca-lab
{
  "id": "aplus-c2-3-1-signin-triage",
  "type": "branch",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Eine Person meldet eine lange Anmeldezeit. Was vergleichen Sie zuerst?",
      "choices": [
        {
          "label": "Ein Testkonto auf diesem PC und das Konto der Person auf einem anderen PC testen",
          "next": "compare",
          "outcome": "Sie erhalten Hinweise darauf, ob das Symptom dem Konto oder dem Gerät folgt.",
          "verdict": "best",
          "explain": "Ein kontrollierter Vergleich grenzt den Umfang vor einer eingreifenden Reparatur ein."
        },
        {
          "label": "Das Profil der Person sofort zurücksetzen",
          "outcome": "Profildaten und ursprüngliche Belege könnten verloren gehen.",
          "verdict": "avoid",
          "explain": "Erfassen Sie den Umfang und schützen Sie das vorhandene Profil, bevor Sie eine Profilreparatur erwägen."
        }
      ]
    },
    "compare": {
      "prompt": "Die Verzögerung betrifft eine Person, und der Richtlinienbericht nennt einen stillgelegten Server für ein zugeordnetes Laufwerk. Was folgt?",
      "choices": [
        {
          "label": "Den PC neu aufsetzen",
          "outcome": "Eine geräteweite Reparatur passt nicht zu einem kontospezifischen Symptom.",
          "verdict": "avoid",
          "explain": "Wählen Sie eine Maßnahme, die zum beobachteten Umfang passt."
        },
        {
          "label": "Zuordnung dokumentieren, zuständige Person um Korrektur bitten und erneut testen",
          "outcome": "Die Ursache wird anhand eines Vorher-Nachher-Vergleichs der Anmeldung geprüft.",
          "verdict": "best",
          "explain": "Nutzen Sie die Belege für eine gezielte Korrektur und prüfen Sie das Ergebnis."
        }
      ]
    }
  },
  "title": "Eine verzögerte Anmeldung eingrenzen"
}
```
