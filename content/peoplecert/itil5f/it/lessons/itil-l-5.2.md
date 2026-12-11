---
id: itil-l-5.2
exam: itil5f
lang: it
title: "Mappatura e gestione dei value stream"
summary: "Spiegare lo scopo di mappatura e gestione, la relazione tra loro e gli elementi di una mappa utile."
---

## Scenario

Un team ospedaliero per le dimissioni disegna il proprio flusso su una lavagna dopo un inverno di attese delle barelle. L'immagine mostra dodici passaggi e tre code, ma nessuno registra tempi, responsabili o dove le lettere di dimissione rimbalzano indietro per correzioni. Due mesi dopo il manifesto è obsoleto e le attese siedono in un posto diverso. Il responsabile operativo riavvia il lavoro correttamente: mappi lo stato corrente con tempi misurati per passaggio, concordi lo stato futuro, poi gestisca lo stream settimanalmente contro metriche di flusso così la mappa resta uno strumento di lavoro invece di decorazione murale.

## Ciò che deve sapere

### La mappatura rende il flusso visibile e misurabile

La mappatura dei value stream registra i passaggi che una domanda segue, le code tra i passaggi, i passaggi di consegna e il tempo che ogni passaggio impiega o attende. Una buona mappa misura il tempo di lavoro separatamente dal tempo di attesa, perché le attese di solito dominano il tempo di flusso e si nascondono nei passaggi. Contrassegna anche i cicli di rilavorazione, dove informazioni mancanti rimandano indietro il lavoro. Lo scopo è la qualità delle decisioni: lo sforzo di miglioramento va al vincolo misurato invece che al reclamo più rumoroso.

Giudichi una mappa da se tempi, code e responsabili sono registrati. Un diagramma di caselle senza misure è un'opinione, non una mappa dello stato corrente.

### La gestione mantiene lo stream in miglioramento dopo la mappa

La gestione dei value stream è la disciplina continua che revisiona metriche di flusso, rimuove blocchi e regola lo stream quando domanda e capacità cambiano. La mappatura risponde a dove siamo ora e dove vogliamo essere. La gestione risponde a come lo stream performa questa settimana, cosa è cambiato e quale vincolo attaccare dopo. I team che mappano una volta e non gestiscono mai di solito vedono il vincolo migrare a un nuovo passaggio mentre i loro miglioramenti mirano al vecchio.

Scelga un linguaggio di gestione quando uno scenario coinvolge revisioni settimanali, colli di bottiglia migranti o una mappa che ha smesso di corrispondere alla realtà.

### Elementi di una mappa utile di value stream

Una mappa utilizzabile mostra l'evento trigger, ogni passaggio in sequenza, il responsabile di ogni passaggio, dimensioni delle code o tempi di attesa, tempi di lavoro, passaggi di consegna e i loro tassi di fallimento, e la misura di esito alla fine. Contrassegna i passaggi abilitanti e i fornitori esterni con la stessa cura dei passaggi interni. Date e fonti dati contano, perché una mappa disegnata a memoria a gennaio inganna le decisioni a giugno. L'elemento finale è l'insieme di misure: tempo di flusso, throughput, tasso di rilavorazione e qualità dell'esito.

Quando un'opzione d'esame elenca gli elementi della mappa, preferisca l'insieme completo: passaggi, responsabili, attese, passaggi di consegna, rilavorazioni e metriche di esito, ciascuno legato a una fonte dati.

### La progettazione dello stato futuro segue il vincolo misurato

Dopo che lo stato corrente è misurato, il team progetta uno stato futuro che attacca il blocco vincolo, lo protegge con criteri di ingresso e limiti di lavoro, e dichiara il guadagno atteso sui tempi di flusso. Cambiamenti piccoli e reversibili verificati sullo stream reale battono le grandi riprogettazioni disegnate nei workshop. Ogni cambiamento dello stato futuro ottiene un responsabile e una data di revisione, il che converte la mappa da analisi a gestione. Il caso delle dimissioni ospedaliere è migliorato solo quando la qualità delle lettere al passaggio del reparto è stata misurata e corretta, tagliando i ritorni che riempivano la coda.

Colleghi ogni affermazione sullo stato futuro a un valore misurato dello stato corrente. I benefici non misurati sono speranze, e le risposte d'esame raramente premiano le speranze rispetto alle evidenze.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per lo stream di dimissione ospedaliera e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Come funziona nella pratica

