---
id: az700-l-connectivity-1b
exam: az-700
lang: it
title: Risoluzione dei problemi relativi a route e criteri VPN da sito a sito
summary: Isola i problemi di negoziazione del tunnel da sito a sito, criteri IPsec,
  routing, percorso di ritorno e progettazione di Azure Extended Network.
---

## Scenario

Un produttore ha un tunnel VPN di Azure stabile, ma gli utenti segnalano che una subnet non riesce a raggiungere una nuova applicazione nel datacenter. Una cattura di pacchetti mostra il traffico che entra nel tunnel senza ricevere risposta. Il team di rete sta inoltre pianificando la sostituzione di un firewall e deve mantenere il servizio durante la modifica. Sei responsabile dell’isolamento del guasto per livello, della verifica dei criteri IPsec e della definizione di un piano di failover misurabile.

## Cosa devi sapere

### Verifica il tunnel come sequenza di stati

Una connessione VPN presenta diverse condizioni indipendenti. Il gateway deve essere predisposto, l’endpoint peer deve essere raggiungibile, la negoziazione IKE deve completarsi, le associazioni di sicurezza IPsec devono essere installate e il traffico deve corrispondere ai selettori o alle route negoziati. Il solo stato del piano di controllo non dimostra che il percorso del workload sia integro. Registra lo stato e l’ora di ogni test, così da distinguere un errore temporaneo di negoziazione da un difetto persistente di routing.

Inizia dallo stato della connessione Azure e dagli eventi diagnostici. Verifica lo stato corrispondente di IKE e delle associazioni di sicurezza IPsec sul dispositivo del cliente. Se il lato Azure segnala una disconnessione, confronta gli indirizzi peer, le chiavi condivise, la versione IKE, le proposte e le date di rotazione della chiave precondivisa. Se segnala una connessione attiva, verifica le route e i contatori dei pacchetti prima di modificare la crittografia. Controlla che l’indirizzo pubblico del dispositivo del cliente non sia cambiato e che i firewall intermedi consentano il traffico IPsec richiesto.

Per i controlli del piano dati, esegui un test da una sorgente nota verso una destinazione nota e registra indirizzo sorgente, indirizzo destinazione, protocollo e ora. Esamina le route effettive della VM per confermare che il prefisso del datacenter selezioni il gateway della rete virtuale. Esamina la tabella di routing del dispositivo remoto per confermare che il prefisso Azure selezioni la VPN. Poi controlla NSG, Azure Firewall, regole del firewall del cliente e firewall dell’host di destinazione. Il traffico di ritorno deve seguire una route valida; il routing asimmetrico può interrompere l’ispezione con stato anche quando il percorso di andata è corretto.

### Confronta i parametri IPsec e IKE

Internet Key Exchange (IKE) negozia l’associazione sicura usata da IPsec. Entrambi i peer devono avere impostazioni compatibili per versione IKE, algoritmi di crittografia e integrità, gruppo Diffie-Hellman e valori di durata. I valori esatti supportati dipendono dallo SKU e dalla configurazione del gateway. Consulta la tabella aggiornata dei criteri supportati da Azure e le istruzioni del produttore del dispositivo cliente. Non copiare un criterio crittografico da un tunnel non correlato presumendo che sia supportato.

Un criterio IPsec/IKE personalizzato è utile quando un partner richiede un insieme definito di algoritmi o timer. Deve essere applicato in modo coerente alla connessione Azure e al dispositivo del cliente. Una mancata corrispondenza può impedire del tutto la negoziazione. Se non serve un criterio personalizzato, quello predefinito riduce la deriva della configurazione. Quando un criterio cambia, coordina entrambe le estremità e acquisisci una configurazione di rollback prima di applicarlo.

I selettori di traffico basati su criteri sono un’altra possibile fonte di confusione. I selettori definiscono gli intervalli di indirizzi locali e remoti protetti dal tunnel. Un gateway basato su route in genere determina la gestione del traffico dalle route, mentre una progettazione basata su criteri usa coppie di selettori esplicite. Se non funziona solo un sottoinsieme di prefissi, confronta i selettori e le route annunciate o configurate con il piano di indirizzamento effettivo. Se tutto il traffico si interrompe durante la negoziazione, verifica prima IKE e la raggiungibilità del peer.

### Risolvi i problemi di route e prefissi

