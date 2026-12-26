---
id: "itil-l-4.1"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-4.1"]
lang: "it"
title: "Il sistema di valore ITIL"
summary: "Spiegare i componenti del sistema di valore ITIL e il suo scopo."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sistema del valore nel retail nazionale
Retail, ecommerce e supply chain seguono playbook separati. Ogni silos ottimizza le proprie metriche, i fornitori ricevono cambiamenti contraddittori e tre iniziative competono per gli stessi specialisti database. Il COO deve mostrare come opportunità e domanda diventano valore attraverso componenti coordinati, senza creare altre divisioni.
:::

## Ciò che deve sapere

### Il sistema di valore collega domanda e valore

Il sistema di valore ITIL (value system) descrive come un'organizzazione trasforma opportunità e domanda in valore attraverso componenti coordinati. I principi guida indirizzano le decisioni. La governance fornisce direzione, supervisione e responsabilità. La value chain svolge le attività che creano e forniscono valore. Le pratiche di gestione forniscono modi provati di lavorare. Il miglioramento continuo mantiene ogni componente in apprendimento e adattamento. Lo scopo è la coerenza: parti che altrimenti ottimizzano localmente iniziano a servire un unico esito.

Quando uno scenario mostra ottimizzazione locale e avvisi confliggenti, nomini la connessione di sistema mancante. In genere la risposta corretta rafforza governance, flusso della chain, uso delle pratiche o collegamento del miglioramento.

### I componenti indirizzano, governano, eseguono e imparano

Ogni componente risponde a una domanda di gestione diversa. I principi chiedono come appaiono le buone decisioni. La governance chiede chi decide, entro quali limiti e come si giudicano le prestazioni. La value chain chiede quali attività devono avvenire per muovere la domanda verso il valore. Le pratiche chiedono come il lavoro ricorrente dovrebbe essere svolto bene. Il miglioramento continuo chiede cosa dicono le evidenze di cambiare dopo. Sfumare queste domande produce riunioni in cui nessuno sa dire se sta indirizzando o eseguendo.

Classifichi le azioni dello scenario per componente prima di giudicarle. Un nuovo limite di approvazione è governance. Un passaggio di evasione revisionato è lavoro di value chain. Un'abitudine migliore sugli incidenti è una pratica in uso.

### Opportunità e domanda innescano il sistema

Il sistema di valore non inizia con attività fine a sé stessa. Inizia quando arrivano opportunità o domanda: un bisogno del consumatore, un'apertura di mercato, un obbligo normativo o una lacuna di prestazioni. La disciplina di ingresso conta perché la domanda non filtrata inonda la chain di lavoro a basso valore mentre le opportunità strategiche attendono. Governance e principi plasmano quali trigger sono accettati, sequenziati e finanziati, così la chain spende la sua capacità dove il valore è più alto.

Si chieda cosa ha innescato il lavoro e chi lo ha accettato. L'attività affaccendata senza trigger è un fallimento di ingresso del sistema di valore, per quanto energica.

### Opportunità e domanda entrano come trigger

La creazione di valore inizia quando appaiono opportunità o domanda: un'apertura di mercato, un bisogno del consumatore, un dovere normativo o una lacuna di prestazioni. Il sistema risponde coinvolgendo stakeholder, progettando o ottenendo capacità, fornendo valore e migliorando in base al feedback. I trigger non sono ancora valore; sono input che il sistema deve convertire attraverso decisioni e lavoro. Record chiari dei trigger impediscono che ogni richiesta rumorosa diventi lavoro urgente.

Tracci uno scenario dal trigger all'esito. Le opzioni che saltano direttamente dalla domanda all'erogazione di solito saltano collegamenti di governance, progettazione e miglioramento che l'esame si attende.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per la mappa del sistema di valore del dettagliante e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Il Value System in pratica

