---
id: ctfl-l-5.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.2]
lang: it
title: "Gestione dei rischi: rischi di progetto, rischi di prodotto, analisi e controllo"
summary: "Calcola il livello di rischio a partire da probabilità e impatto, distingui rischi di progetto e di prodotto, usa l'analisi dei rischi di prodotto per definire ambito e completezza dei test e scegli risposte di controllo come mitigazione, accettazione, trasferimento e contingenza."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "NIST CSRC Glossary: Risk Management"
    checked: '2026-12-30'
    expect: ["risk management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Triage sotto pressione per le scadenze in una piattaforma di telemedicina
Un provider di telemedicina sta distribuendo un modulo aggiornato per il rinnovo delle prescrizioni, usato da 40 ambulatori. Restano solo cinque giorni di test prima del lancio e il QA individua dodici problemi potenziali: un avviso di interazione tra farmaci potrebbe non attivarsi, il personale di reception potrebbe trovare confusa la finestra di conferma, il fornitore del gateway SMS di staging è in ritardo di due giorni e l'ingegnere principale dell'automazione si assenterà improvvisamente per motivi medici. Non è possibile testare ogni schermata con la stessa profondità. La gestione dei rischi offre al team un metodo disciplinato per separare le minacce alla consegna da quelle alla qualità del software e concentrare le ore disponibili dove il danno sarebbe maggiore.
:::

## Attributi del rischio e funzionamento del livello di rischio

Nel testing del software, un **rischio** è un evento futuro potenziale, un pericolo, una minaccia o una situazione il cui verificarsi produrrebbe un effetto negativo (FL-5.2.1, K1). Quando il problema si è già verificato, non è più un rischio: è un **problema** attivo che richiede una gestione.

Ogni rischio ha due attributi fondamentali:

- **Probabilità del rischio:** la probabilità che si verifichi l'evento negativo. Matematicamente, la probabilità è strettamente compresa tra zero e uno (0 < p < 1). Un evento con probabilità 0 è impossibile; con probabilità 1 è certo, quindi non è un rischio incerto.
- **Impatto del rischio (danno):** la gravità delle conseguenze se il rischio si verifica, misurata in perdita finanziaria, ritardo del calendario, disservizio agli utenti, sanzioni normative, danni reputazionali o rischi per la sicurezza.

La combinazione di probabilità e impatto produce il **livello di rischio**, usato come punteggio di priorità per decidere con quale urgenza e profondità intervenire. Livelli più alti richiedono risposte più incisive e attenzione anticipata.

I team determinano il livello di rischio con uno di tre approcci:

- **Approccio quantitativo:** moltiplica valori numerici di probabilità e impatto. Per esempio, una probabilità di 0.4 moltiplicata per un costo di interruzione di `$50,000` produce un'esposizione attesa di `$20,000`.
- **Approccio qualitativo:** associa valutazioni categoriali come Basso, Medio e Alto a una **matrice dei rischi**. Per esempio, probabilità Alta e impatto Alto producono un livello Critico.
- **Approccio ibrido:** usa scale numeriche (per esempio da 1 a 5 sia per la probabilità che per l'impatto) per calcolare un punteggio da 1 a 25, poi raggruppa i punteggi in fasce colorate (Basso, Medio, Alto, Critico) per i report direzionali.

L'uso dell'analisi e del controllo dei rischi per scegliere, prioritizzare e gestire le attività di test è chiamato **testing basato sul rischio**. Applica direttamente il principio secondo cui i test esaustivi sono impossibili, investendo le verifiche più profonde dove un guasto farebbe più danni.

## Rischi di progetto e rischi di prodotto

ISTQB CTFL v4.0 divide i rischi dei test in due categorie distinte (FL-5.2.2, K2). Confonderle porta a risposte inefficaci: non si risolve la carenza di personale di un fornitore eseguendo più test di analisi dei valori limite.

| Dimensione | Rischi di progetto | Rischi di prodotto |
|---|---|---|
| **Focus principale** | Gestione e controllo del progetto di test e del processo di consegna | Caratteristiche di qualità del prodotto software stesso (in linea con ISO/IEC 25010) |
| **Categorie tipiche** | Organizzazione (deliverable in ritardo, stime inaccurate, tagli al budget); persone (lacune di competenze, conflitti, turnover, problemi di comunicazione); aspetti tecnici (ampliamento dell'ambito, strumenti inadeguati); fornitori (ritardi di terzi, insolvenza) | Difetti funzionali (funzionalità mancanti o errate, calcoli sbagliati), affidabilità (arresti durante l'esecuzione), efficienza prestazionale (risposte lente, algoritmi inefficienti), usabilità (interfaccia confusa), sicurezza (vulnerabilità), manutenibilità (architettura scadente) |
| **Conseguenze se si verificano** | Scadenze mancate, superamento del budget, riduzione dell'ambito, impossibilità di completare gli obiettivi di test previsti | Utenti insoddisfatti, ricavi o fiducia persi, danni a terzi, sovraccarico dell'assistenza, alti costi di manutenzione, sanzioni normative o, nei sistemi critici per la sicurezza, lesioni o perdita di vite |
| **Esempi di telemedicina** | Il fornitore del gateway SMS di staging è in ritardo di due giorni; l'ingegnere principale dell'automazione è assente | L'avviso di interazione tra farmaci non si attiva; la finestra di conferma confonde il personale clinico |
| **Responsabile principale della mitigazione** | Test manager, project manager, responsabile della delivery o degli acquisti | Sviluppatori, architetti, product owner, ingegneri della sicurezza e tester |

I **rischi di progetto possono causare rischi di prodotto** se non vengono gestiti. Se un ingegnere dell'automazione si assenta (rischio di progetto) e nessuno esegue la regressione, un bug di calcolo non individuato può arrivare in produzione (rischio di prodotto concretizzato). Mantieni comunque distinte le categorie nel registro dei rischi, perché le azioni di mitigazione iniziali sono completamente diverse.

:::predict Una startup di pagamenti scopre due rischi la stessa mattina: (1) la licenza dello strumento cloud per i test di carico scade tre giorni prima dei test di alta stagione e (2) la logica di arrotondamento delle valute potrebbe perdere frazioni di centesimo sui rimborsi. Qual è un rischio di progetto e qual è un rischio di prodotto?
La scadenza della licenza dello strumento per i test di carico è un **rischio di progetto** (categoria tecnica/fornitore) che compromette calendario e capacità di eseguire i test. L'errore di arrotondamento della valuta è un **rischio di prodotto** (correttezza funzionale) che incide sui clienti e sulla conformità finanziaria.
:::

## Analisi dei rischi di prodotto: identificazione e valutazione

La gestione dei rischi comprende due fasi continue: **analisi dei rischi** (comprenderli) e **controllo dei rischi** (intervenire e verificare i risultati). Nel testing, l'**analisi dei rischi di prodotto** crea consapevolezza condivisa e aiuta a concentrare i test dove riducono maggiormente il rischio residuo. Idealmente inizia presto, durante la raccolta dei requisiti o la pianificazione della release.

L'analisi dei rischi di prodotto comprende due sottoattività (FL-5.2.3, K2):

1. **Identificazione dei rischi:** compilare un elenco completo di ciò che potrebbe andare storto nel prodotto. I team raccolgono prospettive diverse (product owner, sviluppatori, tester, assistenza, responsabili della conformità e talvolta utenti finali del dominio) tramite brainstorming, workshop strutturati, interviste, revisioni dei difetti storici, checklist o diagrammi causa-effetto.
2. **Valutazione dei rischi:** raggruppare i rischi identificati in categorie (come sicurezza, prestazioni o precisione della fatturazione), assegnare valutazioni di probabilità e impatto, calcolare il livello, ordinare i rischi per priorità e proporre opzioni di gestione. La categorizzazione è utile perché i rischi della stessa categoria spesso condividono una strategia di mitigazione. Per esempio, più rischi di aggiramento dell'autorizzazione possono essere affrontati con una suite automatizzata di sicurezza API e una revisione della matrice dei ruoli.

Dopo la valutazione, l'analisi dei rischi di prodotto determina direttamente **ambito** e **completezza dei test** in sei modi:

- **Ambito dei test:** decidere quali funzionalità, integrazioni e flussi utente testare e quali aree a basso rischio sottoporre a controlli smoke leggeri.
- **Livelli e tipi di test:** scegliere i livelli appropriati (componenti, integrazione, sistema, accettazione) e i tipi, come test di carico per rischi di throughput o test di penetrazione per rischi di injection.
- **Tecniche di test e obiettivi di copertura:** scegliere tecniche più rigorose (per esempio analisi dei valori limite a 3 valori o copertura dei rami anziché delle istruzioni) per la logica ad alto rischio.
- **Stima del lavoro:** assegnare più ore e casi di test ai moduli ad alto rischio che alle pagine informative statiche.
- **Priorità:** programmare per primi i test dei rischi di livello più alto, così i difetti critici emergono presto mentre c'è ancora tempo per correggerli.
- **Attività diverse dai test:** stabilire se servono ulteriori salvaguardie, oltre ai test, come una revisione architetturale, audit formali del codice, distribuzioni canary o formazione aggiuntiva degli sviluppatori.

## Controllo dei rischi di prodotto: mitigazione, accettazione, trasferimento e contingenza

Dopo aver analizzato i rischi di prodotto, il team passa al **controllo dei rischi di prodotto** (FL-5.2.4, K2), che comprende **mitigazione del rischio** (attuare le azioni scelte per ridurne il livello) e **monitoraggio del rischio** (verificare se le azioni hanno davvero ridotto il rischio, raccogliere nuovi dati per aggiornare le stime precedenti e individuare rischi emergenti).

Per un rischio di prodotto analizzato si possono adottare quattro risposte strategiche:

1. **Mitigazione del rischio (riduzione):** adottare misure proattive per ridurre probabilità, impatto o entrambi. I test mitigano soprattutto il rischio di prodotto individuando presto i difetti, così gli sviluppatori possono correggerli prima della release. Altre leve sono assegnare tester con competenze specialistiche adatte, aumentare l'indipendenza dei test, svolgere revisioni statiche e analisi statica, applicare tecniche più rigorose e obiettivi di copertura più alti, effettuare test non funzionali mirati ed eseguire suite dinamiche e di regressione.
2. **Accettazione del rischio:** decidere di non investire altre risorse nella mitigazione perché il costo supera il danno atteso o perché il rischio residuo rientra nella tolleranza degli stakeholder. L'accettazione deve essere intenzionale, documentata e approvata da una persona responsabile delle conseguenze, mai il risultato di una trascuratezza involontaria.
3. **Trasferimento del rischio:** trasferire a terzi la conseguenza finanziaria o operativa, per esempio acquistando un'assicurazione di responsabilità informatica, affidando a un processore esterno il rischio di esposizione legato alla memorizzazione di dati delle carte PCI o inserendo indennizzi basati su livelli di servizio nel contratto con un fornitore. Il trasferimento di solito riduce l'impatto per l'organizzazione, ma non elimina il difetto software.
4. **Pianificazione di contingenza:** preparare una procedura alternativa da attivare *solo se* il rischio si concretizza in produzione, come flag di funzionalità per un rollback immediato, circuit breaker per disabilitare un widget di raccomandazioni sovraccarico o un flusso manuale via fax con la farmacia se la prescrizione elettronica non è disponibile.

:::warning I test riducono il rischio di prodotto, ma non garantiscono rischio zero
Anche test approfonditi basati sul rischio lasciano un **rischio residuo**. I test rilevano difetti nei percorsi e nelle condizioni esaminati; non possono dimostrare l'assenza completa di guasti per ogni possibile input o ambiente futuro. Affianca alla mitigazione tramite test il monitoraggio e procedure chiare di rollback o contingenza per i percorsi critici in produzione.
:::

## Scenario interattivo: triage dei rischi di prodotto in telemedicina

Esamina due decisioni collegate relative al lancio del modulo per il rinnovo delle prescrizioni. Usa lo scenario decisionale interattivo qui sotto per abbinare la risposta al tipo e al livello di rischio effettivi.

```oca-lab
{
  "id": "ctfl-l-5-2-risk-triage",
  "type": "branch",
  "title": "Triage di analisi e controllo dei rischi di prodotto",
  "prompt": "Restano cinque giorni di test prima di attivare i rinnovi delle prescrizioni in 40 ambulatori. Classifica lo scenario a rischio più alto e scegli la strategia di controllo più efficace.",
  "trademark": "ISTQB è un marchio registrato dell'International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata a ISTQB né da essa approvata.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Sulla lavagna ci sono quattro rischi. Quale richiede mitigazione immediata di un rischio di prodotto tramite progettazione ed esecuzione di test più approfondite?",
      "choices": [
        {
          "label": "Il fornitore del gateway SMS di staging ha consegnato il sandbox di test con due giorni di ritardo",
          "verdict": "avoid",
          "outcome": "Rischio di progetto classificato erroneamente come rischio di prodotto",
          "explain": "Il ritardo del sandbox del fornitore è un rischio di progetto (problema del fornitore) che minaccia il calendario. Escalalo alla direzione di progetto o simula temporaneamente il gateway, invece di dedicare ore di progettazione clinica a un rischio di difetto software."
        },
        {
          "label": "L'avviso di interazione tra farmaci potrebbe non attivarsi in silenzio per medicinali incompatibili (probabilità media, impatto catastrofico sulla sicurezza del paziente)",
          "next": "control",
          "verdict": "best",
          "outcome": "Priorità al rischio di prodotto più alto",
          "explain": "Anche con probabilità media, il danno catastrofico alla sicurezza del paziente produce un livello di rischio Critico. Nel testing basato sul rischio, questo rischio di prodotto ha la priorità massima e richiede una revisione clinica specialistica e la copertura di test più rigorosa."
        },
        {
          "label": "Il carattere del banner di marketing appare più stretto di 1 pixel su un tablet vecchio (probabilità bassa, impatto estetico)",
          "verdict": "avoid",
          "outcome": "Rischio estetico di impatto ridotto anteposto alla sicurezza del paziente",
          "explain": "Probabilità bassa e impatto trascurabile producono un livello di rischio Basso. Investire qui i pochi giorni che precedono la release viola il principio del testing basato sul rischio; è un tipico candidato all'accettazione documentata o al rinvio."
        }
      ]
    },
    "control": {
      "prompt": "Gli sviluppatori hanno corretto il motore degli avvisi sulle interazioni e mancano tre giorni al lancio. Quale combinazione di misure di controllo dei rischi di prodotto è più efficace?",
      "choices": [
        {
          "label": "Trasferire il rischio usando soltanto l'assicurazione del fornitore e saltare i test di regressione per rispettare la data di lancio",
          "verdict": "avoid",
          "outcome": "Eccessiva e pericolosa dipendenza dal trasferimento del rischio",
          "explain": "L'assicurazione può coprire i costi legali dopo un danno, ma non impedisce a un paziente di ricevere farmaci incompatibili. Un rischio elevato per la sicurezza del paziente richiede una mitigazione attiva prima della release."
        },
        {
          "label": "Assegnare un tester indipendente con esperienza nel dominio, eseguire analisi statica e test con tabelle decisionali e valori limite sulle regole di interazione, ripetere la regressione e preparare un rollback di contingenza tramite flag di funzionalità",
          "verdict": "best",
          "outcome": "Mitigazione su più livelli abbinata alla pianificazione di contingenza",
          "explain": "Un controllo efficace del rischio di prodotto unisce verifiche statiche preventive, test dinamici mirati e ad alta copertura svolti da tester indipendenti competenti e un piano concreto di contingenza (rollback e controllo manuale del medico) per un caso limite imprevisto in produzione."
        },
        {
          "label": "Accettare verbalmente il rischio residuo durante lo standup perché gli sviluppatori sono sicuri della correzione",
          "verdict": "avoid",
          "outcome": "Accettazione del rischio informale e non verificata",
          "explain": "La fiducia degli sviluppatori non è una prova di test. I rischi Critici per la sicurezza dei pazienti richiedono verifica formale e supervisione direzionale, non un'accettazione verbale informale."
        }
      ]
    }
  }
}
```

:::exam-lens Riconoscere le insidie nella gestione dei rischi di CTFL v4.0
Nelle domande d'esame sulla sezione 5.2, verifica prima se la situazione descrive un **rischio di progetto** (consegna, budget, personale, fornitore, strumenti, ampliamento dell'ambito) o un **rischio di prodotto** (guasto di una caratteristica di qualità visibile a utenti o stakeholder). Fai attenzione alle formulazioni assolute: la probabilità è strettamente compresa tra 0 e 1, l'accettazione del rischio richiede una valutazione consapevole degli stakeholder e il trasferimento sposta le *conseguenze*, non elimina il difetto. Infine, ricorda che il **monitoraggio dei rischi** non è una casella da spuntare una volta sola: verifica l'efficacia delle mitigazioni e rileva nuovi rischi introdotti da modifiche tardive al codice.
:::
