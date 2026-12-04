---
id: clf-l-4.1
exam: clf-c02
lang: it
title: "Modelli di prezzo AWS: On-Demand, Savings Plans, Reserved, Spot e opzioni dedicate"
summary: "Quale opzione di acquisto del calcolo si adatta a quale carico di lavoro, come funzionano il pagamento anticipato e la condivisione in AWS Organizations, come viene addebitato il trasferimento dei dati e come le classi di storage cambiano il prezzo."
---

## Scenario

Una startup di analisi video ha quattro tipi di calcolo e una fattura che cresce più in fretta dei ricavi. Un'API web gira ogni ora dell'anno con un carico costante. Un job batch notturno elabora i filmati, può ripartire se interrotto e termina quando termina. Un database con licenza richiede un server fisico, perché la licenza conta i socket. Due volte all'anno l'azienda organizza una grande dimostrazione per i clienti e deve essere sicura che in quel giorno la capacità esista in una Availability Zone. Il responsabile finanziario apre un ticket: "Per ogni carico di lavoro, qual è l'opzione più economica che funziona ancora, e a cosa ci impegniamo?"

## Cosa è necessario sapere

### Opzioni di acquisto del calcolo

| Opzione | Come funziona | Impegno | Adatta a |
|---|---|---|---|
| **On-Demand Instances** | Si paga al secondo o all'ora per ciò che resta in esecuzione | Nessuno | Carichi brevi, imprevedibili o nuovi, test |
| **Savings Plans** | Ci si impegna a un importo in dollari di utilizzo del calcolo all'ora, per uno o tre anni, in cambio di una tariffa più bassa | 1 o 3 anni | Utilizzo costante che può cambiare tipo di istanza o servizio |
| **Reserved Instances (RI)** | Ci si impegna a una specifica configurazione di istanza in una Region o in una AZ per uno o tre anni | 1 o 3 anni | Utilizzo costante di un tipo di istanza noto; disponibili anche per RDS e altri servizi |
| **Spot Instances** | Usa la capacità EC2 inutilizzata con uno sconto consistente; AWS può riprenderla con un preavviso di due minuti | Nessuno | Job flessibili e tolleranti ai guasti: batch, build CI, rendering, analisi |
| **Dedicated Hosts** | Un server fisico interamente dedicato al cliente, con visibilità di socket e core | On-Demand o riservato | Licenze per socket o per core, conformità |
| **Dedicated Instances** | Le istanze del cliente su hardware non condiviso con altri clienti, senza controllo a livello di host | On-Demand o riservato | Requisiti di isolamento senza necessità di licenze |
| **On-Demand Capacity Reservations** | Riserva capacità in una AZ specifica per la durata desiderata, con addebito alle tariffe On-Demand | Nessuno; si può annullare in qualsiasi momento | Capacità garantita per eventi o piani di ripristino |

### Savings Plans nel dettaglio

Esistono diversi tipi di Savings Plans. Due sono i più importanti per questo esame:

- **Compute Savings Plans** si applicano all'utilizzo di EC2 indipendentemente da famiglia di istanza, dimensione, AZ, Region o sistema operativo, e anche ad AWS Fargate e AWS Lambda. Sono i più flessibili.
- **EC2 Instance Savings Plans** si applicano a una famiglia di istanze in una Region, con uno sconto maggiore in cambio di minore flessibilità.

Ci si impegna a una spesa oraria, per esempio 10 dollari di calcolo all'ora. Un utilizzo fino a quell'importo ottiene la tariffa scontata; l'utilizzo oltre quella soglia viene fatturato On-Demand.

### Scelte di pagamento anticipato

Savings Plans e Reserved Instances offrono il pagamento **completamente anticipato**, **parzialmente anticipato** e **senza anticipo**. Più si paga in anticipo, maggiore è lo sconto. I termini di tre anni offrono sconti più alti rispetto a quelli di un anno.

### Condivisione degli sconti in AWS Organizations

Con la fatturazione consolidata in AWS Organizations, lo sconto delle Reserved Instances e dei Savings Plans acquistati in un account può applicarsi all'utilizzo corrispondente negli altri account della stessa organizzazione. L'account di gestione può disattivare la condivisione per account specifici. Questo permette a un team centrale di acquistare impegni per tutta l'azienda.

### Prezzi del trasferimento dati

| Traffico | Addebito tipico |
|---|---|
| **In entrata** da internet verso AWS | Generalmente nessun addebito |
| **In uscita** da AWS verso internet | Addebitato per GB, con tariffa per GB più bassa a volumi più alti |
| **Tra Region** | Addebitato per GB |
| **Tra Availability Zone** in una Region | Addebitato per molti servizi |
| **All'interno di una stessa AZ** con IP privati | Spesso gratuito |

