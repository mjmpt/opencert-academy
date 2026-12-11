---
id: pmp-l-prc-8
exam: pmp
lang: it
title: "Pianificare e gestire la programmazione: costruire e baseline"
summary: "Prepari la programmazione per l'approccio scelto, stimi i compiti e inserisca il piano in baseline."
---

## Scenario

Un'autorità portuale pianifica l'espansione di un terminal che include opere civili, approvvigionamento gru e un nuovo sistema operativo. Le opere civili seguono finestre meteo e tabelle di marea. Le gru portano un tempo di produzione di diciotto mesi. Il team software lavora in incrementi agili ma deve integrarsi con date fisse di commissioning. Il responsabile del programma deve costruire una programmazione unica che onori la spina dorsale predittiva, stimare i compiti con prove, coordinarsi con le operazioni portuali e il progetto di dragaggio vicino e inserire la programmazione in baseline così che la varianza successiva abbia qualcosa di onesto rispetto a cui misurarsi.

## Cosa è necessario sapere

### La preparazione della programmazione segue l'approccio di sviluppo

**La preparazione della programmazione segue l'approccio di sviluppo**: Preparare una programmazione inizia dall'approccio selezionato per componente. Le opere civili ottengono una rete predittiva supportata da vincoli di marea e meteo. Le gru ottengono milestone di approvvigionamento a ritroso dal tempo di produzione. Gli incrementi software ottengono piani di iterazione fissati alle date di integrazione invece di pretendere che l'ambito delle funzionalità sia fisso trimestri prima. La coerenza ibrida viene dalle giunture: gli eventi di integrazione software si allineano a consegna gru e date di prontezza banchina nella spina dorsale. Un artefatto unico di programmazione porta tutti e tre i ritmi con i loro diversi orizzonti di pianificazione, dettagliato nel breve termine e a livello milestone più lontano. Forzare dettaglio uniforme ovunque spreca sforzo di pianificazione sul software distante e sottocommette le opere dipendenti dal meteo in cui le date sono implacabili.

Valuti la preparazione in base al fatto che il ritmo di programmazione di ciascun componente corrisponda al suo approccio e le giunture si allineino alle date di spina dorsale.

### La stima usa benchmark, storia e tre punti

**La stima usa benchmark, storia e tre punti**: Le stime dei compiti combinano durate attività, dipendenze, milestone e dove rilevante story point, radicati in dati storici e benchmark. Il team portuale benchmarka l'erezione gru rispetto a due terminali comparabili e usa stime a tre punti dove l'incertezza è ampia. Un pacchetto con ottimistico 10, più probabile 14 e pessimistico 18 settimane stima a 10 più 4 volte 14 più 18, tutto diviso 6, dando 14 settimane. I tassi storici di fermo per marea aggiustano le durate civili invece di lasciare il meteo come caveat verbale. Stime registrate con la loro base permettono che la varianza successiva sia diagnosticata come errore di stima, ritardo di esecuzione o cambio di ambito, tre cause che richiedono tre risposte diverse.

Valuti le stime in base al fatto che base, fonte storica e valori a tre punti siano registrati per compito significativo.

### Dipendenze e coordinamento espongono i vincoli reali

**Dipendenze e coordinamento espongono i vincoli reali**: Creare la programmazione significa sequenziare per dipendenze, incluse quelle esterne: passaggio canale del progetto di dragaggio, chiusure banchina delle operazioni portuali e diversioni di servizi di proprietà della città. Le riunioni di coordinamento con le operazioni fissano le finestre di chiusura prima che la rete si indurisca su desideri. La catena di dipendenza dell'erezione gru è implacabile: produzione, spedizione, rinforzo banchina, erezione, commissioning. Tracciare tale catena rivela le opere di banchina come predecessore pacemaker, così attenzione gestionale e contingenza stanno lì invece di diffondersi uniformemente. L'onestà sulle dipendenze presto converte sorprese dopo in rischi monitorati con responsabili già nominati.

Valuti la rete in base al fatto che dipendenze esterne portino responsabili e date confermate dai loro proprietari.

### La baseline congela il riferimento rispetto a cui è misurata la varianza

**La baseline congela il riferimento rispetto a cui è misurata la varianza**: Inserire la programmazione in baseline registra le date approvate come riferimento di prestazione, dopo accordo degli stakeholder su milestone e proprietà del float. La baseline portuale include la settimana di consegna gru, il gate di prontezza banchina e gli eventi di integrazione software, versionata e distribuita a operazioni e progetto vicino. L'esecuzione gestisce allora rispetto alla baseline con un piano di gestione programmazione che dichiara cadenza di aggiornamento, soglie di varianza e vie di modifica. Senza baseline, ogni conversazione di previsione rinegozia ciò che fu promesso. Con una, lo slittamento è un numero con una causa, il consumo di float è proprietà condivisa visibile e le opzioni di recupero possono essere valutate rispetto all'impegno originale.

