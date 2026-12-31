---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: it
title: "Tecniche di test basate sull'esperienza: previsione degli errori, test esplorativo e checklist"
summary: "Distinguere la previsione degli errori e gli attacchi ai guasti, svolgere test esplorativi strutturati con charter e debriefing e progettare checklist concise e utili che completino i test formali black-box e white-box."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Test Analysis]
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [defect]
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [penetration testing, security]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Il bug mai menzionato nelle specifiche
Uno strumento per caricare documenti supera ogni test delle partizioni di equivalenza, dei valori limite e dei rami unitari. Pochi minuti dopo il lancio della beta, una QA engineer esperta trascina sull'uploader un PDF vuoto chiamato `Q4 report (final)%.pdf`, perde il Wi-Fi a metà trasferimento e si riconnette. La barra di avanzamento resta bloccata al 99% e blocca la cartella delle bozze dell'utente. Le specifiche formali raramente elencano reti mobili instabili o nomi di file con codifica percentuale; le tecniche basate sull'esperienza li verificano intenzionalmente.
:::

## Panoramica delle tecniche basate sull'esperienza

Le **tecniche di test basate sull'esperienza** sfruttano la conoscenza del dominio, l'intuizione, la conoscenza dei difetti storici e le capacità investigative del tester per progettare ed eseguire test. Non sostituiscono le tecniche black-box o white-box: le **completano**, facendo emergere modalità di guasto inattese che i modelli sistematici e i controlli sulla struttura del codice non rilevano.

| Tecnica | Meccanismo principale | Livello di struttura | Vantaggio principale | Limite principale |
|---|---|---|---|---|
| **Previsione degli errori** | Anticipare gli errori probabili e costruire **attacchi ai guasti** mirati | Basso, oppure guidato da elenchi e tassonomie dei guasti | Individua rapidamente le trappole tipiche dei programmatori e gruppi di bug passati | Dipende molto dal ricordo personale dei guasti precedenti |
| **Test esplorativo** | Progettare, eseguire e valutare i test **simultaneamente**, mentre si impara | Da basso a moderato, maggiore con sessioni basate su charter | Ideale con specifiche scarse, cambiamenti rapidi o scadenze strette | Più difficile da riprodurre in modo identico; dipende dall'esperienza del tester |
| **Test basato su checklist** | Esaminare un elenco selezionato di condizioni o domande di test basate sull'esperienza | Moderato | Linee guida ripetibili senza script dettagliati e lenti | Rischio di obsolescenza, gonfiamento o profondità incoerente se gli elementi sono vaghi |

## Previsione degli errori e attacchi ai guasti (FL-4.4.1)

La **previsione degli errori** anticipa dove è più probabile che si verifichino errori, difetti e guasti, basandosi su tre fonti principali:

1. **Comportamento passato dell'applicazione**, per esempio aree soggette a regressioni ricorrenti o moduli legacy fragili.
2. **Errori comuni degli sviluppatori**, come cicli fuori di un'unità, riferimenti nulli, ipotesi sui fusi orari e controlli di autorizzazione mancanti.
3. **Guasti osservati in applicazioni simili**, come incidenti di settore, anomalie dei browser, nuovi tentativi dei webhook di pagamento e conflitti di scrittura concorrenti.

### Categorie comuni di attacchi ai guasti

Il syllabus CTFL v4.0 evidenzia sei categorie ricorrenti in cui i test di previsione degli errori fanno spesso emergere difetti:

| Categoria | Esempi tipici da verificare |
|---|---|
| **Input** | Input valido rifiutato per errore, stringhe vuote, parametri obbligatori mancanti, Unicode o emoji inattesi, spazi iniziali o finali |
| **Output** | Arrotondamento decimale troncato, codifica dei caratteri errata, formato di data locale sbagliato, riepilogo obsoleto nella cache |
| **Logica** | Ramo `else` o predefinito mancante, condizione booleana invertita, operatore errato (`&&` invece di `||`), controllo di stato saltato |
| **Calcolo** | Divisione per zero, overflow di interi, deriva di precisione in virgola mobile (`0.1 + 0.2`), operando errato nella formula fiscale |
| **Interfacce** | Numero o tipo dei parametri non corrispondente, argomenti scambiati, token API scaduto, gestione errata di nuovi tentativi dopo HTTP `429` o timeout |
| **Dati** | Valore predefinito non inizializzato, chiave primaria duplicata, chiave esterna orfana, migrazione corrotta da null a zero |

