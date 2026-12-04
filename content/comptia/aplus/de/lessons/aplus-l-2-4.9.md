---
id: aplus-l-2-4.9
exam: aplus
lang: de
title: "Technologien für den Fernzugriff"
summary: "Wie Techniker und Benutzer Fernverbindungen herstellen: RDP, VPN, SSH, VNC, Werkzeuge für Remote Monitoring and Management, Werkzeuge für Bildschirmfreigabe und Fernunterstützung sowie die jeweiligen Sicherheitsaspekte."
---

## Szenario

Ein Unternehmen beschäftigt Mitarbeitende, die drei Tage pro Woche im Homeoffice arbeiten, einen Helpdesk, der sie aus der Ferne unterstützt, einen Linux-Webserver in einem Rechenzentrum sowie einen externen IT-Dienstleister, der die Server verwaltet. Im letzten Monat drang ein Angreifer über einen Remote-Desktop-Port ein, der „vorübergehend“ ins Internet geöffnet worden war. Der IT-Leiter wünscht ein klares Konzept für den Fernzugriff: welches Werkzeug für welchen Zweck und wie jedes einzelne abgesichert wird.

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

## Häufige Fehler

- **RDP ins Internet öffnen**, „nur für ein Wochenende“.
- **Unverschlüsseltes VNC** über nicht vertrauenswürdige Netze nutzen.
- **Passwort-basiertes SSH ohne Schlüssel** auf aus dem Internet erreichbaren Servern.
- **Dauerhafter Anbieterzugriff** mit gemeinsam genutzten Zugangsdaten.
- **Fernwartung ohne Zustimmung** oder Benachrichtigung des Benutzers.
- **Ungepatchte VPN-Appliances.**

## Prüfungsschwerpunkt

- Vergleichen Sie RDP, VPN, SSH, VNC, RMM, Werkzeuge für Fernunterstützung, Desktop-Management, Videokonferenzen und Werkzeuge für Dateiübertragung.
- Wählen Sie die passende Fernzugriffsmethode für ein Szenario.
- Wenden Sie Sicherheitsmaßnahmen an: MFA, Gateways, schlüsselbasiertes SSH, Verschlüsselung, Zustimmung, Kontrollen für externe Dienstleister und Protokollierung.

## Zusammenfassung

- VPN bindet entfernte Benutzer in das Netzwerk ein; RDP und SSH greifen auf bestimmte Systeme zu.
- Stellen Sie RDP oder VNC niemals direkt ins Internet.
- Nutzen Sie SSH-Schlüssel, MFA und eingeschränkte Quelladressen für den administrativen Zugriff.
- Fernunterstützung sollte die Zustimmung des Benutzers erfordern.
- Schützen Sie RMM-Werkzeuge sorgfältig; sie sind auch für Angreifer mächtig.
