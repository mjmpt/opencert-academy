---
id: az700-l-connectivity-3
exam: az-700
lang: it
title: Modelli di circuito ExpressRoute, dimensionamento e resilienza
summary: Associare un requisito di connettività privata a un modello ExpressRoute,
  a un livello di circuito e a un progetto resiliente.
---

## Scenario

Un ospedale regionale sta trasferendo ad Azure i propri sistemi di pianificazione degli appuntamenti dei pazienti. Il team di rete ha bisogno di connettività privata prevedibile da due centri dati, di accesso ad Azure in un’altra regione geopolitica per il ripristino e di un progetto in grado di resistere a un’interruzione del provider o del punto di peering. Il team acquisti ha ricevuto preventivi per ExpressRoute Local, Standard, Premium ed ExpressRoute Direct, ma questi nomi descrivono decisioni diverse.

## Cosa occorre sapere

### I modelli di connettività descrivono il punto di consegna del provider

Un circuito ExpressRoute è una connessione logica di livello 3 tra una rete del cliente e Microsoft, tramite un provider di connettività o un modello diretto supportato. Il circuito non è un cavo fisico che Azure installa nel centro dati. Si seleziona un modello di connettività in base al punto in cui il perimetro del cliente incontra la rete Microsoft e a quale parte fornisce la connessione incrociata.

Le configurazioni comuni dei provider includono una VPN IP any-to-any, Ethernet punto-punto e una connessione incrociata virtuale tramite un punto di interscambio in una struttura di colocation. In ogni caso, il provider deve supportare la località ExpressRoute richiesta e la larghezza di banda del circuito. Il provider configura il proprio lato, mentre Azure espone la risorsa circuito e la relativa chiave del servizio. Una chiave del servizio identifica il circuito per il provisioning. Non è una password e non deve essere considerata una credenziale di sicurezza.

ExpressRoute Direct è un modello di consegna diverso. Il cliente si connette a Microsoft in un punto di peering supportato usando porte dedicate. Direct può supportare una capacità aggregata maggiore e offre al cliente più controllo sulla creazione dei circuiti sulla porta. Inoltre, trasferisce al cliente maggiori responsabilità operative, tra cui connettività fisica, utilizzo delle porte e pianificazione della ridondanza. Una porta Direct non sostituisce la verifica della disponibilità regionale o delle opzioni di larghezza di banda esatte nella documentazione aggiornata.

### Separare il livello del circuito dalla sua larghezza di banda

La larghezza di banda del circuito è la capacità configurata condivisa tra i peering abilitati su quel circuito. Non significa che ogni peering riceva indipendentemente l’intera capacità. Il throughput delle applicazioni può essere inferiore a causa dell’overhead dei protocolli, della capacità del gateway, dei limiti locali, della limitazione del provider o del carico sul circuito condiviso.

Il livello SKU controlla la copertura geografica e le funzionalità correlate. Local è pensato per la connettività a una regione di Azure associata alla località ExpressRoute vicina. Standard fornisce connettività all’interno della regione geopolitica associata al punto di peering. Premium estende la copertura oltre i confini geopolitici e supporta un limite di route più elevato. Queste scelte non creano un circuito fisico aggiuntivo. Se il progetto richiede copertura tra regioni, selezionare il livello appropriato e verificare la regione di destinazione e il supporto dei servizi prima dell’implementazione.

ExpressRoute Direct non è semplicemente un livello superiore. Direct descrive il modello di connessione fisica. Local, Standard e Premium descrivono la copertura del circuito. Non selezionare Direct solo perché un carico di lavoro richiede connettività tra aree geografiche e non presumere che Premium garantisca diversità fisica.

### Distinguere la ridondanza integrata dalla resilienza del sito

Un circuito ExpressRoute dispone di connessioni ridondanti ai router perimetrali Microsoft nel punto di peering. Questo protegge dal guasto di un singolo dispositivo perimetrale Microsoft. Non protegge da un’interruzione del provider, dalla perdita del router del cliente, da un problema nell’edificio o dalla perdita del punto di peering. Un singolo circuito, quindi, non equivale a un progetto di ripristino di emergenza end-to-end.

