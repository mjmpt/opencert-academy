---
id: itil-l-1.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.2]
lang: it
title: "Termini di esperienza, strategia e trasformazione"
summary: "Spiegare esperienza, strategia e trasformazione e come ogni termine cambia una decisione di gestione."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisione del consiglio: portale per il personale
Il consiglio di un programma per il digital workplace rivede un portale appena lanciato. La disponibilità è del 99,9%, ma la partecipazione alla formazione è calata e due reparti Finance continuano a usare fogli di calcolo perché le chiusure mensili sembrano più lente e meno chiare. Un dirigente chiama trasformazione qualsiasi aggiornamento software, un altro chiama strategia il foglio annuale del budget, mentre il supporto segnala la frustrazione degli utenti. Prima di approvare la fase successiva, il consiglio deve definire termini operativi che guidino finanziamento e ritiro.
:::

## Definire esperienza, strategia e trasformazione con prove osservabili

In ITIL Foundation (Version 5), il vocabolario serve quando cambia il modo in cui i responsabili valutano le prove e assegnano risorse. Ogni termine ha un test concreto:

| Termine di governance | Definizione operativa | Prova concreta | Imitazione debole da respingere |
|---|---|---|---|
| **Esperienza** | Come il consumatore percepisce e valuta un'offerta mentre svolge attività reali | Attività completate senza soluzioni parallele, istruzioni chiare, fiducia durante il ripristino | Solo disponibilità tecnica o millisecondi di caricamento |
| **Strategia** | Scelte deliberate che indirizzano risorse finite verso esiti definiti in un periodo dichiarato | Esito prioritario, riallocazione di fondi ed **esclusioni esplicite** | Budget annuale o lista dei desideri che approva ogni richiesta |
| **Trasformazione** | Cambiamento sostenuto nel modo in cui il valore viene creato ed erogato, tra struttura, competenze, tecnologia, partner e misure | Mesi di comportamenti modificati, soluzioni legacy ritirate, esiti migliorati e stabili | Sostituire uno strumento al lancio lasciando invariati abitudini, incentivi e misure |

## L'esperienza si valuta nel punto d'uso

Disponibilità tecnica e risposta veloce dei server contano, ma non equivalgono a una buona esperienza. Un portale che carica in 200 ms ma mostra etichette confuse e non spiega gli errori resta difficile da usare durante la chiusura mensile. Un flusso leggermente più lento può invece generare fiducia se comunica lo stato, spiega come correggere i dati e offre supporto durante il periodo critico.

Valuta tre momenti pratici del lavoro del consumatore:
- **Chiarezza prima dell'azione**: l'addetto Finance capisce quali campi sono obbligatori, quale scadenza si applica e dove arriverà il dato?
- **Fiducia durante l'esecuzione**: il portale conferma la ricezione con ora e riferimento, invece di restare in attesa o perdere righe non salvate?
- **Supporto durante il ripristino**: quando compare un errore il giorno 28, l'utente trova aiuto competente prima della scadenza del report?

Le **soluzioni alternative** sono prove oggettive dell'esperienza. Se il personale mantiene un foglio parallelo, il percorso ufficiale costa tempo, chiarezza o fiducia. Trattare il comportamento come ostinazione o imporre la conformità con una comunicazione obbligatoria nasconde problemi reali di progettazione e supporto.

## La strategia richiede compromessi ed esclusioni esplicite

Il budget permette di realizzare una strategia, ma da solo non la dimostra. Una presentazione con dodici priorità senza compromessi non guida il lavoro quando Engineering e supporto raggiungono il limite di capacità. Una strategia reale dichiara:
1. **L'esito scelto** in un periodo definito, espresso in termini aziendali misurabili e non come nome di uno strumento.
2. **Le priorità finanziate**, a cui assegnare per prime personale, capacità dei fornitori e attenzione dirigenziale.
3. **Le esclusioni deliberate**: attività rinviate, non finanziate o ritirate quando gli obiettivi competono.

Per verificare una strategia, chiedi cosa si interrompe. Se nulla viene escluso o riprioritizzato, il documento è un catalogo di attività. Nel caso del portale, rinviare di due trimestri i portali personalizzati per i reparti libera capacità per migliorare la validazione guidata e coprire il supporto durante la chiusura mensile. Senza l'esclusione, Engineering dividerebbe il tempo tra cinque portali mentre il flusso principale resta difettoso.

## La trasformazione cambia il modello operativo, non solo il software

Sostituire un vecchio portale con uno strumento SaaS più recente mantenendo gli stessi passaggi di approvazione, silos e misure di attività è un **aggiornamento tecnico**, non una **trasformazione**. Una trasformazione reale cambia insieme ruoli, competenze, flussi di lavoro, regole dei partner, incentivi e misure, così le vecchie abitudini non ricreano il vecchio collo di bottiglia.

