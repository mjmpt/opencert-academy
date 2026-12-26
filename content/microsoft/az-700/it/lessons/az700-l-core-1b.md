---
id: az700-l-core-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: it
title: Pianificare subnet delegate e risorse con IP pubblico
summary: Associare i confini delle subnet ai requisiti dei servizi Azure, distinguere le subnet condivise da quelle dedicate ai servizi e pianificare
  prefissi IP pubblici e prefissi di indirizzi personalizzati.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/subnet-delegation-overview
  title: Subnet delegation overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - enables you to designate a specific subnet
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-address-prefix
  title: Public IP address prefixes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - is a reserved range of public IP addresses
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
Un provider sanitario sta standardizzando i piani delle subnet per una nuova area di Azure. Il team della piattaforma vuole collocare un servizio applicativo delegato, Private Endpoint, Azure Firewall e un Application Gateway in un'unica subnet ampia per semplificare la gestione degli indirizzi. L'architetto della sicurezza respinge la proposta perché la titolarità dei servizi e i requisiti dei criteri sono diversi, e chiede un piano rivisto che supporti anche allowlist di uscita stabili.
:::

## Informazioni da conoscere

### Ambito della guida di studio per l'indirizzamento IP

La guida di studio AZ-700 del 27 luglio 2026 include la segmentazione di rete e gli spazi di indirizzi, la creazione di VNet, il subnetting per gateway, Private Endpoint, service endpoint, firewall, Application Gateway, servizi della piattaforma integrati con VNet e Azure Bastion. Include anche la delega delle subnet, le subnet condivise o dedicate, i prefissi IP pubblici, i prefissi di indirizzi IP personalizzati, la creazione di IP pubblici e l'associazione degli IP pubblici alle risorse. Sono decisioni correlate, ma ciascuna ha vincoli diversi. Una subnet non è intercambiabile con un'altra solo perché il suo intervallo CIDR è abbastanza ampio.

Crea un piano degli indirizzi che registri lo scopo, il proprietario, il prefisso, il gruppo di sicurezza di rete, la tabella di routing, la delega e l'eventuale carattere condiviso o dedicato di ciascuna subnet. Una breve registrazione del progetto impedisce a un team successivo di utilizzare indirizzi necessari a un servizio gestito. Inoltre, semplifica la revisione quando l'ingombro del servizio cambia.

### Subnet delegate

La delega di una subnet concede a un servizio Azure specifico l'autorizzazione a creare risorse specifiche del servizio in una subnet. È un'associazione esplicita tra una subnet e uno spazio dei nomi di delega del servizio. La delega può consentire a un servizio della piattaforma di applicare la configurazione di rete necessaria e può limitare le altre risorse collocabili al suo interno. Le operazioni del servizio supportate e le relative restrizioni dipendono dal servizio. Prima di scegliere un prefisso o aggiungere altre risorse, consulta la documentazione di rete aggiornata del servizio.

La delega non equivale a un service endpoint. Un service endpoint estende l'identità di una subnet a un servizio Azure supportato tramite la rete backbone di Azure e consente di limitare le regole di rete di quel servizio a VNet selezionate. La delega riserva una relazione della subnet a un servizio distribuito nella VNet. Private Endpoint crea una NIC privata nella tua VNet per una specifica istanza del servizio. Questi meccanismi risolvono problemi diversi relativi al posizionamento e all'accesso in rete.

Alcuni servizi integrati richiedono una subnet delegata dedicata. Altri supportano una subnet condivisa o impongono condizioni specifiche per la condivisione. Non dedurre mai che una subnet sia condivisibile solo perché in genere può contenere più risorse. Leggi i requisiti specifici del servizio e verifica la compatibilità dei criteri di rete, delle tabelle di routing, dei gruppi NSG o delle impostazioni di delega con i servizi che dovranno condividerla.

### Confini delle subnet dedicate

Una subnet dedicata separa le risorse con regole di servizio o responsabilità di modifica diverse. Azure Firewall usa una subnet con un nome specifico, AzureFirewallSubnet, e la distribuzione di Application Gateway richiede una subnet per le sue istanze. Azure Bastion usa AzureBastionSubnet. I nomi delle subnet e le dimensioni minime specifici di questi servizi devono provenire dalla documentazione aggiornata dei servizi. Non sono semplici etichette da assegnare a un intervallo qualsiasi disponibile.

Anche una subnet gateway è distinta da una subnet per i carichi di lavoro. Un gateway di rete virtuale viene distribuito nella subnet chiamata GatewaySubnet. Non inserirvi carichi di lavoro non correlati. Mantieni capacità sufficiente per la scalabilità del gateway e per le modifiche allo SKU, e segui i requisiti aggiornati relativi ai gruppi di sicurezza di rete e alle tabelle di routing. Private Endpoint dispone di propri indirizzi di interfaccia di rete, quindi il dimensionamento della subnet deve considerare il numero di endpoint e la crescita prevista. I criteri di rete di Private Endpoint possono essere configurati a livello di subnet e incidono sull'applicazione di gruppi NSG e tabelle di routing.

