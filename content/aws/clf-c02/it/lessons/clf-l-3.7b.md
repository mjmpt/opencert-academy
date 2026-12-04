---
id: clf-l-3.7b
exam: clf-c02
lang: it
title: "Servizi di analisi su AWS: Kinesis, Glue, Athena, Redshift, EMR e Amazon Quick"
summary: "La catena dell'analisi dalla raccolta di dati in streaming a catalogazione, interrogazione, data warehouse e dashboard, e come scegliere tra Athena, Redshift, EMR e OpenSearch."
---

## Scenario

La stessa compagnia assicurativa conserva da anni i dati dei sinistri in file CSV e Parquet su Amazon S3. Nessuno al di fuori del team di sviluppo può interrogarli, quindi i responsabili attendono una settimana per ogni report. Il team telematica raccoglie anche dati di guida dai dispositivi installati in 40.000 auto assicurate, circa una lettura per auto ogni pochi secondi, e vuole individuare una guida pericolosa entro un minuto. Il team finanza desidera una dashboard mensile del costo dei sinistri per regione. Il responsabile dell'analisi riceve un ticket: "Rendere interrogabili con SQL i dati su S3, gestire i dati delle auto in tempo reale e fornire alla finanza una dashboard, senza acquistare un data center."

## Cosa è necessario sapere

### La catena dell'analisi

La maggior parte delle architetture di analisi segue gli stessi passaggi. Ogni servizio AWS copre uno o due di questi passaggi.

| Passaggio | Domanda | Servizi |
|---|---|---|
| **Raccolta** | Come arrivano i dati, in blocchi o come flusso? | Amazon Kinesis, Amazon Data Firehose, AWS DataSync |
| **Archiviazione** | Dove risiedono? | Amazon S3 (data lake), Amazon Redshift |
| **Catalogazione e trasformazione** | Cosa contengono i dati e come si puliscono? | AWS Glue |
| **Interrogazione ed elaborazione** | Come si pongono domande ai dati? | Amazon Athena, Amazon Redshift, Amazon EMR, Amazon OpenSearch Service |
| **Visualizzazione** | Come vedono le persone le risposte? | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** raccoglie ed elabora in tempo reale grandi flussi di record di dati. I produttori, come i dispositivi installati nelle auto, scrivono i record in uno stream. I consumatori, come una funzione Lambda o un'applicazione di analisi, leggono i record e agiscono su di essi entro pochi secondi. **Amazon Data Firehose** (in precedenza Kinesis Data Firehose) carica i dati in streaming verso destinazioni come S3, Redshift o OpenSearch con poca configurazione. Si usa Kinesis quando i dati devono essere gestiti mentre arrivano, non ore dopo.

### AWS Glue

**AWS Glue** è un servizio serverless di integrazione dei dati. Le sue parti:

- I **crawler** analizzano i dati su S3 e su altri archivi e ne deducono lo schema.
- Il **Catalogo dati AWS Glue** memorizza le definizioni delle tabelle, così altri servizi, come Athena e Redshift, sanno cosa contengono i file.
- I **job ETL** estraggono, trasformano e caricano i dati, per esempio convertendo CSV in Parquet o unendo due fonti.

Glue è spesso il primo passaggio che rende utilizzabile un data lake.

### Amazon Athena

**Amazon Athena** è un servizio di interrogazione interattiva, serverless, che esegue SQL standard direttamente sui dati in Amazon S3. Non c'è nulla da caricare e nessun server da gestire. Si paga in base ai dati analizzati da ogni query, quindi formati colonnari compressi come Parquet e dati partizionati riducono il costo. Athena è adatto a domande ad hoc su un data lake.

### Amazon Redshift

**Amazon Redshift** è un data warehouse gestito, su scala di petabyte. Memorizza i dati in formato colonnare ottimizzato per query analitiche complesse su grandi insiemi di dati, e molti utenti possono eseguire report contemporaneamente. **Redshift Serverless** elimina la necessità di dimensionare i cluster. Si sceglie Redshift per report complessi e frequenti su dati strutturati, quando le prestazioni contano.

### Amazon EMR e Amazon OpenSearch Service

- **Amazon EMR** esegue framework per big data come Apache Spark e Apache Hadoop come servizio gestito, per l'elaborazione su larga scala e la preparazione per il machine learning.
- **Amazon OpenSearch Service** fornisce ricerca e analisi dei log, usato spesso per i log delle applicazioni e per la ricerca full-text.

### Amazon Quick

