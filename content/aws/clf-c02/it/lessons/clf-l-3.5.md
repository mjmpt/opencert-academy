---
id: clf-l-3.5
exam: clf-c02
lang: it
title: "Rete su AWS: VPC, subnet, security group, network ACL e Route 53"
summary: "Come è strutturata una VPC, come il traffico raggiunge subnet pubbliche e private, la differenza tra security group con stato e network ACL senza stato, e come DNS e servizi di edge instradano gli utenti."
---

## Scenario

Un'azienda SaaS sta spostando il portale clienti su AWS. I server web devono essere raggiungibili da internet tramite un load balancer. Il database non deve mai essere raggiungibile da internet. I server di database hanno comunque bisogno di scaricare le patch del sistema operativo. Il team di sicurezza vuole anche bloccare un intervallo di IP ostili su tutta la subnet web, dopo un attacco il mese scorso, e il team di prodotto vuole che i clienti raggiungano il portale su `portal.example.com` con failover automatico se il sito principale non è disponibile. L'ingegnere di rete disegna il progetto prima che inizi il ticket di realizzazione.

## Cosa è necessario sapere

### Amazon VPC

Una **virtual private cloud (VPC)** è una rete virtuale isolata logicamente in una Regione, con un intervallo di indirizzi IP scelto dall'utente, per esempio `10.0.0.0/16`. Al suo interno si creano **subnet**, ciascuna con una parte dell'intervallo. **Ogni subnet risiede in una sola Availability Zone**, quindi un progetto altamente disponibile usa subnet in almeno due AZ.

| Componente | Ruolo |
|---|---|
| **Subnet** | Un intervallo di indirizzi IP in una AZ in cui collocare le risorse |
| **Route table** | Regole che decidono dove va il traffico di una subnet |
| **Internet gateway** | Collega la VPC a internet in entrambe le direzioni |
| **NAT gateway** | Permette alle istanze nelle subnet private di avviare connessioni verso internet in uscita, bloccando le connessioni avviate dall'esterno |
| **VPC endpoint** | Connessione privata dalla VPC a servizi AWS come S3, senza passare da internet |

### Subnet pubbliche e private

- Una **subnet pubblica** ha un percorso verso un internet gateway. Vi vanno i load balancer e i bastion host.
- Una **subnet privata** non ha percorsi verso un internet gateway. Vi vanno i server applicativi e i database. Se hanno bisogno di accesso in uscita, per esempio per scaricare le patch, la loro route table invia il traffico internet a un NAT gateway in una subnet pubblica.

### Security group e network ACL

| | Security group | Network ACL |
|---|---|---|
| Si applica a | Istanza o interfaccia di rete | Subnet |
| Stato | **Con stato**: il traffico di risposta è consentito automaticamente | **Senza stato**: il traffico di risposta richiede una regola propria |
| Regole | Solo regole di consenso | Regole di consenso e di rifiuto |
| Valutazione | Tutte le regole valutate insieme | Regole valutate in ordine numerico, vince la prima corrispondenza |
| Predefinito | Nuovo gruppo: nessun traffico in entrata, tutto in uscita consentito | La ACL predefinita consente tutto il traffico in entrata e in uscita |
| Uso tipico | "Il database accetta la porta 5432 solo dal security group web" | "Rifiutare 203.0.113.0/24 per tutta la subnet" |

I security group sono il controllo principale. Le network ACL aggiungono uno strato a livello di subnet, per esempio per rifiutare un intervallo di indirizzi, cosa che i security group non possono fare perché non hanno regole di rifiuto.

### Collegamento tra reti

- Il **VPC peering** collega in modo privato due VPC. Il peering non è transitivo: se A è in peering con B e B con C, A non può raggiungere C passando da B.
- **AWS Transit Gateway** funge da hub che collega molte VPC e reti on-premises.
- **AWS Site-to-Site VPN** e **AWS Direct Connect** collegano un data center o un ufficio ad AWS, trattati nella lezione sulla distribuzione.
- **AWS PrivateLink** espone un servizio in modo privato ad altre VPC.

### DNS e rete di edge

- **Amazon Route 53** è un servizio DNS altamente disponibile. Registra i nomi di dominio, risponde alle query DNS ed esegue **controlli di integrità**. Le politiche di instradamento includono semplice, ponderato, basato sulla latenza, failover e geolocalizzazione.
- **Amazon CloudFront** è la rete di distribuzione dei contenuti che memorizza i contenuti nelle edge location.
- **AWS Global Accelerator** fornisce all'applicazione due **indirizzi IP statici** e invia il traffico degli utenti sulla rete globale di AWS fino all'endpoint integro più vicino. Aiuta le applicazioni non HTTP e gli utenti che hanno bisogno di indirizzi IP fissi.

