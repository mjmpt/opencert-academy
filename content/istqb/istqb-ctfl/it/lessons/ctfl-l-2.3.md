---
id: ctfl-l-2.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.3]
lang: it
title: "Test di manutenzione: eventi, ambito e analisi di impatto"
summary: "Riassumere quando e perché si eseguono test di manutenzione sui sistemi in produzione, distinguere eventi di modifica, migrazione e dismissione e usare l'analisi di impatto per definire in sicurezza l'impegno di regressione."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Testing Throughout the Software Development Lifecycle
      - Waterfall, Agile, DevOps
  - url: https://dora.dev/capabilities/version-control/
    title: "Version Control (DORA)"
    checked: '2026-12-30'
    expect:
      - version control
      - configuration
      - traceability
  - url: https://dora.dev/capabilities/deployment-automation/
    title: "Deployment Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - deployment automation
      - automated
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Migrazione e dismissione del database legacy a MetroTransit
MetroTransit mantiene attivo 24/7 il sistema delle carte tariffarie in 180 stazioni. Nei prossimi sei mesi il team affronta tre eventi operativi diversi: distribuzione di una patch urgente per un certificato TLS scaduto, migrazione del database centrale dei passeggeri da un vecchio cluster locale a un database cloud gestito e dismissione di un portale storico per i rapporti dei chioschi, i cui dati devono restare leggibili per sette anni per gli audit pubblici. Nessuno è un nuovo prodotto, ma saltare test mirati di manutenzione può bloccare i tornelli durante il pendolarismo mattutino.
:::

## Ambito dei test di manutenzione e differenze rispetto allo sviluppo iniziale

Dopo l'avvio in produzione, il lavoro passa dallo sviluppo iniziale alla **manutenzione** dei sistemi attivi: correzione di difetti, adattamento a nuovi ambienti o regolamenti, miglioramenti di prestazioni o manutenibilità e dismissione sicura dei servizi a fine vita. I **test di manutenzione** valutano sia:

1. **Le modifiche stesse**, verificando che patch, aggiornamento, script di migrazione o procedura di dismissione funzionino correttamente.
2. **Le parti invariate che possono subire effetti collaterali**, con test di regressione.

Rispetto a un nuovo prodotto, questi test operano spesso con documentazione legacy incompleta o obsoleta, ambienti non abbastanza rappresentativi del volume dati di produzione, vincoli di disponibilità e clienti che dipendono dal comportamento esistente. Per decidere **quanto** testare occorre bilanciare **rischio della modifica**, **dimensione del sistema esistente** e **ampiezza della modifica**.

## I tre eventi che attivano i test di manutenzione

CTFL v4.0.1 raggruppa gli eventi in tre categorie: **modifiche, migrazioni e dismissioni**.

### 1. Modifiche

Comprendono miglioramenti pianificati per un rilascio, correzioni pianificate, modifiche d'emergenza come hotfix urgenti per interruzioni critiche o vulnerabilità attive e cambiamenti dell'ambiente operativo, per esempio patch di sicurezza del sistema operativo, aggiornamenti di librerie o rotazione di certificati TLS.

L'ambito dipende dall'urgenza. Una nuova funzionalità trimestrale pianificata può seguire analisi, progettazione e cicli di regressione completi. Un hotfix di pagamento alle 2:00 può richiedere prima la riproduzione e conferma della correzione e controlli smoke e di regressione ad alto rischio, seguiti da una convalida più ampia appena possibile.

### 2. Migrazioni

Una migrazione sposta sistema, database o dati **da una piattaforma, ambiente o versione operativa a un'altra**: per esempio, il database passeggeri di MetroTransit da Oracle locale a PostgreSQL cloud, un client desktop su Linux o i tornelli a una nuova versione runtime.

I test verificano entrambi gli ambienti e il passaggio tra loro:

- **Funzionamento operativo del nuovo ambiente**: configurazione, connettività, latenza, controlli di accesso e failover.
- **Software migrato sulla nuova piattaforma**: regressione funzionale e non funzionale.
- **Conversione e integrità dei dati**: conteggi delle righe, checksum, codifiche, fusi orari, arrotondamenti, chiavi esterne e prove di rollback durante la migrazione da archivi legacy.

### 3. Dismissioni

Quando un'applicazione o componente raggiunge la **fine del ciclo di vita**, la dismissione richiede test attenti, non basta spegnere un server. I test verificano:

- **Migrazione o archiviazione dei dati**: i dati storici, come i registri di audit settennali di MetroTransit, vengono trasferiti correttamente e restano recuperabili e leggibili per autorità o revisori.
- **Procedure di ripristino e recupero**: si prova davvero a recuperare i record archiviati, invece di presumere che i backup funzionino.
- **Coesistenza e sicurezza del passaggio**: durante il periodo in cui vecchio e nuovo sistema funzionano insieme, si verifica che processi in background, webhook o flussi di fatturazione non scrivano più sul servizio dismesso e che le integrazioni non restino interrotte.

