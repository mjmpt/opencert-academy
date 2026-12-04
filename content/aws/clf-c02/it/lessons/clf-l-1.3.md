---
id: clf-l-1.3
exam: clf-c02
lang: it
title: "Pianificare una migrazione: l'AWS CAF e le strategie di migrazione"
summary: "I vantaggi del passaggio ad AWS, le sei prospettive dell'AWS CAF, le sette strategie di migrazione più comuni e i servizi che spostano server, database e grandi insiemi di dati."
---

## Scenario

Un gruppo ospedaliero ha 220 server in un vecchio data center il cui contratto scade tra 18 mesi. Alcune applicazioni sono pacchetti di fornitori con licenze annuali. Altre sono applicazioni Java interne su Linux. Un cluster VMware esegue circa 60 piccole macchine virtuali. Alcuni sistemi non hanno avuto accessi da anni. Il CIO chiede un piano di migrazione che copra persone, budget e rischi, non solo i server, e vuole che ogni applicazione sia collocata in una categoria chiara prima della riunione del comitato di guida del mese prossimo.

## Cosa è necessario sapere

### Perché migrare

L'esame chiede di capire i vantaggi del passaggio ad AWS, non solo i meccanismi. AWS elenca vantaggi dell'adozione del cloud come la riduzione del rischio aziendale, il miglioramento delle prestazioni ambientali, sociali e di governance (ESG), l'aumento dei ricavi e una maggiore efficienza operativa. Nel caso dell'ospedale, la fine del contratto del data center è il fattore scatenante, ma il caso di business è una consegna più rapida dei nuovi servizi ai pazienti, meno interruzioni e meno tempo del personale dedicato all'hardware.

### L'AWS Cloud Adoption Framework (AWS CAF)

L'**AWS CAF** organizza le indicazioni di AWS per una trasformazione cloud in **sei prospettive**. Ogni prospettiva raggruppa capacità e ha i propri stakeholder. Una migrazione che pianifica solo la parte tecnica di solito si blocca su budget, competenze o governance.

| Prospettiva | Stakeholder | Esempio di preoccupazione |
|---|---|---|
| **Business** | CEO, CFO, responsabili di business | Spesa cloud collegata ai risultati aziendali |
| **People** | HR, responsabili di team, personale | Formazione, nuovi ruoli, cultura e gestione del cambiamento |
| **Governance** | CIO, responsabili di programma, responsabili del rischio | Portafoglio, budget, monitoraggio dei benefici, rischio e conformità |
| **Platform** | Architetti, ingegneri | Landing zone, rete, ambienti, pattern |
| **Security** | CISO, team di sicurezza | Identità, rilevamento, protezione dei dati, risposta agli incidenti |
| **Operations** | Team di operations e supporto | Monitoraggio, gestione degli incidenti, patch, capacità |

Business, people e governance sono le capacità di business. Platform, security e operations sono le capacità tecniche. Il CAF descrive anche gli ambiti di trasformazione (tecnologia, processo, organizzazione e prodotto) e un insieme di fasi: envision, align, launch e scale.

### Le sette strategie di migrazione

AWS Prescriptive Guidance elenca sette strategie di migrazione comuni, spesso chiamate le 7 R. Se ne sceglie una per ogni applicazione, dopo averne valutato valore, costo e rischio.

| Strategia | Che cosa succede | Sforzo tipico |
|---|---|---|
| **Rehost** (lift and shift) | Il server viene spostato così com'è su Amazon EC2 | Basso; è il percorso più rapido |
| **Relocate** | Un intero ambiente VMware viene spostato su VMware Cloud on AWS senza modifiche alle VM | Basso |
| **Replatform** (lift and reshape) | Si apportano piccole modifiche per usare un servizio gestito, per esempio un database su Amazon RDS | Medio |
| **Refactor** (re-architect) | L'applicazione viene riprogettata per usare funzionalità cloud native come serverless o container | Alto; il massimo beneficio nel lungo periodo |
| **Repurchase** (drop and shop) | L'applicazione viene sostituita con un prodotto SaaS | Medio; si spostano licenza e dati |
| **Retain** (revisit) | La si mantiene dove si trova per ora, spesso per una dipendenza o un investimento recente | Nessuno per ora |
| **Retire** | La si spegne perché nessuno ne ha bisogno | Minimo; fa risparmiare subito |

### Servizi che spostano carichi di lavoro e dati

