---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: it
title: Applica e risolvi i problemi dei controlli di sicurezza di rete di Azure
summary: Usa NSG e ASG per filtrare il traffico dei carichi di lavoro, diagnosticare le decisioni con la verifica del flusso IP e scegliere le
  funzionalità di sicurezza di Bastion e VNet Manager in modo appropriato.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
Un'azienda software ha tre livelli applicativi distribuiti su diverse reti virtuali di Azure. Una nuova distribuzione colloca macchine virtuali Web e API in subnet diverse e il controllo di integrità dell'API non riesce dopo una modifica a un gruppo di sicurezza di rete. Il team di sicurezza vuole anche consentire agli amministratori di connettersi a macchine Linux e Windows senza lasciare aperte porte di gestione pubbliche. Devi individuare la regola che blocca il traffico, correggere la policy e descrivere quali controlli si applicano localmente e a livello centrale.
:::

## Cosa devi sapere

### I gruppi di sicurezza di rete filtrano i flussi

Un gruppo di sicurezza di rete (NSG) contiene regole di sicurezza in entrata e in uscita. Una regola corrisponde a proprietà del traffico come origine, destinazione, protocollo, intervallo di porte, direzione e azione di accesso. La priorità determina l'ordine di valutazione. Una priorità numerica più bassa viene valutata prima di una priorità numerica più alta. Quando una regola corrispondente determina l'azione, le regole successive non la sovrascrivono. Pertanto, una regola di autorizzazione circoscritta, collocata dopo una regola di negazione più ampia, potrebbe non essere mai raggiunta.

Azure fornisce regole predefinite in un NSG. Le regole personalizzate possono avere la precedenza su quelle predefinite se vengono valutate prima in base alla priorità. Esamina l'insieme effettivo delle regole anziché considerare soltanto le voci personalizzate nella risorsa. Gli NSG possono essere associati a una subnet e a un'interfaccia di rete. Quando si applicano entrambi i livelli, il traffico deve superare i controlli pertinenti in entrambi i punti. Un'autorizzazione a un livello non annulla una negazione a un altro livello.

Il comportamento con stato è importante quando si esamina un flusso. Se una connessione in entrata è consentita, il traffico di risposta per quella connessione viene gestito come parte del flusso stabilito. Non dedurre che ogni direzione inversa richieda una regola di ingresso ampia corrispondente. Per le nuove connessioni avviate nella direzione inversa, valuta separatamente le regole per quella direzione.

### I gruppi di sicurezza delle applicazioni associano le regole ai ruoli

Un gruppo di sicurezza delle applicazioni (ASG) consente di fare riferimento alle interfacce di rete delle macchine virtuali in base al ruolo applicativo nelle regole NSG. Invece di ripetere indirizzi IP privati soggetti a modifiche in più regole, inserisci le interfacce in gruppi come `asg-web` e `asg-api`, quindi usa tali gruppi come origini o destinazioni nelle regole supportate. Una regola può specificare che i carichi di lavoro Web possono raggiungere quelli API sulla porta applicativa, mantenendo negato il restante traffico in entrata.

Gli ASG non sono firewall autonomi. Sono riferimenti a gruppi usati dalle regole NSG. Semplificano le policy per i carichi di lavoro che cambiano o vengono ampliati, ma le interfacce di rete e le regole devono comunque essere configurate correttamente. Verifica che le interfacce siano associate agli ASG previsti e che la regola usi la direzione e la porta di destinazione corrette.

Per la distribuzione, crea l'NSG, aggiungi le regole di ingresso o uscita approvate, quindi associa l'NSG alla subnet o all'interfaccia di rete prevista. Aggiungi interfacce di rete a un ASG solo se appartengono alla stessa rete virtuale delle interfacce già incluse nel gruppo. Poi fai riferimento al gruppo in una regola NSG. Verifica sia l'associazione della regola sia l'appartenenza dell'interfaccia. Una regola scritta correttamente non ha effetto su una macchina virtuale che è fuori dal suo ambito o non appartiene all'ASG indicato.

### Diagnostica prima di modificare le regole

