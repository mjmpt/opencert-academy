---
id: clf-l-3.2
exam: clf-c02
lang: it
title: "Infrastruttura globale di AWS: Regioni, Availability Zone e edge location"
summary: "Come è organizzata AWS nel mondo, come scegliere una Regione, come le Availability Zone garantiscono l'alta disponibilità e quando hanno senso le edge location, le Local Zone, Wavelength o Outposts."
---

## Scenario

Una banca online tedesca sta pianificando un nuovo portale clienti su AWS. Il team legale afferma che i dati dei clienti devono restare nell'Unione Europea. Il consiglio di amministrazione vuole che il portale continui a funzionare in caso di incendio in un data center o di guasto elettrico. Il team marketing segnala che i clienti in Brasile, dove la banca ha una piccola attività, attendono diversi secondi per il caricamento di immagini ed estratti conto. L'architetto deve preparare tre decisioni per la revisione di progetto: quale Regione scegliere, quante Availability Zone usare e come accelerare i contenuti per gli utenti lontani senza spostare i dati fuori dall'UE.

## Cosa è necessario sapere

### Regioni

Una **Regione** è una località fisica nel mondo in cui AWS dispone di un insieme di data center, per esempio Europa (Francoforte), codice `eu-central-1`. Ogni Regione è progettata per essere isolata dalle altre, il che limita l'effetto di un guasto. I dati salvati in una Regione restano lì, a meno che non si scelga di copiarli o spostarli. La maggior parte dei servizi è regionale: un'istanza EC2, un database RDS o una VPC risiede in una sola Regione.

### Come scegliere una Regione

Le indicazioni di AWS elencano quattro fattori principali. Valutarli in questo ordine:

1. **Conformità e residenza dei dati.** Leggi, autorità di vigilanza o contratti possono richiedere che i dati restino in un paese o in un'area. Questo filtro va applicato per primo, perché elimina delle opzioni.
2. **Latenza.** Scegliere una Regione vicina alla maggior parte degli utenti.
3. **Disponibilità di servizi e funzionalità.** I nuovi servizi e le nuove funzionalità non arrivano in tutte le Regioni nello stesso momento. Verificare che ciò che serve sia disponibile.
4. **Prezzi.** Lo stesso servizio può costare cifre diverse in Regioni diverse.

### Availability Zone

Una **Availability Zone (AZ)** è uno o più data center distinti con alimentazione, rete e connettività ridondanti all'interno di una Regione. Ogni Regione ha diverse AZ. Sono separate fisicamente, spesso da molti chilometri, quindi un incendio, un'alluvione o un guasto elettrico in una non influisce sulle altre. Le AZ di una Regione sono collegate con una rete a larga banda e bassa latenza, quindi un'applicazione può funzionare su più AZ come un unico sistema. Collocare copie di un'applicazione in **due o più AZ** è il modo standard per ottenere l'alta disponibilità.

I nomi delle AZ, come `eu-central-1a`, corrispondono a zone fisiche diverse in ciascun account. AWS pubblica anche gli **ID delle AZ**, come `euc1-az1`, che sono uguali per tutti.

### Edge location e Amazon CloudFront

Le **edge location** sono siti AWS in molte più città di quante siano le Regioni. **Amazon CloudFront**, la rete di distribuzione dei contenuti (CDN), memorizza nella cache immagini, video, file e pagine web nelle edge location, così gli utenti li ricevono da un sito vicino. Le richieste non presenti in cache tornano all'**origine**, come un bucket S3 o un load balancer nella Regione della banca. Anche Route 53 DNS e AWS Global Accelerator utilizzano la rete di edge.

### Infrastruttura più vicina agli utenti o in sede

| Opzione | Cos'è | Caso d'uso |
|---|---|---|
| **AWS Local Zones** | Servizi AWS di calcolo, archiviazione e altri, collocati in un'area metropolitana estesa vicina agli utenti | Latenza di poche millisecondi per media, giochi o applicazioni in tempo reale in quella città |
| **AWS Wavelength** | Infrastruttura AWS all'interno delle reti 5G dei provider di telecomunicazioni | Latenza ultra bassa per dispositivi mobili e connessi |
| **AWS Outposts** | Rack o server gestiti da AWS installati nel proprio data center | Carichi di lavoro che devono restare in sede ma usano API e servizi AWS |

