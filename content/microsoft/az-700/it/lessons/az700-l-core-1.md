---
id: az700-l-core-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: it
title: Pianificare gli spazi di indirizzi di rete e i layout delle subnet di Azure
summary: Scegliere intervalli di indirizzi non sovrapposti, dimensionare le subnet tenendo conto delle riserve di Azure e delle esigenze dei servizi
  e pianificare le risorse IP pubbliche in base alla connettività e alla resilienza.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-faq
  title: Virtual Network FAQ (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A virtual network is a representation of your own network in the
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-addresses
  title: Public IP addresses (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Public IP addresses allow Internet resources to communicate inbound to Azure resources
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
Un'azienda regionale di distribuzione sta trasferendo in Azure la propria applicazione per i magazzini. L'intervallo proposto, 10.40.0.0/16, si sovrappone alla rete di un partner che si collegherà tramite VPN, e la bozza del piano delle subnet non lascia spazio per distribuire endpoint privati. Ti viene chiesto di rivedere il piano degli indirizzi prima della distribuzione della landing zone.
:::

## Cosa devi sapere

### Parti dalla titolarità degli indirizzi e dalla connettività

Una rete virtuale di Azure (VNet) è un confine di indirizzi privato per risorse come le macchine virtuali. Il relativo spazio di indirizzi è costituito da uno o più prefissi CIDR. Le subnet suddividono tale spazio in prefissi più piccoli e costituiscono il confine di collocamento per i carichi di lavoro e determinati servizi di rete Azure. Una VNet non rende instradabili le reti con indirizzi sovrapposti. Se una VNet deve comunicare con un'altra VNet, una rete di un sito o un partner, i prefissi devono essere pianificati in modo che la selezione delle route non sia ambigua.

Fai l'inventario di tutte le reti che potrebbero connettersi ora o in futuro: VNet hub e spoke, intervalli on-premises, reti di filiali, intervalli dei partner, ambienti con peering e pool di indirizzi usati da container o appliance. Registra le allocazioni attuali e gli intervalli riservati per il futuro. Una sovrapposizione può impedire il funzionamento del peering o dell'instradamento VPN anche se ogni lato è configurato correttamente per il resto. In alcuni casi la traduzione degli indirizzi di rete può gestire una sovrapposizione inevitabile, ma aggiunge complessità operativa. Non dovrebbe essere il sostituto predefinito di un piano di allocazione pulito.

Usa un intervallo privato sufficientemente ampio per la crescita prevista, ma non allocare un prefisso enorme senza comprenderne l'impatto sulle tabelle di route e sulla governance. Azure consente di aggiungere intervalli di indirizzi a una VNet esistente, nel rispetto dei vincoli dei servizi, ma ridimensionare una subnet non è un'operazione da eseguire con leggerezza mentre contiene risorse. Progetta la prima allocazione tenendo conto del successivo posizionamento dei servizi.

### Calcola gli indirizzi utilizzabili, non solo la dimensione del prefisso

Un prefisso CIDR descrive il blocco totale di indirizzi. Per IPv4, un /24 contiene 256 indirizzi e un /27 ne contiene 32. Azure riserva cinque indirizzi in ogni subnet. I primi quattro e l'ultimo non sono disponibili per l'assegnazione alle risorse. Un /27 ha quindi 27 indirizzi assegnabili, non 32. Questo è importante per le subnet piccole usate da appliance, jump host o servizi di integrazione.

Pianifica in base al numero di interfacce di rete o istanze di servizio, non solo al numero di macchine virtuali visibili il primo giorno. Una macchina virtuale può avere più NIC e configurazioni IP private. I servizi della piattaforma possono consumare indirizzi man mano che aumentano di scala o vengono aggiornati. Alcune subnet delegate e alcuni servizi di rete gestiti richiedono prefissi minimi. Verifica i requisiti attuali specifici del servizio prima di fissare i confini delle subnet.

Un progetto comune separa le subnet in base alla funzione e ai criteri: carichi di lavoro delle applicazioni, servizi dati, gestione, firewall o appliance virtuale di rete e endpoint privati. In questo modo è chiaro dove applicare i gruppi di sicurezza di rete e le tabelle di route. Evita di creare una subnet per ogni singola macchina virtuale. Una segmentazione eccessivamente fine rende più difficili la gestione degli indirizzi e la revisione dei criteri, senza migliorare automaticamente la sicurezza.

### Mantieni le subnet all'interno della VNet ed evita sovrapposizioni

Ogni prefisso di subnet deve rientrare in un intervallo di indirizzi assegnato alla relativa VNet. Le subnet della stessa VNet non possono sovrapporsi. Quando si crea un peering tra VNet, gli spazi di indirizzi di entrambe non devono sovrapporsi. Una VNet può avere più prefissi di indirizzi, utili per la crescita o la migrazione, ma tali prefissi devono comunque essere univoci rispetto alle reti connesse.

Una topologia hub e spoke in genere riserva un intervallo più ampio per l'hub e assegna intervalli distinti agli spoke. Per esempio, un hub potrebbe usare 10.60.0.0/20, mentre gli spoke dei carichi di lavoro usano intervalli /20 separati, come 10.60.16.0/20 e 10.60.32.0/20. All'interno di ogni VNet, ricava le subnet su confini che lascino spazio alla crescita dei servizi. Non copiare questo esempio come standard universale. Gli intervalli effettivi devono essere verificati rispetto alla fonte autorevole IPAM dell'organizzazione.

### Scegli con attenzione le risorse IP pubbliche

Una risorsa IP pubblica fornisce un indirizzo instradabile su Internet che può essere associato alle risorse Azure supportate. È separata dall'indirizzo privato assegnato all'interno di una VNet. Usa un indirizzo pubblico solo quando il progetto richiede un endpoint esposto a Internet o uno specifico modello di traffico in uscita. L'esposizione pubblica dovrebbe essere accompagnata dai controlli appropriati per i servizi, il filtraggio e il monitoraggio.

Gli indirizzi IP pubblici hanno uno SKU, una versione IP, un metodo di assegnazione e una preferenza di routing. Lo SKU Standard è la scelta predefinita attuale per la maggior parte dei nuovi progetti. Gli IP pubblici con SKU Basic sono stati ritirati il 30 settembre 2025, quindi un piano per una nuova distribuzione non dovrebbe basarsi su Basic. L'assegnazione statica mantiene stabile l'indirizzo per l'intero ciclo di vita della risorsa. L'assegnazione dinamica può cambiare quando una risorsa viene arrestata oppure eliminata e ricreata, a seconda della risorsa e della configurazione. Se il firewall di un partner autorizza un indirizzo tramite allowlist, è importante che l'allocazione sia stabile.

Le opzioni di distribuzione con ridondanza della zona o specifiche per una zona influiscono sulla resilienza nelle aree supportate. Un IP pubblico con ridondanza della zona può essere servito attraverso più zone di disponibilità; un indirizzo zonale è associato a una zona specifica. Verifica la disponibilità regionale e il supporto delle zone da parte del servizio associato prima di scegliere. Un indirizzo pubblico resiliente, da solo, non rende resiliente l'applicazione. Anche frontend, backend, probe di integrità e progetto di failover devono tollerare il guasto di una zona o di un'istanza.

### Confronta le decisioni di allocazione

| Scelta progettuale | Quando usarla | Verifiche prima dell'approvazione |
| --- | --- | --- |
| Prefisso VNet più ampio | Più subnet e carichi di lavoro futuri richiedono spazio | Sovrapposizioni con le reti connesse e dimensionamento delle route |
| Subnet più piccola | Un servizio circoscritto ha un fabbisogno di indirizzi noto e stabile | Cinque indirizzi IPv4 riservati da Azure e requisiti minimi del servizio |
| IP pubblico statico | Record DNS, allowlist dei partner o ingresso stabile dipendono dall'indirizzo | Compatibilità dello SKU, supporto dell'area e della zona |
| IP pubblico dinamico | Il consumer non richiede un indirizzo fisso | Se arresto, nuova distribuzione o riassegnazione modificano l'indirizzo |
| Prefisso VNet aggiuntivo | L'allocazione esistente richiede un'espansione pianificata | Sovrapposizioni con peering e VPN, vincoli sul posizionamento delle subnet |

## Come funziona nella pratica

Il team di rete ha a disposizione 10.80.0.0/16 per una nuova area di produzione. Il datacenter usa 10.0.0.0/8, quindi l'intervallo candidato si sovrappone e deve essere rifiutato. IPAM conferma che 172.22.0.0/16 non è usato nelle connessioni attuali o pianificate. Il team assegna 172.22.0.0/20 all'hub e 172.22.16.0/20 al primo spoke applicativo. Lo spoke richiede una subnet applicativa, una subnet per endpoint privati e spazio per una futura subnet di integrazione.

Un /24 fornisce 256 indirizzi IPv4 totali e 251 assegnabili da Azure. È generoso per il primo livello applicativo, ma potrebbe essere inutilmente ampio se la subnet è destinata solo a un piccolo pool fisso di appliance. Un /27 fornisce 32 indirizzi totali e 27 assegnabili. Prima di scegliere un prefisso, il team verifica la scalabilità pianificata e i requisiti dei servizi. Non considera il numero di macchine virtuali nella distribuzione iniziale come stima completa della capacità.

Il comando Azure CLI seguente crea la VNet e due subnet iniziali. Usa prefissi espliciti, così i revisori possono confrontare il piano distribuito con il record IPAM. L'esempio è illustrativo e presuppone che il gruppo di risorse esista e che l'area supporti i servizi pianificati.

```bash
az network vnet create \
  --resource-group rg-network-prod \
  --name vnet-prod-east \
  --location eastus \
  --address-prefixes 172.22.16.0/20 \
  --subnet-name snet-app \
  --subnet-prefixes 172.22.16.0/24

az network vnet subnet create \
  --resource-group rg-network-prod \
  --vnet-name vnet-prod-east \
  --name snet-private-endpoints \
  --address-prefixes 172.22.17.0/24
```

Prima della distribuzione, il revisore verifica gli intervalli rispetto a IPAM e controlla che nessuna subnet esistente usi uno dei due prefissi. La subnet per endpoint privati è separata intenzionalmente, perché i requisiti dei relativi criteri di rete possono differire da quelli della subnet applicativa. Invece di creare una subnet vuota senza responsabile né finalità, il team registra il blocco riservato 172.22.18.0/24 per la futura integrazione.

Se un'applicazione esposta a Internet richiede un frontend stabile, il team crea un IP pubblico statico Standard e lo associa al servizio di ingresso scelto. Un indirizzo stabile semplifica il DNS e le allowlist dei partner, ma la risorsa IP pubblica deve essere supportata da quel servizio e da quell'area. La revisione della distribuzione verifica anche se è disponibile un frontend con ridondanza della zona e se il backend dispone di un failover indipendente basato sull'integrità.

:::predict L'intervallo VNet proposto `10.40.0.0/16` si sovrappone a un intervallo partner che deve connettersi tramite VPN, mentre IPAM conferma che `172.22.0.0/16` non è utilizzato. Quale decisione sugli indirizzi dovrebbe richiedere il revisore prima del deployment?

Rifiutare l'intervallo sovrapposto e usare il piano approvato non sovrapposto `172.22.0.0/16`. Assegnare prefissi distinti a hub e spoke, mantenere una subnet separata per i Private Endpoint e registrare un blocco riservato per un'integrazione futura. Ricontrollare in IPAM tutti gli intervalli correnti e pianificati di partner, filiali, container e VNet prima dell'approvazione.
:::

```oca-lab
{
  "id": "az700-core1-address-plan-v1",
  "type": "branch",
  "title": "Risolvere il conflitto del piano di indirizzamento",
  "start": "overlap",
  "nodes": {
    "overlap": {
      "prompt": "La bozza `10.40.0.0/16` si sovrappone a un intervallo partner necessario per la connettività VPN. Che cosa dovrebbe fare il revisore?",
      "choices": [
        {
          "label": "Mantenere `10.40.0.0/16` perché il partner usa un altro gruppo di risorse.",
          "verdict": "avoid",
          "outcome": "La collisione degli indirizzi rimane e può rendere ambigua la selezione delle route.",
          "explain": "I confini dei gruppi di risorse non modificano il routing degli indirizzi né eliminano la sovrapposizione."
        },
        {
          "label": "Rifiutare la sovrapposizione e approvare un intervallo non sovrapposto solo dopo che IPAM lo ha verificato per tutte le connessioni pianificate.",
          "verdict": "best",
          "outcome": "Il piano VNet può connettersi senza route partner ambigue.",
          "explain": "Il candidato sovrapposto entra in conflitto con un peer VPN identificato; IPAM e l'inventario completo delle connessioni stabiliscono se è disponibile un'alternativa.",
          "next": "capacity"
        }
      ]
    },
    "capacity": {
      "prompt": "IPAM conferma che `172.22.0.0/16` non è utilizzato. Che cosa deve registrare il piano finale?",
      "choices": [
        {
          "label": "Assegnare l'intero intervallo a una sola subnet applicativa e rivedere i confini dei servizi dopo il deployment.",
          "verdict": "avoid",
          "outcome": "I requisiti per servizi dedicati e crescita futura rimarrebbero senza un confine verificato.",
          "explain": "Le dimensioni e le finalità delle subnet vanno pianificate prima del deployment, inclusi i requisiti delle policy Private Endpoint e la scala prevista."
        },
        {
          "label": "Assegnare prefissi hub e spoke verificati, riservare una subnet separata ai Private Endpoint e documentare lo spazio per le future integrazioni.",
          "verdict": "best",
          "outcome": "Il piano approvato lascia spazio esplicito ai servizi di rete correnti e pianificati.",
          "explain": "L'esempio della lezione usa intervalli distinti `/20` per hub e spoke e riserva un `/24` per l'integrazione, invece di creare una subnet senza proprietario."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- Considerare assegnabile ogni indirizzo della subnet. Sottrai dal totale di ogni subnet i cinque indirizzi IPv4 riservati da Azure.
- Pianificare solo il lato Azure di una VPN. Fai l'inventario degli intervalli di partner, filiali, container e VNet future prima di scegliere i prefissi.
- Sovrapporre i prefissi delle subnet perché si trovano in gruppi di risorse diversi. I confini dei gruppi di risorse non modificano l'instradamento IP.
- Usare un IP pubblico quando un endpoint privato o un ingresso gestito risponde meglio al requisito. La raggiungibilità pubblica amplia la superficie di attacco e può complicare i controlli.
- Scegliere un indirizzo dinamico per un endpoint incluso nell'allowlist di un partner. Usa un'allocazione stabile quando il consumer dipende dal mantenimento dell'indirizzo.
- Presumere che un IP pubblico con ridondanza della zona garantisca da solo la disponibilità dell'applicazione. Verifica anche il progetto di failover di frontend e backend.
:::

:::exam-lens Focus sull'esame
- Calcolare la capacità IPv4 assegnabile dopo la riserva dei cinque indirizzi di Azure.
- Identificare le sovrapposizioni di indirizzi tra VNet e reti connesse come un impedimento alla progettazione.
- Scegliere prefissi di indirizzi che lascino spazio alle subnet e alla crescita pianificata dei servizi.
- Distinguere gli spazi di indirizzi delle VNet dai prefissi più piccoli assegnati alle subnet.
- Scegliere il comportamento statico o dinamico e zonale o con ridondanza della zona degli IP pubblici in base alle dipendenze dichiarate e alle esigenze di resilienza.
:::

## Riepilogo

- Fai l'inventario di tutte le reti connesse e pianificate prima di assegnare i prefissi alle VNet.
- Mantieni non sovrapposti gli spazi di indirizzi delle VNet e le relative subnet.
- Azure riserva cinque indirizzi IPv4 in ogni subnet.
- Dimensiona le subnet in base alla scalabilità prevista dei servizi e ai requisiti minimi documentati.
- Usa risorse IP pubbliche solo per un requisito definito di traffico in ingresso o in uscita.
- Adegua lo SKU, il metodo di assegnazione e la scelta della zona dell'IP pubblico al servizio e ai suoi consumer.
