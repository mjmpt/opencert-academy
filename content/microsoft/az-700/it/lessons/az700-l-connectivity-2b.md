---
id: az700-l-connectivity-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: it
title: Configurare l'autenticazione e i client point-to-site
summary: Configurare i metodi di identità e i profili client point-to-site, quindi diagnosticare i problemi di autenticazione, routing, DNS e
  specifici della piattaforma.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Configure RADIUS authentication Configure authentication by using Microsoft Entra ID
  - Implement a VPN client configuration file
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - Install the client certificate on each connecting client computer
  - A P2S connection is established by starting it from the client computer
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-entra-gateway
  title: Configure Microsoft Entra authentication for P2S VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - using the new Microsoft-registered Azure VPN Client App ID
  - Configure P2S VPN gateway for Microsoft Entra ID authentication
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
Un team di analisi sanitaria sta ampliando l'accesso remoto da un piccolo progetto pilota Windows a dispositivi Windows e macOS. L'architettura di sicurezza prevede l'accesso con Microsoft Entra, mentre un gruppo di contractor con account legacy continua ad autenticarsi tramite un servizio RADIUS. Il profilo del gateway attuale è stato generato prima che venissero approvati il nuovo pool client e le impostazioni DNS. Devi configurare il percorso di autenticazione, pubblicare un pacchetto client corretto e risolvere le segnalazioni degli utenti senza indebolire i controlli di accesso.
:::

## Informazioni necessarie

### L'autenticazione con Entra ID ha prerequisiti specifici

L'autenticazione Microsoft Entra ID per Azure VPN Gateway è supportata solo con combinazioni documentate di configurazione del gateway, tipo di tunnel e client VPN. Consulta la procedura Microsoft Learn aggiornata per i requisiti relativi al tenant, al gateway e al client. L'amministratore configura i valori appropriati per tenant e audience, abilita il tunnel P2S supportato e scarica un profilo destinato a quella configurazione. Un profilo OpenVPN generico potrebbe non contenere le impostazioni specifiche di Entra necessarie per l'accesso.

La configurazione dell'identità deve seguire il principio del privilegio minimo. Assegna l'accesso solo ai gruppi che necessitano della connettività remota e verifica regolarmente l'appartenenza. L'autenticazione dimostra l'identità dell'utente, ma non concede automaticamente l'accesso a ogni applicazione o subnet. Usa i controlli di rete e l'autorizzazione delle applicazioni per limitare le risorse raggiungibili da un client autenticato. Rendi disponibili al team operativo gli errori di accesso e gli eventi di connessione VPN, evitando però la raccolta di dati personali non necessari.

Un accesso al browser riuscito può essere seguito comunque da un errore del tunnel client. Verifica che la versione installata di Azure VPN Client supporti il profilo generato e che il profilo sia stato importato correttamente. Controlla la selezione del tenant, l'idoneità dell'account e gli eventuali passaggi documentati per la registrazione del client. Confronta la configurazione dell'utente che riscontra il problema con quella di un dispositivo gestito noto come funzionante, ma non copiare token di autenticazione o segreti specifici dell'utente tra endpoint.

### L'autenticazione RADIUS delega la decisione

Con RADIUS, Azure VPN Gateway invia richieste di autenticazione al server RADIUS configurato. Il gateway deve poter raggiungere il server in rete e disporre di una configurazione corrispondente, incluso il segreto condiviso. Il servizio RADIUS deve riconoscere l'utente che si connette e restituire un esito di autorizzazione o rifiuto. Esamina insieme i log del server e la diagnostica del gateway per individuare il problema. Un timeout indica un possibile problema di raggiungibilità, firewall o disponibilità del servizio; un rifiuto esplicito indirizza l'indagine verso i criteri utente o le credenziali.

Progetta il servizio RADIUS tenendo conto della disponibilità. Se applicabile, usa la configurazione supportata con server primario e secondario, convalida le route e le regole di sicurezza dalla subnet del gateway e verifica il failover. Ruota in modo sicuro il segreto condiviso su entrambi i lati. Non inserirlo in uno script sottoposto a controllo del codice sorgente né incollarlo in un ticket. Se l'organizzazione non riesce a gestire in modo affidabile il percorso RADIUS, preferisci un metodo di autenticazione che soddisfi gli stessi requisiti con meno dipendenze.

