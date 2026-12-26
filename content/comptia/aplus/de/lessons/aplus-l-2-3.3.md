---
id: aplus-l-2-3.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-3.3]
lang: de
title: "Probleme mit mobilen Betriebssystemen und Apps beheben"
summary: "So beheben Sie mobile Apps, die abstürzen oder nicht laden, langsame Geräte, schnelle Akkuentladung, fehlgeschlagene Updates, Verbindungsprobleme, Probleme mit der Bildschirmdrehung, AirDrop- oder Freigabeprobleme sowie Synchronisationsfehler unter iOS, iPadOS und Android."
origin: ai-draft
sources:
  - url: https://support.apple.com/guide/iphone/welcome/ios
    title: "iPhone User Guide (Apple Support)"
    checked: 2026-11-24
    expect: ["iphone"]
  - url: https://support.google.com/android/answer/9059108
    title: "Share a mobile connection by hotspot or tethering on Android (Google)"
    checked: 2026-11-24
    expect: ["hotspot"]
  - url: https://learn.microsoft.com/en-us/intune/intune-service/fundamentals/what-is-intune
    title: "What is Microsoft Intune (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["intune"]
  - url: https://support.google.com/android/answer/7665064?hl=en
    title: "Find problem apps by rebooting to safe mode on Android (Android Help)"
    checked: 2026-12-26
    expect: ["safe mode"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Am Montag melden mehrere Außendienstmitarbeitende Smartphone-Probleme: Die Zeiterfassungs-App schließt sich sofort nach dem Öffnen, ein iPad dreht den Bildschirm nicht, ein Android-Smartphone ist langsam und heiß, ein iPhone hat seit Freitag keine E-Mails mehr synchronisiert und ein Tablet meldet, dass es das neueste Betriebssystem-Update nicht installieren kann. Die meisten mobilen Softwareprobleme lassen sich in wenigen Minuten mit einer festen Prüfreihenfolge lösen.
:::

## Was Sie wissen müssen

### Eine Standard-Reihenfolge

1. **Neu starten**: Zuerst die App beenden (Force Close) und dann das Gerät neu starten.
2. **Verbindung prüfen**: WLAN oder mobile Daten, Flugmodus, VPN.
3. **Speicherplatz prüfen**: Voller Speicher verursacht Abstürze, fehlgeschlagene Updates und Synchronisationsprobleme.
4. **App und Betriebssystem aktualisieren**.
5. **Berechtigungen und Einstellungen prüfen**: Hintergrundaktualisierung, Zugriff auf mobile Daten, Benachrichtigungen.
6. **App-Cache oder App-Daten leeren** (Android) oder die App **auslagern und neu installieren** (iOS).
7. **Netzwerkeinstellungen zurücksetzen** bei Verbindungsproblemen.
8. **Auf Werkseinstellungen zurücksetzen (Factory Reset)** als letztes Mittel, nach einer Datensicherung.

### Häufige Probleme

| Problem | Wahrscheinliche Ursachen | Lösungen |
|---|---|---|
| App stürzt ab oder lädt nicht | Veraltete App, OS-Inkompatibilität, beschädigter Cache, wenig Speicherplatz | App aktualisieren, Cache leeren, neu installieren, Speicherplatz freigeben |
| Langsames Gerät | Wenig Speicherplatz, viele Hintergrund-Apps, altes OS, Hitze | Speicherplatz freigeben, neu starten, aktualisieren, Apps schließen |
| Akku entlädt sich schnell | Apps im Hintergrund, schlechtes Signal, heller Bildschirm, alter Akku | Akkuverbrauch nach App prüfen, Hintergrundaktivität begrenzen, Batteriezustand prüfen |
| OS-Update schlägt fehl | Wenig Speicherplatz, schwacher Akku, nicht unterstütztes Gerät, schlechtes Netzwerk | Speicherplatz freigeben, aufladen, WLAN nutzen, Geräteunterstützung prüfen |
| Keine Bildschirmdrehung | Ausrichtungssperre aktiv, App unterstützt keine Drehung | Kontrollzentrum oder Schnelleinstellungen umschalten |
| E-Mails synchronisieren nicht | Passwort geändert, Konto erfordert erneute Anmeldung, Hintergrundaktualisierung aus, mobile Daten blockiert | Anmeldedaten neu eingeben, Einstellungen prüfen, MDM-Profil prüfen |
| Keine Verbindung zum WLAN | Falsches Passwort, Captive Portal, gespeichertes Netzwerk beschädigt | Netzwerk ignorieren und neu verbinden, Portal akzeptieren |
| Bluetooth-Zubehör verbindet sich nicht | Veraltete Kopplung, schwacher Akku | Gerät ignorieren und neu koppeln |
| AirDrop / Nearby Share funktioniert nicht | WLAN oder Bluetooth aus, Sichtbarkeitseinstellungen, MDM-Einschränkung | Funkmodule aktivieren, Sichtbarkeit einstellen, Richtlinie prüfen |
| Zufällige Neustarts | Fehlerhafte App, OS-Fehler, Batteriezustand | Aktualisieren, kürzlich installierte Apps entfernen, Akku prüfen |

### Besonderheiten bei Android und iOS

- **Android**: Einstellungen > Apps > [App] > Speicher > **Cache leeren** oder **Speicherinhalt löschen**; der **Abgesicherte Modus** (Ausschalten lange drücken) startet ohne Drittanbieter-Apps, um zu testen, ob eine App das Problem verursacht.
- **iOS und iPadOS**: Einstellungen > Allgemein > iPhone-Speicher > [App] > **App auslagern** (behält Daten bei) oder **App löschen**; Einstellungen > Allgemein > iPhone übertragen/zurücksetzen > **Netzwerkeinstellungen zurücksetzen**.

### Verwaltete Geräte

Auf MDM-verwalteten Geräten steuern Profile E-Mail, WLAN und VPN. Fehlt ein Profil oder ist es abgelaufen, synchronisieren Sie das Gerät über die Unternehmensportal-App neu mit dem MDM oder entfernen und registrieren Sie es erneut. Compliance-Regeln können den Zugriff blockieren, wenn das Betriebssystem veraltet ist.

### Eskalation an den Hersteller

Wenn eine App nach einem Update bei allen Nutzenden fehlschlägt, liegt die Ursache meist in der App oder ihrem Backend-Dienst, nicht auf den Geräten. Prüfen Sie die Statusseite und die Versionshinweise des Anbieters, sammeln Sie App-Version, Betriebssystemversion und die genaue Fehlermeldung und eröffnen Sie ein Ticket beim Anbieter. In der Zwischenzeit kann das MDM die vorherige App-Version auf den Geräten belassen oder das Update verzögern. Informieren Sie betroffene Nutzende über das bekannte Problem und den Workaround, damit sie nicht ständig die App neu installieren oder Geräte zurücksetzen.

### Datensicherungen vor dem Zurücksetzen

Prüfen Sie vor jedem Zurücksetzen, was gesichert ist. Auf iPhones und iPads deckt iCloud-Backup oder ein Computer-Backup Einstellungen und App-Daten ab; auf Android deckt die Google-Sicherung viele Einstellungen und App-Daten ab. Unternehmensdaten in verwalteten Apps liegen meist im Cloud-Dienst, lokale Dateien in manchen Apps jedoch möglicherweise nicht. Klären Sie das mit der nutzenden Person, insbesondere bei Fotos, Notizen und Zwei-Faktor-Authenticator-Apps, die eventuell zuerst auf das neue Gerät übertragen werden müssen.

## So funktioniert es in der Praxis

```text
Zeiterfassungs-App stürzt ab (Android):
  - App wurde am Samstag auf v5 aktualisiert; benötigt Android 13; Telefon läuft auf Android 12 ohne Update
  - Kurzfristig: Anbieter stellt vorherige Version über MDM bereit; langfristig: Gerät ersetzen

iPad dreht sich nicht:
  - Kontrollzentrum: Ausrichtungssperre ein -> aus; in Fotos testen

Android-Smartphone langsam und heiß:
  - Speicher zu 98 % voll; Akkuverbrauch: ein Spiel verbraucht 40 % im Hintergrund
  - Spiel entfernen (gemäß Richtlinie nicht erlaubt), Speicherplatz freigeben, neu starten -> normal

iPhone synchronisiert keine E-Mails:
  - Einstellungen zeigen "Account error: password required" nach Passwortänderung am Freitag
  - Neues Passwort eingeben; E-Mails synchronisieren; weitere Apps mit demselben Konto prüfen

Tablet kann Update nicht installieren:
  - 1,2 GB frei; Update benötigt 6 GB; ungenutzte Apps auslagern und alte Videos löschen; auf 50 % laden; im WLAN wiederholen
```

### Zuerst Informationen sammeln

Stellen Sie Nutzenden stets dieselben kurzen Fragen: Wann hat es angefangen, was hat sich geändert (Updates, neue Apps, Passwortänderung), tritt es sowohl im WLAN als auch über mobile Daten auf und betrifft es nur eine App? Prüfen Sie in der MDM-Konsole die Betriebssystemversion, den Compliance-Status und den letzten Check-in des Geräts. Viele Tickets lassen sich bereits durch die Antwort auf „Was hat sich geändert?“ lösen, etwa eine Passwortänderung am Freitag, noch bevor Sie das Gerät anfassen.

Schließen Sie jedes Ticket mit der Ursache, nicht nur mit der Maßnahme. Eine Notiz wie „Speicher voll, Videos ausgelagert“ hilft, Muster zu erkennen, etwa Geräte mit zu wenig Speicherplatz für die heute vom Team genutzten Apps.

Besprechen Sie diese Muster monatlich mit der Teamleitung und lassen Sie sie in die nächste Beschaffungsentscheidung einfließen.

Kleine Notizen dieser Art werden über Monate hinweg zu belastbaren Belegen für Budgetanträge und Richtlinienänderungen.

:::warning Häufige Fehler
- **Sofort auf Werkseinstellungen zurücksetzen.** Testen Sie zuerst die weniger eingreifenden Schritte und sichern Sie vor jedem Zurücksetzen die Daten.
- **Speicherplatz ignorieren.** Voller Speicher verursacht viele Abstürze und Update-Fehler.
- **App-Speicher statt Cache leeren** unter Android, wodurch lokale Daten gelöscht werden.
- **Passwortänderungen vergessen**, wenn die E-Mail-Synchronisierung stoppt.
- **OS-Updates über lange Zeit blockieren**, was zu App-Inkompatibilität führt.
:::

:::exam-lens Prüfungsschwerpunkt
- Abstürzende oder nicht ladende Apps, langsame Leistung, schnelle Akkuentladung, Update-Fehler, fehlende Drehung, Verbindungs- und Synchronisationsprobleme beheben.
- Standardschritte anwenden: Neustart, Update, Berechtigungen, Speicherplatz, Cache, Neuinstallation, Zurücksetzen der Netzwerkeinstellungen, Werkseinstellungen.
- Unterschiede zwischen Android und iOS sowie Auswirkungen von MDM-Profilen kennen.
:::

## Zusammenfassung

- Starten Sie zuerst neu und prüfen Sie Verbindung, Speicherplatz und Updates.
- Leeren Sie den Cache (Android) oder lagern Sie die App aus (iOS), bevor Sie neu installieren.
- Passwortänderungen unterbrechen die E-Mail-Synchronisierung, bis das neue Passwort eingegeben wird.
- Die Ausrichtungssperre verursacht die meisten Tickets zu „Bildschirm dreht nicht“.
- Das Zurücksetzen auf Werkseinstellungen ist der letzte Schritt, nach einer Datensicherung.

## Diagnosebeispiel: App-Absturz nach einem Update

Eine Außendienstkraft meldet, dass sich die Zeiterfassungs-App direkt nach dem Start schließt. Erfassen Sie vor einer Neuinstallation Gerätemodell, Betriebssystemversion, App-Version, genaue Fehlerzeit und ob dasselbe Problem auf einem anderen verwalteten Smartphone auftritt. Fragen Sie, was geändert wurde und ob der Fehler sowohl im WLAN als auch über mobile Daten auftritt. So bleibt die Diagnose am tatsächlichen Bericht orientiert und unterscheidet ein einzelnes Gerät von einem Fehler, der viele Personen nach einer Veröffentlichung betrifft.

In diesem Beispiel wurde die App am Samstag aktualisiert. Das Smartphone kann die neuere Betriebssystemversion nicht installieren, und zwei weitere Personen mit derselben Betriebssystemversion melden denselben Absturz. Es ist genügend Speicher frei und andere Apps starten normal. Das macht einen einzelnen beschädigten Cache weniger wahrscheinlich und ist ein sinnvoller Hinweis auf App- und Betriebssystemkompatibilität für die Eskalation. Notieren Sie Versionen und reproduzierbares Symptom. Prüfen Sie über den freigegebenen Supportprozess die veröffentlichten Status- oder Versionshinweise des App-Anbieters und fragen Sie die Anwendungsverantwortlichen, ob eine unterstützte ältere Version oder eine Umgehungslösung verfügbar ist. Installieren Sie kein Paket aus einer nicht freigegebenen Quelle und versprechen Sie nicht, dass eine Neuinstallation ein gemeinsames Kompatibilitätsproblem behebt.

Ist nur dieses Smartphone betroffen, beginnen Sie mit reversiblen Prüfungen: App und Gerät neu starten, Verbindung prüfen, freien Speicher kontrollieren und verwaltete App- sowie Betriebssystemversion bestätigen. Wenn die Verwaltungsrichtlinie es erlaubt, leeren Sie nur den App-Cache oder installieren Sie die App über den genehmigten Store oder Verwaltungskanal neu. Fragen Sie vor dem Löschen von App-Daten, was lokal gespeichert ist, und bestätigen Sie Sicherung oder Synchronisierung. Prüfen Sie nach jeder Änderung erneut den ursprünglichen Ablauf. Ein erfolgreicher App-Start genügt nicht, wenn die Person weiterhin keine Zeiterfassung absenden kann. Prüfen Sie den betroffenen Arbeitsablauf und dokumentieren Sie das Ergebnis.

:::predict Welche Beobachtung lenkt die Untersuchung am stärksten von diesem einzelnen Smartphone auf ein Kompatibilitätsproblem der App?
Belege: Der Absturz begann nach dem App-Update, das Gerät kann das neuere Betriebssystem nicht installieren, und weitere Personen mit demselben Betriebssystem melden den Fehler, während andere Apps funktionieren. Übereinstimmende Berichte stützen die Eskalation an die Anwendungsverantwortlichen, beweisen aber nicht den genauen Fehler.
:::

```oca-lab
{
  "id": "aplus-c2-3-3-mobile-triage",
  "type": "branch",
  "start": "reports",
  "nodes": {
    "reports": {
      "prompt": "Mehrere Personen melden denselben App-Absturz nach einem App-Update. Was ist der nächste sinnvolle Schritt?",
      "choices": [
        {
          "label": "App- und Betriebssystemversion, genaues Symptom und Zeitpunkt erfassen und an die Anwendungsverantwortlichen eskalieren",
          "next": "shared",
          "outcome": "Ein gemeinsames Muster wird für die Kompatibilitätsprüfung dokumentiert.",
          "verdict": "best",
          "explain": "Übereinstimmende Berichte benötigen Versionsbelege und eine zuständige Stelle, die unterstützte Versionen bestätigen kann."
        },
        {
          "label": "Alle Smartphones auf Werkseinstellungen zurücksetzen",
          "outcome": "Eine eingreifende Maßnahme wird ohne gerätespezifische Belege erwogen.",
          "verdict": "avoid",
          "explain": "Beginnen Sie mit eingegrenzten, reversiblen Prüfungen und schützen Sie die Daten der Nutzenden."
        }
      ]
    },
    "shared": {
      "prompt": "Auf einem Smartphone ist außerdem nur sehr wenig Speicher frei. Was sollte die zuständige Person tun?",
      "choices": [
        {
          "label": "Annehmen, dass der Speicherplatzmangel alle App-Abstürze erklärt",
          "outcome": "Die Belege erklären die übrigen Berichte nicht.",
          "verdict": "avoid",
          "explain": "Übertragen Sie einen lokalen Befund nicht auf die ganze Gruppe."
        },
        {
          "label": "Speicher sicher freigeben, lokale Daten schützen und denselben Ablauf erneut testen",
          "outcome": "Das einzelne Gerät hat ein prüfbares lokales Problem, während der gemeinsame App-Bericht weiter eskaliert bleibt.",
          "verdict": "best",
          "explain": "Halten Sie gemeinsame und gerätespezifische Belege auseinander."
        }
      ]
    }
  },
  "title": "Fehler nach einem App-Update untersuchen"
}
```
