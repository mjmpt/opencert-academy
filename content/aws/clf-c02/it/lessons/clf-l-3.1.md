---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: it
title: "Modi per distribuire e operare su AWS: console, CLI, SDK, CloudFormation e connettività"
summary: "Come persone e programmi accedono ad AWS, perché Infrastructure as Code batte i clic manuali, i modelli cloud, ibrido e on-premises e le opzioni per collegare una sede ad AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Priorità dello sprint: ambienti ripetibili e connettività dei magazzini
Un'azienda logistica ha creato il proprio primo ambiente AWS a mano in console; sei mesi dopo nessuno sa perché esista una terza subnet e ricostruire il test ha richiesto due settimane. Nel frattempo i magazzini necessitano di un collegamento privato stabile al sistema di inventario su AWS perché le interruzioni internet bloccano i picchi di preparazione ordini. Risolvere entrambi i ticket richiede **Infrastructure as Code (AWS CloudFormation)** e una scelta chiara tra **AWS Site-to-Site VPN** e **AWS Direct Connect**.
:::

## Modi per interagire con le API di AWS

Console, CLI e SDK inviano richieste autenticate alle API AWS. L'autorizzazione dipende dal principal attivo e dall'azione API. Un flusso in console può invocare più API per conto dell'operatore. CloudFormation può inoltre utilizzare un ruolo di servizio configurato quando opera sulle risorse di uno stack.

| Strumento di accesso | Interfaccia | Utilizzo ideale |
|---|---|---|
| **AWS Management Console** | Interfaccia web nel browser (più **AWS Console Mobile App** per controlli di reperibilità) | Apprendimento, esplorazione, dashboard, verifiche visive una tantum |
| **AWS CLI** e **AWS CloudShell** | Strumento a riga di comando (`aws ...`); **CloudShell** gira pre-autenticata nel browser senza setup locale | Script amministrativi ripetibili e comandi rapidi da terminale |
| **AWS SDKs** | Librerie per linguaggi (Python, Java, JS, Go, .NET) | Richiamare servizi AWS direttamente dal codice applicativo |
| **AWS CloudFormation** e **AWS CDK** | **Template** dichiarativi YAML/JSON distribuiti come **stack** (con **Change Sets** di anteprima); **CDK** genera template con linguaggi di programmazione comuni | **Infrastructure as Code (IaC)** ripetibile e sotto controllo di versione per test e produzione |

Preferisca la console per **operazioni una tantum** e utilizzi script CLI, **AWS Systems Manager** o **CloudFormation** per **processi ripetibili**, così gli ambienti restano identici e verificabili.

## Leggere identità e inventario circoscritto in AWS CloudShell

AWS CloudShell è una shell gestita nel browser avviata dalla AWS Management Console autenticata. Inoltra le credenziali della sessione console alla AWS CLI, evitando di copiare chiavi a lungo termine nel terminale. L'ambiente CloudShell è legato alla Regione: selezionando una Regione si avvia una shell in quella Regione e la variabile `AWS_REGION` imposta il valore predefinito della CLI. Il parametro `--region` sovrascrive tale impostazione per il singolo comando.

La richiesta operativa è deliberatamente di sola lettura. Utilizzi prima STS per identificare account e principal; il fixture atteso corrisponde all'account `111122223333` e al ruolo assunto `TrainingReadOnly`. Se uno dei due valori differisce, si fermi. Non provi un altro profilo, Regione o ruolo. Solo dopo la verifica di identità, usi EC2 `describe-instances` con Regione esplicita `eu-west-1` e filtro tag `Environment=training`. JMESPath limita il risultato a ID istanza, stato e Availability Zone. L'unico risultato del fixture è fermo in `eu-west-1a`: fermo non significa gratuito perché storage EBS collegato e altre risorse possono comunque generare costi.

Una scorciatoia insicura comune consiste nel rimuovere il filtro dopo una risposta vuota. Nel fixture, cambiare il tag a `production` restituisce intenzionalmente `[]`; la risposta corretta è segnalare che non esistono record di formazione corrispondenti, non allargare la lettura. Anche una Regione errata non restituisce alcun campione. Il badge indica che si tratta di una simulazione locale: non crea connessioni AWS reali.