```oca-walkthrough
{
  "id": "itil-l-4-1-value-system",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value System",
  "title": "Da opportunità e domanda al valore attraverso i cinque componenti del Value System",
  "caption": "Opportunità e domanda entrano nel Value System, dove Guiding Principles, Governance, Value Chain, Practices e Continual Improvement si coordinano per creare valore.",
  "trademark": "Schema illustrativo di gestione dei servizi. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "nodes": [
    {
      "id": "in",
      "role": "Input",
      "label": "Opportunità e domanda"
    },
    {
      "id": "gov",
      "role": "Indirizzo",
      "label": "Principi e governance"
    },
    {
      "id": "vc",
      "role": "Esecuzione",
      "label": "Value Chain e pratiche"
    },
    {
      "id": "ci",
      "role": "Apprendimento",
      "label": "Miglioramento continuo"
    },
    {
      "id": "val",
      "role": "Risultato",
      "label": "Valore"
    }
  ],
  "edges": [
    {
      "from": "in",
      "to": "gov",
      "label": "filtrare e dare priorità"
    },
    {
      "from": "gov",
      "to": "vc",
      "label": "indirizzo e limiti"
    },
    {
      "from": "vc",
      "to": "ci",
      "label": "evidenze dal servizio attivo"
    },
    {
      "from": "ci",
      "to": "val",
      "label": "risultati duraturi"
    }
  ],
  "steps": [
    {
      "label": "1. Opportunità e domanda attivano il sistema",
      "note": "Il lavoro entra solo quando si presenta una reale domanda del consumer, un obbligo normativo, una lacuna prestazionale o un’opportunità strategica. Filtrare gli input impedisce che richieste di scarso valore sommergano gli specialisti, che sono risorse limitate.",
      "activeNodes": [
        "in"
      ],
      "states": {
        "in": "Trigger verificati"
      },
      "badge": "Il lavoro senza trigger spreca capacità limitata"
    },
    {
      "label": "2. Guiding Principles e Governance orientano le decisioni",
      "note": "I Guiding Principles rendono coerenti le decisioni tra i team, mentre Governance definisce limiti di autorità, vincoli di conformità e responsabilità tra negozi, ecommerce e supply chain.",
      "activeNodes": [
        "in",
        "gov"
      ],
      "activeEdge": "in->gov",
      "states": {
        "gov": "Limiti e priorità definiti"
      },
      "badge": "Elimina le comunicazioni contraddittorie di modifica ai fornitori"
    },
    {
      "label": "3. Value Chain e Management Practices eseguono il lavoro",
      "note": "Le attività della Value Chain coordinano il flusso end-to-end (coinvolgere, pianificare, progettare, costruire, erogare, supportare) usando Management Practices consolidate (Incident, Change, Supplier, Problem) per un’esecuzione coerente.",
      "activeNodes": [
        "gov",
        "vc"
      ],
      "activeEdge": "gov->vc",
      "states": {
        "vc": "Erogazione coordinata"
      },
      "badge": "Le pratiche forniscono capacità consolidate nel flusso della Value Chain"
    },
    {
      "label": "4. Continual Improvement trasforma il feedback in valore duraturo",
      "note": "Le evidenze prestazionali di negozi, ecommerce e magazzini alimentano il miglioramento continuo di tutti i componenti, affinché il valore realizzato migliori costantemente.",
      "activeNodes": [
        "vc",
        "ci",
        "val"
      ],
      "activeEdge": "ci->val",
      "states": {
        "ci": "Apprendimento trasversale ai silos",
        "val": "Valore coerente"
      },
      "badge": "Il Value System è un sistema operativo, non un organigramma"
    }
  ]
}
```
## Come funziona nella pratica

Disegni il sistema di valore del dettagliante su una pagina e collochi dentro di esso gli avvisi confliggenti.

1. Registri i trigger correnti: crescita ecommerce, domanda di servizio dei negozi e rischio di interruzione della supply.
2. Collochi le decisioni di governance: chi fissa limiti di cambiamento, direzione fornitori e finanziamento del miglioramento.
3. Collochi le attività della value chain per ogni trigger dal coinvolgimento all'erogazione e supporto.
4. Nomini le pratiche già in uso e le procedure che si ripetono nelle tre aree.
5. Instradi le evidenze sulle prestazioni nel miglioramento continuo con responsabili per correzioni trasversali alle aree.
6. Pubblichi il sistema di una pagina e ritiri le rotte di avviso confliggenti che scavalcano la governance.

