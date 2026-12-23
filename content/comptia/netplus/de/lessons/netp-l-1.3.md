---
id: netp-l-1.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.3]
lang: de
title: "Cloud-Konzepte: Modelle, Dienste und virtuelle Netzwerke"
summary: "Bereitstellungs- und Dienstmodelle, virtualisierte Netzwerkfunktionen und die virtuellen Netzwerkbausteine eines Cloud-Anbieters."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/cloud_computing
    title: "Cloud computing (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["cloud"]
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lift-and-Shift-Migration legt Fehlkonfigurationen in öffentlichen Subnetzen offen
Ein Einzelhändler möchte in sechs Wochen einen saisonalen Webshop starten. Server zu kaufen, in Racks einzubauen und auf eine Leitung zu warten, würde zwölf Wochen dauern. Der Architekt schlägt vor, den Shop in einer Public Cloud zu betreiben, die Kundendatenbank vorerst vor Ort (On-Premises) zu belassen und beide Seiten privat zu verbinden. Der Netzwerktechniker muss das Vokabular dieses Entwurfs verstehen: Um welches Modell handelt es sich, wer betreibt welche Schicht und wie sieht ein virtuelles Netzwerk beim Anbieter aus.
:::

## IaaS, PaaS, SaaS und Cloud-Bereitstellungsmodelle vergleichen

### Die NIST-Definition

NIST beschreibt Cloud Computing als ein Modell für den bedarfsgerechten Netzwerkzugriff auf einen gemeinsamen Pool konfigurierbarer Ressourcen, die sich mit minimalem Verwaltungsaufwand bereitstellen lassen. Die klassischen Merkmale sind On-Demand Self-Service, breiter Netzwerkzugriff (Broad Network Access), Ressourcen-Pooling, schnelle Elastizität (Rapid Elasticity) und gemessener Dienst (Measured Service).

### Bereitstellungsmodelle (Deployment Models)

| Modell | Wer nutzt es | Auswirkung auf das Netzwerk |
|---|---|---|
| Public | Viele Mandanten teilen sich die Infrastruktur eines Anbieters | Erreichbar über das Internet oder private Verbindungen |
| Private | Eine Organisation, vor Ort oder gehostet | Sie besitzen und verantworten das Netzwerkdesign |
| Hybrid | Private plus Public, miteinander verbunden | Erfordert eine sichere Verbindung und konsistente Adressierung |
| Community | Organisationen mit gemeinsamen Anforderungen | Geteilte Governance |
| Multi-Cloud | Mehrere Anbieter | Erfordert ein Konnektivitäts- und Sicherheitskonzept je Anbieter |

### Dienstmodelle (Service Models)

| Modell | Sie verwalten | Der Anbieter verwaltet | Beispiel |
|---|---|---|---|
| IaaS | Betriebssystem, Middleware, Apps, Netzwerkregeln | Hardware, Virtualisierung, Rechenzentrum | Virtuelle Maschinen, virtuelle Netzwerke |
| PaaS | Anwendung und Daten | Laufzeitumgebung, Betriebssystem, Hardware | Verwaltete Datenbank, App-Plattform |
| SaaS | Konfiguration und Benutzer | Alles andere | Gehostete E-Mail, CRM |
| DaaS | Desktop-Images und Richtlinien | Hosting der virtuellen Desktops | Cloud-gehostete Desktops |

Das **Modell der geteilten Verantwortung (Shared Responsibility Model)** besagt, dass der Anbieter die Cloud selbst absichert und der Kunde das absichert, was er darin betreibt. Eine Firewall-Regel des Kunden, die eine Datenbank öffentlich macht, liegt in der Verantwortung des Kunden.

### Merkmale, die in der Prüfung genannt werden

