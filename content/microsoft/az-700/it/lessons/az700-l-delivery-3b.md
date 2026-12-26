---
id: az700-l-delivery-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: it
title: Proteggere le origini di Front Door con Private Link
summary: Usa Private Link di Front Door Premium per le origini supportate, completa l’approvazione, verifica TLS e lo stato di integrità e impedisci
  l’accesso diretto che aggira l’origine.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/private-link
  title: Secure your origin with Private Link in Azure Front Door Premium (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door Premium can connect to your origin using Private Link
  - You must approve the private endpoint connection before traffic can pass
  - After you enable an origin for Private Link and approve
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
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
Il team di sicurezza approva Front Door per un portale clienti solo se l’app Web non ha alcun percorso di ingresso pubblico. L’hostname attuale di App Service accetta richieste dirette, consentendo a chi invia una richiesta di aggirare i criteri di Front Door. Il team ha scelto Front Door Premium e ti chiede di collegare l’origine usando Private Link, quindi dimostrare che la connessione privata è approvata e che l’hostname pubblico non può essere usato per aggirare l’edge.
:::

## Informazioni necessarie

### Un’origine privata cambia il perimetro di fiducia

Un endpoint pubblico di Front Door e un’origine privata servono lati diversi della connessione. I client continuano a raggiungere Front Door attraverso il suo edge pubblico. Front Door Premium stabilisce una connessione privata con un’origine supportata tramite Azure Private Link. Perché il percorso tramite Front Door funzioni, l’origine non deve accettare traffico applicativo pubblico arbitrario. Questo può ridurre la superficie di attacco esposta e mantenere il traffico verso l’origine sulla backbone Microsoft, ma non sostituisce l’autenticazione o l’autorizzazione dell’applicazione.

L’integrazione dell’origine segue un flusso di lavoro tra provider e consumer. Front Door richiede una connessione Private Link per l’origine. La risorsa di destinazione riceve una richiesta di connessione dell’endpoint privato che deve raggiungere lo stato approvato. Finché l’approvazione e il provisioning non sono completati, la route può segnalare errori dell’origine anche se il profilo e la configurazione della route sembrano corretti. L’approvazione è una decisione esplicita di sicurezza. Prima di accettare una richiesta inattesa, il proprietario del servizio deve verificare il profilo richiedente e la risorsa.

Il supporto di Private Link dipende dal tipo di origine e dalla disponibilità nelle diverse aree. La configurazione del gruppo di origini identifica la località del collegamento privato e i dettagli della risorsa di destinazione richiesti dall’integrazione supportata. Non copiare una configurazione da un tipo di risorsa non correlato. Verifica nella documentazione aggiornata di Front Door la destinazione precisa supportata tra App Service, Storage o altre opzioni, nonché i relativi vincoli regionali. Un endpoint privato collegato a un servizio in un contesto diverso non equivale automaticamente alla connessione gestita di Front Door all’origine.

### Configura l’origine con attenzione

Un’origine di Front Door ha un hostname del backend e un’intestazione host dell’origine. L’hostname identifica il punto a cui Front Door stabilisce la connessione. L’intestazione host indica all’applicazione quale sito o tenant deve gestire la richiesta. La convalida del nome del soggetto TLS verifica che il certificato dell’origine corrisponda all’host previsto. Spesso questi valori coincidono, ma l’instradamento personalizzato dell’applicazione può richiedere un’intestazione host diversa. Registra entrambi i valori nel piano della modifica e fai una prova con il proprietario dell’applicazione.

Quando abiliti Private Link per un’origine, seleziona la destinazione e l’area supportate, salva la configurazione e attendi la richiesta di connessione corrispondente sulla destinazione. Un amministratore con le autorizzazioni necessarie per la risorsa la esamina e l’approva. Front Door esegue quindi il provisioning del percorso privato gestito. Considera la sequenza asincrona. Aver salvato la configurazione dell’origine non prova che la connessione sia approvata, e l’approvazione della connessione non prova che l’applicazione risponda correttamente.

I probe di integrità dell’origine devono raggiungere il backend tramite il percorso dell’origine configurato. Un probe che usa un’intestazione host o un percorso rifiutato dall’app può contrassegnare l’origine come non integra. Al contrario, una risposta generica da una pagina predefinita può produrre un falso positivo. Crea un percorso di readiness che restituisca intenzionalmente uno stato di successo solo quando l’istanza è in grado di servire il carico di lavoro previsto. Se l’applicazione ha dipendenze regionali, evita che un problema in una singola dipendenza regionale renda non integre tutte le origini, a meno che questo non sia il segnale di failover desiderato.

### Proteggiti dagli aggiramenti

Private Link protegge il percorso da Front Door all’origine, ma le impostazioni di accesso alla rete pubblica sull’origine restano parte del progetto. Per un’origine App Service, configura le restrizioni di accesso o i controlli di rete supportati, così chi invia una richiesta non può usare l’hostname pubblico dell’app come percorso alternativo. Convalida il comportamento inviando una richiesta da una rete che non passa per Front Door. Il risultato previsto deve rispettare i criteri, di solito negando la connessione diretta. Non eseguire il test disabilitando ogni accesso all’origine prima che la connessione gestita di Front Door sia approvata, perché durante la configurazione potresti causare un’interruzione apparente.

Mantieni chiari i ruoli DNS. Il DNS pubblico per l’hostname del cliente punta a Front Door. L’hostname di App Service può continuare a essere risolto pubblicamente anche quando l’accesso all’applicazione è limitato. La risoluzione dei nomi non concede l’accesso. La convalida della sicurezza deve verificare sia la risoluzione sia il tentativo di connessione. Per un’origine privata, convalida lo stato di integrità di Front Door e il comportamento dell’applicazione tramite l’hostname del cliente, poi prova l’accesso diretto all’origine da un client esterno.

Adotta un rilascio graduale. Crea il profilo e l’origine di Front Door in un ambiente non di produzione, avvia e approva la connessione, verifica lo stato di integrità dell’origine e prova la route pubblica. Poi applica le restrizioni sull’origine e ripeti sia i test positivi sia quelli negativi. Durante il passaggio in produzione, controlla l’approvazione della connessione, lo stato di integrità, lo stato TLS e i log dell’applicazione. Prepara un piano di rollback che ripristini la route o i criteri dell’origine precedenti senza lasciare aperto a tempo indeterminato un accesso pubblico ampio all’origine.

### Confronta le opzioni di protezione dell’origine

| Requisito | Scelta | Cosa garantisce |
| --- | --- | --- |
| L’origine può restare pubblica, ma dovrebbe accettare solo traffico di Front Door | Controlli supportati per limitare l’origine | Filtra le richieste dirette usando l’approccio documentato per Front Door |
| L’origine deve avere una connessione di rete privata da Front Door | Origine con Private Link Premium | Usa una connessione privata approvata per i tipi di origine supportati |
| TLS del backend deve convalidare l’identità del servizio | Protocollo HTTPS per l’origine e convalida del certificato | Protegge e autentica il tratto verso l’origine |
| L’applicazione ha più aree | Gruppo di origini con probe e priorità o peso | Controlla l’idoneità in base allo stato di integrità e la distribuzione o il failover |
| L’app deve rifiutare le richieste dirette | Controlli di accesso alla rete dell’origine più un test negativo | Impedisce di aggirare il punto di ingresso previsto usando un hostname pubblico |

## Come funziona nella pratica

Un ticket di modifica riguarda `app-prod` in Europa occidentale. L’app serve `portal.contoso.example` tramite Front Door. Il profilo di Front Door è Premium perché i requisiti di sicurezza specificano l’accesso privato all’origine. L’ingegnere crea un gruppo di origini e configura l’origine App Service usando la destinazione Private Link documentata e un’area per il collegamento privato supportata. L’ingegnere abilita HTTPS verso il backend e registra l’intestazione host dell’origine usata dall’app.

Il proprietario del profilo salva l’origine. Il proprietario di App Service controlla la connessione dell’endpoint privato in sospeso nella risorsa di destinazione e conferma che la richiesta corrisponda al profilo Front Door e all’ambiente approvati. Il proprietario la approva. L’ingegnere di rete attende che lo stato della connessione e il provisioning dell’origine si stabilizzino, poi controlla lo stato di integrità del gruppo di origini. Se lo stato non è integro, l’ingegnere confronta il protocollo, il percorso, l’intestazione host e la risposta del probe configurato con un test diretto del percorso di readiness dell’applicazione. Non allenta le restrizioni di accesso come primo tentativo di risoluzione dei problemi.

Poi l’ingegnere configura la route del cliente e associa il dominio personalizzato convalidato. Il record DNS pubblico indirizza il traffico dei clienti a Front Door. È richiesto HTTPS sia dal client a Front Door sia da Front Door all’origine. L’ingegnere prova il percorso normale e un tentativo intenzionale di accesso diretto all’origine da una rete esterna controllata. La richiesta diretta deve essere negata, mentre la richiesta tramite Front Door restituisce la pagina prevista e registra nei log dell’app la richiesta inoltrata.

Una piccola matrice di richieste aiuta a evitare approvazioni ambigue:

```text
Verifica 1: https://portal.contoso.example/ tramite Front Door -> risultato atteso 200
Verifica 2: hostname pubblico App Service da client esterno -> accesso negato previsto
Verifica 3: probe di integrità dell’origine Front Door -> stato integro previsto
Verifica 4: richiesta HTTP al hostname cliente -> reindirizzamento HTTPS previsto
```

Il rapporto di test include data e ora, rete di origine, hostname, stato e stato di integrità di Front Door. Il solo codice di stato non basta se una pagina di errore personalizzata nasconde un problema dell’origine. Confronta le intestazioni della risposta e i log dell’app. Se il test 1 fallisce e il test 3 non è integro, verifica la connettività dell’origine, l’approvazione, le impostazioni del probe e TLS. Se il test 3 è integro ma il test 1 restituisce il sito sbagliato, verifica l’intestazione host e l’associazione del dominio alla route. Se il test 2 riesce inaspettatamente, la restrizione dell’origine è incompleta anche se il percorso principale del cliente funziona.

In caso di interruzione, controlla che la connessione sia ancora approvata e sottoposta a provisioning prima di ricreare le risorse. Ricreare un’origine può generare una richiesta di connessione in sospeso diversa e lasciare approvazioni obsolete. Conserva nel record della modifica l’identità dell’origine approvata e usa lo stato della connessione del servizio come prova. Durante la risposta all’incidente, evita di eliminare una connessione funzionante, a meno che il piano di risposta lo richieda.

:::predict Una connessione Front Door Private Link è approvata e il probe dell'origine è sano, ma un test esterno all'hostname pubblico App Service restituisce ancora la pagina dell'applicazione. L'origine è protetta come previsto?
No. Il percorso Front Door funzionante non dimostra che l'accesso diretto all'origine sia bloccato. Esaminare le restrizioni di accesso App Service o i controlli di rete supportati, quindi ripetere una richiesta positiva tramite l'hostname cliente e una negativa da una rete esterna. Conservare entrambi i risultati con origine, ora, host e stato di salute dell'origine. Mantenere l'autenticazione applicativa perché un percorso privato all'origine non è un controllo di autorizzazione utente.
:::

:::warning Errori comuni
- Supporre che un’origine di Front Door sia già connessa appena salvata la configurazione. Attendi l’approvazione della connessione di destinazione e il completamento del provisioning.
- Considerare Private Link un firewall per applicazioni. Mantieni i controlli di identità e autorizzazione dell’app.
- Lasciare aperto il percorso pubblico dell’origine dopo che il percorso privato funziona. Prova l’accesso diretto dall’esterno del percorso di Front Door.
- Confondere hostname dell’origine, nome del certificato e intestazione host HTTP. Convalida TLS e l’instradamento dell’app separatamente.
- Scegliere un percorso di integrità non servito dall’app con l’intestazione host effettiva. Prova la richiesta del probe esattamente come configurata.
- Usare un’area o un tipo di origine senza verificarne il supporto aggiornato. Prima della finestra di modifica, conferma l’integrazione documentata.
:::

:::exam-lens Obiettivi d’esame
- Riconoscere Front Door Premium come il livello pertinente agli scenari supportati di origine con Private Link.
- Ricostruire la sequenza asincrona di richiesta, approvazione e provisioning per un’origine privata.
- Distinguere hostname dell’origine, intestazione host, comportamento del probe e convalida del certificato TLS.
- Proteggere l’origine dagli accessi diretti che aggirano il percorso, mantenendo operativo quello di Front Door.
- Diagnosticare le origini non integre verificando approvazione della connessione, probe di integrità, associazione della route e TLS del backend.
:::

## Riepilogo

- Private Link di Front Door fornisce un percorso privato dall’edge a un’origine supportata.
- La risorsa di destinazione deve approvare la connessione prima che la route possa farvi affidamento.
- La connettività privata non sostituisce l’autenticazione dell’applicazione o le restrizioni di accesso all’origine.
- Convalida separatamente hostname dell’origine, intestazione host, probe e impostazioni TLS.
- Prova la route prevista tramite Front Door e una richiesta non autorizzata di accesso diretto all’origine.
