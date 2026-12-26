---
id: pmp-l-prc-8b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: it
title: "Pianificare e gestire la programmazione: analizzare e controllare"
summary: "Esegua il piano di gestione programmazione, analizzi la variazione e recuperi il percorso critico."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["longest path through the project", "critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario di progetto
Alla fine della settimana di stato 30, un team di upgrade del terminal riesamina due ritardi di percorso. La produzione delle gru è prevista in completamento alla settimana 30. La spedizione richiede poi sei settimane. Il rinforzo e la prontezza della banchina sono un predecessore parallelo, anch'esso pianificato in completamento alla settimana 36, ma la sua previsione più recente è la settimana 38, due settimane di ritardo. L'erezione può iniziare solo dopo il completamento sia della spedizione sia della prontezza della banchina, poi richiede sei settimane, seguite da due settimane di commissioning. Dragaggio e lavori di banchina formano un percorso separato di 42 settimane e il passaggio è tre giorni lavorativi in ritardo. Il gate di commissioning approvato è la settimana 48. Usi cinque giorni lavorativi a settimana, collegamenti finish-to-start, nessun lead o lag e nessun resource leveling in questo modello semplificato. Il responsabile del progetto deve distinguere il float del percorso di rete dal margine del gate.
:::

## Analizzare la varianza e controllare la programmazione

### L'analisi del percorso critico trova dove il ritardo morde davvero

**L'analisi del percorso critico trova dove il ritardo morde davvero**: L'analisi della variazione di programmazione inizia dalla logica di rete, non dall'attività ritardata più rumorosa. La precedenza è esplicita: la produzione delle gru finisce alla settimana 30, poi la spedizione corre fino alla settimana 36. Il rinforzo e la prontezza della banchina sono un predecessore parallelo con fine baseline alla settimana 36 e previsione corrente alla settimana 38. L'erezione attende entrambi i predecessori, quindi inizia alla settimana 38, finisce alla settimana 44 e il commissioning finisce alla settimana 46. Il percorso baseline approvato era 30 + 6 + 6 + 2 = 44 settimane. Il ramo banchina-pronta in ritardo controlla ora la previsione alla settimana 46. La spedizione ha due settimane, ossia 10 giorni lavorativi, di float relativo alla rete rispetto alla prontezza banchina. La previsione corrente soddisfa ancora il gate della settimana 48 con due settimane, ossia 10 giorni lavorativi, di margine del gate. Il ritardo esistente ha consumato metà del margine originale di 20 giorni lavorativi. Non ha spostato il gate esterno. Altri 10 giorni lavorativi di ritardo userebbero il margine rimanente e porterebbero la fine prevista al gate; qualunque ritardo ulteriore lo mancherebbe, in assenza di recupero o cambio di gate approvato. Il ritardo di tre giorni del dragaggio è sull'altro percorso e non cambia questa previsione controllante finché il suo float resta positivo.

Valuti l'analisi in base al fatto che l'impatto del ritardo sia calcolato attraverso la rete, percorso per percorso.

### Il float è proprietà condivisa spesa deliberatamente

**Il float è proprietà condivisa spesa deliberatamente**: Il float deve essere riportato rispetto a un riferimento nominato. Per il percorso gru e banchina, la previsione della settimana 46 è 10 giorni lavorativi prima del gate della settimana 48. Il ramo spedizione finisce alla settimana 36, due settimane prima della prontezza banchina alla settimana 38, quindi ha 10 giorni lavorativi di float relativo alla rete. Tali cifre sono separate: una è lo spazio prima del gate e una è lo spazio prima che il successore possa iniziare. Per il percorso banchina, la fine baseline della settimana 42 più un ritardo di tre giorni lavorativi dà settimana 42,6. Ha 27 giorni lavorativi al gate della settimana 48 e 17 giorni lavorativi rispetto alla fine controllante della settimana 46. Il ritardo consuma tre giorni lavorativi da ciascuna misura di float della banchina. Aggiornare entrambi i confronti settimanalmente mostra quando un percorso diventa controllante e se il gate resta raggiungibile. Il float è una proprietà calcolata di questa rete e dei suoi vincoli dichiarati, non una riserva che ciascun team può spendere indipendentemente.

Valuti la gestione del float in base al fatto che il consumo sia tracciato per percorso con soglie di osservazione concordate.

### Le opzioni di recupero sono valutate rispetto al gate

**Le opzioni di recupero sono valutate rispetto al gate**: Recuperare un gate minacciato significa scegliere tra risequenziamento, risorse aggiunte, phasing dell'ambito e movimento accettato della data, ciascuna valutata in costo, rischio e conseguenza sulla qualità. Poiché la previsione corrente è la settimana 46, il responsabile non dovrebbe descrivere il gate come già spostato. Le opzioni dovrebbero mostrare se proteggono parte o tutti i restanti 10 giorni lavorativi. Il team può esaminare un secondo turno per la prontezza banchina, preparazione ingegneristica e di ispezione anticipata che non violi la logica di inizio, o commissioning a fasi se i criteri di accettazione lo permettono. Ciascuna opzione richiede un controllo risorse, costo aggiunto, implicazioni di qualità e sicurezza e una previsione chiara di fine. Il fast tracking non può semplicemente iniziare l'erezione prima che entrambi i predecessori richiesti siano completi. Crashare lavoro critico senza valutare il rischio qualità sulla stagionatura del calcestruzzo di banchina ripete l'errore originale in nuova forma. Opzioni valutate permettono alle operazioni portuali di scegliere consapevolmente tra denaro, interruzione da phasing e movimento della data.

Valuti il recupero in base al fatto che le opzioni dichiarino effetto sul gate, costo e rischio qualità prima che una scelta sia richiesta.

### Eseguire il piano mantiene la varianza visibile settimanalmente

**Eseguire il piano mantiene la varianza visibile settimanalmente**: L'esecuzione della programmazione sotto il piano di gestione significa aggiornamenti settimanali da inizi e fini effettivi, ricalcolo della rete e reporting della varianza rispetto alle soglie baseline. La varianza di previsione di due settimane sulla banchina-pronta supera la soglia di escalation di cinque giorni lavorativi nel piano di gestione della programmazione. Alla settimana 30, il team registra la previsione di fine settimana 38, verifica le assunzioni su spedizione e risorse e esegue escalation dei restanti 10 giorni lavorativi di margine del gate. Il ricalcolo settimanale cattura anche cambiamenti di logica: se un predecessore finisce presto fuori sequenza, i successori non sono automaticamente tirati avanti senza controlli sulle risorse. La disciplina produce una programmazione che resta uno strumento di previsione invece che un rituale di reporting e ogni decisione di recupero aggiorna la baseline solo tramite controllo modifiche, preservando il record originale di varianza per le lezioni apprese.

Valuti l'esecuzione in base al fatto che il ricalcolo settimanale sposti le decisioni di recupero entro un ciclo dalla violazione di soglia.

## Usare crashing e fast tracking in sicurezza

Analizzi la variazione di programmazione del terminale alla settimana trenta e prepari opzioni di recupero valutate per il gate di commissioning.

1. Ricalcoli la rete dagli effettivi e calcoli le lunghezze dei percorsi per identificare il percorso critico.
2. Allochi il ritardo banchina e il ritardo dragaggio ai loro percorsi e dichiari separatamente gli effetti sul gate.
3. Tracci il consumo di float per percorso e collochi i percorsi quasi critici in stato di osservazione.
4. Valuti opzioni di recupero: lavoro notturno, preparazione parallela, commissioning a fasi, movimento data.
5. Presenti le opzioni alle operazioni portuali con conseguenze dichiarate su costo, rischio, qualità e float.
6. Registri il recupero scelto, aggiorni settimanalmente le previsioni e mantenga intatto il record di varianza baseline.

```text
verifica critical path (estratto di calcolo)
data stato: fine settimana 30; commissioning gate approvato: settimana 48
calendario: 5 giorni lavorativi/settimana; link finish-to-start; nessun lead/lag; nessun resource leveling
fabbricazione gru: fine settimana 30; spedizione: 6 settimane, fine settimana 36
rinforzo/readiness quay: baseline fine settimana 36; previsione corrente settimana 38, 2 settimane in ritardo
montaggio attende spedizione e readiness quay; 6 settimane dalla settimana 38 alla settimana 44
commissioning: 2 settimane; fine controlling corrente settimana 46
percorso controlling baseline: 30 + max(6 spedizione, 6 readiness quay) + 6 montaggio + 2 commissioning = 44 settimane
margine gate baseline: 48 - 44 = 4 settimane = 20 giorni lavorativi
margine gate corrente: 48 - 46 = 2 settimane = 10 giorni lavorativi; il ritardo esistente ha consumato 10 dei 20 giorni
altri 10 giorni lavorativi portano alla settimana 48; ogni ritardo ulteriore viola il gate senza recovery/change
float relativo ramo spedizione: settimana 38 - settimana 36 = 2 settimane = 10 giorni lavorativi
percorso berth: baseline settimana 42 + 3 giorni lavorativi = previsione settimana 42.6
float gate berth: 48 - 42.6 = 5.4 settimane = 27 giorni lavorativi
float berth relativo: 46 - 42.6 = 3.4 settimane = 17 giorni lavorativi
```

Il calcolo mostra che il ritardo banchina consuma metà del margine originale del gate lasciando intatta la milestone esterna della settimana 48. Spedizione e prontezza banchina sono predecessori paralleli, quindi la differenza di due settimane tra le loro previsioni di fine correnti è float relativo alla rete sulla spedizione. Il percorso banchina ha 27 giorni lavorativi al gate e 17 giorni lavorativi rispetto alla fine corrente della settimana 46. Questi valori consentono al comitato operativo di testare quale ritardo diventerebbe controllante dopo. Qualunque proposta di recupero necessita comunque di una review di risorse e qualità prima dell'impegno.

| Percorso | Lunghezza | Effetto sul gate |
|---|---|---|
| Spedizione e prontezza banchina, in parallelo | Spedizione settimana 36, banchina pronta settimana 38 | Il ramo spedizione ha 10 giorni lavorativi di float relativo |
| Erezione e commissioning | Inizio settimana 38, fine settimana 46 | 10 giorni lavorativi restano al gate settimana 48 |
| Opere di banchina | Baseline settimana 42, previsione corrente settimana 42,6 | 17 giorni lavorativi di float relativo, 27 al gate |
| Incrementi software | Allineati all'integrazione | Protetti dall'opzione di phasing |

## Errori comuni da evitare

- **Ritardo più rumoroso prima.** L'attenzione in riunione segue il volume delle lamentele invece della logica di rete.
- **Float speso silenziosamente.** Consumo non tracciato rende critici percorsi sani senza avvertimento.
- **Recupero senza valutazione.** Crash non valutato scambia rischio di programmazione con fallimento di qualità.
- **Solo aggiornamenti mensili.** Violazioni di soglia scoperte tardi perdono la finestra economica di recupero.
- **Ribaselinare via la varianza.** Cancellare le date originali distrugge responsabilità e apprendimento.

```oca-walkthrough
{
  "id": "pmp-l-prc-8b-schedule-control",
  "mode": "flow",
  "platform": "PMI Schedule Control",
  "title": "Flusso di monitoraggio del percorso critico e compressione della programmazione",
  "caption": "Proteggere le milestone tracciando float, varianza e opzioni controllate di compressione.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "cp",
      "label": "Percorso critico",
      "sub": "Float di percorso e gate"
    },
    {
      "id": "var",
      "label": "Varianza di programmazione",
      "sub": "Effettivo vs baseline"
    },
    {
      "id": "comp",
      "label": "Opzioni di compressione",
      "sub": "Crash o fast track"
    },
    {
      "id": "upd",
      "label": "Ribaselinare / monitorare",
      "sub": "Controlli di rischio e costo"
    }
  ],
  "steps": [
    {
      "label": "1. Monitorare il percorso critico",
      "note": "Confronti il percorso previsto più lungo con il gate della settimana 48; la fine corrente della settimana 46 lascia 10 giorni lavorativi di margine del gate.",
      "activeNodes": [
        "cp"
      ]
    },
    {
      "label": "2. Misurare la varianza",
      "note": "Alla settimana 30, registri la previsione banchina-pronta della settimana 38 rispetto alla sua baseline della settimana 36 e aggiorni le date del percorso.",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "3. Valutare la compressione",
      "note": "Valuti crashing o fast tracking solo dopo aver controllato logica dei predecessori, disponibilità risorse, costo e rischio di rilavorazione.",
      "activeNodes": [
        "comp"
      ]
    },
    {
      "label": "4. Aggiornare e comunicare",
      "note": "La previsione è la settimana 46 contro il gate invariato della settimana 48; esegua escalation se il margine previsto si avvicina a zero.",
      "activeNodes": [
        "upd"
      ]
    }
  ]
}
```

:::predict Uno sponsor chiede di recuperare due settimane su un lancio a scadenza fissa. Lei considera il **fast tracking** di due fasi sequenziali (eseguire la security review in parallelo alla codifica delle funzionalità). Quale compromesso deve segnalare per primo?
Il **fast tracking** evita il costo immediato di personale aggiuntivo rispetto al **crashing**, ma aumenta il rischio di **rilavorazione, difetti e findings di conformità mancati**. Documenti l'aumento di rischio e ottenga l'approvazione dello sponsor prima di procedere.
:::

:::warning Comprima solo attività del percorso critico
Aggiungere straordinario o risorse a un compito con ampio float spende denaro extra senza accorciare di un solo giorno la data di fine del progetto.
:::

### Comunicare onestamente le opzioni di recupero

Quando uno slittamento del percorso critico minaccia una milestone impegnata, presenti agli sponsor alternative concrete di recupero confrontando costo extra (**crashing**), rischio aggiunto di rilavorazione (**fast tracking**), rilascio a fasi dell'ambito (**de-scoping**) o una data baseline rivista. Compromessi trasparenti costruiscono fiducia duratura e prevengono programmazioni di crunch irrealizzabili.

:::exam-lens Che cosa verifica l'ECO di luglio 2026
- Analizzi la variazione tramite logica di rete e lunghezze calcolate dei percorsi.
- Tracci il float per percorso come proprietà condivisa con soglie di osservazione.
- Valuti le opzioni di recupero rispetto al gate con costo e rischio qualità dichiarati.
- Aggiorni settimanalmente dagli effettivi e mantenga visibile la varianza baseline sotto controllo modifiche.
:::

## Nota sulle fonti

Il testo [Scheduling 101](https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701) di PMI descrive il percorso più lungo attraverso una rete di attività e la necessità di riesaminare percorsi con slack basso. Le durate e il gate calcolati sono assunzioni per questo caso. Validii calendari, collegamenti, vincoli e assegnazioni di risorse effettivi nella programmazione approvata prima di impegnarsi a una data di recupero.
