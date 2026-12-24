---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: it
title: "Networking su AWS: VPC, subnet, Security Groups, Network ACLs e Route 53"
summary: "Com'è strutturata una VPC, come il traffico raggiunge subnet pubbliche e private, la differenza tra Security Groups stateful e Network ACLs stateless e come DNS e servizi edge instradano gli utenti."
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

:::brief Progettazione architettura VPC per un portale SaaS
Un'azienda SaaS sta costruendo la propria VPC di produzione in `eu-west-1` con quattro regole ferme: i clienti raggiungono `portal.example.com` con failover DNS automatico, un intervallo IP ostile (`203.0.113.0/24`) deve essere bloccato esplicitamente al perimetro della subnet, i server web si trovano in subnet private scaricando patch del sistema operativo in uscita e il database PostgreSQL non ha alcuna esposizione a internet. Stratificare **Route 53**, **subnet pubbliche e private**, **NAT Gateway**, **Network ACLs** e **Security Groups** soddisfa ogni requisito con chiarezza.
:::

## Seguire il traffico attraverso un'architettura Amazon VPC

Una **Amazon VPC** copre una singola **Regione AWS** con un blocco CIDR scelto (come `10.0.0.0/16`), suddiviso in **subnet** in cui **ogni subnet risiede esattamente in una Availability Zone**.

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Come Route 53, IGW, Network ACLs, Security Groups e NAT Gateway proteggono un'app a 3 livelli",
  "caption": "Route 53 risolve il nome host verso l'ALB pubblico configurato. L'Internet Gateway trasporta il traffico pubblico, le Network ACLs filtrano ai confini della subnet e i Security Groups stateful limitano l'accesso da ALB ad applicazione e database. I server privati possono aprire connessioni in uscita tramite il NAT Gateway.",
  "trademark": "Diagramma architetturale originale di OpenCert Academy basato sulla documentazione AWS. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "nodes": [
    { "id": "r53", "role": "DNS globale", "label": "Route 53 + IGW" },
    { "id": "pub", "role": "Subnet pubblica", "label": "NACL + ALB + NAT GW" },
    { "id": "app", "role": "Subnet privata", "label": "Livello App (SG consente ALB)" },
    { "id": "db", "role": "Subnet isolata", "label": "Livello DB (solo porta 5432)" }
  ],
  "edges": [
    { "from": "r53", "to": "pub", "label": "HTTPS 443" },
    { "from": "pub", "to": "app", "label": "SG a SG 8080" },
    { "from": "app", "to": "db", "label": "SG a SG 5432" }
  ],
  "steps": [
    {
      "label": "1. Risolvere portal.example.com con failover basato su health check (Route 53 + IGW)",
      "note": "Route 53 restituisce la risposta DNS configurata per l'ALB. Quando il primario fallisce la valutazione di salute, il failover può restituire il record secondario. I client si connettono all'ALB pubblico tramite l'Internet Gateway (IGW).",
      "activeNodes": ["r53"],
      "states": { "r53": "Health check = Sano" },
      "badge": "Le subnet pubbliche hanno una rotta 0.0.0.0/0 -> IGW"
    },
    {
      "label": "2. Negare esplicitamente un CIDR ostile al bordo della subnet (Network ACL)",
      "note": "Poiché i Security Groups supportano solo regole Allow, aggiunga la regola stateless 90 (Deny 203.0.113.0/24) prima della regola 100 (Allow all) sulle subnet pubbliche che ospitano ALB e NAT Gateway.",
      "activeNodes": ["r53", "pub"],
      "activeEdge": "r53->pub",
      "states": { "pub": "Regola 90 blocca attaccante" },
      "badge": "Le NACL sono stateless, a livello subnet, numerate e supportano Deny esplicito"
    },
    {
      "label": "3. Concatenare Security Groups stateful e instradare patch via NAT Gateway",
      "note": "La subnet privata applicativa non ha rotta diretta verso l'IGW. La sua rotta 0.0.0.0/0 punta al NAT Gateway per consentire connessioni in uscita come gli aggiornamenti OS. Il NAT Gateway non filtra per scopo. sg-web consente in ingresso 8080 solo da sg-alb.",
      "activeNodes": ["pub", "app"],
      "activeEdge": "pub->app",
      "states": { "app": "Solo uscita via NAT GW" },
      "badge": "I Security Groups sono stateful (traffico di ritorno consentito automaticamente)"
    },
    {
      "label": "4. Isolare il database in subnet private senza accesso internet",
      "note": "Le subnet DB non hanno alcuna rotta verso internet; sg-db accetta la porta 5432 esclusivamente da sg-web. Usi VPC Endpoints quando le subnet private devono raggiungere S3 o DynamoDB senza passare da internet.",
      "activeNodes": ["app", "db"],
      "activeEdge": "app->db",
      "states": { "db": "Zero rotte internet" },
      "badge": "Difesa in profondità: routing privato + Security Groups concatenati"
    }
  ]
}
```

## Security Groups contro Network ACLs (tabella essenziale CLF-C02)

| Caratteristica | Security Group | Network ACL (NACL) |
|---|---|---|
| **Si applica a** | **Istanza / ENI** | **Subnet** |
| **Stato** | **Stateful** (traffico di ritorno consentito automaticamente) | **Stateless** (occorre consentire esplicitamente le porte effimere di ritorno) |
| **Tipi di regole** | **Solo regole Allow** (impossibile negare esplicitamente un IP) | **Regole Allow E Deny** |
| **Ordine di valutazione** | Valuta **tutte le regole** insieme | Valuta in **ordine numerico crescente** (vince la prima corrispondenza) |
| **Comportamento predefinito** | Un nuovo SG nega tutto l'ingresso e consente tutta l'uscita | La NACL predefinita consente tutto l'ingresso e tutta l'uscita |

## Servizi di rete tra VPC, DNS ed Edge

| Servizio | Ambito / livello | Compito principale |
|---|---|---|
| **VPC Peering** | Collegamento privato 1:1 tra due VPC | Routing privato a bassa latenza (**non transitivo**: A-B e B-C non collega A-C) |
| **AWS Transit Gateway** | Hub di rete regionale centrale | Collega decine o centinaia di VPC e collegamenti locali VPN/Direct Connect senza mesh complessi |
| **VPC Endpoints / AWS PrivateLink** | Connessione privata sul backbone AWS | Raggiungere S3, DynamoDB o servizi partner in privato senza IGW né NAT Gateway |
| **Amazon Route 53** | DNS globale e registrar di domini | Registrazione domini, routing DNS (semplice, pesato, latenza, failover, geolocalizzazione) e **health check** |
| **Amazon CloudFront** | Caching CDN HTTP/HTTPS al bordo | Memorizza in cache contenuti web e media nelle Edge Location vicino agli utenti globali |
| **AWS Global Accelerator** | Livello rete (TCP/UDP) con **2 indirizzi IP anycast statici** | Routing globale rapido e deterministico con failover istantaneo sul backbone AWS per carichi non HTTP o IP fissi |

Confermi l'identità della VPC e il CIDR primario con una lettura mirata:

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

## Diagnosticare l'intero percorso prima di modificare una regola

L'esempio CLI è una lettura di inventario volutamente ristretta. Conferma un ID VPC, il blocco CIDR primario e lo stato in `eu-west-1`. Non mostra quali subnet esistano, quale tabella di routing sia associata, se un Security Group consenta la sorgente o se il DNS risolva l'endpoint previsto. Una VPC segnalata come `available` può comunque contenere un database irraggiungibile.

In caso di timeout del portale, segua il percorso dal chiamante fino al database raccogliendo prove a ogni confine. Verifichi prima che `portal.example.com` risolva l'endpoint pubblico atteso e che gli health check o record failover di Route 53 puntino al target corretto. Esamini poi la subnet del load balancer e la tabella di routing associata: una subnet pubblica richiede una rotta verso l'Internet Gateway, mentre una subnet applicativa privata usa un NAT Gateway solo per connessioni avviate in uscita. La subnet database non deve avere rotte pubbliche.

Verifichi poi i controlli di sicurezza per la quintupla esatta: indirizzo sorgente, porta sorgente, indirizzo destinazione, porta destinazione e protocollo. Il Security Group sull'ENI del database deve consentire TCP 5432 dal Security Group applicativo. Essendo i Security Groups stateful, le risposte sono tracciate automaticamente. Una Network ACL è invece stateless e associata alla subnet, quindi regole in ingresso e in uscita devono consentire sia andata sia ritorno.

Usi l'osservazione per distinguere le cause probabili. Se il DNS restituisce un indirizzo errato, cambiare una rotta non risolve il problema. Se il load balancer è sano ma l'app non apre TCP 5432, controlli rotta app-database, entrambi i Security Groups, porte di ritorno NACL e stato del listener del database. Un handshake TCP riuscito prova la raggiungibilità di trasporto, non la validità delle credenziali o della query.

Prima di ogni modifica catturi l'associazione attuale delle tabelle di routing e l'ordine delle regole. Applichi una sola modifica approvata per volta e ripeta lo stesso test dalla stessa sorgente. Eviti `0.0.0.0/0` per amministrare database come scorciatoia diagnostica. Annoti nel registro della finestra di modifica subnet e AZ client, indirizzo risolto, ora del test, ID tabella di routing, ID Security Groups e numeri delle regole NACL, e verifichi una seconda subnet dopo la prima correzione.

:::predict Preveda prima di controllare: un ingegnere di sicurezza deve **bloccare esplicitamente** tutti i pacchetti in ingresso da un singolo CIDR abusivo (`203.0.113.0/24`) su un'intera subnet pubblica. Deve aggiungere la regola Deny nel **Security Group** o nella **Network ACL**?
**Nella Network ACL.** I **Security Groups supportano solo regole Allow** e non possono creare Deny espliciti. Le **Network ACLs** operano al confine della subnet e valutano regole numerate Allow e Deny in ordine crescente.
:::

:::warning Trappole d'esame su VPC ed Edge Networking
- **Pensare che un NAT Gateway consenta connessioni avviate da internet verso istanze private**: il NAT Gateway consente esclusivamente connessioni **avviate in uscita**.
- **Dimenticare le regole per il traffico di ritorno nelle Network ACLs personalizzate**: le NACL sono **stateless**, quindi sia le regole in ingresso sia quelle di ritorno in uscita devono corrispondere.
- **Confondere CloudFront con Global Accelerator**: **CloudFront** memorizza in cache contenuti HTTP nelle Edge Location; **Global Accelerator** fornisce **due indirizzi IP statici** e instrada traffico TCP/UDP sulla rete globale AWS.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.5)
- Padroneggi i mattoni VPC: **VPC** (1 Regione), **Subnet** (1 AZ), **Internet Gateway** (internet bidirezionale per subnet pubblica), **NAT Gateway** (internet solo in uscita per subnet privata) e **VPC Endpoint** (accesso privato ai servizi AWS).
- Padroneggi **Security Groups** (livello istanza, **stateful**, **solo Allow**) contro **Network ACLs** (livello subnet, **stateless**, **Allow + Deny** numerati).
- Separi **VPC Peering** (1:1 non transitivo) da **Transit Gateway** (hub centrale), e **Route 53** (DNS + health check) da **CloudFront** (cache CDN) e **Global Accelerator** (IP statici sulla rete AWS).
:::
