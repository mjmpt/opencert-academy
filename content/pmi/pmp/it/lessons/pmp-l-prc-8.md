---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: it
title: "Pianificare e gestire la programmazione: costruire e baseline"
summary: "Prepari la programmazione per l'approccio scelto, stimi i compiti e inserisca il piano in baseline."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Scenario di progetto
Un'autorità portuale pianifica l'espansione di un terminal che include opere civili, approvvigionamento gru e un nuovo sistema operativo. Le opere civili seguono finestre meteo e tabelle di marea. La produzione delle gru richiede 30 settimane. Il team software lavora in incrementi agili ma deve integrarsi con date fisse di commissioning. Il responsabile del programma deve costruire una programmazione unica che onori la spina dorsale predittiva, stimare i compiti con prove, coordinarsi con le operazioni portuali e il progetto di dragaggio vicino e inserire la programmazione in baseline così che la varianza successiva abbia qualcosa di onesto rispetto a cui misurarsi.
:::

## Costruire e inserire in baseline la programmazione di progetto

### La preparazione della programmazione segue l'approccio di sviluppo

**La preparazione della programmazione segue l'approccio di sviluppo**: Preparare una programmazione inizia dall'approccio selezionato per componente. Le opere civili ottengono una rete predittiva supportata da vincoli di marea e meteo. Le gru ottengono milestone di approvvigionamento a ritroso dal tempo di produzione. Gli incrementi software ottengono piani di iterazione fissati alle date di integrazione invece di pretendere che l'ambito delle funzionalità sia fisso trimestri prima. La coerenza ibrida viene dalle giunture: gli eventi di integrazione software si allineano a consegna gru e date di prontezza banchina nella spina dorsale. Un artefatto unico di programmazione porta tutti e tre i ritmi con i loro diversi orizzonti di pianificazione, dettagliato nel breve termine e a livello milestone più lontano. Forzare dettaglio uniforme ovunque spreca sforzo di pianificazione sul software distante e sottocommette le opere dipendenti dal meteo in cui le date sono implacabili.

Valuti la preparazione in base al fatto che il ritmo di programmazione di ciascun componente corrisponda al suo approccio e le giunture si allineino alle date di spina dorsale.

### La stima usa benchmark, storia e tre punti

**La stima usa benchmark, storia e tre punti**: Le stime dei compiti combinano durate attività, dipendenze, milestone e dove rilevante story point, radicati in dati storici e benchmark. Il team portuale benchmarka l'erezione gru rispetto a due terminali comparabili e usa stime a tre punti dove l'incertezza è ampia. Un pacchetto con ottimistico 10, più probabile 14 e pessimistico 18 settimane stima a 10 più 4 volte 14 più 18, tutto diviso 6, dando 14 settimane. I tassi storici di fermo per marea aggiustano le durate civili invece di lasciare il meteo come caveat verbale. Stime registrate con la loro base permettono che la varianza successiva sia diagnosticata come errore di stima, ritardo di esecuzione o cambio di ambito, tre cause che richiedono tre risposte diverse.

Valuti le stime in base al fatto che base, fonte storica e valori a tre punti siano registrati per compito significativo.

### Dipendenze e coordinamento espongono i vincoli reali

**Dipendenze e coordinamento espongono i vincoli reali**: Creare la programmazione significa sequenziare per dipendenze, incluse quelle esterne: passaggio del canale del progetto di dragaggio, chiusure delle banchine delle operazioni portuali e diversioni di servizi di proprietà della città. Le riunioni di coordinamento con le operazioni fissano le finestre di chiusura prima che la rete si indurisca attorno a desideri. L'erezione attende sia la spedizione delle gru sia il rinforzo parallelo della banchina. La baseline colloca entrambi i predecessori alla settimana 36. Uno slittamento su uno dei due rami può quindi spostare l'inizio dell'erezione, per cui assegni a ciascun ramo un responsabile e li monitori entrambi. L'onestà sulle dipendenze presto converte sorprese successive in rischi monitorati con responsabili già nominati.

Valuti la rete in base al fatto che dipendenze esterne portino responsabili e date confermate dai loro proprietari.

### La baseline congela il riferimento rispetto a cui è misurata la varianza

**La baseline congela il riferimento rispetto a cui è misurata la varianza**: Inserire la programmazione in baseline registra le date approvate come riferimento di prestazione, dopo accordo degli stakeholder su milestone e proprietà del float. La baseline portuale include la settimana di consegna gru, il gate di prontezza banchina e gli eventi di integrazione software, versionata e distribuita a operazioni e progetto vicino. L'esecuzione gestisce allora rispetto alla baseline con un piano di gestione programmazione che dichiara cadenza di aggiornamento, soglie di varianza e vie di modifica. Senza baseline, ogni conversazione di previsione rinegozia ciò che fu promesso. Con una, lo slittamento è un numero con una causa, il consumo di float è proprietà condivisa visibile e le opzioni di recupero possono essere valutate rispetto all'impegno originale.

Valuti la baseline in base al fatto che date approvate delle milestone siano versionate, condivise con parti dipendenti e controllate per modifiche.

## Mappare percorso critico e milestone

Costruisca e inserisca in baseline la programmazione di espansione del terminal tra opere civili, gru e incrementi software.

1. Pianifichi il ritmo di ciascun componente per approccio, con dettaglio nel breve termine e orizzonte a livello milestone distante.
2. Stimi i compiti significativi da benchmark e storia, usando valori a tre punti dove l'incertezza è ampia.
3. Sequenzi dipendenze incluse passaggio dragaggio, chiusure banchina e diversioni servizi con date confermate dai proprietari.
4. Tracci la catena gru per trovare il predecessore pacemaker e concentri contingenza e attenzione lì.
5. Concordi milestone e proprietà del float con gli stakeholder, poi inserisca in baseline e versioni la programmazione.
6. Pubblichi il piano di gestione programmazione: cadenza aggiornamento, soglie varianza e via di modifica.

