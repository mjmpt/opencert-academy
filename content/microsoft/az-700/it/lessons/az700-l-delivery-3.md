---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: it
title: Configura route, origini, TLS, memorizzazione nella cache e regole di Front Door
summary: Crea un percorso delle richieste di Front Door dall’endpoint e dal dominio ai gruppi di origini, quindi applica TLS, memorizzazione nella
  cache, accelerazione e regole URL.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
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
Un’azienda regionale di media sta spostando il portale clienti dietro Azure Front Door. Il ticket di modifica richiede un unico hostname globale, due origini Web in regioni separate, HTTPS per i clienti e un reindirizzamento dal vecchio hostname. Il responsabile del rilascio vuole anche che le risorse statiche vengano memorizzate nella cache vicino agli utenti, mentre le chiamate API continuano a raggiungere l’applicazione. Devi creare il percorso delle richieste dall’endpoint alla route e al gruppo di origini, poi configurare TLS e le regole senza confondere il comportamento dell’edge con quello dell’applicazione.
:::

## Informazioni necessarie

### Il ruolo di Front Door nel percorso delle richieste

Azure Front Door è un servizio globale di distribuzione delle applicazioni a livello HTTP. Un client risolve un endpoint Front Door e si connette a un punto di presenza edge. Front Door valuta la richiesta in base ai domini, alle route, alle regole e alla configurazione delle origini, quindi la inoltra a un’origine se non viene servita dalla cache. L’utente vede l’hostname pubblico. Il backend riceve una richiesta inoltrata tramite il servizio Front Door. È diverso da un servizio di bilanciamento del carico regionale di livello 4, che distribuisce flussi TCP o UDP senza valutare i percorsi URL o gli hostname HTTP.

Considera la configurazione come una catena. Un endpoint assegna alla distribuzione un nome raggiungibile a livello globale. Un dominio personalizzato consente al servizio di rispondere per un hostname controllato dall’organizzazione. Una route associa uno o più domini e modelli di percorso a un gruppo di origini e definisce il protocollo, l’inoltro e il comportamento della cache. Un set di regole può modificare determinate richieste prima o durante il comportamento di routing. Un’origine è l’indirizzo effettivo di un backend. Un gruppo di origini raccoglie le origini e controlla la selezione basata sull’integrità. Se manca un collegamento, un backend integro potrebbe non essere raggiungibile tramite l’hostname previsto.

Front Door non è un server applicativo. Non corregge una risposta dell’applicazione, non rende magicamente pubblico un backend privato e non rende stateless un servizio stateful. L’applicazione continua a gestire autenticazione, autorizzazione, progettazione delle sessioni e codici di risposta corretti. Front Door può migliorare l’accesso, la distribuzione globale, l’accelerazione e i criteri edge. Mantieni separate queste responsabilità quando progetti l’architettura e analizzi una richiesta non riuscita.

### Scegliere il livello in base alle funzionalità richieste

La guida allo studio si aspetta che tu scelga un livello in base ai requisiti. Confronta le funzionalità richieste invece di scegliere per abitudine. Standard è destinato alle comuni esigenze di distribuzione dei contenuti e accelerazione delle applicazioni. Premium aggiunge funzionalità di sicurezza e connettività privata, incluso l’accesso alle origini tramite Private Link, ove supportato. Il livello Premium è pertinente quando l’origine non deve accettare traffico in ingresso pubblico diretto e il percorso delle richieste deve usare una connessione privata gestita. Verifica il supporto per il tipo e l’area dell’origine prima di garantire la disponibilità di una specifica combinazione di origini private.

La scelta del livello incide su aspetti che vanno oltre il prezzo. Determina quali funzionalità si possono configurare e quale perimetro di sicurezza si può applicare. Un’origine pubblica può essere limitata al traffico proveniente da Front Door tramite i controlli di protezione delle origini supportati, ma non equivale a un endpoint privato. Private Link fornisce un percorso di rete privato verso un’origine supportata. Se i criteri richiedono che il servizio non abbia alcuna esposizione di rete pubblica, documenta il requisito preciso e scegli una progettazione Premium supportata. Se l’origine è già privata dietro un servizio di bilanciamento del carico interno o un servizio della piattaforma supportato, verifica l’integrazione specifica dell’origine prima di creare la route.

