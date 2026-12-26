---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: it
title: Pubblicare un servizio con Azure Private Link service
summary: Crea un Private Link service lato provider dietro uno Standard Load Balancer, gestisci le approvazioni e pianifica la connessione dell’endpoint
  consumer.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
Una piattaforma finanziaria espone un’API di reporting utilizzata da applicazioni in diverse sottoscrizioni Azure. Al momento, il team del servizio pubblica un endpoint pubblico e condivide le chiavi di accesso con ogni consumer. Il reparto Sicurezza vuole che ciascun consumer si connetta tramite la propria rete virtuale e che il provider approvi ogni connessione. Devi progettare il lato provider con Azure Private Link service e spiegare il flusso di lavoro dell’endpoint privato lato consumer.
:::

## Informazioni necessarie

### Ruoli di consumer e provider

Azure Private Link offre connettività privata tra una rete virtuale consumer e un servizio supportato. Un endpoint privato è un’interfaccia di rete nella rete virtuale del consumer con un indirizzo IP privato. Rappresenta il servizio per i client in quella rete. È il consumer ad avviare la connessione. Il provider non ottiene una route generale verso la rete del consumer e la connessione procede in una sola direzione, dal consumer verso il servizio.

Per i servizi della piattaforma Azure, quando crea l’endpoint il consumer seleziona una risorsa supportata e la subrisorsa di destinazione. Per un servizio di proprietà della tua organizzazione o di un partner, il provider può pubblicare un Private Link service dietro uno Standard Load Balancer. I consumer creano endpoint privati usando l’ID risorsa o l’alias del servizio. Questo modello consente a reti consumer separate di raggiungere il provider senza effettuare il peering di ogni VNet consumer e senza esporre l’applicazione come servizio pubblico.

Un Private Link service non è la stessa risorsa di un endpoint privato. Il provider crea il servizio e controlla l’accettazione delle connessioni. Il consumer crea l’endpoint e ne controlla il posizionamento nella subnet locale e l’integrazione DNS. Mantieni separate queste responsabilità nei diagrammi e nelle procedure operative. Il provider deve condividere l’alias o l’URI della risorsa tramite un canale separato e definire chi può approvare le richieste. Il consumer deve verificare l’autenticità della destinazione prima di richiedere l’accesso.

### Creare il servizio provider

L’architettura standard lato provider colloca l’applicazione dietro uno Standard Load Balancer di Azure. Il Private Link service fa riferimento a una configurazione IP frontend di quel load balancer e usa una configurazione IP NAT proveniente da una subnet del provider. Dal punto di vista del servizio, il traffico consumer appare provenire dal pool di indirizzi NAT. L’applicazione deve quindi trattare quegli indirizzi di origine come parte del percorso Private Link service, senza presumere che l’indirizzo originale del client sia visibile nel backend.

Pianifica la capacità della subnet NAT e la titolarità degli indirizzi prima di creare il servizio. Microsoft consiglia di rendere disponibili nella subnet almeno otto indirizzi IP NAT per una distribuzione standard. Gli indirizzi NAT non sono gli indirizzi degli endpoint consumer. Sul lato provider servono per il traffico tradotto. Evita sovrapposizioni e non riutilizzarli senza criterio in progetti non correlati. Se il servizio viene distribuito con più configurazioni frontend o gestisce un volume elevato di connessioni, valuta i requisiti documentati di scalabilità e subnet per la topologia effettiva.

Dopo la creazione del servizio, Azure genera un alias globalmente univoco. Condividi questo alias o l’URI della risorsa con i consumer autorizzati. Configura con attenzione le autorizzazioni di visibilità e di approvazione automatica. Un servizio può consentire a sottoscrizioni specifiche di individuarlo o richiederlo, mentre l’approvazione determina se una connessione richiesta diventa utilizzabile. L’approvazione manuale è utile quando ogni tenant deve essere sottoposto a verifica. L’approvazione automatica può ridurre il lavoro operativo per un insieme fidato di sottoscrizioni, ma va limitata alle identità previste.

Il provider può esaminare le connessioni agli endpoint privati in ingresso e approvarle o rifiutarle. Un endpoint in stato in sospeso o rifiutato non può trasportare traffico applicativo. L’approvazione non equivale all’autorizzazione dell’applicazione. Dopo la connessione, l’applicazione deve comunque verificare le identità e usare token, certificati o altri controlli propri. La posizione nella rete privata non dimostra che un chiamante debba accedere ai dati finanziari.

### Pianificare l’endpoint consumer

Prima della distribuzione, scegli la VNet e la subnet in cui risiederà l’interfaccia di rete dell’endpoint. L’endpoint deve trovarsi nella stessa area e sottoscrizione della VNet. Controlla i criteri della subnet e la disponibilità di indirizzi. Ogni endpoint usa un indirizzo privato della subnet per tutto il suo ciclo di vita. Il servizio di destinazione può esporre più subrisorse, ad esempio un endpoint per uno specifico servizio di archiviazione. Selezionare la subrisorsa sbagliata può creare un’interfaccia di rete valida che però non raggiunge il componente applicativo previsto.

