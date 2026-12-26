---
id: aplus-l-1-2.2
exam: aplus
exam_version: "V15 (Core 1: 220-1201, Core 2: 220-1202), launched 2025-03-25"
objective_ids: [aplus-c1-2.2]
lang: de
title: "Netzwerk-Hardware: Switches, Router, Access Points, Firewalls und mehr"
summary: "Was jedes gängige Netzwerkgerät leistet, auf welcher Schicht es arbeitet und wie Sie zwischen Switches, Routern, Access Points, Firewalls, PoE, Patchfeldern und Modems in einem kleinen oder mittleren Büro wählen."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/3/bt/
    title: "IEEE 802.3bt DTE Power via MDI over 4-Pair Task Force"
    checked: 2026-11-24
    expect: ["power"]
  - url: https://www.ieee802.org/1/pages/802.1Q.html
    title: "IEEE 802.1Q Bridges and Bridged Networks (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["802.1q"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Szenario
Eine Zahnarztpraxis zieht in ein neues Gebäude mit 20 PCs, 6 IP-Telefonen, 4 Decken-WLAN-Access-Points, 3 Sicherheitskameras und einem Röntgen-Arbeitsplatz um. Der Inhaber hat ein Angebot erhalten, in dem „ein gemanagter PoE-Switch, eine Firewall, ein Patchfeld und ein Kabelmodem“ aufgeführt sind, und fragt Sie, was jedes Teil tut und ob sie wirklich alles davon brauchen. Sie müssen jedes Gerät verständlich erklären und bestätigen, ob das Konzept sinnvoll ist.
:::

## Was Sie wissen müssen

### Switches

Ein **Switch** verbindet Geräte im selben lokalen Netzwerk. Er lernt die **MAC-Adresse** jedes Geräts, indem er eingehende Frames ausliest, und sendet jeden Frame nur an den Port, an dem sich das Zielgerät befindet. Das macht ihn effizienter und vertraulicher als den alten **Hub**, der jedes Signal an alle Ports wiederholt hat. Switches arbeiten auf Schicht 2 (Sicherungsschicht) des OSI-Modells.

- **Ungemanagte Switches** funktionieren per Plug-and-Play ohne Konfiguration. Ausreichend für zu Hause oder einen einzelnen Schreibtisch.
- **Gemanagte Switches** bieten eine Web- oder Kommandozeilenoberfläche, **VLANs** (IEEE 802.1Q) zur Trennung von Datenverkehr, Port-Sicherheit, Überwachung (SNMP), Link Aggregation und Quality of Service für Sprache. Büros mit Telefonen und Kameras sollten gemanagte Switches verwenden.
- **Layer-3-Switches** können zusätzlich zwischen VLANs routen.

### Power over Ethernet

**PoE** überträgt Strom und Daten über dasselbe Ethernet-Kabel, sodass Access Points, Telefone und Kameras kein eigenes Netzteil benötigen. Zu den Standards gehören IEEE 802.3af (PoE), 802.3at (PoE+) und 802.3bt (höhere Leistung über alle vier Adernpaare). Der Switch besitzt ein gesamtes **PoE-Budget** in Watt; schließen Sie Geräte über dieses Budget hinaus an, bleiben einige ohne Strom. Wenn dem Switch PoE fehlt, kann ein **PoE-Injektor** ein einzelnes Gerät mit Strom versorgen.

### Router

Ein **Router** verbindet unterschiedliche Netzwerke und leitet Pakete anhand von IP-Adressen weiter (Schicht 3). In einem kleinen Büro verbindet der Router das interne Netzwerk mit dem Internetanbieter und führt meist **NAT** durch, sodass viele private Adressen sich eine öffentliche Adresse teilen. Heim-„Router“ vereinen Router, Switch, Access Point, Firewall und DHCP-Server in einem Gehäuse.

### Access Points

Ein **Wireless Access Point (AP)** verbindet WLAN-Clients mit dem kabelgebundenen Netzwerk. Business-APs werden an der Decke montiert, per PoE versorgt und häufig zentral über einen **Wireless-LAN-Controller** oder ein Cloud-Dashboard verwaltet, das Kanäle, Sendeleistung und Roaming steuert.

