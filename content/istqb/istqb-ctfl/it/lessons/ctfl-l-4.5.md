---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: it
title: "Approcci di test basati sulla collaborazione: user story, criteri di accettazione e ATDD"
summary: "Passa dal rilevamento alla prevenzione dei difetti attraverso la scrittura collaborativa di user story (3C e INVEST), classifica i criteri di accettazione orientati agli scenari e alle regole e ricava casi di test ATDD positivi, negativi e non funzionali prima della programmazione."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - customer collaboration
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect:
      - Product Backlog
      - Definition of Done
      - Scrum Team
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Tre ruoli scoprono due significati diversi di "rimborso immediato"
Un product owner chiede *"rimborsi immediati per gli ordini annullati"*. Gli sviluppatori interpretano la richiesta come l'emissione asincrona di un webhook di rimborso entro cinque minuti; i tester pensano che il denaro debba risultare restituito sincronicamente prima che scompaia la rotellina sul pulsante; l'assistenza clienti si aspetta anche il supporto per i rimborsi parziali. Scrivere i test solo *dopo* la programmazione garantisce rilavorazioni. Riunire business, sviluppo e test *prima* dell'implementazione chiarisce in anticipo tutte le regole e trasforma gli esempi condivisi direttamente in test eseguibili.
:::

## Prevenzione dei difetti attraverso la collaborazione

Le tecniche black-box, white-box e basate sull'esperienza si concentrano principalmente sul **rilevamento dei difetti** dopo che esiste una specifica o una build. Gli **approcci di test basati sulla collaborazione** aggiungono una leva ancora più efficace: la **prevenzione dei difetti**. Riunendo presto i rappresentanti del business, gli sviluppatori e i tester per chiarire i requisiti e scrivere insieme esempi concreti, i team eliminano le ambiguità prima ancora di scrivere una riga di codice errato.

Questo cambiamento si basa direttamente sui principi Agile della **collaborazione con il cliente** e della responsabilità condivisa nell'ambito dello **Scrum Team** e del **Product Backlog**.

## Scrittura collaborativa delle user story (FL-4.5.1)

Una **user story** descrive una funzionalità discreta che ha valore per un utente o un acquirente del sistema. Il modello ampiamente adottato esprime **chi**, **che cosa** e **perché**:

> *"Come [ruolo], voglio [obiettivo/funzionalità], così da [valore aziendale risultante per il ruolo]."*

Per esempio: *"Come cliente abituale, voglio poter annullare da solo un ordine non ancora spedito, così da correggere gli errori d'acquisto senza aspettare l'assistenza."*

### Le 3C di ogni user story

Le **3C** di Ron Jeffries ricordano che il ticket non esaurisce il requisito:

| C | Significato | Artefatto o attività pratica |
|---|---|---|
| **Card** | Il supporto conciso che descrive la storia | Scheda, nota adesiva o elemento del Product Backlog in uno strumento di tracciamento |
| **Conversation** | Dialogo continuo che spiega come verrà usato il software | Refinement del backlog, mappatura degli esempi, brainstorming, mappa mentale (orale o documentata) |
| **Confirmation** | Condizioni concrete che dimostrano il completamento della storia | **Criteri di accettazione** usati per la validazione e i test di accettazione |

La scrittura collaborativa usa **brainstorming** e **mappe mentali**. Unire le **tre prospettive** (i "Three Amigos": **business**, **sviluppo** e **test**) crea un modello comune: il business spiega il valore, sviluppo valuta fattibilità e vincoli, test individua percorsi negativi e lacune di verifica.

### Criteri di qualità INVEST

Le user story efficaci soddisfano l'acronimo **INVEST** di Bill Wake:

| Lettera | Proprietà | Verifica pratica durante il refinement |
|---|---|---|
| **I** | **Independent** | La storia può essere sviluppata e rilasciata senza aspettare un'altra storia non ancora iniziata? |
| **N** | **Negotiable** | Descrive il risultato senza fissare prematuramente dettagli di interfaccia o codice? |
| **V** | **Valuable** | Offre un vantaggio chiaro all'utente finale o all'acquirente? |
| **E** | **Estimable** | Il team comprende abbastanza bene l'ambito da stimare il lavoro? |
| **S** | **Small** | È abbastanza contenuta da essere completata in una singola iterazione? |
| **T** | **Testable** | Gli stakeholder sanno spiegare chiaramente come verificare il superamento o il fallimento? |

La proprietà **Testable** contiene un segnale d'allarme: se gli stakeholder non sanno descrivere come testare una storia, di solito la storia è **poco chiara**, **priva di valore reale per l'utente** oppure indica che gli stakeholder hanno bisogno di indicazioni sui test per formulare verifiche concrete.

