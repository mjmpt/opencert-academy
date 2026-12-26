---
id: pmp-l-prc-2b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-2]
lang: it
title: "Sviluppare e gestire l'ambito: scomposizione e controllo"
summary: "Scomponga l'ambito in pacchetti di lavoro gestibili e controlli l'ambito fino all'accettazione."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%", "Business Environment 26%"]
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
La baseline di ambito della cartella clinica è firmata, eppure la pianificazione della consegna si blocca. Il modulo note da solo contiene registrazione del triage, supporto alla prescrizione e generazione lettere, stimato da tre team con tre totali diversi. I responsabili delle cliniche non possono dire cosa sarà utilizzabile al primo go live perché l'ambito vive come paragrafi, non come pezzi consegnabili. Il responsabile del progetto deve scomporre l'ambito concordato in una struttura di scomposizione del lavoro con un dizionario, allineare i pacchetti di lavoro a proprietà del team e stime e stabilire un controllo che verifichi l'ambito consegnato rispetto alla baseline in accettazione.
:::

## Scomposizione dell'ambito e controllo dei cambiamenti

### La scomposizione converte la prosa di ambito in pezzi consegnabili

**La scomposizione converte la prosa di ambito in pezzi consegnabili**: Una struttura di scomposizione del lavoro scompone l'ambito concordato in componenti orientati ai consegnabili gestibili finché ciascun pezzo può essere stimato, assegnato e verificato. La registrazione si scompone in abbinamento pazienti, cattura del consenso e check in della visita. Le note si scompongono nelle tre sottofunzioni stimate diversamente dai team, il che espone immediatamente che la generazione lettere dipende da modelli di riferimento esclusi. La scomposizione rispetta la baseline: i pezzi fuori dall'ambito concordato restano fuori, per quanto convenienti. L'orientamento ai consegnabili conta perché le sole attività nascondono output mancanti. Un ramo che termina in un nome che lo sponsor può accettare è verificabile. Un ramo che termina in un verbo come progettare è teatro di avanzamento finché il suo output appare.

Valuti una scomposizione in base al fatto che ogni pezzo più basso nomini un consegnabile che può essere accettato o misurato completo.

### Il dizionario rende inequivocabile ciascun pacchetto

**Il dizionario rende inequivocabile ciascun pacchetto**: Ciascun elemento di scomposizione porta una voce di dizionario: descrizione, consegnabili, responsabile, stime, assunzioni e criteri di accettazione. La voce di dizionario per le note cliniche dichiara quali tipi di nota, quali allarmi di prescrizione e quali modelli, risolvendo la disputa dei tre totali dando agli stimatori lo stesso confine. La disciplina del dizionario assegna anche la proprietà, ponendo fine al modello in cui tutti contribuiscono e nessuno consegna. Quando nascono domande di ambito in costruzione, il dizionario risponde prima e le riunioni dopo. Mantenere concise ma complete le voci di dizionario è una competenza: troppo sottili e l'ambiguità sopravvive, troppo spesse e il mantenimento collassa sotto il suo peso alla prima modifica.

Valuti il dizionario in base al fatto che due stimatori che leggano una voce producano stime compatibili.

### Il roll up collega i pacchetti a costo, programmazione e accettazione

**Il roll up collega i pacchetti a costo, programmazione e accettazione**: I pacchetti di lavoro si consolidano in conti di controllo che portano budget, milestone di programmazione e controlli di qualità, collegando l'ambito al piano integrato della lezione precedente. Il budget del pacchetto note si consolida nel conto di controllo del flusso clinico, la cui milestone gate propone il primo go live. Il roll up espone lacune: un pacchetto con costo ma senza milestone, o una milestone senza pacchetto proprietario, segnala un errore di scomposizione mentre la correzione è economica. Anche i criteri di accettazione viaggiano verso l'alto, così l'accettazione dello sponsor a livello di conto di controllo poggia su criteri di pacchetto che i team hanno già verificato. Ambito, spesa e dimostrazione sono allora una struttura invece di tre documenti riconciliati per speranza.

Valuti il roll up in base al fatto che ogni pacchetto si colleghi verso l'alto a budget, milestone e criteri di accettazione.

### Il controllo di ambito verifica la consegna rispetto alla baseline

