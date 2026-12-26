---
id: az700-l-delivery-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: it
title: Usare Traffic Manager e Gateway Load Balancer per percorsi di distribuzione distinti
summary: Scegliere la selezione degli endpoint DNS per le applicazioni globali e il concatenamento trasparente degli appliance per l’ispezione
  inline, quindi pianificare il comportamento di integrità e failover.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/traffic-manager/traffic-manager-routing-methods
  title: Traffic Manager routing methods (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Each Traffic Manager profile applies one routing method
  - determines which endpoint to return in the DNS response
  - Priority routing when you want to use
  - Weighted traffic-routing method allows you to distribute traffic evenly
- url: https://learn.microsoft.com/en-us/azure/load-balancer/gateway-overview
  title: Gateway Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - designed for high performance and high availability scenarios
  - high availability scenarios with third-party Network Virtual Appliances
  - provides the bump-in-the-wire technology you need to
  - maintains flow stickiness to a specific instance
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
Un’azienda multimediale gestisce due piattaforme web regionali e desidera una migrazione controllata dal proprio datacenter ad Azure. Separatamente, il team di sicurezza deve ispezionare il traffico verso un’applicazione pubblica tramite un appliance firewall di un fornitore, senza modificare le route dell’applicazione. Queste richieste sembrano riguardare il bilanciamento del carico, ma richiedono due meccanismi distinti: la selezione delle risposte DNS e il concatenamento trasparente degli appliance di rete.
:::

## Informazioni da conoscere

### Traffic Manager restituisce risposte DNS

Azure Traffic Manager è un servizio di distribuzione del traffico basato su DNS. Un client risolve il nome di un profilo e la risposta DNS identifica un endpoint. Traffic Manager non si trova nel percorso dei pacchetti e non agisce da proxy per la successiva sessione HTTP o TCP. Una volta ottenuto l’indirizzo dell’endpoint, il client si connette direttamente al servizio. Questa distinzione è importante per gli endpoint privati, TLS, la memorizzazione nella cache e le aspettative di failover. Una decisione DNS può influenzare una nuova connessione, ma non può trasferire una sessione TCP già stabilita a un’altra area.

Un profilo usa un solo metodo di routing alla volta. Il metodo Priority restituisce l’endpoint integro con la priorità più alta ed è adatto al failover attivo-passivo. La selezione Weighted restituisce gli endpoint in base ai pesi configurati e supporta il rilascio graduale o lo spostamento del traffico. Performance sceglie un endpoint in base alla posizione della query DNS e alle aree di Azure configurate. Geographic associa le posizioni delle query agli endpoint per esigenze di localizzazione o residenza dei dati. Multivalue restituisce più endpoint IP integri, mentre Subnet associa gli intervalli di indirizzi IP di origine agli endpoint selezionati. I profili annidati possono combinare metodi quando un singolo metodo non è sufficiente.

La memorizzazione DNS nella cache influisce sulla distribuzione osservata. I resolver ricorsivi e i dispositivi client memorizzano nella cache le risposte secondo il comportamento del DNS TTL. Un profilo Weighted non significa che ogni richiesta HTTP venga campionata in modo indipendente. Una popolazione ridotta che usa un solo resolver ricorsivo può quindi osservare una distribuzione diversa dai pesi configurati. Pianificare le misurazioni considerando le risposte DNS e il comportamento effettivo dei client, ed evitare di promettere una percentuale precisa di richieste quando le cache e le connessioni di lunga durata influenzano i risultati.

Il monitoraggio degli endpoint verifica un protocollo e una porta configurati e, per HTTP o HTTPS, un percorso. Un endpoint degradato viene escluso dalle risposte e viene restituita un’alternativa disponibile in base al metodo del profilo. Il monitoraggio HTTPS verifica che sia presente un certificato, ma non convalida la relativa catena di attendibilità o il nome host. Il successo di un probe di integrità non dimostra che l’intero flusso di lavoro dell’utente funzioni. Scegliere un endpoint leggero che rappresenti la disponibilità del servizio e verificare che le regole del firewall consentano il traffico proveniente dalla sorgente di monitoraggio.

### Gateway Load Balancer concatena gli appliance

Gateway Load Balancer integra appliance virtuali di rete (NVA) di terze parti supportati nel percorso del traffico. I ruoli tipici includono l’ispezione firewall, la prevenzione delle intrusioni, l’analisi dei pacchetti o il mirroring del traffico. La risorsa consumer fa riferimento a un frontend di Gateway Load Balancer. Il concatenamento invia il traffico attraverso il livello degli appliance senza richiedere ai team applicativi di aggiungere una route definita dall’utente per Gateway Load Balancer.

Il servizio mantiene la simmetria dei flussi associando ciascun flusso a una specifica istanza dell’appliance. Questo è importante perché molti firewall con stato si aspettano che entrambe le direzioni di una conversazione attraversino la stessa istanza. Gateway Load Balancer usa l’incapsulamento VXLAN tra il servizio e il pool di appliance. L’NVA deve essere progettato per le interfacce tunnel e per il comportamento del traffico supportato. Il concatenamento non è semplicemente un’altra regola di bilanciamento del carico del frontend e non ispeziona autonomamente il contenuto dell’applicazione. La funzione di ispezione è fornita dall’NVA selezionato.

Gateway Load Balancer è diverso da Load Balancer regionale o tra aree. Il suo ruolo è inserire gli NVA nel servizio. È diverso anche da Application Gateway, che è un proxy inverso consapevole di HTTP e può instradare in base all’host o al percorso. Non selezionare Gateway Load Balancer per distribuire un carico di lavoro web tra aree e non selezionare Traffic Manager per obbligare ogni pacchetto ad attraversare un appliance inline trasparente.

### Confrontare i servizi

| Esigenza | Servizio | Punto decisionale |
| --- | --- | --- |
| Selezionare un endpoint regionale per un client DNS | Traffic Manager | Metodo di routing e integrità dell’endpoint |
| Distribuire flussi TCP o UDP tra backend regionali | Load Balancer | Frontend, regola, pool e probe |
| Inserire inline un NVA di terze parti supportato | Gateway Load Balancer | Concatenamento del consumer e supporto del tunnel dell’appliance |
| Instradare HTTPS in base al nome host o al percorso URL | Application Gateway | Listener e regola di routing delle richieste |
| Spostare nuovi utenti durante un’interruzione regionale | Traffic Manager o cross-region LB | Selezione DNS o frontend globale Layer 4 |

## Funzionamento pratico

L’azienda dispone degli endpoint web pubblici `east.contoso.example` e `west.contoso.example`. Durante la migrazione, desidera che il 10 percento delle risposte DNS indirizzi gli utenti all’endpoint Azure e che il resto li indirizzi al datacenter esistente. L’operatore crea un profilo Weighted con entrambi gli endpoint abilitati e verificati, assegna pesi che rappresentano la preferenza di risposta desiderata e configura i controlli di integrità su un percorso stabile di disponibilità. Il team confronta quindi le risposte DNS effettive provenienti da più resolver ricorsivi prima di aumentare la quota di Azure.

Per la manutenzione pianificata, il team può invece usare un profilo Priority. All’endpoint di produzione viene assegnata la priorità più alta e al backup quella successiva. Il monitoraggio degli endpoint viene abilitato affinché un endpoint primario degradato non venga restituito per le nuove query DNS. Il piano di modifica tiene conto delle risposte memorizzate nella cache: gli utenti potrebbero continuare a connettersi a un endpoint restituito in precedenza finché il resolver non aggiorna il record. Ridurre un TTL può agevolare le transizioni future, ma le modifiche devono essere effettuate abbastanza in anticipo da consentire la scadenza dei valori già memorizzati nella cache.

Il team della piattaforma di sicurezza distribuisce un set di scalabilità NVA e un Gateway Load Balancer. Il frontend dell’applicazione pubblica viene configurato per concatenarsi al frontend di Gateway Load Balancer. Il team degli appliance verifica che le istanze gestiscano il traffico incapsulato richiesto, conservino le informazioni di origine previste e facciano transitare entrambe le direzioni attraverso la stessa istanza dell’appliance. Un test controllato invia un flusso noto, conferma l’ispezione nella telemetria dell’appliance e verifica che la risposta dell’applicazione ritorni attraverso il percorso simmetrico.

Il passaggio operativo specifica chi è responsabile di ciascun segnale di integrità. Il proprietario dell’applicazione gestisce l’endpoint di disponibilità. Il team di rete controlla la configurazione del profilo DNS e il monitoraggio degli endpoint. Il team di sicurezza gestisce la capacità degli appliance, gli aggiornamenti delle firme e le decisioni relative ai criteri fail-open o fail-closed nel prodotto del fornitore. Questi confini impediscono di scambiare un controllo di integrità DNS per una prova che un firewall inline sia integro.

:::predict Un profilo Traffic Manager ponderato è configurato per inviare una piccola quota di risposte DNS a un nuovo endpoint Azure, ma un ufficio di test continua a raggiungere il vecchio data center. L’endpoint è integro. Che cosa deve verificare l’operatore prima di cambiare i pesi?
Controllare le risposte DNS restituite da più resolver ricorsivi, oltre al TTL e allo stato della cache osservati dai client dell’ufficio. Traffic Manager restituisce informazioni sugli endpoint tramite DNS; non inoltra ogni richiesta né ridistribuisce sessioni esistenti. Un resolver che serve molti client può conservare una risposta precedente, quindi endpoint integro e pesi configurati non garantiscono che ogni richiesta o ufficio riceva subito la quota prevista. Confermare che il metodo del profilo, lo stato dell’endpoint e la configurazione del monitoraggio siano corretti, poi confrontare risposte DNS aggiornate con connessioni client effettive. Per una manutenzione regionale, considerare risposte memorizzate nella cache e connessioni esistenti nella finestra di modifica. Cambiare i pesi solo dopo aver capito se la discrepanza dipende dalla cache DNS, dalla posizione del resolver o dalla selezione dell’endpoint.
:::
```oca-lab
{
  "id": "az700-delivery1b-dns-routing-v1",
  "type": "branch",
  "title": "Verificare la selezione del traffico DNS",
  "start": "answers",
  "nodes": {
    "answers": {
      "prompt": "Un profilo Traffic Manager ponderato è integro, ma diversi client dell’ufficio raggiungono ancora il vecchio endpoint. Che cosa deve confrontare per prima cosa l’operatore?",
      "choices": [
        {
          "label": "Confrontare le risposte DNS e il comportamento TTL dei resolver dell’ufficio.",
          "verdict": "best",
          "outcome": "Il team può individuare risposte memorizzate nella cache o distribuite in modo non uniforme dai resolver.",
          "explain": "Traffic Manager restituisce risposte DNS e la cache del resolver influenza la distribuzione osservata.",
          "next": "failover"
        },
        {
          "label": "Modificare la regola backend del Load Balancer per forzare ogni richiesta verso Azure.",
          "verdict": "avoid",
          "outcome": "Viene modificata un’impostazione del percorso dei pacchetti senza risolvere la selezione DNS.",
          "explain": "Traffic Manager non inoltra la connessione successiva."
        }
      ]
    },
    "failover": {
      "prompt": "L’endpoint primario ora risulta degradato. Che cosa deve spiegare agli utenti il responsabile della modifica sui tempi di failover?",
      "choices": [
        {
          "label": "Le nuove risposte DNS possono preferire l’alternativa integra, mentre le risposte memorizzate e le sessioni esistenti possono persistere.",
          "verdict": "best",
          "outcome": "Il piano di manutenzione tiene conto delle cache dei resolver e delle connessioni attive.",
          "explain": "La selezione DNS influisce sulle risoluzioni e connessioni successive, non su una sessione già stabilita."
        },
        {
          "label": "Tutte le sessioni TCP attive passano immediatamente alla risorsa di backup.",
          "verdict": "avoid",
          "outcome": "Il piano promette una migrazione dei pacchetti che DNS non esegue.",
          "explain": "Traffic Manager non è nel percorso dei pacchetti."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- Trattare Traffic Manager come un proxy inverso. Restituisce risposte DNS; i client si connettono direttamente agli endpoint.
- Aspettarsi che il routing Weighted controlli ogni richiesta. La memorizzazione DNS nella cache e le sessioni persistenti influenzano le quote osservate.
- Usare il monitoraggio HTTPS come convalida del certificato. Microsoft documenta che il probe verifica la presenza del certificato, non la sua validità.
- Presumere che il failover DNS trasferisca le connessioni attive. Influisce sulla selezione degli endpoint per le query DNS e le connessioni successive.
- Selezionare Gateway Load Balancer per la distribuzione regionale generica anziché per l’inserimento trasparente di NVA.
- Instradare una direzione aggirando un appliance con stato. Prima del concatenamento in produzione, convalidare la gestione simmetrica dei flussi e l’integrità dell’appliance.
:::

:::exam-lens Aspetti dell’esame
- Distinguere la selezione degli endpoint basata su DNS dal proxying dei pacchetti e dalla distribuzione Layer 4.
- Associare il routing Priority, Weighted, Performance, Geographic, Multivalue e Subnet ai requisiti.
- Considerare il monitoraggio degli endpoint e la memorizzazione DNS nella cache quando si descrive il failover.
- Identificare Gateway Load Balancer come servizio di inserimento trasparente per NVA di terze parti.
- Riconoscere le considerazioni sulla simmetria degli appliance e sui tunnel VXLAN in una progettazione Gateway Load Balancer.
:::

## Riepilogo

- Traffic Manager sceglie quale endpoint compare nelle risposte DNS.
- Un profilo ha un solo metodo di routing, con la possibilità di usare profili annidati per comporre il comportamento.
- Il monitoraggio dell’integrità e la memorizzazione DNS nella cache determinano i tempi di failover e la distribuzione osservata.
- Gateway Load Balancer concatena gli appliance supportati nel percorso del traffico.
- L’ispezione con stato richiede flussi simmetrici e una configurazione del tunnel compatibile con gli appliance.
- Scegliere il servizio in base al punto in cui avviene la decisione: DNS, Layer 4, HTTP o percorso inline dell’appliance.