### Origini e gruppi di origini

Un’origine è la destinazione contattata da Front Door. A seconda del tipo di origine supportato, può essere un hostname o un indirizzo di un servizio applicativo, un endpoint di archiviazione o un altro backend. L’hostname dell’origine, il nome del certificato, l’host header HTTP e il nome del listener del backend hanno ruoli correlati ma distinti. Per HTTPS, il certificato presentato dall’origine deve essere valido per il nome usato da Front Door per convalidare la connessione al backend. Anche l’host header inviato all’applicazione deve corrispondere al modo in cui l’applicazione instrada le richieste. Una mancata corrispondenza può causare un errore TLS, la visualizzazione del sito predefinito o un errore applicativo, anche se DNS e connettività di rete funzionano.

Un gruppo di origini è un insieme logico di backend. Può includere probe di integrità e impostazioni di bilanciamento del carico. I controlli di integrità aiutano Front Door a evitare l’inoltro di nuove richieste a un’origine non integra. Non dimostrano che tutte le transazioni dei clienti funzionino. Una probe che richiede `/health` può avere esito positivo mentre una route di checkout che dipende dal database non funziona. Scegli un percorso leggero che indichi una disponibilità significativa, senza lasciare che un errore temporaneo di una dipendenza escluda tutte le origini. Configura con attenzione il protocollo, il percorso, l’intervallo e la risposta attesa della probe, poi osserva i log del backend durante un test controllato.

Priorità e pesi risolvono problemi di distribuzione diversi. La priorità definisce l’ordine di failover. Il peso influisce sulla distribuzione del traffico tra le origini idonee con la stessa priorità. Se due origini devono condividere il carico normale, assegna loro la priorità e i pesi relativi previsti. Se una deve fungere da standby, assegna una preferenza inferiore usando la configurazione di priorità supportata. Lo stato di integrità resta un criterio di idoneità. Non fare affidamento sul peso per inviare traffico a un’origine primaria non integra.

### Le route corrispondono alle richieste

Una route associa un dominio a modelli di percorso e a un gruppo di origini. Per essere inoltrata come previsto, una richiesta deve corrispondere al dominio configurato e al comportamento del percorso. Una route per `/images/*` può indirizzare le richieste di immagini a un gruppo di origini di archiviazione, mentre `/api/*` può indirizzarle al gruppo dell’applicazione. È necessario rivedere l’ordine delle route e i modelli sovrapposti, perché una corrispondenza ampia può acquisire richieste destinate a un comportamento più specifico. Verifica URL rappresentativi, inclusi il percorso radice, un percorso annidato, stringhe di query e un percorso sconosciuto.

Una route controlla anche la gestione dei protocolli. Decidi se le richieste HTTP devono essere reindirizzate a HTTPS o accettate, e scegli il protocollo di inoltro verso l’origine. La terminazione HTTPS all’edge cifra la connessione tra client e Front Door. TLS end-to-end cifra anche la connessione tra Front Door e l’origine. Per le credenziali dei clienti o i dati sensibili, abilita HTTPS su entrambi i tratti. La terminazione TLS all’edge non significa che la connessione al backend sia automaticamente cifrata.

I domini personalizzati richiedono la prova del controllo e la configurazione DNS. Il record DNS pubblico indirizza il nome personalizzato all’endpoint Front Door usando la configurazione dei record supportata. Il dominio deve essere associato all’endpoint e alla route pertinenti. Il provisioning del certificato e la convalida del dominio hanno stati distinti. Una modifica DNS può impiegare tempo a propagarsi nelle cache, quindi controlla il record autorevole e lo stato del dominio in Front Door invece di modificare ripetutamente impostazioni di route non correlate.

### Regole, memorizzazione nella cache e accelerazione

