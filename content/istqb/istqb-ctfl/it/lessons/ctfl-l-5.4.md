---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: it
title: "Gestione della configurazione per il testware e flussi di gestione dei difetti"
summary: "Usa baseline di gestione della configurazione, controllo delle versioni e tracciabilità per mantenere coerente il testware; scrivi report dei difetti completi e riproducibili, gestiti attraverso un flusso di triage chiaro."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "NIST CSRC Glossary: Configuration Management"
    checked: '2026-12-30'
    expect: ["configuration management", "control"]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "NIST CSRC Glossary: Traceability"
    checked: '2026-12-30'
    expect: ["traceability", "requirements"]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: About Version Control"
    checked: '2026-12-30'
    expect: ["version control", "revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Guasto fantasma sul portale dei risultati di laboratorio di un ospedale
Una tester di integrazione esegue un pacchetto di regressione sulla build `v4.2.1-rc3` e vede che nei referti PDF di laboratorio manca la colonna degli intervalli di riferimento. Apre in fretta un ticket con scritto "PDF broken, high priority", senza ID della build, versione del browser, ID di un ordine di esempio o passaggi per riprodurre il problema. Lo sviluppatore assegnato scarica il ramo `main` più recente (`v4.2.2-dev`), visualizza il PDF di un altro paziente, vede che la colonna è presente e contrassegna il ticket come "Cannot Reproduce". Due giorni dopo, l'ospedale rifiuta la release candidate perché i medici segnalano la colonna mancante su dati simili a quelli di produzione. Nello stesso incidente sono fallite sia la **gestione della configurazione** sia la **gestione dei difetti**.
:::

## Come la gestione della configurazione supporta i test

La **gestione della configurazione (CM)** fornisce la disciplina necessaria per identificare, controllare e tracciare i prodotti di lavoro durante sviluppo e test (FL-5.4.1, K2). Nel testing, questi prodotti controllati si chiamano **configuration item** e includono piani e strategie di test, condizioni, casi, script, insiemi di dati, risultati, log e report di test, oltre ai componenti software sotto test, spesso chiamati **test item**.

Anche risorse complesse come un intero ambiente di test di staging vengono tracciate come configuration item compositi: la CM registra ogni componente dell'ambiente (versione del motore di database, digest dell'immagine container, livello di patch del sistema operativo, impostazioni dei feature flag, versione del servizio simulato), le sue versioni esatte e le relazioni con gli altri componenti.

Quando un configuration item viene revisionato e approvato formalmente per il testing, diventa una **baseline**. Da quel momento ogni modifica deve seguire un processo controllato, non avvenire silenziosamente e in modo estemporaneo. Registrando ogni passaggio da una baseline alla successiva, la CM consente al team di **tornare a una baseline precedente** quando serve riprodurre un vecchio risultato di test, confermare una regressione o superare un audit normativo esterno.

Per supportare efficacemente i test, la CM offre tre garanzie:

- **Identificazione univoca e controllo delle versioni:** ogni configuration item (compreso ogni test item nel software sotto test) riceve un ID univoco e un numero di versione; ogni modifica viene tracciata sotto controllo delle versioni.
- **Tracciamento delle modifiche e mappatura delle relazioni:** la CM registra quali versioni sono cambiate, perché, da chi e come si collegano gli artefatti. Per esempio, il requisito `REQ-214` è associato al caso `TC-089`, eseguito sul servizio `pdf-renderer:4.2.1-rc3` con il fixture `lab-panel-v2.json`. Questo garantisce **tracciabilità** continua lungo tutto il processo di test.
- **Riferimenti non ambigui nel testware:** casi di test, log e report dei difetti indicano versioni e ID esatti, non etichette vaghe come "ultimo staging" o "il foglio che John ha inviato la settimana scorsa".

Nelle pipeline DevOps moderne, la CM automatizzata si integra direttamente con integrazione continua, delivery continua e distribuzione continua: i commit Git versionano il codice dell'applicazione insieme agli script automatizzati, i registri dei container fissano digest immutabili delle immagini e i modelli di infrastruttura come codice ricreano su richiesta ambienti di test temporanei identici.

