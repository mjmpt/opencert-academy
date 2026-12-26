---
id: pmp-l-prc-7
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: it
title: "Pianificare e ottimizzare la qualità: requisiti e processi"
summary: "Raccolga i requisiti di qualità, pianifichi processi e strumenti di qualità ed esegua il piano qualità."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario di progetto
Un fornitore di dispositivi medici lancia una dashboard di reporting alimentata da strumenti di laboratorio. Gli ospedali curano soprattutto i flag di accuratezza dei risultati e le tracce di audit. I regolatori curano record di calibrazione e cronologia modifiche. I clinici curano il tempo di turnaround dal campione al report leggibile. La prima release passa i test funzionali eppure due ospedali la rifiutano: i flag sono visualizzati nella convenzione colore sbagliata e la traccia di audit non può ricostruire chi ha emendato un risultato. Il lead qualità deve raccogliere requisiti di qualità per stakeholder, pianificare processi e strumenti che catturino tali fallimenti prima dell'accettazione ospedaliera ed eseguire il piano come sistema operativo invece che fase di test alla fine.
:::

## Requisiti di qualità e processi adatti allo scopo

### I requisiti di qualità vengono da ciascuno stakeholder separatamente

**I requisiti di qualità vengono da ciascuno stakeholder separatamente**: I requisiti di qualità dichiarano le caratteristiche che un consegnabile deve avere e gli standard che deve soddisfare, raccolti per gruppo di stakeholder perché giudicano attributi diversi. Gli ospedali richiedono flag di accuratezza nella loro convenzione colore e tracce di audit complete. I regolatori richiedono tracciabilità della calibrazione e record controllati delle modifiche. I clinici richiedono turnaround entro minuti definiti. Raccoglierli come un unico obiettivo misto di soddisfazione utente avrebbe mancato ogni causa di rifiuto, poiché ciascun requisito vive con un responsabile diverso. Ogni requisito registra la sua fonte, standard o clausola dove applicabile, misura e punto di accettazione. Requisiti raccolti così convertono la qualità da aspirazione vaga in criteri contro cui sia il piano di test sia l'accettazione ospedaliera possono agire.

Valuti i requisiti raccolti in base al fatto che ciascuno porti una fonte stakeholder, uno standard dove si applica e un criterio misurabile.

### La qualità è pianificata nei processi, non collaudata alla fine

**La qualità è pianificata nei processi, non collaudata alla fine**: Pianificare la qualità seleziona i processi e strumenti che prevengono i difetti e li rilevano efficientemente: review progettuali per convenzioni flag, verifica automatizzata traccia di audit, gate di calibrazione legati alla release e regole di campionamento per misura del turnaround. I fallimenti della dashboard condividono un modello: entrambi erano rilevabili presto per processo, review convenzione colore in fase di progettazione e test di ricostruzione traccia di audit durante la costruzione, a frazione del costo di rifiuto ospedaliero. La selezione dei processi pesa il costo dei difetti a ogni fase. Gli strumenti di prevenzione costano tempo di analista. Gli strumenti di rilevamento costano tempo di esecuzione. I fallimenti costano fiducia ospedaliera e rilavorazione sotto penalità contrattuali. Il piano alloca sforzo dove il costo totale della qualità cade, non dove punta l'abitudine di test.

Valuti il piano qualità in base al fatto che ogni requisito principale si mappi a un processo di prevenzione o rilevamento prima che la costruzione termini.

### Strumenti e tecniche corrispondono al modo di fallimento

**Strumenti e tecniche corrispondono al modo di fallimento**: Gli strumenti di qualità sono scelti per il fallimento che affrontano. Le check sheet quantificano errori dei flag per clinica. L'analisi causa effetto struttura perché la ricostruzione di audit è fallita. I grafici di controllo tracciano la variazione del turnaround per ora. I diagrammi di flusso rendono visibile il percorso di emendamento così che il passo di audit mancante sia ovvio. Il lead resiste alla moda degli strumenti e registra il motivo per selezione nel piano qualità: questo strumento, per questo requisito, produce questa prova a questo gate. L'output degli strumenti alimenta decisioni. Un grafico di controllo che mostra varianza del turnaround concentrata in un turno strumento innesca review del personale, che è gestione qualità che produce cambiamento operativo invece di archiviare grafici.

