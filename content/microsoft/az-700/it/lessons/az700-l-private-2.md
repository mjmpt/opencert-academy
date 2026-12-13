---
id: az700-l-private-2
exam: az-700
lang: it
title: Controllare l’accesso ai servizi Azure con endpoint di servizio e criteri degli
  endpoint
summary: Usa gli endpoint di servizio della subnet per identificare il traffico attendibile
  della rete virtuale, quindi limita l’accesso supportato ad Azure Storage con i criteri
  degli endpoint di servizio.
---

## Scenario

Un team di analisi regionale esegue processi batch in una subnet e scrive report in Azure Storage. I processi devono anche leggere un account condiviso contenente la configurazione. Una revisione della sicurezza rileva che la subnet può raggiungere altri account Storage nella stessa area, creando un percorso evitabile per l’esfiltrazione dei dati. La modifica di rete deve limitare la subnet agli account approvati senza cambiare le applicazioni per usare gli indirizzi degli endpoint privati.

## Nozioni fondamentali

### Gli endpoint di servizio identificano una subnet per un servizio Azure

Un endpoint di servizio viene abilitato per un servizio in una subnet di una rete virtuale. Estende l’identità della subnet a quel servizio Azure supportato tramite la rete backbone di Azure. Quando un carico di lavoro si connette all’endpoint pubblico del servizio, Azure può associare il traffico alla rete virtuale e alla subnet di origine. La risorsa del servizio può quindi usare il proprio firewall di rete per consentire quella subnet e negare le altre origini di rete.

Questo modifica l’identità di rete usata dal firewall del servizio. Non inserisce nella rete virtuale un indirizzo IP privato per l’account Storage. L’applicazione continua a usare il normale nome host del servizio e l’indirizzo dell’endpoint pubblico. Dopo aver lasciato la rete virtuale, il traffico rimane sulla rete Microsoft, ma la progettazione degli endpoint di servizio non va descritta come un endpoint privato o come un meccanismo di traduzione degli indirizzi.

Gli endpoint di servizio si configurano per subnet e servizio. Abilitare un endpoint per Microsoft.Storage non concede automaticamente l’accesso a tutti gli account di archiviazione. Rende disponibile l’identità della subnet per le regole di accesso di rete supportate. Il firewall dell’account di archiviazione deve comunque includere una regola che consenta la rete virtuale o la subnet prevista. Una subnet può avere più endpoint di servizio per diversi servizi Azure.

I criteri degli endpoint di servizio aggiungono un secondo controllo, più circoscritto, per Azure Storage. Un criterio associato alla subnet può specificare gli ID risorsa Storage consentiti. Senza questo filtro, un endpoint di servizio e una regola del firewall Storage limitata a una rete virtuale possono comunque consentire l’accesso ad account Storage che non fanno parte dell’elenco approvato, a seconda delle regole di rete configurate sull’account. Il criterio limita il traffico in uscita dalla subnet alle risorse Storage configurate. Consideralo un confine per il traffico in uscita e mantieni il firewall dell’account Storage coerente con la stessa progettazione di rete approvata.

### Distingui i controlli in base al punto in cui si applicano

La subnet ospita la configurazione dell’endpoint e il criterio dell’endpoint di servizio. L’account Storage di destinazione dispone della propria configurazione di accesso alla rete. Questi controlli rispondono a domande diverse. Il criterio della subnet stabilisce quali risorse Storage supportate può raggiungere il traffico proveniente da quella subnet. Il firewall di destinazione stabilisce quali reti possono raggiungere l’account. Entrambi i lati devono consentire il flusso previsto.

I criteri degli endpoint sono specifici per servizio. La funzionalità documentata riguarda Azure Storage. Non presumere che lo stesso oggetto criterio filtri Key Vault, SQL Database o il traffico Internet generico. Per le destinazioni che richiedono indirizzi privati o un comportamento DNS privato, valuta separatamente Private Link e gli endpoint privati. Per il traffico generale della subnet, usa gruppi di sicurezza di rete, routing e altri controlli appropriati sul traffico in uscita.

