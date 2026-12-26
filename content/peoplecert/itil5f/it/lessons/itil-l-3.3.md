---
id: "itil-l-3.3"
exam: "itil5f"
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: ["itil-3.3"]
lang: "it"
title: "Attività di acquisizione e costruzione"
summary: "Spiegare acquisizione e costruzione di offerte, incluse le scelte tra fare, acquistare e collaborare."
origin: ai-draft
sources:
  - url: "https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154"
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support", "management practices", "official practice guides support consistent"]
  - url: "https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5"
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scelta make, buy o partner per il routing
Un’azienda logistica deve sostituire il software di pianificazione in dodici depositi. Le opzioni sono SaaS standard con licenza iniziale più bassa, sviluppo interno o piattaforma di un partner regionale per tre depositi cold-chain. Confronti costo dell’intero ciclo, integrazione, formazione, supporto e uscita, proteggendo aggiornabilità e prontezza operativa.
:::

## Ciò che deve sapere

### Acquisire o costruire è una decisione di valore

Le attività di acquisizione e costruzione creano o ottengono gli elementi dell'offerta necessari per l'esito: software, dispositivi, servizi del fornitore, configurazione, dati e documentazione. La decisione confronta aderenza all'esito, costo totale nella vita utile, tempo al valore, rischio, competenze richieste e capacità di uscire o cambiare poi. Il solo prezzo di licenza inganna perché supporto, integrazione, formazione e sostituzione spesso dominano. Gli scenari d'esame nascondono questi costi in piena vista per il lettore attento.

Legga ogni menzione di costo come parte della decisione. Formazione, integrazione e termini di uscita appartengono accanto al prezzo principale nella tabella di confronto.

### La configurazione protegge l'aderenza standard

Quando si acquista un prodotto standard, la configurazione adatta impostazioni, flussi di lavoro e dati ai bisogni locali senza riscrivere il nucleo. Una personalizzazione eccessiva può distruggere percorsi di aggiornamento e valore del supporto del fornitore. Il record di progettazione deve dichiarare quali regole locali contano davvero, quali abitudini possono cambiare e dove il prodotto deve restare standard. Questa disciplina mantiene economiche le decisioni di acquisizione nell'intera flotta.

Preferisca la configurazione per la variazione locale a meno che una regola legale o critica per l'esito richieda un cambiamento più profondo. Le opzioni che personalizzano tutto di solito segnalano rischio di costo e supporto.

### Gli output di costruzione devono provare la prontezza per la transizione

Il lavoro di costruzione produce più di un servizio configurato. Produce evidenze di test, ganci di monitoraggio, procedure di distribuzione e ritorno indietro, e documentazione operativa su cui la transizione si baserà. Quando i team di costruzione trattano questi artefatti come scartoffie, la transizione eredita un'offerta non provata e scopre le lacune in esercizio. Le attività di acquisizione e costruzione portano quindi criteri espliciti di uscita condivisi con la transizione, così la prontezza è dimostrata da artefatti invece che affermata in una riunione.

Giudichi la completezza della costruzione dagli artefatti di transizione: ritorno indietro verificato, dashboard, runbook e prontezza del supporto, non solo liste di funzionalità.

### Il lavoro di costruzione richiede operabilità dall'inizio

Costruire include codifica, configurazione, test, documentazione, materiale di formazione e prontezza operativa. Operabilità significa che monitoraggio, procedure di supporto, controllo degli accessi, backup e gestione dei guasti noti esistono prima della transizione. Una costruzione che non può essere supportata diventa un generatore di incidenti con data di lancio. Il pensiero per ciclo di vita giudica quindi gli output di costruzione dal carico operativo che creano, non solo dalla completezza delle funzionalità.

Si chieda cosa riceve il team di supporto alla consegna. Runbook, misure e personale formato sono deliverable di costruzione, non ripensamenti della transizione.

La verifica richiede un'osservazione nuova, non il ricordo della modifica appena fatta. Riapra il record del ticket per la decisione di acquisizione della pianificazione dei percorsi e confronti il valore precedente, l'azione intrapresa e il valore successivo negli stessi campi. Verifichi anche la persistenza oltre al risultato immediato: un'impostazione salvata nel posto sbagliato, un ruolo concesso al gruppo sbagliato o un documento collegato al record di servizio sbagliato supereranno un controllo rapido e falliranno alla prossima verifica o al prossimo incidente. Guardi anche ai record vicini. Se è cambiato un record fornitore, confermi che il record del consumatore del servizio punti ancora al contratto attivo. Se è cambiata una mappa del value stream, confermi che responsabile e conteggi correnti dei passaggi corrispondano ancora alla board del team. Se è stata aggiornata una guida alle pratiche, confermi che la procedura locale punti alla nuova versione e non a una copia scaricata che nessuno possiede più. Registri la fonte esatta consultata, la data e il campo che ha provato il successo, così un revisore può ripetere il controllo senza chiederLe di accedere di nuovo. Questa abitudine trasforma una risposta plausibile in evidenza, e l'evidenza è ciò che le opzioni d'esame premiano quando due scelte sembrano utili ma solo una corrisponde a obiettivo, ambito e vincolo dichiarati.

