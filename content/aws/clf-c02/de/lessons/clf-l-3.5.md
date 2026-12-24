---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: de
title: "Netzwerke auf AWS: VPC, Subnetze, Security Groups, Network ACLs und Route 53"
summary: "Wie eine VPC aufgebaut ist, wie Datenverkehr öffentliche und private Subnetze erreicht, der Unterschied zwischen zustandsbehafteten Security Groups und zustandslosen Network ACLs und wie DNS und Edge-Dienste Benutzer routen."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief VPC-Architekturentwurf für ein SaaS-Portal
Ein SaaS-Unternehmen baut seine produktive VPC in `eu-west-1` mit vier festen Regeln: Kunden erreichen `portal.example.com` mit automatischem DNS-Failover, ein feindlicher IP-Bereich (`203.0.113.0/24`) muss explizit am Subnetzrand blockiert werden, Webserver stehen privat und laden Betriebssystem-Patches ausgehend herunter, und die PostgreSQL-Datenbank hat keinerlei Verbindung zum Internet. Das Zusammenspiel aus **Route 53**, **öffentlichen und privaten Subnetzen**, **NAT Gateway**, **Network ACLs** und **Security Groups** erfüllt jede Anforderung sauber.
:::

## Datenverkehr durch eine Amazon-VPC-Architektur verfolgen

