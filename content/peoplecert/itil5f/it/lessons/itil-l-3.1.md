---
id: "itil-l-3.1"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-3.1"]
lang: "it"
title: "Il ciclo di vita di prodotto e servizio"
summary: "Spiegare il ciclo di vita, le sue fasi e il suo uso iterativo nelle decisioni di gestione."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: "https://www.peoplecert.org/help-and-support/faq-itil"
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ciclo di vita della piattaforma di trasporto
Una piattaforma di informazioni passeggeri, nata come pilota cittadino cinque anni fa, integra orari bus, avvisi, link ai biglietti e informazioni di accessibilità da quattro fornitori. Gli aggiornamenti settimanali degli orari sono reversibili; modifiche all’accessibilità o agli acquisti richiedono garanzie più profonde. Serve governare tutto con un ciclo di vita condiviso.
:::

## Ciò che deve sapere

### Le fasi del ciclo di vita seguono il valore, non le date di progetto

Il ciclo di vita di prodotto e servizio descrive l'arco dalla scoperta di un bisogno, attraverso progettazione, costruzione o acquisizione, transizione, esercizio, erogazione e supporto, fino a miglioramento e ritiro. Le fasi si sovrappongono in pratica perché il feedback dall'esercizio può innescare riprogettazioni mentre il servizio è ancora attivo. Decisioni su acquisti, personale e governance differiscono per fase, quindi leggere male la fase porta ad approvazioni e misure sbagliate. Un servizio stabile richiede misure operative, mentre una nuova offerta richiede evidenze di scoperta e progettazione.

Localizzi lo scenario nel ciclo di vita prima di giudicare l'urgenza. Una richiesta di ritirare un canale di avvisi duplicativo appartiene a un tipo di decisione diverso da una richiesta di scoprire la domanda per un nuovo canale.

### L'iterazione avviene dentro il ciclo di vita

Iterazione significa ripetere il lavoro di fase in cicli brevi usando il feedback, invece di completare ogni fase una volta in una lunga sequenza. La scoperta può essere rivista dopo che arrivano i dati operativi. La progettazione può essere regolata dopo le lezioni della transizione. Il lavoro di costruzione può procedere in incrementi che i clienti verificano presto. L'iterazione non rimuove le fasi; le programma ripetutamente a una scala corrispondente a rischio e velocità del feedback. I rilasci settimanali degli orari richiedono cicli interni veloci dentro un quadro operativo stabile.

Scelga l'iterazione quando il feedback è frequente e la reversibilità è alta. Scelga un'assicurazione più completa quando rischio, regolamentazione o costo di reversione sono alti. Le opzioni d'esame verificano questo giudizio di corrispondenza.

### La proprietà del ciclo di vita sopravvive alla fine dei progetti

I progetti finiscono, prodotti e servizi persistono. Il ciclo di vita richiede un responsabile che porti la responsabilità attraverso i confini dei progetti: qualità dell'esito, esperienza del consumatore, prestazioni del fornitore e tempi di ritiro. Senza questa continuità, ogni progetto ottimizza il proprio deliverable e nessuno possiede il servizio che invecchia, le soluzioni alternative che si accumulano o la decisione di ritirarlo. Il pensiero per ciclo di vita assegna la visione lunga a un ruolo nominato anche quando l'erogazione è organizzata come progetti temporanei.

Si chieda chi possiede l'offerta dopo la chiusura del progetto. La proprietà orfana è la lacuna che il concetto di ciclo di vita esiste per prevenire.

### Il ciclo di vita impedisce la proprietà orfana

I servizi orfani appaiono quando i team di costruzione si sciolgono al lancio e gli operatori ereditano scelte non documentate. La gestione del ciclo di vita mantiene proprietà, misure e criteri di ritiro legati all'offerta attraverso le fasi. Il miglioramento continuo alimenta ogni fase, mentre la governance osserva le transizioni di fase dove costo e rischio saltano. Anche la sostenibilità appartiene qui: ritirare canali duplicati riduce costo del fornitore e confusione degli utenti allo stesso tempo.

Si chieda quale fase possiede la decisione corrente e quale record prova che l'offerta appartiene lì. Evidenze di fase mancanti di solito significano che la lacuna reale è la proprietà, non lo sforzo.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per la mappa del ciclo di vita delle informazioni per i passeggeri e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Fasi iterative del ciclo di vita

