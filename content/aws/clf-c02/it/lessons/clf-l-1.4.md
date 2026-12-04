---
id: clf-l-1.4
exam: clf-c02
lang: it
title: "Economia del cloud: costo fisso e variabile, licenze e right-sizing"
summary: "Che cosa cambia nel budget dopo il passaggio ad AWS, quali costi scompaiono, come le scelte di licenza incidono sulla fattura e perché il right-sizing, l'automazione e i servizi gestiti fanno risparmiare."
---

## Scenario

Un'azienda manifatturiera confronta due budget a cinque anni. Il budget in locale prevede il rinnovo dei server, un nuovo array di storage, energia, raffreddamento, spazio nel rack e due ingegneri che passano metà della settimana sull'hardware. La stima AWS, fatta con il calcolatore dei prezzi, ha una riga mensile per calcolo, storage e trasferimento dati. La CFO nota che la stima AWS sembra più economica, ma sospetta che lasci fuori qualcosa, e si chiede anche se le licenze di database già in possesso dell'azienda possano essere trasferite. Chiede al responsabile IT quali numeri siano confrontabili, che cosa nasconde ciascuna parte e come evitare che la fattura AWS cresca dopo il passaggio.

## Cosa è necessario sapere

### Costo fisso e costo variabile

- **Costo fisso (in locale)**: si acquista l'hardware in anticipo e lo si paga che lo si usi o meno. Si dimensiona per il picco previsto più un margine, quindi per gran parte dell'anno una parte della capacità resta inattiva.
- **Costo variabile (AWS)**: si paga al secondo, all'ora, per richiesta o per GB ciò che si usa. Se l'uso cala, la fattura scende.

I costi fissi sono spesso **spese in conto capitale (CapEx)**: beni acquistati e ammortizzati su più anni. I costi cloud sono di solito **spese operative (OpEx)**: si pagano man mano dal budget operativo. Il passaggio cambia il modo in cui la finanza pianifica, perché ora la fattura segue l'attività aziendale.

### Che cosa determina la fattura AWS

Il whitepaper How AWS Pricing Works indica tre fattori fondamentali di costo: **calcolo**, **storage** e **trasferimento dati in uscita**. Il trasferimento dati in entrata da Internet in genere non è addebitato. I dati inviati verso Internet sono addebitati per GB. La maggior parte degli altri addebiti sono varianti di questi tre, come le richieste a un'API o la capacità di throughput assegnata a un database.

### Costo totale di proprietà

Un confronto corretto guarda al **costo totale di proprietà (TCO)**. In locale, molti costi non compaiono nel preventivo dei server:

| Voce di costo | In locale | Su AWS |
|---|---|---|
| Hardware di server e storage | Acquistato in anticipo, rinnovato ogni pochi anni | Incluso nel prezzo orario o per GB |
| Spazio nel data center, energia, raffreddamento | Canone di affitto e bollette | Inclusi |
| Sicurezza fisica | Guardie, badge, telecamere | Inclusa (responsabilità di AWS) |
| Contratti di manutenzione hardware | Annuali | Non necessari |
| Tempo del personale per rack, cablaggi, sostituzione dei dischi | Reale ma spesso nascosto | Passa a lavori a maggior valore |
| Licenze software | Acquistate a parte | Portate con sé o incluse nella licenza |
| Patch del sistema operativo, lavoro sulle applicazioni | Personale interno | Ancora del cliente su EC2; meno con i servizi gestiti |

Il tempo del personale è la voce più spesso omessa. Se due ingegneri passano metà della settimana sull'hardware, equivalgono a uno stipendio a tempo pieno, che la stima AWS non mostra come risparmio, a meno che qualcuno non lo scriva.

### Strategie di licenza

- **Bring your own license (BYOL)**: si usano su AWS le licenze già possedute, se i termini di licenza lo consentono. Alcune licenze sono legate a socket o core fisici. Gli **Dedicated Hosts** offrono un server fisico riservato al proprio uso, con visibilità su socket e core, il che aiuta a rispettare tali termini.
- **Licenza inclusa**: il prezzo orario comprende già la licenza, per esempio Windows Server su Amazon EC2 o alcuni motori di database su Amazon RDS. Non si devono più monitorare i numeri di licenza, e si paga solo mentre la risorsa è in esecuzione.

Quale delle due opzioni costi meno dipende dalle licenze già possedute e dai loro termini. L'esame si aspetta che lei sappia che entrambe le opzioni esistono e perché gli Dedicated Hosts sono importanti per il BYOL.

### Right-sizing

Il **right-sizing** significa far corrispondere dimensione e tipo di risorsa al carico di lavoro reale. Un server con una media di CPU dell'8 percento su un'istanza grande spreca gran parte di ciò che si paga. Nel cloud si può cambiare il tipo di istanza con uno stop e uno start, quindi il right-sizing è un'attività di routine e non un progetto hardware. AWS Compute Optimizer e le raccomandazioni di AWS Cost Explorer mostrano le istanze più grandi di quanto il carico richieda.