| Controllo | Applicato in | Decisione principale | Indirizzamento visto dall’applicazione |
| --- | --- | --- | --- |
| Endpoint di servizio | Subnet e firewall del servizio di destinazione | Questa subnet è un’origine di rete consentita? | Endpoint pubblico e nome host del servizio |
| Criterio dell’endpoint di servizio | Subnet | Quali risorse Storage supportate può raggiungere questa subnet? | Endpoint pubblico e nome host del servizio |
| Endpoint privato | Subnet della rete virtuale e risorsa Private Link | I client possono raggiungere il servizio tramite il suo endpoint privato? | IP privato tramite la configurazione DNS dell’endpoint |
| Gruppo di sicurezza di rete | Subnet o interfaccia di rete | Quali flussi di IP, protocollo e porta sono consentiti? | Non fornisce un elenco di risorse consentite specifico per servizio |

Un criterio degli endpoint è utile quando una subnet deve connettersi tramite endpoint di servizio, ma non deve avere un accesso ampio agli account Storage. Un endpoint privato è una scelta diversa quando la progettazione richiede un percorso con IP privato verso una specifica risorsa del servizio. Non basare la scelta solo sulla parola "privato" presente in un requisito. Stabilisci se il requisito riguarda l’identità della subnet, le risorse di destinazione consentite o l’indirizzamento privato.

### Definizioni dei criteri e ambito delle risorse

Un criterio dell’endpoint di servizio contiene definizioni che identificano un servizio e le risorse del servizio consentite dal criterio. Per Storage, le voci delle risorse usano gli ID risorsa di Azure. Sono più precise di un tag di servizio NSG, come un tag Storage regionale. Un tag di servizio può raggruppare un insieme ampio di indirizzi del servizio, ma non identifica un singolo account. Una definizione del criterio può indicare gli account approvati.

Il criterio non sostituisce l’identità e l’autorizzazione dei dati. Un percorso di rete consentito non concede a un’identità gestita o a un utente l’accesso ai BLOB. Allo stesso modo, le autorizzazioni RBAC corrette non rendono funzionante un percorso di rete bloccato. La raggiungibilità di rete e l’autorizzazione del piano dati restano verifiche separate. Pianificale entrambe durante la diagnosi di un’applicazione che riceve un errore di autorizzazione o connettività.

## Come funziona nella pratica

Supponiamo che la subnet `analytics` in `vnet-data-east` disponga di due account Storage approvati: `streporting` e `stconfig`. La modifica riguarda solo questa subnet. Per prima cosa, registra le impostazioni correnti di endpoint e criteri della subnet, conferma che entrambi gli account Storage appartengano all’ambiente previsto e individua le destinazioni usate dalle applicazioni. Le modifiche all’accesso di rete possono interrompere i carichi di lavoro, quindi pianifica una finestra di modifica e conserva la configurazione precedente per il ripristino.

Abilita l’endpoint di servizio Microsoft.Storage nella subnet. Nel portale di Azure, apri la rete virtuale, scegli Subnet, apri `analytics` e seleziona Microsoft.Storage in Endpoint di servizio. Salva la subnet. Crea poi un criterio dell’endpoint di servizio con una definizione per gli ID risorsa Storage approvati. Associa il criterio a `analytics`. La sequenza esatta nel portale può variare con l’evolversi dell’interfaccia, quindi verifica la configurazione risultante della subnet invece di affidarti solo alla notifica di salvataggio riuscito.

Una sequenza illustrativa di Azure CLI è:

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

Il criterio e le relative definizioni devono esistere prima dell’associazione. Una definizione usa un ID risorsa, non il nome visualizzato dell’account. Un esempio di ID risorsa è:

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

L’identificatore riportato sopra è illustrativo. Sostituiscilo con i valori effettivi di sottoscrizione, gruppo di risorse e account della distribuzione. Verifica che il servizio della definizione del criterio sia Microsoft.Storage e che ogni ID risorsa faccia riferimento a un account approvato. Non copiare un identificatore di esempio nell’ambiente di produzione.

Configura poi le regole di accesso alla rete di ciascun account Storage affinché accettino la rete virtuale o la subnet, secondo quanto richiesto dalla progettazione. Il solo criterio dell’endpoint non costituisce la regola del firewall di destinazione. Verifica che l’identità gestita del carico di lavoro, o un’altra identità approvata, disponga delle autorizzazioni necessarie per i dati. Prova a leggere da `stconfig` e a scrivere in `streporting`, quindi invia una richiesta controllata a un account non approvato e verifica che il criterio di rete la blocchi.

