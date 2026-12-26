---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: it
title: Integrare gli endpoint privati con DNS e reti ibride
summary: Pianificare DNS privato, inoltro del resolver, route e accesso da reti locali agli endpoint privati, mantenendo i nomi host dei servizi.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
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
Un produttore ha un endpoint privato per un account Azure Storage nella VNet di produzione. Un sistema di build on-premises raggiunge Azure tramite peering privato ExpressRoute, ma dalla rete di build il nome host dello storage continua a risolversi in un indirizzo pubblico. Il team di sicurezza blocca l’accesso pubblico, quindi le build non riescono, anche se la connettività della VNet funziona. Devi correggere la risoluzione DNS e verificare l’intero percorso dalla rete on-premises senza modificare le stringhe di connessione dell’applicazione.
:::

## Cosa devi sapere

### La connettività degli endpoint privati ha due piani

L’endpoint crea un’interfaccia IP in una subnet e la connette a un servizio Azure supportato o a un servizio Private Link. Il percorso di rete trasporta i pacchetti verso quell’indirizzo. Il DNS indica al client quale indirizzo usare per il nome host del servizio. Entrambi devono essere corretti. Un client può avere una route valida verso l’IP privato e continuare a non funzionare perché risolve l’indirizzo pubblico del servizio. Al contrario, il DNS può restituire l’indirizzo privato, ma l’assenza di una route o un percorso di rete bloccato può impedire la connessione.

Per molti servizi Azure, le applicazioni continuano a usare lo stesso FQDN pubblico del servizio. Il DNS pubblico restituisce una catena CNAME e una zona DNS privata sostituisce la risoluzione nelle reti virtuali collegate, così la catena si risolve nell’indirizzo dell’endpoint privato. In questo modo si mantengono le stringhe di connessione dell’applicazione e la convalida del nome host TLS. Non sostituire il nome host del servizio con un IP nella configurazione dell’applicazione. Il certificato del servizio è emesso per il nome host, non per l’indirizzo privato.

La zona DNS privata deve usare il nome specifico del servizio documentato da Microsoft. Un gruppo di zone sull’endpoint privato può mantenere allineate l’associazione dell’endpoint e il record DNS. Collegando la zona a una VNet, i client che usano la risoluzione DNS di Azure di quella VNet ricevono il record privato. La scheda di interfaccia di rete dell’endpoint contiene i dettagli del FQDN e dell’indirizzo privato necessari per verificare il record. Una voce nel file hosts è utile per un test circoscritto, ma non è una soluzione DNS di produzione.

### Pianificare il DNS per i client ibridi

I client on-premises non interrogano automaticamente una zona DNS privata di Azure. La query DNS deve raggiungere un percorso del resolver in grado di rispondere usando la zona Azure collegata. Un approccio usa Azure DNS Private Resolver con un endpoint in ingresso in una VNet raggiungibile tramite VPN o ExpressRoute. Il DNS on-premises inoltra in modo condizionale il suffisso DNS privato del servizio all’IP dell’endpoint in ingresso del resolver. Un’altra soluzione supportata usa server DNS in Azure in grado di risolvere la zona privata. L’architettura deve includere sia il percorso della query sia quello dei dati.

Mantieni l’inoltro specifico. Un inoltro condizionale per la zona Private Link del servizio deve puntare al resolver Azure che può accedere alla zona collegata. Non inoltrare tutte le query DNS pubbliche a un resolver isolato, a meno che l’architettura DNS non supporti esplicitamente la ricorsione e la risoluzione pubblica. Evita di sostituire una zona pubblica ancora necessaria per altri endpoint senza un piano per inoltrare quei record. Una sostituzione troppo ampia può impedire ad altri client di risolvere correttamente il servizio.

La risoluzione DNS e l’autorizzazione sono indipendenti. Una ricerca pubblica può mostrare un CNAME verso uno spazio dei nomi Private Link, ma non rivela l’indirizzo dell’endpoint privato e non concede l’accesso al servizio. Il servizio può rifiutare una connessione perché l’accesso alla rete pubblica è disabilitato, un firewall esclude il chiamante, un endpoint privato non è approvato o all’identità dell’applicazione mancano le autorizzazioni. Diagnostica il livello che ha avuto un problema invece di trattare il DNS come un controllo degli accessi.

### Percorso di rete on-premises

