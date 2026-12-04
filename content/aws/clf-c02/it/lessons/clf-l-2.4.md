---
id: clf-l-2.4
exam: clf-c02
lang: it
title: "Servizi di sicurezza: Shield, WAF, GuardDuty, Inspector, Security Hub e dove trovare aiuto"
summary: "Quale servizio AWS blocca gli attacchi, quale rileva le minacce, quale trova vulnerabilità o dati sensibili, come si collocano i controlli di rete e dove si trovano consigli e prodotti per la sicurezza."
---

## Scenario

Un venditore online di biglietti passa una brutta settimana. Martedì un flusso di traffico anomalo colpisce il sito durante una grande vendita di un concerto. Mercoledì i suoi log mostrano chiamate API da un intervallo di IP noto per attacchi, usando una chiave di accesso che dovrebbe essere usata solo dall'ufficio. Giovedì una scansione segnala una libreria obsoleta con una vulnerabilità nota su due istanze EC2. Venerdì il CISO chiede al responsabile delle operations un piano: quale servizio AWS gestisce ciascun problema, come il team vede tutti i risultati in un unico posto, e dove trovare aiuto la prossima volta.

## Cosa è necessario sapere

### Proteggere, rilevare, trovare, reagire

I servizi di sicurezza AWS si dividono in pochi gruppi. Conoscere prima il gruppo rende più facile riconoscere la risposta giusta.

| Gruppo | Domanda | Servizi |
|---|---|---|
| **Proteggere** | Come blocchiamo gli attacchi prima che raggiungano l'app? | AWS Shield, AWS WAF, AWS Firewall Manager, security group, network ACL |
| **Rilevare** | Sta succedendo qualcosa di sospetto adesso? | Amazon GuardDuty |
| **Trovare debolezze** | Che cosa nel nostro ambiente è vulnerabile o esposto? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **Aggregare** | Dove vediamo tutto insieme? | AWS Security Hub |
| **Indagare** | Che cosa ha causato questo risultato? | Amazon Detective |

### AWS Shield

**AWS Shield** protegge dagli attacchi di tipo DDoS (distributed denial of service). **Shield Standard** è automatico e incluso senza costi aggiuntivi per tutti i clienti AWS. Difende dagli attacchi più comuni a livello di rete e di trasporto su servizi come Amazon CloudFront e Amazon Route 53. **Shield Advanced** è un servizio a pagamento che aggiunge un rilevamento e una mitigazione più ampi, visibilità sugli attacchi, accesso allo AWS Shield Response Team e una protezione dei costi contro gli addebiti di scalabilità causati da un attacco.

### AWS WAF

**AWS WAF** è un firewall per applicazioni web. Si scrivono regole, oppure si usano gruppi di regole gestiti, che ispezionano le richieste HTTP e HTTPS e le consentono, bloccano o contano. Le regole possono fermare attacchi comuni come la SQL injection e il cross-site scripting, limitare la frequenza delle richieste, bloccare bot indesiderati o filtrare per paese. WAF funziona su risorse come le distribuzioni Amazon CloudFront, gli Application Load Balancer e le API di Amazon API Gateway. Shield ferma le inondazioni; WAF filtra le richieste in base al contenuto.

### Amazon GuardDuty

**Amazon GuardDuty** è un servizio di rilevamento delle minacce. Analizza fonti dati come gli eventi di AWS CloudTrail, i VPC Flow Log e i log DNS, e usa la threat intelligence e il machine learning per generare risultati. Esempi sono chiamate API da un indirizzo IP malevolo noto, un'istanza che comunica con un pool di mining di criptovalute, o credenziali usate da una posizione insolita. Lo si attiva per Region senza installare agenti per le fonti dati principali.

### Amazon Inspector

**Amazon Inspector** è un servizio automatico di gestione delle vulnerabilità. Analizza istanze Amazon EC2, immagini container in Amazon ECR e funzioni AWS Lambda alla ricerca di vulnerabilità software note ed esposizioni di rete non intenzionali, e assegna un punteggio a ciascun risultato. Ripete la scansione quando vengono pubblicate nuove vulnerabilità.

### Amazon Macie e Amazon Detective

- **Amazon Macie** individua dati sensibili, come informazioni personali, in Amazon S3 e segnala i bucket pubblici o non crittografati.
- **Amazon Detective** aiuta a indagare sulla causa di un risultato costruendo un grafico delle attività correlate.

### AWS Security Hub

**AWS Security Hub** offre una vista della postura di sicurezza su più account. Raccoglie i risultati di GuardDuty, Inspector, Macie e degli strumenti dei partner in un unico posto ed esegue controlli automatici rispetto a standard di sicurezza e buone pratiche. È dove il responsabile delle operations vede insieme tutti e quattro i giorni della brutta settimana.