- **AWS Transform MGN** (in precedenza AWS Application Migration Service) esegue la replica continua a livello di blocco dei server di origine verso AWS. Si avviano istanze di test, si verificano e poi si esegue il cutover. È il servizio principale per il rehost. Il materiale di studio più vecchio usa il nome precedente.
- **AWS Database Migration Service (AWS DMS)** sposta i database con tempi di fermo minimi, tra motori uguali o diversi. La sorgente resta online durante lo spostamento.
- **AWS DataSync** copia dati di file via rete dallo storage locale ai servizi di storage AWS come Amazon S3 e Amazon EFS.

## Come funziona nella pratica

Il responsabile della migrazione svolge un'attività di discovery e riporta i 220 server in un foglio del portafoglio.

```text
Portafoglio applicazioni (220 server)

Gruppo       Numero  Esempi                             Strumento
Retire         18    Vecchi server di reportistica, senza accessi  nessuno, archiviare prima i dati
Retain          6    Sistema di laboratorio legato a dispositivi locali  resta, rivedere nel secondo anno
Relocate       60    Cluster VMware (VM piccole)        VMware Cloud on AWS
Rehost         92    Applicazioni Java interne su Linux AWS Transform MGN
Replatform     24    Server PostgreSQL gestiti in proprio  Amazon RDS, AWS DMS
Repurchase     12    Vecchi pacchetti di posta e HR     prodotti SaaS
Refactor        8    API per la prenotazione degli appuntamenti  riprogettazione serverless, fase 2

Piano per ondate
  Ondata 1: retire (libera licenze e spazio nel rack)
  Ondata 2: rehost e relocate (rispetta la scadenza del contratto)
  Ondata 3: replatform e repurchase
  Ondata 4: refactor dopo l'uscita dal data center
```

### Cutover per un server rehostato

Per ogni server Java, il team installa l'agente di replica. AWS Transform MGN copia i dischi in modo continuo su un'area di staging nell'account di destinazione. Il team avvia un'istanza di test, verifica l'applicazione e pianifica il cutover in una finestra di modifica. Al cutover, la replica si allinea, il team avvia l'istanza finale, aggiorna il DNS e tiene il server di origine spento ma integro per un periodo di rollback.

### Coprire la parte relativa alle persone

Usando la prospettiva People, HR e i responsabili di team pianificano la formazione per il personale delle operations prima dell'ondata 2. La prospettiva Governance imposta un budget per ogni ondata e un beneficio da monitorare, come le ore risparmiate nella gestione delle patch. La prospettiva Security definisce la struttura degli account e il logging prima che si sposti il primo server. È questo che il CIO intendeva con "non solo i server".

## Errori comuni

- **Fare il rehost di tutto per impostazione predefinita.** Il rehost è rapido, ma alcune applicazioni conviene dismetterle o sostituirle, il che fa risparmiare di più.
- **Confondere relocate con rehost.** Relocate sposta un intero parco VMware su VMware Cloud on AWS senza toccare le VM. Il rehost sposta i singoli server su EC2.
- **Pianificare solo le prospettive tecniche.** La formazione saltata e la mancanza di un responsabile del budget bloccano le migrazioni tanto quanto i problemi tecnici.
- **Confondere i servizi di migrazione.** La replica dei server è AWS Transform MGN. I database sono AWS DMS. I dati di file via rete sono AWS DataSync.
- **Dimenticare retain.** Mantenere per ora un'applicazione in locale è una decisione valida e documentata.

## Focus sull'esame

- Elencare le sei prospettive dell'AWS CAF e distinguere quelle di business da quelle tecniche.
- Collegare una breve descrizione a una delle sette strategie di migrazione.
- Riconoscere i vantaggi dell'adozione del cloud elencati da AWS, come un rischio aziendale minore e una migliore efficienza operativa.
- Scegliere il servizio giusto per spostare server, database o dati di file.
- Sapere che la prospettiva People copre formazione, ruoli e gestione del cambiamento.

## Riepilogo

- L'AWS CAF raggruppa le indicazioni per l'adozione in sei prospettive: business, people, governance, platform, security e operations.
- Le sette strategie sono rehost, relocate, replatform, refactor, repurchase, retain e retire.
- Ogni applicazione riceve una propria strategia dopo la valutazione di valore, sforzo e rischio.
- AWS Transform MGN esegue il rehost dei server con replica continua a livello di blocco; AWS DMS sposta i database con pochi fermi.
- Un piano di migrazione copre persone, budget e governance oltre ai server.
