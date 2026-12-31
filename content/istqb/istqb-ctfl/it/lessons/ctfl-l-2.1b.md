---
id: ctfl-l-2.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: it
title: "Test shift left e retrospettive per il miglioramento continuo"
summary: "Applicare pratiche concrete di shift left per rilevare prima i difetti nel SDLC, valutare l'impegno iniziale rispetto ai risparmi successivi e condurre retrospettive produttive per migliorare test e sviluppo."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: [continuous delivery, regular intervals, reflect]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide (Schwaber & Sutherland)"
    checked: '2026-12-30'
    expect: [Sprint Retrospective, empirical, Scrum Team]
  - url: https://dora.dev/capabilities/trunk-based-development/
    title: "Trunk-Based Development (DORA)"
    checked: '2026-12-30'
    expect: [trunk-based development, continuous integration]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Corsa finale a BrightCart Logistics
Ogni trimestre il rilascio di BrightCart Logistics segue lo stesso schema estenuante: quattro settimane sui requisiti senza tester, sei settimane di codifica e dieci giorni frenetici per i test prima del lancio. In prossimità dell'approvazione emergono incompatibilità critiche negli schemi e casi limite di magazzino mancanti, che richiedono straordinari e ritardi. Le retrospettive successive al rilascio si concludono con promesse vaghe come "dovremmo comunicare meglio" e nessun seguito concreto. Anticipare i test e strutturare retrospettive basate su evidenze interrompe entrambi i cicli.
:::

## Che cosa significa davvero shift left

L'approccio **shift left** sposta le attività di test verso fasi più precoci del ciclo tradizionale, da requisiti a progettazione, implementazione, test e rilascio. Invece di attendere una build completa, la valutazione della qualità inizia quando si prepara ciascun artefatto.

Shift left **non** significa saltare o eliminare i livelli tardivi, come i test di sistema o di accettazione. Significa ridurre le rilavorazioni costose facendo emergere lacune dei requisiti, difetti di progettazione e bug d'integrazione quando correggerli costa ancora poco. L'investimento iniziale in formazione, collaborazione e automazione può aumentare, ma diminuiscono i difetti che altrimenti si propagherebbero a codice, script di test e incidenti di produzione.

### Pratiche shift left concrete

1. **Revisionare le specifiche con una prospettiva di test**: prima di scrivere codice, i tester esaminano storie utente, PRD e contratti API per eliminare ambiguità, contraddizioni, casi anomali mancanti e formulazioni non verificabili come "veloce" o "gestisce correttamente gli errori".
2. **Preparare i test prima del codice**: definire prima condizioni di test, controlli di accettazione eseguibili e test unitari, con TDD, ATDD o BDD, verifica presto la comprensione comune e dà al codice aspettative chiare.
3. **Usare CI/CD**: controlli rapidi automatizzati di unità, contratti e analisi statica su commit frequenti al trunk rilevano regressioni in minuti anziché settimane.
4. **Completare l'analisi statica prima dei test dinamici**: eseguire automaticamente lint, type checker, scansioni SAST e controlli delle dipendenze nell'IDE o nella pull request per eliminare difetti prevedibili prima di avviare l'ambiente.
5. **Anticipare i test non funzionali ai componenti**: misurare budget di risposta, memoria, piani SQL e autorizzazioni nei test iniziali dei componenti o delle API, evitando colli di bottiglia architetturali difficili da correggere dopo l'integrazione.

| Area | Abitudine tradizionale tardiva | Abitudine shift left | Effetto sul costo dei difetti |
|---|---|---|---|
| **Qualità dei requisiti** | Passare specifiche vaghe allo sviluppo e scoprire problemi nell'UAT | Revisione congiunta della verificabilità durante la stesura | Correggere ambiguità in minuti senza riscrivere codice |
| **Creazione dei test** | Scrivere test solo dopo il blocco funzionale | Definire casi e condizioni prima dell'implementazione (TDD/ATDD/BDD) | Evitare incomprensioni logiche prima del codice |
| **Analisi statica** | Eseguire una scansione di sicurezza o lint per rilascio | Automatizzare controlli nell'IDE e in ogni pull request | Rimuovere bug evidenti prima del merge o dell'esecuzione |
| **Controlli non funzionali** | Eseguire test di carico giorni prima del rilascio | Inserire benchmark dei componenti e controlli dei piani query in CI | Individuare limiti di scala prima di riprogettare il sistema |
| **Riscontri d'integrazione** | Unire mensilmente rami di funzionalità longevi | Testare continuamente in CI piccoli commit sul trunk | Isolare una modifica problematica in un commit piccolo |