Per i carichi di lavoro con requisiti di alta disponibilità, valutare un secondo circuito in una località ExpressRoute diversa, un percorso tramite un altro provider, apparati perimetrali del cliente diversificati e percorsi indipendenti di alimentazione o tra edifici. Microsoft consiglia due circuiti in due punti di peering per ottenere la massima resilienza. Un percorso VPN separato può fornire anche una route di backup, ma la sua capacità e il comportamento del routing devono essere inclusi nel piano di ripristino. Un circuito ridondante che condivide la stessa canalizzazione o lo stesso punto di aggregazione del provider potrebbe non offrire l’indipendenza fisica prevista.

### Global Reach, FastPath e Direct risolvono problemi diversi

Global Reach collega le sedi del cliente tramite circuiti ExpressRoute, consentendo al traffico di passare tra siti locali sulla rete Microsoft. Non significa che ogni rete virtuale Azure venga connessa automaticamente e non aumenta di per sé la larghezza di banda del circuito.

FastPath è un’opzione per determinate connessioni gateway ExpressRoute. Consente al traffico idoneo di raggiungere le risorse della rete virtuale senza attraversare il percorso dati del gateway della rete virtuale. Verificare gli SKU del gateway supportati, la configurazione del circuito e i limiti della funzionalità prima di farvi affidamento. Non elimina la necessità di una connessione gateway e non rende idonea ogni route.

ExpressRoute Direct fornisce al cliente porte dedicate verso Microsoft. Non è la funzionalità che unisce due reti locali: il caso d’uso corrispondente è Global Reach. Premium è il livello da valutare per la copertura tra aree geografiche, mentre i circuiti ridondanti in località separate affrontano la resilienza rispetto alla perdita di una località.

| Requisito | Scelta di progetto da valutare | Cosa non garantisce |
| --- | --- | --- |
| Regione di Azure vicina e modello di trasferimento dati locale | Livello circuito Local in una località supportata | Resilienza alla perdita della località |
| Copertura tra regioni nella stessa area geopolitica | Livello Standard | Copertura oltre i confini geopolitici |
| Copertura oltre i confini geopolitici | Livello Premium e requisiti relativi al limite di route | Diversità di percorsi fisici aggiuntiva |
| Unire due siti del cliente tramite Microsoft | Global Reach su circuiti idonei | Connettività VNet Azure autonoma |
| Evitare il percorso dati del gateway per il traffico idoneo | Supporto e prerequisiti di FastPath | Connettività universale senza gateway |
| Consegna su porta dedicata ad alta capacità | ExpressRoute Direct | Ripristino di emergenza automatico |
| Resistere alla perdita del punto di peering | Circuiti indipendenti in località diverse | Indipendenza se i percorsi del provider convergono |

### Pianificare routing e copertura dei servizi

ExpressRoute usa il Border Gateway Protocol per scambiare route dinamicamente. Il percorso di peering privato viene usato per gli spazi di indirizzi delle reti virtuali Azure. Il peering Microsoft è destinato ai servizi pubblici Microsoft supportati e richiede una propria pianificazione del routing e degli indirizzi. Scegliere solo i peering pertinenti al requisito. Abilitare il peering Microsoft non rende disponibile tramite quel peering una route privata VNet.

Il provider, il livello del circuito e il punto di peering limitano le destinazioni raggiungibili dal traffico. L’architettura dovrebbe elencare i prefissi di origine, i prefissi di destinazione, le route annunciate e i percorsi di failover previsti. Verificare che gli spazi di indirizzi non si sovrappongano alle reti connesse. BGP non può rendere sicuri prefissi sovrapposti ambigui. Per un progetto di ripristino, documentare quale route viene ritirata quando un circuito si guasta e quale percorso alternativo dovrebbe subentrare.

## Come funziona nella pratica

L’ospedale ha un centro dati primario vicino a una località ExpressRoute supportata e un centro dati di ripristino in un’area metropolitana diversa. I carichi di lavoro Azure vengono eseguiti in due regioni. La revisione parte dai requisiti, non da una supposizione sullo SKU.