## Laboratorio decisionale: scegliere e verificare la costruzione dei percorsi

```oca-lab
{
  "id": "itil-l-3-3-acquire-branch",
  "type": "branch",
  "title": "Governare la scelta tra sviluppare, acquistare o collaborare per la pianificazione dei percorsi",
  "prompt": "Prenda due decisioni consecutive nelle fasi Acquisire e costruire, proteggendo il valore complessivo del ciclo di vita e la prontezza operativa.",
  "trademark": "Esercizio illustrativo di governance. ITIL è un marchio registrato di PeopleCert. OpenCert Academy non è affiliata né approvata da PeopleCert.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Passaggio 1: il vendor SaaS standard offre il canone più basso per il primo anno, ma i responsabili dei depositi chiedono di riscrivere 14 moduli principali per imitare ogni particolarità dei fogli legacy. Cosa dovrebbe raccomandare il service owner?",
      "choices": [
        {
          "label": "Confrontare il costo totale del ciclo di vita (integrazione, formazione, supporto e uscita) delle opzioni, configurare il prodotto standard solo per requisiti legali o di esito reali e avviare un pilota in un deposito prima dell’estensione alla flotta",
          "outcome": "Protegge l’aderenza allo standard e il valore del ciclo di vita",
          "verdict": "best",
          "explain": "La configurazione preserva il supporto del vendor e gli aggiornamenti futuri, mantenendo realistico il costo totale del ciclo di vita. Un pilota in un solo deposito rivela le lacune operative prima di assumere impegni per più depositi.",
          "next": "a2"
        },
        {
          "label": "Firmare subito la licenza SaaS più economica per il primo anno e pagare il vendor per personalizzare a fondo tutti i 14 flussi legacy dei depositi",
          "outcome": "Compromette gli aggiornamenti e nasconde i costi del ciclo di vita",
          "verdict": "avoid",
          "explain": "Personalizzare a fondo un prodotto standard compromette gli aggiornamenti futuri, aumenta i costi ricorrenti di supporto e annulla il vantaggio economico dell’acquisto di software standard."
        }
      ]
    },
    "a2": {
      "prompt": "Passaggio 2: lo sviluppo completa le funzioni di ottimizzazione dei percorsi con due settimane di anticipo, ma gli avvisi di monitoraggio, i runbook per il supporto dei depositi e le procedure di rollback non sono stati creati o verificati. L’ingegneria chiede di passare direttamente alla Transizione lunedì prossimo. Come dovrebbe decidere?",
      "choices": [
        {
          "label": "Approvare subito la Transizione perché tutte le funzioni hanno superato i test unitari e il supporto può scrivere i runbook dopo il go-live",
          "outcome": "Consegna alla Transizione un servizio non operativo",
          "verdict": "avoid",
          "explain": "Una realizzazione con tutte le funzioni ma senza monitoraggio, runbook, controlli di accesso o rollback verificato trasforma il giorno del lancio in una fonte di incidenti."
        },
        {
          "label": "Non superare il gate di uscita finché gli artefatti di operabilità (dashboard di monitoraggio, rollback verificato, runbook di supporto e passaggio al service desk formato) non sono convalidati insieme alle funzioni",
          "outcome": "Impone l’operabilità integrata",
          "verdict": "best",
          "explain": "I risultati di Acquisire e costruire includono fin dall’inizio artefatti di operabilità e prontezza alla transizione, non solo codice funzionante o schermate configurate."
        }
      ]
    }
  }
}
```
## Come funziona nella pratica

Confronti le tre opzioni di pianificazione dei percorsi usando un unico record decisionale di cui finanza e operazioni si fidino entrambi.

