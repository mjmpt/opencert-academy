---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: it
title: "Pianificazione dei test, contributo alle iterazioni e criteri di ingresso e uscita"
summary: "Struttura un piano di test in base ad ambito, calendario, rischi e approccio; spiega come i tester aggiungono valore alla pianificazione di release e iterazioni; distingui i criteri di ingresso (Definition of Ready) dai criteri di uscita (Definition of Done)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: ["Definition of Done", "Product Backlog", "Increment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Disaccordo sulla preparazione al lancio presso un operatore di trasporto regionale
Un operatore ferroviario pendolare pianifica un aggiornamento trimestrale della sua app mobile per i biglietti, con l'introduzione del calcolo del tetto tariffario contactless e della validazione offline dei biglietti. Tre settimane prima del passaggio programmato, il responsabile dello sviluppo dichiara concluso il feature freeze e chiede al QA di approvare il rilascio in produzione. Il test lead rifiuta: l'hardware di validazione delle tariffe in staging è arrivato solo due giorni prima, tre storie API centrali non hanno ancora criteri di accettazione concordati e l'automazione della regressione per la sincronizzazione offline non è stata eseguita. Entrambi i team hanno lavorato molto, ma nessuno ha condiviso un piano scritto che stabilisse le condizioni necessarie per iniziare i test o per concluderli prima del rilascio.
:::

## Perché serve un piano di test prima dell'esecuzione

Un **piano di test** raccoglie gli obiettivi di test, le risorse disponibili, il calendario, i rischi e l'approccio generale di un progetto o di una release. Metterlo per iscritto costringe il team ad affrontare presto le domande pratiche più difficili, quando c'è ancora tempo per assumere specialisti, predisporre hardware, negoziare l'ambito o correggere le milestone.

In ISTQB CTFL v4.0 (obiettivo di apprendimento FL-5.1.1, K2), un piano di test assolve quattro funzioni fondamentali:

1. **Registra i mezzi e il calendario per raggiungere gli obiettivi di test.** Invece di affidarsi ad accordi verbali presi al volo, il team documenta quali attività si svolgono in ciascuna fase, chi ne è responsabile e quando devono essere pronti ambienti e dati.
2. **Dimostra che i test sono coerenti con policy e strategia.** Le organizzazioni spesso mantengono una policy di test di alto livello e una strategia applicabile a più prodotti. Il piano del progetto mostra come questa iniziativa segue tali standard oppure documenta e giustifica esplicitamente le deviazioni, per esempio l'omissione di una matrice formale di compatibilità perché l'app è destinata a una sola revisione hardware del chiosco.
3. **Coordina le aspettative degli stakeholder.** Product manager, sviluppatori, responsabili della conformità, tecnici operativi e fornitori esterni interpretano tutti "testato" in modo diverso, a meno che il piano non traduca gli obiettivi di test in deliverable, milestone e cadenze di report concreti.
4. **Verifica che le attività di test possano soddisfare i criteri concordati.** Collegando livelli di test, obiettivi di copertura e personale ai criteri di ingresso e uscita, il piano verifica realisticamente se il calendario consente di raggiungere la soglia di qualità.

Spesso il *processo* di creazione del piano offre tanto valore quanto il documento finale. In un programma Waterfall, il piano può essere un unico documento baselinato, conforme a un modello allineato a ISO/IEC/IEEE 29119-3. In un team Agile, la pianificazione è più leggera e continua: parti del piano vivono in un wiki condiviso, una bacheca di release o la configurazione della pipeline CI e vengono aggiornate man mano che il team apprende di più sul prodotto e sui suoi rischi. In entrambi i casi, non si può saltare il ragionamento alla base del piano.

## Struttura di un piano di test completo

I team adattano profondità e formato al contesto, ma un piano di test completo affronta in genere sette aree. Usarle come lista di controllo evita lacune come prevedere ore per l'esecuzione dei test dimenticando l'anonimizzazione dei dati di test o il tempo necessario ad aggiornare l'ambiente.

