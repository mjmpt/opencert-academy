---
id: netp-l-1.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.1]
lang: de
title: "TCP/IP-Modell, Kapselung und das Format auf der Leitung"
summary: "Wie Daten auf dem Weg durch den Stack verpackt werden, wie das TCP/IP-Modell auf OSI abbildet und welche Felder ein aufgezeichneter Frame enthält."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["fragment"]
  - url: https://www.rfc-editor.org/rfc/rfc768
    title: "RFC 768, User Datagram Protocol (IETF)"
    checked: 2026-11-23
    expect: ["datagram"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-23
    expect: ["handshake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Paketmitschnitt zeigt MTU-Fragmentierung und Reset-Flags
Ein Sicherheitsingenieur fragt einen Nachwuchstechniker, warum eine Firewall-Regel, die "Port 445" blockiert, offenbar auch Datenverkehr betrifft, den der Techniker für "nur IP" hielt. Der Techniker öffnet einen Paketmitschnitt und sieht einen Ethernet-Frame, der ein IPv4-Paket enthält, das ein TCP-Segment enthält, in dem eine SMB-Nachricht steckt. Um das Verhalten der Firewall zu erklären, muss der Techniker diese Verschachtelung von außen nach innen lesen. Diese Lektion zeigt, wie diese Verschachtelung entsteht und wie sich das TCP/IP-Modell zu den sieben OSI-Schichten verhält.
:::

## Kapselung durch den vierschichtigen TCP/IP-Stack verfolgen

### Das TCP/IP-Modell

TCP/IP wurde entwickelt, bevor das OSI-Modell fertiggestellt war, und genau darauf läuft das Internet. Es wird meist mit vier Schichten dargestellt (einige Lehrbücher teilen die unterste Schicht auf, um fünf zu erhalten).

| TCP/IP-Schicht | Abgedeckte OSI-Schichten | Beispiele |
|---|---|---|
| Anwendung (Application) | 5, 6, 7 | HTTP, DNS, SMTP, SSH, DHCP |
| Transport | 4 | TCP, UDP |
| Internet | 3 | IPv4, IPv6, ICMP |
| Netzzugang (Link / Network Access) | 1, 2 | Ethernet, Wi-Fi, ARP |

Wenn eine Frage von der "Internetschicht" spricht, ist OSI Layer 3 gemeint. Wenn sie von der "Link-Schicht" spricht, sind Layer 1 und 2 zusammen gemeint.

### Kapselung (Encapsulation)

Wenn eine Anwendung Daten sendet, fügt jede Schicht ihren eigenen Header (und manchmal einen Trailer) um die Daten herum hinzu, die sie von der darüberliegenden Schicht erhalten hat. Das nennt man Encapsulation (Kapselung).

1. Die Anwendung erzeugt Nutzdaten, zum Beispiel eine HTTP-Anfrage.
2. TCP fügt einen Header mit Quell- und Zielport, Sequenznummer, Bestätigungsnummer (Acknowledgement Number), Flags und Fenstergröße (Window) hinzu. Daten plus TCP-Header ergeben ein **Segment**.
3. IP fügt einen Header mit Quell- und Ziel-IP-Adresse, TTL und Protokollnummer hinzu. Das Ergebnis ist ein **Paket**.
4. Ethernet fügt einen Header mit Ziel- und Quell-MAC-Adresse sowie einem EtherType hinzu, dazu einen Trailer mit der Frame Check Sequence. Das Ergebnis ist ein **Frame**.
5. Die Bitübertragungsschicht sendet den Frame als **Bits**.

Der Empfänger kehrt den Vorgang um (De-encapsulation): Er prüft die FCS, entfernt den Ethernet-Header, liest den IP-Header, entfernt ihn, liest den TCP-Header und übergibt die Daten an die Anwendung auf dem passenden Port.

### Die wichtigsten Header

**Ethernet-II-Frame**

| Feld | Größe | Zweck |
|---|---|---|
| Ziel-MAC | 6 Byte | Nächster Hop auf der lokalen Verbindung |
| Quell-MAC | 6 Byte | Sender dieses Frames |
| EtherType | 2 Byte | Nutzlasttyp: 0x0800 IPv4, 0x86DD IPv6, 0x0806 ARP |
| Nutzlast (Payload) | 46 bis 1500 Byte | Das Paket |
| FCS | 4 Byte | Erkennt Übertragungsfehler |

Die maximale Nutzlast im Standard-Ethernet beträgt 1500 Byte. Dieser Wert ist die Maximum Transmission Unit (MTU).

Der **IPv4-Header** (RFC 791) ist mindestens 20 Byte lang. Felder, die Sie erkennen sollten: Version, Header-Länge, DSCP/ECN (Priorität), Gesamtlänge, Identification, Flags und Fragment Offset (bei Paketaufteilung), TTL, Protocol (1 ICMP, 6 TCP, 17 UDP), Header Checksum sowie Quell- und Zieladresse.

Der **TCP-Header** (RFC 9293) ist mindestens 20 Byte lang: Quellport, Zielport, Sequenznummer, Bestätigungsnummer, Flags (SYN, ACK, FIN, RST, PSH, URG), Window Size und Checksum. **UDP** (RFC 768) umfasst nur 8 Byte: Quellport, Zielport, Länge und Checksum.

### MAC-Adressen ändern sich pro Hop, IP-Adressen nicht

Wenn ein Host ein Paket an ein Ziel in einem anderen Netzwerk sendet, bleibt die Ziel-IP-Adresse über den gesamten Pfad unverändert. Die Ziel-MAC-Adresse ändert sich an jedem Router: Der Host adressiert den Frame zunächst an die MAC-Adresse seines Standardgateways, das Gateway erstellt für die nächste Teilstrecke einen neuen Frame und so weiter. Deshalb muss ein Switch nur lokale MAC-Adressen lernen und ein Router nur Netzwerke kennen.

### Fragmentierung und MTU

Ist ein Paket größer als die Link-MTU, kann IPv4 es fragmentieren (RFC 791 definiert den Fragment Offset und das Flag "Don't Fragment"). IPv6 erlaubt Routern keine Fragmentierung; der Sender muss Pakete anhand der Path MTU passend dimensionieren. Tunnel wie VPNs fügen zusätzliche Header hinzu, wodurch die nutzbare MTU schrumpft. Ein typisches Symptom einer zu großen MTU ist, dass kleine Pings funktionieren, große Dateiübertragungen jedoch hängen bleiben.

### Der Drei-Wege-Handshake

TCP startet eine Verbindung mit SYN, SYN-ACK, ACK. Der Client sendet SYN mit einer initialen Sequenznummer. Der Server antwortet mit SYN-ACK. Der Client sendet ACK, und Nutzdaten können fließen. Der Verbindungsabbau nutzt FIN und ACK von beiden Seiten, während ein RST die Verbindung abrupt zurücksetzt. UDP hat keinen Handshake.

```oca-walkthrough
{
  "id": "netp-l-1-1b-tcp-handshake",
  "mode": "flow",
  "platform": "TCP/IP-Transportschicht",
  "title": "TCP-Three-Way-Handshake vor der Datenübertragung",
  "caption": "Der Abgleich der Sequenznummern sichert zuverlässige, geordnete Zustellung vor dem Nutzdatenfluss.",
  "trademark": "Beispielhafte Darstellung ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "nodes": [
    {
      "id": "syn",
      "label": "1. SYN",
      "sub": "Client -> Server"
    },
    {
      "id": "synack",
      "label": "2. SYN-ACK",
      "sub": "Server -> Client"
    },
    {
      "id": "ack",
      "label": "3. ACK",
      "sub": "Client -> Server"
    },
    {
      "id": "est",
      "label": "ESTABLISHED",
      "sub": "Daten fließen"
    }
  ],
  "steps": [
    {
      "label": "1. Client sendet SYN",
      "note": "Der Client fordert die Verbindung an und sendet seine Startsequenznummer (ISN).",
      "activeNodes": [
        "syn"
      ]
    },
    {
      "label": "2. Server antwortet SYN-ACK",
      "note": "Der Server bestätigt ISN+1 und sendet seine eigene Sequenznummer.",
      "activeNodes": [
        "synack"
      ]
    },
    {
      "label": "3. Client sendet ACK",
      "note": "Der Client bestätigt Server-ISN+1 und schließt den Handshake ab.",
      "activeNodes": [
        "ack"
      ]
    },
    {
      "label": "4. Sitzung ESTABLISHED",
      "note": "Beide Seiten verfolgen Bytes, Fenstergrößen und Wiederholungen.",
      "activeNodes": [
        "est"
      ]
    }
  ]
}
```

## Header, Flags und MTU-Grenzen im Mitschnitt untersuchen

Hier sehen Sie einen vereinfachten Mitschnitt beim Aufruf einer Webseite, dargestellt wie in einem Werkzeug wie `tcpdump`:

```
10:02:11.104 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [S],  seq 1000, win 64240, length 0
10:02:11.131 IP 93.184.216.34.443 > 192.168.1.50.51514: Flags [S.], seq 7000, ack 1001, win 65535, length 0
10:02:11.131 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [.],  ack 7001, win 64240, length 0
```

So lesen Sie den Mitschnitt: Der Client verwendet den ephemeren Quellport 51514 und den bekannten Zielport 443. `[S]` steht für SYN, `[S.]` für SYN-ACK und `[.]` für ACK. Die ACK-Nummer des Clients ist die Sequenznummer des Servers plus eins.

Für die Kapselung auf einem Windows-Host können Sie `pktmon` verwenden oder in Wireshark die Paketstruktur aufklappen. Sie führt Frame, Ethernet II, Internet Protocol Version 4, Transmission Control Protocol und dann das Anwendungsprotokoll auf, genau in der Reihenfolge der Kapselung.

Prüfen Sie die MTU auf dem Pfad mit einem Ping, der die Fragmentierung verbietet. Unter Windows ist die Nutzlast 28 Byte kleiner als die MTU (20 Byte IP plus 8 Byte ICMP):

```
C:\> ping -f -l 1472 www.example.com
Pinging www.example.com [93.184.216.34] with 1472 bytes of data:
Reply from 93.184.216.34: bytes=1472 time=24ms TTL=56
C:\> ping -f -l 1473 www.example.com
Packet needs to be fragmented but DF set.
```

Die Path MTU beträgt also 1500 (1472 + 28). Unter Linux lautet der entsprechende Befehl `ping -M do -s 1472 www.example.com`.

### OSI und TCP/IP im Kurzvergleich

| Frage | OSI | TCP/IP |
|---|---|---|
| Schichten | 7 | 4 (oder 5) |
| Ursprung | ISO-Referenzmodell | Im Einsatz befindliche Internetprotokolle |
| Sitzung und Darstellung | Getrennte Schichten | Teil der Anwendungsschicht |
| Verwendung | Lehre, Benennung von Schichten | Tatsächliche Protokollfamilie |

Prüfen Sie bei zeitweiliger Langsamkeit in VPN-Tunneln das Don't-Fragment-Bit und ICMP-Meldungen vom Typ Packet Too Big.

:::predict Welche Flags sendet der Server im TCP-Three-Way-Handshake beim zweiten Paket an den Client zurück?
Der Server antwortet mit SYN und ACK (SYN-ACK), bestätigt die Client-Sequenznummer plus eins und schickt seine eigene Startsequenznummer.
:::

:::warning TCP-Zuverlässigkeit nicht mit UDP-Leichtgewichtigkeit verwechseln
- **Erwarten, dass die Ziel-MAC dem Zielhost entspricht.** Bei entfernten Hosts gehört die MAC-Adresse im Frame dem Gateway.
- **Header-Overhead vergessen.** Eine MTU von 1500 Byte lässt bei 20-Byte-Headern 1480 Byte für die IP-Nutzlast und 1460 Byte für TCP-Daten. VPN- und Tunnel-Header verkleinern dies weiter.
- **Jede Dateneinheit Paket nennen.** Die Prüfung fragt möglicherweise gezielt nach "Segment", "Frame" oder "Datagramm".
- **Glauben, UDP sei unzuverlässig im Sinne von unbrauchbar.** DNS, DHCP, Sprache, NTP und Streaming bauen darauf auf. Es ist schnell, und die Anwendung kümmert sich bei Bedarf um Paketverluste.
- **Die ACK-Nummer als zuletzt empfangenes Byte lesen.** Sie bezeichnet das nächste Byte, das der Empfänger erwartet.
- **ICMP pauschal überall verwerfen.** Das Blockieren von ICMP-Meldungen vom Typ "Fragmentation Needed" stört Path MTU Discovery und führt zu hängenden Verbindungen.
:::

:::exam-lens Kapselung, Header-Felder und Handshake-Zustände verfolgen
- Ordnen Sie die OSI-Schichten den vier TCP/IP-Schichten zu.
- Beschreiben Sie die Kapselung und benennen Sie die PDU auf jedem Schritt.
- Erkennen Sie, welches Header-Feld MAC-, IP- und Portinformationen trägt und welche sich von Hop zu Hop ändern.
- Erklären Sie den TCP-Drei-Wege-Handshake und den Unterschied zu UDP.
- Erkennen Sie ein MTU-Problem anhand seiner Symptome.

Wichtige Punkte:

- TCP/IP umfasst die Schichten Anwendung, Transport, Internet und Netzzugang, die die sieben OSI-Schichten zusammenfassen.
- Daten werden beim Senden als Segment, Paket, Frame und Bits verpackt und beim Empfangen in umgekehrter Reihenfolge entpackt.
- MAC-Adressen werden an jedem Router-Hop neu geschrieben, während die IP-Adressen Ende-zu-Ende gleich bleiben.
- Die Standard-MTU von Ethernet beträgt 1500 Byte; Tunnel und VPNs verringern die nutzbare Größe.
- TCP startet mit SYN, SYN-ACK, ACK, während UDP keinen Handshake und nur einen 8-Byte-Header verwendet.
:::
