---
id: netp-l-2.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: de
title: "Routing-Technologien: statisches Routing, dynamisches Routing und Protokolltypen"
summary: "Wie Router eine Routing-Tabelle aufbauen und nutzen und wie sich statische Routen, RIP, OSPF, EIGRP und BGP unterscheiden."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["link-state"]
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-11-23
    expect: ["autonomous system"]
  - url: https://www.rfc-editor.org/rfc/rfc2453
    title: "RFC 2453, RIP Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["distance vector"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ausfall einer statischen Default-Route stoppt Backup-ISP-Verkehr
Ein Unternehmen hat eine Zentrale und drei Zweigstellen. Jeder Zweigstellen-Router besitzt eine Standardroute zur Zentrale, und der Router der Zentrale hat eine statische Route zu jedem Zweigstellen-LAN. Nun fügt das Unternehmen eine vierte Zweigstelle und eine zweite WAN-Verbindung hinzu. Nachdem die neue Leitung in Betrieb ist, nimmt der Datenverkehr zu Zweigstelle 2 einen Umweg über Zweigstelle 3, und ein Mitarbeitender meldet langsamen Dateizugriff. Die statischen Routen können mit der Topologie nicht mehr Schritt halten. Die Netzwerktechnik muss zwischen weiteren statischen Routen und einem dynamischen Routing-Protokoll entscheiden und anschließend das passende Protokoll wählen.
:::

## Statisches Routing, Distance-Vector, Link-State und Path-Vector vergleichen

### Wie ein Router entscheidet

Ein Router leitet jedes Paket weiter, indem er das Ziel in seiner **Routing-Tabelle** nachschlägt. Die Tabelle wird aus drei Quellen aufgebaut: direkt verbundene Netze, statische Routen und dynamisch gelernte Routen. Für jedes Ziel wählt der Router den **Longest Prefix Match** (die spezifischste Route). Passt nichts, verwendet er die **Standardroute** `0.0.0.0/0` oder verwirft das Paket und sendet ICMP "Destination Unreachable".

Ein Routing-Tabelleneintrag enthält das Präfix, den Next Hop (oder die Ausgangsschnittstelle), die Metrik und die Quelle (Administrative Distance).

### Statisches Routing

Eine Administratorin oder ein Administrator trägt jede Route manuell ein.

- **Vorteile**: einfach, vorhersagbar, kein Protokoll-Overhead, sicher.
- **Nachteile**: passt sich bei Ausfällen nicht an, schwer zu pflegen bei Wachstum, fehleranfällig.
- **Einsatz**: Stub-Netze mit einem einzigen Ausgang, eine Standardroute zu einem ISP, eine Backup-Route (**Floating Static Route**) mit höherer Administrative Distance, die nur aktiv wird, wenn die primäre Route verschwindet.

### Dynamisches Routing

Router tauschen Informationen aus und berechnen Pfade automatisch. Protokolle unterscheiden sich darin, wie sie lernen und was sie messen.

| Protokoll | Typ | Bereich | Metrik | Hinweise |
|---|---|---|---|---|
| RIP v2 | Distance Vector | IGP | Hop Count (max. 15) | Langsame Konvergenz, kleine Netze, UDP 520 |
| OSPF | Link State | IGP | Cost (basierend auf Bandbreite) | Offener Standard, Areas, schnelle Konvergenz, IP-Protokoll 89 |
| EIGRP | Advanced Distance Vector | IGP | Zusammengesetzt aus Bandbreite und Verzögerung | Ursprünglich Cisco, heute dokumentiert |
| IS-IS | Link State | IGP | Metrik | Eingesetzt in großen Provider-Netzen |
| BGP | Path Vector | EGP | Pfadattribute und Richtlinien | Internet-Routing zwischen autonomen Systemen, TCP 179 |

- Ein **Interior Gateway Protocol (IGP)** läuft innerhalb des autonomen Systems einer Organisation. Ein **Exterior Gateway Protocol (EGP)**, in der Praxis BGP, verbindet autonome Systeme miteinander.
- **Distance-Vector-Protokolle** lernen Routen aus den Tabellen ihrer Nachbarn und kennen nur Entfernung und Richtung. **Link-State-Protokolle** (OSPF) fluten die Topologie, sodass jeder Router eine vollständige Karte erstellt und den Shortest-Path-First-Algorithmus ausführt (RFC 2328). **Path Vector** (BGP, RFC 4271) führt die Liste der autonomen Systeme mit, die eine Route durchlaufen hat, was Schleifen verhindert und Richtlinien ermöglicht.
- **Konvergenz** ist die Zeit, bis sich alle Router nach einer Änderung wieder einig sind. Link-State-Protokolle und optimiertes BGP konvergieren schneller als klassisches RIP.