- **Elastizität (Elasticity)** fügt Ressourcen automatisch hinzu und entfernt sie wieder, wenn sich die Nachfrage ändert. **Skalierbarkeit (Scalability)** ist die Fähigkeit zu wachsen, durch Scale-up (größere Maschine) oder Scale-out (mehr Maschinen).
- **Mandantenfähigkeit (Multitenancy)** ermöglicht es mehreren Kunden, dieselbe Infrastruktur mit logischer Trennung zu nutzen.
- **Ressourcen-Pooling** und **nutzungsabhängige Abrechnung (Metered Usage)** erlauben es dem Anbieter, nach Verbrauch abzurechnen.

### Virtualisierte Netzwerkfunktionen

**Network Functions Virtualization (NFV)** führt Funktionen wie Router, Firewalls und Load Balancer als Software auf Standardservern statt auf dedizierten Appliances aus. **Software-Defined Networking (SDN)** trennt die Steuerungsebene (Control Plane, Entscheidungen) von der Datenebene (Data Plane, Weiterleitung) und verwaltet sie über einen zentralen Controller und APIs.

### Bausteine virtueller Netzwerke

Cloud-Anbieter verwenden ähnliche Objekte unter unterschiedlichen Namen:

| Konzept | Bedeutung |
|---|---|
| Virtual Private Cloud / Virtual Network (VPC, VNet) | Ein privater, isolierter Adressraum, den Sie definieren, etwa `10.20.0.0/16` |
| Subnetz | Ein Teilbereich der VPC in einer Availability Zone |
| Routingtabelle (Route Table) | Regeln, die Verkehr an lokale, Internet-, NAT- oder VPN-Ziele senden |
| Internet Gateway | Gibt öffentlichen Subnetzen einen Pfad ins und aus dem Internet |
| NAT Gateway | Lässt private Instanzen ausgehende Verbindungen aufbauen, ohne von außen erreichbar zu sein |
| Security Group | Zustandsbehaftete Erlaubnisregeln an einer virtuellen Netzwerkkarte oder Instanz |
| Network ACL | Zustandslose Erlaubnis- und Verweigerungsregeln für ein Subnetz |
| Virtuelle NIC und Elastic oder Public IP | Binden Instanzen an Subnetze an und vergeben öffentliche Adressen |

