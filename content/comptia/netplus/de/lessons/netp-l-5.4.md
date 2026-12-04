---
id: netp-l-5.4
exam: netplus
lang: de
title: "Fehlerbehebung bei Leistungsproblemen: Überlastung, Latenz, WLAN und QoS"
summary: "Wie Sie langsame Netzwerke diagnostizieren: Bandbreitensättigung, Latenz, Jitter und Paketverlust, Engpässe, Duplex- und MTU-Probleme, WLAN-Störungen, Roaming und Abdeckung sowie QoS zum Schutz von Sprache und Video."
---

## Szenario

Eine Designagentur ist in ein neues Büro umgezogen. Seit dem Umzug frieren nachmittags Videokonferenzen ein, große Datei-Uploads zum Cloud-Speicheranbieter schleichen dahin, und Benutzer auf der anderen Seite des Großraumbüros bezeichnen das WLAN als unbenutzbar. Die Geschäftsführung fragt, ob ein schnellerer Internetanschluss nötig ist. Der Netzwerkingenieur muss zuerst messen, bevor eingekauft wird, und herausfinden, wo die Leistung verloren geht.

## Was Sie wissen müssen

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

## So funktioniert es in der Praxis

Der Ingenieur misst eine Woche lang:

1. **WAN-Auslastung**: Graphen zeigen die 300-Mbps-Internetleitung von 14:00 bis 17:00 Uhr bei 98 Prozent Auslastung. Flow-Daten liefern die Ursache: das Cloud-Backup des Render-Servers, das nach dem Umzug auf 14:00 Uhr geplant wurde.
2. **Latenz unter Last**:

```
Idle:   ping 1.1.1.1  avg 9 ms   jitter 1 ms
14:30:  ping 1.1.1.1  avg 212 ms jitter 65 ms  loss 3 %
```

Videokonferenzen frieren ein, weil Sprach- und Videopakete hinter dem Backup-Verkehr warten müssen.

3. **MTU**: Uploads zum Speicheranbieter bleiben bei großen Dateien hängen. Ein Test mit gesetztem Don't-Fragment-Bit:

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

## Häufige Fehler

- **Bandbreite kaufen, bevor gemessen wurde.** Die Ursache kann ein geplanter Job, die MTU oder das WLAN sein.
- **Nur im Leerlauf messen.** Probleme zeigen sich unter Last; testen Sie genau dann.
- **Jegliches ICMP blockieren.** Path MTU Discovery funktioniert nicht mehr und große Übertragungen bleiben hängen.
- **QoS nur auf einem Gerät einrichten.** Priorisierung muss auf der tatsächlich überlasteten Strecke greifen.
- **Maximale Sendeleistung am AP.** Clients wechseln schlecht zwischen APs. Passen Sie die Sendeleistung anhand einer Messung an.
- **Alte Clients ignorieren.** Veraltete Geräte bremsen die gesamte Funkzelle aus.
- **Für jede Verlangsamung das WLAN verantwortlich machen.** Kabelgebundene Tests vom selben Standort zeigen, ob das Problem in der Funkstrecke oder im dahinterliegenden Netz liegt. Testen Sie beides, bevor Sie Kanäle ändern oder neue Access Points kaufen.

## Prüfungsschwerpunkt

- Bandbreite, Durchsatz, Latenz, Jitter und Paketverlust unterscheiden und ihren Einfluss auf Anwendungen kennen.
- Überlastung, Engpässe, Duplex- und MTU-Fehlpaarungen, Schleifen und Bufferbloat identifizieren.
- WLAN-Leistungsprobleme diagnostizieren: Störungen, Signalstärke, SNR, Kanalüberlappung, Client-Dichte, Roaming.
- QoS erklären: Klassifizierung, DSCP- und CoS-Markierung, Queuing, Policing und Shaping.

## Zusammenfassung

- Messen Sie Auslastung, Latenz, Jitter und Paketverlust, besonders unter Last.
- Überlastung und Engpässe sind die häufigsten Ursachen für geringe Geschwindigkeit.
- MTU-Probleme lassen große Übertragungen hängen; halten Sie Path MTU Discovery funktionsfähig.
- WLAN-Leistung hängt von Signal, Kanälen, Störungen und Client-Dichte ab.
- QoS schützt Echtzeitverkehr auf überlasteten Leitungen, schafft aber keine zusätzliche Kapazität.
