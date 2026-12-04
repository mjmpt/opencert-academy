---
id: clf-l-4.2
exam: clf-c02
lang: it
title: "Fatturazione e gestione dei costi: Budgets, Cost Explorer, Pricing Calculator, Organizations e tag"
summary: "Stimare prima di costruire, avvisare prima di spendere troppo, analizzare a posteriori e suddividere una sola fattura tra molti account e progetti con AWS Organizations e i tag di allocazione dei costi."
---

## Scenario

Il reparto IT di un'università ospita progetti per 30 gruppi di ricerca su AWS. Ogni gruppo ha il proprio account e i propri fondi di finanziamento. Il mese scorso un gruppo ha lasciato in esecuzione un cluster GPU durante un fine settimana di festa e ha speso l'intero budget trimestrale in quattro giorni. Nessuno se n'è accorto finché non è arrivata la fattura. Il responsabile IT riceve un ticket dall'ufficio amministrativo: "Dateci a ogni gruppo una stima prima che inizi un progetto, un avviso prima che i fondi finiscano, un report mensile su chi ha speso cosa, e una sola fattura che possiamo dividere in modo equo."

## Cosa è necessario sapere

### Prima, durante e dopo

Gli strumenti di costo si inseriscono in una semplice sequenza temporale. Bisogna capire quale strumento serve in quale momento.

| Quando | Domanda | Strumento |
|---|---|---|
| **Prima** di costruire | Quanto costerà questo? | **AWS Pricing Calculator** |
| **Durante** il mese | Stiamo per spendere troppo? | **AWS Budgets** |
| **Dopo** i fatti | Dove sono finiti i soldi e qual è la tendenza? | **AWS Cost Explorer** |
| **Dettaglio** per l'analisi | Ogni singola voce, per i nostri report | **AWS Cost and Usage Report** ed esportazioni dei dati |
| **Struttura** | Come raggruppiamo gli account e dividiamo la fattura? | **AWS Organizations**, tag di allocazione dei costi, categorie di costo |

### AWS Pricing Calculator

**AWS Pricing Calculator** crea una **stima** per un'architettura pianificata. Si aggiungono servizi, si scelgono le Region e si inserisce l'utilizzo, e lo strumento mostra il costo mensile e annuale. Si possono raggruppare le voci, salvare la stima e condividere un link. Usa i prezzi pubblici, quindi funziona prima che esista qualsiasi risorsa. Ogni proposta di ricerca riceve una stima allegata.

### AWS Budgets

**AWS Budgets** permette di impostare un importo di costo o di utilizzo e di ricevere **avvisi** via email o Amazon SNS quando la spesa effettiva o **prevista** supera una soglia, per esempio l'80 percento dell'importo mensile. I tipi di budget includono i budget di costo, di utilizzo, di Savings Plans e di Reserved Instances. Le **azioni di budget** possono rispondere automaticamente, per esempio applicando una policy IAM restrittiva o arrestando specifiche istanze EC2. Un avviso di previsione avrebbe individuato il cluster GPU già il primo giorno.

### AWS Cost Explorer

**Cost Explorer** mostra costi e utilizzo passati in grafici e tabelle, con filtri e raggruppamenti per servizio, account, Region, tag e altro. Prevede la spesa futura e offre raccomandazioni di right-sizing e di Savings Plans. Si usa per rispondere a "perché la fattura è cresciuta" e "quale account o tag ha speso di più".

### Dati di fatturazione dettagliati

Il **AWS Cost and Usage Report (CUR)** consegna i dati di costo e utilizzo più dettagliati, riga per riga, in un bucket S3. I team lo interrogano con Amazon Athena oppure lo caricano in uno strumento di BI, come Amazon Quick, per i propri report.

### AWS Organizations e fatturazione consolidata

**AWS Organizations** raggruppa gli account sotto un unico **account di gestione**.

- La **fatturazione consolidata** offre una sola fattura e un solo metodo di pagamento per tutti gli account membri. L'utilizzo viene sommato per gli scaglioni di prezzo a volume, e gli sconti di Reserved Instances e Savings Plans possono essere condivisi.
- Le **unità organizzative (OU)** raggruppano gli account, per esempio "Research" e "Teaching".
- Le **service control policy (SCP)** definiscono i permessi massimi per gli account di una OU, per esempio "nessun tipo di istanza GPU nella OU Teaching".

### Tag di allocazione dei costi

Un **tag** è un'etichetta composta da chiave e valore, come `project=genomics-lab`. Per usare i tag nella fatturazione, bisogna **attivarli** come **tag di allocazione dei costi** nella console Billing and Cost Management. I tag attivati compaiono in Cost Explorer e nel Cost and Usage Report. Ce ne sono due tipi:

