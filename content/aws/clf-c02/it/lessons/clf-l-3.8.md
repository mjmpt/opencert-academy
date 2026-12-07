---
id: clf-l-3.8
exam: clf-c02
lang: it
title: "Altri servizi in ambito: messaggistica, applicazioni aziendali, strumenti per sviluppatori, informatica per l'utente finale e IoT"
summary: "SQS, SNS ed EventBridge per il disaccoppiamento, Amazon Connect e Amazon SES per esigenze aziendali, CodeBuild, CodePipeline e X-Ray per gli sviluppatori, WorkSpaces, Amplify e AWS IoT Core."
---

## Scenario

Il servizio ordini di un'azienda di e-commerce va in crash ogni volta che il sistema del magazzino è lento, perché ogni ordine attende la risposta del magazzino prima di confermare al cliente. Il servizio clienti vuole un call center in cloud al posto del vecchio sistema telefonico. Il marketing deve inviare le email di conferma degli ordini su larga scala. Dei collaboratori esterni in un altro paese hanno bisogno di un desktop Windows con gli strumenti aziendali, senza che venga spedito loro un portatile. Gli sviluppatori vogliono build automatiche e un modo per vedere quale parte del checkout è lenta. Il team di piattaforma riceve tutte e cinque le richieste nella stessa riunione di pianificazione dello sprint.

## Cosa è necessario sapere

### Integrazione delle applicazioni

Il disaccoppiamento significa che i componenti comunicano tramite un buffer o un broker, invece di chiamarsi direttamente. Se una parte rallenta o si guasta, le altre continuano a funzionare.

| Servizio | Modello | Come funziona | Esempio |
|---|---|---|---|
| **Amazon SQS** | **Coda** | Un produttore invia messaggi a una coda; un consumatore li legge quando è pronto e li elimina dopo l'elaborazione | Gli ordini attendono in coda finché il magazzino non li prende in carico |
| **Amazon SNS** | **Pubblicazione e sottoscrizione** | Un editore invia un messaggio a un topic; SNS inoltra una copia a ogni sottoscrittore (email, SMS, HTTP, SQS, Lambda) | "Ordine spedito" arriva insieme al cliente e all'analisi |
| **Amazon EventBridge** | **Bus di eventi** | Gli eventi dei servizi AWS, delle applicazioni e dei partner SaaS vengono confrontati con delle regole e instradati verso le destinazioni | Quando un pagamento fallisce, avvia una funzione Lambda |

SQS offre **code standard** con throughput molto elevato e **code FIFO** che mantengono l'ordine e fanno elaborare ogni messaggio una sola volta. Una coda conserva i messaggi per un periodo di retention impostato, quindi un consumatore lento recupera il ritardo più tardi invece di perdere il lavoro.

### Applicazioni aziendali

- **Amazon Connect** è un contact center in cloud per voce e chat. Si paga in base all'uso, senza hardware telefonico. Può usare bot di Amazon Lex per il self-service.
- **Amazon Simple Email Service (Amazon SES)** invia email transazionali e di marketing su larga scala, e può anche riceverle.

### Strumenti per sviluppatori

| Servizio | Ruolo |
|---|---|
| **AWS CodeBuild** | Compila il codice sorgente, esegue i test e produce gli artefatti di build, senza server di build da gestire |
| **AWS CodePipeline** | Automatizza il flusso di rilascio dalla sorgente alla build, al test e al deploy |
| **AWS CodeDeploy** | Automatizza i deploy su EC2, server on-premises, Lambda ed ECS |
| **AWS X-Ray** | Traccia le richieste attraverso un'applicazione distribuita per trovare i componenti lenti o in errore |

### Informatica per l'utente finale

- **Amazon WorkSpaces** fornisce desktop virtuali, Windows o Linux, a cui gli utenti accedono da quasi qualsiasi dispositivo. I dati restano in AWS, non sul dispositivo.
- La famiglia WorkSpaces comprende anche lo streaming di applicazioni, che trasmette singole applicazioni desktop a un browser, e **Amazon WorkSpaces Secure Browser**, un browser gestito per raggiungere siti web interni e applicazioni SaaS da dispositivi non gestiti.

### Front end, mobile e IoT

- **AWS Amplify** crea, ospita e scala applicazioni web, con un database Postgres gestito e l'autenticazione degli utenti, collegati ai servizi AWS.
- **AWS AppSync** fornisce API GraphQL gestite per le applicazioni.
- **AWS IoT Core** collega i dispositivi al cloud, permette loro di inviare e ricevere messaggi in modo sicuro e instrada i loro dati verso altri servizi AWS.

### Abilitazione del cliente

La dichiarazione dei compiti elenca anche l'abilitazione del cliente, cioè AWS Support. Questo argomento è trattato nella lezione sul supporto.

### Perché il disaccoppiamento conta per l'affidabilità