Un prefisso obsoleto del gateway di rete locale può instradare in modo errato il traffico Azure. Confrontalo con la tabella di routing del cliente e l’elenco dei prefissi dei siti approvato formalmente. Verifica che non si sovrapponga agli intervalli della rete virtuale Azure, alle reti con peering e ad altri siti VPN. Nella VM Azure, esamina le route effettive invece della sola risorsa della tabella di routing della subnet. Una route più specifica o una route appresa tramite BGP può avere la precedenza su una route prevista più ampia.

Se usi BGP, esamina lo stato del peer, i prefissi annunciati e le route selezionate su entrambe le estremità. Il fatto che BGP sia stabilito non garantisce che vengano annunciate le reti corrette. Verifica se un dispositivo del cliente filtra i prefissi Azure o se una route viene ritirata durante il failover. Se non usi BGP, aggiorna il gateway di rete locale e le route del cliente tramite il processo di controllo delle modifiche. Convalida entrambe le direzioni dopo ogni modifica.

### Pianifica Azure Extended Network come estensione definita

Azure Extended Network è una competenza secondaria prevista negli obiettivi di studio, ma è una soluzione distinta con prerequisiti e modelli di distribuzione supportati. Non considerarla una funzionalità generica di ogni connessione VPN e non usarla per giustificare sovrapposizioni di spazi di indirizzamento non pianificate. Consulta la documentazione aggiornata di Azure Extended Network per conoscere gli scenari, i componenti e i limiti operativi supportati prima di proporla. Indica il requisito specifico a cui risponde, ad esempio l’estensione di una progettazione di rete esistente, quindi verifica se è supportata per la topologia e il piano delle modifiche dell’organizzazione.

Documenta i confini di responsabilità. Il gateway VPN Azure e l’endpoint VPN del cliente richiedono comunque monitoraggio indipendente. La progettazione descritta in Microsoft Learn consiste nell’estendere una subnet locale in Azure affinché alcune macchine virtuali possano mantenere i propri indirizzi privati originali durante la migrazione. Utilizza una coppia di appliance virtuali Windows Server, una in locale e una in Azure, collegate tramite un tunnel VXLAN bidirezionale. Ogni subnet estesa richiede la propria coppia di appliance. Microsoft documenta un limite massimo di 250 indirizzi IP e una velocità effettiva aggregata di circa 700 Mbps, con velocità effettiva reale variabile in base alla CPU dell’appliance. La stessa pagina Learn indica che l’estensione di Windows Admin Center non è attualmente disponibile nel feed delle estensioni della versione 2410. Verifica la disponibilità attuale dell’estensione prima di pianificare una distribuzione e considera la soluzione un ponte di migrazione con vincoli, non una progettazione di rete generica. Verifica il comportamento di route, risoluzione dei nomi e ripristino in caso di guasto nell’architettura selezionata. Crea un test per la manutenzione pianificata e per la perdita dell’endpoint remoto. Un’etichetta di progettazione non sostituisce un diagramma del percorso verificato.

## Come funziona nella pratica

Una subnet di magazzino `10.51.12.0/24` non riesce a raggiungere il servizio del datacenter `10.20.44.18`. Lo stato della VPN indica che la connessione è attiva. L’ingegnere acquisisce per prima cosa la route effettiva della VM verso `10.20.44.18`; questa punta al gateway della rete virtuale. L’amministratore remoto conferma che `10.51.0.0/16` non è presente nella tabella di routing del datacenter. La correzione consiste nell’annunciare o aggiungere il prefisso Azure sul dispositivo del cliente e poi verificare il percorso di ritorno. Non è necessario modificare i criteri IKE.

In un secondo problema intermittente, entrambi i peer mostrano ripetuti errori di negoziazione IKE dopo una modifica al firewall. Il record della modifica indica che l’endpoint pubblico remoto è stato aggiornato, ma il gateway di rete locale conserva ancora il vecchio indirizzo. Aggiorna l’endpoint tramite una modifica approvata, conferma la raggiungibilità e confronta i valori dei criteri IKE su entrambe le estremità. Acquisisci lo stato della connessione e i test del piano dati dopo il completamento della negoziazione.

Durante una finestra di manutenzione, puoi conservare un record pratico dei test come testo strutturato:

