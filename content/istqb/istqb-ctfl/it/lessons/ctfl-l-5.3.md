---
id: ctfl-l-5.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.3]
lang: it
title: "Monitoraggio, controllo e completamento dei test, metriche e report"
summary: "Collega i dati di monitoraggio dei test alle direttive di controllo, ricorda le sette categorie di metriche di test, confronta i report di avanzamento con quelli di completamento e scegli canali efficaci per comunicare lo stato a ciascun pubblico."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://docs.gitlab.com/ci/testing/unit_test_reports/
    title: "Unit test reports (GitLab Docs)"
    checked: '2026-12-30'
    expect: ["unit test", "junit", "pipeline", "report"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Deriva dei segnali a metà sprint in un team payroll SaaS
A metà di uno sprint di due settimane, il team di una piattaforma per le paghe vede il grafico dell'esecuzione automatizzata dei test salire costantemente dal 40% al 75%. La direzione presume che la release sia ampiamente in anticipo sui tempi. Nel frattempo, la dashboard CI mostra 14 difetti di nuova apertura e gravità alta relativi al calcolo delle imposte in attesa di triage, due ambienti di test bloccanti non funzionanti dalla notte e nessuno script ad alto rischio sulle imposte statali ancora eseguito perché i tester hanno dato priorità ai controlli rapidi del percorso positivo. La percentuale grezza di esecuzione sembrava rassicurante, ma la scelta di metriche inadeguate e report deboli hanno nascosto il rischio reale della release fino a una fase avanzata dello sprint.
:::

## Chiudere il ciclo: monitoraggio, controllo e completamento

Tre attività di gestione collegate mantengono i test allineati agli obiettivi del progetto durante tutto il ciclo di vita:

- **Monitoraggio dei test:** raccoglie dati oggettivi su avanzamento, qualità del prodotto, rischi, difetti e risorse. Confronta i test effettivi con il piano e verifica i criteri di uscita, come gli obiettivi di copertura dei rischi, dei requisiti o dei criteri di accettazione.
- **Controllo dei test:** agisce sui dati di monitoraggio emettendo **direttive di controllo**, cioè correzioni specifiche per mantenere efficaci i test. Le direttive possono ridefinire le priorità quando un rischio diventa un problema, rivalutare i criteri di ingresso dopo ripetute rilavorazioni, modificare il calendario per il ritardo di un ambiente, aggiungere tester specialisti o chiedere di rivedere i criteri di uscita se cambia davvero l'ambito.
- **Completamento dei test:** avviene alla fine di una milestone, iterazione, livello o progetto. Archivia il testware, conferma la gestione o il rinvio dei difetti, registra le lezioni apprese, valuta i test rispetto al piano e produce il report finale.

Senza monitoraggio, il controllo diventa una supposizione. Senza controllo, il monitoraggio si riduce a produrre grafici su cui nessuno interviene.

## Metriche usate nei test

Per monitorare in modo oggettivo, i team raccolgono **metriche di test** quantitative invece di affidarsi soltanto alle sensazioni (FL-5.3.1, K1). CTFL v4.0 evidenzia sette categorie fondamentali, ognuna delle quali risponde a una diversa domanda gestionale:

| Categoria della metrica | Domanda principale | Esempi tipici |
|---|---|---|
| **Metriche di avanzamento del progetto** | Il lavoro complessivo del progetto procede secondo il piano? | Tasso di completamento delle attività, uso delle risorse, lavoro svolto rispetto al budget previsto |
| **Metriche di avanzamento dei test** | A che punto sono le attività di test pianificate? | Percentuale di casi di test eseguiti, conteggi superati/falliti/bloccati, percentuale dei test pianificati automatizzati |
| **Metriche della qualità del prodotto** | Quanto bene il software soddisfa gli obiettivi di qualità? | Disponibilità, tempo medio di risposta, indici di affidabilità, tempo medio tra i guasti |
| **Metriche dei difetti** | Qual è il volume e l'andamento dei difetti e quanto sono efficaci i test nel rilevarli? | Difetti trovati rispetto a quelli corretti, densità dei difetti (difetti per KLOC o story point), percentuale di rilevamento dei difetti (DDP), difetti aperti per gravità |
| **Metriche dei rischi** | Quanto rischio di prodotto resta senza risposta? | Livello di rischio residuo, numero di aree ad alto rischio ancora non testate, percentuale di rischi critici mitigati |
| **Metriche di copertura** | Quanto a fondo sono state verificate la base di test o il codice? | Copertura dei requisiti, delle user story e dei criteri di accettazione, copertura di istruzioni e rami |
| **Metriche dei costi** | Stiamo investendo economicamente il budget di test? | Costo totale dei test, costo per difetto rilevato, costo organizzativo della qualità (prevenzione, valutazione, guasti interni/esterni) |

Un'insidia comune compare proprio nello scenario del team payroll SaaS: affidarsi a una **singola metrica di facciata**. Eseguire il 75% dei casi di test dice poco se quel 75% riguarda schermate a basso rischio e non è stato eseguito nessun test sul calcolo delle imposte statali. Abbinare metriche di avanzamento dei test a **metriche dei rischi**, **dei difetti** e **di copertura** offre un quadro equilibrato. Allo stesso modo, contare i "bug trovati" senza considerarne la gravità o la **percentuale di rilevamento dei difetti** (la quota di difetti individuati prima della release rispetto a quelli scoperti dai clienti) premia la registrazione di errori di battitura irrilevanti e nasconde i disservizi sfuggiti ai controlli.

:::predict Un team dichiara che i test unitari automatizzati in CI hanno raggiunto il 92% di copertura delle istruzioni del codice, eppure ogni mese i clienti segnalano detrazioni errate sulle buste paga. Quali due prospettive di metriche mancanti spiegano meglio questa lacuna?
Primo, la **copertura di requisiti e rischi** potrebbe essere incompleta se regole fiscali o casi limite non sono stati specificati e testati. Secondo, le **metriche dei difetti**, come la percentuale di rilevamento dei difetti (DDP) e i difetti sfuggiti in produzione, indicano se i test rilevano guasti significativi anziché limitarsi a eseguire righe di codice con asserzioni deboli.
:::

## Report di avanzamento dei test e report di completamento dei test

La reportistica trasforma metriche grezze in narrazioni strutturate, adatte alle decisioni delle persone (FL-5.3.2, K2). CTFL v4.0 distingue due tipi principali di report, corrispondenti a ISO/IEC/IEEE 29119-3, dove i report di avanzamento sono chiamati *test status report*.

| Attributo | Report di avanzamento dei test | Report di completamento dei test |
|---|---|---|
| **Quando viene prodotto** | Periodicamente durante monitoraggio e controllo attivi (ogni giorno, sprint o settimana) | Una volta, durante il completamento, alla fine di un progetto, release, livello o ciclo di test (idealmente dopo aver soddisfatto i criteri di uscita) |
| **Scopo principale** | Supportare il **controllo dei test** in corso: segnalare presto gli scostamenti per correggere calendari, personale, ambito o piani | Riassumere il lavoro di test completato, valutare qualità rispetto agli obiettivi originali e ai criteri di uscita e fornire indicazioni ai cicli futuri |
| **Fonti dei dati** | Strumenti di tracciamento correnti, dashboard CI, defect tracker, registri giornalieri degli ambienti | Report di avanzamento aggregati, backlog finale dei difetti, istantanee della copertura, note retrospettive |
| **Contenuto principale** | Periodo del report; avanzamento rispetto al piano e scostamenti rilevanti; impedimenti attivi e soluzioni temporanee; metriche correnti; rischi nuovi o cambiati; test pianificati per il periodo seguente | Riepilogo esecutivo dei test; valutazione della qualità e dei test rispetto al piano originale, agli obiettivi e ai criteri di uscita; scostamenti di calendario, durata e impegno; impedimenti e soluzioni temporanee; metriche consolidate; rischi non mitigati e difetti non corretti; **lezioni apprese** |
| **Formalità e frequenza tipiche** | Frequente e spesso leggero o informale all'interno dello stesso team Agile, oppure riepilogo conciso per i manager | Modello formalizzato, prodotto una volta per milestone e archiviato per audit e stime storiche |

I due report condividono alcuni elementi (metriche, impedimenti e soluzioni temporanee, scostamenti), perciò le domande d'esame verificano spesso le **differenze specifiche**. Solo il **report di avanzamento** include una sezione prospettica sui test pianificati per il *periodo successivo*, utile per le direttive immediate di controllo. Solo il **report di completamento** valuta i risultati finali rispetto ai criteri di uscita per l'intero ciclo, elenca i rischi non mitigati e i difetti non corretti rimasti e raccoglie le **lezioni apprese** per migliorare stime e processi futuri.

## Adattare la comunicazione sullo stato al pubblico

Anche un report corretto fallisce se arriva nel formato sbagliato, con frequenza inadeguata o pieno di gergo ignorato dal destinatario (FL-5.3.3, K2). I team comunicano lo stato dei test attraverso cinque canali principali:

1. **Comunicazione verbale:** standup, affiancamento, brevi riunioni e review dello sprint. È rapida e interattiva, ma le decisioni vanno registrate.
2. **Dashboard:** viste live CI/CD, report JUnit, bacheche Kanban e grafici burn-down. Offrono trasparenza e aiutano a individuare regressioni, purché tutti interpretino correttamente i colori.
3. **Canali elettronici:** chat, messaggi istantanei e riepiloghi email. Servono per aggiornamenti asincroni e rapida escalation dei blocchi, ma possono diventare rumorosi.
4. **Documentazione online:** wiki, riepiloghi di test versionati e pagine di preparazione alla release. Costituiscono una fonte condivisa per difetti, decisioni sui rischi e prove di test.
5. **Report di test formali:** documenti strutturati di avanzamento e completamento conformi a ISO/IEC/IEEE 29119-3 o ai modelli dei settori regolamentati, come sanità, finanza e automotive.

La scelta del canale e del livello di dettaglio dipende dalle **esigenze del pubblico**, dalla strategia di test dell'organizzazione, dagli obblighi normativi e dalla struttura del team:

- **Colleghi (sviluppatori e altri tester):** usano dashboard CI, aggiornamenti brevi e link ai log dei test falliti per correggere rapidamente le cause.
- **Product owner e stakeholder aziendali:** si interessano alla preparazione delle funzionalità, ai difetti aperti visibili agli utenti, al rischio residuo del prodotto e al superamento dei criteri di accettazione, più che a stack trace grezzi o conteggi di test unitari.
- **Dirigenti e comitati di governance della release:** hanno bisogno di riepiloghi concisi delle tendenze, stato go/no-go rispetto ai criteri di uscita, scostamenti di costo e calendario, rischi critici non mitigati e prove di conformità normativa.
- **Team distribuiti o in più fusi orari:** si affidano a riepiloghi scritti, documentazione online e report formali, perché gli aggiornamenti informali non raggiungono chi lavora in un altro fuso.

:::warning Usare le metriche per diagnosticare, mai per punire
Se i team collegano bonus o valutazioni delle prestazioni al numero di difetti o alla velocità di esecuzione dei test, il comportamento si distorce subito: gli sviluppatori smettono di registrare apertamente i difetti e i tester spezzano flussi semplici in suite gonfie per aumentare il numero di test superati. Presenta ogni metrica come prova utile alle decisioni, per ridurre i rischi e migliorare il sistema di delivery.
:::

## Riscrivere l'aggiornamento dello sprint payroll

Applicato al team payroll SaaS, un report onesto a metà sprint sostituisce il titolo fuorviante "75% eseguito" con informazioni utili all'azione:

- **Stato rispetto al piano:** l'esecuzione complessiva è al 75% per numero di test, ma è **in ritardo sull'ambito ad alto rischio** perché gli script sulle imposte statali (0% eseguito) dipendono da due ambienti bloccati.
- **Metriche principali:** 14 nuovi difetti fiscali ad alta gravità aperti; tempo medio di correzione di 36 ore; copertura dei requisiti per i calcoli fiscali principali pari al 22%.
- **Impedimenti e soluzioni temporanee:** i processi notturni di sincronizzazione del database di staging sono falliti; DevOps ripristinerà lo snapshot entro le 13:00, mentre i tester eseguono localmente verifiche di calcolo senza stato.
- **Rischi nuovi o cambiati:** i test tardivi delle imposte statali aumentano il rischio di calcoli errati delle ritenute trimestrali; la mitigazione richiede il ripristino immediato dell'ambiente e la ridefinizione delle priorità dei test.
- **Periodo successivo / direttiva di controllo:** sospendere i controlli UI a basso rischio, assegnare due tester alla verifica delle imposte statali quando lo staging sarà ripristinato e rivalutare la preparazione della release 48 ore prima del passaggio.

Questo aggiornamento di mezza pagina dà alla direzione le prove necessarie per approvare una direttiva di controllo, anziché arrivare alla data di lancio senza informazioni.

:::exam-lens Distinzioni da osservare nella sezione 5.3
Le domande CTFL v4.0 spesso accoppiano **monitoraggio dei test** (raccolta di informazioni) e **controllo dei test** (emissione di direttive correttive). Se un'opzione descrive la modifica dell'ordine dei test, l'aggiunta di risorse o la revisione dei criteri di uscita, si tratta di **controllo dei test**, non di monitoraggio. Nel confronto tra report, cerca **test pianificati per il periodo successivo** (report di avanzamento) rispetto a **lezioni apprese e valutazione dei criteri di uscita** (report di completamento). Nelle domande sulla comunicazione (FL-5.3.3), scegli le risposte che adattano canale, formalità e granularità delle metriche al **pubblico e alla distribuzione geografica**.
:::
