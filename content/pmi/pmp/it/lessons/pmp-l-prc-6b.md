---
id: pmp-l-prc-6b
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-6]
lang: it
title: "Pianificare e gestire la finanza: controllare la spesa e prevedere"
summary: "Monitori la varianza finanziaria, lavori con la governance e preveda il costo finale con l'earned value."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "New PMP exam (PMI)"
    checked: 2026-12-11
    expect: ["July 2026"]
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["People 33%", "Process 41%"]
  - url: https://www.pmi.org/blog/earned-value-management
    title: "Earned Value Management: Reading the Numbers (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at completion (EAC)", "Cost Performance Index (CPI)"]
  - url: https://www.pmi.org/learning/library/make-earned-value-work-project-6001
    title: "How to make earned value work on your project (PMI)"
    checked: 2026-12-23
    expect: ["Estimate at Completion (EAC)", "To Complete Performance Index"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario di progetto
Diciotto mesi dopo l'avvio del progetto laboratorio, il reporting mensile mostra problemi. Il lavoro completato fino a oggi doveva costare 100000 in questo periodo, ha effettivamente earned value di 85000, mentre sono stati spesi 95000. Il budget totale a completamento è 400000 per l'ambito misurato. Il rischio del terreno si è materializzato e i prezzi delle attrezzature si sono mossi. Il comitato finanza chiede se il progetto necessita più denaro, chi lo rilascia e se la prestazione corrente recupererà o deve essere prevista onestamente. Il responsabile del progetto deve monitorare la varianza tramite governance, gestire le riserve secondo le loro regole e presentare una previsione su cui il comitato possa agire.
:::

## Controllare la spesa e prevedere il completamento

### L'analisi della varianza separa effetti di costo, programmazione e ambito

**L'analisi della varianza separa effetti di costo, programmazione e ambito**: Monitorare le variazioni finanziarie inizia scomponendo la varianza in cause. La varianza di costo confronta earned value con costo effettivo: 85000 earned meno 95000 spesi dà negativo 10000, cioè il lavoro compiuto è costato più di quanto ha earned. La varianza di programmazione confronta earned con pianificato: 85000 meno 100000 dà negativo 15000, cioè meno lavoro è stato compiuto del pianificato. Le due varianze raccontano storie diverse. Sovraspesa con compimento pieno suggerisce problemi di prezzo o efficienza. Sottospesa con compimento basso suggerisce ritardo. Qui entrambi sono negativi, indicando che problemi del terreno hanno rallentato il lavoro costando extra, causa composta che richiede risposte diverse per recupero costi e recupero programmazione. Riportare un unico numero rosso misto nasconde quale leva tirare.

Valuti l'analisi della varianza in base al fatto che varianze di costo e programmazione siano calcolate separatamente con cause nominate.

### Gli indici trasformano la varianza in segnali di prestazione comparabili

**Gli indici trasformano la varianza in segnali di prestazione comparabili**: L'indice di prestazione di costo divide earned value per costo effettivo: 85000 diviso 95000 uguaglia 0.895, così ogni unità di spesa earned circa 0.89 di valore pianificato. L'indice di prestazione di programmazione divide earned per pianificato: 85000 diviso 100000 uguaglia 0.850. Indici sotto uno confermano la storia della varianza in forma di rapporto che viaggia bene tra periodi e pacchetti. Il trend conta quanto il livello: tre mesi di CPI vicino a 0.89 stabiliscono un modello improbabile che si autocorregga senza intervento, il che giustifica prevedere sull'efficienza corrente invece di sperare in una ripresa. La governance riceve indici con le cause della varianza, così il comitato vede sia il livello di prestazione sia i motivi dietro di esso.

Valuti il reporting degli indici in base al fatto che CPI e SPI siano calcolati, tracciati nel trend e spiegati con cause.

### La previsione applica onestamente la prestazione al lavoro rimanente

**La previsione applica onestamente la prestazione al lavoro rimanente**: Stimare il costo finale proietta l'efficienza corrente sul lavoro rimanente. La stima a completamento usando l'indice di costo è budget a completamento diviso CPI: 400000 diviso (85000/95000) è circa 447059. La stima a completare è tale previsione meno spesa fino a oggi: 447059 meno 95000 è circa 352059. La varianza a completamento è 400000 meno 447059, circa negativo 47059, lo sforamento previsto all'efficienza corrente. La previsione dichiara la sua assunzione chiaramente: il lavoro futuro procede all'efficienza di costo dimostrata. Se il comitato crede che il rischio del terreno sia ora esaurito, può chiedere una previsione mista, ma la cifra basata sull'efficienza resta la baseline onesta per decidere.

Valuti la previsione in base al fatto che EAC, ETC e VAC siano calcolati con l'assunzione di efficienza dichiarata.

### Riserve e governance trasformano le previsioni in decisioni

**Riserve e governance trasformano le previsioni in decisioni**: Monitorata tramite governance, la previsione innesca decisioni sulle riserve per regola. Il rischio valutato del terreno attinge alla contingenza trattenuta proprio per tale scopo, rilasciata dal comitato di progetto con il record di varianza allegato. Lo sforamento previsto restante oltre la contingenza è una questione di riserva di gestione per il comitato finanza, o una decisione di riduzione ambito e rifinanziamento. Il responsabile del progetto presenta indici, previsione, saldi delle riserve e opzioni insieme: finanziare lo sforamento, ridurre ambito attrezzature o risequenziare per recuperare efficienza. Il controllo finanziario termina in una decisione governata, non in un grafico rosso circolato senza conseguenza. Tale chiusura è ciò che separa gestire la finanza dal riportarla.

Valuti la chiusura in base al fatto che rilasci di riserve e decisioni di finanziamento siano registrati rispetto alla previsione che li ha indotti.

## Interpretare la varianza con l'earned value

Presenti al comitato finanza varianza, indici, previsione e decisione sulle riserve.

1. Calcoli varianza di costo e programmazione separatamente per il periodo e nomini le cause composte.
2. Calcoli CPI e SPI, li tracci nel trend su tre mesi e alleghi le cause al pacchetto del comitato.
3. Preveda EAC, ETC e VAC sull'efficienza corrente, dichiarando l'assunzione nel documento.
4. Presenti saldi di contingenza e riserva di gestione con regole di rilascio accanto alla previsione.
5. Offra opzioni governate: rilasciare riserve, ridurre ambito, risequenziare per efficienza o rifinanziare, ciascuna valutata.
6. Registri la decisione del comitato e aggiorni di conseguenza baseline e piano di tracciamento.

```text
pacchetto finance committee (estratto, mese 18)
PV 100000, EV 85000, AC 95000, BAC 400000
CV -10000 (85000-95000), SV -15000 (85000-100000)
CPI 85000/95000 = 0.895, SPI 85000/100000 = 0.850
EAC 400000/(85000/95000) ≈ 447059, ETC 352059, VAC -47059
decisione richiesta: rilasciare contingency per rischio terreno, committee decide il residuo
```

Il pacchetto dà al comitato aritmetica verificabile in minuti. Varianze separate mostrano problemi del terreno che rallentano e costano, il che punta al rimedio invece che a esortazione generica. La previsione all'efficienza dimostrata resta onesta permettendo ancora al comitato di pesare se il rischio rimanente giustifica un'assunzione mista. Saldi delle riserve accanto alla previsione trasformano la decisione in governance: contingenza per il rischio valutato che è accaduto, giudizio del comitato per il resto.

| Segnale | Valore | Significato |
|---|---|---|
| Varianza di costo | -10000 | Earned meno dello speso |
| CPI | 0.895 | Sotto 1, costo inefficiente |
| Sforamento previsto | Circa 47059 | VAC all'efficienza corrente |

## Errori comuni da evitare

- **Un unico numero rosso misto.** Varianza non differenziata nasconde se correggere costo, programmazione o entrambi.
- **Mediare via i trend.** Un indice di singolo mese senza trend invita previsioni basate su speranza.
- **Previsione all'efficienza pianificata.** Assumere recupero istantaneo sottostima lo sforamento finché le riserve sono esaurite.
- **Riserve spese informalmente.** Rilasci senza record di governance distruggono la logica delle riserve.
- **Riportare senza decidere.** Grafici rossi circolati senza opzioni sprecano la riunione del comitato.

```oca-walkthrough
{
  "id": "pmp-l-prc-6b-evm-control",
  "mode": "flow",
  "platform": "PMI Financial Control",
  "title": "Ciclo di tracciamento dell'earned value e previsione dei costi",
  "caption": "Confrontare prestazione pianificata, maturata ed effettiva per prevedere il costo totale del progetto.",
  "trademark": "Illustrative scenario simulation based on the PMP Examination Content Outline (July 2026 update). PMP and PMI are registered trademarks of Project Management Institute, Inc. OpenCert Academy is not affiliated with or endorsed by PMI.",
  "nodes": [
    {
      "id": "base",
      "label": "Baseline di costo",
      "sub": "PV e BAC"
    },
    {
      "id": "ev",
      "label": "Misurare il lavoro",
      "sub": "EV rispetto ad AC"
    },
    {
      "id": "var",
      "label": "Rapporti di varianza",
      "sub": "CPI e SPI"
    },
    {
      "id": "fc",
      "label": "Prevedere e agire",
      "sub": "EAC, VAC e cambiamenti"
    }
  ],
  "steps": [
    {
      "label": "1. Baseline del budget",
      "note": "Tracci il Planned Value (PV) cadenzato nel tempo che somma al Budget at Completion (BAC).",
      "activeNodes": [
        "base"
      ]
    },
    {
      "label": "2. Catturare gli effettivi",
      "note": "Confronti l'Earned Value (EV del lavoro completato) con l'Actual Cost (AC) pagato.",
      "activeNodes": [
        "ev"
      ]
    },
    {
      "label": "3. Analizzare gli indici",
      "note": "CPI = EV/AC (< 1 significa sopra budget); SPI = EV/PV (< 1 significa in ritardo).",
      "activeNodes": [
        "var"
      ]
    },
    {
      "label": "4. Ripianificare",
      "note": "Calcoli l'Estimate at Completion (EAC) e sollevi azioni correttive prima che le riserve si esauriscano.",
      "activeNodes": [
        "fc"
      ]
    }
  ]
}
```

:::predict A metà progetto, `EV = $400k`, `AC = $500k` e `PV = $400k`. Cosa indicano `CPI` e `SPI`?
`CPI = EV / AC = 0.80` (sopra budget: guadagna \$0.80 di valore per ogni \$1.00 speso) e `SPI = EV / PV = 1.00` (in linea con la programmazione). Concentri l'azione correttiva sull'efficienza di costo e ripianifichi subito l'**EAC**.
:::

:::warning Non assumere che gli sforamenti di costo precoci si correggano da soli
Un CPI cumulativo basso è un segnale di allarme, non una regola universale su quando la prestazione recupererà. Gli articoli della libreria PMI discutono osservazioni storiche sulla stabilizzazione del CPI cumulativo, ma non provano che questo laboratorio seguirà quel modello. Confronti diversi periodi di stato coerenti, verifichi il cutoff di costo e ispezioni il lavoro rimanente prima di scegliere una previsione. Una fattura di scavo una tantum può deprimere un periodo; un'inefficienza di manodopera ripetuta tra pacchetti di lavoro comparabili supporta una conclusione diversa.
:::

### Abbinare earned value e realtà operativa

Metriche quantitative come `CPI`, `SPI` ed `EAC` segnalano rapidamente le varianze, eppure i numeri da soli non spiegano mai la causa radice. Abbini i trend di varianza direttamente alle intuizioni del team, allo stato dei fornitori e ai registri di ambito prima di selezionare azioni correttive, così che gli interventi correggano colli di bottiglia reali invece di mascherare sintomi.

Quando valuta opzioni di scenario, identifichi prima se il team opera in un ambiente predittivo, adattivo o ibrido e quale soglia di governance si applichi. Poi confronti ciascuna azione candidata con baseline documentate, accordi con gli stakeholder e prove di prestazione verificate, così da scegliere il passo proattivo ed etico che protegge il valore invece di rattoppare temporaneamente i sintomi. Documenti la decisione risultante, il responsabile e la data di review successiva nel artefatto di progetto appropriato.

:::exam-lens Che cosa verifica l'ECO di luglio 2026
- Scomponga la varianza in effetti di costo e programmazione con cause.
- Calcoli e tracci CPI e SPI con spiegazioni per la governance.
- Preveda EAC, ETC e VAC su assunzioni dichiarate di efficienza.
- Instrada rilasci di riserve e scelte di finanziamento tramite governance con record.
:::


## Note sulle fonti

La [panoramica sull'earned value](https://www.pmi.org/blog/earned-value-management) corrente di PMI definisce le misure comuni e presenta l'EAC come proiezione all'efficienza corrente. L'[articolo pratico sull'earned value](https://www.pmi.org/learning/library/make-earned-value-work-project-6001) di PMI discute misurazione dei progressi, assunzioni di previsione e osservazioni storiche sul CPI. Tratti le osservazioni storiche come contesto per l'indagine, non come garanzia su questo progetto.