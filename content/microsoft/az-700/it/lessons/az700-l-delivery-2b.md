---
id: az700-l-delivery-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: it
title: Configurare TLS e comportamento delle riscritture di Application Gateway
summary: Scegliere dove termina TLS, mantenere la cifratura sicura verso il backend quando necessario e applicare le regole di riscrittura nella
  fase corretta dell’elaborazione della richiesta.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
  title: Azure Application Gateway HTTP settings configuration (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - for layer 7 proxy configurations that support HTTP and HTTPS protocols
  - for layer 4 proxy (preview) configurations that support TLS
  - host name application gateway allows for the connection
  - pick host name from backend address
- url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
  title: Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - add, remove, or update HTTP request and response headers
  - rewrite the host name, path, and query string of the request URL
  - routing rule can have only one rewrite associated with it
  - application gateway evaluates the contents of the http(s) requests and responses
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
Un portale sanitario ha spostato il proprio endpoint TLS pubblico su Application Gateway. Una verifica di conformità rileva che il traffico dal gateway al servizio di cartelle cliniche usa ancora HTTP e che un’applicazione legacy deve aggiungere un’intestazione di risposta e mappare un vecchio percorso URL a una nuova route. L’ingegnere di rete deve correggere la sicurezza del trasporto e mantenere le riscritture abbastanza circoscritte da non modificare richieste non correlate.
:::

## Cosa occorre sapere

### TLS si configura su entrambi i lati del gateway

Un listener HTTPS accetta il traffico client cifrato e usa un certificato per terminare TLS in Application Gateway. La terminazione consente al gateway di esaminare gli attributi delle richieste HTTP per le decisioni di routing e di applicazione dei criteri. La connessione al backend si configura separatamente nelle impostazioni del backend. Se anche il backend usa HTTPS, la cifratura continua dal gateway al server. Si tratta di TLS end-to-end su due sessioni TLS separate, non di un unico handshake ininterrotto dal client al backend.

Il certificato del listener deve corrispondere al nome host pubblico ed essere valido per la verifica di attendibilità del client. HTTPS verso il backend richiede che Application Gateway possa stabilire e convalidare la connessione al backend secondo la configurazione e i requisiti della piattaforma. La gestione del nome host è importante perché il backend può selezionare un sito in base a TLS SNI o all’intestazione HTTP Host. Impostare esplicitamente il nome host del backend quando l’indirizzo del pool è un IP o un nome interno diverso dal nome del sito pubblico. Non risolvere una mancata corrispondenza del certificato disabilitando la convalida senza un progetto di sicurezza approvato.

Le impostazioni HTTP definiscono anche la porta del backend, il timeout delle richieste, l’affinità, il drenaggio delle connessioni e altri comportamenti della connessione. La porta frontend e quella backend non devono necessariamente coincidere. Per esempio, un listener pubblico può accettare connessioni sulla porta 443 e collegarsi a un backend sulla porta 8443, se il servizio e le regole di sicurezza di rete lo consentono. Documentare separatamente i due tratti per evitare di presumere che TLS del listener cifri automaticamente il traffico verso il backend.

### I set di riscrittura modificano i dati HTTP

Le regole di riscrittura possono aggiungere, rimuovere o aggiornare intestazioni di richiesta e risposta e riscrivere i valori del percorso URL o della stringa di query. Un set di regole di riscrittura è associato a una regola di routing. Le condizioni esaminano i dati della richiesta o della risposta e determinano se eseguire un’azione. È utile per aggiungere un’intestazione di correlazione, rimuovere un’intestazione che identifica il server o mappare un percorso legacy a una route del backend senza modificare l’URL visibile al client.

Le riscritture non vanno confuse con i reindirizzamenti. Una riscrittura modifica ciò che Application Gateway invia all’interno del flusso della richiesta. Un reindirizzamento restituisce una risposta che indica al client di inviare una nuova richiesta a un URL diverso. Questo influisce sulla barra degli indirizzi del browser, sulle cache, sui collegamenti relativi e sul comportamento dell’applicazione. Le espressioni e le condizioni di riscrittura degli URL devono essere verificate con percorsi codificati, stringhe di query e intestazioni che potrebbero essere assenti. Evitare schemi troppo ampi che riscrivano inaspettatamente file statici o controlli di integrità.

L’ordine delle operazioni influisce sul risultato. Una condizione deve valutare il valore originale o corrente previsto e il backend di destinazione deve accettare il percorso riscritto. Una riscrittura dell’intestazione di risposta non può correggere un handshake TLS del backend, perché avviene solo dopo che esiste una risposta del backend. Allo stesso modo, una riscrittura URL non modifica la risoluzione DNS e non crea un endpoint. Associare ogni trasformazione a una regola di routing specifica e usare una matrice di test per le richieste corrispondenti e non corrispondenti.

### Confrontare le azioni TLS e URL

| Requisito | Configurazione | Effetto |
| --- | --- | --- |
| Cifrare il traffico dal browser al gateway | Listener HTTPS con certificato | TLS termina al gateway |
| Cifrare il traffico dal gateway al backend | Impostazione HTTPS del backend | Una connessione TLS separata protegge il tratto verso il backend |
| Il sito backend richiede un host specifico | Comportamento del nome host del backend | Allinea l’identità della connessione e la gestione dell’host da parte dell’applicazione |
| Modificare un’intestazione prima dell’inoltro | Riscrittura dell’intestazione della richiesta | Il backend riceve l’intestazione modificata |
| Modificare un’intestazione inviata al client | Riscrittura dell’intestazione della risposta | Il client visualizza l’intestazione di risposta modificata |
| Modificare l’URL del backend senza navigazione del browser | Riscrittura URL | Il gateway inoltra un percorso o una query modificati |
| Inviare il browser a un altro URL | Azione di reindirizzamento | Il client invia una nuova richiesta alla destinazione |

## Come funziona nella pratica

Il listener del portale accetta HTTPS per `records.fabrikam.example` sulla porta 443. Il certificato è associato al listener. Il servizio backend è in ascolto su HTTPS 8443 e presenta un certificato per `records.internal.fabrikam.example`. L’operatore configura HTTPS per il backend sulla porta 8443 e imposta il comportamento del nome host del backend sul nome host interno previsto dal servizio. Il gruppo di sicurezza di rete consente alla subnet del gateway di raggiungere la porta 8443 e il probe usa lo stesso protocollo e gli stessi requisiti relativi all’host.

Il gateway non viene considerato integro solo perché la VM risponde al ping. L’ingegnere convalida la catena di certificati e il nome del backend, verifica il valore host configurato e conferma che il probe di integrità raggiunga l’endpoint di readiness previsto. Se il servizio usa un’autorità di certificazione privata, il team segue la configurazione di attendibilità supportata per la generazione e lo SKU del gateway. Non ripiega silenziosamente su HTTP in chiaro per far risultare positivo il probe.

L’applicazione legacy riceve `/member/records/v1?id=42` dai client meno recenti, ma il backend ora serve `/records?id=42`. Una condizione di riscrittura URL corrisponde al prefisso del vecchio percorso e modifica solo il componente del percorso. La stringa di query viene mantenuta. La regola di routing resta associata allo stesso pool backend e alla stessa impostazione del backend. L’ingegnere prova il vecchio percorso, un percorso moderno, una stringa di query con più parametri e una richiesta senza il parametro facoltativo.

Viene aggiunta un’ulteriore intestazione di risposta per supportare un sistema di monitoraggio downstream. La regola verifica lo stato della risposta o un’altra condizione pertinente prima di impostare l’intestazione. Il team verifica che l’azione non sovrascriva involontariamente un’intestazione di sicurezza esistente. Per la semantica HTTP, i nomi delle intestazioni non distinguono tra maiuscole e minuscole, ma per la revisione la regola configurata deve comunque usare una grafia coerente. L’editor dei set di regole di riscrittura del portale espone condizioni e azioni; i modelli di distribuzione possono codificare le stesse relazioni tra risorse per rendere ripetibile il rilascio.

La matrice di convalida include un handshake TLS esterno, il controllo del nome host e della scadenza del certificato, lo stato del probe backend, una riscrittura corrispondente, una richiesta non corrispondente e il log di accesso dell’applicazione che mostra il percorso backend finale. Durante il rilascio, un nome host canary usa il nuovo set di regole. Se una riscrittura invia traffico valido a una route inesistente, rimuovere l’associazione della riscrittura o ripristinare il set precedente mantenendo il listener e il pool backend. In questo modo il rollback riguarda solo il comportamento modificato.

:::predict Il listener `records.fabrikam.example` completa il TLS client, ma le richieste al servizio record falliscono dopo che la connessione gateway-backend è stata modificata in HTTPS sulla porta 8443. Il certificato backend indica `records.internal.fabrikam.example`. Quali controlli distinguono un problema di identità TLS da uno di riscrittura?
Esaminare prima le prove TLS backend: verificare che l’impostazione backend usi HTTPS su 8443, che il comportamento configurato del nome host corrisponda al certificato e alle aspettative del servizio e che la probe usi l’host e il percorso di readiness richiesti. Confermare che il subnet del gateway possa raggiungere quella porta. Poi esaminare il log applicativo per il percorso backend e confrontare una richiesta legacy con una non corrispondente. Una riscrittura influisce solo sulle richieste che soddisfano la condizione; un’azione sull’header di risposta non può correggere un handshake fallito prima della risposta backend. Conservare la query string se la regola modifica solo il percorso. Questa sequenza stabilisce se l’errore avviene durante la connessione backend o dopo che la richiesta raggiunge l’applicazione.
:::

:::warning Errori comuni
- Presumere che un listener HTTPS cifri automaticamente il tratto dal gateway al backend.
- Configurare HTTPS per il backend senza allineare le aspettative relative a nome host, certificato, porta e probe.
- Usare una riscrittura URL quando il requisito è far navigare il client verso un nuovo indirizzo.
- Modificare un’intestazione di risposta per correggere un errore che si verifica prima che esista una risposta del backend.
- Riscrivere uno schema di percorso troppo ampio che intercetta anche controlli di integrità o risorse statiche.
- Dimenticare di mantenere o trasformare intenzionalmente i parametri di query durante una riscrittura URL.
:::

:::exam-lens Punti d’esame
- Considerare TLS del listener e TLS del backend come decisioni di configurazione indipendenti.
- Allineare il comportamento del nome host e della porta del backend al certificato e all’applicazione del backend.
- Distinguere una riscrittura URL interna da un reindirizzamento visibile al client.
- Riconoscere i casi d’uso e le condizioni per la riscrittura delle intestazioni di richiesta e risposta.
- Convalidare le riscritture sia con il traffico corrispondente sia con quello non corrispondente.
:::

## Riepilogo

- Un listener HTTPS termina la sessione TLS del client in Application Gateway.
- Le impostazioni HTTPS del backend creano una connessione cifrata separata tra gateway e server.
- Nome host, certificato, porta e impostazioni del probe devono essere allineati affinché i backend TLS risultino integri.
- I set di riscrittura possono modificare intestazioni e componenti URL all’interno di una regola di routing.
- I reindirizzamenti chiedono al client di inviare una nuova richiesta; le riscritture no.
- Condizioni circoscritte e una matrice di test mirata riducono le trasformazioni involontarie.
