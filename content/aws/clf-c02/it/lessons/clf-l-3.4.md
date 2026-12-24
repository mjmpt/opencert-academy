---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: it
title: "Database su AWS: RDS, Aurora, DynamoDB e motori specializzati"
summary: "Database autogestiti contro gestiti, relazionali contro NoSQL, quale motore specializzato scegliere per caching, grafi o documenti e come AWS DMS sposta un database con fermo minimo."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Modernizzazione dei database di prenotazione viaggi
Una piattaforma di prenotazione viaggi esegue Oracle su due server locali dove i DBA dedicano due giorni ogni trimestre a patch e test di backup, e un disco guasto ha causato un'interruzione di sei ore l'anno scorso. Contemporaneamente il team mobile necessita di un carrello per vendite lampo con risposta in millisecondi a cifra singola su qualsiasi scala, e gli analisti antifrode devono interrogare reti connesse di carte e dispositivi condivisi. Abbinare ogni pattern ai **database gestiti specializzati** AWS e ad **AWS DMS** elimina i weekend trimestrali di patching e riduce il cutover sotto l'ora.
:::

## Database autogestiti su EC2 contro servizi gestiti AWS

Eseguire un database direttamente su **Amazon EC2** ha senso solo quando occorre accesso al sistema operativo o un motore legacy non supportato, perché patching OS/motore, backup, replica e failover restano al cliente. Passare a un **database gestito AWS** delega provisioning, hardware, patching, backup automatici e failover Multi-AZ ad AWS mentre il team si concentra su schemi, query, crittografia e sicurezza.

## Matrice decisionale dei database specializzati AWS

| Carico / pattern di accesso | Servizio database AWS | Concetti chiave d'esame |
|---|---|---|
| **SQL relazionale gestito (6 motori)** | **Amazon RDS** | Supporta **MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server, IBM Db2**; **Multi-AZ** = alta disponibilità e failover automatico; **Read Replicas** = scalare letture |
| **MySQL / PostgreSQL cloud-native su scala** | **Amazon Aurora** | Progettato per il cloud; compatibile **MySQL** e **PostgreSQL**; storage distribuito su più AZ con crescita automatica; **Aurora Serverless** scala il calcolo automaticamente |
| **Chiave-valore / NoSQL serverless su qualsiasi scala** | **Amazon DynamoDB** | **NoSQL serverless** con latenza in **millisecondi a cifra singola**; tariffazione On-Demand per richiesta; **Global Tables** per replica multi-Region |
| **Cache in memoria ai microsecondi** | **Amazon ElastiCache** | Livello cache gestito **Valkey**, Redis OSS o Memcached davanti ai database (non è il sistema di registrazione) |
| **Database in memoria durevole Redis/Valkey** | **Amazon MemoryDB** | Database in memoria compatibile Valkey / Redis OSS con piena **durabilità** Multi-AZ |
| **Query a grafo altamente connesse** | **Amazon Neptune** | Database a **grafi** gestito per anelli di frode, social network e knowledge graph |
| **Documenti JSON compatibili MongoDB** | **Amazon DocumentDB** | Database documentale JSON gestito compatibile con driver **MongoDB** |
| **Data warehouse analitico su petabyte** | **Amazon Redshift** | Data warehouse OLAP colonnare per reportistica BI intensiva |

## Ridurre al minimo i fermi con AWS Database Migration Service (AWS DMS)

**AWS DMS** replica i dati da un database locale o cloud verso AWS **mentre il sorgente resta online e accetta traffico** (caricamento completo più cattura continua delle modifiche / CDC). DMS supporta migrazioni **omogenee** (Oracle -> RDS Oracle) ed **eterogenee** (Oracle -> Aurora PostgreSQL, abbinato a **AWS Schema Conversion Tool / DMS Schema Conversion** per convertire schemi e stored procedure).

