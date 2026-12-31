---
id: ctfl-l-4.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.1]
lang: it
title: "Panoramica delle tecniche di test: categorie black-box, white-box e basate sull'esperienza"
summary: "Comprendere come le tecniche di test sistematiche guidano l'analisi e la progettazione dei test, distinguere le categorie black-box, white-box e basate sull'esperienza e scegliere la combinazione adatta al contesto di ogni progetto."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Test di un calcolatore di mutui basato su tentativi casuali o su un metodo strutturato
Un team fintech lancia un calcolatore di sostenibilità del mutuo che accetta reddito del richiedente, punteggio di credito, percentuale di anticipo, durata del prestito e tipo di immobile. È matematicamente impossibile provare tutte le combinazioni dei valori numerici. Clic casuali coprono alcuni percorsi nominali e non rilevano un caso limite in cui un prestito per veterani senza anticipo incontra la soglia massima del rapporto debito/reddito. Le tecniche di test sistematiche sostituiscono le supposizioni con un insieme compatto e motivato di casi di test, collegati direttamente a elementi di copertura misurabili.
:::

## Perché servono tecniche di test sistematiche

Il test esaustivo è impossibile per il software non banale. Le tecniche di test aiutano a risolvere due problemi fondamentali con un metodo disciplinato e ripetibile:

- **Analisi dei test ("cosa testare")**: ricavare **condizioni di test** verificabili e definire **elementi di copertura** espliciti dalla base di test o dal progetto interno.
- **Progettazione dei test ("come testare")**: selezionare **dati di test** concreti e comporre un insieme relativamente piccolo ma sufficiente di **casi di test** che esercitino gli elementi di copertura.

Invece di inventare cinquanta scenari casuali che verificano tutti la stessa regola e lasciano scoperto un altro ramo, una tecnica strutturata riduce le ridondanze e offre un criterio chiaro per fermarsi, chiamato **copertura**: la percentuale degli elementi di copertura identificati che una suite di test ha esercitato.

Lo standard **ISO/IEC/IEEE 29119-4** raccoglie tecniche formali di test del software usate nel settore. Il syllabus CTFL v4.0 organizza le tecniche fondamentali in tre categorie complementari: **black-box**, **white-box** e **basate sull'esperienza**. Seguono gli approcci collaborativi, concentrati sulla prevenzione dei difetti prima della scrittura del codice.

## Confronto tra le tre categorie di tecniche di test (FL-4.1.1)

Ogni categoria osserva l'oggetto di test da un punto di vista diverso, usa artefatti differenti e mette in luce classi di difetti diverse.

| Caratteristica | Black-box (basata sulle specifiche) | White-box (basata sulla struttura) | Basata sull'esperienza |
|---|---|---|---|
| **Base principale** | Comportamento esterno specificato (requisiti, storie utente, specifiche API, modelli) | Struttura ed elaborazione interne (codice sorgente, flusso di controllo, architettura) | Conoscenza del tester, intuizione sul dominio, difetti storici e abilità investigativa |
| **Fa riferimento all'implementazione interna?** | No | Sì | Non necessariamente; può esaminare indizi esterni o interni |
| **Quando si possono creare i test** | Appena esistono specifiche o requisiti, quindi nelle prime fasi del SDLC | Solo dopo la stesura del progetto interno o del codice sorgente | In qualsiasi momento, soprattutto con scadenze strette o documentazione scarsa |
| **Resistenza al refactoring** | Alta; i test restano validi se cambia il codice ma il comportamento richiesto rimane invariato | Inferiore; modifiche alla struttura interna o ai rami spesso richiedono aggiornamenti | Media; dipende dall'adattamento delle persone e dall'apprendimento continuo dai difetti |
| **Misura oggettiva della copertura?** | Sì (partizioni, confini, regole decisionali, stati e transizioni) | Sì (istruzioni, rami, percorsi) | Limitata (voci di checklist, completamento del charter, note di copertura della sessione) |
| **Punto cieco** | Rami difensivi non implementati o non documentati e codice morto | Difetti di omissione, cioè requisiti che gli sviluppatori non hanno implementato | Forte dipendenza dalle capacità del singolo tester; ripetibilità identica più difficile |
| **Tecniche CTFL v4.0** | Partizionamento di equivalenza, analisi dei valori limite, test delle tabelle decisionali, test delle transizioni di stato | Test delle istruzioni, test dei rami | Previsione degli errori, test esplorativo, test basato su checklist |

### Tecniche di test black-box (basate sulle specifiche)

