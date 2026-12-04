---
id: clf-l-3.5
exam: clf-c02
lang: de
title: "Netzwerke auf AWS: VPC, Subnets, Security Groups, Network ACLs und Route 53"
summary: "Wie eine VPC aufgebaut ist, wie Datenverkehr Public und Private Subnets erreicht, worin der Unterschied zwischen zustandsbehafteten Security Groups und zustandslosen Network ACLs besteht und wie DNS- und Edge-Dienste Benutzer weiterleiten."
---

## Szenario

Ein SaaS-Unternehmen verlagert sein Kundenportal zu AWS. Die Webserver müssen über einen Load Balancer aus dem Internet erreichbar sein. Die Datenbank darf niemals aus dem Internet erreichbar sein. Die Datenbankserver müssen dennoch Betriebssystem-Patches herunterladen können. Das Sicherheitsteam möchte außerdem nach einem Angriff im vergangenen Monat einen schädlichen IP-Bereich für das gesamte Web-Subnet sperren, und das Produktteam möchte, dass Kunden das Portal unter `portal.example.com` mit automatischem Failover erreichen, falls der Hauptstandort ausfällt. Der Netzwerktechniker entwirft das Design, bevor das Umsetzungsticket startet.

## Was Sie wissen müssen

### Amazon VPC

Eine **Virtual Private Cloud (VPC)** ist ein logisch isoliertes virtuelles Netzwerk in einer Region mit einem selbst gewählten IP-Adressbereich wie `10.0.0.0/16`. Darin erstellen Sie **Subnets**, jeweils mit einem Teil dieses Bereichs. **Jedes Subnet befindet sich in genau einer Availability Zone**, sodass ein hochverfügbares Design Subnets in mindestens zwei AZs nutzt.

| Komponente | Aufgabe |
|---|---|
| **Subnet** | Ein Bereich von IP-Adressen in einer AZ, in dem Sie Ressourcen platzieren |
| **Route Table** | Regeln, die bestimmen, wohin Datenverkehr aus einem Subnet geleitet wird |
| **Internet Gateway** | Verbindet die VPC in beiden Richtungen mit dem Internet |
| **NAT Gateway** | Ermöglicht Instances in Private Subnets ausgehende Verbindungen ins Internet, während von außen initiierte Verbindungen blockiert werden |
| **VPC Endpoint** | Private Verbindung aus der VPC zu AWS-Diensten wie S3, ohne über das Internet zu gehen |

### Public und Private Subnets

- Ein **Public Subnet** besitzt eine Route zu einem Internet Gateway. Hier stehen Load Balancer und Bastion Hosts.
- Ein **Private Subnet** besitzt keine Route zu einem Internet Gateway. Hier stehen Anwendungsserver und Datenbanken. Wenn sie ausgehenden Zugriff benötigen, etwa zum Herunterladen von Patches, leitet ihre Route Table den Internetverkehr an ein NAT Gateway in einem Public Subnet weiter.

### Security Groups und Network ACLs

| | Security Group | Network ACL |
|---|---|---|
| Gilt für | Instance oder Netzwerkschnittstelle | Subnet |
| Zustand | **Zustandsbehaftet (stateful)**: Rückverkehr ist automatisch erlaubt | **Zustandslos (stateless)**: Rückverkehr benötigt eine eigene Regel |
| Regeln | Nur Allow-Regeln | Allow- und Deny-Regeln |
| Auswertung | Alle Regeln werden gemeinsam ausgewertet | Regeln werden nach Nummer in Reihenfolge ausgewertet, der erste Treffer gilt |
| Standard | Neue Gruppe: kein eingehender Verkehr erlaubt, gesamter ausgehender Verkehr erlaubt | Standard-ACL erlaubt gesamten ein- und ausgehenden Verkehr |
| Typische Verwendung | „Datenbank akzeptiert Port 5432 nur von der Web-Security-Group“ | „203.0.113.0/24 für das gesamte Subnet verweigern“ |

Security Groups sind die zentrale Steuerung. Network ACLs fügen eine Subnet-weite Ebene hinzu, etwa um einen Adressbereich zu sperren, was Security Groups nicht können, da sie keine Deny-Regeln kennen.

### Netzwerke verbinden

- **VPC Peering** verbindet zwei VPCs privat miteinander. Peering ist nicht transitiv: Wenn A mit B und B mit C verbunden ist, kann A nicht über B auf C zugreifen.
- **AWS Transit Gateway** fungiert als Hub, der viele VPCs und lokale Netzwerke miteinander verbindet.
- **AWS Site-to-Site VPN** und **AWS Direct Connect** verbinden ein Rechenzentrum oder Büro mit AWS; beide werden in der Lektion zur Bereitstellung behandelt.
- **AWS PrivateLink** stellt einen Dienst privat für andere VPCs bereit.

### DNS und Edge-Netzwerke

- **Amazon Route 53** ist ein hochverfügbarer DNS-Dienst. Er registriert Domainnamen, beantwortet DNS-Anfragen und führt **Health Checks** aus. Zu den Routing-Richtlinien gehören Simple, Weighted, Latency-based, Failover und Geolocation.
- **Amazon CloudFront** ist das Content Delivery Network, das Inhalte an Edge Locations zwischenspeichert.
- **AWS Global Accelerator** stellt Ihrer Anwendung zwei **statische IP-Adressen** bereit und leitet Benutzerverkehr über das globale AWS-Netzwerk zum nächstgelegenen fehlerfreien Endpunkt. Der Dienst hilft bei Nicht-HTTP-Anwendungen und Benutzern, die feste IP-Adressen benötigen.

