---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: it
title: Usare Route Server e NAT Gateway per esigenze di rete distinte
summary: Scambiare route in modo dinamico con NVA supportate e fornire una traduzione dell’indirizzo sorgente in uscita gestita per subnet selezionate.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
Un’azienda multimediale gestisce due appliance virtuali di rete nell’hub che scambiano route con i workload di Azure. Si avvicina una finestra di manutenzione e il team di rete vuole smettere di gestire route statiche su ogni appliance. Una subnet applicativa separata richiede indirizzi sorgente in uscita prevedibili per una allowlist del fornitore. Devi decidere dove si inserisce Azure Route Server e se NAT Gateway risolve il secondo requisito.
:::

## Informazioni da conoscere

### Azure Route Server scambia route

Azure Route Server è un servizio gestito che abilita il routing dinamico tra un’appliance virtuale di rete e una rete virtuale di Azure. Usa il Border Gateway Protocol (BGP) per scambiare route con appliance virtuali di rete supportate. L’appliance annuncia i prefissi a Route Server, che può annunciare all’appliance le route della rete virtuale di Azure. Questo riduce la necessità di gestire manualmente gli elenchi di route sull’appliance quando cambiano i prefissi delle reti connesse.

Route Server è un servizio di scambio delle route del control plane. Non ispeziona i pacchetti, non filtra il traffico, non fornisce la traduzione per l’uscita su Internet e non sostituisce un firewall. L’NVA resta responsabile dell’inoltro e di qualsiasi criterio di sicurezza. Una route appresa tramite BGP può influire sull’insieme di route, ma il data plane richiede comunque un next hop valido, l’inoltro dell’appliance e una selezione delle route della subnet compatibile.

Una progettazione comune colloca Route Server e le NVA in una VNet hub. L’appliance stabilisce il peering con Route Server usando BGP. La progettazione deve tenere conto della configurazione BGP supportata dal fornitore dell’appliance e dei requisiti di distribuzione di Azure Route Server. La distribuzione richiede una subnet dedicata denominata AzureRouteServerSubnet, con dimensionamento degli indirizzi e vincoli del servizio richiesti. Non collocare workload non correlati in questa subnet. Verifica i requisiti di distribuzione correnti prima di allocare lo spazio di indirizzamento dell’hub.

Route Server è utile quando un’NVA deve apprendere dinamicamente le route della VNet di Azure oppure Azure deve apprendere le route annunciate dall’NVA. Non è automaticamente necessario per ogni progettazione hub-and-spoke. Per una topologia piccola e fissa, gli UDR possono essere più semplici. Una topologia dinamica con prefissi o appliance che cambiano può trarre vantaggio dallo scambio di route, a condizione che l’NVA supporti il comportamento BGP richiesto.

### NAT Gateway fornisce la traduzione dell’indirizzo sorgente in uscita

Azure NAT Gateway è un servizio gestito per la connettività in uscita di una subnet. Fornisce la traduzione degli indirizzi di rete sorgente per i flussi in uscita e usa indirizzi IP pubblici associati o un prefisso IP pubblico come indirizzo sorgente esterno. È utile quando un servizio esterno richiede un insieme stabile di indirizzi sorgente per l’inserimento in una allowlist. L’associazione alla subnet determina quale traffico dei workload usa NAT Gateway.

NAT Gateway non accetta connessioni in ingresso non richieste. Non è un load balancer, un firewall per il traffico in ingresso o un sostituto di un gateway VPN. Inoltre non seleziona route arbitrarie attraverso un’NVA. Il routing e la traduzione in uscita sono decisioni correlate ma distinte: una route determina il next hop, mentre NAT Gateway fornisce la traduzione in uscita per il traffico supportato proveniente dalla subnet a cui è associato.

Un NAT Gateway può usare più indirizzi IP pubblici o un prefisso per fornire capacità SNAT in uscita. In questo modo l’insieme degli indirizzi sorgente esterni è esplicito, ma il partner che li utilizza deve consentire tutti gli indirizzi assegnati. Se la stabilità degli indirizzi è importante, evita di fare affidamento su un indirizzo che il team potrebbe scollegare in seguito. Documenta la responsabilità e aggiorna le allowlist dei partner prima di modificare le risorse IP pubbliche associate.

