---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: it
title: "Controllo fatturazione AWS: stimare, avvisare, analizzare e allocare"
summary: "Scelga Pricing Calculator per la pianificazione, Budgets per le soglie, Cost Explorer per l'analisi e i tag attivati di allocazione costi per la ripartizione tra account."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sorpresa sui costi di una borsa di ricerca
Un'università possiede trenta account membro AWS per distinte borse di ricerca. Dopo un fine settimana lungo un laboratorio scopre che un job GPU sperimentale è rimasto attivo più del previsto. L'amministrazione deve stimare una sostituzione pianificata, avvisare il laboratorio prima di uno sforamento, spiegare la fattura a fine mese e allocare la spesa per borsa. Ogni domanda richiede uno strumento diverso. Questa lezione prevede solo revisione in sola lettura e un percorso formativo sicuro, senza creare budget reali né modificare impostazioni di fatturazione.
:::

## Usare lo strumento giusto in ogni fase di fatturazione

| Domanda nel ticket | Strumento | Cosa fornisce | Cosa non fa |
|---|---|---|---|
| «Quanto potrebbe costare questa architettura pianificata?» | **AWS Pricing Calculator** | Stima modellata basata su servizi, Regioni, utilizzo, sconti e ipotesi di acquisto scelti. | Non mostra la fattura reale dell'account né garantisce il consumo effettivo. |
| «I costi reali o previsti si stanno avvicinando alla soglia?» | **AWS Budgets** | Soglie su costi, utilizzo, prenotazioni e Savings Plans con avvisi e azioni opzionali. | Un budget non è un tetto rigido di spesa. La notifica può arrivare mentre altro uso continua. |
| «Quale account, servizio, Regione o tag ha guidato la variazione del mese scorso?» | **AWS Cost Explorer** | Viste interattive, filtri, raggruppamenti, trend e previsioni di costi e utilizzo. | Non è lo strumento che invia gli avvisi di soglia del budget. |
| «Quali voci dettagliate supportano la ripartizione costi?» | **AWS Cost and Usage Report (CUR) o Data Exports** | Dati dettagliati di fatturazione e utilizzo per report e analisi. | Non sostituisce la definizione di un budget o di una soglia. |
| «Come sono raggruppati e fatturati gli account?» | **AWS Organizations** | Account membro, OU, fatturazione consolidata e guardrail di policy. | La fatturazione consolidata non fonde risorse o permessi tra account. |
| «A quale borsa appartiene la quota di costo di una risorsa?» | **Tag di allocazione costi o tag account** | Dimensioni di costo attivate per raggruppare i record di fatturazione idonei. | Un normale tag risorsa non diventa automaticamente una dimensione di fatturazione attiva. |

Usi Pricing Calculator prima della richiesta di modifica, Budgets mentre il consumo si accumula, Cost Explorer quando i dati di fatturazione si aggiornano e CUR o Data Exports per report finanziari dettagliati.

## Stimare prima di provisionare

Il laboratorio richiede un cluster di calcolo sostitutivo con database, storage e traffico in uscita. Chi prepara la stima registra Regione, famiglia e numero istanze, ore previste, volume storage, trasferimento dati ed eventuale copertura Savings Plan o Reserved Instance. Allega un link salvato e le ipotesi al ticket architetturale così un secondo revisore possa verificare la completezza.

Una stima è un modello, non una fattura. Utilizzo e tariffe possono cambiare e l'omissione di trasferimento dati, supporto o software falsa i confronti. Per confrontare alternative cambi una sola ipotesi per volta: istanza più piccola, orario ridotto, classe storage diversa o impegno di calcolo. Se un'opzione appare più economica solo perché omette I/O database o egress internet, la proposta è incompleta. Conservi link e tabella ipotesi per il futuro confronto con Cost Explorer.

## Configurare un budget come controllo di avviso

Il tutorial ufficiale mostra il percorso **Use a template (simplified)** e il modello **Monthly cost budget**. Sotto può ispezionare i controlli reali senza inviare alcun modulo. I valori dimostrativi e l'indirizzo email provengono dall'immagine sorgente e sono puramente illustrativi: non li copi in un account AWS. Il valore predefinito **$100.00** non è un limite di spesa, né un limite della borsa né un'autorizzazione a spendere. Lo screenshot mostra avvisi all'85% effettivo, 100% effettivo e 100% previsto.

