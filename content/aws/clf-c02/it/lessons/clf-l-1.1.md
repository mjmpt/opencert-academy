---
id: clf-l-1.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.1]
lang: it
title: "Perché le aziende passano ad AWS: i sei vantaggi del cloud computing"
summary: "Costi variabili, economie di scala, nessuna stima anticipata della capacità, velocità, nessuna gestione di data center e copertura globale, oltre ad alta disponibilità, elasticità e agilità collegati a decisioni reali."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense", "economies of scale", "Stop guessing capacity", "Go global in minutes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-lifecycle.html
    title: "Amazon EC2 instance state changes (Amazon EC2 User Guide)"
    checked: 2026-12-24
    expect: ["Billing by instance state", "Charges are incurred for the storage of any Amazon EBS volumes"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Nota decisionale per il rinnovo hardware
Un rivenditore regionale gestisce il proprio negozio online su sei server datati in un rack in colocation. Ogni novembre, durante i saldi natalizi, il checkout va in timeout sotto il carico di punta; ogni febbraio quegli stessi server restano al 10% di CPU. Prima di firmare un preventivo quadriennale per nuovo hardware, la direzione finanziaria richiede una panoramica chiara dei **sei vantaggi del cloud computing** di AWS e metriche concrete per verificare se il passaggio ad AWS generi reale valore di business.
:::

## Collegare i sei vantaggi del cloud computing di AWS a decisioni reali

L'esame CLF-C02 verifica regolarmente la capacità di associare un breve scenario aziendale al vantaggio esatto di AWS descritto nel whitepaper *Overview of Amazon Web Services*:

| Vantaggio del cloud AWS | Significato operativo | Impatto sulla decisione del rivenditore |
|---|---|---|
| **1. Scambiare spese fisse con spese variabili** | Sostituire l'acquisto anticipato di server (**CapEx**) con la fatturazione a consumo (**OpEx**) | Sostituire il preventivo hardware con una stima di ogni risorsa mantenuta o misurata tra novembre e febbraio |
| **2. Beneficiare di enormi economie di scala** | AWS ripartisce i costi di acquisto e gestione su un numero enorme di clienti | Confrontare le tariffe AWS quotate e le esigenze di supporto con i costi interni del rivenditore |
| **3. Smettere di stimare la capacità** | Adattare la capacità di calcolo al variare della domanda invece di acquistare per un singolo picco | Verificare se aggiungere capacità stabilizzi il checkout a novembre e se ridurla eviti addebiti di calcolo inattivo a febbraio |
| **4. Aumentare velocità e agilità** | Creare ambienti di test e produzione in pochi minuti invece di attendere settimane per gli ordini di acquisto | Avviare un negozio di staging nello stesso pomeriggio ed eliminare gli esperimenti falliti a basso costo |
| **5. Smettere di spendere per gestire e mantenere data center** | Delegare ad AWS installazione in rack, cablaggio, alimentazione, raffreddamento e sostituzione dischi | Gli ingegneri si dedicano alla conversione del checkout anziché alla manutenzione hardware |
| **6. Diventare globali in pochi minuti** | Distribuire i carichi di lavoro nelle Regioni AWS nel mondo in pochi clic senza affittare strutture all'estero | Raggiungere clienti internazionali con bassa latenza mantenendo i dati nelle Regioni scelte |

Si noti una sottile distinzione spesso verificata all'esame: le **enormi economie di scala** spiegano perché AWS possa offrire prezzi unitari inferiori, mentre il **right-sizing** (spegnere server inattivi o ridimensionare istanze sovradimensionate) è una buona pratica di ottimizzazione dei costi del cliente.

## Distinguere alta disponibilità, elasticità, scalabilità e agilità

Questi quattro benefici del cloud suonano simili ma rispondono a domande architetturali completamente diverse:

| Beneficio | Domanda chiave | Come lo realizzano le architetture AWS |
|---|---|---|
| **Alta disponibilità** | Il negozio rimane online se un server o un data center si guasta? | Più istanze distribuite su **due o più Availability Zones** dietro un load balancer più database Multi-AZ in standby |
| **Scalabilità** | L'architettura può crescere per gestire carichi più elevati? | Espandere le risorse verticalmente o orizzontalmente (anche manualmente) al crescere del business |
| **Elasticità** | La capacità cresce E diminuisce **automaticamente** con la domanda reale? | **Amazon EC2 Auto Scaling** aggiunge istanze per il picco di novembre e le rimuove a gennaio |
| **Agilità** | Quanto rapidamente i team possono testare, lanciare o scartare nuove idee? | Self-service on-demand, servizi gestiti e Infrastructure as Code ripetibile |

Ogni sistema elastico è scalabile, ma un sistema ridimensionato a mano una volta l'anno è scalabile senza essere elastico. Allo stesso modo, eseguire una singola istanza EC2 in una sola Availability Zone **non** garantisce alta disponibilità solo perché gira su AWS.

## Dimostrare l'elasticità senza confonderla con la copertura globale

Il rivenditore può rendere verificabile l'ipotesi di novembre. Supponiamo che un giorno feriale normale serva 1.200 richieste di checkout al minuto e che due istanze web mantengano il tempo di risposta al 95° percentile sotto i 450 millisecondi. Una campagna natalizia porta la domanda prevista a 4.800 richieste al minuto per tre ore. Il team di ingegneria può eseguire un test di carico e un esercizio controllato di scale-out per verificare se il servizio aggiunge capacità prima di superare l'obiettivo di latenza, e la rimuove quando il traffico cala. L'aumento quadruplo è un input dello scenario, non una garanzia che quattro volte il numero di istanze sia sempre sufficiente. CPU, memoria, connessioni al database e frequenza di hit della cache possono diventare colli di bottiglia prima del livello web.

Registri il numero iniziale e finale di istanze, il tempo dal segnale di domanda alla capacità sana, il numero di checkout falliti e la latenza al 95° percentile. Un test può, ad esempio, accettare uno scale-out da due a sei istanze sane entro otto minuti mantenendo gli errori sotto lo 0,2%. Sono obiettivi di servizio definiti dal rivenditore, non valori predefiniti di AWS. Se la CPU sale ma il pool di connessioni del database è già saturo, aggiungere istanze web può peggiorare l'incidente. Il team dovrebbe verificare ogni livello e impostare una condizione di arresto, come sospendere il test se gli errori di pagamento superano il limite concordato.

Le stesse prove mantengono distinti i sei vantaggi. La spesa variabile indica che la fattura segue le risorse effettivamente allocate, mentre le economie di scala descrivono la scala di acquisto e gestione del provider. Smettere di stimare la capacità significa allocare capacità misurata in base a prove reali. Velocità e agilità si vedono quando uno sviluppatore crea uno stack di test temporaneo e lo elimina dopo l'esperimento. Eliminare la gestione dei data center sposta la manutenzione fisica fuori dal rivenditore, ma non rimuove la responsabilità operativa sull'applicazione. La copertura globale consente di scegliere un'altra Regione per un requisito di business; non significa che il servizio o i dati appaiano automaticamente altrove.

Anche la portabilità richiede una verifica specifica. Il rivenditore dovrebbe elencare le dipendenze prima di considerare reversibile una migrazione: estensioni del database, pacchetti del sistema operativo, liste consentite dei fornitori di pagamento, TTL DNS e backup influenzano tutti il piano di rientro. Un'immagine container o Infrastructure as Code rende la distribuzione più ripetibile, ma non garantisce che formati di dati o funzioni gestite funzionino identici altrove. Un piccolo carico non produttivo è un banco di prova migliore rispetto al checkout reale. Confronti passi di rilascio, tempi di ripristino ed esportazione dei dati con il runbook attuale, annotando le dipendenze che ostacolano un rapido spostamento.

## Trasformare i vantaggi in metriche misurabili per il primo anno

```text
Proposta AWS per il rivenditore (una Regione, 2 Availability Zones):
- Livello web di base: 2 istanze EC2 (1 per AZ) dietro Elastic Load Balancing
- Picco di novembre:    Auto Scaling fino a 8 istanze -> ritorno a 2 a gennaio
- Database:             RDS Multi-AZ gestito con failover automatico in standby
- KPI misurabili:       Costo mensile per ordine | Minuti di fermo checkout | Tempo per staging | Ore hardware = 0
```

Verifichi i domini di guasto disponibili nella Regione scelta con una rapida query CLI:

```bash
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

:::predict Preveda prima di controllare: una startup sostiene che, avendo spostato il proprio singolo server web su AWS, l'applicazione sia automaticamente altamente disponibile e i dati vengano replicati automaticamente a livello globale. Quali due errori concettuali sono presenti?
**1. L'alta disponibilità richiede una progettazione su più Availability Zones** (una singola istanza EC2 in una sola AZ resta un punto singolo di guasto). **2. «Diventare globali in pochi minuti» è una possibilità opzionale, non una replica automatica**; i dati restano rigorosamente nella **Regione AWS** scelta finché non viene configurata una replica tra Regioni.
:::

:::warning Errori comuni d'esame sui concetti cloud
- **Confondere economie di scala con right-sizing**: AWS può ridurre i costi unitari tramite la scala. Lo spreco si riduce controllando l'utilizzo e spegnendo la capacità inattiva previa approvazione.
- **Confondere elasticità con alta disponibilità**: l'elasticità segue automaticamente le variazioni di carico; l'alta disponibilità sopravvive ai guasti hardware o di AZ.
- **Dare per scontato che il cloud sia sempre più economico**: lasciare istanze dimensionate per il picco accese 24 ore su 24 tutto l'anno può costare più dell'hardware locale.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 1 (clf-1.1)
- Colleghi ogni indizio aziendale ai **sei vantaggi AWS**: spesa variabile (CapEx -> OpEx), enormi economie di scala, smettere di stimare la capacità, velocità e agilità, smettere di gestire data center e diventare globali in pochi minuti.
- Separi **Alta disponibilità** (sopravvive ai guasti tra AZ), **Elasticità** (scala automaticamente con la domanda), **Scalabilità** (capacità di crescere) e **Agilità** (sperimentazione rapida ed economica).
- Ricordi che i dati dei clienti non lasciano mai automaticamente la **Regione AWS** scelta.
:::