| Evento | Esempio MetroTransit | Focus principale | Rischio nascosto se omesso |
|---|---|---|---|
| **Modifica** | Certificato TLS o patch urgente, oppure cambio pianificato delle zone tariffarie | Comportamento modificato e regressione dei flussi connessi | L'hotfix interrompe i nuovi tentativi di lettura carta o l'autenticazione API senza segnalarlo |
| **Migrazione** | Spostamento del database passeggeri dal cluster locale al cloud | Operatività della nuova piattaforma, integrità della conversione e regressione | Tariffe decimali troncate, fusi orari alterati o query lente |
| **Dismissione** | Spegnimento del portale legacy dei chioschi | Archiviazione, recupero per audit e passaggio pulito delle dipendenze | Archivi di conformità illeggibili o processi di fatturazione a valle interrotti |

:::exam-lens Classificare rapidamente gli eventi di manutenzione
Abbina l'evento al **verbo** dello scenario:
- *"Applicato una patch, aggiornato, corretto con hotfix, migliorato o aggiornato sistema operativo/libreria"* -> **Modifica**.
- *"Spostato dalla piattaforma A alla piattaforma B o convertito i dati in un nuovo sistema"* -> **Migrazione**.
- *"Dismesso, ritirato, spento o archiviato un prodotto a fine vita"* -> **Dismissione**.
:::

## Analisi di impatto: decidere che cosa testare

Le modifiche di manutenzione toccano sistemi attivi con anni di dipendenze accumulate. Ripetere tutti i test da zero raramente è pratico, ma controllare solo le righe modificate non trova i problemi nei componenti chiamanti. L'**analisi di impatto** valuta quali parti di software, dati, test e sistemi connessi potrebbero essere interessate, prima di fissare ambito e calendario.

Risponde a quattro domande:

1. **Quali componenti, API, database e sistemi esterni dipendono dall'artefatto modificato?** Grafi delle dipendenze, cronologia del controllo versione e collegamenti di tracciabilità bidirezionale mostrano l'impatto diretto e indiretto.
2. **Quali casi di test e dati restano validi, vanno aggiornati o possono essere ritirati?**
3. **Quali nuovi test servono per il comportamento modificato o lo script di migrazione?**
4. **Quanto deve essere ampia la suite di regressione per mantenere accettabile il rischio residuo?**

### Perché l'analisi può essere difficile

Nei sistemi datati anche team esperti incontrano ostacoli classici:

- Specifiche e documentazione mancanti, obsolete o imprecise, con conoscenze informali perse quando gli autori originali lasciano il team.
- Tracciabilità debole o assente fra requisiti, moduli, schemi del database e casi di test.
- Casi di test non mantenuti o poco documentati, di cui nessuno si fida o conosce il funzionamento.
- Scarsa conoscenza del dominio o supporto degli strumenti, senza mappa delle dipendenze, test automatici dei contratti o con accoppiamento disordinato.
- Poca attenzione alla manutenibilità nel progetto originale, per cui anche piccole modifiche si propagano in modo imprevedibile.

:::predict MetroTransit dismetterà il portale storico dei chioschi il prossimo mese. Un responsabile sostiene: "Non servono test perché stiamo eliminando software e non aggiungendo funzionalità". Come risponderesti applicando i principi CTFL?
**La dismissione è un evento esplicito di test di manutenzione.** Anche spegnendo un'app, bisogna verificare l'accuratezza di archiviazione e migrazione, il recupero e la lettura dei dati per i sette anni di audit e la chiusura corretta dei processi a valle o lo spostamento delle integrazioni al servizio sostitutivo.
:::

:::warning Anche gli hotfix urgenti richiedono analisi di impatto
Durante un'interruzione critica gli ingegneri sentono pressione per distribuire subito una patch di una riga. Anche un **controllo d'impatto di cinque minuti**, verificando chiamanti diretti, migrazioni del database e test smoke e di conferma critici, riduce molto il rischio di trasformare un guasto in un incidente a cascata più grave.
:::

## Lista di controllo per ogni modifica di manutenzione

Prima di una finestra di modifica, migrazione o dismissione, MetroTransit usa un controllo di prontezza conciso:

- **Identificare l'evento** (modifica, migrazione o dismissione) e l'urgenza, pianificata o d'emergenza.
- **Eseguire l'analisi di impatto** con differenze del controllo versione, collegamenti di tracciabilità e mappe delle dipendenze per definire aree modificate e obiettivi di regressione.
- **Aggiornare il testware**: dati obsoleti, asserzioni interessate, nuovi controlli di migrazione e prove di recupero degli archivi.
- **Provare il rollback e verificare l'osservabilità** tramite pipeline di distribuzione automatizzate, così da annullare in sicurezza regressioni inattese.
- **Documentare il rischio residuo** quando i limiti di tempo impongono una regressione d'emergenza ridotta e pianificare controlli successivi alla stabilizzazione.

Trattando modifiche, migrazioni e dismissioni con la stessa disciplina strutturata delle nuove funzionalità, basata sull'analisi di impatto e su una tracciabilità affidabile, i team tutelano la disponibilità senza paralizzare le operation.