**Il controllo di ambito verifica la consegna rispetto alla baseline**: Controllare significa confrontare il lavoro consegnato con l'ambito concordato in punti definiti, non solo alla riunione finale di accettazione. Le review di pacchetto ai gate del flusso clinico confermano che ciascun consegnabile esiste, funziona e corrisponde ai criteri del dizionario. Le lacune diventano lavoro correttivo dentro l'ambito o richieste di modifica fuori, valutate e decise. La dipendenza della generazione lettere emerge qui: i modelli stanno nella lista esclusioni, così le note vanno live con lettere digitate dalla clinica e la funzionalità di riferimento entra come opzione valutata di fase due. Il controllo previene la sostituzione silenziosa di consegnabili quasi sufficienti, che gli sponsor scoprono al go live quando la sostituzione è più costosa.

Valuti il controllo in base al fatto che l'accettazione di pacchetto avvenga ai gate rispetto ai criteri del dizionario, prima che il go live ne dipenda.

## Prevenire lo scope creep silenzioso

Scomponga l'ambito della cartella clinica in pacchetti, scriva il dizionario ed esegua la prima review di controllo al gate.

1. Scomponga l'ambito concordato in componenti orientati ai consegnabili fino a pacchetti stimabili, assegnabili, verificabili.
2. Scriva una voce di dizionario per pacchetto: consegnabili, responsabile, stima, assunzioni, criteri di accettazione.
3. Consolidi i pacchetti in conti di controllo con budget, milestone e gate di qualità e verifichi totali orfani.
4. Risolva la disputa di stima delle note ristimando dal confine unico del dizionario.
5. Esegua review ai gate confrontando i pacchetti consegnati con i criteri del dizionario, registrando le lacune come lavoro correttivo o modifiche.
6. Valuti la funzionalità esclusa delle lettere di riferimento come opzione di fase due con impatto su costo e programmazione.

```text
roll-up work breakdown (estratto)
1.1 registrazione: matching, consenso, check-in, owner clinic ops, milestone settimana 20
1.2 note cliniche: record triage, supporto prescrizione, lettere digitate, owner clinical lead
correzioni dictionary del confine, stima rivista da 3 totali team a 1
control account 1: budget 1.4m, gate per accettazione note settimana 26
dipendenza esclusa: template referral fuori scope, opzione phase 2 stimata 180k
```

La scomposizione espone la dipendenza nascosta tra note e modelli di riferimento esclusi prima che la costruzione vi si impegni. Un confine unico di dizionario sostituisce tre stime incompatibili, che è il guadagno pratico della scomposizione. La riga del conto di controllo collega ambito a denaro e a un gate datato, così lo sponsor può vedere a cosa l'accettazione del pacchetto note impegna il budget. L'opzione valutata di fase due mantiene onestamente viva la funzionalità esclusa invece di introdurla furtivamente.

| Pacchetto | Consegnabile | Test di accettazione |
|---|---|---|
| Check in registrazione | Flusso di check in operativo | Tempo di coda misurato in clinica |
| Supporto prescrizione | Insieme di allarmi live | Registro allarmi riesaminato dai clinici |
| Lettere digitate | Lettera dalle note | Lettere campione approvate |

## Errori comuni da evitare

- **Scomporre per attività.** I rami verbali riportano sforzo mentre i consegnabili silenziosamente non appaiono mai.
- **Scomposizione senza dizionario.** Pacchetti ambigui riproducono la disputa di stima a ogni livello.
- **Pacchetti non collegati verso l'alto.** Budget o milestone orfani dall'ambito segnalano errori di scomposizione.
- **Accettazione solo alla fine.** Le sostituzioni scoperte al go live costano multipli delle scoperte ai gate.
- **Introdurre furtivamente elementi esclusi.** Le dipendenze da pezzi fuori ambito devono emergere come modifiche o opzioni.

```oca-lab
{
  "id": "pmp-l-prc-2b-scope-creep",
  "type": "branch",
  "title": "Rispondere a una richiesta di ambito non approvata",
  "prompt": "Scelga l'azione disciplinata per proteggere la baseline di ambito.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "start": "sc1",
  "nodes": {
    "sc1": {
      "prompt": "Durante i test, un responsabile di dipartimento chiede direttamente a uno sviluppatore di aggiungere un nuovo formato di export non nella WBS approvata. Che cosa dovrebbe fare il project manager?",
      "choices": [
        {
          "label": "Registrare una richiesta di cambiamento formale e valutare impatti su programmazione, costo, qualità e rischio",
          "next": "sc2",
          "verdict": "best",
          "outcome": "Baseline di ambito protetta",
          "explain": "Valuti ogni cambiamento post-baseline tramite controllo integrato dei cambiamenti prima di modificare il lavoro."
        },
        {
          "label": "Approvarlo verbalmente perché lo sviluppatore dice che richiede solo un giorno",
          "verdict": "avoid",
          "outcome": "Incoraggia scope creep silenzioso",
          "explain": "Aggiunte laterali non valutate si accumulano in milestone mancate e test non a budget."
        }
      ]
    },
    "sc2": {
      "prompt": "Il Change Control Board approva il nuovo formato di export. Che cosa deve accadere prima che gli sviluppatori inizino a programmare?",
      "choices": [
        {
          "label": "Aggiornare baseline di ambito, WBS, programmazione, costo e notificare gli stakeholder interessati",
          "verdict": "best",
          "outcome": "Esecuzione sincronizzata",
          "explain": "Aggiornare baseline e record assicura che tutti misurino i progressi rispetto alla nuova verità approvata."
        },
        {
          "label": "Dire agli sviluppatori di iniziare subito e sistemare i documenti alla chiusura",
          "verdict": "avoid",
          "outcome": "Crea deriva della baseline",
          "explain": "Baseline obsolete invalidano metriche di earned value e reporting agli stakeholder."
        }
      ]
    }
  }
}
```