:::predict Un elemento del Product Backlog dice: "Aggiornare il livello di cache del database per migliorare la scalabilità." Quali proprietà INVEST sono più deboli?
Non soddisfa **Valuable** (non indica un vantaggio legato a un ruolo) né **Testable** ("migliorare la scalabilità" non definisce una soglia misurabile). Potrebbe non soddisfare **Small** ed **Estimable** senza un obiettivo specifico di latenza o throughput.
:::

## Formati dei criteri di accettazione (FL-4.5.2)

I **criteri di accettazione** definiscono le condizioni precise che un'implementazione di una user story deve soddisfare per essere accettata dagli stakeholder. Dal punto di vista dei test, rappresentano le **condizioni di test** ricavate dalla fase di **Conversation** della storia.

I criteri di accettazione hanno cinque scopi:

1. **Definire l'ambito**: chiarire che cosa rientra nella storia e che cosa appartiene a un ticket successivo.
2. **Creare consenso tra gli stakeholder**: allineare business, sviluppatori e tester su un obiettivo univoco.
3. **Coprire scenari positivi e negativi**: includere i percorsi normali attesi insieme alla gestione degli errori e alle regole di rifiuto.
4. **Guidare i test di accettazione**: fornire la base diretta per i test di accettazione della user story e per l'ATDD.
5. **Consentire pianificazione e stime accurate**: rivelare la complessità nascosta prima dell'impegno dello sprint.

### Formati orientati agli scenari e alle regole

I team documentano di solito i criteri di accettazione con uno di due stili standard, anche se è accettabile qualsiasi formato personalizzato chiaro e non ambiguo:

| Formato | Struttura | Ideale per | Esempio (annullamento autonomo di un ordine) |
|---|---|---|---|
| **Orientato agli scenari** *(per esempio Given/When/Then di BDD)* | `Given` [precondizione/contesto], `When` [azione/evento], `Then` [risultato atteso] | Flussi utente, comportamento dipendente dallo stato, automazione BDD eseguibile | **Given** un ordine ha stato `Paid` e non è stato spedito, **When** il cliente seleziona `Cancel order`, **Then** lo stato diventa `Cancelled` e viene accodato un rimborso completo |
| **Orientato alle regole** *(elenco puntato o tabella input-output)* | Regole di verifica elencate o matrice compatta di condizioni e risultati | Regole di validazione, formule aziendali, tabelle di parametri, regole con più campi | Si possono annullare solo gli ordini con stato `Draft` o `Paid`; gli ordini `Shipped` o `Delivered` restituiscono un messaggio che indirizza l'utente alla sezione Returns |

I team spesso combinano entrambi i formati per una singola storia: un breve elenco di regole per i limiti delle politiche e due o tre scenari Given/When/Then per i flussi end-to-end principali.

## Acceptance Test-Driven Development (ATDD) (FL-4.5.3)

L'**ATDD** è una pratica collaborativa **test-first** in cui membri del team con prospettive diverse (clienti/business, sviluppatori e tester) creano casi di test di accettazione **prima di implementare la user story**.

### Flusso di lavoro ATDD passo per passo

1. **Workshop di specifica**: business, sviluppatori e tester analizzano la user story e scrivono o perfezionano insieme i criteri di accettazione. Regole mancanti, contraddizioni e formulazioni vaghe vengono risolte subito durante il confronto.
2. **Creazione dei casi di test (esempi)**: l'intero team (o il tester singolarmente) trasforma i criteri di accettazione in **casi di test** concreti, spesso chiamati **esempi** perché nell'ATDD esempio e test sono lo stesso artefatto. Le tecniche classiche (EP, BVA, tabelle decisionali, transizioni di stato e previsione degli errori) aiutano a scegliere valori mirati senza appesantire il lavoro.
3. **Ordinamento strategico dei casi di test**:
   - Iniziare dai casi di test **positivi**, che confermano il normale percorso corretto senza errori.
   - Aggiungere casi **negativi** per verificare rifiuti, stati non validi, autorizzazioni e fallimenti ai limiti.
   - Aggiungere controlli di qualità **non funzionali** quando pertinenti, per esempio limiti dei tempi di risposta, accessibilità o regole di usabilità.
