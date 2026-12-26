---
id: az700-l-connectivity-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: it
title: Peerings, gateway e operazioni di routing di ExpressRoute
summary: Configura i peering del circuito e la connessione del gateway, quindi valuta le route, la crittografia e il rilevamento dei guasti.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Create and configure an ExpressRoute gateway
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - Each peering consists of a pair of independent BGP sessions
  - An ExpressRoute circuit can have one or both peerings enabled
  - Each circuit has a fixed bandwidth
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-howto-linkvnet-portal-resource-manager
  title: Connect a VNet to an ExpressRoute circuit
  checked: '2026-12-12'
  expect:
  - Ensure that Azure private peering gets configured
  - link a virtual network to Azure ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - Get the details of an express route peering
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
Un'azienda manifatturiera ha un circuito ExpressRoute attivo, ma la sua nuova VNet di Azure non riesce a raggiungere la rete dello stabilimento. Il circuito risulta provisioned, mentre il provider segnala che il peering privato è attivo. L'ingegnere deve controllare il percorso a livelli, confermare la connessione del gateway VNet e correggere l'annuncio delle route senza modificare il routing non correlato ai servizi pubblici Microsoft.
:::

## Informazioni necessarie

### I peering sono domini di routing separati

Un circuito ExpressRoute può abilitare il peering privato Azure, il peering Microsoft o entrambi. Il peering privato trasporta le route per le reti virtuali private di Azure connesse tramite un gateway ExpressRoute. Il peering Microsoft è destinato ai servizi pubblici Microsoft supportati. Ogni peering dispone di sessioni BGP ridondanti. Il solo fatto che la risorsa del circuito funzioni non dimostra che sia configurato il peering corretto o che le route vengano scambiate.

Considera i peering come superfici di progettazione separate. Per il peering privato, pianifica le subnet necessarie alla configurazione del peering sul lato cliente e sul lato Azure, i valori ASN, le informazioni VLAN fornite dal provider e gli indirizzi BGP. Per il peering Microsoft, verifica i servizi supportati, i requisiti dei prefissi pubblici e i filtri di route facendo riferimento alle indicazioni Microsoft aggiornate. Evita di annunciare un ampio insieme di route interne al peering per i servizi pubblici Microsoft.

### Un gateway collega una VNet al peering privato

La VNet richiede un gateway di rete virtuale ExpressRoute e un oggetto di connessione che colleghi tale gateway al circuito. Il circuito e la VNet possono trovarsi in sottoscrizioni separate, se sono configurate le autorizzazioni e le impostazioni necessarie. Il provider di connettività deve abilitare il circuito e il peering privato deve essere configurato prima che la connessione possa essere usata.

La scelta del gateway dipende da capacità e funzionalità. Consulta le indicazioni aggiornate sugli SKU dei gateway per throughput, scalabilità e idoneità a FastPath. Un circuito più grande non permette automaticamente a un gateway di dimensioni ridotte di gestire la stessa velocità di traffico. Il limite complessivo dipende dal circuito, dal gateway, dal provider, dal dispositivo edge del cliente e dai modelli di carico di lavoro. Basati sulle misurazioni e sulle indicazioni pubblicate sugli SKU, senza equiparare la larghezza di banda del circuito al throughput dell'applicazione.

### Gli annunci delle route determinano la raggiungibilità

BGP scambia i prefissi in modo dinamico. Il dispositivo edge del cliente annuncia a Microsoft le route locali e Azure annuncia al cliente i prefissi VNet idonei. Una route può mancare perché la rete non è stata annunciata, la VNet non è connessa, gli spazi di indirizzi si sovrappongono oppure un filtro di route intermedio l'ha rifiutata. Una route può anche essere presente, ma perdere la selezione a favore di una route più specifica o preferita.

Pianifica i prefissi da annunciare prima di creare la connessione. Mantieni l'insieme di route limitato alle esigenze aziendali. Quando disponibili, controlla le route effettive e quelle apprese su entrambi i lati. Se manca una route, confronta il prefisso previsto con la tabella BGP effettiva e lo stato della connessione Azure. Non iniziare modificando lo SKU del gateway se la route non è mai stata annunciata.

### Crittografia e BFD sono controlli aggiuntivi

