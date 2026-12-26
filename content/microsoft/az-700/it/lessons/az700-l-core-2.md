---
id: az700-l-core-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: it
title: Configurare la risoluzione dei nomi VNet e le zone DNS
summary: Scegliere DNS fornito da Azure o DNS personalizzato per una VNet, configurare il comportamento di risoluzione dei nomi e usare zone DNS
  pubbliche e private per lo spazio dei nomi appropriato.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-name-resolution-for-vms-and-role-instances
  title: Azure Virtual Network name resolution (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure virtual networks support multiple name resolution methods
- url: https://learn.microsoft.com/en-us/azure/dns/private-dns-overview
  title: Azure Private DNS overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Private DNS manages and resolves domain names in the virtual network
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
Un’organizzazione del settore retail trasferisce un livello web e un database in una nuova VNet spoke. I server web riescono a risolvere i siti web pubblici, ma non il nome privato del database, mentre gli utenti delle filiali continuano a dipendere da un server DNS locale per i nomi interni. Serve una progettazione della risoluzione dei nomi che funzioni in Azure e attraverso il confine ibrido.
:::

## Informazioni da conoscere

### Il DNS è una dipendenza distinta dalla raggiungibilità IP

Una route funzionante non garantisce che un'applicazione riesca a trovare la propria destinazione. La risoluzione dei nomi traduce un nome, come `orders-db.internal.example`, in un indirizzo. Un client può avere connettività di rete e continuare a non funzionare perché interroga il resolver sbagliato, non dispone di un collegamento alla zona oppure riceve un record relativo all'endpoint errato.

Per impostazione predefinita, le macchine virtuali di Azure usano il DNS fornito da Azure per la risoluzione dei nomi. Il DNS fornito da Azure può risolvere gli hostname all'interno di una VNet e i nomi pubblici. Il resolver della piattaforma Azure usa l'indirizzo speciale 168.63.129.16. Questo indirizzo è un IP virtuale della piattaforma, non un normale indirizzo VM da inserire in una subnet. La risoluzione dei nomi fornita da Azure è comoda per gli scenari VNet di base, ma non rende automaticamente visibili ai workload Azure le zone private arbitrarie locali.

Una VNet può usare il DNS fornito da Azure o gli indirizzi IP di server DNS personalizzati. La configurazione DNS del server si applica alle VM nella VNet. Quando cambia l'impostazione DNS della VNet, le VM esistenti potrebbero aver bisogno di rinnovare il lease DHCP o di essere riavviate prima di usare la nuova configurazione del resolver. Le nuove VM ricevono l'impostazione durante la configurazione di rete. Pianificare la modifica come un aggiornamento che può influire sui client, non come una semplice modifica di una proprietà nel portale.

### Scegliere il DNS fornito da Azure o un DNS personalizzato

Usare il DNS fornito da Azure quando i workload hanno bisogno di una semplice risoluzione degli host nella VNet e dei nomi pubblici, senza requisiti di interrogazione di una piattaforma DNS aziendale centralizzata. Usare un DNS personalizzato quando l'organizzazione necessita di inoltro condizionale specifico, spazi dei nomi di directory integrati, filtraggio o criteri centralizzati per il resolver. Un resolver personalizzato può essere una VM server DNS, un server locale raggiungibile tramite connettività oppure Azure DNS Private Resolver.

Quando una VNet usa server DNS personalizzati, questi server devono essere raggiungibili e configurati per risolvere tutti gli spazi dei nomi necessari. Un server che conosce solo le zone aziendali può interrompere le ricerche pubbliche se non inoltra gli spazi dei nomi sconosciuti a un resolver ricorsivo appropriato. Allo stesso modo, un resolver che conosce i nomi pubblici ma non le zone private Azure non consente alle applicazioni di trovare gli indirizzi dei servizi privati. Documentare il percorso delle query per ogni spazio dei nomi.

### Zone DNS pubbliche

Le zone pubbliche Azure DNS ospitano record autorevoli pubblicati nel sistema DNS pubblico. Creare una zona pubblica in Azure non delega automaticamente un dominio ad Azure. Il registrar del dominio o la zona DNS padre deve indirizzare i record dei name server ai name server assegnati alla zona Azure DNS. Finché tale delega non esiste, i resolver esterni possono continuare a interrogare il precedente provider autorevole.

Un record pubblico dovrebbe indirizzare i client all'endpoint pubblico previsto. Per un servizio con un frontend pubblico stabile, un record A o AAAA può fare riferimento a un indirizzo. In alcuni casi supportati, un record set alias può fare riferimento a risorse Azure ed evitare un indirizzo hardcoded. I record DNS non creano la risorsa di destinazione e non concedono accesso di rete. L'endpoint deve esistere, accettare il traffico e usare un certificato corrispondente all'hostname richiesto quando si usa TLS.

### Zone DNS private e collegamenti alle VNet

Le zone Azure Private DNS forniscono la risoluzione dei nomi all'interno delle reti virtuali collegate senza esporre quei record nella gerarchia DNS pubblica. Una zona privata è utile per l'individuazione di servizi tra workload privati e per associare un nome di servizio privato all'indirizzo di un endpoint privato. Una zona privata deve essere collegata a una VNet prima che le VM in quella VNet possano risolverne i record tramite il DNS fornito da Azure.

Una zona DNS privata può essere collegata a più VNet, incluse VNet in sottoscrizioni diverse, se autorizzazioni e configurazione lo consentono. Il collegamento alla VNet definisce l'ambito della risoluzione. Non esegue il peering delle VNet, non crea route e non autorizza connessioni applicative. Una VM può risolvere un nome privato e continuare a non raggiungere l'indirizzo se non esiste un percorso di rete o un'autorizzazione del firewall.

La registrazione automatica è una proprietà di un collegamento a una zona privata che consente la registrazione automatica dei record delle VM supportate. Non è un meccanismo generale di registrazione per ogni risorsa Azure. Una zona privata usata per il DNS di Private Endpoint segue un modello di integrazione specifico. Non abilitare la registrazione automatica solo perché una zona è privata. Seguire i nomi di zona e i modelli di collegamento documentati per il servizio, così da evitare record in conflitto.

### Comprendere il percorso di risoluzione

Per una VM Azure che usa il DNS fornito da Azure, una query per un nome di zona privata riceve risposta quando la zona pertinente è collegata alla VNet e il record esiste. Se la VNet usa DNS personalizzato, i client inviano invece la query a quel server. Il server personalizzato deve quindi avere un percorso di inoltro o hosting per risolvere lo spazio dei nomi privato di Azure. Il collegamento della zona privata non reindirizza automaticamente le query provenienti da un server DNS personalizzato arbitrario.

Un'architettura DNS spesso deve gestire più di uno spazio dei nomi: record pubblici per i clienti, record privati per gli endpoint dei servizi interni e record aziendali gestiti in sede. Decidere quale resolver è autorevole per ogni zona e quale resolver inoltra le query a un altro. Evitare di creare la stessa zona privata in modo indipendente in più punti con record incoerenti. Copie autorevoli in conflitto generano risposte diverse a seconda del percorso seguito dal client.

### Confrontare i tipi di zona e le scelte del resolver

| Opzione | Visibilità e ruolo | Caso d'uso comune |
| --- | --- | --- |
| DNS fornito da Azure | Resolver della piattaforma Azure per le query sui nomi della VNet e pubblici | Workload Azure di base senza criteri personalizzati |
| Server DNS personalizzato | Resolver scelto dall'organizzazione e configurato sulla VNet | Zone aziendali, inoltro condizionale o controlli centralizzati |
| Zona pubblica Azure DNS | Record pubblici autorevoli dopo la configurazione della delega | Record di dominio esposti a Internet |
| Zona Azure Private DNS | Record privati visibili tramite le VNet collegate | Nomi interni e record degli endpoint privati |
| DNS Private Resolver | Endpoint gestiti per l'inoltro DNS in ingresso e in uscita | Risoluzione ibrida senza gestire VM DNS |

## Funzionamento pratico

Il team retail sceglie una zona privata denominata `internal.example` per i record dei workload e la collega alla VNet dell'applicazione. Il DNS fornito da Azure resta configurato per la VNet. Il team crea un record A per `orders-db.internal.example` che punta all'indirizzo privato del database, quindi lo verifica da una VM nella VNet collegata. Conferma separatamente che una route e una regola di sicurezza di rete consentano all'applicazione di connettersi a quell'indirizzo.

È possibile creare un collegamento alla VNet con Azure CLI. L'esempio presuppone che entrambe le risorse esistano già e che l'operatore abbia l'autorizzazione a collegare la VNet alla zona.

```bash
az network private-dns link vnet create \
  --resource-group rg-dns-prod \
  --zone-name internal.example \
  --name link-app-east \
  --virtual-network vnet-app-east \
  --registration-enabled false
```

La scelta `registration-enabled` è intenzionale. La zona viene usata per i record dell'applicazione e degli endpoint privati, non per la registrazione automatica degli hostname delle VM. L'amministratore DNS crea o gestisce quindi i record set necessari seguendo il flusso di lavoro documentato per la zona. Un test da una VM Azure esegue `nslookup orders-db.internal.example` e verifica sia il record restituito sia il resolver che ha risposto.

Per gli utenti delle filiali, l'organizzazione non può presumere che il collegamento di una zona privata alla VNet Azure modifichi il comportamento del DNS locale. La progettazione deve fornire un percorso di inoltro, argomento trattato nella lezione successiva con Azure DNS Private Resolver. Durante la distribuzione, eseguire i test da ogni classe di client: una VM Azure che usa il DNS fornito da Azure, una VM che usa l'impostazione DNS personalizzata attuale e una workstation locale. Una ricerca riuscita da un client non dimostra che gli altri percorsi delle query siano configurati.

Per un dominio pubblico destinato ai clienti, il team ospita la zona pubblica in Azure DNS solo dopo aver coordinato la delega dei name server autorevoli. Verifica il record pubblico da un resolver esterno e controlla che l'endpoint di destinazione e il certificato TLS siano pronti. I record privati e pubblici possono usare nomi correlati, ma il team considera le rispettive zone autorevoli e la visibilità per i client come decisioni progettuali distinte.

:::predict Il livello web risolve i nomi pubblici, ma una VM nel nuovo spoke non risolve `orders-db.internal.example`; il database ha l'indirizzo privato `10.22.4.10`. Che cosa deve verificare per primo il responsabile DNS?

Confermare che la zona DNS privata `internal.example` contenga il record A previsto e sia collegata al VNet applicativo. Risolvere il nome da una VM in quel VNet collegato, quindi controllare separatamente routing e sicurezza di rete se l'indirizzo privato restituito non è raggiungibile. La risoluzione di nomi pubblici non dimostra che esistano il record della zona privata o il collegamento al VNet.
:::

```oca-lab
{
  "id": "az700-core2-private-dns-v1",
  "type": "branch",
  "title": "Separare la risoluzione dei nomi privati dalla raggiungibilità",
  "start": "record",
  "nodes": {
    "record": {
      "prompt": "I nomi pubblici si risolvono dallo spoke, ma `orders-db.internal.example` no. Qual è il primo controllo DNS da eseguire?",
      "choices": [
        {
          "label": "Verificare il record A in `internal.example`, confermare che la zona sia collegata al VNet applicativo e testare la risoluzione da lì.",
          "verdict": "best",
          "outcome": "Il risultato mostra se la VM può ricevere l'indirizzo privato previsto per il database.",
          "explain": "Un record di zona privata è visibile a un VNet tramite il collegamento appropriato; il successo del DNS pubblico non dimostra che la configurazione privata esista.",
          "next": "path"
        },
        {
          "label": "Sostituire il design DNS del VNet con un record pubblico per il database privato.",
          "verdict": "avoid",
          "outcome": "La modifica esporrebbe un design di risoluzione dei nomi errato e non renderebbe visibile la zona privata.",
          "explain": "Lo scenario richiede la risoluzione di nomi privata per un indirizzo privato del database."
        }
      ]
    },
    "path": {
      "prompt": "La VM collegata ora risolve il nome in `10.22.4.10`, ma la connessione applicativa continua a fallire. Quali evidenze dovrebbe verificare il team?",
      "choices": [
        {
          "label": "Aggiungere un'altra copia dello stesso record A prima di controllare il percorso di rete.",
          "verdict": "avoid",
          "outcome": "Il record duplicato non risolve il fallimento della connessione all'indirizzo risolto.",
          "explain": "Una volta risolto l'indirizzo previsto, la questione restante è la raggiungibilità di rete, non la duplicazione dei dati DNS."
        },
        {
          "label": "Esaminare la route effettiva e la regola di sicurezza di rete applicabile al flusso tra applicazione e database.",
          "verdict": "best",
          "outcome": "Il team può distinguere il successo DNS da un distinto errore di connettività.",
          "explain": "Una risposta privata corretta non dimostra che esistano una route consentita o una connessione TCP."
        }
      ]
    }
  }
}
```

:::warning Errori comuni
- Presumere che la configurazione DNS crei route. La risoluzione restituisce un indirizzo; routing e regole del firewall continuano a determinare se il client può raggiungerlo.
- Modificare l'impostazione del server DNS di una VNet e aspettarsi che tutte le VM in esecuzione la recepiscano immediatamente. Pianificare l'aggiornamento DHCP o il riavvio della VM, quando necessario.
- Collegare una zona DNS privata e aspettarsi che un server DNS personalizzato la interroghi automaticamente. Configurare un percorso di inoltro per i client che usano resolver personalizzati.
- Creare una zona pubblica senza aggiornare la delega del dominio padre o del registrar. La zona non è autorevole su Internet finché non viene delegata.
- Abilitare la registrazione automatica della zona privata per un caso d'uso che richiede record espliciti del servizio. Usare il comportamento di registrazione adatto allo scopo della zona.
- Presumere che il DNS fornito da Azure risolva ogni spazio dei nomi privato aziendale. Predisporre una progettazione di inoltro personalizzata o gestita per tali zone.
:::

:::exam-lens Argomenti d'esame
- Scegliere il DNS fornito da Azure o un DNS personalizzato in base alle origini dei nomi e ai requisiti dei criteri.
- Distinguere le zone pubbliche autorevoli dalle zone private collegate alle VNet.
- Identificare cosa fa un collegamento a una VNet e cosa non fa.
- Selezionare la registrazione automatica solo per gli scenari supportati di registrazione delle VM.
- Ricostruire il percorso del resolver quando i client Azure e locali necessitano degli stessi nomi privati.
:::

## Riepilogo

- La risoluzione dei nomi è una dipendenza indipendente dal routing di rete.
- Il DNS fornito da Azure è il resolver predefinito della VNet; il DNS personalizzato richiede un percorso completo per le query.
- Le zone DNS pubbliche richiedono la delega del dominio per diventare autorevoli all'esterno.
- Le zone DNS private risolvono i nomi tramite le VNet collegate e restano separate dal DNS pubblico.
- I collegamenti alle zone non creano connettività e non riconfigurano server DNS personalizzati arbitrari.
- Verificare la risoluzione da ogni percorso client dopo qualsiasi modifica DNS.
