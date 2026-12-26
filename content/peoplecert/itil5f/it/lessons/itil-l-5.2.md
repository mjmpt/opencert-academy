---
id: "itil-l-5.2"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-5.2"]
lang: "it"
title: "Mappatura e gestione dei value stream"
summary: "Spiegare lo scopo di mappatura e gestione, la relazione tra loro e gli elementi di una mappa utile."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: "https://www.peoplecert.org/help-and-support/faq-itil"
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisione delle attese alla dimissione
Dopo un inverno di attese ai trolley, il team disegna dodici caselle ma non misura lavoro, attesa, owner o ritorni dalla farmacia per firme mancanti. Due mesi dopo la mappa è obsoleta e i colli di bottiglia si sono spostati. Unire Value Stream Mapping e Management trasforma il poster in gestione continua.
:::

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

## Mappare il value stream delle dimissioni

```oca-walkthrough
{
  "id": "itil-l-5-2-vsm-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Stream Mapping & Management",
  "title": "Value stream delle dimissioni ospedaliere: evidenziare attese nascoste e cicli di rilavorazione",
  "caption": "Separare il tempo di lavoro dall’attesa in coda e dalle rilavorazioni di ritorno rivela il vero vincolo nelle dimissioni, così la gestione settimanale interviene sul passaggio giusto.",
  "trademark": "Schema illustrativo di gestione dei servizi. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "nodes": [
    {
      "id": "trig",
      "role": "Trigger",
      "label": "Decisione di dimissione"
    },
    {
      "id": "ward",
      "role": "Passaggio 1 (reparto)",
      "label": "Riepilogo di dimissione"
    },
    {
      "id": "pharm",
      "role": "Passaggio 2 (farmacia)",
      "label": "Consegna dei farmaci"
    },
    {
      "id": "trans",
      "role": "Passaggio 3 (fornitore)",
      "label": "Trasporto del paziente"
    },
    {
      "id": "bed",
      "role": "Esito",
      "label": "Letto disponibile"
    }
  ],
  "edges": [
    {
      "from": "trig",
      "to": "ward",
      "label": "attesa 25 min"
    },
    {
      "from": "ward",
      "to": "pharm",
      "label": "38% di ritorni"
    },
    {
      "from": "pharm",
      "to": "trans",
      "label": "attesa 95 min"
    },
    {
      "from": "trans",
      "to": "bed",
      "label": "completo e chiaro"
    }
  ],
  "steps": [
    {
      "label": "1. Ancorare la mappa al trigger e allo stato attuale misurato",
      "note": "Esaminare 20 dimissioni recenti usando i timestamp reali del sistema, non stime. Registrare separatamente i minuti di lavoro attivo e quelli di attesa in coda per ogni passaggio.",
      "activeNodes": [
        "trig",
        "ward"
      ],
      "activeEdge": "trig->ward",
      "states": {
        "trig": "Convalida del medico",
        "ward": "Lavoro 15 min / Attesa 25 min"
      },
      "badge": "Senza tempi misurati, le caselle sono opinioni, non una mappa"
    },
    {
      "label": "2. Evidenziare il vincolo misurato e il ciclo di rilavorazione",
      "note": "Le misurazioni mostrano che il 38% dei riepiloghi di reparto torna dalla farmacia per firme mancanti, riempiendo di nuovo le code e aggiungendo oltre 95 minuti di ritardo a valle.",
      "activeNodes": [
        "ward",
        "pharm"
      ],
      "activeEdge": "ward->pharm",
      "states": {
        "pharm": "Ciclo di rilavorazione individuato"
      },
      "badge": "Completare i dati del reparto riduce rapidamente le code in farmacia"
    },
    {
      "label": "3. Includere fornitori esterni e passaggi abilitanti",
      "note": "La pianificazione del trasporto esterno dei pazienti è mappata con un responsabile e un tempo di attesa dedicati, così i colli di bottiglia esterni restano visibili accanto a quelli interni.",
      "activeNodes": [
        "pharm",
        "trans"
      ],
      "activeEdge": "pharm->trans",
      "states": {
        "trans": "SLA del fornitore monitorato"
      },
      "badge": "Escludere i fornitori dalla mappa nasconde le attese reali del consumer"
    },
    {
      "label": "4. Gestire settimanalmente lo stato futuro mentre i vincoli si spostano",
      "note": "Ogni settimana il Stream Owner rivede il tempo totale di flusso, la percentuale di ritorni e il ritmo di liberazione dei letti, aggiornando la mappa quando il collo di bottiglia si sposta dalla farmacia al trasporto.",
      "activeNodes": [
        "trans",
        "bed"
      ],
      "activeEdge": "trans->bed",
      "states": {
        "bed": "Revisione settimanale VSM"
      },
      "badge": "La mappatura formula la diagnosi; la gestione migliora il flusso nel tempo"
    }
  ]
}
```
## Come funziona nella pratica

