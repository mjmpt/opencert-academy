---
id: netp-l-5.5
exam: netplus
lang: de
title: "Werkzeuge und Befehle zur Netzwerkfehlerbehebung"
summary: "Welches Werkzeug zu welchem Problem passt: ping, traceroute, nslookup und dig, ipconfig und ip, arp, netstat und ss, tcpdump und Wireshark, nmap, iperf, WLAN-Analyzer, Kabel- und Spektrumwerkzeuge sowie Show-Befehle auf Netzwerkgeräten."
---

## Szenario

Eine neue Junior-Netzwerktechnikerin beginnt bei einem Managed Service Provider. In der ersten Woche erhält sie Tickets wie „Server langsam“, „Partnerstandort nicht erreichbar“, „Ist Port 443 auf der neuen Firewall offen?“ und „WLAN bricht im Lager ab“. Sie kennt die Namen der Befehle, weiß aber noch nicht sicher, welcher Befehl welche Frage beantwortet. Ihr Mentor gibt ihr eine Regel mit: Formulieren Sie zuerst die Frage und wählen Sie dann das Werkzeug, das genau diese Frage beantwortet. Diese Lektion stellt diesen Werkzeugkasten vor.

## Was Sie wissen müssen

### Befehlszeilenwerkzeuge

| Frage | Windows | Linux / macOS |
|---|---|---|
| Wie lauten Adresse, Maske, Gateway, DNS? | `ipconfig /all` | `ip addr`, `ip route`, `resolvectl status` (oder `ifconfig` auf älteren Systemen) |
| Ist dieser Host erreichbar? | `ping` | `ping` |
| Welchen Pfad nehmen Pakete, wo bricht er ab? | `tracert`, `pathping` (ergänzt Verlust pro Hop) | `traceroute`, `mtr` |
| Wird der Name aufgelöst und wohin? | `nslookup` | `dig`, `nslookup`, `host` |
| Welche MAC gehört zu dieser IP in meinem Segment? | `arp -a` | `ip neigh` |
| Welche Verbindungen und offenen Ports hat dieser Host? | `netstat -ano` | `ss -tulpn`, `netstat` |
| Ist ein TCP-Port auf einem entfernten Host offen? | `Test-NetConnection host -Port 443` | `nc -zv host 443`, `nmap -p 443 host` |
| Wie lauten mein Hostname und meine MAC? | `hostname`, `getmac` | `hostname`, `ip link` |
| DHCP freigeben oder erneuern, DNS-Cache leeren | `ipconfig /release`, `/renew`, `/flushdns` | `dhclient`, `resolvectl flush-caches` |

### Analyse- und Erkennungswerkzeuge

- **Protokollanalyzer** (Wireshark, tcpdump) zeichnen Pakete auf und dekodieren sie: TCP-Handshakes, Retransmissions, DNS-Antworten, TLS-Fehler. Nutzen Sie Anzeigefilter wie `tcp.analysis.retransmission` oder `dns`.
- **Port-Scanner** (nmap) finden offene Ports und Dienste; setzen Sie sie nur auf Systemen ein, für die Sie eine ausdrückliche Freigabe zum Scannen haben.
- **Durchsatztester** (iperf3) messen die reale Bandbreite zwischen zwei Endpunkten.
- **WLAN-Analyzer** zeigen SSIDs, Kanäle, Signalstärke und Störungen; **Spektrumanalyzer** erkennen Nicht-WLAN-Störquellen.
- **Geschwindigkeitstests** messen den Internetdurchsatz, die Ergebnisse hängen jedoch vom Testserver ab.
- **NetFlow/IPFIX-Kollektoren**, **SNMP-Monitore** und **Syslog-Server** liefern Verlaufsdaten (siehe Lektion zum Monitoring).

### Hardwarewerkzeuge

Kabeltester und Zertifizierer, Toner und Probe, TDR und OTDR, Lichtleistungs-Messgerät, Glasfasermikroskop, Loopback-Stecker, Multimeter sowie Crimpzangen und Auflegewerkzeuge für Reparaturen (siehe Lektion zur Verkabelung).

### Befehle auf Netzwerkgeräten

Die meisten Switches und Router bieten ähnliche „show“-Befehle. Die genaue Syntax hängt vom Hersteller ab, aber typische Befehle auf Cisco-ähnlichen CLIs sind:

| Befehl | Zeigt an |
|---|---|
| `show interfaces` / `show interfaces status` | Link-Zustand, Geschwindigkeit, Duplex, Fehler |
| `show ip interface brief` | Schnittstellenadressen und Up/Down-Zustand |
| `show mac address-table` | Welche MAC auf welchem Port liegt |
| `show vlan brief`, `show interfaces trunk` | VLAN-Zugehörigkeit und Trunks |
| `show ip route` | Routing-Tabelle |
| `show arp` | IP-zu-MAC-Zuordnungen |
| `show cdp neighbors` / `show lldp neighbors` | Direkt verbundene Nachbargeräte |
| `show spanning-tree` | Root Bridge, Port-Rollen und Port-Zustände |
| `show logging` | Aktuelle Ereignisse |
| `show power inline` | PoE-Status |
| `show running-config` | Aktuelle Konfiguration |

