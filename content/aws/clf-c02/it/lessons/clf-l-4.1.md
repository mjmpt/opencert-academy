---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: it
title: "Prezzi di calcolo AWS: impegni, interruzione, capacità e licenze"
summary: "Scelga un modello di acquisto in base a stabilità del carico, tolleranza alle interruzioni, fabbisogno di capacità e requisiti di licenza, convalidando poi l'impegno rispetto all'uso reale."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Rinnovo del calcolo per analisi video
Una piccola società di analisi video deve riesaminare quattro costi di calcolo prima del rinnovo annuale del budget cloud. L'API clienti gira tutto il giorno, la coda notturna di codifica può fermarsi e riprendere dai checkpoint, una licenza database è vincolata ai socket fisici e una demo cliente è fissata in una specifica Availability Zone. La finanza chiede una fattura più bassa, ma il responsabile di piattaforma deve dimostrare che l'API resti disponibile e il job batch tolleri interruzioni. La decisione parte dalle prove del carico, non dal massimo sconto pubblicizzato.
:::

## Abbinare le opzioni di acquisto alle prove del carico

| Opzione | Impegno e principio di fatturazione | Ambito ideale | Prove da raccogliere prima della scelta |
|---|---|---|---|
| **On-Demand Instances** | Nessun impegno a lungo termine. Pagamento per il calcolo utilizzato secondo le regole del servizio. | Nuovi carichi, test brevi e picchi variabili. | Una baseline breve è ignota o troppo variabile per sostenere un impegno. |
| **Compute Savings Plans** | Impegno a una spesa oraria costante per uno o tre anni. | Base stabile di calcolo che può spostarsi tra EC2, AWS Fargate e AWS Lambda. | Raccomandazioni Cost Explorer e una base oraria conservativa tra i servizi previsti. |
| **EC2 Instance Savings Plans** | Importo orario per una famiglia EC2 in una Regione per uno o tre anni. | Famiglia EC2 e Regione prevedibili con flessibilità su taglia, OS o tenancy. | Famiglia e Regione stabili con utilizzo misurato superiore all'impegno orario proposto. |
| **Reserved Instances** | Impegno su una configurazione corrispondente per uno o tre anni in cambio di sconto. | Configurazione EC2 nota o servizi database/cache supportati. | Attributi corrispondenti, durata, opzione di pagamento e utilizzo previsto sull'intero periodo. |
| **Spot Instances** | Usa capacità EC2 inutilizzata a sconto variabile. AWS può interrompere l'istanza. | Batch con checkpoint, build o altre attività tolleranti alle interruzioni. | Il job salva checkpoint, riparte in sicurezza e usa più opzioni di capacità adatte. |
| **Dedicated Hosts** | Pagamento di un host fisico dedicato con visibilità di host e socket. | Licenze vincolate al server per socket, core o VM e isolamento. | Condizioni di licenza, piano di utilizzo host e approvazione dell'unità più grande. |
| **Dedicated Instances** | Esecuzione su hardware single-tenant. | Carichi che richiedono hardware dedicato senza controllo a livello host. | Policy o requisito di isolamento che accetta esplicitamente Dedicated Instances. |
| **On-Demand Capacity Reservations** | Riserva capacità EC2 in una AZ specificata a tariffe On-Demand. | Evento noto che deve avviare istanze corrispondenti in una specifica AZ. | Attributi istanza, AZ, finestra temporale e piano di cancellazione dopo l'evento. |

Uno sconto e una garanzia di capacità risolvono problemi diversi. Un Savings Plan o una Reserved Instance riducono la fattura per l'uso idoneo corrispondente. Una On-Demand Capacity Reservation viene fatturata a tariffe On-Demand e riserva capacità in una Availability Zone senza creare sconti di per sé. Un carico può sfruttare un Savings Plan idoneo mentre usa una prenotazione di capacità, ma restano due decisioni separate.

## Stimare un impegno senza nascondere costi residui

Gli ultimi 90 giorni dell'API mostrano un minimo feriale vicino a 7 USD l'ora e un picco sostenuto in orario lavorativo vicino a 13 USD. Durante il lancio festivo la spesa tocca brevemente i 19 USD. Un Compute Savings Plan da 12 USD l'ora potrebbe coprire una quota stabile di uso idoneo, incluso un futuro passaggio a Fargate o Lambda. Non significa che ogni dollaro dell'impegno sarà consumato ogni ora: se l'uso scende sotto la soglia, la parte non usata non si accumula per ore successive; se la supera, la quota extra è fatturata alla tariffa applicabile.

Una revisione utile copre almeno un intero ciclo operativo. Evidenzi picchi settimanali e stagionali, identifichi risorse di test temporanee e separi calcolo da storage, rete, licenze e supporto. Confronti l'impegno orario sia con una settimana tranquilla sia con una intensa. Se è probabile migrare a Fargate o Lambda, un Compute Savings Plan offre copertura più ampia rispetto a un EC2 Instance Savings Plan. In entrambi i casi il piano è un impegno finanziario, non un'istruzione che avvia risorse.

