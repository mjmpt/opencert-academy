---
id: netp-l-2.2
exam: netplus
lang: de
title: "Switching-Technologien: VLANs, Trunks, Spanning Tree und Port-Einstellungen"
summary: "Wie Switches Frames weiterleiten, wie VLANs und 802.1Q-Trunks Datenverkehr trennen, wie Spanning Tree Schleifen verhindert und welche Port-Einstellungen (Geschwindigkeit, Duplex, MTU, Link Aggregation, PoE) in der Praxis wichtig sind."
---

## Szenario

Das Netzwerkteam einer Schule erhält am Montagmorgen ein Ticket: "Gesamtes zweites Obergeschoss offline, Switch-LEDs blinken wie verrückt." Am Wochenende hat eine Lehrkraft einen kleinen Tisch-Switch in zwei Wanddosen gesteckt, um "mehr Geschwindigkeit zu bekommen". Gleichzeitig möchte die IT-Leitung Schüler-Laptops, Mitarbeiter-PCs und IP-Telefone trennen, damit kein Schüler den Dateiserver der Mitarbeitenden erreichen kann, doch pro Klassenraum gibt es nur ein einziges verlegtes Kabel. Beide Probleme betreffen Switching: eine Schleife, die Spanning Tree hätte stoppen müssen, sowie der Bedarf an VLANs und Trunks.

## Was Sie wissen müssen

### Wie ein Switch Frames weiterleitet

Ein Layer-2-Switch lernt, welche **MAC-Adresse** hinter welchem Port liegt, indem er die Quelladresse jedes Frames liest und in seiner **MAC-Adresstabelle** (auch CAM-Tabelle genannt) speichert. Trifft ein Frame für ein bekanntes Ziel ein, sendet der Switch ihn ausschließlich über diesen Port hinaus. Frames für unbekannte Ziele sowie **Broadcasts** wie ARP-Anfragen werden über jeden Port im selben VLAN **geflutet**. Einträge verfallen nach einigen Minuten ohne Aktivität. Ein Switch-Port bildet seine eigene **Kollisionsdomäne**; alle Ports in einem VLAN bilden eine gemeinsame **Broadcast-Domäne**.

### VLANs

Ein **Virtual LAN** unterteilt einen physischen Switch (oder eine Gruppe von Switches) in getrennte Broadcast-Domänen. Geräte in VLAN 10 können auf Layer 2 nicht mit Geräten in VLAN 20 kommunizieren; Datenverkehr zwischen ihnen muss über einen Router oder einen Layer-3-Switch laufen, wo er gefiltert werden kann. Übliche Designs weisen Sprache, Daten, Gästen, Management und Druckern jeweils eigene VLANs zu. Ein **Switched Virtual Interface (SVI)** ist eine virtuelle Schnittstelle auf einem Layer-3-Switch, die als Standard-Gateway für ein VLAN dient.

### Access Ports, Trunks und 802.1Q

- Ein **Access Port** gehört zu genau einem VLAN und transportiert ungetaggte Frames. Hier werden Endgeräte angeschlossen.
- Ein **Trunk Port** transportiert mehrere VLANs zwischen Switches oder zu einem Router, einem Access Point oder einem Hypervisor. **IEEE 802.1Q** fügt jedem Frame auf dem Trunk ein 4-Byte-Tag mit einer 12-Bit-VLAN-ID (1 bis 4094 nutzbar) hinzu.
- Das **Native VLAN** ist das eine VLAN, dessen Frames den Trunk ungetaggt passieren. Beide Seiten müssen darüber übereinstimmen. Das Ändern von VLAN 1 auf ein ungenutztes VLAN und das Taggen aller übrigen ist eine übliche Härtungsmaßnahme.
- **Voice VLAN**: Viele Switches erlauben es einem Access Port, ungetaggte Daten für den PC und getaggte Sprache für ein IP-Telefon zu übertragen, sodass ein Kabel beide versorgt.

### Spanning Tree

Redundante Verbindungen zwischen Switches erzeugen **Schleifen**. Ethernet-Frames besitzen kein Hop-Limit, sodass ein Broadcast endlos kreist, MAC-Tabellen flattern und das Netz zusammenbricht (ein **Broadcast-Sturm**). Das **Spanning Tree Protocol (STP, IEEE 802.1D)** verhindert dies: Switches wählen eine **Root Bridge** (niedrigste Bridge ID), jeder Switch wählt seinen besten Pfad zur Root (**Root Port**), jedes Segment erhält einen **Designated Port**, und die übrigen Ports werden **blockiert** (Blocked). Fällt eine aktive Verbindung aus, übernimmt ein blockierter Port. **Rapid Spanning Tree (RSTP, 802.1w)** konvergiert in Sekunden statt in 30 bis 50 Sekunden; **MSTP (802.1s)** betreibt getrennte Bäume für Gruppen von VLANs. Edge-Ports zu Endgeräten werden als **PortFast** oder Edge Ports konfiguriert, damit sie sofort aktiv werden, und **BPDU Guard** schaltet einen Port ab, sobald dort ein Switch auftaucht.

### Port-Einstellungen, die Probleme verursachen

