---
id: clf-l-4.3
exam: clf-c02
lang: it
title: "Risorse tecniche e piani di AWS Support"
summary: "I piani di AWS Support attuali, Trusted Advisor e AWS Health, partner e AWS Marketplace, dove trovare la documentazione e le risposte della community, e come segnalare gli abusi."
---

## Scenario

Una catena di negozi al dettaglio esegue il proprio sistema di cassa su AWS. Il mese scorso un problema al database alle 3 di notte ha dovuto aspettare il mattino, perché l'azienda aveva solo il supporto Basic e nessuno in AWS poteva essere raggiunto per un caso tecnico. I negozi hanno perso quattro ore di pagamenti con carta. Ora il CTO vuole un aiuto tecnico 24 ore su 24 per la produzione, un referente nominato in AWS per le revisioni di architettura prima della stagione festiva, un modo per vedere gli incidenti lato AWS che riguardano le risorse dell'azienda, e un elenco di dove devono cercare gli ingegneri prima di aprire un caso. Il responsabile del cloud riceve il ticket.

## Cosa è necessario sapere

### Piani di AWS Support (gamma attuale)

| Piano | Funzioni principali |
|---|---|
| **Basic** | Incluso per ogni account. Assistenza su account e fatturazione, aumenti delle quote di servizio, documentazione, whitepaper, AWS re:Post, controlli Trusted Advisor di base, AWS Health Dashboard |
| **AWS Business Support+** | Supporto tecnico 24x7 con assistenza basata sull'AI che conosce l'ambiente del cliente e accesso agli ingegneri AWS. Tutti i controlli di Trusted Advisor |
| **AWS Enterprise Support** | Tutto quanto sopra, più un **technical account manager (TAM)** designato, una risposta più rapida per i casi business-critical, e AWS Security Incident Response incluso |
| **AWS Unified Operations** | Il livello più alto, per operazioni mission-critical con il coinvolgimento più stretto |

AWS ha annunciato che i piani precedenti **Developer**, **Business** ed **Enterprise On-Ramp** termineranno il 1° gennaio 2027. Il materiale di studio più vecchio che elenca questi piani non è aggiornato per i nuovi clienti.

### Scegliere un piano

| Esigenza | Piano più basso adatto |
|---|---|
| Solo domande di fatturazione e aumenti di quota | Basic |
| Casi tecnici 24x7 per la produzione | Business Support+ |
| Un TAM designato e revisioni proattive | Enterprise Support |
| Operazioni mission-critical con il coinvolgimento più stretto | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** analizza l'ambiente AWS e fa raccomandazioni quando ci sono opportunità di risparmiare denaro, migliorare la disponibilità e le prestazioni del sistema, o colmare lacune di sicurezza. Le categorie includono ottimizzazione dei costi, prestazioni, sicurezza, tolleranza ai guasti, limiti di servizio (quote) ed eccellenza operativa. Basic include un insieme base di controlli; Business Support+ e i piani superiori ottengono tutti i controlli e possono usarli tramite l'API di AWS Support.

### AWS Health

**AWS Health** offre una visibilità continua sullo stato delle risorse e dei servizi AWS in uso. **AWS Health Dashboard** mostra gli eventi che riguardano l'account, come un'interruzione in una AZ, una manutenzione programmata o un'azione richiesta, e lo stato generale dei servizi. L'**AWS Health API** permette di automatizzare le risposte, per esempio inviando gli eventi ad Amazon EventBridge e da lì a un canale di chat.

### Trovare risposte prima di aprire un caso

| Risorsa | Cosa offre |
|---|---|
| **Documentazione AWS** e **whitepaper** | Riferimento ufficiale per ogni servizio e indicazioni sull'architettura |
| **AWS Prescriptive Guidance** | Strategie, guide e pattern testati per migrazioni e architetture |
| **AWS Knowledge Center** | Risposte alle domande di supporto più frequenti |
| **AWS re:Post** | Domande e risposte della community, con la partecipazione di esperti AWS |
| **Blog AWS** e **AWS Skill Builder** | Notizie, esempi e formazione |

### Partner e Marketplace

