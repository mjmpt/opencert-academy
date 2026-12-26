---
id: az700-l-core-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: it
title: Progettare Azure DNS Private Resolver per la risoluzione dei nomi ibrida
summary: Usare endpoint in ingresso e in uscita, ruleset di inoltro e collegamenti alle reti virtuali per risolvere namespace di Azure e locali
  attraverso una rete ibrida.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
  title: Azure DNS Private Resolver overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure DNS Private Resolver is a fully managed, highly available service
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
  title: Create an Azure DNS Private Resolver (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - walks you through the steps to create an Azure DNS Private Resolver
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
Un produttore connette il proprio hub Azure a due datacenter tramite ExpressRoute. Il team applicativo Azure usa zone DNS private, mentre i datacenter ospitano zone di produzione e directory. Gli amministratori gestiscono VM di inoltro DNS in ogni area e una patch del server ha causato errori intermittenti di risoluzione. Il team di rete vuole un inoltro DNS gestito con percorsi chiari in entrambe le direzioni.
:::

## Informazioni da conoscere

### Le due direzioni del DNS ibrido

La risoluzione dei nomi ibrida prevede due direzioni di query distinte. I client Azure possono dover risolvere nomi ospitati in locale. I client locali possono dover risolvere nomi ospitati nelle zone DNS private di Azure. Un singolo endpoint non risolve automaticamente entrambe le direzioni. Azure DNS Private Resolver fornisce endpoint e ruleset gestiti, così le query DNS possono attraversare il confine tra Azure e la rete locale senza distribuire VM di inoltro DNS.

Un endpoint in ingresso fornisce ai client DNS esterni alla sua rete virtuale un indirizzo raggiungibile a cui inviare query per la risoluzione DNS di Azure. I resolver locali possono inoltrare a questo endpoint le query relative a namespace privati Azure selezionati. L'endpoint risiede in una subnet delegata per il servizio resolver e riceve un indirizzo IP da tale subnet. I client necessitano comunque di connettività di rete e regole firewall che consentano il traffico DNS verso l'endpoint.

Un endpoint in uscita fornisce l'origine delle query inviate da Azure a server DNS esterni in base alle regole di inoltro. Un ruleset di inoltro DNS contiene regole specifiche per dominio e gli indirizzi IP dei server DNS di destinazione. Il ruleset è associato alle reti virtuali, affinché i relativi carichi di lavoro possano usare il comportamento di inoltro. Questo è il percorso per i client Azure che devono risolvere zone aziendali ospitate dal DNS locale.

### Rete virtuale del resolver e posizionamento degli endpoint

Il resolver è associato a una rete virtuale e i suoi endpoint vengono distribuiti in subnet delegate. Pianificare subnet dedicate per gli endpoint in ingresso e in uscita secondo i requisiti di distribuzione correnti. Non riutilizzare una subnet che ospita carichi di lavoro non correlati. Prima della distribuzione, verificare nella documentazione corrente di Azure DNS Private Resolver la delega richiesta, la disponibilità degli indirizzi e i vincoli delle subnet.

La rete virtuale del resolver deve disporre di un percorso di rete verso i server DNS di destinazione e verso le reti client che usano i suoi endpoint. Può trattarsi di peering di reti virtuali, VPN, ExpressRoute o di un'architettura hub supportata. Un ruleset può specificare le destinazioni DNS, ma non crea route né autorizzazioni firewall. Verificare la raggiungibilità degli indirizzi e la gestione del DNS tramite UDP e TCP lungo il percorso effettivo.

L'indirizzo dell'endpoint in ingresso del resolver va trattato come destinazione DNS gestita per i client. Evitare di inserirlo manualmente nella configurazione di numerose singole VM quando un resolver locale centralizzato può inoltrare le zone pertinenti. L'inoltro centralizzato semplifica la configurazione dei client e rende più facile verificare il percorso delle query.

### Regole e collegamenti dei ruleset

Una regola di inoltro mappa un suffisso di dominio a uno o più indirizzi IP di server DNS. Per esempio, una regola per `corp.example` può inviare le query relative ai nomi sotto tale suffisso ai server DNS locali dell'organizzazione. La regola fa parte di un ruleset di inoltro associato a un endpoint in uscita. Il ruleset viene poi collegato a una o più reti virtuali in cui deve essere applicato il comportamento di inoltro.

Le regole si basano sui suffissi. La regola corrispondente più specifica dovrebbe rappresentare il percorso previsto per il namespace. Evitare regole sovrapposte che inviano gli stessi nomi a destinazioni diverse, a meno che il comportamento di precedenza sia stato compreso e verificato in modo esplicito. Tenere traccia del dominio, dei resolver di destinazione, del team responsabile e delle reti virtuali collegate. Se i server di destinazione cambiano durante una migrazione del datacenter, questa registrazione rende visibile l'impatto di una modifica al ruleset.

Il collegamento del ruleset ha un ambito specifico. Una rete virtuale non associata al ruleset non lo usa solo perché è in peering con una rete virtuale collegata. Collegare il ruleset a ogni rete virtuale i cui client DNS Azure necessitano del comportamento di inoltro configurato, nel rispetto dei vincoli del servizio. Verificare da una VM in ogni rete virtuale collegata.

### Collegare la risoluzione in ingresso alle zone private

Per consentire ai client locali di risolvere i record privati Azure, i loro server DNS inoltrano il suffisso pertinente all'indirizzo IP dell'endpoint in ingresso del resolver. Il resolver può quindi risolvere i nomi usando Azure DNS, inclusi i record nelle zone DNS private visibili alla sua rete virtuale secondo la progettazione dei collegamenti alle zone. La zona DNS privata deve comunque avere record corretti e collegamenti appropriati alle reti virtuali. L'endpoint in ingresso non crea una zona privata né inserisce i record mancanti.

Per consentire ai client Azure di risolvere i record locali, associare il ruleset di inoltro alla rete virtuale e configurare una regola per il suffisso aziendale che abbia come destinazione server DNS locali raggiungibili. Questi percorsi di query sono complementari. Un modello comune usa un endpoint in ingresso nell'hub per le query dalla rete locale verso Azure e un endpoint in uscita con ruleset per le query da Azure verso la rete locale.

### Resilienza e operazioni

Il DNS è spesso una dipendenza per l'avvio delle applicazioni, l'individuazione dei servizi e l'identità. Distribuire il resolver con la capacità degli endpoint e la connettività resiliente richieste. Se sono presenti più datacenter, indicare server DNS raggiungibili attraverso la topologia di rete prevista. Evitare una dipendenza unica da un indirizzo del resolver raggiungibile solo tramite un circuito o un percorso firewall che potrebbe non essere disponibile.

I controlli operativi dovrebbero distinguere i tipi di errore. Se il client non può raggiungere l'IP dell'endpoint, controllare il routing e i criteri firewall. Se lo raggiunge ma riceve una risposta senza risoluzione, controllare il collegamento alla zona, il record, il suffisso della regola e la destinazione DNS. Se non funziona solo una rete spoke, confrontare l'associazione al ruleset e il percorso di routing con quelli di una rete spoke funzionante. Usare `nslookup` o `dig` da client rappresentativi e controllare l'indirizzo del server mostrato nell'output.

Azure DNS Private Resolver è un servizio gestito, ma le sue dipendenze restano responsabilità del team di rete: subnet degli endpoint, collegamenti alle reti virtuali, propagazione delle route, peering, connettività alle destinazioni DNS e stato dei server di destinazione. Il monitoraggio dovrebbe includere sia gli esiti delle query sia lo stato del percorso di rete sottostante.

### Confrontare gli approcci di inoltro

| Modello | Direzione della query | Punto di configurazione | Uso tipico |
| --- | --- | --- | --- |
| Endpoint in ingresso | Dalla rete locale a DNS Azure | Il forwarder condizionale locale usa l'IP in ingresso come destinazione | Risolvere zone private Azure da client di filiali o datacenter |
| Endpoint in uscita e ruleset | Da Azure al DNS locale | La regola di dominio del ruleset usa i server DNS aziendali come destinazione; i collegamenti alle reti virtuali associano il ruleset | Risolvere nomi di directory o datacenter dai carichi di lavoro Azure |
| VM di inoltro DNS | Dipende dalla configurazione della VM | Sistema operativo e software DNS | Architettura di resolver personalizzata esistente o funzionalità non coperte dal servizio gestito |

## Funzionamento pratico

Il produttore distribuisce un DNS Private Resolver nella rete virtuale hub. Riserva una subnet delegata per l'ingresso e una subnet delegata separata per l'uscita, dopo aver verificato i requisiti minimi correnti. L'hub dispone già di route ExpressRoute verso due server DNS nei datacenter. I criteri di sicurezza di rete consentono il DNS dall'endpoint in uscita a tali server di destinazione e dai datacenter all'endpoint in ingresso.

Il team crea un endpoint in uscita e poi un ruleset di inoltro associato a tale endpoint. Aggiunge una regola per `corp.example` con entrambi gli indirizzi dei server DNS dei datacenter come destinazioni. Il ruleset viene collegato alla rete virtuale spoke delle applicazioni. Il collegamento alla rete virtuale è essenziale: il solo peering non applica le regole di inoltro DNS ai client DNS Azure della rete spoke.

Un flusso di lavoro rappresentativo con Azure CLI usa comandi specifici per risorsa. I parametri esatti possono variare con l'evoluzione dell'interfaccia CLI, quindi gli operatori consultano prima `az dns-resolver --help` per la versione installata e usano i comandi di creazione documentati. Una forma semplificata per creare un ruleset è:

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

Il team crea poi una regola di inoltro per il suffisso aziendale, associa il ruleset alla rete virtuale spoke e controlla gli stati di provisioning di ogni risorsa. Poiché questo servizio comprende diverse risorse collegate, il solo completamento della distribuzione del resolver non dimostra che l'intero percorso delle query funzioni.

Per il percorso inverso, l'amministratore DNS locale configura un forwarder condizionale per il suffisso della zona DNS privata Azure, con l'IP dell'endpoint in ingresso come destinazione. La zona DNS privata Azure viene collegata alla rete virtuale del resolver secondo la progettazione del resolver. L'amministratore verifica un record privato da un client locale. Separatamente, l'ingegnere applicativo Azure verifica un record aziendale da una VM nella rete spoke collegata. Entrambi i test controllano l'indirizzo restituito e il server che ha risposto.

Durante una finestra di modifica controllata, il team confronta i risultati di una query valida nota e di un nome volutamente inesistente. La risposta negativa prevista aiuta a distinguere un errore di inoltro da un record mancante. Registra la latenza, il server di destinazione e la rete virtuale. Quando il server DNS secondario del datacenter non è disponibile per un test pianificato, il team verifica che il resolver possa usare l'altra destinazione raggiungibile e che le ricerche dei nomi delle applicazioni continuino a funzionare.

:::predict Le VM regionali di inoltro DNS causano errori di risoluzione intermittenti, mentre workload Azure e due datacenter necessitano di nomi privati in entrambe le direzioni. Quale design gestito dovrebbe convalidare il team di rete?

Convalidare Azure DNS Private Resolver nell'hub con subnet inbound e outbound delegate separate, un endpoint outbound e un ruleset di inoltro per `corp.example` indirizzato a entrambi i server DNS dei datacenter. Collegare il ruleset allo spoke applicativo e confermare che route e regole di sicurezza DNS consentano i flussi previsti. Il peering da solo non applica allo spoke il ruleset di inoltro.
:::

:::warning Errori comuni
- Usare un endpoint in ingresso per l'inoltro da Azure alla rete locale. I client Azure richiedono un endpoint in uscita e un ruleset di inoltro.
- Creare una regola in uscita senza collegare il relativo ruleset alla rete virtuale client. Il peering non equivale all'associazione di un ruleset.
- Inoltrare un suffisso aziendale a un endpoint in ingresso Azure quando i record autorevoli esistono solo in locale. Scegliere server di destinazione che ospitano la zona.
- Presumere che l'endpoint in ingresso crei o esponga tutti i record DNS privati. I collegamenti alle zone e i record devono comunque essere corretti.
- Dimenticare le route o le regole firewall verso i server DNS di destinazione. La configurazione del resolver non fornisce connettività di rete.
- Verificare solo dall'hub. Convalidare la risoluzione da ogni rete virtuale e popolazione di client che usa il ruleset.
:::

:::exam-lens Argomenti d'esame
- Scegliere endpoint in ingresso o in uscita in base alla direzione della query.
- Seguire le relazioni tra endpoint, ruleset di inoltro, regola, associazione alla rete virtuale e destinazione DNS.
- Distinguere l'associazione del ruleset dal peering delle reti virtuali e dal collegamento alle zone private.
- Diagnosticare errori di risoluzione rispetto a errori di raggiungibilità esaminando client, endpoint, route, ruleset e server di destinazione.
- Progettare i percorsi di query sia da Azure alla rete locale sia dalla rete locale ad Azure quando i requisiti richiedono una risoluzione bidirezionale.
:::

## Riepilogo

- Il DNS ibrido richiede di pianificare separatamente ogni direzione delle query.
- Gli endpoint in ingresso ricevono query da client esterni per la risoluzione DNS di Azure.
- Gli endpoint in uscita e le regole di inoltro inviano query Azure selezionate a server DNS esterni.
- Un ruleset di inoltro deve essere associato a ogni rete virtuale che necessita del relativo comportamento.
- I collegamenti alle zone DNS private e i relativi record sono comunque necessari per i nomi privati Azure.
- Gli endpoint del resolver dipendono da reti raggiungibili, server DNS di destinazione e traffico DNS consentito.
