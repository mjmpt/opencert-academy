---
id: az700-l-connectivity-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: it
title: Pianificare l’accesso VPN da punto a sito
summary: Scegliere opzioni compatibili per tunnel e autenticazione punto a sito, quindi convalidare pool di indirizzi, profili client, route e
  DNS.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Select an appropriate virtual network gateway SKU for point-to-site VPN requirements
  - Select and configure a tunnel type
  - Select an appropriate authentication method
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - A P2S connection is established by starting it from the client computer
  - Install the client certificate on each connecting client computer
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
Una società di consulenza deve consentire ai tecnici di raggiungere subnet private di Azure da laptop gestiti mentre sono in viaggio. Il team di sicurezza richiede l’autenticazione individuale, una configurazione client controllata e una procedura chiara per il rinnovo dei certificati. Un pilot si connette correttamente da un laptop, ma non da un altro perché il client usa un sistema operativo diverso e un’opzione tunnel incompatibile. Devi scegliere una soluzione punto a sito e predisporre una distribuzione ripetibile dei client.
:::

## Cosa devi sapere

### Comprendere il percorso punto a sito

Una VPN punto a sito (P2S) crea una connessione crittografata tra un singolo client e un gateway di rete virtuale di Azure. Il client riceve un indirizzo VPN dal pool di indirizzi configurato. Azure instrada il traffico del client verso la rete virtuale selezionata e le reti connesse in base alle route del gateway e della rete. Il pool non deve sovrapporsi alla rete virtuale, alle reti locali o ad altri pool client che partecipano allo stesso ambiente instradato.

L’accesso P2S è utile per gli utenti mobili o remoti che hanno bisogno di connettività alla rete privata senza un dispositivo edge dedicato per una connessione da sito a sito. Non sostituisce automaticamente i controlli di accesso a livello applicativo. Un client connesso ha comunque bisogno di route, risoluzione DNS e autorizzazioni per raggiungere il servizio previsto. Limita gli intervalli di indirizzi e le regole di rete alle esigenze aziendali e monitora gli eventi di accesso del gateway e dei client.

Lo SKU e la configurazione del gateway limitano i tipi di tunnel e le funzionalità che possono essere abilitati. Consulta la matrice di supporto aggiornata di Azure VPN Gateway per lo SKU selezionato, i sistemi operativi e il tipo di autenticazione. Non dedurre il supporto basandoti solo sull’app client. Un pacchetto client generato per un tipo di tunnel potrebbe non contenere la configurazione corretta per un altro.

### Scegliere insieme tipo di tunnel e autenticazione

Azure P2S supporta più protocolli tunnel, con un supporto che varia in base alla piattaforma e alla configurazione del gateway. OpenVPN usa TLS ed è spesso utile quando i client devono supportare un’ampia gamma di piattaforme o l’autenticazione con Entra ID. IKEv2 è un’opzione basata su IPsec con requisiti di supporto specifici per il sistema operativo. SSTP ha i propri vincoli di client e piattaforma. Scegli in base ai client richiesti, al metodo di autenticazione, ai criteri di rete e alle funzionalità del gateway, quindi verifica la tabella di supporto aggiornata.

L’autenticazione determina come Azure convalida l’utente o il dispositivo che si connette. L’autenticazione tramite certificato usa un certificato radice attendibile configurato sul gateway e un certificato client installato su ogni dispositivo. Il certificato client deve risalire al certificato radice attendibile ed essere valido. Questo metodo richiede procedure sicure di emissione, distribuzione, rinnovo e revoca. Un profilo client copiato senza un certificato valido non è sufficiente.

L’autenticazione Microsoft Entra ID fornisce l’accesso basato sull’identità per le configurazioni OpenVPN supportate. Richiede la configurazione corretta del gateway, le impostazioni del tenant e un client VPN compatibile. Gli amministratori devono convalidare i requisiti documentati relativi al pubblico e al client, senza presumere che qualsiasi dispositivo aggiunto a Entra possa connettersi. L’accesso condizionale e l’assegnazione degli utenti vanno progettati insieme alla configurazione dell’identità, ma non sostituiscono la segmentazione a livello di rete.

L’autenticazione RADIUS delega l’autenticazione degli utenti a un server RADIUS. Il gateway Azure deve essere configurato per raggiungere l’endpoint RADIUS e le impostazioni di client e server devono corrispondere. Può integrarsi con una piattaforma di autenticazione esistente, ma introduce una dipendenza dalla disponibilità del server e dalla raggiungibilità di rete. Pianifica un servizio RADIUS ridondante e testa l’intera catena, inclusa la gestione dei segreti condivisi, prima della distribuzione.