Valuti la selezione degli strumenti in base al fatto che ogni strumento nomini un modo di fallimento e la decisione che il suo output informa.

### Eseguire il piano produce prove ai gate

**Eseguire il piano produce prove ai gate**: Eseguire significa svolgere i processi pianificati e produrre prove a ciascun gate: record di review con azioni chiuse, risultati test di ricostruzione di audit, approvisionamenti di gate calibrazione legati alle versioni release. Le review continue di qualità durante la costruzione catturano presto la deriva e i controlli di conformità regolamentare corrono rispetto alle clausole standard raccolte in pianificazione. La dashboard ri rilasciata passa l'accettazione ospedaliera perché le prove della review convenzione flag e i risultati di ricostruzione di audit arrivano con la costruzione, non come promesse. La disciplina delle prove protegge anche il team: quando un ospedale interroga un emendamento di risultato mesi dopo, le prove di traccia di audit prodotte durante l'esecuzione rispondono in minuti invece di innescare un'indagine.

Valuti l'esecuzione in base al fatto che esista prova di gate per requisito, datata e collegata alla release che ha approvato.

## Costruire qualità invece di ispezionare tardi

Pianifichi la qualità per la dashboard per requisiti stakeholder, selezione processi, strumenti e prove ai gate.

1. Raccoglia requisiti di qualità per gruppo stakeholder con fonte, standard, misura e punto di accettazione.
2. Mappi ogni requisito a processi di prevenzione e rilevamento con costi di fase considerati.
3. Selezioni strumenti per modo di fallimento e registri la decisione che ogni output di strumento deve informare.
4. Costruisca prove di gate nel processo di release: review chiuse, test di ricostruzione, approvazioni calibrazione.
5. Esegua la review convenzione flag e il test di ricostruzione di audit sulla costruzione corrente e registri i findings.
6. Riemetta agli ospedali con prove di gate collegate alla versione release per accettazione.

```text
evidenze gate quality plan (estratto)
convenzione flag: design review firmata, 2 difetti colore corretti prima del build
audit trail: test ricostruzione 40 su 40 modifiche tracciate, evidenza collegata a release 2.1
calibrazione: record gate per strumento, release bloccata fino al completamento
turnaround: control chart per ora, varianza ricondotta al personale turno notte
accettazione: ospedali accettano la release con evidence pack
```

Le prove di gate mostrano qualità eseguita durante la costruzione invece che asserita dopo. La review dei flag ha catturato la convenzione colore in fase di progettazione, dove la correzione è costata ore invece di un rifiuto ospedaliero. Il collaudo di ricostruzione dimostra il requisito di audit con un conteggio, non un'opinione. Collegare le prove alla release 2.1 permette che dopo una query ospedaliera sia data risposta rispetto alla build esatta che ha prodotto il risultato contestato.

| Requisito | Processo | Prova di gate |
|---|---|---|
| Convenzione flag | Review progettuale | Review firmata, avarie chiuse |
| Traccia di audit | Test di ricostruzione | 40 di 40 tracciati |
| Calibrazione | Gate di release | Approvazione per strumento |

## Trappole pratiche nella consegna

- **Qualità come collaudo finale.** Difetti rilevabili in progettazione diventano rifiuti ospedalieri a costo massimo.
- **Obiettivi di qualità misti.** Un unico desiderio di soddisfazione nasconde i criteri per stakeholder che falliscono davvero l'accettazione.
- **Selezione strumenti per moda.** Grafici senza modo di fallimento o decisione in mente diventano esercizi di archiviazione.
- **Prove promesse dopo.** Rivendicazioni di gate senza record datati che collegano versioni build collassano alla prima query.
- **Review senza chiusura.** Findings registrati e ignorati insegnano ai team che i gate di qualità sono teatro.

:::predict Un team cattura decine di difetti critici durante il test finale di accettazione utente subito prima del go-live, spostando il lancio indietro di tre settimane. Quale cambio di qualità previene il ripetersi?
Passi da **ispezione tardiva** a **prevenzione integrata**: criteri di accettazione chiari, test unitari/integrazione automatizzati, peer review, gate di integrazione continua e audit di qualità continui che confermano che i processi sono seguiti.
:::

