---
id: clf-l-3.6
exam: clf-c02
lang: it
title: "Storage su AWS: classi di storage S3, EBS, EFS, FSx e backup"
summary: "Storage a oggetti, a blocchi e di file, come le classi di storage S3 e le regole di ciclo di vita bilanciano costo e velocità di accesso, e le opzioni di storage ibrido e di backup."
---

## Scenario

Uno studio legale sta chiudendo la propria sala server. Conserva contratti scansionati che gli avvocati aprono spesso nel primo mese, raramente dopo e quasi mai dopo un anno, ma lo studio deve conservarli per dieci anni. La sua applicazione di gestione documentale girerà su EC2 e ha bisogno di un disco veloce per il database. Gli utenti Windows vogliono un'unità condivisa con gli stessi permessi sulle cartelle che hanno oggi. Due filiali con collegamenti lenti vogliono l'accesso locale ai file recenti. Il responsabile IT riceve un ticket: "Un servizio di storage per ogni esigenza, un piano di costi per i contratti e un piano di backup che copra tutto."

## Cosa è necessario sapere

### Tre tipi di storage

| Tipo | Come sono memorizzati i dati | Servizi AWS | Accesso |
|---|---|---|---|
| **Oggetti** | Oggetti interi con metadati in un bucket piatto | **Amazon S3** | API HTTP, da qualsiasi luogo con i permessi |
| **Blocchi** | Blocchi di dimensione fissa su un volume, come un disco rigido | **Amazon EBS**, instance store | Collegati a un'istanza EC2 |
| **File** | File e cartelle in un file system condiviso | **Amazon EFS**, **Amazon FSx** | Montati da molti server tramite NFS o SMB |

### Amazon S3

**Amazon Simple Storage Service (Amazon S3)** memorizza oggetti nei **bucket**. Ogni oggetto ha una chiave (il suo nome), i dati e i metadati. S3 scala senza limiti da pianificare, ed è progettato per un'altissima durabilità grazie alla memorizzazione ridondante dei dati. Viene usato per backup, data lake, siti web statici, contenuti multimediali e file applicativi. L'accesso si controlla con policy IAM, policy dei bucket e impostazioni di Block Public Access.

### Classi di storage S3

| Classe | Ideale per | Nota |
|---|---|---|
| **S3 Standard** | Dati consultati di frequente | Nessun costo di recupero |
| **S3 Intelligent-Tiering** | Modelli di accesso sconosciuti o variabili | Sposta automaticamente gli oggetti tra i livelli di accesso |
| **S3 Standard-IA** | Dati consultati raramente che devono essere letti rapidamente | Prezzo di storage più basso, costo di recupero |
| **S3 One Zone-IA** | Dati consultati raramente e ricreabili | Memorizzati in una sola Availability Zone |
| **S3 Express One Zone** | Latenza molto bassa per dati usati di frequente in una AZ | Classe ad alte prestazioni |
| **S3 Glacier Instant Retrieval** | Dati d'archivio letti circa una volta al trimestre, necessari in millisecondi | Prezzo d'archivio, accesso immediato |
| **S3 Glacier Flexible Retrieval** | Archivi letti di rado, accettabili minuti o ore | Costo basso |
| **S3 Glacier Deep Archive** | Conservazione a lungo termine letta una o due volte l'anno, accettabili ore | Costo più basso in assoluto |

### Ciclo di vita di S3

Le regole di **S3 Lifecycle** spostano gli oggetti in classi meno costose man mano che invecchiano (**azioni di transizione**) e li eliminano quando non servono più (**azioni di scadenza**). Le regole possono applicarsi a un intero bucket, a un prefisso o agli oggetti con un tag. È così che il piano dei contratti funziona senza che nessuno sposti i file a mano.

### Amazon EBS e instance store

**Amazon Elastic Block Store (Amazon EBS)** fornisce volumi di storage a blocchi per le istanze EC2. Un volume Single-AZ si collega a un'istanza EC2 nella stessa Availability Zone. EBS Multi-AZ replica in modo sincrono i volumi gp3 e io2 compatibili verso una seconda zona della stessa Regione. La replica di standby gestisce letture e scritture dopo il failover. Mantiene i suoi dati quando l'istanza si arresta. Gli **snapshot** sono backup di un volume in un dato momento, memorizzati da AWS, che si possono copiare in altre Regioni. I tipi di volume differiscono per prestazioni e prezzo, da SSD per uso generico a SSD con IOPS provisionati per database esigenti.

**Instance store** è un disco temporaneo collegato fisicamente all'host. I suoi dati si perdono quando l'istanza si arresta o viene terminata. Va usato solo per cache e dati temporanei.

