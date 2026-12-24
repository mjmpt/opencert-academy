---
id: clf-l-1.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.4]
lang: it
title: "Economia del cloud: costi fissi contro variabili, licenze e right-sizing"
summary: "Cosa cambia nel budget dopo il passaggio ad AWS, quali costi scompaiono, come le scelte di licenza influiscono sulla fattura e perché right-sizing, automazione e servizi gestiti fanno risparmiare."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/how-aws-pricing-works/key-principles.html
    title: "Key principles (How AWS Pricing Works whitepaper)"
    checked: 2026-11-24
    expect: ["three fundamental drivers of cost with aws: compute, storage, and outbound data transfer"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/six-advantages-of-cloud-computing.html
    title: "Six advantages of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["Trade fixed expense for variable expense"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Dedicated Hosts"]
  - url: https://docs.aws.amazon.com/pricing-calculator/latest/userguide/what-is-pricing-calculator.html
    title: "What is AWS Pricing Calculator? (AWS Pricing Calculator User Guide)"
    checked: 2026-12-24
    expect: ["cost estimates"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/dedicated-hosts-overview.html
    title: "Amazon EC2 Dedicated Hosts and license eligibility (AWS documentation)"
    checked: 2026-12-24
    expect: ["per-socket, per-core, or per-VM", "subject to your license terms"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Verifica TCO a cinque anni richiesta dal CFO
Un'azienda manifatturiera confronta un budget quinquennale per hardware locale con una stima di AWS Pricing Calculator. Il CFO teme che la stima cloud ometta voci nascoste e chiede se le licenze database per core già acquistate possano essere trasferite su AWS. Una risposta finanziaria trasparente richiede il confronto del **Total Cost of Ownership (TCO)**, la comprensione dei **tre driver fondamentali di costo AWS**, la scelta tra **BYOL** e **License Included** e l'applicazione di **right-sizing** e **automazione**.
:::

## I tre driver fondamentali del costo AWS e il TCO

Secondo il whitepaper *How AWS Pricing Works*, **tre driver fondamentali di costo in AWS** determinano quasi ogni fattura: **compute** (calcolo), **storage** (archiviazione) e **trasferimento dati in uscita** (il trasferimento in ingresso da internet è generalmente gratuito).

Confrontando IT locale (**fisso / CapEx**) con AWS (**variabile / OpEx**), confronti sempre il **Total Cost of Ownership (TCO)** completo invece di affiancare una singola fattura hardware a una fattura cloud intera:

| Voce di costo | On-Premises (spesso nascosta fuori dal preventivo hardware) | Su AWS |
|---|---|---|
| **Server e array di storage** | Acquisto CapEx anticipato più cicli di rinnovo quadriennali | Inclusi nelle tariffe a consumo di calcolo e archiviazione |
| **Alimentazione, raffreddamento, spazio rack, sicurezza fisica** | Utenze continue, affitto colocation, controllo accessi | Inclusi nel prezzo dell'infrastruttura AWS |
| **Manutenzione hardware e personale dedicato** | Contratti di assistenza e tempo del team per apparati fisici | AWS gestisce l'infrastruttura fisica. Il cliente mantiene operatività del carico e supporto. |
| **Patching OS/DB e backup** | Dipende dal servizio interno e dai contratti di supporto | Su EC2 il cliente gestisce il sistema operativo guest. Sui servizi gestiti il confine dipende dal prodotto. Per un database RDS occorre comunque scegliere conservazione dei backup e testare i ripristini. |
| **Trasferimento dati in uscita** | Dipende dall'operatore e dal contratto di connettività | L'uscita verso internet o il traffico tra Regioni può comportare addebiti secondo servizio, percorso e soglie incluse. |

## Strategie di licenza: BYOL vs License Included e Dedicated Hosts

| Opzione di licenza | Come funziona | Quando sceglierla |
|---|---|---|
| **Bring Your Own License (BYOL)** | Riutilizzare licenze software idonee già possedute su AWS; **Amazon EC2 Dedicated Hosts** espongono socket e core fisici per soddisfare termini per socket o per core | Licenze aziendali esistenti con clausole di mobilità cloud o Dedicated Host |
| **License Included** | Una licenza software idonea (come Windows Server su determinate AMI EC2) è inclusa nella tariffa del servizio. | Usare la licenza inclusa quando adatta al carico. Verificare unità di fatturazione ed eventuali prodotti con licenza separata. |

## Tre leve operative che mantengono snella la fattura cloud

1. **Right-sizing**: misuri l'utilizzo reale di CPU e memoria invece di copiare 1:1 le specifiche sovradimensionate dei server locali. Utilizzi i consigli di **AWS Compute Optimizer** e **AWS Cost Explorer** per ridimensionare le istanze sottoutilizzate.
2. **Pianificazione e automazione**: arresti automaticamente le istanze dev/test non produttive di notte e nel fine settimana (dimezzando circa le ore di esecuzione) e usi **AWS CloudFormation** per eliminare gli ambienti temporanei finché non servono di nuovo.
3. **Servizi gestiti e serverless**: confronti sia la fattura AWS sia il lavoro richiesto al cliente. Amazon RDS può ridurre l'amministrazione del database, mentre AWS Fargate e AWS Lambda eliminano la necessità di gestire host guest per i propri ambienti gestiti. Il team deve comunque verificare i ripristini e considerare le risorse mantenute.

```text
Riepilogo TCO quinquennale dell'azienda (unità di pianificazione):
- Totale locale (hardware + storage + energia/spazio + contratti + personale hardware): 1.200
- Totale AWS dopo right-sizing (compute stabile + dev spento di notte + storage + egress + RDS): 850
- Azioni chiave: profilazione utilizzo 4 settimane, confronto BYOL vs RDS license-included, revisione mensile Compute Optimizer
```

## Costruire una stima nel calcolatore a partire da ipotesi esplicite

Il CFO deve poter riprodurre la stima anziché accettare un unico totale mensile. Le seguenti tariffe di esercizio sono valori fittizi di pianificazione creati per questa lezione. Non sono prezzi di listino AWS né quotazioni regionali attuali. Una stima reale dovrebbe usare AWS Pricing Calculator con Regione, sistema operativo, famiglia di istanza, storage, destinazioni di trasferimento, piano di supporto ed eventuali sconti idonei.

Supponiamo che un livello web abbia due istanze di base attive per 730 ore al mese e aggiunga sei istanze per 90 ore durante picchi pianificati. Per questo esercizio usiamo una tariffa illustrativa di 0,10 dollari di pianificazione per ora-istanza. Il calcolo risulta quindi (2 × 730 + 6 × 90) × 0,10 = 200 dollari di pianificazione. Se il team lascia per errore tutte e otto le istanze accese per l'intero mese, la stessa tariffa fittizia produce 8 × 730 × 0,10 = 584 dollari di pianificazione. La differenza è 384 dollari in questa sola riga semplificata. Mostra perché elasticità e pianificazione incidono sui costi, pur escludendo famiglie di istanza, sistemi operativi, EBS, load balancing, richieste, imposte e sconti.

Aggiunga ora 2.000 GB-mese di storage a una tariffa fittizia di 0,02 dollari per GB-mese, pari a 40 dollari. Aggiunga 500 GB di trasferimento in uscita a 0,05 dollari per GB, pari a 25 dollari. Il subtotale semplice è 265 dollari. Non è una fattura AWS completa. Il team deve aggiungere ore e storage database, snapshot, monitoraggio, supporto e ogni altro utilizzo pertinente. Il traffico in ingresso in genere non viene addebitato, ma destinazione e dettagli di servizio vanno sempre verificati nel calcolatore. Mantenga visibile ogni ipotesi così la finanza può contestare quantità e tariffe separatamente.

Per un confronto quinquennale non moltiplichi un solo mese a basso traffico per 60 chiamandolo TCO. Modelli crescita, picchi stagionali, orari degli ambienti non produttivi, conservazione dati e traffico in uscita. Confronti capacità e disponibilità equivalenti. Il costo locale dovrebbe includere cicli di rinnovo, energia, spazio, supporto e ore del personale. Il costo AWS dovrebbe comprendere servizi e lavoro operativo residuo. Se una licenza database è riutilizzabile, confermi condizioni del fornitore e requisiti host AWS prima di sottrarla.

## Abbinare gli impegni di acquisto di calcolo al rischio del carico

Le opzioni di acquisto cambiano il prezzo dell'uso idoneo di calcolo; non rendono da sole affidabile un'applicazione. On-Demand è un punto di partenza ragionevole quando l'uso è incerto, breve o ancora in misurazione. Quando Cost Explorer mostra una base oraria stabile e l'azienda può impegnarsi per uno o tre anni, un Savings Plan può essere adatto. Un Compute Savings Plan offre flessibilità tra carichi idonei, mentre un EC2 Instance Savings Plan è legato a una famiglia di istanze e a una Regione. Una Reserved Instance è legata a una configurazione EC2 coerente e a una durata. Confronti durata e utilizzo previsto prima di scegliere.

La capacità Spot è adatta solo quando il lavoro tollera interruzioni. Un batch di rendering o una trasformazione dati ripetibile possono salvare checkpoint, riaccodare attività incomplete e usare più opzioni di capacità. Il database di checkout di una clinica o una sessione sincrona del cliente non dovrebbero dipendere unicamente da Spot.

Per l'azienda manifatturiera mantenga la base stabile di database e web nella stima, poi confronti On-Demand con le opzioni di impegno usando la soglia oraria misurata. Separi l'aumento stagionale di sei istanze affinché non venga trattato come uso garantito tutto l'anno. Rielabori la stima ogni volta che cambiano famiglia di istanze, Regione, modello di licenza o calendario.

:::predict Preveda prima di controllare: un'azienda possiede licenze database legacy strettamente vincolate a **socket e core fisici dei server**. Quale opzione di acquisto Amazon EC2 le consente di applicare legalmente **Bring Your Own License (BYOL)** su AWS?
**Amazon EC2 Dedicated Hosts.** Un host offre all'account l'uso esclusivo di un server fisico e visibilità su socket e core. Ciò può soddisfare un requisito tecnico per BYOL legato al server. Faccia confermare dal responsabile licenze che le condizioni contrattuali consentano l'uso previsto.
:::

:::warning Insidie dell'economia cloud
- **Copiare 1:1 le dimensioni dei server locali**: i server fisici sono dimensionati per picchi pluriennali; misuri prima il carico reale e applichi il right-sizing.
- **Omettere il trasferimento dati in uscita**: inviare grandi file CAD o video verso internet è uno dei tre driver principali di costo AWS.
- **Ignorare il tempo del personale hardware nel TCO**: due ingegneri che dedicano metà settimana all'hardware equivalgono a uno stipendio completo nascosto nella base locale.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 1 (clf-1.4)
- Memorizzi i **tre driver fondamentali del costo AWS**: **compute**, **storage** e **trasferimento dati in uscita** (l'ingresso è in genere gratuito).
- Conteggi il **TCO** completo (energia, raffreddamento, spazio, contratti di manutenzione, ore del personale hardware) confrontando CapEx locale e OpEx AWS.
- Associ **BYOL** con licenze fisiche per socket/core direttamente ad **Amazon EC2 Dedicated Hosts** e lo distingua dai prezzi **License Included**.
- Riconosca **AWS Compute Optimizer**, **right-sizing**, arresto notturno programmato, smontaggio con **CloudFormation** e servizi gestiti come leve chiave di efficienza.
:::