1. Elencare le regioni Azure e i servizi Microsoft che ogni sito deve raggiungere. Indicare se il traffico deve attraversare un confine geopolitico.
2. Chiedere ai provider quali punti di peering e percorsi fisici possono fornire da ciascun sito. Richiedere prove della diversità dei percorsi, non soltanto due sessioni BGP.
3. Stimare il traffico di picco in entrambe le direzioni. Includere picchi di replica, backup, carico di failover e crescita. Confrontare la stima con la capacità del circuito e il throughput del gateway.
4. Selezionare Local, Standard o Premium in base al requisito di copertura geografica. Valutare Direct solo se il modello di consegna e operativo richiede porte dedicate.
5. Posizionare due circuiti in punti di peering separati per il percorso ad alta criticità. Quando possibile, usare percorsi distinti del provider e del perimetro del cliente.
6. Definire il peering privato, gli annunci BGP, l’autenticazione e i filtri di route insieme a entrambi i team di rete. Verificare che ciascun lato annunci solo i prefissi previsti.
7. Testare il ritiro di un circuito durante una finestra di modifica pianificata. Registrare la convergenza, l’impatto sulle applicazioni e la route che trasporta il traffico dopo il failover.

Un breve documento di progetto potrebbe essere simile a questo:

```text
Primary: ER circuit at location A, Premium, private peering
Recovery: ER circuit at location B, Premium, private peering
Provider paths: physically diverse, verified by provider
Azure regions: West Europe and East US
On-premises prefixes: 10.40.0.0/16, 10.52.0.0/16
Failover test: withdraw primary customer BGP session, observe recovery route
```

L’elenco dei prefissi è illustrativo. Sostituirlo con prefissi non sovrapposti approvati dal piano IP aziendale. Il progetto è incompleto finché i responsabili non concordano annunci delle route, capacità del circuito, scelta del gateway, responsabilità del provider e criteri di accettazione del failover.

### Esaminare l’inventario dei circuiti con Azure CLI

Usare l’operazione CLI di sola lettura per elencare i circuiti pianificati e confrontarli con l’inventario della sottoscrizione. Il comando non crea né modifica risorse.

```bash
az network express-route list --resource-group rg-network --output table
```

Sostituire il gruppo di risorse con l’ambiente approvato. Confrontare nomi dei circuiti, località, livelli e stati del provider con il documento di progetto. Questo controllo è uno degli elementi della revisione, non una prova che i percorsi del provider siano fisicamente diversificati.

## Errori comuni

- Considerare le due connessioni al perimetro Microsoft in un circuito una protezione contro un’interruzione del provider o del sito. Se il requisito include questi guasti, usare località separate e percorsi diversificati.
- Confondere Premium con ExpressRoute Direct. Premium è un livello di copertura; Direct è un modello di connettività fisica.
- Presumere che la larghezza di banda del circuito sia disponibile per intero a ogni peering. È condivisa e il throughput end-to-end è soggetto ad altri vincoli.
- Selezionare un livello basandosi solo sul nome di una regione. Verificare la località di peering, le regioni Azure associate e i confini geografici nella documentazione aggiornata.
- Abilitare Global Reach quando il requisito effettivo è l’accesso a una VNet. Global Reach collega siti del cliente; l’accesso alla VNet usa il peering del circuito e una connessione gateway.
- Definire resiliente un circuito perché dispone di sessioni BGP ridondanti. Convalidare i percorsi indipendenti del provider, del perimetro del cliente e del sito.

## Argomenti d’esame

- Scegliere tra i modelli di connettività del provider ed ExpressRoute Direct in base al requisito di consegna.
- Distinguere la copertura di Local, Standard e Premium.
- Associare Global Reach e FastPath ai rispettivi casi d’uso.
- Progettare la resilienza tramite circuiti separati e punti di peering distinti.
- Tenere conto della larghezza di banda condivisa del circuito, del routing BGP e della pianificazione dei prefissi.

## Riepilogo

- ExpressRoute è una connessione privata di livello 3 fornita tramite un provider o con consegna Direct.
- Il livello del circuito definisce la copertura; la larghezza di banda del circuito definisce la capacità condivisa.
- La ridondanza integrata dei dispositivi perimetrali non copre ogni dominio di guasto.
- Località separate e percorsi indipendenti sono fondamentali per ottenere la massima resilienza.
- Global Reach, FastPath e Direct rispondono a esigenze architetturali distinte.
- Documentare i prefissi annunciati e testare il failover in condizioni controllate.