### Firewalls

Eine **Firewall** filtert Datenverkehr anhand von Regeln: Quelle, Ziel, Port, Protokoll sowie bei **Next-Generation Firewalls (NGFW)** zusätzlich Anwendung und Benutzer. Sie steht zwischen dem Internet und dem internen Netzwerk und kann auch interne Zonen trennen, etwa um Kameras vom Röntgen-Arbeitsplatz fernzuhalten. Viele Firewalls für kleine Büros übernehmen zugleich die Aufgaben von Router und VPN-Gateway.

### Weitere Hardware

- **Patchfeld (Patchpanel)**: ein passives Anschlussfeld, auf dem die Gebäudekabel aufgelegt sind. Kurze Patchkabel verbinden die Ports des Patchfelds mit den Switch-Ports, halten das Rack ordentlich und erleichtern Umzüge.
- **Modem / ONT**: Ein **Kabelmodem** wandelt das Koaxialsignal des Internetanbieters um; ein **DSL-Modem** nutzt Telefonleitungen; ein **Optical Network Terminal (ONT)** schließt Glasfaser ab. Alle übergeben Ethernet an den Router.
- **Netzwerkkarte (NIC)**: der Adapter in jedem Gerät, kabelgebunden oder drahtlos.
- **Software-Defined Networking (SDN)**: trennt die Steuerlogik von den Geräten, sodass ein zentraler Controller das Netzwerk konfiguriert.

### Vergleich

| Gerät | OSI-Schicht | Entscheidungsgrundlage | Hauptaufgabe |
|---|---|---|---|
| Hub (veraltet) | 1 | Keine | Wiederholt Signale an alle Ports |
| Switch | 2 | MAC-Adressen | Verbindet Geräte in einem LAN |
| Router | 3 | IP-Adressen | Verbindet Netzwerke |
| Access Point | 2 | MAC-Adressen | Verbindet WLAN mit Ethernet |
| Firewall | 3 bis 7 | Regeln für Adressen, Ports, Apps | Filtert Datenverkehr |
| Modem / ONT | 1 bis 2 | Anbietersignal | Stellt Verbindung zum Internetanbieter her |

### Verkabelung im Rack und Wahl der Ports

Die genannten Geräte treffen im Netzwerkschrank zusammen, und kleine Entscheidungen dort bestimmen, wie leicht sich das Netzwerk betreiben lässt. Beschriften Sie beide Enden jedes Kabels sowie jeden Patchfeld-Port mit derselben Kennung und pflegen Sie eine Portliste, aus der hervorgeht, welche Wanddose mit welchem Switch-Port und VLAN verbunden ist. Nutzen Sie kurze Patchkabel mit aussagekräftigen Farben, etwa Blau für Daten, Gelb für Telefonie und Rot für Uplinks. Uplinks zwischen Switch und Firewall sollten mit der höchsten von beiden unterstützten Geschwindigkeit laufen, bei Business-Geräten häufig 10 Gbps über SFP+-Module. Planen Sie freie Ports und PoE-Reserve für Wachstum ein. Schließen Sie Modem oder ONT, Firewall und Switch an eine USV an, damit ein kurzer Stromausfall Telefone und Kameras nicht lahmlegt. Sichern Sie schließlich nach jeder Änderung die Konfiguration jedes gemanagten Geräts. Fällt ein Switch aus, macht eine gesicherte Konfiguration aus einem Tag Nacharbeit einen Austausch in fünfzehn Minuten.

## So funktioniert es in der Praxis

Für die Zahnarztpraxis:

```text
Internet (Kabel) -> Kabelmodem -> Firewall/Router -> 48-Port gemanagter PoE-Switch -> Patchfeld -> Wanddosen
                                                        |-- VLAN 10 Mitarbeiter-PCs
                                                        |-- VLAN 20 Sprache (Telefone, PoE)
                                                        |-- VLAN 30 Kameras (PoE)
                                                        |-- VLAN 40 Gäste-WLAN (APs, PoE)
```

