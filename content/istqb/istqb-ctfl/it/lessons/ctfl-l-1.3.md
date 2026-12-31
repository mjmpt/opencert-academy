---
id: ctfl-l-1.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.3]
lang: it
title: "I sette principi del testing nei compromessi dell'ingegneria"
summary: "Applica i sette principi di testing CTFL v4.0.1 alle decisioni di release, evitando trappole di testing esaustivo e riconoscendo l'illusione dell'assenza di difetti."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Fundamentals of Testing]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect: [unit test, regression, release]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "Risk Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect: [risk management]
review:
  expert: {by: '', date: ''}
  second: {by: '', date: ''}
status: draft
---

:::brief Disaccordo sulla preparazione della release a ParcelFlow
ParcelFlow distribuirà venerdì prossimo un motore di tariffazione merci multi-vettore. Un vicepresidente pretende la "garanzia al 100% che non restino bug"; il responsabile QA vuole ripetere gli stessi 300 test manuali usati da 18 mesi. Il product manager festeggia un registro difetti vuoto, benché tre magazzini pilota segnalino che la nuova schermata di etichette richiede il doppio delle scansioni per pallet. Ogni posizione viola uno dei sette principi fondamentali del testing.
:::

## Perché sette linee guida valgono per ogni strategia

Decenni di delivery software hanno prodotto sette regole pratiche valide per sistemi sequenziali, Agile, DevOps, embedded e web. Non sono procedure rigide legate a uno strumento, ma limiti che evitano garanzie impossibili e abitudini ormai inefficaci. Nell'esame CTFL v4.0 aspettati scenari realistici in cui riconoscere il principio illustrato o violato.

| # | Principio CTFL v4.0.1 | Significato operativo | Errore frequente |
|---|---|---|---|
| 1 | **Il testing mostra la presenza, non l'assenza di difetti** | I test superati riducono il rischio, ma non provano la perfezione | Promettere "zero bug" dopo una suite verde |
| 2 | **Il testing esaustivo è impossibile** | Provare ogni input e percorso è impraticabile, salvo casi banali | Spendere settimane su combinazioni marginali e ignorare flussi ad alto rischio |
| 3 | **Il testing anticipato fa risparmiare tempo e denaro** | Iniziare presto controlli statici e dinamici riduce le correzioni costose a valle | Attendere il blocco finale di staging per revisionare i requisiti |
| 4 | **I difetti si concentrano** | Pochi moduli contengono spesso gran parte dei difetti o delle failure | Dividere le ore di test in modo uniforme tra componenti fragili e a basso rischio |
| 5 | **I test si usurano** | Ripetere test identici perde efficacia nel trovare difetti nuovi | Usare sempre lo stesso pacchetto di regressione aspettandosi nuovi bug |
| 6 | **Il testing dipende dal contesto** | Strategia e attività cambiano con rischi, dominio, SDLC, regolamenti e team | Applicare a un prototipo interno il protocollo di un dispositivo medico |
| 7 | **L'illusione dell'assenza di difetti** | Software senza difetti rispetto alle specifiche può comunque non soddisfare utenti o obiettivi | Saltare la validazione perché ogni test dei requisiti è passato |

## Principi da 1 a 4

### 1. Il testing mostra la presenza, non l'assenza di difetti

Se la suite di ParcelFlow rileva 42 failure, hai prove concrete dell'esistenza di difetti. Se non ne rileva, hai ridotto la probabilità che restino difetti gravi non scoperti, ma non puoi dimostrare matematicamente che siano zero. Un input non testato, una race condition o un caso limite dell'API del vettore può fallire dopo il lancio. I report responsabili descrivono rischio residuo e ambito della copertura invece di promettere certezza assoluta.

### 2. Il testing esaustivo è impossibile

Un modulo di preventivi merci con dieci campi, come peso, dimensioni, codici postali, vettore, servizio, assicurazione e opzioni di ritiro, produce miliardi di combinazioni. Provare ogni permutazione, sequenza temporale e condizione di rete non è praticabile, salvo esempi didattici banali. I team impiegano tecniche come partizionamento di equivalenza, analisi dei valori limite e tabelle decisionali, oltre a priorità e testing basato sul rischio, per verificare prima gli scenari ad alto impatto.