Costruisca una mappa dello stato corrente per le dimissioni ospedaliere, poi progetti e gestisca lo stato futuro.

1. Percorra venti dimissioni recenti end to end e temporizzi ogni passaggio e coda dai record di sistema.
2. Aggiunga responsabili, conteggi dei fallimenti dei passaggi e ragioni dei ritorni a ogni passaggio sulla mappa.
3. Pubblichi lo stato corrente con il tempo di flusso diviso in tempo di lavoro e tempo di attesa per passaggio.
4. Progetti lo stato futuro intorno al blocco di attesa più grande, con criteri di ingresso per quel passaggio.
5. Assegni la proprietà dello stream e una revisione settimanale che tracci tempo di flusso, throughput e rilavorazioni.
6. Aggiorni la mappa dopo ogni cambiamento così la prossima decisione sul vincolo usa misure fresche.

```text
trigger: decision to discharge
steps: summary, pharmacy, transport, bed release (owners recorded)
measure per step: work minutes, queue minutes, bounce back rate
outcome measures: total flow time, discharges per day, readmission watch
review: weekly, stream owner accountable
```

Noto come gli elementi trasformano un manifesto in uno strumento. I responsabili rendono i passaggi azionabili, le misure di attesa espongono il vincolo reale, e il ritmo settimanale di gestione mantiene onesta la mappa quando il vincolo si muove. La relazione conta per l'esame: la mappatura diagnostica, la gestione sostiene. Gli scenari che lodano un esercizio una tantum di mappatura ma non revisionano mai il flusso descrivono una gestione dei value stream incompleta.

| Elemento della mappa | Cosa registrare | Domanda a cui risponde |
|---|---|---|
| Passaggi e responsabili | Sequenza più team o fornitore responsabile | Dove va il lavoro, e chi possiede ogni passaggio? |
| Tempi e code | Tempo di lavoro, tempo di attesa, dimensione coda per passaggio | Dove si accumula davvero il tempo di flusso? |
| Passaggi di consegna e rilavorazioni | Conteggi dei fallimenti e ragioni dei ritorni | Dove la qualità perde tra i passaggi? |
| Misure di esito | Tempo di flusso, throughput, qualità dell'esito | Lo stream sta migliorando per il consumatore? |

## Errori comuni

- **Disegnare passaggi senza misure.** Il tempo di flusso si nasconde nelle attese, quindi mappe non misurate deviano lo sforzo.
- **Mappare una volta e non gestire mai.** I vincoli migrano, quindi il manifesto presto descrive il trimestre scorso.
- **Mediare via i picchi.** Il comportamento delle code nei momenti intensi decide il tempo di flusso, non le medie tranquille.
- **Riprogettare tutto insieme.** Verifichi cambiamenti al vincolo misurato, impari, poi estenda.
- **Lasciare i fornitori fuori dalla mappa.** I passaggi esterni fissano attese reali e tassi di ritorno.

## Focus d'esame

- Dichiari lo scopo della mappatura dei value stream: visibilità misurata del flusso.
- Dichiari lo scopo della gestione dei value stream: revisione e regolazione sostenute del flusso.
- Elenchi gli elementi della mappa e associ ciascuno alla decisione che supporta.
- Preferisca la rimozione misurata del vincolo alle esortazioni generali a lavorare più velocemente.

## Riepilogo

- lo stream di dimissione ospedaliera Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **La mappatura rende il flusso visibile e misurabile**: La mappatura dei value stream registra i passaggi che una domanda segue, le code tra i passaggi, i passaggi di consegna e il tempo che ogni passaggio impiega o attende.
- **La gestione mantiene lo stream in miglioramento dopo la mappa**: La gestione dei value stream è la disciplina continua che revisiona metriche di flusso, rimuove blocchi e regola lo stream quando domanda e capacità cambiano.
- **Elementi di una mappa utile di value stream**: Una mappa utilizzabile mostra l'evento trigger, ogni passaggio in sequenza, il responsabile di ogni passaggio, dimensioni delle code o tempi di attesa, tempi di lavoro, passaggi di consegna e i loro tassi di fallimento, e la misura di esito alla fine.
- **La progettazione dello stato futuro segue il vincolo misurato**: Dopo che lo stato corrente è misurato, il team progetta uno stato futuro che attacca il blocco vincolo, lo protegge con criteri di ingresso e limiti di lavoro, e dichiara il guadagno atteso sui tempi di flusso.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
