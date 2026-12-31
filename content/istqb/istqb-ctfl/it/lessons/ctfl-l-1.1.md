---
id: ctfl-l-1.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.1]
lang: it
title: "Cosa comprende il testing: obiettivi, verifica, validazione e debugging"
summary: "Definisci il testing del software oltre la sola esecuzione dei test, collega i nove obiettivi tipici al contesto del progetto, distingui verifica e validazione e separa testing e debugging."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Fundamentals of Testing
      - Business Outcomes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Incidente sui coupon del checkout di Northwind Shop
Due ore dopo la distribuzione di un aggiornamento stagionale del checkout, Northwind Shop riceve 140 ticket: il codice promozionale del 15% scompare ogni volta che i clienti cambiano la velocità di spedizione. Il team tecnico sostiene che tutte le asserzioni automatizzate della pipeline pull request siano passate, mentre il product manager osserva che nessuno aveva esaminato la specifica aggiornata sulla cumulabilità delle promozioni prima dello sviluppo. Prima di modificare il codice di produzione, il team deve chiarire che cosa avrebbe dovuto rilevare il testing, che cosa farà il debugging e quale decisione serve agli stakeholder.
:::

## Oltre a premere pulsanti o eseguire asserzioni

Molti team considerano il testing del software un sinonimo tardivo dell'esecuzione dell'applicazione e del controllo di indicatori di esito positivo o negativo. Questa idea riduce il testing alla sola **esecuzione dei test** e tralascia pianificazione, monitoraggio, analisi, progettazione, implementazione, completamento e controlli senza esecuzione, come le revisioni dei requisiti e l'analisi statica del codice. Nella terminologia ISTQB Foundation Level, il testing del software è un insieme coordinato di attività progettate per individuare difetti e valutare la qualità dei prodotti di lavoro software. Ogni prodotto di lavoro valutato, che sia una user story, uno schema OpenAPI, uno script di migrazione del database o un servizio di checkout distribuito, è un **test object**.

Il testing assume due forme ampie. Il **testing dinamico** esegue codice in un ambiente di runtime, fornisce input e confronta gli output osservati con i risultati attesi usando tecniche strutturate. Il **testing statico** esamina i prodotti di lavoro senza eseguirli. Un team può revisionare in modo strutturato le specifiche architetturali o analizzare il codice sorgente con strumenti statici per trovare problemi prima ancora di compilare un binario. Poiché il testing richiede anche di dare priorità ai rischi, stimare l'impegno, pianificare gli ambienti e comunicare lo stato, è una disciplina tecnica e un'attività gestita. Gli strumenti accelerano esecuzione e report, ma il testing resta un lavoro intellettuale che richiede conoscenza del dominio, ragionamento analitico, pensiero critico e visione sistemica.

### Verifica e validazione nelle release reali

Un'altra convinzione diffusa è che il testing controlli soltanto se il software corrisponde alle specifiche scritte. Questo è il campo della **verifica**, che chiede se il test object rispetta requisiti specificati, contratti d'interfaccia e regole di progettazione. La **validazione** va oltre: valuta se il software soddisfa davvero le esigenze di utenti e stakeholder nel suo ambiente operativo.

Consideriamo l'incidente di Northwind Shop. Supponiamo che la specifica dichiari esplicitamente che selezionare la spedizione express elimina ogni coupon attivo e che gli sviluppatori abbiano implementato la regola senza errori di codifica. I controlli automatici passano, quindi la verifica riesce. Tuttavia, i clienti abbandonano il carrello perché la rimozione silenziosa dello sconto li sorprende e contrasta con le aspettative del marketing: la validazione fallisce. Prima della release servono entrambe le prospettive.

| Dimensione | Verifica | Validazione |
|---|---|---|
| Domanda centrale | Il test object soddisfa i requisiti specificati? | Il test object risolve le esigenze degli stakeholder nell'uso reale? |
| Evidenza principale | Specifiche di progetto, schemi API, criteri di accettazione, regole normative | Flussi utente, prove simili alla produzione, feedback di usabilità, test di accettazione |
| Caso tipico di insuccesso | Il codice ignora una regola dichiarata, per esempio rifiuta un formato coupon valido | La specifica è errata o incompleta, per esempio cancella lo sconto al cambio di spedizione |
| Momento nella delivery | Revisioni e controlli di componente o sistema durante la delivery | Demo anticipate agli stakeholder, controlli di accettazione e di preparazione operativa |

:::exam-lens Come riconoscere verifica e validazione
Le domande CTFL spesso descrivono un sistema che segue alla lettera un requisito scritto male e chiedono quale obiettivo sia stato trascurato. Espressioni come "rispetta la specifica" indicano verifica; "si adatta alle esigenze operative o alle aspettative degli stakeholder" indica validazione.
:::

## I nove obiettivi tipici del testing

I team testano il software per ragioni precise, non solo per restare occupati fino al giorno della release. CTFL v4.0.1 definisce nove obiettivi tipici che orientano le priorità del progetto:

