---
id: ctfl-l-6.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-6.1]
lang: it
title: "Categorie di strumenti di test e come supportano il testing"
summary: "Mappa le attività di test lungo l’SDLC alle categorie fondamentali di strumenti di test, dalla gestione dei test e dall’analisi statica all’esecuzione, ai test non funzionali, alle pipeline DevOps, alla collaborazione e alla standardizzazione del deployment."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Test Tools"]
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect: ["static analysis", "source code", "false positive"]
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "DORA Capability: Continuous Integration"
    checked: '2026-12-30'
    expect: ["continuous integration", "automated", "trunk"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scegliere gli strumenti per una piattaforma di commercio cloud in crescita
Un’azienda di e-commerce passa da un piccolo team a sei squadre che distribuiscono ogni settimana API, app mobili e microservizi di magazzino. Finora i tester registravano i casi in un foglio di calcolo condiviso, eseguivano controlli di carico manuali da un solo portatile e incollavano schermate nella chat quando le build si interrompevano. La direzione vuole investire in strumenti di test senza acquistare piattaforme ridondanti. Capire quale **categoria di strumenti di test** supporta ciascuna attività evita di comprare un costoso strumento di esecuzione UI quando il collo di bottiglia è l’analisi statica assente, l’instabilità degli ambienti o i requisiti non tracciati.
:::

## Associare le categorie di strumenti alle attività di test

Uno **strumento di test** è qualsiasi utility software che aiuta a pianificare, progettare, eseguire, monitorare, comunicare o scalare il testing (FL-6.1.1, K2). La definizione di CTFL v4.0 è ampia: anche un **foglio di calcolo** è uno strumento di test se organizza valori limite, matrici di copertura o sessioni di test esplorativo.

Raggruppa gli strumenti secondo il **problema di testing che risolvono**, senza memorizzare i nomi dei prodotti, che cambiano e non sono richiesti come risposte nel CTFL v4.0:

| Categoria di strumenti | Attività di test supportate principalmente | Funzionalità pratiche ed esempi |
|---|---|---|
| **Strumenti di gestione dei test** | Pianificazione, monitoraggio, controllo, tracciamento dei difetti, configurazione e tracciabilità | Gestiscono elementi SDLC, requisiti, casi di test, stato di esecuzione, report dei difetti, baseline e collegamenti di tracciabilità tra requisiti e test, per esempio plugin Jira, TestRail, Zephyr e suite ALM. |
| **Strumenti di test statico** | Revisioni statiche e analisi statica senza eseguire il software | Supportano checklist di revisione, flussi di commenti, linter, applicazione degli standard di codifica, verificatori di stile e scanner di sicurezza SAST che analizzano il codice sorgente per individuare problemi. Gli strumenti di analisi statica possono produrre falsi positivi che richiedono valutazione umana. |
| **Strumenti di progettazione e implementazione dei test** | Creazione di casi di test, dati di test e procedure di test | Generano casi di test da modelli o tabelle decisionali, ricavano input pairwise o combinatori, sintetizzano dati di test realistici e anonimizzati oppure assemblano harness e stub di test automatizzati. |
| **Strumenti di esecuzione e copertura dei test** | Esecuzione di test automatizzati e misurazione della copertura | Eseguono automaticamente script di test unitari, API o UI, come pytest, JUnit, Playwright e Cypress, e strumentano il codice per misurare la copertura di istruzioni, rami o condizioni, come coverage.py e JaCoCo. |
| **Strumenti per test non funzionali** | Valutazione di attributi di qualità difficili o impossibili da testare manualmente | Generano migliaia di utenti virtuali per prove di carico e stress, profilano perdite di memoria e latenza, verificano regole di accessibilità oppure eseguono scanner dinamici di sicurezza e vulnerabilità (DAST) su endpoint attivi. |
| **Strumenti DevOps** | Orchestrazione della pipeline di delivery, gestione dei flussi di lavoro, build automatizzate e CI/CD | Avviano build con i commit su trunk, eseguono suite di test automatizzati a livelli su ogni pull request, pubblicano report JUnit, applicano quality gate e automatizzano la promozione e il deployment degli artefatti. |
| **Strumenti di collaborazione** | Comunicazione tra ruoli e visibilità condivisa | Facilitano chat in tempo reale, sessioni video di mob testing, wiki condivise per piani di test aggiornati, lavagne interattive per workshop sui rischi e thread di revisione asincroni nelle pull request. |
| **Strumenti di scalabilità e standardizzazione del deployment** | Ambienti di test riproducibili ed elastici | Predispongono rapidamente ambienti di test coerenti e isolati mediante macchine virtuali, container (Docker), orchestrazione (Kubernetes) o template di infrastruttura come codice. |
| **Altri strumenti di supporto** | Supporto occasionale quando è utile nel contesto | Fogli di calcolo per tabelle decisionali e checklist, formattatori JSON/XML, client API, editor di query SQL o registratori dello schermo per raccogliere prove delle sessioni esplorative. |

Nessuna categoria **sostituisce le altre**. Un team può acquistare uno strumento di esecuzione dei test UI di alto livello e continuare a rilasciare problemi difficili da gestire se non dispone di analisi statica per intercettare bug prima della compilazione, di strumenti non funzionali per verificare i picchi di traffico del Black Friday o di container per ripristinare in modo affidabile i database di staging tra un’esecuzione e l’altra.

## Distinguere le categorie principali

Gli scenari d’esame spesso confondono i confini tra queste categorie:

### Strumenti di gestione dei test e strumenti DevOps
Gli **strumenti di gestione dei test** si concentrano sugli *artefatti e sulla governance dei test*: collegano i requisiti ai casi di test, pianificano le esecuzioni manuali o automatizzate, tracciano il ciclo di vita dei difetti, gestiscono le baseline e producono report di avanzamento e completamento. Gli **strumenti DevOps** si concentrano sul *flusso automatizzato di delivery*: pipeline di build dal sorgente all’artefatto, trigger dei flussi di lavoro, gate di esecuzione CI/CD e cicli di feedback dell’integrazione continua. Nelle organizzazioni mature si integrano: la pipeline DevOps esegue suite a ogni commit e invia gli esiti allo strumento di gestione, aggiornandone i dashboard.

### Strumenti di test statico e strumenti di esecuzione dinamica
Gli **strumenti di test statico** esaminano i prodotti di lavoro *senza eseguire* il programma in prova. Linter, compilatori, scanner di sicurezza applicativa statica (SAST) e piattaforme di commento delle revisioni rilevano violazioni sintattiche, variabili inutilizzate, chiamate API non sicure e gestione degli errori mancante direttamente nel codice sorgente o nelle specifiche. L’analisi statica può produrre **falsi positivi**, cioè segnalare come sospetto codice sicuro, quindi gli sviluppatori devono valutare criticamente i risultati.

Gli **strumenti di esecuzione e copertura dei test**, invece, appartengono al **testing dinamico**: eseguono il software con input concreti, confrontano i risultati effettivi con gli oracoli attesi e registrano quali istruzioni o rami sono stati eseguiti durante la prova.

### Perché servono strumenti per i test non funzionali
Alcuni test richiedono strumenti per essere eseguiti con precisione. Immagina di verificare che l’API di checkout dell’e-commerce resti sotto i 400 millisecondi al p95 mentre 8,000 acquirenti simultanei applicano codici coupon, oppure di sondare 1,500 endpoint con payload SQL injection malformati. Gli **strumenti per test non funzionali** automatizzano la generazione del carico, la raccolta della telemetria, la scansione dinamica delle vulnerabilità, l’iniezione di failover e la profilazione delle risorse, attività che non si possono riprodurre con semplici clic manuali.

:::predict Un team usa un generatore di script che legge una specifica OpenAPI e crea automaticamente 120 varianti di payload JSON, compresi record validi, di bordo e con campi mancanti. Poi passa quei payload a un runner CI separato che li esegue in staging e riporta la copertura dei rami. Quali due categorie distinte di strumenti collaborano?
Il generatore di payload è uno **strumento di progettazione e implementazione dei test**, perché crea casi e dati di test. Il runner CI e il report di copertura combinano **strumenti di esecuzione e copertura dei test**, che eseguono i controlli e misurano la copertura, all’interno di uno **strumento DevOps**, la pipeline CI che orchestra l’esecuzione.
:::

## Associare le categorie allo scenario di commercio cloud

La tabella mostra dove investire per risolvere i problemi delle squadre:

- **Problema 1: il caos dei fogli di calcolo interrompe i collegamenti tra requisiti e bug.** Introduci uno **strumento di gestione dei test**, o un sistema integrato di gestione delle issue, che colleghi user story, casi di test, esecuzioni e report dei difetti con tracciabilità completa.
- **Problema 2: bug di sicurezza e incoerenze di formattazione vengono rilevati solo dopo il merge.** Aggiungi **strumenti di test statico**, come linter e controlli SAST, direttamente alle revisioni delle pull request.
- **Problema 3: le verifiche di regressione manuali sono lente prima di ogni rilascio di microservizi.** Aggiungi **strumenti di progettazione dei test** per generare dati sintetici di ordini e carrelli, insieme a **strumenti di esecuzione e copertura dei test** collegati alle **pipeline CI/CD DevOps**.
- **Problema 4: il checkout si blocca durante le vendite lampo.** Adotta **strumenti per test non funzionali** per prove ripetibili di carico, stress e latenza.
- **Problema 5: gli ambienti differiscono tra le sei squadre e si sente dire «sul mio portatile funziona».** Standardizza ambienti di test effimeri usando **strumenti di containerizzazione e virtualizzazione**.
- **Problema 6: i tester distribuiti su tre fusi orari non hanno il contesto dei test instabili.** Combina **strumenti di collaborazione**, come wiki strutturate, avvisi in chat e clip di riproduzione registrate, con dashboard di pipeline trasparenti.

:::warning Uno strumento amplifica il processo di test esistente
Gli strumenti non risolvono requisiti poco chiari, progettazione debole dei test o triage dei difetti indisciplinato. Se un team esegue manualmente controlli progettati male e difficili da mantenere, automatizzarli in uno strumento CI produce più rapidamente rumore confuso. Prima correggi l’approccio al testing, poi scegli strumenti mirati ai colli di bottiglia specifici.
:::

:::exam-lens Come CTFL v4.0 verifica la sezione 6.1.1
Aspettati brevi domande K2 basate su scenari: dovrai **associare una capacità o attività alla categoria di strumenti corretta**. Fai attenzione soprattutto a queste distinzioni:
- Creare dati sintetici di test o generare casi da modelli significa **progettazione e implementazione dei test**, *non* esecuzione dei test.
- Misurare quali righe o rami sono stati eseguiti significa **esecuzione e copertura dei test**.
- Carico, stress, affidabilità o scansione di sicurezza DAST significano **test non funzionali**.
- Supportare revisioni del codice o trovare difetti nel sorgente senza eseguirlo significa **test statico**.
- Container e VM che stabilizzano gli ambienti di test significano **scalabilità e standardizzazione del deployment**.
- Anche un semplice **foglio di calcolo** è uno strumento di test quando viene usato per supportare il testing.
:::