IP flow verify in Network Watcher valuta un flusso specifico, simile a una tupla a cinque elementi, rispetto alla configurazione effettiva di sicurezza di rete di una macchina virtuale. Devi fornire direzione, protocollo, indirizzi locale e remoto e porte. Il risultato indica se il traffico verificato è consentito o negato e identifica la regola responsabile. È una diagnostica puntuale per la macchina virtuale e il flusso specificati. Non dimostra lo stato dell'applicazione, la corretta risoluzione dei nomi o l'esistenza di un processo in ascolto.

Le regole di sicurezza effettive mostrano le regole applicate a un'interfaccia di rete dopo che Azure ha combinato le associazioni NSG pertinenti e le regole predefinite. Usale quando devi esaminare l'intero insieme di regole. La risoluzione dei problemi di connessione di Network Watcher può aiutare nella diagnostica più ampia della raggiungibilità. Per registrare il traffico nel tempo, usa i log di flusso delle reti virtuali. Puoi scegliere come destinazione una rete virtuale, una subnet o un'interfaccia di rete e selezionare un account di archiviazione per i record. Il provider di risorse Microsoft.Insights deve essere registrato per abilitare la registrazione. Un record di flusso fornisce informazioni sul traffico di rete e sulla valutazione, utili per individuare flussi imprevisti o negati. Interpreta insieme l'ora, gli indirizzi di origine e destinazione, le porte, il protocollo, la direzione e il contesto della decisione. Usa i record per analizzare le tendenze o confermare il traffico osservato, non per sostituire la verifica della decisione NSG corrente con IP flow verify.

Il percorso nel portale è Network Watcher, Logs, Flow logs, Create. Seleziona Virtual network come tipo di log, scegli la destinazione, seleziona l'account di archiviazione, configura la conservazione, se disponibile, verifica e crea. I log di flusso NSG saranno ritirati il September 30, 2027. Microsoft documenta la migrazione ai log di flusso delle reti virtuali, quindi i nuovi progetti dovrebbero usare la funzionalità corrente di registrazione dei flussi VNet quando soddisfa i requisiti di monitoraggio.

### Bastion modifica il percorso di accesso amministrativo

Azure Bastion fornisce l'accesso alle macchine virtuali tramite browser o client nativo usando i rispettivi indirizzi IP privati. L'amministratore si connette al servizio Bastion, che raggiunge la macchina virtuale di destinazione all'interno della rete virtuale. In questo modo non serve assegnare un IP pubblico a ogni macchina virtuale e si evitano esposizioni dirette di SSH o RDP a Internet. L'NSG e il routing della macchina virtuale devono comunque consentire il flusso di gestione previsto da Bastion alla macchina virtuale. Bastion non elimina la necessità di un'identità con privilegi minimi, di autorizzazioni adeguate o di una configurazione sicura del carico di lavoro.

Mantieni chiari i ruoli: Bastion è un servizio di connettività amministrativa, non un bilanciatore del carico applicativo generico e non un sostituto dell'NSG. Fornisce un percorso di accesso controllato per gli amministratori. Usa gli NSG per governare i flussi di rete e i controlli di identità per decidere chi può avviare una sessione Bastion.

### Le regole di amministrazione della sicurezza di VNet Manager forniscono una policy centrale

Azure Virtual Network Manager può applicare regole di amministrazione della sicurezza ai gruppi di rete selezionati. Queste regole vengono valutate prima delle regole NSG e supportano le azioni Allow, Always Allow e Deny. Deny interrompe il flusso prima della valutazione NSG. Always Allow consente il flusso e interrompe la valutazione NSG successiva. Allow passa il traffico alla valutazione NSG, dove un NSG può ancora negarlo. Il loro ruolo è applicare centralmente la policy agli ambiti di rete gestiti. Gli NSG restano utili per il filtraggio specifico dei carichi di lavoro. Se una regola centrale nega un flusso, un'autorizzazione NSG locale non può renderlo riuscito.

