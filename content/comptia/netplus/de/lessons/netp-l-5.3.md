---
id: netp-l-5.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.3]
lang: de
title: "Fehlerbehebung bei Netzwerkdiensten: Adressierung, DHCP, DNS, Routing und VLAN-Probleme"
summary: "Wie Sie häufige Dienstprobleme diagnostizieren: IP-Konflikte, falsche Subnetzmasken und Gateways, DHCP-Erschöpfung und Rogue-Server, DNS-Fehler, VLAN- und Trunk-Fehler, Routing-Schleifen und fehlende Routen, ACL-Blockaden sowie NTP-Probleme."
origin: ai-draft
sources:
  - url: https://bind9.readthedocs.io/en/v9.20.19/manpages.html
    title: "ISC BIND 9 dig command reference"
    checked: 2026-12-23
    expect: ["dig", "timeout for a query"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
    title: "nslookup (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["nslookup"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Benutzer erreichen interne IPs, aber keine Domainnamen
Der IT-Techniker eines Hotels hat in einer Schicht fünf offene Tickets: Ein Gast meldet „verbunden, aber kein Internet“; der Drucker an der Rezeption ist nicht mehr erreichbar, seit ein neuer Laptop hinzugekommen ist; Benutzer im Konferenzraum erhalten Adressen aus einem unbekannten Bereich 192.168.0.x; das neue VLAN für Smart-TVs hat überhaupt keine Konnektivität; und externe Mitarbeiter erreichen das Buchungssystem per IP, nicht jedoch per Name. Jedes Ticket betrifft ein anderes Dienstproblem. Diese Lektion zeigt, wie Sie diese Ursachen schnell eingrenzen.
:::

## DHCP-Erschöpfung, DNS-Fehler, Gateway- und VLAN-Störungen trennen

### Adressierungsprobleme

| Symptom | Wahrscheinliche Ursache | Prüfung |
|---|---|---|
| Adresse 169.254.x.x | DHCP nicht erreichbar | DHCP-Server, Relay, Scope, VLAN |
| Lokale Hosts erreichbar, andere Subnetze nicht | Falsches oder fehlendes Standardgateway | `ipconfig`, Erreichbarkeit des Gateways |
| Manche lokalen Hosts nicht erreichbar | Falsche Subnetzmaske | Maske mit dem Subnetzplan vergleichen |
| Sporadische Abbrüche, Warnungen über doppelte IP | IP-Adresskonflikt | ARP-Tabelle, DHCP-Reservierungen, statische Zuweisungen |
| Adresse aus unerwartetem Bereich | Rogue-DHCP-Server | DHCP-Snooping, Gerät über MAC-Adresse suchen |
| Neue Clients erhalten keine Adresse, andere laufen | DHCP-Scope erschöpft | Scope-Auslastung, Lease-Dauer |

### DNS-Probleme

- Name schlägt fehl, aber IP funktioniert: DNS-Server nicht erreichbar, falscher DNS-Server konfiguriert, fehlender Eintrag oder veralteter Cache.
- Falsche Antwort: veralteter Eintrag, Fehlkonfiguration bei Split-Horizon, Cache-Poisoning.
- Langsamer erster Zugriff: Timeouts bei einem ausgefallenen primären DNS-Server, bevor der sekundäre antwortet.
- Werkzeuge: `nslookup`, `dig`, `ipconfig /flushdns`, Prüfung der TTL.

### VLAN- und Switching-Probleme

- Port im **falschen VLAN** (Access-Port falsch konfiguriert): Das Gerät erhält eine Adresse aus einem anderen Subnetz oder gar keine.
- VLAN **fehlt in der Allowed-Liste des Trunks**: Geräte in diesem VLAN auf einem entfernten Switch erreichen ihr Gateway nicht.
- **Native-VLAN-Mismatch**: Datenverkehr gelangt ins falsche VLAN und Switches protokollieren Fehler.
- VLAN auf einem Switch nicht angelegt oder die SVI ist heruntergefahren (`shutdown`).
- **Spanning Tree** blockiert nach einer Topologieänderung den falschen Port, was zu einem suboptimalen Pfad führt.

### Routing-Probleme

- **Fehlende Route**: Der Router kennt keinen Pfad zu einem Subnetz; Traceroute endet an diesem Router.
- **Routing-Schleife (Routing Loop)**: Traceroute zeigt wiederholt dieselben Hops, bis die TTL abläuft.
- **Asymmetrisches Routing**: Datenverkehr geht über einen Pfad hinaus und kehrt über einen anderen zurück, was Stateful Firewalls oft unterbricht.
- **Falsche Standardroute** oder fehlende Rückroute von der Gegenseite.
- Dynamische Routing-Nachbarschaften bilden sich nicht (unpassende Area, Timer oder Authentifizierung).

### Weitere Dienstprobleme

- **ACL- oder Firewall-Regel** blockiert einen Port: Ping funktioniert, die Anwendung schlägt fehl. Prüfen Sie den Port mit `Test-NetConnection` oder `nc`.
- **NTP**: Falsche Uhrzeit stört Kerberos-Authentifizierung, Zertifikate und Logs.
- **Zertifikatsprobleme**: Abgelaufene Zertifikate oder nicht passende Namen stören HTTPS-Dienste.
- **Erschöpfter NAT- oder PAT-Pool**: Neue ausgehende Sitzungen schlagen zu Stoßzeiten fehl.

### Eine Prüfungsreihenfolge für Dienste

Wenn ein Benutzer sagt „das Netzwerk ist ausgefallen“, prüfen Sie die Dienste in der Reihenfolge, wie ein Client sie nutzt:

1. **Link**: Ist die Schnittstelle aktiv und mit der richtigen Geschwindigkeit verbunden?
2. **Adresse**: Hat der Client eine Adresse im richtigen Subnetz mit der richtigen Maske? Eine APIPA-Adresse oder ein unerwarteter Bereich deutet auf DHCP hin.
3. **Gateway**: Kann der Client sein Standardgateway anpingen? Wenn nicht, prüfen Sie VLAN, SVI und ARP.
4. **Hinter dem Gateway**: Erreicht er eine IP-Adresse in einem anderen Subnetz oder im Internet? Wenn nicht, prüfen Sie Routen, ACLs und NAT.
5. **Namen**: Funktioniert die Namensauflösung und liefert sie die richtige Adresse? Wenn nicht, prüfen Sie DNS-Einstellungen, Einträge und Caches.
6. **Anwendung**: Ist der Port offen und antwortet der Dienst? Testen Sie den Port und lesen Sie die Anwendungs-Logs.

Der erste Schritt, der fehlschlägt, zeigt Ihnen, welchen Dienst Sie untersuchen müssen. Tragen Sie das Ergebnis jedes Schritts ins Ticket ein, damit eine Eskalation auf Fakten aufbaut.

Für dieses simulierte Hotel-Ticket liegt `198.51.100.10` in einem anderen Subnetz. `10.10.20.53` ist der interne Resolver. Vergleichen Sie IPv4-Adresse und Präfix mit dem Netzplan. Zwei ICMP-Antworten bestätigen die Erreichbarkeit dieses Ziels ohne Namensauflösung. Fragen Sie dann den internen Resolver mit BIND `dig` direkt ab. Bei einem Timeout kam keine DNS-Antwort beim Client an. `NXDOMAIN` wäre eine Antwort des Servers, dass der Name nicht existiert. Geben Sie dem Netzwerkteam Ziel, Resolver und Timeout an, damit es den Resolver und die Regeln für den DNS-Pfad prüfen kann.

```oca-lab
{
  "id": "netp-l-5-3-service-terminal",
  "type": "terminal",
  "title": "DHCP- und DNS-Störung isolieren",
  "prompt": "Prüfen Sie auf der Trainingsstation IPv4-Adresse, Erreichbarkeit per IP und den internen Resolver.",
  "trademark": "Simuliertes Browser-Labor ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ipaddr",
      "prompt": "Zeigen Sie die IPv4-Adresse von eth0 an und vergleichen Sie sie mit dem erwarteten Subnetz 10.10.20.0/24.",
      "hint": "ip -4 addr show dev eth0",
      "accept": [
        "^ip \\-4 addr show dev eth0$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP group default qlen 1000\n    inet 10.10.20.45/24 brd 10.10.20.255 scope global dynamic eth0\n       valid_lft 3540sec preferred_lft 3540sec",
      "success": "eth0 hat 10.10.20.45/24 und liegt damit im erwarteten Subnetz."
    },
    {
      "id": "pingip",
      "prompt": "Senden Sie zwei Ping-Anfragen an die numerische Testadresse ohne Namensauflösung.",
      "hint": "ping -n -c 2 198.51.100.10",
      "accept": [
        "^ping \\-n \\-c 2 198\\.51\\.100\\.10$"
      ],
      "output": "PING 198.51.100.10 (198.51.100.10) 56(84) bytes of data.\n64 bytes from 198.51.100.10: icmp_seq=1 ttl=60 time=12.4 ms\n64 bytes from 198.51.100.10: icmp_seq=2 ttl=60 time=12.8 ms\n\n--- 198.51.100.10 ping statistics ---\n2 packets transmitted, 2 received, 0% packet loss, time 1001ms\nrtt min/avg/max/mdev = 12.400/12.600/12.800/0.200 ms",
      "success": "Beide ICMP-Anfragen waren erfolgreich. Die IP-Erreichbarkeit dieses Ziels ist bestätigt.",
      "diagnostics": [
        {
          "match": "^ping \\-n \\-c 2 portal\\.example\\.com$",
          "why": "Die Namensauflösung ist vor dem ICMP-Test fehlgeschlagen. Prüfen Sie die numerische Zieladresse."
        }
      ]
    },
    {
      "id": "dig",
      "prompt": "Fragen Sie den IPv4-Eintrag für portal.example.com beim Resolver 10.10.20.53 ab. Verwenden Sie einen Versuch mit einer Sekunde Zeitlimit.",
      "hint": "dig @10.10.20.53 portal.example.com A +time=1 +tries=1",
      "accept": [
        "^dig @10\\.10\\.20\\.53 portal\\.example\\.com A \\+time=1 \\+tries=1$"
      ],
      "output": ";; communications error to 10.10.20.53#53: timed out\n\n; <<>> DiG 9.20.24 <<>> @10.10.20.53 portal.example.com A +time=1 +tries=1\n; (1 server found)\n;; global options: +cmd\n;; no servers could be reached",
      "success": "Vom angegebenen Resolver kam keine Antwort. Prüfen Sie Dienst und Netzwerkpfad, bevor Sie die Adresse des Arbeitsplatzes ändern."
    }
  ],
  "hostTitle": "hotel-frontdesk: Linux network diagnostics",
  "promptText": "netops@hotel-frontdesk$",
  "envBadge": "Linux / BIND dig",
  "welcome": "Simulierter Linux-Arbeitsplatz. Alle IP-Adressen und Ausgaben gehören zur Übungsumgebung des Hotels.",
  "commands": {
    "ping -n -c 2 portal.example.com": "ping: portal.example.com: Temporary failure in name resolution"
  }
}
```

## Erreichbarkeitsfehler von Namensauflösungsfehlern unterscheiden

Die Schicht des Technikers:

1. **Gast meldet „kein Internet“**: Der Laptop zeigt `169.254.33.7`. Bei den anderen Gästen funktioniert es. Im DHCP-Bereich für Gäste sind bei einer Lease-Dauer von 7 Tagen alle 250 von 250 Adressen vergeben. **Ursache**: Der Bereich ist ausgeschöpft. **Behebung**: Lease-Dauer auf 4 Stunden senken und den Bereich auf /22 erweitern.
2. **Drucker am Empfang**: Der neue Laptop wurde mit der statischen IP-Adresse des Druckers konfiguriert. `arp -a` auf dem Gateway des Switches zeigt, dass die Drucker-IP zwischen zwei MAC-Adressen wechselt. **Ursache**: IP-Adresskonflikt. **Behebung**: Laptop auf DHCP umstellen, dem Drucker eine Reservierung zuweisen und die Adresse aus dem Bereich ausschließen.
3. **Konferenzraum 192.168.0.x**: Ein Gast hat einen Reiserouter angeschlossen. `show ip dhcp snooping binding` ist leer, weil DHCP Snooping auf diesem Switch deaktiviert ist. **Behebung**: Reiserouter entfernen, DHCP Snooping aktivieren und nur den Uplink als vertrauenswürdig konfigurieren.
4. **VLAN des Smart-TV**: Das VLAN ist auf dem Access-Switch vorhanden, aber:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

VLAN 40 fehlt auf dem Trunk zum Core. **Behebung**: `switchport trunk allowed vlan add 40`.

5. **Remote-Mitarbeiter per Namen**: Auf einem Remote-Laptop:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

Das VPN-Profil nutzt Split Tunnel und übermittelt den internen DNS-Server nicht. **Behebung**: VPN-Profil aktualisiert, sodass interne DNS-Server und das interne Domänensuffix übergeben werden.

Jede Behebung wird mit dem betroffenen Benutzer verifiziert, und das Ticket dokumentiert die Ursache für die Wissensdatenbank.

Arbeiten Sie systematisch: IP/Maske prüfen, Gateway pingen, externe IP pingen, dann DNS mit `dig` oder `nslookup` testen.

:::predict Ein Laptop pingt `8.8.8.8` sauber, löst `portal.example.com` aber nicht auf. Welchen Dienst prüfen Sie zuerst?
IP-Routing und Gateway funktionieren; prüfen Sie zuerst DNS-Konfiguration, Port 53 und Domain-Records.
:::

:::warning Nicht den ISP-Uplink beschuldigen, wenn numerische IP-Pings funktionieren
- **Bei „kein Internet“ direkt die Internetleitung verdächtigen.** Prüfen Sie zuerst die Adresse des Clients.
- **Statische Adressen innerhalb von DHCP-Bereichen.** Konflikte sind die Folge. Schließen Sie sie aus oder legen Sie Reservierungen an.
- **Den Trunk vergessen, wenn ein VLAN ergänzt wird.** Das VLAN funktioniert dann nur auf einem einzigen Switch.
- **Nur mit Ping testen.** ICMP kann durchkommen, während der Anwendungsport blockiert ist. Testen Sie den Port.
- **DNS nur auf dem Client leeren.** Veraltete Einträge können auf dem Server oder im Cache eines Resolvers mit langer TTL liegen.
- **Den Rückweg ignorieren.** Eine Route in nur eine Richtung genügt nicht; prüfen Sie beide Richtungen.
- **Mehrere Einstellungen gleichzeitig ändern.** Wenn VLAN, Route und DNS-Eintrag zusammen bearbeitet werden, erkennen Sie nicht, welche Änderung das Problem behoben oder ausgelöst hat. Nehmen Sie eine Änderung vor, testen Sie sie und gehen Sie dann weiter.
:::

:::exam-lens Fehlerhafte IP-, DHCP-, DNS-, VLAN- und Gateway-Konfigurationen beheben
- APIPA-Adressen, falsche Masken oder Gateways, IP-Konflikte, Rogue-DHCP und Scope-Erschöpfung diagnostizieren.
- DNS-Probleme diagnostizieren: falscher Server, fehlender Eintrag, veralteter Cache, Split-Tunnel-DNS.
- VLAN-Probleme diagnostizieren: falsches Access-VLAN, Trunk-Allowed-Listen, Native-VLAN-Mismatch.
- Routing-Probleme diagnostizieren: fehlende Routen, Schleifen, asymmetrische Pfade.
- ACL-, NTP-, Zertifikats- und NAT-Erschöpfungsprobleme erkennen.

Wichtige Punkte:

- Beginnen Sie mit der eigenen Konfiguration des Clients: Adresse, Maske, Gateway, DNS.
- DHCP-Probleme zeigen sich durch APIPA-Adressen, fremde Bereiche oder fehlende Adressen für neue Clients.
- DNS-Probleme zeigen sich als „funktioniert per IP, nicht per Name“.
- VLAN-Probleme verstecken sich häufig in der Trunk-Konfiguration.
- Routing-Probleme werden in Traceroute sichtbar; prüfen Sie stets beide Richtungen.
:::
