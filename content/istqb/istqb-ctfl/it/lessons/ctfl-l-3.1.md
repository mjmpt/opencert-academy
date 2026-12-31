---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: it
title: "Fondamenti dei test statici: prodotti di lavoro, valore e differenze dai test dinamici"
summary: "Riconoscere i prodotti di lavoro adatti alle revisioni manuali e all'analisi statica automatizzata, spiegare il valore economico e qualitativo dei test statici e distinguerli dai test dinamici per l'esame ISTQB CTFL v4.0."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Static Testing]
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect: [static analysis, source code, false positive]
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Vulnerability Scanning Tools (OWASP)"
    checked: '2026-12-30'
    expect: [dynamic, automated, vulnerabilities]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Difetto nelle regole di fatturazione rilevato prima che esista codice
Durante il refinement di uno sprint per una piattaforma regionale di fatturazione, una tester legge una bozza di storia utente sull'arrotondamento dell'IVA. Un paragrafo dice di arrotondare per eccesso a metà su ogni riga; una nota specifica invece l'arrotondamento bancario sul totale della fattura. Nessuno ha ancora scritto codice o avviato un ambiente di test. Scoprire la contraddizione durante il refinement richiede quindici minuti di confronto, invece di giorni per indagare differenze di pochi centesimi su migliaia di fatture in produzione.
:::

## Che cosa definisce il test statico

Il test statico valuta un prodotto di lavoro software senza eseguire il software in prova. Invece di fornire input e osservare risultati in esecuzione, i team ispezionano direttamente gli artefatti con due approcci complementari: esame manuale, cioè revisione, e valutazione assistita da strumenti, cioè analisi statica.

Le revisioni manuali si basano sul giudizio umano per valutare chiarezza, accuratezza, completezza, coerenza, leggibilità e verificabilità. L'analisi statica usa strumenti automatizzati che confrontano artefatti strutturati, come codice sorgente, modelli d'infrastruttura, schemi API o modelli formali, con regole. Anche correttori ortografici e strumenti di leggibilità fanno parte dell'analisi statica: esaminano automaticamente la struttura del documento senza eseguire un programma.

Il test statico supporta la **verifica**, cioè controllare la conformità di un prodotto ai requisiti e standard specificati, e la **convalida**, cioè controllare che risponda alle reali esigenze degli stakeholder. Tester, responsabili di prodotto, analisti aziendali e sviluppatori collaborano spesso alla mappatura degli esempi, alla scrittura condivisa delle storie e al refinement del backlog, per assicurare che gli elementi soddisfino la Definition of Ready del team e includano criteri di accettazione verificabili prima della codifica.

Nelle pipeline moderne, l'analisi statica viene eseguita automaticamente nei flussi di integrazione continua (CI) a ogni pull request. I team configurano lint, type checker, analizzatori di complessità e scanner SAST (static application security testing) per segnalare subito difetti, problemi di manutenibilità e debolezze di sicurezza al commit del codice.

## Prodotti di lavoro adatti ai test statici (FL-3.1.1)

Quasi ogni prodotto di lavoro leggibile può essere sottoposto a test statico, anche se revisione manuale e analisi automatizzata richiedono prerequisiti diversi. Le revisioni si applicano a quasi tutti gli artefatti leggibili e interpretabili da una persona. L'analisi statica richiede struttura o sintassi formale analizzabile in modo affidabile dal software.

| Prodotto di lavoro | Revisione manuale? | Analisi statica? | Difetti tipici |
|---|---|---|---|
| Specifiche dei requisiti e storie utente | Sì | Limitata: leggibilità, ortografia, regole di formato | Ambiguità, contraddizioni, criteri mancanti, affermazioni non verificabili |
| Codice sorgente e test unitari | Sì | Sì: lint, SAST, type checker | Variabili non dichiarate, codice irraggiungibile, complessità alta, punti di iniezione |
| Modelli architetturali e di progettazione | Sì | Sì, se espressi con sintassi formale | Modularizzazione inadeguata, schemi inefficienti, contratti d'interfaccia errati |
| Piani, casi e charter di test | Sì | Limitata: conformità ai modelli, grammatica | Copertura incompleta della base di test, risultati attesi poco chiari, casi duplicati |
| Elementi del backlog e contratti | Sì | Limitata: ortografia e struttura | Lacune d'ambito, obblighi legali o SLA in conflitto, presupposti irrealistici |
| Eseguibili compilati di terze parti | No, difficili da interpretare | In genere no, spesso vietata da licenza o legge | Non sono obiettivi adatti al test statico standard |
| Payload cifrati grezzi o binari opachi | No | No | Non leggibili da persone e non analizzabili strutturalmente |

