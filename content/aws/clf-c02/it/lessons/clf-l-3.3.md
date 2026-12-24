---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: it
title: "Calcolo su AWS: EC2, container, Lambda, Auto Scaling e load balancer"
summary: "Famiglie di istanze EC2, quando usare container o serverless, come lavorano insieme Auto Scaling ed Elastic Load Balancing e le opzioni di piattaforma più semplici."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Modernizzazione del calcolo per una piattaforma media
Una società media sta dismettendo vecchi server che ospitano tre carichi molto diversi: un front end web il cui traffico triplica a pranzo e crolla quasi a zero di notte, un batch notturno di transcodifica video da 2 ore ad alta CPU e un breve script che ridimensiona le immagini caricate dagli editor qualche centinaio di volte al giorno. Abbinare ogni carico alla giusta famiglia **Amazon EC2**, **Auto Scaling + Elastic Load Balancing**, **Container/Fargate** o **AWS Lambda** elimina gli allarmi notturni e i costi di calcolo inattivo.
:::

## Come collaborano Elastic Load Balancing, EC2 Auto Scaling e Lambda

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Abbinare Application Load Balancer con EC2 Auto Scaling e AWS Lambda guidata da eventi",
  "caption": "Sito media illustrativo. Un Application Load Balancer controlla i target web, un gruppo Auto Scaling mantiene la capacità e i caricamenti S3 attivano una Lambda Event Function.",
  "trademark": "Diagramma architetturale originale di OpenCert Academy basato sulla documentazione AWS. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "nodes": [
    { "id": "alb", "role": "Layer 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Min 2 / Max 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "Trigger eventi", "label": "Bucket upload S3" },
    { "id": "lam", "role": "Event Function on-demand", "label": "AWS Lambda Resize" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "target registrati" },
    { "from": "asg", "to": "s3", "label": "editor carica immagine" },
    { "from": "s3", "to": "lam", "label": "invocazione evento" }
  ],
  "steps": [
    {
      "label": "1. Instradare traffico HTTP sui target sani (Elastic Load Balancing)",
      "note": "Un Application Load Balancer instrada richieste HTTP per host o percorso. Normalmente invia ai target sani. Se tutti i target registrati di un gruppo falliscono gli health check nelle zone abilitate, il load balancer può passare in fail open.",
      "activeNodes": ["alb"],
      "states": { "alb": "Health check attivi" },
      "badge": "ELB distribuisce il traffico; Auto Scaling cambia il numero di istanze"
    },
    {
      "label": "2. Scalare a pranzo e autoriparare guasti (EC2 Auto Scaling)",
      "note": "Il gruppo avvia istanze da un template su due Availability Zones. In questo esempio ha minimo 2, massimo 10 e obiettivo CPU separato del 50%. Gli health check del gruppo possono sostituire istanze non sane.",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 istanze" },
      "badge": "Verifichi che ogni istanza sostitutiva diventi sana"
    },
    {
      "label": "3. Ridimensionare un'immagine dopo upload S3 (AWS Lambda)",
      "note": "La notifica di upload invoca la Lambda Event Function on-demand configurata. Il timeout massimo è 30 minuti. Il design paga richieste e durata; il ridimensionamento richiede molto meno del massimo.",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "Pagamento per richiesta e ms" },
      "badge": "La transcodifica di due ore gira come batch separato"
    }
  ]
}
```

## Scegliere la giusta famiglia di istanze EC2

| Famiglia istanza EC2 | Punto di forza hardware | Carichi classici CLF-C02 |
|---|---|---|
| **General purpose** | Bilanciamento di CPU, memoria e rete | Server web, piccoli database, dev/test |
| **Compute optimized** | CPU ad alte prestazioni | Elaborazione batch, **transcodifica video**, server di gioco, modellazione scientifica |
| **Memory optimized** | Elevatissimo rapporto RAM/CPU | Database in memoria, analisi big data in tempo reale |
| **Storage optimized** | Alte IOPS sequenziali su NVMe/SSD locale | Data warehouse, elaborazione log, database transazionali locali pesanti |
| **Accelerated computing** | **GPU** hardware / acceleratori dedicati | Addestramento e inferenza ML, rendering grafico 3D |

## Container, serverless e piattaforme gestite

| Servizio | Cosa fa | Chi gestisce i server sottostanti? |
|---|---|---|
| **Amazon ECS** | Orchestratore container nativo di AWS | Cliente (su EC2) OPPURE AWS (su **Fargate**) |
| **Amazon EKS** | Control plane **Kubernetes** gestito | Cliente (su EC2) OPPURE AWS (su **Fargate**) |
| **AWS Fargate** | **Motore di calcolo serverless** per container su ECS ed EKS (NON è un orchestratore separato) | **AWS** (si definiscono solo CPU/RAM del task) |
| **Amazon ECR** | Registro privato gestito di immagini container | **AWS** |
| **AWS Lambda** | Funzioni serverless guidate da eventi. Le Event Function on-demand girano fino a 30 minuti per invocazione. | AWS gestisce l'infrastruttura di calcolo on-demand |
| **AWS Elastic Beanstalk** | PaaS gestito: carica il codice e AWS crea EC2, ELB e Auto Scaling lasciando visibili le risorse sottostanti | AWS automatizza l'orchestrazione; le risorse restano ispezionabili |
| **Amazon Lightsail** | Server virtuali con pacchetto mensile fisso prevedibile | Siti web semplici e piccole applicazioni |
| **AWS Batch** | Pianificazione dinamica gestita di calcolo batch su scala | AWS fornisce e scala il calcolo per ogni job batch |

## Ispezionare separatamente capacità web e salute dei target

La sandbox del team media ha già un gruppo Auto Scaling chiamato `web-asg`. Usi account confermato e `eu-west-1` per entrambe le letture. Il primo comando mostra capacità, stati del ciclo di vita e target group collegati; il secondo verifica se il load balancer può usare ciascuna istanza.

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

Il ticket prevede capacità desiderata 2, minimo 2 e massimo 10. Se la prima lettura mostra due istanze `InService`, ma la seconda mostra una `healthy` con motivo nullo e una `unhealthy` con `Target.ResponseCodeMismatch`, il controllo fallisce. Verifichi percorso health check e risposta HTTP dell'app prima di approvare il rilascio. Un risultato nullo sulla prima lettura richiede di controllare account, Regione e nome. Se tutti i target falliscono gli health check, il load balancer può passare in fail open: usi un controllo applicativo separato per verificare l'esperienza reale.

Con health check ELB attivi, Auto Scaling può usare sia la salute del load balancer sia i controlli EC2 predefiniti. La sandbox adotta un periodo di grazia di 600 secondi per consentire l'avvio dell'applicazione. Tale periodo non fa instradare traffico verso un target che non ha ancora superato i controlli iniziali. L'obiettivo CPU richiede una policy separata di target tracking.

## Impostare il timeout della funzione per il carico immagini

La [guida al timeout di AWS Lambda](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) fissa il limite di una Event Function on-demand a 1.800 secondi. Timeout configurato e massimo sono diversi: scelga il valore testando i file tipici e quelli massimi previsti, lasciando margine per letture S3 lente. Un chiamante sincrono può avere un timeout di risposta inferiore. Questo scenario usa notifiche asincrone S3 così chi carica il file non deve attendere.

AWS documenta fino a 90 minuti per invocazioni asincrone ed event source mapping idonei su Lambda Managed Instances (esclusi Amazon MQ e Amazon DocumentDB; le invocazioni sincrone restano limitate a 30 minuti). La transcodifica da due ore supera entrambi i limiti: AWS Batch è la soluzione concettualmente più adatta.

La funzione immagini usa calcolo on-demand ordinario: richieste e durata generano i costi. Provisioned Concurrency ha un addebito separato mentre è configurata. Scriva le immagini ridimensionate in un bucket separato o usi un filtro prefisso, come indicato nella [guida AWS alle notifiche S3](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html), per evitare invocazioni ricorsive.

## Verificare la scelta di calcolo con una piccola prova di accettazione

Per il front end web, l'Application Load Balancer è il punto di ingresso delle richieste e il gruppo Auto Scaling gestisce la capacità EC2. Il gruppo può avviare e registrare istanze su entrambe le Availability Zones selezionate, sostituire un'istanza quando gli health check segnalano un problema e regolare la capacità entro il minimo e il massimo configurati. L'ALB non crea capacità EC2 da solo; il gruppo Auto Scaling non instrada richieste HTTP per host o percorso. Il launch template fornisce la configurazione dell'istanza mentre il target group registra le destinazioni verso cui il listener invia il traffico. Mantenga queste responsabilità separate nel ticket.

Prima di distribuire in sandbox, verifichi che target group e gruppo Auto Scaling condividano lo stesso account, la stessa VPC e la stessa Regione. Controlli che il listener punti al target group e che il security group dell'istanza consenta le porte di listener e health check dal load balancer. Uno stato EC2 sano non equivale a un target applicativo sano. Registri lo stato di registrazione e di salute dopo che l'istanza raggiunge `InService`; se il target resta non sano, esamini avvio dell'applicazione e percorso health check prima di ampliare l'accesso di rete. L'esempio attuale usa un periodo di grazia di 600 secondi per dare tempo all'avvio: è un valore di scenario, non una raccomandazione universale.

Il conteggio desiderato di due nell'esempio è una capacità iniziale, non una policy automatica di scalabilità CPU. Il minimo impedisce lo scale-in sotto la base dichiarata; il massimo limita la crescita. Per rispondere al picco di mezzogiorno, il proprietario deve configurare e testare separatamente una policy di scaling con segnale e cooldown adeguati. Se non esiste alcuna policy, impostare un massimo di dieci non porta il gruppo a scalare a otto. Quando le richieste del pranzo salgono, verifichi sia il numero di istanze sia i target sani; di notte confermi che lo scale-in non elimini tutta la capacità attiva. L'allarme sugli host sani del load balancer segnala la perdita di target attivi; un controllo applicativo verifica se gli utenti completano l'operazione.

La conversione video di due ore è un carico batch con inizio e registrazione finale definiti. Una singola invocazione Lambda on-demand ordinaria non può girare per due ore: il timeout massimo configurabile è 1.800 secondi, ovvero 30 minuti. Secondo l'eccezione documentata, AWS Lambda Managed Instances consente invocazioni asincrone ed event source mapping idonei fino a 5.400 secondi (90 minuti); Amazon MQ e Amazon DocumentDB sono esclusi e un chiamante sincrono può interrompere l'attesa prima. Novanta minuti restano comunque inferiori al lavoro di due ore. AWS Batch è una scelta concettualmente più adatta per un job CPU-intensivo pianificato perché gestisce la pianificazione del calcolo batch anziché tenere aperta una funzione a eventi.

Per poche centinaia di upload giornalieri distribuiti nell'arco della giornata, un evento S3 può invocare Lambda on-demand senza mantenere un server EC2 sempre in ascolto. Mantenga separati input e output (o applichi un filtro di prefisso in ingresso) affinché le scritture della funzione non generino un'altra invocazione. Dimensioni il timeout su file grandi realistici e letture lente, non solo su una media. Se un evento arriva durante un errore transitorio, adotti nomi di output idempotenti e una corretta gestione dei tentativi per evitare duplicati confusi.

L'operatore può confermare le configurazioni con comandi `describe` di sola lettura prima di approvare una modifica. Per un gruppo esistente controlli capacità desiderata, minima e massima, target group collegati e stati istanza; per il target group ALB verifichi target health e codici motivo; per la funzione immagini controlli timeout e memoria rispetto alle metriche di durata ed errore. Una prova di configurazione verde non dimostra da sola un upload riuscito: testi un'unica immagine innocua e mantenga separate le prove della transcodifica di due ore da quelle sulle immagini.

La distinzione d'esame riguarda responsabilità e adeguatezza, non la gestione di una flotta produttiva. EC2 offre pieno controllo sulla macchina virtuale con gestione dell'OS guest; i container impacchettano le app ed ECS o EKS li orchestrano; Fargate fornisce calcolo container serverless senza orchestrazione; Lambda esegue codice guidato da eventi senza gestire server; Elastic Beanstalk automatizza distribuzioni comuni mantenendo visibili le risorse; Lightsail offre pacchetti semplici e AWS Batch pianifica lavori batch. Scelga sempre l'opzione più semplice adatta a durata, pattern di eventi, controllo e tempo di inattività previsto.

:::predict Preveda prima di controllare: un team vuole eseguire microservizi containerizzati su **Amazon ECS** senza gestire, patchare o dimensionare host EC2 sottostanti. Quale motore di calcolo AWS deve abbinare a ECS?
**AWS Fargate.** Fargate è il **motore di calcolo serverless** per container su **Amazon ECS** o **Amazon EKS**: si specificano CPU e memoria per task e AWS gestisce tutta l'infrastruttura host sottostante.
:::

:::warning Trappole comuni d'esame sul calcolo
- **Inserire la transcodifica da due ore in una sola invocazione Event Function**: usi un job batch o divida il lavoro in unità più brevi e riprendibili.
- **Confondere Auto Scaling con Elastic Load Balancing**: **Auto Scaling** aggiunge, rimuove o sostituisce istanze; **ELB** distribuisce il traffico tra istanze sane.
- **Definire Fargate un orchestratore**: **ECS** ed **EKS** orchestrano i container; **Fargate** è il motore serverless che li esegue senza host EC2.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.3)
- Associ tutte le **cinque famiglie EC2**: General purpose, Compute optimized, Memory optimized, Storage optimized e Accelerated computing (GPU).
- Distingua **ECS** (orchestrazione container), **EKS** (Kubernetes gestito), **Fargate** (calcolo container serverless), **ECR** (registro immagini) e **Lambda** (funzioni guidate da eventi).
- Separi **Application Load Balancer** (L7 HTTP/HTTPS), **Network Load Balancer** (L4 TCP/UDP, IP statici) e **Gateway Load Balancer** (appliance di ispezione di terze parti), oltre a **Elastic Beanstalk**, **Lightsail** e **AWS Batch**.
:::