Il trasferimento in uscita è uno dei tre principali fattori di costo, insieme al calcolo e allo storage. Amazon CloudFront può ridurre il costo di distribuzione dei contenuti agli utenti.

### Prezzi dello storage

Lo storage viene prezzato principalmente per GB al mese. Le classi più economiche barattano un prezzo di storage più basso con costi di recupero, durate minime di conservazione o accessi più lenti. S3 Standard costa più per GB di S3 Glacier Deep Archive, ma non prevede costi di recupero. I tipi di volume EBS differiscono nel prezzo in base alle prestazioni, e gli IOPS provisionati aumentano il costo. Anche le richieste, come le chiamate PUT e GET di S3, vengono addebitate.

## Come funziona nella pratica

Il responsabile finanziario e l'architetto esaminano i carichi di lavoro uno per uno.

```text
Workload                 Pattern                       Choice
Web API                  24x7, steady, may move to     Compute Savings Plan, 1 year,
                         containers next year          no upfront, sized to the baseline
Nightly batch            Interruptible, flexible       Spot Instances, several instance
                         start and finish              types, job checkpoints progress
Licensed database        Per-socket license            Dedicated Host
Demo days                Must have capacity in one AZ  On-Demand Capacity Reservation for
                         two days a year               the demo window, then cancel
Anything above baseline  Peaks, tests                  On-Demand
```

### Dimensionare il Savings Plan

L'architetto apre le raccomandazioni di Savings Plans nella console Billing and Cost Management. Sulla base degli ultimi 30 giorni, suggerisce un impegno orario e mostra il risparmio stimato. Il team si impegna per una cifra leggermente inferiore alla base costante, in modo che ogni dollaro impegnato venga utilizzato, e lascia che i picchi girino On-Demand.

### Rendere sicuro lo Spot

Il job batch salva i progressi dopo ogni file video. Se AWS riprende un'istanza Spot, il preavviso di due minuti permette al job di completare il file corrente, e l'istanza successiva riparte dall'ultimo checkpoint. Usare più tipi di istanza aumenta la probabilità che la capacità inutilizzata sia disponibile.

### Confrontare la fattura

```text
Monthly compute, planning units
                     Before (all On-Demand)   After
Web API                      100                 72   (Savings Plan)
Nightly batch                 60                 18   (Spot)
Licensed database             40                 40   (Dedicated Host, needed)
Demo capacity                  0                  3   (reservation, 2 days)
Total                        200                133
```

## Errori comuni

- **Eseguire job batch interrompibili On-Demand.** Lo Spot è pensato per loro, con uno sconto consistente.
- **Mettere su Spot un database di produzione che non può fermarsi.** La capacità Spot può essere ripresa con due minuti di preavviso.
- **Acquistare un impegno superiore all'utilizzo costante.** L'impegno inutilizzato viene comunque pagato; dimensioni sulla base.
- **Confondere Dedicated Hosts con Dedicated Instances.** Solo i Dedicated Hosts offrono la visibilità di socket e core necessaria per le licenze.
- **Pensare che una Capacity Reservation sia uno sconto.** Garantisce la capacità alle tariffe On-Demand; la combini con un Savings Plan per ottenere uno sconto.

## Focus sull'esame

- Scegliere On-Demand, Savings Plans, Reserved Instances, Spot, Dedicated Hosts, Dedicated Instances o Capacity Reservations per un carico di lavoro descritto.
- Conoscere i termini di uno e tre anni e le opzioni di pagamento anticipato.
- Spiegare come gli sconti vengono condivisi tra gli account in AWS Organizations.
- Descrivere gli addebiti per il trasferimento dati: in entrata generalmente gratuito, in uscita e tra Region addebitati.
- Capire che le classi di storage barattano il prezzo dello storage con il costo e la velocità di recupero.

## Riepilogo

- On-Demand non prevede impegni; Savings Plans e Reserved Instances barattano un impegno di 1 o 3 anni con tariffe più basse.
- I Compute Savings Plans sono i più flessibili e coprono anche Fargate e Lambda.
- Lo Spot è il più economico per i lavori interrompibili; AWS dà un preavviso di due minuti prima di riprenderlo.
- I Dedicated Hosts supportano le licenze per socket; le Capacity Reservations garantiscono capacità in una AZ.
- I dati in entrata sono generalmente gratuiti, il trasferimento in uscita e tra Region è addebitato, e il prezzo dello storage varia in base alla classe.