Le tecniche black-box ricavano i test esclusivamente dal **comportamento specificato** dell'oggetto di test, senza esaminarne il codice o l'architettura interna. Poiché i test dipendono solo dagli input, dalle precondizioni e dai risultati esterni attesi, restano utili anche quando gli sviluppatori riscrivono completamente l'implementazione. Per esempio, sostituire un modulo legacy di determinazione dei prezzi in Python con un servizio compilato in Rust non invalida i test delle partizioni di equivalenza, dei valori limite e delle tabelle decisionali, purché le regole di prezzo aziendali restino uguali.

Poiché per i test black-box basta una specifica chiara, i team possono progettarli nelle prime fasi del SDLC, anche prima di iniziare a scrivere codice. Questo sostiene direttamente le pratiche shift-left e lo sviluppo test-first.

### Tecniche di test white-box (basate sulla struttura)

Le tecniche white-box ricavano i test analizzando la **struttura e l'elaborazione interne** dell'oggetto di test. Ne sono esempi i grafi del flusso di controllo all'interno delle funzioni, i rami condizionali, i cicli e i flussi interni dei dati. Poiché richiedono di conoscere la struttura interna del software, si possono progettare solo dopo che esiste il progetto o l'implementazione.

Il loro principale vantaggio è la completezza rispetto a ciò che è stato effettivamente costruito: le verifiche di copertura white-box rivelano rami morti, gestori di fallback poco evidenti e percorsi di errore mai esercitati, anche quando i requisiti sono vaghi o non aggiornati. Il relativo punto cieco è costituito dai **difetti di omissione**: se uno sviluppatore dimentica del tutto uno sconto fedeltà obbligatorio, una copertura del 100% dei rami del codice esistente risulterà comunque completa, perché il codice mancante non esiste e non può essere misurato.

### Tecniche di test basate sull'esperienza

Le tecniche basate sull'esperienza sfruttano la **conoscenza, l'intuizione e il riconoscimento di schemi** di tester esperti. I tester si basano sul comportamento storico dell'applicazione, sugli errori comuni degli sviluppatori che usano un determinato linguaggio e sui modi in cui sistemi simili si sono guastati.

Poiché l'efficacia dipende molto dall'esperienza del tester, queste tecniche sono meno ripetibili dei metodi formali black-box o white-box. Tuttavia, individuano regolarmente bug sottili e inattesi che i modelli formali non rilevano, per esempio caratteri Unicode insoliti, condizioni di competizione causate dal doppio clic, corruzione dei dati con il pulsante Indietro del browser o messaggi di errore poco chiari. **Completano**, ma non sostituiscono, il test basato sulle specifiche e quello basato sulla struttura.

:::predict Un microservizio di pagamento viene sottoposto a refactoring interno: i cicli annidati sono sostituiti con una libreria di streaming, mentre il contratto API resta identico. Quale categoria di test esistenti si può riutilizzare direttamente senza riscriverla?
I test **black-box** si possono riutilizzare direttamente perché dipendono solo dal comportamento esterno specificato e non dall'implementazione interna. Al contrario, i test white-box strettamente legati alla struttura del codice o a funzioni private simulate spesso richiedono aggiornamenti dopo il refactoring. Inoltre, occorre rimisurare la copertura sul nuovo flusso di controllo.
:::

## Come scegliere e combinare le tecniche nel contesto

Nessuna singola tecnica è adatta a ogni rischio o artefatto. I tester esperti combinano le tecniche in base alle informazioni disponibili, ai rischi principali e alla fase di consegna.

| Scenario di progetto | Categoria principale più adatta | Tecniche complementari | Perché questa combinazione funziona |
|---|---|---|---|
| Motore di sconti al checkout ben documentato | **Black-box** (tabelle decisionali, EP, BVA) | **White-box** (copertura dei rami) e **previsione degli errori** | Le regole decisionali coprono le combinazioni, BVA rileva soglie fuori di un'unità, la copertura dei rami espone codice difensivo nascosto e la previsione degli errori verifica coupon scaduti |
| Libreria di utilità legacy con documentazione obsoleta e ramificazioni complesse | **White-box** (test di istruzioni e rami) | **Test esplorativo** | White-box crea una rete di sicurezza oggettiva sui percorsi di codice reali; il test esplorativo esamina scenari d'uso reali |
| Nuovo prototipo di interfaccia consumer con scadenza ravvicinata e specifiche scarse | **Basata sull'esperienza** (test esplorativo e checklist) | **Black-box** leggera (EP sui moduli chiave) | Apprendere e testare insieme fa emergere problemi rilevanti di usabilità e flusso senza attendere specifiche estese |
| Controller degli stati di un dispositivo medico critico per la sicurezza | **Black-box** (test di transizione di stato, tutte le transizioni) | **White-box** (copertura rigorosa di rami e percorsi) | Verifica le sequenze di stato richieste, controlla in sicurezza le transizioni non valide e conferma che la logica di sicurezza sia stata esercitata |
| Validatore degli input di un'API REST ad alto volume | **Black-box** (EP e BVA a tre valori) | **Attacchi ai guasti** (iniezione, payload sovradimensionati) | I test sistematici degli intervalli verificano la conformità al contratto, mentre gli attacchi ai guasti sondano la resilienza di sicurezza |