:::predict Durante una sprint review, uno sviluppatore dimostra orgogliosamente un filtro di report extra non richiesto costruito in una notte "per deliziare il cliente". Come dovrebbe rispondere il project manager?
Riconosca privatamente l'iniziativa dello sviluppatore, poi spieghi perché il **gold plating** non approvato consuma budget, aggiunge carico di test/manutenzione e aggira la prioritizzazione del prodotto. Instradi le idee di funzionalità future attraverso il Product Owner o il processo di controllo dei cambiamenti.
:::

:::warning Controllare il dizionario WBS prima di accettare il lavoro
Un'etichetta WBS breve può nascondere enormi differenze di sforzo. Mantenga voci concise del dizionario WBS che specifichino lavoro incluso, lavoro escluso, criteri di accettazione e responsabile per ogni deliverable principale.
:::

### Educare gli stakeholder alla protezione dell'ambito

Inquadrare il controllo dei cambiamenti come protezione del valore invece che burocrazia guadagna la cooperazione di stakeholder impegnati. Spieghi chiaramente come valutare ogni aggiunta proposta rispetto a programmazione, costo, qualità e obiettivi di sostenibilità consenta al business di sostituire consapevolmente lavoro di valore inferiore invece di sovraccaricare silenziosamente il team di consegna.

### Chiudere il primo gate di pacchetto rispetto alla baseline

Il project manager possiede WBS, dizionario e registro di controllo dell'ambito. Il responsabile operativo delle cliniche accetta registrazione e check-in; il responsabile clinico accetta note e supporto alla prescrizione; lo sponsor accetta il finanziamento del conto di controllo e ogni proposta di cambio di ambito. I responsabili di pacchetto forniscono prove di test prima di ogni gate. Il pacchetto delle note non può passare con una sola demo: deve rispettare il confine del dizionario per registrazione triage, supporto alla prescrizione e lettere dattiloscritte, mentre i template di invio restano esclusi. I tre team ri-stimano da quella stessa voce, e il project manager registra una stima riconciliata invece di portare tre totali incomparabili nel conto di controllo.

Alla milestone di registrazione della settimana 20, il responsabile operativo delle cliniche registra il test del flusso di check-in e il tempo di coda misurato. Al gate di accettazione delle note della settimana 26, il responsabile clinico riesamina il registro degli alert e le lettere dattiloscritte campione rispetto ai criteri del dizionario. Il responsabile registra ogni esito come accettato, lavoro correttivo dentro la baseline o cambiamento proposto fuori baseline. Il pacchetto di accettazione deve collegare ogni pacchetto al suo responsabile, stima, budget del conto di controllo, milestone e risultato dei test. Il conto di controllo resta entro il budget di 1,4m e nessun pacchetto può essere riportato completo mentre manchi un test o una decisione richiesta. I template di invio restano un'opzione di fase due con l'attuale valutazione di costo e programmazione di 180k. Lo sponsor decide se finanziare quell'opzione; il team di consegna non la assorbe come ambito silenzioso. Queste prove di gate consentono allo sponsor di verificare cosa contenga il primo go-live e danno al team successivo un record datato di ciò che resta escluso.

:::exam-lens Che cosa verifica l'ECO di luglio 2026
- Scomponga l'ambito concordato in pacchetti orientati ai consegnabili, stimabili, assegnabili.
- Scriva voci di dizionario che rendano inequivocabili stime e accettazione.
- Consolidi pacchetti in conti di controllo che portano budget, milestone e gate di qualità.
- Verifichi l'ambito consegnato rispetto alla baseline ai gate e instrada le lacune correttamente.
:::
