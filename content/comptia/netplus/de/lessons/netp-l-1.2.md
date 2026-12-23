---
id: netp-l-1.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.2]
lang: de
title: "Netzwerkgeräte und Appliances"
summary: "Router, Switches, Firewalls, Access Points, Load Balancer, Proxys und weitere Appliances, was jedes Gerät leistet und wo es eingesetzt wird."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/firewall
    title: "Firewall (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["firewall"]
  - url: https://csrc.nist.gov/glossary/term/router
    title: "Router (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["router"]
  - url: https://csrc.nist.gov/glossary/term/switch
    title: "Switch (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["switch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Niederlassung ersetzt einfache Hubs durch Managed Switches und Firewalls
Ein Unternehmen bezieht ein neues Stockwerk mit 60 Arbeitsplätzen, einem Konferenzraum, einer Anforderung an Gäste-WLAN und einer kleinen Webanwendung auf zwei Servern. Der Netzwerktechniker erhält ein Angebot mit einem Router, einem Core-Switch, vier Access-Switches, zwei Firewalls, Wireless Access Points, einem Controller und einem Load Balancer. Die Büroleitung fragt, warum so viele Geräte nötig sind. Der Techniker muss erklären, was jedes Gerät tut, auf welcher Schicht es arbeitet und was passiert, wenn es weggelassen wird.
:::

## Router, Switches, Firewalls, APs und Load Balancer vergleichen

### Switches

Ein Switch verbindet Geräte innerhalb eines Netzwerks. Ein Layer-2-Switch lernt die Quell-MAC-Adresse jedes eingehenden Frames, speichert sie zusammen mit dem Port in der **MAC-Adresstabelle** (auch CAM-Tabelle genannt) und leitet spätere Frames nur an den Port weiter, an dem die Ziel-MAC-Adresse liegt. Unbekannte Ziele und Broadcasts werden an alle Ports im VLAN geflutet. Jeder Port bildet eine eigene Kollisionsdomäne, sodass modernes Full-Duplex-Switched-Ethernet keine Kollisionen kennt.

- **Managed Switches** unterstützen VLANs, Spanning Tree, Port Security, SNMP und Remote-CLI. **Unmanaged Switches** arbeiten per Plug-and-Play ohne Konfiguration.
- **Layer-3-Switches (Multilayer-Switches)** führen zusätzlich Hardware-Routing zwischen VLANs durch, indem sie Switch Virtual Interfaces (SVIs) nutzen.
- **PoE-Switches** versorgen Telefone, Kameras und Access Points über dasselbe Twisted-Pair-Kabel mit Strom.
- **Access, Distribution und Core** beschreiben Rollen: Access-Switches binden Endgeräte an, Distribution-Switches fassen sie zusammen, und der Core transportiert Datenverkehr mit hoher Geschwindigkeit zwischen Distribution-Blöcken.

### Router

Ein Router verbindet verschiedene IP-Netzwerke und leitet Pakete anhand seiner Routingtabelle weiter (siehe die Lektionen zum Routing). Er dient als Standardgateway für die Hosts dahinter. Edge-Router verbinden einen Standort mit einem ISP und führen meist Network Address Translation (NAT) durch. Router trennen Broadcast-Domänen: Ein Broadcast überquert keinen Router.

### Firewalls

Eine Firewall erlaubt oder verweigert Datenverkehr anhand von Richtlinien. Ein **zustandsloser (stateless)** Paketfilter bewertet jedes Paket einzeln anhand von Quelle, Ziel und Port. Eine **zustandsbehaftete (stateful)** Firewall verfolgt Verbindungen und erlaubt den Rückverkehr automatisch. Eine **Next-Generation Firewall (NGFW)** ergänzt Anwendungserkennung, Benutzeridentität, Intrusion Prevention und TLS-Inspektion. NIST beschreibt eine Firewall als Gateway, das den Zugriff zwischen Netzwerken gemäß einer lokalen Sicherheitsrichtlinie einschränkt. Firewalls gibt es als Hardware-Appliances, virtuelle Maschinen, hostbasierte Software und Cloud-Dienste.

### Wireless Access Points und Controller

