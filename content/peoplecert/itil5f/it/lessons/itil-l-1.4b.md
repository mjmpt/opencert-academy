---
id: "itil-l-1.4b"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-1.4"]
lang: "it"
title: "Co-creazione del valore nella pratica"
summary: "Applicare la co-creazione del valore a uso del servizio, feedback e decisioni congiunte di miglioramento."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Discover how value is co-created", "Value co-creation", "Digital product and service management concepts", "value creation"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Crisi annuale delle iscrizioni ai benefit
Nella prima settimana di iscrizione aumentano gli errori nelle trattenute. HR carica elenchi obsoleti, i responsabili approvano dopo la scadenza e le conferme ambigue inducono i dipendenti a inviare scelte duplicate. Due ottimizzazioni dei database IT hanno cambiato poco. Serve un ritmo comune con impegni osservabili, conferme chiare e feedback rapido.
:::

## Ciò che deve sapere

### La co-creazione richiede una pratica concordata del consumatore

La pratica del consumatore fa parte della progettazione del servizio, non è un ripensamento. Scadenze per gli input, regole sulla qualità dei dati, comportamento di approvazione e formazione determinano tutti se la capacità del provider si converte in esito. Quando queste pratiche sono vaghe, il provider riceve colpa per variazioni che non controlla, e il consumatore ripete errori che non vede. Un accordo sano dichiara i contributi del consumatore con la stessa cura dei livelli di servizio del provider.

Scriva le responsabilità del consumatore come azioni osservabili con tempi e responsabili. Un vago invito a prestare attenzione fallisce nella prima settimana intensa, mentre un cutoff nominato e un ruolo di verifica resistono alla pressione.

### I cicli di feedback trasformano l'uso in apprendimento

Il valore co-creato migliora quando il feedback viaggia rapidamente dall'uso a entrambe le parti. Conferme, segnalazioni di errore e note di supporto rivelano dove la guida confonde le persone o dove i dati arrivano troppo tardi per essere corretti. Una revisione settimanale che legge i difetti insieme trasforma i reclami in cambiamenti su entrambi i lati. Senza questo ciclo, ogni parte regola la propria parte e l'esito congiunto resta piatto, il che corrisponde al modello di iscrizione nello scenario.

Preferisca un ciclo breve e ricorrente con una misura di esito condivisa a report mensili separati. La misura condivisa forza la conversazione verso la correttezza dell'iscrizione invece dei conteggi dei ticket su entrambi i lati.

### Le perdite di valore sono visibili nelle soluzioni alternative

Quando i consumatori costruiscono fogli di calcolo, duplicano record o telefonano a un tecnico favorito invece di usare il percorso ufficiale, il valore sta perdendo. Le soluzioni alternative segnalano che utility, esperienza o fiducia sono fallite a un passaggio specifico, anche mentre i report del provider sembrano sani. Trattare le soluzioni alternative come cattivo comportamento manca l'evidenza. Leggerle come feedback di progettazione mostra esattamente dove la co-creazione si rompe e quale passaggio richiede riprogettazione, formazione o una promessa diversa.

Conteggi le soluzioni alternative come evidenze di valore. Ogni soluzione alternativa segna un passaggio in cui il servizio ufficiale non è riuscito a creare valore nell'uso.

### La fiducia è un componente del valore

La fiducia cresce quando le conferme sono chiare, gli errori sono presi in carico prontamente e le promesse corrispondono al comportamento osservato. Durante la settimana delle iscrizioni, i dipendenti giudicano il servizio soprattutto da se la conferma finale è credibile. Un record tecnicamente corretto dietro una conferma confusa distrugge comunque valore, perché le persone inseguono duplicati e perdono fiducia. La chiarezza del provider e la disciplina del consumatore proteggono insieme la fiducia.

Quando un'opzione migliora la velocità ma annebbia la conferma, pesi il costo in fiducia. In periodi di alta ansia, uno stato finale inequivocabile spesso conta più che risparmiare minuti su un passaggio di back office.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per il ritmo operativo della campagna di iscrizione e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Laboratorio decisionale: rendere operativa la co-creazione