- Tag **generati da AWS**, come `aws:createdBy`.
- Tag **definiti dall'utente**, che si creano e si applicano.

I tag non vengono applicati ai costi passati, quindi conviene attivarli subito. Le **categorie di costo** raggruppano i costi con regole, per esempio tutti gli account e i tag che appartengono a una stessa facoltà.

## Come funziona nella pratica

Il responsabile IT imposta i controlli dei costi.

```text
Struttura
  Account di gestione: uni-billing (nessun carico di lavoro)
  OU Research: 30 account dei gruppi
  OU Teaching: account dei corsi
  SCP su Teaching: nega le famiglie di istanze GPU
Tag (attivati come tag di allocazione dei costi)
  project, grant-id, owner
Per gruppo
  Stima del Pricing Calculator allegata alla proposta
  Budget mensile di costo = importo del finanziamento / 12
    avviso 1: effettivo > 50 percento  -> responsabile del gruppo
    avviso 2: previsto > 100 percento  -> responsabile del gruppo e IT
    azione: al 100 percento effettivo, applicare la policy che nega nuove istanze
Mensile
  Report di Cost Explorer raggruppato per account e grant-id
  CUR su S3, query Athena per la ripartizione dei finanziamenti
```

### Creare un budget da CLI

```text
aws budgets create-budget --account-id 111122223333 --budget file://budget.json --notifications-with-subscribers file://alerts.json
```

Il file del budget imposta l'importo, l'unità di tempo (mensile) e i filtri di costo. Il file degli avvisi elenca le soglie, indica se ciascuna è effettiva o prevista, e gli iscritti via email o SNS. Nella console, **Budgets** e poi **Create budget** offrono dei modelli, tra cui un **budget a spesa zero** che avvisa non appena compare un addebito.

### Rivivere l'incidente GPU

Con la nuova configurazione, il cluster GPU si avvia venerdì sera. Sabato mattina la previsione supera il 100 percento del budget mensile, quindi il responsabile del gruppo e l'IT ricevono un'email. Se nessuno interviene, l'azione di budget applica la policy di blocco quando la spesa effettiva raggiunge il budget, e le nuove istanze non possono avviarsi. Il fine settimana costa una frazione di quanto costava prima.

### Dividere la fattura

L'amministrazione riceve una sola fattura consolidata. Il report di Cost Explorer raggruppato per `grant-id` mostra la quota di ogni finanziamento, e la query sul CUR fornisce le voci che chiedono gli auditor. Le risorse senza tag compaiono come "No tag", e il responsabile IT le segue ogni mese.

## Errori comuni

- **Usare Cost Explorer per prevenire le spese eccessive.** Analizza la spesa passata; Budgets avvisa e agisce prima che i soldi siano finiti.
- **Aspettarsi che il Pricing Calculator mostri i costi effettivi.** Stima i costi pianificati; i costi effettivi si trovano in Cost Explorer e nella fattura.
- **Applicare tag alle risorse senza mai attivarli.** Solo i tag di allocazione dei costi attivati compaiono negli strumenti di fatturazione.
- **Eseguire carichi di lavoro nell'account di gestione.** Va riservato alla fatturazione e alla governance.
- **Pensare che la fatturazione consolidata unisca gli account.** Gli account restano separati; si combinano solo la fatturazione e gli sconti.

## Focus sull'esame

- Scegliere Pricing Calculator, Budgets, Cost Explorer o il Cost and Usage Report per una necessità descritta.
- Spiegare la fatturazione consolidata, gli sconti per volume e i risparmi condivisi in AWS Organizations.
- Sapere che i tag di allocazione dei costi devono essere attivati per comparire negli strumenti di fatturazione.
- Riconoscere gli avvisi di budget sulla spesa effettiva e prevista, e le azioni di budget.
- Identificare le SCP come un modo per limitare ciò che gli account di un'organizzazione possono fare.

## Riepilogo

- Pricing Calculator stima prima di costruire; Budgets avvisa durante il mese; Cost Explorer analizza dopo.
- Il Cost and Usage Report fornisce i dati più dettagliati, voce per voce.
- AWS Organizations offre una sola fattura, prezzi a volume combinati e sconti condivisi tra gli account.
- I tag di allocazione dei costi, una volta attivati, suddividono i costi per progetto, team o finanziamento.
- Le SCP e le azioni di budget aggiungono vincoli che fermano le spese eccessive prima della fattura.