Se una domanda d'esame chiede se un documento si possa testare staticamente, applica due filtri. Un referente competente può leggerlo e valutarlo? Se sì, è adatto alla revisione. Ha una sintassi formale analizzabile legalmente da un parser? Se sì, è adatto anche all'analisi statica. Gli eseguibili opachi di terze parti non superano i filtri: sono difficili da leggere e le licenze spesso vietano reverse engineering o ispezione tramite strumenti.

:::predict Un team eredita un SDK di pagamento di terze parti non mantenuto, distribuito solo come libreria binaria firmata con una licenza che vieta la decompilazione. Quale tecnica di test statico dovrebbe applicare all'SDK?
Né la revisione manuale né l'analisi statica sono appropriate per il binario di terze parti. I revisori non possono interpretare con affidabilità il codice macchina compilato e i termini legali ne vietano l'analisi. Il team può invece testare staticamente il proprio codice wrapper e i contratti d'integrazione, applicando test dinamici, come test d'integrazione API e dei contratti, all'SDK durante l'esecuzione.
:::

## Valore pratico del test statico (FL-3.1.2)

A volte i team esitano a pianificare revisioni formali o mantenere regole di analisi statica perché richiedono ore d'ingegneria visibili. Nei progetti reali, il test statico produce spesso risparmi netti in tempi, difetti e manutenzione.

1. **Rilevamento precoce dei difetti nel SDLC**: le revisioni individuano requisiti errati, progetti difettosi e criteri di accettazione vaghi prima che esista codice. Applicano il principio del test anticipato e impediscono ai difetti di propagarsi a implementazione e artefatti di test.
2. **Difetti invisibili ai test dinamici**: l'esecuzione non può far emergere problemi dentro documenti non eseguibili, come contratti e diagrammi. Anche nel codice eseguibile, i test dinamici hanno difficoltà a trovare rami morti, violazioni degli standard o strutture architetturali non implementate come previsto.
3. **Valutazione della qualità e maggiore fiducia**: gli stakeholder controllano che le specifiche riflettano le esigenze degli utenti, non le supposizioni di qualcuno. Controlli statici superati aumentano la fiducia nei requisiti e nel codice prima di prenotare costosi ambienti di sistema.
4. **Comprensione condivisa e comunicazione migliore**: coinvolgere sviluppatori, tester, analisti, operation e specialisti di sicurezza nelle revisioni crea un vocabolario comune e rivela presto presupposti nascosti.
5. **Costo totale e rilavorazioni inferiori**: una revisione richiede tempo iniziale, ma correggere un'ambiguità nel refinement dura minuti, mentre riscrivere servizi integrati, migrare dati corrotti e ripetere i test può richiedere giorni. L'analisi statica automatica individua inoltre difetti specifici più rapidamente e con meno sforzo che scrivere suite dinamiche complete.

:::warning Gli avvisi statici richiedono valutazione umana
Gli strumenti di analisi statica segnalano spesso **falsi positivi**, cioè modelli di codice sintatticamente rischiosi che il contesto in esecuzione rende sicuri. Bloccare automaticamente ogni avviso senza valutazione abitua gli sviluppatori a ignorare lo strumento. I team dovrebbero calibrare le regole, registrare i problemi legacy esistenti e concentrare la revisione umana sulle categorie più gravi.
:::

## Test statico e test dinamico (FL-3.1.3)

Entrambi cercano difetti e migliorano la qualità del software. Sono **complementari**, non intercambiabili. Una strategia matura combina i due perché ciascuno rileva classi diverse di problemi.

| Aspetto | Test statico | Test dinamico |
|---|---|---|
| **Richiede esecuzione?** | No, il prodotto non viene eseguito | Sì, il software deve essere compilato, distribuito o eseguito |
| **Come emerge il difetto** | Trova direttamente difetti nell'artefatto | Provoca guasti; il debug successivo individua il difetto sottostante |
| **Ambito artefatti** | Prodotti eseguibili e non eseguibili | Solo software eseguibile |
| **Percorsi difficili** | Ispeziona facilmente rami rari e codice morto | Richiede input e stati dell'ambiente specifici |
| **Qualità valutabili** | Leggibilità, manutenibilità, complessità e conformità agli standard | Prestazioni, memoria, concorrenza reale e usabilità |
| **Input principali** | Prodotto di lavoro, standard, checklist e regole | Build eseguibile, ambiente, dati e casi di test |

