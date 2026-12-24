---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: it
title: "Servizi di analitica su AWS: Kinesis, Glue, Athena, Redshift, EMR e AWS Quick"
summary: "La catena di analitica dalla raccolta di dati in streaming alla catalogazione, query, warehousing e dashboard, e come scegliere tra Athena, Redshift, EMR e OpenSearch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Data lake assicurativo e pipeline di telemetria
La compagnia assicurativa conserva sei anni di file CSV e Parquet di sinistri in Amazon S3 che i manager non possono interrogare senza attendere una settimana gli sviluppatori. Nel frattempo 40.000 veicoli assicurati trasmettono telemetria di guida ogni pochi secondi richiedendo avvisi di sicurezza sotto il minuto, e la finanza vuole una dashboard mensile dei costi regionali. Collegare la catena di analitica AWS a cinque stadi risolve sia lo streaming in tempo reale sia la reportistica SQL serverless.
:::

## Come scorre la catena di analitica AWS dagli eventi grezzi alle dashboard

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "Dalla telemetria in tempo reale e data lake S3 alle query SQL e dashboard AWS Quick Sight",
  "caption": "Kinesis e Data Firehose inviano flussi in tempo reale in S3, AWS Glue cataloga e converte CSV in Parquet, Amazon Athena esegue SQL serverless su S3 e AWS Quick Sight visualizza dashboard direzionali.",
  "trademark": "Diagramma architetturale originale di OpenCert Academy basato sulla documentazione AWS. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "nodes": [
    { "id": "kin", "role": "Flusso tempo reale", "label": "Kinesis & Data Firehose" },
    { "id": "s3", "role": "Data Lake", "label": "Amazon S3" },
    { "id": "glue", "role": "Catalogo ed ETL", "label": "AWS Glue" },
    { "id": "ath", "role": "SQL serverless", "label": "Amazon Athena" },
    { "id": "qs", "role": "Dashboard BI", "label": "AWS Quick Sight" }
  ],
  "edges": [
    { "from": "kin", "to": "s3", "label": "consegnare flusso" },
    { "from": "s3", "to": "glue", "label": "catalogare e Parquet" },
    { "from": "glue", "to": "ath", "label": "tabelle Data Catalog" },
    { "from": "ath", "to": "qs", "label": "report visivi" }
  ],
  "steps": [
    {
      "label": "1. Raccogliere e reagire a flussi in tempo reale (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams ingerisce letture live da 40.000 veicoli così Lambda segnala frenate brusche in secondi, mentre Amazon Data Firehose consegna continuamente i flussi grezzi in Amazon S3.",
      "activeNodes": ["kin", "s3"],
      "activeEdge": "kin->s3",
      "states": { "kin": "Avvisi sotto 1 min", "s3": "Lago grezzo salvato" },
      "badge": "Usi Kinesis quando i dati vanno elaborati in tempo reale al loro arrivo"
    },
    {
      "label": "2. Scoprire schemi e convertire in Parquet (AWS Glue)",
      "note": "I crawler serverless di AWS Glue deducono gli schemi nel Glue Data Catalog e i job ETL notturni convertono pesanti file CSV in file Parquet compressi e partizionati.",
      "activeNodes": ["s3", "glue"],
      "activeEdge": "s3->glue",
      "states": { "glue": "CSV -> Parquet partizionato" },
      "badge": "Parquet + partizionamento riducono drasticamente i costi di scansione SQL"
    },
    {
      "label": "3. Eseguire SQL a pagamento per query su S3 (Amazon Athena)",
      "note": "Amazon Athena esegue SQL standard direttamente su S3 usando il Glue Data Catalog senza server da gestire né dati da caricare, fatturando strettamente per TB scansionato.",
      "activeNodes": ["glue", "ath"],
      "activeEdge": "glue->ath",
      "states": { "ath": "SQL pay-per-query" },
      "badge": "Passi ad Amazon Redshift quando il BI concorrente pesante giustifica i cluster"
    },
    {
      "label": "4. Condividere dashboard BI nel browser (AWS Quick Sight)",
      "note": "AWS Quick Sight si collega direttamente ad Athena, Redshift o S3 così la finanza consulta mappe regionali dei costi senza scrivere SQL né accedere ai bucket grezzi.",
      "activeNodes": ["ath", "qs"],
      "activeEdge": "ath->qs",
      "states": { "qs": "Dashboard finanza attiva" },
      "badge": "Visualizzi risposte senza copiare dati grezzi in fogli di calcolo"
    }
  ]
}
```

## Scegliere tra i servizi AWS di analitica e query

| Requisito analitico | Servizio AWS | Elemento chiave d'esame |
|---|---|---|
| **Ingestione ed elaborazione streaming in tempo reale** | **Amazon Kinesis Data Streams** / **Amazon Data Firehose** | Avvisi sotto il secondo (Kinesis) e consegna gestita verso S3/Redshift/OpenSearch (Firehose) |
| **ETL serverless e metadati Data Catalog** | **AWS Glue** | Crawler deducono gli schemi nel **Data Catalog**; **ETL** serverless trasforma CSV -> Parquet |
| **SQL ad hoc serverless direttamente su S3** | **Amazon Athena** | Zero server, zero caricamento dati; **pagamento per query (dati scansionati)** |
| **Data warehouse colonnare su petabyte** | **Amazon Redshift** (e Redshift Serverless) | Report SQL analitici complessi e ad alta concorrenza su grandi tabelle strutturate |
| **Big data gestito Apache Spark / Hadoop** | **Amazon EMR** | Framework open-source per big data (Spark, Hadoop, Hive) |
| **Ricerca full-text e analitica log applicativi** | **Amazon OpenSearch Service** | Motori di ricerca e dashboard interattive sui log operativi |
| **Dashboard di Business Intelligence (BI)** | **AWS Quick Sight** | Dashboard serverless nel browser e analisi BI assistita da IA |

```sql
-- Query serverless Amazon Athena che legge solo la partizione Parquet 2026 su S3
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict Preveda prima di controllare: un analista deve eseguire dieci query SQL ad hoc a settimana su file Parquet già in Amazon S3 senza server da gestire, mentre un altro team esegue report BI pesanti e concorrenti ogni giorno su 50 TB di tabelle strutturate di warehouse. Abbini ogni team al servizio AWS corretto.
**1. Amazon Athena** per SQL occasionale serverless a pagamento per query direttamente su S3. **2. Amazon Redshift** per data warehousing strutturato pesante e ad alta concorrenza.
:::

