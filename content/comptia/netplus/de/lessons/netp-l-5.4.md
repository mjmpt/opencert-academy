---
id: netp-l-5.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.4]
lang: de
title: "Fehlerbehebung bei Leistungsproblemen: Überlastung, Latenz, WLAN und QoS"
summary: "Wie Sie langsame Netzwerke diagnostizieren: Bandbreitensättigung, Latenz, Jitter und Paketverlust, Engpässe, Duplex- und MTU-Probleme, WLAN-Störungen, Roaming und Abdeckung sowie QoS zum Schutz von Sprache und Video."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/latency
    title: "Latency (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://csrc.nist.gov/glossary/term/jitter
    title: "Jitter (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["jitter"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Definition of the Differentiated Services Field (DS Field)"
    checked: 2026-11-24
    expect: ["differentiated services"]
  - url: https://www.wi-fi.org/discover-wi-fi
    title: "Discover Wi-Fi (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi"]
  - url: https://www.rfc-editor.org/rfc/rfc6349
    title: "RFC 6349, Framework for TCP Throughput Testing"
    checked: 2026-12-23
    expect: ["TCP Throughput Testing"]
  - url: https://software.es.net/iperf/invoking.html
    title: "ESnet iperf3 command reference"
    checked: 2026-12-23
    expect: ["reverse", "parallel", "5201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Nächtliche Backups sättigen die WAN-Leitung und verursachen VoIP-Jitter
Eine Designagentur ist in ein neues Büro umgezogen. Seit dem Umzug frieren nachmittags Videokonferenzen ein, große Datei-Uploads zum Cloud-Speicheranbieter schleichen dahin, und Benutzer auf der anderen Seite des Großraumbüros bezeichnen das WLAN als unbenutzbar. Die Geschäftsführung fragt, ob ein schnellerer Internetanschluss nötig ist. Der Netzwerkingenieur muss zuerst messen, bevor eingekauft wird, und herausfinden, wo die Leistung verloren geht.
:::

## Überlastung, Jitter, Paketverlust, Latenz und QoS diagnostizieren

### Die Kennzahlen der Leistung

- **Bandbreite (Bandwidth)**: Kapazität einer Verbindung (zum Beispiel 500 Mbps).
- **Durchsatz (Throughput)**: Was tatsächlich übertragen wird; dieser Wert ist durch Overhead, Überlastung und Protokollverhalten immer niedriger.
- **Latenz (Latency)**: Verzögerung. Gemessen als Umlaufzeit (Round-Trip Time) mit Ping; beeinflusst interaktive Anwendungen und den TCP-Durchsatz über große Entfernungen.
- **Jitter**: Schwankung der Latenz; beeinträchtigt Sprache und Video.
- **Paketverlust (Packet Loss)**: Verlorene Pakete führen bei TCP zu erneuten Übertragungen und bei Sprache sowie Video zu Aussetzern.

### Häufige Ursachen

| Ursache | Symptom | Prüfung |
|---|---|---|
| Überlastung (gesättigte Leitung) | Langsam zu Stoßzeiten, Verwürfe in Ausgangswarteschlangen | Schnittstellenauslastung und Output Drops |
| Engpass (Bottleneck) | Ein langsames Teilstück (eine 100-Mbps-Strecke in einem 1-Gbps-Pfad) | Geschwindigkeit jedes Hops |
| Duplex-Mismatch | Langsame Übertragungen, Late Collisions | Duplex-Einstellung und Fehlerzähler der Schnittstelle |
| MTU-Mismatch | Große Übertragungen hängen, kleine funktionieren | Ping mit Don't-Fragment-Flag und großen Paketen |
| Broadcast-Sturm oder Schleife | Alles langsam, hohe CPU-Last auf Switches | Broadcast-Zähler, Spanning Tree |
| WLAN-Störungen | Langsames und instabiles WLAN | Spektrum- und Kanalauslastung |
| Schwaches Signal oder falsches Band | Niedrige Datenraten weit entfernt von APs | Signalstärke, genutztes Frequenzband |
| Zu viele Clients pro AP | Langsam zu Spitzenzeiten | Clients pro AP, Airtime |
| Sticky Clients und Roaming | Geräte bleiben an einem entfernten AP hängen | Roaming-Logs, minimale Datenraten |
| Bufferbloat | Latenzspitzen während Uploads | Latenz unter Last |

### WLAN-Leistung

- **Störungen (Interference)**: andere WLANs auf denselben Kanälen (Gleichkanal- und Nachbarkanalstörungen) sowie Nicht-WLAN-Quellen (Mikrowellen, Bluetooth, manche Kameras) im 2,4-GHz-Band.
- **Signal und SNR**: Streben Sie ein starkes Signal (etwa -67 dBm oder besser für Echtzeitanwendungen) und ein gutes Signal-Rausch-Verhältnis (SNR) an.
- **Kanalauslastung und Airtime**: Langsame ältere Clients belegen überproportional viel Airtime.
- **Antennenplatzierung und AP-Dichte**: APs hinter Metallschränken oder Betonsäulen erzeugen Funklöcher.
- **Roaming**: APs mit zu hoher Sendeleistung halten Clients aus großer Entfernung fest; 802.11k, v und r unterstützen Clients beim Roaming.

### Quality of Service

**QoS** priorisiert Datenverkehr, der bei Überlastung einer Leitung Vorrang braucht:

- **Klassifizierung und Markierung**: Pakete kennzeichnen, etwa mit **DSCP**-Werten im IP-Header (Expedited Forwarding, EF = 46, für Sprache; Assured-Forwarding-Klassen für Geschäftsdaten). Auf Layer 2 dienen 802.1p-**CoS**-Werte in VLAN-Tags.
- **Queuing**: Prioritätswarteschlangen für Sprache, gewichtete Warteschlangen für weitere Klassen.
- **Policing und Shaping**: Datenverkehr auf eine Rate begrenzen (Policing verwirft Überschreitungen; Shaping puffert sie).
- QoS wirkt nur dort, wo es Ende-zu-Ende konfiguriert ist, und erzeugt keine zusätzliche Bandbreite.

### Schnelltests für Performance-Tickets

Eine kurze Testreihe trennt Netzwerkprobleme von Anwendungsproblemen: Pingen Sie das Gateway und einen nahen Server (Latenz innerhalb des Standorts), pingen Sie eine öffentliche Adresse (Latenz ins Internet), führen Sie `iperf3` zwischen zwei eigenen Hosts aus (realer Durchsatz auf dem Pfad), prüfen Sie Schnittstellenauslastung und Paketverwürfe an jedem Hop und vergleichen Sie die Ergebnisse zwischen ruhigen und stark ausgelasteten Zeiten. Sind alle diese Werte unauffällig, liegt die Ursache wahrscheinlich in der Anwendung oder auf dem Server.

Für ein reproduzierbares Ticket dokumentierst du zuerst Pfad, Testfenster, MTU, Betriebssysteme beider Endpunkte und die erwartete Linkrate. Starte am entfernten Endpunkt `iperf3 -s` (der Standardport des Servers ist TCP 5201) und teste vom Client mit `iperf3 -c 192.0.2.30 -t 30`. Für die Gegenrichtung verwendest du `iperf3 -c 192.0.2.30 -t 30 -R`. `iperf3 -c 192.0.2.30 -t 30 -P 4` vergleicht vier parallele Streams mit einem einzelnen Stream. Nutze das nur, wenn der genehmigte Testplan diese Last erlaubt. Diese Befehle erzeugen Testverkehr. Plane sie deshalb auf einem verwalteten Pfad und vermeide eine Überlastung des Produktionslinks. Ein simuliertes Ergebnis von 285 Mbit/s auf einer 300-Mbit/s-Leitung kann nach Abzug des Overheads plausibel sein. 72 Mbit/s in einer Richtung und 286 Mbit/s in der anderen sprechen eher für eine richtungsabhängige Warteschlange, eine Hostbegrenzung oder einen asymmetrischen Pfad. RFC 6349 empfiehlt, die Testbedingungen zu dokumentieren und Netzwerkprobleme von den Grenzen der TCP-Endpunkte zu trennen. Eine einzelne Speedtest-Zahl reicht daher nicht aus, um den Carrier verantwortlich zu machen.

Vergleiche danach Latenz in ruhigen und ausgelasteten Zeiträumen, Interface-Auslastung, Queue-Drops und Rückmeldungen der Anwendung. Steigt die Verzögerung nur bei ausgelastetem Backup-Link, drossle oder verschiebe das Backup und ordne latenzempfindlichen Verkehr der konfigurierten Queue zu. Ist die Auslastung niedrig, aber ein AP hat hohe Kanalauslastung und schwaches Signal, untersuche Airtime, Standort und Roaming, statt WAN-Kapazität zu kaufen. Wiederhole dieselben Messungen nach der Änderung und füge Vorher- und Nachherwerte zum Ticket hinzu. Halte DSCP-Markierungen innerhalb der Organisationsrichtlinie und prüfe, ob jeder verwaltete Hop die Klasse wie vorgesehen erhält und abbildet. Eine Markierung am Client garantiert keine Priorität Ende zu Ende.

```oca-lab
{
  "id": "netp-l-5-4-perf-terminal",
  "type": "terminal",
  "title": "WAN-Latenz und Pfadsymptome diagnostizieren",
  "prompt": "Miss die Round-Trip-Latenz und prüfe den numerischen Hop-Pfad zum Sprachgateway. Die Ergebnisse sind simuliert; dieses Browser-Lab sendet keine Pakete.",
  "trademark": "Simuliertes Browser-Lab zu Themen der CompTIA Network+ (N10-009) Prüfung. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ping",
      "prompt": "Miss RTT und Paketverlust zum Sprachgateway 192.0.2.10.",
      "hint": "ping -n -c 4 192.0.2.10",
      "accept": [
        "^ping\\s+-n\\s+-c\\s+4\\s+192\\.0\\.2\\.10\\s*$"
      ],
      "output": "PING 192.0.2.10 (192.0.2.10) 56(84) bytes of data.\\n64 bytes from 192.0.2.10: icmp_seq=1 ttl=63 time=18.2 ms\\n64 bytes from 192.0.2.10: icmp_seq=2 ttl=63 time=61.4 ms\\n64 bytes from 192.0.2.10: icmp_seq=3 ttl=63 time=116.7 ms\\n64 bytes from 192.0.2.10: icmp_seq=4 ttl=63 time=182.1 ms\\n\\n--- 192.0.2.10 ping statistics ---\\n4 packets transmitted, 4 received, 0% packet loss, time 3004ms\\nrtt min/avg/max/mdev = 18.2/94.6/182.1/63.4 ms"
    },
    {
      "id": "trace",
      "prompt": "Verfolge den numerischen Pfad zu 192.0.2.10 mit einer Sonde je Hop.",
      "hint": "traceroute -n -q 1 192.0.2.10",
      "accept": [
        "^traceroute\\s+-n\\s+-q\\s+1\\s+192\\.0\\.2\\.10\\s*$"
      ],
      "output": "traceroute to 192.0.2.10 (192.0.2.10), 30 hops max, 60 byte packets\\n 1  10.10.1.1  1.2 ms\\n 2  198.51.100.1  168.4 ms\\n 3  192.0.2.10  172.0 ms"
    }
  ],
  "hostTitle": "netops@wan-lab:~ - bash (SSH)",
  "promptText": "[netops@wan-lab ~]$",
  "envBadge": "RHEL 9 | simulierte schreibgeschützte CLI"
}
```

## WLAN-Sendezeitkonkurrenz von WAN-Engpässen unterscheiden

Der Ingenieur misst eine Woche lang:

1. **WAN-Auslastung**: Diagramme zeigen die 300-Mbit/s-Internetverbindung von 14:00 bis 17:00 Uhr zu 98 Prozent ausgelastet. Flow-Daten zeigen die Ursache: ein Cloud-Backup des Render-Servers, das nach dem Umzug für 14:00 Uhr geplant wurde.
2. **Latenz unter Last**:

```
Idle:   ping 1.1.1.1  avg 9 ms   mdev 1 ms
14:30:  ping 1.1.1.1  avg 212 ms mdev 65 ms loss 3 %
```

Linux `ping` meldet `mdev`, eine Zusammenfassung der Schwankungen seiner Round-Trip-Samples. Das ist ein nützliches Symptom, aber nicht dieselbe Messung wie RTP-Jitter auf Anwendungsebene. Videotelefonate frieren ein, weil Sprach- und Videopakete hinter dem Backup-Verkehr warten.

3. **MTU**: Uploads zum Speicheranbieter hängen bei großen Dateien. Ein Test mit gesetztem „Nicht fragmentieren“-Bit:

```
C:\> ping -f -l 1472 storage.example.net
Packet needs to be fragmented but DF set.
C:\> ping -f -l 1400 storage.example.net
Reply from 203.0.113.50: bytes=1400 time=22ms
```

Die Leitung des neuen Anbieters besitzt eine niedrigere MTU (PPPoE), und ICMP-Meldungen vom Typ „Fragmentation Needed“ werden von der Firewall blockiert, was Path MTU Discovery verhindert. **Behebung**: Diesen ICMP-Typ erlauben und TCP-MSS-Clamping auf der Firewall aktivieren.

4. **WLAN auf der anderen Büroseite**: Eine Ausleuchtung zeigt -79 dBm sowie zwei APs des Nachbarbüros auf demselben 5-GHz-Kanal. **Behebung**: Einen zusätzlichen AP installieren, einen weiteren von einem Metallschrank wegsetzen, 40-MHz-Kanäle auf nicht überlappenden Frequenzen nutzen und die Sendeleistung am Eingangs-AP senken, um das Roaming zu verbessern.
5. **QoS**: Die Firewall markiert Medienverkehr von Teams und Zoom mit DSCP EF und ordnet ihn auf der WAN-Schnittstelle einer Prioritätswarteschlange zu; das Backup wird während der Arbeitszeit auf 150 Mbps begrenzt (Shaping) und auf 20:00 Uhr verlegt.

Nach den Änderungen bleibt die Latenz am Nachmittag unter 25 ms, Anrufe laufen störungsfrei, und die Geschäftsführung behält den bisherigen Internetanschluss.

Vergleichen Sie aktuelle Auslastungskurven mit Baselines aus störungsfreien Zeiten.

Eine langsame Antwort an einem Zwischenhop allein belegt keine Beeinträchtigung Ende zu Ende. Manche Router begrenzen Antworten auf abgelaufene TTLs. Vergleiche spätere Hops mit Latenz und Paketverlust am Ziel, bevor du ein Carrier-Ticket eröffnest.

:::predict Welche Kennzahl misst Schwankungen der Paketlaufzeit, die Echtzeit-Sprachanrufe stören?
Jitter misst die Verzögerungsvariation; hohe Werte führen zu abgehackter Sprache.
:::

:::warning Nicht annehmen, dass reine Bandbreitenerhöhung hohe Latenz behebt
- **Bandbreite kaufen, bevor gemessen wurde.** Die Ursache kann ein geplanter Job, die MTU oder das WLAN sein.
- **Nur im Leerlauf messen.** Probleme zeigen sich unter Last; testen Sie genau dann.
- **Jegliches ICMP blockieren.** Path MTU Discovery funktioniert nicht mehr und große Übertragungen bleiben hängen.
- **QoS nur auf einem Gerät einrichten.** Priorisierung muss auf der tatsächlich überlasteten Strecke greifen.
- **Maximale Sendeleistung am AP.** Clients wechseln schlecht zwischen APs. Passen Sie die Sendeleistung anhand einer Messung an.
- **Alte Clients ignorieren.** Veraltete Geräte bremsen die gesamte Funkzelle aus.
- **Für jede Verlangsamung das WLAN verantwortlich machen.** Kabelgebundene Tests vom selben Standort zeigen, ob das Problem in der Funkstrecke oder im dahinterliegenden Netz liegt. Testen Sie beides, bevor Sie Kanäle ändern oder neue Access Points kaufen.
:::

:::exam-lens Leistungssymptome mit Überlastung, Pufferung und QoS-Maßnahmen verknüpfen
- Bandbreite, Durchsatz, Latenz, Jitter und Paketverlust unterscheiden und ihren Einfluss auf Anwendungen kennen.
- Überlastung, Engpässe, Duplex- und MTU-Fehlpaarungen, Schleifen und Bufferbloat identifizieren.
- WLAN-Leistungsprobleme diagnostizieren: Störungen, Signalstärke, SNR, Kanalüberlappung, Client-Dichte, Roaming.
- QoS erklären: Klassifizierung, DSCP- und CoS-Markierung, Queuing, Policing und Shaping.

Wichtige Punkte:

- Messen Sie Auslastung, Latenz, Jitter und Paketverlust, besonders unter Last.
- Überlastung und Engpässe sind die häufigsten Ursachen für geringe Geschwindigkeit.
- MTU-Probleme lassen große Übertragungen hängen; halten Sie Path MTU Discovery funktionsfähig.
- WLAN-Leistung hängt von Signal, Kanälen, Störungen und Client-Dichte ab.
- QoS schützt Echtzeitverkehr auf überlasteten Leitungen, schafft aber keine zusätzliche Kapazität.
:::
