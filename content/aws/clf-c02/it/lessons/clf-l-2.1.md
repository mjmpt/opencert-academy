---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: it
title: "Il modello di responsabilità condivisa AWS: sicurezza del cloud, sicurezza nel cloud"
summary: "Cosa protegge AWS, cosa protegge il cliente, come si sposta il confine tra Amazon EC2, Amazon RDS, AWS Lambda e Amazon S3 e quali controlli sono condivisi."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Avvio dell'audit di sicurezza per una startup fintech
Un revisore esterno pone tre domande nette a una startup fintech: *Chi applica le patch al sistema operativo Linux sui vostri server web Amazon EC2? Chi aggiorna il motore PostgreSQL su Amazon RDS? Chi controlla se il bucket Amazon S3 con gli estratti conto dei clienti è pubblico?* Rispondere «AWS gestisce la sicurezza» fallisce subito; ogni risposta deriva direttamente dall'**AWS Shared Responsibility Model**.
:::

## Sicurezza DEL cloud (AWS) contro Sicurezza NEL cloud (cliente)

AWS divide chiaramente la sicurezza cloud in due metà:
- **AWS è responsabile della Sicurezza DEL cloud**: sicurezza fisica e controlli ambientali dei data center, hardware (server, dischi, router), infrastruttura globale (Regioni, AZ, Edge Location), hypervisor di virtualizzazione e strati software dei servizi gestiti.
- **Il cliente è responsabile della Sicurezza NEL cloud**: classificazione e scelte di crittografia dei dati, utenti/ruoli/MFA **IAM**, regole firewall di rete (Security Groups e Network ACLs), sistemi operativi guest su EC2, codice applicativo e impostazioni di accesso pubblico.

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "Come si sposta il confine tra Sicurezza DEL cloud e Sicurezza NEL cloud sui servizi AWS",
  "caption": "Passando da Amazon EC2 a RDS, Lambda e S3, AWS gestisce una parte maggiore dello stack, ma dati dei clienti, accessi IAM e scelte di crittografia restano SEMPRE responsabilità del cliente.",
  "trademark": "Diagramma architetturale originale di OpenCert Academy basato sulla documentazione AWS. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "nodes": [
    { "id": "ec2", "role": "Infrastruttura (IaaS)", "label": "Amazon EC2" },
    { "id": "rds", "role": "DB gestito", "label": "Amazon RDS" },
    { "id": "lam", "role": "Serverless", "label": "AWS Lambda" },
    { "id": "s3", "role": "Storage astratto", "label": "Amazon S3" }
  ],
  "edges": [
    { "from": "ec2", "to": "rds", "label": "AWS gestisce OS + motore DB" },
    { "from": "rds", "to": "lam", "label": "AWS gestisce runtime + scala" },
    { "from": "lam", "to": "s3", "label": "AWS gestisce livello storage" }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2: il cliente applica patch all'OS guest e configura i Security Groups",
      "note": "AWS protegge il data center fisico, l'hardware host e l'hypervisor. Il cliente aggiorna l'OS guest Linux/Windows, configura i Security Groups, gestisce IAM e cifra i dati.",
      "activeNodes": ["ec2"],
      "states": { "ec2": "OS guest = Cliente" },
      "badge": "Massima flessibilità, quota operativa cliente più alta"
    },
    {
      "label": "2. Amazon RDS: AWS aggiorna OS host e motore DB nella finestra scelta",
      "note": "AWS gestisce gli aggiornamenti del motore e i backup automatici se abilitati. Il cliente verifica finestra di manutenzione e conservazione backup, testa i ripristini e gestisce utenti DB, Security Groups, crittografia e dati.",
      "activeNodes": ["ec2", "rds"],
      "activeEdge": "ec2->rds",
      "states": { "rds": "Motore DB = AWS" },
      "badge": "Firewall DB, crittografia e utenti restano al cliente"
    },
    {
      "label": "3. AWS Lambda: AWS mantiene la piattaforma e i runtime gestiti",
      "note": "AWS gestisce gli host sottostanti. Questa funzione usa un runtime gestito in modalità Auto. Per funzioni container il proprietario ricrea e ridistribuisce da un'immagine aggiornata. Codice, dipendenze, IAM e dati restano responsabilità del cliente.",
      "activeNodes": ["rds", "lam"],
      "activeEdge": "rds->lam",
      "states": { "lam": "Codice & IAM = Cliente" },
      "badge": "Nessun server da patchare, ma codice e permessi IAM restano suoi"
    },
    {
      "label": "4. Amazon S3: il cliente gestisce Bucket Policies, Block Public Access e dati",
      "note": "AWS gestisce lo storage e cifra a riposo i nuovi oggetti. Il cliente verifica S3 Block Public Access e bucket policies, sceglie eventuali chiavi AWS KMS e classifica i dati.",
      "activeNodes": ["lam", "s3"],
      "activeEdge": "lam->s3",
      "states": { "s3": "Dati & Accesso = SEMPRE Cliente" },
      "badge": "Dati, accessi (IAM) e scelte di crittografia NON passano MAI ad AWS"
    }
  ]
}
```

## Controlli ereditati, condivisi e specifici del cliente

| Categoria di controllo | Significato | Esempi concreti per l'esame AWS |
|---|---|---|
| **Controlli ereditati** | Controlli che il cliente eredita al 100% da AWS (documentati nei report **AWS Artifact**) | Badge di accesso fisico al data center, vigilanza, climatizzazione, smaltimento fisico dei supporti |
| **Controlli condivisi** | Sia AWS sia il cliente applicano il controllo al proprio livello | **Gestione patch** (AWS aggiorna gli host; il cliente aggiorna l'OS guest EC2), **Gestione configurazione**, **Sensibilizzazione e formazione** |
| **Controlli specifici del cliente** | Di esclusiva responsabilità del cliente all'interno dell'applicazione e dell'account | Classificazione dei dati, S3 Block Public Access, policy IAM, sicurezza del codice applicativo |

Verifichi in modo pulito la protezione dall'accesso pubblico S3 a livello di account per la documentazione di audit:

```bash
aws s3control get-public-access-block --account-id 111122223333
```

:::predict Preveda prima di controllare: un ingegnere distribuisce un'istanza **Amazon EC2** con Ubuntu e un'istanza **Amazon RDS** con PostgreSQL. Chi è responsabile di applicare le patch di sicurezza Linux su EC2 e chi applica le patch del motore PostgreSQL su RDS?
**1. Il cliente** applica le patch al sistema operativo guest Ubuntu su **Amazon EC2** (Sicurezza *nel* cloud). **2. AWS** applica le patch del motore PostgreSQL su **Amazon RDS** nella finestra di manutenzione scelta dal cliente (Sicurezza *del* cloud).
:::

:::warning Trappole d'esame sul modello di responsabilità condivisa
- **Pensare che AWS applichi patch agli OS guest EC2**: su EC2 AWS si ferma all'hypervisor; il patching dell'OS guest spetta sempre al cliente.
- **Attribuire ad AWS i permessi pubblici di S3**: bucket policy e impostazioni Block Public Access sono rigorosamente configurazioni del cliente.
- **Dimenticare i controlli condivisi**: **Gestione patch**, **Gestione configurazione** e **Sensibilizzazione e formazione** coinvolgono sempre sia AWS sia il cliente.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 2 (clf-2.1)
- Usi le espressioni esatte: **AWS = Sicurezza DEL cloud** (fisica, hardware, infrastruttura globale, hypervisor, livello servizio gestito); **Cliente = Sicurezza NEL cloud** (dati, IAM, OS guest, Security Groups/NACLs, scelte di crittografia).
- Conosca i **tre controlli condivisi**: **Gestione patch**, **Gestione configurazione** e **Sensibilizzazione e formazione**.
- Ricordi che **dati dei clienti**, **accessi IAM** e **scelte di crittografia** restano responsabilità del cliente su ogni servizio AWS.
:::


## Applicare il confine di responsabilità a quattro servizi

Usi il carico di lavoro e il tipo di servizio per individuare il confine. Il solo nome del servizio non elimina le attività del cliente.

| Voce di audit | Responsabilità AWS | Responsabilità cliente | Prove utili di accettazione |
|---|---|---|---|
| Amazon EC2 | Strutture fisiche, hardware host, rete e virtualizzazione | Patching Linux/Windows guest, pacchetti applicativi, Security Group, accessi IAM e dati | Inventario patch aggiornato, ingress approvato, ruolo assegnato e stato crittografia dati |
| Amazon RDS | Infrastruttura sottostante, OS host e manutenzione del motore database gestito | Utenti e permessi DB, dati, regole di rete, scelte di crittografia e finestra di manutenzione | Versione motore e finestra di manutenzione, revisione utenti DB, ambito Security Group e crittografia |
| AWS Lambda | Server sottostanti, sistema operativo e piattaforma gestita di esecuzione | Codice funzione, configurazione trigger, permessi ruolo di esecuzione, dati applicativi e impostazioni | Ambito trigger, policy ruolo, registro rilasci codice e input/output testati |
| Amazon S3 | Infrastruttura di storage e meccanismi di durabilità | Classificazione dati, accesso agli oggetti, bucket policy, Block Public Access e configurazione crittografia | Revisione bucket policy e accesso pubblico, stato crittografia e percorsi di accesso approvati |

Questa tabella è una guida decisionale, non un trasferimento di responsabilità. Su RDS AWS può gestire il motore e il processo di manutenzione, ma il cliente continua a gestire utenti e contenuti del database. La finestra di manutenzione è una scelta di calendario del cliente, non un permesso di ignorare aggiornamenti disponibili. Su EC2 il cliente gestisce l'OS guest anche se AWS opera l'hypervisor.

Registri per Lambda la modalità di aggiornamento runtime o il digest dell'immagine container accanto al rilascio del codice. «Serverless» descrive le operazioni infrastrutturali svolte da AWS, non il trasferimento di codice, ruolo di esecuzione o dati. Su S3 la durabilità dell'infrastruttura non decide se un oggetto debba essere pubblico o chi possa leggerlo.

Prima dell'audit fintech elenchi ogni controllo per risorsa e proprietario. Una voce contrassegnata «AWS» senza percorso di prova specifico non basta in audit. L'ispezione di sola lettura supporta la revisione ma ha portata limitata: la query `get-public-access-block` a livello di account mostra la configurazione di account, non ogni bucket policy o punto di accesso. Registri account, Regione, risorsa, istante di osservazione e revisore per ogni prova.

### Rivedere le modifiche senza dichiarare più di quanto dimostrino le prove

Per la prossima revisione trimestrale, il proprietario del servizio esporta l'inventario approvato e seleziona un esempio per servizio. Il team infrastruttura firma il registro delle patch EC2 e conferma l'ingress ristretto. Il proprietario database registra versione motore RDS, finestra di manutenzione, revisione utenti e crittografia. Il proprietario app documenta versione Lambda, trigger e azioni consentite dal ruolo. Il proprietario dati verifica bucket policy, Block Public Access e percorsi approvati.

Se manca una patch EC2, il primo referente è il team cliente che gestisce l'OS guest. Se è prevista una manutenzione RDS, occorre coordinarsi con il proprietario database. Se un ruolo Lambda ha un'azione inattesa, occorre rivedere trust policy e policy dei permessi. Se un oggetto S3 è esposto, si controllano policy IAM, bucket policy, access point e Block Public Access. Le garanzie fisiche di AWS sono documentate tramite AWS Artifact; le prove lato cliente provengono dai suoi account e dalle sue procedure.
