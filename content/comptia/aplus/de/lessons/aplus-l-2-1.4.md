---
id: aplus-l-2-1.4
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-1.4]
lang: de
title: "Programme und Optionen der Systemsteuerung in Windows 10 und 11"
summary: "Welche Applets der Systemsteuerung weiterhin genutzt werden und warum: Internetoptionen, Geräte und Drucker, Programme und Features, Netzwerk- und Freigabecenter, System, Windows Defender Firewall, Mail, Sound, Benutzerkonten, Geräte-Manager, Indizierungsoptionen, Verwaltung, Explorer-Optionen, Energieoptionen und Erleichterte Bedienung."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows/security/operating-system-security/network-security/windows-firewall/
    title: "Windows Firewall overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["windows firewall"]
  - url: https://learn.microsoft.com/en-us/windows-server/storage/file-server/file-server-smb-overview
    title: "SMB overview (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["smb"]
  - url: https://www.comptia.org/en-us/certifications/a/core-2-v15/
    title: "CompTIA A+ Core 2 (V15) exam page"
    checked: 2026-11-24
    expect: ["220-1202"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Im Helpdesk gehen innerhalb einer Stunde vier Anfragen ein: Eine Mitarbeiterin möchte ausgeblendete Dateinamenerweiterungen sehen, um einen verdächtigen Anhang mit „.pdf.exe“ erkennen zu können; der Laptop eines Kollegen wechselt während langer Präsentationen in den Energiesparmodus; ein dritter Anwender muss ein altes Buchhaltungs-Add-In deinstallieren; und eine vierte Person meldet, dass die Suche keine E-Mails mehr findet. Microsoft verlagert Einstellungen fortlaufend in die Einstellungen-App, doch viele dieser Aufgaben lassen sich nach wie vor am schnellsten oder ausschließlich in der **Systemsteuerung** erledigen.
:::

## Was Sie wissen müssen

### Systemsteuerung öffnen

Geben Sie `control` in Ausführen (Win + R) ein oder suchen Sie nach Systemsteuerung. Stellen Sie **Anzeige** auf **Große Symbole** um, damit alle Applets sichtbar sind. Viele Applets lassen sich auch direkt per Befehl starten, etwa `appwiz.cpl`, `ncpa.cpl` und `powercfg.cpl`.

### Applets und ihre Verwendung

| Applet | Befehl | Häufige Aufgaben |
|---|---|---|
| Internetoptionen | `inetcpl.cpl` | Proxy-Einstellungen, Sicherheitszonen, Löschen zwischengespeicherter Daten, Zertifikate einiger Anwendungen |
| Geräte und Drucker | `control printers` | Drucker hinzufügen, Standarddrucker festlegen, Druckereigenschaften |
| Programme und Features | `appwiz.cpl` | Programme deinstallieren oder reparieren, Windows-Features aktivieren oder deaktivieren |
| Netzwerk- und Freigabecenter | `control /name Microsoft.NetworkAndSharingCenter` | Netzwerkprofil anzeigen, Adaptereinstellungen, Freigabeoptionen |
| Netzwerkverbindungen | `ncpa.cpl` | Adaptereigenschaften, statische IP, Adapter deaktivieren/aktivieren |
| System | `sysdm.cpl` (Systemeigenschaften) | Computername, Domänenbeitritt, Remoteeinstellungen, Leistung, Umgebungsvariablen |
| Windows Defender Firewall | `firewall.cpl` | Apps zulassen, erweiterte Regeln |
| Mail | (Mail-Applet) | Outlook-Profile |
| Sound | `mmsys.cpl` | Wiedergabe- und Aufnahmegeräte, Standardgeräte |
| Benutzerkonten | `control userpasswords2` oder `netplwiz` | Lokale Konten, Einstellungen für automatische Anmeldung |
| Geräte-Manager | `devmgmt.msc` | Treiber und Geräte |
| Indizierungsoptionen | `control srchadmin.dll` | Indizierte Orte, Index neu erstellen |
| Verwaltung | (Windows-Tools) | Verknüpfungen zu MMC-Werkzeugen |
| Explorer-Optionen | `control folders` | Ausgeblendete Dateien und Dateinamenerweiterungen anzeigen, Datenschutzeinstellungen |
| Energieoptionen | `powercfg.cpl` | Energiesparpläne, Energiesparmodus, Aktion beim Zuklappen, Ruhezustand |
| Erleichterte Bedienung / Barrierefreiheit | `control access.cpl` | Sprachausgabe, Bildschirmlupe, hoher Kontrast, Tastaturoptionen |

### Explorer-Optionen

Auf der Registerkarte **Ansicht**: **Ausgeblendete Dateien, Ordner und Laufwerke** anzeigen und das Häkchen bei **Erweiterungen bei bekannten Dateitypen ausblenden** entfernen. Das Anzeigen von Erweiterungen hilft Benutzenden, gefährliche doppelte Erweiterungen zu erkennen. Das Anzeigen geschützter Systemdateien wird nur selten benötigt und sollte anschließend wieder ausgeschaltet werden.

### Energieoptionen

Energiesparpläne (Ausbalanciert, Energiesparmodus, auf manchen Geräten Höchstleistung) legen fest, wann der Bildschirm ausgeschaltet wird und wann der PC in den Energiesparmodus wechselt. Zu den erweiterten Einstellungen gehören **Aktion beim Zuklappen**, **Einstellung für selektives USB-Energiesparen**, **Festplatte ausschalten nach** und die Aktion beim Drücken des **Netzschalters**. Der **Ruhezustand** (Hibernate) speichert den Arbeitsspeicher auf dem Datenträger und schaltet das Gerät vollständig aus; der **Energiesparmodus** (Sleep) hält den Arbeitsspeicher unter Strom; **Schnellstart** ist eine Mischung aus Herunterfahren und Ruhezustand, die verhindern kann, dass manche Änderungen vor einem vollständigen Neustart greifen.

### Indizierungsoptionen

Der Suchindex umfasst ausgewählte Speicherorte und Inhalte wie E-Mails. Wenn Suchergebnisse fehlen, prüfen Sie die einbezogenen Orte und nutzen Sie **Erweitert > Neu erstellen**. Die Neuerstellung dauert eine Weile und beansprucht Systemressourcen.

### Programme und Features

Desktop-Programme deinstallieren und reparieren. **Windows-Features aktivieren oder deaktivieren** schaltet Komponenten wie Hyper-V, Windows Sandbox, SMB 1.0 (veraltet, unsicher; deaktiviert lassen), .NET-Framework-Versionen und den Telnet-Client ein oder aus.

### Systemeigenschaften im Detail

`sysdm.cpl` öffnet die **Systemeigenschaften**, die im Technikeralltag oft gebraucht werden. Die Registerkarte **Computername** benennt den PC um und verbindet ihn mit einer Domäne oder Arbeitsgruppe. **Hardware** verweist auf den Geräte-Manager und die Geräteinstallationseinstellungen. **Erweitert** enthält die **Leistungsoptionen** (visuelle Effekte und Größe des virtuellen Arbeitsspeichers), **Benutzerprofile** (Profile kopieren oder löschen), **Starten und Wiederherstellen** (Standardbetriebssystem, automatischer Neustart bei Fehler, Speicherabbild-Einstellungen) sowie **Umgebungsvariablen** wie PATH und TEMP. **Computerschutz** aktiviert Wiederherstellungspunkte pro Laufwerk und erstellt oder nutzt sie. **Remote** aktiviert Remoteunterstützung und Remotedesktop und legt fest, welche Benutzenden sich verbinden dürfen. Wer diese Registerkarten kennt, beantwortet viele Fragen nach dem richtigen Einstellungsort sofort.

### Änderungen nachvollziehbar dokumentieren

Notieren Sie vor einer Änderung den aktuellen Wert und den betroffenen Kontotyp. Bei einer Einstellung für alle Benutzer ist die Auswirkung größer als bei einer einzelnen Anwendung. Prüfen Sie außerdem, ob eine zentrale Richtlinie den Wert vorgibt. Ändert sich die Einstellung nach dem nächsten Richtlinienabgleich wieder, liegt die Ursache wahrscheinlich nicht am lokalen Applet.

Bei Dateiendungen oder geschützten Dateien erklären Sie der Person, was sie künftig sieht und was sie nicht öffnen oder verschieben sollte. Bei einer Indexänderung nennen Sie den Umfang, den erwarteten Zeitbedarf und einen einfachen Testbegriff. Bei Energieoptionen halten Sie fest, ob die Änderung nur im Netzbetrieb gilt. So kann die nächste Fachkraft erkennen, ob eine spätere Abweichung durch eine Richtlinie, eine andere Stromquelle oder eine Änderung durch die Person entstanden ist. Vermeiden Sie Sammeländerungen: Wenn mehrere Werte gleichzeitig geändert werden, lässt sich eine Nebenwirkung schwer zuordnen.

Verwenden Sie einen Verwaltungsbereich nur dann, wenn die Aufgabe diesen Umfang verlangt. Ein Applet mit erweiterten Optionen kann mehr verändern als die einzelne Anforderung. Bestätigen Sie den Zielwert mit der Person, testen Sie die ursprüngliche Aufgabe und dokumentieren Sie bei Bedarf den Rückweg. Das macht aus einer schnellen Einstellung eine nachvollziehbare Supportmaßnahme.

## So funktioniert es in der Praxis

```text
Anfrage 1: Dateinamenerweiterungen anzeigen
  control folders > Ansicht > "Erweiterungen bei bekannten Dateitypen ausblenden" abwählen > OK
  Der Person zeigen, dass der Anhang "invoice.pdf.exe" heißt -> als Phishing melden

Anfrage 2: Laptop schaltet bei Präsentationen in den Energiesparmodus
  powercfg.cpl > Energiesparplaneinstellungen ändern > Energiesparmodus nach: Niemals (Netzbetrieb)
  Erweitert: Aktion beim Zuklappen (Netzbetrieb): Nichts unternehmen
  Alternativ Präsentationseinstellungen nutzen, sofern verfügbar

Anfrage 3: Altes Add-In entfernen
  appwiz.cpl > "Ledger Add-in 2016" auswählen > Deinstallieren
  Anschließend Outlook/Excel-Add-Ins prüfen; Anwendung neu starten

Anfrage 4: Suche findet keine E-Mails
  Indizierungsoptionen > Ändern: Outlook ist angehakt > Erweitert > Neu erstellen
  Darauf hinweisen, dass Suchergebnisse während der Indizierung eine Zeit lang unvollständig sein können
```

Über die Befehlszeile lassen sich Energieeinstellungen ebenfalls prüfen:

```text
C:\> powercfg /list
Power Scheme GUID: 381b4222-...  (Balanced) *
C:\> powercfg /a
The following sleep states are available on this system:
    Standby (S0 Low Power Idle) Network Connected
    Hibernate
```

### Systemsteuerung versus Einstellungen

Viele Aufgaben gibt es an beiden Orten. Die Einstellungen-App ist langfristig das Hauptwerkzeug, und einige Applets der Systemsteuerung öffnen inzwischen die passende Seite in den Einstellungen. Wenn ein Leitfaden oder eine Prüfungsfrage ein Applet nennt, sollten Sie wissen, wo es in beiden Oberflächen zu finden ist. Auf verwalteten PCs können manche Applets durch Richtlinien ausgeblendet oder gesperrt sein, was erwartet ist.

Tragen Sie jede Änderung mit dem Namen des Applets sowie dem alten und dem neuen Wert ins Ticket ein, damit die anwendende Person oder die nächste Fachkraft sie bei späteren Nebenwirkungen rückgängig machen kann.

:::warning Häufige Fehler
- **Ausgeblendete und geschützte Systemdateien sichtbar lassen.** Benutzende könnten sie versehentlich löschen oder verschieben.
- **SMB 1.0 aktivieren**, um ein altes Gerät anzubinden. Es ist unsicher; ersetzen oder aktualisieren Sie das Gerät.
- **Den Index während der geschäftigsten Stunde neu erstellen.** Planen Sie den Vorgang ein oder warnen Sie die Person vorab.
- **Auf Laptops auf den Plan Höchstleistung umstellen**, ohne Akkulaufzeit und Wärmeentwicklung zu berücksichtigen.
- **Programme deinstallieren, ohne Abhängigkeiten zu prüfen**, etwa Add-Ins, die von anderen Teams genutzt werden.
:::

:::predict Die Suche findet bestimmte Outlook-Nachrichten einer Person nicht mehr. In den Indizierungsoptionen ist Outlook nicht als indizierter Speicherort ausgewählt, andere indizierte Dateien werden jedoch gefunden. Sollten Sie sofort den gesamten Index neu erstellen?
Wählen Sie zuerst den unterstützten Outlook-Speicherort aus und prüfen Sie, ob das Mailprofil der Person für Windows Search verfügbar ist. Eine Neuerstellung kann sinnvoll sein, wenn der Index beschädigt ist oder Ergebnisse nach der Korrektur des Speicherorts weiterhin fehlen. Sie dauert jedoch und kann die Suche währenddessen unvollständig machen. Testen Sie nach Abschluss eine bekannte Nachricht und dokumentieren Sie die Änderung.
:::

:::exam-lens Prüfungsschwerpunkt
- Wählen Sie das passende Applet der Systemsteuerung für eine Aufgabe.
- Konfigurieren Sie Explorer-Optionen (ausgeblendete Dateien, Erweiterungen), Energieoptionen (Energiesparmodus, Ruhezustand, Zuklappen, selektives USB-Energiesparen, Schnellstart) und Indizierungsoptionen.
- Nutzen Sie Programme und Features zum Deinstallieren von Programmen und zum Aktivieren oder Deaktivieren von Windows-Features.
- Verwenden Sie Internetoptionen, Netzwerk- und Freigabecenter, Sound, Mail, Benutzerkonten und Erleichterte Bedienung.
:::

## Zusammenfassung

- Die Systemsteuerung enthält weiterhin viele Detail-Einstellungen; nutzen Sie die Ansicht Große Symbole.
- Explorer-Optionen zeigen Dateinamenerweiterungen und versteckte Dateien an.
- Energieoptionen steuern Energiesparmodus, Ruhezustand und Aktionen beim Zuklappen.
- Programme und Features entfernt Apps und schaltet Windows-Features um.
- Indizierungsoptionen beheben fehlende Suchergebnisse.