### Previsione strutturata degli errori con attacchi ai guasti

Gli **attacchi ai guasti** trasformano l'intuizione estemporanea in una pratica ripetibile. I tester creano o adottano un **elenco scritto di errori, difetti e guasti plausibili**, ricavato da:

- esperienza personale e del team nei test
- sistemi di tracciamento dei difetti storici e analisi post-incidente in produzione
- conoscenze pubbliche sui guasti comuni, per esempio i modelli di sicurezza OWASP durante test di penetrazione e revisioni di sicurezza

Per ogni voce dell'elenco, il tester progetta casi mirati a provocare l'errore specifico o a rivelare il guasto corrispondente. Per esempio, un attacco ai guasti per un selettore di date verifica sistematicamente il 29 febbraio negli anni bisestili e non bisestili, gli intervalli inesistenti durante il passaggio all'ora legale e i cambi di data a mezzanotte UTC.

:::predict Un team continua a rilevare bug in produzione causati da cache del browser obsolete dopo i deployment. Come può trasformare questa esperienza in un attacco ai guasti?
Aggiunge all'elenco un controllo concreto di invalidazione della cache, per esempio: *"Carica l'app prima del deployment, distribuisci una modifica incompatibile al payload API e poi invia il modulo senza forzare l'aggiornamento"*. Ogni rilascio importante esegue esplicitamente questo attacco, trasformando le lezioni passate in prevenzione strutturata.
:::

## Test esplorativo e test basato su sessioni (FL-4.4.2)

Nel **test esplorativo**, il tester **progetta, esegue e valuta simultaneamente i test** mentre apprende attivamente il comportamento del software. Invece di seguire script congelati passo dopo passo, ogni osservazione orienta l'esperimento successivo. Per esempio, dopo aver provato il caricamento di un CSV grande, il tester nota un indicatore di anteprima lento e indaga subito cosa accade annullando il trasferimento o aprendo una seconda scheda del browser sullo stesso record.

Il test esplorativo è particolarmente utile quando:

- le specifiche sono **assenti, incomplete o cambiano rapidamente**
- il test avviene con **forte pressione temporale**
- il team vuole **completare suite formali scriptate** con nuove verifiche umane

L'efficacia dipende molto da **tester esperti**, con conoscenza del dominio, capacità analitiche, curiosità e creatività. Durante l'esplorazione si possono applicare anche tecniche formali, per esempio individuare un campo intero e verificare al volo i valori limite.

### Strutturare la scoperta con test basati su sessioni

L'esplorazione senza limiti può perdere concentrazione o lasciare dubbi su ciò che è stato verificato. Il **test basato su sessioni** aggiunge una struttura leggera senza eliminare l'adattabilità:

1. **Charter di test**: breve dichiarazione della missione che definisce **obiettivi di test** chiari, trattati come condizioni di test di alto livello.
2. **Timebox**: durata prestabilita, in genere 45-90 minuti, che protegge il tempo di lavoro senza interruzioni.
3. **Scheda della sessione di test**: note leggere su passaggi esplorati, elementi di copertura esercitati, domande aperte, difetti trovati e ripartizione del tempo.
4. **Debriefing**: breve confronto dopo la sessione in cui il tester condivide risultati, rischi e idee di approfondimento con gli stakeholder, per esempio sviluppatori o product owner.

| Elemento del charter | Esempio concreto (modulo coupon del checkout) |
|---|---|
| **Obiettivo / ambito** | Campo del codice promozionale e ricalcolo del subtotale del carrello sul web mobile |
| **Risorse / strumenti** | Due account di test (ospite e membro fedeltà), codici scaduti, validi e cumulabili, limitazione della rete |
| **Missione / obiettivo** | Trovare errori di arrotondamento, problemi da invio doppio e messaggi di rifiuto poco chiari quando si applicano o rimuovono codici promozionali |
| **Timebox** | 60 minuti (più debriefing di 10 minuti con lo sviluppatore del checkout) |

