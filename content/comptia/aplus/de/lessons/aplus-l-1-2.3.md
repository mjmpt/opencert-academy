---
id: aplus-l-1-2.3
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.3]
lang: de
title: "Drahtlosprotokolle: WLAN-Standards, Frequenzbänder, Kanäle, Bluetooth, NFC und RFID"
summary: "Wie sich die 802.11-WLAN-Generationen unterscheiden, was die Bänder 2,4, 5 und 6 GHz für Reichweite und Geschwindigkeit bedeuten, wie Kanäle Störungen vermeiden und wo Bluetooth, NFC und RFID eingesetzt werden."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 6"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-7
    title: "Wi-Fi CERTIFIED 7 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 7"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
In einem Coworking-Space gibt es Beschwerden, dass das WLAN im Obergeschoss „langsam ist und abbricht“. Eine Standortanalyse zeigt, dass die Access Points ausschließlich auf 2,4 GHz laufen, alle auf Kanal 6 und mit maximaler Sendeleistung. Dreißig Laptops und Dutzende Smartphones kämpfen um Sendezeit, und ein Nachbarnetzwerk funkt ebenfalls auf Kanal 6. Die Leitung fragt, ob der Kauf von „Wi-Fi 7“-Access-Points das Problem löst. Sie müssen zuerst die Standards, Bänder und Kanäle erklären, bevor Geld ausgegeben wird.
:::

## Was Sie wissen müssen

### 802.11-Generationen

Die Arbeitsgruppe IEEE 802.11 entwickelt die WLAN-Standards; die Wi-Fi Alliance zertifiziert Produkte und hat den neueren Generationen eingängige Namen gegeben.

| Standard | Name | Bänder | Hinweise |
|---|---|---|---|
| 802.11a | (keiner) | 5 GHz | Früher 5-GHz-Standard |
| 802.11b | (keiner) | 2,4 GHz | Früh, langsam |
| 802.11g | (keiner) | 2,4 GHz | Schnellerer Nachfolger von b |
| 802.11n | Wi-Fi 4 | 2,4 und 5 GHz | Einführung von MIMO |
| 802.11ac | Wi-Fi 5 | 5 GHz | Breitere Kanäle, MU-MIMO-Downlink |
| 802.11ax | Wi-Fi 6 / 6E | 2,4, 5 GHz; 6E ergänzt 6 GHz | OFDMA, besser in dichten Umgebungen |
| 802.11be | Wi-Fi 7 | 2,4, 5 und 6 GHz | Multi-Link Operation, 320-MHz-Kanäle |

Die beworbenen Geschwindigkeiten sind theoretische Maximalwerte. Der reale Durchsatz hängt von Entfernung, Störungen, Kanalbreite, Fähigkeiten des Clients und der Anzahl der Geräte ab, die sich das Funkmedium teilen. Ein Wi-Fi-7-AP bringt einem Wi-Fi-5-Laptop keinen Vorteil über das hinaus, was Wi-Fi 5 unterstützt.

### Bänder: Reichweite gegen Kapazität

- **2,4 GHz**: größte Reichweite und beste Durchdringung von Wänden, aber in den meisten Regionen nur drei überlappungsfreie 20-MHz-Kanäle (**1, 6 und 11**) und viele Störungen durch Mikrowellen, Bluetooth und Nachbarn.
- **5 GHz**: deutlich mehr Kanäle und höhere Geschwindigkeit bei geringerer Reichweite. Einige Kanäle erfordern **DFS** (Dynamic Frequency Selection) zur Vermeidung von Radarkonflikten, weshalb APs den Kanal plötzlich wechseln können.
- **6 GHz** (Wi-Fi 6E und 7): ein großer Block sauberen Spektrums, höchste Kapazität, geringste Reichweite, erfordert WPA3.

### Kanäle und Kanalbreite

Benachbarte APs sollten unterschiedliche, überlappungsfreie Kanäle nutzen. Breitere Kanäle (40, 80, 160, 320 MHz) liefern mehr Geschwindigkeit pro Client, verbrauchen jedoch mehr Spektrum, sodass in stark belegten Bereichen 20 oder 40 MHz auf 5 GHz insgesamt oft besser abschneiden. Alle APs auf maximale Sendeleistung zu stellen erhöht Störungen und führt dazu, dass Clients an einem entfernten AP „kleben bleiben“; geringere Sendeleistung mit mehr APs ergibt die bessere Abdeckung.

