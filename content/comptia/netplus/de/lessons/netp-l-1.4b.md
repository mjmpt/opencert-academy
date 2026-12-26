---
id: netp-l-1.4b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: de
title: "Dienstprotokolle und Verkehrstypen"
summary: "Verzeichnis-, Datei-, Mail-, Fernzugriffs- und Datenbankprotokolle im Zusammenhang sowie die Verkehrstypen Unicast, Multicast, Broadcast und Anycast."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2026-11-23
    expect: ["lease"]
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-11-23
    expect: ["severity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Broadcast-Sturm durch falsch konfigurierten Multicast-Videostream
An einem Morgen gehen drei Tickets ein. Ein Drucker wird von einem neuen Laptop nicht gefunden, obwohl er auf dem alten funktioniert. Ein Videostream für einen Schulungsraum sendet dieselben Daten an 40 Empfänger und überlastet den Access-Switch. Die Nameserver eines DNS-Anbieters antworten je nach Standort der Benutzer aus unterschiedlichen Rechenzentren. Die Ursachen liegen in verschiedenen Verkehrstypen: Broadcast-Erkennung, die an einem Router endet, Multicast, das geflutet wird, weil niemand es verwaltet, und Anycast-Routing. Diese Lektion ordnet Dienste ihren Protokollen zu und erklärt die vier Verkehrstypen.
:::

## Unicast, Broadcast, Multicast und Anycast vergleichen

### Verkehrstypen

| Typ | Gesendet an | Beispiele | Hinweise |
|---|---|---|---|
| Unicast | Genau einen bestimmten Host | Surfen im Web, SSH | Großteil des Verkehrs |
| Broadcast | Jeden Host im lokalen Netzwerk | ARP-Anfrage, DHCP Discover | Nur IPv4. IPv6 hat keinen Broadcast. Endet an Routern |
| Multicast | Eine Gruppe interessierter Hosts | Videoverteilung, Routing-Protokoll-Hellos | IPv4 `224.0.0.0/4`, IPv6 `ff00::/8` |
| Anycast | Den nächstgelegenen von mehreren Hosts mit derselben Adresse | Öffentliche DNS-Resolver, CDNs | Routing wählt die nächste Instanz |

Die Ethernet-Broadcast-Adresse lautet `ff:ff:ff:ff:ff:ff`. Eine Multicast-Gruppe wie `224.0.0.5` (alle OSPF-Router) wird auf eine MAC-Adresse abgebildet, die mit `01:00:5e` beginnt. Switches fluten Multicast an jeden Port, sofern **IGMP Snooping** sie nicht in die Lage versetzt, nur an Ports mit interessierten Empfängern weiterzuleiten. IPv6 nutzt intensiv Multicast, etwa `ff02::1` für alle Knoten und `ff02::2` für alle Router; RFC 4291 definiert die Multicast- und Link-Local-Bereiche.

### Dienstprotokolle im Zusammenhang

**Adressierung und Namensauflösung**
- **DHCP** (UDP 67/68) weist Adresse, Subnetzmaske, Gateway und DNS-Server für eine bestimmte Laufzeit (Lease) zu (RFC 2131). Die Abfolge lautet Discover, Offer, Request, Acknowledge (DORA).
- **DNS** (UDP/TCP 53) löst Namen in Adressen auf.
- **NTP** (UDP 123) verteilt die Uhrzeit.

**Fernzugriff und Dateien**
- **SSH** (TCP 22) für sichere Shell-Zugriffe, auf dem SFTP und SCP aufsetzen.
- **Telnet** (TCP 23) und **FTP** (TCP 20, 21) übertragen Zugangsdaten im Klartext.
- **RDP** (TCP 3389) für Windows Remote Desktop.
- **SMB** (TCP 445) für Windows-Datei- und Druckerfreigaben. **NFS** (TCP/UDP 2049) für Unix-Dateifreigaben.
- **TFTP** (UDP 69) zum Booten und Laden von Firmware ohne Authentifizierung.

**E-Mail**
- **SMTP** (25, oder 587 für Submission) versendet. **POP3** (110) lädt Nachrichten herunter und löscht sie üblicherweise auf dem Server. **IMAP** (143) belässt E-Mails auf dem Server und synchronisiert Ordner. Sichere Varianten verwenden 465 oder 587 mit TLS sowie 995 und 993.

**Verzeichnis und Authentifizierung**
- **LDAP** (389) fragt ein Verzeichnis ab, und **LDAPS** (636) verschlüsselt es. **Kerberos** (88) bietet ticketbasierte Authentifizierung. **RADIUS** (UDP 1812/1813) und **TACACS+** (TCP 49) authentifizieren Administratoren und Netzwerkzugriffe.

**Verwaltung und Protokollierung**
- **SNMP** (UDP 161 für Abfragen/Polling, 162 für Traps) überwacht Geräte. **Syslog** (UDP 514) leitet Protokolle weiter, mit Schweregraden von 0 (Emergency) bis 7 (Debug) gemäß RFC 5424.

**Sprache und Echtzeit**
- **SIP** (5060/5061) baut Gespräche auf, **RTP** transportiert Audio und Video. Beide reagieren empfindlich auf Jitter.

### Häufige Datenbankports
Microsoft SQL Server 1433, Oracle 1521, MySQL 3306 und PostgreSQL 5432.

### Layer-3-Dienste und Erkennung
ICMP liefert Diagnosefunktionen (Echo Request und Reply, Destination Unreachable, Time Exceeded). ARP ordnet IPv4-Adressen MAC-Adressen zu. In IPv6 ersetzt Neighbor Discovery (ICMPv6) ARP und kündigt außerdem Router an.

## Unternehmensprotokolle ihren Verkehrsmustern zuordnen

**Ticket 1: Der Drucker.** Der alte Laptop findet den Drucker über ein broadcastbasiertes Protokoll (wie NetBIOS-Namensauflösung oder mDNS-Multicast). Der neue Laptop befindet sich in einem anderen VLAN. Broadcasts und Link-Local-Multicast überqueren keinen Router, weshalb die Erkennung fehlschlägt. Die Lösung besteht darin, die IP-Adresse oder den DNS-Namen des Druckers zu nutzen oder ein Discovery Relay zu konfigurieren.

```
C:\> arp -a
Interface: 10.10.10.55 --- 0x7
  Internet Address      Physical Address      Type
  10.10.10.1            00-aa-bb-11-22-33     dynamic
  10.10.10.255          ff-ff-ff-ff-ff-ff     static
  224.0.0.22            01-00-5e-00-00-16     static
```

Die letzten beiden Zeilen zeigen die Broadcast-Adresse und eine IGMP-Multicast-Gruppe, die auf das MAC-Präfix `01-00-5e` abbildet.

**Ticket 2: Der Stream.** Unicast mit 4 Mbit/s an 40 Empfänger benötigt 160 Mbit/s vom Sender. Multicast benötigt nur 4 Mbit/s vom Sender, weil das Netzwerk den Stream vervielfacht. Doch ohne IGMP Snooping behandelt der Switch unbekannten Multicast-Verkehr wie Broadcast und flutet ihn an jeden Port, einschließlich der PCs, die den Stream gar nicht abonniert haben. Das Aktivieren von Snooping und eines IGMP Queriers behebt dies:

```
ip igmp snooping
ip igmp snooping vlan 40
show ip igmp snooping groups
Vlan  Group          Type  Ports
40    239.10.10.10   igmp  Gi1/0/12, Gi1/0/14
```

**Ticket 3: Anycast.** Mehrere Rechenzentren kündigen über BGP von verschiedenen Standorten aus dieselbe Adresse an, zum Beispiel `192.0.2.53`. Der Verkehr jedes Benutzers folgt der kürzesten Route zu einer nahe gelegenen Instanz. Fällt ein Rechenzentrum aus, wird dessen Ankündigung zurückgezogen und die Benutzer wechseln automatisch. Anycast eignet sich sehr gut für zustandslose, kurze Austausche wie DNS.

Eine `dig`-Abfrage bestätigt die Identität des antwortenden Servers, sofern der Anbieter einen Diagnosenamen unterstützt, und `traceroute` zeigt aus verschiedenen Städten unterschiedliche letzte Hops.

### Einen DHCP-Austausch lesen

Bei einem Client, der gerade dem Netzwerk beigetreten ist, sehen die vier DORA-Schritte in einem Paketmitschnitt wie folgt aus. Beachten Sie, dass die ersten Nachrichten Broadcasts sind, weil der Client noch keine Adresse besitzt:

```
1 0.0.0.0        > 255.255.255.255  DHCP Discover  (client MAC aa:bb:cc:00:11:22)
2 10.10.10.2     > 255.255.255.255  DHCP Offer     (offers 10.10.10.55, lease 8 hours)
3 0.0.0.0        > 255.255.255.255  DHCP Request   (asks for 10.10.10.55)
4 10.10.10.2     > 255.255.255.255  DHCP ACK       (gateway 10.10.10.1, DNS 10.10.10.2)
```

Steht der DHCP-Server in einem anderen Netzwerk, benötigt der Router ein **DHCP Relay** (`ip helper-address` auf Cisco-ähnlichen Geräten), das den Broadcast in einen Unicast an den Server umwandelt. Ohne Relay fallen Clients in diesem VLAN auf eine automatische private Adresse aus `169.254.0.0/16` zurück und erreichen nichts außerhalb ihres Segments.

### Den passenden Verkehrstyp wählen

| Ziel | Verwenden Sie |
|---|---|
| Mit einem einzelnen Host sprechen | Unicast |
| Hosts in einem Segment erkennen | Broadcast (IPv4) oder Multicast (IPv6) |
| Einen Stream an viele senden | Multicast |
| Die nächstgelegene von vielen Replikaten erreichen | Anycast |

Prüfen Sie bei trägen WLAN-Segmenten auf intensive Broadcast- und Multicast-Protokolle wie mDNS, NetBIOS und SSDP.

:::predict Warum ersetzt IPv6 IPv4-Broadcasts durch Multicast-Gruppen?
Multicast sendet Pakete nur an abonnierte Knoten, statt jeden Host im Subnetz zu unterbrechen.
:::

:::warning Unbegrenzten Multicast nicht über schmalbandige WAN-Strecken leiten
- **Broadcasts über VLAN-Grenzen hinweg erwarten.** Jedes VLAN ist eine eigene Broadcast-Domäne. Router stoppen Broadcasts.
- **Multicast ohne IGMP Snooping.** Auf Switches verhält sich das wie Broadcast.
- **Nach einem IPv6-Broadcast suchen.** IPv6 hat ihn durch Multicast ersetzt.
- **POP3 für Benutzer mit mehreren Geräten wählen.** IMAP hält eine einheitliche Ansicht über alle Geräte hinweg.
- **Zugangsdaten über Telnet, FTP oder HTTP senden.** Verwenden Sie SSH, SFTP oder FTPS sowie HTTPS.
- **Anycast als Load Balancing für lange Sitzungen behandeln.** Eine Routenänderung mitten in der Sitzung kann eine TCP-Verbindung zu einer anderen Instanz lenken; Anycast eignet sich daher für kurze, zustandslose Austausche.
:::

:::exam-lens Zustellarten und zentrale Netzwerkdienste unterscheiden
- Erkennen Sie Unicast, Broadcast, Multicast und Anycast anhand einer Beschreibung und nennen Sie jeweils ein Beispiel.
- Ordnen Sie ein Protokoll seinem Zweck und Port zu, einschließlich sicherer Alternativen.
- Erklären Sie, was DHCP DORA, IGMP Snooping und ARP leisten.
- Sagen Sie voraus, ob Broadcast- oder Multicast-Erkennung über VLANs und Router hinweg funktioniert.
- Entscheiden Sie anhand einer Anforderung zwischen POP3 und IMAP oder zwischen RADIUS und TACACS+.

Wichtige Punkte:

- Unicast geht eins-zu-eins, Broadcast eins-zu-alle im Segment, Multicast eins-zu-einer-Gruppe und Anycast eins-zum-nächstgelegenen Ziel.
- IPv6 nutzt Multicast und kennt keinen Broadcast.
- DHCP verwendet DORA, DNS löst Namen auf, NTP synchronisiert Zeit, SNMP überwacht und Syslog sammelt Protokolle.
- Sichere Protokolle (SSH, HTTPS, LDAPS, SNMPv3, IMAPS) ersetzen Klartextvarianten.
- IGMP Snooping verhindert, dass Multicast jeden Switch-Port flutet.
:::
