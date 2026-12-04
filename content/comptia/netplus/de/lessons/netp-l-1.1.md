---
id: netp-l-1.1
exam: netplus
lang: de
title: "Das OSI-Modell, Schicht für Schicht"
summary: "Was jede der sieben Schichten leistet, welche Geräte und Protokolle dort arbeiten und wie Sie das Modell zur Fehlerlokalisierung nutzen."
---

## Szenario

Um 09:10 Uhr meldet eine Außenstelle, dass "das Internet ausgefallen ist". Der Helpdesk muss drei Meldungen sortieren. Ein Benutzer sieht keine Link-LED an seinem Laptop. Ein anderer kann `https://10.20.0.5` öffnen, aber nicht `https://intranet`. Ein dritter kann das Gateway pingen, doch eine Webanwendung läuft in ein Timeout. Drei verschiedene Symptome, drei verschiedene Schichten. Das Referenzmodell Open Systems Interconnection (OSI) gibt dem Team ein gemeinsames Vokabular, sodass es "das ist ein Layer-1-Problem" oder "das klingt nach Layer 7" sagen und innerhalb einer Minute zum richtigen Werkzeug greifen kann.

## Was Sie wissen müssen

### Warum es ein Schichtenmodell gibt

Ein Netzwerk muss Bits über Kupfer, Glasfaser oder Funk transportieren, Geräte adressieren, Pfade auswählen, Daten zuverlässig zustellen und sie einer Anwendung übergeben. Keine einzelne Softwarekomponente erledigt all das allein. Das OSI-Modell teilt die Arbeit in sieben Schichten auf. Jede Schicht kommuniziert mit der Schicht direkt darüber und darunter sowie mit derselben Schicht auf dem anderen Host. Eine Schicht muss nur die Schnittstelle zu ihren Nachbarn kennen, sodass Sie WLAN gegen Ethernet auf Layer 1 und 2 tauschen können, ohne einen Webbrowser auf Layer 7 zu verändern.

Das Modell ist eine Lehr- und Fehlerbehebungsreferenz. Reale Protokollstacks wie TCP/IP bilden es nicht exakt eins zu eins ab, doch die Prüfung und jeder Hersteller verwenden weiterhin die OSI-Schichtnummern.

### Die sieben Schichten

| Schicht | Name | Aufgabe | Dateneinheit (PDU) | Typische Beispiele |
|---|---|---|---|---|
| 7 | Anwendungsschicht (Application) | Netzwerkdienste für Anwendungen | Daten | HTTP, DNS, SMTP, SSH |
| 6 | Darstellungsschicht (Presentation) | Kodierung, Komprimierung, Verschlüsselungsformat | Daten | TLS-Formatierung, JPEG, ASCII/Unicode |
| 5 | Sitzungsschicht (Session) | Dialoge öffnen, verwalten und schließen | Daten | RPC, NetBIOS-Sitzungen, SQL-Sitzungen |
| 4 | Transportschicht (Transport) | Ende-zu-Ende-Zustellung, Ports, Zuverlässigkeit | Segment (TCP) / Datagramm (UDP) | TCP, UDP |
| 3 | Vermittlungsschicht (Network) | Logische Adressierung und Routing | Paket | IPv4, IPv6, ICMP, Router |
| 2 | Sicherungsschicht (Data Link) | Lokale Zustellung per MAC-Adresse, Framing, Fehlererkennung | Frame | Ethernet, 802.11, Switches, ARP |
| 1 | Bitübertragungsschicht (Physical) | Signale auf dem Übertragungsmedium | Bits | Kabel, Glasfaser, Funk, Hubs, Stecker |

Eine verbreitete englische Merkhilfe von unten nach oben lautet "Please Do Not Throw Sausage Pizza Away" und von oben nach unten "All People Seem To Need Data Processing". Nutzen Sie die Eselsbrücke, die Ihnen am besten liegt, aber achten Sie darauf, sowohl die Nummern als auch die Namen sicher zu beherrschen.

### Layer 1: Bitübertragungsschicht (Physical)

Layer 1 definiert Spannungen, Lichtimpulse, Funkfrequenzen, Pinbelegungen, Stecker und Kabellängen. Diese Schicht versteht weder Adressen noch Nutzdaten. Hubs, Repeater, Medienkonverter, Patchpanels und die Verkabelung gehören zu Layer 1. Fehler auf dieser Schicht sind meist grundlegend: Ein Kabel ist nicht eingesteckt, eine Glasfaser ist zu stark gebogen oder ein Port hat keinen Strom. Das Symptom ist fast immer "kein Link".

### Layer 2: Sicherungsschicht (Data Link)

