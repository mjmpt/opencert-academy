---
id: clf-l-1.2
exam: clf-c02
lang: it
title: "Progettare bene su AWS: i sei pilastri del Well-Architected Framework"
summary: "Eccellenza operativa, sicurezza, affidabilità, efficienza delle prestazioni, ottimizzazione dei costi e sostenibilità, i principi di progettazione che li sostengono e il modo in cui una revisione Well-Architected trasforma i risultati in correzioni."
---

## Scenario

Un'azienda di software vende a studi dentistici un'app per le prenotazioni. Il trimestre scorso ha avuto due interruzioni. La prima è stata causata da una modifica manuale a un load balancer, fatta alle 2 di notte da un ingegnere stanco. La seconda è dipesa dal suo unico server di database, che si è guastato senza un standby, e il ripristino da backup ha richiesto cinque ore. Nello stesso trimestre la fattura mensile di AWS è cresciuta del 40 percento, mentre il traffico è rimasto stabile. Il CTO apre un ticket: "Verifica il carico di lavoro delle prenotazioni rispetto all'AWS Well-Architected Framework, elenca i risultati per pilastro e proponi le tre correzioni con il valore maggiore."

## Cosa è necessario sapere

### Che cos'è il framework

L'**AWS Well-Architected Framework** è un insieme di principi di progettazione, domande e buone pratiche per costruire e gestire carichi di lavoro nel cloud. AWS ne descrive l'obiettivo come aiutare a costruire sistemi sicuri, affidabili, efficienti, convenienti dal punto di vista dei costi e sostenibili. Il framework è organizzato in **sei pilastri**. Una revisione è un confronto sui compromessi tra i pilastri, non un controllo che dà esito positivo o negativo. Per esempio, una seconda Availability Zone aumenta l'affidabilità e anche il costo, e il team decide se quel compromesso vale la pena.

### I sei pilastri

| Pilastro | Focus | Pratiche tipiche |
|---|---|---|
| **Eccellenza operativa** | Esecuzione e monitoraggio dei sistemi, e miglioramento dei processi | Apportare modifiche piccole, frequenti e reversibili. Automatizzare i rilasci. Svolgere analisi post-incidente |
| **Sicurezza** | Protezione di dati, sistemi e risorse | Privilegio minimo, tracciabilità con i log, crittografia, sicurezza a ogni livello |
| **Affidabilità** | Ripresa dopo un guasto e capacità di soddisfare la domanda | Ripristino automatico, scalabilità orizzontale, backup e failover testati |
| **Efficienza delle prestazioni** | Uso efficiente delle risorse al variare della domanda | Scegliere il tipo di risorsa giusto, usare servizi gestiti e serverless, provare nuove opzioni |
| **Ottimizzazione dei costi** | Evitare costi non necessari | Pagare solo ciò che si usa, misurare la spesa, fare right-sizing, spegnere le risorse inattive |
| **Sostenibilità** | Riduzione dell'impatto ambientale | Aumentare l'utilizzo, scegliere hardware efficiente e servizi gestiti, conservare solo i dati necessari |

### Eccellenza operativa

Questo pilastro riguarda il modo in cui si gestisce il carico di lavoro ogni giorno. Le modifiche devono passare attraverso il codice e le pipeline, non tramite clic manuali. Ogni modifica deve essere piccola, così da poter essere annullata facilmente. I team documentano i runbook, controllano le metriche e svolgono analisi senza attribuzione di colpe dopo gli incidenti, perché lo stesso guasto non si ripeta. La modifica del load balancer alle 2 di notte è un classico risultato sull'eccellenza operativa.

### Sicurezza

Il pilastro della sicurezza chiede come si proteggono le identità, i dati e l'infrastruttura. Le idee chiave sono una base solida per le identità con privilegio minimo, la tracciabilità tramite i log, la sicurezza applicata a ogni livello (rete, istanza, applicazione, dati), la crittografia in transito e a riposo, e la preparazione agli eventi di sicurezza. La sicurezza è anche il punto in cui il modello di responsabilità condivisa incontra la progettazione: AWS protegge l'infrastruttura, mentre il cliente protegge ciò che costruisce sopra di essa.

### Affidabilità

Affidabilità significa che il carico di lavoro fa ciò che deve, quando deve, e si riprende quando qualcosa si rompe. Le pratiche includono l'esecuzione su più Availability Zone, la sostituzione automatica dei componenti guasti, la scalabilità orizzontale invece di un unico server grande, e il test delle procedure di ripristino prima che servano. L'unico server di database è un risultato sull'affidabilità.

### Efficienza delle prestazioni

Questo pilastro chiede se si usano le risorse giuste per il lavoro e se si continua a verificarlo al variare delle esigenze e dei servizi. I servizi serverless e gestiti spesso eliminano del tutto la necessità di mettere a punto i server. Usare Region e edge location vicine agli utenti riduce la latenza. Provare un nuovo tipo di istanza in un test costa poco nel cloud, quindi i team dovrebbero farlo.

### Ottimizzazione dei costi

L'ottimizzazione dei costi significa pagare solo ciò che produce valore. Le pratiche includono misurare il costo per carico di lavoro, fare right-sizing, usare il modello di prezzo appropriato, fermare le risorse inattive e assegnare i costi ai responsabili. Una fattura che cresce del 40 percento con traffico stabile indica direttamente questo pilastro.

### Sostenibilità

