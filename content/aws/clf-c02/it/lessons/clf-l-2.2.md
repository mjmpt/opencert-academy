---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: it
title: "Sicurezza, governance e conformità: Artifact, crittografia, CloudTrail e Config"
summary: "Dove trovare i report di conformità AWS, come crittografare i dati in transito e a riposo con AWS KMS e quali servizi registrano attività, configurazioni e prove di audit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Checklist per la verifica annuale PCI DSS
Un processore di pagamenti che prepara il proprio audit PCI DSS deve consegnare rapidamente tre prove: (1) prova indipendente che l'infrastruttura AWS sottostante soddisfi PCI DSS, (2) prova che i dati delle carte archiviati siano cifrati con chiavi controllate dal cliente e (3) una cronologia che mostri *chi* ha aperto una porta su un Security Group il 14 del mese scorso più *come* appariva il Security Group prima e dopo. Ogni domanda corrisponde chiaramente a un servizio di governance AWS dedicato.
:::

## Associare servizi di conformità, crittografia e audit alle domande corrette

| Domanda di audit o governance | Servizio AWS | Fatti chiave per l'esame |
|---|---|---|
| *«Dove scarico i report SOC, ISO o PCI DSS di AWS e firmo un BAA?»* | **AWS Artifact** | Download self-service **gratuiti** e on-demand di report e accordi di sicurezza/conformità AWS (dimostra solo il lato **AWS**) |
| *«Come creiamo e controlliamo le chiavi per cifrare i dati a riposo in S3, EBS e RDS?»* | **AWS KMS** | Gestione chiavi supportata da hardware (**AWS owned**, **AWS managed** o **Customer managed keys** con policy e rotazione personalizzate; non lasciano mai KMS in chiaro) |
| *«Chi ha chiamato l'API `AuthorizeSecurityGroupIngress`, quando e da quale IP?»* | **AWS CloudTrail** | Registra attività API/console/CLI/SDK; **Event History** conserva **90 giorni** gratuiti; crei un **organization trail** su S3 (o CloudTrail Lake) per la conservazione a lungo termine |
| *«Com'era il Security Group `sg-0a1b` prima e dopo, e viola le nostre regole?»* | **AWS Config** | Registra la **cronologia delle configurazioni** delle risorse; **Config rules** e **Conformance Packs** valutano la conformità continua |
| *«Come sta rendendo l'API adesso e occorre avvisare il team operativo?»* | **Amazon CloudWatch** | **Metriche, log e allarmi** operativi (NON la cronologia audit delle API) |
| *«Come raccogliamo e mappiamo continuamente le prove verso PCI DSS o HIPAA?»* | **AWS Audit Manager** | Raccolta continua e automatizzata di prove di audit mappate ai framework di conformità |
| *«Come riuniamo i rilievi di sicurezza tra account in un'unica dashboard?»* | **AWS Security Hub** | Vista centrale della postura che combina GuardDuty, Inspector, Macie e controlli standard |

Per la governance multi-account su scala, combini questi strumenti con **AWS Organizations** (**Service Control Policies / SCPs** per fissare limiti massimi di permessi) e **AWS Control Tower** (landing zone automatizzata con guardrail preconfigurati).

## Crittografia in transito, crittografia a riposo e tipi di chiave AWS KMS

- **In transito**: imponga **TLS** tra client, load balancer, endpoint AWS e database interni.
- **A riposo**: Amazon S3 cifra automaticamente i nuovi oggetti; abbini EBS, RDS e S3 ad **AWS KMS** per una gestione centralizzata delle chiavi:
  - **AWS owned keys**: gestite in modo trasparente da AWS tra più account (nessuna visibilità né costo aggiuntivo).
  - **AWS managed keys**: create nel suo account per uno specifico servizio AWS (visibili e verificabili, policy gestita da AWS).
  - **Customer managed keys**: pieno controllo del cliente su **key policy**, rotazione, abilitazione/disabilitazione e log d'uso CloudTrail (ideali per le prove PCI DSS).

## Interrogare le modifiche API durante un'indagine di audit

L'audit richiede due registrazioni distinte. CloudTrail mostra l'azione API e chi l'ha eseguita. Il record completo dell'evento può includere anche l'IP sorgente. AWS Config mostra le configurazioni registrate delle risorse e i risultati delle regole applicabili. Confronti entrambi i record nella stessa Regione e finestra temporale prima di attribuire una modifica.

:::predict Preveda prima di controllare: un revisore richiede la cronologia registrata di un Security Group EC2 negli ultimi sei mesi e una valutazione sul rispetto della regola di crittografia dei volumi EBS nell'account. Quale servizio AWS copre entrambe le richieste?
**AWS Config.** Il suo registratore deve aver coperto risorse, Regione e periodo pertinenti. La cronologia mostra gli stati catturati e una regola configurata valuta la crittografia EBS. Usi CloudTrail quando occorre identificare chi ha chiamato l'API.
:::