### Administrative Distance

Wenn zwei Protokolle eine Route zum selben Präfix anbieten, gewinnt die niedrigere Administrative Distance (AD). Dies sind typische Standardwerte auf gängigen Plattformen:

| Quelle | AD |
|---|---|
| Connected | 0 |
| Static | 1 |
| eBGP | 20 |
| EIGRP | 90 |
| OSPF | 110 |
| IS-IS | 115 |
| RIP | 120 |
| iBGP | 200 |

Werte variieren je nach Hersteller, die Reihenfolge ist jedoch prüfungsrelevant.

### Metrik gegenüber Distance

Die AD wählt zwischen **Quellen**. Die Metrik wählt zwischen **Pfaden** innerhalb eines Protokolls. Bei gleicher Metrik können Router den Verkehr über **Equal-Cost Multipath (ECMP)**-Routen verteilen.

### OSPF-Grundlagen

OSPF-Router bilden auf einer Verbindung Nachbarschaften mithilfe von Hello-Paketen (Multicast `224.0.0.5`) und tauschen anschließend Link-State Advertisements aus. Große Netze werden in **Areas** um eine **Backbone Area 0** aufgeteilt. Auf Multi-Access-Segmenten werden ein Designated Router und ein Backup gewählt, um das Fluten zu reduzieren.

### BGP-Grundlagen

BGP baut Peerings über TCP-Port 179 auf. **eBGP** verbindet unterschiedliche autonome Systeme, **iBGP** arbeitet innerhalb eines Systems. Richtlinien nutzen Attribute wie AS-Pfadlänge und Local Preference. Kleinere Unternehmen setzen BGP vor allem ein, um sich an zwei ISPs (Multihoming) oder an einen Cloud-Anbieter anzubinden.

```oca-walkthrough
{
  "id": "netp-l-2-1-route-selection",
  "mode": "flow",
  "platform": "IPv4-Forwarding-Engine",
  "title": "Wie ein Router den besten Pfad auswählt",
  "caption": "Präfixlänge schlägt immer administrative Distanz, diese schlägt die Protokollmetrik.",
  "trademark": "Beispielhafte Darstellung ausgerichtet an den Themen des CompTIA Network+ (N10-009) Prüfungsplans. CompTIA und Network+ sind eingetragene Marken von CompTIA, Inc. OpenCert Academy ist nicht mit CompTIA verbunden.",
  "nodes": [
    {
      "id": "lpm",
      "label": "1. Longest Prefix Match",
      "sub": "/24 schlägt /16"
    },
    {
      "id": "ad",
      "label": "2. Admin Distance (AD)",
      "sub": "Niedriger Wert gewinnt"
    },
    {
      "id": "metric",
      "label": "3. Protokollmetrik",
      "sub": "Kosten / Hops"
    },
    {
      "id": "fwd",
      "label": "4. Paket weiterleiten",
      "sub": "Next-Hop-Ausgang"
    }
  ],
  "steps": [
    {
      "label": "1. Zuerst Präfixlänge vergleichen",
      "note": "Eine /24-Route schlägt für passende Ziele immer eine /16-Route.",
      "activeNodes": [
        "lpm"
      ]
    },
    {
      "label": "2. Gleichstand per AD auflösen",
      "note": "Bei gleichem Präfix schlägt Static (AD 1) OSPF (AD 110) und RIP (AD 120).",
      "activeNodes": [
        "ad"
      ]
    },
    {
      "label": "3. Im selben Protokoll Metrik prüfen",
      "note": "Innerhalb eines Protokolls gewinnt die niedrigste Metrik.",
      "activeNodes": [
        "metric"
      ]
    },
    {
      "label": "4. Eintragen und weiterleiten",
      "note": "Die beste Route wird in die FIB übernommen und leitet Pakete weiter.",
      "activeNodes": [
        "fwd"
      ]
    }
  ]
}
```

## Routenauswahl mit Longest Prefix Match und AD nachvollziehen

Für das Unternehmen prüft die Netzwerktechnik vor der Entscheidung die Routing-Tabelle:

```
R-HQ# show ip route
S    10.2.0.0/24 [1/0] via 192.0.2.2
S    10.3.0.0/24 [1/0] via 192.0.2.6
C    10.1.0.0/24 is directly connected, GigabitEthernet0/1
S*   0.0.0.0/0 [1/0] via 198.51.100.1
```

Bei einer neuen Verbindung wären auf jedem Router mehrere weitere statische Routen nötig. Zusätzlich bräuchte es einen Plan, um sie bei einem Ausfall der Verbindung zu entfernen. Stattdessen wird OSPF auf allen fünf Routern aktiviert:

```
router ospf 1
 router-id 1.1.1.1
 network 10.1.0.0 0.0.0.255 area 0
 network 192.0.2.0 0.0.0.255 area 0
 passive-interface GigabitEthernet0/1
```

`passive-interface` unterbindet Hello-Pakete im Benutzer-LAN, kündigt das Netz aber weiterhin an. Nach der Konvergenz zeigt die Tabelle die gelernten Routen:

```
O    10.2.0.0/24 [110/20] via 192.0.2.2, 00:02:14, GigabitEthernet0/0
O    10.3.0.0/24 [110/30] via 192.0.2.6, 00:02:14, GigabitEthernet0/2
```

`O` kennzeichnet OSPF-Routen, `110` ist die Administrative Distance und `20` die Metrik. Die Netzwerktechnik korrigiert den langsameren Pfad, indem sie die Schnittstellenkosten so festlegt, dass die direkte Verbindung insgesamt niedrigere Kosten hat. Auf Linux-Hosts und -Servern lässt sich dieselbe Logik prüfen:

```
$ ip route
default via 10.1.0.1 dev eth0
10.1.0.0/24 dev eth0 proto kernel scope link src 10.1.0.25
$ ip route get 10.3.0.15
10.3.0.15 via 10.1.0.1 dev eth0 src 10.1.0.25
```

Für eine Backup-Standardroute zu einem zweiten ISP fügt die Netzwerktechnik eine Floating Static Route mit AD 250 hinzu:

```
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

Sie bleibt außerhalb der Tabelle, solange die primäre Route (AD 1 oder über BGP gelernt) existiert, und übernimmt automatisch, wenn diese Route verschwindet.

### Wahl einer Routing-Methode

| Situation | Wahl |
|---|---|
| Einzelner Ausgang, Stub-Standort | Statische Standardroute |
| Backup-Pfad für eine statische Route | Floating Static Route |
| Mehrere Standorte, gemischte Hersteller | OSPF |
| Sehr klein, Altbestand | RIP v2 |
| Anbindung an ISPs oder Cloud, Richtlinien | BGP |

Prüfen Sie bei OSPF-Nachbarn unterhalb von FULL zuerst Area-IDs, Authentifizierung sowie Hello-/Dead-Timer.

:::predict Ein Router lernt `10.10.0.0/16` per OSPF und `10.10.4.0/24` per RIP. Welche Route gewinnt für `10.10.4.55`?
Die `/24`-RIP-Route gewinnt, da Longest Prefix Match bei unterschiedlichen Präfixlängen stets vor der administrativen Distanz liegt.
:::

:::warning Administrative Distanz nicht vor der Präfixlänge prüfen
- **Den Rückweg vergessen.** Pakete erreichen das Ziel, aber Antworten haben keinen Rückweg.
- **AD und Metrik verwechseln.** AD bewertet Quellen, Metrik bewertet Pfade.
- **Statische Routen mit falschem Next Hop.** Der Next Hop muss über ein direkt verbundenes Netz erreichbar sein.
- **Überlappende oder nicht zusammengefasste Präfixe.** Longest Prefix Match wählt die spezifischere Route, was Datenverkehr unerwartet anziehen kann.
- **Routing-Protokolle auf Benutzer-Ports ausführen.** Verwenden Sie Passive Interfaces und Authentifizierung, um fremde Nachbarn zu verhindern.
- **Annehmen, RIP skaliere beliebig.** Das Hop-Limit von 15 begrenzt den Netzdurchmesser.
:::

:::exam-lens Dynamische Routing-Familien, Metriken und Auswahlregeln unterscheiden
- Erklären von Longest Prefix Match, Standardroute und Quellen der Routing-Tabelle.
- Vergleichen von statischem und dynamischem Routing sowie Einsatz einer Floating Static Route.
- Klassifizieren von RIP, OSPF, EIGRP und BGP als Distance Vector, Link State oder Path Vector sowie als IGP oder EGP.
- Anwenden von Administrative Distance und Metrik zur Vorhersage der installierten Route.
- Erkennen von OSPF Areas und autonomen BGP-Systemen in einem Szenario.

Wichtige Punkte:

- Router leiten nach Longest Prefix Match weiter und greifen auf die Standardroute zurück.
- Statische Routen sind einfach, passen sich aber nicht an; dynamische Protokolle passen sich an, erfordern jedoch Design.
- OSPF ist ein Link-State-IGP mit Kosten als Metrik, BGP ist ein Path-Vector-EGP zwischen autonomen Systemen.
- Die Administrative Distance wählt das Protokoll, die Metrik wählt den Pfad.
- Eine Floating Static Route ist ein Backup mit höherer Administrative Distance.
:::