Quando una subnet ha più meccanismi di uscita, determina quale governa il flusso. Azure documenta NAT Gateway come metodo di uscita preferito quando è associato a una subnet. Non dedurre il percorso effettivo basandoti solo su un diagramma. Controlla le tabelle di routing, le associazioni delle subnet, i requisiti del firewall e l’indirizzo sorgente osservato dalla destinazione. Se i criteri richiedono un’ispezione centralizzata, invia il traffico attraverso l’architettura firewall prevista e verifica se NAT Gateway debba trovarsi nella subnet del workload o in un altro punto di uscita.

### Scegli in base al problema di inoltro

Route Server gestisce lo scambio dinamico di route tra Azure e un’NVA. NAT Gateway gestisce la traduzione dell’indirizzo sorgente in uscita e lo SNAT scalabile. Un firewall gestisce l’ispezione e il filtraggio dei criteri. Un gateway VPN o ExpressRoute fornisce connettività privata verso reti esterne. Questi servizi possono coesistere, ma nessuno va scelto solo perché nel requisito compare la parola rete.

| Requisito | Servizio o funzionalità adatta | Cosa non fa |
| --- | --- | --- |
| Scambiare dinamicamente route con un’NVA | Azure Route Server con BGP | Non ispeziona i pacchetti né traduce gli indirizzi sorgente |
| Fornire a una subnet indirizzi sorgente pubblici in uscita prevedibili | NAT Gateway con risorse IP pubbliche | Non accetta nuovi flussi in ingresso né filtra il traffico delle applicazioni |
| Ispezionare e consentire o negare il traffico | Firewall o NVA configurata | Non annuncia automaticamente ogni route senza una configurazione di routing |
| Raggiungere privatamente una rete di sede | Gateway VPN o ExpressRoute | Non fornisce un pool SNAT generico per l’accesso a Internet |

## Come funziona nella pratica

L’azienda multimediale usa 10.50.0.0/16 per la rete hub e le reti dei workload. Il fornitore dell’NVA supporta BGP e annuncia una route di riepilogo per la filiale. Gli ingegneri distribuiscono Route Server nella subnet dedicata a Route Server dell’hub, configurano il peer BGP dell’appliance e verificano che i prefissi Azure e della filiale previsti siano visibili su entrambi i lati. Poi esaminano le route effettive sulla NIC di un workload di prova per confermare quale next hop viene selezionato per una destinazione della filiale.

L’applicazione in uscita ha un requisito diverso. Il fornitore accetta traffico solo da un indirizzo sorgente pubblico approvato. Il team crea un IP pubblico Standard o un prefisso IP pubblico, crea un NAT Gateway, associa la risorsa dell’indirizzo e associa NAT Gateway alla subnet applicativa. Un test controllato dall’applicazione conferma l’indirizzo sorgente pubblico osservato dal fornitore. Prima di spostare i workload di produzione, il team registra il valore nel ticket della allowlist.

Un flusso di lavoro CLI può creare le risorse NAT Gateway. I nomi e l’area geografica devono corrispondere al piano di distribuzione:

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

L’ingegnere convalida le associazioni delle risorse nel portale ed esegue un test di una connessione reale in uscita. La creazione di NAT Gateway non dimostra che la subnet corretta lo usi, che i criteri del firewall consentano la connessione o che la allowlist di terze parti sia stata aggiornata. Ognuno di questi aspetti richiede una verifica di accettazione separata.

Per Route Server, verifica lo stato del peering BGP e le route annunciate sull’NVA. Poi esamina le route apprese da Azure e quelle effettive per una VM nella subnet prevista. Se la route è presente ma il traffico non funziona, controlla l’inoltro dell’NVA e i criteri del firewall invece di modificare ripetutamente BGP. Se un UDR statico sostituisce la route appresa prevista, rivedi consapevolmente la progettazione delle route e verifica di nuovo anche la direzione di ritorno.

Il record della modifica deve distinguere le evidenze del control plane da quelle del data plane. Una sessione BGP in stato stabilito dimostra un’adiacenza di routing, non la raggiungibilità dell’applicazione. Un’associazione NAT Gateway dimostra la configurazione della subnet, non che una connessione dell’applicazione riesca. Durante la finestra di modifica, acquisisci gli output delle route, i log dell’appliance e l’indirizzo di uscita osservato, così da avere una situazione di riferimento chiara per il rollback.

:::predict Due NVA dell'hub scambiano route BGP con Azure e una subnet workload necessita di un indirizzo sorgente in uscita stabile per una allowlist del fornitore. Quali servizi rispondono ai due requisiti distinti?