### 3. Il testing anticipato fa risparmiare tempo e denaro

Una regola sui dazi doganali mancante, rilevata in una sessione di refinement di venti minuti, si chiarisce rapidamente. Se emerge solo nel testing d'integrazione, possono servire modifiche a colonne del database, microservizi di tariffazione, schermate, documentazione API e test automatici. Iniziare presto sia il testing statico, con revisioni e analisi, sia quello dinamico, con controlli unitari e prototipi, riduce la propagazione dei difetti nei prodotti derivati.

### 4. I difetti si concentrano

La storia operativa spesso segue il principio di Pareto: una parte ridotta dei moduli contiene molti difetti o provoca numerosi incidenti. L'adattatore legacy dei vettori di ParcelFlow, modificato 19 volte in sei mesi da quattro collaboratori diversi, produce regolarmente quattro volte più bug della schermata statica per la ricerca degli indirizzi. I gruppi previsti, come codice complesso o accoppiato da poco rifattorizzato, e quelli osservati nei dati storici guidano il testing basato sul rischio.

:::exam-lens Il nome aggiornato del quinto principio
Nei vecchi materiali CTFL v3.1 il quinto principio si chiamava "paradosso del pesticida". In CTFL v4.0.1 è denominato **"I test si usurano"**. I test invariati conservano valore per la regressione automatizzata, ma perdono efficacia nel trovare difetti nuovi.
:::

## Principi da 5 a 7

### 5. I test si usurano

Come gli insetti si adattano allo stesso pesticida, il codice finisce per resistere a un insieme fisso di test. Dopo aver eseguito per 18 mesi gli stessi 300 test manuali, ogni difetto rilevabile con quegli input potrebbe essere già stato corretto. Ripeterli identici smette di trovare difetti **nuovi**. Per contrastare l'usura, revisiona e aggiorna i casi, varia i dati, aggiungi charter esplorativi e crea test per le nuove funzionalità e i problemi segnalati dai clienti.

Esiste un'eccezione importante: il **regression testing automatizzato** ripete intenzionalmente test esistenti per verificare che le modifiche recenti non abbiano rotto funzionalità prima corrette. La ripetizione è utile quando l'obiettivo è la protezione dalla regressione, non la ricerca di difetti inediti.

### 6. Il testing dipende dal contesto

Non esiste un piano universale. Un modulo di controllo di volo avionico richiede tracciabilità rigorosa, revisioni formali, evidenze normative e tester molto indipendenti. Un microsito promozionale del fine settimana necessita di controlli responsivi leggeri, verifica dei link, analisi e test esplorativi rapidi. Rischi, conformità, architettura, competenze, budget e modello SDLC determinano che cosa significhi testing efficace in ogni ambiente.

### 7. L'illusione dell'assenza di difetti

ParcelFlow corregge tutti i difetti Jira e supera il 100% dei criteri di accettazione scritti sui requisiti originali. Il lancio può ancora fallire? Sì. Se i requisiti obbligano gli addetti a scansionare ogni pallet due volte oppure ignorano una funzione di manifest in batch offerta da un concorrente, il prodotto supera la **verifica** ma fallisce la **validazione**. Il valore per l'utente richiede di convalidare flussi reali e obiettivi aziendali, non solo azzerare il contatore dei bug.

:::predict Un team di mobile banking mantiene verde da nove mesi una suite automatizzata di 2.500 test unitari, senza modificare un test, anche dopo aver aggiunto bonifici internazionali istantanei. Quale principio spiega i nuovi bug di trasferimento in produzione?
**I test si usurano**, principio 5. I 2.500 test proteggono funzionalità precedenti dalla regressione, ma non sono stati ampliati con dati e scenari per i bonifici internazionali e quindi non rilevano difetti nuovi in quell'area.
:::

:::warning Il principio 4 segnala rischio, non giustifica omissioni
Concentrare più copertura sui moduli ricchi di difetti è buona gestione del rischio, ma ignorare completamente i moduli meno difettosi può lasciare inosservato un bug grave introdotto da un refactoring recente. Ribilancia l'impegno dopo modifiche o cambiamenti negli incidenti.
:::

## Laboratorio interattivo: risolvere la riunione di release