Layer 2 transportiert Frames zwischen Geräten im selben lokalen Netzwerk. Dazu nutzt diese Schicht Media-Access-Control-Adressen (MAC-Adressen), 48 Bit lang und notiert als `00:1A:2B:3C:4D:5E`. Sowohl Ethernet (IEEE 802.3) als auch WLAN (IEEE 802.11) arbeiten hier. Layer 2 fügt einen Header mit Quell- und Ziel-MAC-Adresse sowie einen Trailer mit einer Frame Check Sequence (FCS) zur Erkennung von Übertragungsfehlern hinzu. Switches und Bridges sind Layer-2-Geräte. Das Address Resolution Protocol (ARP, RFC 826) verbindet Layer 3 mit Layer 2: Es fragt "Wer hat 192.168.1.1?" und lernt die MAC-Adresse des antwortenden Geräts.

Die Sicherungsschicht wird häufig in zwei Teilschichten untergliedert: Logical Link Control (LLC) in Richtung Vermittlungsschicht und Media Access Control (MAC) in Richtung Übertragungsmedium.

### Layer 3: Vermittlungsschicht (Network)

Layer 3 gibt jedem Host eine logische Adresse und wählt einen Pfad über mehrere Netzwerke hinweg. IPv4 (RFC 791) und IPv6 verwenden Adressen, die sich zu Netzwerken zusammenfassen lassen. Router leiten Pakete anhand einer Routingtabelle zwischen Netzwerken weiter. ICMP, das Protokoll hinter `ping` und `traceroute`, sitzt ebenfalls hier. Multilayer-Switches, die Routen auswerten, sind Layer-3-Geräte.

### Layer 4: Transportschicht (Transport)

Layer 4 stellt Daten zwischen Anwendungen auf zwei Hosts zu. Portnummern identifizieren die jeweilige Anwendung. TCP (RFC 9293) ist verbindungsorientiert und bietet einen Drei-Wege-Handshake, Sequenznummern, Bestätigungen (Acknowledgements), erneute Übertragung und Flusskontrolle. UDP ist verbindungslos und ressourcenschonend und wird für DNS-Abfragen, Sprache und Video verwendet. Eine Firewall, die nach Ports filtert, arbeitet auf Layer 4.

### Layer 5, 6 und 7

Layer 5 baut Sitzungen auf, hält sie aufrecht und baut sie wieder ab, einschließlich Prüfpunkten (Checkpoints). Layer 6 übersetzt zwischen dem Datenformat der Anwendung und dem Format auf der Leitung: Zeichenkodierung, Komprimierung und Verschlüsselungsformat (zum Beispiel das TLS-Record-Format). Auf Layer 7 treffen Netzwerkdienste auf die Software der Benutzer: HTTP für Web, SMTP für E-Mail, DNS für Namen, SSH für entfernte Shells. Layer 7 bedeutet nicht "die Anwendung selbst", sondern das Protokoll, über das die Anwendung im Netzwerk kommuniziert.

In der Praxis werden die oberen drei Schichten oft als ein Block betrachtet. In der Prüfung müssen Sie Protokolle dennoch einordnen können. Merken Sie sich daher, dass TLS meist auf Layer 6 (und gelegentlich Layer 5) verortet wird und DNS sowie HTTP auf Layer 7 liegen.

### Peer-Kommunikation und die PDU

Eine Schicht auf dem Sender erstellt eine Protocol Data Unit (PDU), und die entsprechende Partnerschicht auf dem Empfänger liest sie aus. Die PDU auf Layer 4 ist ein Segment (TCP) oder Datagramm (UDP), auf Layer 3 ein Paket, auf Layer 2 ein Frame und auf Layer 1 Bits. Die nächste Lektion behandelt, wie Header hinzugefügt und wieder entfernt werden (Encapsulation und De-encapsulation).

## So funktioniert es in der Praxis

Nutzen Sie das Modell als Checkliste von unten nach oben. Beginnen Sie mit den drei Meldungen aus der Außenstelle im Szenario.

1. **Benutzer 1: Keine Link-LED.** Prüfen Sie Layer 1. Tauschen Sie das Patchkabel, testen Sie eine andere Netzwerkdose und kontrollieren Sie die Port-LED am Switch. Ein neues Kabel stellt den Link wieder her.
2. **Benutzer 2: `https://10.20.0.5` funktioniert, `https://intranet` nicht.** Der IP-Pfad (Layer 1 bis 4) funktioniert offensichtlich, weil die Seite über die IP-Adresse lädt. Der Fehler liegt bei der Namensauflösung auf Layer 7. Bestätigen Sie dies mit:

```
C:\> nslookup intranet
Server:  UnKnown
Address:  10.20.0.2

*** UnKnown can't find intranet: Non-existent domain
```

