---
id: clf-l-1.1
exam: clf-c02
lang: it
title: "Perché le aziende passano ad AWS: i sei vantaggi del cloud computing"
summary: "Spesa variabile, economie di scala, nessuna previsione di capacità, rapidità, nessuna manutenzione del data center e portata globale, più alta disponibilità, elasticità e agilità, ognuno collegato a una decisione reale."
---

## Scenario

Un rivenditore regionale gestisce il suo negozio online su sei server in un rack in affitto. Ogni novembre il negozio rallenta durante la vendita delle festività, e l'anno scorso per due volte la pagina del checkout è andata in timeout per un'ora. Ogni febbraio gli stessi server lavorano al 10 percento del carico. Il contratto di affitto del rack e un rinnovo dell'hardware scadono entro l'anno prossimo, e il preventivo del fornitore per i nuovi server è sulla scrivania del direttore finanziario. Lei apre un ticket per il responsabile IT: "Prima di firmare questo preventivo, mi spieghi in parole semplici che cosa cambia se il negozio passa ad AWS, e quali di questi cambiamenti possiamo misurare."

Il responsabile IT deve rispondere con i vantaggi che AWS stesso descrive, collegare ciascuno a una voce del budget o a un incidente passato, ed evitare di promettere cose che il cloud non fa da solo.

## Cosa è necessario sapere

### I sei vantaggi in una tabella

AWS descrive sei vantaggi del cloud computing nel suo whitepaper di panoramica. L'esame si aspetta che lei sappia collegare ciascuno di essi a una situazione aziendale, quindi li studi come decisioni e non come slogan.

| Vantaggio | Che cosa significa in pratica | Esempio del rivenditore |
|---|---|---|
| **Sostituire le spese fisse con spese variabili** | Nessun acquisto anticipato di server. Si paga ciò che si usa, quando lo si usa | Nessun preventivo di server da firmare; la fattura segue il traffico |
| **Beneficiare delle economie di scala** | AWS acquista e gestisce su una scala che nessuna singola azienda raggiunge, quindi il prezzo per unità è più basso | Il calcolo per ora costa meno di quanto il rivenditore potrebbe realizzarlo da solo |
| **Smettere di prevedere la capacità** | Aggiungere o rimuovere capacità in pochi minuti invece di acquistare per il picco | Niente più dimensionamento di sei server per un solo mese all'anno |
| **Aumentare rapidità e agilità** | Le nuove risorse sono a pochi clic o a un solo comando di distanza | Una copia di prova del negozio per la nuova funzione di ricerca nello stesso pomeriggio |
| **Smettere di spendere per gestire e mantenere i data center** | Il tempo del personale passa dal montaggio di rack e cablaggi al lavoro che i clienti notano | Le due persone che sostituiscono i dischi lavorano sul negozio |
| **Essere globali in pochi minuti** | Distribuire il servizio nelle Region AWS di tutto il mondo con pochi clic | Una vetrina per clienti in un altro paese senza un contratto per un data center lì |

### Sostituire le spese fisse con spese variabili

In locale, il rivenditore paga sei server sia che il negozio venda un articolo, sia che ne venda diecimila. Questa è una **spesa fissa**, spesso una **spesa in conto capitale (CapEx)**: denaro speso in anticipo per beni che perdono valore. Su AWS il negozio paga al secondo o all'ora le istanze in esecuzione, al GB lo storage e al GB i dati inviati all'esterno. Questa è una **spesa variabile**, di solito trattata come **spesa operativa (OpEx)**. Quando il traffico cala a febbraio, cala anche la fattura. Quando un esperimento fallisce, il team elimina le risorse e smette di pagarle.

### Beneficiare delle economie di scala

AWS gestisce milioni di server per centinaia di migliaia di clienti. L'acquisto di hardware, energia e capacità di rete su questa scala abbassa il costo unitario, e AWS nel tempo ha trasferito ai clienti i prezzi più bassi. Il rivenditore non può negoziare un prezzo di questo tipo per sei server. Attenzione a ciò che questo vantaggio non è: non riguarda l'uso di meno risorse da parte del rivenditore. Quello è il right-sizing, un'idea diversa, trattata nella lezione sull'economia del cloud.

### Smettere di prevedere la capacità

Quando si compra hardware, si fanno previsioni. Se si sovrastima, si paga per server inattivi a febbraio. Se si sottostima, il checkout va in timeout a novembre. Nel cloud si può partire in piccolo e aggiungere capacità quando serve, spesso in automatico. È questo il vantaggio che risponde ai due blocchi del periodo delle festività.

### Aumentare rapidità e agilità

Un nuovo server in locale richiede un ordine d'acquisto, una consegna, il montaggio nel rack, il cablaggio e l'installazione del sistema operativo. Può richiedere settimane. Su AWS lo stesso server è pronto in pochi minuti. Poiché le risorse sono economiche da creare e da eliminare, i team provano più idee. Un esperimento fallito costa qualche ora di calcolo, non un server che resta in un angolo per quattro anni.

### Smettere di spendere per gestire e mantenere i data center

Gestire un data center significa energia, raffreddamento, sicurezza fisica, parti di ricambio e personale reperibile per sostituire un disco guasto. AWS si fa carico di questo lavoro. Il personale del rivenditore può dedicare il suo tempo al prodotto, alla velocità del negozio e ai clienti. AWS chiama questo concentrarsi sul lavoro che differenzia la sua attività.

### Essere globali in pochi minuti

AWS ha Region su diversi continenti. Ogni Region contiene più **Availability Zone**, che sono sedi isolate con alimentazione e rete proprie. Un'azienda può distribuire la stessa applicazione in un'altra Region per servire gli utenti di quell'area con una latenza minore, senza firmare un contratto di affitto all'estero.