| Esigenza | Controllo principale | Cosa valuta o fornisce | Indizio diagnostico |
| --- | --- | --- | --- |
| Consentire una porta tra i livelli del carico di lavoro | NSG, facoltativamente con ASG | Proprietà del flusso e gruppi di ruoli applicativi | IP flow verify identifica una regola corrispondente |
| Evitare di mantenere elenchi di IP delle macchine virtuali nelle regole dei livelli | ASG indicati dalle regole NSG | Appartenenza delle interfacce di rete ai gruppi applicativi | Esamina l'appartenenza agli ASG e le regole effettive |
| Negazione centrale tra reti virtuali gestite | Regola di amministrazione della sicurezza di VNet Manager | Policy centrale prima della valutazione NSG | Esamina l'ambito e l'azione della regola di amministrazione |
| Proteggere l'accesso amministrativo a una macchina virtuale | Azure Bastion e controlli di rete della macchina virtuale | Percorso della sessione verso l'indirizzo privato della macchina virtuale | Verifica la configurazione di Bastion e le regole sul lato della macchina virtuale |
| Esaminare le regole applicate a un'interfaccia della macchina virtuale | Regole di sicurezza effettive | Regole combinate degli NSG applicabili | Confronta l'elenco effettivo con le associazioni previste |

## Come funziona nella pratica

Supponiamo che `vm-web-01` all'indirizzo `10.20.1.4` debba chiamare `vm-api-01` all'indirizzo `10.20.2.5` sulla porta TCP 8443. La policy NSG dovrebbe consentire questo flusso specifico e negare il traffico in entrata non correlato. Prima di modificare la configurazione, individua se l'NSG è associato alla subnet API, alla NIC API o a entrambe. Esamina le regole effettive per la NIC API e annota eventuali regole di amministrazione della sicurezza di VNet Manager applicate al relativo gruppo di rete.

Nel portale, apri Network Watcher, scegli IP flow verify, seleziona la macchina virtuale API e la relativa interfaccia di rete, quindi inserisci la direzione inbound, TCP, IP locale `10.20.2.5`, porta locale `8443`, IP remoto `10.20.1.4` e la porta di origine client usata per il test. Il risultato indica la regola che ha consentito o negato il flusso. Se segnala una regola di negazione, confrontane la priorità e l'ambito con il requisito approvato di comunicazione tra Web e API. Non aggiungere un'autorizzazione ampia da `VirtualNetwork` o `Internet` soltanto per far risultare positivo il controllo.

Una regola NSG può usare gli ASG per rappresentare la relazione tra i livelli. Per esempio, una regola di ingresso sul lato API può impostare `asg-web` come origine e `asg-api` come destinazione, con TCP e porta di destinazione 8443. Le interfacce devono appartenere a quei gruppi. Se la regola usa indirizzi espliciti, documenta come verranno gestite le modifiche agli indirizzi. Mantieni una regola di negazione separata per tutte le altre origini, secondo la policy dell'organizzazione.

Dopo la modifica approvata della regola, esegui di nuovo IP flow verify per la stessa tupla. Poi verifica il percorso reale dell'applicazione. Conferma che il DNS risolva il nome API nell'indirizzo previsto, che il processo API sia in ascolto sulla porta 8443 e che i firewall host e l'autorizzazione dell'applicazione consentano la richiesta. IP flow verify risponde soltanto alla valutazione di sicurezza di rete di Azure per i dati inseriti. Non dimostra che il servizio sia integro.

Per una sessione di gestione, distribuisci o usa Azure Bastion nel progetto della rete virtuale di destinazione. L'utente seleziona la macchina virtuale e si connette tramite Bastion usando l'indirizzo privato della macchina virtuale. Rimuovi gli IP pubblici non necessari e le regole di gestione dirette da Internet solo dopo aver verificato il percorso Bastion e i requisiti operativi di accesso. Se VNet Manager applica una regola di negazione permanente al flusso di gestione, esamina quella policy centrale prima di modificare l'NSG della macchina virtuale. Una modifica NSG locale non può sovrascrivere una negazione centrale valutata per prima.

### Un ordine disciplinato per la risoluzione dei problemi

1. Conferma gli indirizzi di origine e destinazione, il protocollo, le porte e la direzione del flusso dell'applicazione che non riesce.
2. Esegui IP flow verify sulla macchina virtuale di destinazione e annota il nome e l'azione della regola.
3. Esamina le regole di sicurezza effettive e le associazioni NSG sia della subnet sia della NIC.
4. Verifica se una regola di amministrazione della sicurezza di VNet Manager si applica prima delle regole NSG.
5. Modifica soltanto la regola in conflitto con il requisito di comunicazione approvato.
6. Verifica di nuovo il flusso esatto, poi convalida DNS, routing, firewall host, processo in ascolto e autorizzazione dell'applicazione.

