---
id: itil-l-3.4b
exam: itil5f
lang: it
title: "Attività di esercizio, erogazione e supporto"
summary: "Spiegare esercizio, erogazione e supporto dei servizi dopo la transizione."
---

## Scenario

Un'azienda idrica gestisce avvisi sulle perdite, messaggi ai clienti e coordinamento delle squadre sul campo attraverso un'unica piattaforma. Durante una settimana di tempesta, il volume degli avvisi triplica, i modelli di messaggio confondono i residenti e le squadre ricevono lavori duplicati da due code. La piattaforma stessa è rimasta disponibile, eppure i clienti hanno giudicato il servizio da visite mancate e messaggi vaghi. Il responsabile di turno deve separare l'esercizio della piattaforma dall'erogazione dell'esito e dal supporto alle persone che dipendono da entrambi.

## Ciò che deve sapere

### L'esercizio mantiene le capacità in funzione

L'esercizio copre la gestione quotidiana delle capacità: monitoraggio, capacità, affidabilità, sicurezza e amministrazione di routine. Qui vivono le metriche di disponibilità, insieme a patching, verifica dei backup e controlli sulle prestazioni dei fornitori. L'esercizio è necessario e spesso invisibile quando funziona. Le sue misure descrivono la salute della piattaforma, che è evidenza importante ma mai l'intera storia del servizio.

Quando uno scenario loda l'uptime durante una settimana di esito scadente, classifichi l'uptime come evidenza di esercizio e continui a cercare accanto evidenze di erogazione e supporto.

### L'erogazione crea l'esito del consumatore

L'erogazione è la fornitura continua dell'esito del servizio ai consumatori: avvisi inviati correttamente, lavori coordinati una sola volta, messaggi compresi e impegni rispettati ai tempi promessi. L'erogazione misura tempestività, accuratezza ed esperienza dell'esito in condizioni normali e di punta. Lavori duplicati e modelli vaghi sono fallimenti di erogazione anche quando i server ronzano contenti sullo sfondo.

Giudichi l'erogazione dai record degli esiti del consumatore, non dai conteggi di attività interna. Le squadre che ricevono un lavoro corretto puntuale provano più di una dashboard piena di controlli verdi sulla piattaforma.

### Confini tra esercizio, erogazione e supporto

Esercizio mantiene la capacità in funzione: capacità, disponibilità e salute della piattaforma. Erogazione mette il valore nelle mani dei consumatori: provisioning, evasione e consegna dell'esito. Supporto aiuta le persone a riuscire e le ripristina quando le cose falliscono. Confondere questi doveri produce errori familiari, come team di supporto sintonizzati sui ticket mentre difetti di erogazione continuano a crearli. Confini chiari permettono a ogni attività di misurare ciò che possiede: rispettivamente salute, ricezione dell'esito e qualità del ripristino.

Classifichi il lavoro dal suo oggetto: la capacità in funzione, l'esito del consumatore o la persona che richiede aiuto. Le tre misure differiscono.

### Le intuizioni del supporto devono raggiungere la progettazione

I team di supporto sentono la prima versione onesta di ogni servizio. Quando ticket, reclami e soluzioni alternative restano dentro le metriche di supporto, progettazione e costruzione ripetono gli stessi difetti al rilascio successivo. Un passaggio strutturato instrada i temi ricorrenti nella gestione dei problemi e negli elementi del backlog di prodotto con evidenze allegate. Il service desk diventa allora un sensore per il ciclo di vita invece di un pozzo dei suoi difetti, e i consumatori sentono correzioni invece di spiegazioni.

Tracci quanti temi di supporto diventano elementi del backlog. Un'organizzazione di supporto le cui intuizioni non raggiungono mai la progettazione è un vicolo cieco per l'apprendimento.

### Il supporto ripristina e guida le persone

Il supporto aiuta i consumatori a recuperare valore quando qualcosa fallisce o li confonde. Include gestione degli incidenti, evasione delle richieste, guida, soluzioni alternative e comunicazione onesta fino alla risoluzione. La qualità del supporto plasma la fiducia tanto quanto il fallimento originale. Un messaggio chiaro durante una tempesta può preservare la fiducia mentre le squadre di riparazione lavorano, ed è per questo che i modelli di comunicazione appartengono alla prontezza del supporto.

