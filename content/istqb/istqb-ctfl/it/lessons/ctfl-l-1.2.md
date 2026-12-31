---
id: ctfl-l-1.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.2]
lang: it
title: "Perché il testing conviene: quality assurance, quality control e cause radice"
summary: "Spiega come il testing contribuisce al successo del progetto oltre a trovare bug, distingui testing e quality assurance e collega errori, difetti, failure e analisi delle cause radice."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/quality_assurance
    title: "Quality Assurance (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [quality assurance, requirements]
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [defect]
  - url: https://csrc.nist.gov/glossary/term/root_cause_analysis
    title: "Root Cause Analysis (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [root cause analysis]
review:
  expert: {by: '', date: ''}
  second: {by: '', date: ''}
status: draft
---

:::brief Incidente di addebito doppio all'API HarborPay
Alle 22:10 UTC un partner di mobile banking ripete richieste di trasferimento scadute verso l'API di pagamento HarborPay. Alcuni clienti vedono addebiti duplicati, sebbene i test unitari siano passati e un manager sostenga che "QA aveva approvato il processo" il trimestre precedente. Nel riesame dell'incidente, le persone usano error, defect, bug, failure e root cause come sinonimi. Diventa così difficile decidere se correggere il codice, cambiare i controlli CI o migliorare le specifiche del team.
:::

## Come il testing contribuisce al successo del progetto

Le organizzazioni investono nel testing perché è una forma centrale di **quality control**, che mantiene la delivery entro ambito, pianificazione, vincoli di qualità e budget concordati. Il valore non appartiene solo a un reparto QA: sviluppatori, analisti di prodotto, architetti e tecnici di supporto contribuiscono quando usano competenze di testing per individuare problemi in anticipo.

ISTQB evidenzia quattro contributi concreti. La **rilevazione dei difetti a costi contenuti** evita i costi maggiori di incidenti in produzione, rimborsi e perdita di fiducia. Il testing non rimuove il difetto, compito del debugging, ma trovarlo prima migliora indirettamente la qualità. La **valutazione diretta della qualità durante l'SDLC** fornisce misure effettive ai gate di sprint, sistema e release, aiutando i manager a decidere sulla base di risultati. La **rappresentanza indiretta degli utenti** permette ai tester di esaminare flussi, errori, casi limite e usabilità dal punto di vista del cliente quando non è possibile coinvolgere ogni utente in ogni sprint. Infine, la **conformità contrattuale, legale e normativa** rende il testing documentato necessario in settori come banche, aviazione, sanità e pagamenti.

Senza questi contributi HarborPay scoprirebbe i problemi di idempotenza solo dopo aver trasferito due volte il denaro dei clienti, trasformando un controllo tecnico poco costoso in un incidente di conformità.

## Distinguere testing e quality assurance (QA)

Il titolo professionale "QA Engineer" può confondere due concetti che CTFL distingue. **Testing** e **quality assurance (QA)** collaborano, ma agiscono su livelli diversi. Il testing è una forma di **quality control (QC) orientata al prodotto e correttiva**: esamina uno specifico prodotto di lavoro, come requisiti, codice, API o build, per trovare difetti e misurare la qualità. Altre forme di QC comprendono metodi formali, simulazioni e prototipi.

La **QA è orientata al processo e preventiva**. Progetta, applica, misura e migliora i processi di ingegneria, delivery e testing. L'idea è che processi ben progettati e applicati con coerenza producano software migliore e meno difetti ricorrenti. La QA riguarda sia i processi di sviluppo sia quelli di testing, ed è responsabilità di tutti, non solo dei tester.

I risultati dei test servono a entrambe, ma in modo diverso: nel QC indicano difetti da correggere e se la build soddisfa i criteri; nella QA sono segnali sull'efficacia dei processi, per esempio possono mostrare perché lacune nei requisiti arrivano fino all'integrazione.

| Caratteristica | Testing (Quality Control) | Quality Assurance (QA) |
|---|---|---|
| Focus | Prodotto: software, specifiche, API, build | Processo: flussi, standard, revisioni, regole CI |
| Orientamento | Correttivo: rileva difetti negli artefatti | Preventivo: riduce l'introduzione futura di difetti |
| Ambito | Test object e release specifici | Interi cicli di sviluppo e testing |
| Responsabilità | Chiunque esegua attività di test | Tutte le persone e i gruppi coinvolti |
| Uso dei risultati | Correggere difetti e informare le decisioni di release | Valutare e migliorare i processi |
| Esempio HarborPay | Test concorrenti di retry duplicati su `/v2/payouts` | Rendere obbligatorie le chiavi di idempotenza nei modelli API e nelle checklist PR |

:::exam-lens QC o QA nelle domande a scelta multipla
Per audit di standard di codifica, miglioramento delle checklist o modifica delle regole CI, scegli QA, orientata al processo e preventiva. Per eseguire casi di test, esaminare una user story per difetti o verificare una patch, scegli testing o quality control, orientato al prodotto e correttivo.
:::