Ein **Access Point (AP)** bindet WLAN-Clients auf Layer 2 an das kabelgebundene Netzwerk an. Ein **Wireless LAN Controller (WLC)** konfiguriert viele Lightweight-APs zentral und übernimmt Roaming sowie Funkressourcenverwaltung. **Autonome** APs werden einzeln konfiguriert. Cloud-verwaltete APs werden über das Cloud-Dashboard eines Herstellers eingerichtet. APs werden üblicherweise per PoE mit Strom versorgt.

### Load Balancer

Ein Load Balancer verteilt Client-Anfragen auf mehrere Server, prüft deren Zustand (Health Checks) und nimmt ausgefallene Server aus der Rotation. Gegenüber Clients tritt er mit einer einzigen Virtual IP Address (VIP) auf. Layer-4-Balancer entscheiden anhand von IP und Port, während Layer-7-Balancer HTTP-Header, URLs und Cookies auswerten sowie TLS terminieren können. Zu den Verfahren gehören Round Robin, Least Connections und gewichtete Verteilung. Session Persistence (Sticky Sessions) hält einen Benutzer auf demselben Server.

### Proxys und Reverse-Proxys

Ein **Forward-Proxy** steht zwischen Benutzern und dem Internet, kann Inhalte zwischenspeichern und filtern und verbirgt interne Adressen. Ein **Reverse-Proxy** steht vor Servern, nimmt Client-Verbindungen stellvertretend entgegen und bietet Caching, TLS-Terminierung sowie Schutzfunktionen. Proxys arbeiten auf Layer 7.

### Intrusion Detection und Prevention

Ein **IDS** inspiziert Kopien des Datenverkehrs und schlägt Alarm. Ein **IPS** sitzt direkt im Datenpfad (inline) und kann bösartigen Verkehr verwerfen. Die Erkennung erfolgt signatur- oder anomaliebasiert. Ein netzwerkbasierter Sensor wird über einen SPAN-Port oder einen TAP gespeist.

### Weitere Appliances

| Appliance | Zweck |
|---|---|
| Modem | Wandelt zwischen dem Medium des Anbieters (Kabel, DSL, Glasfaser-ONT) und Ethernet |
| Repeater / Extender | Regeneriert oder verstärkt ein Signal |
| Hub | Veraltetes Layer-1-Gerät, das Signale an alle Ports wiederholt |
| VPN-Konzentrator / Gateway | Terminiert Remote-Access- und Site-to-Site-VPN-Tunnel |
| Netzwerkspeicher (NAS, SAN) | Dateibasierter (NAS) oder blockbasierter (SAN) Speicher im Netzwerk |
| Medienkonverter | Verbindet Kupfer und Glasfaser |
| VoIP-Telefon, Kamera, Drucker | Endgeräte, die Adressen, VLANs und PoE benötigen |

## Jede Appliance in der passenden Enterprise-Ebene platzieren

Das neue Stockwerk lässt sich wie folgt aufbauen:

```
Internet --- ISP modem --- [Firewall pair] --- [Core L3 switch] --- [Access switch x4] --- desks, APs
                                |                      |
                          DMZ: [Load balancer] ---- web server 1, web server 2
```

1. Die **Firewall** bildet die einzige Verbindung zum ISP und setzt die Sicherheitsrichtlinie durch. Mitarbeiter im VLAN 10 dürfen nach draußen surfen, Gäste im VLAN 30 erreichen nur das Internet, und die DMZ akzeptiert von außen nur TCP 443.
2. Der **Core-Layer-3-Switch** hält die Gateway-Adresse für jedes VLAN (SVI), sodass Inter-VLAN-Verkehr nicht über die Firewall laufen muss, sofern die Richtlinie dies nicht verlangt.
3. **Access-Switches** mit PoE versorgen Tischtelefone und die vier APs mit Strom.
4. Der **WLC oder das Cloud-Dashboard** verteilt dieselben SSIDs auf alle APs.
5. Der **Load Balancer** gibt der Webanwendung eine einzige VIP, `203.0.113.10`, und prüft `/health` auf beiden Servern.

Einige Zeilen Cisco-ähnlicher Konfiguration zeigen einen Layer-3-Switch beim Routing zwischen zwei VLANs. Die Syntax variiert je nach Hersteller, doch das Prinzip ist übertragbar.

