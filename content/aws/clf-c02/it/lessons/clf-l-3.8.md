---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: it
title: "Altri servizi inclusi: messaggistica, app aziendali, strumenti per sviluppatori, end-user computing e IoT"
summary: "SQS, SNS ed EventBridge per disaccoppiare, Amazon Connect e Amazon SES per il business, CodeBuild, CodePipeline e X-Ray per gli sviluppatori, WorkSpaces, Amplify e AWS IoT Core."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pacchetto sprint per una piattaforma e-commerce
Un'azienda e-commerce porta cinque requisiti pratici in un solo sprint: disaccoppiare l'API di checkout che va in blocco da un backend di magazzino lento, sostituire un vecchio centralino con un contact center cloud, inviare grandi volumi di email di conferma ordine, fornire desktop virtuali Windows sicuri a collaboratori esteri senza spedire laptop e automatizzare i rilasci CI/CD tracciando al contempo le chiamate lente. Ogni requisito corrisponde a un servizio gestito AWS specifico.
:::

## Disaccoppiare applicazioni distribuite con SQS, SNS ed EventBridge

Le API strettamente accoppiate falliscono insieme: quando il backend del magazzino rallenta, il front end di checkout va in timeout e perde ordini. Disaccoppiare tramite buffer di messaggistica gestiti interrompe questa catena di guasti:

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "Disaccoppiare gli ordini di checkout con Amazon SQS e distribuire avvisi di spedizione via Amazon SNS",
  "caption": "Amazon SQS memorizza in buffer i messaggi d'ordine così un magazzino lento non blocca il checkout, mentre Amazon SNS invia un evento di spedizione simultaneamente a più sottoscrittori.",
  "trademark": "Diagramma architetturale originale di OpenCert Academy basato sulla documentazione AWS. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "nodes": [
    { "id": "ord", "role": "Produttore", "label": "API ordini checkout" },
    { "id": "sqs", "role": "Coda Pull", "label": "Amazon SQS" },
    { "id": "wh", "role": "Consumatore", "label": "Worker magazzino" },
    { "id": "sns", "role": "Fan-Out Pub/Sub", "label": "Amazon SNS Topic" },
    { "id": "sub", "role": "Sottoscrittori", "label": "SES cliente + Analitica" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "poll al proprio ritmo" },
    { "from": "wh", "to": "sns", "label": "pubblica spedito" },
    { "from": "sns", "to": "sub", "label": "fan-out push" }
  ],
  "steps": [
    {
      "label": "1. Memorizzare gli ordini in modo asincrono (Amazon SQS)",
      "note": "Il checkout inserisce ogni ordine in Amazon SQS e conferma la ricezione. FIFO ordina i messaggi dentro un gruppo e deduplica gli invii nell'intervallo configurato. I consumatori devono comunque mantenere idempotenti gli effetti.",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "Ordini in buffer sicuro" },
      "badge": "Se il magazzino si blocca, gli ordini attendono in SQS senza fermare il checkout"
    },
    {
      "label": "2. Prelevare ed elaborare a ritmo sostenibile (Worker magazzino)",
      "note": "I worker del magazzino interrogano SQS, elaborano gli ordini al proprio ritmo ed eliminano ciascun messaggio completato. Nessun ordine va perso nemmeno durante picchi lampo.",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "Preleva ed elimina msg" },
      "badge": "SQS = coda pull; SNS = pub/sub push"
    },
    {
      "label": "3. Distribuire eventi di spedizione a più consumatori (Amazon SNS)",
      "note": "A spedizione avvenuta, il magazzino pubblica una sola volta su un topic Amazon SNS che consegna simultaneamente a un flusso email Amazon SES e a una coda analitica senza cambiare il codice del magazzino.",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "1 publish -> N target" },
      "badge": "Usi Amazon EventBridge per instradare eventi strutturati con regole tra AWS e SaaS"
    }
  ]
}
```

## Tabella completa dei servizi per l'attività 3.8 del CLF-C02

| Categoria | Servizio AWS | Compito principale e parole chiave d'esame |
|---|---|---|
| **Messaggistica e integrazione** | **Amazon SQS** | **Coda** gestita (disaccoppiamento pull; code **Standard** vs **FIFO**) |
| **Messaggistica e integrazione** | **Amazon SNS** | Fan-out push **publish/subscribe** verso topic (SMS, email, HTTP, Lambda, SQS) |
| **Messaggistica e integrazione** | **Amazon EventBridge** | **Event bus** serverless che associa eventi AWS, custom e **partner SaaS** tramite regole |
| **Applicazioni aziendali** | **Amazon Connect** | **Contact center** cloud a consumo (voce e chat; integrato con Amazon Lex) |
| **Applicazioni aziendali** | **Amazon SES** | Invio e ricezione **email** transazionali e marketing ad alto volume |
| **CI/CD e tracing sviluppatori** | **AWS CodeBuild** | Runner serverless di build e test (compila codice ed esegue unit test) |
| **CI/CD e tracing sviluppatori** | **AWS CodePipeline** | Orchestratore end-to-end dei rilasci (sorgente -> build -> test -> deploy) |
| **CI/CD e tracing sviluppatori** | **AWS CodeDeploy** | Automatizza distribuzioni su EC2, on-premises, Lambda ed ECS |
| **CI/CD e tracing sviluppatori** | **AWS X-Ray** | **Tracing distribuito delle richieste** per individuare chiamate microservizi lente o fallite |
| **End-User Computing** | **Amazon WorkSpaces** | Desktop virtuali gestiti Windows o Linux. Il trasferimento dati dipende da controlli e posizioni configurate. |
| **End-User Computing** | **Amazon WorkSpaces Secure Browser** | Browser sicuro gestito per accedere ad app web/SaaS interne da dispositivi non gestiti |
| **Web, Mobile e IoT** | **AWS Amplify** | Strumenti per creare app web full-stack e ospitarne i front end |
| **Web, Mobile e IoT** | **AWS AppSync** | API **GraphQL** gestite e serverless |
| **Web, Mobile e IoT** | **AWS IoT Core** | Collega in sicurezza milioni di **dispositivi IoT** ai servizi AWS |

Per l'ordine A-1042, il produttore di checkout usa `SendMessage` su SQS per accodare il lavoro. Il consumatore lo elabora separatamente. L'ispezione di sola lettura seguente fornisce un segnale di arretrato senza inviare né ricevere messaggi.

:::predict Preveda prima di controllare: gli sviluppatori devono tracciare **quale passaggio microservizio** causa l'80% della latenza di checkout E instradare eventi di pagamento fallito da un SaaS esterno verso una funzione AWS Lambda usando regole di corrispondenza. Nomini entrambi i servizi AWS esatti.
**1. AWS X-Ray** (tracing distribuito e mappe di servizio per diagnosticare richieste lente). **2. Amazon EventBridge** (event bus serverless che instrada eventi AWS, custom e partner SaaS tramite regole).
:::

:::warning Confusioni comuni su integrazione e strumenti di sviluppo
- **Usare SNS quando un consumatore lento richiede buffer pull**: SNS invia subito; **SQS** conserva i messaggi al sicuro finché il consumatore non li preleva.
- **Confondere CodeBuild, CodePipeline e X-Ray**: **CodeBuild** compila e testa; **CodePipeline** orchestra le fasi di rilascio; **X-Ray** traccia richieste distribuite attive.
- **Scegliere WorkSpaces completo quando i collaboratori usano solo web app interne**: **Amazon WorkSpaces Secure Browser** offre un browser gestito senza VM desktop complete.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.8)
- Separi **SQS** (coda pull, Standard/FIFO), **SNS** (fan-out pub/sub push) ed **EventBridge** (event bus basato su regole inclusi eventi SaaS).
- Associ rapidamente: **Connect** (contact center cloud), **SES** (email), **CodeBuild** (build/test), **CodePipeline** (orchestratore CI/CD), **CodeDeploy** (deploy), **X-Ray** (tracing distribuito), **WorkSpaces / WorkSpaces Secure Browser** (desktop virtuali / browser sicuro), **Amplify** (web hosting), **AppSync** (GraphQL) e **IoT Core** (dispositivi connessi).
:::


## Leggere lo stato della coda senza prelevare messaggi

Un team di checkout nota aggiornamenti di magazzino ritardati e desidera sapere se la coda si sta accumulando. L'operatore può ispezionare gli attributi della coda SQS senza chiamare `ReceiveMessage`, evitando che i messaggi diventino temporaneamente invisibili e senza interferire con i consumatori. URL e valori seguenti sono dati fittizi di formazione.

```bash
# Ispezionare solo i conteggi approssimativi. Non riceve né elimina messaggi.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