- L'**AWS Partner Network (APN)** include i **system integrator**, partner di consulenza che progettano, migrano e gestiscono i carichi di lavoro, e i **fornitori indipendenti di software (ISV)** che vendono software eseguito su AWS o integrato con AWS. I partner ricevono formazione, certificazioni e altri vantaggi.
- **AWS Marketplace** è un catalogo digitale curato di software, dati e servizi di terze parti che si possono trovare, acquistare, distribuire e gestire su AWS. Gli addebiti compaiono nella fattura AWS, e il servizio offre strumenti per la gestione dei costi, la governance e i diritti.
- **AWS Professional Services** e i **solutions architect di AWS** sono gli esperti interni di AWS per progetti più grandi e per le indicazioni di progettazione.

### Segnalare gli abusi

Se le risorse AWS vengono usate per abusi, come spam, scansione delle porte, attacchi denial of service o contenuti illegali, la segnalazione va al **team AWS Trust and Safety**, che le risorse siano del cliente o di un altro cliente.

## Come funziona nella pratica

Il responsabile del cloud scrive la decisione sul supporto.

```text
Esigenza                                 Risposta
Aiuto tecnico 24x7 per il checkout       AWS Business Support+ (minimo)
Referente per le revisioni di architettura AWS Enterprise Support (TAM)
Incidenti lato AWS sulle nostre risorse  AWS Health Dashboard, eventi verso EventBridge
Controlli su costi, sicurezza, limiti    Trusted Advisor, tutti i controlli con il piano a pagamento
Decisione: Enterprise Support sull'account di produzione
```

### Aprire un caso alle 3 di notte

Con il nuovo piano, l'ingegnere di turno apre il **Support Center**, sceglie il supporto tecnico, il servizio (Amazon RDS) e la gravità che corrisponde all'impatto sulla produzione. Il caso si può aprire anche da CLI:

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

L'API di AWS Support usata da questo comando richiede un piano di supporto a pagamento.

### Instradare gli eventi di AWS Health

Il team crea una regola di EventBridge che intercetta gli eventi di AWS Health per RDS ed EC2 e li invia a un topic SNS per il canale di reperibilità. Quando AWS programma una manutenzione su un host di database, il team la vede con giorni di anticipo invece che durante un incidente.

### La prima lista di controllo degli ingegneri

Prima di aprire un caso, gli ingegneri controllano l'AWS Health Dashboard per un evento lato AWS, poi il Knowledge Center e la documentazione AWS per il messaggio di errore, poi re:Post. La revisione di architettura per le festività viene prenotata con il TAM, che organizza anche una revisione dei risultati di Trusted Advisor.

## Errori comuni

- **Aspettarsi casi tecnici con il piano Basic.** Basic copre l'assistenza su account e fatturazione; il supporto tecnico richiede un piano a pagamento.
- **Aspettarsi un TAM con Business Support+.** Un TAM designato è incluso in Enterprise Support e nei piani superiori.
- **Usare i vecchi nomi dei piani.** Developer, Business ed Enterprise On-Ramp stanno terminando; impari la gamma attuale.
- **Confondere Trusted Advisor con AWS Health.** Trusted Advisor controlla la configurazione; AWS Health segnala gli eventi AWS che riguardano l'account.
- **Segnalare gli abusi solo con un caso di supporto.** Le segnalazioni di abuso vanno al team AWS Trust and Safety.

## Focus sull'esame

- Confrontare i piani di AWS Support attuali e scegliere il più basso che soddisfa un'esigenza.
- Sapere cosa controlla Trusted Advisor e quali piani ottengono il set completo.
- Riconoscere AWS Health Dashboard e AWS Health API per gli eventi che riguardano le risorse.
- Identificare documentazione, Prescriptive Guidance, Knowledge Center e re:Post come risorse di auto-assistenza.
- Spiegare i ruoli di APN, system integrator, ISV, AWS Marketplace e del team Trust and Safety.

## Riepilogo

- Piani attuali: Basic, Business Support+, Enterprise Support e Unified Operations.
- Business Support+ aggiunge l'assistenza tecnica 24x7; Enterprise Support aggiunge un TAM designato.
- Trusted Advisor raccomanda modifiche per costi, prestazioni, sicurezza, tolleranza ai guasti e limiti.
- AWS Health mostra gli eventi AWS che riguardano l'account e può alimentare l'automazione.
- Partner, Marketplace, documentazione, re:Post e il team Trust and Safety completano le risorse.
