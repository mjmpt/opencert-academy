---
id: "itil-l-6.2"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-6.2"]
lang: "it"
title: "Governance e capacità dell'AI"
summary: "Spiegare la governance dell'AI e usare la valutazione delle capacità per far crescere l'uso dell'AI in modo responsabile dentro il sistema di valore."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/help-and-support/faq-itil"
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisione dei rischi AI nella banca
In novanta giorni tre divisioni adottano assistenti senza supervisione: lettere di prestito non revisionate, contratti del fornitore inseriti in uno strumento pubblico e risparmi dichiarati senza audit. Il CRO rifiuta sia il divieto totale sia l’uso libero e integra governance AI e valutazione delle capacità nel Value System.
:::

## Ciò che deve sapere

### La governance dell'AI indirizza e controlla l'uso dell'AI

La governance dell'AI è il sistema di responsabilità, politiche, controlli dei rischi ed evidenze che indirizza come l'AI è selezionata, distribuita e monitorata attraverso prodotti e servizi. Collega le decisioni sull'AI alla governance organizzativa così la velocità non supera supervisione, responsabilità, gestione del rischio e fiducia. La governance assegna livelli ai casi d'uso per danno potenziale: redigere un riassunto interno richiede controllo più leggero di azioni che influiscono su clienti, denaro o record regolamentati. La governance dell'AI non opera isolata; si collega alla governance di servizio esistente, alla gestione dei fornitori e al miglioramento continuo.

Selezioni le opzioni di governance che nominano responsabili, livelli di rischio, regole sui dati ed evidenze di revisione. Respinga allo stesso modo divieti totali e permessi totali.

### Il modello di capacità AI valuta la prontezza a scalare

Il modello di capacità AI ITIL aiuta un'organizzazione a giudicare dove la sua capacità AI è forte o debole prima di estendere l'uso dell'AI. La valutazione guarda alla capacità pratica di eseguire l'AI dentro value stream reali: leadership e responsabilità, qualità dei dati e regole di accesso, strumenti sotto controllo, persone competenti e misurazione di esiti e rischi. Le unità valutano la propria capacità corrente, identificano l'elemento più debole e migliorano quell'elemento prima di un'adozione più ampia. La valutazione delle capacità trasforma il discorso sulla maturità in un piano sequenziato di investimento.

Usi il linguaggio delle capacità quando uno scenario chiede cosa correggere prima di scalare l'AI. L'elemento valutato più debole detta il passo, non il più forte.

### La governance si collega al sistema di valore

Le attività di governance dell'AI si distribuiscono nel sistema di valore. I principi guida mantengono l'uso allineato a valore e appetito per il rischio. La governance fissa politica e soglie di escalation. Le attività della value chain applicano controlli dove l'AI assiste il lavoro, dalla scoperta al supporto. Le pratiche di gestione possiedono il dettaglio: controlli sui fornitori per i provider di modelli, revisioni di sicurezza per i flussi di dati e miglioramento continuo che campiona la qualità dell'output AI e ritira gli usi falliti. Questa distribuzione impedisce alla governance di diventare un collo di bottiglia centrale che i team aggirano.

Tracci un controllo AI fino alla sua casa nel sistema di valore. La politica vive nella governance. L'esecuzione vive nelle attività della chain e nelle pratiche. L'apprendimento vive nel miglioramento continuo.

### Le evidenze mantengono affidabile l'uso dell'AI

L'uso affidabile dell'AI produce evidenze: inventari dei casi d'uso, decisioni sui livelli di rischio, campioni di accuratezza, record di incidenti per fallimenti AI e revisioni periodiche delle capacità. Le evidenze permettono ai leader di allargare l'ambito dove i risultati reggono e restringerlo dove non reggono. Il caso della banca ha sostituito l'improvvisazione a livello di unità con un registro dei casi d'uso, revisione per livelli ed evidenze trimestrali sulle capacità. Le affermazioni sui risparmi di tempo sono sopravvissute solo dove il campionamento le supportava, e due usi ad alto rischio sono passati alla redazione umana finché la qualità dei dati non è migliorata.

Preferisca le risposte che richiedono registri, campioni e revisioni rispetto a risposte che si basano su intenzioni o affermazioni dei fornitori.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per il rollout della governance AI della banca e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Laboratorio decisionale: governare l’AI con evidenze