Affronta tre dilemmi realistici di ParcelFlow e scegli le decisioni coerenti con i principi CTFL v4.0.1.

```oca-lab
{
  "id": "ctfl-l-1-3-principles",
  "type": "branch",
  "title": "Dilemmi di release ParcelFlow: applicare i sette principi",
  "prompt": "Prendi decisioni di release e di strategia di test coerenti con i sette principi CTFL v4.0.1.",
  "trademark": "ISTQB è un marchio registrato dell'International Software Testing Qualifications Board. OpenCert Academy è un progetto indipendente, non affiliato né approvato da ISTQB.",
  "start": "d1",
  "nodes": {
    "d1": {"prompt": "Un vicepresidente chiede di garantire 'zero difetti in tutto il motore di tariffazione' prima del lancio di venerdì. Come rispondi?", "choices": [
      {"label": "Provare ogni combinazione possibile di input per tutti i vettori fino a poter escludere ogni difetto", "verdict": "avoid", "outcome": "Viola i principi 1 e 2", "explain": "Il testing esaustivo è impossibile nei sistemi non banali e il testing non può provare l'assenza totale di difetti."},
      {"label": "Riferire copertura attuale, rischi aperti e rischio residuo usando priorità basate sul rischio, senza promettere zero bug", "next": "d2", "verdict": "best", "outcome": "Rispetta i principi 1 e 2", "explain": "Il testing dimostra la presenza dei difetti e riduce il rischio; l'approccio basato sul rischio concentra l'impegno limitato dove una failure ha maggiore impatto."}
    ]},
    "d2": {"prompt": "L'adattatore legacy dei vettori ha generato il 62% dei bug di produzione del trimestre, mentre la tabella delle zone postali ne ha generati il 2%. Il pacchetto smoke manuale è invariato da 18 mesi. Quale intervento è più utile?", "choices": [
      {"label": "Mantenere gli stessi smoke test e dividere equamente le ore tra i moduli", "verdict": "avoid", "outcome": "Ignora i principi 4 e 5", "explain": "Un impegno uguale ignora la concentrazione dei difetti; ripetere senza cambiamenti il pacchetto manuale ne riduce l'efficacia nella ricerca di difetti nuovi."},
      {"label": "Dedicare più test basati sul rischio all'adattatore, mantenere la regressione automatizzata e aggiungere test nuovi e charter esplorativi", "next": "d3", "verdict": "best", "outcome": "Rispetta i principi 4 e 5", "explain": "La concentrazione dei difetti giustifica più attenzione ai moduli fragili; dati aggiornati e nuovi charter contrastano l'usura senza perdere il valore della regressione."}
    ]},
    "d3": {"prompt": "Il registro dei difetti non ha bug aperti rispetto alle specifiche, ma gli addetti dei magazzini pilota segnalano che la schermata delle etichette raddoppia il tempo di scansione per pallet. Come dovrebbe valutare la release la direzione?", "choices": [
      {"label": "Lanciare subito perché nessun difetto rispetto alle specifiche garantisce il successo aziendale", "verdict": "avoid", "outcome": "Ricade nel principio 7", "explain": "Correggere ogni difetto rispetto alle specifiche non salva una release che rallenta utenti reali o manca gli obiettivi operativi."},
      {"label": "Sospendere e svolgere sessioni di validazione con gli operatori per valutare il flusso e aggiornare i requisiti prima del rollout", "verdict": "best", "outcome": "Evita l'illusione con la validazione", "explain": "La verifica controlla la conformità alle specifiche; la validazione assicura che il flusso supporti davvero esigenze degli stakeholder e aspettative competitive."}
    ]}
  }
}
```

## Usare i principi come controllo di pianificazione

Prima di approvare un piano sospetto, confrontalo con i sette principi. Promettere la perfezione contrasta con il primo; voler testare ogni combinazione con il secondo; rimandare le revisioni con il terzo. Budget uniformi per basi di codice diverse ignorano il quarto, suite manuali stagnanti il quinto e modelli rigidi per prodotti diversi il sesto. Festeggiare un registro vuoto senza validazione utente invita al settimo. Usa questi principi come lenti rapide durante pianificazione sprint, revisioni della strategia e approvazione delle release.