Eine **Amazon VPC** umfasst genau eine **AWS-Region** mit einem gewählten CIDR-Block (etwa `10.0.0.0/16`), aufgeteilt in **Subnetze**, wobei **jedes Subnetz in genau einer Availability Zone liegt**.

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Wie Route 53, IGW, Network ACLs, Security Groups und NAT Gateway eine 3-Schicht-App schützen",
  "caption": "Route 53 löst den Hostnamen auf den konfigurierten öffentlichen ALB auf. Das Internet Gateway transportiert öffentlichen Verkehr, Network ACLs filtern an Subnetzgrenzen und zustandsbehaftete Security Groups begrenzen den Zugriff von ALB zu Anwendung und Datenbank. Private Server können ausgehende Verbindungen über das NAT Gateway öffnen.",
  "trademark": "Originales Architekturdiagramm von OpenCert Academy auf Basis der AWS-Dokumentation. Amazon Web Services und AWS sind Marken von Amazon.com, Inc. oder seinen verbundenen Unternehmen. OpenCert Academy ist nicht mit Amazon Web Services verbunden und wird nicht von AWS unterstützt.",
  "nodes": [
    { "id": "r53", "role": "Globales DNS", "label": "Route 53 + IGW" },
    { "id": "pub", "role": "Öffentliches Subnetz", "label": "NACL + ALB + NAT GW" },
    { "id": "app", "role": "Privates Subnetz", "label": "App-Schicht (SG erlaubt ALB)" },
    { "id": "db", "role": "Isoliertes Subnetz", "label": "DB-Schicht (nur Port 5432)" }
  ],
  "edges": [
    { "from": "r53", "to": "pub", "label": "HTTPS 443" },
    { "from": "pub", "to": "app", "label": "SG zu SG 8080" },
    { "from": "app", "to": "db", "label": "SG zu SG 5432" }
  ],
  "steps": [
    {
      "label": "1. portal.example.com mit Health-Check-Failover auflösen (Route 53 + IGW)",
      "note": "Route 53 liefert die konfigurierte ALB-DNS-Antwort. Schlägt die Gesundheitsprüfung des Primärziels fehl, kann Failover-Routing den sekundären Eintrag liefern. Clients verbinden sich über das Internet Gateway (IGW) mit dem öffentlichen ALB.",
      "activeNodes": ["r53"],
      "states": { "r53": "Health Check = Gesund" },
      "badge": "Öffentliche Subnetze besitzen eine Route 0.0.0.0/0 -> IGW"
    },
    {
      "label": "2. Ein feindliches CIDR am Subnetzrand explizit blockieren (Network ACL)",
      "note": "Weil Security Groups nur Allow-Regeln unterstützen, fügen Sie auf den öffentlichen Subnetzen von ALB und NAT Gateway die zustandslose Network-ACL-Regel 90 (Deny 203.0.113.0/24) vor Regel 100 (Allow all) ein.",
      "activeNodes": ["r53", "pub"],
      "activeEdge": "r53->pub",
      "states": { "pub": "Regel 90 blockiert Angreifer" },
      "badge": "NACLs sind zustandslos, auf Subnetzebene, nummeriert und unterstützen explizites Deny"
    },
    {
      "label": "3. Zustandsbehaftete Security Groups verketten und Patches über NAT Gateway routen",
      "note": "Das private Anwendungsnetz hat keine direkte Route zum IGW. Seine Route 0.0.0.0/0 zeigt auf das NAT Gateway für ausgehende Verbindungen wie OS-Patches. Das NAT Gateway filtert nicht nach Zweck. sg-web erlaubt Port 8080 eingehend nur von sg-alb.",
      "activeNodes": ["pub", "app"],
      "activeEdge": "pub->app",
      "states": { "app": "Nur ausgehend über NAT GW" },
      "badge": "Security Groups sind zustandsbehaftet (Rückverkehr automatisch erlaubt)"
    },
    {
      "label": "4. Die Datenbank in isolierten privaten Subnetzen abschotten",
      "note": "DB-Subnetze haben keine Internetroute; sg-db akzeptiert Port 5432 ausschließlich von sg-web. Nutzen Sie VPC Endpoints, wenn private Subnetze S3 oder DynamoDB ohne Internetweg erreichen müssen.",
      "activeNodes": ["app", "db"],
      "activeEdge": "app->db",
      "states": { "db": "Keine Internetroute" },
      "badge": "Defense in Depth: privates Routing + verkettete Security Groups"
    }
  ]
}
```

## Security Groups gegen Network ACLs (CLF-C02-Pflichttabelle)

| Merkmal | Security Group | Network ACL (NACL) |
|---|---|---|
| **Hängt an** | **Instanz / ENI** | **Subnetz** |
| **Zustand** | **Zustandsbehaftet** (Rückverkehr automatisch erlaubt) | **Zustandslos** (ephemere Rückports müssen explizit erlaubt werden) |
| **Regeltypen** | **Nur Allow-Regeln** (kein explizites IP-Deny möglich) | **Allow- UND Deny-Regeln** |
| **Auswertungsreihenfolge** | Bewertet **alle Regeln** gemeinsam | Bewertet in **aufsteigender Regelnummer** (erster Treffer gewinnt) |
| **Standardverhalten** | Neue SG blockiert alle eingehenden, erlaubt alle ausgehenden | Standard-NACL erlaubt allen eingehenden und ausgehenden Verkehr |

## Dienste für VPC-Vernetzung, DNS und Edge

| Dienst | Umfang / Schicht | Hauptaufgabe |
|---|---|---|
| **VPC Peering** | Private 1:1-Verbindung zwischen zwei VPCs | Privates Routing mit niedriger Latenz (**nicht transitiv**: A-B und B-C verbindet nicht A-C) |
| **AWS Transit Gateway** | Zentraler regionaler Netzwerkhub | Verbindet Dutzende oder Hunderte VPCs sowie lokale VPN-/Direct-Connect-Leitungen ohne unübersichtliches Mesh |
| **VPC Endpoints / AWS PrivateLink** | Private AWS-Backbone-Verbindung | S3, DynamoDB oder Partnerdienste privat ohne IGW oder NAT Gateway erreichen |
| **Amazon Route 53** | Globales DNS und Domain-Registrar | Domainregistrierung, DNS-Routing (einfach, gewichtet, Latenz, Failover, Geolokalisierung) und **Health Checks** |
| **Amazon CloudFront** | HTTP/HTTPS-CDN-Edge-Caching | Cacht Web- und Medieninhalte an Edge Locations nahe globalen Benutzern |
| **AWS Global Accelerator** | Netzwerkschicht (TCP/UDP) mit **2 statischen Anycast-IP-Adressen** | Schnelles, deterministisches globales Routing und sofortiges Failover über das AWS-Backbone für Nicht-HTTP- oder Fix-IP-Workloads |

Bestätigen Sie VPC-ID und primäres CIDR mit einer eingegrenzten Leseabfrage:

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

## Den gesamten Pfad diagnostizieren, bevor eine Regel geändert wird

Das CLI-Beispiel ist eine bewusst schmale Inventarabfrage. Es bestätigt eine VPC-ID, ihr primäres CIDR und ihren Zustand in `eu-west-1`. Es zeigt weder vorhandene Subnetze noch zugeordnete Routing-Tabellen, Security-Group-Regeln oder DNS-Auflösung. Eine als `available` gemeldete VPC kann dennoch eine unerreichbare Datenbank enthalten. Machen Sie aus diesem Ergebnis keine Aussage, dass das Portal erreichbar sei.

Verfolgen Sie bei einem Timeout im Portal den Pfad vom Aufrufer bis zur Datenbank und sammeln Sie Belege an jeder Grenze. Prüfen Sie zuerst, ob `portal.example.com` auf den erwarteten öffentlichen Endpunkt auflöst und ob Route-53-Health-Checks oder Failover-Einträge das richtige Ziel tragen. Identifizieren Sie danach das Subnetz des Load Balancers und dessen Routing-Tabelle. Ein öffentliches Subnetz benötigt eine Route zum Internet Gateway und einen passenden öffentlichen Adresspfad. Ein privates Anwendungssubnetz nutzt oft ein NAT Gateway für ausgehende Paketupdates, doch diese Route lässt das Internet keine Verbindung zur Anwendung aufbauen. Das Datenbanksubnetz benötigt keine öffentliche Route.

Prüfen Sie anschließend die Sicherheitskontrollen für das exakte Fünf-Tupel: Quelladresse, Quellport, Zieladresse, Zielport und Protokoll. Die Security Group an der Datenbank-ENI sollte TCP 5432 von der Anwendungs-Security-Group erlauben. Security Groups sind zustandsbehaftet, sodass Rückverkehr automatisch verfolgt wird. Eine Network ACL ist zustandslos und hängt am Subnetz, weshalb ihre geordneten Ein- und Ausgangsregeln Hin- und Rückpakete zulassen müssen. Eine benutzerdefinierte ACL, die Port 5432 eingehend erlaubt aber den Rückweg sperrt, erzeugt weiterhin Timeouts. Die NACL ersetzt nicht das enge Einstellen der Datenbank-Security-Group.

Nutzen Sie Beobachtungen zur Ursachenabgrenzung. Liefert DNS eine falsche Adresse, hilft keine Routing-Änderung. Erreichen Pakete den Load Balancer nie, prüfen Sie öffentliche Route, Adresszuweisung und eingehende Subnetz-ACL. Ist der Load Balancer gesund, die App erreicht aber TCP 5432 nicht, prüfen Sie App-zu-DB-Route, beide Security Groups, NACL-Rückports und den Datenbank-Listener. Dokumentieren Sie Zeitstempel sowie Quell- und Zielangaben. Ein erfolgreicher TCP-Handshake beweist Transportereichbarkeit, aber weder gültige Datenbank-Anmeldedaten noch fehlerfreie Abfragen.

Erfassen Sie vor einer Änderung die aktuelle Routing-Tabellen-Zuordnung und Regelreihenfolge. Nehmen Sie jeweils nur eine freigegebene Änderung vor und wiederholen Sie denselben Test von derselben Quelle. Verschlechtert sich das Ergebnis, machen Sie genau diese Änderung rückgängig, statt pauschal alle Eingänge zu öffnen. Vermeiden Sie `0.0.0.0/0` für Datenbankadministration als Abkürzung bei der Fehlersuche. Eine zu breite Regel verdeckt die echte Ursache und öffnet einen Dienst für fremde Quellen. Dokumentieren Sie nach der Behebung die blockierende Kontrolle und ergänzen Sie eine Regressionsprüfung.

Notieren Sie im Änderungsprotokoll Client-Subnetz und AZ, aufgelöste Zieladresse, Testzeit, Routing-Tabellen-ID, relevante Security-Group-IDs und NACL-Regelnummern. Vergleichen Sie eine Anfrage vor und nach der Änderung mit demselben Client und Ziel. Ein kurzer Paketmitschnitt oder ein Verbindungsprotokoll zeigt, ob das SYN ankam und eine Antwort zurückkam, ersetzt aber weder Anwendungsauthentifizierung noch Datenbankprüfung. Legen Sie eine klare Abbruchbedingung fest, etwa keinen erfolgreichen Handshake innerhalb von fünf Minuten, und bestimmen Sie den Freigeber für das Rollback. Prüfen Sie nach dem ersten reparierten Pfad ein zweites Subnetz, damit eine Ein-AZ-Korrektur nicht als vollständige Lösung gilt.

:::predict Prüfen Sie vor dem Aufdecken: Ein Sicherheitsingenieur muss alle eingehenden Pakete eines einzelnen missbräuchlichen CIDRs (`203.0.113.0/24`) über ein gesamtes öffentliches Subnetz **explizit blockieren**. Sollte die Deny-Regel in der **Security Group** oder in der **Network ACL** eingetragen werden?
**In der Network ACL.** **Security Groups unterstützen nur Allow-Regeln** und können kein explizites Deny anlegen. **Network ACLs** arbeiten an der Subnetzgrenze und werten nummerierte Allow- und Deny-Regeln in aufsteigender Reihenfolge aus.
:::

:::warning Prüfungsfallen zu VPC und Edge-Netzwerken
- **Annehmen, ein NAT Gateway erlaube eingehende Verbindungen aus dem Internet**: Ein NAT Gateway erlaubt ausschließlich **ausgehend initiierte** Verbindungen.
- **Rückverkehrsregeln bei eigenen Network ACLs vergessen**: NACLs sind **zustandslos**, daher müssen Ein- und Ausgangsregeln für den Rückverkehr übereinstimmen.
- **CloudFront mit Global Accelerator verwechseln**: **CloudFront** cacht HTTP-Inhalte an Edge Locations; **Global Accelerator** liefert **zwei statische IP-Adressen** und routet TCP/UDP über das globale AWS-Netzwerk.
:::

:::exam-lens CLF-C02 Domain 3 (clf-3.5) Prüfpunkte
- Beherrschen Sie VPC-Grundbausteine: **VPC** (1 Region), **Subnetz** (1 AZ), **Internet Gateway** (bidirektionales Internet für öffentliche Subnetze), **NAT Gateway** (nur ausgehendes Internet für private Subnetze) und **VPC Endpoint** (privater Zugang zu AWS-Diensten).
- Beherrschen Sie **Security Groups** (Instanzebene, **zustandsbehaftet**, **nur Allow**) gegen **Network ACLs** (Subnetzebene, **zustandslos**, nummeriertes **Allow + Deny**).
- Trennen Sie **VPC Peering** (nicht transitiv 1:1) von **Transit Gateway** (zentraler Hub) sowie **Route 53** (DNS + Health Checks) von **CloudFront** (CDN-Cache) und **Global Accelerator** (statische IPs über das AWS-Netz).
:::
