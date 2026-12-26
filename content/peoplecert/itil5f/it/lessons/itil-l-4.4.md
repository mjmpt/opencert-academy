---
id: "itil-l-4.4"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-4.4"]
lang: "it"
title: "Termini e attività della value chain"
summary: "Spiegare i termini della value chain e le attività che trasformano la domanda in valore."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Metriche del supporto per il prestito
Una banca riduce del 30% il tempo di revisione degli underwriter, ma i richiedenti aspettano quasi due settimane per documenti mancanti, code di verifica e richieste respinte. Misurare solo la velocità interna nasconde il risultato end-to-end. Servono metriche collegate alla correttezza, al costo e all’esperienza.
:::

## Ciò che deve sapere

### La value chain collega input ed esiti

La value chain è l'insieme di attività che insieme creano e forniscono valore per una domanda o opportunità specifica. Input come domanda, risorse, conoscenza e contributi dei partner entrano nelle attività, e output come esiti consegnati e feedback ne escono. La chain è definita intorno al valore per un consumatore, non intorno ai confini dipartimentali. Mapparla espone passaggi duplicati, passaggi mancanti e passaggi in cui entrano ritardo o errore.

In uno scenario, tracci una domanda del cliente attraverso la chain dal primo segnale all'esito finale. Il passaggio rotto di solito segna il problema di gestione.

### Le attività sono collegate, non isolate

Le attività della chain dipendono l'una dall'altra attraverso informazioni e tempi. Il coinvolgimento plasma ciò che la progettazione deve risolvere. La progettazione plasma ciò che può essere costruito o ottenuto. L'erogazione crea l'esperienza da cui il miglioramento deve imparare. Indebolire un anello forza lavoro compensativo altrove, di solito come straordinario, rilavorazioni o sforzo di scuse. Una vista per chain giudica quindi i cambiamenti dall'effetto a valle oltre che dal guadagno locale.

Si chieda cosa ogni attività consegna alla successiva e con quale qualità. Passaggi vaghi si convertono direttamente in costo a valle.

### Ogni attività della chain richiede criteri di ingresso e uscita

La value chain funziona quando ogni attività sa come appare un buon input e quale output deve alla attività successiva. Plan richiede domanda valutata e vincoli. Engage richiede aspettative concordate. Deliver and support richiede offerte verificate e prontezza del consumatore. Senza criteri, le attività passano difetti a valle e le dispute sostituiscono il flusso. I criteri di ingresso e uscita trasformano la chain da diagramma in sistema produttivo gestito per il valore.

Per ogni rottura della chain, si chieda quale passaggio mancava di criteri. Il difetto di solito siede al confine, non dentro un team.

### I value stream corrono dentro la chain

Un value stream è un percorso end to end attraverso le attività della chain per un particolare tipo di domanda. La rete di pacchi può eseguire uno stream standard, uno stream prioritario e uno stream di resi attraverso attività condivise a velocità e controlli diversi. Gli stream permettono ai manager di migliorare il flusso per un modello specifico di domanda senza riprogettare tutto. Il linguaggio della chain siede a livello di sistema, mentre il linguaggio degli stream supporta la gestione quotidiana del flusso.

Associ il livello della domanda al livello della risposta. Le questioni di coerenza di sistema richiedono risposte di chain. Le questioni di flusso e ritardo richiedono risposte di stream.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per la mappa della value chain dei pacchi e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Come funziona nella pratica

Mappi il flusso di domanda dei pacchi come una value chain con input, attività, output e feedback.

1. Registri gli input di domanda per segmento, inclusi tempi promessi venduti e tassi di eccezione per deposito.
2. Elenchi ogni attività dal coinvolgimento al supporto con responsabile, input e output.
3. Contrassegni i passaggi in cui la qualità delle informazioni cala o si formano code durante i picchi serali.
4. Prezzi ogni collegamento della chain, inclusa la gestione informale delle eccezioni che nasconde lo sforzo reale.
5. Riprogetti il passaggio più debole con un responsabile nominato e una misura di flusso per il prossimo picco.
6. Pubblichi la mappa della chain e la revisioni ogni volta che le promesse commerciali cambiano in modo sostanziale.