## La catena: errore, difetto, failure e causa radice

Nel riesame di un incidente la precisione conta: correggere solo il sintomo nasconde la causa. CTFL v4.0.1 distingue quattro collegamenti:

1. **Errore (mistake)**: azione umana che produce un risultato scorretto. Può derivare da scadenze strette, stanchezza, poca familiarità col dominio, interazioni complesse, strumenti inadeguati o documentazione confusa.
2. **Difetto (fault o bug)**: imperfezione in un prodotto di lavoro che non soddisfa requisiti o specifiche. Può trovarsi in requisiti, diagrammi, codice, script, manifest infrastrutturali o file di build. Un difetto nei requisiti non rilevato può propagarsi a progetto, codice e test.
3. **Failure**: evento in cui un sistema in esecuzione non svolge una funzione richiesta entro i limiti specificati, oppure fa qualcosa che non dovrebbe. **Eseguire un difetto non garantisce un failure immediato**: alcuni difetti si attivano sempre, altri solo con combinazioni rare di tempi, concorrenza o dati, altri restano dormienti.
4. **Causa radice**: ragione fondamentale del problema, come una condizione o lacuna di processo che ha provocato l'errore umano. L'analisi delle cause radice (**RCA**) cerca la causa dopo aver osservato un gruppo di difetti o un incidente. Correggerla previene o riduce classi intere di failure simili.

### Cause ambientali dei failure

Non tutti i failure iniziano da un errore umano nel codice. Condizioni ambientali possono attivarli indipendentemente: radiazioni cosmiche o campi elettromagnetici che alterano bit in firmware, un disco guasto che danneggia dati in cache o il throttling termico di un controller in tempo reale. In sistemi distribuiti o vicini all'hardware non escludere prematuramente cause ambientali.

### Ricostruire dall'inizio alla fine l'addebito duplicato di HarborPay

| Collegamento | Esempio HarborPay | Azione |
|---|---|---|
| Causa radice | La checklist di progettazione API non richiede idempotenza per endpoint che modificano stato; la scadenza ravvicinata scoraggia la revisione tra team | Aggiornare il modello API e richiedere approvazione tra pari prima di codificare, attività QA |
| Errore | Sotto pressione, l'ingegnere presume che i client mobili non ripetano mai richieste POST scadute | Revisione in coppia degli endpoint di pagamento critici |
| Difetto | `POST /v2/payouts` crea una riga contabile a ogni chiamata senza controllare una chiave di idempotenza | Memorizzare la chiave e deduplicare nel gestore, attività di debugging |
| Failure | Su rete cellulare instabile, il client riprova dopo un timeout di 5 s e addebita due volte il conto | Testing confermativo con retry concorrenti e monitoraggio degli avvisi di duplicazione |

:::predict Uno sviluppatore inserisce per errore in produzione un timeout API di staging hardcoded a 200 ms. Nessuno se ne accorge fino al traffico del Black Friday, quando aumentano la latenza e i failure a cascata del checkout. Classifica l'errore di codifica, il valore di configurazione errato e i problemi visibili al cliente.
- **Svista di codifica:** errore umano.
- **Valore di 200 ms nella configurazione:** difetto. Un difetto può trovarsi in un file di configurazione, non solo nel codice.
- **Timeout del checkout durante il picco:** failure. Il difetto era rimasto dormiente finché la latenza non ha superato 200 ms.
:::

:::warning Correggere i sintomi invece della causa
Aumentare il timeout dell'endpoint di pagamento da 5 a 30 secondi nasconde il sintomo durante rallentamenti moderati, senza correggere né il difetto di idempotenza mancante né la lacuna nella checklist API. Un'interruzione di rete oltre i 30 secondi farebbe ricomparire l'addebito duplicato.
:::

## Unire QC, QA e RCA nella pratica

I team efficaci usano ogni difetto grave o incidente come doppio feedback. Prima, testing e debugging risolvono il problema immediato del prodotto: riprodurre il failure, correggere il difetto, eseguire testing confermativo e ampliare la regressione, per esempio aggiungendo alla CI test automatici di retry concorrenti. Poi, QA e analisi delle cause radice affrontano la lacuna di processo: chiedono perché è stato introdotto il difetto e perché revisioni o test precedenti non l'hanno rilevato, quindi modificano modelli, checklist o controlli statici.

Per l'esame ricorda: **le persone commettono errori, gli errori creano difetti nei prodotti di lavoro, l'esecuzione di difetti o condizioni ambientali avverse può causare failure, e la RCA rimuove il fattore fondamentale che ha provocato gli errori**. I controlli sul prodotto trovano ciò che è rotto oggi; la QA di processo riduce la probabilità di ripetere lo stesso errore.