### Autenticazione tramite certificato e requisiti client

L'autenticazione tramite certificato dipende da una catena valida dal certificato client alla radice attendibile configurata per il gateway VPN. Verifica che il certificato sia nel periodo di validità, sia destinato all'uso di autenticazione richiesto e sia installato con la relativa chiave privata sul dispositivo che si connette. Un certificato installato solo nell'archivio utente potrebbe non essere visibile a un client che richiede un certificato macchina, o viceversa. Segui la procedura di importazione specifica della piattaforma.

La revoca e il rinnovo devono essere pianificati. Un laptop smarrito non dovrebbe conservare l'accesso solo perché il file del profilo è stato rimosso da un portale. Segui il processo di gestione del ciclo di vita dei certificati dell'organizzazione e verifica come la configurazione Azure selezionata gestisce i certificati revocati o scaduti. Se sono configurate più radici attendibili, tieni traccia dei gruppi di client che dipendono da ciascuna, affinché la dismissione di una radice non disconnetta gli utenti inaspettatamente.

### Configurare e distribuire il profilo client

Il pacchetto del profilo fa parte della configurazione di produzione. Identifica il gateway e il comportamento della connessione e può includere una configurazione specifica del protocollo. Genera un nuovo profilo dopo le modifiche pertinenti al gateway e distribuiscilo tramite gli strumenti di gestione degli endpoint. Gli utenti non dovrebbero scaricare profili arbitrari da un'unità condivisa o da un collegamento che può essere sostituito senza revisione.

I sistemi operativi client differiscono per protocolli supportati, archivi dei certificati e passaggi di importazione dei profili. Mantieni istruzioni separate e verificate per ogni piattaforma. Per OpenVPN, usa l'applicazione client documentata da Microsoft per la modalità di autenticazione selezionata. Per IKEv2 o SSTP, verifica il supporto della piattaforma e la configurazione client integrata richiesta. Mantieni aggiornate le versioni client in base ai criteri per gli endpoint e verifica gli aggiornamenti in un gruppo pilota.

Se è richiesto il tunneling completo, instrada il traffico Internet dei client attraverso Azure e considera l'ispezione del firewall, la connettività in uscita e la capacità. Se usi lo split tunneling, invia tramite la VPN solo i prefissi privati approvati e documenta che il normale traffico Internet esce localmente. Il comportamento DNS deve corrispondere alla decisione di routing. Un resolver non raggiungibile attraverso il tunnel attivo non può risolvere nomi privati. Verifica sia un nome privato sia un nome esterno per confermare il percorso previsto.

### Diagnosticare sulla base delle evidenze

Raccogli la categoria dell'identità dell'utente, il sistema operativo e la versione del client, la versione del profilo, l'ora della connessione, l'indirizzo IP client assegnato, il metodo di autenticazione e il testo dell'errore pertinente. Non chiedere all'utente di inviare chiavi private, password o contenuti dei token. Confronta l'evento con la diagnostica del gateway e, per RADIUS, con il record corrispondente della richiesta sul server.

Un errore di autenticazione va esaminato a livello di identità, certificato o RADIUS. Un errore di negoziazione del tunnel richiede il controllo del supporto del protocollo, della configurazione del profilo e delle impostazioni del gateway. Se il client è connesso ma non riesce a raggiungere una subnet, analizza le route, i gruppi di sicurezza di rete, il firewall e il percorso di ritorno. Un errore di risoluzione di un nome privato richiede controlli del server DNS e del suffisso. Questo ordine evita di sostituire un profilo client funzionante per risolvere una regola applicativa non correlata.

## Come funziona nella pratica

Il team divide gli utenti in due gruppi. I dipendenti usano l'autenticazione Microsoft Entra tramite la configurazione supportata del client OpenVPN. I contractor continuano a usare RADIUS finché il loro contratto è attivo. Il team conferma che lo SKU del gateway e le impostazioni P2S supportano le configurazioni necessarie, quindi documenta quale pacchetto profilo appartiene a ciascun gruppo. Verifica che il pool di indirizzi sia univoco e che i prefissi remoti e gli indirizzi dei resolver DNS siano raggiungibili dai client.

