---
id: "itil-l-1.3"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-1.3"]
lang: "it"
title: "Offerte di servizio e interazioni di servizio"
summary: "Spiegare le offerte di servizio e le interazioni che collegano provider, consumatore e partner."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation"]
  - url: "https://www.peoplecert.org/help-and-support/faq-itil"
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escalatione operativa negli uffici regionali
Durante la settimana paghe, il personale non riesce ad accedere alle stampanti condivise. I ticket passano tra strutture, IT Identity e fornitore; quest’ultimo dichiara che il contratto copre solo la riparazione hardware. I team chiudono le proprie code, ma i cedolini non vengono stampati in tempo. Definisca un’offerta con confini espliciti e un percorso responsabile tra i team.
:::

## Ciò che deve sapere

### Un'offerta dichiara valore e confini

Un'offerta di servizio (service offering) è l'insieme definito di capacità ed esiti messi a disposizione di un consumatore, con confini espliciti. Una dichiarazione di offerta utile nomina consumatore, esito, capacità incluse, esclusioni e condizioni in cui il valore si realizza. I confini contano perché un contratto solo dispositivi e un esito sul posto di lavoro sono offerte diverse con costi diversi. La maggior parte delle dispute sulla responsabilità inizia come linguaggio vago sull'offerta.

Scriva l'offerta in modo che un nuovo arrivato possa decidere se una richiesta rientra nell'ambito. Se due lettori ragionevoli arrivano a risposte opposte, il confine richiede un'altra frase, non un'altra riunione.

### Le interazioni creano e consumano valore

Il valore si realizza attraverso le interazioni. Il provider offre capacità, il consumatore le applica al proprio lavoro e i partner possono fornire elementi intermedi. Ogni interazione può aggiungere chiarezza o attrito: un modulo di richiesta chiaro aiuta, una reimpostazione ripetuta della password fa perdere fiducia e un ritardo silenzioso del fornitore rompe la catena. Le interazioni di servizio includono richieste, incidenti, cambiamenti, consigli e l'uso stesso, quindi il record di servizio deve mostrare il percorso che un utente percorre davvero.

Mappi i passaggi, non solo lo stato finale. I ticket che rimbalzano sono un fallimento di interazione anche quando ogni team alla fine svolge bene il proprio compito. La risposta corretta ripara il passaggio o ne nomina il responsabile.

### Le offerte sono confezionate per un bisogno del consumatore

Un'offerta di servizio è progettata intorno a un bisogno del consumatore, non intorno al catalogo interno del provider. Il confezionamento decide quali capacità viaggiano insieme, quali sono extra opzionali e quali i consumatori devono fornire da soli. Un buon confezionamento mantiene l'esito raggiungibile con un insieme coerente di azioni, beni e diritti di accesso. Un confezionamento scadente costringe i consumatori ad assemblare il servizio da frammenti e poi a incolpare il provider quando il risultato assemblato è incompleto. Gli scenari d'esame verificano questo chiedendo chi possiede l'esito assemblato quando le parti provengono da più fornitori.

Giudichi il confezionamento dalla completezza dell'esito per il consumatore, non da quanto ordinato appare il catalogo del provider.

### Consumatore e provider sono ruoli, non edifici

Lo stesso team può essere provider verso l'alto e consumatore verso il basso. Un servizio per uffici consuma servizi di rete e identità mentre fornisce esiti sul posto di lavoro al personale. Questa visione per ruoli evita confusione quando team interni si addebitano, si finanziano o dipendono l'uno dall'altro. I ruoli chiariscono anche chi può accettare il rischio, chi giudica l'esperienza e chi deve essere consultato prima di un cambiamento. Edifici e nomi di reparto cambiano; i ruoli in una specifica interazione restano utilizzabili.

In uno scenario, fissi i ruoli per quella interazione prima di giudicare un'azione. Il fornitore è provider per la riparazione dei dispositivi e consumatore delle credenziali di accesso allo stesso tempo, e ogni ruolo comporta doveri diversi.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per la dichiarazione dell'offerta condivisa sul posto di lavoro e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