| Servizio | Opera a | Ideale per |
|---|---|---|
| Route 53 | DNS | Nomi, failover basato sullo stato di salute, instradamento per latenza |
| CloudFront | Cache HTTP ai margini della rete | Contenuti web statici e dinamici vicini agli utenti |
| Global Accelerator | Livello di rete, IP anycast statici | Failover rapido tra Regioni, applicazioni TCP o UDP |

## Come funziona nella pratica

L'ingegnere di rete documenta la struttura.

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Subnet            AZ          CIDR          Route 0.0.0.0/0 to   Holds
public-a          eu-west-1a  10.0.0.0/24   internet gateway     ALB, NAT gateway
public-b          eu-west-1b  10.0.1.0/24   internet gateway     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT gateway          web servers
app-b             eu-west-1b  10.0.11.0/24  NAT gateway          web servers
db-a              eu-west-1a  10.0.20.0/24  none                 database primary
db-b              eu-west-1b  10.0.21.0/24  none                 database standby

Security groups
  sg-alb   inbound 443 from 0.0.0.0/0
  sg-web   inbound 8080 from sg-alb only
  sg-db    inbound 5432 from sg-web only
Network ACL on public subnets
  rule 90  deny all from 203.0.113.0/24
  rule 100 allow all (default behavior kept)
```

### Perché il database è sicuro

Le subnet del database non hanno alcun percorso verso internet, quindi nulla su internet può raggiungerle. Anche all'interno della VPC, il security group del database accetta la porta 5432 solo dalle istanze del security group web. Due livelli indipendenti proteggono il database. I server web nelle subnet applicative scaricano le patch tramite il NAT gateway, ma nessuno dall'esterno può avviare una connessione verso di loro.

### Blocco dell'intervallo ostile

I security group non possono rifiutare, quindi l'ingegnere aggiunge la regola 90 alla network ACL delle subnet pubbliche. Poiché le regole delle ACL vengono valutate in ordine, il rifiuto alla regola 90 si applica prima del consenso alla regola 100.

### DNS con failover

In Route 53 l'ingegnere crea un record di failover per `portal.example.com`. Il record primario punta al load balancer in eu-west-1 con un controllo di integrità; il secondario punta a una pagina statica di manutenzione in un'altra Regione. Se il controllo di integrità fallisce, Route 53 risponde con il secondario.

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

L'ingegnere esegue questo comando dopo la realizzazione per confermare che solo le subnet pubbliche instradano verso l'internet gateway.

## Errori comuni

- **Collocare un database in una subnet pubblica "per comodità".** Usare subnet private e riferimenti ai security group.
- **Aspettarsi che un security group rifiuti un intervallo IP.** I security group consentono soltanto; per rifiutare serve una network ACL.
- **Dimenticare il traffico di risposta in una network ACL.** Le ACL sono senza stato; consentire l'intervallo di porte effimere per le risposte.
- **Pensare che un NAT gateway permetta a internet di raggiungere le istanze private.** Consente solo connessioni in uscita.
- **Dare per scontato che il VPC peering sia transitivo.** Per connessioni a hub tra molte VPC usare Transit Gateway.

## Focus sull'esame

- Descrivere VPC, subnet, route table, internet gateway e NAT gateway.
- Distinguere i security group (con stato, a livello di istanza, solo consenso) dalle network ACL (senza stato, a livello di subnet, consenso e rifiuto).
- Collocare correttamente le risorse in subnet pubbliche o private.
- Sapere che Route 53 gestisce DNS, registrazione dei domini e instradamento basato sullo stato di salute.
- Scegliere CloudFront o Global Accelerator per la distribuzione di edge e l'instradamento globale rapido.

## Riepilogo

- Una VPC è una rete isolata in una Regione; ogni subnet risiede in una sola Availability Zone.
- Le subnet pubbliche instradano verso un internet gateway; le subnet private usano un NAT gateway solo per l'accesso in uscita.
- I security group sono firewall con stato che consentono soltanto, a livello di istanza; le network ACL sono regole di subnet senza stato, con rifiuto.
- Il VPC peering collega due VPC; Transit Gateway collega molte reti tramite un hub.
- Route 53 gestisce DNS e failover; CloudFront memorizza nella cache ai margini della rete; Global Accelerator fornisce IP statici sulla rete AWS.
