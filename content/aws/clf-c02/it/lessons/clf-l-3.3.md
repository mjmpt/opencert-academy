---
id: clf-l-3.3
exam: clf-c02
lang: it
title: "Calcolo su AWS: EC2, container, Lambda, Auto Scaling e load balancer"
summary: "Famiglie di istanze EC2, quando usare container o serverless, come lavorano insieme Auto Scaling ed Elastic Load Balancing, e le opzioni di piattaforma più semplici."
---

## Scenario

Un'azienda di media gestisce tre carichi di lavoro su server datati. Un front end web ha un traffico che triplica ogni giorno all'ora di pranzo e scende quasi a zero di notte. Un job notturno di transcodifica video richiede CPU potenti per circa due ore. Un piccolo codice ridimensiona ogni immagine caricata dagli editor, qualche centinaio di volte al giorno. I server devono essere sostituiti e l'architetto ha un ticket: "Scegliere l'opzione di calcolo AWS giusta per ogni carico di lavoro e far sì che il front end web sopravviva al guasto di un server senza che nessuno venga chiamato di notte."

## Cosa è necessario sapere

### Amazon EC2

**Amazon Elastic Compute Cloud (Amazon EC2)** fornisce server virtuali chiamati **istanze**. Si sceglie una **Amazon Machine Image (AMI)** con il sistema operativo, un **tipo di istanza** con CPU e memoria, lo storage, una rete e un gruppo di sicurezza. Si gestisce il sistema operativo e tutto ciò che vi gira sopra. EC2 è adatto ai carichi di lavoro che richiedono pieno controllo, un sistema operativo specifico o software che si aspetta un server.

### Famiglie di istanze

I tipi di istanza sono raggruppati in famiglie in base al loro punto di forza.

| Famiglia | Punto di forza | Carichi di lavoro tipici |
|---|---|---|
| **Uso generico** | Equilibrio tra CPU, memoria e rete | Server web, database piccoli, sviluppo |
| **Ottimizzate per il calcolo** | Alte prestazioni CPU | Elaborazione batch, codifica video, server di giochi, modellazione scientifica |
| **Ottimizzate per la memoria** | Memoria ampia per insiemi di dati tenuti in memoria | Database in memoria, analisi dei big data in tempo reale |
| **Ottimizzate per lo storage** | I/O su disco locale elevato e veloce | Data warehouse, elaborazione dei log, grandi database transazionali |
| **Calcolo accelerato** | GPU o altri acceleratori hardware | Machine learning, rendering grafico, elaborazione video |

Il job di transcodifica si adatta a un'istanza ottimizzata per il calcolo. Il front end web si adatta a un'istanza ad uso generico.

### Container

Un container racchiude un'applicazione con le sue librerie, così funziona allo stesso modo ovunque. AWS offre:

- **Amazon Elastic Container Service (Amazon ECS)**: il servizio di orchestrazione dei container di AWS.
- **Amazon Elastic Kubernetes Service (Amazon EKS)**: Kubernetes gestito, per i team che già usano Kubernetes o ne vogliono l'ecosistema.
- **AWS Fargate**: un motore di calcolo serverless per container su ECS ed EKS. Si definiscono CPU e memoria per ogni task e non si gestiscono le istanze EC2 sottostanti.
- **Amazon Elastic Container Registry (Amazon ECR)**: archivia le immagini dei container.

Con ECS o EKS si possono eseguire container su istanze EC2 gestite direttamente, oppure su Fargate, dove AWS gestisce i server.

### Calcolo serverless: AWS Lambda

**AWS Lambda** esegue il codice senza necessità di predisporre o gestire server. Una funzione si avvia quando arriva un evento, come il caricamento di un file su S3, una chiamata API o una pianificazione. Lambda scala eseguendo più copie in parallelo, e si paga in base al numero di richieste e al tempo di calcolo utilizzato. Le Lambda Event Functions on demand supportano fino a 30 minuti per invocazione. Con Lambda Managed Instances, le invocazioni asincrone e gli event source mapping compatibili supportano fino a 90 minuti, con l'eccezione dei mapping per Amazon MQ e Amazon DocumentDB. Il limite per le invocazioni sincrone è di 30 minuti. Il codice di ridimensionamento delle immagini è un caso tipico per Lambda: viene eseguito qualche centinaio di volte al giorno e in questa configurazione on demand si paga per le richieste e il tempo di esecuzione.

### Confronto tra le opzioni di calcolo

| Opzione | Chi gestisce | Scalabilità | Ideale per |
|---|---|---|---|
| **EC2** | Sistema operativo, patch, runtime, applicazione | Gruppi di Auto Scaling | Pieno controllo, server a esecuzione prolungata |
| **ECS o EKS su EC2** | Istanze e container | Scalabilità di cluster e servizi | Container con controllo sugli host |
| **Fargate** | Solo i container | Per task | Container senza server da gestire |
| **Lambda** | Solo il codice | Automatica, per richiesta | Attività brevi e guidate da eventi |

### Amazon EC2 Auto Scaling