### Fattori che guidano la scelta delle tecniche

Per decidere quanto tempo dedicare a ciascuna categoria in un progetto reale, valuta questi fattori pratici:

- **Tipo e criticità del componente**: le funzioni regolamentate, finanziarie e critiche per la sicurezza richiedono modelli black-box rigorosi insieme a obiettivi oggettivi di copertura white-box.
- **Qualità e disponibilità della base di test**: specifiche complete e non ambigue supportano tabelle decisionali, modelli di stato e BVA. Specifiche scarse orientano verso test esplorativi, checklist e workshop collaborativi.
- **Accesso al codice sorgente e al progetto**: i binari proprietari a codice chiuso limitano il team agli approcci black-box e basati sull'esperienza; il codice sviluppato internamente consente di usare strumenti di copertura white-box.
- **Conoscenze e competenze del team**: la modellazione formale richiede formazione; il test esplorativo dipende da conoscenza approfondita del dominio, curiosità e capacità analitiche.
- **Fase del SDLC e pressione temporale**: la pianificazione iniziale favorisce la progettazione black-box; i test unitari favoriscono i controlli white-box; finestre di rilascio strette richiedono checklist ordinate per rischio e charter esplorativi a tempo.
- **Tipi di difetto comuni previsti**: gli errori fuori di un'unità indicano BVA; le combinazioni aziendali complesse indicano le tabelle decisionali; i bug nei flussi del ciclo di vita indicano le transizioni di stato; le omissioni nel recupero dagli errori indicano la copertura dei rami e gli attacchi ai guasti.

:::warning Una copertura elevata in una categoria non dimostra un rischio basso
Raggiungere il 100% di copertura delle partizioni di equivalenza significa aver campionato ogni classe di input una volta, ma non dice nulla sulla precisione ai confini, sulle interazioni tra più parametri o sui percorsi interni nascosti. Viceversa, una copertura dei rami del 100% non garantisce che non manchino requisiti. Combina intenzionalmente le categorie, così che ciascuna compensi i punti ciechi delle altre.
:::

:::exam-lens Distinzioni fondamentali per CTFL v4.0 FL-4.1.1
- **Black-box = basata sulle specifiche**: si basa sul *comportamento specificato* ed è indipendente dall'*implementazione interna*. Resiste al refactoring del codice se il comportamento non cambia.
- **White-box = basata sulla struttura**: si basa sulla *struttura e sull'elaborazione interne*. Richiede che il progetto o il codice esistano già. Non rileva automaticamente requisiti mancanti (difetti di omissione).
- **Basata sull'esperienza**: dipende molto dalla *conoscenza e dalle capacità del tester*. È sempre **complementare** alle tecniche black-box e white-box, non un sostituto completo per esigenze di copertura regolamentate.
- **Analisi dei test rispetto a progettazione dei test**: l'analisi risponde a **cosa testare** (condizioni di test); la progettazione risponde a **come testare** (casi di test, dati di test, elementi di copertura).
:::

## Applicare i tre punti di vista a una funzionalità

Torniamo al calcolatore di mutui dello scenario iniziale. Applicare tutte e tre le categorie produce una suite compatta e di valore, invece di centinaia di clic improvvisati:

1. **Black-box**: suddividi reddito del richiedente, punteggio di credito e durata del prestito in partizioni (EP); verifica soglie precise come 619/620/621 per il punteggio di credito (BVA); associa il tipo di immobile alle regole di idoneità dell'anticipo (tabella decisionale).
2. **White-box**: esegui strumenti di copertura sul modulo di ammortamento durante i test unitari per verificare ogni ramo, inclusa la gestione dei casi limite con interesse zero e gli adeguamenti del conto deposito cauzionale negli anni bisestili.
3. **Basata sull'esperienza**: svolgi una sessione esplorativa di 45 minuti verificando l'aggiornamento del browser a metà della richiesta, simboli di valuta incollati, virgole decimali internazionali e tassi di interesse obsoleti nella cache.

Ogni livello trova difetti che gli altri due non rilevano e trasforma il tempo limitato per i test in una fiducia ampia e misurabile.