4. **Mantenere l'ambito ristretto e senza ridondanze**: esprimere i test in linguaggio naturale comprensibile a tutti gli stakeholder (precondizioni, input, postcondizioni). Occorre coprire ogni caratteristica della user story, **nessun test deve superare l'ambito della storia** e **due test non devono verificare in modo ridondante la stessa identica caratteristica**.
5. **Implementazione e automazione**: quando i test sono espressi in un formato per framework di automazione (come Gherkin/Cucumber o specifiche tabellari), gli sviluppatori scrivono insieme il codice di produzione e il codice di collegamento dell'automazione. I test di accettazione diventano **requisiti eseguibili** e mantengono una tracciabilità dinamica tra le regole aziendali e il software funzionante.

### Esempio ATDD svolto: riscatto di un coupon e-commerce

**User story**: *"Come cliente che ha effettuato l'accesso, voglio applicare un codice promozionale percentuale al checkout, così da ottenere uno sconto idoneo sul subtotale dell'ordine."*

**Criteri di accettazione orientati alle regole**:
- I codici attivi validi riducono il subtotale degli articoli, escluse le spese di spedizione, per carrelli di almeno `$50.00`.
- I codici scaduti o i carrelli inferiori a `$50.00` vengono rifiutati con una motivazione chiara e lasciano invariati i totali.
- È possibile applicare un solo codice promozionale per ordine.
- Con carico normale, la validazione risponde entro 500 ms.

**Casi di test ATDD derivati (in ordine positivo -> negativo -> non funzionale)**:

| ID | Tipo | Tecnica applicata | Given (precondizione) | When (input/azione) | Then (postcondizione/risultato atteso) |
|---|---|---|---|---|---|
| **AT-1** | Positivo | EP (valido) | Utente connesso, subtotale `$100.00`, codice attivo al 10% `SAVE10` | Applica `SAVE10` | Viene mostrato uno sconto di `$10.00`; il subtotale diventa `$90.00`; le spese di spedizione non cambiano |
| **AT-2** | Positivo (limite) | BVA a 2 valori | Utente connesso, subtotale esattamente `$50.00`, `SAVE10` attivo | Applica `SAVE10` | Viene mostrato uno sconto di `$5.00`; il subtotale diventa `$45.00` |
| **AT-3** | Negativo | BVA a 2 valori | Utente connesso, subtotale `$49.99`, `SAVE10` attivo | Applica `SAVE10` | Rifiutato con un messaggio sulla spesa minima; il totale resta `$49.99` |
| **AT-4** | Negativo | EP (non valido) | Utente connesso, subtotale `$100.00`, codice scaduto `OLD20` | Applica `OLD20` | Rifiutato con un messaggio di codice scaduto; lo sconto resta `$0.00` |
| **AT-5** | Negativo | Regola / previsione degli errori | Utente connesso, carrello da `$100.00` con `SAVE10` già applicato | Prova ad applicare un secondo codice `BONUS5` | Rifiutato o viene proposta una regola di sostituzione; i due sconti non vengono mai sommati |
| **AT-6** | Non funzionale | Verifica delle prestazioni | Utente connesso, carrello da `$100.00`, `SAVE10` attivo | Invia il codice promozionale | Il risultato dello sconto viene visualizzato entro `500 ms` |

Si noti come questo esempio soddisfi chiaramente ogni regola ATDD: gli stakeholder possono leggere facilmente ogni riga, la precisione black-box (`$50.00` rispetto a `$49.99`) evita errori di un'unità prima della programmazione, nessun test duplica un'altra regola e nulla esce dall'ambito della storia del coupon (per esempio, i rimborsi delle carte regalo sono lasciati a una storia separata).

:::warning Evitare che i workshop ATDD diventino script gonfi di clic sull'interfaccia
Scrivere i test di accettazione attorno al **comportamento aziendale** (precondizioni, input, postcondizioni attese), non attorno a selettori CSS fragili o coordinate in pixel. Legare i requisiti eseguibili ai dettagli di layout a basso livello provoca molto lavoro di manutenzione ogni volta che si sposta un pulsante.
:::

:::exam-lens Insidie d'esame CTFL v4.0 per il Capitolo 4.5
- **Prevenzione dei difetti e rilevamento dei difetti**: gli approcci basati sulla collaborazione puntano a **prevenire i difetti** tramite una comprensione condivisa, a differenza delle tecniche orientate soltanto al rilevamento.
- **3C**: **Card**, **Conversation**, **Confirmation**. I criteri di accettazione sono la **Confirmation**.
- **INVEST**: **Independent, Negotiable, Valuable, Estimable, Small, Testable**.
- **Formati dei criteri di accettazione**: **orientato agli scenari** (`Given/When/Then`) e **orientato alle regole** (punti elenco o mappatura input-output in tabella).
- **Ordine e igiene ATDD**: prima il workshop di specifica, poi test **positivi**, **negativi** e infine **non funzionali**. Niente duplicati e niente test fuori dall'ambito della user story.
:::
