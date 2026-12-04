---
id: netp-l-2.1
exam: netplus
lang: de
title: "Routing-Technologien: statisches Routing, dynamisches Routing und Protokolltypen"
summary: "Wie Router eine Routing-Tabelle aufbauen und nutzen und wie sich statische Routen, RIP, OSPF, EIGRP und BGP unterscheiden."
---

## Szenario

Ein Unternehmen hat eine Zentrale und drei Zweigstellen. Jeder Zweigstellen-Router besitzt eine Standardroute zur Zentrale, und der Router der Zentrale hat eine statische Route zu jedem Zweigstellen-LAN. Nun fügt das Unternehmen eine vierte Zweigstelle und eine zweite WAN-Verbindung hinzu. Nachdem die neue Leitung in Betrieb ist, nimmt der Datenverkehr zu Zweigstelle 2 einen Umweg über Zweigstelle 3, und ein Mitarbeitender meldet langsamen Dateizugriff. Die statischen Routen können mit der Topologie nicht mehr Schritt halten. Die Netzwerktechnik muss zwischen weiteren statischen Routen und einem dynamischen Routing-Protokoll entscheiden und anschließend das passende Protokoll wählen.

## Was Sie wissen müssen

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

## So funktioniert es in der Praxis

Für das Unternehmen prüft die Technik zunächst die Routing-Tabelle vor einer Entscheidung:

```
R-HQ# show ip route
S    10.2.0.0/24 [1/0] via 192.0.2.2
S    10.3.0.0/24 [1/0] via 192.0.2.6
C    10.1.0.0/24 is directly connected, GigabitEthernet0/1
S*   0.0.0.0/0 [1/0] via 198.51.100.1
```

Mit einer neuen Verbindung wären mehrere weitere statische Routen auf jedem Router nötig, plus ein Plan, sie bei einem Ausfall zu entfernen. Stattdessen wird auf allen fünf Routern OSPF aktiviert:

```
router ospf 1
 router-id 1.1.1.1
 network 10.1.0.0 0.0.0.255 area 0
 network 192.0.2.0 0.0.0.255 area 0
 passive-interface GigabitEthernet0/1
```

`passive-interface` unterbindet Hello-Pakete im Benutzer-LAN, kündigt das Netz aber weiterhin an. Nach der Konvergenz zeigt die Tabelle gelernte Routen:

```
O    10.2.0.0/24 [110/20] via 192.0.2.2, 00:02:14, GigabitEthernet0/0
O    10.3.0.0/24 [110/30] via 192.0.2.6, 00:02:14, GigabitEthernet0/2
```

`O` kennzeichnet OSPF-Routen, `110` ist die Administrative Distance und `20` sind die Kosten. Der langsame Pfad wird behoben, indem die Interface-Kosten so angepasst werden, dass die direkte Verbindung die niedrigere Gesamtsumme erhält. Auf Linux-Hosts und -Servern prüfen Sie dieselbe Logik mit:

```
$ ip route
default via 10.1.0.1 dev eth0
10.1.0.0/24 dev eth0 proto kernel scope link src 10.1.0.25
$ ip route get 10.3.0.15
10.3.0.15 via 10.1.0.1 dev eth0 src 10.1.0.25
```

Für eine Backup-Standardroute zu einem sekundären ISP ergänzt die Technik eine Floating Static Route mit AD 250:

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

## Häufige Fehler

- **Den Rückweg vergessen.** Pakete erreichen das Ziel, aber Antworten haben keinen Rückweg.
- **AD und Metrik verwechseln.** AD bewertet Quellen, Metrik bewertet Pfade.
- **Statische Routen mit falschem Next Hop.** Der Next Hop muss über ein direkt verbundenes Netz erreichbar sein.
- **Überlappende oder nicht zusammengefasste Präfixe.** Longest Prefix Match wählt die spezifischere Route, was Datenverkehr unerwartet anziehen kann.
- **Routing-Protokolle auf Benutzer-Ports ausführen.** Verwenden Sie Passive Interfaces und Authentifizierung, um fremde Nachbarn zu verhindern.
- **Annehmen, RIP skaliere beliebig.** Das Hop-Limit von 15 begrenzt den Netzdurchmesser.

## Prüfungsschwerpunkt

- Erklären von Longest Prefix Match, Standardroute und Quellen der Routing-Tabelle.
- Vergleichen von statischem und dynamischem Routing sowie Einsatz einer Floating Static Route.
- Klassifizieren von RIP, OSPF, EIGRP und BGP als Distance Vector, Link State oder Path Vector sowie als IGP oder EGP.
- Anwenden von Administrative Distance und Metrik zur Vorhersage der installierten Route.
- Erkennen von OSPF Areas und autonomen BGP-Systemen in einem Szenario.

## Zusammenfassung

- Router leiten nach Longest Prefix Match weiter und greifen auf die Standardroute zurück.
- Statische Routen sind einfach, passen sich aber nicht an; dynamische Protokolle passen sich an, erfordern jedoch Design.
- OSPF ist ein Link-State-IGP mit Kosten als Metrik, BGP ist ein Path-Vector-EGP zwischen autonomen Systemen.
- Die Administrative Distance wählt das Protokoll, die Metrik wählt den Pfad.
- Eine Floating Static Route ist ein Backup mit höherer Administrative Distance.
