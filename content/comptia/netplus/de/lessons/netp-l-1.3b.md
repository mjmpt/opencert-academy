---
id: netp-l-1.3b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: de
title: "Cloud-Konnektivität: VPN, Direktverbindungen und Gateways"
summary: "Wie eine Organisation ihr Cloud-Netzwerk erreicht, über VPN, dedizierte Leitungen, Private Endpoints und die jeweiligen Vor- und Nachteile."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4301
    title: "RFC 4301, Security Architecture for the Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ipsec"]
  - url: https://csrc.nist.gov/glossary/term/virtual_private_network
    title: "Virtual private network (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["virtual private network"]
  - url: https://www.rfc-editor.org/rfc/rfc4364
    title: "RFC 4364, BGP/MPLS IP Virtual Private Networks (IETF)"
    checked: 2026-11-23
    expect: ["vpn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Latenzspitzen im Internet-VPN führen zur Prüfung dedizierter Links
Der Webshop des Einzelhändlers funktioniert, doch der Checkout-Verkehr zur lokalen Datenbank läuft über ein IPsec-VPN durch das öffentliche Internet. Während einer Verkaufsaktion bricht der Tunnel zweimal ab, die Latenz springt von 20 ms auf 140 ms und Bestellungen laufen in ein Timeout. Der CIO fragt, ob eine "Direktverbindung" besser wäre und was sie kostet. Der Techniker muss die verfügbaren Konnektivitätsoptionen vergleichen und eine Lösung einschließlich eines ausfallsicheren Designs empfehlen.
:::

## Site-to-Site-VPN, direkte Privatleitungen und Cloud-Gateways vergleichen

### Option 1: Internet-VPN

Ein IPsec-VPN baut einen verschlüsselten Tunnel durch das Internet zwischen Ihrem Gateway und dem Virtual Private Gateway des Anbieters auf. IPsec (RFC 4301) bietet Authentifizierung und Verschlüsselung auf der IP-Schicht. Im Tunnelmodus wird das gesamte ursprüngliche Paket gekapselt, im Transportmodus wird nur die Nutzlast geschützt. Wichtige Punkte:

- Schnell bereitzustellen (Minuten bis Stunden), geringe Kosten, verschlüsselt.
- Die Leistung hängt vom Internetpfad ab. Die Bandbreite wird durch das Gateway begrenzt und liegt bei üblichen Diensten meist im Bereich eines Gigabits pro Tunnel.
- Nutzen Sie zwei Tunnel zu zwei Endpunkten des Anbieters sowie dynamisches Routing (BGP) für das Failover.

### Option 2: Dedizierte private Verbindung

Anbieter stellen eine physische oder virtuelle Leitung bereit, die das öffentliche Internet umgeht. Die Namen unterscheiden sich je nach Cloud (zum Beispiel Direct Connect, ExpressRoute oder Interconnect), doch das Konzept ist identisch: eine Layer-2- oder Layer-3-Verbindung zwischen Ihrem Standort oder Ihrem Colocation-Rack und dem Edge des Anbieters.

- Vorhersagbare Latenz und konstanter Durchsatz.
- Der Verkehr ist privat, aber **standardmäßig nicht verschlüsselt**. Ergänzen Sie IPsec oder MACsec, wenn Ihre Richtlinie Verschlüsselung verlangt.
- Die Bereitstellung dauert Wochen und verursacht laufende Port- oder Leitungskosten.
- Im Hintergrund läuft häufig ein MPLS-Netz eines Carriers. MPLS-VPNs (RFC 4364) trennen Kunden mithilfe von Virtual-Routing-and-Forwarding-Instanzen (VRF).

### Option 3: Private Endpoints und Service-Verbindungen

Ein **Private Endpoint** macht einen Plattformdienst (zum Beispiel Objektspeicher oder eine Datenbank) über eine private IP-Adresse in Ihrer VPC erreichbar, sodass der Verkehr das öffentliche Internet nie berührt. Eine **VPC-Peering-Verbindung** koppelt zwei VPCs und routet zwischen ihnen, ist jedoch nicht transitiv: Wenn A mit B und B mit C gekoppelt ist, erreicht A das Netz C nicht über B. Ein **Transit Gateway** fungiert als Hub, der viele VPCs und VPNs verbindet und das Problem der Vollvermaschung beim Peering beseitigt.

### Option 4: Konnektivität von Benutzerseite

Externe Benutzer greifen oft direkt über das Internet auf SaaS-Dienste zu, weshalb viele Unternehmen ein **Secure Access Service Edge (SASE)** oder ein **Secure Web Gateway** einsetzen, statt den Verkehr über die Zentrale zurückzuleiten (Backhauling). **Zero Trust Network Access (ZTNA)** gibt jedem Benutzer einen Tunnel pro Anwendung statt eines breiten Netzwerkzugriffs.

### Vergleich der Optionen

| Option | Latenz | Verschlüsselt | Bereitstellungszeit | Kosten | Am besten geeignet für |
|---|---|---|---|---|---|
| Internet-VPN | Variabel | Ja | Stunden | Niedrig | Kleine Standorte, Backup-Pfad, Startphase |
| Dedizierte Leitung | Stabil, niedrig | Standardmäßig nicht | Wochen | Hoch | Datenbanken, große Datenmengen |
| Private Endpoint | Niedrig (im Anbieternetz) | Anbieternetz | Minuten | Niedrig | Plattformdienste |
| Peering | Niedrig | Anbieternetz | Minuten | Niedrig | Zwei VPCs in einem kleinen Design |
| Transit Gateway | Niedrig | Anbieternetz | Minuten | Pro Anbindung | Viele VPCs und Standorte |

### Routing über die Verbindung

Statische Routen genügen für jeweils ein Subnetz pro Richtung. Dynamisches Routing mit BGP (RFC 4271) kündigt Präfixe automatisch an und erlaubt es Ihnen, einen Pfad zu bevorzugen. Typisches Design: die primäre dedizierte Leitung mit höherer BGP-Präferenz (Local Preference) und ein VPN als Backup. Denken Sie an die **MTU**: Ein IPsec-Tunnel verringert sie, und eine Begrenzung der Maximum Segment Size (MSS Clamping) auf etwa 1350 bis 1400 Byte verhindert hängende Verbindungen.

## Kosten, Verschlüsselung und planbare WAN-Bandbreite abwägen

Der Architekt schlägt eine dedizierte Leitung als Primärpfad und das bestehende VPN als Backup vor:

```
Head office router  ==== dedicated circuit (BGP AS 65010) ====  Cloud gateway
                    ---- IPsec VPN (backup, BGP AS 65010)  ----
```

Konfigurationsidee auf einem Edge-Router (Cisco-ähnlich, vereinfacht):

```
router bgp 65010
 neighbor 169.254.10.1 remote-as 64512
 neighbor 169.254.10.1 route-map PREFER-CIRCUIT in
 neighbor 169.254.20.1 remote-as 64512
route-map PREFER-CIRCUIT permit 10
 set local-preference 200
```

Der Nachbar auf der dedizierten Leitung erhält Local Preference 200, während der VPN-Nachbar beim Standardwert 100 bleibt; damit gewinnt die Leitung, solange die Sitzung steht. Fällt die Leitung aus, zieht BGP ihre Routen zurück, und der Verkehr wechselt innerhalb von Sekunden auf das VPN.

Um den Pfad auf einem Linux-Host in der Cloud zu prüfen:

```
$ traceroute -n 192.168.5.20
 1  10.20.2.1  0.4 ms
 2  169.254.10.1  1.1 ms
 3  192.168.5.20  3.2 ms
```

Hop 2 ist die Übergabeadresse der dedizierten Leitung. Nach einem Failover-Test würde Hop 2 stattdessen die Adresse des VPN-Tunnels zeigen, und die Latenz würde ansteigen.

Vor der Bestellung prüft das Team: die benötigte Bandbreite (allein die nächtliche Sicherung umfasst 800 GB), ob ein Colocation-Anbieter in der Nähe ist, die Lieferzeit und ob die Richtlinie eine Verschlüsselung auf der Leitung verlangt. Als vertraulich eingestufte Daten erhalten IPsec über die Leitung.

### Kosten- und Entscheidungsfaktoren

Vergleichen Sie Optionen nicht nur anhand des monatlichen Preises. Fragen Sie, wie viele Daten täglich übertragen werden, ob die Anwendung gesprächig ist (viele kleine Roundtrips leiden unter Latenz), wie kurz die Wiederherstellungszeit bei einem Ausfall sein muss und ob eine Compliance-Vorgabe verbietet, dass Datenverkehr das öffentliche Internet berührt. Eine Datenbankreplikation mit 800 GB pro Nacht passt gut zu einer dedizierten Leitung, weil die Gebühren pro übertragenem Gigabyte dort meist niedriger liegen. Eine Entwicklungsumgebung für zehn Entwickler passt gut zu einem VPN. Messen Sie vor der Entscheidung: Führen Sie `ping` und `iperf3` zu Spitzenzeiten über das bestehende VPN aus und protokollieren Sie Latenz, Jitter und Durchsatz, damit der Business Case auf Zahlen beruht.

```
$ iperf3 -c 192.168.5.20 -t 10
[ ID] Interval        Transfer     Bitrate         Retr
[  5] 0.00-10.00 sec   412 MBytes   346 Mbits/sec   87
```

Eine hohe Anzahl an Retransmissions (`Retr`) auf einem VPN-Pfad deutet auf Paketverlust oder ein MTU-Missverhältnis hin und liefert ein klares Argument für eine bessere Anbindung.

Prüfen Sie vor dem Umstieg BGP-ASNs, redundante Cross-Connects an getrennten Carrier-Standorten und Failover-Timer.

:::predict Warum betreiben Teams trotz dedizierter Cloud-Direktverbindung oft weiterhin IPsec?
Eine Direktverbindung meidet das öffentliche Internet und stabilisiert die Latenz, IPsec sorgt zusätzlich für Ende-zu-Ende-Verschlüsselung.
:::

:::warning Nicht auf eine einzelne Cloud-Leitung ohne Failover-Routing setzen
- **Annehmen, eine dedizierte Leitung sei verschlüsselt.** Privat bedeutet nicht verschlüsselt.
- **Eine einzige Leitung, ein einziger Anbieter.** Ein Bagger oder ein Carrier-Ausfall unterbricht sie. Planen Sie einen zweiten Pfad ein.
- **Erwarten, dass VPC-Peering transitiv ist.** Nutzen Sie ein Transit Gateway, sobald viele Netzwerke miteinander kommunizieren müssen.
- **MTU und MSS vergessen.** Tunnel-Overhead lässt große Übertragungen hängen bleiben.
- **Überlappende Präfixe.** BGP kann zwei Standorte mit demselben Subnetz nicht reparieren.
- **SaaS-Verkehr zurück durch die Zentrale leiten.** Microsoft 365 oder ähnliche Dienste über das Rechenzentrum zu schicken erhöht die Latenz ohne Nutzen.
:::

:::exam-lens Cloud-Konnektivität nach SLA, Durchsatz und Sicherheit wählen
- Wählen Sie anhand von Anforderungen (Kosten, Latenz, Bereitstellungsdauer, Vertraulichkeit) zwischen VPN, Direktverbindung, Peering und Private Endpoints.
- Erklären Sie, dass dedizierte Verbindungen zwar privat sind, bei Bedarf aber zusätzlich verschlüsselt werden müssen.
- Nennen Sie den Zweck eines Transit Gateways und den nicht transitiven Charakter von Peering.
- Beschreiben Sie Site-to-Site- im Vergleich zu Client-VPN in einem Cloud-Szenario.
- Nutzen Sie einen Primär- und einen Backup-Pfad mit dynamischem Routing.

Wichtige Punkte:

- Internet-VPNs sind schnell eingerichtet und verschlüsselt, teilen aber die Unberechenbarkeit des Internets.
- Dedizierte Leitungen liefern stabile Leistung und benötigen bei Bedarf eine separate Verschlüsselung.
- Private Endpoints halten Dienstverkehr aus dem öffentlichen Internet heraus, und Transit Gateways vereinfachen Hub-and-Spoke-Designs.
- Mit BGP-Präferenzen lässt sich eine Leitung als Primärpfad und ein VPN als Backup betreiben.
- Planen Sie eindeutige Adressbereiche, MTU und Redundanz, bevor Sie die Leitung bestellen.
:::