BrightCart anticipa controlli statici, test-first, automazione CI e verifiche non funzionali, poi chiude il ciclo con la retrospettiva. Ogni passaggio porta le evidenze alle attività successive e riporta gli apprendimenti alla preparazione dei requisiti.

### Walkthrough interattivo: ciclo di feedback shift left

BrightCart anticipa controlli statici, test-first, automazione CI e verifiche non funzionali, poi chiude il ciclo con la retrospettiva.

```oca-walkthrough
{
  "id": "ctfl-l-2-1b-shiftleft",
  "mode": "flow",
  "title": "Test shift left e ciclo di feedback continuo",
  "caption": "Controlli di qualità anticipati riducono le rilavorazioni tra requisiti, progettazione, codifica, integrazione CI e retrospettive di rilascio.",
  "trademark": "Schema illustrativo conforme alla terminologia del programma ISTQB CTFL v4.0.1. OpenCert Academy è un progetto indipendente, non affiliato né approvato da ISTQB.",
  "nodes": [
    {"id": "req", "label": "1. Bozza delle specifiche", "sub": "Revisione della verificabilità"},
    {"id": "tfirst", "label": "2. Progettazione test-first", "sub": "TDD / ATDD / BDD"},
    {"id": "static", "label": "3. Controlli statici", "sub": "Lint, SAST, revisione PR"},
    {"id": "ci", "label": "4. Gate CI rapidi", "sub": "Unità + controlli NFR anticipati"},
    {"id": "sys", "label": "5. Sistema e UAT", "sub": "E2E, esplorativi, valore"},
    {"id": "retro", "label": "6. Retrospettiva", "sub": "Riportare gli apprendimenti a monte"}
  ],
  "steps": [
    {"label": "Revisionare le specifiche prima del codice", "note": "Tester e responsabili di prodotto eliminano regole di magazzino ambigue e percorsi d'errore mancanti dalle bozze delle storie utente.", "activeNodes": ["req"]},
    {"label": "Scrivere test prima del codice", "note": "Definire test unitari, scenari Given/When/Then e aspettative dei contratti API, così l'implementazione mira a comportamenti chiari.", "activeNodes": ["tfirst", "req"]},
    {"label": "Controllare staticamente le pull request", "note": "Eseguire type checker, lint, scanner SAST e revisioni tra pari prima del merge, evitando che difetti entrino negli ambienti dinamici.", "activeNodes": ["static"]},
    {"label": "Eseguire CI rapida e controlli NFR anticipati", "note": "Verificare comportamento dei componenti, contratti d'integrazione e limiti di base di latenza e memoria a ogni commit sul trunk.", "activeNodes": ["ci"]},
    {"label": "Convalidare la prontezza dell'intero sistema", "note": "Concentrare test di sistema, sessioni esplorative e accettazione utente sui flussi reali, non sulla ricerca di errori di codifica elementari.", "activeNodes": ["sys"]},
    {"label": "Riportare a monte i miglioramenti della retrospettiva", "note": "Trasformare difetti sfuggiti e colli di bottiglia in aggiornamenti concreti di modelli, checklist o gate CI per il ciclo seguente.", "activeNodes": ["retro", "req"]}
  ]
}
```

:::exam-lens Riconoscere il compromesso dello shift left
L'esame CTFL può chiedere gli svantaggi o le condizioni necessarie: lo shift left può richiedere più formazione, lavoro e costi nelle fasi iniziali. Servono accordo degli stakeholder e preparazione del team, per esempio coinvolgere presto i tester e aiutare gli sviluppatori ad adottare test-first. Nel complesso del SDLC, però, può ridurre tempi e costi.
:::