```bash
# Leggere la configurazione verificata di un'istanza DB di formazione. Richiesta di sola lettura.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## Separare la protezione di failover dalla capacità di lettura

Le due funzioni RDS della previsione risolvono problemi distinti. Un deployment standard di istanza Multi-AZ mantiene uno standby sincrono in un'altra Availability Zone per disponibilità e failover gestito; tale standby non serve traffico di lettura. Una Read Replica utilizza replica asincrona per scaricare query idonee di sola lettura e può presentare un leggero ritardo rispetto al writer. Un cluster RDS Multi-AZ è un tipo distinto di distribuzione con un writer e due istanze reader capaci sia di servire letture sia di fungere da target di failover. Verifichi sempre il tipo esatto di deployment.

Per la piattaforma viaggi, il writer delle prenotazioni richiede coerenza transazionale e ripristino: Multi-AZ copre un guasto di AZ. Il carrello lampo ha accessi per chiave e domanda variabile, quindi DynamoDB è più adatto. L'aumento di cinque volte nei report è una domanda separata: se tollerano ritardo di replica, una Read Replica allevia il writer; se richiedono dati appena committati, esamini prima piani query, indici e limiti di connessione.

Usi la risposta CLI come prova di configurazione. Nel fixture simulato `Status: available`, `MultiAZ: true` e `Public: false` confermano disponibilità, abilitazione Multi-AZ e assenza di accesso pubblico dichiarato da RDS. Non dimostrano un failover reale né tempi di riconnessione o latenza delle query. `ledger-train` e `abcexample` sono valori sintetici.

Definisca criteri di accettazione misurabili prima di scegliere un servizio, come eseguire una query rappresentativa a cinque volte la concorrenza normale (misurando latenza p95 e CPU del writer) e testare il failover in ambiente non produttivo. Mantenga un piano di rollback per le connessioni applicative.

## Pianificare una migrazione di motore come modifica, non come copia

AWS DMS può eseguire full load e CDC, ma un task attivo non prova che schema di destinazione o applicazione siano pronti. Uno spostamento omogeneo (Oracle -> RDS Oracle) conserva più comportamenti del motore. Uno spostamento eterogeneo (Oracle -> Aurora PostgreSQL) richiede conversione dello schema e test applicativi; DMS sposta i dati mentre AWS Schema Conversion Tool o DMS Schema Conversion convertono gli oggetti. Stored procedure, tipi di dati, sequenze e sintassi SQL specifica meritano revisione esplicita.

Prima di avviare, inventari tabelle, volumi, dipendenze e responsabile del ripristino. Dopo l'allineamento CDC confronti conteggi di righe, letture applicative e scritture di test. Concordi un ritardo massimo di replica e una finestra finale di blocco scritture prima del cutover.

Se la destinazione fallisce l'accettazione, fermi il cutover e mantenga autorevole il writer originale. Non punti alcuni client verso la destinazione mentre altri scrivono ancora sulla sorgente: dopo scritture su entrambi i sistemi, riportare il DNS alla sorgente può perdere o dividere dati. Dopo un cutover riuscito, ritiri il vecchio database solo dopo backup, monitoraggio e approvazione del proprietario.

```text
Mappatura database piattaforma viaggi:
- Prenotazioni principali (Oracle) -> Amazon RDS for Oracle Multi-AZ (migrato live con AWS DMS)
- Carrello vendite lampo           -> Amazon DynamoDB (NoSQL serverless On-Demand)
- Cache sessioni e ricerca         -> Amazon ElastiCache (Valkey)
- Rilevamento anelli di frode      -> Amazon Neptune (database a grafi)
```

:::predict Preveda prima di controllare: un'applicazione su **Amazon RDS** richiede (1) failover automatico se una Availability Zone fallisce e (2) capacità extra per reggere un picco 5x di query di reportistica in sola lettura senza sovraccaricare il DB primario. Quali due funzioni distinte di RDS risolvono queste due esigenze?
**1. RDS Multi-AZ** fornisce uno standby sincrono in un'altra Availability Zone per **alta disponibilità e failover automatico**. **2. RDS Read Replicas** scaricano e scalano in modo asincrono il **traffico ad alta intensità di lettura**.
:::

:::warning Trappole comuni d'esame sui database
- **Confondere RDS Multi-AZ con Read Replicas**: Multi-AZ = disponibilità/failover; Read Replicas = scalabilità in lettura.
- **Scegliere DynamoDB per join SQL ad hoc complessi**: i join multi-tabella appartengono a **RDS** o **Aurora** relazionali; **DynamoDB** eccelle su accessi per chiave ad alta scala.
- **Trattare ElastiCache come database primario durevole**: ElastiCache è una cache volatile; scelga **MemoryDB** se serve storage Valkey/Redis durevole.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.4)
- Associ rapidamente tutti i motori: **RDS** (MySQL, PostgreSQL, MariaDB, Oracle, SQL Server, **Db2**), **Aurora** (MySQL/PostgreSQL cloud-native), **DynamoDB** (NoSQL serverless, ms a cifra singola), **ElastiCache** (cache Valkey/Redis/Memcached), **MemoryDB** (in memoria durevole), **Neptune** (grafi) e **DocumentDB** (JSON compatibile MongoDB).
- Conosca **Multi-AZ** (failover automatico) contro **Read Replicas** (scalabilità lettura).
- Scelga **AWS DMS** per migrazioni omogenee o eterogenee con fermo minimo (con **Schema Conversion Tool** al cambio di motore).
:::