Il walkthrough formativo evidenzia un controllo per volta: prima il percorso semplificato, poi il modello mensile, il campo dell'importo e il riepilogo avvisi. Le istruzioni si fermano alla lettura del modulo. In una vera organizzazione un amministratore autorizzato deve definire ambito, destinatari corretti, filtri costo, soglie ed eventuali azioni approvate prima del salvataggio.

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "Leggere un modello di budget mensile senza inviarlo",
  "trademark": "Gli screenshot derivano dal tutorial ufficiale AWS Control Your AWS Costs. I ritagli rimuovono intestazione console e marchi del fornitore e sono adattati sotto CC BY-SA 4.0. Copyright Amazon Web Services. AWS e AWS Budgets sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy è indipendente da AWS.",
  "steps": [
    {
      "label": "Ispezionare il percorso modello semplificato",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Configurazione budget con opzione Use a template simplified selezionata",
      "hotspots": [{"x": 2.31, "y": 13.55, "w": 47.06, "h": 17.29}],
      "note": "Legga la scelta selezionata Use a template (simplified). Questo walkthrough è solo visivo e non crea né salva alcun budget."
    },
    {
      "label": "Trovare Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Modello Monthly cost budget selezionato tra i modelli budget AWS",
      "hotspots": [{"x": 50.63, "y": 58.64, "w": 47.06, "h": 17.52}],
      "note": "Il modello Monthly cost budget serve per un obiettivo ricorrente di costo mensile. Selezionarlo nell'immagine non esegue azioni sull'account."
    },
    {
      "label": "Leggere il campo importo",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Campo importo budget che mostra il valore illustrativo 100.00",
      "hotspots": [{"x": 2.31, "y": 40.84, "w": 62.71, "h": 6.30}],
      "note": "Il valore 100.00 mostrato è un esempio del tutorial. Non è un tetto e non autorizza spese."
    },
    {
      "label": "Ispezionare le soglie di avviso predefinite",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Riepilogo informativo con soglie di avviso effettive e previste",
      "hotspots": [{"x": 2.42, "y": 82.63, "w": 95.06, "h": 13.74}],
      "note": "Il riepilogo mostra la spesa effettiva all'85% e 100% più quella prevista al 100%. Una notifica non blocca automaticamente la spesa."
    }
  ]
}
```

### Impostare un avviso e mantenere esplicito il confine di produzione

Per una borsa di ricerca approvata la finanza può impostare un avviso effettivo al 70% e uno previsto al 90% dell'obiettivo mensile: sono scelte di policy, non valori predefiniti AWS. Le previsioni richiedono storico sufficiente e i dati di budget non sono istantanei. Eventuali azioni automatiche di budget richiedono un ruolo IAM, un target preciso e approvazione esplicita; non vanno aggiunte con leggerezza a un esempio formativo.

Prima dell'approvazione verifichi ambito di account, filtro della borsa, iscrizione email e tipo di soglia. Come controllo negativo cerchi la borsa in Cost Explorer e confermi che un tag non attivato non venga scambiato per una dimensione valida di allocazione costi.

## Rileggere il budget salvato

In un account di formazione autorizzato il comando seguente legge il budget indicato riportandone periodo e importo. ID account e risposta sono fixture. La soglia configurata da **$2,000** (`"Amount": "2000"`) di questo esempio CLI è intenzionalmente distinta dallo screenshot illustrativo da **$100.00** del modello precedente. Verifichi filtri e notifiche separatamente.

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## Analizzare la spesa e allocarla tra account

Quando i dati del mese si aggiornano, l'università raggruppa Cost Explorer per servizio e account collegato filtrando sul tag ricerca. Confronta il mese corrente con il precedente, verifica la granularità e chiarisce se il picco GPU derivi da un esperimento pianificato o da un worker dimenticato. Per voci di dettaglio la finanza usa CUR o Data Exports con un report Athena dedicato.

In AWS Organizations l'account di gestione controlla la fatturazione consolidata e può consultare i costi degli account membro, che restano comunque confini separati di sicurezza e risorse. Le Service Control Policies (SCP) definiscono limiti massimi di permessi, ma non sono fatture né tag: taggare una OU non ripartisce automaticamente i costi delle singole risorse.

Per i tag di allocazione costi definiti dall'utente, i team applicano prima chiavi coerenti come `grant-id` e `project` sulle risorse supportate; poi l'account di gestione attiva quelle chiavi esatte in Billing and Cost Management (un account autonomo attiva per sé). I tag rispettano maiuscole e minuscole (`GrantId` e `grantid` sono chiavi diverse). Dopo l'attivazione possono occorrere fino a 24 ore per la comparsa nei report; l'attivazione non riscrive fatture passate.

## Prevedere e verificare lo strumento di costo corretto

:::predict Un team ha tre richieste: stimare un rilascio Aurora pianificato, avvisare la finanza se la spesa reale o prevista supera la soglia della borsa e spiegare quale account e servizio hanno causato l'aumento del mese scorso. Quali strumenti AWS si adattano?
Usi AWS Pricing Calculator per stimare l'architettura pianificata, AWS Budgets per la notifica di soglia reale o prevista e Cost Explorer per analizzare costi e utilizzo storici. CUR o Data Exports forniscono righe dettagliate di fatturazione per report finanziari separati. Un avviso di budget non arresta automaticamente la spesa.
:::

:::warning Un avviso di budget non è un tetto rigido di spesa
AWS Budgets notifica e può eseguire azioni supportate, ma l'utilizzo AWS e gli addebiti possono continuare dopo una notifica. Una soglia di `$100` in un'immagine tutorial non riserva fondi né blocca servizi. Tratti un budget come un controllo di monitoraggio e verifichi separatamente ogni azione automatica per ambito, target, ruolo, approvazione e rollback.
:::

:::exam-lens Obiettivo clf-4.2 del CLF-C02: distinguere gli strumenti di fatturazione e costi
Pricing Calculator stima l'uso pianificato prima della distribuzione. Budgets confronta valori reali o previsti con soglie e supporta azioni configurate. Cost Explorer analizza utilizzo storico e tendenze. CUR o Data Exports forniscono record dettagliati. Organizations raggruppa account e consolida la fatturazione; i tag di allocazione costi vanno attivati nell'ambito di fatturazione appropriato.
:::

### Credito e fonte degli screenshot

Gli screenshot sono ritagli del [tutorial ufficiale AWS Control Your AWS Costs](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html), basato sull'immagine originale [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png). I ritagli rimuovono l'intestazione della console e i marchi del fornitore senza alterare i controlli. Copyright Amazon Web Services. Adattato sotto la [licenza internazionale Creative Commons Attribution-ShareAlike 4.0](https://creativecommons.org/licenses/by-sa/4.0/) secondo i [termini del sito AWS](https://aws.amazon.com/terms/). AWS e AWS Budgets sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy è indipendente da AWS.