```text
Audit handoff value chain pacchi:
- Segnale input: upgrade prioritari serali venduti per zona postale
- Confine debole: Engage (promessa vendita) -> Deliver (limite capacità smistamento deposito)
- Costo nascosto: straordinari serali informali e reindirizzamento manuale corrieri
- Correzione confine: controllo live della capacità hub come criterio obbligatorio prima di confermare l’orario limite
- Output feedback: tasso puntuale reale e costo eccezioni riportati ogni settimana a Engage e Plan
```

La mappa sostituisce l'argomento dipartimentale con evidenze di flusso. Le promesse commerciali ora incontrano i fatti di capacità al passaggio in cui il margine perdeva. Il lavoro informale sulle eccezioni diventa costo visibile, il che permette al direttore di finanziare la capacità di smistamento o stringere le promesse a occhi aperti. Il feedback dagli esiti consegnati ritorna alla qualità del coinvolgimento.

| Elemento della chain | Esempio pacchi | Test di gestione |
|---|---|---|
| Input | Aggiornamenti prioritari venduti | Qualità del segnale di domanda |
| Collegamento di attività | Promessa al piano del deposito | Completezza del passaggio |
| Output | Pacco consegnato puntuale | Prova di esito ed esperienza |
| Feedback | Reclami ed eccezioni | L'apprendimento entra nel ciclo successivo |

## Errori comuni

- **Mappare reparti invece del flusso.** Le caselle organizzative nascondono i passaggi in cui il valore perde davvero.
- **Ignorare il lavoro informale.** La gestione nascosta delle eccezioni sottostima il costo reale dell'attività.
- **Ottimizzare un solo anello.** La velocità locale può affamare o inondare l'attività successiva.
- **Confondere chain con stream.** La chain è il sistema, uno stream è un percorso di domanda attraverso di esso.
- **Saltare gli output di feedback.** L'esperienza di erogazione deve rientrare nelle decisioni di coinvolgimento e progettazione.

## Focus d'esame

- Tracci la domanda attraverso input, attività, output e feedback end to end.
- Giudichi ogni attività dalla qualità del suo passaggio alla attività successiva.
- Distingua le risposte di chain a livello di sistema dalle risposte di stream a livello di flusso.
- Prezzi il lavoro compensativo informale come parte della chain.

:::predict Perché ridurre del 30% il tempo degli underwriter non abbrevia quasi due settimane di attesa?
Ridurre il lavoro degli underwriter del 30% non abbrevia l’attesa quando il collo di bottiglia è la raccolta documenti e i passaggi incompleti. La capacità va investita nel vincolo misurato, non in un’attività che non controlla il flusso totale.
:::

:::warning Errori nella misurazione
Non confondere tempo di lavoro con attesa tra team. Una KPI singola può essere manipolata a scapito di qualità o fiducia. Non assumere personale prima di mappare i passaggi. Ogni metrica deve avere owner e trigger d’azione.
:::

:::exam-lens Punti d’esame sulle metriche
Misuri flusso end-to-end, ritardi di handoff e correttezza al primo tentativo. Affianchi velocità e throughput a qualità, esito, costo per esito riuscito ed esperienza. Colleghi le KPI locali agli esiti del consumatore e nomini i responsabili.
:::

## Riepilogo

- la mappa della value chain dei pacchi Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **La value chain collega input ed esiti**: La value chain è l'insieme di attività che insieme creano e forniscono valore per una domanda o opportunità specifica.
- **Le attività sono collegate, non isolate**: Le attività della chain dipendono l'una dall'altra attraverso informazioni e tempi.
- **Ogni attività della chain richiede criteri di ingresso e uscita**: La value chain funziona quando ogni attività sa come appare un buon input e quale output deve alla attività successiva.
- **I value stream corrono dentro la chain**: Un value stream è un percorso end to end attraverso le attività della chain per un particolare tipo di domanda.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