Per l’accesso ibrido, la rete client deve avere una route verso l’IP dell’endpoint privato tramite la VNet Azure connessa. VPN o ExpressRoute fornisce il trasporto, mentre l’annuncio delle route, le route definite dall’utente e i criteri del firewall determinano la raggiungibilità. Le VNet con peering possono fornire transito solo se la soluzione lo supporta; il peering non fornisce automaticamente transito arbitrario attraverso un’altra VNet. Conferma la route effettiva dalla rete client e verifica che i criteri di sicurezza consentano la destinazione e la porta del servizio.

Un endpoint privato usa un IP della subnet della sua VNet. Pianifica un intervallo di indirizzi raggiungibile e non sovrapposto alle reti on-premises. Se esistono più endpoint, mantieni i loro indirizzi nel prefisso della VNet annunciato e assicurati che il routing non invii la destinazione a un altro sito. Un test di connessione da una VM Azure nella stessa VNet non dimostra che un client on-premises abbia la stessa route o la stessa risposta DNS.

È necessario comprendere i criteri degli endpoint privati e i controlli di rete per la subnet e il servizio di destinazione. L’endpoint fornisce connettività privata, ma contano anche le impostazioni di accesso alla rete del servizio e l’approvazione della connessione all’endpoint. Disabilitare l’endpoint pubblico è compatibile con un accesso privato riuscito, quando endpoint privato, DNS, route e autorizzazione dell’applicazione sono configurati correttamente.

### Risolvere i problemi per livelli

Inizia con il FQDN esatto del servizio usato dall’applicazione. Interrogalo dall’host on-premises interessato e registra l’intera catena CNAME e l’indirizzo finale. Confronta la risposta con l’indirizzo della scheda di interfaccia di rete dell’endpoint privato. Se restituisce un indirizzo pubblico, esamina l’inoltro condizionale, la raggiungibilità del resolver, lo stato del collegamento alla zona privata e il record del gruppo di zone. Non iniziare aggiungendo una voce host statica che nasconde il problema del resolver sottostante.

Se il nome si risolve in un indirizzo privato, verifica route e trasporto. Conferma che la tabella di routing on-premises includa la subnet dell’endpoint privato tramite la connessione Azure. Controlla i firewall e i gruppi di sicurezza di rete, se applicabili. Poi verifica la porta del servizio di destinazione e controlla lo stato della connessione dell’endpoint. Infine, verifica l’autenticazione e l’autorizzazione del servizio usando il nome host normale. Questa sequenza distingue i problemi DNS, di routing, di approvazione dell’endpoint, dei criteri di rete del servizio e dell’identità.

| Sintomo | Livello probabile | Primo controllo |
| --- | --- | --- |
| L’host si risolve in un IP pubblico | Inoltro DNS o collegamento alla zona | Esegui una query dal client interessato e controlla l’inoltro condizionale |
| L’host si risolve in un IP privato, timeout | Route o filtraggio di rete | Route effettiva, percorso VPN o ExpressRoute e criteri del firewall |
| La connessione TCP riesce, ma il servizio nega l’accesso | Approvazione dell’endpoint, criteri del servizio o identità | Stato della connessione, firewall del servizio e autorizzazioni dell’applicazione |
| Nome TLS non corrispondente | L’applicazione ha usato un IP o un nome host errato | Ripristina il FQDN del servizio e verifica il nome nel certificato |
| La VM Azure funziona, ma la rete on-premises no | DNS o routing ibrido | Confronta la risposta del resolver e la route da on-premises |

## Come funziona nella pratica

Il sistema di build si connette a `stbuild01.blob.core.windows.net`. L’endpoint privato si trova nella subnet `snet-private` in `vnet-prod`. L’endpoint ha un indirizzo privato in `10.50.8.0/24`. La zona DNS privata specifica del servizio è collegata a `vnet-prod` e il gruppo di zone DNS dell’endpoint crea il record previsto. La VM Azure in quella VNet risolve il nome host dello storage nell’indirizzo dell’endpoint privato.

Il team DNS distribuisce un endpoint in ingresso di Azure DNS Private Resolver in una subnet del resolver raggiungibile. Registra il relativo IP privato e conferma che sia raggiungibile da on-premises tramite peering privato ExpressRoute. Il DNS on-premises aggiunge un inoltro condizionale per il suffisso Private Link pertinente verso quell’endpoint in ingresso. Il team non vi inoltra tutti i nomi Internet. Dopo la replica, l’host di build interroga il server DNS configurato e conferma che il risultato sia l’IP privato dell’endpoint.

