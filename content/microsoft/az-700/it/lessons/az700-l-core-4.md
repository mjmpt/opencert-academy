---
id: az700-l-core-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: it
title: Diagnosticare e monitorare l’integrità della rete Azure
summary: Scegliere gli strumenti di diagnostica di Network Watcher, Connection Monitor e network insights in base all’ambito e alla durata del
  problema di rete.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-watcher-overview
  title: Azure Network Watcher overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides a suite of tools to monitor, diagnose, view metrics
- url: https://learn.microsoft.com/en-us/azure/network-watcher/network-insights-overview
  title: Azure Monitor Network Insights (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - It also provides access to network monitoring capabilities like Connection monitor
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
Il team di una piattaforma di vendita al dettaglio riceve segnalazioni secondo cui le VM di checkout in una regione non riescono, a intermittenza, a raggiungere un endpoint di pagamento. Il servizio di assistenza dispone di schermate con un indicatore verde dello stato della VM, ma non ha prove relative alla perdita di pacchetti, alla selezione della route o al componente di rete responsabile. Il responsabile delle operazioni chiede una diagnosi ripetibile e una vista di monitoraggio in grado di rilevare il prossimo incidente.
:::

## Informazioni da conoscere

### Distinguere la diagnostica puntuale dal monitoraggio continuo

Azure Network Watcher offre funzionalità di diagnostica e monitoraggio della rete per le risorse di rete virtuale Azure. I suoi strumenti rispondono a domande mirate su un flusso o un’interfaccia specifici. Azure Monitor raccoglie e presenta la telemetria operativa, mentre network insights mostra nel portale Azure lo stato delle risorse, la connettività e il contesto del traffico. L’esame richiede di scegliere lo strumento adatto al sintomo, senza considerare intercambiabili tutte le sezioni di monitoraggio.

IP flow verify valuta la decisione di un NSG per un’interfaccia e una tupla di pacchetto specificate, inclusi origine, destinazione, protocollo e porte. Può indicare la regola che ha prodotto la decisione. Non può dimostrare che l’applicazione di destinazione sia in ascolto o che un’appliance firewall consenta il flusso. La diagnostica Next hop determina la destinazione della route che Azure userà per una destinazione partendo da un’interfaccia VM. Usala per distinguere un percorso verso Internet, un gateway, una NVA o una destinazione non raggiungibile.

Connection troubleshoot verifica la connettività da una VM Azure verso una destinazione. Può aiutare a identificare un errore di connettività lungo il percorso verificato. Connection Monitor fornisce un monitoraggio continuo tra endpoint configurati e segnala misure come perdita di pacchetti e latenza. È la scelta più adatta quando occorre osservare una connessione nel tempo e rilevare un peggioramento, invece di eseguire una singola diagnostica al momento dell’apertura di un ticket.

Packet capture registra il traffico di rete per un’analisi approfondita del protocollo quando le diagnostiche più semplici non spiegano un errore. Può produrre dati sensibili, quindi limita l’ambito, la durata e l’accesso alle acquisizioni in base alla procedura di gestione degli incidenti dell’organizzazione. Un flow log fornisce metadati sui flussi di rete per analisi successive e per individuare tendenze. Non è un packet capture e non contiene payload applicativi.

### Usare network insights per il contesto delle risorse

Network insights riunisce viste delle risorse di rete e delle relative informazioni di connettività o traffico. Una vista della topologia può aiutare l’operatore a comprendere le relazioni tra risorse e regioni. È uno strumento operativo, non sostituisce la verifica delle route effettive o dei criteri di sicurezza. Se una visualizzazione suggerisce un percorso, conferma la route e i criteri sulle risorse che inoltrano o filtrano effettivamente i pacchetti.

Lo stato della rete, le metriche delle risorse, i risultati diagnostici e i log coprono orizzonti temporali diversi. Un segnale di stato può riportare una condizione della piattaforma o della risorsa. Una metrica può mostrare una variazione della velocità effettiva o del comportamento della connessione. Uno strumento diagnostico verifica un flusso specificato. Un log registra eventi o metadati dei flussi nel tempo. Prima di trarre conclusioni da più viste, correla timestamp e identificativi delle risorse.

Azure Monitor for Networks e Network Watcher si completano a vicenda. Network Watcher fornisce diagnostiche di rete mirate e monitoraggio delle connessioni. Azure Monitor offre analisi più ampie di metriche e log, oltre agli avvisi. Network insights può fornire una visualizzazione a livello di risorsa. Scegli il segnale più diretto per l’incidente, poi usa il monitoraggio centralizzato per rilevare il ripetersi del problema e avvisare il team responsabile.

### Definire una sequenza diagnostica utile

Quando pertinente, inizia con una five-tuple precisa: indirizzo di origine, porta di origine, indirizzo di destinazione, porta di destinazione e protocollo. Verifica se è coinvolta la risoluzione dei nomi controllando l’indirizzo di destinazione risolto. Controlla la route effettiva per l’interfaccia di origine. Se la route è corretta, verifica le regole di sicurezza. Se il pacchetto è consentito e instradato, esamina i log del firewall o della NVA e poi il listener di destinazione. Verifica anche il percorso di ritorno.

La qualità di un risultato diagnostico dipende dagli input. IP flow verify può riportare una decisione NSG solo per l’interfaccia e la direzione del flusso specificate. Un test verso un indirizzo IP non verifica il DNS. Un endpoint di Connection Monitor che usa un hostname può includere la risoluzione dei nomi, a seconda della configurazione e del comportamento dell’agent. Registra se la destinazione era un indirizzo IP o un nome di dominio completo, così i confronti futuri saranno validi.

## Come funziona nella pratica

La VM di checkout all’indirizzo 10.70.2.8 si connette a un’API di pagamento all’indirizzo 198.51.100.40 sulla porta TCP 443. Per prima cosa, l’operatore conferma che l’applicazione abbia risolto l’indirizzo endpoint previsto. In Network Watcher, l’ingegnere esegue IP flow verify sulla NIC della VM con direzione outbound, protocollo TCP, indirizzo locale 10.70.2.8, porta locale 51000, indirizzo remoto 198.51.100.40 e porta remota 443. Se lo strumento identifica un deny NSG, il team esamina la regola indicata e la sua priorità prima di modificare i criteri.

Poi l’operatore usa Next hop per 198.51.100.40. Se segnala un’appliance virtuale, il team controlla la route e i log della NVA. Se segnala Internet, il team verifica il progetto di egress previsto e i criteri outbound. Se l’hop successivo è inatteso, esamina la route table della subnet e le route effettive prima di modificare l’NSG. Una regola di sicurezza non può correggere una route errata.

Per l’osservazione continua, il team crea un test di Connection Monitor da VM applicative rappresentative verso l’endpoint di pagamento. Il test monitora la raggiungibilità e le prestazioni nel tempo. Il team sceglie una frequenza di test e una soglia di avviso in base all’obiettivo di servizio, poi inoltra gli avvisi al gruppo di reperibilità. Un breve test puntuale riuscito non dovrebbe chiudere un incidente se il problema segnalato è intermittente.

Un rapporto d’incidente utile include l’origine del test, la destinazione, il protocollo, la porta, l’intervallo temporale, il risultato della route, il risultato NSG, il grafico di monitoraggio e ogni riferimento ai log della NVA. Queste prove permettono a un secondo ingegnere di riprodurre la diagnosi. Inoltre distinguono un errore del percorso di rete da un’interruzione del servizio di pagamento o da una modifica DNS.

| Strumento o vista | Domanda principale | Prove tipiche |
| --- | --- | --- |
| IP flow verify | Una regola NSG ha consentito o negato questo flusso? | Decisione e regola corrispondente |
| Next hop | Dove instrada Azure questa destinazione? | Tipo e indirizzo dell’hop successivo selezionato |
| Connection troubleshoot | Questa origine può raggiungere ora la destinazione specificata? | Valutazione della connettività e indizi sul problema |
| Connection Monitor | La connettività rimane integra nel tempo? | Raggiungibilità, latenza, perdita di pacchetti e vista del percorso |
| Network insights | Quale contesto delle risorse e della topologia aiuta a spiegare il problema? | Vista delle risorse, topologia e punti di accesso alla diagnostica |
| Packet capture | Quali pacchetti sono presenti sull’interfaccia selezionata? | Acquisizione a livello di protocollo per un’analisi circoscritta |

:::predict La VM della cassa segnala errori TCP 443 intermittenti, IP flow verify consente la tupla in uscita specificata e Next hop seleziona l’appliance virtuale prevista. Quali prove dovrebbe raccogliere il team per distinguere un problema temporaneo del percorso da un’interruzione dell’applicazione?
Eseguire Connection Monitor da VM rappresentative della cassa verso l’endpoint di pagamento per un intervallo di osservazione utile, quindi correlare i risultati di raggiungibilità, latenza e perdita di pacchetti con i log dell’appliance e i timestamp dell’applicazione. La decisione NSG consentita e la route prevista restringono le possibilità, ma non dimostrano che l’appliance abbia inoltrato il flusso né che il listener di pagamento abbia risposto. Anche un singolo esito positivo di Connection troubleshoot non esclude una perdita intermittente. Mantenere coerenti endpoint e protocollo, annotare se si usa un nome host o un indirizzo e confrontare lo stesso intervallo nei log di monitoraggio e del servizio. Se il percorso è stabile ma continuano gli errori applicativi, il proprietario dell’applicazione può verificare il listener o lo stato delle dipendenze. Se il degrado coincide con eventi dell’appliance, il team di rete ha un problema mirato del percorso da approfondire.
:::

:::warning Errori comuni
- Usare IP flow verify per dimostrare l’integrità dell’applicazione end-to-end. Riporta una decisione di una regola di sicurezza, non lo stato del listener.
- Eseguire Next hop quando il problema è un deny NSG. Mostra l’instradamento, non la valutazione delle regole.
- Usare un singolo test di Connection troubleshoot per un problema intermittente. Configura il monitoraggio continuo per osservare ripetutamente la connessione.
- Considerare una visualizzazione della topologia come prova della route selezionata. Conferma le route effettive sull’interfaccia di origine.
- Confondere i flow log con il packet capture. I record dei flussi sono metadati e non mostrano i payload applicativi.
- Confrontare dati di monitoraggio relativi a intervalli temporali o destinazioni diversi. Allinea endpoint, protocollo e timestamp prima di correlare i dati.
:::

:::exam-lens Argomenti d’esame
- Associa IP flow verify alle domande su regole NSG che consentono o negano il traffico.
- Associa Next hop alle domande sulla selezione della route.
- Distingui i test puntuali di troubleshoot dai test continui di Connection Monitor.
- Usa network insights per il contesto della topologia e delle risorse, poi verifica direttamente route e criteri.
- Scegli packet capture quando servono prove a livello di protocollo e limita l’ambito dell’acquisizione.
:::

## Riepilogo

- Gli strumenti di Network Watcher esaminano domande specifiche sulla connettività e sull’instradamento.
- Connection Monitor è progettato per il monitoraggio continuo degli endpoint.
- Network insights fornisce agli operatori il contesto delle risorse e della topologia.
- Metriche, flow log, diagnostiche e packet capture rappresentano prove diverse.
- Un’indagine riproducibile registra endpoint, protocollo, orario, route e risultati di sicurezza.