## Retrospettive come motore di miglioramento

Raramente un team applica lo shift left alla perfezione fin dal primo sprint. Una **retrospettiva** trasforma i risultati reali del progetto in miglioramenti misurabili sia dei processi di sviluppo sia di quelli di test.

I team svolgono retrospettive di norma alla fine di un'iterazione, come la Sprint Retrospective, a una tappa di rilascio, al completamento del progetto o quando emerge un'esigenza, per esempio dopo un grave incidente in produzione. CTFL considera utili le retrospettive in ogni ciclo di vita, non solo in Scrum.

### Che cosa esaminare

Per non ridursi a uno scambio di lamentele vaghe, tester, sviluppatori, architetti, responsabili di prodotto, analisti aziendali e operation verificano fatti concreti con tre domande:

- **Che cosa è andato bene e va mantenuto?** Pratiche che hanno rilevato difetti presto o accelerato consegne affidabili.
- **Che cosa non è andato bene e va migliorato?** Colli di bottiglia, ambienti instabili, requisiti omessi e consegne affrettate.
- **Come attueremo miglioramenti concreti e conserveremo i successi?** Assegnando responsabili, scadenze e segnali misurabili.

Le retrospettive si basano su **evidenze empiriche**: tassi di superamento CI, difetti sfuggiti, tempi di revisione e registri dei guasti degli ambienti sostituiscono le supposizioni. Ogni azione deve essere registrata, avere un responsabile ed essere riesaminata alla retrospettiva successiva.

### Vantaggi per i test

1. **Maggiore efficacia ed efficienza**: mettere in quarantena o riscrivere test instabili, trasformare checklist manuali lente in controlli CI rapidi e rimuovere test ridondanti.
2. **Testware di qualità superiore**: mantenere accurati e gestibili piani, script, modelli di difetto e fixture.
3. **Più coesione e apprendimento**: sviluppatori, tester e operation condividono prospettive senza colpevolizzare persone, facendo emergere presupposti nascosti.
4. **Base di test migliore**: ambiguità ricorrenti nelle specifiche spingono a rafforzare i criteri di Definition of Ready prima della codifica.
5. **Collaborazione migliore tra sviluppo e test**: azioni condivise allineano controlli delle pull request, aspettative di revisione e responsabilità degli ambienti.

:::predict Nell'ultima retrospettiva di BrightCart, il 40% dei bug di magazzino sfuggiti deriva da regole poco chiare sulle "spedizioni parziali di pallet". Confronta queste azioni: (A) "I tester devono fare più attenzione nel prossimo sprint." (B) "Aggiungere un esempio di spedizione parziale al modello delle storie e invitare QA al refinement del backlog da martedì; verificare i bug sfuggiti dopo 2 sprint." Quale rispetta la guida CTFL?
**La scelta B.** Una retrospettiva efficace trasforma evidenze sulla causa radice in miglioramenti specifici, assegnati e misurabili, aggiornando i criteri di preparazione e il refinement e seguendone i risultati. La scelta A attribuisce responsabilità senza modificare il processo.
:::

:::warning Senza seguito si perde fiducia nella retrospettiva
Se gli stessi guasti degli ambienti o test CI instabili ricompaiono senza che le azioni assegnate vengano completate, i partecipanti smettono di parlare con sincerità. Limita ogni ciclo a **una o tre migliorie ad alto impatto con responsabile assegnato** e rendi visibili i progressi prima di aggiungerne altre.
:::

## Combinare shift left e retrospettive

Lo **shift left** avvicina la rete di rilevamento dei difetti al luogo in cui avvengono gli errori; le **retrospettive** riparano e regolano quella rete dopo ogni iterazione. Combinando revisioni precoci delle specifiche, collaborazione test-first, controlli statici automatizzati e gate CI rapidi con retrospettive disciplinate, senza colpe e basate su evidenze, BrightCart può trasformare le corse finali caotiche in cicli di consegna regolari e ripetibili.