Il consumer fornisce un ID risorsa o un alias, una subrisorsa di destinazione, un metodo di connessione e, facoltativamente, un messaggio di richiesta. Se non dispone dei diritti per approvare la connessione sul lato provider, deve usare il flusso di approvazione manuale e includere nel messaggio un riferimento all’ambiente, al carico di lavoro e a un contatto. Verifica lo stato risultante della connessione. Solo una connessione approvata può essere usata per inviare traffico.

È possibile raggiungere un endpoint privato dalla relativa VNet, da VNet collegate tramite peering in modo appropriato e da ambienti locali connessi tramite VPN o ExpressRoute. Devono funzionare sia il routing di rete sia il DNS. Un indirizzo privato da solo non garantisce che il client risolva il nome host del servizio in quell’indirizzo. La lezione complementare tratta la configurazione DNS, che va comunque considerata fin dall’inizio nella progettazione dell’endpoint.

### Confrontare i modelli service endpoint e Private Link service

| Progettazione | Configurazione provider | Configurazione consumer | Risultato di rete |
| --- | --- | --- | --- |
| Accesso privato a Azure PaaS | Risorsa Azure supportata | Endpoint privato verso la risorsa e la subrisorsa | Interfaccia IP privata nella VNet consumer |
| Servizio condiviso dell’organizzazione | Standard Load Balancer e Private Link service | Endpoint privato tramite alias o ID risorsa | Percorso privato dal consumer al servizio provider |
| Service endpoint | Service endpoint abilitato sulla subnet e firewall del servizio aggiornato | Nessuna NIC endpoint o approvazione del provider | L’identità della VNet raggiunge l’endpoint pubblico del servizio attraverso la rete Azure |
| Peering VNet | Spazi di indirizzi VNet e criteri di peering | Relazione di peering in entrambe le reti | Raggiungibilità a livello di rete tra le VNet collegate |

Usa un Private Link service quando il provider deve esporre privatamente il proprio servizio a molte VNet consumer con connessioni indipendenti. Usa i service endpoint quando il requisito riguarda l’accesso a un servizio Azure supportato, controllato tramite l’identità della subnet, e non richiede un endpoint IP privato. Usa il peering per la connettività da rete a rete quando è previsto un accesso instradato più ampio. Questi modelli risolvono problemi diversi di attendibilità e routing.

## Come funziona nella pratica

Il provider finanziario dispone di `vnet-provider` e di un’applicazione dietro lo Standard Load Balancer `slb-reporting`. L’applicazione è in ascolto sulla porta backend del load balancer. Il provider crea un Private Link service usando il frontend previsto del load balancer e una subnet NAT dedicata. Il team assegna un numero sufficiente di indirizzi NAT, verifica che non si sovrappongano alle route del provider e configura il servizio in modo che le nuove connessioni dei tenant richiedano un’approvazione manuale.

Il proprietario del servizio copia l’alias generato nel ticket di onboarding del consumer. L’ingegnere consumer verifica l’alias attraverso il canale autorizzato del provider, crea un endpoint privato in `vnet-finance-app`, seleziona la subrisorsa di destinazione documentata e fornisce un messaggio di richiesta come `finance-prod reporting API change 1842`. Prima di approvare, il provider controlla la sottoscrizione, il richiedente e l’ambiente previsto. Entrambi i team attendono che lo stato della connessione diventi approvato e che il provisioning dell’endpoint sia completato.

Il provider convalida l’integrità del backend e l’autorizzazione dell’applicazione. Il consumer verifica la risoluzione dei nomi e apre l’API usando il normale nome host del servizio. Non sostituisce il nome host con un indirizzo IP codificato, perché questo aggirerebbe il failover basato su DNS e il comportamento dei certificati rispetto ai nomi. Il test del consumer deve essere eseguito dalla VNet o da una rete connessa che possa instradare il traffico verso l’endpoint privato.

Un buon verbale di accettazione contiene l’ID risorsa dell’endpoint, la risorsa di destinazione, la subrisorsa, l’IP privato, il risultato DNS, lo stato di approvazione, l’intervallo NAT del provider e una richiesta applicativa autenticata riuscita. Contiene anche un test negativo che dimostra che un endpoint non approvato non può connettersi. Il provider monitora le richieste di connessione e rifiuta quelle obsolete o non riconosciute. Quando un consumer viene dismesso, entrambi i team coordinano la rimozione dell’endpoint e la pulizia della connessione.

Un semplice schema di rete è:

```text
App consumer -> IP endpoint privato consumer -> infrastruttura Private Link
             -> IP NAT del provider -> Standard Load Balancer -> istanze del servizio
```

Le frecce indicano la direzione della connessione. Non significano che il provider possa avviare una sessione verso la VNet del consumer. Se un revisore della sicurezza richiede l’indirizzo di origine originale del consumer nel backend, spiega il comportamento NAT lato provider e usa l’identità dell’applicazione o un altro segnale di identità del client supportato per l’attribuzione.