```text
Record di allineamento Value System retailer:
- Intake condiviso: backlog unico prioritizzato tra POS, web e ingegneri DB del magazzino
- Limiti governance: finestra unificata di change supplier e livelli di rischio al posto di avvisi contraddittori
- Flusso value chain: Engage -> Plan -> Obtain/Build -> Transition -> Deliver & Support mappato
- Allineamento pratiche: guide Change Enablement, Incident, Problem e Supplier adattate una volta sola
- Ciclo miglioramento: revisione settimanale dei difetti checkout e inventario tra canali, con responsabili nominati
```

Il sistema di una pagina dà al dettagliante una mappa condivisa. Gli avvisi confliggenti diventano visibili come scavalcamenti della governance invece di scontri di personalità. Le evidenze di miglioramento ora possono viaggiare tra negozi, ecommerce e sistemi di supply perché ogni componente ha un posto nell'immagine e un responsabile allegato.

| Componente | Domanda di gestione | Esempio nel dettaglio |
|---|---|---|
| Principi guida | Cosa rende buona una decisione? | Collaborare e mantenere visibile il feedback |
| Governance | Chi decide entro quali limiti? | Autorità su cambiamenti e fornitori |
| Value chain | Quali attività creano valore? | Coinvolgere, progettare, erogare, supportare |
| Pratiche e miglioramento | Come lavoriamo e impariamo? | Procedure condivise, evidenze instradate |

## Errori comuni

- **Trattare il sistema di valore come un organigramma.** I componenti descrivono indirizzo e flusso, non linee di riporto.
- **Lasciare che ogni area ottimizzi da sola.** Vittorie locali che esportano costo rompono lo scopo del sistema.
- **Saltare il collocamento della governance.** Limiti senza responsabile invitano avvisi confliggenti e cambiamenti rischiosi.
- **Confondere pratiche con attività della chain.** Le pratiche guidano il lavoro ricorrente dentro il flusso della chain.
- **Affamare il miglioramento di evidenze.** L'apprendimento trasversale si ferma quando le misure restano in report locali.

## Focus d'esame

- Nomini i cinque componenti e la domanda a cui ciascuno risponde.
- Tracci i trigger da opportunità o domanda al valore realizzato.
- Collochi limiti di governance e responsabilità prima di giudicare azioni locali.
- Instradi le evidenze sulle prestazioni nel miglioramento attraverso i componenti.

:::predict Il Value System è un organigramma da dividere in cinque dipartimenti?
Il Value System descrive capacità e flussi che interagiscono, non un organigramma. Dividere i cinque componenti in cinque dipartimenti crea nuovi silos; governance, principi, pratiche e miglioramento operano trasversalmente.
:::

:::warning Errori sul Value System
Non trasformare i componenti in reparti. Filtra la domanda prima di consumare capacità specialistica. Non confondere Management Practices con Value Chain activities: le pratiche forniscono capacità a più attività. Riporta le evidenze di miglioramento nei componenti interessati.
:::

:::exam-lens Punti d’esame per itil-4.1
Riconosca input Opportunity e Demand, output Value e i cinque componenti: Guiding Principles, Governance, Value Chain, Management Practices, Continual Improvement. Distingua soglie decisionali, pratiche, flusso end-to-end, euristiche e revisioni basate su evidenze.
:::

## Riepilogo

- la mappa del sistema di valore del dettagliante Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Il sistema di valore collega domanda e valore**: Il sistema di valore ITIL descrive come un'organizzazione trasforma opportunità e domanda in valore attraverso componenti coordinati.
- **I componenti indirizzano, governano, eseguono e imparano**: Ogni componente risponde a una domanda di gestione diversa.
- **Opportunità e domanda innescano il sistema**: Il sistema di valore non inizia con attività fine a sé stessa.
- **Opportunità e domanda entrano come trigger**: La creazione di valore inizia quando appaiono opportunità o domanda: un'apertura di mercato, un bisogno del consumatore, un dovere normativo o una lacuna di prestazioni.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