:::warning Trappole comuni d'esame sull'analitica
- **Usare Amazon Athena per avvisi telemetrici sotto il secondo**: Athena interroga oggetti salvati su S3; usi **Amazon Kinesis Data Streams** per eventi streaming in tempo reale.
- **Confondere AWS Quick con un database**: **AWS Quick Sight** è un **servizio di visualizzazione e dashboard BI** sopra Athena, Redshift o S3.
- **Saltare Glue ETL e conversione Parquet**: scansionare CSV non compressi in Athena aumenta latenza e addebiti per TB scansionato.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.7 Analitica)
- Associ nettamente tutti i sette servizi: **Kinesis / Firehose** (streaming tempo reale), **AWS Glue** (ETL serverless + Data Catalog), **Athena** (SQL serverless su S3, pay-per-scan), **Redshift** (warehouse colonnare petabyte), **EMR** (Spark/Hadoop gestito), **OpenSearch Service** (ricerca e log analytics) e **AWS Quick Sight** (dashboard BI dentro AWS Quick).
:::


## Ispezionare un'esecuzione Athena senza avviare una query

Un analista finanziario segnala che un report mensile Athena ha scansionato 18 GiB invece dei 2 GiB attesi. L'operatore dovrebbe ispezionare i metadati dell'esecuzione completata prima di modificare tabelle o rieseguire SQL. L'ID di esecuzione è fittizio: `get-query-execution` legge tale esecuzione salvata, non esegue SQL, non legge le righe di risultato e non altera la tabella.

```bash
# Leggere i metadati di una query di formazione già completata. Non esegue SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

Un fixture può restituire `SUCCEEDED`, `19327352832` byte scansionati (18 GiB) e un percorso sotto `s3://training-results/`. Confronti i byte scansionati con partizione e intervallo attesi. Se mostra 18 GiB, controlli partizioni, filtri e formato file prima di approvare una nuova esecuzione. Questo comando è una lettura di metadati e non genera addebiti per una nuova scansione Athena.

## Mantenere distinte le responsabilità della catena analitica

Kinesis Data Streams accetta record in streaming elaborabili in tempo reale; Amazon Data Firehose consegna in modo gestito i flussi verso destinazioni supportate come S3. AWS Glue fornisce integrazione e catalogo dati (i crawler deducono gli schemi ma non riparano dati sorgente corrotti). Athena esegue SQL serverless soprattutto su S3 fatturando per dati scansionati; Redshift è un data warehouse per alta concorrenza; EMR esegue framework big data come Spark; OpenSearch Service supporta ricerca e analitica operativa.

Il servizio di business intelligence è **AWS Quick Sight**, parte della piattaforma più ampia **AWS Quick**. AWS Quick è il prodotto ombrello per capacità che oggi vanno oltre il solo dashboarding. Quick Sight rimane la funzionalità di analitica e visualizzazione e conserva il namespace `quicksight` nelle API e integrazioni esistenti.

Una verifica di accettazione sicura per il pilota conferma che il report mostri account, mese, valuta e dimensione costo corretti e che l'aggiornamento corrisponda al dataset previsto. Conservi nome report, filtri, fonte e timestamp di aggiornamento per consentire la riproduzione del risultato.

:::predict Una dashboard mensile è lenta e si chiede all'ingegnere di verificare se una query Athena precedente è terminata e quanti dati ha scansionato. Quale comando è un controllo di sola lettura e quale operazione addebita invece la scansione?
Usi `aws athena get-query-execution` con l'ID di esecuzione noto per leggere stato e statistiche di scansione senza eseguire SQL. Inviare o rieseguire una query è l'operazione che elabora dati e può generare costi Athena.
:::

:::warning Non confondere l'ispezione dei metadati con un test della query
Una chiamata riuscita a `get-query-execution` prova che il chiamante può leggere quel record di esecuzione. Non riesegue SQL, non convalida il contenuto attuale della tabella né dimostra che un nuovo report scansionerà gli stessi byte.
:::

:::exam-lens Riconoscimento analitica per l'obiettivo clf-3.7
Kinesis Data Streams gestisce ingestione ed elaborazione streaming in tempo reale. Data Firehose consegna flussi a destinazioni supportate. Glue cataloga e trasforma. Athena è SQL serverless su S3. Redshift è un data warehouse, EMR esegue framework big data e OpenSearch gestisce ricerca e log. AWS Quick è la piattaforma ampia mentre AWS Quick Sight è la sua funzione BI e dashboard. `GetQueryExecution` legge i metadati senza eseguire SQL.
:::