La directory home di CloudShell è specifica della Regione e limitata; i percorsi temporanei vengono riciclati al termine della sessione. Non salvi mai credenziali negli output della lezione. La disponibilità di CloudShell non sostituisce il controllo accessi: ogni chiamata API viene autorizzata per il principal corrente. Se la chiamata di inventario viene negata, conservi l'errore e chieda al proprietario della sandbox di rivedere il ruolo.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "Ispezionare un account di formazione di sola lettura in AWS CloudShell",
  "prompt": "Confermi prima account di formazione e ruolo. Solo dopo ispezioni le istanze con tag training in eu-west-1. Si fermi se l'identità è inattesa.",
  "trademark": "Fixture locale illustrativo AWS CLI basato sulla documentazione AWS. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "Verifica di sola lettura AWS CloudShell",
  "envBadge": "Fixture locale AWS CLI",
  "welcome": "Sandbox di formazione: account atteso 111122223333 e ruolo TrainingReadOnly. Il fixture gira localmente e non invia richieste AWS.",
  "helpText": "Attività 1 è l'identità. Attività 2 è l'inventario e restituisce l'output solo dopo il comando esatto. Il comando con tag production è un controllo negativo opzionale.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Attività 1: esegua la query esatta di identità. Confermi che l'account sia 111122223333 e che l'ARN contenga assumed-role/TrainingReadOnly/. Si fermi se un controllo fallisce.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "L'identità corrisponde all'account di formazione e al ruolo di sola lettura. L'attività di inventario è ora disponibile.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "Esegua e verifichi prima il controllo di identità STS prima di richiedere qualsiasi inventario EC2."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "Mantenga la query esatta di Account e Arn e l'output JSON così da verificare entrambi i campi."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Attività 2: confermata l'identità, elenchi solo le istanze con tag training in eu-west-1 restituendo i tre campi richiesti.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "La lettura circoscritta esatta ha restituito un'istanza di formazione ferma in eu-west-1a. Le operazioni describe leggono lo stato; non avviano né modificano istanze.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "Questo ticket è limitato a eu-west-1. La risposta vuota di eu-west-2 è un controllo negativo intenzionale."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "Questo controllo negativo opzionale con tag production restituisce una lista vuota e non è obbligatorio."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "Mantenga Regione esatta, filtro Environment=training, query a tre campi e output JSON indicati nel suggerimento."
        }
      ]
    }
  ]
}
```

## Laboratorio interattivo: completare un template dichiarativo YAML di CloudFormation

Questo esercizio adatta l'[esempio ufficiale di subnet IPv4 di CloudFormation](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples). Qui il team di rete controlla entrambe le risorse in un solo file utilizzando un diverso intervallo di indirizzi e un'altra Availability Zone.

Completi `network.yaml` collegando `AppSubnetA` all'ID logico `Vpc` e scegliendo `10.20.1.0/24` entro il blocco `10.20.0.0/16` della VPC. Mantenga le proprietà della subnet indentate sotto `AppSubnetA`. `eu-west-1a` colloca la subnet in una Availability Zone di `eu-west-1`.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "Completare e validare una VPC e una subnet CloudFormation",
  "prompt": "Completi network.yaml affinché Resources contenga una risorsa Vpc e una risorsa AppSubnetA. La subnet deve usare Type AWS::EC2::Subnet, un blocco Properties, VpcId: !Ref Vpc, CidrBlock 10.20.1.0/24 e AvailabilityZone eu-west-1a. Non usi commenti al posto delle proprietà YAML.",
  "trademark": "Esercizio simulato di Infrastructure as Code con AWS CloudFormation. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Dentro Resources > AppSubnetA, usi Type: AWS::EC2::Subnet e indenti Properties con VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24 e AvailabilityZone: eu-west-1a.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Sostituisca ogni segnaposto nella mappatura YAML effettiva."
    }
  ],
  "tests": [
    {
      "name": "Dichiara AppSubnetA come subnet EC2 sotto Resources",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA è una mappatura di risorsa reale con il tipo richiesto.",
      "failMsg": "Inserisca AppSubnetA sotto Resources e imposti Type su AWS::EC2::Subnet."
    },
    {
      "name": "Dichiara Vpc come VPC EC2 con il CIDR richiesto",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "La risorsa Vpc dichiarata ha tipo e intervallo padre attesi.",
      "failMsg": "Sotto Resources, dichiari Vpc come AWS::EC2::VPC con CidrBlock 10.20.0.0/16 prima di farvi riferimento."
    },
    {
      "name": "Colloca le proprietà richieste dentro Properties di AppSubnetA",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "Tutti e tre i valori sono annidati sotto la mappatura Properties della subnet.",
      "failMsg": "Mantenga tutti e tre i valori indentati sotto AppSubnetA > Properties nella struttura richiesta."
    },
    {
      "name": "Fa riferimento alla VPC dichiarata invece di copiare un ID fisico",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref collega la subnet all'ID logico della VPC e dichiara una dipendenza.",
      "failMsg": "Usi VpcId: !Ref Vpc dentro la mappatura Properties effettiva."
    },
    {
      "name": "Usa il CIDR di subnet richiesto dentro l'intervallo VPC",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 rientra nell'intervallo VPC dichiarato 10.20.0.0/16.",
      "failMsg": "Imposti la proprietà effettiva CidrBlock su 10.20.1.0/24."
    },
    {
      "name": "Fissa la subnet di esempio in eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "L'esempio di formazione è esplicitamente collocato in eu-west-1a.",
      "failMsg": "Imposti la proprietà effettiva AvailabilityZone su eu-west-1a."
    }
  ]
}
```

