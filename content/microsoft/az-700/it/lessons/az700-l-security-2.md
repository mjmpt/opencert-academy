---
id: az700-l-security-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-2
lang: it
title: Distribuire e gestire Azure Firewall e gli hub protetti
summary: Selezionare i tipi di regole di Azure Firewall, le configurazioni di distribuzione e gli ambiti dei criteri, quindi convalidare il routing
  e la gestione tramite Firewall Manager.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/firewall/overview
  title: Azure Firewall overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Firewall is a cloud-native, intelligent network firewall security service
  - It's a fully stateful firewall as a service
  - 'Azure Firewall is available in three SKUs: Basic, Standard, and Premium'
- url: https://learn.microsoft.com/en-us/azure/firewall/tutorial-firewall-deploy-portal
  title: Deploy and configure Azure Firewall using the Azure portal (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - create a simplified single virtual network with two subnets
  - Configure an application rule to allow access to www.google.com
  - The www.google.com request should succeed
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
Un assicuratore regionale sta trasferendo un’applicazione per la gestione dei sinistri in Azure. Il team di sicurezza richiede l’ispezione del traffico in uscita, la pubblicazione controllata dei servizi in ingresso e un unico modello di criteri revisionabile centralmente. Il team di rete dispone di una VNet hub e di diverse spoke per i carichi di lavoro, ma le regole risiedono attualmente in appliance separate e le richieste di modifica sono difficili da verificare. Questa lezione seleziona una progettazione supportata di Azure Firewall e applica i criteri nell’ambito corretto.
:::

## Informazioni necessarie

### Ruolo del firewall e percorsi del traffico

Azure Firewall è un servizio gestito di sicurezza di rete con stato. Filtra il traffico in base alle regole configurate di rete, applicazione e threat intelligence. L’ispezione con stato significa che i pacchetti di risposta di una connessione consentita vengono tracciati come parte del relativo flusso. Non è un firewall host e la sua presenza in un hub non forza automaticamente il passaggio di ogni pacchetto delle spoke. Le route devono indirizzare al firewall il traffico previsto e il firewall deve disporre di regole che consentano il flusso.

Prima di scegliere le regole, suddividi i requisiti in classi di traffico. Le regole di rete confrontano indirizzi, protocolli e porte. Le regole applicative supportano HTTP, HTTPS e altri protocolli applicativi supportati in uscita, usando destinazioni come i nomi di dominio completi. Le regole NAT traducono le destinazioni in ingresso. Questi tipi di regole rispondono a esigenze diverse. Una regola di rete è appropriata per un indirizzo privato e una porta fissi; una regola applicativa è più chiara quando il requisito indica un endpoint di servizio approvato. Non usare un’autorizzazione di rete ampia solo perché è più rapida da scrivere.

I criteri di Azure Firewall offrono una modalità riutilizzabile per gestire raccolte di regole e impostazioni. Un criterio può essere associato a un firewall e può ereditare da un criterio padre, consentendo una baseline centrale e un criterio regionale più circoscritto. I gruppi di raccolte di regole definiscono l’organizzazione amministrativa e le priorità. All’interno di una raccolta, l’ordine delle regole e l’azione determinano se il traffico viene consentito o negato. Se una modifica locale sembra inefficace, esamina i criteri effettivi e la relativa ereditarietà. Azure Firewall Manager coordina criteri e distribuzioni tra firewall e hub virtuali protetti. Il firewall esegue l’ispezione; Manager è il piano di gestione che organizza le distribuzioni e i criteri.

### Scegliere la configurazione di distribuzione

In genere, una progettazione hub e spoke colloca un firewall nell’hub e instrada verso di esso il traffico in uscita delle spoke usando route definite dall’utente. L’hub deve includere la subnet documentata AzureFirewallSubnet e il relativo intervallo di indirizzi deve soddisfare i requisiti di distribuzione della configurazione firewall selezionata. Mantieni le subnet dei carichi di lavoro separate da quella del firewall. Per alcune configurazioni di gestione potrebbe essere necessaria una subnet di gestione dedicata. Prima di approvare un piano di indirizzamento, verifica i requisiti aggiornati di dimensionamento e SKU nella pagina di distribuzione.

La scelta dello SKU dipende dalle funzionalità richieste e dal profilo del traffico. Confronta le funzionalità disponibili, il comportamento di scalabilità, i requisiti di disponibilità e il modello operativo con quelli del progetto. Non presumere che tutte le funzionalità del firewall siano disponibili in ogni SKU o che sia possibile modificare una scelta senza conseguenze sulla distribuzione. Prima di scegliere uno SKU per la produzione, consulta il confronto aggiornato degli SKU di Microsoft. Firewall Manager può anche distribuire Azure Firewall in un hub Azure Virtual WAN come hub virtuale protetto. Questa architettura viene gestita tramite i flussi di lavoro di Virtual WAN e Manager, non trattando l’hub virtuale come una normale subnet VNet.

### Ambito dei criteri e controllo operativo

Usa un criterio padre per i controlli che devono essere applicati in modo uniforme, come le destinazioni in uscita approvate o le impostazioni di threat intelligence. Associa un criterio figlio quando una regione necessita di regole aggiuntive specifiche per i carichi di lavoro. Documenta il responsabile di ogni gruppo di raccolte di regole, la relativa priorità e il ticket o servizio che ne giustifica l’esistenza. Un criterio centrale riduce le differenze di configurazione, ma non sostituisce la revisione delle route, la diagnostica o il controllo delle modifiche.

I log e le metriche del firewall sono importanti evidenze operative. Quando le indagini e gli avvisi lo richiedono, invia i dati di diagnostica a una destinazione supportata, come Log Analytics. Verifica che le categorie di diagnostica e la destinazione siano abilitate. Il solo completamento della distribuzione non dimostra che il percorso di routing attraversi il firewall né che il team operativo possa vedere un flusso negato.

### Confrontare le scelte comuni

| Requisito | Controllo appropriato | Motivo |
| --- | --- | --- |
| Consentire a un carico di lavoro spoke di raggiungere una porta di un servizio privato | Regola di rete | La destinazione è un indirizzo e una porta di trasporto |
| Consentire il traffico in uscita verso servizi Web specifici | Regola applicativa | Il criterio può specificare i nomi delle applicazioni di destinazione |
| Pubblicare un servizio tramite la traduzione degli indirizzi in ingresso | Regola NAT | L’indirizzo o la porta di destinazione vengono tradotti |
| Applicare una baseline a diversi firewall gestiti | Firewall Policy con Manager | La gestione centralizzata dei criteri favorisce un’amministrazione uniforme |
| Ispezionare il traffico in un hub Virtual WAN | Distribuzione di un hub virtuale protetto | Il firewall è integrato nell’architettura dell’hub Virtual WAN |

## Funzionamento pratico

Un ticket di modifica richiede che la spoke dei sinistri raggiunga l’API di un fornitore tramite HTTPS e che resti in vigore una baseline centrale. Per prima cosa, il team di rete verifica che la route della spoke invii il traffico Internet predefinito al firewall dell’hub. Quindi crea o seleziona un criterio, aggiunge una regola applicativa con ambito circoscritto, associa il criterio e verifica il percorso effettivo.

L’esempio seguente con Azure CLI illustra la creazione di un criterio e di un gruppo di raccolte di regole. I nomi delle risorse e i parametri dei comandi devono essere verificati rispetto alla versione del modulo Azure CLI installato nell’ambiente in cui viene eseguita la modifica. L’esempio usa una regola applicativa per una destinazione HTTPS specifica, anziché consentire qualsiasi traffico TCP in uscita.

```bash
az network firewall policy create \
  --resource-group rg-network \
  --name claims-policy \
  --location eastus

az network firewall policy rule-collection-group create \
  --resource-group rg-network \
  --policy-name claims-policy \
  --name claims-egress \
  --priority 300
```

Nel portale o in un modello di distribuzione corrispondente alla versione utilizzata, aggiungi al gruppo una raccolta di regole applicative con azione di autorizzazione, un indirizzo di origine corrispondente alla subnet dei sinistri, protocollo HTTPS sulla porta 443 e il nome di dominio completo dell’API del fornitore. Associa il criterio risultante al firewall. L’esempio non inventa intenzionalmente il nome host del fornitore. Il responsabile del ticket deve fornire l’endpoint esatto e il team applicativo deve confermare se vengono usati reindirizzamenti o endpoint secondari.

Esegui le verifiche in questa sequenza:

1. Esamina la tabella di routing effettiva sull’interfaccia di un carico di lavoro dei sinistri. Verifica che la route predefinita o il prefisso più specifico richiesto punti all’indirizzo IP privato del firewall.
2. Conferma che il criterio firewall sia associato al firewall previsto e che la regola si trovi nel gruppo di raccolte atteso.
3. Verifica che la subnet di origine corrisponda all’indirizzo effettivo del carico di lavoro e che il nome host di destinazione corrisponda alla richiesta dell’applicazione.
4. Esamina la diagnostica del firewall relativa all’intervallo di test. Un rifiuto registrato può indicare una mancata corrispondenza nei criteri; l’assenza di log può indicare che la route aggira il firewall o che la diagnostica non è configurata.
5. Verifica separatamente la risoluzione dell’applicazione e TLS. Un flusso consentito dal firewall non dimostra che DNS, certificati o servizio remoto funzionino correttamente.

Per un hub Virtual WAN protetto, il flusso di lavoro è diverso. Crea o seleziona l’hub virtuale, abilita la funzionalità di hub protetto tramite Firewall Manager, scegli le impostazioni di distribuzione del firewall, associa un criterio, quindi configura l’intento di routing o il routing dell’hub in modo che le classi di traffico previste attraversino l’ispezione. Verifica quale traffico viene instradato attraverso l’hub protetto e quale rimane locale. In questo modo si evita di presumere erroneamente che la sola associazione di un criterio modifichi ogni route.

### Revisione delle evidenze del firewall

Una route verso il firewall è solo una parte delle prove. Controllare la route effettiva dalla NIC del workload alla destinazione esatta e confermare che il next hop punti al firewall previsto. Poi verificare che il firewall sia associato alla policy prevista e che il rule collection group e le priorità siano attivi. Una regola corretta in una policy bozza non ha effetto se la policy non è associata al firewall che riceve il traffico. Confermare l'indirizzo sorgente e l'FQDN di destinazione della richiesta applicativa, inclusi eventuali redirect documentati o hostname secondari.

Usare una breve finestra di test controllata e confrontare l'ora della richiesta del workload con la diagnostica firewall. Se appare un deny, registrare regola e flusso esatti prima di chiedere una modifica circoscritta. Se non appare alcun evento, verificare che la diagnostica copra le categorie pertinenti e che la route abbia attraversato il firewall. Dopo ogni modifica approvata, ritestare lo stesso hostname ed esaminare sia l'evento di rete sia la risposta applicativa. Un evento firewall consentito non dimostra che DNS, TLS o il servizio del fornitore siano riusciti.
:::predict La subnet sinistri ha una route verso il firewall dell'hub, ma la richiesta HTTPS a un'API del fornitore va in timeout e nel log firewall non appare alcun evento deny. Che cosa dovrebbe controllare il responsabile della modifica prima di ampliare la regola?
Confermare la route effettiva della sorgente, l'associazione della policy firewall, le impostazioni diagnostiche e l'hostname e protocollo esatti di destinazione della regola applicativa. L'assenza di un record deny può significare che il traffico ha aggirato il firewall o che la diagnostica non copre l'intervallo di test. Confrontare una richiesta con orario registrato con i log di firewall e applicazione prima di modificare la policy. Non sostituire un requisito di destinazione specifica con un accesso TCP outbound ampio.
:::

:::warning Errori comuni
- **Trattare la distribuzione di un firewall come inserimento automatico nel traffico.** Verifica le route effettive e la configurazione di routing dell’hub per ogni flusso previsto.
- **Usare una regola di rete per ogni destinazione Web.** Se il criterio riguarda servizi Web specifici e il protocollo è supportato, preferisci una regola applicativa.
- **Inserire risorse dei carichi di lavoro nella subnet del firewall.** Mantieni dedicata la subnet richiesta per il firewall e verifica il dimensionamento degli indirizzi rispetto alle indicazioni di distribuzione aggiornate.
- **Modificare un criterio figlio senza verificare l’ereditarietà.** Esamina la catena dei criteri padre e figlio e la priorità effettiva prima di modificare una regola.
- **Confondere Manager con il piano dati.** Firewall Manager organizza e gestisce le distribuzioni; Azure Firewall valuta il traffico.
- **Presumere che una connessione riuscita dimostri l’ispezione.** Verifica le route e i log. Un carico di lavoro potrebbe raggiungere una destinazione attraverso un percorso che aggira il firewall.
:::

:::exam-lens Argomenti d’esame
- Associare un requisito di traffico a una regola di rete, applicativa o NAT.
- Scegliere uno SKU firewall supportato in base alle funzionalità documentate e alle esigenze di distribuzione.
- Distinguere le responsabilità di Firewall Policy da quelle di Firewall Manager.
- Descrivere un percorso di routing hub e spoke che invia il traffico attraverso Azure Firewall.
- Riconoscere che gli hub Virtual WAN protetti richiedono la configurazione appropriata di distribuzione e routing.
:::

## Riepilogo

- Azure Firewall è un servizio gestito di sicurezza di rete con stato.
- Le route determinano se il traffico raggiunge il firewall per l’ispezione.
- Le regole di rete, applicative e NAT rispondono a diverse esigenze di confronto e traduzione.
- Firewall Policy archivia regole e impostazioni; Firewall Manager coordina la gestione.
- Un hub Virtual WAN protetto richiede il criterio firewall e la configurazione di routing corretti.
- Verifica separatamente le route effettive, l’ambito dei criteri, la diagnostica e il comportamento dell’applicazione.
