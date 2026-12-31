---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: it
title: "Test nei modelli SDLC: approcci test-first e pipeline DevOps"
summary: "Spiegare come i cicli sequenziali, iterativi e incrementali influenzano i test, ricordare le buone pratiche SDLC universali, distinguere TDD, ATDD e BDD e valutare vantaggi e rischi dei DevOps per i test."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Software Development Life Cycle (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [software development life cycle]
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Continuous Integration (DORA)"
    checked: '2026-12-30'
    expect: [continuous integration, automated, trunk]
  - url: https://dora.dev/capabilities/test-automation/
    title: "Test Automation (DORA)"
    checked: '2026-12-30'
    expect: [test automation, automated tests, feedback]
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect: [working software, responding to change, customer collaboration]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Due modelli di consegna nella fintech LedgerLink
LedgerLink gestisce due prodotti molto diversi. Il gateway per il regolamento dei bonifici viene rilasciato due volte l'anno, sotto una rigorosa supervisione bancaria e con un ciclo sequenziale a fasi. L'app web per le fatture dei clienti viene distribuita più volte al giorno tramite una pipeline CI/CD. Quando un nuovo direttore tecnico impone cerimonie di sprint, calendari di regressione e moduli di approvazione manuale identici a entrambi i team, l'app web si blocca e il team dei pagamenti teme di perdere i controlli normativi finali. Capire come la scelta SDLC modifica i test evita questa incompatibilità.
:::

## Come il modello SDLC scelto influenza i test

Un modello di **ciclo di vita dello sviluppo software (SDLC)** descrive fasi, sequenza e frequenza dei riscontri usate per trasformare idee in software distribuito. Che un team segua un **modello sequenziale** (come Waterfall o il modello a V), un **modello iterativo** (come prototipazione o Spiral), oppure un **modello incrementale/Agile** (come Scrum o Kanban), la scelta determina direttamente gli aspetti dei test.

- **Ambito e tempistica**: i modelli sequenziali concentrano l'esecuzione dinamica vicino alla fine del progetto, mentre quelli iterativi e incrementali verificano continuamente ogni ciclo breve.
- **Dettaglio della documentazione**: i progetti a fasi formali mantengono piani di test dettagliati, matrici di tracciabilità e rapporti di uscita. I team Agile privilegiano documenti leggeri e aggiornati, criteri condivisi delle storie e controlli eseguibili.
- **Tecniche e approccio**: le consegne sequenziali ad alta garanzia usano progettazione formale basata sulle specifiche ed evidenze di audit complete. I team incrementali in evoluzione si affidano a controlli basati sul rischio, test esplorativi e regressione automatizzata.
- **Automazione**: rilasci frequenti rendono essenziale l'automazione, così le regressioni richiedono minuti e non giorni. Build isolate o che cambiano raramente possono giustificare meno investimenti.
- **Ruolo del tester**: nei team sequenziali gruppi di test dedicati lavorano spesso dopo il passaggio di consegne. Nei team Agile/DevOps i tester sono inseriti in gruppi interfunzionali, collaborano sui requisiti e aiutano gli sviluppatori nelle pratiche di qualità.

| Stile SDLC | Ritmo di consegna | Momento dell'esecuzione dinamica | Documentazione tipica | Strategia di regressione |
|---|---|---|---|---|
| **Sequenziale (Waterfall / modello a V)** | Fasi lineari, rilasci grandi e rari | Dopo l'implementazione della fase o build corrispondente | Piani formali dettagliati, matrici, approvazioni di fase | Regressione manuale o automatizzata pianificata prima dei rilasci principali |
| **Iterativo** | Cicli che perfezionano un sistema o prototipo completo | In ogni iterazione, mentre le funzionalità evolvono | Moderata, aggiornata con la maturazione dei prototipi | Suite ampliata sui flussi stabilizzati |
| **Incrementale / Agile (Scrum, Kanban)** | Iterazioni brevi che consegnano incrementi distribuibili | Continuamente in ogni sprint; i livelli si sovrappongono | Leggera, criteri di accettazione e documenti aggiornati | Regressione CI automatizzata a ogni merge o ogni notte |

## Buone pratiche valide per ogni SDLC

Quattro pratiche valgono per ogni modello, sequenziale, Agile o DevOps:

1. **A ogni attività di sviluppo corrisponde un'attività di test**, per controllare ogni artefatto dai requisiti ai pacchetti di distribuzione.
2. **Ogni livello di test ha obiettivi propri**. I test dei componenti isolano funzioni, mentre quelli di accettazione verificano la preparazione per gli utenti aziendali. Questo evita punti ciechi e duplicazioni.
3. **Analisi e progettazione dei test iniziano durante l'attività di sviluppo corrispondente**, applicando lo shift left: si preparano le condizioni di test di sistema mentre si scrivono le specifiche, non a codice finito.
4. **I tester revisionano i prodotti di lavoro appena esistono bozze**, individuando ambiguità, casi limite mancanti e problemi di verificabilità quando le modifiche costano poco.

:::exam-lens Pratiche universali e scelte specifiche
Per individuare una pratica valida per tutti i modelli, cerca attività di test abbinate allo sviluppo, obiettivi specifici per livello, analisi anticipata allineata alle fasi di sviluppo e partecipazione precoce dei tester alle revisioni. Documentazione estesa e cerimonie Scrum dipendono dal contesto.
:::

## Approcci test-first: TDD, ATDD e BDD

Tre approcci usano i test per **guidare** codice e progettazione, invece di scriverli solo dopo l'implementazione. Tutti applicano il principio del test anticipato e lo shift left, definendo aspettative eseguibili prima del codice di produzione.

### Test-Driven Development (TDD)

Il **TDD** opera a livello di sviluppatore e componente con il ciclo red-green-refactor:
1. Scrivere un piccolo test automatizzato per un comportamento desiderato che attualmente fallisce (red).
2. Scrivere il minimo codice necessario a superarlo (green).
3. Rifattorizzare mantenendo pulito il codice e superati tutti i test.

Il TDD favorisce codice modulare e produce automaticamente una rapida suite di regressione dei componenti.

### Acceptance Test-Driven Development (ATDD)

L'**ATDD** riunisce sviluppatori, tester e referenti aziendali, i "tre amigos", prima di codificare una storia utente. Insieme definiscono criteri concreti e test di accettazione eseguibili per descrivere come la funzionalità deve comportarsi per gli utenti. La codifica procede sulla base dei test condivisi, riducendo le incomprensioni tra aspettative aziendali e implementazione.

### Behavior-Driven Development (BDD)

Il **BDD** descrive il comportamento desiderato con linguaggio naturale semplice e strutturato, spesso nella sintassi Given/When/Then. Referenti non tecnici, responsabili di prodotto, tester e sviluppatori possono leggere e concordare gli scenari, che spesso diventano direttamente test di accettazione automatizzati e documentazione viva.

| Approccio | Livello principale | Collaboratori | Primo artefatto | Vantaggio |
|---|---|---|---|---|
| **TDD** | Codice/componente | Sviluppatori | Test unitario o di componente che fallisce | Progettazione modulare e riscontri rapidi |
| **ATDD** | Storia utente/accettazione | Azienda, sviluppo e test | Test di accettazione condivisi | Evita incomprensioni sui requisiti prima della codifica |
| **BDD** | Comportamento di sistema nel dominio | Referenti, prodotto, sviluppo e test | Scenari strutturati in linguaggio naturale | Comprensione condivisa e documentazione viva |

:::predict Il team fatture di LedgerLink vuole concordare in inglese semplice le regole di approvazione con responsabili di prodotto, analisti di conformità e ingegneri prima di scrivere codice API, quindi automatizzare gli scenari. Quale approccio test-first corrisponde meglio?
**Behavior-Driven Development (BDD)**, spesso affiancato dalla collaborazione ATDD. Il BDD usa scenari in linguaggio naturale comprensibili alle persone tecniche e non tecniche, automatizzabili come controlli eseguibili.
:::

## DevOps e il suo impatto sui test

**DevOps** è un approccio organizzativo e culturale che allinea sviluppo, inclusi i test, e operation su obiettivi di consegna condivisi. Invece di trattare QA e operation come controllori separati a fine codifica, valorizza autonomia del team, riscontri rapidi, toolchain integrate, integrazione continua (CI) e distribuzione continua (CD).

### Vantaggi dei DevOps per i test

- **Riscontro rapido sulla qualità**: le build CI automatizzate eseguono test unitari, dei componenti, analisi statica e controlli di integrazione a ogni commit sul trunk, rilevando regressioni in pochi minuti.
- **Shift left più efficace**: gli sviluppatori propongono codice di qualità migliore con controlli automatizzati prima del merge, evitando che build interrotte blocchino i colleghi.
- **Pipeline e ambienti ripetibili**: infrastruttura come codice e distribuzioni automatizzate riducono le differenze tra test e produzione che producono il classico "sul mio portatile funziona".
- **Visibilità non funzionale**: le pipeline espongono metriche di prestazioni, sicurezza e affidabilità in modo continuo, non solo in una fase tardiva prima del lancio.
- **Meno rischio di regressioni ripetitive**: eseguire spesso suite automatizzate riduce la probabilità che piccoli commit danneggino funzionalità consolidate.

### Rischi e difficoltà

DevOps comporta compromessi che vanno gestiti consapevolmente:

- **Costo di configurazione e manutenzione**: progettare, proteggere e mantenere una pipeline CI/CD affidabile richiede investimenti ingegneristici dedicati.
- **Esigenze degli strumenti CI**: occorre introdurre, configurare e mantenere framework di test automatizzati, ambienti temporanei e registri degli artefatti.
- **Impegno e instabilità dell'automazione**: suite rapide e affidabili richiedono manutenzione disciplinata. Test costruiti male generano falsi allarmi e rallentano i merge.
- **I test manuali restano importanti**: un'automazione elevata non elimina i test esplorativi manuali, la valutazione di usabilità o l'analisi di flussi utente complessi, soprattutto quando i requisiti cambiano rapidamente.

:::warning Una pipeline CI verde non elimina i test manuali
A volte il team fatture di LedgerLink festeggia il 100% di automazione ignorando le sessioni esplorative. I controlli automatici rilevano rapidamente regressioni note; servono ancora persone esperte per trovare attriti imprevisti nei flussi, messaggi confusi e casi limite non inclusi negli script.
:::

## Adattare la strategia ai due prodotti LedgerLink

LedgerLink smette di imporre un modello rigido a entrambi i prodotti. Il gateway per i bonifici mantiene tracciabilità strutturata del modello a V, rapporti formali di uscita delle fasi e controlli di accettazione normativi, anticipando comunque revisioni statiche e analisi dei test alla stesura dei requisiti. L'app web delle fatture si affida invece a TDD, scenari BDD, controlli di regressione CI/CD automatizzati e test esplorativi mirati in incrementi brevi. Entrambi rispettano le quattro pratiche universali, con frequenza e dettaglio adeguati al contesto.