L'operatore configura le impostazioni di autenticazione P2S nel blade del gateway di rete virtuale, salva la configurazione e recupera il pacchetto client appropriato. Le diciture esatte dell'interfaccia utente e la disposizione dei download possono cambiare con gli aggiornamenti del prodotto, quindi la procedura di modifica rimanda agli articoli Microsoft aggiornati su Entra P2S e sulla configurazione client. Il pacchetto viene analizzato, sottoposto a controllo di versione e assegnato tramite la gestione degli endpoint a un piccolo gruppo pilota.

L'esecuzione pilota acquisisce un record diagnostico minimo:

```text
Gruppo utenti: dipendente
Client: Azure VPN Client, dispositivo Windows gestito
Versione profilo: p2s-2026-12-12.2
Autenticazione: Microsoft Entra ID
Indirizzo client assegnato: 172.30.240.18
Tunnel: connesso
Ricerca DNS privata: riuscita
Test TCP applicativo: riuscito
```

Per il test dei contractor, l'ingegnere operativo verifica che il gateway possa raggiungere il server RADIUS e che il server registri la richiesta. L'account di test è autorizzato solo per il gruppo dei contractor. Il team ruota un segreto condiviso di test durante un'attività di manutenzione controllata e conferma che entrambi gli endpoint accettino il nuovo valore prima di chiudere la modifica.

La guida di supporto raggruppa gli errori per fase osservabile. Se l'utente non riesce ad accedere, verifica l'assegnazione ai gruppi e la configurazione documentata di tenant e client. Se l'accesso riesce ma non si stabilisce alcun tunnel, confronta protocollo, versione del client e profilo. Se il tunnel si stabilisce ma le risorse private non sono raggiungibili, controlla le route e i controlli di sicurezza. Se la risoluzione dei nomi privati non riesce, verifica l'indirizzo del server DNS configurato e controlla che la route passi attraverso la VPN. Se il problema riguarda una sola piattaforma, confronta il protocollo supportato e l'archivio dei certificati con i requisiti ufficiali.

Quando cambia il pool di indirizzi del gateway o il server DNS, l'amministratore crea una nuova versione del profilo, la verifica su ogni piattaforma client e la distribuisce al gruppo pilota. La distribuzione su larga scala avviene solo dopo il corretto accesso, la creazione del tunnel, la risoluzione DNS privata e l'accesso alle applicazioni. Il pacchetto precedente resta disponibile per il rollback durante il periodo di transizione approvato, poi viene ritirato affinché i nuovi dispositivi non importino impostazioni obsolete.

### Confrontare i modelli di autenticazione

| Metodo | Evidenza dell'identità | Principale dipendenza operativa | Evidenze diagnostiche tipiche |
| --- | --- | --- | --- |
| Microsoft Entra ID | Accesso dell'utente con una configurazione client supportata | Tenant, assegnazione ai gruppi e client VPN compatibile | Record di accesso e versione del profilo client |
| RADIUS | Decisione di autenticazione del servizio RADIUS centralizzato | Raggiungibilità del gateway e stato del servizio RADIUS | Evento del gateway e voce corrispondente nel log RADIUS |
| Certificato | Certificato client concatenato alla radice attendibile configurata | Emissione, protezione della chiave privata, rinnovo e revoca | Catena del certificato, validità e archivio client |