```oca-walkthrough
{
  "id": "itil-l-1-3-interactions",
  "mode": "flow",
  "platform": "ITIL (Version 5) Service Interactions",
  "title": "Eliminare i ticket rimbalzati con un percorso responsabile",
  "caption": "Il valore scorre quando ruoli, evidenze e responsabilità verso l’utente collegano provider, team interni e fornitori.",
  "trademark": "Schema illustrativo di gestione dei servizi. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "nodes": [
    {
      "id": "user",
      "role": "Consumatore",
      "label": "Personale regionale"
    },
    {
      "id": "desk",
      "role": "Responsabile del passaggio",
      "label": "Service Desk"
    },
    {
      "id": "idteam",
      "role": "Provider interno",
      "label": "Team identità"
    },
    {
      "id": "vendor",
      "role": "Fornitore",
      "label": "Fornitore di stampa"
    }
  ],
  "edges": [
    {
      "from": "user",
      "to": "desk",
      "label": "unico ingresso"
    },
    {
      "from": "desk",
      "to": "idteam",
      "label": "verifica autenticazione"
    },
    {
      "from": "idteam",
      "to": "vendor",
      "label": "invio per riparazione"
    }
  ],
  "steps": [
    {
      "label": "1. Usare un’offerta con confini chiari",
      "note": "Il personale regionale segnala problemi di accesso e stampa durante la settimana paghe tramite un’unica offerta, senza scegliere tra IT e strutture.",
      "activeNodes": [
        "user",
        "desk"
      ],
      "activeEdge": "user->desk",
      "states": {
        "user": "Paghe bloccate",
        "desk": "Responsabile del percorso utente"
      },
      "badge": "Il Service Desk mantiene la responsabilità del percorso end-to-end"
    },
    {
      "label": "2. Far viaggiare evidenze strutturate",
      "note": "Il Service Desk registra ID utente, ID stampante e codice errore una volta, poi inoltra il caso al team identità con un tempo di escalation definito.",
      "activeNodes": [
        "desk",
        "idteam"
      ],
      "activeEdge": "desk->idteam",
      "states": {
        "idteam": "Verifica badge e SSO"
      },
      "badge": "Evidenze complete evitano domande ripetute al personale"
    },
    {
      "label": "3. Il fornitore ripara l’hardware previsto",
      "note": "Dopo la verifica delle credenziali, il guasto viene inviato al fornitore secondo contratto. Il Service Desk misura il tempo totale di ripristino.",
      "activeNodes": [
        "idteam",
        "vendor"
      ],
      "activeEdge": "idteam->vendor",
      "states": {
        "vendor": "Ripara l’hardware"
      },
      "badge": "Il contratto supporta l’offerta; il provider risponde dell’esito"
    }
  ]
}
```
## Come funziona nella pratica

Rediga la dichiarazione dell'offerta e il percorso di interazione per il servizio condiviso sul posto di lavoro, poi la verifichi contro il fallimento della settimana delle paghe.

1. Nomini il gruppo di consumatori, l'esito e le condizioni mensili in cui l'esito conta di più.
2. Elenchi le capacità incluse e le due esclusioni più controverse in parole semplici.
3. Disegni il percorso di richiesta dall'utente in ufficio al service desk, al team identità, al team rete e al fornitore.
4. Contrassegni ogni passaggio con un responsabile nominato e l'evidenza che viaggia con il ticket.
5. Riscriva un tipo di ticket che rimbalza come un unico percorso responsabile con un limite di tempo per l'escalation.
6. Pubblichi la dichiarazione dove richiedenti e fornitori la leggono entrambi, e la colleghi dal record di servizio.

```text
Record dell’offerta pubblicata (accesso e stampa workplace regionale):
- Consumer: dipendenti degli uffici regionali
- Esito: accesso e stampa dei pacchetti paghe senza ritardi
- Incluso: troubleshooting identità, accesso alle code di stampa, dispatch dell’hardware vendor
- Escluso: stampanti domestiche personali (fuori ambito)
- Responsabile handoff: Service Desk gestisce comunicazione end-to-end con l’utente e timer di escalation
```