Un set di regole gestisce le trasformazioni delle richieste o delle risposte in base a condizioni. Gli usi tipici includono reindirizzamenti, riscritture URL, modifiche agli header e modifiche selettive del comportamento di routing. Un reindirizzamento indica al client di inviare una nuova richiesta a un altro URL. Una riscrittura modifica l’URL usato per il routing verso l’origine, mantenendo invariato l’URL visibile al client. Scegli tra le due opzioni in base al fatto che il browser debba mostrare e richiedere il nuovo indirizzo. Un reindirizzamento può influire sui segnalibri e sulle cache dei client. Una riscrittura è utile quando il percorso del backend differisce da quello pubblico.

La memorizzazione nella cache è appropriata quando una risposta può essere riutilizzata in sicurezza per richieste successive. Immagini statiche, script con versione e download pubblici sono candidati comuni. In genere, le risposte personalizzate degli account e i dati transazionali che cambiano rapidamente non dovrebbero essere memorizzati nella cache senza una chiave di cache e criteri di risposta progettati con attenzione. Il comportamento della cache interagisce con gli header di risposta dell’origine e con le impostazioni della route. Un riscontro dalla cache può nascondere un problema di distribuzione o configurazione dell’origine durante un test. Usa un oggetto di test univoco o una cancellazione controllata della cache quando convalidi una risposta modificata, e non presumere che una risposta edge riuscita dimostri che sia stata recuperata una risposta aggiornata dall’origine.

L’accelerazione del traffico riduce la distanza o il costo di rete tra l’utente e l’applicazione tramite la rete edge globale. L’accelerazione non riduce il tempo di elaborazione dell’applicazione e non risolve una query lenta al database. Misura l’intero percorso, includendo il DNS del client, la risposta edge, il tempo dell’origine e le dipendenze dell’applicazione. Evita di descrivere l’accelerazione come garanzia di latenza inferiore per ogni utente o richiesta.

### Confrontare le decisioni

| Requisito | Scelta di configurazione | Motivo |
| --- | --- | --- |
| Un unico accesso pubblico all’applicazione in più aree | Endpoint Front Door con una route | Accesso HTTP globale e selezione delle origini |
| Il percorso URL invia le richieste a backend diversi | Route separate o comportamento delle regole | Front Door può valutare le proprietà delle richieste HTTP |
| L’indirizzo del browser deve cambiare con un nuovo URL | Regola di reindirizzamento | Il client riceve una risposta di reindirizzamento |
| Il percorso del backend cambia mentre l’URL pubblico resta invariato | Regola di riscrittura | Il client continua a usare l’URL originale |
| L’origine non deve esporre traffico in ingresso pubblico | Origine Private Link Premium supportata | Usa una connessione privata per i tipi di origine supportati |
| Uno script pubblico immutabile può essere riutilizzato | Memorizzazione nella cache della route configurata per quel contenuto | Le richieste ripetute possono essere servite dall’edge |
| Risposta API specifica per un cliente | Disabilitare o controllare rigorosamente la cache | Evita di servire a un utente la risposta di un altro |

## Funzionamento pratico

Supponiamo che `portal.contoso.example` ospiti l’interfaccia clienti. L’applicazione ha due origini, `portal-east.azurewebsites.net` e `portal-west.azurewebsites.net`. Un’origine di archiviazione serve le risorse con versione nel percorso `/assets/`. La route pubblica invia `/assets/*` a un gruppo di origini di archiviazione e gli altri percorsi al gruppo di origini dell’applicazione. Entrambe le origini dell’applicazione usano HTTPS. L’origine east è primaria e west è destinata al failover.

Per prima cosa, crea il profilo Front Door al livello che soddisfa i requisiti di sicurezza delle origini e di distribuzione. Crea un endpoint, poi definisci i due gruppi di origini. Aggiungi ciascuna origine dell’applicazione con l’hostname corretto e l’host header del backend. Imposta HTTPS per il protocollo dell’origine e convalida il nome del certificato. Configura le priorità delle origini east e west per rappresentare il comportamento primario e di failover. Aggiungi un percorso di probe di integrità come `/ready` solo dopo che il team dell’applicazione ha confermato che riflette la disponibilità al servizio del traffico clienti.

