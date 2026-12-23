---
id: netp-l-1.6
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.6]
lang: de
title: "Netzwerktopologien, Architekturen und Netzwerktypen"
summary: "Physische und logische Topologien, Three-Tier- und Spine-Leaf-Designs, Verkehrsflüsse sowie die gängigen Netzwerktypen von PAN bis WAN."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Spanning Tree (IEEE)"
    checked: 2026-11-23
    expect: ["spanning"]
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["software"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Core-Switch-Ausfall trennt drei Gebäude in einer alten Stern-Topologie
Ein Unternehmen ist aus seinem einzelnen Verteiler-Switch herausgewachsen. Es verfügt nun über drei Stockwerke, ein Rechenzentrum mit 40 Servern und zwei Außenstellen. Der CIO wünscht ein Design, das den Ausfall eines beliebigen einzelnen Switches übersteht, Kapazität ohne Umbau des Grundkonzepts erweitert und den Ost-West-Verkehr zwischen Servern schnell hält. Der Netzwerkingenieur wägt ein hierarchisches Campus-Design für Benutzer gegen eine Spine-Leaf-Fabric für Server ab und muss den physischen sowie logischen Aufbau für die Geschäftsführung verständlich erklären.
:::

## Stern, Mesh, Ring, Bus, Spine-Leaf und WAN-Topologien vergleichen

### Physische und logische Topologie

Die **physische Topologie** beschreibt, wie Geräte verkabelt sind. Die **logische Topologie** beschreibt, wie Daten fließen. Ein sternförmig verkabeltes Netzwerk mit einem Hub ist physisch ein Stern, logisch aber ein Bus, weil jeder Frame jeden Port erreicht. Modernes Switched Ethernet ist sowohl physisch als auch logisch ein Stern.

| Topologie | Beschreibung | Stärke | Schwäche |
|---|---|---|---|
| Stern (Star) | Jedes Gerät verbindet sich mit einem zentralen Switch | Leicht zu verwalten, ein Ausfall betrifft ein Gerät | Das Zentrum ist ein Single Point of Failure |
| Bus | Ein gemeinsam genutztes Kabel | Günstig, veraltet | Ein Kabelbruch legt alles lahm, Kollisionen |
| Ring | Jedes Gerät verbindet sich mit zwei Nachbarn | Vorhersagbarer Zugriff (Token Ring, FDDI, SONET) | Ein Bruch kann Knoten isolieren, sofern kein Doppelring vorliegt |
| Vermascht (Full Mesh) | Jeder Knoten verbindet sich mit jedem anderen | Hochgradig redundant | Kosten und Kabelanzahl wachsen gemäß n(n-1)/2 |
| Teilvermascht (Partial Mesh) | Einige Verbindungen sind redundant | Ausgewogenheit von Kosten und Ausfallsicherheit | Höherer Planungsaufwand |
| Hub-and-Spoke | Außenstellen verbinden sich mit einem zentralen Standort | Einfaches WAN, zentrale Kontrolle | Verkehr zwischen Außenstellen läuft über den Hub, Hub ist Engpass |
| Punkt-zu-Punkt (Point-to-Point) | Zwei Geräte direkt verbunden | Einfach | Nicht skalierbar |

Ein Vollmaschennetz (Full Mesh) aus 5 Standorten benötigt 5 x 4 / 2 = 10 Verbindungen, und 10 Standorte benötigen 45.

### Dreistufiges hierarchisches Design (Three-Tier)

Campus-Netzwerke nutzen traditionell drei Schichten.

- **Access**: bindet Endgeräte an und stellt PoE, VLANs sowie Port Security bereit.
- **Distribution**: fasst Access-Switches zusammen, setzt Richtlinien durch, routet zwischen VLANs und verbindet zum Core.
- **Core**: Hochgeschwindigkeits-Backbone ohne Richtlinien, schnell und redundant.

Ein **Collapsed Core** (zweistufig) führt Distribution und Core für kleine und mittlere Standorte zusammen, was in der Praxis weit verbreitet ist. Jeder Access-Switch verbindet sich mit zwei Distribution-Switches, um Single Points of Failure auszuschließen.

### Spine-Leaf-Architektur

Rechenzentren bevorzugen eine zweistufige Fabric. Jeder **Leaf-Switch** verbindet sich mit jedem **Spine-Switch**, und Server werden an die Leaf-Switches angeschlossen.

```
        [Spine1]   [Spine2]
        /  |   \  /   |   \
   [Leaf1] [Leaf2] [Leaf3] [Leaf4]
     servers  servers servers servers
```

Jeder Server erreicht jeden anderen in derselben Anzahl von Hops (Leaf, Spine, Leaf). Die Architektur skaliert, indem Sie Spines für mehr Bandbreite und Leafs für mehr Ports hinzufügen, und nutzt Equal-Cost Multipath (ECMP) Routing über alle Spines hinweg. Overlays wie VXLAN (RFC 7348) spannen Layer-2-Segmente über dieses geroutete Underlay.

### Verkehrsflüsse

- **Nord-Süd-Verkehr (North-South)** bewegt sich zwischen Clients und dem Rechenzentrum oder dem Internet (in den Standort hinein oder aus ihm heraus).
- **Ost-West-Verkehr (East-West)** bewegt sich zwischen Servern innerhalb des Rechenzentrums. Virtualisierung und Microservices haben ihn stark anwachsen lassen, weshalb Spine-Leaf (mit gleich langen Pfaden) das dreistufige Modell im Rechenzentrum abgelöst hat.

### Netzwerktypen nach Ausdehnung

| Typ | Reichweite | Beispiel |
|---|---|---|
| PAN | Geräte einer Person | Bluetooth-Headset |
| LAN | Ein Gebäude oder Campus | Büro-Ethernet und WLAN |
| WLAN | Drahtloses LAN | Büro-WLAN |
| CAN | Campus | Universitätsgebäude |
| MAN | Eine Stadt | Städtischer Glasfaserring |
| WAN | Über Städte und Länder hinweg | MPLS, Internet-VPN, SD-WAN |
| SAN | Speichernetzwerk | Fibre Channel oder iSCSI |
| SD-WAN | Softwaregesteuertes WAN-Overlay | Filialanbindungen über Breitband und MPLS |

Weitere Kategorien, die Sie kennen sollten: **SD-WAN** wählt Pfade pro Anwendung über mehrere Leitungen aus, **SASE** kombiniert SD-WAN mit Cloud-Sicherheit, und **MPLS** ist ein Providerdienst, der anhand von Labels über garantierte Pfade weiterleitet. Ein **VPN-Overlay** läuft über das Internet. **Data Center Interconnect (DCI)** verbindet Rechenzentren miteinander.

### Redundanz und Schleifen (Loops)

Redundante Verbindungen in einem Layer-2-Netzwerk erzeugen Schleifen. Spanning Tree (IEEE 802.1D, schnelle Variante Rapid Spanning Tree 802.1w) blockiert bestimmte Ports, um einen schleifenfreien Baum zu erhalten, und gibt sie bei einem Ausfall frei. Geroutete Designs vermeiden Schleifen durch das Routingprotokoll und die TTL.

## Architekturen ohne Single Point of Failure wählen

Für die Anforderung des CIO wählt der Ingenieur:

1. **Campus (Benutzer):** Jedes Stockwerk erhält zwei Access-Switches in einem Stack. Jeder Stack besitzt jeweils einen Uplink zu zwei Distribution-Switches (ein Collapsed Core). Layer 3 liegt auf dem Distribution-Paar mit einem First-Hop-Redundanzprotokoll.
2. **Rechenzentrum (Server):** Zwei Spines und vier Leafs. Jeder Leaf hat zwei Uplinks (einen pro Spine) mit 40 Gbit/s. Server sind über Link Aggregation redundant an zwei Leafs angebunden.
3. **Außenstellen:** Ein Hub-and-Spoke-SD-WAN zur Zentrale mit zwei Internetleitungen je Standort und einem Pfad in die Cloud.

Der Spanning-Tree-Status zeigt, welcher Uplink an einem Campus-Access-Switch im Leerlauf wartet:

```
Switch# show spanning-tree vlan 10
Interface   Role  Sts   Cost  Prio.Nbr Type
Gi1/0/49    Root  FWD   4     128.49   P2p
Gi1/0/50    Altn  BLK   4     128.50   P2p
```

`Gi1/0/50` ist blockiert (Alternate Port), sodass die Schleife verhindert wird, die zweite Leitung aber ungenutzt bleibt, bis die erste ausfällt. In der Spine-Leaf-Fabric tragen beide Uplinks gleichzeitig Verkehr, was ein wesentlicher Vorteil von Routing gegenüber Bridging ist.

Kapazitätsrechnung für die Fabric: Bei vier Leafs mit jeweils zwei 40-Gbit/s-Uplinks besitzt ein Leaf 80 Gbit/s Uplink-Kapazität. Hat ein Leaf 24 Server mit je 10 Gbit/s (240 Gbit/s), beträgt das Überbuchungsverhältnis (Oversubscription Ratio) 240:80 = 3:1. Ein Verhältnis von 3:1 ist für allgemeine Workloads vertretbar, während Speicher-Fabrics oft 1:1 anstreben.

### Das passende Design wählen

| Situation | Verwenden Sie |
|---|---|
| Kleines Büro, ein Switch | Stern |
| Campus mit vielen Stockwerken | Three-Tier oder Collapsed Core |
| Rechenzentrum, starker Server-zu-Server-Verkehr | Spine-Leaf |
| Viele Filialen, zentrale Dienste | Hub-and-Spoke oder SD-WAN |
| Maximale Ausfallsicherheit zwischen wenigen kritischen Standorten | Full oder Partial Mesh |

Ergänzen Sie Topologiediagramme um explizite Failover-Pfade, Bandbreiten und getrennte Stromkreise.

:::predict Warum bevorzugen moderne Rechenzentren Spine-Leaf statt klassischer Drei-Schichten-Bäume?
Spine-Leaf hält Ost-West-Latenz planbar (höchstens zwei Hops zwischen Leaves) und skaliert horizontal durch weitere Spine-Switches.
:::

:::warning Ost-West-Verkehr in virtualisierten Clustern nicht übersehen
- **Physische und logische Topologie verwechseln.** Ein Hub macht einen physischen Stern logisch zu einem Bus.
- **Einen Single Point of Failure stehen lassen.** Ein einzelner Distribution-Switch oder eine einzelne WAN-Leitung macht die Redundanz an anderer Stelle zunichte.
- **Layer-2-Schleifen ohne Spanning Tree zulassen.** Ein Broadcast-Sturm kann das Netzwerk innerhalb von Sekunden lahmlegen.
- **Überbuchung (Oversubscription) ignorieren.** Zu viele Access-Ports pro Uplink führen zu Engpässen.
- **Three-Tier im Rechenzentrum einsetzen.** Server-zu-Server-Verkehr über den Core erzeugt ungleichmäßige Verzögerungen.
- **Ein Vollmaschennetz für große Netzwerke planen.** Die Anzahl der Verbindungen steigt quadratisch mit der Anzahl der Knoten.
:::

:::exam-lens Physische und logische Topologien nach Ausfallsicherheit auswählen
- Erkennen Sie Topologien und ihr Ausfallverhalten anhand eines Diagramms oder einer Beschreibung.
- Beschreiben Sie die Rollen von Access, Distribution und Core sowie einen Collapsed Core.
- Erklären Sie Spine-Leaf und warum sich diese Architektur für Ost-West-Verkehr eignet.
- Unterscheiden Sie LAN, WAN, MAN, PAN, SAN und WLAN und erkennen Sie SD-WAN sowie MPLS.
- Berechnen Sie die Anzahl der Verbindungen in einem Vollmaschennetz.

Wichtige Punkte:

- Sterntopologien dominieren kabelgebundene LANs, und Vermaschung erhöht die Ausfallsicherheit bei höheren Kosten.
- Three-Tier-Designs bedienen Campus-Umgebungen, während Spine-Leaf Rechenzentren abdeckt.
- Ost-West-Verkehr bevorzugt gleich lange Pfade, und Nord-Süd-Verkehr überquert den Netzwerkrand.
- Spanning Tree blockiert redundante Layer-2-Pfade, während Routing alle Pfade nutzt.
- Netzwerktypen werden nach ihrer räumlichen Ausdehnung benannt, von PAN bis WAN.
:::