Negli scenari, separi la correzione della causa tecnica dal supporto alle persone colpite. In genere la risposta corretta fa entrambe le cose, in quell'ordine di visibilità per il consumatore.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per la revisione del servizio nella settimana di tempesta e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Come funziona nella pratica

Esegua la revisione della settimana di tempesta su esercizio, erogazione e supporto, poi corregga la causa dei lavori duplicati.

1. Confermi i fatti di esercizio: disponibilità, margine di capacità e prestazioni del fornitore durante il picco di tempesta.
2. Misuri i fatti di erogazione: accuratezza degli avvisi, tasso di lavori duplicati, reclami sulla chiarezza dei messaggi e completamento delle visite.
3. Revisioni i fatti di supporto: attesa dei contatti, chiarezza dei modelli, aggiornamenti sulla risoluzione e contatti ripetuti.
4. Risalga ai lavori duplicati dalle due code e assegni un unico responsabile di coda con una regola di fusione.
5. Riscriva i modelli per i residenti per condizioni di tempesta con informazioni semplici su passaggio successivo e tempi.
6. Fissi trigger per la modalità di punta così personale, modelli e regole di coda cambiano insieme prima della prossima tempesta.

```text
operation: platform available, capacity held
 delivery: duplicate jobs, vague templates, missed visits
support: waits, updates, repeat contacts
fix: single job queue, storm templates, peak triggers
proof: visits completed once, messages understood
```

La revisione onora l'esercizio senza lasciargli rivendicare l'intero verdetto. Le evidenze di erogazione nominano il danno al consumatore, e le evidenze di supporto nominano il danno alla fiducia. Correggere code e modelli insieme mostra perché le tre attività richiedono un unico responsabile di turno durante gli eventi di punta invece di tre report separati.

| Attività | Domanda centrale | Evidenza della settimana di tempesta |
|---|---|---|
| Esercizio | Le capacità sono in funzione? | La piattaforma è rimasta disponibile |
| Erogazione | L'esito raggiunge le persone? | Lavori duplicati e visite mancate |
| Supporto | Le persone sono guidate al ripristino? | Modelli vaghi e chiamate ripetute |

## Errori comuni

- **Riportare l'uptime come successo del servizio.** I clienti giudicano visite e messaggi, non la sola salute del server.
- **Contare l'attività interna come erogazione.** Lavori creati due volte sembrano attività mentre gli esiti falliscono.
- **Correggere la tecnologia senza modelli.** I residenti richiedono guida mentre le squadre viaggiano alle riparazioni.
- **Usare la modalità di punta per abitudine.** I trigger di tempesta devono cambiare insieme personale, code e messaggi.
- **Trascurare le code duplicate.** Due code dall'aspetto corretto possono comunque rompere un esito.

## Focus d'esame

- Separi le misure di esercizio, erogazione e supporto nelle revisioni degli incidenti.
- Giudichi l'erogazione da tempestività, accuratezza ed esperienza dell'esito per il consumatore.
- Tratti la qualità della comunicazione come lavoro di supporto con bisogni di prontezza.
- Usi trigger di punta che regolano insieme esercizio, erogazione e supporto.

## Riepilogo

- la revisione del servizio nella settimana di tempesta Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **L'esercizio mantiene le capacità in funzione**: L'esercizio copre la gestione quotidiana delle capacità: monitoraggio, capacità, affidabilità, sicurezza e amministrazione di routine.
- **L'erogazione crea l'esito del consumatore**: L'erogazione è la fornitura continua dell'esito del servizio ai consumatori: avvisi inviati correttamente, lavori coordinati una sola volta, messaggi compresi e impegni rispettati ai tempi promessi.
- **Confini tra esercizio, erogazione e supporto**: Esercizio mantiene la capacità in funzione: capacità, disponibilità e salute della piattaforma.
- **Le intuizioni del supporto devono raggiungere la progettazione**: I team di supporto sentono la prima versione onesta di ogni servizio.
- **Il supporto ripristina e guida le persone**: Il supporto aiuta i consumatori a recuperare valore quando qualcosa fallisce o li confonde.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
