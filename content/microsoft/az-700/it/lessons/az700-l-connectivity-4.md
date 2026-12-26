---
id: az700-l-connectivity-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: it
title: Architettura di Virtual WAN, SKU e servizi dell’hub
summary: Scegli un’architettura Virtual WAN e distribuisci gateway hub su larga scala, in base alle esigenze di connettività di filiali e cloud.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-about
  title: What is Azure Virtual WAN?
  checked: '2026-12-12'
  expect:
  - Azure Virtual WAN is a networking service that brings many networking
  - Connectivity automation from Virtual WAN Partner devices
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-site-to-site-portal
  title: Create a site-to-site connection using Virtual WAN
  checked: '2026-12-12'
  expect:
  - use Virtual WAN to connect to your resources
  - Create a virtual WAN Configure virtual hub Basic settings
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub?view=azure-cli-latest
  title: Azure CLI virtual hub reference
  checked: '2026-12-12'
  expect:
  - az network vhub list List virtual hubs. Extension GA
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
Un rivenditore gestisce 140 negozi, una forza lavoro da remoto e carichi di lavoro in diverse aree di Azure. Ogni negozio dispone di un’appliance SD-WAN gestita e il team di sicurezza vuole centralizzare l’ispezione del traffico selezionato. Il progetto attuale usa gateway VPN configurati singolarmente e numerose route gestite manualmente. Il team della piattaforma sta valutando Virtual WAN e deve decidere quale SKU, disposizione degli hub e capacità dei gateway soddisfino i requisiti del servizio.
:::

## Cosa devi sapere

### Virtual WAN è un’architettura di orchestrazione e transito

Azure Virtual WAN riunisce connettività delle filiali, VPN per utenti remoti, ExpressRoute, transito VNet, routing e servizi di sicurezza in un’architettura basata su hub. Una risorsa Virtual WAN è il contenitore globale del piano di controllo. Un hub virtuale è una struttura di rete regionale gestita da Microsoft che ospita gateway e un router dell’hub. Le reti virtuali e i siti delle filiali si connettono agli hub come spoke.

Virtual WAN è utile quando un’organizzazione ha bisogno di connettività gestita centralmente tra numerose filiali, utenti e reti Azure. Automatizza alcune parti del modello di connettività, ma non elimina la progettazione delle route, la pianificazione degli indirizzi, le dipendenze dai provider o i test operativi. Un hub non equivale a una VNet gestita dal cliente. Lo spazio di indirizzi dell’hub deve essere pianificato in modo da non entrare in conflitto con le reti connesse.

### Basic e Standard supportano architetture diverse

Basic è pensato per un’architettura VPN site-to-site limitata. Standard supporta le funzionalità Virtual WAN più ampie usate nei progetti di transito in produzione, inclusi più tipi di gateway, connettività VNet e routing avanzato dell’hub. Prima di scegliere uno SKU, verifica la matrice delle funzionalità aggiornata, perché la disponibilità dei singoli servizi può cambiare.

Il tipo di Virtual WAN è una decisione che riguarda l’intero ciclo di vita. Un progetto che richiede connettività VNet transitiva, integrazione con ExpressRoute, accesso per utenti remoti o routing avanzato dell’hub richiede in genere Standard. Non presumere che una WAN Basic possa offrire in seguito tutte le funzionalità Standard senza una migrazione. Decidi in base ai servizi richiesti e allo schema di connettività, non solo al numero di siti.

### Gli hub sono regionali e la capacità dei gateway è esplicita

Crea hub nelle aree di Azure in cui l’organizzazione necessita del transito di rete. Distribuisci in ogni hub i tipi di gateway necessari, ad esempio site-to-site VPN, point-to-site VPN o ExpressRoute. Un hub può ospitare più tipi di gateway. Ogni gateway ha una propria configurazione di unità di scalabilità e un proprio comportamento di capacità. Le unità di scalabilità non sono una misura universale condivisa tra i tipi di gateway, quindi usa le indicazioni di dimensionamento pertinenti al servizio specifico.

Stima il numero di filiali, la concorrenza degli utenti remoti, la velocità effettiva, il numero di route e il carico previsto in caso di failover. Un gateway dimensionato solo per l’utilizzo medio potrebbe non essere adeguato durante un incidente regionale. Considera il numero di tunnel VPN e le capacità dei dispositivi delle filiali connesse. La presenza di un gateway in un hub non rende raggiungibile ogni spoke finché non vengono configurate le associazioni, la propagazione e l’intento di routing.

### Scegli con attenzione i tipi di architettura e i servizi

La topologia Virtual WAN può essere organizzata attorno a un singolo hub o a più hub regionali. Un solo hub riduce il numero di strutture, ma crea un dominio di guasto e di distanza più ampio. Più hub possono avvicinare il transito ai carichi di lavoro e alle filiali, ma richiedono decisioni chiare sulle route e sui criteri tra hub.