```oca-walkthrough
{
  "id": "itil-l-3-1-lifecycle-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Product and Service Lifecycle",
  "title": "Fasi iterative nel ciclo di vita di prodotti e servizi",
  "caption": "Le fasi possono sovrapporsi e ripetersi in base al feedback operativo e al rischio, invece di susseguirsi una sola volta in modo rigido.",
  "trademark": "Schema illustrativo di gestione dei servizi. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "nodes": [
    {
      "id": "disc",
      "role": "Fase 1",
      "label": "Esplorare e progettare"
    },
    {
      "id": "build",
      "role": "Fase 2",
      "label": "Acquisire e costruire"
    },
    {
      "id": "trans",
      "role": "Fase 3",
      "label": "Transizione"
    },
    {
      "id": "ops",
      "role": "Fase 4",
      "label": "Operare, erogare e supportare"
    },
    {
      "id": "ret",
      "role": "Fase 5",
      "label": "Migliorare o ritirare"
    }
  ],
  "edges": [
    {
      "from": "disc",
      "to": "build",
      "label": "ambito convalidato"
    },
    {
      "from": "build",
      "to": "trans",
      "label": "rilascio operativo"
    },
    {
      "from": "trans",
      "to": "ops",
      "label": "controllo di prontezza"
    },
    {
      "from": "ops",
      "to": "ret",
      "label": "evidenze dal servizio attivo"
    }
  ],
  "steps": [
    {
      "label": "1. Esplorare la domanda reale e definire i vincoli",
      "note": "Convalidare la domanda dei passeggeri, i requisiti di accessibilità e l’ambito dei fondi prima di impegnare spesa tecnica o di approvvigionamento.",
      "activeNodes": [
        "disc"
      ],
      "states": {
        "disc": "Domanda e progetto definiti"
      },
      "badge": "Misure nella fase sbagliata portano ad approvazioni errate"
    },
    {
      "label": "2. Acquisire o costruire incrementi operativi",
      "note": "Sviluppare aggiornamenti ai feed degli orari o acquisire moduli partner includendo monitoraggio, runbook e criteri di rollback fin dal primo giorno.",
      "activeNodes": [
        "disc",
        "build"
      ],
      "activeEdge": "disc->build",
      "states": {
        "build": "Incremento costruito"
      },
      "badge": "I progetti finiscono, la responsabilità sul ciclo di vita continua"
    },
    {
      "label": "3. Passare in sicurezza all’uso operativo",
      "note": "Adeguare la velocità dei controlli al rischio: verifiche automatizzate rapide per aggiornamenti settimanali reversibili degli orari, controlli di prontezza più approfonditi per grandi cambiamenti di accessibilità o contrattuali.",
      "activeNodes": [
        "build",
        "trans",
        "ops"
      ],
      "activeEdge": "trans->ops",
      "states": {
        "trans": "Controllo superato",
        "ops": "Servizio operativo"
      },
      "badge": "La velocità d’iterazione è proporzionata a reversibilità e rischio"
    },
    {
      "label": "4. Usare il feedback operativo per iterare o ritirare canali duplicati",
      "note": "Le evidenze operative tornano a Esplorare e progettare per guidare miglioramenti, oppure avviano il ritiro pianificato dei canali di avviso legacy sovrapposti.",
      "activeNodes": [
        "ops",
        "ret"
      ],
      "activeEdge": "ops->ret",
      "states": {
        "ret": "Iterare o ritirare"
      },
      "badge": "Ritirare i canali ridondanti riduce costi e confusione degli utenti"
    }
  ]
}
```
## Come funziona nella pratica

Mappi il servizio di informazioni per i passeggeri attraverso il suo ciclo di vita e fissi le regole di iterazione per il cambiamento settimanale degli orari.

1. Collochi ogni capacità corrente in scoperta, progettazione, acquisizione o costruzione, transizione, esercizio, erogazione e supporto, o ritiro.
2. Contrassegni come rischi di ciclo di vita nel record le capacità con responsabili o misure mancanti.
3. Definisca il ciclo settimanale di iterazione: controllo dei dati orari, piccolo rilascio, avviso agli utenti, osservazione degli incidenti.
4. Definisca il ciclo più lento per cambiamenti di accessibilità e approvvigionamento che necessitano assicurazione più completa.
5. Fissi criteri di ritiro per i canali di avvisi duplicati, con periodi di preavviso ai consumatori.
6. Pubblichi la mappa del ciclo di vita nel record di servizio e la revisioni a ogni riunione trimestrale di pianificazione.