Questo ordine mantiene la diagnosi legata alla connessione effettiva. Evita inoltre di aggiungere regole per traffico non correlato o di confondere una decisione di autorizzazione di rete con lo stato dell'applicazione.

:::predict IP flow verify indica che il flusso API è consentito dal relativo NSG, ma il pacchetto non raggiunge il servizio. Il VNet appartiene a un network group con regole di sicurezza gestite centralmente. Che cosa dovrebbe controllare l'ingegnere prima di modificare l'NSG?
Esaminare l'ambito e l'azione della regola di sicurezza amministrativa VNet Manager applicabile, quindi confrontare le regole di sicurezza effettive sull'interfaccia API con il flusso previsto. Un deny centrale viene valutato prima delle regole NSG, quindi un allow locale non può sovrascriverlo. Se la valutazione di sicurezza consente il flusso, continuare con route, firewall host, listener e applicazione. Conservare tuple e risultato esatti invece di aggiungere una regola NSG ampia.
:::

:::warning Errori comuni
- **Interpretare la priorità al contrario.** Le priorità NSG con valore numerico più basso vengono valutate per prime. Controlla l'ordine effettivo delle regole prima di inserirne una nuova.
- **Esaminare un solo NSG.** Le associazioni a subnet e NIC possono influire entrambe sul flusso. Esamina le regole effettive sull'interfaccia di destinazione.
- **Usare gli ASG come se fossero firewall autonomi.** Gli ASG forniscono soltanto riferimenti a gruppi applicativi per le regole. Crea o aggiorna le regole NSG che li utilizzano.
- **Supporre che IP flow verify testi l'applicazione.** Verifica la decisione di sicurezza di Azure per il flusso specificato. Verifica separatamente DNS, routing, firewall host e stato del servizio.
- **Aprire SSH o RDP a Internet per comodità.** Preferisci Bastion o un percorso di gestione privato approvato e mantieni soltanto i flussi necessari.
- **Tentare di sovrascrivere la policy centrale con un'autorizzazione NSG.** Le regole di amministrazione della sicurezza di VNet Manager vengono valutate prima degli NSG. Esamina il loro ambito e la loro azione.
- **Progettare nuova telemetria attorno ai log di flusso NSG in fase di ritiro.** Verifica la data di ritiro annunciata, September 30, 2027, e valuta i log di flusso VNet per i nuovi progetti.
:::

:::exam-lens Focus sull'esame
- Determina quale regola NSG corrisponde a un flusso in base a direzione, indirizzi, protocollo, porta e priorità.
- Usa gli ASG per esprimere le relazioni tra carichi di lavoro senza codificare in modo rigido ogni indirizzo di macchina virtuale.
- Interpreta IP flow verify e le regole di sicurezza effettive senza considerarli test dello stato dell'applicazione.
- Scegli Bastion per fornire accesso amministrativo senza esporre direttamente a Internet la gestione delle macchine virtuali pubbliche.
- Riconosci che le regole di amministrazione della sicurezza di VNet Manager vengono valutate prima delle regole NSG.
- Tieni conto del ritiro dei log di flusso NSG nella scelta delle funzionalità di monitoraggio.
:::

## Riepilogo

- Gli NSG filtrano i flussi di rete in entrata e in uscita usando regole con priorità.
- Gli ASG consentono alle regole NSG di riferirsi alle interfacce di rete in base al ruolo applicativo.
- IP flow verify identifica la regola di autorizzazione o negazione corrispondente per un flusso verificato.
- Le regole effettive mostrano la policy NSG applicata a un'interfaccia di rete.
- Bastion fornisce connettività amministrativa agli indirizzi privati delle macchine virtuali.
- Le regole di amministrazione della sicurezza di VNet Manager si applicano centralmente prima degli NSG.
- I log di flusso NSG hanno una data di ritiro documentata: September 30, 2027.
