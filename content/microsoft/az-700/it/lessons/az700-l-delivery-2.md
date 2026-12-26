---
id: az700-l-delivery-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: it
title: Creare listener, pool, probe e regole di routing di Application Gateway
summary: Collega i listener rivolti ai client alle impostazioni HTTP e ai pool backend integri tramite regole di base o basate sul percorso, pianificando
  con attenzione il dimensionamento e le probe.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/how-application-gateway-works
  title: How an application gateway works (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - application gateway accepts incoming traffic on one or more listeners
  - request routing rule that's associated with the listener
  - route requests to different backend pools based on the URL path
  - health of the server is determined by a health probe
- url: https://learn.microsoft.com/en-us/azure/application-gateway/application-gateway-probe-overview
  title: Health monitoring overview for Azure Application Gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - monitors the health of all the servers
  - automatically stops sending traffic to any server
  - default probe uses the port number
  - Custom Probes to configure them your way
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
Un portale assicurativo regionale sta spostando il sito clienti e l’API per i sinistri dietro un unico Application Gateway. Il nome host pubblico deve servire il sito, `/claims/*` deve raggiungere un pool API separato e le istanze non integre devono smettere di ricevere nuove richieste. Una verifica della capacità chiede inoltre se sia meglio dimensionare manualmente un numero fisso di istanze o lasciare che il gateway aumenti o riduca automaticamente la capacità al variare del volume delle richieste sui sinistri.
:::

## Informazioni da conoscere

### Application Gateway è un punto di ingresso consapevole del protocollo HTTP

Application Gateway opera a livello applicativo per il traffico HTTP e HTTPS. Accetta una connessione client su un IP frontend e un listener, valuta la regola di routing della richiesta e la inoltra a un pool backend usando le impostazioni backend. Può selezionare un pool in base al solo listener oppure, per il routing basato sul percorso, in base al percorso URL della richiesta. A differenza di Azure Load Balancer, il gateway comprende le informazioni HTTP relative all’host e al percorso. È regionale, quindi un’architettura globale su più regioni richiede un ulteriore livello di routing globale.

Il percorso della richiesta si può descrivere così: client, IP frontend, listener, regola di routing, pool backend, impostazione backend e server backend. Le probe di integrità determinano quali server sono idonei. Un errore in un qualsiasi punto può apparire come un errore generico del gateway. Per esempio, un listener può accettare il nome host previsto mentre l’impostazione backend invia un’intestazione host diversa, causando il rifiuto della richiesta da parte dell’applicazione. Diagnostica ogni passaggio invece di modificare alla cieca il pool backend.

### Listener e regole

Un listener associa l’IP frontend, la porta, il protocollo e, per i listener basati su host, un nome host. Un listener di base accetta il traffico senza corrispondenza con un nome host specifico. Un listener multisito supporta siti basati su host che condividono indirizzi e porte frontend. I listener HTTPS associano anche un certificato per la terminazione TLS. Verifica che il DNS risolva il nome host previsto sull’indirizzo frontend del gateway e che i nomi nel certificato includano l’host presentato dai client.

Una regola di routing di base invia tutte le richieste associate al suo listener a un unico pool backend. Una regola basata sul percorso associa i modelli del percorso URL a pool diversi, ad esempio `/claims/*` a un’API e `/` a un livello web. La corrispondenza del percorso usa il percorso URL, non i parametri della query. Pianifica la priorità delle regole e la corrispondenza dei listener in modo che un listener o un percorso generico non intercetti il traffico destinato a una route più specifica. I reindirizzamenti e le riscritture sono azioni separate, con una propria configurazione.

### Pool backend, impostazioni e probe

I pool backend identificano destinazioni quali macchine virtuali, set di scalabilità o endpoint di servizi supportati. Le impostazioni backend descrivono come Application Gateway si connette a queste destinazioni e includono protocollo, porta, comportamento dell’affinità basata sui cookie, drenaggio delle connessioni, timeout della richiesta e gestione del nome host. Un backend può essere integro a livello di trasporto mentre l’applicazione restituisce un errore. Usa quindi una probe personalizzata quando il controllo predefinito non rappresenta lo stato di disponibilità del servizio.

La probe predefinita usa la porta e il comportamento preimpostato associati alle impostazioni backend. Una probe personalizzata consente di specificare protocollo, percorso, host, intervallo, timeout, soglia di indisponibilità e intervallo di codici di stato accettati. Il percorso deve restituire una risposta che indichi che il server è pronto per il carico di lavoro instradato. Se l’applicazione ospita più siti, imposta l’host della probe in modo che risponda il sito previsto. Application Gateway smette di inviare traffico a un server che considera non integro e riprende quando le probe lo rilevano nuovamente integro.

### Scelte di capacità

La capacità manuale usa un numero di istanze scelto. Offre un ingombro pianificato e fisso, ma il team deve stimare la domanda di picco e aumentare la capacità prima che il traffico cresca. La scalabilità automatica regola la capacità delle istanze entro i valori minimo e massimo configurati. Riduce la necessità di prevedere ogni picco di traffico, ma la subnet deve comunque disporre di indirizzi sufficienti e il ridimensionamento richiede tempo. Il supporto delle zone, la disponibilità nella regione, lo SKU del gateway e le impostazioni di capacità devono essere verificati insieme. La scalabilità automatica non elimina la necessità di pianificare la capacità o di ridimensionare i backend.

| Opzione di progettazione | Utile quando | Aspetto operativo da considerare |
| --- | --- | --- |
| Listener e regola di base | Un solo sito e un solo comportamento backend | Tutte le richieste usano il pool e le impostazioni associati |
| Listener multisito | Più nomi host condividono un frontend | La corrispondenza degli host e i nomi nel certificato devono essere coerenti |
| Routing basato sul percorso | Un nome host serve più livelli applicativi | I modelli non devono sovrapporsi in modo imprevisto |
| Probe predefinita | Il backend usa la risposta predefinita prevista | Potrebbe non rappresentare la disponibilità dell’applicazione |
| Probe personalizzata | È necessario controllare host, percorso o comportamento della risposta | Le regole di rete devono consentire il traffico delle probe |
| Capacità manuale | La domanda è stabile e il dimensionamento deve restare fisso | Gli operatori gestiscono le modifiche di scala e il margine di capacità |
| Scalabilità automatica | La domanda varia ed è necessaria un’elasticità entro limiti definiti | Lo spazio della subnet e i limiti di scala continuano a vincolare la crescita |

## Come funziona nella pratica

Il portale usa `portal.fabrikam.example` per il sito clienti e `api.fabrikam.example` per i sinistri. Entrambi risolvono su un frontend pubblico, ma il team sceglie listener basati su host perché i certificati e il comportamento delle richieste sono diversi. Il listener del portale instrada `/claims/*` a `pool-claims`; gli altri percorsi del portale vanno a `pool-web`. Il nome host dell’API usa un listener separato e una regola di base verso `pool-claims`.

Il servizio sinistri è in ascolto su HTTPS 443 e richiede il nome host originale. L’impostazione backend usa HTTPS e configura correttamente il comportamento dell’host. Il team installa la catena di certificati prevista dal backend e verifica che il gateway riesca a risolvere le destinazioni del pool. Una probe personalizzata richiede `/ready` usando il nome host dei sinistri. Accetta solo l’intervallo documentato di risposte integre per il servizio e le regole della subnet backend consentono il traffico proveniente dalla subnet di Application Gateway.

Il modello di configurazione è il seguente:

```text
frontend:      IP pubblico, TCP 443
listener:      HTTPS, host api.fabrikam.example, certificato api-cert
regola:          basic, listener api-listener
pool backend:  pool-claims, istanze del servizio richieste
servizio backend: HTTPS 443, host api.fabrikam.example
sonda: HTTPS /ready, host api.fabrikam.example
```

Questo è un diagramma di riferimento, non una trascrizione CLI pronta per la distribuzione. Prima di modificare il gateway attivo, l’ingegnere conferma il nome host del listener, la porta frontend, l’associazione del certificato, il protocollo backend, l’host della probe e i membri del pool nel portale o nel modello di distribuzione. Esegue un test da un client esterno e controlla lo stato dei backend nella vista di monitoraggio del gateway. Un errore di handshake TLS indica un possibile problema di configurazione del certificato o del protocollo del listener. Se il listener è integro ma tutti i backend sono non integri, il problema può riguardare il percorso, l’host, la porta o il certificato della probe, la risoluzione dei nomi o l’accesso di rete.

Il livello web ha una domanda prevedibile nei giorni feriali, mentre il traffico dei sinistri raggiunge picchi bruschi dopo eventi meteorologici rilevanti. Il team sceglie la scalabilità automatica entro un minimo e un massimo verificati, anziché assegnare un numero fisso basato sulla media. Riserva capacità nella subnet per l’ingombro massimo del gateway e verifica che il backend possa scalare a una velocità compatibile. Un test di carico convalida l’intero percorso e registra la latenza, il numero di backend integri e il comportamento della scalabilità.

Per la distribuzione, il team aggiunge un nuovo listener e una nuova regola in parallelo alla route esistente. Dopo che il nuovo nome host supera i controlli del certificato e di integrità, il DNS viene modificato durante la finestra approvata. Il rollback ripristina in DNS l’endpoint esistente e rimuove la nuova regola solo dopo aver esaminato le connessioni e i log. Durante il passaggio si evita di modificare impostazioni backend condivise dalle regole vecchie e nuove, perché la modifica potrebbe alterare entrambi i percorsi.

:::predict Un nuovo listener `api.fabrikam.example` ha un certificato valido e accetta HTTPS esterno, ma il backend dei reclami risulta non integro mentre la VM è in esecuzione. Quali impostazioni dovrebbe confrontare il tecnico prima di aumentare la capacità del gateway?
Confrontare nelle impostazioni backend e nella probe personalizzata protocollo, porta, nome host, percorso e risposta prevista; quindi confermare risoluzione dei nomi e accesso di rete dal subnet Application Gateway. Il backend è in ascolto su HTTPS 443 e richiede il nome host API, quindi una probe con host predefinito o percorso root non pertinente può fallire anche se il processo è attivo. Controllare il certificato backend e la risposta del servizio su `/ready`, insieme alle regole del subnet che consentono il traffico della probe. Aumentare la capacità non corregge un host, certificato o test di readiness non corrispondente. Dopo aver corretto la discrepanza specifica, verificare lo stato backend e una richiesta reale tramite il listener prima di modificare i limiti di capacità.
:::

:::warning Errori comuni
- Usare Load Balancer quando il requisito dipende dall’host HTTP o dal percorso URL.
- Creare un listener senza verificare che DNS e nome host del certificato corrispondano.
- Supporre che un membro del pool backend sia integro solo perché la sua macchina virtuale è in esecuzione.
- Eseguire la probe sulla pagina principale quando il backend richiede un’intestazione host o un percorso di verifica della disponibilità.
- Consentire a un modello di percorso generico di prevalere su una route applicativa più specifica.
- Abilitare la scalabilità automatica senza spazio di indirizzamento sufficiente nella subnet o capacità adeguata nel backend.
:::

:::exam-lens Argomenti d’esame
- Traccia la relazione tra frontend, listener, regola di routing, impostazioni backend, pool e probe.
- Scegli tra listener di base e multisito e tra routing di base e basato sul percorso.
- Diagnostica i backend non integri controllando protocollo, host, porta e percorso della probe, oltre all’accesso di rete.
- Confronta il numero manuale di istanze con la scalabilità automatica tenendo conto dei vincoli di capacità e subnet.
- Distingui le responsabilità regionali di Application Gateway dalla selezione globale del traffico.
:::

## Riepilogo

- Application Gateway instrada le richieste HTTP e HTTPS usando listener e regole di routing.
- Un listener corrisponde al traffico frontend, mentre una regola seleziona il comportamento backend.
- Le regole basate sul percorso selezionano i pool in base al percorso URL, non alla stringa di query.
- Le impostazioni backend e le probe devono rispecchiare il modo in cui l’applicazione risponde realmente.
- Sia la capacità manuale sia la scalabilità automatica richiedono margine e pianificazione della subnet.
- Risolvi i problemi della catena di richiesta esaminando un componente alla volta.