### Weitere Drahtlosprotokolle

- **Bluetooth**: Kurzstrecken-PAN im 2,4-GHz-Band für Headsets, Tastaturen und Wearables. Bluetooth Low Energy (LE) eignet sich für batteriebetriebene Sensoren.
- **NFC**: Near-Field Communication auf wenige Zentimeter für Bezahlvorgänge, Ausweise und Kopplung.
- **RFID**: Radio-Frequency-Identification-Tags für Bestandsverfolgung und Zugangskarten. Passive Tags werden durch das Signal des Lesegeräts mit Energie versorgt.
- **Zigbee und Z-Wave**: stromsparende Mesh-Protokolle für Smart-Home- und Gebäudesensorik.

### WLAN-Ausleuchtung und Roaming

Eine **Standortanalyse (Site Survey)** misst Signalstärke, Rauschen und Kanalbelegung in einem Gebäude. Eine prädiktive Analyse nutzt Grundrisse und Wandmaterialien, um die AP-Platzierung vor der Installation zu planen. Eine passive Analyse geht den Standort mit einem Laptop oder einer Smartphone-App ab und zeichnet auf, was Clients tatsächlich empfangen. Planen Sie einen Mindestsignalpegel passend zum Einsatzzweck ein, häufig rund minus 67 dBm für Sprache und Video, mit genügend Überlappung zwischen APs, damit Clients beim Bewegen nicht abbrechen. Der Client, nicht der AP, entscheidet über den Roaming-Zeitpunkt; deshalb ist die Überlappung entscheidend: zu wenig führt zu Gesprächsabbrüchen zwischen Räumen, zu viel lässt Clients an einem weit entfernten AP haften. Funktionen wie 802.11k, v und r helfen Clients, Nachbar-APs zu finden und schneller zu wechseln. Materialien beeinflussen die Reichweite. Beton, Ziegel, Metallregale, Spiegel, Wassertanks und Aufzugsschächte blockieren oder reflektieren Signale, und 5 sowie 6 GHz verlieren durch Wände mehr Leistung als 2,4 GHz. Führen Sie nach Änderungen eine erneute Messung durch und legen Sie die Heatmaps zur Netzwerkdokumentation ab.

### WLAN für unterschiedliche Anforderungen

Nicht jedes Netzwerk braucht den neuesten Standard. Ein Lager mit Handscannern benötigt in jedem Gang zuverlässige 2,4- oder 5-GHz-Abdeckung mehr als Spitzenbandbreite. Ein Besprechungsraum voller Laptops profitiert von 5- und 6-GHz-Kapazität sowie zusätzlichen APs. Gäste-WLAN sollte eine eigene SSID in einem eigenen VLAN mit Client-Isolation sein, sodass Gäste ins Internet gelangen, aber weder einander noch Mitarbeitersysteme erreichen. Halten Sie die Anzahl der SSIDs niedrig, denn jede SSID erzeugt Beacon-Verkehr, der Sendezeit verbraucht. Drei SSIDs (Mitarbeiter, Gäste, IoT) sind ein gängiges, praxistaugliches Konzept für ein kleines Büro.

## So funktioniert es in der Praxis

Plan für den Coworking-Space:

```text
Aktuell: 3 APs, nur 2,4 GHz, alle auf Kanal 6, maximale Leistung, 20 MHz
Plan:
  1. 5 GHz auf allen APs aktivieren (Band Steering ein)
  2. 2,4 GHz: AP1 Kanal 1, AP2 Kanal 6, AP3 Kanal 11, mittlere Leistung
  3. 5 GHz: 40-MHz-Kanäle, nach Möglichkeit unterschiedliche Nicht-DFS-Kanäle
  4. Nach Ausleuchtung einen zusätzlichen AP im Obergeschoss per PoE anschließen
  5. Wi-Fi 6E/7-APs beim nächsten Austauschzyklus einplanen; 6 GHz hilft neueren Clients
```

Prüfen Sie auf einem Windows-Laptop, was der Client sieht:

```text
C:\> netsh wlan show interfaces
    Radio type             : 802.11ax
    Band                   : 5 GHz
    Channel                : 44
    Receive rate (Mbps)    : 573.5
    Signal                 : 82%
```

`netsh wlan show networks mode=bssid` listet nahegelegene Netzwerke samt ihren Kanälen auf und hilft so, Kanalüberlappungen mit Nachbarn zu erkennen. Unter macOS zeigt ein Klick auf das WLAN-Symbol bei gedrückter Option-Taste ähnliche Details an.

Bitten Sie nach der Umstellung dieselben Benutzer, zu einer geschäftigen Tageszeit an denselben Schreibtischen zu testen, und erfassen Sie Signal-, Kanal- und Geschwindigkeitswerte im Ticket, um sie mit der ursprünglichen Messung vergleichen zu können.

### Zur Hauptzeit unter vergleichbaren Bedingungen testen

Um 08:00 Uhr misst ein Techniker direkt neben dem Access Point im Obergeschoss ein starkes Signal. Die Beschwerden beginnen um 12:30 Uhr, wenn die Besprechungsräume voll sind. Wiederholen Sie vor einer Bestellung die Messung am betroffenen Arbeitsplatz. Verwenden Sie denselben Laptop, dieselbe Konferenzanwendung und dasselbe Ziel. Erfassen Sie für jeden Durchlauf Access Point, Frequenzband, Kanal und Uhrzeit. Prüfen Sie vor der Umstellung, welche Bänder die vorhandenen Funkmodule unterstützen.

:::predict Das Gespräch über Kabel bleibt mittags klar. Auf dem Laptop daneben stockt der Ton trotz starken WLAN-Signals. Was messen Sie als Nächstes?
Prüfen Sie während des Gesprächs die Kanalauslastung und die Zahl der erneut übertragenen Frames. Der Laptop kann den Access Point gut empfangen und trotzdem häufig auf andere Geräte warten. Bei der Messung am ruhigen Morgen fällt das nicht auf.
:::

Ändern Sie im Testbereich eine Einstellung und gehen Sie mittags denselben Weg ab. Lassen Sie das Gespräch über Kabel zum Vergleich laufen. Fallen beide Verbindungen gleichzeitig aus, untersuchen Sie zunächst den gemeinsamen Netzpfad.

:::warning Häufige Fehler
- **Überlappende 2,4-GHz-Kanäle verwenden.** Nutzen Sie bei 20-MHz-Kanälen ausschließlich die Kanäle 1, 6 und 11.
- **Überall maximale Sendeleistung einstellen.** Das verstärkt Störungen und sorgt für klebende Clients.
- **Erwarten, dass neue APs alte Clients schneller machen.** Die Clients begrenzen, was tatsächlich genutzt werden kann.
- **160-MHz-Kanäle in einem dicht belegten Gebäude nutzen.** Weniger verfügbare Kanäle bedeuten mehr Konkurrenz um das Medium.
- **DFS-Kanalwechsel vergessen.** Radarerkennung kann einen AP zum Kanalwechsel zwingen und Clients kurzzeitig trennen.
:::

:::exam-lens Prüfungsschwerpunkt
- Vergleichen Sie 802.11-Standards und ihre Frequenzbänder und ordnen Sie die Wi-Fi-Generationsnamen zu.
- Erklären Sie Vor- und Nachteile von 2,4, 5 und 6 GHz sowie überlappungsfreie Kanäle.
- Wählen Sie Kanalbreite und Platzierung so, dass Störungen reduziert werden.
- Identifizieren Sie Bluetooth, NFC, RFID und weitere Kurzstreckenprotokolle sowie deren Einsatzgebiete.
:::

## Zusammenfassung

- Wi-Fi 4, 5, 6, 6E und 7 entsprechen 802.11n, ac, ax, ax mit 6 GHz und be.
- 2,4 GHz bietet Reichweite; 5 und 6 GHz bieten Kapazität.
- Nutzen Sie auf 2,4 GHz die Kanäle 1, 6 und 11 und planen Sie 5-GHz-Kanäle je AP.
- Geringere Leistung und mehr APs schlagen einen einzelnen lauten AP.
- Bluetooth, NFC und RFID decken Anforderungen im Nahbereich ab.