**Amazon Quick** (in precedenza Amazon QuickSight) fornisce dashboard di business intelligence e analisi basate sull'IA. Gli utenti si collegano a fonti come Athena, Redshift o S3, costruiscono grafici e condividono le dashboard nel browser. È il modo in cui la finanza vede il costo dei sinistri senza scrivere SQL.

### Scegliere un servizio di interrogazione

| Esigenza | Scelta | Motivo |
|---|---|---|
| SQL occasionale su file in S3 | Athena | Serverless, pagamento per query, nessun caricamento |
| Report complessi e frequenti su grandi dati strutturati | Redshift | Data warehouse costruito per le prestazioni analitiche |
| Elaborazione personalizzata con Spark o Hadoop | EMR | Framework open source gestiti |
| Ricerca e analisi dei log | OpenSearch Service | Ricerca full-text e dashboard dei log |
| Reagire ai dati entro pochi secondi | Kinesis Data Streams | Streaming in tempo reale |

## Come funziona nella pratica

Il responsabile dell'analisi disegna l'architettura.

```text
Percorso batch (file dei sinistri)
  Bucket S3 claims-lake/raw/        CSV e Parquet, 6 anni
  Crawler Glue                      crea tabelle nel Catalogo dati
  Job ETL Glue (notturno)           da CSV a Parquet, partizionato per anno/mese
  Athena                            SQL per analisti e responsabili
  Amazon Quick                      dashboard della finanza, aggiornata ogni giorno

Percorso in streaming (telematica auto)
  Dispositivi                       scrivono le letture in Kinesis Data Streams
  Consumer Lambda                   segnala le frenate brusche entro pochi secondi
  Amazon Data Firehose              invia tutte le letture su S3 per lo storico
```

### La prima query in Athena

Dopo l'esecuzione del crawler, la tabella `claims` compare nel Catalogo dati. Un analista apre la console di Athena ed esegue:

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena legge solo la partizione del 2026, quindi la query analizza una piccola parte dei dati e costa poco. I responsabili ora ottengono risposte nello stesso giorno.

### Perché non Redshift fin dal primo giorno

Redshift servirebbe bene report pesanti e quotidiani di molti utenti. Oggi l'azienda esegue alcune decine di query al giorno, quindi il modello di pagamento per query di Athena costa meno e non richiede pianificazione della capacità. Il responsabile annota una condizione per rivedere la scelta: se il volume o la complessità delle query crescono al punto da compromettere le prestazioni, si caricheranno i dati curati in Redshift Serverless.

### La dashboard della finanza

In Amazon Quick l'analista finanziario si collega ad Athena come fonte dati, seleziona la tabella dei sinistri curata e costruisce una mappa del costo per regione e una linea di andamento mensile. La dashboard viene condivisa con i responsabili della finanza, che la vedono nel browser senza accedere ai dati grezzi.

## Errori comuni

- **Usare Redshift per poche query ad hoc su file in S3.** Per questo caso Athena è più semplice ed economico.
- **Usare Athena per avvisi in tempo reale.** Athena interroga dati memorizzati; Kinesis gestisce i flussi mentre arrivano.
- **Dimenticare il Catalogo dati.** Athena richiede le definizioni delle tabelle, che i crawler di Glue creano.
- **Analizzare ogni volta il CSV grezzo.** Convertire in Parquet e partizionare per ridurre costo e tempi delle query.
- **Confondere Amazon Quick con un database.** Visualizza i dati delle fonti; non sostituisce il data warehouse.

## Focus sull'esame

- Associare un'esigenza a Kinesis, Glue, Athena, Redshift, EMR, OpenSearch Service o Amazon Quick.
- Sapere che Athena esegue SQL direttamente sui dati di S3 e addebita per query.
- Riconoscere Glue come servizio serverless per ETL e catalogo dati.
- Distinguere lo streaming in tempo reale (Kinesis) dall'analisi in batch (Athena, Redshift).
- Identificare Amazon Quick, in precedenza QuickSight, come il servizio di business intelligence e dashboard.

## Riepilogo

- L'analisi su AWS segue la sequenza raccolta, archiviazione, catalogazione, interrogazione e visualizzazione.
- Kinesis raccoglie ed elabora i dati in streaming in tempo reale; Firehose consegna gli stream allo storage.
- Glue esegue crawling, catalogazione e trasformazione dei dati; Athena interroga S3 con SQL senza caricare nulla.
- Redshift è il data warehouse per i report analitici pesanti; EMR esegue Spark e Hadoop.
- Amazon Quick trasforma i risultati delle query in dashboard condivise.
