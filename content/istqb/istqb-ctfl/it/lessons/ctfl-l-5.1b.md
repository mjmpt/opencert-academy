---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: it
title: "Tecniche di stima, priorità dei test, piramide dei test e quadranti di test"
summary: "Calcola il lavoro di test con rapporti, estrapolazione, Wideband Delphi e stima PERT a tre punti; assegna priorità alle suite di test in base a rischio, copertura e requisiti; applica la piramide dei test e i quadranti di test."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Google SRE Book: Testing for Reliability"
    checked: '2026-12-30'
    expect: ["unit test", "integration test", "system test", "regression"]
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: ["continuous delivery", "changing requirements", "regular intervals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Stima e ordinamento del QA per una release di ottimizzazione dei percorsi logistici
Un corriere prepara una release importante della piattaforma per ottimizzare i percorsi di consegna. La direzione pone subito due domande: quante ore-persona di test servono e quali test eseguire per primi se la finestra di rilascio si dimezza? I dati storici mostrano che nelle release precedenti si sono spese 2 ore di test ogni 3 ore di sviluppo, mentre gli ingegneri senior non concordano sulla durata della verifica del nuovo motore di instradamento delle merci pericolose. Combinare una stima strutturata, regole esplicite di priorità, la piramide dei test e i quadranti di test permette di fornire numeri realistici e un ordine di esecuzione motivato.
:::

## Stimare con precisione il lavoro di test con quattro tecniche

La **stima del lavoro di test** prevede la quantità di lavoro necessaria per raggiungere gli obiettivi di un progetto o di una release (FL-5.1.4, K3). Ogni stima si basa su ipotesi e comporta incertezza, quindi i team dovrebbero sempre accompagnare il numero con le ipotesi usate. Una regola pratica migliora subito la precisione: **le attività piccole sono più facili da stimare di quelle grandi**. Prima di assegnare ore, suddividi iniziative ampie ("testare la riscrittura della fatturazione") in attività di test più piccole e concrete.

ISTQB CTFL v4.0 tratta quattro tecniche di stima, suddivise tra **basate su metriche** (guidate da dati storici o osservati) e **basate sul giudizio degli esperti** (guidate dall'esperienza delle persone):

| Tecnica | Categoria | Funzionamento | Esempio svolto |
|---|---|---|---|
| **Rapporti** | Basata su metriche | Ricava rapporti standard da progetti interni precedenti (la fonte più affidabile) e li applica alle stime note del nuovo progetto. | Il rapporto storico sviluppo-test è `3:2`. Se lo sviluppo richiede 600 giorni-persona, il lavoro di test stimato è `600*(2/3)=400` giorni-persona. |
| **Estrapolazione** | Basata su metriche | Raccoglie misurazioni nelle prime fasi del *progetto corrente* e proietta matematicamente il lavoro restante. È particolarmente adatta ai cicli di vita iterativi. | I test hanno richiesto 38, 42 e 40 ore negli ultimi tre sprint. La stima estrapolata per il prossimo sprint è la media: `(38+42+40)/3=40` ore. |
| **Wideband Delphi** | Basata sul giudizio degli esperti | Tecnica iterativa di consenso: gli esperti stimano individualmente e senza confrontarsi, condividono i risultati, discutono gli scostamenti oltre i limiti concordati e stimano di nuovo senza confrontarsi finché raggiungono un consenso. **Planning Poker** è la sua diffusa variante Agile basata su carte. | Cinque tester stimano individualmente una migrazione di sicurezza (`4, 6, 8, 8, 21` ore). Dopo aver discusso perché un esperto prevedeva ulteriore configurazione per i test di penetrazione, il secondo giro anonimo converge a `13` ore. |
| **Stima a tre punti (PERT)** | Basata sul giudizio degli esperti | Raccoglie tre valori per attività: ottimistico (`a`), più probabile (`m`) e pessimistico (`b`). Calcola la media ponderata `E=(a+4*m+b)/6` e la deviazione standard `SD=(b-a)/6`. | Con `a=6`, `m=9`, `b=18` ore: `E=(6+4*9+18)/6=10` ore, `SD=(18-6)/6=2` ore, cioè `10±2` ore-persona (`8`-`12`). |

Ricorda che la **deviazione standard (`SD`)** è il vantaggio distintivo della stima a tre punti: a differenza di un solo numero, `SD=(b-a)/6` comunica l'ampiezza dell'intervallo di incertezza. Due attività possono avere la stessa stima attesa (`E=10` ore), ma un'attività con `a=8, m=10, b=12` (`SD=0.67`) è molto più prevedibile di una con `a=2, m=8, b=26` (`SD=4`).

:::predict Supponi che un'attività di test di migrazione abbia stime `a=5`, `m=8` e `b=23` ore-persona. Quali sono il lavoro atteso `E` e l'errore di misura `SD`?
`E=(5+4*8+23)/6=60/6=10` ore-persona, e `SD=(23-5)/6=18/6=3` ore-persona. Riporta la stima come `10±3` ore-persona (`7`-`13`). Nota come la stima pessimistica asimmetrica spinga `E` (`10`) sopra il valore più probabile (`8`).
:::

## Laboratorio pratico: correggere in Python lo stimatore PERT a tre punti

Completa `pert_expected` e `pert_sd` in `estimate_pert.py` usando la media aritmetica ponderata e le formule di deviazione standard di CTFL v4.0. Seleziona **Run & Check** per verificare l'output in due casi di stima.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Calcolare il lavoro PERT a tre punti e la deviazione standard",
  "prompt": "Aggiorna pert_expected per calcolare (a+4*m+b)/6 e pert_sd per calcolare (b-a)/6 affinché entrambi i casi di test stampino i risultati interi attesi.",
  "trademark": "ISTQB è un marchio registrato dell'International Software Testing Qualifications Board. OpenCert Academy è indipendente e non è affiliata a ISTQB né da essa approvata.",
  "hint": "Usa (a+4*m+b)/6 in pert_expected e (b-a)/6 in pert_sd. Mantieni int(...) attorno ai valori restituiti.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Sostituisci entrambi i calcoli TODO con le formule della media ponderata e della deviazione standard PERT."
    }
  ],
  "tests": [
    {
      "name": "Calcola correttamente media ponderata PERT e SD",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "Il caso 1 (E=10, SD=2) e il caso 2 (E=12, SD=4) corrispondono alle formule PERT.",
      "failMsg": "Output atteso '10 2 12 4'. Controlla (a+4*m+b)/6 e (b-a)/6."
    },
    {
      "name": "Divide (b-a) per 6 per ottenere la deviazione standard",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "La formula della deviazione standard corrisponde a SD=(b-a)/6.",
      "failMsg": "Usa (b-a)/6 dentro pert_sd."
    }
  ]
}
```

## Assegnare priorità ai casi di test quando il tempo scarseggia

Dopo aver raccolto casi e procedure nelle suite di test, il team deve scegliere l'ordine di esecuzione (FL-5.1.5, K3). Nella pratica prevalgono tre strategie:

1. **Priorità basata sul rischio:** esegue per primi i casi che coprono i livelli di rischio più alti, secondo l'analisi dei rischi del prodotto. Nell'app logistica, i test sui vincoli per le merci pericolose nelle gallerie precedono i controlli cosmetici sul colore dei segnaposto della mappa.
2. **Priorità basata sulla copertura:** ordina i casi in base alla copertura che ciascuno raggiunge, per esempio di istruzioni o rami. Nella variante affinata, la **priorità per copertura aggiuntiva**, il primo caso scelto è quello con la copertura totale più alta; ciascun caso successivo è quello che aggiunge il maggior numero di righe o rami *non ancora coperti*.
3. **Priorità basata sui requisiti:** segue le priorità dei requisiti definite dagli stakeholder aziendali ed esegue i casi legati ai requisiti essenziali prima di quelli associati a miglioramenti di valore inferiore.

I calendari reali impongono due **vincoli di override** pratici all'ordine dato dalle sole priorità:

- **Dipendenze:** se un caso ad alta priorità dipende da uno a priorità inferiore (per esempio, per approvare una spedizione bisogna prima creare un account valido per il corriere), il test prerequisito con priorità inferiore **deve** essere eseguito per primo.
- **Disponibilità delle risorse:** se un ambiente specializzato, un dispositivo hardware o un esperto è prenotato solo il martedì mattina, i casi dipendenti si eseguono in quella finestra, indipendentemente dal loro ordine teorico.

## La piramide dei test: equilibrio tra velocità, isolamento e ambito

La **piramide dei test** (resa popolare originariamente da Mike Cohn) guida la distribuzione del lavoro di automazione organizzando i test in livelli di diversa granularità (FL-5.1.6, K1):

- **Livello inferiore (test unitari / dei componenti):** controlli piccoli, isolati e rapidi che verificano una singola funzione, classe o modulo. Poiché ogni test copre una parte ristretta, i team ne scrivono **molti** e li eseguono in pochi secondi a ogni commit.
- **Livello intermedio (test di servizio / integrazione dei componenti / API):** verifiche di velocità e ambito intermedi che controllano contratti e logica aziendale tra servizi o database interagenti senza pilotare un browser grafico completo.
- **Livello superiore (test UI / end-to-end):** controlli estesi, lenti e meno isolati che attraversano l'intero sistema come farebbe un utente. Poiché ogni test end-to-end copre molte funzionalità ed è spesso più lento e fragile, i team ne mantengono **pochi**, concentrati sui flussi fondamentali.

Salendo dalla base alla punta, la **granularità diminuisce** (ogni test esercita più codice combinato), l'**isolamento diminuisce** (più dipendenze esterne possono interrompere l'esecuzione) e il **tempo di esecuzione aumenta**. Capovolgere la piramide in un "cono gelato", con molti controlli UI lenti, ritarda il feedback e fa crescere i costi di manutenzione.

## Quadranti di test: collegare tipi di test Agile allo scopo

Proposti da Brian Marick e resi popolari da Lisa Crispin e Janet Gregory, i **quadranti di test** aiutano i team Agile a visualizzare livelli e tipi di test lungo due assi (FL-5.1.7, K2): se un test è orientato alla **tecnologia** o al **business**, e se **supporta il team** (guidando lo sviluppo) oppure **valuta criticamente il prodotto** (confrontando il comportamento completato con le aspettative).

| Quadrante | Orientamento e scopo | Livelli e tipi di test tipici | Tendenza all'automazione |
|---|---|---|---|
| **Q1** | **Orientato alla tecnologia**, **supporta il team** | Test dei componenti (unitari) e test di integrazione dei componenti | Da automatizzare e integrare direttamente in CI |
| **Q2** | **Orientato al business**, **supporta il team** | Test funzionali, esempi, test di user story, prototipi UX, test API, simulazioni (verifica dei criteri di accettazione) | Automatizzati o manuali in base al contesto |
| **Q3** | **Orientato al business**, **valuta il prodotto** | Test esplorativi, test di usabilità, test di accettazione utente (UAT) | Orientati agli utenti e spesso manuali |
| **Q4** | **Orientato alla tecnologia**, **valuta il prodotto** | Smoke test e test non funzionali *tranne* quelli di usabilità (prestazioni, carico, sicurezza, affidabilità, portabilità) | Spesso automatizzati con strumenti specializzati |

Ricorda la classica nota d'esame tra Q3 e Q4: i **test di usabilità sono in Q3** (valutazione orientata al business che richiede una prospettiva umana), mentre **tutti gli altri test non funzionali** (carico, sicurezza, stress, compatibilità) sono in **Q4** (valutazione orientata alla tecnologia).

:::warning Le etichette dei quadranti indicano lo scopo, non un ordine rigido di controllo
I team non completano prima tutto Q1 e poi passano in sequenza a Q2, Q3 e Q4. I gruppi Agile eseguono continuamente i controlli Q1 e Q2 mentre sviluppano le storie, esplorano l'usabilità in Q3 quando le parti del prodotto diventano utilizzabili e svolgono regolarmente smoke test e verifiche non funzionali Q4 nelle pipeline CI e di staging.
:::

:::exam-lens Che cosa chiede spesso CTFL v4.0 nelle sezioni da 5.1.4 a 5.1.7
Aspettati almeno un **calcolo K3** sulla PERT a tre punti (`E=(a+4*m+b)/6` e `SD=(b-a)/6`) oppure su rapporti ed estrapolazione. Sulla **prioritizzazione (K3)** può comparire una piccola tabella di casi con rischi, copertura e dipendenze: dovrai indicare una sequenza valida rispettando i prerequisiti. Per la **piramide dei test**, collega i livelli superiori a *minor isolamento, minor granularità, esecuzione più lenta e meno test*. Per i **quadranti di test**, ricorda **Q1 = tecnologia/supporto**, **Q2 = business/supporto**, **Q3 = business/valutazione (inclusa usabilità)** e **Q4 = tecnologia/valutazione (smoke test e test non funzionali, esclusa usabilità)**.
:::
