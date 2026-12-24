---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: it
title: "Archiviazione su AWS: classi di archiviazione S3, EBS, EFS, FSx e backup"
summary: "Archiviazione a oggetti, a blocchi e a file, come le classi S3 e le regole di ciclo di vita bilanciano costo e velocità di accesso e le opzioni ibride e di backup."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Chiusura della sala server e piano di conservazione decennale per uno studio legale
Uno studio legale che chiude la propria sala server necessita di quattro modelli di storage più backup centralizzati: (1) contratti scansionati aperti frequentemente per 30 giorni, raramente tra i mesi 2 e 12 e archiviati per 10 anni, (2) disco persistente a bassa latenza per un database documentale su EC2, (3) unità Windows condivise che conservino permessi SMB Active Directory e (4) cache locale nelle filiali su linee WAN lente. Associare servizi a oggetti, blocchi, file, ibridi e di backup mantiene i dati durevoli ed economici.
:::

## Storage a oggetti, a blocchi e a file su AWS

| Categoria storage | Servizio AWS | Protocollo / collegamento | Persistenza e ambito Multi-AZ | Adattamento allo studio legale |
|---|---|---|---|---|
| **Oggetti** | **Amazon S3** | API HTTPS (bucket piatti + chiavi oggetto) | Durabilità elevatissima su più AZ (escluse classi One Zone) | Contratti scansionati, backup, data lake, siti statici |
| **Blocchi (persistente)** | **Amazon EBS** | Un volume Single-AZ si collega a EC2 in quella AZ | Persiste tra stop/start EC2. Gli snapshot possono essere copiati in un'altra Regione. | Disco database documentale EC2 (`gp3` SSD) |
| **Blocchi (effimero)** | **EC2 Instance Store** | NVMe/SSD fissato fisicamente all'host | **Temporaneo**: dati persi a stop o terminazione | Solo scratch e cache sacrificabili |
| **File (Linux NFS)** | **Amazon EFS** | File system **NFS** elastico serverless | Montato simultaneamente da molte istanze Linux su più AZ | Contenuti web o applicativi Linux condivisi |
| **File (Windows / specializzato)** | **Amazon FSx** | **FSx for Windows File Server (SMB + AD)**, FSx for Lustre (HPC), NetApp ONTAP, OpenZFS | File system gestiti Multi-AZ | Unità Windows condivise con permessi NTFS nativi AD |
| **Cache ibrida** | **AWS Storage Gateway** | **Amazon S3 File Gateway** espone bucket S3 come condivisioni SMB/NFS locali con cache | Collega sedi locali ad S3 | Filiali su collegamenti lenti |
| **Backup centrale** | **AWS Backup** | **Piani di backup** e vault unificati basati su tag su EBS, EFS, FSx, RDS, DynamoDB e S3 | Punti di ripristino automatici cross-Region e cross-account | Policy giornaliera sul tag `backup=daily` |

Nel valutare il failover, distingua EBS Single-AZ dai [volumi Multi-AZ di EBS](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html). I volumi Multi-AZ `gp3` e `io2` supportati replicano in modo sincrono verso uno standby in una seconda Availability Zone della stessa Regione; lo standby non serve letture né scritture fino al failover.

## Scegliere la giusta classe di archiviazione Amazon S3

| Classe S3 | Modello di accesso | Velocità di recupero | Distinzione chiave d'esame |
|---|---|---|---|
| **S3 Standard** | Dati attivi con accesso frequente | Millisecondi (nessun costo recupero) | Predefinita per scansioni calde (giorni 0-30) |
| **S3 Intelligent-Tiering** | Accessi **sconosciuti o variabili** | Millisecondi (spostamento automatico) | Piccola tariffa monitoraggio; zero costo recupero; ottimizzazione automatica |
| **S3 Standard-IA** | Accesso poco frequente, bisogno immediato | Millisecondi (costo per GB recuperato) | Dati poco frequenti Multi-AZ (giorni 30-365) |
| **S3 One Zone-IA** | Dati poco frequenti e **ricreabili** | Millisecondi | Salvato in **una sola AZ** (più economico, perso se la AZ fallisce) |
| **S3 Express One Zone** | Dati caldi a latenza minima in una AZ | Millisecondi a cifra singola | Classe S3 più performante |
| **S3 Glacier Instant Retrieval** | Archivio letto ~1 volta/trimestre, bisogno **immediato** | Millisecondi | Costo archivio con recupero immediato |
| **S3 Glacier Flexible Retrieval** | Archivi letti raramente | **Da minuti a ore** | Archivio economico bilanciato |
| **S3 Glacier Deep Archive** | Conservazione 7-10 anni per conformità | **Ore** (di solito 12 ore standard) | **Classe S3 meno costosa** |

## Automatizzare l'invecchiamento dei contratti con le regole S3 Lifecycle

Le regole **S3 Lifecycle** cambiano classe di archiviazione o rendono gli oggetti idonei alla scadenza in base a filtro ed età. Questo esempio imposta le transizioni per il prefisso `scans/`. Concordi l'evento di avvio e i requisiti di conservazione con il responsabile prima di aggiungere la scadenza. Per la protezione obbligatoria dalla cancellazione valuti [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html).

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

## Leggere i controlli di archiviazione senza modificare il bucket

