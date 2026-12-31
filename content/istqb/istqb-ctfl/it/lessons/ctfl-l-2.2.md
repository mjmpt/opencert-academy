---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: it
title: "Livelli e tipi di test, test di conferma e di regressione"
summary: "Distinguere i cinque livelli di test CTFL v4.0.1, classificare i quattro tipi principali ai diversi livelli e separare i test di conferma dai test di regressione nei flussi reali di CI e rilascio."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect: [unit test, integration test, system test, regression, hermetic]
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [black box testing, functional]
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [white box testing, internal]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Interruzione durante le feste a PeakGear Commerce
PeakGear Commerce aggiorna il microservizio che riserva le scorte prima dei saldi invernali. Tutti i test unitari degli sviluppatori passano, ma durante un test di carico il negozio perde il 12% degli ordini quando comunica con l'API ERP esterna del magazzino. I responsabili chiedono perché "i test sono passati" se il contratto API esterno non è corretto, se i test delle prestazioni appartengano ai test unitari o di sistema e perché il team ripeta i vecchi controlli di checkout dopo aver cambiato una sola riga del codice di prenotazione. Distinguere **livelli di test**, **tipi di test**, **test di conferma** e **test di regressione** chiarisce la situazione.
:::

## I cinque livelli di test CTFL v4.0.1

I **livelli di test** sono gruppi di attività di test organizzati e gestiti insieme. Ciascun livello ha caratteristiche distinte per evitare lacune o sovrapposizioni inutili: **oggetto di test, obiettivi, base di test, difetti o guasti tipici e approccio o responsabilità**. I livelli spesso **si sovrappongono nel tempo**: per esempio, nei sprint Agile si possono eseguire contemporaneamente test dei componenti e pianificazione dei test di accettazione.

CTFL v4.0.1 definisce **cinque livelli distinti**, separando esplicitamente l'integrazione in test di integrazione dei componenti e test di integrazione del sistema:

| Livello | Oggetto | Focus e obiettivo | Base tipica | Responsabile tipico |
|---|---|---|---|---|
| **1. Test dei componenti** *(test unitari)* | Moduli, classi e funzioni singoli isolati | Verificare logica interna, calcoli e gestione degli errori; trovare presto i difetti | Progetto dettagliato, codice, specifiche dei componenti e modelli dei dati | Sviluppatori, di solito con framework e harness unitari |
| **2. Test di integrazione dei componenti** *(integrazione unitaria)* | Interfacce e interazioni tra componenti interni | Individuare incompatibilità, errori di formato e problemi d'ordine delle chiamate con strategie top-down, bottom-up o big-bang | Progetto software o di sistema, diagrammi di sequenza, contratti API interni | Sviluppatori, spesso con mock e stub dei componenti vicini |
| **3. Test di sistema** | Sistema o prodotto completo e integrato | Convalidare comportamento end-to-end, flussi funzionali e qualità non funzionali in un ambiente rappresentativo | Specifiche di sistema, storie utente, analisi dei rischi e documenti architetturali | Team di test indipendente o QA integrato, con simulazioni dei sottosistemi esterni se necessario |
| **4. Test di integrazione del sistema** | Interfacce tra il sistema in prova e sistemi o servizi **esterni** | Verificare scambio reale dei dati, autenticazione, tentativi e timeout con ERP di terze parti, gateway di pagamento o API dei partner | Specifiche delle interfacce, schemi OpenAPI o messaggi, SLA e protocolli di rete | Team di test o specialisti d'integrazione in un ambiente simile alla produzione |
| **5. Test di accettazione** | Sistema completo visto dal punto di vista utente, aziendale e operativo | Convalidare la prontezza alla distribuzione e dare fiducia agli stakeholder sul soddisfacimento delle esigenze | Processi aziendali, bisogni utente, contratti, regolamenti e procedure operative | Utenti destinatari, responsabili di prodotto, operation, clienti e autorità |

### Forme di test di accettazione

