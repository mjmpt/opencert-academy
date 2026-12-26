---
id: "itil-l-6.1"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-6.1"]
lang: "it"
title: "AI e il ciclo di vita di prodotto e servizio"
summary: "Definire AI, maturità AI, GenAI e AI agentica, e spiegare come l'AI assiste il lavoro del ciclo di vita e l'automazione."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI-enabled environments", "manage digital products and services"]
  - url: "https://www.peoplecert.org/help-and-support/faq-itil"
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["automate work, enhance decision-making", "designing, delivering, managing, and improving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisione del copilota AI del service desk
Un service desk retail prova un copilota che riassume incidenti e scrive bozze di conoscenza. La lettura dei ticket è più rapida, ma con pochi dati storici il copilota inventa risoluzioni sicure e le scrive nei record live. Per renderlo affidabile servono definizioni chiare di AI, GenAI, Agentic AI e maturità, oltre a controlli operativi.
:::

## Ciò che deve sapere

### Termini AI centrali usati in ITIL (Version 5)

L'intelligenza artificiale (artificial intelligence) copre sistemi che eseguono attività che cambiano con il contesto, come classificare un ticket, prevedere un guasto o riassumere un record. L'AI generativa (generative AI) produce contenuti nuovi come bozze di testo, codice o riassunti da pattern nei dati di addestramento. L'AI agentica (agentic AI) va oltre: gli agenti pianificano azioni in più passaggi, chiamano strumenti e perseguono un obiettivo con direzione umana limitata per passaggio. La maturità AI descrive quanto affidabilmente un'organizzazione usa queste capacità, dalla sperimentazione all'uso di routine governato. Tenere separati i quattro termini impedisce agli scenari di accreditare a un generatore di bozze un'azione autonoma.

Associ il termine alla capacità nello scenario. Redigere testo è generativo. Collegare chiamate a strumenti verso un obiettivo è agentico. L'affidabilità dell'uso di routine è maturità.

### Dove l'AI assiste le attività del ciclo di vita

L'AI può assistere la scoperta raggruppando la domanda e individuando pattern emergenti in ticket e feedback. Nella progettazione può riassumere opzioni e modellare impatti. Durante costruzione e transizione può redigere contenuti, test e note di rilascio per revisione umana. Nell'esercizio può fare triage, correlare eventi e prevedere il degrado prima che i consumatori lo notino. Erogazione e supporto guadagnano da copiloti che assemblano contesto per gli agenti. Ogni assistenza mantiene un umano nominato responsabile per la decisione che influisce su consumatori, contratti o record.

Per ogni attività del ciclo di vita, nomini l'assistenza AI e la decisione umana che resta. Le assistenze preparano evidenze e bozze. Le persone possiedono impegni ed eccezioni.

### Automazione con guardrail, non abdicazione

L'AI usata lungo la value chain funziona meglio dentro guardrail progettati: fonti dati approvate, soglie di confidenza, code di revisione per output a bassa confidenza e tracce di audit su prompt, fonti e azioni. L'automazione dovrebbe partire dove gli errori sono economici e reversibili, come il riassunto, poi estendersi quando crescono le evidenze. Il caso del dettagliante ha scritto riassunti sbagliati nei record perché le bozze entravano nei ticket ufficiali senza soglie di revisione. I guardrail hanno convertito lo stesso strumento da passività in assistenza misurata con controlli campionari di qualità.

Preferisca le opzioni che abbinano automazione a soglie, revisione e audit. Respinga le opzioni che rimuovono la supervisione umana dalle decisioni che influiscono sui consumatori.

### La maturità AI cresce attraverso l'uso di routine governato

L'uso immaturo dell'AI sperimenta strumento per strumento senza regole condivise sui dati, senza misure di qualità e senza responsabile. L'uso in maturazione standardizza strumenti approvati, forma il personale, misura accuratezza e tempo risparmiato, e rimanda gli errori a qualità dei dati e dei prompt. A maturità più alta, le assistenze AI fanno parte dei value stream normali con responsabili, metriche e rotte per incidenti quando l'assistenza stessa fallisce. La maturità è quindi una proprietà organizzativa, non una versione del modello. Acquistare un modello più forte non salta il lavoro su governance e dati.

Giudichi le affermazioni di maturità dalle evidenze di standard, misure e proprietà. Un successo pilota da solo non prova un uso di routine maturo.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per il copilota di supporto del dettagliante e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Come funziona nella pratica

Fissi i guardrail per un copilota di supporto attraverso le attività del ciclo di vita in un servizio operativo al dettaglio.

1. Inventari dove il copilota redige, riassume, classifica o agisce, attività per attività.
2. Fissi soglie di confidenza: accetti automaticamente solo output a basso rischio e reversibile, metta in coda il resto per revisione.
3. Richieda collegamenti alle fonti in ogni bozza così gli agenti possono verificare o scartare rapidamente il suggerimento.
4. Campioni settimanalmente l'output revisionato per accuratezza, e registri gli errori contro cause di qualità dei dati.
5. Estenda l'automazione passo passo quando accuratezza campionata e risparmi di tempo reggono.
6. Dia al copilota un responsabile, una rotta per incidenti e un interruttore di arresto posseduto da una persona nominata.

```text
Scheda guardrail copilot retail:
- Ambito: riepilogo ticket interno e bozza KB (link alle fonti obbligatori)
- Esecuzione automatica: solo anteprima bozza in sola lettura; zero scritture dirette nei campi di ticket chiusi
- Gate revisione: agente umano verifica ogni risposta visibile al cliente e aggiornamento del record ufficiale
- KPI qualità: tasso accuratezza campionato settimanale, minuti risparmiati, cause lacune dati
- Controllo: Service Owner nominato, log completo di prompt/azioni, kill switch documentato
```

Il modello da ricordare è assistenza, soglia, evidenza. L'AI guadagna ambito più ampio con prestazioni misurate dentro i guardrail, attività per attività. Quel modello protegge anche la value chain: esercizio e supporto guadagnano velocità da riassunto e triage, mentre la responsabilità resta a persone nominate per le decisioni che cambiano record, impegni o esiti dei consumatori.

| Attività del ciclo di vita | Esempio di assistenza AI | Controllo umano che resta |
|---|---|---|
| Scoperta | Raggruppare la domanda e individuare pattern emergenti di guasto | Scegliere quali pattern diventano lavoro finanziato |
| Progettazione e costruzione | Redigere specifiche, test e note di rilascio | Approvare i contenuti prima che diventino ufficiali |
| Esercizio e supporto | Triage, correlare eventi, riassumere record | Possedere decisioni sui consumatori ed eccezioni |

## Errori comuni

- **Accreditare alle bozze le decisioni.** L'output generativo propone. Le persone responsabili dispongono.
- **Automatizzare prima di misurare.** L'automazione non misurata scala gli errori tanto efficientemente quanto le vittorie.
- **Saltare i collegamenti alle fonti.** Bozze non verificabili rallentano gli agenti e avvelenano i record.
- **Chiamare uso maturo un pilota.** La maturità richiede standard, misure e responsabili, non demo.
- **Lasciare che gli agenti scrivano record ufficiali senza controllo.** Tracce di audit e soglie impediscono la corruzione silenziosa.

## Focus d'esame

- Definisca AI, GenAI, AI agentica e maturità AI senza mescolare i loro ambiti.
- Collochi un'assistenza AI nell'attività giusta del ciclo di vita e nomini la decisione umana restante.
- Selezioni i guardrail: soglie, code di revisione, collegamenti alle fonti e tracce di audit.
- Giudichi la maturità dall'uso di routine governato e dai risultati misurati, non dagli acquisti di strumenti.

:::predict L’acquisto di licenze per un modello AI avanzato prova maturità organizzativa?
Comprare licenze per un modello AI avanzato non rende l’organizzazione matura. La maturità è capacità organizzativa: uso governato nei flussi, standard sui dati, personale formato, campionamento qualità, responsabilità umana e gestione dei fallimenti.
:::

:::warning Errori nell’uso dell’AI
Non lasciare che una bozza generata aggiorni record ufficiali senza verifica umana. GenAI che redige testo non è la stessa cosa di Agentic AI che concatena strumenti e richiede confini più severi. Senza link alle fonti, ownership e test di accuratezza, un pilota non è esercizio maturo.
:::

:::exam-lens Punti d’esame per itil-6.1
Distingua AI, GenAI, Agentic AI e maturità. Colleghi gli assistenti alle fasi del ciclo di vita mantenendo responsabilità umana per decisioni e record. Prima di ampliare l’automazione richieda soglie di confidenza, revisione, fonti, log e un owner con kill switch.
:::

## Riepilogo

- il copilota di supporto del dettagliante Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Termini AI centrali usati in ITIL (Version 5)**: L'intelligenza artificiale copre sistemi che eseguono attività che cambiano con il contesto, come classificare un ticket, prevedere un guasto o riassumere un record.
- **Dove l'AI assiste le attività del ciclo di vita**: L'AI può assistere la scoperta raggruppando la domanda e individuando pattern emergenti in ticket e feedback.
- **Automazione con guardrail, non abdicazione**: L'AI usata lungo la value chain funziona meglio dentro guardrail progettati: fonti dati approvate, soglie di confidenza, code di revisione per output a bassa confidenza e tracce di audit su prompt, fonti e azioni.
- **La maturità AI cresce attraverso l'uso di routine governato**: L'uso immaturo dell'AI sperimenta strumento per strumento senza regole condivise sui dati, senza misure di qualità e senza responsabile.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
