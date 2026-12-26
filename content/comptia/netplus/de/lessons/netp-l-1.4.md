---
id: netp-l-1.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: de
title: "Gängige Ports und Protokolle"
summary: "Die Portnummern und Transportprotokolle der Dienste, die jeder Netzwerktechniker kennen muss, und wie Sie sie auf einem laufenden System ermitteln."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9110
    title: "RFC 9110, HTTP Semantics (IETF)"
    checked: 2026-12-23
    expect: ["method"]
  - url: https://www.rfc-editor.org/rfc/rfc4253
    title: "RFC 4253, SSH Transport Layer Protocol (IETF)"
    checked: 2026-12-23
    expect: ["transport"]
  - url: https://www.rfc-editor.org/rfc/rfc5321
    title: "RFC 5321, Simple Mail Transfer Protocol (IETF)"
    checked: 2026-12-23
    expect: ["smtp"]
  - url: https://www.rfc-editor.org/rfc/rfc6335
    title: "RFC 6335, Service Name and Port Number Procedures (IETF)"
    checked: 2026-12-23
    expect: ["Service Name and Port Number Procedures"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Firewall-Audit meldet unverschlüsselte Administrationsports am Edge-Gateway
Für ein kleines Rechenzentrum wird eine neue Firewall-Richtlinie erstellt. Das Sicherheitsteam übergibt dem Netzwerktechniker eine Anwendungsliste: ein Webportal, ein SFTP-Eingang für Lieferanten, ein Mail-Relay, ein Monitoringsystem, ein Verzeichnisdienst und eine Datenbank. Für jede Zeile braucht die Firewall ein Protokoll (TCP oder UDP) und einen Port. Eine falsche Nummer legt entweder die Anwendung lahm oder reißt eine Sicherheitslücke auf. Der Techniker muss die gängigen Ports auswendig kennen und unbekannte auf einem laufenden System bestätigen.
:::

## Wichtige TCP- und UDP-Ports sowie Klartextrisiken beherrschen

### Wie Ports funktionieren

Ein Port ist eine 16-Bit-Zahl (0 bis 65535) auf Layer 4, die eine Anwendung auf einem Host identifiziert. Die Internet Assigned Numbers Authority (IANA) teilt sie in drei Bereiche ein:

- **Well-Known Ports** 0 bis 1023, vergeben für Standarddienste.
- **Registered Ports** 1024 bis 49151, von Herstellern registriert.
- **Dynamische oder ephemere Ports** 49152 bis 65535, von Clients als Quellports genutzt (viele Betriebssysteme verwenden leicht abweichende Bereiche).

Ein **Socket** ist die Kombination aus IP-Adresse, Protokoll und Port. Ein Server **lauscht** auf einem Port, ein Client verbindet sich von einem zufälligen ephemeren Port aus, sodass jede Verbindung durch die vier Werte Quell-IP, Quellport, Ziel-IP und Zielport eindeutig bestimmt ist.

### Die wichtigste Port-Tabelle

| Port | Protokoll | Dienst | Hinweise |
|---|---|---|---|
| 20, 21 | TCP | FTP Daten, Steuerung | Klartext, vermeiden |
| 22 | TCP | SSH, SCP, SFTP | Verschlüsselte Remote-Shell und Dateiübertragung |
| 23 | TCP | Telnet | Klartext, durch SSH ersetzen |
| 25 | TCP | SMTP | Mailversand von Server zu Server |
| 53 | UDP und TCP | DNS | TCP für Zonentransfers und große Antworten |
| 67, 68 | UDP | DHCP-Server, -Client | |
| 69 | UDP | TFTP | Keine Authentifizierung |
| 80 | TCP | HTTP | |
| 110 | TCP | POP3 | Unverschlüsselter Mailabruf |
| 123 | UDP | NTP | |
| 143 | TCP | IMAP | |
| 161, 162 | UDP | SNMP Agent, Trap | v3 ergänzt Sicherheit |
| 389 | TCP und UDP | LDAP | Verzeichnisabfragen |
| 443 | TCP | HTTPS | HTTP über TLS (und QUIC nutzt UDP 443) |
| 445 | TCP | SMB | Windows-Dateifreigabe |
| 514 | UDP | Syslog | Häufig auch TCP 514 oder 6514 (TLS) |
| 587 | TCP | SMTP Submission | Client zum Mailserver, mit STARTTLS |
| 636 | TCP | LDAPS | LDAP über TLS |
| 993, 995 | TCP | IMAPS, POP3S | Mailabruf über TLS |
| 1433 | TCP | Microsoft SQL Server | |
| 1521 | TCP | Oracle-Datenbank | |
| 3306 | TCP | MySQL / MariaDB | |
| 3389 | TCP | Remote Desktop (RDP) | |
| 5060, 5061 | TCP und UDP | SIP, SIP über TLS | VoIP-Signalisierung |

Sichere Nachfolger folgen einem klaren Muster: Telnet zu SSH, FTP zu SFTP oder FTPS, HTTP zu HTTPS, LDAP zu LDAPS, SNMPv1 oder v2c zu SNMPv3.

### TCP im Vergleich zu UDP

| Merkmal | TCP | UDP |
|---|---|---|
| Verbindung | Handshake vorab | Keine |
| Zuverlässigkeit | Bestätigt, erneute Übertragung | Best Effort |
| Reihenfolge | Sequenziert | Nicht garantiert |
| Overhead | Mindestens 20 Byte Header | 8 Byte |
| Typischer Einsatz | Web, Mail, Dateiübertragung, SSH | DNS-Abfragen, DHCP, Sprache, Video, NTP, SNMP |

TCP bietet zudem Flusskontrolle über das Fenster (Window) sowie Überlastungskontrolle. Eine Anwendung kann beide kombinieren: DNS nutzt UDP für gewöhnliche Abfragen und TCP, wenn die Antwort zu groß für ein Datagramm ist.

### IP-Protokollnummern

Nicht jedes Protokoll verwendet Ports. Layer-3-Protokolle werden durch die Protokollnummer im IP-Header gekennzeichnet: ICMP hat 1, TCP hat 6, UDP hat 17, GRE hat 47, ESP hat 50, AH hat 51 und OSPF hat 89. Eine Firewall, die IPsec durchlassen soll, muss Protokoll 50 (ESP) sowie UDP 500 (IKE) und UDP 4500 (NAT Traversal) erlauben.

### Ports auf einem laufenden System finden

Sie können das Betriebssystem fragen, welche Dienste lauschen. Unter Windows nutzen Sie `netstat -ano`, unter Linux `ss -tuln`.

```oca-lab
{
  "id": "netp-l-1-4-port-policy",
  "type": "policy",
  "evaluation": "first-match",
  "title": "Port-Härtung an der Edge-Firewall (first-match)",
  "prompt": "Konfigurieren Sie die Regeln so, dass TCP 443 (HTTPS) und TCP 22 (SSH aus admin_net) erlaubt sind, während Klartext-Telnet (TCP 23) und HTTP (TCP 80) blockiert werden.",
  "trademark": "Simuliertes Browser-Labor ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "rules": [
    {
      "id": "deny-telnet",
      "effect": "DENY",
      "subject": "*",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "enabled": false
    },
    {
      "id": "allow-https",
      "effect": "ALLOW",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "edge/portal",
      "enabled": true
    },
    {
      "id": "allow-ssh-admin",
      "effect": "ALLOW",
      "subject": "admin_net",
      "action": "tcp:22",
      "resource": "edge/bastion",
      "enabled": true
    },
    {
      "id": "allow-telnet-old",
      "effect": "ALLOW",
      "subject": "*",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "enabled": true
    },
    {
      "id": "deny-all",
      "effect": "DENY",
      "subject": "*",
      "action": "*",
      "resource": "*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Internet-Client greift per TCP 443 auf das Portal zu",
      "subject": "internet",
      "action": "tcp:443",
      "resource": "edge/portal",
      "expect": "ALLOW",
      "explain": "HTTPS-Verkehr trifft auf allow-https."
    },
    {
      "label": "Admin-Subnetz verbindet per SSH (TCP 22) zur Bastion",
      "subject": "admin_net",
      "action": "tcp:22",
      "resource": "edge/bastion",
      "expect": "ALLOW",
      "explain": "Verschlüsseltes SSH aus admin_net trifft auf allow-ssh-admin."
    },
    {
      "label": "Internet-Client versucht Telnet auf TCP 23",
      "subject": "internet",
      "action": "tcp:23",
      "resource": "edge/bastion",
      "expect": "DENY",
      "explain": "Aktivieren Sie deny-telnet oberhalb von allow-telnet-old (first-match)."
    },
    {
      "label": "Internet-Client versucht HTTP auf TCP 80",
      "subject": "internet",
      "action": "tcp:80",
      "resource": "edge/portal",
      "expect": "DENY",
      "explain": "Das implizite deny-all blockiert unzulässiges TCP 80."
    }
  ]
}
```

## Dienste durch Ersetzen unsicherer Protokolle absichern

Erstellen Sie anhand der vom Sicherheitsteam bereitgestellten Liste die Firewall-Regeltabelle.

| Anwendung | Erlauben von | Ziel | Protokoll/Port |
|---|---|---|---|
| Webportal | Internet | Webserver | TCP 443 |
| SFTP für Lieferanten | Lieferanten-IPs | SFTP-Server | TCP 22 |
| Mail-Relay | Internet | Mail-Gateway | TCP 25 |
| Überwachung | Überwachungsserver | alle Geräte | UDP 161 (SNMP), ICMP |
| Verzeichnisdienst | Server | Domänencontroller | TCP/UDP 389, TCP 636 |
| Datenbank | Anwendungsserver | Datenbankserver | TCP 1433 |

Prüfen Sie anschließend, auf welchen Ports die einzelnen Server tatsächlich lauschen. Auf einem Windows-Webserver:

```
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:443     0.0.0.0:0   LISTENING   4
  TCP    0.0.0.0:3389    0.0.0.0:0   LISTENING   1020
  TCP    0.0.0.0:445     0.0.0.0:0   LISTENING   4
```

Die Ports 3389 und 445 sind auf allen Schnittstellen geöffnet. Keiner davon steht für diesen Server auf der Liste. Beschränken oder schließen Sie sie daher. Unter Linux:

```
$ ss -tuln
Netid State  Local Address:Port
tcp   LISTEN 0.0.0.0:22
tcp   LISTEN 0.0.0.0:443
udp   UNCONN 0.0.0.0:123
```

So prüfen Sie die Erreichbarkeit von einem anderen Rechner ohne Anwendungsclient:

```
$ nc -zv 10.30.4.20 1433
Connection to 10.30.4.20 1433 port [tcp/ms-sql-s] succeeded!
PS C:\> Test-NetConnection 10.30.4.20 -Port 1433
```

UDP lässt sich schwerer testen, da es keinen Handshake gibt. Ein stummer Port kann offen oder gefiltert sein.

Die Standardnamen unter Windows und Linux ordnen Nummern in der `services`-Datei (`C:\Windows\System32\drivers\etc\services` oder `/etc/services`) Diensten zu, weshalb Werkzeuge `ms-sql-s` statt `1433` ausgeben.

Prüfen Sie in Firewall-Tickets immer Protokoll und Richtung: TCP 53 allein bricht normale UDP-53-DNS-Abfragen.

### Portänderungen vor dem Schließen des Tickets validieren

Für die Änderung am Edge-Gateway erfasst das Ticket Anwendungsverantwortliche, Quellbereich, Zielhost, Transportprotokoll, Port, Begründung sowie Ablauf- oder Prüftermin. Die angeforderte HTTPS-Regel erlaubt TCP 443 aus dem Internet bis zur Web-Ebene. SSH über TCP 22 ist nur vom Administrationsnetz zum Bastion-Host erlaubt. Telnet über TCP 23 und unverschlüsseltes HTTP über TCP 80 bleiben gesperrt. Übernehmen Sie einen Port nicht ungeprüft aus einer Dienstnamen-Suche: Prüfen Sie die tatsächliche Anwendung und Verkehrsrichtung. Im Wartungsfenster testen Sie das Portal über HTTPS, den SSH-Zugriff einer autorisierten Administrationsperson zum Bastion-Host und den blockierten SSH-Zugriff eines nicht autorisierten Quellnetzes. Prüfen Sie erneut die Listener auf dem Host und die Firewall-Protokolle auf die erwarteten Erlaubnis- und Ablehnungsentscheidungen. Tauchen TCP 3389 oder 445 auf dem öffentlich erreichbaren Host ohne dokumentierte Aufgabe auf, schränken Sie sie über die genehmigte Änderung ein. Eine erfolgreiche TCP-Verbindung belegt nur, dass ein Listener geantwortet hat, nicht dass die Anwendung korrekt authentifiziert oder sicher ist. Aktualisieren Sie das Inventar und hängen Sie die Regelbelege vor und nach der Änderung an das Ticket.

:::predict Welcher TCP-Port transportiert SFTP und worin unterscheidet es sich von FTPS?
SFTP läuft über SSH auf TCP 22; FTPS erweitert klassisches FTP (TCP 21) um TLS.
:::

:::warning UDP-DNS-Abfragen nicht mit TCP-Zonentransfers verwechseln
- **Sichere und Klartext-Ports verwechseln.** 143 gegenüber 993, 110 gegenüber 995, 389 gegenüber 636 und 80 gegenüber 443 unterscheiden sich durch die Verschlüsselung.
- **Vergessen, dass DNS auch TCP nutzt.** Das Blockieren von TCP 53 verhindert große Antworten und Zonentransfers.
- **Ports "zur Sicherheit" öffnen.** Jeder offene Port vergrößert die Angriffsfläche. Erlauben Sie nur das, was die Anwendung benötigt.
- **Nur Namen auswendig lernen.** Die Prüfung nennt oft eine Nummer und fragt nach dem Dienst oder umgekehrt.
- **Annehmen, der Port beweise den Dienst.** Auf jedem Port kann theoretisch jeder Dienst laufen. Ein Paketmitschnitt oder ein Banner zeigt das tatsächliche Protokoll.
- **Protokollnummern vergessen.** ESP und GRE besitzen keine Ports. Nach "Port 50" zu filtern ergibt keinen Sinn.
:::

:::exam-lens Bekannte Ports und Transportprotokolle präzise zuordnen
- Ordnen Sie einen Dienst seinem Port und Transportprotokoll zu, einschließlich der sicheren Variante.
- Wählen Sie TCP oder UDP für eine Anwendung anhand ihres Bedarfs an Zuverlässigkeit.
- Erkennen Sie Protokollnummern wie ESP, AH, GRE und ICMP.
- Schreiben oder interpretieren Sie eine einfache Erlaubnisregel für einen beschriebenen Dienst.
- Nutzen Sie `netstat` oder `ss`, um zu ermitteln, welche Ports lauschen.

Wichtige Punkte:

- Die Ports 0 bis 1023 sind Well-Known Ports, während Clients hohe ephemere Ports verwenden.
- Merken Sie sich SSH 22, DNS 53, DHCP 67 und 68, HTTP 80, HTTPS 443, SMB 445, RDP 3389, SNMP 161, NTP 123 und Syslog 514.
- TCP bietet zuverlässige, geordnete Zustellung, UDP bietet geringen Overhead.
- Sichere Protokolle verwenden häufig einen anderen Port als ihr unverschlüsseltes Gegenstück.
- Layer-3-Protokolle wie ICMP, ESP, AH und GRE nutzen Protokollnummern statt Ports.
:::