| Sezione del piano di test | Domande a cui risponde | Esempio concreto (app per biglietti ferroviari) |
|---|---|---|
| **Contesto dei test** | Che cosa è incluso o escluso, quali sono gli obiettivi e quale materiale costituisce la base di test? | Incluso: calcolo del tetto tariffario contactless e validazione QR offline; escluso: firmware dei tornelli; base: specifica tariffaria v3.2 e note PCI DSS. |
| **Ipotesi e vincoli** | Che cosa deve essere vero perché il piano funzioni e quali limiti rigidi vincolano l'esecuzione? | Si presume che i terminali di validazione in staging rispecchino il firmware di produzione; finestra di sei settimane prima del cambio dell'orario autunnale. |
| **Stakeholder** | Chi partecipa, quali ruoli ricopre e servono formazione o assunzioni? | Elenca il QA lead, gli ingegneri iOS/Android, l'architetto della sicurezza dei trasporti e due tester esterni di accessibilità da formare sugli screen reader. |
| **Comunicazione** | Con quale frequenza si comunica lo stato, attraverso quali canali e con quali modelli? | Triage quotidiano dei difetti alle 09:30 in chat, dashboard CI automatizzata per gli smoke test, riepilogo settimanale via email ai direttori operativi. |
| **Registro dei rischi** | Quali rischi del prodotto e del progetto minacciano qualità, calendario o conformità? | Rischio prodotto: addebito doppio ai pendolari dopo un'interruzione cellulare; rischio progetto: ritardo nella consegna dal fornitore delle tessere NFC certificate per i test. |
| **Approccio di test** | Quali livelli, tipi, tecniche, deliverable, indipendenza, criteri di ingresso/uscita, metriche, dati e ambienti servono? | Verifiche del contratto API in CI, partizionamento di equivalenza e analisi dei valori limite sui tetti tariffari, test di penetrazione indipendente, profili sintetici di pendolari. |
| **Budget e calendario** | Quanto lavoro e denaro sono assegnati e quando cadono le milestone principali? | 480 ore tester, quota da `$14,000` per la farm di dispositivi cloud, finestra UAT fissata dal 12 al 19 ottobre. |

La sezione **approccio di test** è il nucleo operativo del piano. Collega la strategia di test organizzativa (linee guida generali su automazione, indipendenza e strumenti) ai rischi specifici della release corrente. È anche il punto in cui indicare le **deviazioni** dalla policy o dalla strategia di test e chi le ha approvate.

:::predict Un team decide di conservare il piano di test in una breve pagina Confluence aggiornata continuamente anziché in un PDF firmato di 40 pagine. È comunque un piano valido secondo CTFL v4.0?
Sì. Il piano di test è definito dai suoi contenuti e dal suo scopo, non dal formato del file o dal numero di pagine. Se include obiettivi, ambito, approccio, rischi, criteri, ruoli, comunicazione e calendario, un documento leggero e aggiornato (o una bacheca strutturata collegata alle configurazioni CI) è adatto ai contesti iterativi e DevOps.
:::

## Come i tester contribuiscono alla pianificazione di release e iterazione

Nei cicli di vita iterativi e Agile, la pianificazione avviene su due orizzonti annidati (FL-5.1.2, K1): la **pianificazione della release** guarda a più iterazioni future e a un incremento di prodotto rilasciabile o a una milestone importante; la **pianificazione dell'iterazione** si concentra su ciò che il team si impegna a consegnare nel singolo sprint o nella prossima iterazione.

I tester non dovrebbero aspettare la fine della pianificazione per ricevere un elenco di ticket. L'attesa trasforma i test in un collo di bottiglia e lascia emergere le ambiguità quando il codice esiste già. Portare direttamente le competenze di test in entrambi gli orizzonti anticipa la prevenzione dei difetti:

- **Durante la pianificazione della release**, i tester aiutano a trasformare il Product Backlog in user story chiare e verificabili con criteri di accettazione concreti. Collaborano con product owner e architetti per identificare presto i rischi di prodotto e di progetto, stimano il lavoro di test associato ai prossimi elementi del backlog, contribuiscono a definire l'approccio generale di test della release e pianificano attività distribuite tra le iterazioni, come baseline prestazionali, verifiche di sicurezza o approvazioni normative.
- **Durante la pianificazione dell'iterazione**, i tester esaminano le singole storie molto più in dettaglio. Analizzano i rischi di ciascuna storia candidata, contestano formulazioni non verificabili (come "checkout veloce" o "messaggi di errore intuitivi"), scompongono le storie in attività esplicite di sviluppo e test (preparazione dei dati, controlli automatizzati, sessioni esplorative, verifiche di accessibilità), stimano il lavoro di test e chiariscono i requisiti funzionali e non funzionali prima della programmazione.

Consideriamo la storia sul tetto tariffario dell'app ferroviaria. Durante la pianificazione della release, il tester chiede se il limite giornaliero si azzera a mezzanotte locale o alle 03:00, al cambio del giorno di servizio. Rispondere a livello di release evita una revisione architetturale tre sprint dopo. Durante la pianificazione dell'iterazione, il tester scompone la storia in attività concrete: scrivere controlli unitari e ai limiti per le 02:59:59 e le 03:00:00, preparare sequenze sintetiche di convalide che attraversano il cambio dell'ora legale e verificare la riconciliazione della sincronizzazione offline quando due convalide arrivano fuori ordine.

## Criteri di ingresso e di uscita: qualità ai due estremi

Ogni livello e attività di test funziona meglio se delimitato da **criteri di ingresso** e **criteri di uscita** espliciti (FL-5.1.3, K2). I criteri di ingresso indicano le precondizioni necessarie per iniziare responsabilmente un'attività; i criteri di uscita indicano le condizioni da soddisfare prima di dichiararla completata.