:::predict Una tester aggiorna uno script di regressione automatizzato per adattarlo a un pulsante di checkout ridisegnato in un feature branch, ma esegue il nuovo script su un vecchio release branch che usa ancora il layout precedente. Tutti i test falliscono. Quale garanzia della CM è venuta meno?
**Allineamento delle versioni e riferimenti non ambigui tra configuration item.** Script di test e test item (ramo della release dell'applicazione) devono essere versionati insieme oppure fissati a baseline corrispondenti, affinché il testware corretto venga eseguito sulla build software corrispondente.
:::

## Flusso di gestione dei difetti dalla scoperta alla chiusura

Poiché individuare difetti è un obiettivo centrale del testing, i team hanno bisogno di un **processo di gestione dei difetti** condiviso da tutti gli stakeholder (FL-5.5.1, K3). Una precisazione importante nella terminologia CTFL: quando un tester registra per la prima volta un'osservazione inattesa, si tratta tecnicamente di un'**anomalia** (ISO/IEC/IEEE 29119-3 chiama i report dei difetti *incident report*). Durante triage e indagine, l'anomalia può rivelarsi un vero difetto del codice oppure un falso positivo causato da dati di test errati, un problema dell'ambiente, un fraintendimento dell'utente o una richiesta di modifica non approvata.

Le anomalie possono essere segnalate in qualsiasi fase del ciclo di vita. Idealmente, i team gestiscono con un flusso simile anche i risultati del **testing statico**, come avvisi dell'analisi statica o difetti rilevati durante una revisione, così nulla sfugge al controllo.

Come minimo, un processo di gestione dei difetti definisce:

1. **Regole di classificazione** (gravità, priorità, componente interessato, categoria della causa principale).
2. **Un flusso del ciclo di vita** che accompagna ogni report dalla scoperta alla chiusura:
   - **Registrazione (New/Open):** registrare l'anomalia con dettagli e prove sufficienti a riprodurla.
   - **Analisi e classificazione:** riprodurre il comportamento, eliminare duplicati e falsi positivi, assegnare gravità e priorità e collegare requisiti o rischi interessati.
   - **Decisione sulla risposta:** scegliere se correggere subito, rinviare a una release futura, segnare come duplicato, rifiutare (non è un difetto o funziona come previsto) oppure trasformare in una richiesta di modifica.
   - **Correzione e testing confermativo:** lo sviluppatore risolve il difetto; il tester esegue il testing confermativo (nuovo test) sulla build corretta e controlli di regressione nelle aree coinvolte.
   - **Chiusura (o riapertura):** chiudere se il testing confermativo ha esito positivo; riaprire con nuove prove se il problema persiste.

I report dei difetti ben gestiti servono a **tre obiettivi distinti**:

- Fornire a sviluppatori e ingegneri prove precise sufficienti per diagnosticare e risolvere rapidamente il problema.
- Fornire dati oggettivi per monitorare la qualità del prodotto di lavoro (conteggio dei difetti aperti, tendenze di gravità, densità dei difetti).
- Evidenziare schemi che guidano il **miglioramento dei processi** di sviluppo e test, per esempio configurazioni errate ripetute che indicano una mancanza di automazione CM o requisiti ambigui.

## Struttura di un report dei difetti completo

Confrontare un ticket vago con un report di difetto di testing dinamico completo secondo CTFL v4.0 mostra come la completezza riduca drasticamente il tempo di triage:

| Campo del report | Scopo | Esempio del portale di laboratorio |
|---|---|---|
| **Identificatore univoco** | Tracciare il report senza ambiguità tra strumenti, commit e note di release (spesso generato automaticamente) | `DEF-4812` |
| **Titolo (riepilogo)** | Descrizione concisa in una riga che unisce componente, condizione e guasto | `PDF lab report omits reference-range column for chemistry panels with >12 analytes` |
| **Data, organizzazione, autore e ruolo** | Stabilire responsabilità e tracciabilità per gli audit (spesso compilati automaticamente) | `2026-12-28`, Clinical IT QA, Maya Chen (Integration Tester) |
| **Oggetto di test e ambiente** | Versione/build esatta e sistema operativo, browser, database, flag di configurazione e hardware | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 su Windows 11, cluster di staging `eu-west-2` |
| **Contesto del difetto** | Caso, attività, fase SDLC, tecnica, checklist o dati sintetici usati | Test di integrazione di sistema, `TC-PDF-014` (BVA >12 righe), fixture sintetico `chem-panel-15.json` |
| **Descrizione e prove di riproduzione** | Passaggi numerati più log, dump DB, schermate o registrazioni allegate | 1. Accedi come `clinician_qa` 2. Apri l'ordine `ORD-9021` 3. Seleziona Export PDF. Allegati: `def4812-missing-col.png`, `renderer-err.log` |
| **Risultati attesi ed effettivi** | Spiegare senza supposizioni perché l'osservazione costituisce un errore | **Atteso:** la colonna degli intervalli appare a pagina 1 e prosegue ordinatamente a pagina 2. **Effettivo:** intestazione e valori della colonna spariscono quando le righe superano 12. |
| **Gravità (impatto)** | Entità dell'impatto negativo su stakeholder, operazioni o requisiti | `High` (i medici potrebbero interpretare male risultati di laboratorio fuori intervallo senza consultazione manuale) |
| **Priorità (urgenza della correzione)** | Urgenza aziendale e di calendario della risoluzione | `Urgent / P1` (blocca la prossima release candidate ospedaliera) |
| **Stato** | Fase corrente nel flusso del ciclo di vita | `Open` (in seguito `Waiting to be fixed`, `Awaiting confirmation testing`, `Re-opened`, `Closed`, `Deferred`, `Duplicate` o `Rejected`) |
| **Riferimenti** | Collegamenti a casi, requisiti, rischi o difetti correlati | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning Non confondere gravità e priorità
La **gravità** misura l'**impatto** tecnico o sugli stakeholder; la **priorità** misura quanto **presto** il team deve correggere il difetto. Un errore ortografico nel piccolo piè di pagina di un pannello amministrativo interno ha **gravità e priorità basse**. Un refuso nel nome dell'azienda sulla schermata iniziale di una release normativa può avere **bassa gravità tecnica ma alta priorità aziendale**. Al contrario, un arresto che si verifica soltanto in uno script di migrazione deprecato usato da un solo cliente può avere **gravità alta ma priorità bassa**.
:::

## Scenario interattivo: completezza del report e triage dei difetti

Segui l'incidente del portale dei risultati di laboratorio e decidi come far avanzare il report senza perdere tempo né nascondere un difetto che blocca la release.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Completezza del report e flusso di triage dei difetti",
  "prompt": "Una tester ha inviato un ticket di due parole ('PDF broken, high priority') e uno sviluppatore su un ramo più recente ha risposto 'Cannot Reproduce'. Guida correttamente il triage.",
  "trademark": "ISTQB è un marchio registrato dell'International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata a ISTQB né da essa approvata.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "Come responsabile del triage davanti al ticket incompleto, qual è la migliore azione immediata?",
      "choices": [
        {
          "label": "Chiudere subito il ticket come Rejected per non peggiorare la metrica dei bug aperti",
          "verdict": "avoid",
          "outcome": "Possibile difetto clinico grave ignorato senza indagine",
          "explain": "Chiudere un'anomalia non indagata solo per rendere migliori le metriche nasconde un rischio reale. Se manca un campo, servono più prove, non un rifiuto prematuro."
        },
        {
          "label": "Richiedere i campi CM e di riproduzione mancanti: ID esatti della build e dell'ambiente, fixture dei dati, passaggi numerati, risultati attesi ed effettivi, log o schermate",
          "next": "retest",
          "verdict": "best",
          "outcome": "Prove riproducibili raccolte sulla baseline esatta",
          "explain": "Un buon triage mantiene visibile l'anomalia mentre raccoglie riferimenti di versione inequivocabili (`pdf-renderer:4.2.1-rc3`), dati di test (`chem-panel-15.json`), comportamento atteso ed effettivo e log, così gli sviluppatori possono riprodurre lo stesso identico problema."
        },
        {
          "label": "Assegnare il ticket contemporaneamente a tutti gli sviluppatori backend e portarne la priorità a P0 senza riprodurlo",
          "verdict": "avoid",
          "outcome": "Più team sovraccaricati senza dettagli utilizzabili",
          "explain": "Alzare la priorità senza ID della build, passaggi o log spreca tempo di sviluppo: i team non possono nemmeno verificare se condividono la baseline in errore."
        }
      ]
    },
    "retest": {
      "prompt": "Gli sviluppatori hanno selezionato la baseline `pdf-renderer:4.2.1-rc3`, riprodotto il bug con `chem-panel-15.json` e integrato una correzione in `4.2.1-rc4`. Che cosa porta il report dei difetti allo stato Closed?",
      "choices": [
        {
          "label": "Portare direttamente il report a Closed appena lo sviluppatore integra la pull request",
          "verdict": "avoid",
          "outcome": "Verifica di conferma e regressione saltate",
          "explain": "L'integrazione del codice non conferma che il difetto sia corretto nell'oggetto di test compilato. Il report dovrebbe passare a 'Awaiting confirmation testing' finché il test non verifica la correzione nell'ambiente previsto."
        },
        {
          "label": "Impostare lo stato su 'Awaiting confirmation testing', rieseguire `TC-PDF-014` e i test di regressione PDF correlati su `4.2.1-rc4` e chiudere solo dopo il superamento dei risultati attesi",
          "verdict": "best",
          "outcome": "Chiusura verificata con tracciabilità preservata",
          "explain": "Il testing confermativo sulla baseline corretta esatta prova che il guasto originale è scomparso; la regressione protegge i layout vicini e la registrazione dell'ID della build superata mantiene la tracciabilità CM completa prima della chiusura."
        }
      ]
    }
  }
}
```

:::exam-lens Che cosa si aspetta CTFL v4.0 nelle sezioni 5.4 e 5.5
Per la **gestione della configurazione (5.4)**, cerca parole chiave come **configuration item**, **baseline** (elemento approvato modificabile solo tramite controllo delle modifiche), **ripristino per riprodurre** e **tracciabilità**. Per la **gestione dei difetti (5.5, K3)**, aspettati scenari pratici che chiedono di individuare i campi essenziali mancanti in una bozza di report (build/ambiente, risultati attesi ed effettivi, passaggi per la riproduzione, gravità rispetto alla priorità, log/schermate o riferimenti) o di scegliere il prossimo stato corretto nel ciclo di vita. Non chiudere mai prima del superamento del testing confermativo e gestisci in modo coerente le anomalie del testing dinamico e statico.
:::