Il team di rete verifica che il prefisso della subnet dell’endpoint privato sia annunciato o altrimenti instradato verso il datacenter e che non si sovrapponga a un altro intervallo on-premises. Il firewall consente alla subnet di build di raggiungere il servizio storage tramite il protocollo e la porta documentati. La connessione dell’endpoint privato è approvata e i criteri di rete dell’account storage sono configurati per l’accesso privato previsto. Lo strumento di build continua a usare il nome host storage originale, mantenendo la convalida TLS.

La convalida registra ogni fase:

```text
nslookup stbuild01.blob.core.windows.net
# Confermare che la risposta finale sia l’indirizzo dell’endpoint privato.

tracert 10.50.8.12
# Confermare che il percorso entri nella route privata Azure prevista.

curl -I https://stbuild01.blob.core.windows.net/
# Confermare che il servizio risponda tramite hostname e criteri.
```

I comandi sono esempi diagnostici. L’API Storage può restituire una risposta di autorizzazione per una richiesta non autenticata anche quando DNS e trasporto funzionano. Questa risposta è diversa da un timeout o da un errore di risoluzione del nome. Registra nel ticket della modifica il resolver, l’indirizzo restituito, il risultato TCP, l’approvazione dell’endpoint e il risultato dell’identità dell’applicazione. Se il DNS è corretto ma la route non funziona, coinvolgi il responsabile del percorso di rete. Se il trasporto funziona ma il servizio nega l’accesso, verifica il firewall del servizio, lo stato della connessione dell’endpoint e le autorizzazioni dell’identità.

:::predict Un client ibrido può instradare verso la subnet del private endpoint, ma `nslookup` per il servizio di archiviazione restituisce ancora un indirizzo pubblico dal resolver on-premises. Che cosa dovrebbe verificare il team di rete?
Tracciare il percorso DNS dal client on-premises attraverso il resolver configurato e le regole di inoltro fino ai dati DNS privati Azure. Confermare che i record della zona privata e i link del resolver siano visibili al client, quindi confrontare la risposta con una query dal VNet connesso. Una route verso il private endpoint non forza la risoluzione privata dell'hostname del servizio. Non codificare l'IP dell'endpoint al posto del design di risoluzione dei nomi supportato.
:::

:::warning Errori comuni
- Supporre che una zona DNS privata VNet sia automaticamente visibile al DNS on-premises. Configura un resolver raggiungibile e l’inoltro condizionale.
- Inserire l’IP privato direttamente nell’applicazione. Mantieni il nome host del servizio per TLS e il routing del servizio.
- Considerare un CNAME pubblico come prova che il traffico usa il percorso pubblico del servizio. Segui l’intera catena di risoluzione e controlla la risposta finale.
- Considerare la risoluzione DNS come autorizzazione. Controlla separatamente l’approvazione dell’endpoint, i criteri di rete del servizio e l’identità.
- Eseguire i test solo da una VM Azure. Ripeti i test DNS e di routing dalla rete effettiva del client on-premises.
- Sostituire una zona DNS pubblica attiva con una zona privata senza considerare gli altri record e client.
:::

:::exam-lens Argomenti d’esame
- Pianificare i collegamenti delle zone DNS private e i gruppi di zone per la risoluzione dei nomi degli endpoint.
- Collegare il DNS on-premises alle zone private Azure tramite un resolver supportato e l’inoltro condizionale.
- Tracciare la route dal client ibrido all’indirizzo dell’endpoint privato tramite VPN o ExpressRoute.
- Distinguere i problemi DNS, di route, di approvazione dell’endpoint, del firewall del servizio e di autorizzazione dell’identità.
- Mantenere il FQDN del servizio affinché TLS e il comportamento delle connessioni dell’applicazione restino validi.
:::

## Riepilogo

- Un endpoint privato richiede sia una route di rete privata sia una risposta DNS corretta.
- Le zone DNS private forniscono l’indirizzo privato mentre i client mantengono il normale FQDN del servizio.
- I client on-premises richiedono l’inoltro DNS a un resolver Azure che possa accedere alla zona collegata.
- VPN o ExpressRoute, route e criteri del firewall trasportano il traffico fino alla subnet dell’endpoint.
- La risoluzione dei nomi non approva l’endpoint e non autorizza l’accesso ai dati.