Il test basato su sessioni offre ai responsabili una visione trasparente dell'avanzamento e lascia ai tester esperti la libertà di seguire le anomalie appena emergono.

:::warning Non confondere il test esplorativo con clic casuali
I clic casuali non hanno charter, ciclo di apprendimento, note o debriefing. Il **test esplorativo** efficace è un'indagine disciplinata, guidata da ipotesi e da un obiettivo di test chiaro, che registra le scoperte.
:::

## Test basato su checklist (FL-4.4.3)

Nel **test basato su checklist**, i tester progettano, realizzano ed eseguono test che coprono **condizioni di test ricavate da una checklist**. Le checklist condensano l'esperienza acquisita su ciò che conta per gli utenti, ciò che si rompe spesso o le euristiche di qualità applicabili a funzionalità simili, per esempio controlli di usabilità o accessibilità.

Le checklist supportano test **funzionali** e **non funzionali**:

- **Checklist di convalida dei moduli**: *"La rimozione degli spazi conserva gli input validi? I messaggi di errore sono accessibili da tastiera?"*
- **Checklist di sicurezza per il rilascio**: *"Ogni endpoint autenticato restituisce `403` quando viene richiesto l'ID di una risorsa appartenente a un altro tenant?"*
- **Checklist di usabilità**: *"L'interfaccia mostra istruzioni chiare per il ripristino quando un'azione distruttiva non riesce?"*

### Regole per scrivere checklist efficaci

Le checklist ben curate seguono regole editoriali precise:

- **Formula le voci come domande dirette**, verificabili in modo indipendente e non ambiguo. Evita promemoria vaghi come *"Testare la sicurezza"*.
- **Escludi i controlli automatici**: non consumare l'attenzione umana con regole che linter CI o test automatici verificano già in modo affidabile.
- **Escludi i criteri di ingresso e uscita**: inserisci i criteri di readiness nei piani di test, non nelle checklist delle condizioni di test.
- **Mantieni le voci concise e aggiornate**: ritira quelle che non rilevano più difetti dopo che il team ha assimilato la pratica e aggiungi i nuovi difetti gravi scoperti.
- **Evita checklist gonfie**: elenchi troppo lunghi causano stanchezza e lettura superficiale; suddividili per area funzionale o livello di rischio.

### Compromesso tra variabilità e ripetibilità

Quando non esistono casi di test scriptati e dettagliati, le checklist offrono indicazioni pratiche e una coerenza di base tra tester. Tuttavia, una checklist di alto livello lascia spazio all'interpretazione: due tester che eseguono la stessa voce (*"Verificare il comportamento dello stato vuoto"*) possono provare input e flussi diversi.

- **Vantaggio**: una maggiore varietà di esplorazione può produrre una **copertura complessiva più ampia dei difetti** nel team.
- **Svantaggio**: **minore ripetibilità** e minore comparabilità identica, passaggio dopo passaggio, tra cicli di rilascio.

Se conformità legale o audit richiedono ogni volta la stessa esecuzione dettagliata, affianca alle checklist casi di test scriptati formali.

:::exam-lens Riconoscere le tecniche basate sull'esperienza nel CTFL v4.0 FL-4.4
- **Progettazione, esecuzione e valutazione simultanee** -> **test esplorativo**.
- **Timebox + charter di test + scheda della sessione + debriefing** -> **test basato su sessioni**.
- **Previsione di errori e difetti comuni + elenchi di guasti curati** -> **previsione degli errori / attacchi ai guasti**.
- **Domande dirette e verificabili, aggiornate regolarmente, senza voci automatiche o criteri di ingresso/uscita, maggiore variabilità della copertura** -> **test basato su checklist**.
- Ricorda: **nessuna** di queste tecniche sostituisce i metodi black-box o white-box nei contesti regolamentati. Completano gli approcci formali e sono utili con specifiche incomplete o scadenze strette.
:::
