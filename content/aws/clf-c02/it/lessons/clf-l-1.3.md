---
id: clf-l-1.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.3]
lang: it
title: "Pianificare una migrazione: AWS CAF e le strategie di migrazione"
summary: "I vantaggi del passaggio ad AWS, le sei prospettive dell'AWS CAF, le sette strategie comuni di migrazione e i servizi che trasferiscono server, database e grandi volumi di dati."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/overview-aws-cloud-adoption-framework/welcome.html
    title: "An Overview of the AWS Cloud Adoption Framework (AWS whitepaper)"
    checked: 2026-11-24
    expect: ["AWS Cloud Adoption Framework (AWS CAF)"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/large-migration-guide/migration-strategies.html
    title: "Migration strategies (AWS Prescriptive Guidance)"
    checked: 2026-11-24
    expect: ["Rehost", "Replatform", "Refactor", "Retire", "Retain", "Relocate", "Repurchase"]
  - url: https://docs.aws.amazon.com/mgn/latest/ug/what-is-application-migration-service.html
    title: "What is AWS Transform MGN? (AWS documentation)"
    checked: 2026-12-24
    expect: ["continuous block-level replication"]
  - url: https://docs.aws.amazon.com/prescriptive-guidance/latest/transitioning-from-vmware-to-the-aws-cloud/introduction.html
    title: "Transitioning from VMware to the AWS Cloud (AWS Prescriptive Guidance)"
    checked: 2026-12-24
    expect: ["no longer resold by AWS", "available through Broadcom"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Piano di uscita dal data center in 18 mesi
Un gruppo ospedaliero deve liberare un data center obsoleto da 220 server prima della scadenza del contratto di locazione tra 18 mesi. Il parco macchine unisce 60 VM VMware, 92 applicazioni Java Linux interne, 24 server PostgreSQL autogestiti, suite legacy di posta e HR, 6 sistemi di laboratorio collegati via cavo a dispositivi clinici locali e 18 server dimenticati senza accessi da due anni. Un'uscita ordinata richiede allineamento organizzativo tramite l'**AWS Cloud Adoption Framework (AWS CAF)**, classificazione di ogni app nelle **7 R** e i servizi di migrazione AWS corretti.
:::

## Le sei prospettive dell'AWS Cloud Adoption Framework (AWS CAF)

I piani tecnici di migrazione spesso si bloccano su budget, formazione o approvazione dei rischi. L'**AWS CAF** struttura la trasformazione cloud in **sei prospettive** (tre capacità di **Business** e tre capacità **Tecniche**) lungo quattro fasi (**Envision, Align, Launch, Scale**):

| Gruppo | Prospettiva CAF | Stakeholder tipici | Obiettivo principale |
|---|---|---|---|
| **Business** | **Business** | CEO, CFO, product owner | Garantire che gli investimenti cloud accelerino i risultati aziendali (ricavi, riduzione rischi, ESG, efficienza operativa) |
| **Business** | **People** | HR, team lead, personale | Collegare tecnologia e business tramite **formazione**, competenze, nuovi ruoli, cultura e gestione del cambiamento organizzativo |
| **Business** | **Governance** | CIO, program manager, risk officer | Gestione finanziaria cloud, priorità di portafoglio, monitoraggio dei benefici, controlli di rischio e conformità |
| **Tecnico** | **Platform** | Architetti, ingegneri di piattaforma | Landing zone multi-account, networking, pattern riutilizzabili, pipeline CI/CD |
| **Tecnico** | **Security** | CISO, ingegneri della sicurezza | Identità, rilevamento, protezione di infrastruttura e dati, risposta agli incidenti |
| **Tecnico** | **Operations** | Team Ops e SRE | Monitoraggio, osservabilità, gestione incidenti ed eventi, patching, resilienza |

## Le sette strategie di migrazione (le 7 R)

Dopo l'analisi del portafoglio, classifichi ogni applicazione in una delle sette strategie in base a valore di business, scadenza e sforzo di refactoring:

| Strategia | Soprannome / significato | Impegno | Esempio nel portafoglio ospedaliero |
|---|---|---|---|
| **Rehost** | *Lift and shift* (spostare i server così come sono su EC2) | Basso / rapido | 92 server Java Linux interni spostati rapidamente prima della scadenza del contratto |
| **Relocate** | *Lift and shift a livello hypervisor* (spostare un cluster VMware verso una destinazione supportata senza modificare le VM) | Minima modifica applicativa | Valutare se le 60 piccole VM VMware possano spostarsi intatte dopo conferma della destinazione |
| **Replatform** | *Lift, tinker, and shift* (adottare servizi gestiti senza riscrivere il codice centrale) | Medio | 24 database PostgreSQL autogestiti spostati su **Amazon RDS** |
| **Refactor** | *Re-architect* (riprogettare in modo cloud-native con serverless/container per agilità e scala) | Alto | API centrale di prenotazione visite riprogettata nella Fase 2 |
| **Repurchase** | *Drop and shop* (sostituire software interno o legacy con un servizio SaaS) | Medio | Pacchetti legacy di posta e HR sostituiti con SaaS |
| **Retain** | *Revisit* (mantenere on-premises per ora a causa di vincoli hardware o conformità) | Nessuno ora | 6 sistemi di laboratorio collegati fisicamente ai dispositivi clinici locali |
| **Retire** | Dismettere sistemi inutilizzati dopo approvazione del proprietario | Nessuna migrazione | Verificare dipendenze e conservazione per 18 server di reportistica prima dello spegnimento |

## Associare i servizi di migrazione AWS ai carichi di lavoro

- **AWS Transform MGN** (in precedenza *AWS Application Migration Service*): **replica continua a livello di blocco** di server fisici, virtuali o cloud verso AWS per migrazioni **Rehost** con fermi minimi e test rapidi di cutover.
- **AWS Database Migration Service (AWS DMS)**: migra database relazionali e NoSQL (omogenei o eterogenei) mantenendo attivo il database sorgente fino al cutover finale.
- **AWS DataSync**: trasferimento file online automatizzato e accelerato tra storage NFS/SMB locale e **Amazon S3**, **Amazon EFS** o **Amazon FSx**.

```text
Sequenza di migrazione in 4 ondate dell'ospedale:
- Ondata 1 (Retire):                Verificare dipendenze, conservazione e approvazioni per i 18 candidati, poi dismettere
- Ondata 2 (Rehost + Relocate):     AWS Transform MGN per 92 server Java; 60 VM VMware solo se confermata destinazione supportata
- Ondata 3 (Replatform + Repurchase): AWS DMS -> Amazon RDS per 24 DB PostgreSQL + SaaS per email/HR
- Ondata 4 (Refactor + Retain):     Modernizzare l'API di prenotazione dopo l'uscita; mantenere 6 sistemi di laboratorio
```

## Impostare un cutover reversibile della prima ondata con prove misurabili

Il numero di macchine VMware identifica un candidato per Relocate, ma il team deve confermare la destinazione prima di inserirla nel calendario approvato. AWS ha smesso di vendere nuovi abbonamenti e rinnovi di VMware Cloud on AWS tramite AWS. Per un accordo esistente supportato, verifichi condizioni del fornitore, capacità di destinazione e connettività. Se il percorso Relocate non è disponibile, valuti le VM per un Rehost individuale o un'altra strategia adatta.

La prima applicazione dovrebbe essere abbastanza piccola per imparare e abbastanza rilevante per testare il processo. In questo portafoglio il team può scegliere un servizio interno di reportistica a basso rischio tra i 92 server Java Linux, dopo aver confermato che il proprietario non lo consideri un sistema da dismettere. AWS Transform MGN può replicare continuamente i server sorgente supportati per un percorso Rehost. Il team deve comunque verificare rete, gruppi di sicurezza, identità, licenze, DNS e dipendenze applicative prima di dichiarare pronta la destinazione.

Prima di una finestra di modifica registri una baseline: volume tipico delle richieste, tasso di errore, tempi di risposta, eventuale ritardo del database e ultimo backup riuscito. Definisca una breve checklist di convalida che controlli salute del servizio, una lettura rappresentativa, una scrittura di test autorizzata e l'integrazione a valle prevista. Mantenga disponibile il carico sorgente durante la prima fase di convalida se il piano lo consente. Il cutover è accettato solo quando la destinazione supera gli stessi controlli e il proprietario conferma il flusso di business, non semplicemente quando la VM si avvia.

Ad esempio, il change board può richiedere 30 minuti di salute stabile, latenza al 95° percentile sotto 500 millisecondi, nessun aumento superiore a 0,5 punti percentuali negli errori e una transazione di test riuscita. Sono soglie specifiche dello scenario, non garanzie AWS. Se la soglia fallisce, interrompa il traffico produttivo, raccolga log e stato di replica e riporti DNS o routing alla sorgente secondo il piano approvato. Il metodo esatto di rollback dipende dall'applicazione e dal fatto che siano già iniziate scritture sulla destinazione: quando due sistemi accettano scritture, un semplice ritorno DNS può creare dati divergenti.

Dopo la finestra confronti metriche di sorgente e destinazione e conservi le prove nel registro di migrazione. Verifichi che il backup di destinazione sia completato, che gli allarmi raggiungano il team operativo e che gli accessi seguano il minimo privilegio. Non dismetta immediatamente la sorgente solo perché la nuova istanza è sana. Un periodo di osservazione definito e un esercizio di ripristino riuscito rendono più sicuro il rilascio della vecchia capacità.

Le prospettive CAF trasformano il cutover in una modifica coordinata anziché in una semplice copia di server. I responsabili Platform dimostrano che landing zone, rotte e controlli di account sono pronti. Security valida identità, log, crittografia e risposta agli incidenti. Operations aggiorna allarmi e runbook. Business e Governance confermano obiettivo di servizio, budget, rischio e metriche di beneficio. People si assicura che il team operativo abbia esercitato il nuovo flusso.

:::predict Preveda prima di controllare: un responsabile di migrazione pianifica di spostare un cluster di 60 VM VMware direttamente su **VMware Cloud on AWS** senza modificare sistemi operativi guest o applicazioni, e di spostare un server MySQL autogestito su **Amazon RDS** senza cambiare il codice applicativo. Indichi esattamente entrambe le strategie delle 7 R.
**1. Relocate** (spostare un intero cluster VMware a livello hypervisor verso VMware Cloud on AWS). **2. Replatform** (applicare ottimizzazioni cloud mirate come il passaggio a Amazon RDS senza riscrivere il codice centrale).
:::

:::warning Trappole comuni sulle strategie di migrazione
- **Confondere Rehost con Relocate**: **Rehost** sposta singoli server su EC2 (spesso con AWS Transform MGN); **Relocate** sposta una piattaforma VMware o container a livello hypervisor/infrastruttura (come VMware Cloud on AWS).
- **Dimenticare la prospettiva People**: formazione, nuovi ruoli cloud e gestione del cambiamento organizzativo appartengono alla prospettiva **People** (gruppo Business).
- **Ignorare Retire e Retain**: spegnere server inutilizzati fa risparmiare subito, e mantenere sistemi vincolati all'hardware è una scelta architetturale valida e consapevole.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 1 (clf-1.3)
- Separi le **tre prospettive CAF Business** (**Business, People, Governance**) dalle **tre prospettive Tecniche** (**Platform, Security, Operations**).
- Associ chiaramente ogni scenario a tutte le **7 R**: **Rehost**, **Relocate**, **Replatform**, **Refactor**, **Repurchase**, **Retain** e **Retire**.
- Associ gli strumenti di migrazione: **AWS Transform MGN** (server tramite replica continua a livello di blocco), **AWS DMS** (database con fermo minimo) e **AWS DataSync** (trasferimenti file online verso S3/EFS/FSx).
:::
