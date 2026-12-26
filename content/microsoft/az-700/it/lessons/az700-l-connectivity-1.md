---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: it
title: Progettare gateway VPN da sito a sito di Azure
summary: Selezionare un modello VPN da sito a sito, la configurazione del gateway e il progetto di disponibilità, quindi risolvere i problemi
  relativi alle route e al percorso del tunnel.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
Un distributore regionale di ricambi sta trasferendo in Azure i sistemi di inventario e spedizione. Il datacenter dispone di due circuiti Internet e di una coppia di firewall perimetrali, mentre l'applicazione Azure deve restare raggiungibile durante la manutenzione programmata di uno dei due dispositivi perimetrali. Una revisione del progetto rileva che la connessione proposta con un singolo gateway VPN lascerebbe un punto singolo di errore nascosto. È necessario scegliere la configurazione del gateway, selezionare uno SKU adeguato e creare una connessione da sito a sito (S2S) sul lato Azure senza confondere la ridondanza del gateway con la disponibilità completa dell'applicazione.
:::

## Informazioni da conoscere

### Ricostruire la connessione prima di scegliere le risorse

Una VPN S2S usa un tunnel IPsec sulla rete Internet pubblica tra un gateway di rete virtuale Azure e un dispositivo VPN perimetrale del cliente. Il gateway Azure viene distribuito in una `GatewaySubnet` dedicata; il dispositivo del cliente è rappresentato in Azure da un gateway di rete locale. Il gateway di rete locale è un oggetto di configurazione. Registra l'indirizzo IP pubblico del dispositivo VPN remoto e i prefissi di indirizzi privati raggiungibili dietro quel dispositivo. Non è un'appliance virtuale e non crea il tunnel da solo.

Il gateway di rete virtuale Azure è l'endpoint VPN gestito. Appartiene a una rete virtuale ed è associato alla subnet gateway di tale rete. Il dispositivo VPN deve avere un endpoint pubblico raggiungibile da Azure e una configurazione IPsec/IKE compatibile. Le due parti devono avere proposte corrispondenti, una chiave condivisa o altro materiale di autenticazione configurato e selettori di traffico coerenti oppure un comportamento coerente di scambio delle route. Un tunnel può risultare connesso mentre il traffico dell'applicazione continua a non funzionare, perché i prefissi annunciati, le route effettive, le regole di sicurezza o il firewall host sono errati.

Considerare il percorso come una sequenza: subnet dell'applicazione, route effettiva, gateway VPN Azure, percorso Internet cifrato, gateway del cliente, route remota e destinazione. Testare ogni confine. In questo modo si evita un errore comune del supporto: modificare ripetutamente le impostazioni crittografiche quando il problema reale è un prefisso sovrapposto o una route di ritorno mancante.

### Distinguere la resilienza delle istanze del gateway dalla resilienza del sito

Lo SKU del gateway VPN determina funzionalità e caratteristiche di scalabilità. Selezionarlo in base alla velocità effettiva richiesta, al numero di tunnel, al supporto delle funzionalità e al progetto di disponibilità indicato nella documentazione Azure attuale. Non selezionarlo solo in base al nome. Le famiglie di SKU e le relative funzionalità cambiano, e alcune funzionalità del gateway richiedono una generazione o un modello di distribuzione specifici. Prima della distribuzione in produzione, verificare la tabella delle funzionalità aggiornata e accertarsi che lo SKU previsto supporti sia il tipo VPN necessario sia la modalità di ridondanza.

Per la disponibilità, distinguere tra modalità active-standby e active-active. In modalità active-standby, Azure gestisce un'istanza primaria e una di standby. Un failover pianificato o imprevisto cambia l'istanza che gestisce il traffico. In modalità active-active, entrambe le istanze del gateway possono stabilire tunnel e il dispositivo del cliente deve stabilire un tunnel verso ciascuna istanza Azure. Se il progetto dichiara disponibilità end-to-end, anche il perimetro del cliente dovrebbe avere dispositivi o interfacce ridondanti. Due istanze Azure collegate a un unico firewall del cliente privo di alimentazione non proteggono l'estremità remota.

La distribuzione del gateway con ridondanza di zona affronta i guasti delle zone di disponibilità, ove supportata. È una dimensione progettuale distinta dalla presenza di due dispositivi perimetrali del cliente. Un progetto resiliente documenta il guasto che deve tollerare: manutenzione di un'istanza, interruzione di una zona Azure, guasto di un dispositivo del cliente o perdita di un circuito Internet. Quindi associa ciascun guasto a un percorso alternativo testato. Evitare di promettere un failover senza interruzioni senza aver verificato la convergenza delle route e il comportamento dei tentativi dell'applicazione.

### Scegliere deliberatamente tra VPN basata su criteri e VPN basata su route