In un'architettura fortemente accoppiata, ogni chiamata attende che il componente successivo risponda. Un magazzino lento rende lento il servizio ordini, e un magazzino in crash fa andare in crash il servizio ordini. Una coda spezza questa catena. Il servizio ordini ha bisogno solo che la coda accetti il messaggio, e SQS è un servizio gestito e altamente disponibile, quindi il servizio ordini continua a funzionare anche durante un'interruzione del magazzino. Questo è il principio di progettazione "decouple components" del Well-Architected Framework, applicato con un servizio gestito invece che con codice personalizzato.

### Come si integrano gli strumenti per sviluppatori

Un tipico flusso di rilascio inizia quando uno sviluppatore esegue il merge del codice. CodePipeline rileva la modifica nel repository sorgente e avvia la pipeline. CodeBuild compila il codice ed esegue i test unitari. Se i test passano, CodeDeploy o un'altra azione di deploy distribuisce la nuova versione, spesso prima in una fase di test e poi in produzione dopo un'approvazione. X-Ray mostra poi come si comporta la nuova versione con il traffico reale. Ogni strumento svolge un solo compito e insieme sostituiscono una checklist di rilascio manuale.

## Come funziona nella pratica

Il team di piattaforma risponde alle cinque richieste.

```text
Richiesta                      Servizio                  Note
Il servizio ordini va in crash Amazon SQS queue          Il servizio ordini invia, il magazzino legge
Notifiche degli ordini         Amazon SNS topic          Email al cliente più coda per l'analisi
Call center in cloud           Amazon Connect            Bot Lex per "dov'è il mio ordine"
Email di conferma degli ordini Amazon SES                Dominio di invio verificato
Desktop dei collaboratori      Amazon WorkSpaces         Pacchetto Windows, immagine con gli strumenti aziendali
Build e checkout lento         CodePipeline, CodeBuild,  Pipeline a ogni merge;
                               AWS X-Ray                 tracce delle richieste di checkout
```

### Disaccoppiare il servizio ordini

Prima, il servizio ordini chiamava l'API del magazzino e attendeva. Ora scrive un messaggio in una coda e conferma subito l'ordine al cliente.

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

Il worker del magazzino interroga la coda, elabora ogni ordine ed elimina il messaggio:

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

Se il magazzino è lento, i messaggi attendono in coda. Il servizio ordini non va più in crash e nessun ordine viene perso.

### Fan-out con SNS

Quando un ordine viene spedito, il magazzino pubblica un messaggio su un topic SNS. Il topic ha due sottoscrittori: un endpoint email per il cliente e una coda SQS per l'analisi. Una pubblicazione, due consegne, e aggiungere in seguito un terzo sottoscrittore non richiede modifiche al codice del magazzino.

### Trovare il passaggio lento del checkout

Gli sviluppatori attivano il tracciamento X-Ray per l'API del checkout e per le sue funzioni Lambda. La mappa dei servizi di X-Ray mostra che l'80 percento del tempo di checkout viene speso in attesa di una chiamata di calcolo delle tasse, che il team decide di mettere in cache.

## Errori comuni

- **Usare SNS quando un consumatore deve elaborare ogni messaggio al proprio ritmo.** SNS inoltra i messaggi; SQS li conserva finché il consumatore non li legge.
- **Usare SQS per inviare un messaggio a molti destinatari.** Usi il fan-out di SNS verso più code o endpoint.
- **Confondere EventBridge con SQS.** EventBridge instrada gli eventi verso le destinazioni tramite regole; SQS fa da buffer di messaggi per un consumatore.
- **Scegliere WorkSpaces quando gli utenti hanno bisogno di una sola applicazione o di un browser.** Lo streaming di applicazioni o WorkSpaces Secure Browser possono essere più adatti.
- **Pensare che X-Ray costruisca il codice.** X-Ray traccia le richieste; CodeBuild compila e CodePipeline orchestra i rilasci.

## Focus sull'esame

- Scegliere SQS, SNS o EventBridge per il disaccoppiamento, il fan-out o l'instradamento degli eventi.
- Riconoscere Amazon Connect per i contact center e Amazon SES per l'email.
- Associare CodeBuild, CodePipeline, CodeDeploy e X-Ray ai rispettivi ruoli.
- Identificare WorkSpaces e WorkSpaces Secure Browser per l'informatica per l'utente finale.
- Conoscere AWS Amplify per ospitare e scalare applicazioni web con database e autenticazione gestiti, e AWS IoT Core per collegare i dispositivi.

## Riepilogo

- SQS mette in coda i messaggi così che i componenti lavorino al proprio ritmo; SNS invia un messaggio a molti sottoscrittori.
- EventBridge instrada gli eventi da AWS, dalle applicazioni e dai partner SaaS tramite regole.
- Amazon Connect è un contact center in cloud; Amazon SES invia email su larga scala.
- CodeBuild compila, CodePipeline automatizza i rilasci, X-Ray traccia le richieste.
- WorkSpaces fornisce desktop virtuali; Amplify crea e ospita applicazioni web; IoT Core collega i dispositivi.