```oca-lab
{
  "id": "itil-l-6-2-aigov-branch",
  "type": "branch",
  "title": "Stabilire una governance AI per livelli e la prontezza delle capacità",
  "prompt": "Prenda due decisioni consecutive di governance per controllare i rischi dell’AI senza bloccare il valore legittimo per l’organizzazione.",
  "trademark": "Esercizio illustrativo di governance. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Passaggio 1: dopo aver scoperto che un team ha incollato contratti di fornitori in uno strumento pubblico non approvato e un altro ha inviato ai clienti lettere generate dall’AI senza revisione, quale modello di governance dovrebbe introdurre il Chief Risk Officer?",
      "choices": [
        {
          "label": "Creare un registro centrale dei casi d’uso AI con livelli di rischio espliciti (bozze interne a basso rischio rispetto a output regolamentati o destinati ai clienti ad alto rischio), regole sui dati approvati, responsabili nominati e verifiche campionarie della qualità integrate nelle pratiche del Value System",
          "outcome": "Governance AI abilitante e bilanciata",
          "verdict": "best",
          "explain": "Una governance per livelli protegge dati regolamentati e clienti, consentendo al contempo un uso rapido degli strumenti interni a basso rischio ed evitando sia esposizioni avventate sia soluzioni AI ombra.",
          "next": "g2"
        },
        {
          "label": "Imporre un divieto aziendale a tempo indeterminato su tutti gli strumenti AI finché un nuovo dipartimento AI separato non potrà approvare manualmente ogni singolo prompt",
          "outcome": "Genera AI ombra e blocca il valore",
          "verdict": "avoid",
          "explain": "Divieti indiscriminati e colli di bottiglia nelle approvazioni centralizzate spingono i team verso strumenti personali non approvati e bloccano incrementi di produttività sicuri e verificabili."
        }
      ]
    },
    "g2": {
      "prompt": "Passaggio 2: un’unità aziendale chiede di estendere il proprio assistente AI alla consulenza ipotecaria regolamentata il prossimo mese. Una valutazione ITIL AI Capability rileva strumenti adeguati e leadership motivata, ma qualità dei dati debole e nessun campionamento dell’accuratezza. Cosa dovrebbe guidare la decisione di estensione?",
      "choices": [
        {
          "label": "Approvare subito l’estensione perché i benchmark del vendor software indicano un’accuratezza del 96% e la leadership sostiene il progetto",
          "outcome": "Estende l’uso oltre il collegamento più debole delle capacità",
          "verdict": "avoid",
          "explain": "I benchmark del vendor non sostituiscono mai la qualità dei propri dati né il campionamento dell’accuratezza. Estendere l’uso con dati deboli moltiplica le violazioni di conformità regolamentare."
        },
        {
          "label": "Sospendere l’estensione alla consulenza regolamentata, finanziare prima la correzione degli elementi di capacità più deboli (qualità dei dati e campionamento degli output) e ampliare l’ambito solo quando le evidenze operative confermano prestazioni sicure",
          "outcome": "Evoluzione delle capacità guidata dalle evidenze",
          "verdict": "best",
          "explain": "ITIL AI Capability Model regola il ritmo di adozione rafforzando il collegamento più debole rilevato (responsabilità, dati, strumenti, competenze o misurazione) prima di estendere l’uso a casi più rischiosi."
        }
      ]
    }
  }
}
```
## Come funziona nella pratica

Costruisca la governance dell'AI e una baseline delle capacità per le unità di business della banca che adottano assistenti.

1. Registri ogni caso d'uso AI con responsabile, attività del ciclo di vita, dati usati e livello di rischio.
2. Fissi regole di approvazione per livello: cosa può partire automaticamente, cosa richiede revisione, cosa richiede firma dirigenziale.
3. Valuti la capacità per unità su responsabilità, dati, strumenti, competenze e misurazione.
4. Finanzi prima l'elemento di capacità più debole, e trattenga il rollout più ampio finché le evidenze non migliorano.
5. Campioni la qualità dell'output e registri gli incidenti AI dentro i record normali di gestione dei servizi.
6. Revisioni il registro trimestralmente: ritiri gli usi falliti, allarghi quelli provati, pubblichi le evidenze.