### Controlli a livello di rete

- I **security group** sono firewall con stato su istanze e interfacce di rete, con sole regole di consenso.
- Le **network ACL** sono regole senza stato sulle subnet, con regole di consenso e di diniego.
- **AWS Firewall Manager** applica regole WAF, protezioni Shield Advanced e policy di security group su più account di un'organizzazione.

### Dove trovare aiuto sulla sicurezza

- **AWS Trusted Advisor** analizza l'ambiente e raccomanda modifiche per risparmiare denaro, migliorare disponibilità e prestazioni, oppure chiudere lacune di sicurezza, come porte aperte o un utente root senza MFA. Tutti i controlli richiedono Business Support+ o superiore; il piano Basic ottiene un insieme di controlli di base.
- **AWS Marketplace** elenca prodotti di sicurezza di terze parti, come firewall e protezione degli endpoint, che si possono acquistare e distribuire su AWS.
- La **documentazione AWS**, l'**AWS Knowledge Center**, l'**AWS Security Center** e l'**AWS Security Blog** offrono indicazioni ufficiali ed esempi.

## Come funziona nella pratica

Il responsabile delle operations scrive il piano come una tabella di problemi e controlli, poi i passaggi di configurazione.

```text
Problema                       Servizio            Azione
Martedì: inondazione di traffico  Shield Standard    già attivo, automatico
                                Shield Advanced     valutare per i giorni di vendita
                                AWS WAF             regola basata sulla frequenza su CloudFront
Mercoledì: chiamate da IP sospetti GuardDuty        attivare in tutte le Region in uso
                                IAM                 ruotare la chiave, passare a un ruolo
Giovedì: libreria vulnerabile   Inspector           attivare la scansione di EC2 ed ECR
                                Systems Manager     applicare la patch nella prossima finestra di modifica
Venerdì: una sola vista         Security Hub        attivare, aggiungere GuardDuty e Inspector
```

### Attivare il rilevamento

Dalla CLI il team attiva GuardDuty nella Region principale:

```text
aws guardduty create-detector --enable --region eu-west-1
```

I risultati compaiono nella console di GuardDuty con una gravità, la risorsa interessata e un'azione consigliata. Security Hub li mostra poi insieme ai risultati di Inspector.

### Una regola di frequenza in AWS WAF

Il team aggiunge una regola basata sulla frequenza alla web ACL della distribuzione CloudFront: blocca ogni singolo indirizzo IP che invia più di un numero stabilito di richieste in una finestra di cinque minuti. I fan legittimi sono distribuiti su molti indirizzi, quindi passano, mentre una singola sorgente rumorosa viene bloccata.

### Rispondere al risultato di GuardDuty

La chiave di accesso indicata nel risultato viene disattivata subito, e si controlla CloudTrail per ogni chiamata fatta con essa. Lo script che usava la chiave passa a un ruolo IAM, così non resta alcuna chiave a lungo termine da rubare.

## Errori comuni

- **Scegliere WAF per un DDoS volumetrico.** Shield gestisce il DDoS; WAF filtra le richieste per contenuto e frequenza. Lavorano insieme.
- **Confondere GuardDuty con Inspector.** GuardDuty rileva minacce attive dai log. Inspector trova vulnerabilità software ed esposizioni.
- **Pensare che Shield Standard costi di più.** È automatico e incluso per tutti i clienti. Shield Advanced è il livello a pagamento.
- **Usare Macie per le vulnerabilità.** Macie trova dati sensibili in S3; Inspector trova le vulnerabilità.
- **Attivare un servizio in una sola Region.** GuardDuty e Security Hub sono regionali; li attivi dove esegue i carichi di lavoro.

## Focus sull'esame

- Collegare una minaccia al servizio giusto: DDoS a Shield, filtro delle richieste a WAF, rilevamento delle minacce a GuardDuty, vulnerabilità a Inspector.
- Conoscere la differenza tra Shield Standard e Shield Advanced.
- Riconoscere Security Hub come vista centrale dei risultati e dei controlli di postura.
- Individuare dove trovare informazioni sulla sicurezza: Trusted Advisor, Knowledge Center, Security Center, documentazione, Marketplace.
- Collocare security group e network ACL come controlli a livello di rete.

## Riepilogo

- Shield protegge dal DDoS; Standard è gratuito e automatico, Advanced aggiunge supporto alla risposta e protezione dei costi.
- WAF filtra le richieste web con regole su CloudFront, load balancer e API Gateway.
- GuardDuty rileva minacce dai log; Inspector trova vulnerabilità; Macie trova dati sensibili.
- Security Hub raccoglie i risultati e verifica la postura rispetto agli standard.
- Trusted Advisor, la documentazione AWS e il Marketplace sono i luoghi principali per aiuto e prodotti di sicurezza.
