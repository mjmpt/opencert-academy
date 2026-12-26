---
id: netp-l-5.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.5]
lang: de
title: "Werkzeuge und Befehle zur Netzwerkfehlerbehebung"
summary: "Welches Werkzeug zu welchem Problem passt: ping, traceroute, nslookup und dig, ipconfig und ip, arp, netstat und ss, tcpdump und Wireshark, nmap, iperf, WLAN-Analyzer, Kabel- und Spektrumwerkzeuge sowie Show-Befehle auf Netzwerkgeräten."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["tracert"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/netstat
    title: "netstat (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["netstat"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-11-24
    expect: ["ip"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss(8), Linux manual page"
    checked: 2026-11-24
    expect: ["socket"]
  - url: https://man7.org/linux/man-pages/man8/traceroute.8.html
    title: "traceroute(8), Linux manual page"
    checked: 2026-11-24
    expect: ["traceroute"]
  - url: https://learn.microsoft.com/en-us/powershell/module/nettcpip/test-netconnection?view=windowsserver2025-ps
    title: "Test-NetConnection (NetTCPIP) (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["TcpTestSucceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sporadischer Paketverlust erfordert Hop-für-Hop-CLI-Prüfung
Eine neue Junior-Netzwerktechnikerin beginnt bei einem Managed Service Provider. In der ersten Woche erhält sie Tickets wie „Server langsam“, „Partnerstandort nicht erreichbar“, „Ist Port 443 auf der neuen Firewall offen?“ und „WLAN bricht im Lager ab“. Sie kennt die Namen der Befehle, weiß aber noch nicht sicher, welcher Befehl welche Frage beantwortet. Ihr Mentor gibt ihr eine Regel mit: Formulieren Sie zuerst die Frage und wählen Sie dann das Werkzeug, das genau diese Frage beantwortet. Diese Lektion stellt diesen Werkzeugkasten vor.
:::

## ping, traceroute, dig, arp, ss, tcpdump und nmap gezielt wählen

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

```oca-lab
{
  "id": "netp-l-5-5-tools-terminal",
  "type": "terminal",
  "title": "Mehrstufige CLI-Diagnose ausführen",
  "prompt": "Prüfe ARP-Nachbarn, lauschende Sockets und DNS-Ergebnisse. Ergebnisse sind simuliert; dieses Lab ändert keine Gerätekonfiguration und sendet keine DNS-Anfrage.",
  "trademark": "Simuliertes Browser-Lab zu Themen der CompTIA Network+ (N10-009) Prüfung. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "arp",
      "prompt": "Zeige IP-zu-MAC-Nachbarn auf Layer 2 an eth0.",
      "hint": "ip neigh show dev eth0",
      "accept": [
        "^ip\\s+neigh\\s+show\\s+dev\\s+eth0\\s*$"
      ],
      "output": "192.0.2.1 dev eth0 lladdr 00:1a:2b:3c:4d:5e REACHABLE"
    },
    {
      "id": "ss",
      "prompt": "Liste lauschende TCP- und UDP-Sockets mit numerischen Ports auf.",
      "hint": "ss -tuln",
      "accept": [
        "^ss\\s+-tuln\\s*$"
      ],
      "output": "Netid State  Recv-Q Send-Q Local Address:Port Peer Address:Port\\nudp   UNCONN 0      0      0.0.0.0:68       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:22       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:443      0.0.0.0:*"
    },
    {
      "id": "dig",
      "prompt": "Löse den A-Record für app.example.com auf und zeige nur Antworten.",
      "hint": "dig app.example.com A +noall +answer",
      "accept": [
        "^dig\\s+app\\.example\\.com\\s+A\\s+\\+noall\\s+\\+answer\\s*$"
      ],
      "output": "app.example.com. 300 IN A 203.0.113.25"
    }
  ],
  "hostTitle": "netops@diag-lab:~ - bash (SSH)",
  "promptText": "[netops@diag-lab ~]$",
  "envBadge": "RHEL 9 | simulierte schreibgeschützte CLI"
}
```

## CLI-Ausgaben bei laufenden Störungen richtig auswerten

Die ersten Tickets der Junior-Technikerin und die passenden Werkzeuge zur Lösung:

1. **„Partnerstandort nicht erreichbar“**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

Der Pfad endet hinter dem Router des Anbieters. `pathping` bestätigt an Hop 4 einen Verlust von 100 Prozent. Sie eröffnet beim Anbieter ein Ticket und fügt die Traceroute-Ausgabe bei.

2. **„Ist Port 443 auf der neuen Firewall offen?“**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

Mit einem einzigen Befehl geklärt, ohne Rätselraten.

3. **„Server langsam“**: Auf dem Linux-Server zeigt `ss -tn state established | wc -l` 4.800 Verbindungen, und `ss -tnp` belegt, dass die meisten von einer einzigen Client-IP stammen. Ein Mitschnitt mit Wireshark zeigt, wie der Client einen fehlgeschlagenen API-Aufruf in einer engen Schleife wiederholt. Das Anwendungsteam behebt den Fehler im Client.
4. **„WLAN bricht im Lager ab“**: Ein WLAN-Analyzer misst -80 dBm in der Nähe der Regale sowie einen AP des Nachbarn auf demselben Kanal. Das Ticket geht samt Screenshots an das WLAN-Team.
5. **„An welchem Port hängt der Etikettendrucker?“**: Über die MAC-Adresse des Druckers (von dessen Konfigurationsseite) liefert `show mac address-table address 0011.2233.4455` den Port `Gi1/0/17`, und `show lldp neighbors` bestätigt den Uplink-Pfad.

Prüfen Sie vor voreiligen Schlüssen, ob ein Hop ICMP TTL-Exceeded einfach ratenbegrenzt.

Bei einem Windows-Ticket über ein nicht erreichbares Webportal testest du vom betroffenen Arbeitsplatz aus genau das Ziel und den TCP-Port:

```
PS C:\> Test-NetConnection portal.example.com -Port 443
ComputerName     : portal.example.com
RemoteAddress    : 203.0.113.25
RemotePort       : 443
TcpTestSucceeded : False
```

Dies ist ein simuliertes Beispiel. `TcpTestSucceeded : False` bedeutet, dass die TCP-Verbindung von dieser Quelle zu diesem Zeitpunkt nicht zustande kam. Es beweist nicht, dass die Firewall die Ursache ist. Prüfe Namensauflösung, Route und ausgewähltes Quellinterface, den Listener und die Richtlinie an jeder Grenze. Liefert die Namensauflösung eine andere Adresse als vom Anwendungsteam erwartet, kläre zuerst DNS. Ist DNS korrekt, führt die Route aber über ein Backup-VPN, vergleiche mit einem funktionierenden Arbeitsplatz und dokumentiere die Quelladressen, bevor das Firewallteam die Logs prüft. Ein erfolgreicher Porttest belegt nur einen abgeschlossenen TCP-Handshake, nicht den Zustand von TLS, Authentifizierung oder Webanwendung. Funktioniert der Handshake, aber das Portal weiterhin nicht, verwende den freigegebenen Browser- oder Anwendungsgesundheitstest und speichere Status sowie Zeitstempel im Ticket.

Bei einer autorisierten Switch-Prüfung erfasst du zuerst einen Ausgangszustand und änderst noch nichts: Notiere den Geräteprompt und die Privilegstufe, führe die passenden schreibgeschützten Befehle `show interfaces status` und `show logging` aus und kopiere die relevanten Zeilen in das Change-Ticket. Unter Linux listet `ss -tuln` lauschende Sockets auf, beweist aber nicht, dass eine entfernte Firewall sie zulässt. `ip neigh` zeigt nur Nachbarinformationen auf dem lokalen Link. `dig app.example.com A` fragt einen A-Record ab, `dig app.example.com AAAA` fragt IPv6 ab. Eine korrekte DNS-Antwort beweist noch nicht, dass der Dienst erreichbar ist. So wird ein Werkzeug nicht als umfassenderer Nachweis behandelt, als es tatsächlich liefert.

:::predict Welches Werkzeug zeichnet Live-Pakete auf einem Interface zur Detailanalyse auf?
`tcpdump` erfasst Rohpakete von einem Netzwerkinterface für Header-, Flag- und Retransmission-Analysen.
:::

:::warning Ein einzelnes ICMP-Timeout in traceroute nicht als Paketverlust werten
- **Nur mit Ping testen.** ICMP kann blockiert oder anders behandelt werden als der Anwendungsverkehr. Testen Sie den tatsächlichen Port.
- **Traceroute-Timeouts pauschal als Ausfall deuten.** Manche Router beantworten keine Traceroute-Anfragen, leiten aber regulären Verkehr weiter. Achten Sie darauf, wo der Pfad tatsächlich abreißt.
- **Ohne Erlaubnis scannen.** Port-Scans können gegen Richtlinien oder Gesetze verstoßen. Holen Sie vorab eine Genehmigung ein.
- **Auf der falschen Schnittstelle oder ohne SPAN mitschneiden.** Sie sehen dann nur einen Teil des Datenverkehrs.
- **Geschwindigkeitstests zu einem beliebigen Server.** Ergebnisse schwanken stark; nutzen Sie `iperf3` zwischen eigenen Endpunkten für belastbare Messwerte.
- **Ausgaben nicht sichern.** Fügen Sie Befehlsausgaben direkt ins Ticket ein; sie sind die Belege.
- **Befehle auf dem falschen Gerät ausführen.** In einem hektischen Vorfall tippt man schnell im falschen SSH-Fenster. Setzen Sie eindeutige Hostnamen und Prompts auf jedem Gerät und prüfen Sie den Prompt, bevor Sie zustandsverändernde Befehle wie das Zurücksetzen von Zählern oder das Deaktivieren von Schnittstellen absetzen.
:::

:::exam-lens Diagnosebefehle den OSI-Schichten und Symptomen zuordnen
- Den passenden Befehl zu einer Fragestellung wählen: `ipconfig` oder `ip`, `ping`, `tracert` oder `traceroute`, `pathping` oder `mtr`, `nslookup` oder `dig`, `arp`, `netstat` oder `ss`.
- Analysewerkzeuge auswählen: Protokollanalyzer, Port-Scanner, iperf, WLAN- und Spektrumanalyzer.
- Gängige Show-Befehle auf Netzwerkgeräten kennen und wissen, was LLDP und CDP anzeigen.
- Hardwarewerkzeuge physischen Problemen zuordnen.

Wichtige Punkte:

- Formulieren Sie zuerst die Frage und wählen Sie dann das Werkzeug, das sie beantwortet.
- Adressierung: `ipconfig` oder `ip`; Erreichbarkeit: `ping`; Pfad: `traceroute`; Namen: `nslookup` oder `dig`.
- Verbindungen und Ports: `netstat` oder `ss`, `Test-NetConnection`, `nc`, `nmap`.
- Paketmitschnitte zeigen, was tatsächlich über die Leitung geht.
- Show-Befehle auf Geräten sowie LLDP oder CDP zeigen Ports, VLANs, Routen und Nachbarn.
- Fügen Sie Befehlsausgaben ins Ticket ein, denn sie sind die Belegbasis für die nächste bearbeitende Person.
:::
