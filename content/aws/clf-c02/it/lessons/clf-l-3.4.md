---
id: clf-l-3.4
exam: clf-c02
lang: it
title: "Database su AWS: RDS, Aurora, DynamoDB e motori dedicati"
summary: "Database gestiti in proprio o come servizio gestito, relazionali contro NoSQL, quale motore dedicato è adatto a cache, grafi o documenti, e come AWS DMS sposta un database con tempi di inattività ridotti."
---

## Scenario

Un'azienda di prenotazioni di viaggi fa girare Oracle su due server nel proprio data center. Il team database dedica due giorni per trimestre alle patch e alla verifica dei backup, e un disco guasto l'anno scorso ha causato un'interruzione di sei ore. La nuova app mobile ha bisogno di un archivio per il carrello della spesa che risponda in pochi millisecondi a qualsiasi scala, anche durante le vendite lampo. Il team antifrode vuole trovare reti di account collegati che condividono carte, dispositivi e indirizzi. Il responsabile dei dati riceve un ticket: "Proporre un database per ogni esigenza e un modo per spostare Oracle con meno di un'ora di inattività."

## Cosa è necessario sapere

### Gestito in proprio o come servizio gestito

Su AWS si può far funzionare un database in due modi.

| Approccio | Chi gestisce | Cosa gestisce AWS | Quando scegliere |
|---|---|---|---|
| **Database su Amazon EC2** | Installazione del motore, patch, backup, replica, failover, sistema operativo | Hardware, hypervisor | Motore o versione insoliti, serve accesso a livello di sistema operativo |
| **Servizio di database gestito** | Schema, dati, utenti, ottimizzazione e impostazioni scelte | Provisioning, patch, backup, failover, hardware | La maggior parte dei carichi di lavoro, per eliminare il lavoro di routine |

I fine settimana trimestrali dedicati a patch e backup sono proprio il tipo di lavoro che un servizio gestito elimina.

### Database relazionali: Amazon RDS

Un **database relazionale** memorizza i dati in tabelle con righe e colonne, fa rispettare le relazioni e si interroga con SQL. **Amazon Relational Database Service (Amazon RDS)** esegue motori relazionali come servizio gestito. I motori supportati includono MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server e IBM Db2. RDS si occupa di:

- **Backup automatici** con ripristino a un momento preciso, e snapshot manuali.
- **Patch** all'interno di una finestra di manutenzione scelta.
- **Distribuzioni Multi-AZ**: uno standby in un'altra Availability Zone con failover automatico.
- **Read replica**: copie che gestiscono il traffico di lettura e alleggeriscono il database principale.

### Amazon Aurora

**Amazon Aurora** è un motore di database relazionale progettato da AWS per il cloud e compatibile con **MySQL** e **PostgreSQL**. Il suo livello di storage è distribuito su più Availability Zone e cresce automaticamente. **Aurora Serverless** adatta la capacità alla domanda. Si sceglie Aurora quando si vuole la compatibilità con MySQL o PostgreSQL con prestazioni e disponibilità superiori a quelle di un motore standard su RDS.

### NoSQL: Amazon DynamoDB

I database **NoSQL** memorizzano i dati in formati flessibili, come coppie chiave-valore o documenti, e scalano in orizzontale. **Amazon DynamoDB** è un database **NoSQL serverless** per dati chiave-valore e documentali. Si crea una tabella e si sceglie una chiave primaria; non ci sono server né dimensioni di istanza. Offre prestazioni nell'ordine di pochi millisecondi a qualsiasi scala. La capacità **on-demand** addebita per richiesta, e le **tabelle globali** replicano i dati tra Regioni. Il carrello della spesa si adatta bene a DynamoDB.

### Database dedicati

| Esigenza | Servizio | Note |
|---|---|---|
| Cache in memoria, archivio di sessione | **Amazon ElastiCache** | Valkey, Redis OSS o Memcached; letture in microsecondi davanti a un database |
| Database in memoria durevole | **Amazon MemoryDB** | Compatibile con Valkey e Redis OSS, con durabilità |
| Relazioni a grafo | **Amazon Neptune** | Reti antifrode, reti sociali, grafi di raccomandazione |
| Documenti JSON compatibili con MongoDB | **Amazon DocumentDB** | Carichi di lavoro documentali che usano i driver MongoDB |
| Data warehouse per l'analisi | **Amazon Redshift** | Query analitiche di grandi dimensioni, trattate nella lezione sull'analisi |

### Relazionale o NoSQL

