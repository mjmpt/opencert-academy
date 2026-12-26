---
id: netp-l-2.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.2]
lang: de
title: "Switching-Technologien: VLANs, Trunks, Spanning Tree und Port-Einstellungen"
summary: "Wie Switches Frames weiterleiten, wie VLANs und 802.1Q-Trunks Datenverkehr trennen, wie Spanning Tree Schleifen verhindert und welche Port-Einstellungen (Geschwindigkeit, Duplex, MTU, Link Aggregation, PoE) in der Praxis wichtig sind."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/1/pages/802.1Q.html
    title: "IEEE 802.1Q Bridges and Bridged Networks (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["802.1q"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Reconfiguration of Spanning Tree (IEEE 802.1 WG)"
    checked: 2026-11-24
    expect: ["spanning tree"]
  - url: https://csrc.nist.gov/glossary/term/vlan
    title: "VLAN (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["virtual local area network"]
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Native-VLAN-Konflikt löst STP-Blockierung auf neuem Trunk aus
Das Netzwerkteam einer Schule erhält am Montagmorgen ein Ticket: "Gesamtes zweites Obergeschoss offline, Switch-LEDs blinken wie verrückt." Am Wochenende hat eine Lehrkraft einen kleinen Tisch-Switch in zwei Wanddosen gesteckt, um "mehr Geschwindigkeit zu bekommen". Gleichzeitig möchte die IT-Leitung Schüler-Laptops, Mitarbeiter-PCs und IP-Telefone trennen, damit kein Schüler den Dateiserver der Mitarbeitenden erreichen kann, doch pro Klassenraum gibt es nur ein einziges verlegtes Kabel. Beide Probleme betreffen Switching: eine Schleife, die Spanning Tree hätte stoppen müssen, sowie der Bedarf an VLANs und Trunks.
:::

## VLANs, 802.1Q-Trunks, STP, LACP und Port Security konfigurieren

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

```oca-lab
{
  "id": "netp-l-2-2-vlan-triage",
  "type": "branch",
  "title": "Defekten VLAN-Trunk zwischen zwei Switches prüfen",
  "prompt": "Hosts in VLAN 20 erreichen nach dem Umzug ihr Standard-Gateway über den Uplink-Trunk nicht.",
  "trademark": "Simuliertes Browser-Labor ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "start": "trunk",
  "nodes": {
    "trunk": {
      "prompt": "Logs melden Native-VLAN-Konflikt und fehlendes VLAN 20 auf dem Uplink. Was prüfen Sie zuerst?",
      "choices": [
        {
          "label": "Erlaubte VLAN-Listen und Native-VLAN-IDs an beiden Enden des 802.1Q-Trunks prüfen",
          "next": "stp",
          "verdict": "best",
          "outcome": "Abweichendes Native VLAN und fehlendes VLAN 20 werden erkannt",
          "explain": "Beide Trunk-Enden müssen beim Native VLAN und erlaubten VLANs übereinstimmen."
        },
        {
          "label": "Spanning Tree auf beiden Switches global abschalten",
          "verdict": "avoid",
          "outcome": "Layer-2-Schleifen können einen Broadcast-Sturm auslösen",
          "explain": "Deaktivieren Sie STP niemals zur Fehlersuche."
        }
      ]
    },
    "stp": {
      "prompt": "VLAN 20 ist beidseitig erlaubt und die Native VLANs stimmen. Was bestätigt die Funktion?",
      "choices": [
        {
          "label": "STP-Forwarding-Status und gelernte MAC-Adressen in VLAN 20 über den Trunk prüfen",
          "verdict": "best",
          "outcome": "Verkehr fließt schleifenfrei und Hosts erreichen das Gateway",
          "explain": "Bestätigtes STP und MAC-Learning beweisen saubere Trunk-Übertragung."
        },
        {
          "label": "Beide Trunk-Ports auf Access VLAN 1 umstellen",
          "verdict": "avoid",
          "outcome": "Die VLAN-Segmentierung bricht und andere VLANs fallen aus",
          "explain": "Multi-VLAN-Uplinks müssen 802.1Q-Trunks bleiben."
        }
      ]
    }
  }
}
```

## Switching-Schleifen und unbefugte Änderungen an Access-Ports verhindern