Die Adressplanung nutzt private Bereiche nach RFC 1918 (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`). Überschneidungen mit den lokalen Bereichen verhindern hybrides Routing, planen Sie daher zuerst eindeutige Blöcke. Innerhalb des Rechenzentrums transportieren Overlay-Technologien wie VXLAN (RFC 7348) Layer-2-Segmente über ein Layer-3-Netzwerk und erlauben weit mehr Segmente als die 4094 VLANs von 802.1Q.

## VPC-Subnetze, Security Groups und Routingtabellen entwerfen

Für den Webshop entwirft der Architekt Folgendes:

```
On-premises 192.168.0.0/16                Cloud VPC 10.20.0.0/16
  DB server 192.168.5.20   <== VPN ==>     public subnet  10.20.1.0/24 (load balancer)
                                           private subnet 10.20.2.0/24 (web servers)
                                           NAT gateway for patches
```

1. Erstellen Sie die VPC `10.20.0.0/16`. Sie überschneidet sich nicht mit `192.168.0.0/16`.
2. Erstellen Sie ein öffentliches Subnetz (Routingtabelle hat `0.0.0.0/0` zum Internet Gateway) und ein privates Subnetz (Route `0.0.0.0/0` zum NAT Gateway).
3. Platzieren Sie den Load Balancer im öffentlichen Subnetz und die Webserver im privaten.
4. Fügen Sie Security-Group-Regeln hinzu: Der Load Balancer erlaubt TCP 443 von überall, die Webserver erlauben TCP 8080 nur von der Gruppe des Load Balancers, und die lokale Datenbank erlaubt TCP 5432 nur vom Web-Subnetz durch das VPN.
5. Prüfen Sie die Verbindung von einem Webserver aus:

```
$ ip -br addr
eth0   UP   10.20.2.15/24
$ ip route
default via 10.20.2.1 dev eth0
10.20.0.0/16 dev eth0 proto kernel scope link src 10.20.2.15
$ nc -zv 192.168.5.20 5432
Connection to 192.168.5.20 5432 port [tcp/postgresql] succeeded!
```

Ein öffentliches Subnetz unterscheidet sich von einem privaten Subnetz nur durch seine Route zum Internet Gateway, nicht durch seinen Namen. Könnten die Webserver die Datenbank nicht erreichen, würden Sie der Reihe nach prüfen: Zustand des VPN-Tunnels, Routingtabelleneintrag für `192.168.0.0/16`, Security Group und schließlich die lokale Firewall.

### Cloud-Modelle im Szenariovergleich

| Wenn die Anforderung lautet | Wählen Sie |
|---|---|
| Kontrolle über Betriebssystem und Netzwerkregeln, Lift-and-Shift von Servern | IaaS |
| Entwickler wünschen eine Laufzeitumgebung ohne Serververwaltung | PaaS |
| Benutzer benötigen E-Mail ohne Infrastrukturaufwand | SaaS |
| Daten müssen vor Ort bleiben, aber Lastspitzen sollen abgefedert werden | Hybrid |

Kennzeichnen Sie jedes Subnetz und jede Routingtabelle mit dem Verantwortlichen und trennen Sie öffentliche Ingress-Zonen strikt von privaten Datenbank-Subnetzen.

:::predict Was unterscheidet in einer Cloud-VPC eine zustandsbehaftete Security Group von einer zustandslosen NACL?
Eine Security Group merkt sich den Verbindungszustand und erlaubt Rückverkehr automatisch; eine zustandslose NACL prüft ein- und ausgehend getrennt.
:::

:::warning Nicht annehmen, dass Standard-Subnetze Managementports blockieren
- **Überlappende Adressräume.** Zwei Standorte mit `10.0.0.0/16` können ohne NAT nicht zueinander geroutet werden.
- **Annehmen, der Anbieter sichere alles ab.** Fehlkonfigurierte Security Groups und offen stehender Speicher liegen in der Verantwortung des Kunden.
- **Glauben, ein privates Subnetz sei allein durch seinen Namen privat.** Allein die Routingtabelle entscheidet.
- **Zustandsbehaftete und zustandslose Filter verwechseln.** Security Groups verfolgen Verbindungen; Network ACLs tun dies nicht und benötigen Rückregeln.
- **Scale-up einsetzen, wenn Scale-out benötigt wird.** Eine größere VM bietet noch keine Hochverfügbarkeit.
- **Egress-Kosten und Latenz ignorieren.** Daten, die den Anbieter verlassen, werden meist berechnet, und Entfernung erhöht die Verzögerung.
:::

:::exam-lens Cloud-Servicemodelle mit dem Shared-Responsibility-Modell abgleichen
- Ordnen Sie einer Beschreibung das richtige Bereitstellungs- und Dienstmodell zu.
- Wissen Sie, was NFV und SDN im Vergleich zu dedizierten Appliances verändern.
- Benennen Sie Bausteine von Cloud-Netzwerken (VPC, Subnetz, Gateway, Security Group, ACL) und deren Aufgaben.
- Erklären Sie Elastizität, Skalierbarkeit und Mandantenfähigkeit mit eigenen Worten.
- Wenden Sie das Prinzip der geteilten Verantwortung auf eine Fehlkonfiguration an.

Wichtige Punkte:

- Public, Private, Hybrid und Community beschreiben, wo die Cloud läuft; IaaS, PaaS und SaaS beschreiben, wie viel Sie selbst verwalten.
- Der Kunde bleibt stets für die Zugriffskonfiguration auf seine eigenen Ressourcen verantwortlich.
- NFV virtualisiert Appliances, und SDN trennt Steuerung von Weiterleitung.
- Eine VPC ist ein isolierter Adressraum mit Subnetzen, Routingtabellen, Gateways und Filtern.
- Eine eindeutige, überschneidungsfreie Adressplanung ist der erste Schritt in jedem hybriden Design.
:::