ExpressRoute fornisce connettività privata, ma il trasporto privato non implica di per sé che il traffico sia crittografato da un'estremità all'altra. Se i criteri richiedono la crittografia, progetta un overlay come IPsec sulla connessione privata e verifica le configurazioni supportate da entrambe le estremità. L'overlay consuma risorse e può modificare l'MTU effettiva, quindi testa i pacchetti di grandi dimensioni e il comportamento delle applicazioni. Non descrivere il circuito come crittografato solo perché evita Internet pubblico.

Bidirectional Forwarding Detection (BFD) aiuta a rilevare più rapidamente i guasti del percorso di inoltro tra peer supportati, rispetto all'attesa dei normali timer hold di BGP. Deve essere supportato e configurato lungo tutto il percorso pertinente. BFD non ripara un circuito guasto e un protocollo di rilevamento non garantisce il ripristino dell'applicazione. È comunque necessario testare la convergenza delle route, la capacità alternativa e il comportamento dei tentativi del carico di lavoro.

### Diagnostica la connessione in sequenza

Esegui controlli a livelli: provisioning del circuito da parte del provider, stato del circuito Azure, stato del peering previsto, stato della sessione BGP, scambio delle route, provisioning del gateway, stato della connessione VNet, route effettive e, infine, controlli di sicurezza e comportamento dell'applicazione in ascolto. Questa sequenza aiuta a distinguere un problema del piano di controllo da un problema del piano dati o dell'applicazione.

| Sintomo | Prima evidenza da controllare | Livello probabile |
| --- | --- | --- |
| Il circuito non è provisioned | Stato del provisioning del provider e associazione della chiave del servizio | Consegna del provider |
| Il peering è inattivo | VLAN, ASN, indirizzi BGP e stato della sessione | Configurazione del peering |
| BGP è attivo ma la subnet è irraggiungibile | Prefissi annunciati e route effettive | Routing |
| Circuito e route sembrano funzionare, ma la VNet è disconnessa | Stato del provisioning del gateway e della connessione | Connessione al gateway Azure |
| Il traffico di piccole dimensioni funziona, ma i trasferimenti grandi si bloccano | MTU, frammentazione e comportamento dell'overlay | Inoltro dei pacchetti |
| Il failover richiede più tempo del previsto | Supporto BFD, convergenza delle route e percorso alternativo | Operazioni di resilienza |

## Funzionamento pratico

Per l'interruzione nella rete dello stabilimento, l'ingegnere annota il prefisso della VNet interessata e una destinazione locale raggiungibile. Controlla la risorsa del circuito e conferma che il provider abbia completato il provisioning. Poi esamina il peering privato e verifica che entrambe le sessioni BGP siano stabilite. La tabella dei prefissi annunciati del router del cliente deve includere gli intervalli dello stabilimento e il lato Azure deve apprendere le route previste.

Successivamente, l'ingegnere verifica che la VNet disponga di un gateway ExpressRoute e che la connessione faccia riferimento al circuito corretto. Controlla che lo spazio di indirizzi della VNet non si sovrapponga ai prefissi dello stabilimento. In una VM di test, le route effettive indicano se il prefisso locale previsto punta al gateway di rete virtuale. Le regole di sicurezza di rete e le impostazioni del firewall host vengono controllate solo dopo aver confermato la route.

La richiesta di modifica deve specificare la route prevista prima e dopo la correzione:

```text
Destinazione: 10.80.0.0/16
Hop successivo previsto in Azure: gateway della rete virtuale
Annuncio previsto: edge cliente verso peering privato
Convalida: route appresa tramite BGP, route effettiva VM, test TCP applicativo
Rollback: ripristinare il filtro di prefissi approvato precedente e ricontrollare la tabella BGP
```

I prefissi sopra sono esempi. Devono corrispondere al piano di indirizzamento assegnato all'organizzazione. Se è richiesta la crittografia, il team di rete documenta separatamente gli endpoint del tunnel, gli algoritmi, la rotazione delle chiavi e i test dell'MTU, basandosi sulla progettazione Microsoft supportata. L'operatore testa BFD e il failover del circuito in una finestra pianificata, misurando la perdita di route e il ripristino dell'applicazione invece di presumere che un indicatore BGP verde dimostri il corretto funzionamento.