```
interface vlan 10
 ip address 10.10.10.1 255.255.255.0
interface vlan 30
 ip address 10.10.30.1 255.255.255.0
ip routing
```

Um zu prüfen, welche Hosts der Switch gelernt hat, verwenden Sie `show mac address-table`:

```
Vlan    Mac Address       Type        Ports
10      00aa.bb11.2233    DYNAMIC     Gi1/0/5
10      00aa.bb11.4455    DYNAMIC     Gi1/0/7
30      00aa.bb99.0001    DYNAMIC     Gi1/0/22
```

### Das richtige Gerät wählen

| Anforderung | Gerät | Schicht |
|---|---|---|
| Viele Hosts in einem Netzwerk verbinden | Switch | 2 |
| Verschiedene Netzwerke oder den ISP verbinden | Router | 3 |
| Verkehr nach Richtlinie erlauben oder blockieren | Firewall | 3 bis 7 |
| WLAN-Abdeckung | Access Point (mit Controller) | 2 |
| Last verteilen und Zustand prüfen | Load Balancer | 4 oder 7 |
| Benutzer verbergen, Webinhalte cachen oder filtern | Proxy | 7 |
| Angriffe erkennen oder blockieren | IDS oder IPS | 3 bis 7 |

Dokumentieren Sie vor dem Hardwarekauf Out-of-Band-Management, PoE-Budgets für APs und Telefone sowie redundante Netzteile.

:::predict Welches Gerät untersucht Layer-7-Anwendungsdaten und führt zustandsbehaftete Sitzungstabellen zwischen Zonen?
Eine Next-Generation Firewall (NGFW) verfolgt aktive Sitzungen und prüft Anwendungsverkehr, im Gegensatz zu einem Layer-2-Switch.
:::

:::warning Keine Layer-2-Switches einsetzen, wo Routing-Grenzen nötig sind
- **Einen Hub oder Unmanaged Switch einsetzen, wo VLANs nötig sind.** Unmanaged Switches können weder VLAN-Tags verarbeiten noch Verkehr trennen.
- **Die Firewall als einzige Sicherheitsmaßnahme betrachten.** Segmentieren Sie das Netzwerk auch intern.
- **Ein IDS dort platzieren, wo es den Verkehr nicht sieht.** Ein IDS braucht einen Spiegelport (Mirror Port) oder TAP auf dem zu überwachenden Pfad.
- **Single Points of Failure belassen.** Eine einzelne Firewall, ein einzelner Core-Switch oder ein einzelner Load Balancer legt den gesamten Standort lahm. Setzen Sie redundante Paare ein.
- **Forward- und Reverse-Proxy verwechseln.** Forward bedient ausgehende Clients, Reverse schützt eingehend erreichbare Server.
- **Das PoE-Budget vergessen.** Ein Switch hat eine maximale Gesamtleistung. Rechnen Sie die Wattzahlen für Telefone, Kameras und APs zusammen.
:::

:::exam-lens Appliances und Rollen auf Geschäftsanforderungen abbilden
- Wählen Sie die passende Appliance für eine Anforderung aus und benennen Sie deren OSI-Schicht.
- Unterscheiden Sie zustandslose, zustandsbehaftete und Next-Generation-Firewalls.
- Kennen Sie den Unterschied zwischen IDS (Alarm) und IPS (Blockierung) sowie zwischen Forward- und Reverse-Proxy.
- Erklären Sie, welchen Mehrwert ein Controller bei Access Points und ein Layer-3-Switch gegenüber einem Layer-2-Switch bietet.
- Beschreiben Sie, wie ein Load Balancer die Verfügbarkeit erhöht.

Wichtige Punkte:

- Switches verbinden Hosts innerhalb eines Netzwerks anhand von MAC-Adressen, Router verbinden Netzwerke anhand von IP-Adressen.
- Firewalls setzen Richtlinien durch; zustandsbehaftete Typen verfolgen Verbindungen, NGFWs zusätzlich Anwendungen.
- Access Points erweitern das LAN über Funk, und Controller verwalten viele von ihnen zentral.
- Load Balancer verteilen Anfragen und nehmen ausgefallene Server über Health Checks aus dem Pool.
- Proxys arbeiten auf Layer 7; ein IDS erkennt Angriffe passiv, während ein IPS sie inline blockiert.
:::