:::warning Il grado non è qualità
Un **grado** basso (un insieme di funzionalità basilare per utenti attenti al budget) è del tutto accettabile se concordato in anticipo; una **qualità** bassa (bug, crash, requisiti mancati) non è mai accettabile a nessun livello di grado.
:::

### Integrare la qualità nelle release iterative

Nei progetti agili e ibridi, mantenga la **Definition of Done** esplicita e non negoziabile in ogni sprint. Controlli di regressione automatizzati, peer review, scansioni di sicurezza e test di accessibilità catturano difetti mentre le correzioni restano economiche, proteggendo sia cadenza di rilascio sia fiducia del cliente.

### Trasformare i due findings di rifiuto ospedaliero in gate di release

Il lead qualità dovrebbe prima convertire le dichiarazioni di rifiuto in requisiti testabili indipendentemente. Il requisito sui flag ospedalieri deve nominare la convenzione colore approvata, definire il significato di ciascuno stato e identificare qualunque rappresentazione di accessibilità o report stampato che debba restare non ambigua. Clinici e rappresentanti ospedalieri dovrebbero approvare una schermata e un report campione prima che l'implementazione proceda. Il requisito di audit dovrebbe definire quali emendamenti di risultato sono registrati, quale identità utente è catturata, il timestamp e il valore precedente conservati e chi può recuperare la cronologia. Gli obblighi di calibrazione e cronologia modifiche dei regolatori restano requisiti separati con fonti tracciabili. Non inferisca che un flag visivamente corretto provi il risultato sottostante o la sua auditabilità.

Costruisca una traccia da ciascun requisito al suo processo, test, responsabile e prova di release. Una review progettuale controlla la mappatura colori prima che l'interfaccia sia costruita. Un account di test esegue allora un emendamento controllato e verifica che il record di audit possa ricostruire attore, ora, vecchio valore, nuovo valore e motivazione richiesti dalla specifica approvata. I controlli di calibrazione dovrebbero usare il record corrente di ciascuno strumento e bloccare la release quando un record richiesto è assente o scaduto. Il tempo di turnaround dovrebbe essere misurato dall'evento campione concordato al report leggibile, con fonte temporale ed esclusioni fissate in anticipo. Se due ospedali usano convenzioni diverse, il lead qualità deve risolvere il requisito con gli stakeholder invece di fare una supposizione locale.

L'estratto esistente fornisce un gate utile: 40 emendamenti su 40 sono stati tracciati per la release 2.1 e il record di calibrazione esiste per strumento. Quei fatti supportano l'accettazione solo se la popolazione di test copre i percorsi di emendamento richiesti e i record sono collegati a quella release esatta. Un conteggio superato senza casi di test, ambiente, esclusioni e disposizione dei difetti è prova debole. Allo stesso modo, "due difetti di colore corretti" necessita di un record di review chiuso e un retest di ciascuno stato interessato. Il lead qualità dovrebbe conservare risultati falliti e superati, revisore, data, identificatore build e qualunque deviazione approvata, così che un altro revisore possa riprodurre la decisione.

Prima di riemettere, esegua la suite di accettazione concordata con rappresentanti ospedalieri o loro delegati autorizzati. Il gate di release dovrebbe fallire se qualunque stato di flag obbligatorio è mappato in modo errato, qualunque emendamento richiesto non può essere ricostruito o manca prova di calibrazione. Un grafico di turnaround può rivelare variazione del turno notturno, ma non rinuncia a un limite contrattuale individuale. Se il turno notturno è la causa, assegni un'azione di personale o processo e ripeta la misura dopo il cambiamento. L'accettazione ospedaliera segue un pacchetto di prove completo legato alla build, non una promessa di fornire record dopo. Dopo il rilascio, tracci i trend di difetti e risultati di turnaround per strumento, sito e turno; usi il trend per rivedere il processo solo tramite controllo modifiche approvato.

:::exam-lens Che cosa verifica l'ECO di luglio 2026
- Raccolga requisiti di qualità per stakeholder con standard e criteri misurabili.
- Pianifichi processi di prevenzione e rilevamento corrispondenti al costo dei difetti per fase.
- Selezioni strumenti per modo di fallimento, ciascuno legato a una decisione che il suo output informa.
- Esegua con prove datate di gate collegate alla versione release approvata.
:::