L’insieme dei servizi può includere connettività VPN, ExpressRoute, transito VNet, Azure Firewall e appliance virtuali di rete di terze parti. Scegli i servizi in base ai flussi di traffico. Ad esempio, un negozio può connettersi tramite SD-WAN a un hub VPN, mentre una VNet applicativa di Azure si connette allo stesso hub per il transito. Se l’ispezione è obbligatoria, instrada il traffico pertinente attraverso il percorso del firewall o dell’NVA selezionato e verifica il routing di ritorno.

| Esigenza | Elemento di progettazione Virtual WAN | Domanda di progettazione |
| --- | --- | --- |
| Connettività tra filiali e Azure | Gateway VPN site-to-site o automazione del partner | Quanti siti e tunnel devono essere supportati? |
| Accesso per dipendenti remoti | Gateway point-to-site | Quali requisiti di autenticazione e capacità dei client sono previsti? |
| Accesso tramite circuito privato | Gateway ExpressRoute | Quali circuiti, aree e route sono necessari? |
| Transito VNet | Hub Standard e connessioni VNet | Quali spoke possono comunicare e attraverso quale percorso? |
| Ispezione centralizzata | Azure Firewall o integrazione NVA supportata | Quali prefissi di route devono attraversare l’ispezione? |
| Ripristino regionale | Più hub e percorsi alternativi testati | Cosa accade quando un hub o un’area non è disponibile? |

## Come funziona nella pratica

Il rivenditore inizia con due hub Virtual WAN Standard vicini alle principali aree di Azure. Il team di rete inventaria le sedi dei negozi, i tipi di dispositivi delle filiali, la concorrenza degli utenti, i prefissi delle applicazioni e le dipendenze regionali. Individua quali negozi usano l’automazione del partner e quali richiedono tunnel site-to-site configurati manualmente.

Il team della piattaforma crea la risorsa Virtual WAN e gli hub regionali con spazi di indirizzi non sovrapposti. Distribuisce i gateway VPN ed ExpressRoute necessari, scegliendo le unità di scalabilità in base alle indicazioni aggiornate sulla capacità e ai picchi misurati. Ogni VNet viene connessa all’hub previsto. Il team definisce quindi le associazioni e la propagazione delle route, affinché le route di negozi, VNet e utenti remoti siano visibili solo dove necessario.

Un foglio operativo può raccogliere il progetto:

```text
SKU WAN: Standard
Regione hub: North Europe, prefisso hub: 10.250.0.0/23
Connettività filiali: SD-WAN del partner verso gateway VPN site-to-site
Connettività Azure: VNet spoke connesse all’hub regionale
Ispezione: prefissi Internet ed east-west selezionati tramite NVA
Convalida: route filiale, route effettiva VNet, percorso di ritorno, failover
```

Questi indirizzi e le scelte dei servizi sono esempi, non comandi di distribuzione. Prima di creare risorse, il team verifica la disponibilità nell’area, la capacità dei prefissi dell’hub, le opzioni di scalabilità dei gateway, le autorizzazioni, le quote e la disponibilità dei provider. Realizza una filiale pilota e uno spoke di test, convalida il traffico in entrambe le direzioni, quindi procede con gruppi controllati. Il monitoraggio dovrebbe includere lo stato dei tunnel, le modifiche alle route, le metriche dei gateway e la raggiungibilità a livello applicativo.

### Esamina l’inventario degli hub con Azure CLI

Il gruppo di comandi Virtual WAN è fornito dall’estensione CLI virtual-wan. Elenca gli hub nel gruppo di risorse selezionato prima di confrontarli con il progetto regionale:

```bash
az network vhub list --resource-group rg-network --output table
```

Questo comando di inventario è di sola lettura. Verifica la regione e il prefisso degli indirizzi di ogni hub confrontandoli con il foglio di capacità e il record IPAM.

### Caso pratico: trasformare i requisiti dei negozi in test per gli hub

Il numero di 140 negozi del rivenditore non determina da solo la capacità. Raccogliere il numero di connessioni simultanee, la larghezza di banda prevista, la direzione del traffico, il posizionamento regionale dei workload e i flussi che devono attraversare l'ispezione centralizzata. Separare i requisiti del transito negozio-Azure dall'accesso degli utenti remoti, perché potrebbero usare servizi gateway e criteri diversi. Definire quali tabelle di routing dell'hub ricevono i prefissi dei negozi e quali prefissi dei workload possono apprendere; mantenere un confine esplicito per il traffico che non deve transitare verso un altro segmento. Associare ogni workload regionale all'hub previsto e identificare il comportamento delle route in caso di indisponibilità di una regione o di un percorso provider. Il team della piattaforma dovrebbe eseguire un pilot con negozi rappresentativi e un workload controllato, ispezionare le route effettive e registrare throughput e osservazioni di failover prima di espandere il progetto. Convalidare il percorso d'ispezione con traffico di test approvato e confermare che il traffico non selezionato segua la route documentata. Scala e SKU del gateway devono derivare da queste misure e dalle funzionalità richieste, non da una corrispondenza ipotizzata con il numero di negozi. In questo modo acquisti dispone di una decisione motivata e operations di una checklist di migrazione ripetibile.