**LLDP** (IEEE 802.1AB) und **CDP** (Cisco) lassen Geräte ihren Namen, Port und ihre Fähigkeiten an Nachbarn melden, was hilft, den Verlauf eines Kabels zu bestimmen.

### Eine Routine aufbauen

Führen Sie eine persönliche Liste der am häufigsten genutzten Befehle samt Beispielausgaben aus einem fehlerfreien Netzwerk. Zu wissen, wie eine normale Ausgabe von `traceroute`, `show interfaces` oder `ss` in Ihrem eigenen Netz aussieht, lässt Sie bei einem Vorfall die abweichende Zeile sofort erkennen.

## So funktioniert es in der Praxis

Die ersten Tickets der Junior-Technikerin, gelöst mit dem passenden Werkzeug:

1. **„Partnerstandort nicht erreichbar“**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

Der Pfad endet hinter dem Router des Providers. `pathping` bestätigt 100 Prozent Verlust an Hop 4. Sie eröffnet ein Ticket beim Provider und fügt das Traceroute bei.

2. **„Ist Port 443 auf der neuen Firewall offen?“**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

Mit einem einzigen Befehl geklärt, ohne Rätselraten.

3. **„Server langsam“**: Auf dem Linux-Server zeigt `ss -tn state established | wc -l` 4.800 Verbindungen, und `ss -tnp` belegt, dass die meisten von einer einzigen Client-IP stammen. Ein Mitschnitt mit Wireshark zeigt, wie der Client einen fehlgeschlagenen API-Aufruf in einer engen Schleife wiederholt. Das Anwendungsteam behebt den Fehler im Client.
4. **„WLAN bricht im Lager ab“**: Ein WLAN-Analyzer misst -80 dBm in der Nähe der Regale sowie einen AP des Nachbarn auf demselben Kanal. Das Ticket geht samt Screenshots an das WLAN-Team.
5. **„An welchem Port hängt der Etikettendrucker?“**: Über die MAC-Adresse des Druckers (von dessen Konfigurationsseite) liefert `show mac address-table address 0011.2233.4455` den Port `Gi1/0/17`, und `show lldp neighbors` bestätigt den Uplink-Pfad.

## Häufige Fehler

- **Nur mit Ping testen.** ICMP kann blockiert oder anders behandelt werden als der Anwendungsverkehr. Testen Sie den tatsächlichen Port.
- **Traceroute-Timeouts pauschal als Ausfall deuten.** Manche Router beantworten keine Traceroute-Anfragen, leiten aber regulären Verkehr weiter. Achten Sie darauf, wo der Pfad tatsächlich abreißt.
- **Ohne Erlaubnis scannen.** Port-Scans können gegen Richtlinien oder Gesetze verstoßen. Holen Sie vorab eine Genehmigung ein.
- **Auf der falschen Schnittstelle oder ohne SPAN mitschneiden.** Sie sehen dann nur einen Teil des Datenverkehrs.
- **Geschwindigkeitstests zu einem beliebigen Server.** Ergebnisse schwanken stark; nutzen Sie `iperf3` zwischen eigenen Endpunkten für belastbare Messwerte.
- **Ausgaben nicht sichern.** Fügen Sie Befehlsausgaben direkt ins Ticket ein; sie sind die Belege.
- **Befehle auf dem falschen Gerät ausführen.** In einem hektischen Vorfall tippt man schnell im falschen SSH-Fenster. Setzen Sie eindeutige Hostnamen und Prompts auf jedem Gerät und prüfen Sie den Prompt, bevor Sie zustandsverändernde Befehle wie das Zurücksetzen von Zählern oder das Deaktivieren von Schnittstellen absetzen.

## Prüfungsschwerpunkt

- Den passenden Befehl zu einer Fragestellung wählen: `ipconfig` oder `ip`, `ping`, `tracert` oder `traceroute`, `pathping` oder `mtr`, `nslookup` oder `dig`, `arp`, `netstat` oder `ss`.
- Analysewerkzeuge auswählen: Protokollanalyzer, Port-Scanner, iperf, WLAN- und Spektrumanalyzer.
- Gängige Show-Befehle auf Netzwerkgeräten kennen und wissen, was LLDP und CDP anzeigen.
- Hardwarewerkzeuge physischen Problemen zuordnen.

## Zusammenfassung

- Formulieren Sie zuerst die Frage und wählen Sie dann das Werkzeug, das sie beantwortet.
- Adressierung: `ipconfig` oder `ip`; Erreichbarkeit: `ping`; Pfad: `traceroute`; Namen: `nslookup` oder `dig`.
- Verbindungen und Ports: `netstat` oder `ss`, `Test-NetConnection`, `nc`, `nmap`.
- Paketmitschnitte zeigen, was tatsächlich über die Leitung geht.
- Show-Befehle auf Geräten sowie LLDP oder CDP zeigen Ports, VLANs, Routen und Nachbarn.
- Fügen Sie Befehlsausgaben ins Ticket ein, denn sie sind die Belegbasis für die nächste bearbeitende Person.