### Validazione locale e riferimento verificato

Prima di caricare un template, un linter locale rileva errori di schema che l'editor non vede. La guida ufficiale di `cfn-lint` descrive controlli contro gli schemi CloudFormation e regole aggiuntive, chiarendo che la validazione locale non è un rilascio. Nella sandbox di questa lezione `cfn-lint` 1.64.0 accetta il riferimento seguente con un singolo avviso W3010 perché `eu-west-1a` è indicato esplicitamente a scopo didattico.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Un documento YAML sintatticamente valido può essere comunque un template CloudFormation errato. Il laboratorio verifica le relazioni strutturali, non solo le parole. Dopo la validazione locale utilizzi un change set per esaminare l'impatto previsto prima dell'esecuzione. Un esito positivo di `cfn-lint` non verifica permessi, quote o sicurezza della sostituzione di risorse esistenti.

## Validare il template e poi esaminare un change set prima di applicarlo

In un account di test AWS autorizzato adatti l'[esempio AWS CLI di deploy](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html) per visualizzare in anteprima lo stack di inventario. L'opzione `--no-execute-changeset` crea un change set e si ferma prima di applicare le risorse. Il change set segnalato può essere esaminato nella scheda Change sets dello stack. Verifichi prima account, Regione e nome dello stack. Un change set su uno stack esistente può includere sostituzioni o eliminazioni oltre ad aggiunte.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

Lo stack raggruppa le risorse correlate. `Vpc` e `AppSubnetA` sono ID logici interni al template; `!Ref Vpc` viene risolto nell'ID fisico della VPC nell'account di destinazione. Può riutilizzare il template in un altro account senza copiare un ID VPC fisico dal primo rilascio. CloudFormation deduce dal riferimento che la VPC deve esistere prima della subnet, risparmiando all'operatore di coordinare manualmente l'ordine di creazione.

Controlli il change set per verificare che VPC e subnet previste coincidano con il piano. Se l'anteprima individua la sostituzione di una subnet esistente, verifichi quali carichi la utilizzano e programmi una finestra di migrazione prima di applicarla. Anche quando un change set appare corretto, il rilascio può fallire per quote o permessi. Segua gli eventi dello stack per identificare la risorsa fallita e la risposta del servizio. Documenti eventuali modifiche manuali di emergenza e riallinei il template subito dopo affinché il rilascio successivo corrisponda allo stato previsto.

## Modelli di distribuzione e opzioni di connettività ibrida