Aggiungi poi il dominio personalizzato. Completa la convalida del dominio richiesta dal servizio, crea il record DNS usando il valore dell’endpoint e attendi che il dominio venga accettato. Associa il dominio alla route appropriata. Non usare un passaggio DNS in produzione come prima probe. Esegui i test con l’endpoint generato o un hostname di staging, controlla lo stato del dominio e della route in Front Door, poi usa un client per richiedere sia il percorso radice sia un percorso API annidato.

Crea il comportamento delle route come una mappatura verificabile. La route dell’applicazione include il dominio personalizzato, il gruppo di origini dell’applicazione e i modelli di percorso previsti. La route delle risorse include `/assets/*`, il gruppo di origini di archiviazione e un comportamento della cache adatto ai file immutabili con versione. Abilita il reindirizzamento HTTPS se le richieste HTTP devono sempre passare all’URL sicuro. Crea un set di regole separato per il reindirizzamento del vecchio hostname e conferma che l’URL di destinazione sia assoluto e usi HTTPS.

Una sequenza di convalida utile consiste nel controllare gli header di risposta, lo stato e i log del backend invece di affidarsi a una singola visualizzazione della pagina:

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

La prima risposta dovrebbe raggiungere la route dell’applicazione. La risposta API non dovrebbe essere memorizzata nella cache in modo inatteso. La risorsa con versione può mostrare header relativi alla cache dopo richieste ripetute, in base al comportamento configurato e alla risposta. Nei log dell’applicazione, controlla l’host e il percorso inoltrati. Nel monitoraggio di Front Door, confronta l’integrità delle origini e gli esiti delle richieste. Se l’origine restituisce un errore di certificato, controlla l’hostname dell’origine, il soggetto del certificato TLS e l’host header del backend. Se il traffico raggiunge l’origine sbagliata, verifica la corrispondenza delle route e la priorità del gruppo di origini prima di modificare il DNS.

Verifica separatamente il reindirizzamento per l’hostname legacy. Un reindirizzamento permanente può essere memorizzato dai browser, quindi inizia con un dominio di test temporaneo o usa un client che non conserva lo stato dei reindirizzamenti. Conferma il valore `Location`, poi verifica la route di destinazione. Se invece usi una riscrittura, conferma che l’indirizzo del browser resti invariato e che l’origine riceva il percorso riscritto previsto dall’applicazione.