Costruisca una mappa dello stato corrente per le dimissioni ospedaliere, poi progetti e gestisca lo stato futuro.

1. Percorra venti dimissioni recenti end to end e temporizzi ogni passaggio e coda dai record di sistema.
2. Aggiunga responsabili, conteggi dei fallimenti dei passaggi e ragioni dei ritorni a ogni passaggio sulla mappa.
3. Pubblichi lo stato corrente con il tempo di flusso diviso in tempo di lavoro e tempo di attesa per passaggio.
4. Progetti lo stato futuro intorno al blocco di attesa più grande, con criteri di ingresso per quel passaggio.
5. Assegni la proprietà dello stream e una revisione settimanale che tracci tempo di flusso, throughput e rilavorazioni.
6. Aggiorni la mappa dopo ogni cambiamento così la prossima decisione sul vincolo usa misure fresche.

```text
Scorecard settimanale VSM dimissioni ospedaliere:
- Tempo flusso: ordine dimissione medico -> letto liberato (baseline 265m -> corrente 175m)
- Rilavorazione (%C&A): passaggio pulito reparto -> farmacia (baseline 62% -> corrente 91%)
- Attesa in spostamento: farmacia -> trasporto (sale a 95m durante cambio turno delle 16:00)
- Vincolo sicurezza: tasso riammissione non pianificata a 7 giorni stabile (nessuna dimissione prematura)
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

:::predict Perché una mappa separa lavoro attivo e attesa in coda per ogni step?
Separare minuti di lavoro attivo e minuti in coda mostra che gran parte del tempo totale è attesa nei passaggi. Fonderli in un numero nasconde le code e induce a velocizzare la digitazione invece di rimuovere handoff e rilavorazioni.
:::

:::exam-lens Punti d’esame per itil-5.2
Mapping crea visibilità misurata dello stato corrente e futuro; Management rivede metriche e vincoli nel tempo. Includa trigger, step e owner, tempi di lavoro e attesa, handoff, rilavorazioni, fonti datate e misure di esito.
:::

## Riepilogo

- lo stream di dimissione ospedaliera Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **La mappatura rende il flusso visibile e misurabile**: La mappatura dei value stream registra i passaggi che una domanda segue, le code tra i passaggi, i passaggi di consegna e il tempo che ogni passaggio impiega o attende.
- **La gestione mantiene lo stream in miglioramento dopo la mappa**: La gestione dei value stream è la disciplina continua che revisiona metriche di flusso, rimuove blocchi e regola lo stream quando domanda e capacità cambiano.
- **Elementi di una mappa utile di value stream**: Una mappa utilizzabile mostra l'evento trigger, ogni passaggio in sequenza, il responsabile di ogni passaggio, dimensioni delle code o tempi di attesa, tempi di lavoro, passaggi di consegna e i loro tassi di fallimento, e la misura di esito alla fine.
- **La progettazione dello stato futuro segue il vincolo misurato**: Dopo che lo stato corrente è misurato, il team progetta uno stato futuro che attacca il blocco vincolo, lo protegge con criteri di ingresso e limiti di lavoro, e dichiara il guadagno atteso sui tempi di flusso.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