### Configurazione e instradamento dei client

Dopo aver configurato P2S, scarica o genera il profilo client VPN usando il flusso di lavoro supportato nel portale, con PowerShell o con CLI. Il pacchetto può includere la configurazione per i sistemi operativi client e i tipi di tunnel supportati. Distribuisci solo il profilo pertinente. Proteggi le chiavi private e i certificati client e fornisci istruzioni di installazione adatte alla piattaforma dei dispositivi gestiti.

Le route client determinano quali destinazioni usano la VPN. A seconda della progettazione, il client può inviare attraverso il tunnel il traffico diretto ai prefissi Azure, lasciando localmente il normale traffico Internet, oppure instradare tramite Azure un insieme più ampio di traffico. Valuta con attenzione il comportamento dello split tunneling. Se i nomi DNS non vengono risolti mentre la connettività IP funziona, controlla la configurazione DNS del client e i server DNS raggiungibili attraverso il tunnel. Un tunnel funzionante non garantisce che il client abbia ricevuto il suffisso DNS o il resolver previsto.

Quando cambia un prefisso di rete virtuale o di una rete connessa, aggiorna il gateway e rigenera o ridistribuisci la configurazione client se il flusso di lavoro documentato lo richiede. I profili precedenti potrebbero non includere le nuove route o indirizzare gli utenti a una configurazione del gateway non aggiornata. Assegna una versione ai pacchetti client e registra la data, il tunnel supportato e i criteri di scadenza dei certificati. Non inviare chiavi private tramite email e non conservarle in una cartella pubblica condivisa.

### Decidere usando una matrice dei requisiti

| Requisito | Domanda di progettazione | Evidenza prima della distribuzione |
| --- | --- | --- |
| Client gestiti Windows e macOS | Quali protocolli tunnel sono supportati da ciascun sistema operativo? | Matrice aggiornata di supporto di Azure per client e gateway |
| Identità individuale e criteri centralizzati | L’autenticazione Entra è supportata per il tunnel selezionato? | Requisiti di configurazione di tenant, client e gateway |
| Infrastruttura di autenticazione esistente | Il gateway può raggiungere il server RADIUS in modo affidabile? | Raggiungibilità, ridondanza e processo per i segreti condivisi |
| Affidabilità specifica per dispositivo | È possibile emettere e revocare certificati in modo sicuro? | Procedure per attendibilità della radice, rinnovo e revoca |
| Accesso solo ad Azure | Quali prefissi di rete virtuale e impostazioni DNS devono ricevere i client? | Profilo generato e test di risoluzione dei nomi end-to-end |
| Ispezione estesa del traffico | Il traffico Internet dei client deve attraversare Azure? | Progettazione delle route, capacità del firewall e responsabilità operative |

## Come funziona nella pratica

La società di consulenza supporta laptop Windows e un gruppo più ridotto di dispositivi macOS. Per prima cosa, il team registra le subnet Azure richieste, i prefissi locali, il pool di indirizzi client e i server DNS. Verifica che `172.30.240.0/24` non sia utilizzato negli ambienti connessi. L’amministratore verifica che lo SKU del gateway VPN selezionato supporti la configurazione scelta di autenticazione OpenVPN ed Entra nell’area di destinazione. Solo a quel punto il team abilita P2S e configura il pool di indirizzi e le impostazioni di autenticazione.

Il flusso di lavoro nel portale è: aprire il gateway di rete virtuale, selezionare la configurazione punto a sito, configurare il pool di indirizzi, scegliere un tipo di tunnel e un metodo di autenticazione supportati, salvare e poi scaricare il profilo client. Le etichette esatte possono cambiare, quindi durante una modifica in produzione consulta la guida aggiornata di Learn. Il profilo generato viene testato su un dispositivo gestito per ciascun sistema operativo prima della distribuzione tramite la gestione degli endpoint.

Una checklist del pilot distingue la connessione dall’accesso ai servizi:

```text
1. Installare il client VPN approvato e il profilo corrente.
2. Eseguire l’autenticazione con l’identità assegnata o il certificato rilasciato.
3. Confermare che il client riceva un indirizzo da 172.30.240.0/24.
4. Confermare che la route privata Azure prevista utilizzi l’interfaccia VPN.
5. Risolvere il nome del servizio interno usando il resolver previsto.
6. Connettersi alla porta applicativa approvata.
7. Disconnettersi e confermare la rimozione della route client.
```