| Einstellung | Was sie steuert | Typisches Problem |
|---|---|---|
| Geschwindigkeit und Duplex | 10/100/1000 Mbit/s und mehr, Halb- oder Vollduplex | Ein Duplex-Mismatch verursacht späte Kollisionen und langsame Übertragungen |
| MTU und Jumbo Frames | Maximale Frame-Nutzlast (1500 Bytes Standard, ca. 9000 für Jumbo) | Unterschiedliche MTU verwirft große Pakete, häufig in Speicher-Netzen |
| Link Aggregation (LACP, IEEE 802.1AX) | Bündelt mehrere Links zu einem logischen Link | Eine Seite gebündelt und die andere nicht führt zu Schleifen oder Paketverlusten |
| Power over Ethernet (802.3af, at, bt) | Stromversorgung für Telefone, APs, Kameras | Leistungsbudget überschritten, Geräte starten neu |
| Port Security | Begrenzt MAC-Adressen pro Port | Legitimes Gerät wird nach Wechsel einer Laptop-Dockingstation blockiert |

## So funktioniert es in der Praxis

**Behebung der Schleife.** Der Tisch-Switch verband zwei Wanddosen miteinander, was eine Schleife über den Etagen-Switch erzeugte. Auf dem Etagen-Switch war Spanning Tree deaktiviert worden, "um beim Booten Zeit zu sparen". Das Team aktiviert RSTP auf allen Switches, legt den Core-Switch als Root fest und schaltet PortFast sowie BPDU Guard auf den Klassenraum-Ports ein:

```
spanning-tree mode rapid-pvst
spanning-tree vlan 10,20,30 root primary
interface range GigabitEthernet1/0/1 - 44
 spanning-tree portfast
 spanning-tree bpduguard enable
```

Steckt künftig jemand wieder einen Switch an, geht der Port in den Zustand error-disabled, statt die Etage lahmzulegen.

**Trennung des Datenverkehrs mit VLANs.** Der Plan: VLAN 10 Mitarbeitende, VLAN 20 Schüler, VLAN 30 Sprache, VLAN 99 Management. Klassenraum-Ports werden zu Access Ports mit Voice VLAN; der Uplink wird zum Trunk:

```
vlan 10
 name STAFF
vlan 20
 name STUDENTS
vlan 30
 name VOICE
interface GigabitEthernet1/0/5
 switchport mode access
 switchport access vlan 20
 switchport voice vlan 30
interface GigabitEthernet1/0/48
 switchport mode trunk
 switchport trunk allowed vlan 10,20,30,99
 switchport trunk native vlan 999
```

Der Core-Layer-3-Switch besitzt SVIs für jedes VLAN und eine Zugriffsliste (ACL), die VLAN 20 den Zugriff auf das Subnetz des Mitarbeiter-Dateiservers verwehrt. Das Team prüft mit `show vlan brief`, `show interfaces trunk` und `show spanning-tree` und testet anschließend von einem Schüler-Laptop aus, dass der Dateiserver nicht mehr antwortet.

## Häufige Fehler

- **Spanning Tree deaktivieren.** Es wirkt harmlos, bis jemand eine Schleife steckt. Lassen Sie RSTP aktiv und schützen Sie Edge-Ports mit BPDU Guard.
- **Abweichendes Native VLAN.** Frames landen im falschen VLAN und Switches protokollieren Fehler. Gleichen Sie das Native VLAN auf beiden Seiten ab.
- **Alle VLANs auf jedem Trunk erlauben.** Broadcasts und Risiken verbreiten sich weiter als nötig. Beschränken Sie Trunks auf die tatsächlich genutzten VLANs.
- **Erwarten, dass VLANs allein Datenverkehr zwischen Subnetzen stoppen.** Ein Layer-3-Switch routet standardmäßig zwischen SVIs. Ergänzen Sie Zugriffslisten, um Unerwünschtes zu blockieren.
- **Geschwindigkeit und Duplex nur auf einer Seite fest einstellen.** Die Gegenseite fällt möglicherweise auf Halbduplex zurück. Nutzen Sie Auto-Negotiation auf beiden Seiten oder stellen Sie beide fest ein.
- **Das PoE-Budget überschreiten.** Prüfen Sie die Gesamtleistung des Switches und die Leistungsklasse jedes Geräts, bevor Sie Kameras und Access Points anschließen.

## Prüfungsschwerpunkt

- Erklären von MAC-Lernen, Flooding, Broadcast-Domänen und Kollisionsdomänen.
- Konfigurieren von Access Ports, Trunks, Native VLAN, Voice VLANs und 802.1Q-Tagging in einem Szenario.
- Erklären von Spanning-Tree-Rollen, Port-Zuständen, RSTP und Schutzfunktionen wie BPDU Guard.
- Auswählen von Port-Einstellungen: Geschwindigkeit, Duplex, MTU, Link Aggregation, PoE und Port Security.

## Zusammenfassung

- Switches lernen MAC-Adressen und fluten unbekannte sowie Broadcast-Frames innerhalb eines VLANs.
- VLANs trennen Broadcast-Domänen; Trunks übertragen mehrere VLANs mit 802.1Q-Tags.
- Spanning Tree blockiert redundante Pfade, um Schleifen zu verhindern; RSTP konvergiert schnell.
- Edge-Port-Funktionen (PortFast, BPDU Guard) schützen Access Ports.
- Einstellungen für Geschwindigkeit, Duplex, MTU, Link Aggregation und PoE müssen zum angeschlossenen Gerät passen.