:::predict Il rivenditore ha 140 negozi SD-WAN, workload in più regioni e l'esigenza di ispezionare centralmente alcuni flussi; molte route VPN mantenute manualmente stanno diventando difficili da gestire. Quale progettazione Virtual WAN deve convalidare il team?
Valutare Virtual WAN Standard con hub regionali e connettività VPN/SD-WAN adeguata, quindi definire le tabelle di routing e i percorsi di ispezione di sicurezza per i flussi selezionati. Dimensionare i gateway in base ai requisiti e testare la raggiungibilità negozio-workload e il comportamento d'ispezione prima di migrare i gateway configurati manualmente.
:::
```oca-lab
{
  "id": "az700-connectivity-4-vwan-hub-review",
  "type": "branch",
  "title": "Pianificare gli hub Virtual WAN per i negozi distribuiti",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "Il rivenditore ha 140 negozi SD-WAN, più regioni Azure e alcuni flussi da ispezionare centralmente. Qual è il primo passaggio di progettazione?",
      "choices": [
        {
          "label": "Creare un unico hub di grandi dimensioni e propagare tutte le route ovunque per ridurre l'amministrazione.",
          "verdict": "avoid",
          "outcome": "Una propagazione ampia può consentire traffico tra segmenti che i requisiti di sicurezza intendevano isolare.",
          "explain": "La centralizzazione deve includere confini di routing espliciti. Definire tabelle di routing e percorsi consentiti invece di presumere che una propagazione universale sia sicura."
        },
        {
          "label": "Mappare i prefissi dei negozi e dei workload, i requisiti di collegamento regionale, il traffico simultaneo e i flussi che richiedono ispezione.",
          "verdict": "best",
          "outcome": "Il piano degli hub si basa sui requisiti di connettività, segmentazione e capacità misurabile.",
          "explain": "Il solo numero di negozi non determina la scala dell'hub o la policy di routing. Inventariare i percorsi e i requisiti d'ispezione prima di scegliere SKU e capacità.",
          "next": "pilot"
        }
      ]
    },
    "pilot": {
      "prompt": "La disposizione dell'hub è pronta. Che cosa va dimostrato prima di migrare tutti i negozi?",
      "choices": [
        {
          "label": "Migrare prima tutti i negozi e usare i ticket di assistenza per scoprire errori di routing o lacune d'ispezione.",
          "verdict": "avoid",
          "outcome": "Un errore di routing o d'ispezione può interessare l'intero parco prima che il team abbia convalidato la progettazione.",
          "explain": "La piattaforma richiede un test controllato e rappresentativo prima di una migrazione ampia. Verificare raggiungibilità, segmentazione e failover durante un pilot."
        },
        {
          "label": "Eseguire un pilot su percorsi rappresentativi dei negozi e verificare route effettive, ispezione selezionata, throughput e failover verso la regione prevista.",
          "verdict": "best",
          "outcome": "Operations ha osservato prove dei percorsi di servizio e del comportamento di ripristino prima della migrazione estesa.",
          "explain": "Un pilot verifica che la configurazione corrisponda al routing effettivo e ai requisiti di sicurezza. Registrare i risultati rispetto al workload e agli obiettivi di failover dichiarati."
        }
      ]
    }
  }
}
```

:::warning Insidie comuni
- Scegliere Basic perché supporta un sito iniziale, per poi scoprire che servono funzionalità Standard. Mappa tutti i servizi previsti a breve termine prima della distribuzione.
- Considerare Virtual WAN un criterio di routing automatico. Configura e verifica le associazioni, la propagazione e l’intento di routing.
- Riutilizzare per un hub un intervallo VNet o locale. Riserva in IPAM un prefisso univoco per l’hub.
- Dimensionare i gateway basandosi solo sul numero di siti. Considera velocità effettiva, tunnel, concorrenza e domanda in caso di failover.
- Presumere che ogni funzionalità Virtual WAN sia disponibile in ogni area o SKU. Verifica la matrice di supporto aggiornata.
- Creare un unico hub di grandi dimensioni senza testare l’impatto di un guasto regionale. Definisci i percorsi di ripristino e mettili alla prova.
:::

:::exam-lens Argomenti d’esame
- Scegli Basic o Standard in base ai requisiti di connettività e routing.
- Abbina le esigenze di filiali, utenti remoti, circuiti privati e VNet ai servizi dell’hub.
- Scegli hub regionali e tipi di gateway adatti alla topologia.
- Valuta la scalabilità dei gateway in base ai requisiti di capacità specifici del servizio.
- Individua le esigenze di pianificazione degli indirizzi, progettazione delle route e resilienza regionale.
:::

## Riepilogo

- Virtual WAN centralizza la connettività attorno a una risorsa globale e a hub regionali.
- Standard supporta funzionalità di transito e routing in produzione più ampie rispetto a Basic.
- Gli hub ospitano servizi gateway e connettono reti Azure e delle filiali.
- La scalabilità del gateway dipende dal tipo di gateway e dal profilo di traffico effettivo.
- Indirizzamento, route, ispezione e failover restano attività di progettazione esplicite.
- Verifica la connettività pilota e convalida i percorsi di ritorno prima di ampliare la distribuzione.
