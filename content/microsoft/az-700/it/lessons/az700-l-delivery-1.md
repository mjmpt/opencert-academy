---
id: az700-l-delivery-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: it
title: Scegliere e configurare Azure Load Balancer per il traffico regionale
summary: Associare ambito e SKU di Load Balancer al carico di lavoro, quindi definire con attenzione frontend, backend, probe, bilanciamento del
  carico e comportamento in uscita.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
  title: What is Azure Load Balancer? (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - distribute Layer 4 TCP or UDP traffic
  - single point of contact for clients
  - flows are distributed according to configured
  - backend pool instances can be Azure virtual machines
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
  title: Health probes in Azure Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - detects the health status of your application instances
  - sends a request to the instances to check
  - health probes support multiple protocols
  - the interval value determines how frequently the health probe checks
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
Una piattaforma regionale di biglietteria esegue la propria API su un Virtual Machine Scale Set. Una distribuzione deve mantenere il servizio raggiungibile mentre le istanze vengono sostituite, e il team operativo ha bisogno di un indirizzo stabile in uscita per la allowlist di un partner per i pagamenti. L’ingegnere di rete deve selezionare l’ambito corretto per il bilanciamento del carico e definire separatamente lo stato di integrità, la distribuzione in ingresso e la traduzione in uscita.
:::

## Cosa occorre sapere

### Il confine del servizio

Azure Load Balancer distribuisce flussi TCP o UDP al Layer 4. Non esamina i percorsi HTTP, non termina TLS e non prende decisioni in base al nome host. Un client raggiunge un IP e una porta frontend. Una regola di bilanciamento del carico associa questa tupla frontend a un pool backend e a una porta backend. Il servizio usa una health probe per decidere quali membri del pool devono ricevere nuovi flussi. Il comportamento dei flussi esistenti e la persistenza delle connessioni sono distinti dalla gestione delle sessioni applicative. Pertanto, un progetto che richiede l’instradamento in base al percorso o l’affinità tramite cookie appartiene a un proxy applicativo come Application Gateway.

Il percorso dei dati comprende quattro elementi: configurazione IP frontend, pool backend, health probe e regola. Una regola senza un backend integro non può servire il traffico. Un pool backend senza una regola non riceve flussi client tramite quel frontend. Nei record delle modifiche, indicare esplicitamente la porta di ascolto e la porta backend. Un frontend TCP 443 può essere associato a una porta backend diversa se il servizio è effettivamente in ascolto su quella porta, ma non decritta né ricifra TLS.

### Scelte di ambito e SKU

Usare un Load Balancer regionale quando le istanze backend si trovano in una sola area di Azure e serve un IP virtuale Layer 4 per quell’area. Un Load Balancer cross-region fornisce un frontend globale che distribuisce il traffico ai Load Balancer regionali. Non sostituisce il piano dati regionale: ogni area partecipante necessita comunque di una distribuzione regionale adeguata e di capacità integra. La distribuzione cross-region è utile per la resilienza regionale o per l’ingresso globale al Layer 4. Non sostituisce la selezione degli endpoint basata su DNS quando i client devono risolvere endpoint diversi in base a criteri geografici o di prestazioni.

Pubblico e interno descrivono la raggiungibilità del frontend. Un frontend pubblico accetta traffico dalle reti pubbliche, nel rispetto degli altri controlli previsti dal progetto. Un frontend interno usa un indirizzo privato in una rete virtuale e serve i chiamanti con connettività privata. Interno non significa che non siano necessari instradamento o controlli di accesso. Subnet, peering, route e regole di sicurezza di rete determinano comunque se un chiamante può raggiungere il frontend.

Lo SKU Standard è la scelta predefinita appropriata per i nuovi progetti. Supporta il set di funzionalità moderno e un comportamento sicuro per impostazione predefinita. Le risorse IP pubblico e Load Balancer dello SKU Basic sono state ritirate nel 2025, quindi una nuova distribuzione non dovrebbe basarsi su Basic. La scelta dello SKU influisce anche sulle funzionalità supportate, sui tipi di backend, sul comportamento delle zone e sulla compatibilità della configurazione. Prima di modificare un frontend di produzione, verificare gli attuali vincoli regionali e del servizio, perché la migrazione dello SKU potrebbe richiedere una sostituzione anziché una modifica sul posto.

### Regole, probe e comportamento dei flussi

Una regola di bilanciamento del carico definisce il protocollo e la porta frontend, la porta backend, il pool backend, la probe e il comportamento di distribuzione. L’impostazione di distribuzione controlla l’assegnazione dei nuovi flussi. Un hash a cinque tuple usa IP di origine, porta di origine, IP di destinazione, porta di destinazione e protocollo. Una modalità di affinità basata sull’IP di origine usa meno campi e può mantenere un client indirizzato a un backend, ma può distribuire il carico in modo non uniforme quando molti client condividono un indirizzo di origine. Nessuna delle due modalità garantisce lo stato di sessione a livello applicativo. Archiviare lo stato della sessione in un servizio condiviso oppure usare una funzionalità del livello applicativo se l’applicazione lo richiede.

La health probe è un segnale di disponibilità, non un test sintetico completo. TCP verifica se è possibile stabilire una connessione. Le probe HTTP o HTTPS richiedono un percorso e valutano la risposta. L’applicazione dovrebbe esporre un percorso che rappresenti la disponibilità a gestire questo traffico. Se una probe verifica solo che un processo accetti connessioni TCP, può indicare un’istanza come integra mentre le sue dipendenze non sono disponibili. Al contrario, un controllo delle dipendenze troppo rigoroso può rimuovere tutti i backend durante un incidente condiviso a valle. Scegliere il protocollo, la porta, il percorso, l’intervallo e la soglia di indisponibilità della probe in base al comportamento di ripristino del servizio.

Le regole NAT in ingresso sono diverse dalle regole di bilanciamento del carico. Una regola NAT associa una specifica porta frontend a una specifica istanza e porta backend. È utile per percorsi diretti di gestione o risoluzione dei problemi, anche se di norma l’accesso di gestione dovrebbe usare un servizio controllato come Bastion. Le regole NAT non distribuiscono le richieste su un pool. Evitare di assegnare lo stesso protocollo e la stessa porta frontend a regole in conflitto.

Anche la connettività in uscita richiede una progettazione separata. Le regole esplicite in uscita definiscono come le istanze backend usano un frontend pubblico per SNAT. Questo rende l’indirizzo sorgente in uscita e la capacità delle porte allocate più prevedibili rispetto all’affidarsi al comportamento implicito. Stimare le connessioni simultanee in uscita e il fabbisogno di porte SNAT. Se il carico di lavoro richiede connettività in uscita prevedibile su larga scala, confrontare NAT Gateway con le regole in uscita di Load Balancer, invece di presumere che una regola in ingresso fornisca anche l’uscita.

### Confrontare le decisioni

| Requisito | Scelta di Load Balancer | Perché è adatta |
| --- | --- | --- |
| I client privati hanno bisogno di un endpoint TCP regionale | Frontend regionale interno | Il frontend è raggiungibile tramite instradamento privato |
| I client Internet hanno bisogno di un endpoint TCP regionale | Frontend regionale pubblico | Il frontend è indirizzabile pubblicamente |
| Un punto di ingresso Layer 4 copre più aree | Load Balancer cross-region | I Load Balancer regionali restano i backend regionali |
| Le richieste client richiedono l’instradamento per URL o host | Application Gateway | Load Balancer non esamina i dati applicativi HTTP |
| Un backend richiede un’associazione fissa della porta in ingresso | Regola NAT in ingresso | NAT associa una porta frontend a un’istanza specifica |
| I backend richiedono un comportamento SNAT stabile ed esplicito | Regola esplicita in uscita o NAT Gateway | L’uscita viene configurata separatamente dalla distribuzione in ingresso |

## Come funziona nella pratica

La piattaforma di biglietteria ha due istanze API in un scale set in East US. L’API è in ascolto su TCP 8443, mentre i client si connettono a TCP 443. Un endpoint di readiness restituisce HTTP 200 solo dopo che il processo ha caricato la configurazione ed è in grado di gestire le richieste. Per il traffico dei clienti è richiesto un frontend pubblico Standard e il partner per i pagamenti richiede un indirizzo sorgente in uscita noto.

L’operatore crea prima un pool backend dal scale set, quindi crea la probe sulla porta effettiva di ascolto dell’API e sul percorso di readiness. Una regola collega TCP 443 del frontend a TCP 8443 del backend. L’associazione esplicita è utile: evita che chi esamina la configurazione presuma che la VM sia in ascolto sulla porta 443. Nel portale, la sequenza equivalente è Load balancers, la risorsa selezionata, Backend pools, Health probes e Load balancing rules. Il frontend viene creato in Frontend IP configuration. I nomi dovrebbero identificare ambiente e scopo, ad esempio `fe-public-prod` e `probe-api-ready`.

Una configurazione illustrativa di Azure CLI per la regola è:

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

Il comando presuppone che Load Balancer, frontend, pool e probe esistano già. Prima di applicarlo, l’ingegnere verifica che il frontend sia Standard, che il pool contenga il scale set previsto e che il percorso della probe sia raggiungibile da Load Balancer. Le regole di sicurezza di rete della subnet backend devono consentire la probe e i flussi applicativi. Una regola può essere sintatticamente valida e avere comunque zero membri integri se la probe è bloccata o l’applicazione restituisce uno stato imprevisto.

Per il traffico in uscita verso il partner, l’ingegnere documenta se lo stesso indirizzo pubblico è adatto per SNAT e se la capacità delle porte è sufficiente per la domanda di connessioni. Se si usa una regola in uscita, il relativo pool backend deve essere quello previsto e l’indirizzo pubblico frontend deve essere l’indirizzo approvato dal partner. Se invece si sceglie NAT Gateway, l’associazione viene configurata a livello di subnet e vengono esaminati la capacità degli indirizzi e gli effetti sull’instradamento. Il partner dovrebbe inserire nella allowlist l’indirizzo effettivamente usato sul percorso in uscita, senza presumere che coincida con il frontend in ingresso dei clienti.

Il rilascio avviene per fasi. Prima, distribuire l’endpoint di integrità e confermarne la risposta da una rete autorizzata. Poi, aggiungere un backend e verificare lo stato della probe. Quindi, aggiungere la regola e testare sia il listener pubblico sia il traffico in uscita verso il partner. Infine, aumentare la dimensione del pool e osservare lo stato di integrità e la distribuzione delle connessioni. Durante il rollback, rimuovere o disabilitare la nuova regola prima di modificare il frontend esistente. Non eliminare un IP pubblico condiviso ancora usato da un altro servizio.

:::predict L’API di gestione ticket accetta il traffico dei clienti sul frontend TCP 443, è in ascolto sul backend TCP 8443 e mostra tutti i membri del pool non integri dopo l’aggiunta di una nuova probe. Quali impostazioni dovrebbe confrontare il tecnico prima di modificare la regola di bilanciamento?
Controllare prima protocollo e porta della probe, percorso di readiness, risposta prevista e regole di sicurezza di rete dal subnet del Load Balancer. La mappatura delle porte frontend-backend può essere corretta mentre una probe diretta alla porta o al percorso sbagliato segna tutte le istanze come non disponibili. Confermare che l’applicazione restituisca la risposta integra documentata sul percorso configurato e che il pool backend contenga il set di scale previsto. Poi verificare lo stato della probe e l’associazione alla regola. Non dedurre la readiness backend dallo stato di alimentazione della VM e non modificare lo SNAT in uscita per risolvere un esito di integrità in ingresso. Quando un membro risulta integro, verificare separatamente il listener clienti e l’uscita verso i partner, poiché la distribuzione in ingresso e la traduzione dell’origine in uscita hanno configurazioni distinte.
:::

:::warning Errori comuni
- Scegliere Load Balancer per l’instradamento degli URL. Esamina le tuple di trasporto, quindi usare un servizio consapevole di HTTP quando l’instradamento dipende da host o percorso.
- Considerare una probe come una transazione utente completa. La probe dovrebbe indicare la readiness del backend senza far espellere tutte le istanze a causa dell’interruzione di una dipendenza esterna.
- Presumere che una regola in ingresso dia alle istanze accesso in uscita. Configurare e verificare SNAT separatamente.
- Usare l’affinità basata sull’IP di origine come sostituto dello stato di sessione condiviso. NAT, proxy o reti degli operatori possono concentrare molti utenti dietro un unico indirizzo.
- Selezionare un frontend cross-region senza Load Balancer regionali e capacità regionale integra alle sue spalle.
- Riutilizzare una porta frontend di produzione in una regola NAT in ingresso. Verificare l’unicità di protocollo e porta prima della distribuzione.
:::

:::exam-lens Contenuti d’esame
- Associare la distribuzione TCP o UDP Layer 4 all’ambito appropriato di Load Balancer.
- Distinguere i frontend pubblici da quelli interni e i progetti regionali da quelli cross-region.
- Identificare il ruolo di pool backend, regola, frontend e health probe.
- Separare i requisiti di bilanciamento del carico, NAT in ingresso e SNAT in uscita.
- Riconoscere quando l’instradamento consapevole di HTTP richiede Application Gateway.
:::

## Riepilogo

- Load Balancer distribuisce flussi TCP e UDP al Layer 4.
- Frontend, pool backend, probe e regola devono essere coerenti per porte e protocolli.
- Le scelte pubblico, interno, regionale e cross-region rispondono a esigenze diverse di raggiungibilità e resilienza.
- Le probe decidono l’idoneità dei backend. Dovrebbero misurare una readiness utile senza essere eccessivamente vincolate alle dipendenze.
- NAT in ingresso associa una porta a una singola istanza, mentre SNAT in uscita richiede una progettazione dedicata.
- Standard è la scelta attuale per le nuove distribuzioni di Load Balancer.
