---
id: netp-l-2.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.3]
lang: de
title: "Drahtlose Geräte und Technologien: 802.11-Standards, Kanäle, Antennen und Sicherheit"
summary: "Auswahl und Konfiguration von WLAN: 802.11-Generationen, 2,4-, 5- und 6-GHz-Bänder, Kanalbreite und -planung, Antennen, autonome und Controller-basierte Access Points, WPA2 und WPA3 sowie Enterprise-Authentifizierung."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 6"]
  - url: https://csrc.nist.gov/glossary/term/wpa3
    title: "WPA3 (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["wpa3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Konferenzraum-AP leidet unter Gleichkanalstörungen auf 2,4 GHz
Eine Zahnarztpraxis beklagt, dass das WLAN in den Behandlungsräumen jeden Nachmittag abbricht und das Gastnetz im Wartezimmer "dasselbe wie unseres" sei. Eine Vor-Ort-Begehung zeigt einen einzelnen Consumer-Router im Büro auf Kanal 6 im 2,4-GHz-Band mit 40 MHz Breite, ein an die Wand gedrucktes gemeinsames WPA2-Passwort sowie eine Mikrowelle in der Personalküche direkt daneben. Die Praxisleitung wünscht zuverlässige Abdeckung für Tablets in fünf Räumen, ein getrenntes Gastnetz und bessere Sicherheit. Die Technik muss die WLAN-Komponenten auswählen und konfigurieren.
:::

## 802.11-Standards, Kanäle, Antennen und WPA3-Sicherheit vergleichen

### 802.11-Generationen

| Standard | Wi-Fi-Name | Bänder | Hinweise |
|---|---|---|---|
| 802.11n | Wi-Fi 4 | 2,4 und 5 GHz | MIMO, 40-MHz-Kanäle |
| 802.11ac | Wi-Fi 5 | 5 GHz | Breitere Kanäle (80/160 MHz), Downlink-MU-MIMO |
| 802.11ax | Wi-Fi 6 / 6E | 2,4, 5 GHz (6E ergänzt 6 GHz) | OFDMA, Target Wake Time, besser in dichten Umgebungen |
| 802.11be | Wi-Fi 7 | 2,4, 5 und 6 GHz | 320-MHz-Kanäle im 6-GHz-Band, Multi-Link Operation |

Ältere Standards wie 802.11a, b und g sind veraltet. Ein Netz arbeitet mit der Geschwindigkeit, die die langsamsten gemeinsamen Funktionen erlauben, und sehr alte Clients können einen Access Point ausbremsen.

### Bänder und Kanäle

- **2,4 GHz**: größere Reichweite, bessere Durchdringung von Wänden, aber stark überfüllt und in den meisten Regionen nur drei überlappungsfreie 20-MHz-Kanäle (**1, 6 und 11**). Mikrowellen, Bluetooth und Babyfone stören. Verwenden Sie hier 20 MHz Kanalbreite.
- **5 GHz**: deutlich mehr Kanäle, weniger Störungen, geringere Reichweite. Einige Kanäle sind **DFS**-Kanäle, die wechseln müssen, sobald Radar erkannt wird.
- **6 GHz** (Wi-Fi 6E und 7): viel freies Spektrum und breite Kanäle, geringste Reichweite, erfordert WPA3.
- **Kanalbreite**: Breitere Kanäle (40, 80, 160, 320 MHz) liefern höhere Geschwindigkeit pro Client, aber weniger überlappungsfreie Kanäle und mehr Interferenzen. In stark ausgelasteten Gebäuden funktionieren schmalere Kanäle auf mehr Access Points meist besser.
- **Band Steering** lenkt Dual-Band-Clients gezielt in das 5- oder 6-GHz-Band.

### Signal, Abdeckung und Antennen

Die Signalstärke wird in dBm gemessen (näher an 0 ist stärker; etwa -67 dBm ist ein üblicher Zielwert für Sprache und Video). Das **Signal-Rausch-Verhältnis** (Signal-to-Noise Ratio) ist ebenso wichtig wie die Signalstärke. **Omnidirektionale** Antennen strahlen rund um den Access Point ab; **direktionale** Antennen (Patch, Yagi, Parabol) bündeln Energie für Korridore, Lagerhallen oder Gebäude-zu-Gebäude-Verbindungen. Eine **Site Survey** (passiv und aktiv, oft mit Heatmaps) deckt Funklöcher, Störungen und die richtige Anzahl an Access Points vor der Installation auf. Planen Sie für **Kapazität** (Anzahl der Clients und deren Datenaufkommen), nicht nur für reine Abdeckung.

### Access-Point-Typen

- **Autonome** APs werden einzeln konfiguriert; geeignet für sehr kleine Standorte.
- **Controller-basierte** (Lightweight) APs werden von einem Wireless LAN Controller verwaltet, lokal oder in der Cloud, für zentrale Konfiguration, Roaming sowie Kanal- und Leistungsplanung.
- **Mesh**-APs verbinden sich drahtlos untereinander, wenn keine Verkabelung möglich ist, auf Kosten des Durchsatzes.
- Die meisten Enterprise-APs beziehen **PoE** vom Switch.

### SSIDs und Sicherheit

- Jede **SSID** bildet ein eigenes Funknetz, oft auf ein eigenes VLAN abgebildet (Mitarbeitende, Gäste, IoT). Zu viele SSIDs verschwenden Sendezeit durch Beacons.
- **WPA2-Personal** (Pre-Shared Key, AES-CCMP) ist verbreitet, aber ein gemeinsames Passwort lässt sich schwer wechseln.
- **WPA3-Personal** ersetzt den PSK-Handshake durch **SAE**, was Offline-Passwortraten erschwert.
- **WPA2- oder WPA3-Enterprise** nutzt **802.1X** mit einem RADIUS-Server, sodass jede Person oder jedes Gerät eigene Zugangsdaten besitzt (EAP-TLS mit Zertifikaten ist die stärkste gängige Methode).
- **Gastnetze** nutzen Client-Isolation, ein Captive Portal und ein getrenntes VLAN mit ausschließlichem Internetzugang.
- Vermeiden Sie WEP, WPA (TKIP) und WPS PIN, da diese gebrochen sind.