```text
Test: warehouse-to-inventory
Source: 10.51.12.25
Destination: 10.20.44.18:443
Azure effective route: Virtual network gateway
Customer route to 10.51.0.0/16: VPN interface
IKE/IPsec state: established
Application result: TCP handshake succeeds
Return path: symmetric through VPN
```

Questo record trasforma “la VPN è attiva” in un’affermazione verificabile. Se il servizio si interrompe in seguito, confronta la route effettiva, lo stato del peer e i contatori dei pacchetti con questa baseline. Evita di includere segreti o payload completi dei pacchetti nel ticket. Limita la cattura di pacchetti ai metadati richiesti e proteggila secondo le regole di gestione dei dati dell’organizzazione.

Per sostituire un firewall, configura il nuovo dispositivo in parallelo quando la progettazione lo consente, convalida il relativo endpoint pubblico e i criteri IPsec corrispondenti e coordina le modifiche al tunnel con la configurazione Azure. Se il nuovo dispositivo modifica l’IP pubblico o le proposte supportate, aggiorna il gateway di rete locale Azure o i criteri di connessione durante la finestra. Mantieni disponibile la configurazione precedente finché i test applicativi in ingresso e in uscita non sono superati. Conferma che gli avvisi di monitoraggio scattino quando il percorso primario viene disabilitato intenzionalmente durante un test controllato.

### Confronta i sintomi e i livelli probabili

| Sintomo | Prime evidenze da raccogliere | Area probabile |
| --- | --- | --- |
| Connessione disconnessa | Raggiungibilità del peer e log IKE | Endpoint, chiave o negoziazione IKE |
| Connessione attiva, nessuna subnet funziona | Route effettive ed entrambe le tabelle di routing | Prefisso o percorso di ritorno |
| Un prefisso non funziona | Selettori, annunci BGP, route specifiche | Filtro dei prefissi o configurazione obsoleta |
| Una porta applicativa non funziona | NSG, firewall e regole host | Criteri di sicurezza o listener del servizio |
| Il traffico si interrompe durante il failover | Stato di entrambi i tunnel e convergenza delle route | Configurazione della ridondanza o edge remoto |

## Errori comuni

- **Considerare lo stato di connessione attiva una prova della raggiungibilità dell’applicazione.** Verifica una sorgente, una destinazione, una porta e il percorso inverso reali.
- **Modificare le impostazioni di crittografia prima di controllare le route.** Determina prima se IKE è stabilito e se viene selezionata la route corretta.
- **Aggiornare solo il lato Azure.** Endpoint peer, parametri dei criteri e route devono corrispondere nei piani delle modifiche di entrambi gli amministratori.
- **Ignorare le route di ritorno.** I firewall con stato possono scartare il traffico asimmetrico anche se la richiesta raggiunge la rete remota.
- **Presumere che Azure Extended Network sia una soluzione universale per le sovrapposizioni.** Verifica lo scenario supportato esatto e i confini della progettazione nella documentazione Learn aggiornata.
- **Non testare i percorsi di standby.** Un diagramma ridondante non dimostra che failover, convergenza delle route e ripristino dell’applicazione funzionino.

## Focus sull’esame

- Procedi dalla negoziazione del tunnel alla selezione delle route, ai filtri di sicurezza e alla risposta dell’applicazione.
- Riconosci quando è plausibile una mancata corrispondenza dei criteri IPsec/IKE e quando le evidenze sulle route indicano un’altra causa.
- Distingui prefissi obsoleti, problemi dei selettori e guasti del percorso di ritorno.
- Considera Azure Extended Network una competenza secondaria con ambito specifico che richiede una verifica della documentazione aggiornata.
- Seleziona diagnostiche che distinguano lo stato della connessione del piano di controllo dall’integrità effettiva del piano dati.

## Riepilogo

- La risoluzione dei problemi S2S separa raggiungibilità del peer, negoziazione IKE/IPsec, routing, filtri e integrità dell’applicazione.
- Un tunnel connesso può comunque non funzionare a causa degli annunci di route o della mancanza di route di ritorno.
- I valori dei criteri IPsec/IKE personalizzati devono essere supportati e corrispondere alla configurazione del peer.
- Confronta le route effettive e le tabelle di routing remote prima di modificare le impostazioni crittografiche.
- Verifica prerequisiti e topologia di Azure Extended Network nella documentazione ufficiale aggiornata.
- Un test di failover pianificato deve dimostrare il funzionamento del percorso applicativo, non solo lo stato di un secondo tunnel.
