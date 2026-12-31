---
id: ctfl-l-1.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.4]
lang: it
title: "Attività del processo di test, testware, tracciabilità e ruoli"
summary: "Collega le sette attività principali del test, adatta il processo al contesto, organizza i prodotti di lavoro, mantieni la tracciabilità bidirezionale e distingui i ruoli di gestione e testing."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [traceability, requirements]
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [configuration management, control]
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python Documentation)"
    checked: '2026-12-30'
    expect: [test fixture, test case, test suite, test runner]
review:
  expert: {by: '', date: ''}
  second: {by: '', date: ''}
status: draft
---

:::brief Lancio di abbonamenti multi-regione a CloudNote
CloudNote distribuisce la fatturazione aziendale a livelli in Nord America e nell'UE. Quattro squadre lavorano insieme su backend fatturazione, interfaccia amministrativa, identità SSO e generazione PDF delle fatture. A metà ciclo cambia su Jira una regola di esenzione fiscale, ma nessuno sa quali suite automatiche la coprano, quali fixture di staging siano ancora valide o se il test lead o il senior SDET debba aggiornare i criteri di uscita e riferire il rischio residuo. Un processo ripetibile, con testware e tracciabilità chiari, rende prevedibile la release.
:::

## Le sette attività centrali del test

I processi di test organizzano il lavoro in sette gruppi. Nei diagrammi possono sembrare sequenziali, ma nella delivery reale sono iterativi e paralleli: monitoraggio e controllo proseguono dall'avvio alla chiusura, mentre analisi e progettazione delle story successive convivono con l'esecuzione delle build correnti.

1. **Pianificazione del test**: definisce obiettivi e approccio adeguato al contesto, assegna risorse e pianificazione e stabilisce criteri di ingresso e uscita.
2. **Monitoraggio e controllo del test**: il monitoraggio confronta continuamente avanzamento e piano, considerando difetti, copertura e blocchi dell'ambiente. Il controllo interviene sulle deviazioni, per esempio cambiando priorità, assegnando tester o facendo escalation per un ambiente ritardato.
3. **Analisi del test**: esamina la **base del test**, come requisiti, user story, specifiche API e registri dei rischi, per identificare caratteristiche verificabili, ambiguità e **condizioni di test**, cioè cosa testare, e valutare la testabilità.
4. **Progettazione del test**: sviluppa condizioni in casi di test e charter, cioè come testare; individua dati necessari, copertura, ambiente e strumenti.
5. **Implementazione del test**: crea o acquisisce il **testware** necessario, come script manuali o automatici, suite ordinate, dati preparati, ambienti verificati, fixture e stub.
6. **Esecuzione del test**: esegue le suite sul test object, confronta risultati effettivi e attesi, registra esiti, indaga anomalie, segnala difetti confermati e segue l'avanzamento.
7. **Completamento del test**: avviene a milestone come lancio, chiusura sprint o fine progetto. Archivia testware riutilizzabile, trasferisce gli asset alla manutenzione, registra difetti irrisolti come richieste o backlog, raccoglie lezioni e pubblica il rapporto di completamento.

### Flusso del processo di test CTFL

Il percorso seguente mostra come pianificazione, monitoraggio continuo, attività tecniche e chiusura si collegano nel ciclo di release.