### Alta disponibilità, elasticità e agilità

L'enunciato dell'attività d'esame nomina tre benefici correlati. Suonano simili, quindi li confronti con attenzione.

| Beneficio | Domanda a cui risponde | Come lo ottiene AWS |
|---|---|---|
| **Alta disponibilità** | Il carico di lavoro continua a funzionare quando un componente si guasta? | Copie in più di una Availability Zone, load balancer che inviano il traffico solo ai server integri |
| **Elasticità** | La capacità segue automaticamente la domanda, in aumento e in calo? | Amazon EC2 Auto Scaling aggiunge istanze al picco e le rimuove dopo |
| **Agilità** | Quanto velocemente si passa dall'idea a un test in esecuzione? | Risorse on demand, servizi gestiti, infrastruttura come codice |

La **scalabilità** è vicina all'elasticità. Un sistema scalabile può crescere per gestire più carico. Un sistema elastico cresce e si riduce da solo al variare del carico. Ogni sistema elastico è scalabile, ma un sistema che si ridimensiona a mano una volta all'anno è scalabile e non elastico.

## Come funziona nella pratica

Il responsabile IT scrive per il direttore finanziario un confronto di una pagina. I numeri sono unità di pianificazione, non prezzi, quindi il confronto resta valido quando i prezzi cambiano.

```text
Today (on premises)
  Servers bought for peak:          6
  Average use outside November:     10 percent
  Hardware refresh every 4 years:   1 quote, paid up front
  Staff time on hardware:           about 1 day per week

Proposed (AWS, single Region, two Availability Zones)
  Baseline web servers:             2 (one per Availability Zone)
  November peak:                    up to 8, added by Auto Scaling
  Database:                         managed, with a standby in the second zone
  Up-front hardware cost:           none
  Staff time on hardware:           none

What finance will see
  Monthly bill rises in November, falls from January
  No refresh quote in year 4
```

### Collegare ogni voce a un vantaggio

- Nessun preventivo anticipato e una fattura che segue il traffico: **sostituire le spese fisse con spese variabili**.
- Due server per gran parte dell'anno e otto a novembre: **smettere di prevedere la capacità**, ottenuto con l'**elasticità**.
- Un server in ciascuna di due Availability Zone e uno standby del database: **alta disponibilità**. Se una zona ha un problema, l'altra tiene aperto il negozio.
- Una copia di prova del negozio costruita da un modello in pochi minuti: **rapidità e agilità**.
- Nessuna sostituzione di dischi e nessuna visita al rack: **smettere di spendere per gestire i data center**.

### Verificare la presenza globale

Il responsabile IT mostra al direttore come appaiono le Region e le zone da un account. Nella AWS Management Console, il selettore di Region nella barra in alto elenca le Region. Da un terminale:

```text
aws ec2 describe-availability-zones --region eu-west-1 --query "AvailabilityZones[].ZoneName"
```

Il comando elenca i nomi delle zone di una Region. Ognuna è un dominio di guasto separato che il negozio può usare.

### Che cosa misurare dopo il passaggio

Il direttore finanziario ha chiesto risultati misurabili. Il responsabile IT si impegna su quattro numeri per il primo anno: costo mensile per ordine, minuti di indisponibilità del checkout, tempo necessario per creare un ambiente di test e ore del personale dedicate all'hardware. Ogni numero si collega a un solo vantaggio, quindi la revisione tra dodici mesi sarà un confronto e non un'opinione.

## Errori comuni

- **Confondere le economie di scala con il risparmio usando meno risorse.** Le economie di scala sono i prezzi unitari più bassi di AWS. Spegnere i server inattivi è right-sizing, che è un lavoro a carico dell'utente.
- **Confondere elasticità e alta disponibilità.** L'elasticità segue la domanda. L'alta disponibilità sopravvive ai guasti. Un progetto può avere l'una senza l'altra.
- **Presumere che il cloud costi sempre meno.** Un server lasciato in esecuzione a piena capacità per tutto l'anno può costare più del previsto. Il vantaggio è poter far corrispondere il costo all'uso, non che il costo scenda da solo.
- **Pensare che un solo server nel cloud sia altamente disponibile.** L'alta disponibilità deriva dal progetto, per esempio dalle copie in due Availability Zone, non dalla parola cloud.
- **Trattare "essere globali" come lo spostamento dei dati all'estero per impostazione predefinita.** I dati restano nella Region scelta. Essere globali è un'opzione, non una copia automatica.

## Focus sull'esame

- Collegare un'affermazione aziendale a uno dei sei vantaggi, per esempio "nessun investimento iniziale" alla spesa variabile.
- Distinguere elasticità, scalabilità, alta disponibilità e agilità in un breve scenario.
- Riconoscere che le economie di scala abbassano i prezzi di AWS, mentre il right-sizing riduce lo spreco di chi usa il servizio.
- Spiegare con parole semplici il passaggio da CapEx a OpEx.
- Sapere che le Availability Zone sono il blocco costruttivo dell'alta disponibilità all'interno di una Region.

## Riepilogo

- AWS indica sei vantaggi: spesa variabile, economie di scala, nessuna previsione di capacità, rapidità e agilità, nessuna manutenzione del data center e portata globale.
- La spesa variabile significa pagare ciò che è in esecuzione, di solito come spesa operativa.
- L'elasticità adegua la capacità alla domanda in automatico. L'alta disponibilità mantiene un carico di lavoro in funzione nonostante i guasti.
- L'agilità è il tempo breve che passa dall'idea a un esperimento in esecuzione, con un costo basso per il fallimento.
- Le Region e le Availability Zone rendono possibili la portata globale e l'alta disponibilità, ma il progetto deve usarle.
