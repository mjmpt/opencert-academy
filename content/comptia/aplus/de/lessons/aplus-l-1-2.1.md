---
id: aplus-l-1-2.1
exam: aplus
lang: de
title: "TCP, UDP, Ports und die Protokolle im Technikeralltag"
summary: "Wie sich TCP und UDP unterscheiden, was Portnummern bedeuten und welche bekannten Ports zu den Diensten gehören, die Sie im Support konfigurieren, filtern und entstören."
---

## Szenario

Eine kleine Steuerkanzlei hat am Wochenende ihren Router ausgetauscht. Am Montag können die Mitarbeiter im Web surfen, aber der Scanner kann keine E-Mails versenden, niemand erreicht von zu Hause aus den Remotedesktop-Server, und die Dateifreigabe auf dem alten NAS ist von einer Zweigstelle aus nicht erreichbar. Die Firewall des neuen Routers lässt standardmäßig nur die gebräuchlichsten Ports durch. Um das Problem zu beheben, müssen Sie wissen, welche Protokolle TCP oder UDP verwenden, auf welchen Portnummern sie lauschen und wie Sie prüfen, was tatsächlich aktiv ist.

## Was Sie wissen müssen

### Transportschicht: TCP und UDP

Anwendungen senden Daten über IP mithilfe eines von zwei wichtigen Transportprotokollen.

**Transmission Control Protocol (TCP)** ist verbindungsorientiert. Bevor Daten fließen, führen die beiden Hosts einen **Drei-Wege-Handshake (Three-Way Handshake)** durch (SYN, SYN-ACK, ACK). TCP nummeriert jedes Byte, bestätigt empfangene Segmente, sendet verlorene Daten erneut, setzt Segmente wieder in die richtige Reihenfolge und drosselt die Übertragung bei Überlastung des Netzes (Fluss- und Überlastungskontrolle). Es wird überall dort eingesetzt, wo jedes Byte zählt: Webseiten, E-Mail, Dateiübertragung, Remotesitzungen.

**User Datagram Protocol (UDP)** ist verbindungslos. Es versendet Datagramme ohne Handshake, Empfangsbestätigungen oder erneutes Senden. Dadurch ist es schlanker und schneller, was zu kurzen Anfrage-Antwort-Abläufen (DNS, DHCP) und Echtzeitverkehr (Sprache, Video, Gaming) passt, bei dem verspätete Daten ohnehin nutzlos sind. Wird Zuverlässigkeit benötigt, kümmert sich die Anwendung selbst darum.

| Merkmal | TCP | UDP |
|---|---|---|
| Verbindungsaufbau | Drei-Wege-Handshake | Keiner |
| Zuverlässigkeit | Bestätigungen und erneutes Senden | Keine auf der Transportschicht |
| Reihenfolge | Garantiert | Nicht garantiert |
| Overhead | Höher (mindestens 20 Byte Header) | Geringer (8 Byte Header) |
| Typische Nutzung | HTTP/HTTPS, SSH, SMTP, RDP, SMB | DNS-Abfragen, DHCP, SNMP, VoIP, Streaming |

### Ports und Sockets

Ein **Port** ist eine 16-Bit-Zahl (0 bis 65535), die einen Dienst auf einem Host kennzeichnet. Die Ports 0 bis 1023 sind **Well-Known Ports**, die Standarddiensten zugewiesen sind. Ein **Socket** ist die Kombination aus IP-Adresse, Protokoll und Port, zum Beispiel 192.168.1.20 TCP 443. Der Client verwendet einen zufälligen hohen **ephemeren Port** als Quellport und den Well-Known Port des Servers als Zielport.

### Wichtige Ports im Überblick

| Port | Protokoll | Transport | Zweck |
|---|---|---|---|
| 20, 21 | FTP | TCP | Dateiübertragung (Daten, Steuerung), unverschlüsselt |
| 22 | SSH / SFTP | TCP | Sichere Remote-Shell und Dateiübertragung |
| 23 | Telnet | TCP | Unverschlüsseltes Remote-Terminal (vermeiden) |
| 25 | SMTP | TCP | Mailtransfer zwischen Servern; Relays |
| 53 | DNS | UDP und TCP | Namensauflösung (TCP für große Antworten und Zonentransfers) |
| 67, 68 | DHCP | UDP | Adresszuweisung (Server 67, Client 68) |
| 80 | HTTP | TCP | Web, unverschlüsselt |
| 110 | POP3 | TCP | E-Mail-Abruf |
| 137 bis 139 | NetBIOS über TCP/IP | UDP und TCP | Ältere Windows-Namens- und Sitzungsdienste |
| 143 | IMAP | TCP | E-Mail-Abruf mit serverseitigen Ordnern |
| 161, 162 | SNMP | UDP | Geräteüberwachung (162 für Traps) |
| 389 | LDAP | TCP und UDP | Verzeichnisabfragen |
| 443 | HTTPS | TCP (und UDP für HTTP/3) | Verschlüsseltes Web |
| 445 | SMB / CIFS | TCP | Windows-Datei- und Druckerfreigabe |
| 3389 | RDP | TCP und UDP | Remotedesktop |

Sichere E-Mail-Varianten tauchen häufig in Tickets auf: SMTP-Einlieferung mit STARTTLS auf Port 587, SMTPS auf 465, IMAPS auf 993 und POP3S auf 995. Clients nutzen normalerweise Port 587, um Mails beim Anbieter einzuliefern; Port 25 dient vor allem der Server-zu-Server-Weiterleitung und wird von Internetanbietern häufig blockiert.