La deduplicazione di invio FIFO copre i reinvii idonei entro cinque minuti. Se un worker riceve un ordine e non elimina il messaggio prima della scadenza del visibility timeout, può riceverlo nuovamente. Usi l'ID ordine per rendere idempotente la logica di business. AWS segnala inoltre che questi contatori approssimativi possono richiedere almeno un minuto dopo l'arresto dei produttori per stabilizzarsi.

Il conteggio visibile indica messaggi pronti al prelievo; il non visibile approssima i messaggi in volo; il ritardato indica messaggi non ancora disponibili per un ritardo. Essendo SQS distribuito, si tratta espressamente di valori approssimativi utili per tendenze di arretrato, non di un registro contabile esatto di 42 ordini unici. Non usi mai `receive-message` solo per «controllare la coda» perché altera la visibilità dei messaggi e può disturbare i worker di produzione.

Se il conteggio resta alto nel tempo, verifichi salute e velocità dei consumatori oltre a dead-letter queue e redrive policy. Una dead-letter queue vuota non dimostra che ogni ordine sia stato completato. Mantenga presenti le semantiche di consegna: le code Standard privilegiano throughput elevato e possono generare duplicati o fuori ordine; le code FIFO supportano ordine nel gruppo e deduplicazione, ma richiedono comunque idempotenza applicativa.

