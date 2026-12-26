---
id: az700-l-core-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: it
title: Applicare la protezione DDoS e valutare i rilievi sulla sicurezza della rete
summary: Verificare l'ambito della protezione DDoS e distinguere la telemetria degli attacchi dalle raccomandazioni di postura di Defender for
  Cloud e dai percorsi di attacco modellati.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
  title: Azure DDoS Protection overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides enhanced DDoS mitigation features to defend against DDoS attacks
- url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/secure-score-security-controls
  title: Secure score and security controls (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - The secure score aggregates security findings into a single score
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scenario
Un servizio pubblico di biglietteria riceve un volume elevato di traffico in entrata durante un evento programmato. Il team di rete deve confermare se la protezione DDoS è configurata, dove esaminare la telemetria degli attacchi e come stabilire le priorità per rilievi separati di Defender for Cloud relativi a risorse di rete esposte. Il responsabile della sicurezza vuole prove che distinguano la mitigazione degli attacchi dalle raccomandazioni sulla postura.
:::

## Informazioni da conoscere

### La protezione DDoS è un controllo della disponibilità

Azure DDoS Protection aiuta a proteggere le risorse con endpoint pubblici nelle reti virtuali dagli attacchi distributed denial-of-service. DDoS Network Protection è associato a una rete virtuale e protegge le risorse IP pubbliche idonee in quella rete. Il piano di protezione e l'associazione alla rete devono far parte della progettazione. La sola esistenza di un endpoint pubblico non dimostra che la protezione prevista sia attiva.

La protezione DDoS si concentra sulla disponibilità durante gli attacchi a livello di rete. Non è un firewall per applicazioni, un controllo delle identità o un sostituto di una progettazione sicura delle applicazioni. Un Web Application Firewall affronta le minacce a livello applicativo HTTP tramite criteri e regole propri. I gruppi di sicurezza di rete filtrano il traffico in base alle regole configurate. Questi servizi coprono livelli di minaccia diversi e possono essere usati insieme.

Quando la protezione è abilitata, Azure monitora i modelli di traffico e applica misure di mitigazione quando rileva un attacco. Gli operatori devono sapere quali reti virtuali e risorse IP pubbliche rientrano nell'ambito, come visualizzare la telemetria degli attacchi e i rapporti di mitigazione, e chi riceve gli avvisi. Un'esercitazione simulata deve verificare i contatti per gli incidenti e le procedure di risposta del team applicativo. Non equiparare un piano configurato a un processo di gestione degli incidenti collaudato.

### Interpretare i rilievi di Defender for Cloud come prove della postura

Microsoft Defender for Cloud fornisce raccomandazioni e informazioni sulla postura di sicurezza delle risorse cloud. Secure Score riassume la postura rispetto alle raccomandazioni e ai controlli di sicurezza. Una raccomandazione relativa alla rete segnala una lacuna di configurazione o un'opportunità di miglioramento. Non significa che sia in corso un attacco DDoS. Assegna priorità alle raccomandazioni in base all'esposizione, alla criticità aziendale, alla sfruttabilità e all'impatto della correzione, quindi assegna un responsabile e una data di scadenza.

L'analisi dei percorsi di attacco individua percorsi che potrebbero consentire a un utente malintenzionato di raggiungere una risorsa di alto valore combinando condizioni di sicurezza pertinenti. Il percorso aiuta i team a comprendere come un problema di configurazione contribuisce al rischio. Esamina i nodi e gli archi, verifica che le risorse e le relazioni siano aggiornate e individua la correzione specifica che interrompe il percorso. Un percorso di attacco è il risultato di un'analisi del rischio, non la prova che un utente malintenzionato lo abbia attraversato.

Cloud Security Explorer consente ai team di sicurezza di eseguire query e indagare sulla postura di sicurezza cloud e sulle relazioni tra risorse. Usalo per identificare le risorse che corrispondono a una domanda sul rischio, ad esempio gli asset esposti pubblicamente collegati a dati sensibili. Completa le raccomandazioni e i percorsi di attacco supportando l'individuazione e l'analisi delle risorse. Verifica l'ambito, la selezione delle sottoscrizioni e le autorizzazioni prima di interpretare un risultato vuoto come prova che nessuna risorsa sia esposta.

### Mantieni distinti i segnali operativi

La telemetria DDoS indica se la protezione ha rilevato o mitigato un attacco e come si è comportata la risorsa protetta. Le raccomandazioni di Defender indicano se la configurazione di una risorsa soddisfa un controllo di sicurezza o una procedura consigliata. I percorsi di attacco mostrano un tragitto modellato attraverso condizioni che possono aumentare il rischio. Cloud Security Explorer supporta query sulle relazioni di postura. Sono viste di sicurezza correlate, ma le prove e le azioni di risposta sono diverse.

Un solido flusso operativo collega ogni rilievo a un responsabile del controllo. Le operazioni di rete gestiscono l'ambito della protezione, la telemetria e la risposta ai problemi di disponibilità. Il team di sicurezza cloud gestisce la valutazione della postura e la definizione delle priorità dei rischi. Il responsabile dell'applicazione verifica l'impatto sugli utenti e il ripristino. Ogni team deve usare timestamp, identificatori delle risorse e riferimenti agli incidenti per correlare le prove, senza trattare una variazione del punteggio come un avviso di interruzione del servizio.

## Applicazione pratica

Prima del lancio della vendita dei biglietti, l'azienda inventaria le risorse IP pubbliche che espongono la propria applicazione. L'ingegnere di rete verifica che la VNet pertinente sia associata alla configurazione prevista di DDoS Network Protection e che le risorse IP pubbliche rientrino nell'ambito. Il team conferma l'accesso alle viste di monitoraggio e verifica il percorso degli avvisi con una notifica non di produzione. La procedura per l'evento indica chi esaminerà la telemetria degli attacchi e comunicherà con il team applicativo.

Durante un evento di traffico, l'operatore controlla i dati di monitoraggio DDoS e i segnali di integrità del servizio per le risorse protette. Se viene segnalata una mitigazione, il record dell'incidente include l'indirizzo IP pubblico interessato, gli orari di inizio e fine, l'impatto osservato e i dettagli della mitigazione. I log dell'applicazione e la telemetria del WAF aiutano a determinare se sono interessate anche richieste legittime. La protezione DDoS di rete non spiega ogni risposta 5xx o rallentamento dell'applicazione.

In una revisione separata della postura, Defender for Cloud mostra una raccomandazione di rete relativa a un endpoint di gestione esposto più ampiamente del necessario. Il revisore ne controlla l'ambito, il responsabile e il percorso di correzione. Un percorso di attacco collega quell'endpoint a un carico di lavoro sensibile tramite una relazione di identità o di rete. Il team rimuove l'esposizione non necessaria, verifica che il percorso non sia più presente e registra lo stato della raccomandazione. Prima della distribuzione in produzione, la correzione deve essere verificata per valutarne l'impatto operativo.

Per una ricerca più ampia, un analista della sicurezza interroga Cloud Security Explorer per individuare le risorse che corrispondono a una condizione di esposizione definita. L'analista registra i criteri della query e l'ambito delle sottoscrizioni, quindi verifica i risultati rappresentativi confrontandoli con la configurazione delle risorse. In questo modo si evitano conclusioni eccessive basate su una query che ha omesso una sottoscrizione o usato una condizione troppo ristretta.

| Fonte delle prove | Cosa può dimostrare | Responsabile della risposta |
| --- | --- | --- |
| Rapporti di monitoraggio e mitigazione DDoS | Attività di protezione e risorsa pubblica interessata durante un evento | Operazioni di rete |
| Secure Score di Defender for Cloud | Raccomandazioni sulla postura e stato dei controlli di sicurezza | Sicurezza cloud e responsabile della risorsa |
| Analisi dei percorsi di attacco | Un percorso modellato che aumenta il rischio per una risorsa | Architettura della sicurezza e responsabili lungo il percorso |
| Cloud Security Explorer | Risorse e relazioni che corrispondono a una query di indagine | Analista della sicurezza cloud |
| Log del WAF | Ispezione delle richieste a livello applicativo ed esiti delle regole | Sicurezza delle applicazioni |

:::predict Un indirizzo IP pubblico dell’applicazione appartiene a una VNet associata a DDoS Network Protection, ma Defender for Cloud mostra anche una raccomandazione e un percorso di attacco verso un carico di lavoro sensibile. Questo dimostra un attacco attivo? Che cosa deve verificare ciascun team?
No. La telemetria di monitoraggio e mitigazione DDoS costituisce prova di un evento di rete in corso. La raccomandazione descrive una lacuna di postura, mentre il percorso di attacco modella condizioni collegate che potrebbero aumentare il rischio. Le operazioni di rete devono verificare la VNet protetta e l’ambito della risorsa pubblica, quindi esaminare la telemetria dell’intervallo dell’incidente. La sicurezza cloud deve convalidare la raccomandazione, i nodi del percorso, le relazioni tra risorse e l’ambito della sottoscrizione, quindi assegnare una correzione mirata. Il proprietario dell’applicazione deve correlare l’impatto sul servizio con i log applicativi e WAF. Una segnalazione di postura può richiedere una correzione rapida anche in assenza di un attacco attivo, ma non va presentata come prova di compromissione. Dopo una modifica controllata della configurazione, verificare se il percorso modellato è scomparso e se il servizio è ancora integro.
:::
```oca-lab
{
  "id": "az700-core4b-risk-triage-v1",
  "type": "branch",
  "title": "Valutare le prove di rischio di rete",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Un percorso di attacco di Defender for Cloud indica un endpoint di gestione pubblico e un carico di lavoro sensibile. Che cosa va verificato prima di dichiarare un incidente?",
      "choices": [
        {
          "label": "Dichiarare la compromissione basandosi solo sul risultato del percorso.",
          "verdict": "avoid",
          "outcome": "La dichiarazione di incidente non è supportata da prove di esecuzione.",
          "explain": "Una relazione modellata non dimostra che un aggressore l’abbia utilizzata."
        },
        {
          "label": "Convalidare le risorse attuali, le relazioni e l’ambito della sottoscrizione.",
          "verdict": "best",
          "outcome": "Il team può stabilire se il percorso modellato è ancora applicabile.",
          "explain": "L’analisi dei percorsi di attacco modella condizioni di rischio e non prova un attraversamento effettivo.",
          "next": "signal"
        }
      ]
    },
    "signal": {
      "prompt": "Il percorso è confermato e il servizio segnala un picco di traffico. Quali prove dovrebbe usare il team di rete per valutare l’attività di mitigazione DDoS?",
      "choices": [
        {
          "label": "Esaminare la telemetria di monitoraggio e mitigazione DDoS per l’IP pubblico protetto e l’intervallo temporale.",
          "verdict": "best",
          "outcome": "Il team può valutare l’attività di protezione e l’impatto sulla risorsa.",
          "explain": "La telemetria DDoS segnala il rilevamento e la mitigazione a livello di rete per le risorse nell’ambito."
        },
        {
          "label": "Usare Secure Score come segnale di attacco in tempo reale.",
          "verdict": "avoid",
          "outcome": "Le prove di postura vengono scambiate per telemetria di esecuzione.",
          "explain": "Secure Score riepiloga raccomandazioni e stato dei controlli."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- Trattare la protezione DDoS come un Web Application Firewall. Coprono livelli di traffico e segnali diversi.
- Supporre che ogni IP pubblico nella sottoscrizione sia protetto. Verifica l'associazione alla VNet e l'ambito delle risorse.
- Interpretare una raccomandazione di Defender come prova di un attacco in corso. Segnala la postura, non il traffico di un attacco in tempo reale.
- Trattare un percorso di attacco come prova di compromissione. Modella relazioni di rischio e richiede verifica e correzione.
- Interpretare un Secure Score più alto come prova che un servizio sia integro. La postura e la disponibilità in fase di esecuzione sono misure diverse.
- Fidarsi di un risultato vuoto di Cloud Security Explorer senza controllare l'ambito della query e le autorizzazioni.
:::

:::exam-lens Focus sull'esame
- Scegliere DDoS Network Protection per proteggere la disponibilità a livello di rete delle risorse pubbliche incluse nell'ambito.
- Distinguere la mitigazione DDoS dall'ispezione del WAF e dal filtraggio degli NSG.
- Interpretare Secure Score e le raccomandazioni come prove della postura.
- Usare l'analisi dei percorsi di attacco per comprendere le condizioni di rischio collegate, senza dichiarare una compromissione.
- Usare Cloud Security Explorer per interrogare le relazioni tra risorse e verificare l'ambito della ricerca.
:::

## Riepilogo

- La protezione DDoS affronta gli attacchi alla disponibilità a livello di rete per le risorse incluse nell'ambito.
- WAF, NSG e protezione DDoS coprono controlli e prove diversi.
- Le raccomandazioni e Secure Score di Defender for Cloud descrivono la postura di sicurezza.
- I percorsi di attacco modellano relazioni di rischio e orientano le correzioni mirate.
- Cloud Security Explorer supporta l'analisi delle risorse e delle relative relazioni entro un ambito definito.