Mantenga separati i **modelli di distribuzione** (**Cloud**, **Ibrido**, **On-premises / Private Cloud**) dai **modelli di servizio** (IaaS, PaaS, SaaS):
- **Cloud**: tutti i componenti girano nativamente su AWS.
- **Ibrido**: collega sistemi locali esistenti (come i magazzini) a carichi di lavoro su AWS.
- **On-premises (Private Cloud)**: risorse nel proprio data center tramite virtualizzazione e strumenti di gestione.

| Opzione di connettività ibrida | Percorso e crittografia | Velocità di attivazione | Scenario ideale |
|---|---|---|---|
| **AWS Site-to-Site VPN** | Tunnel **IPsec** cifrato su internet pubblico (assetto tipico) | Dipende dalla prontezza del gateway cliente | Connessione rapida di sede, costo inferiore o **percorso di backup** per Direct Connect |
| **AWS Direct Connect** | Connettività dedicata verso una sede AWS Direct Connect con opzioni di crittografia separate | Dipende dalla fornitura del circuito | Banda e latenza costanti e prevedibili per traffico intenso di magazzino/data center |
| **AWS Client VPN** | VPN gestita per singoli laptop | Rapida | Dipendenti remoti che accedono in sicurezza a risorse VPC private |

Il team logistico può testare prima **Site-to-Site VPN** se il gateway esistente del magazzino la supporta. Una VPN richiede comunque un percorso di rete sottostante: se l'unico collegamento ISP del magazzino cade, cade anche la VPN. Per aumentare la resilienza, il team di rete deve esaminare sia l'ultimo miglio e l'apparato locale sia il lato AWS. Per il personale individuale in lavoro remoto l'esigenza è diversa: **AWS Client VPN** collega gli utenti senza unire l'intera rete del magazzino.

Prima di ordinare **Direct Connect** identifichi la sede di consegna, il circuito idoneo, l'account e le reti che devono essere raggiungibili. Valuti la VPN esistente come percorso di backup. Quando entrambi i percorsi sono attivi, testi il failover durante una finestra di modifica programmata e confermi che i client di inventario raggiungano ancora l'applicazione. Verifichi anche il percorso di ritorno oltre a quello di andata: un test positivo sul router non basta se il traffico di risposta segue un'altra rotta o se un firewall blocca la porta applicativa.

:::predict Preveda prima di controllare: un magazzino richiede connettività privata verso AWS **entro 48 ore**, e banda garantita fuori da internet tra sei mesi. Quale percorso deve andare online questa settimana e quale va ordinato per tra sei mesi?
Distribuisca **AWS Site-to-Site VPN** questa settimana (IPsec cifrato su internet si attiva rapidamente) e ordini **AWS Direct Connect** per tra sei mesi (richiede la fornitura di un circuito fisico privato dedicato), mantenendo la VPN come backup.
:::

:::warning Trappole comuni di distribuzione e connettività
- **Pensare che AWS Direct Connect cifri per impostazione predefinita**: Direct Connect è un circuito privato dedicato fuori da internet pubblico, non cifrato automaticamente; aggiunga VPN o MACsec quando serve la crittografia.
- **Confondere modelli di distribuzione e modelli di servizio**: Cloud, Ibrido e On-premises sono **modelli di distribuzione**; IaaS, PaaS e SaaS sono **modelli di servizio**.
- **Trascurare la conservazione delle risorse all'eliminazione dello stack**: verifichi `DeletionPolicy` e vincoli del servizio prima di usare l'eliminazione come pulizia.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 3 (clf-3.1)
- Associ gli strumenti di accesso: **Console** (visiva una tantum), **CLI/CloudShell** (script da terminale), **SDKs** (codice applicativo), **CloudFormation/CDK** (template, stack e change set IaC ripetibili).
- Separi i tre **modelli di distribuzione**: **Cloud**, **Ibrido** e **On-premises (Private Cloud)**.
- Confronti **AWS Site-to-Site VPN** (IPsec rapido su internet), **AWS Direct Connect** (circuito privato dedicato, latenza costante, tempi più lunghi) e **AWS Client VPN** (singoli laptop remoti).
:::