Un **gruppo di Auto Scaling** mantiene in esecuzione un numero prefissato di istanze integre. Si impostano una capacità minima, una massima e una desiderata. Se un'istanza fallisce un controllo di integrità, il gruppo la sostituisce. Le **politiche di scalabilità** aggiungono o rimuovono istanze, per esempio per mantenere la CPU media vicina al 50 percento. Un **modello di avvio** indica al gruppo quale AMI, quale tipo di istanza e quale gruppo di sicurezza usare.

### Elastic Load Balancing

**Elastic Load Balancing (ELB)** distribuisce il traffico in entrata su target integri in diverse Availability Zone.

| Load balancer | Livello | Uso |
|---|---|---|
| **Application Load Balancer** | HTTP e HTTPS (livello 7) | App web; instradamento in base al percorso o al nome host |
| **Network Load Balancer** | TCP e UDP (livello 4) | Prestazioni molto alte, IP statici, protocolli non HTTP |
| **Gateway Load Balancer** | Traffico di rete verso appliance | Firewall di terze parti e strumenti di ispezione |

Auto Scaling ed ELB lavorano in coppia: il gruppo aggiunge e sostituisce le istanze, e il load balancer invia traffico solo a quelle integre.

### Opzioni di piattaforma più semplici

- **AWS Elastic Beanstalk**: si carica il codice dell'applicazione e il servizio predispone e gestisce per conto proprio istanze, load balancer e Auto Scaling. Si possono comunque vedere e modificare le risorse sottostanti.
- **Amazon Lightsail**: server virtuali semplici con un pacchetto mensile fisso, per piccoli siti web e app semplici.
- **AWS Batch**: esegue job di calcolo batch su qualsiasi scala e gestisce per conto proprio le risorse di calcolo.

## Come funziona nella pratica

L'architetto scrive il piano di calcolo.

```text
Carico di lavoro    Scelta                                Motivo
Front end web       EC2 ad uso generico in un gruppo di   Picco all'ora di pranzo, deve sopravvivere
                    Auto Scaling, min 2, max 10,          al guasto di un'istanza o di una AZ
                    dietro un Application Load Balancer
Transcodifica video EC2 ottimizzata per il calcolo,       Due ore di CPU intensa ogni notte
                    avviata da una pianificazione,        
                    terminata al termine del job
Ridimensionamento   AWS Lambda attivata dal caricamento  Breve, guidata da eventi, inattiva
immagini            su S3                                 per gran parte della giornata
```

### Costruire il livello web

1. Creare un modello di avvio con l'AMI web, un tipo di istanza ad uso generico e il gruppo di sicurezza web.
2. Creare un gruppo di Auto Scaling su due Availability Zone con minimo 2, desiderato 2 e massimo 10.
3. Aggiungere una politica di target tracking: mantenere la CPU media al 50 percento.
4. Creare un Application Load Balancer nelle subnet pubbliche e collegare il target group del gruppo.

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

All'ora di pranzo la CPU sale, la politica aggiunge istanze e il load balancer inizia a inviare traffico a ogni nuova istanza non appena supera i controlli di integrità. Di notte il gruppo si riduce di nuovo a due. Se un'istanza si guasta, il gruppo la sostituisce e nessuno viene chiamato.

### La funzione per le immagini

La funzione Lambda è collegata al bucket di caricamento tramite una notifica di evento S3. Ogni caricamento esegue la funzione una volta. Non c'è alcun server da aggiornare, e il costo mensile corrisponde a poche centinaia di brevi invocazioni.

## Errori comuni

- **Eseguire codice breve e guidato da eventi su un'istanza EC2 sempre accesa.** AWS gestisce i server di Lambda. Provisioned Concurrency prevede un costo separato quando viene abilitata.
- **Eseguire due ore di transcodifica video in una singola invocazione.** Usare EC2, Fargate, AWS Batch oppure suddividere il lavoro.
- **Confondere Auto Scaling con il bilanciamento del carico.** Auto Scaling cambia il numero di istanze. ELB distribuisce il traffico tra di esse.
- **Pensare che Fargate sia un orchestratore di container separato.** Fargate è il motore di calcolo serverless per ECS ed EKS.
- **Collocare tutte le istanze in un'unica Availability Zone.** Distribuire il gruppo di Auto Scaling su almeno due AZ per l'alta disponibilità.

## Focus sull'esame

- Associare un carico di lavoro a una famiglia di istanze EC2.
- Scegliere tra EC2, container su ECS o EKS, Fargate e Lambda per una necessità descritta.
- Spiegare come i gruppi di Auto Scaling garantiscono elasticità e sostituiscono le istanze guaste.
- Descrivere cosa fa Elastic Load Balancing e quando usare un Application o un Network Load Balancer.
- Riconoscere Elastic Beanstalk e Lightsail come modi più semplici per eseguire applicazioni.

## Riepilogo

- EC2 fornisce server virtuali raggruppati in famiglie: uso generico, calcolo, memoria, storage e calcolo accelerato.
- ECS ed EKS eseguono container; Fargate li esegue senza server da gestire.
- Lambda esegue codice guidato da eventi. Verifica la durata massima per il tipo di invocazione in uso.
- Auto Scaling regola e ripristina il numero di istanze; ELB distribuisce il traffico sui target integri.
- Elastic Beanstalk e Lightsail semplificano l'esecuzione di un'app quando non serve il pieno controllo.