La verifica deve osservare sia il percorso consentito previsto sia quello negato. Controlla l’endpoint e l’associazione del criterio della subnet, la configurazione di rete di Storage e i log dell’applicazione. Se una richiesta a un account valido non riesce, analizza separatamente la risoluzione DNS, la selezione del percorso, le regole del firewall Storage, l’associazione del criterio e l’autorizzazione dell’identità. Durante la diagnosi, evita regole temporanee di autorizzazione troppo ampie. Se una regola del genere è richiesta da una procedura di modifica approvata, rimuovila prima di chiudere la modifica.

### Sequenza decisionale di esempio

1. Il requisito stabilisce che una subnet deve accedere a un account Storage tramite il percorso dell’endpoint di servizio. Abilita Microsoft.Storage in quella subnet.
2. Il requisito indica un elenco di account approvati. Aggiungi i relativi ID risorsa alla definizione del criterio dell’endpoint.
3. L’account Storage deve accettare la subnet. Configura di conseguenza la regola di rete dell’account.
4. Il carico di lavoro necessita comunque dei diritti per il piano dati. Assegna e verifica il relativo ruolo dati Storage o un’altra autorizzazione approvata.
5. Prova un account consentito e uno non incluso nell’elenco dalla stessa subnet.

Questa sequenza mantiene espliciti i controlli. Una connessione riuscita a un account approvato non dimostra che la destinazione non approvata sia bloccata. Una richiesta bloccata, da sola, non dimostra che l’account previsto sia autorizzato correttamente.

## Errori comuni

- **Trattare un endpoint di servizio come un endpoint privato.** L’applicazione continua a connettersi al nome host del servizio e all’endpoint pubblico. Scegli Private Link quando è richiesto l’indirizzamento tramite endpoint privato.
- **Presumere che l’endpoint da solo limiti l’account.** Configura il firewall del servizio di destinazione. L’endpoint fornisce l’identità della subnet per questo controllo.
- **Usare un tag di servizio regionale come elenco degli account consentiti.** Un tag regionale può rappresentare molti indirizzi del servizio. Per consentire solo determinate risorse Storage, usa le definizioni delle risorse supportate dal criterio dell’endpoint.
- **Associare un criterio alla subnet sbagliata.** Il criterio filtra il traffico proveniente dalla subnet associata. Dopo la distribuzione, verifica la rete virtuale e la subnet esatte.
- **Presumere che l’autorizzazione di rete conceda l’accesso ai dati.** I controlli di rete e l’autorizzazione Storage sono separati. Verifica entrambi i livelli.
- **Applicare per analogia la funzionalità del criterio Storage a un altro servizio.** Prima di basare la progettazione su questa funzionalità, verifica che il servizio sia supportato dai criteri degli endpoint.

## Punti chiave per l’esame

- Riconoscere che un endpoint di servizio associa l’identità di una subnet al traffico diretto verso servizi Azure supportati.
- Distinguere l’endpoint di servizio da un endpoint privato in base all’indirizzamento e al modello di connessione.
- Scegliere un criterio dell’endpoint di servizio quando l’accesso in uscita ad Azure Storage deve essere limitato a risorse specifiche.
- Individuare l’associazione alla subnet e il firewall di destinazione come punti di configurazione distinti.
- Mantenere separati il filtraggio di rete e l’autorizzazione dei dati basata sull’identità.

## Riepilogo

- Un endpoint di servizio estende l’identità della subnet a un servizio Azure supportato tramite la rete backbone di Azure.
- Con un endpoint di servizio si continuano a usare il nome host del servizio e l’endpoint pubblico.
- Un criterio dell’endpoint di servizio può limitare il traffico in uscita dalla subnet a risorse Azure Storage specificate.
- Configura sia il lato della subnet sia le regole di rete dell’account Storage.
- Verifica sia una destinazione consentita sia una destinazione non inclusa nell’elenco.
- L’accesso alla rete non sostituisce l’autorizzazione ai dati Storage.