Se l’autenticazione utente riesce ma il nome dell’applicazione non viene risolto, controlla le impostazioni del server DNS e la route verso il resolver. Se il DNS risolve il nome ma la connessione scade, verifica NSG, regole del firewall, route effettive e listener dell’applicazione. Se un dispositivo non riesce a stabilire un tunnel, confronta la versione del sistema operativo e del client, il tunnel selezionato, la validità del certificato e la data di generazione del profilo con quelle del dispositivo funzionante.

Per l’autenticazione tramite certificato, emetti un certificato client individuale dalla PKI approvata dall’organizzazione. Installa nel gateway il certificato radice di emissione, carica la catena di certificati client pubblici come richiesto dal flusso di lavoro supportato e installa sul dispositivo gestito il certificato client con la relativa chiave privata. Conserva i registri di emissione e revoca. Per l’autenticazione Entra, assegna l’accesso solo agli utenti che ne hanno bisogno e convalida l’accesso usando il client ufficiale e la configurazione del tenant. Per RADIUS, verifica la raggiungibilità dal gateway al server e i registri di autenticazione prima di estendere il pilot.

Quando il team aggiorna un prefisso di indirizzi, crea una nuova versione del profilo, la testa sui dispositivi pilota e poi la distribuisce alla flotta. Comunica la data di dismissione del profilo precedente e rimuove dalla distribuzione i pacchetti obsoleti. La procedura operativa include un percorso di rollback e un contatto di supporto, ma non pubblica credenziali condivise o chiavi private.

:::predict Un portatile gestito si connette con P2S, mentre un secondo sistema operativo non funziona con un'opzione tunnel incompatibile; che cosa va standardizzato nel rollout?
Scegliere un tipo di tunnel supportato da ogni piattaforma client e associarlo al metodo di autenticazione richiesto. Pubblicare un profilo testato con il pool di indirizzi approvato, le route, il DNS e le istruzioni di rinnovo, quindi convalidarlo su ogni sistema operativo durante il pilot.
:::

:::warning Errori comuni
- **Scegliere un tunnel basandosi solo sulle preferenze.** Conferma il supporto per lo SKU del gateway, l’opzione di autenticazione e tutti i sistemi operativi client.
- **Sovrapporre il pool client ad altri intervalli.** Verificalo rispetto agli intervalli di Azure, del datacenter, delle filiali e degli altri accessi remoti.
- **Considerare l’accesso riuscito come autorizzazione di rete.** Testa separatamente route, DNS, NSG, firewall e autorizzazioni dell’applicazione.
- **Distribuire profili obsoleti.** Assegna una versione alla configurazione generata e riemettila quando cambiano le impostazioni del gateway o i requisiti delle route.
- **Usare certificati senza controlli del ciclo di vita.** Definisci emissione, protezione, scadenza, rinnovo e revoca prima della distribuzione estesa.
- **Presumere che l’autenticazione Entra funzioni con qualsiasi protocollo client.** Convalida il tunnel e il flusso di lavoro client supportati nelle documentazioni Microsoft aggiornate.
:::

:::exam-lens Focus sull’esame
- Scegliere un tipo di tunnel P2S in base alla piattaforma client e ai requisiti delle funzionalità.
- Confrontare l’autenticazione tramite certificato, Microsoft Entra ID e RADIUS e le rispettive dipendenze.
- Riconoscere la compatibilità dello SKU del gateway e del sistema operativo come vincoli di progettazione.
- Comprendere il pool di indirizzi client, le route, il DNS e il profilo di configurazione generato.
- Diagnosticare separatamente i problemi lato client e quelli di autenticazione, gateway e percorso applicativo.
:::

## Riepilogo

- P2S fornisce ai singoli client remoti un percorso crittografato verso un gateway VPN Azure.
- Il pool di indirizzi client va pianificato considerando tutte le reti instradate.
- Tipo di tunnel, SKU del gateway, autenticazione e sistema operativo client devono essere compatibili.
- L’autenticazione tramite certificato, Entra ID e RADIUS richiede configurazioni e operazioni diverse.
- Profili generati, route, DNS e criteri applicativi influiscono tutti sull’esperienza finale dell’utente.
- Testa ogni piattaforma client e l’intero percorso verso il servizio prima della distribuzione estesa.