1. Valuti ogni opzione rispetto alle regole di esito, incluse differenze tra depositi e limiti legali di guida.
2. Sommi il costo nella vita attesa: licenza o costruzione, integrazione, formazione, supporto e uscita.
3. Verifichi la profondità di personalizzazione rispetto a conseguenze su aggiornamento e supporto per il prodotto standard.
4. Valuti le competenze necessarie internamente e dai partner, con azioni di assunzione o formazione prezzate.
5. Piloti l'opzione principale in un deposito e misuri esito, esperienza e carico di supporto.
6. Firmi solo dopo che prontezza alla transizione, operabilità e termini di uscita siedano nello stesso record.

```text
Record di uscita Acquire & Build (piattaforma pianificazione percorsi):
- Mix sourcing: SaaS standard configurato per 9 depositi e modulo cold-chain partner per 3 depositi
- Costo ciclo di vita: TCO modellato su 3 anni (licenze, integrazione API, formazione, clausola export dati in uscita)
- Personalizzazione: 12 delle 14 particolarità dei fogli legacy eliminate; 2 regole statutarie cold-chain configurate
- Operabilità: soglie alert, rollback verificato (< 15 min) e runbook depositi verificati nel pilota
- Regola gate: Transition multi-deposito si apre solo dopo che il pilota di 14 giorni supera i controlli di operabilità e dispatch SLA
```

Il record sostituisce lo shopping dei prezzi con il giudizio sul ciclo di vita. La licenza più economica può perdere una volta entrati integrazione e costo di uscita. L'opzione partner ottiene un'udienza equa perché profondità di adattamento e termini di supporto sono espliciti. Le operazioni si fidano più delle evidenze pilota che delle dimostrazioni del fornitore.

| Scelta | Forza | Costo nascosto da prezzare |
|---|---|---|
| Acquisire standard | Velocità e supporto del fornitore | Lacune di aderenza e termini di uscita |
| Costruzione su misura | Aderenza esatta alle regole | Competenze, supporto, cura a lungo termine |
| Adattamento partner | Esperienza locale | Dipendenza e diritti di cambiamento |

## Errori comuni

- **Confrontare solo il prezzo di licenza.** Il costo totale nella vita decide il valore, non la prima fattura.
- **Personalizzare un prodotto standard fino alla morte.** Aggiornamenti e supporto collassano sotto cambiamenti profondi.
- **Trattare la costruzione come solo codice.** I deliverable di operabilità prevengono sorprese di transizione.
- **Saltare il pilota.** La realtà dei depositi espone problemi di aderenza che il materiale di vendita nasconde.
- **Ignorare il costo di uscita.** I termini di lock-in plasmano ogni negoziazione e sostituzione futura.

## Focus d'esame

- Confronti le opzioni fare, acquistare e partner su aderenza, costo totale, rischio, velocità e uscita.
- Prezzi integrazione, formazione, supporto e uscita accanto al costo principale.
- Protegga il valore del prodotto standard tramite disciplina di configurazione.
- Richieda evidenze di operabilità prima dell'approvazione della transizione.

:::predict Perché personalizzare pesantemente un SaaS standard crea costi e rischi permanenti?
Personalizzare pesantemente un prodotto standard rompe il percorso di aggiornamento, moltiplica i test di regressione ad ogni patch e indebolisce il supporto del fornitore. Un acquisto economico diventa debito di manutenzione permanente.
:::

:::exam-lens Punti d’esame per itil-3.3
Valuti Make, Buy e Partner in base a costo di ciclo, adattamento, competenze, velocità e rischio. La configurazione protegge aggiornamenti e supporto standard. Consideri operabilità e trasferimento al supporto criteri di uscita obbligatori per Acquire and Build.
:::

## Riepilogo

- la decisione di acquisizione della pianificazione dei percorsi Parti dall'esito dichiarato, nomini il responsabile e verifichi il record che prova il risultato.
- **Acquisire o costruire è una decisione di valore**: Le attività di acquisizione e costruzione creano o ottengono gli elementi dell'offerta necessari per l'esito: software, dispositivi, servizi del fornitore, configurazione, dati e documentazione.
- **La configurazione protegge l'aderenza standard**: Quando si acquista un prodotto standard, la configurazione adatta impostazioni, flussi di lavoro e dati ai bisogni locali senza riscrivere il nucleo.
- **Gli output di costruzione devono provare la prontezza per la transizione**: Il lavoro di costruzione produce più di un servizio configurato.
- **Il lavoro di costruzione richiede operabilità dall'inizio**: Costruire include codifica, configurazione, test, documentazione, materiale di formazione e prontezza operativa.
- Chiuda il ticket solo quando un controllo nuovo corrisponde all'obiettivo e l'evidenza è scritta nel record.