```oca-lab
{
  "id": "itil-l-1-4b-cocreation-branch",
  "type": "branch",
  "title": "Rendere operativa la co-creazione del valore durante l’iscrizione ai benefit",
  "prompt": "Prenda due decisioni consecutive di gestione del servizio per trasformare un intervento tecnico unilaterale in una co-creazione efficace tra provider e consumer.",
  "trademark": "Esercizio illustrativo di governance. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Passaggio 1: dopo due mesi di ottimizzazione dei server IT, gli errori nella prima settimana di iscrizione restano al 14%. I registri dei difetti mostrano che metà deriva da fogli HR non aggiornati e approvazioni tardive dei manager, mentre l’altra metà dipende da schermate di conferma poco chiare. Cosa dovrebbe proporre il service owner?",
      "choices": [
        {
          "label": "Definire un ritmo operativo condiviso per la campagna: scadenze scritte per gli input HR con un responsabile nominato, conferme finali riscritte e una revisione settimanale congiunta delle iscrizioni corrette al primo tentativo",
          "outcome": "Ritmo autentico di co-creazione congiunta",
          "verdict": "best",
          "explain": "La co-creazione del valore richiede contributi osservabili sia del provider sia del consumer, governati da una metrica di esito condivisa e da un ciclo di feedback rapido.",
          "next": "s2"
        },
        {
          "label": "Chiedere all’ingegneria IT di aumentare la capacità dei server e ridurre da 8 a 4 ore l’obiettivo SLA per la chiusura dei ticket IT",
          "outcome": "Ottimizzazione locale unilaterale",
          "verdict": "avoid",
          "explain": "Server più veloci e chiusure più rapide dei ticket non evitano caricamenti obsoleti da parte del consumer né conferme poco chiare ai dipendenti. La precisione delle iscrizioni resterà invariata."
        }
      ]
    },
    "s2": {
      "prompt": "Passaggio 2: durante la settimana della campagna, uno sviluppatore propone di rimuovere il riepilogo di conferma finale per risparmiare 90 secondi nell’elaborazione batch di back-office, anche se i dipendenti non vedrebbero più chiaramente quale invio è definitivo. Come dovrebbe decidere il service owner?",
      "choices": [
        {
          "label": "Approvare la rimozione per massimizzare la capacità di elaborazione del back-office",
          "outcome": "Indebolisce la fiducia del consumer e genera lavoro duplicato",
          "verdict": "avoid",
          "explain": "La fiducia è una componente centrale del valore percepito. Conferme ambigue nelle settimane di paga, già stressanti, inducono i dipendenti a inviare duplicati e contattare il supporto."
        },
        {
          "label": "Mantenere visibile ai dipendenti uno stato di conferma finale inequivocabile e misurare se diminuiscono gli invii duplicati",
          "outcome": "Protegge la fiducia nel momento dell’utilizzo",
          "verdict": "best",
          "explain": "Nei momenti critici, uno stato finale chiaro e affidabile protegge il valore percepito e previene i ticket duplicati molto più di un risparmio di 90 secondi su un processo in background."
        }
      ]
    }
  }
}
```
## Come funziona nella pratica

Costruisca il ritmo operativo congiunto per una campagna di iscrizione e lo verifichi contro il modello di errore noto.

1. Concordi il calendario della campagna con cutoff per gli input, scadenze di approvazione e regole di congelamento prima del lancio.
2. Riscriva la conferma per il dipendente in modo che stato finale, data di decorrenza e percorso di correzione compaiano per primi.
3. Assegni un ruolo di verifica del consumatore per i dati incollati e un contatto provider per i difetti in giornata.
4. Tenga una breve revisione settimanale dei difetti che legga insieme tasso di correttezza al primo tentativo e cause principali.
5. Cambi un elemento di guida del provider e un elemento di pratica del consumatore dalla stessa evidenza.
6. Chiuda la campagna ritirando la soluzione del foglio di calcolo che il nuovo ritmo sostituisce.