1. **Valutare i prodotti di lavoro**, come requisiti, user story, diagrammi architetturali e codice sorgente, prima dell'esecuzione.
2. **Provocare failure e trovare difetti** durante le esecuzioni dinamiche, affinché i problemi emergano prima di raggiungere i clienti.
3. **Garantire la copertura richiesta** del test object, per esempio di tutte le regole di idoneità agli sconti o dei rami di codice selezionati.
4. **Ridurre il livello di rischio** dovuto a qualità software inadeguata nei flussi critici, come l'incasso dei pagamenti o il calcolo delle imposte.
5. **Verificare il soddisfacimento dei requisiti specificati** con controlli tracciabili rispetto a specifiche funzionali e non funzionali.
6. **Verificare la conformità** agli obblighi contrattuali, legali e normativi, come PCI DSS per i pagamenti o gli standard di accessibilità.
7. **Fornire informazioni agli stakeholder**, così che responsabili di prodotto, ingegneria e operations decidano sulla release in base a evidenze.
8. **Costruire fiducia** nella qualità del test object quando i test si eseguono in modo affidabile negli scenari chiave senza rilevare problemi gravi.
9. **Validare completezza e idoneità allo scopo**, verificando che il prodotto si comporti come gli stakeholder si aspettano nell'uso reale.

L'ordine delle priorità cambia con il contesto. In un aggiornamento rapido di una dashboard amministrativa interna possono prevalere il controllo dei flussi principali e il feedback veloce sul rischio. In una migrazione di un registro bancario possono essere centrali conformità, copertura tracciabile e fiducia degli stakeholder. SDLC, livello di test, rischio del prodotto, struttura aziendale, pressione competitiva e scadenze di mercato influenzano il peso dei diversi obiettivi.

:::predict Un'API di prenotazione sanitaria supera il 98% dei controlli funzionali. Il team legale chiede prove di audit che dimostrino che i flag di consenso dei pazienti non sono aggirabili. Quali due obiettivi di testing guidano la richiesta?
**Verificare la conformità ai requisiti legali e normativi** e **fornire informazioni agli stakeholder**, oltre a ridurre il rischio di qualità inadeguata. Anche quando il comportamento funzionale sembra corretto, gli obblighi normativi rendono le prove di conformità una condizione necessaria per la release.
:::

## Distinguere testing e debugging

Nei team tecnici si dice spesso "sto testando il bug" mentre si collega un debugger e si seguono i frame dello stack. Testing e debugging sono attività distinte, con obiettivi, competenze e spesso responsabili diversi.

Il **testing dinamico** cerca di provocare un failure causato da un difetto sottostante e registra evidenze osservabili: input, ambiente, risultato atteso e risultato effettivo. Dopo aver osservato il failure, interviene il **debugging**, un'attività di sviluppo volta a individuare, analizzare e rimuovere il difetto. Il tipico flusso di debugging dinamico ha tre fasi:

1. **Riprodurre il failure**: ricreare le condizioni esatte che hanno fatto scomparire il coupon.
2. **Diagnosticare**: esaminare log, trace e percorsi del codice per isolare il difetto, per esempio un reset dello stato React attivato quando il selettore di spedizione modifica lo stato del carrello.
3. **Correggere il difetto**: aggiornare l'implementazione affinché il cambio di velocità mantenga i coupon idonei.

Quando il **testing statico** trova direttamente un difetto, per esempio un controllo null mancante segnalato dal linter o una frase ambigua rilevata in revisione, **non servono riproduzione e diagnosi**. Il difetto è già visibile nel prodotto di lavoro e il debugging può rimuoverlo direttamente.

Dopo la correzione, il testing riprende in due forme. Il **testing confermativo** riesegue il test che era fallito, idealmente a cura della stessa persona, per verificare che il difetto sia stato risolto. Il **regression testing** controlla parti non modificate, come il calcolo delle imposte, l'uso delle gift card e le email di conferma, per verificare che la correzione non abbia introdotto effetti collaterali.

| Attività | Innesco principale | Obiettivo | Responsabile tipico | Passo successivo |
|---|---|---|---|---|
| Testing dinamico | Casi o charter su software in esecuzione | Provocare failure e valutare la qualità | Tester o sviluppatore | Segnalare il failure per il debugging o aggiornare lo stato della release |
| Testing statico | Prodotto di lavoro in revisione o analisi | Trovare direttamente difetti senza eseguire codice | Revisori, sviluppatori o strumenti statici | Rimuovere direttamente il difetto, senza riproduzione |
| Debugging | Failure segnalato dal testing dinamico o rilievo statico | Riprodurre, diagnosticare e correggere il difetto | Sviluppatore | Consegnare la build aggiornata per il testing confermativo |
| Testing confermativo | Difetto corretto in una nuova build | Verificare che il failure originale non si verifichi più | Preferibilmente il tester che l'ha trovato | Chiudere il difetto e avviare i controlli di regressione |
| Regression testing | Correzione o modifica in una parte del sistema | Rilevare effetti collaterali nelle aree non modificate | Suite automatizzata o tester | Riferire preparazione alla release o nuovi difetti |