Perché il portale rappresenti una trasformazione, devono cambiare più aspetti:
- **Struttura e ruoli**: passare da code separate per reparto a un responsabile interfunzionale del servizio, responsabile della chiusura mensile.
- **Competenze e comportamenti**: formare gli addetti Finance sul percorso guidato e aiutare gli analisti a risolvere blocchi del flusso, non solo reimpostare password.
- **Processi**: sostituire approvazioni via email con controlli automatici e uno stato di invio verificabile.
- **Misure e incentivi**: abbandonare il semplice conteggio dei ticket chiusi e misurare invii corretti al primo tentativo e ritiro dei fogli paralleli.

Il consiglio può confermare la trasformazione quando questi cambiamenti durano più cicli operativi. Nel caso esaminato, tre chiusure mensili consecutive senza fogli paralleli dimostrano che il modello di lavoro è cambiato.

```text
Verbale decisione Board (revisione workplace Q2):
- Evidenze sull’esperienza: 2 dipartimenti usano ancora fogli di calcolo paralleli a fine mese, nonostante uptime del 99.9%
- Esito strategico: un unico percorso affidabile nel portale per chiudere il mese entro 2 trimestri
- Priorità finanziata: convalida guidata delle attività e turnazione di supporto live a fine mese
- Esclusione esplicita: portali iniziali personalizzati per dipartimento rinviati finché il percorso principale non è affidabile
- Prova della trasformazione: fogli paralleli ritirati e zero abbandoni a fine mese per 3 cicli consecutivi
```

### Verificare il finanziamento della fase successiva

Prima di autorizzare fondi aggiuntivi, il responsabile del servizio verifica tre aspetti del record:
1. **Esperienza**: osservare cinque invii mensili reali con personale dei due reparti in ritardo. I messaggi di validazione prevengono gli errori senza ricorrere a fogli privati?
2. **Strategia**: verificare che i portali personalizzati restino sospesi secondo l'esclusione dichiarata, così il lavoro si concentra su validazione e supporto.
3. **Trasformazione**: seguire ritiro dei fogli paralleli, formazione e invii corretti al primo tentativo per tre chiusure consecutive.

Se la disponibilità resta al 99,9% ma i fogli paralleli sopravvivono, il consiglio considera incompleta la trasformazione e rinvia l'espansione. Le misure di lancio da sole non bastano.

### Distinguere opzioni d'esame simili su itil-1.2

Le domande accostano spesso una metrica interessante a un problema di governance più profondo:
- Valuta l'**esperienza** con completamento del lavoro, chiarezza, fiducia e assenza di soluzioni alternative, non solo con tempi di risposta o disponibilità.
- Riconosci la **strategia** da compromessi, priorità delle risorse ed **esclusioni esplicite**, non da una lista di budget che approva tutto.
- Considera **trasformazione** un cambiamento sostenuto e pluriciclo di persone, struttura, flussi, tecnologia, partner e misure, non un passaggio software di un giorno.

:::predict Un'organizzazione sostituisce in sei settimane il vecchio strumento ITSM di gestione dei ticket con una piattaforma cloud. Mantiene gli stessi colli di bottiglia nelle approvazioni, gli stessi passaggi tra reparti e gli stessi KPI sul volume dei ticket. Il responsabile annuncia il completamento della trasformazione al go-live. Rispetta la definizione ITIL di trasformazione?
No. Sostituire uno strumento senza cambiare struttura operativa, competenze, flussi, incentivi e misure è un aggiornamento tecnologico. La trasformazione si dimostra quando il modello di creazione del valore cambia e resta cambiato nel tempo.
:::

:::warning Trappole da evitare nelle riunioni di governance
- **Confondere disponibilità tecnica ed esperienza**: la disponibilità misura l'output del sistema; l'esperienza include fiducia, chiarezza e ripristino nel lavoro reale.
- **Scambiare una lista di budget per strategia**: senza priorità ed esclusioni, i team competono per le stesse persone limitate.
- **Dichiarare la trasformazione al lancio**: il go-live prova che una modifica è stata consegnata; comportamenti stabili e soluzioni ritirate provano la trasformazione.
- **Ignorare i fogli paralleli**: le soluzioni non ufficiali indicano che l'esperienza ufficiale non regge sotto pressione.
:::

:::exam-lens Punti di verifica dell'obiettivo itil-1.2 di ITIL Foundation (Version 5)
- Verifica ogni affermazione sull'**esperienza** con completamento reale, giudizio dell'utente e presenza di soluzioni alternative.
- Riconosci la **strategia** da priorità, direzione delle risorse ed esclusione deliberata di richieste concorrenti.
- Distingui la sostituzione di uno strumento dalla **trasformazione**, che cambia in modo sostenibile struttura, competenze, tecnologia, partner e misure.
:::