```text
Registro operativo di co-creazione delle iscrizioni (controllo settimana 1):
- Esito condiviso: iscrizioni corrette al primo tentativo dal 86% al 97%
- Correzione provider: unico badge di conferma finale e data effettiva disponibili prima del giorno 3
- Correzione consumer: controllo preliminare HR T-48h ha individuato 22 righe obsolete prima dell’importazione
- Indicatore di fiducia: reinvii duplicati dei dipendenti ridotti del 70%
- Prossima revisione: retrospettiva post-campagna entro 5 giorni lavorativi dalla chiusura
```

Il ritmo rende visibile la co-creazione. Ogni lato possiede azioni che l'altro lato può osservare, e la misura condivisa impedisce un'affermazione di vittoria basata su elaborazione più veloce di input errati. La riscrittura della conferma protegge la fiducia nel momento in cui i dipendenti giudicano l'intero servizio.

| Contributo | Azione osservabile | Valore protetto |
|---|---|---|
| Consumatore | Disciplina del cutoff e controllo dei dati | Gli input corretti raggiungono la piattaforma |
| Provider | Conferma finale chiara | I dipendenti si fidano del risultato |
| Congiunto | Revisione settimanale dei difetti | Entrambi i lati correggono cause reali |

## Errori comuni

- **Regolare solo l'applicazione.** Le correzioni del provider non superano input tardivi o sporchi del consumatore.
- **Incolpare solo il consumatore.** Conferme confuse creano lavoro duplicato anche con utenti attenti.
- **Misurare ticket invece di esiti.** I conteggi di attività possono migliorare mentre la correttezza delle iscrizioni resta piatta.
- **Attendere una revisione trimestrale.** I cicli settimanali intercettano i difetti della campagna quando correggerli costa ancora poco.
- **Lasciare le pratiche non scritte.** Le settimane intense seguono ritmi scritti o vecchie abitudini, raramente buone intenzioni.

## Focus d'esame

- Nomini contributi osservabili di provider e consumatore in ogni scenario di co-creazione.
- Usi una misura di esito condivisa per forzare l'apprendimento congiunto.
- Protegga la fiducia nel momento della conferma che i dipendenti giudicano davvero.
- Cambi entrambi i lati dalla stessa evidenza sui difetti.

:::predict Perché misurare separatamente chiusura ticket IT e precisione dati HR lascia invariati gli errori di iscrizione?
Perché velocità di chiusura dei ticket IT e precisione dei dati HR, misurate separatamente, non riducono gli errori? Perché ogni gruppo ottimizza la propria attività e i passaggi tra caricamenti tardivi, approvazioni e conferme restano invisibili. Una misura comune, iscrizioni corrette al primo invio, porta entrambi a correggere le cause.
:::

:::exam-lens Punti pratici per itil-1.4
Abbini impegni verificabili del consumatore, come scadenze, controlli e approvazioni, alle azioni del provider, come conferme chiare e triage rapido. Preferisca cicli di feedback brevi con una misura comune. Tratti workaround e perdita di fiducia come segnali progettuali.
:::

## Riepilogo

- il ritmo operativo della campagna di iscrizione Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **La co-creazione richiede una pratica concordata del consumatore**: La pratica del consumatore fa parte della progettazione del servizio, non è un ripensamento.
- **I cicli di feedback trasformano l'uso in apprendimento**: Il valore co-creato migliora quando il feedback viaggia rapidamente dall'uso a entrambe le parti.
- **Le perdite di valore sono visibili nelle soluzioni alternative**: Quando i consumatori costruiscono fogli di calcolo, duplicano record o telefonano a un tecnico favorito invece di usare il percorso ufficiale, il valore sta perdendo.
- **La fiducia è un componente del valore**: La fiducia cresce quando le conferme sono chiare, gli errori sono presi in carico prontamente e le promesse corrispondono al comportamento osservato.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