### Automazione e servizi gestiti

- **L'automazione** fa risparmiare spegnendo le risorse quando nessuno le usa. Gli ambienti di sviluppo che si fermano alle 19 e ripartono alle 7 funzionano circa la metà delle ore della settimana.
- **L'infrastruttura come codice** con AWS CloudFormation permette di eliminare un intero ambiente di test dopo un progetto e di ricrearlo in seguito, così non si paga nel frattempo.
- **I servizi gestiti** come Amazon RDS, Amazon ECS su AWS Fargate o AWS Lambda tolgono al team patch, backup e gestione dei server. Il prezzo orario può essere più alto di un'istanza EC2 semplice, ma il costo totale è spesso più basso quando si conta il tempo del personale.

## Come funziona nella pratica

Il responsabile IT rifà il confronto in modo che entrambe le parti contino le stesse cose.

```text
Five-year comparison (planning units, not list prices)

On premises
  Hardware refresh (year 1)          400
  Storage array (year 1)             150
  Power, cooling, space (5 years)    250
  Maintenance contracts (5 years)    100
  Staff time on hardware (5 years)   300
  Total                             1200

AWS (after right-sizing)
  Compute, steady workloads          380
  Compute, dev/test (stopped nights)  90
  Storage                            140
  Outbound data transfer              60
  Managed database (patching moved)  180
  Total                              850

Not in either total: application support staff (same on both sides)
```

### Passaggi che mantengono onesto il numero AWS

1. **Misurare prima di dimensionare.** Il team raccoglie quattro settimane di dati su CPU e memoria dai server attuali. La maggior parte gira sotto il 20 percento, quindi la stima AWS usa tipi di istanza più piccoli di una copia uno a uno.
2. **Separare l'uso costante da quello variabile.** I server ERP funzionano ogni ora e sono buoni candidati a un Savings Plan in seguito. I server di test ricevono un programma di spegnimento.
3. **Decidere la licenza per ogni prodotto.** Le licenze dei database sono per core, quindi il team confronta il BYOL su Dedicated Hosts con Amazon RDS con licenza inclusa. Le licenze dei sistemi operativi passano alla licenza inclusa.
4. **Contare i dati in uscita.** L'azienda invia ogni giorno disegni ai fornitori, quindi la stima include il trasferimento dati in uscita, che una prima bozza aveva omesso.
5. **Rivedere ogni mese.** Dopo il passaggio, Cost Explorer e Compute Optimizer vengono controllati ogni mese, e ogni risorsa inattiva ha un responsabile che la spiega o la elimina.

## Errori comuni

- **Confrontare il preventivo di un server con una stima AWS.** Confronti il costo totale di proprietà: spazio, energia, manutenzione e tempo del personale vanno dalla parte in locale.
- **Copiare le dimensioni dei server uno a uno.** I server in locale sono dimensionati per il picco e per la crescita; misuri l'uso reale e faccia il right-sizing.
- **Dimenticare il trasferimento dati in uscita.** In entrata in genere è gratuito; in uscita verso Internet è un fattore di costo.
- **Presumere che il BYOL costi sempre meno.** Alcune licenze richiedono Dedicated Hosts o hanno termini specifici per il cloud; la licenza inclusa può essere più semplice ed economica.
- **Lasciare in esecuzione di notte gli ambienti non di produzione.** Pianificare lo spegnimento e l'eliminazione degli ambienti inutilizzati è uno dei risparmi più facili.

## Focus sull'esame

- Spiegare la differenza tra costo fisso e variabile e il passaggio da CapEx a OpEx.
- Individuare quali costi scompaiono o si spostano dopo una migrazione, inclusi i costi del personale per data center e hardware.
- Conoscere i tre principali fattori di costo: calcolo, storage e trasferimento dati in uscita.
- Riconoscere il BYOL, la licenza inclusa e il ruolo degli Dedicated Hosts per le licenze per socket o per core.
- Descrivere come il right-sizing, l'automazione e i servizi gestiti riducono i costi.

## Riepilogo

- In locale il costo è per lo più fisso e anticipato; AWS ha un costo variabile, pagato a consumo.
- Calcolo, storage e trasferimento dati in uscita determinano gran parte della fattura AWS.
- Un confronto corretto conta il costo totale di proprietà, incluso il tempo del personale.
- BYOL e licenza inclusa sono entrambe opzioni; gli Dedicated Hosts supportano le licenze basate su socket.
- Right-sizing, pianificazioni, infrastruttura come codice e servizi gestiti mantengono la fattura in linea con l'uso reale.
