---
id: clf-l-3.1
exam: clf-c02
lang: it
title: "Modi per distribuire e gestire le risorse su AWS: console, CLI, SDK, CloudFormation e connettività"
summary: "Come persone e programmi accedono ad AWS, perché l'infrastruttura come codice è preferibile ai singoli clic, i modelli di distribuzione cloud, ibrido e on-premises, e le opzioni per collegare una sede ad AWS."
---

## Scenario

Un'azienda di logistica ha costruito il primo ambiente AWS facendo clic nella console. Sei mesi dopo nessuno sa spiegare perché esista una terza subnet, e ricostruire l'ambiente di test dopo un errore ha richiesto due settimane. Anche i magazzini hanno bisogno di un collegamento privato e stabile verso AWS per il sistema di gestione dell'inventario, che oggi passa su internet pubblica e cade nelle ore di punta. Nello stesso sprint il responsabile del team riceve due ticket: "Rendere gli ambienti ripetibili" e "Decidere come i magazzini si collegano ad AWS".

## Cosa è necessario sapere

### Modi per accedere ad AWS

Ogni modo di lavorare con AWS finisce allo stesso punto: chiamate alle API di AWS. Gli strumenti si differenziano per chi li usa e per quanto il risultato sia ripetibile.

| Metodo | Cos'è | Ideale per |
|---|---|---|
| **AWS Management Console** | Interfaccia web nel browser | Apprendimento, attività occasionali, dashboard, verifiche visive |
| **AWS Console Mobile Application** | App per telefono | Controllare allarmi e risorse in mobilità |
| **AWS CLI** | Strumento a riga di comando per Windows, macOS e Linux | Script e comandi ripetibili dal terminale |
| **AWS CloudShell** | Shell nel browser con la CLI già autenticata | Comandi rapidi senza installare nulla |
| **AWS SDK** | Librerie per Python, Java, JavaScript, .NET, Go e altri linguaggi | Applicazioni che chiamano AWS dal codice |
| **Infrastructure as code** | Modelli o codice che descrivono le risorse | Ambienti ripetibili sotto controllo di versione |

### Attività occasionali o processi ripetibili

L'esame chiede di distinguere questi due casi. Un'attività occasionale, come consultare una fattura o verificare un allarme, si svolge nella console. Tutto ciò che si ripete, come costruire un ambiente o applicare una patch a 50 server, va automatizzato con uno script o descritto come codice. I processi ripetibili riducono gli errori umani, rendono le modifiche verificabili e permettono di ricostruire rapidamente.

### Infrastruttura come codice con AWS CloudFormation

**AWS CloudFormation** permette di creare un **modello**, in YAML o JSON, che descrive le risorse AWS desiderate. CloudFormation le crea come **stack**, nell'ordine corretto, e ne calcola le dipendenze. Aggiornare il modello e lo stack modifica le risorse; eliminare lo stack le rimuove. Lo stesso modello costruisce test e produzione in modo identico, e le modifiche passano da una revisione del codice. I **change set** mostrano che cosa cambierà con un aggiornamento prima di applicarlo. L'**AWS Cloud Development Kit (AWS CDK)** permette agli sviluppatori di scrivere la stessa infrastruttura in un linguaggio di programmazione, e produce modelli CloudFormation.

### Modelli di distribuzione

Il white paper di panoramica di AWS descrive tre modelli di distribuzione del cloud:

| Modello | Significato | Esempio |
|---|---|---|
| **Cloud** | Tutte le parti dell'applicazione girano nel cloud | Un'app di una startup costruita solo su servizi AWS |
| **Ibrido** | Risorse cloud collegate ai sistemi on-premises esistenti | Magazzini in sede, app di inventario su AWS |
| **On-premises (cloud privato)** | Risorse nel proprio data center, con virtualizzazione e strumenti di gestione | Un cloud privato per un ente regolatore che vieta il cloud pubblico |

Il modello ibrido è il più diffuso per le aziende consolidate, perché pochi spostano tutto in una volta. Non confondere questi modelli con i modelli di servizio IaaS, PaaS e SaaS, che descrivono quanto il fornitore gestisce.

### Opzioni di connettività

