---
id: "itil-l-4.6"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-4.6"]
lang: "it"
title: "Il modello di miglioramento continuo"
summary: "Spiegare il modello di miglioramento continuo e il suo ruolo nel sistema di valore."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["continual improvement model's step-by-step approach", "Continual improvement"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ciclo annuale di miglioramento retail
Ogni autunno i team intervengono sul reclamo più rumoroso, dichiarano vittoria al lancio e si sciolgono. Dopo sei mesi ritornano gli stessi guasti a casse e provisioning: nessuna baseline, nessuna verifica dei risultati live e nessun owner del mantenimento. Il miglioramento continuo richiede il modello ITIL applicato stabilmente.
:::

## Ciò che deve sapere

### Il miglioramento è un componente permanente

Il miglioramento continuo nel sistema di valore mantiene ogni altro componente in apprendimento. Evidenze da operazioni, consumatori, fornitori e audit entrano nel miglioramento, e le azioni concordate ritornano a governance, attività della chain e pratiche. Permanente non significa frenetico. Significa che il miglioramento ha responsabili, misure, cadenza e un backlog che sopravvive alla fine dei progetti. Le esplosioni annuali falliscono perché l'apprendimento decade tra loro mentre i servizi continuano a cambiare.

In uno scenario, cerchi il responsabile del ciclo di miglioramento e il ritmo di revisione. Il ritmo mancante di solito spiega il fallimento ricorrente meglio dello sforzo mancante.

### Il modello parte da intento e realtà

Il modello di miglioramento continuo inizia chiarendo perché il miglioramento conta: la visione, la missione, gli obiettivi e la strategia che serve. Stabilisce una baseline dello stato corrente con misure affidabili, poi definisce uno stato obiettivo che vale la pena raggiungere. Saltare la baseline rende le affermazioni di progresso non verificabili, mentre saltare l'intento rende cambiamenti localmente efficienti che danneggiano l'insieme. Sequenziare intento, baseline e obiettivo impedisce il teatro del miglioramento.

Giudichi i piani di miglioramento da se baseline e obiettivo sono entrambi registrati. Le opinioni senza baseline non possono provare movimento.

### I controlli possono revisionare l'obiettivo, non solo il piano

La fase di controllo del modello di miglioramento confronta i risultati reali con baseline e obiettivo. Talvolta la conclusione onesta è che l'obiettivo stesso era sbagliato: fissato da benchmark, dati obsoleti o condizioni che si sono mosse. Revisionare l'obiettivo con ragioni registrate è adattamento disciplinato, non fallimento. Ciò che il modello vieta è dichiarare successo senza il confronto, o spostare in silenzio gli obiettivi senza evidenze. Gli obiettivi sono ipotesi che le evidenze possono revisionare.

Distingua adattamento pianificato, documentato ed evidenziato, dallo spostamento degli obiettivi. Il modello richiede il confronto in entrambi i casi.

### Azioni, esecuzione e controlli chiudono il ciclo

Dopo lo stato obiettivo, la pianificazione del miglioramento seleziona azioni prioritizzate con responsabili e risorse. L'esecuzione consegna quelle azioni dentro la governance normale, e il controllo confronta le nuove misure con la baseline in condizioni reali. I risultati alimentano il ciclo successivo, dove lo stato corrente si è mosso e l'obiettivo può essere revisionato. Il ciclo si ripete a livello di servizio, pratica e organizzativo, collegando piccole vittorie all'intento strategico.

Scelga le evidenze di chiusura del ciclo rispetto agli annunci di lancio. Una misura controllata che si muove verso l'obiettivo è miglioramento. Un progetto finito da solo non lo è.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per il ciclo di miglioramento telecom e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Il modello in sette passaggi

```oca-walkthrough
{
  "id": "itil-l-4-6-ci-model",
  "mode": "flow",
  "platform": "ITIL (Version 5) Continual Improvement Model",
  "title": "Il ciclo in sette passaggi di Continual Improvement, dalla visione allo slancio duraturo",
  "caption": "Il miglioramento parte da una visione strategica e da una baseline attendibile, verifica i progressi effettivi rispetto agli obiettivi e integra i risultati nelle abitudini quotidiane prima di iniziare il ciclo successivo.",
  "trademark": "Schema illustrativo di gestione dei servizi. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "nodes": [
    {
      "id": "vis",
      "role": "Passaggio 1",
      "label": "Qual è la visione?"
    },
    {
      "id": "now",
      "role": "Passaggio 2",
      "label": "Dove siamo ora?"
    },
    {
      "id": "tgt",
      "role": "Passaggio 3",
      "label": "Dove vogliamo arrivare?"
    },
    {
      "id": "plan",
      "role": "Passaggi 4 e 5",
      "label": "Pianificare e agire"
    },
    {
      "id": "chk",
      "role": "Passaggi 6 e 7",
      "label": "Verificare e mantenere lo slancio"
    }
  ],
  "edges": [
    {
      "from": "vis",
      "to": "now",
      "label": "allineare gli obiettivi"
    },
    {
      "from": "now",
      "to": "tgt",
      "label": "lacuna dalla baseline"
    },
    {
      "from": "tgt",
      "to": "plan",
      "label": "azioni assegnate"
    },
    {
      "from": "plan",
      "to": "chk",
      "label": "verifica sul campo e ripetizione"
    }
  ],
  "steps": [
    {
      "label": "1. Chiarire l’intento strategico (Qual è la visione?)",
      "note": "Collegare direttamente il miglioramento alla visione, missione e agli obiettivi aziendali e al valore per gli stakeholder, affinché gli interventi locali non compromettano la strategia generale.",
      "activeNodes": [
        "vis"
      ],
      "states": {
        "vis": "Visione allineata"
      },
      "badge": "Evita di inseguire alla cieca il reclamo più rumoroso"
    },
    {
      "label": "2. Misurare una baseline attendibile (Dove siamo ora?)",
      "note": "Valutare in modo oggettivo gli esiti, i costi, i rischi e l’esperienza attuali prima di modificare alcunché. Senza una baseline non si può dimostrare il progresso.",
      "activeNodes": [
        "vis",
        "now"
      ],
      "activeEdge": "vis->now",
      "states": {
        "now": "Baseline registrata"
      },
      "badge": "Le opinioni senza baseline non verificano il miglioramento"
    },
    {
      "label": "3. Definire stati obiettivo misurabili (Dove vogliamo arrivare?)",
      "note": "Definire obiettivi concreti e misurabili (CSF e KPI) e un orizzonte temporale realistico che rappresenti un autentico miglioramento del valore.",
      "activeNodes": [
        "now",
        "tgt"
      ],
      "activeEdge": "now->tgt",
      "states": {
        "tgt": "Obiettivo misurabile"
      },
      "badge": "Gli obiettivi sono ipotesi esplicite da verificare"
    },
    {
      "label": "4. Costruire il piano e agire (passaggi 4 e 5)",
      "note": "Dare priorità ad azioni specifiche con responsabili e finanziamenti assegnati, quindi eseguirle in modo iterativo attraverso le normali pratiche di governance e change.",
      "activeNodes": [
        "tgt",
        "plan"
      ],
      "activeEdge": "tgt->plan",
      "states": {
        "plan": "Esecuzione iterativa"
      },
      "badge": "La sola data di lancio non dimostra il miglioramento"
    },
    {
      "label": "5. Verificare i risultati e mantenere lo slancio (passaggi 6 e 7)",
      "note": "Confrontare le metriche operative dopo la modifica con la baseline (Siamo arrivati?). Riconoscere i progressi verificati, integrarli nelle procedure quotidiane oppure rivedere obiettivi e azioni alimentando il ciclo successivo (Come manteniamo lo slancio?).",
      "activeNodes": [
        "plan",
        "chk"
      ],
      "activeEdge": "plan->chk",
      "states": {
        "chk": "Verificato e mantenuto"
      },
      "badge": "Chiude il ciclo ed evita il ritorno dei vecchi guasti"
    }
  ]
}
```
## Come funziona nella pratica

Imposti il ciclo di miglioramento continuo per un servizio usando la sequenza del modello.

1. Dichiari la visione e gli obiettivi che questo miglioramento serve in un paragrafo collegato alla strategia.
2. Stabilisca la baseline delle misure correnti di esito, costo, rischio ed esperienza con date e fonti.
3. Definisca lo stato obiettivo come livelli misurabili di esito e un orizzonte di revisione.
4. Pianifichi azioni prioritizzate con responsabili, risorse e dipendenze da pratiche e partner.
5. Esegua attraverso la governance normale e misuri di nuovo in condizioni reali dopo l'assestamento.
6. Revisioni baseline contro nuovi risultati, revisioni obiettivi e riversi le azioni sopravvissute nel ciclo successivo.

### Applicare i sette passaggi ai guasti del checkout telecom

Il responsabile del servizio retail sostituisce le campagne autunnali una tantum con un ciclo continuo per i guasti ripetuti al checkout e all’attivazione delle SIM:

1. **Qual è la visione?** Allineare il miglioramento alla strategia retail: completare gli ordini self-service in modo affidabile, così i clienti attivano le SIM senza sovraccaricare il supporto.
2. **Dove siamo ora?** Misurare due settimane di telemetria operativa prima di modificare il codice: tasso di errore al checkout dell’11,4%, ritardi di provisioning oltre due ore nel 38% dei casi e 620 chiamate settimanali al supporto collegate a codici di errore ambigui.
3. **Dove vogliamo arrivare?** Fissare un obiettivo misurabile a 90 giorni: ridurre gli errori al checkout sotto il 3%, completare il provisioning entro 15 minuti per il 98% degli ordini e dimezzare le chiamate sul provisioning senza aumentare il rischio di frode.
4. **Come ci arriviamo?** Dare priorità a tre azioni concrete nel **Continual Improvement Register (CIR)**: correggere la convalida degli indirizzi, chiarire gli errori dei tentativi di pagamento e automatizzare gli avvisi sullo stato del provisioning. Assegnare a ciascuna un responsabile e una finestra di change.
5. **Agire.** Distribuire le tre correzioni in modo iterativo nelle normali finestre di Change Enablement, esaminando i log degli errori dopo ogni rilascio invece di attendere un’unica grande distribuzione autunnale.
6. **Ci siamo arrivati?** Misurare il traffico operativo per quattro settimane dopo la modifica. Gli errori al checkout scendono al 2,7% e le chiamate sul provisioning diminuiscono del 54%, confermando il miglioramento rispetto alla baseline datata del passaggio 2.
7. **Come manteniamo lo slancio?** Aggiornare il runbook del supporto checkout e i test di regressione automatici, condividere il risultato verificato con le operation retail e promuovere la prossima voce CIR con maggior impatto: ridurre gli attriti nella verifica dei cambi SIM.

Il ciclo trasforma il miglioramento da esplosioni in realtà operativa. La disciplina della baseline chiude le discussioni su se le cose sono migliorate. La revisione dell'obiettivo mantiene onesta l'ambizione quando le condizioni si muovono. In pratica, la stessa sequenza funziona per una correzione alla coda dei ticket e per un cambiamento di portafoglio, ed è per questo che gli scenari d'esame verificano la sequenza invece della dimensione del cambiamento.

| Fase del modello | Domanda chiave | Sintomo di fase mancante |
|---|---|---|
| Perché e stato corrente | Perché migliorare, dove siamo? | Progetti slogan, nessuna baseline |
| Stato obiettivo | Come appare il buono? | Attività infinita, nessuna destinazione |
| Pianificare ed eseguire | Chi fa cosa entro quando? | Buone intenzioni, nessun responsabile |
| Controllare e adattare | Gli esiti si sono mossi? | Il fallimento ripetuto ritorna |

## Errori comuni

- **Eseguire il miglioramento come esplosioni annuali.** L'apprendimento decade mentre i servizi cambiano ogni giorno.
- **Saltare la baseline.** Senza misure di partenza, le affermazioni di progresso non sono verificabili.
- **Correggere solo il reclamo più rumoroso.** La priorità richiede intento e obiettivo, non volume di rumore.
- **Dichiarare vittoria al lancio.** Gli esiti reali controllati provano il miglioramento, non le date di consegna.
- **Lasciare le azioni senza responsabile.** Le azioni orfane si uniscono alla prossima esplosione di iniziative dimenticate.

## Focus d'esame

- Tracci il miglioramento attraverso intento, baseline, obiettivo, piano, esecuzione e controllo.
- Richieda evidenze di baseline prima di accettare affermazioni di progresso.
- Assegni responsabili, risorse e un ritmo di revisione a ogni azione di miglioramento.
- Chiuda il ciclo confrontando i risultati reali e revisionando l'obiettivo.

:::predict Quali step dimostrano la baseline e verificano l’esito dopo il cambiamento?
La verifica richiede Step 2, “Where are we now?”, con una baseline, e Step 6, “Did we get there?”, con confronto oggettivo tra esito, baseline e target. Impressioni del giorno del lancio non dimostrano il miglioramento.
:::

:::exam-lens Punti d’esame per itil-4.6
Ricordi in ordine i sette step: vision, stato attuale, stato desiderato, come arrivarci, agire, verifica dei risultati, mantenimento dello slancio. Richieda evidenza baseline prima e confronto live dopo. Mantenga il CIR con owner e revisioni ricorrenti.
:::

## Riepilogo

- il ciclo di miglioramento telecom Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Il miglioramento è un componente permanente**: Il miglioramento continuo nel sistema di valore mantiene ogni altro componente in apprendimento.
- **Il modello parte da intento e realtà**: Il modello di miglioramento continuo inizia chiarendo perché il miglioramento conta: la visione, la missione, gli obiettivi e la strategia che serve.
- **I controlli possono revisionare l'obiettivo, non solo il piano**: La fase di controllo del modello di miglioramento confronta i risultati reali con baseline e obiettivo.
- **Azioni, esecuzione e controlli chiudono il ciclo**: Dopo lo stato obiettivo, la pianificazione del miglioramento seleziona azioni prioritizzate con responsabili e risorse.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