Prüfen Sie das PoE-Budget: 4 APs mit je etwa 15 W, 6 Telefone mit je etwa 5 W und 3 Kameras mit je etwa 10 W benötigen ungefähr 120 W. Wählen Sie einen Switch mit einem Budget darüber, inklusive Reserve für zukünftige Erweiterungen. Die Firewall routet zwischen VLANs und blockiert den Zugriff des Gäste-WLANs auf Mitarbeitersysteme.

Um auf einem Windows-PC Link-Status und Geschwindigkeit zu prüfen:

```text
PS> Get-NetAdapter | Select-Object Name, Status, LinkSpeed
Name      Status  LinkSpeed
Ethernet  Up      1 Gbps
```

### Angebot mit dem Grundriss abgleichen

Der Anbieter schlägt einen Switch mit 48 Ports und insgesamt 125 W PoE-Leistung vor. Jedes Gerät hat eine eigene Leitung. Für 20 PCs, 6 Telefone, 4 Access Points, 3 Kameras und den Röntgenarbeitsplatz brauchen Sie 34 Ports. Reservieren Sie einen weiteren Port für die Verbindung zur Firewall. Das Patchfeld kennzeichnet die Leitungsenden. Es erhöht die Zahl der Switch-Ports nicht.

:::predict Der Inhaber möchte einen fünften Access Point mit 15 W. Reichen die 13 freien Ports für die Freigabe aus?
Der Gesamtbedarf steigt auf etwa 135 W. Schon vor der Reserve für Spitzenlast fehlen 10 W. Ein freier Port löst nur die Frage des Anschlusses. Lassen Sie sich ein ausreichendes Leistungsbudget anbieten und die zulässige Leistung pro PoE-Port bestätigen.
:::

Ordnen Sie vor der Abnahme je eine Kamera- und Telefondose dem jeweiligen Switch-Port zu. Prüfen Sie die Stromversorgung und das vorgesehene VLAN beider Geräte. Halten Sie die gemessene Leistung neben dem Planwert fest, damit der nächste Techniker eine weitere Anfrage beurteilen kann.

:::warning Häufige Fehler
- **Einen ungemanagten Switch für Telefone und Kameras kaufen.** Ohne VLANs oder QoS leiden Sprachqualität und Sicherheit.
- **Das PoE-Budget ignorieren.** Geräte starten nicht oder booten zufällig neu, sobald das Budget überschritten wird.
- **Ein Modem mit einem Router verwechseln.** Ein Modem verbindet mit dem Internetanbieter; es stellt nicht die Funktionen des lokalen Netzwerks bereit.
- **Das Standard-Adminpasswort eines Consumer-Routers belassen.** Ändern Sie es und aktualisieren Sie die Firmware am ersten Tag.
- **Endgeräte direkt am Switch patchen.** Ohne Patchfeld werden Umzüge und Fehlersuche unübersichtlich.
:::

:::exam-lens Prüfungsschwerpunkt
- Ordnen Sie jedem Gerät seine Aufgabe zu: Switch, Router, AP, Firewall, Patchfeld, PoE-Switch oder PoE-Injektor, Modem, ONT, NIC.
- Entscheiden Sie für ein Szenario zwischen gemanagtem und ungemanagtem Switch.
- Erklären Sie PoE-Standards und das PoE-Budget.
- Wissen Sie, wo eine Firewall platziert wird und was eine NGFW zusätzlich leistet.
:::

## Zusammenfassung

- Switches verbinden Geräte anhand von MAC-Adressen; Router verbinden Netzwerke anhand von IP-Adressen.
- Gemanagte Switches ergänzen VLANs, QoS und Überwachung.
- PoE versorgt APs, Telefone und Kameras mit Strom; achten Sie auf das Budget.
- Firewalls filtern Datenverkehr; NGFWs erkennen Anwendungen und Benutzer.
- Patchfelder sowie Modems oder ONTs vervollständigen das Design für kleine Büros.
