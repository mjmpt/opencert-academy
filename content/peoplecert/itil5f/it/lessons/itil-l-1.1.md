---
id: itil-l-1.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.1]
lang: it
title: "Concetti di gestione di prodotto e servizio"
summary: "Definire prodotto, servizio e gestione di prodotto e servizio in termini operativi semplici."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["A shared understanding of how value is defined and delivered", "Measurable performance and informed decision-making"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisione di governance: piattaforma paghe
Il responsabile del service desk apre la revisione trimestrale dopo che tre reparti hanno descritto in modo diverso la stessa piattaforma paghe. Engineering la chiama prodotto perché crea e rilascia il codice. Il supporto la chiama servizio perché i dipendenti dipendono da essa a ogni ciclo di pagamento. Finance chiede perché le licenze software siano in un budget e i turni di reperibilità in un altro. Serve un lessico operativo condiviso che colleghi ciò che viene costruito, il valore vissuto dai consumatori e chi governa ogni fase, dalla creazione al ritiro.
:::

## Distinguere prodotto, servizio, esito e risorse

In ITIL Foundation (Version 5), la gestione dei prodotti e servizi digitali richiede che i team condividano il modo in cui il valore viene definito ed erogato.

- **Prodotto (product)**: offerta tangibile o digitale che un'organizzazione mette a disposizione, per esempio un'applicazione paghe, un tenant cloud gestito o un portatile aziendale. È una configurazione di risorse creata o acquistata per essere offerta ai consumatori. Un file software non configurato o un account cloud non predisposto resta inattivo e non produce da solo risultati quotidiani.
- **Servizio (service)**: mezzo per fornire valore facilitando esiti che il consumatore desidera, senza obbligarlo a possedere o gestire tutti i costi operativi e i rischi sottostanti. Nel caso paghe comprende assistenza durante il ciclo, gestione degli accessi, hosting e ripristino degli incidenti. Così gli specialisti delle paghe possono concentrarsi sulla correttezza dei pagamenti e sugli obblighi normativi, invece che sulle patch del database o sul failover dei server.
- **Esito (outcome)**: risultato concreto che interessa al consumatore, come pagare correttamente i dipendenti nel giorno previsto, inviare le dichiarazioni fiscali e recuperare i registri di audit quando richiesto. Gli esiti sono legati agli obiettivi aziendali del consumatore. Disponibilità tecnica e funzioni rilasciate sono **output** prodotti dal fornitore.
- **Risorse (resources)**: input limitati impiegati nella gestione, tra cui persone, budget, strutture, fornitori, tecnologia e informazioni affidabili. Ogni modifica, turno di supporto e rinnovo di licenza consuma questa capacità. Limiti di capacità e finanziamento devono quindi orientare le decisioni sul ciclo di vita fin dall'inizio.

Molte offerte combinano beni e servizi. Il portatile è un bene fisico; imaging, patch di sicurezza, sostituzione in garanzia e help desk sono servizi che mantengono produttivo il dipendente. Allo stesso modo, la piattaforma paghe combina un prodotto software, composto da motore di calcolo, tabelle fiscali e schermate di report, con servizi continuativi, come test dei rilasci, provisioning degli accessi, monitoraggio dei pagamenti e ripristino urgente. Separare ciò che viene costruito da ciò che lo mantiene utilizzabile evita che Engineering e supporto parlino di livelli diversi.

| Livello di governance | Esempio della piattaforma paghe | Domanda di gestione |
|---|---|---|
| Prodotto | Applicazione paghe, modulo report, tenant di hosting | Quale configurazione è stata costruita o acquistata? |
| Servizio | Assistenza al ciclo paghe, accessi, ripristino incidenti | Quale capacità continuativa protegge il consumatore a ogni ciclo? |
| Esito | Personale pagato correttamente e in tempo | Quale valore viene meno se il servizio fallisce? |
| Risorsa | Ore di specialisti, costi del fornitore, dati HR affidabili | Quali input limitati vincolano l'erogazione e ne determinano il costo? |

### Collegare le scelte di sviluppo, i costi operativi e il rischio per il consumatore

Se Engineering valuta una funzione paghe soltanto come rilascio di prodotto, il lavoro di supporto nascosto può passare inosservato. Immagini che il team pubblichi una nuova schermata di esportazione fiscale senza validazione automatica né messaggi d'errore chiari. La lista di lancio è verde perché la funzione compila e supera i test unitari. Durante ogni chiusura mensile, però, gli addetti incontrano errori incomprensibili, aprono 40 ticket urgenti e dedicano 30 ore del personale a riconciliare manualmente i file CSV. Quelle ore e i ritardi nelle dichiarazioni sono parte del costo e del rischio reali dell'offerta.

Considerare licenze e supporto in un'unica visione del ciclo di vita obbliga i team a confrontare le scorciatoie di sviluppo con il lavoro operativo successivo. Due giorni aggiuntivi spesi in validazione e procedure di supporto durante la realizzazione possono eliminare centinaia di ore di assistenza nei tre anni successivi. Al contrario, tenere in vita un modulo paghe personalizzato solo perché la licenza è già pagata ignora le ore tecniche crescenti, il rischio di conformità e la fatica del personale a ogni ciclo.

## Gestione dell'intero ciclo di vita e creazione di valore misurabile

La gestione di prodotto e servizio copre l'intero ciclo: decidere cosa costruire o acquistare, progettare e trasferire, gestire e supportare nell'uso reale, misurare e migliorare, infine ritirare o sostituire quando il valore diminuisce. Considerare il lancio come traguardo finale lascia senza risorse aggiornamenti, conformità di sicurezza e dismissione.

Ogni fase deve rispondere a una domanda concreta prima di passare alla successiva:
1. **Concetto e finanziamento**: quale esito del consumatore giustifica l'impiego di persone e denaro limitati, e quali alternative sono state scartate?
2. **Progettazione e sviluppo o acquisizione**: il progetto include operabilità, monitoraggio, controllo degli accessi, backup e procedure oltre alle funzioni?
3. **Transizione ed esercizio**: i team di supporto sono formati, i flussi di dati verificati e le soglie di escalation attive prima che i consumatori dipendano dall'offerta?
4. **Misurazione e miglioramento continuo**: puntualità degli esiti, costo per ciclo, rischio operativo ed esperienza confermano che il valore regge?
5. **Ritiro o sostituzione**: quando fatica di manutenzione, rischio del fornitore o lacune normative superano i benefici, come si archiviano i dati storici e si migrano gli utenti?

```oca-walkthrough
{
  "id": "itil-l-1-1-lifecycle",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Lifecycle",
  "title": "Come la gestione collega le scelte di sviluppo al valore nel tempo",
  "caption": "Il valore richiede esiti misurabili e responsabilità chiare dal concetto al ritiro, non solo al lancio.",
  "trademark": "Schema illustrativo di gestione dei servizi. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "nodes": [
    {
      "id": "plan",
      "role": "Decidere",
      "label": "Ambito e risorse"
    },
    {
      "id": "build",
      "role": "Creare",
      "label": "Rilascio prodotto"
    },
    {
      "id": "run",
      "role": "Gestire",
      "label": "Erogazione servizio"
    },
    {
      "id": "eval",
      "role": "Governare",
      "label": "Misurare e ritirare"
    }
  ],
  "edges": [
    {
      "from": "plan",
      "to": "build",
      "label": "budget e responsabile"
    },
    {
      "from": "build",
      "to": "run",
      "label": "transizione"
    },
    {
      "from": "run",
      "to": "eval",
      "label": "misure degli esiti"
    }
  ],
  "steps": [
    {
      "label": "1. Definire in anticipo esito, responsabile e risorse limitate",
      "note": "Registrare persone, costi dei fornitori ed esiti attesi prima di sviluppare, senza presumere tempo illimitato.",
      "activeNodes": [
        "plan"
      ],
      "states": {
        "plan": "Responsabile e budget definiti"
      },
      "badge": "Evita passaggi di supporto senza finanziamento"
    },
    {
      "label": "2. Rilasciare il prodotto e trasferirlo al servizio operativo",
      "note": "Uno sviluppo economico senza monitoraggio o procedure genera anni di costoso supporto dopo il lancio.",
      "activeNodes": [
        "build",
        "run"
      ],
      "activeEdge": "build->run",
      "states": {
        "build": "Applicazione rilasciata",
        "run": "Supporto attivo"
      },
      "badge": "Il prodotto contribuisce al valore tramite il servizio continuativo"
    },
    {
      "label": "3. Misurare gli esiti e decidere se proseguire, migliorare o ritirare",
      "note": "Usare misure verificabili di costo, rischio, esperienza ed esito per governare l'offerta nel tempo.",
      "activeNodes": [
        "run",
        "eval"
      ],
      "activeEdge": "run->eval",
      "states": {
        "eval": "Revisione trimestrale"
      },
      "badge": "Il valore si prova con gli esiti, non con gli applausi al lancio o il volume d'uso"
    }
  ]
}
```
## Scenario decisionale: governare la revisione paghe

Nel consiglio trimestrale scegli due azioni consecutive per collegare prodotto, servizio, risorse e responsabilità lungo il ciclo di vita.

```oca-lab
{
  "id": "itil-l-1-1-branch",
  "type": "branch",
  "title": "Risolvi la divisione di responsabilità tra prodotto e servizio paghe",
  "prompt": "Prendi due decisioni di governance consecutive per stabilire valore misurabile e responsabilità chiare sul ciclo di vita.",
  "trademark": "Scenario gestionale illustrativo. ITIL è un marchio registrato di PeopleCert.",
  "start": "n1",
  "nodes": {
    "n1": {
      "prompt": "Passaggio 1: Engineering sostiene che il lavoro sia finito perché l'app paghe è stata lanciata in orario senza difetti. Il supporto segnala 40 ticket urgenti a ogni ciclo. Cosa dovrebbe proporre il responsabile del service desk?",
      "choices": [
        {
          "label": "Definire un unico record di servizio che colleghi rilasci, supporto continuo, risorse limitate ed esito del giorno di paga a un responsabile nominato",
          "outcome": "Governance efficace dell'intero ciclo",
          "verdict": "best",
          "explain": "La gestione di prodotto e servizio comprende sviluppo, esercizio, miglioramento e ritiro. Collegare rilasci, costi di supporto ed esiti del consumatore elimina la separazione tra sviluppo ed esercizio.",
          "next": "n2"
        },
        {
          "label": "Approvare budget separati per Engineering e supporto, misurando da soli lancio e conteggio dei ticket",
          "outcome": "Rafforza i silos organizzativi",
          "verdict": "avoid",
          "explain": "Separare le misure di sviluppo dagli esiti operativi nasconde il costo reale dei lanci economici che producono molto supporto ricorrente."
        }
      ]
    },
    "n2": {
      "prompt": "Passaggio 2: Sei mesi dopo, molti accessi dipendono dalle buste paga, ma le soluzioni manuali costano 30 ore al mese e rischiano ritardi fiscali. Finance chiede se la piattaforma crea valore. Come dovrebbe rispondere il responsabile?",
      "choices": [
        {
          "label": "Dire che il volume elevato degli accessi prova il valore e rinviare ogni modifica all'anno prossimo",
          "outcome": "Confondere uso obbligatorio e valore",
          "verdict": "avoid",
          "explain": "Popolarità e uso obbligatorio non provano il valore. Costi operativi, lavoro manuale e rischio normativo in aumento indicano un valore in calo."
        },
        {
          "label": "Presentare prove misurabili su esito, costo, rischio e ore del personale per decidere un miglioramento o una sostituzione",
          "outcome": "Decisione sul ciclo basata su evidenze",
          "verdict": "best",
          "explain": "ITIL Version 5 promuove misure di prestazione e decisioni informate su costo, rischio, esperienza e sostenibilità, per decidere se continuare, migliorare o ritirare."
        }
      ]
    }
  }
}
```
## Registrare insieme le responsabilità di gestione

Per allineare Engineering, supporto e Finance basta un record conciso e verificabile, non una presentazione infinita:

```text
offerta: piattaforma paghe
prodotto: applicazione paghe, modulo report, tenant hosting
servizio: supporto al ciclo paghe, amministrazione accessi, ripristino incidenti
esito: dipendenti pagati correttamente il giorno di paga
risorse: turnazione supporto 0.5 FTE, costo licenza vendor, qualità del feed HR
responsabile decisione: service owner paghe
prossima revisione del ciclo di vita: fine trimestre
```

Questo record permette a Finance di considerare insieme licenze e personale, al supporto di sapere quale esito protegge il turno e all'organizzazione di identificare chi può finanziare correzioni o ritirare l'offerta quando il rischio supera il valore.

### Verificare la revisione trimestrale con prove

Il responsabile del servizio paghe verifica il record con quattro controlli concreti:
1. **Esito**: ogni ciclo si è chiuso con pagamenti corretti e dichiarazioni puntuali, senza correzioni urgenti manuali?
2. **Risorse e costi**: includere licenze, hosting, turni pari a 0,5 FTE e le 30 ore mensili di lavoro manuale per calcolare il costo vero per ciclo.
3. **Rischio e resilienza**: controllare incidenti mancati, dipendenze senza patch e conoscenze concentrate in una sola persona.
4. **Esperienza e soluzioni alternative**: parlare con gli addetti paghe per trovare fogli paralleli o reclami ricorrenti nascosti dalle metriche di disponibilità.

Se le soluzioni manuali restano sopra soglia per due trimestri o il rischio di conformità cresce, il responsabile finanzia automazione mirata o pianifica la sostituzione ordinata. Nel record annota decisione, impatto sul budget e data della revisione successiva.

### Distinguere opzioni d'esame simili su itil-1.1

Gli scenari verificano spesso se sai distinguere **output** ed **esito**, e un progetto di lancio isolato dalla **gestione dell'intero ciclo di vita**:
- Se un'opzione finisce il codice in orario e l'altra collega le scelte di sviluppo alla capacità di supporto e ai pagamenti puntuali, scegli quella che copre il ciclo.
- Se una usa accessi, velocità delle funzioni o disponibilità server come prova di valore e l'altra pesa esiti, costi, rischi ed esperienza, scegli la misurazione del valore.
- Se una considera gratuite le ore tecniche perché gli stipendi sono già pagati e l'altra tratta il tempo come risorsa limitata, scegli la seconda.

:::predict Un'applicazione ha disponibilità del 99,95% e 10.000 accessi al giorno, ma richiede continue soluzioni manuali per evitare errori di fatturazione. L'alta disponibilità prova che il servizio genera valore?
No. La disponibilità misura un output tecnico del prodotto. Gli accessi possono dipendere dall'uso obbligatorio. Il valore dipende dal raggiungimento dell'esito desiderato con costi, rischi ed esperienza accettabili.
:::

:::warning Errori di governance da riconoscere all'esame
- **Confondere prodotto e servizio**: un'applicazione può funzionare mentre il servizio fallisce per problemi di supporto, accessi o ripristino.
- **Fermare la responsabilità al go-live**: la gestione continua con esercizio, miglioramento e ritiro.
- **Omettere risorse limitate**: un piano che ignora capacità del personale, costi dei fornitori o qualità delle informazioni fallisce sotto carico.
- **Scambiare volume d'uso per valore**: utenti vincolati possono generare molto traffico anche con un'offerta costosa e piena di errori.
- **Lasciare vaga la responsabilità decisionale**: la collaborazione è utile, ma una persona nominata deve decidere se continuare, cambiare o ritirare.
:::

:::exam-lens Punti decisionali dell'obiettivo itil-1.1 di ITIL Foundation (Version 5)
- Classifica gli esempi come prodotto, servizio, esito o risorsa prima di scegliere.
- Preferisci la gestione end-to-end, dal concetto al ritiro, a un singolo traguardo di lancio.
- Cerca misure di esito, costo, rischio ed esperienza, non la sola popolarità.
- Scegli opzioni che considerano risorse finite e responsabilità decisionali nominate.
:::