Una VPN basata su route usa l'inoltro IP e le route per determinare quale traffico entra nel tunnel. È il modello generale del gateway VPN Azure e supporta un'ampia gamma di topologie e funzionalità, incluso il routing dinamico e le connessioni multiple quando la configurazione selezionata lo consente. Una VPN basata su criteri usa selettori di traffico, talvolta detti domini di crittografia, per specificare gli intervalli di indirizzi locali e remoti protetti dal tunnel. È adatta ad alcuni dispositivi meno recenti e a casi di interoperabilità vincolati, ma offre un supporto più limitato delle funzionalità.

Se il firewall del partner supporta una VPN basata su route, usare questo modello, a meno che un requisito documentato non imponga diversamente. Se il partner richiede selettori basati su criteri, verificare la configurazione supportata da Azure per questo modello e le relative limitazioni prima di impegnarsi. Non dedurre che la parola “criteri” si riferisca ai criteri di Azure Firewall. Sono concetti distinti: uno descrive la selezione del traffico IPsec, l'altro governa le regole del firewall.

### Prerequisiti di indirizzamento e routing

La rete virtuale Azure, il sito remoto e tutte le reti di transito devono avere spazi di indirizzi non sovrapposti per il routing ordinario. I prefissi di indirizzi del gateway di rete locale descrivono le reti dall'altra parte del tunnel. Un errore nei prefissi può fare sì che Azure invii il traffico nel tunnel mentre il dispositivo remoto invia le risposte altrove. Mantenere una fonte di riferimento verificata per i prefissi remoti e gli endpoint pubblici e aggiornarla tramite gestione delle modifiche quando cambia la rete del sito.

Una connessione basata su route può usare il Border Gateway Protocol (BGP) quando lo supportano sia la configurazione del gateway Azure sia il dispositivo del cliente. BGP scambia le route e può ridurre la manutenzione manuale dei prefissi, ma non corregge una pianificazione degli indirizzi errata e non elimina la necessità di verificare gli annunci, lo stato dei peer e la selezione delle route. Senza BGP, configurare accuratamente i prefissi del gateway di rete locale e mantenerli aggiornati quando cambiano le reti remote.

## Come funziona nella pratica

Il distributore dispone della rete virtuale Azure `vnet-hub` con intervallo di indirizzi `10.80.0.0/16`. Il datacenter usa `10.20.0.0/16` e il firewall perimetrale ha l'indirizzo pubblico `198.51.100.24`. IPAM conferma che non esistono sovrapposizioni con altre reti connesse. Il team di rete ha scelto un progetto basato su route e uno SKU del gateway la cui tabella delle funzionalità aggiornata soddisfa i requisiti di velocità effettiva e modalità active-active. La seguente procedura Azure CLI illustra la sequenza delle risorse sul lato Azure. Sostituire i valori di esempio con i parametri di distribuzione approvati e consultare il riferimento CLI aggiornato prima di usarla durante una finestra di modifica.

Creare prima la subnet gateway dedicata. Per la risorsa gateway è necessaria una subnet con il nome riservato:

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

Creare una risorsa IP pubblico e il gateway di rete virtuale. L'esempio usa VpnGw2AZ, documentato da Microsoft nella procedura guidata CLI aggiornata per i gateway basati su route. Prima della distribuzione, verificare la disponibilità e la capacità nella regione consultando la tabella SKU aggiornata.

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

Creare il gateway di rete locale usando l'endpoint pubblico remoto e i prefissi delle reti raggiungibili dietro di esso. Il prefisso di indirizzi qui indicato corrisponde alla rete del datacenter remoto, non all'indirizzo pubblico del firewall:

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

Creare quindi la connessione e fornire una chiave condivisa protetta tramite il metodo approvato per la gestione dei segreti. Non inserire una chiave di produzione nella cronologia della shell o in un file tracciato dal controllo del codice sorgente. Una distribuzione operativa sicura dovrebbe usare l'archivio segreti dell'organizzazione o una procedura interattiva sicura. La struttura del comando seguente lascia il valore come variabile richiesta al momento dell'esecuzione, invece di incorporare una chiave di esempio:

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

Per la modalità active-active, pianificare i due endpoint pubblici Azure e stabilire un tunnel da ciascun endpoint verso il dispositivo del cliente, seguendo le istruzioni di configurazione Azure del produttore del dispositivo. Configurare entrambe le parti con parametri IPsec/IKE corrispondenti. Convalidare lo stato del tunnel e il traffico in entrambe le direzioni. Da una macchina virtuale Azure, controllare la route effettiva verso una destinazione nel datacenter, quindi testare la porta dell'applicazione. Sul dispositivo del cliente, controllare la route corrispondente, i contatori dei criteri di sicurezza e il percorso di ritorno. Registrare quale tunnel ha trasportato ciascun test.