```text
estratto schedule baseline
lavori civili berth: rete predictive, finestre marea, milestone settimana 40
gru: fabbricazione termina settimana 30, spedizione termina settimana 36
rinforzo quay parallelo: pronto settimana 36
montaggio settimane 36 to 42, poi commissioning fino alla settimana 44
commissioning gate: settimana 48, condiviso con port operations
software: increment ogni 3 settimane, evento integrazione settimana 44
esempio three-point: (10 + 4x14 + 18) / 6 = 14 settimane
baseline versione 1.0, progetto dredging dipendente notificato
```

L'estratto baseline mostra pianificazione ibrida che opera come artefatto unico. Il dettaglio agile software resta nel breve termine mentre il suo evento di integrazione si blocca alla catena gru, così nessuna delle due parti pretende via l'altro ritmo. Il calcolo a tre punti è registrato con i suoi input, rendendo verificabile la stima di quattordici settimane quando arrivano gli effettivi. Notificare il progetto vicino di dragaggio alla baseline trasforma il coordinamento da scoperta successiva in dipendenza gestita.

| Componente | Ritmo | Ancora chiave |
|---|---|---|
| Opere civili | Rete predittiva | Milestone marea settimana 40 |
| Gru | Milestone di approvvigionamento | Spedizione e banchina pronte settimana 36 |
| Software | Incrementi 3 settimane | Integrazione settimana 44 |

## Attenzione a queste trappole di consegna

- **Dettaglio uniforme ovunque.** Software distante sovrapianificato, opere meteo sottoprotette, sforzo sprecato in entrambe le direzioni.
- **Stime senza base.** Varianza non diagnosticabile dopo spreca la conversazione di recupero.
- **Dipendenze esterne assunte.** Date di passaggio non confermate dai vicini diventano sorprese critiche.
- **Contingenza diffusa uniformemente.** I predecessori pacemaker necessitano protezione, non quote uguali per tutti i compiti.
- **Nessuna baseline.** Lo slittamento diventa opinione perché nulla fu fissato rispetto a cui misurare.

:::predict Il compito C ha 6 giorni di **float totale** e 2 giorni di **float libero**. Slitta di 4 giorni. La data di fine del progetto si sposta?
No. Poiché lo slittamento di 4 giorni resta dentro i 6 giorni di **float totale** del compito C, la data di fine complessiva del progetto non è influenzata, anche se supera i 2 giorni di **float libero** e ritarda di 2 giorni il compito successore immediato.
:::

:::warning Osservi anche i percorsi quasi critici
Un percorso con solo 1 o 2 giorni di float può diventare il nuovo percorso critico dopo un lieve ritardo di un fornitore. Monitori le attività a float zero e quasi critiche a ogni ciclo di reporting.
:::

### Verificare con senso critico dipendenze e buffer della programmazione

Prima di pubblicare una programmazione in baseline, metta alla prova le durate ottimistiche con dati storici del team e stime a tre punti dove l'incertezza è alta. Verifichi che lead, lag, milestone di fornitori esterni e finestre di approvazione regolamentare stiano esplicitamente nel diagramma di rete, così che il percorso critico calcolato rifletta i veri vincoli operativi.

### Controllo rapido tra contesti predittivi, agili e ibridi

### Chiudere la decisione sul float senza muovere la data sbagliata

Per il controllo del float, lo scheduler possiede il calcolo di rete e il responsabile dell'attività conferma la fine effettiva. Registri i sei giorni di float totale del compito separatamente dai suoi due giorni di float libero prima di approvare qualunque risposta di recupero. Uno slittamento di quattro giorni usa tutti e due i giorni di float libero, quindi il successore immediato è previsto due giorni dopo. Lo stesso slittamento resta dentro i sei giorni di float totale del compito, lasciando due giorni di float totale; sotto le assunzioni di rete dichiarate, non sposta la data di fine del progetto. Il responsabile del progetto dovrebbe aggiornare la previsione del successore, ricalcolare il percorso e notificare quel responsabile, ma non dovrebbe riportare la fine del progetto come quattro giorni in ritardo.

La prova di accettazione è un estratto datato della programmazione che mostra date baseline e previste, entrambi i valori di float, la varianza di quattro giorni e la data risultante del successore. Lo scheduler registra il calcolo; il proprietario dell'attività convalida durata effettiva e rimanente; il proprietario del successore conferma l'impatto di passaggio. Il responsabile verifica poi gli altri percorsi e vincoli prima di pubblicare lo stato, poiché un vincolo separato o una logica cambiata potrebbe alterare la previsione di fine. Questa distinzione corrisponde anche al caso della programmazione del terminal nella lezione 8b, dove i 10 giorni lavorativi di float relativo alla rete della spedizione e il margine di gate di 10 giorni sono misure diverse. L'aggiornamento settimanale dovrebbe preservare la baseline, mostrare quale float è stato consumato e assegnare una decisione di recupero solo se la previsione ricalcolata minaccia il gate approvato.

:::exam-lens Che cosa verifica l'ECO di luglio 2026
- Prepari ritmi di programmazione per approccio con giunture allineate su un artefatto unico.
- Stimi da storia e benchmark, con valori registrati a tre punti.
- Confermi dipendenze esterne con proprietari e date prima della baseline.
- Inserisca milestone approvate in baseline sotto controllo modifiche con un piano di gestione.
:::