### Pattern di alta disponibilità

| Pattern | Protegge da | Costo e impegno |
|---|---|---|
| **Singola AZ** | Nulla oltre al guasto di una sola istanza | Il più basso; adatto ai test |
| **Multi-AZ** | Guasto di un data center o di una zona | Moderato; è il valore predefinito per la produzione |
| **Multi-Regione** | Un evento che coinvolge un'intera Regione; serve anche utenti su altri continenti | Il più alto; richiede la progettazione di replica dei dati e failover |

## Come funziona nella pratica

L'architetto scrive il documento di decisione sull'infrastruttura.

```text
Documento di decisione: infrastruttura del portale clienti

Regione:           eu-central-1 (Francoforte)
  Motivo:          residenza dei dati nell'UE (obbligo legale), vicina alla maggior parte dei clienti,
                   tutti i servizi richiesti disponibili
Disponibilità:     Multi-AZ, tre AZ
  Livello web:     gruppo Auto Scaling su eu-central-1a, 1b, 1c
  Database:        Amazon RDS Multi-AZ, standby in una seconda AZ
Distribuzione:     Amazon CloudFront davanti al portale
  In cache:        immagini, script, PDF pubblici
  Non in cache:    dati dell'account (serviti da Francoforte, cifrati)
Non scelto:        Multi-Regione (costo; da rivalutare se il regolatore lo richiede)
```

### Verifica delle AZ della Regione

```text
aws ec2 describe-availability-zones --region eu-central-1 --query "AvailabilityZones[].[ZoneName,ZoneId]" --output table
```

La tabella elenca il nome e l'ID di ogni zona. L'architetto usa gli ID nel progetto, così gli altri team possono associare le stesse zone fisiche.

### Verifica del progetto rispetto alla domanda del consiglio

Se un data center in una AZ si guasta, il load balancer smette di inviare traffico alle istanze presenti, Auto Scaling avvia sostitute nelle AZ rimanenti e RDS passa al database di standby. I clienti possono notare una breve pausa durante il failover del database, poi il portale riprende a funzionare.

### Correzione della lentezza delle immagini in Brasile

CloudFront serve le immagini in cache da una edge location in Sud America. La prima richiesta in una città arriva a Francoforte; le richieste successive arrivano dall'edge. I dati dei clienti non vengono memorizzati in cache e restano nell'UE, quindi il requisito legale è rispettato mentre il problema di caricamento lento si risolve.

## Errori comuni

- **Scegliere una Regione per latenza prima della conformità.** Le regole sulla residenza dei dati vengono prima; eliminano delle opzioni.
- **Confondere le Availability Zone con le edge location.** Le AZ eseguono i carichi di lavoro all'interno di una Regione. Le edge location memorizzano i contenuti in cache ed eseguono servizi di edge.
- **Pensare che una sola AZ basti per la produzione.** Una singola AZ è un punto di guasto a livello di data center.
- **Dare per scontato che ogni servizio esista in ogni Regione.** Verificare la disponibilità prima di impegnarsi.
- **Scegliere Outposts per la bassa latenza in una città.** Outposts porta AWS nel proprio data center; le Local Zones portano AWS vicino a un'area metropolitana.

## Focus sull'esame

- Descrivere Regioni, Availability Zone e edge location e come sono collegate.
- Scegliere una Regione valutando conformità, latenza, disponibilità dei servizi e prezzo.
- Spiegare come più AZ garantiscono l'alta disponibilità e quando è giustificata la multi-Regione.
- Sapere che CloudFront usa le edge location per memorizzare i contenuti vicino agli utenti.
- Associare Local Zones, Wavelength e Outposts ai rispettivi casi d'uso.

## Riepilogo

- Una Regione è un'area geografica isolata con diverse Availability Zone.
- Le Availability Zone sono gruppi di data center separati, con alimentazione e rete propria, collegati da reti veloci.
- Scegliere una Regione valutando prima la conformità, poi latenza, disponibilità dei servizi e prezzo.
- Eseguire la produzione su almeno due AZ; usare la multi-Regione per eventi a livello di Regione o utenti globali.
- Le edge location di CloudFront memorizzano i contenuti vicino agli utenti; Local Zones, Wavelength e Outposts portano AWS più vicino a dove serve.