:::predict Una route del portale multimediale serve `/assets/*` da un gruppo di origini di archiviazione e `/api/*` da due origini applicative regionali. Dopo un rilascio, gli utenti segnalano asset obsoleti, mentre le risposte API sono aggiornate. Che cosa dovrebbe esaminare per prima cosa il team?
Esaminare il comportamento della cache della route degli asset e gli header di risposta dell’asset versionato esatto, quindi stabilire se il test riceve un cache hit edge. Front Door può servire una risposta memorizzata senza recuperare nuovamente l’origine; una risposta riuscita non dimostra quindi che l’origine di archiviazione abbia il nuovo oggetto. Confrontare un asset versionato univoco o usare la procedura controllata di purge della cache del team e confermare che la route invii `/assets/*` al gruppo di origini di archiviazione previsto. Controllare separatamente il comportamento API, perché queste risposte non devono ereditare le ipotesi di cache degli asset statici. Se l’origine restituisce contenuto obsoleto in una verifica diretta controllata, esaminare il rilascio. Se è obsoleta solo la risposta edge, rivedere cache e impostazioni della route prima di modificare priorità delle origini o DNS.
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "Tracciare una risposta di asset obsoleta",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "Dopo il rilascio del portale, `/assets/app.js` appare vecchio sull’endpoint Front Door. L’origine di archiviazione ha una nuova build. Che cosa dovrebbe esaminare per prima cosa il tecnico?",
      "choices": [
        {
          "label": "Modificare la priorità dell’origine prima di controllare la route dell’asset.",
          "verdict": "avoid",
          "outcome": "La preferenza di failover viene modificata senza prove di un problema di integrità dell’origine.",
          "explain": "Il sintomo riguarda il contenuto dell’asset in cache, non l’idoneità dell’origine."
        },
        {
          "label": "Controllare il comportamento della cache della route, gli header di risposta e se il test è un cache hit edge.",
          "verdict": "best",
          "outcome": "Il team può distinguere la consegna dalla cache da un problema di rilascio dell’origine.",
          "explain": "Un cache hit può restituire contenuto senza un nuovo recupero dall’origine.",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "La stessa versione fornisce risposte API aggiornate. Come dovrebbe convalidare il team la route API mentre esamina la cache degli asset?",
      "choices": [
        {
          "label": "Verificare un percorso API ed esaminare separatamente route, header di risposta e log backend.",
          "verdict": "best",
          "outcome": "Il routing API viene controllato senza presumere che usi il comportamento di cache degli asset statici.",
          "explain": "Route e semantiche di risposta diverse possono avere impostazioni di cache differenti."
        },
        {
          "label": "Supporre che la risposta API dimostri che la richiesta dell’asset ha raggiunto di recente l’archiviazione.",
          "verdict": "avoid",
          "outcome": "Le prove di una route vengono applicate a un’altra route.",
          "explain": "I percorsi degli asset e dell’API usano comportamenti di route e cache differenti."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- Considerare Front Door come un servizio di bilanciamento del carico di livello 4. Usalo per il routing a livello HTTP e scegli un servizio di livello 4 quando il requisito riguarda la distribuzione TCP o UDP grezza.
- Scegliere un livello prima di documentare i requisiti di sicurezza delle origini. Verifica se è richiesto Private Link e se il tipo di origine scelto è supportato.
- Impostare un hostname dell’origine lasciando incoerente l’host header dell’applicazione. Verifica separatamente la convalida del nome TLS e il routing dei virtual host dell’applicazione.
- Usare una probe di integrità superficiale che segnala la presenza del processo mentre l’applicazione non può servire le richieste. Scegli e testa un endpoint di disponibilità con il responsabile dell’applicazione.
- Memorizzare nella cache risposte personalizzate o transazionali. Definisci la possibilità di memorizzazione in base alla semantica della risposta e verifica gli header e il comportamento della chiave di cache.
- Confondere reindirizzamento e riscrittura. Un reindirizzamento cambia la destinazione della richiesta del client; una riscrittura cambia ciò che Front Door invia all’origine.
:::

:::exam-lens Argomenti d’esame
- Associare i requisiti di distribuzione HTTP globale a Front Door e distinguerlo dal bilanciamento regionale di livello 4.
- Scegliere un livello in base alle funzionalità di sicurezza e distribuzione richieste, inclusa la connettività privata supportata verso le origini.
- Tracciare endpoint, dominio personalizzato, route, gruppo di origini e origine come oggetti di configurazione distinti.
- Scegliere le impostazioni di integrità, priorità e peso delle origini per soddisfare le esigenze di distribuzione normale e failover.
- Distinguere TLS all’edge da TLS end-to-end e scegliere tra reindirizzamento e riscrittura in base al comportamento visibile al client.
- Decidere quali risposte possono essere memorizzate nella cache e riconoscere che l’accelerazione non risolve l’elaborazione lenta dell’applicazione.
:::

## Riepilogo

- Front Door offre la distribuzione globale di applicazioni HTTP tramite endpoint, domini, route, gruppi di origini e origini.
- Le route corrispondono alle richieste e selezionano i gruppi di origini; i gruppi di origini definiscono l’integrità dei backend e il comportamento di selezione.
- La priorità rappresenta la preferenza di failover, mentre il peso controlla la distribuzione relativa tra le origini idonee.
- HTTPS dal client all’edge non cifra da solo la connessione dall’edge all’origine.
- I reindirizzamenti cambiano la destinazione del client, mentre le riscritture cambiano il percorso della richiesta inviata all’origine.
- Memorizza nella cache solo i contenuti che possono essere riutilizzati in sicurezza per gli utenti dell’applicazione e in base alla semantica delle risposte.
