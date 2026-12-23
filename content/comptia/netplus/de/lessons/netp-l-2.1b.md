---
id: netp-l-2.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: de
title: "Routenauswahl, NAT auf Routern und First-Hop-Redundanz"
summary: "Wie Router zwischen konkurrierenden Routen wählen, wie NAT und PAT konfiguriert werden und wie HSRP und VRRP ein Standard-Gateway verfügbar halten."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc9568
    title: "RFC 9568, Virtual Router Redundancy Protocol Version 3 for IPv4 and IPv6 (IETF)"
    checked: 2026-12-23
    expect: ["Active Router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/network-services/network-services/m_fhp-hsrp-0.html
    title: "Configuring HSRP (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["First Hop Redundancy Protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc2663
    title: "RFC 2663, IP Network Address Translator Terminology and Considerations (IETF)"
    checked: 2026-12-23
    expect: ["nat"]
  - url: https://www.rfc-editor.org/rfc/rfc5880
    title: "RFC 5880, Bidirectional Forwarding Detection (BFD) (IETF)"
    checked: 2026-12-23
    expect: ["bidirectional forwarding detection"]
  - url: https://www.rfc-editor.org/rfc/rfc1812
    title: "RFC 1812, Requirements for IP Version 4 Routers (IETF)"
    checked: 2026-12-23
    expect: ["router"]
  - url: https://www.cisco.com/c/en/us/td/docs/routers/ios-xe/ip-addressing/ip-addressing/m_iadnat-stateful-int-chass.html
    title: "Configuring Stateful Interchassis Redundancy (Cisco IOS XE)"
    checked: 2026-12-23
    expect: ["NAT sessions"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Router-Failover erzeugt ohne FHRP einen 45-sekündigen Ausfall
Um 03:12 Uhr verliert der primäre Router in einer Zweigstelle den Strom. Im Helpdesk klingeln die Telefone: Niemand erreicht das Internet, obwohl direkt daneben ein zweiter Router installiert ist. Auf den Hosts ist `192.168.10.1` als Standard-Gateway konfiguriert, und diese Adresse lag auf dem ausgefallenen Router. Der zweite Router ist betriebsbereit, aber im Leerlauf. Die Zweigstelle benötigt eine Gateway-Adresse, die automatisch umschaltet, und gleichzeitig muss die NAT-Overload-Regel des defekten Geräts auf dem Standby-Router vorhanden sein.
:::

## Gateway-Redundanz mit HSRP, VRRP und NAT-Pools einrichten

### Routenauswahl in fester Reihenfolge

Wenn ein Router mehrere Kandidaten für ein Ziel hat, wendet er diese Prüfungen in fester Reihenfolge an:

1. **Longest Prefix Match.** `/28` schlägt `/24` schlägt `0.0.0.0/0`, unabhängig vom Protokoll.
2. **Administrative Distance.** Bei Routen mit gleicher Präfixlänge gewinnt die niedrigste AD.
3. **Metrik.** Bei Routen desselben Protokolls gewinnt die niedrigste Metrik.
4. **Gleiche Metriken.** Der Router kann mehrere Routen installieren und Lastverteilung durchführen.

Eine Beispieltabelle:

| Route | Quelle | AD | Metrik |
|---|---|---|---|
| 10.5.0.0/16 | OSPF | 110 | 30 |
| 10.5.1.0/24 | RIP | 120 | 2 |
| 10.5.0.0/16 | Static (floating) | 200 | 0 |

Ein Paket an `10.5.1.20` folgt der `/24`-RIP-Route, weil sie spezifischer ist, obwohl OSPF eine niedrigere AD besitzt. Ein Paket an `10.5.9.9` nutzt die OSPF-`/16`-Route, da die statische Route eine höhere AD hat und nicht installiert wird.

### Richtlinienbasierte und quellbasierte Entscheidungen

Normalerweise nutzt Routing ausschließlich die Zieladresse. **Policy-Based Routing** (PBR) kann einen Next Hop anhand von Quelladresse, Port oder Protokoll wählen, um zum Beispiel Gastverkehr über eine günstigere Leitung zu senden. **Statische Routen nach Null** (`Null0`) verwerfen Datenverkehr gezielt.

### NAT auf einem Router

- **Inside local**: die private Adresse eines internen Hosts.
- **Inside global**: die öffentliche Adresse, die ihn nach außen vertritt.
- **Outside global**: die echte Adresse des externen Hosts.

Konfigurationsmuster mit Overload auf der Außenschnittstelle:

```
interface GigabitEthernet0/0
 ip address 198.51.100.2 255.255.255.252
 ip nat outside
interface GigabitEthernet0/1
 ip address 192.168.10.2 255.255.255.0
 ip nat inside
access-list 1 permit 192.168.10.0 0.0.0.255
ip nat inside source list 1 interface GigabitEthernet0/0 overload
```

Portweiterleitung für einen Webserver ist ein statischer Eintrag:

```
ip nat inside source static tcp 192.168.10.50 443 198.51.100.2 443
```

### First-Hop-Redundanzprotokolle (FHRP)

Hosts besitzen genau eine Standard-Gateway-Adresse und können diese nicht schnell wechseln. Ein FHRP gibt zwei oder mehr Routern eine gemeinsame **virtuelle IP** und **virtuelle MAC**. Ein Router ist aktiv, die anderen stehen bereit und übernehmen, wenn Hello-Nachrichten ausbleiben.

| Protokoll | Standard | Rollen | Hinweise |
|---|---|---|---|
| HSRP | Cisco-proprietär | Active, Standby | Version 2 unterstützt IPv6 |
| VRRP | Offen (RFC 5798) | Master, Backup | Herstellerübergreifend, IP-Protokoll 112 |
| GLBP | Cisco-proprietär | Active Virtual Gateway plus Forwarders | Lastverteilung durch Vergabe verschiedener virtueller MACs |

Die Priorität entscheidet über den aktiven Router (höher gewinnt, Standard 100). **Preemption** erlaubt es einem Router mit höherer Priorität, die Rolle nach seiner Wiederherstellung zurückzuübernehmen. Hosts behalten dieselbe Gateway-IP und -MAC, sodass ihre ARP-Caches gültig bleiben.

### Weitere Werkzeuge für Redundanz und Pfade

- **Mehrere Standardrouten** mit unterschiedlicher AD für einen primären und einen sekundären ISP.
- **Link Aggregation** für redundante Verbindungen zwischen Switches.
- **IP SLA oder Tracking** entfernt eine statische Route, wenn ein entferntes Ziel nicht mehr antwortet, damit eine Floating Route übernehmen kann (der Link kann "up" sein, während der ISP ausgefallen ist).
- **BFD** (RFC 5880) erkennt Ausfälle in Millisekunden und informiert Routing-Protokolle.

## Asymmetrisches Routing und verlorene Rückpfade verhindern

Die Technik konfiguriert VRRP auf beiden Zweigstellen-Routern mit der virtuellen IP `192.168.10.1`. Die realen Interface-Adressen werden zu `.2` und `.3`.

```
R1(config)# interface GigabitEthernet0/1
R1(config-if)# ip address 192.168.10.2 255.255.255.0
R1(config-if)# vrrp 10 ip 192.168.10.1
R1(config-if)# vrrp 10 priority 110
R2(config)# interface GigabitEthernet0/1
R2(config-if)# ip address 192.168.10.3 255.255.255.0
R2(config-if)# vrrp 10 ip 192.168.10.1
```

Überprüfung:

```
R1# show vrrp brief
Interface   Grp Pri Time Own Pre State   Master addr     Group addr
Gi0/1       10  110 3570      Y   Master  192.168.10.2    192.168.10.1
R2# show vrrp brief
Gi0/1       10  100 3609      Y   Backup  192.168.10.2    192.168.10.1
```

Wenn R1 den Strom verliert, empfängt R2 keine Advertisements mehr, wartet etwa das Dreifache des Advertisement-Intervalls und wird zum Master. Auf einem PC ist der Failover kaum spürbar:

```
C:\> arp -a 192.168.10.1
  192.168.10.1   00-00-5e-00-01-0a   dynamic
```

Die MAC `00-00-5e-00-01-0a` ist die virtuelle VRRP-MAC für Gruppe 10. Clients behalten das virtuelle Gateway, während der Backup-Router aktiv wird. Während der Fehlererkennung und Konvergenz kann der Verkehr unterbrochen werden. Messen Sie diese Dauer und prüfen Sie, ob bestehende NAT-Sitzungen erhalten bleiben.

Die NAT-Konfiguration wird ebenfalls auf R2 übertragen, und für die ISP-Leitung wird eine überwachte statische Route genutzt:

```
ip sla 1
 icmp-echo 198.51.100.1 source-interface GigabitEthernet0/0
 frequency 5
ip sla schedule 1 life forever start-time now
track 1 ip sla 1 reachability
ip route 0.0.0.0 0.0.0.0 198.51.100.1 track 1
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

Antwortet der Next Hop des ISP während des konfigurierten Zeitraums nicht mehr auf Pings, wird die überwachte Route zurückgezogen und die Route mit AD 250 über den zweiten ISP installiert. Bedenken Sie, dass NAT auf beiden Uplinks und beiden Routern vorhanden sein muss, da Übersetzungen ohne Stateful-NAT-Funktion nicht geteilt werden. Bestehende Sitzungen brechen beim Failover ab, neue funktionieren.

### FHRP auf einen Blick

| Frage | Antwort |
|---|---|
| Was nutzen Hosts als Gateway? | Die virtuelle IP |
| Wer beantwortet ARP dafür? | Der Active- oder Master-Router |
| Was löst den Failover aus? | Fehlende Hello- oder Advertisement-Nachrichten oder Ausfall eines überwachten Objekts |
| Wie bevorzugt man einen Router? | Höhere Priorität mit Preemption |

Verknüpfen Sie HSRP/VRRP-Tracking mit realer Uplink-Erreichbarkeit und testen Sie NAT-Tabellen beim geplanten Failover.

### Failover als vollständigen Pfad prüfen, nicht nur den Gateway-Status

Beim Test in der Zweigstelle dokumentiert der Techniker zuerst die Rollen Active und Standby und prüft sie erneut, nachdem die Uplink-Sonde ausfällt. Unter IOS zeigen `show standby brief` oder `show vrrp brief` den Gateway-Eigentümer; `show track` und `show ip route 0.0.0.0` zeigen, ob sich überwachter Uplink und Standardroute erwartungsgemäß geändert haben. Ein Router kann weiterhin als FHRP-active angezeigt werden, wenn seine LAN-Schnittstelle funktioniert, der Weg zum Provider aber ausgefallen ist. Überwachen Sie daher eine tatsächliche Uplink-Bedingung und konfigurieren Sie den von der Plattform unterstützten Prioritätsabzug oder die Routenrücknahme. Testen Sie dies in einem geplanten Wartungsfenster und nicht durch einen unangekündigten Kabelzug während der Geschäftszeit. Prüfen Sie von einem Testclient DNS und eine genehmigte externe Anwendung. Kontrollieren Sie dann mit `show ip nat translations`, ob neue Sitzungen die Übersetzungsrichtlinie des übernommenen Routers nutzen. Bestehende PAT-Sitzungen können zurückgesetzt werden, sofern keine zustandssynchrone Übersetzung konfiguriert und geprüft wurde. Kontrollieren Sie auch Rückverkehr und Firewall-Zustand: Eine funktionierende ausgehende Anfrage mit fehlender Antwort kann auf asymmetrisches Routing hindeuten. Erfassen Sie Ausfalldauer, Zustandswechsel, erfolgreiche und fehlgeschlagene Testflüsse sowie Rückrollbedingungen. Kann der Standby-Router nach der Übernahme nicht weiterleiten, bleibt der alte Pfad isoliert, bis Rückroute und NAT-Richtlinie korrigiert sind.

:::predict Was ist das Hauptziel von First-Hop-Redundanzprotokollen wie HSRP und VRRP?
Sie stellen eine virtuelle Gateway-IP über mehrere Router bereit, damit Endgeräte bei Ausfall ohne Neukonfiguration weiter senden.
:::

:::warning Rückrouten und NAT-Regeln auf dem Standby-Router nicht vergessen
- **Hosts auf eine physische Router-Adresse zeigen lassen.** Nutzen Sie die virtuelle IP, sonst hilft kein Failover.
- **Keine Preemption oder kein Tracking.** Der Router mit dem ausgefallenen Uplink kann aktiv bleiben und Datenverkehr ins Leere leiten.
- **NAT auf dem Standby-Router vergessen.** Der Failover funktioniert, aber der Internetzugang schlägt weiter fehl.
- **Annehmen, dass NAT-Sitzungen einen Failover überleben.** Ohne Zustandssynchronisierung werden sie zurückgesetzt.
- **Gleichstand bei der Priorität.** Der Router mit der höchsten Interface-IP-Adresse gewinnt, was unter Umständen nicht beabsichtigt ist.
- **HSRP und VRRP mischen.** Sie arbeiten nicht zusammen. Verwenden Sie VRRP über verschiedene Hersteller hinweg.
:::

:::exam-lens FHRP-Übergänge, Preemption und NAT-Verhalten prüfen
- Anwenden der Reihenfolge Longest Prefix Match, Administrative Distance und Metrik.
- Beschreiben, wie ein First-Hop-Redundanzprotokoll ein Standard-Gateway verfügbar hält.
- Unterscheiden von HSRP, VRRP und GLBP sowie ihrer Terminologie.
- Lesen einer einfachen NAT-Konfiguration und Identifizieren von Inside-Local- und Inside-Global-Adressen.
- Beschreiben des Zwecks von Tracking und BFD.

Wichtige Punkte:

- Ein Router wählt zuerst das spezifischste Präfix, dann die niedrigste AD und dann die niedrigste Metrik.
- NAT Overload bildet viele interne Hosts mithilfe von Ports auf eine öffentliche Adresse ab.
- FHRPs teilen eine virtuelle IP und MAC zwischen Routern, sodass ein Gateway-Ausfall Hosts nicht isoliert.
- VRRP ist der offene Standard, HSRP und GLBP sind Cisco-Protokolle.
- Tracking und BFD sorgen dafür, dass Failover schnell auf echte Pfadprobleme reagieren.
:::
