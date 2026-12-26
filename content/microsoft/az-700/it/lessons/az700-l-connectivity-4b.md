---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: it
title: 'Instradamento dell’hub virtuale e appliance virtuali di rete  '
summary: Controlla le tabelle di routing di Virtual WAN, la propagazione e i percorsi NVA di terze parti per un transito cloud prevedibile.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
Un’azienda di software collega le reti virtuali di sviluppo, produzione e servizi condivisi a un hub Virtual WAN. Un’appliance virtuale di rete (NVA) firewall di terze parti ispeziona il traffico tra livelli applicativi selezionati e un data center connesso tramite ExpressRoute. Dopo un aggiornamento delle route, una rete spoke raggiunge il data center ma non riceve traffico di ritorno. L’ingegnere di rete deve esaminare l’associazione delle route, la propagazione e il comportamento dell’hop successivo senza instradare ogni prefisso attraverso l’NVA.
:::

## Informazioni da conoscere

### Il router dell’hub fornisce il transito

Un hub virtuale contiene un router gestito da Microsoft che gestisce l’instradamento tra gateway e reti virtuali connessi. Può fornire transito tra reti virtuali e gateway connessi. La tabella di routing dell’hub rappresenta le destinazioni e gli hop successivi usati dalle risorse connesse all’hub. Non sostituisce la verifica delle route sulla NIC della rete spoke, sull’NVA, sul router locale e sulla subnet dell’applicazione.

L’instradamento dell’hub virtuale usa tabelle di routing ed etichette di route per determinare quali route sono associate a una connessione e a quali tabelle vengono propagate. L’associazione controlla la tabella di routing usata dal traffico in entrata attraverso una connessione. La propagazione controlla quali tabelle di routing apprendono i prefissi della connessione. Sono operazioni distinte. Una connessione può usare una tabella di routing mentre le sue route vengono propagate ad altre tabelle.

### L’associazione e la propagazione delle route definiscono i criteri

Inizia dai requisiti di traffico. Decidi quali reti virtuali, filiali e gateway devono comunicare direttamente, quali devono passare attraverso l’ispezione e quali devono essere isolati. Definisci quindi le tabelle di routing e le etichette per rappresentare questi gruppi. Evita una progettazione in cui tutte le connessioni condividono una tabella predefinita solo perché è l’impostazione iniziale più semplice.

Una route contiene un prefisso di destinazione e informazioni sull’hop successivo. Quando corrispondono più route, la route selezionata dipende dalla specificità del prefisso e dal comportamento di routing. Una route propagata che non è presente nella tabella prevista non può trasportare traffico. Anche una route che punta a un’NVA può non funzionare se l’NVA non dispone di una route di ritorno, se un criterio di sicurezza blocca il flusso o se l’appliance non è configurata per il modello di integrazione scelto.

Pianifica percorsi simmetrici quando è presente un’ispezione con stato. Se il flusso in avanti attraversa l’NVA ma la risposta la aggira, il firewall potrebbe eliminare la sessione. Per ogni flusso richiesto, traccia l’origine, la destinazione, l’hop successivo in avanti e quello di ritorno. Verifica che la route a entrambe le estremità sia coerente con i criteri di ispezione.

### Integra un’NVA per percorsi cloud selezionati

Virtual WAN supporta l’integrazione di NVA di terze parti in un hub virtuale per scenari di connettività e sicurezza. Il modello di distribuzione e i prodotti supportati determinano come l’appliance viene fornita, dimensionata e gestita. Segui le istruzioni di integrazione aggiornate del fornitore e la matrice di supporto Microsoft per il prodotto scelto. Non presumere che una macchina virtuale generica collocata in un hub abbia la stessa integrazione di routing gestita di un’offerta NVA supportata.

A seconda dell’architettura e della configurazione, il percorso NVA può essere usato per ispezionare il traffico tra filiale e rete virtuale, tra reti virtuali o altri flussi approvati. Definisci le classi di traffico prima di modificare la propagazione. Instrada attraverso l’appliance solo le destinazioni pertinenti. Mantieni raggiungibile il traffico di gestione e di integrità e configura percorsi di ritorno espliciti. Se l’NVA esegue il NAT di origine, documenta gli effetti su log, elenchi di indirizzi consentiti e risoluzione dei problemi.

### Diagnostica partendo dallo stato delle route

Quando una rete spoke non riesce a raggiungere una destinazione, verifica innanzitutto che la connessione della rete virtuale sia stata stabilita e sia associata alla tabella di routing prevista. Controlla se il prefisso di destinazione compare in quella tabella e se l’hop successivo selezionato corrisponde alla progettazione. Esamina quindi le route e i criteri dell’NVA, il gateway a valle o il router locale e la route di ritorno. Le route effettive sulla NIC di una macchina virtuale aiutano a determinare se le route della subnet, le route di sistema o le UDR modificano il percorso previsto.

Network Watcher e gli strumenti di risoluzione dei problemi di connessione possono aiutare a isolare i problemi del percorso Azure, ma non dimostrano che i criteri di un’appliance di terze parti consentano il flusso. Correlate le prove sulle route con i log delle sessioni dell’appliance e con le acquisizioni di pacchetti, se autorizzate. Registra gli orari e i dettagli della tupla a cinque elementi affinché i team Azure e del fornitore possano correlare le prove.