:::warning Trappole d'esame su conformità e audit
- **Considerare AWS Artifact come prova della conformità applicativa**: Artifact copre solo l'**infrastruttura gestita da AWS**; verifichi anche l'elenco *Services in Scope* di ogni programma.
- **Confondere CloudTrail, Config e CloudWatch**: **CloudTrail = chi ha fatto cosa (audit API)**; **Config = aspetto e conformità alle regole**; **CloudWatch = metriche, log e allarmi operativi**.
- **Affidarsi solo a CloudTrail Event History per audit annuali**: Event History conserva solo **90 giorni**; configuri un **trail** verso S3 per conservazione pluriennale.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 2 (clf-2.2)
- Conosca **AWS Artifact** (report e accordi di conformità gratuiti on-demand) e **AWS Audit Manager** (raccolta continua di prove verso i framework).
- Separi **CloudTrail** (audit attività API, Event History 90 giorni vs trail S3), **AWS Config** (cronologia configurazione e regole di conformità) e **CloudWatch** (metriche/log/allarmi operativi).
- Conosca **AWS KMS** per creare e controllare le chiavi di crittografia (**AWS owned**, **AWS managed**, **Customer managed**) e TLS per la crittografia in transito.
:::


## Separare le prove di audit dalla valutazione della configurazione

Un revisore pone due domande diverse sul Security Group `sg-0a1b`: chi ha chiamato l'API che lo ha modificato e come appariva la risorsa prima e dopo la chiamata. CloudTrail è il registro delle attività: un evento di gestione può mostrare data e ora, attore, indirizzo sorgente, operazione API e dettagli della richiesta. AWS Config è il servizio di cronologia e valutazione delle regole: la sua timeline mostra elementi di configurazione registrati nel tempo e una regola Config può classificare una risorsa `COMPLIANT` o `NON_COMPLIANT`. Un risultato Config non identifica da solo la persona che ha effettuato la modifica. Correli tempo, ID risorsa e Regione tra le due fonti.

CloudTrail Event history è disponibile senza creare un trail e mostra fino a 90 giorni di eventi di gestione in una Regione. Non include eventi dati come ogni lettura di oggetti S3. Un'indagine di sei mesi non può essere completata dalla sola vista corrente di Event history. L'organizzazione deve configurare in anticipo un trail o un event data store con conservazione ed eventi adeguati. I log non vengono raccolti retroattivamente per periodi precedenti all'abilitazione. Un record CloudTrail dimostra inoltre che una richiesta API è stata effettuata; non prova che la risorsa sia poi rimasta conforme.

Le prove di AWS Config hanno prerequisiti propri. Il registratore deve essere attivo per il tipo di risorsa e la Regione pertinenti. Se un Security Group non è stato registrato, la sua cronologia completa potrebbe non esistere. Lo stato corrente di conformità e gli elementi storici rispondono a domande diverse: lo stato valuta condizioni attuali o pianificate, mentre un elemento descrive lo stato registrato. Il revisore dovrebbe conservare nome della regola, ID risorsa, ora di cattura, esito di conformità e elemento di prova esatto.

Utilizzi richieste di sola lettura nell'account di audit approvato. Per le attività recenti limiti la ricerca all'evento e alla Regione previsti e confronti il timestamp con la timeline Config. Se una chiamata restituisce `AccessDenied`, conservi l'errore e chieda al proprietario dell'account un ruolo di sola lettura adeguatamente limitato. Non richieda permessi ampi di scrittura solo per leggere prove di audit.

La crittografia è un controllo distinto dalle prove di governance. TLS protegge i dati mentre client e servizio comunicano; una chiave KMS supporta la crittografia a riposo per risorse integrate. Creare una chiave KMS non la applica automaticamente a ogni bucket S3, volume EBS o database RDS. Verifichi sempre l'impostazione reale di crittografia e la key policy o i permessi di servizio.

AWS Artifact risponde a un'altra domanda di audit. Fornisce report di conformità e accordi di AWS che un revisore può esaminare per comprendere i controlli AWS. Non certifica l'applicazione del cliente né dimostra che l'account sia conforme. Conservi titolo del report, periodo coperto, servizi inclusi e stato dell'accordo nel pacchetto di prove. Se il revisore chiede dello stato del suo Security Group o della crittografia, usi le prove di attività e configurazione dell'account.

Un pacchetto pratico di prove per il ticket semestrale contiene la richiesta iniziale, account e Regione, il risultato CloudTrail o di archivio, la timeline Config con valutazione della regola e il rilievo di crittografia per il volume EBS. Se la conservazione CloudTrail non copre la data o la registrazione Config mancava, documenti chiaramente il limite anziché dedurre informazioni dallo stato attuale.

### Leggere solo le prove necessarie al ticket

I comandi seguenti recuperano l'attività di gestione recente CloudTrail e la cronologia registrata Config per un singolo Security Group. Non modificano risorse AWS. CloudTrail Event history è limitato a eventi di gestione in una sola Regione e agli ultimi 90 giorni. Per un audit semestrale occorre interrogare un trail o un event data store configurato in precedenza con adeguata conservazione.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

La data di esempio è una finestra di audit fittizia. La sostituisca in un account autorizzato con l'intervallo e l'ID risorsa approvati. Se la ricerca eventi è vuota, controlli Regione, nome evento, intervallo e limite dei 90 giorni prima di concludere che non ci sono state modifiche. Se Config indica che la risorsa non era registrata, non dichiari una cronologia pulita. Conservi gli identificativi di account specifici del cliente in un archivio di audit protetto anziché pubblicarli in una pagina didattica.