È facile confondere ciò che il test statico trova **direttamente** con ciò che il dinamico rivela **indirettamente**. Se un revisore legge `if (discount > 100)` e rileva un errore logico, ha individuato il difetto stesso. Se un test end-to-end applica un coupon e riceve un totale negativo, osserva un **guasto**. Un ingegnere deve eseguire il debug per ricondurlo al difetto responsabile.

### Difetti più facili o meno costosi da trovare staticamente

Il programma CTFL v4.0 evidenzia categorie per cui il test statico supera quello dinamico in velocità, affidabilità o copertura:

- **Difetti dei requisiti**: contraddizioni, ambiguità, omissioni, duplicazioni, imprecisioni e incongruenze tra storie e specifiche.
- **Difetti di progettazione**: modularizzazione inadeguata, accoppiamento stretto, dipendenze circolari o strutture dati inefficienti visibili in diagrammi e schemi.
- **Difetti specifici di codifica**: variabili non definite o dichiarate, codice irraggiungibile, logica duplicata e complessità ciclomatica eccessiva.
- **Violazioni degli standard**: convenzioni di nomi, formattazione, modelli della documentazione o schemi API obbligatori non rispettati.
- **Specifiche d'interfaccia errate**: parametri in numero diverso, tipi incompatibili o argomenti invertiti tra chiamante e funzione chiamata.
- **Alcune vulnerabilità**: pattern statici come buffer overflow, segreti hard-coded, concatenazione di stringhe SQL o deserializzazione non sicura.
- **Lacune di copertura della base di test**: test mancanti per criteri di accettazione, clausole normative o condizioni limite, rilevati nella revisione del testware.

Il test dinamico resta indispensabile per convalidare il comportamento sotto carico realistico, controllare i lock del database durante traffico concorrente, misurare la latenza, verificare la resa nei browser ed esercitare integrazioni esterne senza codice sorgente disponibile.

### Combinare entrambi nel flusso di lavoro

Considera una pull request che aggiunge tentativi di ripetizione per un'API fiscale esterna. L'analisi statica segnala subito un timeout di fallback hard-coded, un blocco `catch` irraggiungibile e una variabile d'eccezione non registrata nei log. Un revisore umano trova una lacuna nella specifica: i retry ignorano gli header HTTP `429 Retry-After`. Dopo le correzioni, test d'integrazione dinamici avviano un'API simulata con risposte `429`, `503` e lente per verificare che i tempi effettivi di attesa rispettino gli SLA. Nessuna delle tecniche individua da sola tutti e quattro i difetti in modo efficiente.

:::exam-lens Distinguere le formulazioni statiche e dinamiche nel CTFL v4.0
Gli esercizi su **FL-3.1.1** fino a **FL-3.1.3** descrivono di solito un difetto o un'attività da classificare:
- Espressioni come *codice irraggiungibile*, *violazione di standard*, *requisito ambiguo*, *trovato direttamente*, *documento non eseguibile* e *manutenibilità* indicano **test statico**.
- Espressioni come *guasto in esecuzione*, *tempo di risposta*, *carico*, *caso eseguito* e *serve debug per trovare il difetto* indicano **test dinamico**.
- Il **test statico rileva direttamente i difetti**; quello dinamico produce **guasti** da analizzare per trovare il difetto sottostante.
- La revisione richiede solo che una persona possa interpretare l'artefatto; l'analisi statica richiede sintassi formale e permesso legale di ispezione.
:::

## Lista pratica per adottare test statici

I team che partono da zero possono introdurre test statici in modo leggero senza fermare le consegne:

- Abilitare in CI formattazione, lint e regole SAST automatici, così i controlli di sintassi e sicurezza precedono la revisione umana.
- Aggiungere cinque minuti di controllo dei requisiti durante il refinement per trovare contraddizioni, casi negativi mancanti e formulazioni non verificabili.
- Mantenere piccole le differenze delle pull request, così i revisori possono controllare logica e contratti invece di scorrere centinaia di righe.
- Affiancare ai risultati statici test dinamici mirati quando correttezza dipende da tempi, concorrenza, servizi esterni o flussi utente.