### Confrontare le scelte di distribuzione

| Scelta | Quando è appropriata | Verifica operativa |
| --- | --- | --- |
| VPN basata su route | Il dispositivo supporta un progetto IPsec instradato moderno oppure serve il routing dinamico | Confermare SKU, supporto BGP e annunci delle route |
| VPN basata su criteri | Un requisito di interoperabilità dipende da selettori di traffico specifici | Verificare le limitazioni Azure e la corrispondenza esatta dei selettori |
| Active-standby | È accettabile una configurazione più semplice del cliente e il failover viene testato | Confermare il comportamento di standby e la tolleranza ai nuovi tentativi dell'applicazione |
| Active-active | Entrambe le istanze Azure devono trasportare tunnel contemporaneamente | Configurare entrambi gli endpoint Azure e i percorsi ridondanti del cliente |
| Prefissi statici | Gli intervalli remoti cambiano raramente e sono gestiti tramite controllo delle modifiche | Aggiornare i prefissi del gateway di rete locale dopo ogni modifica approvata |
| BGP | Lo scambio di route è supportato e riduce la manutenzione manuale delle route | Verificare lo stato dei peer, le route annunciate e i percorsi selezionati |

:::predict La progettazione S2S proposta dal distributore usa una sola connessione al gateway VPN ed è prevista la manutenzione di uno dei firewall perimetrali; quale progettazione del gateway e della connessione va convalidata?
Usare un gateway VPN active-active ridondante tra zone, rappresentando entrambi i firewall locali con connessioni supportate, quindi verificare le route e il failover su ciascun percorso. La resilienza delle istanze del gateway non dimostra da sola la disponibilità dell'applicazione; testare l'intero servizio durante una finestra controllata di manutenzione del firewall perimetrale.
:::

:::warning Insidie comuni
- **Trattare un gateway di rete locale come se fosse il dispositivo remoto.** Contiene metadati Azure sull'endpoint remoto e sui prefissi. Il dispositivo VPN fisico o virtuale deve comunque avere una propria configurazione.
- **Scegliere uno SKU del gateway da un diagramma non aggiornato.** Ricontrollare la matrice aggiornata di regioni e funzionalità. Convalidare insieme i requisiti di velocità effettiva, numero di tunnel, BGP e ridondanza.
- **Definire altamente disponibile un singolo tunnel.** Identificare i domini di errore sia sul lato Azure sia sul lato del cliente. Testare il percorso alternativo durante una finestra controllata.
- **Usare selettori basati su criteri quando servono funzionalità basate su route.** Confermare il requisito del partner e le limitazioni Azure prima di scegliere la modalità.
- **Lasciare prefissi remoti obsoleti nel gateway di rete locale.** L'attivazione del tunnel non garantisce un routing corretto. Confrontare le tabelle di routing Azure e remote dopo ogni modifica della rete.
- **Modificare le impostazioni IKE prima di verificare la raggiungibilità.** Verificare la raggiungibilità dell'endpoint pubblico, la gestione di UDP/IPsec, la sovrapposizione degli indirizzi e le route prima di modificare le proposte.
:::

:::exam-lens Contenuti d'esame
- Associare il gateway di rete virtuale al lato Azure e il gateway di rete locale alla descrizione dell'endpoint remoto.
- Confrontare i selettori basati su criteri con l'inoltro basato su route e riconoscerne i compromessi in termini di funzionalità.
- Selezionare uno SKU del gateway VPN attualmente supportato solo dopo aver verificato la corrispondenza con le funzionalità e la capacità necessarie.
- Distinguere tra modalità active-active, active-standby e ridondanza di zona, incluso il requisito relativo al perimetro del cliente.
- Risolvere i problemi del tunnel, dello scambio di route, della route effettiva, dei criteri di sicurezza e del percorso di ritorno con verifiche separate.
- Includere Azure Extended Network nell'ambito degli obiettivi S2S e sapere quando si applica uno scenario di estensione documentato.
:::

## Riepilogo

- Una VPN S2S Azure connette un gateway di rete virtuale gestito a un dispositivo VPN del cliente tramite IPsec.
- Il gateway di rete locale registra l'indirizzo pubblico remoto e i prefissi privati raggiungibili.
- SKU del gateway, modalità del tunnel, metodo di routing e progetto di disponibilità devono essere scelti insieme.
- La VPN basata su route è il modello generale; quella basata su criteri risponde a esigenze di interoperabilità più circoscritte.
- La modalità active-active richiede tunnel corrispondenti verso entrambe le istanze Azure e un perimetro del cliente compatibile.
- Un tunnel connesso può comunque non trasportare traffico dell'applicazione se le route, i prefissi o i percorsi di ritorno sono errati.