| Dienst | Arbeitet auf Ebene | Am besten geeignet für |
|---|---|---|
| Route 53 | DNS | Namen, zustandsbasiertes Failover, latenzbasiertes Routing |
| CloudFront | HTTP-Caching am Edge | Statische und dynamische Webinhalte nah bei den Benutzern |
| Global Accelerator | Netzwerkschicht, statische Anycast-IPs | Schnelles Failover über Regionen hinweg, TCP- oder UDP-Apps |

## So funktioniert es in der Praxis

Der Netzwerktechniker dokumentiert den Aufbau.

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Subnet            AZ          CIDR          Route 0.0.0.0/0 an   Enthält
public-a          eu-west-1a  10.0.0.0/24   Internet Gateway     ALB, NAT Gateway
public-b          eu-west-1b  10.0.1.0/24   Internet Gateway     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT Gateway          Webserver
app-b             eu-west-1b  10.0.11.0/24  NAT Gateway          Webserver
db-a              eu-west-1a  10.0.20.0/24  keine                Datenbank Primary
db-b              eu-west-1b  10.0.21.0/24  keine                Datenbank Standby

Security Groups
  sg-alb   eingehend 443 von 0.0.0.0/0
  sg-web   eingehend 8080 nur von sg-alb
  sg-db    eingehend 5432 nur von sg-web
Network ACL für Public Subnets
  Regel 90  alles von 203.0.113.0/24 verweigern (deny)
  Regel 100 alles erlauben (Standardverhalten beibehalten)
```

### Warum die Datenbank geschützt ist

Die Datenbank-Subnets haben keine Route ins Internet, sodass niemand aus dem Internet sie erreichen kann. Selbst innerhalb der VPC akzeptiert die Datenbank-Security-Group Port 5432 nur von Instances in der Web-Security-Group. Zwei unabhängige Ebenen schützen sie. Die Webserver in den App-Subnets laden Patches über das NAT Gateway herunter, aber niemand von außen kann eine Verbindung zu ihnen aufbauen.

### Sperren des schädlichen IP-Bereichs

Da Security Groups nichts verweigern können, fügt der Techniker Regel 90 zur Network ACL der Public Subnets hinzu. Weil ACL-Regeln der Reihe nach ausgewertet werden, greift die Verweigerung bei 90 vor der Erlaubnis bei 100.

### DNS mit Failover

In Route 53 erstellt der Techniker einen Failover-Eintrag für `portal.example.com`. Der primäre Eintrag zeigt auf den Load Balancer in eu-west-1 mit einem Health Check; der sekundäre zeigt auf eine statische Wartungsseite in einer anderen Region. Schlägt der Health Check fehl, antwortet Route 53 mit dem sekundären Ziel.

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

Der Techniker führt diesen Befehl nach dem Aufbau aus, um zu bestätigen, dass nur Public Subnets an das Internet Gateway routen.

## Häufige Fehler

- **Eine Datenbank „aus Bequemlichkeit“ in ein Public Subnet stellen.** Nutzen Sie Private Subnets und Verweise auf Security Groups.
- **Von einer Security Group erwarten, dass sie einen IP-Bereich sperrt.** Security Groups erlauben nur; verwenden Sie für Sperren eine Network ACL.
- **Den Rückverkehr in einer Network ACL vergessen.** ACLs sind zustandslos; erlauben Sie den ephemeren Portbereich für Antworten.
- **Annehmen, ein NAT Gateway erlaube dem Internet den Zugriff auf private Instances.** Es erlaubt ausschließlich ausgehende Verbindungen.
- **Voraussetzen, VPC Peering sei transitiv.** Nutzen Sie Transit Gateway für Hub-Verbindungen zwischen vielen VPCs.

## Prüfungsschwerpunkt

- VPC, Subnets, Route Tables, Internet Gateways und NAT Gateways beschreiben.
- Security Groups (zustandsbehaftet, Instance-Ebene, nur Allow) von Network ACLs (zustandslos, Subnet-Ebene, Allow und Deny) unterscheiden.
- Ressourcen korrekt in Public oder Private Subnets platzieren.
- Route 53 für DNS, Domainregistrierung und zustandsbasiertes Routing kennen.
- CloudFront oder Global Accelerator für Edge-Auslieferung und schnelles globales Routing auswählen.

## Zusammenfassung

- Eine VPC ist Ihr isoliertes Netzwerk in einer Region; jedes Subnet liegt in einer Availability Zone.
- Public Subnets routen an ein Internet Gateway; Private Subnets nutzen ein NAT Gateway nur für ausgehenden Zugriff.
- Security Groups sind zustandsbehaftete Allow-only-Firewalls auf Instances; Network ACLs sind zustandslose Subnet-Regeln mit Deny.
- VPC Peering verbindet zwei VPCs; Transit Gateway verbindet viele Netzwerke über einen Hub.
- Route 53 übernimmt DNS und Failover; CloudFront speichert Inhalte am Edge zwischen; Global Accelerator bietet statische IPs über das AWS-Netzwerk.