| Domanda | Relazionale (RDS, Aurora) | NoSQL (DynamoDB) |
|---|---|---|
| Forma dei dati | Schema fisso, tabelle correlate | Elementi flessibili, accesso per chiave |
| Query | Join complessi e SQL ad hoc | Schemi di accesso noti tramite chiave |
| Scalabilità | Principalmente verticale, più read replica | Orizzontale, praticamente illimitata |
| Uso tipico | Ordini, contabilità, ERP | Carrelli, sessioni, profili utente, stato dei giochi |

### Migrazione dei database: AWS DMS

**AWS Database Migration Service (AWS DMS)** sposta i dati da un database di origine a una destinazione su AWS. L'origine resta in uso durante lo spostamento, e DMS può continuare a replicare le modifiche fino al passaggio finale, mantenendo breve l'inattività. Supporta migrazioni **omogenee** (Oracle verso Oracle) ed **eterogenee** (Oracle verso Aurora PostgreSQL). Per gli spostamenti eterogenei, lo **AWS Schema Conversion Tool** e DMS Schema Conversion convertono lo schema e gli oggetti di codice.

## Come funziona nella pratica

Il responsabile dei dati scrive la proposta.

```text
Esigenza                      Servizio                      Motivo
Database prenotazioni (Oracle) Amazon RDS for Oracle,        Stesso motore, patch e backup gestiti,
                              Multi-AZ                      standby nella seconda AZ
Carrello della spesa          Amazon DynamoDB, on-demand    Millisecondi a qualsiasi scala,
                                                            nessun server, pagamento per richiesta
Cache di sessione e ricerca   Amazon ElastiCache (Valkey)   Letture in microsecondi sui dati più richiesti
Reti di frode                 Amazon Neptune                Query su grafo tra carte, dispositivi
                                                            e indirizzi condivisi
Migrazione                    AWS DMS, full load più        L'origine resta attiva, passaggio in una
                              replica continua              breve finestra di modifica
```

### Il piano di passaggio di Oracle

1. Creare l'istanza RDS for Oracle con Multi-AZ, un periodo di conservazione dei backup e una finestra di manutenzione al di fuori degli orari di picco delle prenotazioni.
2. Creare un'istanza di replica DMS, gli endpoint di origine e destinazione e un task con **full load e change data capture**.
3. Lasciare completare il full load mentre le prenotazioni proseguono sui vecchi server. DMS applica poi le modifiche in corso.
4. Nella finestra di modifica, interrompere le scritture sull'origine, lasciare che DMS applichi le ultime modifiche, indirizzare l'applicazione all'endpoint RDS e verificare.
5. Tenere i vecchi server in sola lettura per una settimana, come piano di ripiego.

### Impostazioni che il team deve ancora decidere

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

Il comando mostra cosa chiede ancora un servizio gestito: motore, dimensione, storage, Multi-AZ, conservazione dei backup e cifratura. La password dell'amministratore è memorizzata in AWS Secrets Manager invece che nella riga di comando.

## Errori comuni

- **Far girare un database su EC2 per risparmiare senza contare il tempo del personale.** Patch, backup e failover sono lavoro reale; RDS li svolge.
- **Confondere Multi-AZ con le read replica.** Multi-AZ serve per la disponibilità, con failover automatico. Le read replica servono a scalare le letture.
- **Scegliere DynamoDB per join complessi e report ad hoc.** NoSQL è adatto a schemi di accesso noti; il relazionale a query complesse.
- **Pensare che Aurora sia un dialetto SQL separato.** È compatibile con MySQL e PostgreSQL.
- **Usare ElastiCache come sistema di riferimento.** È una cache; i dati autorevoli vanno in un database.

## Focus sull'esame

- Spiegare la differenza tra un database su EC2 e un servizio di database gestito.
- Scegliere RDS o Aurora per esigenze relazionali e DynamoDB per NoSQL serverless.
- Associare le esigenze dedicate a ElastiCache, MemoryDB, Neptune e DocumentDB.
- Sapere cosa forniscono rispettivamente Multi-AZ e le read replica.
- Riconoscere AWS DMS per migrare database con tempi di inattività minimi, anche tra motori diversi.

## Riepilogo

- I database gestiti tolgono al team il lavoro di provisioning, patch, backup e failover.
- RDS esegue MySQL, PostgreSQL, MariaDB, Oracle, SQL Server e Db2; Aurora è il motore compatibile con MySQL e PostgreSQL di AWS.
- DynamoDB è NoSQL serverless con prestazioni nell'ordine di pochi millisecondi a qualsiasi scala.
- ElastiCache fa da cache, Neptune gestisce i grafi, DocumentDB gestisce documenti compatibili con MongoDB.
- AWS DMS migra i database mentre l'origine resta in funzione.