### Storage di file: Amazon EFS e Amazon FSx

- **Amazon EFS** è un file system elastico e serverless per carichi di lavoro Linux tramite NFS. Molte istanze in diverse Availability Zone possono montarlo contemporaneamente, e cresce e si riduce automaticamente.
- **Amazon FSx** offre file system completamente gestiti basati su file system diffusi: **FSx for Windows File Server** (SMB, integrazione con Active Directory, permessi Windows), **FSx for Lustre** (calcolo ad alte prestazioni), **FSx for NetApp ONTAP** e **FSx for OpenZFS**.

### Storage ibrido: AWS Storage Gateway

**AWS Storage Gateway** dà alle applicazioni on-premises l'accesso allo storage cloud. **Amazon S3 File Gateway** presenta i bucket S3 come condivisione di file NFS o SMB in ufficio, con una cache locale per i file recenti. Altri tipi di gateway servono volumi e backup su nastro virtuale.

### Backup: AWS Backup

**AWS Backup** centralizza e automatizza i backup di servizi come EBS, EFS, FSx, RDS, DynamoDB e S3. Un **piano di backup** definisce la pianificazione, la conservazione e le regole di copia, e le risorse si assegnano tramite tag. I **backup vault** conservano i punti di ripristino, che si possono copiare in un'altra Regione o in un altro account.

## Come funziona nella pratica

Il responsabile IT scrive il piano di storage.

```text
Esigenza                      Servizio                        Impostazione
Contratti scansionati         Bucket Amazon S3 contracts-prod Regola di ciclo di vita sotto
Disco del database per l'app  Volume Amazon EBS gp3           Cifrato, snapshot giornalieri
Unità condivisa Windows       FSx for Windows File Server     Unito all'AD dello studio,
                                                              distribuzione Multi-AZ
Filiali                       Amazon S3 File Gateway          Condivisione SMB, cache locale
Backup                        AWS Backup                      Piano per tag backup=daily
```

### La regola di ciclo di vita dei contratti

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

Le nuove scansioni iniziano in S3 Standard mentre gli avvocati le usano. Dopo 30 giorni passano a Standard-IA, leggibili ancora in millisecondi. Dopo un anno passano a Glacier Deep Archive, la classe più economica, dove un ripristino richiede ore. Dopo dieci anni scadono. Lo studio avvisa gli avvocati che i contratti più vecchi di un anno richiedono una richiesta di ripristino.

### Il piano di backup

Il piano di AWS Backup viene eseguito ogni giorno alle 01:00, conserva i backup giornalieri per 35 giorni e quelli mensili per sette anni, e copia i punti di ripristino mensili in una seconda Regione. Ogni volume EBS e il file system FSx hanno il tag `backup=daily`, così le nuove risorse vengono incluse automaticamente.

## Errori comuni

- **Usare instance store per dati che devono essere conservati.** Si perde quando l'istanza si arresta.
- **Aspettarsi che un volume EBS si colleghi a molte istanze o a un'altra AZ.** Per i file condivisi usare EFS o FSx; per spostare un volume usare gli snapshot.
- **Scegliere EFS per le condivisioni di file Windows.** EFS è NFS per Linux; le condivisioni SMB Windows usano FSx for Windows File Server.
- **Archiviare in Deep Archive dati che servono in pochi minuti.** I ripristini richiedono ore; usare Glacier Instant Retrieval o Standard-IA.
- **Conservare l'unica copia di dati importanti in One Zone-IA.** Risiede in una sola AZ; usarla solo per dati che si possono ricreare.

## Focus sull'esame

- Distinguere storage a oggetti, a blocchi e di file e associarli a S3, EBS e EFS o FSx.
- Scegliere una classe di storage S3 in base alla frequenza di accesso e al tempo di recupero.
- Spiegare come le regole di S3 Lifecycle spostano e fanno scadere gli oggetti.
- Sapere che instance store è temporaneo e che EBS persiste indipendentemente dall'istanza.
- Riconoscere Storage Gateway per l'accesso ibrido e AWS Backup per la gestione centralizzata dei backup.

## Riepilogo

- S3 è storage a oggetti in bucket; EBS è storage a blocchi per una singola istanza; EFS e FSx sono file system condivisi.
- Le classi S3 vanno da Standard, per l'accesso frequente, a Glacier Deep Archive, per il costo più basso.
- Le regole di ciclo di vita spostano e fanno scadere gli oggetti automaticamente in base a età, prefisso o tag.
- FSx for Windows File Server serve condivisioni SMB con permessi Windows; EFS serve Linux tramite NFS.
- Storage Gateway collega i siti on-premises allo storage cloud; AWS Backup centralizza i piani di backup.