### Roaming und Client-Verhalten

Clients und nicht die Access Points entscheiden, wann ein Roaming stattfindet. Ein Laptop bleibt oft mit einem entfernten AP verbunden, bis das Signal sehr schwach ist, was als **Sticky Client** bezeichnet wird. Drei Erweiterungen helfen: **802.11k** gibt Clients eine Liste der Nachbar-APs, **802.11v** lässt das Netz einen besseren AP vorschlagen, und **802.11r** (Fast BSS Transition) verkürzt die erneute Authentifizierung, damit Sprachanrufe beim Wechsel nicht abbrechen. Setzen Sie eine sinnvolle **Mindestdatenrate**, damit weit entfernte Clients zu näheren APs wechseln, und lassen Sie Funkzellen um etwa 15 bis 20 Prozent überlappen, sodass immer ein nächster AP bereitsteht. Testen Sie Roaming im Gehen während eines aktiven Sprachanrufs.

## Überlappende Funkzellen ohne Überlastung der Airtime planen

Der Plan der Technik für die Praxis:

1. **Survey**: Ein kurzer Rundgang mit einer Survey-App zeigt -78 dBm in den Behandlungsräumen 4 und 5 sowie starke 2,4-GHz-Störungen nahe der Küche.
2. **Hardware**: Drei deckenmontierte Wi-Fi-6-APs, verwaltet über einen Cloud-Controller und versorgt durch einen kleinen PoE-Switch.
3. **Kanäle**: 2,4 GHz auf den Kanälen 1, 6 und 11 mit 20 MHz und reduzierter Sendeleistung; 5 GHz mit 40-MHz-Kanälen sowie automatischer Kanal- und Leistungszuweisung.
4. **SSIDs und VLANs**:

| SSID | Sicherheit | VLAN | Zugriff |
|---|---|---|---|
| Clinic-Staff | WPA3/WPA2-Enterprise (802.1X, RADIUS) | 10 | Interne Systeme |
| Clinic-Devices | WPA3-Personal, eigener Schlüssel | 20 | Nur Bildgebungs-Tablets |
| Clinic-Guest | Offen mit Captive Portal, Client-Isolation | 30 | Nur Internet |

5. **Switch-Ports** zu den APs sind Trunks mit den VLANs 10, 20 und 30 sowie dem Management-VLAN als Native VLAN.

Nach der Installation liegt das Signal in jedem Raum zwischen -55 und -63 dBm, und die Abbrüche am Nachmittag bleiben aus: Die Mikrowelle stört zwar weiterhin 2,4 GHz, doch die Tablets nutzen nun 5 GHz.

Nutzen Sie in dichten Büros vorrangig 5 GHz und 6 GHz mit moderater Sendeleistung sowie WPA3-Enterprise (802.1X).

:::predict Welche drei überlappungsfreien Kanäle sollten benachbarte 2,4-GHz-Access-Points verwenden?
Die Kanäle 1, 6 und 11 überlappen sich bei 20 MHz im 2,4-GHz-Band nicht.
:::

:::warning Sendeleistung in dichten Innenraum-WLANs nicht pauschal auf Maximum stellen
- **40-MHz-Kanäle bei 2,4 GHz.** Sie überlappen fast das gesamte Band. Nutzen Sie dort 20 MHz.
- **Andere Kanäle als 1, 6 und 11 bei 2,4 GHz.** Teilüberlappung verursacht mehr Störungen als das Teilen eines Kanals.
- **Überall maximale Sendeleistung.** Clients bleiben an entfernten APs hängen und roamen schlecht. Passen Sie die Leistung anhand der Site Survey an.
- **Ein gemeinsames Passwort für Mitarbeitende.** Ausscheidende Personen behalten Zugriff. Nutzen Sie 802.1X oder gerätespezifische Schlüssel.
- **Gast-SSID im internen VLAN.** Besuchende erreichen interne Systeme. Trennen und isolieren Sie diese.
- **Die Site Survey überspringen.** Wände, Glas, Metall und Wasser verändern die Abdeckung. Messen Sie vorher und nachher.
:::

:::exam-lens Funkbänder, Kanalbreiten, Antennen und Authentifizierung wählen
- Vergleichen von 802.11-Standards, Bändern und Kanalbreiten sowie Auswahl für ein Szenario.
- Planen von Kanälen (1, 6, 11 bei 2,4 GHz), Sendeleistung und AP-Platzierung auf Basis einer Site Survey.
- Auswählen von Antennen und AP-Typen: autonom, Controller-basiert, Mesh.
- Konfigurieren von SSIDs, VLAN-Zuordnung, WPA2 und WPA3 Personal und Enterprise, Gast-Isolation und Captive Portals.

Wichtige Punkte:

- Wi-Fi 6, 6E und 7 erhöhen Effizienz und Spektrum; 6 GHz erfordert WPA3.
- 2,4 GHz bietet drei saubere Kanäle; 5 und 6 GHz liefern mehr Kapazität bei geringerer Reichweite.
- Site Surveys, Antennenwahl und Leistungsanpassung bestimmen die reale Abdeckung.
- Controller-basierte APs zentralisieren Konfiguration und Roaming.
- Setzen Sie WPA3 oder 802.1X Enterprise ein, ordnen Sie SSIDs VLANs zu und isolieren Sie Gäste.
:::
