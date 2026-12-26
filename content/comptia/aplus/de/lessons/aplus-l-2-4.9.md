---
id: aplus-l-2-4.9
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c2-4.9]
lang: de
title: "Technologien für den Fernzugriff"
summary: "Wie Techniker und Benutzer Fernverbindungen herstellen: RDP, VPN, SSH, VNC, Werkzeuge für Remote Monitoring and Management, Werkzeuge für Bildschirmfreigabe und Fernunterstützung sowie die jeweiligen Sicherheitsaspekte."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/remote/remote-desktop-services/clients/remote-desktop-clients
    title: "Remote Desktop clients (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["remote desktop"]
  - url: https://learn.microsoft.com/en-us/windows/client-management/client-tools/quick-assist
    title: "Quick Assist (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["quick assist"]
  - url: https://www.rfc-editor.org/rfc/rfc4251
    title: "RFC 4251 The Secure Shell (SSH) Protocol Architecture"
    checked: 2026-11-24
    expect: ["secure shell"]
  - url: https://csrc.nist.gov/pubs/sp/800/46/r2/final
    title: "NIST SP 800-46 Rev. 2 Guide to Enterprise Telework, Remote Access, and BYOD Security"
    checked: 2026-11-24
    expect: ["telework"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Ein Unternehmen beschäftigt Mitarbeitende, die drei Tage pro Woche im Homeoffice arbeiten, einen Helpdesk, der sie aus der Ferne unterstützt, einen Linux-Webserver in einem Rechenzentrum sowie einen externen IT-Dienstleister, der die Server verwaltet. Im letzten Monat drang ein Angreifer über einen Remote-Desktop-Port ein, der „vorübergehend“ ins Internet geöffnet worden war. Der IT-Leiter wünscht ein klares Konzept für den Fernzugriff: welches Werkzeug für welchen Zweck und wie jedes einzelne abgesichert wird.
:::

## Was Sie wissen müssen

### Werkzeuge für den Fernzugriff

| Technologie | Funktion | Typischer Einsatz | Standardport |
|---|---|---|---|
| RDP (Remote Desktop Protocol) | Vollständige Remote-Desktop-Sitzung auf einem Windows-PC oder -Server | Administratoren auf Servern; Benutzer auf ihrem Büro-PC | TCP/UDP 3389 |
| VPN (Virtual Private Network) | Verschlüsselter Tunnel in das Unternehmensnetzwerk | Entfernte Mitarbeitende für den Zugriff auf interne Ressourcen | Variiert (IPsec, TLS-basiert) |
| SSH (Secure Shell) | Verschlüsselter Befehlszeilenzugriff | Linux, Netzwerkgeräte; Dateiübertragung mit SFTP/SCP | TCP 22 |
| VNC (Virtual Network Computing) | Plattformübergreifende Freigabe der Desktop-Oberfläche | Gemischte Umgebungen; ältere Werkzeuge | TCP 5900 |
| RMM (Remote Monitoring and Management) | Agentenbasiertes Monitoring, Patching, Skripting, Fernsteuerung | Managed Service Provider, IT-Teams | Agent verbindet ausgehend |
| Werkzeuge für Fernunterstützung (Quick Assist, Hersteller-Tools) | Bildschirmfreigabe mit Anwesenheit und Zustimmung des Benutzers | Helpdesk-Support | Ausgehend über Cloud-Dienst |
| Desktop-Management und MDM | Richtlinien, Softwareverteilung, Fernlöschung | Verwaltung von Geräteflotten | Agent oder Cloud |
| Videokonferenz- und Bildschirmfreigabe-Apps | Bildschirm in einer Besprechung teilen | Informelle Hilfe, Schulungen | Cloud |
| Werkzeuge für Dateiübertragung | Dateien sicher übertragen | SFTP, verwalteter Dateitransfer | Variiert |

### Sicherheitsaspekte

- **Stellen Sie RDP niemals direkt ins Internet.** Platzieren Sie es hinter einem VPN oder einem Remote Desktop Gateway, erzwingen Sie **Network Level Authentication (NLA)** sowie MFA und schränken Sie ein, welche Benutzer sich verbinden dürfen.
- **VPN**: Verlangen Sie MFA, halten Sie die Appliance aktuell gepatcht (VPN-Geräte sind häufiges Angriffsziel), nutzen Sie Split Tunneling nur, wenn die Richtlinie es erlaubt, und prüfen Sie vor dem Verbindungsaufbau die Gerätekonformität.
- **SSH**: Nutzen Sie schlüsselbasierte Authentifizierung, deaktivieren Sie Passwortanmeldung und direkten Root-Login, schränken Sie Quelladressen ein und halten Sie den Server aktuell.
- **VNC**: Viele Implementierungen bieten nur schwache oder gar keine Verschlüsselung; tunneln Sie es über SSH oder ein VPN oder verwenden Sie ein sichereres Werkzeug.
- **RMM-Werkzeuge**: Leistungsstark und attraktiv für Angreifer; schützen Sie die Konsole mit MFA, beschränken Sie Technikerberechtigungen und prüfen Sie Sitzungsprotokolle. Angreifer installieren auch legitime Fernwartungswerkzeuge auf Rechnern von Opfern, achten Sie daher auf nicht genehmigte Tools.
- **Fernunterstützung**: Der Benutzer sollte die Sitzung starten oder genehmigen und mitverfolgen können, was passiert; beenden Sie die Sitzung nach Abschluss.
- **Drittanbieter**: Gewähren Sie zeitlich begrenzten, überwachten Zugriff; vermeiden Sie dauerhaften ständigen Zugang.
- **Protokollierung**: Zeichnen Sie auf, wer sich wann verbunden und was er getan hat.

### Das richtige Werkzeug wählen

- Ein Mitarbeiter benötigt von zu Hause Zugriff auf interne Dateifreigaben: **VPN** (oder Cloud-Dienste, die dies überflüssig machen).
- Der Helpdesk muss den Bildschirm eines Benutzers sehen: **Fernunterstützungswerkzeug** mit Zustimmung des Benutzers.
- Ein Administrator benötigt Zugriff auf einen Windows-Server: **RDP** über ein VPN oder Gateway.
- Ein Administrator verwaltet Linux- oder Netzwerkgeräte: **SSH** mit Schlüsseln.
- Ein IT-Dienstleister betreut die Geräte vieler Kunden: **RMM** mit strenger Zugriffskontrolle.

### Zero Trust und moderner Fernzugriff

Viele Organisationen wechseln von „per VPN mit dem Netzwerk verbinden“ zu **Zero Trust Network Access (ZTNA)**, bei dem jede Anwendung bei jeder Verbindung Identität, Gerätezustand und Kontext des Benutzers prüft und Benutzer niemals breiten Netzwerkzugriff erhalten. Cloud-Dienste, Identitätsanbieter mit bedingtem Zugriff und Anwendungsproxys ermöglichen dies. Für Techniker verändert das die Fehlersuche: Wenn ein externer Benutzer eine Anwendung nicht erreichen kann, prüfen Sie sowohl Anmeldeprotokolle und Gerätekonformität als auch die Netzwerkverbindung.

### Grundlagen der Telearbeit für Benutzer

Mitarbeitende im Homeoffice benötigen klare Vorgaben: Unternehmensgeräte verwenden, diese aktuell halten, sich über das genehmigte VPN oder freigegebene Apps verbinden, öffentliches WLAN nicht ohne VPN nutzen, den Bildschirm zu Hause sperren und verlorene Geräte sofort melden. Eine kurze Richtlinie für mobiles Arbeiten und eine einseitige Einrichtungsanleitung verhindern viele Tickets und Vorfälle.

### Fernzugriff schichtweise eingrenzen

Beginnen Sie mit dem genauen Werkzeug und der Fehlerstelle. Kann ein Benutzer über VPN eine Dateifreigabe nicht erreichen, kommen Anmeldung, MFA, Gerätekonformität, Tunnel, DNS oder Ressourcenberechtigung infrage. Bestätigen Sie, ob die VPN-Anmeldung gelingt, das Gerät die erforderliche Richtlinie erfüllt und andere interne Ressourcen erreichbar sind. Testen Sie anschließend den benannten Dateidienst und prüfen Sie genehmigte Verbindungsprotokolle. Behandeln Sie nicht jeden Fernzugriffsfehler als Firewallproblem und deaktivieren Sie keine Sicherheitsprüfung, nur um die Sitzung herzustellen.

Prüfen Sie bei Remote Desktop oder SSH, ob das Zielgerät online ist, das Konto berechtigt ist und die Verbindung den genehmigten Pfad nimmt. RDP muss auf Admin-VPN oder Gateway begrenzt sein, mit NLA und erforderlicher MFA. SSH verwendet den genehmigten Schlüssel und Quellbeschränkungen. Ein Dienst, der im Büro erreichbar ist, aber nicht von zu Hause, kann absichtlich vor direktem Internetzugriff geschützt sein. Der Benutzer muss dann den genehmigten VPN- oder Gatewaypfad nutzen. Fügen Sie niemals als schnelle Lösung eine eingehende Internetregel hinzu.

Bestätigen Sie bei einer Helpdesk-Bildschirmfreigabe, dass der Benutzer die Sitzung gestartet oder genehmigt hat und sieht, wann die Fernsteuerung aktiv ist. Erklären Sie die einzelnen Schritte, vermeiden Sie den Blick auf nicht benötigte persönliche Daten und beenden Sie die Sitzung nach Abschluss. Prüfen Sie vor dem Zugang eines Anbieters Ticketfreigabe, benanntes Konto, Zeitlimit, Berechtigungen und Sitzungsprotokoll. Entziehen Sie nach der Arbeit temporären Zugriff und bestätigen Sie, dass der Dienst funktioniert, ohne ein nicht genehmigtes Fernwerkzeug oder dauerhaftes Konto zurückzulassen.

## So funktioniert es in der Praxis

Das neue Konzept des Unternehmens:

```text
Mitarbeitende im Homeoffice: VPN-Client mit MFA und Prüfung der Gerätekonformität; Dateien meist im Cloud-Speicher
Helpdesk:                    Quick Assist (oder Fernsteuerung des RMM); Benutzer muss jede Sitzung genehmigen
Windows-Server:              RDP nur aus dem Admin-VPN-Subnetz; NLA aktiv; Admins nutzen separate Konten + MFA
Linux-Webserver:             Nur SSH-Schlüssel; PasswordAuthentication no; PermitRootLogin no; Quell-IP eingeschränkt
IT-Dienstleister:            Personalisierte Konten im RMM; MFA; Zugriff je Ticket genehmigt; Sitzungen aufgezeichnet
Firewall:                    Kein eingehendes 3389 oder 5900 aus dem Internet; Regeln monatlich prüfen
```

Verbindung zu einem Server per RDP über das VPN herstellen:

```text
C:\> mstsc /v:srv-app01.corp.example
```

Verbindung zum Linux-Server mit einem SSH-Schlüssel herstellen:

```text
$ ssh -i ~/.ssh/id_ed25519 admin@web01.example.net
```

Eine Helpdesk-Sitzung starten: Der Benutzer öffnet **Quick Assist**, wählt Hilfe anfordern und liest dem Techniker, der authentifiziert sein muss, den Sicherheitscode vor; anschließend genehmigt der Benutzer die Bildschirmfreigabe oder die vollständige Steuerung.

### Prüfung auf exponierte Dienste

Prüfen Sie nach dem Vorfall die Firewall auf eingehende Regeln, die Fernzugriffsports aus dem Internet zulassen, und bestätigen Sie mithilfe eines externen Scans, dass außer an den beabsichtigten Stellen nichts auf 3389, 22 oder 5900 antwortet. Prüfen Sie Anmeldeprotokolle auf Servern auf fehlgeschlagene Versuche von unbekannten Adressen; eine hohe Anzahl zeigt, dass ein Dienst erreichbar ist und angegriffen wird.

Überprüfen Sie Fernzugriffskonten und Berechtigungen externer Dienstleister vierteljährlich und entfernen Sie nicht mehr benötigte Zugänge.

Dokumentieren Sie jede Überprüfung und ihr Ergebnis, damit Prüfer und der IT-Leiter nachvollziehen können, dass der Fernzugriff dauerhaft und über Personalwechsel hinweg unter Kontrolle bleibt.

:::warning Häufige Fehler
- **RDP ins Internet öffnen**, „nur für ein Wochenende“.
- **Unverschlüsseltes VNC** über nicht vertrauenswürdige Netze nutzen.
- **Passwort-basiertes SSH ohne Schlüssel** auf aus dem Internet erreichbaren Servern.
- **Dauerhafter Anbieterzugriff** mit gemeinsam genutzten Zugangsdaten.
- **Fernwartung ohne Zustimmung** oder Benachrichtigung des Benutzers.
- **Ungepatchte VPN-Appliances.**
:::

:::predict Eine externe Administratorin erreicht einen Windows-Server über das Admin-VPN, kann aber von ihrem privaten Internetanschluss keine RDP-Verbindung herstellen. Die Firewall hat wie vorgeschrieben keine eingehende Regel für Port 3389. Sollten Sie für ihre Adresse eine temporäre Internetregel hinzufügen?
Nein. Die blockierte direkte Verbindung ist erwartet. Bestätigen Sie VPN-Verbindung, Kontoberechtigung, NLA und den genehmigten Gatewaypfad und nutzen Sie dann RDP über diesen Weg. Dokumentieren Sie die Prüfung und lassen Sie die öffentliche Firewall geschlossen. Eine temporäre Ausnahme würde den Dienst exponieren und das Zugriffskonzept umgehen, statt ein bestätigtes Zugriffsproblem zu beheben.
:::

:::exam-lens Prüfungsschwerpunkt
- Vergleichen Sie RDP, VPN, SSH, VNC, RMM, Werkzeuge für Fernunterstützung, Desktop-Management, Videokonferenzen und Werkzeuge für Dateiübertragung.
- Wählen Sie die passende Fernzugriffsmethode für ein Szenario.
- Wenden Sie Sicherheitsmaßnahmen an: MFA, Gateways, schlüsselbasiertes SSH, Verschlüsselung, Zustimmung, Kontrollen für externe Dienstleister und Protokollierung.
:::

## Zusammenfassung

- VPN bindet entfernte Benutzer in das Netzwerk ein; RDP und SSH greifen auf bestimmte Systeme zu.
- Stellen Sie RDP oder VNC niemals direkt ins Internet.
- Nutzen Sie SSH-Schlüssel, MFA und eingeschränkte Quelladressen für den administrativen Zugriff.
- Fernunterstützung sollte die Zustimmung des Benutzers erfordern.
- Schützen Sie RMM-Werkzeuge sorgfältig; sie sind auch für Angreifer mächtig.