:::warning Non confondere il testing confermativo e il debugging
Lo sviluppatore che segue una correzione nell'IDE locale sta facendo debugging, non testing confermativo indipendente. Prima di considerare risolto il difetto per la release, bisogna rieseguire lo scenario originale sulla build integrata e coprire i comportamenti vicini con controlli di regressione.
:::

## Laboratorio interattivo: triage del failure nel checkout

Segui l'incidente di Northwind Shop per distinguere obiettivi di testing, rilievi statici e dinamici, debugging e verifica dopo la correzione.

```oca-lab
{
  "id": "ctfl-l-1-1-triage",
  "type": "branch",
  "title": "Failure del coupon nel checkout: triage tra testing e debugging",
  "prompt": "Il codice promozionale di un cliente scompare ogni volta che cambia la velocità di spedizione in Northwind Shop. Scegli l'azione corretta a ogni passaggio.",
  "trademark": "ISTQB è un marchio registrato dell'International Software Testing Qualifications Board. OpenCert Academy è un progetto indipendente, non affiliato né approvato da ISTQB.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "I ticket di supporto segnalano che la promozione del 15% scompare passando dalla spedizione standard a quella express. Il codice ha superato i test unitari CI. Qual è il primo passo dal ticket all'intervento tecnico?",
      "choices": [
        {"label": "Dichiarare che il problema è un fallimento dei test perché i test unitari sono passati e distribuire subito un hotfix", "verdict": "avoid", "outcome": "Salta la diagnosi e rischia altri incidenti", "explain": "Il superamento dei test unitari riduce il rischio, ma non prova che non esistano difetti. Un hotfix non verificato, senza riprodurre e diagnosticare il failure, può compromettere il calcolo delle imposte o i pagamenti."},
        {"label": "Riprodurre il failure con gli input esatti del carrello e il cambio di spedizione, quindi diagnosticare la modifica dello stato durante il debugging", "next": "s2", "verdict": "best", "outcome": "Confine chiaro tra failure osservato e debugging", "explain": "Il testing dinamico fa emergere il failure; il debugging lo riproduce, individua il difetto sottostante nel codice o nella gestione dello stato e implementa una correzione mirata."},
        {"label": "Eliminare dalla specifica il requisito della promozione affinché i test esistenti restino verdi", "verdict": "avoid", "outcome": "Sacrifica la validazione per sistemare la documentazione", "explain": "Indebolire i requisiti per adattarli al comportamento difettoso nasconde una reale esigenza degli stakeholder. Un controllo di verifica diventerebbe verde, ma la validazione continuerebbe a fallire."}
      ]
    },
    "s2": {
      "prompt": "Durante la diagnosi, gli ingegneri trovano nella specifica della pull request una frase ambigua: 'recalculate discounts on cart update', senza chiarire la persistenza delle promozioni. Che tipo di rilievo è?",
      "choices": [
        {"label": "Un failure dinamico di runtime da riprodurre in staging", "verdict": "avoid", "outcome": "Confusione tra difetti statici e failure dinamici", "explain": "Una frase ambigua in una specifica è un difetto di un prodotto di lavoro statico. Per chiarirla e correggerla non occorre eseguire il software né riprodurre un failure di runtime."},
        {"label": "Un difetto individuato in un prodotto di lavoro statico, rimovibile direttamente senza riproduzione", "next": "s3", "verdict": "best", "outcome": "Gestione corretta del rilievo statico", "explain": "Il testing statico individua direttamente difetti nei documenti o nel codice sorgente. Il debugging può correggere subito l'ambiguità senza riprodurre un evento di runtime."}
      ]
    },
    "s3": {
      "prompt": "Lo sviluppatore effettua il commit di una correzione che mantiene i coupon validi durante gli aggiornamenti di spedizione. Quale coppia di test va eseguita prima della distribuzione della patch?",
      "choices": [
        {"label": "Solo lo sviluppatore che segue localmente la riga modificata con un debugger", "verdict": "avoid", "outcome": "Si ferma al debugging senza conferma indipendente", "explain": "Il controllo locale con debugger conferma l'intenzione dello sviluppatore, non la preparazione alla release. Mancano il testing confermativo sulla build e il regression testing dei flussi di checkout correlati."},
        {"label": "Testing confermativo dello scenario originale, preferibilmente a cura dello stesso tester, e regression testing di imposte, totali di spedizione e gift card", "verdict": "best", "outcome": "Ciclo di test dopo la correzione completo", "explain": "Il testing confermativo verifica che il difetto originale sia stato eliminato; il regression testing controlla che la modifica dello stato del carrello non abbia danneggiato i calcoli vicini."}
      ]
    }
  }
}
```

## Applicare questa distinzione alla delivery del team

Prima di avviare i test di uno sprint o di una release, annota i due o tre obiettivi di testing prioritari nel piano o nelle note di avvio della story. Abbina controlli dinamici sulle build in esecuzione a controlli statici su specifiche e pull request. Mantieni chiaro il passaggio di consegne: tester e controlli automatizzati forniscono evidenze riproducibili dei failure, gli sviluppatori usano il debugging per trovare e rimuovere i difetti radice, quindi il testing confermativo e il regression testing valutano la build risultante prima dell'approvazione della release.