```text
Record di governance del ciclo di vita piattaforma trasporti:
- Service Owner: Passenger Information Service Owner (responsabilità trasversale ai supplier)
- Ciclo rapido (settimanale): feed orari -> controllo automatico schema/rollback -> Transition -> operativo
- Ciclo con gate (cambiamenti rilevanti): accessibilità/contratti supplier -> Discover/Design -> gate completo di prontezza
- Ciclo feedback: temi di supporto e log avvisi mancati revisionati ogni due settimane nel backlog Design
- Azione ritiro: feed SMS legacy duplicato da dismettere in Q3 dopo avviso agli utenti
```

La mappa chiude l'abitudine del riavvio. Il cambiamento settimanale diventa un'iterazione pianificata dentro l'esercizio invece di una crisi trimestrale. Le decisioni lente mantengono il loro percorso di assicurazione. La proprietà di fase sopravvive ai cambi di fornitore perché il record, non la memoria personale, porta la storia dell'offerta.

| Fase del ciclo di vita | Decisione tipica | Evidenza necessaria |
|---|---|---|
| Scoperta e progettazione | Forma del problema e della soluzione | Evidenze di domanda e fattibilità |
| Acquisizione e costruzione | Fare, acquistare o collaborare | Test di costo, rischio e aderenza |
| Transizione | Rilascio nell'uso reale | Piano di preparazione e ritorno indietro |
| Esercizio e supporto | Eseguire e migliorare | Misure di esito ed esperienza |

## Errori comuni

- **Trattare il ciclo di vita come un nastro trasportatore a senso unico.** Il feedback rimanda legittimamente il lavoro a fasi precedenti.
- **Iterare tutto alla stessa velocità.** I cambiamenti ad alto rischio richiedono assicurazione più completa delle correzioni ai dati orari.
- **Sciogliere la proprietà al lancio.** Gli operatori ereditano costo e rischio che chi costruisce deve aiutare a prevenire.
- **Ignorare il ritiro.** I canali duplicati consumano denaro e confondono gli utenti finché qualcuno non li ritira.
- **Confondere le date di progetto con le fasi.** Una pietra miliare di calendario non prova la prontezza nel ciclo di vita.

## Focus d'esame

- Localizzi la fase dell'offerta prima di giudicare quale decisione o misura si adatta.
- Associ la velocità di iterazione a frequenza del feedback e costo di reversione.
- Mantenga proprietà e criteri di ritiro legati attraverso tutte le fasi.
- Respinga le descrizioni del ciclo di vita a singolo passaggio nelle opzioni di scenario.

:::predict Quali modifiche del servizio possono usare iterazioni rapide e quali richiedono assurance approfondita?
Gli aggiornamenti settimanali degli orari sono frequenti, a basso rischio e facilmente reversibili, quindi vanno in un ciclo rapido e standardizzato. Riservi controlli approfonditi ai cambiamenti difficili da invertire, come modifiche importanti all’accessibilità o ai contratti dei fornitori.
:::

:::warning Errori nel ciclo di vita
Non trattare il ciclo come waterfall a passaggio unico: le evidenze operative tornano a scoperta, progettazione e build. Non usare la stessa velocità per ogni modifica. La responsabilità continua dopo la chiusura del progetto e include il ritiro dei canali legacy duplicati.
:::

:::exam-lens Punti d’esame per itil-3.1
Individui la fase precisa: Discover, Design, Acquire/Build, Transition, Operate/Deliver/Support o Improve/Retire. Le fasi si ripetono in base a rischio e reversibilità. Mantenga un owner nominato e criteri di ritiro anche dopo il progetto iniziale.
:::

## Riepilogo

- la mappa del ciclo di vita delle informazioni per i passeggeri Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Le fasi del ciclo di vita seguono il valore, non le date di progetto**: Il ciclo di vita di prodotto e servizio descrive l'arco dalla scoperta di un bisogno, attraverso progettazione, costruzione o acquisizione, transizione, esercizio, erogazione e supporto, fino a miglioramento e ritiro.
- **L'iterazione avviene dentro il ciclo di vita**: Iterazione significa ripetere il lavoro di fase in cicli brevi usando il feedback, invece di completare ogni fase una volta in una lunga sequenza.
- **La proprietà del ciclo di vita sopravvive alla fine dei progetti**: I progetti finiscono, prodotti e servizi persistono.
- **Il ciclo di vita impedisce la proprietà orfana**: I servizi orfani appaiono quando i team di costruzione si sciolgono al lancio e gli operatori ereditano scelte non documentate.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