:::predict Un private endpoint consumer ha un IP privato e il client risolve il nome del servizio verso quell'indirizzo, ma lo stato della connessione provider è ancora Pending. Il team applicativo deve prima analizzare il listener del servizio?
Verificare innanzitutto con entrambi i proprietari l'approvazione lato provider e il provisioning dell'endpoint. Un'approvazione in attesa significa che la connessione non è ancora utilizzabile, anche se il consumer ha un'interfaccia di rete e una risposta DNS. Confermare tramite il canale approvato la risorsa, la subscription e l'ambiente previsto della richiesta. Dopo l'approvazione, testare la richiesta applicativa autenticata e conservare lo stato della connessione come evidenza di accettazione.
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "Verificare l'approvazione del provider e l'autorizzazione del consumer",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Il consumer endpoint ha un IP privato e il DNS risolve il nome, ma la connessione provider è Pending. Che cosa devono verificare prima i responsabili dell'onboarding?",
      "choices": [
        {
          "label": "Confermare con il provider la risorsa di destinazione e la subscription, ottenere l'approvazione e attendere che la connessione diventi provisioned.",
          "verdict": "best",
          "outcome": "La connessione supera il confine di approvazione previsto dal provider prima che inizino i test applicativi.",
          "explain": "Il provider controlla la pubblicazione del servizio e l'accettazione della connessione. L'interfaccia di rete del consumer e la risposta DNS non dimostrano che la connessione al servizio sia utilizzabile.",
          "next": "second"
        },
        {
          "label": "Sostituire l'endpoint con una route pubblica così l'applicazione può raggiungere subito il servizio.",
          "verdict": "avoid",
          "outcome": "Il consumer aggira la connessione privata prevista mentre la richiesta al provider rimane irrisolta.",
          "explain": "Una richiesta Pending non è una connessione approvata. Confermare la risorsa di destinazione e il richiedente tramite il canale approvato, poi attendere approvazione e provisioning del provider."
        }
      ]
    },
    "second": {
      "prompt": "La connessione è Approved e la richiesta API raggiunge il servizio, che restituisce un errore di autorizzazione. Che cosa devono controllare poi entrambi i team?",
      "choices": [
        {
          "label": "Approvare tutte le richieste consumer in attesa perché la connettività IP privata dimostra che i client sono affidabili.",
          "verdict": "avoid",
          "outcome": "Consumer non verificati potrebbero ottenere un percorso mentre l'errore di autorizzazione applicativa resta irrisolto.",
          "explain": "La posizione di rete privata non stabilisce identità o autorizzazione del chiamante. Approvare solo la connessione prevista e applicare separatamente l'autorizzazione applicativa."
        },
        {
          "label": "Esaminare la decisione di identità e autorizzazione dell'applicazione per la richiesta; lasciare invariato il percorso del private endpoint.",
          "verdict": "best",
          "outcome": "I team separano la connettività di rete dalla decisione di accesso applicativo al servizio.",
          "explain": "Private Link fornisce connettività privata, non autorizzazione applicativa. Verificare identità del chiamante e autorizzazioni del servizio senza ampliare l'accesso di rete."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- Chiamare endpoint privato la risorsa del provider. Il provider pubblica un Private Link service; il consumer crea l’endpoint privato.
- Usare un Basic Load Balancer nell’architettura standard del Private Link service. Il percorso del servizio documentato richiede uno Standard Load Balancer.
- Trattare gli IP NAT come indirizzi degli endpoint consumer. Sono indirizzi di origine tradotti sul lato provider.
- Dimenticare che l’approvazione in sospeso blocca il traffico. Verifica lo stato della connessione su entrambi i lati.
- Presumere che il provider possa avviare connessioni verso i consumer. È il consumer ad avviare la connessione unidirezionale.
- Usare la connettività privata come unico controllo di autorizzazione. Applica anche l’identità dell’applicazione e il principio del privilegio minimo.
:::

:::exam-lens Argomenti d’esame
- Distinguere il Private Link service lato provider dall’endpoint privato lato consumer.
- Individuare lo Standard Load Balancer e la subnet NAT del provider nell’architettura standard del servizio.
- Usare l’alias o l’ID risorsa e la subrisorsa di destinazione corretta per la connessione consumer.
- Interpretare gli stati di connessione in sospeso, approvata, rifiutata e disconnessa.
- Scegliere Private Link service, service endpoint o peering VNet in base all’ambito richiesto e al confine di attendibilità.
:::

## Riepilogo

- Private Link service consente a un provider di offrire privatamente il proprio servizio alle VNet consumer.
- Una distribuzione standard usa uno Standard Load Balancer e una configurazione IP NAT lato provider.
- I consumer creano endpoint privati e avviano connessioni usando un ID risorsa o un alias.
- Il provider controlla l’approvazione delle richieste, mentre l’applicazione continua a gestire l’autorizzazione degli utenti.
- Pianifica la capacità degli indirizzi, la subrisorsa di destinazione, il routing e il DNS prima della distribuzione in produzione.
