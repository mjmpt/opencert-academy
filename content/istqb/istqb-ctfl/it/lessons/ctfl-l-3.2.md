---
id: ctfl-l-3.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.2]
lang: it
title: "Feedback e processo di revisione: attività, ruoli, tipi e fattori di successo"
summary: "Applicare pratiche di feedback precoce degli stakeholder, seguire le cinque attività generiche del processo di revisione, distinguere i sei ruoli principali, confrontare quattro tipi di revisione e riconoscere i fattori di successo."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Static Testing]
  - url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/about-pull-request-reviews
    title: "About pull request reviews (GitHub Docs)"
    checked: '2026-12-30'
    expect: [pull request, review, approve, request changes]
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [verification, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un nuovo avviso clinico progettato senza infermieri
Un team software ospedaliero realizza in tre sprint una schermata di avviso sul dosaggio dei farmaci, usando una vecchia specifica. Durante la dimostrazione, gli infermieri fanno notare che gli avvisi critici rossi sembrano identici alle normali notifiche sulle scorte e richiedono quattro clic per essere chiusi in emergenza. Poiché gli stakeholder non hanno dato riscontri durante la preparazione di mockup e prototipi, il team perde un intero ciclo di rilascio per rifare l'interfaccia e ripetere i test dei flussi normativi.
:::

## Vantaggi del feedback precoce e frequente degli stakeholder (FL-3.2.1)

Sviluppare software senza controlli regolari degli stakeholder espone il team a una catena prevedibile: esigenze fraintese, lavoro ingegneristico sprecato, rilavorazioni tardive, scadenze mancate, attriti nel team e talvolta cancellazione del progetto. Feedback precoce e frequente riduce la distanza tra ciò che il team presume e ciò che gli stakeholder chiedono davvero.

Quando gli stakeholder esaminano continuamente specifiche, wireframe, storie utente, contratti API e incrementi funzionanti nel SDLC, l'organizzazione ottiene vantaggi operativi concreti:

- **Problemi di qualità visibili prima**: difetti potenziali, casi limite mancanti e problemi d'usabilità emergono quando gli artefatti costano poco da modificare.
- **Meno incomprensioni sui requisiti**: il dialogo risolve le formulazioni ambigue, invece di lasciare spazio a supposizioni silenziose durante la codifica.
- **Adattamento più rapido ai cambiamenti**: cambiamenti di norme, priorità di mercato o aspettative dei clienti vengono assorbiti presto grazie a confronti frequenti.
- **Comprensione condivisa del prodotto**: sviluppatori e tester apprendono l'intento aziendale delle funzionalità, anziché trattare ogni ticket come una checklist isolata.
- **Attenzione a valore e rischio**: i riscontri indirizzano capacità ingegneristica limitata verso le funzioni di maggior valore e la mitigazione dei rischi più critici.

Il feedback funziona meglio con un ritmo regolare che con una singola approvazione a fine progetto. Nei contesti Agile, refinement del backlog, revisioni di sprint e rapide dimostrazioni dei mockup integrano revisioni formali di verifica per i prodotti regolamentati.

## Processo generico di revisione (FL-3.2.2)

Lo standard **ISO/IEC 20246** definisce un quadro flessibile con cinque attività. I team adeguano il rigore al contesto: una rapida revisione di pull request richiede pianificazione minima, mentre un'ispezione safety-critical esegue formalmente ogni fase con criteri di uscita e metriche documentati. Spesso i prodotti grandi vengono divisi in più cicli per aiutare i revisori a concentrarsi.

```oca-walkthrough
{
  "id": "ctfl-l-3-2-review-flow",
  "mode": "flow",
  "platform": "ISO/IEC 20246 Review Process",
  "title": "Cinque attività del processo generico di revisione",
  "caption": "Ogni revisione scala queste cinque attività sequenziali, dai controlli leggeri del team alle ispezioni formali.",
  "trademark": "ISTQB è un marchio registrato dell'International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata né approvata da ISTQB.",
  "nodes": [
    {"id": "plan", "label": "1. Pianificazione", "sub": "Ambito, obiettivi, criteri di uscita"},
    {"id": "init", "label": "2. Avvio della revisione", "sub": "Accesso, ruoli, prontezza"},
    {"id": "indiv", "label": "3. Revisione individuale", "sub": "Esaminare e registrare anomalie"},
    {"id": "comm", "label": "4. Comunicazione e analisi", "sub": "Discutere, classificare, decidere"},
    {"id": "fix", "label": "5. Correzione e rapporto", "sub": "Aggiornare artefatto e rapporto"}
  ],
  "steps": [
    {"label": "1. Pianificazione", "note": "Definire ambito, scopo, prodotto di lavoro, caratteristiche di qualità, aree di attenzione, criteri di uscita misurabili, standard di riferimento, impegno e calendario.", "activeNodes": ["plan"]},
    {"label": "2. Avvio della revisione", "note": "Verificare la prontezza prima di iniziare. Distribuire l'artefatto e i riferimenti, confermare i permessi di accesso e assicurarsi che ogni partecipante conosca il ruolo assegnato.", "activeNodes": ["init"]},
    {"label": "3. Revisione individuale", "note": "Ogni revisore ispeziona l'artefatto in autonomia con tecniche a checklist o basate su scenari e registra anomalie, raccomandazioni e domande.", "activeNodes": ["indiv"]},
    {"label": "4. Comunicazione e analisi", "note": "Poiché le anomalie registrate non sono automaticamente difetti confermati, i partecipanti discutono ogni punto, assegnano stato, responsabilità e azioni, quindi valutano qualità complessiva e seguito necessario.", "activeNodes": ["comm"]},
    {"label": "5. Correzione e rapporto", "note": "L'autore o responsabile corregge i difetti accettati, registra lo stato aggiornato, controlla i criteri di uscita e comunica risultati e metriche agli stakeholder.", "activeNodes": ["fix"]}
  ]
}
```

Nota la distinzione importante nella fase 4: **non tutte le anomalie registrate sono difetti reali**. Un revisore può sollevare una domanda dovuta a contesto mancante, una preferenza di stile innocua o un'interpretazione errata di una regola aziendale. Comunicazione e analisi distinguono i difetti reali dai falsi allarmi, assegnano chi deve intervenire e determinano se il prodotto supera i criteri d'uscita o necessita di un'altra revisione.

Nei flussi di pull request moderni si ritrova lo stesso ciclo, su scala ridotta. Aprire una pull request con ambito chiaro e requisiti collegati corrisponde a pianificazione e avvio; i commenti riga per riga sono la revisione individuale; le discussioni che richiedono modifiche classificano le anomalie; approvare dopo commit e controlli completati conclude correzione e rapporto.

:::predict Durante la revisione individuale di una specifica API di pagamento, tre revisori segnalano indipendentemente un paragrafo poco chiaro. Il verbalizzante dovrebbe registrarlo subito come tre difetti confermati?
No. Nella revisione individuale si registrano **anomalie, raccomandazioni e domande**. La conferma che un'anomalia sia un difetto avviene durante **comunicazione e analisi**: i duplicati vengono unificati e il team assegna stato, responsabile e azione necessaria.
:::

## Ruoli e responsabilità principali (FL-3.2.3)

Ruoli chiari evitano duplicazioni e silenzi imbarazzanti. Il programma CTFL v4.0 evidenzia sei ruoli centrali:

| Ruolo | Responsabilità principale | Distinzione |
|---|---|---|
| **Responsabile** | Decide che cosa revisionare, assegna tempo e budget, monitora i progressi e allinea la revisione alle priorità del progetto | Gestisce le risorse, non facilita la riunione |
| **Autore** | Crea il prodotto esaminato e corregge i difetti accettati dopo l'analisi | In un'ispezione formale non può essere leader né verbalizzante |
| **Moderatore (facilitatore)** | Gestisce la riunione, mantiene il focus, controlla i tempi e crea uno spazio sicuro per tutti | Gestisce le dinamiche senza dominare la critica tecnica |
| **Verbalizzante (registratore)** | Raccoglie le anomalie e documenta decisioni, azioni e nuove anomalie emerse nella riunione | Registra fatti, non dibatte sulle soluzioni |
| **Revisore** | Ispeziona il prodotto autonomamente e partecipa all'analisi come collega, esperto di dominio, tester o stakeholder | Porta una prospettiva di dominio, tecnica o utente |
| **Leader della revisione** | Ha la responsabilità operativa complessiva, sceglie i partecipanti e pianifica luogo e orario | Coordina logistica ed esecuzione complessiva |

ISO/IEC 20246 prevede ruoli più granulari e nei piccoli team una persona può coprirne più d'uno nelle revisioni informali. Le ispezioni formali separano deliberatamente le responsabilità: l'autore non è leader né verbalizzante, a tutela dell'obiettività e dell'accuratezza delle metriche.

## Confrontare i quattro tipi di revisione (FL-3.2.4)

Le revisioni spaziano da controlli informali alla scrivania a ispezioni documentate con rigore. La scelta dipende da obiettivi, modello SDLC, maturità del processo, complessità e criticità dell'artefatto, obblighi normativi, necessità di audit, risorse, rischi di dominio e cultura organizzativa. Lo stesso artefatto può essere revisionato due volte: informalmente durante la bozza iniziale e formalmente prima dell'approvazione di baseline.

| Tipo | Formalità | Leader tipico | Obiettivi | Preparazione e risultati |
|---|---|---|---|---|
| **Revisione informale** | Minima | Non richiesto, controllo tra colleghi | Rilevare anomalie in modo rapido e poco costoso | Nessun processo definito o risultato documentato obbligatorio |
| **Walkthrough** | Bassa o media | **Autore** | Valutare qualità, creare fiducia, istruire, raggiungere consenso, produrre idee, migliorare le capacità dell'autore e rilevare anomalie | Preparazione individuale facoltativa; spesso si registrano note o azioni |
| **Revisione tecnica** | Media o alta | **Moderatore**, con colleghi qualificati | Raggiungere consenso e decidere problemi tecnici, rilevando anomalie, valutando qualità e producendo idee | Preparazione individuale tipica; decisioni e difetti documentati |
| **Ispezione** | Massima | **Leader della revisione** formato o moderatore, **mai l'autore** | Rilevare il **massimo numero di anomalie**, valutare qualità, creare fiducia e raccogliere metriche per migliorare SDLC e processo | Tutte le cinque attività, criteri formali, registri e metriche obbligatori |

Punti distintivi spesso richiesti nel CTFL v4.0:

- I **walkthrough sono guidati dall'autore** e danno particolare rilievo alla spiegazione dell'artefatto e alla formazione dei partecipanti.
- Le **revisioni tecniche** coinvolgono colleghi competenti che cercano **consenso e decisioni tecniche** con un moderatore.
- Le **ispezioni** sono più formali, raccolgono **metriche di miglioramento del processo**, seguono ogni attività e vietano all'autore il ruolo di leader o verbalizzante.
- Le **revisioni informali** non hanno risultati documentati obbligatori né fasi rigide, quindi sono adatte a feedback rapidi come controlli di pair programming o bozze.

:::warning Non usare le revisioni per valutare le prestazioni individuali
Se i responsabili trasformano il numero di difetti rilevati in valutazioni personali, gli autori diventano difensivi, i revisori attenuano le critiche e i difetti importanti restano nascosti. Gli obiettivi delle revisioni devono riguardare solo il **miglioramento del prodotto e del processo**, mai la valutazione dei dipendenti.
:::

## Fattori di successo delle revisioni efficaci (FL-3.2.5)

Seguire una checklist di attività non garantisce da solo una revisione utile. I team efficaci rinforzano nove fattori:

1. **Obiettivi chiari e criteri d'uscita misurabili**: chiarire il risultato richiesto, per esempio nessun difetto critico aperto, senza includere la valutazione dei dipendenti.
2. **Scelta del tipo adeguato**: adattare formalità a obiettivi, prodotto, rischio, partecipanti e contesto, evitando ispezioni pesanti per modifiche banali.
3. **Parti di revisione ridotte**: suddividere grandi specifiche o modifiche al codice, così i revisori restano concentrati.
4. **Feedback utilizzabile ad autori e stakeholder**: chiudere presto il ciclo per imparare dai risultati e migliorare gli artefatti successivi.
5. **Tempo sufficiente per prepararsi**: proteggere il tempo per la revisione individuale; senza preparazione, le riunioni diventano letture lente di gruppo.
6. **Sostegno attivo della direzione**: assegnare ore reali alle revisioni e rispettare i blocchi di rilascio se i criteri non sono soddisfatti.
7. **Cultura organizzativa di supporto**: rendere la revisione una pratica normale di apprendimento, in cui porre domande è sicuro e costruttivo.
8. **Formazione sui ruoli**: preparare moderatori alla facilitazione, verbalizzanti alla registrazione e revisori a tecniche di lettura strutturata.
9. **Facilitazione competente**: mantenere discussioni costruttive, a tempo e orientate alle soluzioni, evitando dibattiti di progettazione senza focus.

:::exam-lens Trappole frequenti nel capitolo 3.2 CTFL v4.0
- Associa **guidato dall'autore** a **walkthrough**, **consenso su un problema tecnico con colleghi competenti** a **revisione tecnica** e **massimo rilevamento più metriche e separazione dei ruoli** a **ispezione**.
- Distingui le responsabilità: il **responsabile** decide che cosa revisionare e assegna risorse; il **leader** sceglie i partecipanti e pianifica la logistica; il **moderatore** facilita la riunione; il **verbalizzante** registra anomalie e decisioni.
- Sono false le risposte secondo cui le revisioni valutano le prestazioni degli sviluppatori, la preparazione individuale è obbligatoria per un walkthrough o ogni anomalia registrata va corretta subito senza analisi.
- Ricorda l'ordine esatto delle cinque attività: **pianificazione**, **avvio della revisione**, **revisione individuale**, **comunicazione e analisi**, **correzione e rapporto**.
:::