```oca-walkthrough
{
  "id": "ctfl-l-1-4-process-flow",
  "mode": "flow",
  "title": "Attività del processo di test CTFL v4.0.1",
  "caption": "Flusso iterativo tra pianificazione, monitoraggio e controllo continui, analisi, progettazione, implementazione, esecuzione e completamento.",
  "trademark": "Schema illustrativo allineato alla terminologia ISTQB CTFL Syllabus v4.0.1. OpenCert Academy è un progetto indipendente, non affiliato né approvato da ISTQB.",
  "nodes": [
    {"id":"plan","label":"1. Pianificazione del test","sub":"Obiettivi, ambito, approccio"},
    {"id":"mon","label":"2. Monitoraggio e controllo","sub":"Seguire l'avanzamento e adattare il piano"},
    {"id":"an","label":"3. Analisi del test","sub":"Cosa testare (condizioni)"},
    {"id":"des","label":"4. Progettazione del test","sub":"Come testare (casi, dati)"},
    {"id":"imp","label":"5. Implementazione del test","sub":"Creare suite, fixture e ambienti"},
    {"id":"exe","label":"6. Esecuzione del test","sub":"Eseguire test e registrare difetti"},
    {"id":"comp","label":"7. Completamento del test","sub":"Report, archivio e miglioramento"}
  ],
  "steps": [
    {"label":"Pianificare l'ambito della release","note":"Definire obiettivi, priorità di rischio, calendario, criteri di ingresso e uscita e ruoli per CloudNote prima dell'esecuzione.","activeNodes":["plan"]},
    {"label":"Monitorare e orientare con continuità","note":"Seguire l'avanzamento rispetto al piano durante tutto il ciclo di vita e attivare azioni di controllo quando rischi o blocchi cambiano.","activeNodes":["mon"]},
    {"label":"Analizzare la base del test","note":"Esaminare user story di fatturazione, specifiche IVA e schemi OpenAPI per individuare ambiguità e ricavare condizioni prioritarie.","activeNodes":["an","mon"]},
    {"label":"Progettare casi e dati","note":"Convertire le condizioni in casi, charter esplorativi, elementi di copertura, definizioni dei dati e requisiti ambientali.","activeNodes":["des","mon"]},
    {"label":"Implementare testware eseguibile","note":"Creare script automatici, procedure manuali, fixture, mock e suite ordinate pronte per un'esecuzione affidabile.","activeNodes":["imp","mon"]},
    {"label":"Eseguire e registrare risultati","note":"Eseguire le suite in CI e staging, confrontare atteso ed effettivo, analizzare anomalie e registrare difetti riproducibili.","activeNodes":["exe","mon"]},
    {"label":"Chiudere e raccogliere lezioni","note":"Pubblicare il rapporto, chiudere o rinviare difetti, archiviare suite riutilizzabili e trasferire le lezioni al ciclo successivo.","activeNodes":["comp"]}
  ]
}
```

## Adattare il processo al contesto

Il grado di formalità, l'ordine e la quantità di documentazione dipendono da fattori contestuali. Gli **stakeholder** hanno esigenze e tolleranze al rischio diverse. Numero, competenze ed esperienza dei **membri del team** e strumenti disponibili influenzano automazione ed esplorazione. Il **dominio aziendale** determina quanto siano rigorose evidenze e tracciabilità: aviazione e contabilità bancaria richiedono più formalità di un microsito interno. Architettura, API di terze parti e pipeline CI/CD sono **fattori tecnici**; ambito, budget, calendario e cadenza sono **vincoli di progetto**. Struttura, governance, obblighi normativi e SDLC sono **fattori organizzativi**.

Nella release fiscale UE di CloudNote, uno sprint Scrum di due settimane può includere una pianificazione leggera e condizioni di test nei ticket Jira. Un audit SOC 2 annuale può invece richiedere rapporti formali e log di esecuzione archiviati.

## Organizzare i prodotti di lavoro testware

Ogni attività produce prodotti tangibili chiamati collettivamente **testware**. Il controllo versione e la gestione della configurazione evitano che il team esegua script obsoleti contro build aggiornate.