Il ticket legale richiede prove che versioning e regole lifecycle siano configurati, partendo da richieste di sola lettura. Il seguente esercizio locale in due fasi usa comandi AWS CLI v2 che recuperano lo stato. Bucket e output sono fixture simulati di formazione.

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "Ispezionare le prove di versioning e lifecycle",
  "prompt": "Verifichi lo stato del versioning sul bucket archivio di formazione, poi ispezioni la transizione lifecycle. Non scriva, elimini o modifichi la configurazione del bucket.",
  "trademark": "Fixture locale illustrativo AWS CLI basato sulla documentazione AWS CLI. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "Verifica storage di sola lettura AWS CloudShell",
  "envBadge": "Fixture locale simulato",
  "welcome": "Fixture archivio di formazione. Bucket: oca-training-archive-example. Questa simulazione non invia richieste AWS e non modifica lo stato del bucket.",
  "helpText": "Traguardo 1 legge il versioning. Traguardo 2 legge le regole lifecycle. Una regola di transizione non prova un backup o un ripristino riuscito.",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "Traguardo 1: recuperi il campo Status del versioning per l'esatto bucket di formazione.",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "Il versioning è abilitato nella risposta simulata. Ciò può preservare versioni precedenti dopo una sovrascrittura, ma non dimostra un ripristino testato né un backup separato.",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "Questo ticket richiede prove di sola lettura. Non modifichi la configurazione di versioning del bucket."
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "Mantenga il bucket esatto, la proiezione dello stato e la Regione indicati nel suggerimento."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Il versioning è il primo traguardo attivo. Legga prima il suo stato prima di ispezionare la regola lifecycle."
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "Traguardo 2: dopo il versioning, elenchi ID, stato, prefisso e transizione della regola lifecycle configurata per lo stesso bucket.",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "La regola simulata si applica al prefisso logs/ e sposta gli oggetti corrispondenti dopo 90 giorni. Confermi che prefisso e tempistica coincidano con la policy approvata prima di qualsiasi modifica.",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "La lettura del versioning è già completata. Proseguire con la lettura lifecycle sullo stesso bucket."
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "Questo esercizio è un'ispezione, non una modifica di configurazione. Usi l'operazione get per leggere la regola corrente."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Mantenga il bucket esatto, la proiezione del prefisso e il formato output per verificare la regola rispetto al ticket."
        }
      ]
    }
  ]
}
```

Una transizione abilitata verso `GLACIER` non equivale a un job di backup completato. Lifecycle gestisce transizioni di classe e scadenze; AWS Backup gestisce piani e punti di ripristino. Un test di ripristino dovrebbe usare una posizione isolata senza sovrascrivere il bucket attivo dei contratti.

Per lo studio legale, associ requisito legale e tempo di recupero prima di ottimizzare il costo: S3 Standard per scansioni frequenti, Intelligent-Tiering quando il pattern è incerto, e mai One Zone-IA per l'unica copia di un contratto firmato. Il fixture sposta `logs/` dopo 90 giorni e non rappresenta una conservazione decennale: in produzione verifichi prefisso, tag, legal hold e interazione tra versioni correnti e non correnti.

Infine abbini l'interfaccia storage ai client: EBS per dischi database a blocchi, EFS per NFS condiviso Linux, FSx for Windows File Server per SMB/Active Directory, S3 come API oggetti, Storage Gateway per cache locale nelle filiali e AWS Backup per centralizzare i piani compatibili.

:::predict Preveda prima di controllare: un team necessita di un file system condiviso montato simultaneamente da 15 istanze EC2 **Windows** tramite **SMB** e **permessi Active Directory**, E di una classe S3 per dati con accessi **del tutto imprevedibili**. Indichi entrambi i servizi AWS esatti.
**1. Amazon FSx for Windows File Server** (condivisioni SMB gestite con integrazione nativa Active Directory; **Amazon EFS** è solo NFS per Linux). **2. Amazon S3 Intelligent-Tiering** (sposta automaticamente gli oggetti tra livelli al cambiare dei pattern di accesso).
:::

:::warning Trappole comuni d'esame sullo storage AWS
- **Archiviare dati persistenti su EC2 Instance Store**: è effimero e va perso allo stop o alla terminazione; usi **Amazon EBS** per dischi a blocchi persistenti.
- **Scegliere EFS per condivisioni SMB Windows**: EFS parla NFS per Linux; usi **Amazon FSx for Windows File Server** per condivisioni Windows SMB/AD.
- **Mettere dati insostituibili in S3 One Zone-IA**: risiede in una sola Availability Zone; la usi solo per dati facilmente ricreabili.
- **Aspettarsi letture al millisecondo da Glacier Deep Archive**: Deep Archive richiede ore per il ripristino; scelga **S3 Glacier Instant Retrieval** per accesso immediato.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.6)
- Distingua S3 (oggetti), EBS (blocchi persistenti), EC2 Instance Store (temporaneo) e file system condivisi come Amazon EFS e Amazon FSx for Windows File Server.
- Padroneggi le **classi S3**: **Intelligent-Tiering** (sconosciuto/variabile), **One Zone-IA** (ricreabile), **Glacier Instant** (archivio in ms), **Glacier Flexible** (minuti-ore) e **Glacier Deep Archive** (costo minimo, ore).
- Conosca **S3 Lifecycle** (transizioni + scadenza), **AWS Storage Gateway / S3 File Gateway** (cache ibrida locale verso S3) e **AWS Backup** (piani centralizzati cross-servizio).
:::