Usare Azure Route Server per scambiare dinamicamente route con gli NVA compatibili con BGP, quindi verificare le route apprese ed effettive. Usare un NAT Gateway con la risorsa IP pubblica approvata per l'indirizzo sorgente in uscita della subnet workload. Route Server non è un'appliance d'inoltro dei pacchetti e NAT Gateway non fornisce connettività in ingresso né sostituisce la policy del firewall.
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "Associare lo scambio di route e l'identità in uscita all'esigenza",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "Il NVA dell'hub supporta BGP e il team vuole smettere di mantenere route statiche su ogni appliance. Che cosa dovrebbe valutare?",
      "choices": [
        {
          "label": "Distribuire Azure Route Server nella subnet dedicata, configurare il peer BGP e verificare i prefissi annunciati e appresi.",
          "verdict": "best",
          "outcome": "Lo scambio di route può essere controllato sia dall'appliance sia dalle evidenze di route di Azure.",
          "explain": "Route Server scambia route; il NVA continua a inoltrare i pacchetti e applica la propria policy.",
          "next": "egress"
        },
        {
          "label": "Usare NAT Gateway per distribuire alle workload Azure le route BGP del NVA.",
          "verdict": "avoid",
          "outcome": "Il requisito di scambio delle route rimane irrisolto.",
          "explain": "NAT Gateway fornisce la traduzione della sorgente in uscita e non è un servizio di scambio di route BGP."
        }
      ]
    },
    "egress": {
      "prompt": "Una subnet separata necessita di un indirizzo sorgente pubblico prevedibile per una allowlist del fornitore. Quale configurazione deve convalidare il responsabile?",
      "choices": [
        {
          "label": "Associare un NAT Gateway e il relativo IP pubblico Standard o prefisso approvato alla subnet applicativa, quindi confermare l'indirizzo egress osservato.",
          "verdict": "best",
          "outcome": "Il fornitore può aggiungere alla allowlist l'indirizzo sorgente effettivamente usato dalla subnet.",
          "explain": "L'associazione della risorsa e un controllo outbound controllato verificano l'identità egress configurata."
        },
        {
          "label": "Affidarsi a Route Server per rendere stabile l'indirizzo sorgente in uscita della subnet.",
          "verdict": "avoid",
          "outcome": "Il solo scambio di route non soddisfa il requisito dell'indirizzo egress.",
          "explain": "Route Server scambia route; non fornisce la traduzione della sorgente NAT."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- Considerare Route Server un’appliance di inoltro dei pacchetti. L’NVA continua a inoltrare il traffico e ad applicare i propri criteri.
- Distribuire Route Server senza verificare i requisiti della subnet dedicata. Riserva lo spazio di indirizzamento corretto prima che l’hub sia troppo affollato.
- Scegliere Route Server per un insieme piccolo e statico di route che gli UDR possono gestire chiaramente. Scegli il servizio in base alla frequenza delle modifiche alle route e alla responsabilità operativa.
- Aspettarsi che NAT Gateway fornisca connettività in ingresso. Serve per i flussi in uscita e la traduzione dell’indirizzo sorgente.
- Supporre che NAT Gateway sostituisca un firewall o imponga il passaggio del traffico attraverso l’ispezione. Verifica separatamente il percorso di routing e quello dei criteri.
- Aggiornare una allowlist del partner con un solo indirizzo quando NAT Gateway può usare un insieme di indirizzi. Coordina tutti gli indirizzi pubblici associati.
:::

:::exam-lens Obiettivi d’esame
- Identificare lo scambio di route BGP tra un’NVA e Azure come caso d’uso di Route Server.
- Distinguere lo scambio dinamico di route dall’ispezione e dall’inoltro dei pacchetti.
- Scegliere NAT Gateway quando una subnet richiede connettività in uscita gestita e indirizzi sorgente pubblici noti.
- Escludere NAT Gateway per l’accesso in ingresso non richiesto o il filtraggio del firewall.
- Verificare separatamente l’apprendimento delle route, le route effettive, l’associazione alla subnet e il percorso di ritorno.
:::

## Riepilogo

- Route Server scambia route con NVA supportate usando BGP.
- L’NVA continua a inoltrare i pacchetti e ad applicare i propri criteri.
- NAT Gateway fornisce la traduzione gestita dell’indirizzo sorgente in uscita per una subnet associata.
- NAT Gateway non fornisce accesso in ingresso né sostituisce i controlli di ispezione.
- Convalida separatamente la configurazione del control plane e il comportamento del traffico reale.