## Scegliere il servizio di integrazione dal pattern di comunicazione

| Requisito | Servizio | Prove ed esempi di confine |
|---|---|---|
| Mettere in buffer il lavoro finché un consumatore è pronto | **Amazon SQS** | Un produttore invia un messaggio a una coda; un worker esegue polling ed elabora. Disaccoppia i tempi tra produttore e consumatore. |
| Inviare una notifica a molti sottoscrittori | **Amazon SNS** | Un publisher invia a un topic e SNS fa fan-out verso gli endpoint iscritti. Non è una coda pull durevole per arretrati. |
| Instradare eventi AWS e applicativi per pattern | **Amazon EventBridge** | Un event bus valuta attributi evento e instrada le corrispondenze ai target. Non è una coda ordini FIFO. |
| Gestire interazioni di contact center in ingresso e uscita | **Amazon Connect** | Flussi gestiti, agenti e canali di contact center. Non è infrastruttura email. |
| Inviare email applicative | **Amazon SES** | Servizio di invio e ricezione email. Identità e requisiti di invio vanno soddisfatti prima della produzione. |
| Creare, ospitare e rilasciare app web o mobile | **AWS Amplify** | Strumenti gestiti per front end e app. Non è un message broker generico. |
| Automatizzare build e rilasci | **AWS CodeBuild / AWS CodePipeline** | CodeBuild esegue build e test; CodePipeline orchestra il flusso di rilascio. |
| Tracciare richieste su un'app distribuita | **AWS X-Ray** | Il servizio di tracing riceve e mostra tracce. Per nuova strumentazione segua la raccomandazione OpenTelemetry di AWS anziché vecchi SDK X-Ray o daemon. |
| Fornire desktop virtuali gestiti | **Amazon WorkSpaces** | Eroga desktop ospitati nel cloud agli utenti. Requisiti di account, identità, rete e ciclo di vita restano validi. |
| Collegare e gestire dispositivi IoT | **AWS IoT Core** | Connettività e messaggistica per carichi IoT. Non è un contact center né uno strumento email. |

Per il checkout, l'API inserisce l'ordine in SQS e risponde senza attendere il worker di magazzino. Il worker elabora la coda al proprio ritmo e pubblica su SNS se più sottoscrittori indipendenti devono ricevere la conferma. EventBridge entra in gioco per instradare eventi strutturati secondo regole. Il test di accettazione usa un ID ordine fittizio e verifica anche i casi negativi: worker spento (l'ordine resta in coda) ed evento non corrispondente alla regola EventBridge (il target estraneo non parte).

:::predict Scegliere la famiglia di servizi
Un servizio di checkout deve mettere in buffer ordini per un worker temporaneamente offline, pubblicare un avviso di ordine completato a tre sottoscrittori indipendenti e instradare eventi di servizi AWS per pattern. Quali tre servizi soddisfano queste esigenze separate?
Utilizzi Amazon SQS per la coda durevole di lavoro e polling, Amazon SNS per il fan-out basato su topic e Amazon EventBridge per il matching e routing degli eventi. Una sola coda non è un topic di fan-out ed EventBridge non è la coda transazionale ordinata del worker.
:::

:::warning Gli attributi della coda non dimostrano lo stato esatto di consegna
I conteggi SQS sono approssimativi: segnali operativi di tendenza, non conteggi esatti di transazioni completate. Non consumi messaggi per ispezionare l'arretrato, non deduca il completamento da una coda vuota e non sostituisca l'idempotenza lato consumatore con la sola semantica della coda.
:::

:::exam-lens Obiettivo clf-3.8 del CLF-C02: identificare le famiglie di servizi
SQS mette in buffer il lavoro, SNS pubblica verso più sottoscrittori ed EventBridge abbina e instrada eventi. Connect supporta i contact center; SES gestisce le email. CodeBuild e CodePipeline supportano build e rilascio; X-Ray traccia le richieste. WorkSpaces offre desktop virtuali, Amplify supporta sviluppo e hosting, e AWS IoT Core connette dispositivi IoT.
:::


### Verificare il percorso attuale di strumentazione di X-Ray

AWS X-Ray rimane il servizio di tracing, ma i vecchi SDK X-Ray e il daemon sono entrati in modalità manutenzione il 25 febbraio 2026. Secondo la timeline AWS attuale ricevono solo aggiornamenti di sicurezza e nessuna nuova funzione, senza una data di fine indicata. AWS raccomanda soluzioni OpenTelemetry per strumentare nuove applicazioni e inviare tracce a X-Ray. Mantenga separati i due fatti: scegliere X-Ray come destinazione non significa iniziare una nuova app con i componenti legacy. Un ticket di modifica per un nuovo servizio dovrebbe nominare OpenTelemetry, destinazione tracce e proprietario delle service map.