Le subnet condivise riducono il numero di prefissi e possono essere appropriate quando i servizi Azure supportano esplicitamente la condivisione e il modello di sicurezza è uniforme. Le subnet dedicate semplificano la delega, il controllo delle route, la risoluzione dei problemi e la separazione delle responsabilità di modifica. Tuttavia, consumano spazio di indirizzi e possono creare un numero eccessivo di intervalli molto piccoli. Scegli in base ai vincoli documentati dei servizi e ai confini effettivi dei criteri, anziché seguire una regola generica.

### Prefissi IP pubblici

Un Public IP Prefix è un intervallo contiguo riservato di indirizzi pubblici in un'area di Azure. Il prefisso consente di allocare risorse IP pubbliche Standard statiche da un blocco noto. Le risorse create dal prefisso possono essere assegnate a risorse Azure supportate nella stessa area e sottoscrizione. Quando un singolo IP pubblico del prefisso viene eliminato, torna nell'intervallo riservato per poter essere riutilizzato. Il prefisso resta riservato finché non viene eliminata la risorsa del prefisso.

Le dimensioni dei prefissi sono specificate tramite lunghezze CIDR. La documentazione Microsoft elenca le dimensioni IPv4 /28 (16 indirizzi), /29 (8), /30 (4) e /31 (2), con le corrispondenti dimensioni IPv6. Scegli l'intervallo più piccolo che soddisfa il numero noto di endpoint e la crescita pianificata a breve termine. L'intera dimensione del prefisso viene conteggiata nella quota IP pubblica regionale, anche prima della creazione dei singoli indirizzi. La dimensione del prefisso non può essere modificata dopo la creazione, quindi una variazione del numero di indirizzi potrebbe richiedere un altro prefisso e un piano di transizione.

Un prefisso è utile quando più endpoint pubblici devono provenire da un intervallo noto, ad esempio un gruppo di indirizzi di macchine virtuali che un partner deve inserire in un'allowlist. Non assegna automaticamente IP pubblici a ogni risorsa. Crea singole risorse IP pubbliche dal prefisso e associale alle risorse compatibili. Prima dell'implementazione, verifica SKU, area, comportamento delle zone di disponibilità, tipo di risorsa e quota.

### Prefissi di indirizzi IP personalizzati

Un Custom IP Prefix, comunemente chiamato bring your own IP (BYOIP), consente a un'organizzazione di portare in Azure un intervallo pubblico IPv4 o IPv6 di sua proprietà. È diverso da un Public IP Prefix di proprietà di Azure. BYOIP prevede procedure di convalida e provisioning. Microsoft deve verificare il controllo sull'intervallo di indirizzi prima che possa essere annunciato da Azure. Il provisioning non è immediato, quindi deve rientrare in un piano di migrazione con una finestra di cutover e una procedura di rollback.

Un prefisso personalizzato può mantenere la reputazione degli indirizzi, le allowlist dei clienti esistenti o un intervallo indipendente dal provider durante lo spostamento dei carichi di lavoro in Azure. Il suo utilizzo non significa che ogni servizio Azure accetti indirizzi di quell'intervallo. Verifica il modello di distribuzione e i tipi di risorse supportati. Pianifica l'origine e lo stato degli annunci e non spostare un indirizzo finché il piano di routing esterno e DNS non è pronto.

### Confrontare le scelte per subnet e indirizzi pubblici

| Scelta | Scopo principale | Verifica di progettazione |
| --- | --- | --- |
| Subnet delegata | Ospitare un servizio della piattaforma Azure supportato con la relativa delega | Spazio dei nomi del servizio, prefisso minimo, limiti di condivisione e criteri |
| Subnet di servizio dedicata | Isolare un gateway, un firewall, Bastion o un application gateway | Nome subnet richiesto, dimensioni, vincoli di route e NSG |
| Subnet condivisa | Collocare servizi compatibili sotto lo stesso confine dei criteri | Supporto esplicito alla condivisione e titolarità chiara |
| Azure Public IP Prefix | Riservare un intervallo contiguo pubblico di proprietà di Azure | Quota calcolata sull'intero intervallo e dimensione del prefisso immutabile |
| Custom IP Prefix | Annunciare da Azure un intervallo pubblico di proprietà dell'organizzazione | Convalida della proprietà, stato del provisioning e compatibilità dei servizi |

## Come funziona nella pratica

Il team della piattaforma riceve un /20 approvato per la VNet regionale. Riserva prefissi separati per il gateway, il firewall, Application Gateway, Azure Bastion e Private Endpoint. Il proprietario del servizio conferma dimensioni e nomi aggiornati nella documentazione Microsoft del servizio. Un servizio applicativo gestito riceve una subnet delegata solo dopo aver verificato lo spazio dei nomi del provider e le regole di condivisione. La scheda della subnet specifica quale team può modificare il relativo gruppo NSG e la tabella di routing.