**Die Schleife beheben.** Der Tisch-Switch war mit zwei Wanddosen verbunden und erzeugte dadurch eine Schleife über den Etagen-Switch. Auf dem Etagen-Switch war Spanning Tree deaktiviert, „um den Start zu beschleunigen“. Das Team aktiviert RSTP auf allen Switches, legt den Core-Switch als Root fest und aktiviert PortFast sowie BPDU Guard an den Klassenraum-Ports:

```
spanning-tree mode rapid-pvst
spanning-tree vlan 10,20,30 root primary
interface range GigabitEthernet1/0/1 - 44
 spanning-tree portfast
 spanning-tree bpduguard enable
```

Wenn erneut jemand einen Switch anschließt, wechselt der Port in den Error-Disabled-Zustand, statt die gesamte Etage lahmzulegen.

**Datenverkehr mit VLANs trennen.** Der Plan: VLAN 10 für Mitarbeitende, VLAN 20 für Schüler, VLAN 30 für Sprache und VLAN 99 für die Verwaltung. Klassenraum-Ports werden als Access-Ports mit Voice VLAN eingerichtet, der Uplink wird zum Trunk:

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

Deaktivieren Sie ungenutzte Ports, legen Sie ein separates Native VLAN fest und aktivieren Sie BPDU Guard an Endgeräteports.

:::predict Warum blockiert Spanning Tree Protocol (STP) redundante Switch-Links?
Redundante Layer-2-Links erzeugen ohne STP Broadcast-Stürme und MAC-Flapping; STP wählt eine Root Bridge und blockiert Schleifenports.
:::

:::warning Ungenutzte Access-Ports nicht in produktiven VLANs aktiv lassen
- **Spanning Tree deaktivieren.** Es wirkt harmlos, bis jemand eine Schleife steckt. Lassen Sie RSTP aktiv und schützen Sie Edge-Ports mit BPDU Guard.
- **Abweichendes Native VLAN.** Frames landen im falschen VLAN und Switches protokollieren Fehler. Gleichen Sie das Native VLAN auf beiden Seiten ab.
- **Alle VLANs auf jedem Trunk erlauben.** Broadcasts und Risiken verbreiten sich weiter als nötig. Beschränken Sie Trunks auf die tatsächlich genutzten VLANs.
- **Erwarten, dass VLANs allein Datenverkehr zwischen Subnetzen stoppen.** Ein Layer-3-Switch routet standardmäßig zwischen SVIs. Ergänzen Sie Zugriffslisten, um Unerwünschtes zu blockieren.
- **Geschwindigkeit und Duplex nur auf einer Seite fest einstellen.** Die Gegenseite fällt möglicherweise auf Halbduplex zurück. Nutzen Sie Auto-Negotiation auf beiden Seiten oder stellen Sie beide fest ein.
- **Das PoE-Budget überschreiten.** Prüfen Sie die Gesamtleistung des Switches und die Leistungsklasse jedes Geräts, bevor Sie Kameras und Access Points anschließen.
:::

:::exam-lens VLAN-Tagging, Trunk-Pruning, STP-Rollen und LACP diagnostizieren
- Erklären von MAC-Lernen, Flooding, Broadcast-Domänen und Kollisionsdomänen.
- Konfigurieren von Access Ports, Trunks, Native VLAN, Voice VLANs und 802.1Q-Tagging in einem Szenario.
- Erklären von Spanning-Tree-Rollen, Port-Zuständen, RSTP und Schutzfunktionen wie BPDU Guard.
- Auswählen von Port-Einstellungen: Geschwindigkeit, Duplex, MTU, Link Aggregation, PoE und Port Security.

Wichtige Punkte:

- Switches lernen MAC-Adressen und fluten unbekannte sowie Broadcast-Frames innerhalb eines VLANs.
- VLANs trennen Broadcast-Domänen; Trunks übertragen mehrere VLANs mit 802.1Q-Tags.
- Spanning Tree blockiert redundante Pfade, um Schleifen zu verhindern; RSTP konvergiert schnell.
- Edge-Port-Funktionen (PortFast, BPDU Guard) schützen Access Ports.
- Einstellungen für Geschwindigkeit, Duplex, MTU, Link Aggregation und PoE müssen zum angeschlossenen Gerät passen.
:::