### Protokolle verständlich erklärt

- **FTP** überträgt Zugangsdaten im Klartext; bevorzugen Sie **SFTP** (über SSH) oder FTPS.
- **SSH** hat **Telnet** für den Kommandozeilen-Fernzugriff abgelöst, weil es die Sitzung verschlüsselt.
- **SMTP** versendet E-Mails; **POP3** lädt sie herunter und löscht sie meist vom Server; **IMAP** belässt E-Mails auf dem Server und synchronisiert Ordner zwischen Geräten.
- **DNS** übersetzt Namen in IP-Adressen; **DHCP** versorgt Hosts mit ihren IP-Einstellungen.
- **HTTP/HTTPS** übertragen Webverkehr; HTTPS nutzt TLS zur Verschlüsselung.
- **SMB** gibt Dateien und Drucker in Windows-Netzwerken frei; **RDP** liefert eine grafische Remote-Oberfläche.
- **LDAP** fragt Verzeichnisse wie Active Directory ab; **SNMP** überwacht Netzwerkgeräte.

## So funktioniert es in der Praxis

Lösen Sie die Tickets der Steuerkanzlei der Reihe nach.

**Scanner-E-Mail.** Der Scanner ist auf SMTP über Port 25 zum Server des Anbieters eingestellt, und der neue Router blockiert ausgehenden Verkehr auf Port 25. Stellen Sie den Scanner auf SMTP-Einlieferung über Port 587 mit STARTTLS und Authentifizierung um, wie es der Anbieter dokumentiert. Testen Sie die Einstellung, indem Sie einen Scan an sich selbst senden.

**Remotedesktop von zu Hause.** TCP 3389 direkt ins Internet zu öffnen lädt zu Passwort-Rateangriffen ein. Die bessere Lösung ist ein VPN oder ein Remotedesktop-Gateway und anschließend RDP innerhalb des Tunnels. Dokumentieren Sie die Entscheidung im Ticket.

**Dateifreigabe in der Zweigstelle.** SMB nutzt TCP 445. Prüfen Sie, ob das Site-to-Site-VPN Port 445 zwischen den Subnetzen zulässt.

Um zu prüfen, auf welchen Ports ein Windows-Server lauscht, verwenden Sie `netstat`:

```text
C:\> netstat -ano | findstr LISTENING
  TCP    0.0.0.0:445      0.0.0.0:0    LISTENING    4
  TCP    0.0.0.0:3389     0.0.0.0:0    LISTENING    1212
  TCP    0.0.0.0:135      0.0.0.0:0    LISTENING    980
```

`-a` zeigt alle Verbindungen und lauschenden Ports an, `-n` gibt Zahlen statt Namen aus und `-o` zeigt die Prozess-ID, die Sie im Task-Manager zuordnen können. Von einem Client aus kann PowerShell einen einzelnen TCP-Port testen:

```text
PS> Test-NetConnection fileserver01 -Port 445
TcpTestSucceeded : True
```

Unter Linux listet `ss -tulpn` lauschende TCP- und UDP-Sockets samt Prozessnamen auf.

## Häufige Fehler

- **RDP oder SMB direkt ins Internet öffnen.** Beide sind häufige Angriffsziele. Nutzen Sie stattdessen ein VPN oder ein Gateway.
- **Annehmen, DNS nutze nur UDP.** Große Antworten und Zonentransfers verwenden TCP 53, daher müssen Firewalls bei Bedarf beides zulassen.
- **POP3 und IMAP verwechseln.** POP3 lädt E-Mails auf ein einzelnes Gerät herunter; IMAP hält sie auf allen Geräten synchron.
- **Einen UDP-Dienst mit einem TCP-Tool testen.** `Test-NetConnection -Port` prüft ausschließlich TCP; ein UDP-Dienst wie SNMP erfordert eine andere Prüfung.
- **Aus Bequemlichkeit unverschlüsselte Protokolle verwenden.** Telnet, FTP und HTTP legen Zugangsdaten offen; wählen Sie SSH, SFTP und HTTPS.

## Prüfungsschwerpunkt

- Vergleichen Sie TCP und UDP: verbindungsorientiert gegenüber verbindungslos und welche Dienste welches Protokoll nutzen.
- Ordnen Sie gängige Dienste ihren Portnummern und dem Transportprotokoll zu.
- Wählen Sie einen sicheren Ersatz für ein unsicheres Protokoll (SSH statt Telnet, SFTP statt FTP, HTTPS statt HTTP).
- Entscheiden Sie anhand der Portkenntnisse, welche Firewall-Regel ein Dienst benötigt.

## Zusammenfassung

- TCP ist zuverlässig und geordnet; UDP ist schnell und verbindungslos.
- Ports identifizieren Dienste; Clients nutzen ephemere Quellports.
- Lernen Sie die wichtigsten Ports: 20/21, 22, 23, 25, 53, 67/68, 80, 110, 137 bis 139, 143, 161/162, 389, 443, 445, 3389.
- Nutzen Sie `netstat -ano` und `Test-NetConnection`, um aktive Dienste und Erreichbarkeit zu prüfen.
- Bevorzugen Sie verschlüsselte Protokolle und vermeiden Sie es, RDP und SMB direkt ins Internet freizugeben.