### Esamina un peering privato con Azure CLI

Dopo aver selezionato la sottoscrizione corretta, consulta lo stato del peering senza modificare la configurazione:

```bash
az network express-route peering show \
  --circuit-name er-primary \
  --name AzurePrivatePeering \
  --resource-group rg-network \
  --output json
```

Usa lo stato e i dettagli dei prefissi restituiti insieme alle evidenze BGP provenienti da entrambi i dispositivi edge di rete. La query non può dimostrare che il traffico dell'applicazione disponga di un percorso di ritorno valido.

### Caso pratico: mantenere la route guasta nel percorso di peering privato

Il report del provider conferma il circuito e il peering privato, ma il nuovo VNet non riesce a raggiungere lo stabilimento. Iniziare dallo stato della connessione VNet, dal deployment del gateway e dalla route effettiva verso il prefisso dello stabilimento. Confrontare il prefisso annunciato dal datacenter con quello appreso da Azure, quindi controllare l'annuncio di ritorno per l'intervallo VNet. Una route può mancare, essere più specifica del previsto o essere filtrata a un confine. Registrare i prefissi esatti di origine e destinazione e il next hop prima di modificare la configurazione. Escludere il peering pubblico Microsoft da questa diagnosi, perché il percorso interessato è privato; modificarlo non correggerebbe un gateway VNet o una route privata mancante e potrebbe disturbare servizi non correlati. Dopo una correzione mirata, verificare entrambe le direzioni da endpoint rappresentativi e confermare che il routing dei servizi pubblici non correlati sia rimasto invariato. Il ticket deve registrare le route apprese e l'esito del test, così l'onboarding dei futuri VNet può riutilizzare gli stessi controlli.

:::predict ExpressRoute è provisionato e il peering privato è attivo, ma un nuovo VNet non raggiunge lo stabilimento; le route dei servizi pubblici Microsoft non correlati devono rimanere intatte. Che cosa deve tracciare l'ingegnere?
Verificare la connessione del gateway ExpressRoute del VNet, la subnet del gateway e gli annunci delle route di peering privato, quindi controllare le route effettive in entrambe le direzioni. Correggere solo il percorso del prefisso privato mancante e ritestare la destinazione dello stabilimento; non modificare il peering Microsoft per questo problema di raggiungibilità privata.
:::

:::warning Errori comuni
- Considerare intercambiabili il peering privato e quello Microsoft. Verifica quale classe di traffico è indicata dal requisito.
- Presumere che un circuito attivo significhi che una VNet sia connessa. Verifica il gateway e l'oggetto di connessione.
- Annunciare prefissi errati o sovrapposti. Confronta le tabelle BGP e le route effettive con IPAM.
- Scegliere un gateway basandosi solo sulla larghezza di banda del circuito. Valuta separatamente la capacità del gateway e i prerequisiti di FastPath.
- Affermare che ExpressRoute crittografi i payload per impostazione predefinita. Aggiungi e convalida una progettazione di crittografia quando i criteri lo richiedono.
- Considerare BFD una soluzione di resilienza completa. Rileva i guasti, ma restano necessari il routing alternativo e il ripristino dell'applicazione.
:::

:::exam-lens Argomenti d'esame
- Scegliere il peering privato, il peering Microsoft o entrambi in base ai requisiti del carico di lavoro.
- Collegare una VNet tramite un gateway ExpressRoute e una connessione.
- Raccomandare gli annunci delle route e diagnosticare i percorsi mancanti.
- Individuare quando sono richiesti la crittografia o BFD e quale contributo offre ciascuno.
- Distinguere i guasti del provider, del circuito, del peering, del gateway, del routing e della sicurezza.
:::

## Riepilogo

- I peering sono domini di routing BGP distinti, ciascuno con la propria configurazione.
- L'accesso privato alle VNet richiede il peering privato e una connessione al gateway.
- Le route devono essere annunciate, apprese e selezionate lungo l'intero percorso.
- Quando richiesta, la crittografia richiede una progettazione esplicita e supportata.
- BFD può migliorare il rilevamento dei guasti, ma non fornisce un percorso alternativo.
- Risolvi i problemi in ordine, dallo stato del provider al comportamento dell'applicazione.