Dem internen DNS-Server fehlt der Eintrag, oder der Client hat das falsche DNS-Suffix. Die Lösung ist ein DNS-Eintrag, kein neues Kabel.

3. **Benutzer 3: Kann das Gateway pingen, aber die Webanwendung läuft in ein Timeout.** Layer 1 bis 3 funktionieren bis zum Gateway. Testen Sie den Transport-Port direkt:

```
PS C:\> Test-NetConnection app.example.internal -Port 443
ComputerName     : app.example.internal
RemoteAddress    : 10.30.4.20
RemotePort       : 443
TcpTestSucceeded : False
```

`TcpTestSucceeded : False` weist auf Layer 4 hin: eine Firewall-Regel oder ein Dienst, der nicht lauscht. Sie haben die drei Tickets ohne Raten auf drei Schichten aufgeteilt.

Eine zweite hilfreiche Gewohnheit besteht darin, die Schicht direkt aus der Fehlermeldung des Werkzeugs abzulesen. "Destination host unreachable" von einem lokalen Router ist Layer 3. "Connection refused" bedeutet ein Layer-4-Reset von einem Host ohne lauschenden Dienst. Ein HTTP 503 ist Layer 7, und das Netzwerk funktioniert gut genug, um eine Server-Fehlermeldung zuzustellen.

### Geräte nach Schichten

| Gerät | Schicht | Entscheidet anhand von |
|---|---|---|
| Hub, Repeater, Medienkonverter | 1 | Nichts (kopiert das Signal) |
| Bridge, Layer-2-Switch, Wireless Access Point | 2 | Ziel-MAC-Adresse |
| Router, Layer-3-Switch | 3 | Ziel-IP-Adresse |
| Stateful Firewall, Load Balancer (portbasiert) | 4 | IP-Adresse und Port |
| Proxy, Web Application Firewall, Content Filter | 7 | URL, Header, Inhalt |

## Häufige Fehler

- **Das OSI-Modell mit dem TCP/IP-Modell verwechseln.** OSI hat sieben Schichten, TCP/IP hat vier oder fünf. In der Prüfung bezieht sich "Layer 3" immer auf die OSI-Nummerierung.
- **Einen Switch auf Layer 3 einordnen.** Ein einfacher Switch leitet anhand von MAC-Adressen weiter und arbeitet auf Layer 2. Nur ein Multilayer-Switch (Layer-3-Switch) führt Routing durch.
- **"Die Anwendung" als Layer 7 ansehen.** Der Webbrowser ist nicht Layer 7. Das HTTP-Protokoll, das er spricht, ist Layer 7.
- **Layer 1 überspringen.** Ein großer Teil realer Ausfälle geht auf Kabel, SFPs und Stromversorgung zurück. Prüfen Sie den physischen Pfad, bevor Sie Konfigurationen ändern.
- **PDU-Namen durcheinanderbringen.** Ein TCP-Segment steckt in einem IP-Paket, und dieses steckt in einem Ethernet-Frame. Nennen Sie nicht alles Paket, wenn die Frage nach der Einheit auf Layer 2 fragt.
- **Das Netzwerk für einen Layer-7-Fehler verantwortlich machen.** Wenn Sie einen HTTP-Fehlercode erhalten, fließen Pakete bereits. Prüfen Sie Server oder Anwendung.

## Prüfungsschwerpunkt

- Nennen Sie Nummer, Aufgabe und PDU jeder Schicht.
- Ordnen Sie Geräte (Hub, Switch, Router, Firewall, Proxy) und Protokolle (ARP, IP, ICMP, TCP, UDP, TLS, HTTP) der richtigen Schicht zu.
- Bestimmen Sie anhand eines Symptoms die wahrscheinlichste Schicht einer Störung.
- Unterscheiden Sie MAC-Adresse (Layer 2), IP-Adresse (Layer 3) und Port (Layer 4).
- Wissen Sie, dass Encapsulation beim Sender nach unten durch den Stack läuft und De-encapsulation beim Empfänger nach oben.

## Zusammenfassung

- OSI umfasst sieben Schichten: Physical, Data Link, Network, Transport, Session, Presentation und Application.
- Layer 1 kümmert sich um Signale, Layer 2 um lokale Frames und MAC-Adressen, Layer 3 um IP-Adressierung und Routing, Layer 4 um Ports und Zuverlässigkeit.
- Die PDUs lauten Bits, Frames, Pakete, Segmente oder Datagramme und anschließend Daten.
- Hubs arbeiten auf Layer 1, Switches auf Layer 2, Router auf Layer 3 sowie Proxys und Web-Firewalls auf Layer 7.
- Beheben Sie Fehler von unten nach oben oder anhand der Symptome, und lassen Sie die Fehlermeldung die betroffene Schicht benennen.