| Attività | Testware rappresentativo | Esempio CloudNote |
|---|---|---|
| Pianificazione | Piano e calendario, registro rischi, criteri di ingresso e uscita | Piano UE con matrice rischio IVA e soglie go/no-go |
| Monitoraggio e controllo | Report di avanzamento, direttive, informazioni sui rischi | Report settimanale dei test SSO bloccati e riallocazione |
| Analisi | Condizioni prioritarie, rilievi sulla base del test | Regole di esenzione IVA e ticket per specifica di arrotondamento mancante |
| Progettazione | Casi, charter, copertura, requisiti di dati e ambiente | Valori limite 0 EUR e 99,99 EUR e fatture UE reverse-charge |
| Implementazione | Procedure, script, suite, dati, calendario, stub e fixture | Suite Python `unittest` con webhook Stripe simulati e fixture tenant inizializzate |
| Esecuzione | Log di test e rapporti sui difetti | Log JUnit della CI e bug per riga fiscale PDF duplicata |
| Completamento | Rapporto, azioni di miglioramento, lezioni e richieste di modifica | Riepilogo con copertura rischio 94% e bug di esportazione rinviato |

:::exam-lens Analisi, progettazione e implementazione
- **Analisi**: cosa testare, condizioni ricavate dalla base del test.
- **Progettazione**: come testare, casi, charter, copertura e definizioni di dati o ambiente.
- **Implementazione**: assemblare script, suite, calendario, dati e ambienti configurati.
:::

## Tracciabilità bidirezionale tra base e testware

Quando cambia una regola di esenzione fiscale, CloudNote deve sapere subito che cosa è coinvolto a valle. La **tracciabilità** crea collegamenti espliciti tra elementi della **base del test**, come requisiti, story, rischi e clausole normative, e il **testware** risultante, come condizioni, casi, script, risultati e difetti.

Una tracciabilità bidirezionale accurata consente di verificare la copertura dei requisiti, valutare il rischio residuo collegando risultati e rischi, individuare l'impatto delle modifiche su casi, fixture e script, fornire evidenze agli auditor e produrre report comprensibili agli stakeholder. Se cambia un requisito, i collegamenti in avanti identificano gli artefatti da aggiornare; quelli inversi mostrano quale requisito sostiene un test.

:::predict Un product owner modifica la regola di annullamento di un abbonamento due giorni prima del blocco del codice. Il team deve sapere quali test automatici aggiornare e se un requisito rivolto al cliente perderà copertura. Quale pratica risponde subito a entrambe le domande?
La **tracciabilità bidirezionale** tra base del test e testware: collega il requisito di annullamento a condizioni, casi, script e risultati. Senza link in entrambe le direzioni, gli ingegneri devono indovinare quali script sono coinvolti e rischiano di distribuire asserzioni obsolete.
:::

## Ruolo di gestione del test e ruolo di testing

CTFL v4.0.1 descrive due ruoli principali, non una gerarchia rigida di titoli aziendali. Gli incarichi dipendono da contesto, dimensione e competenze del team.

| Ruolo | Focus | Attività principali | Possibili assegnatari |
|---|---|---|---|
| **Ruolo di gestione del test** | Responsabilità generale del processo, del team e della guida del testing | Pianificazione, monitoraggio, controllo e completamento | Test manager, team lead, responsabile sviluppo, team Scrum o test lead inter-team |
| **Ruolo di testing** | Responsabilità degli aspetti tecnici e ingegneristici | Analisi, progettazione, implementazione ed esecuzione | QA engineer, test analyst, SDET, sviluppatore o business analyst |

Persone diverse possono ricoprire i ruoli in momenti diversi; nei team piccoli una persona può coprirli entrambi. Nel gruppo Agile CloudNote, sviluppatori e tester collaborano quotidianamente alle attività tecniche, condividono il monitoraggio dello sprint e coordinano la governance tra team con il test manager di chapter.

:::warning I titoli non sono compartimenti
Se solo chi ha "Test Manager" nel titolo può pianificare o completare il test, i team Agile rischiano di restare senza guida. CTFL definisce i ruoli tramite attività e responsabilità, non tramite titoli HR o numero di persone.
:::

Mantenere visibili le sette attività, versionare il testware, aggiornare i link di tracciabilità e assegnare esplicitamente entrambi i ruoli permette di gestire cambiamenti ai requisiti senza compromettere l'approvazione della release.