```text
Registro casi d’uso AI banca regionale (revisione governance Q2):
- UC-01 Riepilogo operation interna: livello Low | responsabile Ops Lead | accuratezza 96% -> ampliare accesso
- UC-02 Verifica clausole procurement: livello Med | responsabile Legal Lead | endpoint approvato applicato -> monitorare
- UC-03 Lettere prestiti clienti: livello High | responsabile Credit Dir | gate approvazione umana obbligatorio attivo
- UC-04 Assistente consulenza mutui: sospeso | dati deboli + zero campionamento -> correggere dati prima di estendere
```

L'esempio della banca mostra la governance come abilitante invece che freno. Le regole per livelli permettono alla redazione a basso rischio di muoversi velocemente mentre gli usi che influiscono sui clienti guadagnano fiducia attraverso evidenze di capacità. La valutazione delle capacità fornisce la sequenza: corregga l'elemento più debole, lo provi con campioni, poi allarghi l'ambito. Quella sequenza rispecchia il miglioramento continuo e mantiene la crescita dell'AI dentro il sistema di valore invece che accanto ad esso.

| Elemento di governance | Decisione che controlla | Evidenza che produce |
|---|---|---|
| Livelli di rischio e approvazioni | Quanto controllo richiede ogni caso d'uso | Decisioni sui livelli registrate per caso d'uso |
| Valutazione delle capacità | Quale debolezza correggere prima di scalare | Punteggi baseline e azioni finanziate |
| Monitoraggio e miglioramento | Se l'uso AI resta, si allarga o si ferma | Campioni di qualità e tendenze degli incidenti |

## Errori comuni

- **Governare per slogan.** Regole senza registri, livelli e campioni non cambiano nulla.
- **Centralizzare ogni approvazione.** La governance collo di bottiglia spinge i team a strumenti non approvati.
- **Scalare su affermazioni dei fornitori.** Le evidenze di capacità dai propri dati decidono l'ambito.
- **Ignorare l'AI dei fornitori.** I provider di modelli richiedono gli stessi controlli contrattuali e sui dati di qualsiasi fornitore.
- **Non ritirare mai un uso fallito.** Il miglioramento continuo deve poter fermare un'assistenza AI.

## Focus d'esame

- Definisca la governance dell'AI come responsabilità, politica, controllo dei rischi ed evidenze.
- Usi il modello delle capacità per trovare l'elemento più debole prima di scalare l'uso AI.
- Collochi i controlli AI dentro governance, attività della chain, pratiche e miglioramento.
- Richieda registri, campioni e revisioni come base di evidenze per la fiducia.

:::predict Perché i provider AI vanno governati come fornitori strategici dentro le pratiche ITIL?
I provider AI gestiscono dati, disponibilità, prezzi, retention e obblighi normativi come altri fornitori strategici. Usare Supplier Management e Information Security rende applicabili contratti, confini dei dati e percorsi incidenti prima che entrino record sensibili.
:::

:::exam-lens Punti d’esame per itil-6.2
Integra policy nella Governance, esecuzione in Value Chain e Practices, verifiche in Continual Improvement. Usi livelli di rischio e registro dei casi d’uso invece di divieti. Valuti la capacità AI interna e rafforzi l’elemento più debole prima di scalare.
:::

## Riepilogo

- il rollout della governance AI della banca Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **La governance dell'AI indirizza e controlla l'uso dell'AI**: La governance dell'AI è il sistema di responsabilità, politiche, controlli dei rischi ed evidenze che indirizza come l'AI è selezionata, distribuita e monitorata attraverso prodotti e servizi.
- **Il modello di capacità AI valuta la prontezza a scalare**: Il modello di capacità AI ITIL aiuta un'organizzazione a giudicare dove la sua capacità AI è forte o debole prima di estendere l'uso dell'AI.
- **La governance si collega al sistema di valore**: Le attività di governance dell'AI si distribuiscono nel sistema di valore.
- **Le evidenze mantengono affidabile l'uso dell'AI**: L'uso affidabile dell'AI produce evidenze: inventari dei casi d'uso, decisioni sui livelli di rischio, campioni di accuratezza, record di incidenti per fallimenti AI e revisioni periodiche delle capacità.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