La dichiarazione risolve la disputa con il fornitore separando la riparazione dei dispositivi dall'esito più ampio sul posto di lavoro. Il responsabile del passaggio possiede il percorso utente anche quando team specialistici svolgono il lavoro di riparazione. Gli scenari d'esame premiano questa separazione perché mostra dove siede la responsabilità senza negare che i partner svolgano lavoro reale dentro il servizio.

| Elemento | Domanda a cui risponde | Fallimento quando manca |
|---|---|---|
| Confine dell'offerta | Cosa è incluso ed escluso? | Dispute di ambito e ticket che rimbalzano |
| Percorso di interazione | Come viaggia il valore? | I passaggi perdono evidenza e tempo |
| Visione per ruoli | Chi fornisce e chi consuma qui? | La responsabilità segue gli edifici |

## Errori comuni

- **Scrivere un'offerta senza esclusioni.** Tutto sembra incluso, quindi ogni fallimento diventa colpa di qualcun altro.
- **Mappare le caselle ma non i passaggi.** I team possono sembrare completi mentre il percorso utente tra loro collassa.
- **Trattare i reparti come ruoli.** Un team può fornire un servizio e consumarne un altro nella stessa settimana.
- **Lasciare che il fornitore definisca l'esito utente.** Una clausola sui dispositivi non copre l'esperienza di accesso né la pressione delle paghe.
- **Tenere la dichiarazione in una presentazione.** La pubblichi nel record di servizio, dove i richiedenti agiscono su di essa.

## Focus d'esame

- Dichiari consumatore, esito, inclusioni ed esclusioni prima di giudicare domande di ambito.
- Segua il percorso di interazione quando uno scenario descrive ticket che rimbalzano o evidenze perse.
- Fissi i ruoli di provider e consumatore per interazione, non per organigramma di reparto.
- Scelga il responsabile del passaggio rispetto al team specialistico più vicino.

:::predict Il fornitore rispetta la riparazione SLA in 4 ore, ma il personale aspetta 2 giorni: chi corregge l’esperienza complessiva?
Il fornitore ripara la stampante entro le 4 ore SLA, ma il personale aspetta 2 giorni perché il ticket rimbalza senza ID stampante. Chi deve correggere l’esperienza complessiva? Il provider interno e il service owner nominato: il contratto copre il guasto hardware, mentre il provider assembla capacità e passaggi e risponde dell’esito end-to-end.
:::

:::warning Errori nell’offerta e nelle interazioni
Definire l’offerta senza esclusioni lascia ambigui i confini. Disegnare team senza passaggi fa perdere contesto nei ticket. I ruoli provider e consumer dipendono dall’interazione, non dall’organigramma. Un contratto limitato alla riparazione hardware non trasferisce al fornitore la responsabilità dell’esito sul posto di lavoro.
:::

:::exam-lens Punti d’esame per itil-1.3
Specifichi gruppo di consumatori, esito, capacità incluse ed esclusioni dell’offerta. Riconosca i ticket rimbalzati e le evidenze perse come guasti delle interazioni che richiedono un responsabile. Assegni provider, consumer e supplier come ruoli nel singolo scambio.
:::

## Riepilogo

- la dichiarazione dell'offerta condivisa sul posto di lavoro Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Un'offerta dichiara valore e confini**: Un'offerta di servizio è l'insieme definito di capacità ed esiti messi a disposizione di un consumatore, con confini espliciti.
- **Le interazioni creano e consumano valore**: Il valore si realizza attraverso le interazioni.
- **Le offerte sono confezionate per un bisogno del consumatore**: Un'offerta di servizio è progettata intorno a un bisogno del consumatore, non intorno al catalogo interno del provider.
- **Consumatore e provider sono ruoli, non edifici**: Lo stesso team può essere provider verso l'alto e consumatore verso il basso.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