| Dimensione | Criteri di ingresso | Criteri di uscita |
|---|---|---|
| **Domanda fondamentale** | Siamo pronti a iniziare questa attività di test senza sprecare lavoro? | Abbiamo raccolto prove sufficienti per concluderla responsabilmente? |
| **Equivalente Agile** | **Definition of Ready (DoR)** applicata alle user story che entrano nello sviluppo o nei test | **Definition of Done (DoD)** che definisce soglie oggettive di qualità per un incremento rilasciabile |
| **Focus** | Prontezza di input, persone, strumenti, dati, ambienti e stabilità della build di base | Completezza dei test, rischio residuo, stato dei difetti e completamento dei deliverable |
| **Esempi tipici** | Requisiti o storie verificabili approvati; ambiente predisposto; dati di test anonimizzati caricati; smoke test superati; casi di test revisionati | Raggiungimento della copertura prevista per requisiti o codice; nessun difetto critico aperto; revisioni statiche previste completate; suite di regressione automatizzata e superata; tutti i difetti trovati registrati |
| **Conseguenze se ignorati** | Il lavoro si blocca spesso, i difetti generano rilavorazioni, i test costano di più e il calendario slitta in modo imprevedibile | Rischi non verificati passano al livello successivo o ai clienti in produzione, causando correzioni urgenti o interruzioni costose |

I team spesso definiscono i criteri di uscita con due stili complementari:

- Le **misure di completezza** tracciano soglie numeriche, come la copertura di istruzioni o rami raggiunta, la densità di difetti sotto un limite obiettivo, il massimo di difetti irrisolti ammessi per gravità o la percentuale di casi falliti risolti.
- I **criteri binari (sì o no)** registrano punti di completamento inequivocabili: se ogni caso previsto è stato eseguito, se si sono tenute le revisioni statiche, se tutte le anomalie rilevate sono state registrate nel defect tracker o se i controlli automatizzati di regressione sono passati in CI.

Una regola sottile del syllabus CTFL è che **anche l'esaurimento del tempo o del budget può essere un criterio di uscita valido**. Nessuno vuole interrompere i test perché è arrivata la data di lancio normativa o sono finiti i fondi. Tuttavia, concludere i test in queste condizioni è professionalmente accettabile *solo* se gli stakeholder esaminano esplicitamente le lacune di copertura e i difetti irrisolti, comprendono il rischio residuo e accettano formalmente il rischio di procedere senza altri test.

:::warning Non trattare la Definition of Ready come una barriera burocratica rigida
In Scrum e in altri framework iterativi, la **Definition of Done** è un impegno formale che protegge la qualità dell'Increment, mentre la **Definition of Ready** è una lista condivisa utile durante il refinement del backlog. Se un team si rifiuta di collaborare su una storia urgente perché manca una spunta, i criteri di ingresso ostacolano il flusso. Usali per evidenziare i rischi e avviare conversazioni rapide, non per nascondersi dietro le regole del processo.
:::

## Applicare i criteri di ingresso e uscita al disaccordo sull'app ferroviaria

Il disaccordo sul lancio dell'app ferroviaria mostra il valore pratico della pianificazione dei test. Se i due team avessero concordato sei settimane prima un piano di test leggero per la release, sarebbero emersi automaticamente tre fatti:

1. **I criteri di ingresso per i test di sistema non erano soddisfatti.** Senza criteri di accettazione per tre storie API, la base di test era incompleta; la consegna tardiva dell'hardware NFC rendeva non soddisfatta anche la precondizione dell'ambiente. Invece di fingere che i test fossero "in linea", il team avrebbe segnalato subito un rischio di progetto.
2. **I criteri di uscita distinguevano chiaramente la conclusione dei test dal blocco del codice.** Il completamento del feature freeze da parte dello sviluppo soddisfa una condizione di *ingresso* per i test di regressione di sistema, non una condizione di *uscita* per il rilascio in produzione.
3. **La decisione sul rischio spetta agli stakeholder.** Se la direzione insiste sulla data di passaggio nonostante la regressione incompleta della sincronizzazione offline, il test lead registra i criteri di uscita non soddisfatti, quantifica il rischio di doppio addebito ai pendolari e chiede al product owner e al direttore operativo di rinviare la release o di accettare formalmente il rischio residuo.

:::exam-lens Come CTFL v4.0 verifica le sezioni da 5.1.1 a 5.1.3
Aspettati domande basate su scenari che chiedono in quale sezione del piano di test collocare un elemento. Per esempio, le deviazioni dalla strategia organizzativa appartengono all'**approccio di test**, mentre un ritardo nella consegna dell'hardware del fornitore rientra nel **registro dei rischi** o nelle **ipotesi e vincoli**. Sono possibili anche confronti K2 tra **pianificazione della release** (orizzonte lungo, Product Backlog, approccio complessivo) e **pianificazione dell'iterazione** (singolo sprint, verificabilità della storia, scomposizione delle attività), e tra **Definition of Ready** (criteri di ingresso) e **Definition of Done** (criteri di uscita). Se la domanda chiede se i test possano fermarsi prima di soddisfare il 100% dei criteri di uscita, cerca l'opzione che ammette l'esaurimento del tempo o del budget *a condizione che gli stakeholder esaminino e accettino il rischio*.
:::