:::predict Gli utenti Windows e macOS richiedono l'autenticazione Entra, mentre i contractor usano ancora RADIUS; il profilo client generato precede una modifica approvata del pool e del DNS. Che cosa va corretto per primo?
Confermare i prerequisiti di autenticazione del gateway e il supporto delle piattaforme client, rigenerare il profilo con il pool e le impostazioni DNS approvati e distribuire il pacchetto corretto a ciascun gruppo. Testare separatamente il percorso RADIUS dei contractor e mantenerne l'ambito di accesso previsto.
:::
```oca-lab
{
  "id": "az700-connectivity-2b-client-auth-profile",
  "type": "branch",
  "title": "Pubblicare il profilo P2S corretto per ogni gruppo di utenti",
  "start": "profile",
  "nodes": {
    "profile": {
      "prompt": "Un pilot Windows e macOS richiede l'autenticazione Entra, ma il pacchetto corrente precede una modifica approvata del pool di indirizzi e del DNS. Che cosa deve fare per prima cosa il team?",
      "choices": [
        {
          "label": "Modificare il vecchio pacchetto su ogni portatile e lasciare invariato il profilo del gateway.",
          "verdict": "avoid",
          "outcome": "Le configurazioni client possono divergere dal gateway e tra loro.",
          "explain": "Il profilo deve corrispondere alle impostazioni approvate del gateway. Un pacchetto generato in modo ripetibile fornisce al pilot una configurazione coerente di route e DNS."
        },
        {
          "label": "Verificare i prerequisiti del gateway e dei client, quindi generare e testare un nuovo profilo Entra con i valori approvati del pool e del DNS.",
          "verdict": "best",
          "outcome": "Il pacchetto corrisponde alla configurazione approvata corrente e alle piattaforme client testate.",
          "explain": "Un vecchio pacchetto client può contenere impostazioni obsolete del pool o del DNS. Confermare il supporto della piattaforma e pubblicare un nuovo profilo prima della distribuzione.",
          "next": "contractor"
        }
      ]
    },
    "contractor": {
      "prompt": "I contractor continuano a usare RADIUS. Come va gestito il loro percorso di accesso durante il rollout di Entra?",
      "choices": [
        {
          "label": "Mantenere RADIUS come percorso di autenticazione separato, documentato e testato, con l'ambito di utenti e rete previsto.",
          "verdict": "best",
          "outcome": "La migrazione del personale può proseguire senza ampliare o interrompere silenziosamente l'accesso dei contractor.",
          "explain": "Lo scenario richiede due gruppi di autenticazione. Convalidare ciascun percorso e mantenerne esplicito l'ambito di accesso, anziché presumere che un solo profilo vada bene per entrambi."
        },
        {
          "label": "Passare i contractor al profilo Entra senza verificare la preparazione delle identità o la compatibilità dei client.",
          "verdict": "avoid",
          "outcome": "I contractor potrebbero perdere l'accesso o ricevere un profilo i cui requisiti di autenticazione non possono soddisfare.",
          "explain": "Prima di modificare un profilo, verificare metodo di autenticazione, preparazione degli utenti e supporto dei client per ciascun gruppo."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- **Usare un profilo per una modalità di autenticazione errata.** Genera e distribuisci il pacchetto associato al tunnel e al metodo di identità configurati.
- **Presumere che l'accesso con identità conceda un ampio accesso alla rete.** Applica l'autorizzazione di rete e delle applicazioni dopo l'autenticazione.
- **Ignorare la raggiungibilità RADIUS.** Un criterio utente corretto non è utile se il gateway non riesce a contattare il server.
- **Condividere chiavi private dei certificati.** Emetti credenziali adatte ai dispositivi e proteggine il ciclo di vita.
- **Testare un solo sistema operativo.** Convalida le versioni client effettive, l'importazione dei profili e gli archivi dei certificati su ogni piattaforma supportata.
- **Confondere lo stato della connessione con la riuscita di DNS o delle applicazioni.** Verifica il resolver, il nome privato, la route e la porta dell'applicazione come passaggi separati.
:::

:::exam-lens Focus sull'esame
- Configurare l'autenticazione Entra ID, RADIUS o tramite certificato solo con requisiti compatibili di tunnel e client.
- Individuare il ruolo delle impostazioni del tenant, dell'assegnazione degli utenti, della raggiungibilità RADIUS e delle radici dei certificati attendibili.
- Selezionare e distribuire il pacchetto di configurazione client corretto.
- Risolvere i problemi di accesso, creazione del tunnel, route, DNS e accesso alle applicazioni come fasi distinte.
- Riconoscere che i requisiti del sistema operativo e del software client influenzano la progettazione.
:::

## Riepilogo

- La scelta del metodo di autenticazione introduce dipendenze specifiche per l'identità e la disponibilità.
- Entra ID P2S richiede la combinazione documentata di configurazione del gateway e del client.
- RADIUS dipende dalla raggiungibilità del server, da impostazioni corrispondenti e da un servizio disponibile.
- L'accesso tramite certificato richiede radici attendibili, chiavi private protette e gestione del ciclo di vita.
- I profili client devono corrispondere al tunnel configurato ed essere verificati su ogni piattaforma supportata.
- La diagnosi deve procedere dai controlli di autenticazione a quelli di tunnel, route, DNS e applicazioni.
