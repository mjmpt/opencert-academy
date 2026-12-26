---
id: aplus-l-2-2.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-2.3]
lang: de
title: "Malware erkennen, entfernen und verhindern"
summary: "Wie sich typische Malware-Arten verhalten, welche Werkzeuge sie erkennen und entfernen, wie der schrittweise Prozess zur Malware-Entfernung abläuft und wie Sie eine Neuinfektion durch Updates, Endpunktschutz, Least Privilege und Benutzerschulungen verhindern."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/pubs/sp/800/83/r1/final
    title: "NIST SP 800-83 Rev. 1 Guide to Malware Incident Prevention and Handling for Desktops and Laptops"
    checked: 2026-11-24
    expect: ["malware"]
  - url: https://learn.microsoft.com/en-us/defender-endpoint/microsoft-defender-antivirus-windows
    title: "Microsoft Defender Antivirus in Windows (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["microsoft defender antivirus"]
  - url: https://www.cisa.gov/stopransomware
    title: "StopRansomware (CISA)"
    checked: 2026-11-24
    expect: ["ransomware"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Mitarbeiterin am Empfang ruft an: Ihre Browser-Startseite hat sich geändert, alle paar Minuten erscheinen Pop-ups, der PC ist langsam, und Kollegen haben seltsame E-Mails „von ihr“ mit einem Link erhalten. Eine Woche zuvor hatte sie einen kostenlosen PDF-Konverter installiert, den sie über eine Suchanzeige gefunden hatte. Der PC ist mit dem Büronetzwerk verbunden und besitzt ein zugeordnetes Netzlaufwerk zum gemeinsamen Mandantenordner. Sie müssen das Problem eindämmen, die Malware entfernen, eine Ausbreitung prüfen und verhindern, dass dies erneut geschieht.
:::

## Was Sie wissen müssen

### Malware-Arten

| Art | Verhalten |
|---|---|
| Virus | Hängt sich an Dateien oder Programme an und verbreitet sich beim Ausführen |
| Wurm (Worm) | Verbreitet sich selbstständig über Netzwerke durch Schwachstellen |
| Trojaner | Gibt sich als nützliche Software aus und enthält eine versteckte Schadfunktion |
| Ransomware | Verschlüsselt Dateien und fordert Lösegeld; stiehlt häufig zuvor Daten |
| Spyware | Sammelt ohne Einwilligung Informationen über den Benutzer |
| Keylogger | Zeichnet Tastatureingaben auf, um Passwörter abzufangen |
| Rootkit | Versteckt sich tief im Betriebssystem oder in der Firmware, um sich und andere Malware zu tarnen |
| Remote Access Trojan (RAT) | Verschafft einem Angreifer Fernzugriff |
| Adware und potenziell unerwünschte Programme (PUPs) | Zeigen Werbung, ändern Browsereinstellungen, verlangsamen den PC |
| Cryptominer | Nutzt CPU oder GPU zum Schürfen von Kryptowährung |
| Bootsektor-Virus | Infiziert den Startvorgang und lädt vor dem Betriebssystem |
| Dateilose Malware (Fileless Malware) | Läuft im Arbeitsspeicher und nutzt integrierte Werkzeuge wie PowerShell |
| Stalkerware | Überwacht die Aktivitäten einer Person, häufig auf Smartphones |

### Anzeichen einer Infektion

Pop-ups, Browser-Umleitungen und geänderte Startseiten, neue Symbolleisten oder Erweiterungen, langsame Leistung bei hoher CPU-Last durch unbekannte Prozesse, deaktivierte Sicherheitswerkzeuge, umbenannte oder verschlüsselte Dateien, Lösegeldforderungen, ungewöhnlicher ausgehender Netzwerkverkehr sowie E-Mails, die vom Konto des Benutzers gesendet wurden, ohne dass dieser sie verschickt hat.

### Werkzeuge

- **Endpunktschutz / Antivirus**: Microsoft Defender Antivirus oder das Produkt eines anderen Herstellers; Echtzeitschutz, geplante Scans und cloudbasierter Schutz.
- **Endpoint Detection and Response (EDR)**: zeichnet Prozess- und Netzwerkaktivitäten auf, warnt bei verdächtigem Verhalten und kann ein Gerät isolieren.
- **Offline-Scans**: Microsoft Defender Offline startet in eine vertrauenswürdige Umgebung neu, um Malware zu entfernen, die sich während des Windows-Betriebs verbirgt.
- **Anti-Malware-Zweitmeinungsscanner** von seriösen Anbietern.
- **Wiederherstellungskonsole / WinRE** und **Neuaufsetzen per Image (Reimaging)** bei schweren Infektionen.
- **E-Mail-Sicherheitsgateways** und **DNS-Filterung**, um die Zustellung und Command-and-Control-Server zu blockieren.

### Der Prozess zur Malware-Entfernung

1. **Symptome untersuchen und verifizieren** (Malware bestätigen).
2. **Das infizierte System unter Quarantäne stellen**: vom Netzwerk trennen (Ethernet-Kabel abziehen, WLAN ausschalten), um eine Ausbreitung zu stoppen.
3. **Systemwiederherstellung (System Restore) in Windows deaktivieren**, damit Wiederherstellungspunkte, die Malware enthalten könnten, gelöscht werden und diese nicht erneut einschleppen.
4. **Das infizierte System bereinigen**: Anti-Malware-Software aktualisieren, anschließend mit den passenden Verfahren scannen und entfernen (Abgesicherter Modus, Offline-Scan, Entfernungstools). Bei schweren oder unklaren Infektionen das System per Image neu aufsetzen.
5. **Scans planen und Updates ausführen** für das Betriebssystem und die Sicherheitssoftware.
6. **Systemwiederherstellung wieder aktivieren** und einen neuen, sauberen Wiederherstellungspunkt erstellen.
7. **Den Endbenutzer schulen**, wie es zur Infektion kam und wie sie sich künftig vermeiden lässt.

### Persistenz prüfen

Malware richtet sich oft so ein, dass sie nach einer Entfernung zurückkehrt. Prüfen Sie Autostart-Apps, geplante Aufgaben, Dienste, Browsererweiterungen und Run-Schlüssel in der Registrierung (Sysinternals Autoruns zeigt all dies in einer Übersicht). Jeden Eintrag, den Sie nicht zuordnen können, sollten Sie recherchieren, bevor Sie ihn löschen.

## So funktioniert es in der Praxis

```text
1 Verifizieren: Task-Manager zeigt „pdfconv_helper.exe“ mit 40 % CPU; Browser hat unbekannte
  Erweiterung; Gesendete Elemente zeigen Phishing-E-Mails an 30 Kontakte
2 Quarantäne: Ethernet abziehen, WLAN aus; Sicherheitsteam informieren (gesendete Mails = Kontokompromittierung)
  -> Von einem anderen Gerät aus: Benutzerpasswort zurücksetzen, Sitzungen widerrufen, MFA-Methoden prüfen
3 Systemwiederherstellung deaktivieren: Systemeigenschaften > Computerschutz > Konfigurieren > Deaktivieren
4 Bereinigen:
  - Defender-Signaturen offline aktualisieren (über Update-Paket) oder kurz in isoliertem VLAN verbinden
  - PDF-Konverter deinstallieren (Einstellungen > Apps); Browsererweiterung entfernen; Browser zurücksetzen
  - Microsoft Defender Offline-Scan -> entfernt Trojaner und Adware
  - Geplante Aufgaben und Autostart-Einträge auf Reste prüfen (Aufgabenplanung, Autostart-Apps)
  - Zugeordnetes Netzlaufwerk auf verschlüsselte oder neue verdächtige Dateien prüfen -> nichts gefunden
5 Updates: Windows Update, Browser und Apps vollständig gepatcht; wöchentliche vollständige Scans planen
6 Systemwiederherstellung wieder aktivieren; Wiederherstellungspunkt „Sauber nach Vorfall“ anlegen
7 Schulen: Downloads aus Suchanzeigen erklären; freigegebenes Softwareportal zeigen; künftige Pop-ups melden
```

Zeigt das EDR Hinweise auf Diebstahl von Zugangsdaten oder ein Fernzugriffswerkzeug, oder kann das Sicherheitsteam keinen sauberen Zustand bestätigen, **setzen Sie den PC per Image neu auf**, statt ihn nur zu bereinigen. Warnen Sie anschließend die Kontakte, die Phishing-E-Mails erhalten haben.

### Besonderheiten bei Ransomware

Werden Dateien verschlüsselt, trennen Sie das Gerät sofort vom Netz und schalten Sie es nicht aus, bevor das Sicherheitsteam zustimmt (Daten im Arbeitsspeicher können hilfreich sein). Ermitteln Sie die betroffenen Freigaben und stoppen Sie weitere Schäden. Stellen Sie Daten aus **Backups** wieder her, die die Ransomware nicht erreichen konnte (Offline- oder unveränderliche Kopien), nachdem die Systeme bereinigt oder neu aufgebaut wurden. Melden Sie den Vorfall gemäß Richtlinie und Gesetz. Die Zahlung eines Lösegelds garantiert keine Wiederherstellung und wird von Behörden ausdrücklich abgelehnt.

### Prävention

- Halten Sie Betriebssystem, Browser und Anwendungen aktuell gepatcht.
- Lassen Sie den Endpunktschutz mit Echtzeit- und Cloud-Schutz aktiv; erlauben Sie Benutzern nicht, ihn abzuschalten.
- **Least Privilege**: Benutzer ohne Administratorrechte können die meiste Malware nicht installieren.
- Anwendungskontrolle und ein freigegebenes Softwareportal.
- E-Mail- und Webfilterung; Makros aus dem Internet blockieren.
- Überall MFA einsetzen, sodass gestohlene Passwörter allein nicht ausreichen.
- Regelmäßige, getestete Offline- oder unveränderliche Backups.
- Benutzerschulungen zu Phishing, Downloads und Meldung von Vorfällen.

Schließen Sie das Ticket erst, nachdem ein Nachkontroll-Scan einige Tage später sauber ausgefallen ist.

### Durchgearbeitetes Beispiel: Auf einen vermuteten Malwarevorfall reagieren

Die Hinweise im Ticket betreffen mehrere Systeme: eine unbekannte Browsererweiterung, hohe CPU-Auslastung durch `pdfconv_helper.exe` und Phishing-Nachrichten in „Gesendete Elemente“. Behandeln Sie Endgerät und Benutzerkonto als möglicherweise betroffen und informieren Sie das Sicherheitsteam. Erfassen Sie Zeitpunkt, Gerät, Benutzer, sichtbare Symptome und erste Maßnahmen. Leiten Sie die verdächtige Nachricht nicht an Kollegen weiter und untersuchen Sie ihre Links nicht auf dem Endgerät. Trennen Sie das Gerät gemäß genehmigtem Verfahren vom Netz, damit es nicht weiter kommuniziert oder Freigaben beeinträchtigt.

Da Nachrichten an 30 Kontakte versandt wurden, gehört eine mögliche Kontokompromittierung zum Vorfall. Setzen Sie das Benutzerpasswort von einem separaten vertrauenswürdigen Gerät aus zurück, widerrufen Sie Sitzungen und prüfen Sie MFA-Methoden. Das Sicherheitsteam sollte Anmelde- und E-Mail-Nachweise untersuchen und Warnungen an Empfänger koordinieren. Gehen Sie nicht davon aus, dass die Bereinigung des Endgeräts das Postfach schützt. Bewahren Sie relevante Ticketdetails auf und lassen Sie die Vorfallverantwortlichen festlegen, welche Nachweise gesichert werden.

Folgen Sie der dokumentierten Malware-Entfernungsfolge. Symptome verifizieren, System isolieren, Systemwiederherstellung gemäß Verfahren behandeln, mit freigegebenen Werkzeugen bereinigen, Updates anwenden, gegebenenfalls einen sauberen Wiederherstellungspunkt verwenden und Benutzer schulen. Das Beispiel nutzt einen Offline-Defender-Scan und prüft geplante Aufgaben sowie Autostart auf Persistenz. Zeigt EDR Zugangsdiebstahl oder ein Fernzugriffswerkzeug, oder kann das Sicherheitsteam einen sauberen Zustand nicht bestätigen, setzen Sie das System per Image neu auf. Behaupten Sie nicht, ein Scan beweise allein, dass der Rechner sicher ist. Stimmen Sie die Maßnahme mit der Sicherheitsverantwortung ab und bewahren Sie die geforderten Nachweise.

Werden Dateien aktiv verschlüsselt, isolieren Sie das Gerät sofort und befolgen Sie die Anweisungen des Sicherheitsteams zum Stromzustand und zu Nachweisen. Ermitteln Sie betroffene Freigaben und verhindern Sie weiteren Zugriff. Stellen Sie erst wieder her, nachdem das betroffene System bereinigt oder neu aufgebaut wurde, und nur aus Backups, die die Ransomware nicht erreichen konnte. Bestätigen Sie wiederhergestellte Dateien und Arbeitsabläufe mit dem Eigentümer, bevor Sie das Ticket schließen. Ein vorhandenes Backup genügt nicht; die Wiederherstellung muss nutzbar sein. Treffen Sie als Desktop-Techniker keine Zahlungs- oder Wiederherstellungsentscheidung.

Schließen Sie den Vorfall erst, wenn Nachkontrollen einen sauberen Endpunkt zeigen, Updates und Schutz aktiv sind, das Konto gesichert wurde und Empfänger der Nachrichten gewarnt wurden. Bleibt etwas unklar, dokumentieren Sie Lücke und Verantwortlichen. Ziel ist eine belegte Wiederherstellung, nicht nur das Entfernen eines sichtbaren Pop-ups.

Das Vorfallticket ist die Übergabe zwischen Desktop-Support und Sicherheitsteam. Halten Sie fest, was der Techniker beobachtet hat, was die Sicherheitsverantwortung freigegeben hat und was ungeklärt bleibt. Kopieren Sie sensible Artefakte nicht in allgemeine Supportnotizen, wenn der Vorfallprozess dafür einen geschützten Speicherort vorsieht.

:::predict Der Offline-Scan entfernt erkannte Elemente, aber EDR meldet weiterhin ein Fernzugriffswerkzeug und der Benutzer hat Phishing-E-Mails versandt. Warum reicht eine normale Bereinigung nicht aus, und was muss als Nächstes koordiniert werden?
Das Fernzugriffswerkzeug lässt den sauberen Zustand unbestätigt; versandte Phishing-Nachrichten weisen auf mögliche Kontobetroffenheit hin. Stimmen Sie mit dem Sicherheitsteam die Neuinstallation per Image ab, sichern Sie das Konto von einem separaten vertrauenswürdigen Gerät, widerrufen Sie Sitzungen, prüfen Sie MFA und warnen Sie betroffene Empfänger.
:::

```oca-lab
{
  "id": "aplus-l-2-2-3-malware-containment",
  "type": "branch",
  "title": "Eine sichere Malware-Reaktion wählen",
  "prompt": "Nutzen Sie die Vorfallnachweise, um den nächsten Schritt auszuwählen.",
  "trademark": "Windows und Microsoft Defender sind Marken der Microsoft Corporation. OpenCert Academy ist unabhängig von Microsoft.",
  "start": "evidence",
  "nodes": {
    "evidence": {
      "prompt": "Ein Offline-Scan entfernt erkannte Malware, aber EDR meldet weiterhin ein Fernzugriffswerkzeug. Der Endpunkt hat Phishing-E-Mails an Kontakte gesendet. Was ist die sicherste nächste Maßnahme?",
      "choices": [
        {"label": "Endpunkt isoliert lassen, Sicherheitsteam informieren, Konto über ein anderes vertrauenswürdiges Gerät sichern und Neuinstallation abstimmen.", "verdict": "best", "outcome": "Endpunkt, Konto und Empfänger werden als ein Vorfall behandelt.", "explain": "Das Fernzugriffswerkzeug bedeutet, dass der saubere Zustand nicht bestätigt ist. Versandte Nachrichten weisen auf Kontobetroffenheit hin. Folgen Sie dem Vorfallprozess und setzen Sie das System nach Anweisung der Sicherheitsverantwortung neu auf."},
        {"label": "Endpunkt wieder verbinden, weil der Scan erkannte Elemente entfernt hat.", "verdict": "avoid", "outcome": "Die Nachweise zeigen weiterhin ein nicht geklärtes Persistenzrisiko.", "explain": "Ein erfolgreicher Scan hebt den EDR-Befund nicht auf und beweist keinen sauberen Zustand. Lassen Sie die Isolierung bestehen, bis das Sicherheitsteam den nächsten Schritt bestätigt."},
        {"label": "Nur das Benutzerpasswort am betroffenen Endpunkt zurücksetzen und den Fall schließen.", "verdict": "avoid", "outcome": "Endpunkt und aktive Sitzungen bleiben ungeklärt.", "explain": "Sichern Sie das Konto über ein separates vertrauenswürdiges Gerät, widerrufen Sie Sitzungen und prüfen Sie MFA. Der Endpunkt braucht eine abgestimmte Entscheidung zum sauberen Zustand und Empfänger eine Warnung."}
      ]
    }
  }
}
```

:::warning Häufige Fehler
- **Den infizierten PC im Netzwerk lassen**, während Sie untersuchen.
- **Die Schritte zur Systemwiederherstellung überspringen**, sodass die Malware aus einem alten Wiederherstellungspunkt zurückkehrt.
- **Einen PC bereinigen, der Anzeichen eines RAT oder Rootkits zeigte**, statt ihn per Image neu aufzusetzen.
- **Das Benutzerkonto vergessen.** Hat Malware E-Mails versendet, ist auch das Konto kompromittiert.
- **Keine Benutzerschulung.** Dasselbe Verhalten führt zur nächsten Infektion.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie Malware-Arten anhand ihres Verhaltens zu.
- Wählen Sie Werkzeuge aus: Endpunktschutz, EDR, Offline-Scans, Wiederherstellungsumgebung, Reimaging, E-Mail- und DNS-Filterung.
- Bringen Sie die Schritte der Malware-Entfernung in die richtige Reihenfolge.
- Empfehlen Sie geeignete Präventionsmaßnahmen.
:::

## Zusammenfassung

- Erkennen Sie Malware an Symptomen: Pop-ups, Umleitungen, Langsamkeit, deaktivierte Sicherheit, verschlüsselte Dateien.
- Zuerst isolieren, dann Systemwiederherstellung deaktivieren, bereinigen, aktualisieren, Systemwiederherstellung wieder aktivieren und schulen.
- Setzen Sie das System per Image neu auf, wenn die Infektion schwerwiegend oder unklar ist.
- Behandeln Sie Konten als kompromittiert, sobald Malware Mails sendet oder Zugangsdaten stiehlt.
- Patching, Least Privilege, MFA, Filterung und Backups verhindern die meisten Infektionen.