Valuti la baseline in base al fatto che date approvate delle milestone siano versionate, condivise con parti dipendenti e controllate per modifiche.

La verifica richiede una osservazione nuova, non il ricordo dell'azione appena compiuta. Riapra il registro per la programmazione baseline con stime e dipendenze e confronti il valore precedente, la decisione presa e il valore successivo negli stessi campi. Verifichi anche la persistenza insieme al risultato immediato: un accordo archiviato nel posto sbagliato, una data rivista che non è mai arrivata alla programmazione condivisa o una nota su uno stakeholder archiviata nel gruppo sbagliato supereranno un controllo rapido e falliranno alla revisione successiva. Osservi anche lateralmente gli elementi vicini. Se un piano è cambiato, confermi che il registro, la backlog o la lista di comunicazione correlati puntino ancora alla versione corrente. Registri la fonte esatta consultata, la data e il campo che ha dimostrato il successo, così un revisore può ripetere il controllo senza chiederLe di ricostruire il ragionamento. Tale abitudine trasforma una risposta plausibile in prova, e la prova è ciò che le opzioni di scenario premiano quando due scelte suonano utili ma solo una corrisponde all'obiettivo dichiarato, al vincolo e al momento del ciclo di vita del progetto.

## Come funziona nella pratica

Costruisca e inserisca in baseline la programmazione di espansione del terminal tra opere civili, gru e incrementi software.

1. Pianifichi il ritmo di ciascun componente per approccio, con dettaglio nel breve termine e orizzonte a livello milestone distante.
2. Stimi i compiti significativi da benchmark e storia, usando valori a tre punti dove l'incertezza è ampia.
3. Sequenzi dipendenze incluse passaggio dragaggio, chiusure banchina e diversioni servizi con date confermate dai proprietari.
4. Tracci la catena gru per trovare il predecessore pacemaker e concentri contingenza e attenzione lì.
5. Concordi milestone e proprietà del float con gli stakeholder, poi inserisca in baseline e versioni la programmazione.
6. Pubblichi il piano di gestione programmazione: cadenza aggiornamento, soglie varianza e via di modifica.

```text
schedule baseline extract (extract)
civil berth works: predictive network, tide windows, milestone week 40
crane chain: manufacture 30 weeks, ship 6, quay ready week 34, erect weeks 38 to 44
commissioning gate: week 48, shared with port operations
software: increments every 3 weeks, integration event week 44
three point example: (10 + 4x14 + 18) / 6 = 14 weeks
baseline version 1.0, dependent dredging project notified
```

L'estratto baseline mostra pianificazione ibrida che opera come artefatto unico. Il dettaglio agile software resta nel breve termine mentre il suo evento di integrazione si blocca alla catena gru, così nessuna delle due parti pretende via l'altro ritmo. Il calcolo a tre punti è registrato con i suoi input, rendendo verificabile la stima di quattordici settimane quando arrivano gli effettivi. Notificare il progetto vicino di dragaggio alla baseline trasforma il coordinamento da scoperta successiva in dipendenza gestita.

| Componente | Ritmo | Ancora chiave |
|---|---|---|
| Opere civili | Rete predittiva | Milestone marea settimana 40 |
| Gru | Milestone di approvvigionamento | Banchina pronta settimana 34 |
| Software | Incrementi 3 settimane | Integrazione settimana 44 |

## Errori comuni

- **Dettaglio uniforme ovunque.** Software distante sovrapianificato, opere meteo sottoprotette, sforzo sprecato in entrambe le direzioni.
- **Stime senza base.** Varianza non diagnosticabile dopo spreca la conversazione di recupero.
- **Dipendenze esterne assunte.** Date di passaggio non confermate dai vicini diventano sorprese critiche.
- **Contingenza diffusa uniformemente.** I predecessori pacemaker necessitano protezione, non quote uguali per tutti i compiti.
- **Nessuna baseline.** Lo slittamento diventa opinione perché nulla fu fissato rispetto a cui misurare.

## Focus sull'esame

- Prepari ritmi di programmazione per approccio con giunture allineate su un artefatto unico.
- Stimi da storia e benchmark, con valori registrati a tre punti.
- Confermi dipendenze esterne con proprietari e date prima della baseline.
- Inserisca milestone approvate in baseline sotto controllo modifiche con un piano di gestione.

## Riepilogo

- La preparazione della programmazione segue l'approccio di sviluppo: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- La stima usa benchmark, storia e tre punti: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- Dipendenze e coordinamento espongono i vincoli reali: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- La baseline congela il riferimento rispetto a cui è misurata la varianza: mantenga insieme in un unico registro responsabile nominato, prova corrente e prossimo punto di riesame.
- Lavori sulla programmazione baseline con stime e dipendenze in un ordine fisso: osservi, decida con le persone giuste, registri, poi verifichi con una lettura nuova.
- Scelga l'opzione che protegge l'obiettivo del progetto e le persone che devono usare il risultato, non l'opzione che sembra soltanto attiva.