| Concetto di configurazione | Effetto | Domanda diagnostica |
| --- | --- | --- |
| Associazione della tabella di routing | Seleziona la tabella usata da una connessione | Quali route usa questa origine? |
| Propagazione delle route | Annuncia le route di una connessione nelle tabelle | Quali tabelle hanno appreso il prefisso di destinazione? |
| Etichetta di route | Raggruppa il comportamento di propagazione delle connessioni | La connessione prevista appartiene a questo gruppo di propagazione? |
| Hop successivo NVA | Invia il traffico selezionato attraverso un’appliance | L’appliance dispone di route di andata e di ritorno? |
| Criterio di sicurezza | Consente o nega i flussi sull’appliance | I log mostrano la regola e la sessione previste? |

## Come funziona nella pratica

L’ingegnere sceglie una macchina virtuale di origine specifica nella rete virtuale di sviluppo e un indirizzo di servizio nel data center. Esamina la tabella di routing associata alla connessione della rete virtuale e verifica che sia presente il prefisso del data center. Per questa classe di traffico, la route selezionata dovrebbe puntare all’NVA. Poi esamina la tabella di routing dell’NVA e conferma la presenza di una route verso il percorso connesso tramite ExpressRoute.

Per la direzione di ritorno, l’ingegnere verifica che il router del data center disponga di una route verso il prefisso di sviluppo attraverso il percorso previsto nell’hub. Controlla che la risposta attraversi lo stesso percorso di ispezione con stato. In caso contrario, corregge la propagazione o i criteri di routing usando la topologia approvata. Convalida il risultato con una connessione TCP controllata e correla il flusso con il log delle sessioni dell’NVA.

Il record di risoluzione dei problemi dovrebbe riportare i percorsi specifici:

```text
Flusso: 10.30.4.12:effimera -> 10.90.8.25:443
Associazione spoke: rt-app-inspection
Route di destinazione: 10.90.0.0/16 tramite hub NVA
Route di uscita NVA: 10.90.0.0/16 tramite percorso ExpressRoute
Route di ritorno: 10.30.0.0/16 attraverso lo stesso percorso di ispezione dell’hub
Evidenze: route effettiva VM, tabella route hub, log sessione NVA
```

I valori sono esempi. Usa indirizzi approvati ed evita di inserire in un ticket contenuti sensibili dei pacchetti. Dopo una modifica, verifica entrambe le direzioni e un secondo flusso applicativo. Verifica che i prefissi non correlati continuino a usare i percorsi previsti. Salva le tabelle di routing prima e dopo la modifica, così da poter ripristinare l’associazione o le impostazioni di propagazione precedenti.

### Elenca le tabelle di routing con Azure CLI

Usa il comando delle tabelle di routing dell’hub per esaminare le tabelle dei criteri disponibili. Questa è una query di sola lettura.

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

Esamina quindi la tabella pertinente e confronta i prefissi e gli hop successivi con il flusso di traffico previsto. La query CLI non convalida i criteri di sicurezza dell’NVA né l’instradamento di ritorno.

:::predict Il flusso `10.30.4.12:ephemeral -> 10.90.8.25:443` seleziona `rt-app-inspection` e un next hop di destinazione attraverso il NVA dell'hub, ma lo spoke non riceve risposta. Quali evidenze del percorso dovrebbe confrontare l'operatore?

Controllare la route di uscita del NVA verso `10.90.0.0/16`, le evidenze di sessione dell'appliance e la route di ritorno per `10.30.0.0/16` attraverso lo stesso percorso d'ispezione stateful. Confrontare la route table dell'hub e la route effettiva della VM con il flusso previsto prima di modificare propagazione o associazione. La sola route in avanti non dimostra che il pacchetto di ritorno abbia usato un percorso compatibile.
:::

:::warning Errori comuni
- Confondere associazione e propagazione. La prima seleziona la tabella di una connessione; la seconda controlla dove vengono apprese le sue route.
- Inviare ogni prefisso attraverso un’NVA senza verificare capacità o route di ritorno. Limita l’ispezione al traffico richiesto.
- Presumere che la visibilità delle route Azure dimostri che un pacchetto abbia attraversato l’appliance. Verifica i criteri dell’NVA e le prove delle sessioni.
- Ignorare l’instradamento asimmetrico attraverso un firewall con stato. Traccia entrambe le direzioni.
- Distribuire un modello di appliance generico non supportato e aspettarsi l’integrazione gestita nell’hub. Verifica il prodotto supportato e il metodo di distribuzione.
- Eseguire il debug solo dalla macchina virtuale di origine. Esamina anche l’hub, l’NVA e la route di ritorno sul lato della destinazione.
:::

:::exam-lens Argomenti d’esame
- Spiegare l’instradamento dell’hub virtuale usando tabelle, associazioni, propagazione ed etichette.
- Individuare la tabella di routing e l’hop successivo che devono gestire un flusso.
- Integrare un’NVA di terze parti supportata per la connettività cloud.
- Diagnosticare route mancanti e percorsi di ritorno asimmetrici.
- Mantenere l’ispezione selettiva e verificare l’effetto sulle route non correlate.
:::

## Riepilogo

- Il router dell’hub fornisce transito tra gateway e reti virtuali connessi.
- Associazione e propagazione controllano aspetti diversi del comportamento delle route.
- L’integrazione NVA dipende dal modello di distribuzione supportato.
- L’ispezione con stato richiede l’analisi dei percorsi di andata e di ritorno.
- Usa insieme tabelle di routing, route effettive e log dell’appliance.
- Convalida le modifiche mirate in entrambe le direzioni e conserva le prove per il rollback.