CTFL v4.0.1 evidenzia sei forme comuni, secondo chi convalida la prontezza:

- **Test di accettazione utente (UAT)**: utenti aziendali reali o rappresentativi verificano che i flussi quotidiani rispondano alle necessità operative.
- **Test di accettazione operativa (OAT)**: i team operation/SRE controllano backup, disaster recovery, failover, avvisi di monitoraggio, processi di manutenzione e applicazione delle patch di sicurezza.
- **Test di accettazione contrattuale**: conferma che i risultati soddisfino i criteri di accettazione espliciti del contratto tra fornitore e cliente.
- **Test di accettazione normativo**: dimostra la conformità a norme di legge, settore o sicurezza, per esempio HIPAA, PCI DSS o regole aeronautiche.
- **Test alpha**: condotto da utenti potenziali o esistenti, oppure da un gruppo indipendente, presso l'organizzazione dello sviluppatore prima del rilascio esteso.
- **Test beta**: condotto da clienti o utenti esterni presso le **loro sedi** in condizioni reali.

:::exam-lens Integrazione dei componenti e del sistema
Osserva il **confine** descritto nel testo. Verificare le chiamate tra due classi interne di PeakGear (`OrderService` -> `DiscountCalculator`) è test di integrazione dei componenti. Verificare le chiamate tra la piattaforma di e-commerce finita e un ERP esterno del magazzino o un gestore dei pagamenti è test di integrazione del sistema.
:::

## I quattro tipi principali e la loro applicazione ai livelli

I **livelli di test** indicano *dove e su quale ambito* si testa; i **tipi di test** raggruppano le attività che mirano a specifiche **caratteristiche di qualità**. La maggior parte dei tipi si può applicare a **ogni livello**, anche se alcuni sono particolarmente efficaci a livelli specifici, come l'usabilità a livello di sistema o di accettazione.

CTFL v4.0.1 comprende quattro tipi principali:

1. **Test funzionale**: valuta *che cosa* deve fare il software. Gli obiettivi centrali sono completezza, correttezza e appropriatezza funzionale. Per esempio, verificare che PeakGear calcoli correttamente l'imposta sulle vendite nei diversi stati e blocchi quantità negative.
2. **Test non funzionale**: valuta *quanto bene* il software opera in condizioni realistiche, non soltanto se una funzione esiste. Esempi: efficienza prestazionale, affidabilità, sicurezza, usabilità, compatibilità, manutenibilità e portabilità, spesso collegate alle caratteristiche ISO/IEC 25010. Verificare che il negozio PeakGear regga 5.000 utenti simultanei durante le feste è un test non funzionale.
3. **Test black-box**: test basato sulle specifiche, derivato da documentazione **esterna** (requisiti, storie utente, specifiche API e flussi utente) **senza ispezionare la struttura interna o il codice sorgente**. Un rifacimento interno non cambia le aspettative black-box se il contratto esterno resta invariato.
4. **Test white-box**: test basato sulla struttura, derivato da dettagli **interni** quali rami del codice, grafi di flusso di controllo, schemi di database o architettura. Misurare se i test unitari coprono tutti i rami `if/else` di `DiscountCalculator` è un test white-box.

### Combinare livelli e tipi in una matrice

Livelli e tipi non si escludono a vicenda. Formano una griglia:

| Livello | Esempio funzionale | Esempio non funzionale | Esempio black-box | Esempio white-box |
|---|---|---|---|---|
| **Componente** | Il calcolatore fiscale restituisce l'8% per un codice postale di prova | Microbenchmark verifica che il ciclo duri meno di 1 ms | Valori limite ricavati dalla documentazione della funzione | Copertura del 100% dei rami della logica fiscale |
| **Sistema** | Un cliente completa il checkout con una carta salvata | Il test di carico mantiene 5.000 RPS sotto 300 ms al p95 | Scenario end-to-end di checkout ricavato da una storia utente | I log confermano che è stato attivato il percorso del circuit breaker di retry |
| **Accettazione** | Il responsabile del magazzino approva un flusso di reso in blocco | L'audit dello screen reader supera WCAG | Checklist del flusso aziendale eseguita da utenti UAT | Raro; di solito il livello si concentra sul valore esterno |