| Opzione | Cos'è | Quando sceglierla |
|---|---|---|
| **AWS Site-to-Site VPN** | Tunnel IPsec cifrati su internet tra la rete aziendale e AWS | Rapida da configurare, costo più basso, prestazioni legate a internet |
| **AWS Direct Connect** | Connessione di rete privata dedicata dalla sede o da un data center in colocation verso AWS | Banda e latenza costanti, grandi volumi di dati, traffico fuori da internet pubblica |
| **AWS Client VPN** | VPN gestita per i singoli utenti sui laptop | Personale da remoto che deve accedere a risorse private |

Molte aziende le combinano: Direct Connect come percorso principale e Site-to-Site VPN come backup. Direct Connect richiede più tempo per la configurazione, perché bisogna attivare un collegamento fisico.

## Come funziona nella pratica

Il responsabile del team risponde al primo ticket con un modello CloudFormation per la rete. Ecco una versione abbreviata:

```text
AWSTemplateFormatVersion: "2010-09-09"
Description: Test network for the inventory app
Parameters:
  EnvName:
    Type: String
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
      Tags:
        - Key: env
          Value: !Ref EnvName
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Ogni subnet ora esiste per un motivo documentato per iscritto. La distribuzione richiede un solo comando:

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

Lo stesso comando con un altro nome di stack e un altro parametro costruisce un secondo ambiente identico. La ricostruzione che richiedeva due settimane diventa questione di pochi minuti.

### Scelta del collegamento per i magazzini

```text
Requisito                           VPN     Direct Connect
Attivo tra due settimane            sì      no (tempi di attivazione del circuito)
Latenza costante nelle ore di punta no      sì
Traffico fuori da internet pubblica no      sì
Costo                               più basso più alto
```

La decisione: iniziare subito con Site-to-Site VPN, così i magazzini migliorano da subito, ordinare Direct Connect per il magazzino principale e mantenere la VPN come backup una volta attivato il collegamento.

### Rendere ripetibili le operazioni

Il team sposta anche le attività di routine fuori dalla console. L'applicazione delle patch viene eseguita da AWS Systems Manager secondo una pianificazione, e il registro delle modifiche è la cronologia dei modelli in git.

## Errori comuni

- **Costruire la produzione a mano nella console.** Funziona una volta, ma nessuno sa ricostruirla allo stesso modo. Usare CloudFormation per tutto ciò che servirà di nuovo.
- **Confondere i modelli di distribuzione con i modelli di servizio.** Cloud, ibrido e on-premises sono modelli di distribuzione. IaaS, PaaS e SaaS sono modelli di servizio.
- **Pensare che Direct Connect sia cifrato per impostazione predefinita.** È privato e dedicato; i team aggiungono la cifratura, ad esempio una VPN sopra il collegamento, quando serve.
- **Scegliere Direct Connect quando la scadenza è la settimana successiva.** Richiede un circuito fisico; la VPN si attiva più in fretta.
- **Dimenticare che console, CLI e SDK usano le stesse API.** I permessi si applicano allo stesso modo, qualunque sia lo strumento.

## Focus sull'esame

- Scegliere console, CLI, SDK o infrastruttura come codice per un'attività descritta.
- Distinguere le operazioni occasionali dai processi ripetibili e preferire l'automazione per questi ultimi.
- Riconoscere i modelli di distribuzione cloud, ibrido e on-premises.
- Confrontare Site-to-Site VPN, Direct Connect e Client VPN in base ai tempi di attivazione, alla costanza delle prestazioni e al caso d'uso.
- Riconoscere modelli e stack CloudFormation come il servizio AWS per l'infrastruttura come codice.

## Riepilogo

- Console, CLI, CloudShell e SDK chiamano tutti le stesse API di AWS.
- Il lavoro ripetibile va in script o in infrastruttura come codice, non in clic manuali.
- CloudFormation crea stack a partire da modelli; eliminare lo stack rimuove le risorse.
- Cloud, ibrido e on-premises sono i tre modelli di distribuzione; l'ibrido è comune nelle aziende consolidate.
- Site-to-Site VPN è rapida e passa su internet; Direct Connect è un collegamento privato dedicato.
