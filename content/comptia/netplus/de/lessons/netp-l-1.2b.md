---
id: netp-l-1.2b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: de
title: "Netzwerkfunktionen: VPN, QoS, NTP, Caching und weitere Dienste"
summary: "Die Anwendungen und Funktionen, die auf oder neben Netzwerkgeräten laufen, von VPN und QoS bis zu Content Delivery und Traffic Shaping."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Differentiated Services Field (IETF)"
    checked: 2026-11-23
    expect: ["differentiated services"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4 (IETF)"
    checked: 2026-11-23
    expect: ["stratum"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sprachanrufe stocken, bis QoS Echtzeitverkehr priorisiert
Nach der Umstellung auf IP-Telefonie klagen Benutzer darüber, dass Gespräche um 10:00 Uhr abgehackt klingen, wenn das Finanzteam Sicherungen in die Cloud hochlädt. Der Uplink ist nicht ausgefallen. Er ist ausgelastet. Das Netzwerkteam muss entscheiden, ob es mehr Bandbreite kauft oder Quality of Service einführt. Gleichzeitig benötigt ein Mitarbeiter im Homeoffice sicheren Zugriff, und die Protokolle zweier Switches zeigen Zeitstempel, die drei Minuten auseinanderliegen. Alle drei Probleme gehören zum selben Prüfungsziel: die Funktionen, die Netzwerkgeräte über die reine Paketweiterleitung hinaus bereitstellen.
:::

## VPN, QoS, NTP, Proxy, Caching und CDN vergleichen

### Virtual Private Networks (VPN)

Ein VPN baut eine geschützte logische Verbindung über ein nicht vertrauenswürdiges Netzwerk auf. NIST definiert ein VPN als virtuelles Netzwerk auf Basis bestehender Netzwerke, das sichere Kommunikation ermöglicht.

- **Site-to-Site-VPN** verbindet zwei Netzwerke, etwa eine Zweigstelle und die Zentrale, über Gateways an beiden Enden. Benutzer bemerken es nicht.
- **Client-to-Site-VPN (Remote-Access-VPN)** ermöglicht einem einzelnen Gerät die Verbindung zum Unternehmensnetzwerk über einen Client oder das Betriebssystem.
- **Clientless VPN** gewährt Zugriff über einen Webbrowser, meist auf ausgewählte Anwendungen.
- **Full Tunnel** leitet den gesamten Verkehr durch das VPN, während **Split Tunnel** nur den Unternehmensverkehr durch den Tunnel sendet und Internetverkehr direkt hinauslässt.
- Verbreitete Technologien sind IPsec (Layer 3, definiert in RFC 4301) und TLS-basierte VPNs. IPsec verwendet ESP zur Verschlüsselung und Authentifizierung.

### Quality of Service (QoS)

QoS entscheidet bei einer Überlastung der Leitung, welcher Verkehr Vorrang erhält. Es erzeugt keine zusätzliche Bandbreite.

1. **Klassifizieren (Classify)** des Verkehrs, zum Beispiel Sprache mit hoher Priorität, Videokonferenzen mit mittlerer und Datensicherungen mit niedriger Priorität.
2. **Markieren (Mark)**, typischerweise mit einem DSCP-Wert im IP-Header. RFC 2474 definiert das Feld Differentiated Services. Sprache wird üblicherweise als EF (Expedited Forwarding, DSCP 46) markiert.
3. **Einreihen (Queue)**, sodass Warteschlangen mit hoher Priorität zuerst bedient werden.
4. **Policing oder Shaping**: Policing verwirft Verkehr oberhalb einer Rate. Shaping puffert ihn und sendet ihn mit gleichmäßiger Rate.

Sprache reagiert empfindlich auf **Latenz**, **Jitter** (Schwankungen der Verzögerung) und **Paketverlust**. Datensicherungen sind dagegen unempfindlich.

### Time to Live (TTL)

TTL ist ein Feld im IPv4-Header (Hop Limit in IPv6). Jeder Router verringert den Wert um eins. Erreicht er null, wird das Paket verworfen und eine ICMP-Meldung "Time Exceeded" zurückgesendet. TTL verhindert Endlosschleifen, und `traceroute` nutzt diesen Mechanismus gezielt aus, um den Pfad abzubilden. Im DNS steuert eine andere TTL, wie lange ein Eintrag zwischengespeichert werden darf.

### Network Time Protocol (NTP)

NTP (RFC 5905) synchronisiert Uhren. Es nutzt eine Hierarchie aus **Strata**: Stratum 0 sind Referenzuhren wie GPS- oder Atomuhren, Stratum-1-Server sind direkt mit ihnen verbunden, und jeder weitere Hop erhöht die Zahl um eins. Präzise Zeit ist für Log-Korrelation, Kerberos-Authentifizierung und Zertifikatsgültigkeit erforderlich. NTP verwendet UDP-Port 123.

### Content Delivery Networks (CDN) und Caching

Ein **CDN** platziert Kopien statischer Inhalte auf Edge-Servern nahe bei den Benutzern. Das verringert die Latenz und entlastet den Ursprungsserver. Caching-Proxys und Browser-Caches arbeiten nach demselben Prinzip.

### Traffic Shaping, Bandbreite und Rate Limiting

Shaping verzögert Pakete gezielt, um eine vertraglich vereinbarte Datenrate einzuhalten. ISPs setzen an der Übergabe meist Policing auf die vereinbarte Rate ein. Rate Limiting schützt Dienste zudem vor Überlastung oder Missbrauch.

### Weitere Funktionen, die Sie kennen sollten

| Funktion | Aufgabe |
|---|---|
| NAT / PAT | Übersetzt private Adressen in öffentliche, viele Hosts über Ports auf eine Adresse |
| DHCP Relay | Leitet DHCP-Broadcasts an einen Server in einem anderen Netzwerk weiter |
| Port Mirroring (SPAN) | Kopiert den Verkehr eines Ports an ein Analysegerät |
| Link Aggregation | Bündelt mehrere Leitungen zu einer logischen Verbindung |
| Load Balancing | Verteilt Sitzungen auf Server oder Leitungen |
| Content Filtering | Blockiert Kategorien von Webinhalten |
| Geofencing | Erlaubt oder blockiert anhand von geografischem Standort |
| Wake on LAN | Schaltet einen PC über ein Magic Packet ein |

## Unterstützende Netzwerkdienste für hohe Zuverlässigkeit abstimmen

**Sprachqualität verbessern.** Das Team klassifiziert SIP- und RTP-Sprachverkehr und markiert ihn am Access-Switch mit EF, vertraut dieser Markierung aber nur aus dem Telefon-VLAN. Auf dem WAN-Edge-Router legt es eine Priority Queue für EF und eine kleinere Warteschlange für Backup-Verkehr an. Eine vereinfachte Cisco-ähnliche Richtlinie sieht so aus:

```
class-map match-any VOICE
 match dscp ef
policy-map WAN-OUT
 class VOICE
  priority percent 20
 class class-default
  fair-queue
interface GigabitEthernet0/0
 service-policy output WAN-OUT
```

Die Sprach-Warteschlange wird nun zuerst bedient und auf 20 Prozent begrenzt, damit sie anderen Verkehr nicht verdrängt. Zur Überprüfung dient `show policy-map interface`, wobei Paketverluste in der Standardklasse auftreten sollten und nicht in VOICE.

**Dem Außendienstmitarbeiter Zugriff geben.** Über ein Client-to-Site-VPN authentifiziert sich der Mitarbeiter per Zertifikat oder MFA und erhält eine Adresse aus dem VPN-Pool. Bei aktiviertem Split Tunneling läuft ein Ping an einen Firmenserver durch den Tunnel, während Videoanrufe ins öffentliche Internet direkt erfolgen.

```
C:\> route print 10.*
Network Destination  Netmask         Gateway        Interface
10.0.0.0             255.0.0.0       172.16.99.1    172.16.99.2
```

Der Unternehmensbereich `10.0.0.0/8` hat eine Route über den VPN-Adapter (`172.16.99.2`), was ein klares Zeichen für Split Tunneling ist.

**Die Uhren korrigieren.** Beide Switches werden auf dieselben internen NTP-Server verwiesen, die sich mit zwei externen Stratum-1- oder Stratum-2-Quellen synchronisieren:

```
ntp server 10.0.0.10
ntp server 10.0.0.11
show ntp status
Clock is synchronized, stratum 3, reference is 10.0.0.10
```

Danach werden die Syslog-Meldungen aller Geräte im SIEM in der richtigen Reihenfolge sortiert.

### VPN-Typen im Vergleich

| Typ | Verbindet | Typischer Einsatz |
|---|---|---|
| Site-to-Site IPsec | Netzwerk mit Netzwerk | Zweigstelle mit Zentrale |
| Client-to-Site | Ein Benutzergerät mit einem Netzwerk | Remote-Mitarbeitende |
| Clientless SSL/TLS | Browser mit ausgewählten Anwendungen | Partner- oder Dienstleisterportal |
| Always-on | Gerät verbindet sich automatisch | Verwaltete Firmenlaptops |

Dokumentieren Sie DSCP-Warteschlangen durchgängig über Switches, Router und WAN-Übergaben hinweg.

:::predict Warum schlagen Kerberos-Authentifizierung und Log-Korrelation fehl, wenn NTP mehr als fünf Minuten abweicht?
Kerberos lehnt Tickets außerhalb des Zeitfensters ab und abweichende Zeitstempel zerstören die zeitliche Auswertung in SIEM-Logs.
:::

:::warning QoS-Markierungen nicht ohne End-to-End-Vertrauen auf Trunks setzen
- **QoS mit zusätzlicher Bandbreite verwechseln.** QoS entscheidet nur, wer warten muss. Ist die Leitung dauerhaft voll, müssen Sie Kapazität zukaufen.
- **Markierungen ohne Vertrauensgrenzen übernehmen.** Benutzer können eigene Pakete als EF markieren. Setzen oder prüfen Sie Markierungen am Netzwerkrand neu.
- **Full Tunnel für alles verwenden.** Das überlastet den VPN-Konzentrator und verlangsamt Videoanrufe. Nutzen Sie Split Tunneling, wo es die Richtlinie erlaubt.
- **Zeitsynchronisation ignorieren.** Kerberos toleriert nur geringe Zeitabweichungen (standardmäßig fünf Minuten), und die Log-Korrelation schlägt sonst fehl.
- **Die beiden TTLs verwechseln.** Die IP-TTL zählt Hops, die DNS-TTL zählt Sekunden der Zwischenspeicherung.
- **Shaping und Policing durcheinanderbringen.** Shaping verzögert Pakete, Policing verwirft sie.
:::

:::exam-lens Den passenden Netzwerkdienst für jede Betriebslücke auswählen
- Ordnen Sie eine Anforderung (sicherer Fernzugriff, Priorität für Sprache, synchronisierte Logs, Auslagerung statischer Inhalte) der richtigen Funktion zu.
- Erklären Sie die Unterschiede zwischen Site-to-Site-, Client-to-Site-, Full-Tunnel- und Split-Tunnel-VPNs.
- Beschreiben Sie, was Klassifizierung, Markierung und Queuing bei QoS leisten und welche Metriken Sprache benötigt.
- Erklären Sie TTL und die Stratum-Hierarchie bei NTP.
- Erkennen Sie die Funktion von NAT, Port Mirroring und Link Aggregation in einem Szenario.

Wichtige Punkte:

- VPNs schützen Datenverkehr über nicht vertrauenswürdige Netzwerke, entweder als Site-to-Site- oder als Client-to-Site-Variante.
- QoS klassifiziert, markiert und reiht Datenverkehr in Warteschlangen ein, damit latenzempfindliche Ströme bei Überlastung Vorrang erhalten.
- TTL stoppt Schleifen und ermöglicht `traceroute`, während NTP-Strata präzise Zeit verteilen.
- CDNs und Caches bringen Inhalte näher zu den Benutzern und entlasten den Ursprungsserver.
- Port Mirroring, Link Aggregation und NAT sind wichtige unterstützende Netzwerkfunktionen, die Sie erkennen sollten.
:::