Il team responsabile dell'uscita ha tre macchine virtuali che necessitano di indirizzi pubblici stabili per l'allowlist di un partner. In seguito ne prevede altre due. Dopo aver verificato la quota regionale e il supporto degli indirizzi provenienti da un prefisso per il tipo di risorsa selezionato, sceglie un Public IP Prefix /29, che fornisce otto indirizzi. Il team crea quindi risorse IP pubbliche statiche dal prefisso e le collega alle NIC previste. L'intero intervallo di otto indirizzi del prefisso consuma quota, anche se al momento esistono solo tre singoli IP pubblici.

Un esempio di creazione del prefisso con Azure CLI è:

```bash
az network public-ip prefix create \
  --resource-group rg-network-prod \
  --name pip-prefix-partner-egress \
  --location eastus \
  --length 29 \
  --sku Standard \
  --version IPv4
```

Il comando crea il prefisso, non le singole risorse IP pubbliche delle macchine virtuali. L'operatore controlla lo stato di provisioning restituito dal comando, quindi crea dal prefisso le risorse IP pubbliche statiche necessarie, usando i parametri documentati di `public-ip create` supportati dalla versione installata di Azure CLI. L'operatore associa ciascun indirizzo alla NIC della macchina virtuale prevista solo dopo la revisione di sicurezza. Un prefisso da solo non costituisce un progetto NAT di uscita e un indirizzo pubblico a livello di istanza potrebbe non essere la scelta migliore per un servizio che richiede SNAT di uscita gestito.

Per BYOIP, il team non inserisce direttamente l'intervallo di indirizzi esistente nello spazio di indirizzi privati di una VNet. Verifica la proprietà del prefisso pubblico e segue la procedura di onboarding di Custom IP Prefix. Attende il completamento della convalida e del provisioning prima di annunciare l'intervallo da Azure. Solo allora distribuisce le risorse IP pubbliche compatibili e pianifica le modifiche al DNS esterno e al firewall. In questo modo evita un periodo in cui un indirizzo è stato ritirato da un provider ma non è ancora raggiungibile dall'altro.

:::predict Il VNet regionale ha un `/20` approvato; tre VM necessitano di un egress stabile autorizzato dalla allowlist del partner e ne sono pianificate altre due. Che cosa deve verificare il proprietario prima di scegliere il prefisso Public IP?

Confermare che un Public IP Prefix `/29` fornisce otto indirizzi, verificare la quota regionale e il supporto degli indirizzi derivati dal prefisso per il tipo di risorsa selezionato, quindi riservare le subnet delegated e di servizio separate agli usi documentati. Registrare il team proprietario delle modifiche alle policy di subnet e associare solo le risorse outbound approvate.
:::

:::warning Errori comuni
- Trattare delega, service endpoint e Private Endpoint come sinonimi. Associa ogni requisito al meccanismo di rete pertinente.
- Inserire risorse non correlate in una subnet riservata a un servizio Azure specifico. Prima della distribuzione, verifica se il servizio richiede una subnet dedicata.
- Presumere che tutti i servizi consentano la condivisione delle subnet. Verifica i requisiti specifici del servizio e il confine dei criteri previsto.
- Dimensionare un Public IP Prefix solo per gli indirizzi necessari oggi. La dimensione del prefisso è fissa e la dimensione totale viene conteggiata nella quota.
- Presumere che un Public IP Prefix crei singole risorse IP pubbliche. Crea e associa separatamente i singoli indirizzi.
- Trattare BYOIP come uno spostamento immediato degli indirizzi. Completa la convalida della proprietà e il provisioning di Azure prima di modificare gli annunci esterni.
:::

:::exam-lens Punti d'esame
- Associa subnet, delega e requisiti di dedicazione o condivisione di un servizio allo scenario.
- Distingui la delega di una subnet da un service endpoint e da un Private Endpoint.
- Riconosci quando è utile un intervallo pubblico contiguo noto e considera la quota calcolata sulla dimensione del prefisso.
- Scegli tra Azure Public IP Prefix e Custom IP Prefix in base al proprietario dell'intervallo pubblico.
- Individua la necessità di associare singole risorse IP pubbliche alle risorse supportate dopo la creazione del prefisso.
:::

## Riepilogo

- L'obiettivo di luglio 2026 riguarda la pianificazione delle subnet specifiche dei servizi e il ciclo di vita delle risorse IP pubbliche.
- La delega è una relazione specifica tra una subnet e un servizio, soggetta ai vincoli definiti dal provider.
- Le subnet dedicate possono semplificare i criteri e soddisfare i requisiti del servizio; la condivisione è soggetta a condizioni.
- Azure Public IP Prefix riserva un intervallo fisso e ne addebita l'intera dimensione sulla quota.
- Custom IP Prefix porta in Azure un intervallo pubblico di proprietà dell'organizzazione dopo la convalida e il provisioning.
- Creazione del prefisso, creazione dei singoli IP pubblici e associazione alle risorse sono azioni distinte.