La sostenibilità è il pilastro più recente. Si concentra sull'impatto ambientale del carico di lavoro: massimizzare l'utilizzo in modo che meno server svolgano lo stesso lavoro, usare servizi gestiti che condividono l'infrastruttura, scegliere hardware efficiente ed eliminare i dati che non servono più. Molte pratiche di sostenibilità fanno anche risparmiare denaro.

### Principi di progettazione che compaiono all'esame

- **Progettare per il guasto**: presumere che ogni componente possa guastarsi e pianificare il ripristino automatico.
- **Disaccoppiare i componenti**: una coda tra il livello web e l'elaboratore degli ordini fa sì che un elaboratore lento non metta fuori servizio il sito.
- **Implementare l'elasticità**: scalare in aumento e in riduzione con la domanda, invece di dimensionare per il picco.
- **Pensare in parallelo**: spesso molte istanze piccole superano una sola istanza grande.
- **Automatizzare**: usare l'infrastruttura come codice e le pipeline, così che gli ambienti siano ripetibili.

### L'AWS Well-Architected Tool

L'**AWS Well-Architected Tool** nella console è gratuito. Si definisce un carico di lavoro, si rispondono alle domande per ciascun pilastro, e lo strumento elenca i problemi a rischio alto e a rischio medio con collegamenti alle linee guida per il miglioramento. Le **lenti** aggiungono domande per tipi specifici di carico di lavoro, come serverless o SaaS.

## Come funziona nella pratica

Il team svolge una revisione nel Well-Architected Tool e ne scrive il risultato.

```text
Carico di lavoro: booking-app (produzione, eu-west-1)
Data della revisione: finestra di modifica 14

Pilastro                 Risultato                                  Rischio
Eccellenza operativa     Modifiche manuali alla console in produzione  Alto
Affidabilità             Una sola istanza di database, nessuno standby Alto
Affidabilità             Ripristino da backup mai testato            Medio
Ottimizzazione costi     Istanze di sviluppo e test attive 24x7      Alto
Ottimizzazione costi     Istanze dimensionate sul picco dell'anno scorso Medio
Sicurezza                Un utente amministratore condiviso per tre ingegneri Alto
Sostenibilità            Vecchi file di log conservati per sempre nello storage attivo Medio

Prime tre correzioni
  1. Database: attivare uno standby Multi-AZ      (affidabilità)
  2. Modifiche: distribuire solo tramite modelli  (eccellenza operativa)
  3. Pianificare lo spegnimento di sviluppo e test di notte  (ottimizzazione costi)
```

### Perché proprio queste tre

Il CTO ha chiesto valore. Lo standby Multi-AZ elimina la causa dell'interruzione di cinque ore. Le modifiche basate su modelli eliminano la causa dell'interruzione delle 2 di notte, e rendono ogni modifica verificabile. Fermare sviluppo e test fuori dall'orario di ufficio riduce in un solo passo gran parte della crescita dei costi. Anche l'utente amministratore condiviso è ad alto rischio, quindi il responsabile della sicurezza lo pianifica per lo sprint successivo, con identità individuali e MFA.

### I compromessi che il team annota

Il database in standby raddoppia circa il costo del database, il che va contro l'ottimizzazione dei costi. Il team lo accetta perché i fermi costano di più agli studi. Lo annota nella revisione, così il compromesso è una decisione e non un caso. Dopo le correzioni, ripete la revisione e la salva come traguardo nello strumento per mostrare i progressi.

## Errori comuni

- **Mettere la crittografia e il privilegio minimo sotto l'affidabilità.** Appartengono alla sicurezza. L'affidabilità riguarda il ripristino dopo un guasto e la capacità di soddisfare la domanda.
- **Dimenticare la sostenibilità.** È il sesto pilastro ed è il più facile da omettere da un elenco.
- **Trattare la revisione come un audit.** È un confronto strutturato che porta a un piano di miglioramento, e lo strumento stesso è gratuito.
- **Confondere l'efficienza delle prestazioni con l'ottimizzazione dei costi.** Scegliere il tipo di istanza giusto per la velocità è prestazione. Pagare meno per lo stesso risultato è costo.
- **Correggere tutto in una volta.** Il framework prevede di dare priorità ai problemi ad alto rischio e di accettare alcuni compromessi.

## Focus sull'esame

- Elencare i sei pilastri e collegare una pratica o un risultato al pilastro giusto.
- Riconoscere i principi di progettazione come progettare per il guasto, il disaccoppiamento, l'elasticità e il pensiero parallelo.
- Sapere che il Well-Architected Tool è un servizio gratuito della console per svolgere le revisioni.
- Capire che i pilastri possono entrare in conflitto e che la revisione registra i compromessi.
- Individuare pratiche di sostenibilità come aumentare l'utilizzo e usare servizi gestiti.

## Riepilogo

- Il Well-Architected Framework ha sei pilastri: eccellenza operativa, sicurezza, affidabilità, efficienza delle prestazioni, ottimizzazione dei costi e sostenibilità.
- Ogni pilastro ha principi di progettazione e domande; una revisione individua rischi alti e medi.
- Le modifiche manuali e rischiose sono problemi di eccellenza operativa; i singoli punti di guasto sono problemi di affidabilità.
- Le risorse inattive o sovradimensionate sono problemi di costo, e spesso anche di sostenibilità.
- Il Well-Architected Tool gratuito registra le revisioni, i rischi, i piani di miglioramento e i traguardi.