:::predict Uno sviluppatore ispeziona i blocchi `catch` di una funzione interna di retry dei pagamenti e scrive test che attivano ogni ramo di gestione errori per mantenere la latenza sotto i 50 ms in caso di timeout. Quali livello e tipi di test si applicano?
**Test dei componenti**, perché si tratta di una singola funzione isolata. Combina **test white-box**, derivato dalla struttura interna dei rami `catch`, e **test non funzionale** sulla latenza; verifica anche il comportamento funzionale di gestione degli errori.
:::

## Test di conferma e test di regressione

Ogni modifica al codice, sia per correggere un difetto sia per aggiungere una funzione, richiede due controlli distinti per proteggere la qualità del rilascio:

| Aspetto | Test di conferma *(ripetizione del test)* | Test di regressione |
|---|---|---|
| **Scopo** | Confermare che il **difetto originale sia stato corretto** | Verificare che la modifica **non abbia danneggiato parti invariate** del software o dei sistemi connessi |
| **Test eseguiti** | I test esatti che prima **fallivano**, più eventuali nuovi test che riproducono il bug | Test che prima **passavano**, relativi alle aree interessate, dipendenze condivise e flussi critici |
| **Ambito** | Limitato e mirato al difetto risolto | Più ampio: componente modificato, moduli vicini e talvolta sistemi esterni connessi |
| **Utilità dell'automazione** | Utile se il bug si riproduce con uno script automatico, anche se la verifica può essere manuale una volta | **Ottimo candidato all'automazione**: le suite si eseguono ripetutamente e crescono tra i rilasci |
| **Ruolo dell'analisi di impatto** | In genere non serve, perché il difetto interessato è noto | Essenziale per scegliere il sottoinsieme corretto se l'intera suite è troppo lenta a ogni commit |

A PeakGear Commerce, correggere gli ordini di prenotazione persi nell'ERP richiede entrambi:

1. **Test di conferma**: ripetere lo scenario esatto di timeout ERP che perdeva il 12% degli ordini e verificare che non ne scompaia nessuno.
2. **Test di regressione**: eseguire la suite più ampia di carrelli, promozioni combinate, acquisizione dei pagamenti, ricevute email e rifornimento scorte, per assicurarsi che la correzione dei retry non generi prenotazioni duplicate o rallenti il checkout.

:::warning Tieni presente il principio 5 quando la suite cresce
Le suite di regressione si ampliano a ogni rilascio, perciò eseguire manualmente ogni test diventa presto insostenibile. Automatizza in CI/CD i test di regressione stabili e di alto valore, soprattutto in DevOps, e usa analisi di impatto e priorità basate sul rischio per concentrare i test più approfonditi dove le modifiche hanno conseguenze reali.
:::

:::exam-lens Attenzione al termine "ripetere il test"
CTFL usa **test di conferma** per verificare strettamente che la correzione di un difetto noto abbia funzionato. Controllare se *altre funzionalità continuano a funzionare* dopo la correzione è sempre **test di regressione**. Se una domanda descrive la ripetizione di una suite dopo una patch dell'ambiente o del sistema operativo per verificare effetti collaterali, si tratta di **test di regressione**, parte dei test di manutenzione.
:::

## Allineare livelli, tipi e controlli delle modifiche

Una terminologia chiara risolve la confusione di PeakGear: i test unitari verificano rapidamente la logica isolata con precisione white-box; i test di integrazione del sistema proteggono esplicitamente il contratto con l'ERP esterno; i test non funzionali di carico misurano la capacità durante le feste; i test di accettazione confermano la prontezza operativa reale; e le pipeline CI eseguono automaticamente suite di conferma e regressione a ogni patch.