Per le Reserved Instances verifichi che il carico corrisponda agli attributi della prenotazione e che si preveda di usarla per l'intera durata. AWS addebita l'intero periodo anche se l'istanza è ferma o eliminata. Alla scadenza l'istanza continua a girare alla tariffa applicabile finché un operatore non interviene. Un ticket di rinnovo dovrebbe quindi registrare scadenza, proprietario, scelta di sostituzione e prove Cost Explorer.

I Savings Plans offrono pagamenti **All Upfront**, **Partial Upfront** e **No Upfront**. Queste opzioni indicano quando pagare, non se l'impegno orario sia facoltativo. Per le Reserved Instances le modalità dipendono dall'offerta e possono includere anticipo o pagamento mensile. Confronti obbligazione totale e flussi di cassa anziché presumere che «No Upfront» significhi «nessun vincolo». Non copi sconti massimi pubblicitari in un business case senza verificare il prezzo aggiornato.

## Trattare Spot come una policy di interruzione

La coda di codifica salva un checkpoint dopo ogni segmento breve e mantiene il manifest di input fuori dal worker. Prima di abilitare Spot il proprietario verifica che un worker possa fermarsi a metà segmento, ripartire senza corrompere output già completi ed evitare la doppia elaborazione dello stesso elemento cliente. Un lavoro che non tollera interruzioni non va assegnato a Spot solo per il prezzo basso.

Un pilota a basso rischio misura per una settimana segmenti completati, ritentativi e tempi di ripresa. Se un'interruzione simulata causa output mancanti o addebiti duplicati, occorre migliorare i checkpoint prima di estendere l'uso. Il proprietario imposta inoltre un avviso di interruzione e un piano di fallback per le esecuzioni con scadenze rigide.

## Separare tenancy dedicata e controllo delle licenze

Il fornitore del database applica la licenza per socket fisico. I Dedicated Hosts espongono posizionamento host, socket e core supportando licenze idonee vincolate al server. Il team licenze deve confermare termini contrattuali e AWS License Manager prima dell'acquisto. Le Dedicated Instances offrono hardware single-tenant, ma non lo stesso controllo fisico su host e socket richiesto qui.

Per la demo annuale il coordinatore necessita di venti istanze corrispondenti in `eu-west-1a` per due giorni. Usa una On-Demand Capacity Reservation solo per forma e intervallo richiesti, verifica stato e attributi prima dell'evento e la rimuove subito dopo. La prenotazione non garantisce salute dell'app né disponibilità di quote, e può generare addebiti anche se inutilizzata.

Gli avvisi di interruzione Spot sono best-effort: stop e terminate concedono normalmente due minuti di preavviso, mentre hibernation inizia immediatamente all'emissione dell'avviso. Salvi checkpoint per tutto il corso del lavoro.

:::predict Un responsabile finanziario propone uno sconto del 40% per una On-Demand Capacity Reservation da venti istanze e chiede se le Dedicated Instances soddisfino una licenza database per socket. Cosa deve correggere il responsabile piattaforma?
Una On-Demand Capacity Reservation riserva capacità corrispondente in una AZ specifica a tariffe On-Demand; non è di per sé uno sconto. Un Savings Plan può ridurre separatamente i costi di calcolo idonei. I Dedicated Hosts vanno valutati per licenze vincolate al server per socket o core perché offrono visibilità sull'host fisico. Le Dedicated Instances forniscono hardware single-tenant senza lo stesso controllo a livello host.
:::

## Convalidare un cambio di acquisto con poche prove chiare

Per l'API alleghi grafico d'uso, tipo di Savings Plan, importo orario, durata, pagamento e previsione della spesa residua. Per il batch alleghi test checkpoint e risultato di interruzione; per il database interpretazione licenza e stima host; per la demo test di capacità AZ e responsabile rimozione. Ciò permette a finanza e operatività di valutare risparmi e rischi insieme.

Respinga una proposta se considera una prenotazione uno sconto, tratta un impegno orario come un tetto mensile, ignora la durata o usa Spot senza checkpoint. Mantenga i carichi incerti su On-Demand finché non esistono misurazioni stabili. Elenchi anche i costi non di calcolo esclusi (EBS, trasferimento dati, licenze software, supporto).

:::warning Gli impegni non pongono un tetto alla fattura
Savings Plans e Reserved Instances non limitano la spesa AWS totale. Applicano benefici tariffari secondo le regole di eleggibilità, mentre uso extra e servizi non coperti continuano a generare addebiti. Una On-Demand Capacity Reservation può essere fatturata indipendentemente dall'uso. Esamini sia i report di utilizzo sia quelli di impegno.
:::

:::exam-lens Obiettivo clf-4.1 del CLF-C02: confrontare i modelli di prezzo
Cerchi quattro segnali nello scenario: **stabilità** orienta verso un impegno; **interrompibilità** verso Spot; **capacità obbligatoria in una AZ** verso Capacity Reservation; e **licenze vincolate al server o visibilità host** verso Dedicated Hosts. On-Demand resta flessibile senza durata. I Savings Plans impegnano uso orario per uno o tre anni (Compute su EC2/Fargate/Lambda; EC2 Instance su una famiglia e Regione). Le Reserved Instances legano a una configurazione. Il pagamento cambia i flussi di cassa, non il vincolo.
:::
