---
id: az700-l-core-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: it
title: Collegare le VNet e controllare il traffico con peering e route
summary: Usare il peering VNet, il transito del gateway, il concatenamento dei servizi e le route definite dall’utente per costruire e diagnosticare
  percorsi di traffico intenzionali.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-peering-overview
  title: Virtual network peering (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - keeping all traffic on Microsoft's private backbone infrastructure
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-udr-overview
  title: User-defined routes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - You can override some of the Azure system routes with custom routes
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
Un operatore sanitario regionale sta trasferendo la propria applicazione per la gestione dei sinistri in Azure. La VNet dell’applicazione deve raggiungere una VNet di servizi condivisi e inviare il traffico da ispezionare attraverso un’appliance firewall nell’hub. Un progetto basato sul peering diretto sembra funzionare nel diagramma, ma il traffico da uno spoke non riesce a raggiungere un secondo spoke passando per l’hub. Prima della finestra di modifica, devi rendere esplicito il modello di inoltro.
:::

## Informazioni da conoscere

### Il peering fornisce connettività privata diretta

Il peering tra reti virtuali di Azure collega due VNet tramite la backbone Microsoft. Le VNet restano risorse separate, ma i rispettivi spazi di indirizzi diventano raggiungibili tramite la relazione di peering, in base alle route effettive e alle regole di sicurezza. Il peering è utile quando i carichi di lavoro richiedono connettività privata a bassa latenza senza un gateway VPN tra le VNet. Non unisce gli spazi di indirizzi, i confini delle subnet o i gruppi di sicurezza di rete.

Il peering non è transitivo. Se la VNet A è in peering con la VNet hub B e B è in peering con la VNet C, A non ottiene automaticamente una route verso C attraverso B. Questo comportamento impedisce di interpretare un diagramma con due linee di peering come se fosse un router generico. Se gli spoke devono comunicare, implementa un progetto di inoltro esplicito, ad esempio un’appliance virtuale di rete (NVA) nell’hub con route definite dall’utente, oppure usa un’architettura di connettività gestita che supporti la propagazione delle route richiesta.

Prima di creare un peering, verifica che entrambe le VNet usino prefissi appartenenti agli intervalli allocati dall’organizzazione e che le impostazioni della connessione supportino la direzione di traffico prevista. Il peering è rappresentato da risorse associate a coppie. Ogni lato ha impostazioni e stato propri, quindi coordina l’approvazione quando la proprietà è suddivisa tra team.

### Transito del gateway e concatenamento dei servizi

Un peering può consentire a una VNet di usare un gateway nella VNet peer. La VNet proprietaria del gateway abilita il transito del gateway nel proprio peering. La VNet che lo usa abilita l’uso del gateway remoto. Questa modalità è chiamata transito del gateway. Può centralizzare la connettività alle reti locali, ma non trasforma l’hub in un router di transito generico per tutti gli spoke in peering.

Il concatenamento dei servizi invia il traffico da uno spoke attraverso un servizio in un’altra VNet, spesso un firewall o un’NVA. Il peering fornisce il percorso privato tra le VNet; le tabelle di route determinano se una subnet invia il traffico pertinente all’appliance. Sull’interfaccia di rete dell’appliance deve essere abilitato anche l’inoltro IP e la configurazione del sistema operativo o dell’appliance virtuale deve inoltrare i pacchetti. Una route verso un’appliance non è sufficiente se l’appliance non è in grado di inoltrare il traffico o il percorso di ritorno è diverso.

Per il transito del gateway, controlla entrambi i lati del peering e gli annunci di route del gateway. Per il concatenamento dei servizi tramite NVA, controlla la tabella di route dello spoke, l’impostazione di inoltro dell’appliance, i gruppi di sicurezza di rete, i criteri del firewall e la route di ritorno. Questi controlli risolvono problemi diversi. Il peering stabilisce la raggiungibilità, una route sceglie l’hop successivo e l’appliance applica le proprie regole di inoltro e ispezione.

### Gestire la topologia su larga scala con Azure Virtual Network Manager

Azure Virtual Network Manager centralizza il raggruppamento e la configurazione delle VNet tra sottoscrizioni e tenant. I gruppi di rete definiscono quali VNet partecipano a una topologia. Una configurazione di connettività può definire una topologia mesh o hub-and-spoke e poi essere distribuita nell’ambito previsto. È utile quando un’organizzazione deve gestire la topologia in modo coerente tra molte sottoscrizioni, invece di creare manualmente ogni peering.

Una configurazione hub-and-spoke stabilisce la connettività tra gli spoke e un hub. In base alle impostazioni selezionate, gli spoke possono anche ricevere connettività diretta reciproca e uno spoke può usare il gateway dell’hub. Questa è un’impostazione esplicita di topologia gestita, non una modifica alla regola generale secondo cui il peering, da solo, non è transitivo. Prima della distribuzione, esamina l’appartenenza ai gruppi, le scelte di topologia, l’ambito di distribuzione e le connessioni risultanti. Virtual Network Manager coordina la connettività; quando necessario, le UDR e le appliance determinano comunque l’ispezione del traffico e la selezione delle route.

### Le route definite dall’utente controllano gli hop successivi delle subnet

Azure crea route di sistema per le reti connesse e per il comportamento della piattaforma. Una tabella di route con route definite dall’utente (UDR) può sostituire le route di sistema applicabili a una subnet. Una route è composta da un prefisso di indirizzo e da un tipo di hop successivo, con l’indirizzo dell’hop successivo quando necessario. Associa la tabella di route alla subnet il cui traffico in uscita deve seguire quel percorso. Le tabelle di route non vengono associate a un’intera VNet come singola policy di routing.

I tipi di hop successivo più comuni includono Virtual network, Virtual network gateway, Internet e Virtual appliance. Una route per un’appliance virtuale specifica l’indirizzo IP privato dell’appliance. L’hop successivo scelto deve corrispondere al percorso previsto ed essere raggiungibile. Ad esempio, una route predefinita 0.0.0.0/0 verso un firewall nell’hub invia a quel firewall il traffico IPv4 non corrispondente ad altre route, mentre una route più specifica può mantenere un percorso diretto per un determinato prefisso. Il longest-prefix matching seleziona la route applicabile più specifica; in caso di prefissi uguali, si applica il comportamento di selezione delle route di Azure, che va verificato nelle route effettive.

Il tunneling forzato è un progetto di routing in cui il traffico diretto a Internet viene inviato a una rete locale o a un punto di ispezione, anziché direttamente a Internet. Una UDR può indirizzare 0.0.0.0/0 a un gateway di rete virtuale o a un’NVA, ma verifica i requisiti della piattaforma per la subnet. Alcuni servizi gestiti richiedono route specifiche o endpoint di servizio e le impostazioni di propagazione delle route possono influire sull’insieme delle route effettive. Non dare per scontato che una route predefinita sostituisca ogni comportamento specifico della piattaforma.

Per le route apprese dal gateway, la propagazione delle route può essere abilitata o disabilitata nella tabella di route. Disabilitare la propagazione può impedire che le route del gateway compaiano nelle route effettive della subnet. È utile nei progetti volutamente isolati, ma può anche interrompere la connettività prevista. Dopo aver associato una tabella, esamina le route effettive su un’interfaccia di rete. L’elenco delle route configurate è solo un dato di ingresso. La visualizzazione delle route effettive mostra il risultato combinato pertinente a quell’interfaccia.

### Diagnosticare i problemi seguendo il percorso dei pacchetti

Inizia dagli indirizzi IP di origine e destinazione e dalla subnet di ciascuna interfaccia. Individua la route prevista all’origine, quindi verifica la route effettiva e l’hop successivo. Controlla se il peering è connesso e se gli intervalli di indirizzi si sovrappongono. Se la route punta a un firewall, conferma che il firewall abbia una route successiva e che i relativi criteri di sicurezza consentano il flusso. Infine, verifica il percorso di ritorno. Una route in uscita valida non dimostra che la destinazione possa rispondere attraverso un percorso compatibile.

Gli strumenti di Network Watcher aiutano a isolare i diversi livelli. IP flow verify valuta se le regole dei gruppi di sicurezza di rete consentono o negano un pacchetto per un’interfaccia e un flusso specificati. Next hop indica l’hop successivo selezionato da Azure per un’interfaccia di rete di una VM e un indirizzo di destinazione. Connection troubleshoot verifica la connettività tra una VM di Azure e una destinazione e può segnalare il problema nel percorso. Scegli lo strumento in base alla domanda che corrisponde al guasto. Un risultato NSG che consente il traffico non dimostra che il DNS risolva il nome, che un firewall consenta il traffico o che la destinazione sia in ascolto sulla porta.

## Come funziona nella pratica

Una subnet spoke in 10.42.1.0/24 deve inviare il traffico al database dei sinistri all’indirizzo 10.80.4.10 attraverso un’NVA nell’hub all’indirizzo 10.40.1.4. L’hub e lo spoke sono in peering e la tabella di route dello spoke è associata alla subnet dell’applicazione. Una route per il prefisso del database indirizza i pacchetti all’NVA. In Azure CLI, la tabella di route e la route possono essere create come segue:

```bash
az network route-table create \
  --resource-group rg-network-prod \
  --name rt-claims-spoke \
  --location eastus

az network route-table route create \
  --resource-group rg-network-prod \
  --route-table-name rt-claims-spoke \
  --name claims-db-via-hub-nva \
  --address-prefix 10.80.4.0/24 \
  --next-hop-type VirtualAppliance \
  --next-hop-ip-address 10.40.1.4

az network vnet subnet update \
  --resource-group rg-claims-prod \
  --vnet-name vnet-claims-east \
  --name snet-app \
  --route-table rt-claims-spoke
```

I comandi creano e associano risorse del piano di controllo. Non configurano l’inoltro dei pacchetti sull’NVA, non autorizzano il traffico nel firewall e non creano il peering. Sono attività separate nella procedura di modifica. Prima della distribuzione, verifica che 10.40.1.4 sia l’interfaccia dell’appliance prevista, che il prefisso della route non sia più ampio del necessario e che l’NVA disponga di una route verso 10.80.4.0/24.

Dopo l’associazione, esamina le route effettive dell’interfaccia della VM nel portale, nell’area di supporto e risoluzione dei problemi dell’interfaccia di rete, oppure interroga la tabella di route tramite Azure CLI. Next hop di Network Watcher può confermare l’hop successivo selezionato per una destinazione. Esegui IP flow verify separatamente quando un gruppo di sicurezza di rete potrebbe bloccare il pacchetto. Nel ticket, registra l’IP di origine, l’IP di destinazione, il protocollo e la porta di destinazione, così da poter ripetere il test.

La verifica mette quindi alla prova un flusso rappresentativo in entrambe le direzioni. Dalla VM, un tentativo di connessione TCP all’indirizzo del database dovrebbe attraversare l’NVA. I log dell’NVA dovrebbero mostrare l’origine e la destinazione corrispondenti. La subnet del database deve disporre di una route di ritorno verso lo spoke, tramite il comportamento di peering previsto o una route corrispondente verso l’appliance, a seconda della topologia. Se il pacchetto di ritorno aggira un firewall stateful, la connessione originale potrebbe non riuscire anche se il pacchetto in avanti è stato accettato.

| Scelta progettuale | Quando usarla | Controlli prima dell’approvazione |
| --- | --- | --- |
| Peering diretto tra VNet | Due VNet richiedono connettività privata e non necessitano di un hop di transito | Prefissi non sovrapposti, stato di entrambi i peering, NSG e route effettive |
| Transito del gateway | Uno spoke deve usare il gateway VPN o ExpressRoute di una VNet peer | Transito abilitato sul lato del gateway, uso del gateway remoto abilitato sul lato dello spoke |
| Concatenamento dei servizi tramite NVA | Il traffico deve attraversare un punto di ispezione o un’appliance personalizzata | Associazione della UDR, inoltro IP, policy dell’appliance e percorso di ritorno simmetrico |
| UDR verso un gateway | Una subnet richiede una route intenzionale verso un gateway locale | Propagazione delle route del gateway, obiettivo del tunneling forzato e vincoli specifici dei servizi |

:::predict Lo spoke dei sinistri `10.42.1.0/24` ha una route verso `10.80.4.0/24` tramite il NVA dell'hub `10.40.1.4`, ma la connessione non riesce dopo che il percorso in avanti raggiunge l'appliance. Che cosa deve verificare il responsabile della modifica prima di cambiare la route?

Confermare che la route table sia associata alla subnet sorgente, che l'interfaccia e la policy del NVA consentano il flusso previsto e che la route di ritorno sul lato database attraversi il percorso d'ispezione compatibile dell'hub. Confrontare route effettive ed evidenze dell'appliance in entrambe le direzioni. Una voce di route o lo stato del peering non dimostrano la connettività end-to-end.
:::

:::warning Errori comuni
- Dare per scontato che il peering con l’hub colleghi automaticamente gli spoke. Il peering non è transitivo, quindi occorre aggiungere un’architettura di routing esplicita.
- Trattare il peering come un firewall. I gruppi di sicurezza di rete e le regole dell’appliance continuano a controllare il traffico.
- Aggiungere una UDR senza associare la relativa tabella di route alla subnet di origine. In tal caso la route non ha effetto su quella subnet.
- Inviare traffico a un’NVA senza abilitare l’inoltro o consentire il flusso nei relativi criteri. Controlla le impostazioni dell’appliance e dell’interfaccia Azure.
- Diagnosticare solo la route di andata. L’ispezione stateful spesso richiede un percorso di ritorno compatibile.
- Considerare un risultato NSG che consente il traffico come prova della connettività end-to-end. Controlla separatamente DNS, routing, policy del firewall, stato del listener e route di risposta.
:::

:::exam-lens Focus sull’esame
- Riconoscere che il peering VNet non è transitivo e richiede spazi di indirizzi non sovrapposti.
- Selezionare le impostazioni del transito del gateway quando uno spoke deve usare il gateway di una VNet peer.
- Usare le UDR per selezionare un hop successivo per una subnet e individuare dove associare la tabella di route.
- Distinguere il peering diretto dal concatenamento dei servizi tramite un’NVA.
- Scegliere le diagnostiche di Network Watcher in base al fatto che la domanda riguardi il filtraggio NSG, l’hop successivo selezionato o la connettività end-to-end.
:::

## Riepilogo

- Il peering crea connettività privata diretta, ma non fornisce automaticamente transito attraverso un hub.
- Il transito del gateway condivide la connettività del gateway tramite impostazioni esplicite del peering.
- Le UDR modificano l’hop successivo per il traffico della subnet quando la relativa tabella di route è associata.
- Il routing tramite NVA richiede inoltro, policy e un percorso di ritorno valido.
- Gli strumenti di Network Watcher rispondono a domande diagnostiche diverse. Usa il risultato che corrisponde al livello sospettato.
