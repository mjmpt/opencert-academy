---
id: clf-l-2.2
exam: clf-c02
lang: it
title: "Sicurezza, governance e conformità: Artifact, crittografia, CloudTrail e Config"
summary: "Dove trovare i report di conformità AWS, come i dati sono crittografati in transito e a riposo con AWS KMS, e quali servizi registrano attività, configurazione e prove di audit."
---

## Scenario

Un'azienda di pagamenti si prepara alla valutazione annuale PCI DSS. Il valutatore invia un elenco con tre punti. Primo, la prova che AWS stesso rispetta PCI DSS per l'infrastruttura usata dall'azienda. Secondo, la prova che i dati delle carte memorizzati sono crittografati e che l'azienda controlla le chiavi. Terzo, la registrazione di chi ha modificato il security group davanti all'API dei pagamenti il 14 del mese scorso, e di come era il gruppo prima e dopo. Il responsabile della conformità inoltra l'elenco al team cloud con una nota: "Dimmi quale servizio AWS mi dà ogni risposta, e configuralo in modo che l'anno prossimo bastino un pomeriggio."

## Cosa è necessario sapere

### Documenti di conformità: AWS Artifact

**AWS Artifact** offre il download on demand dei documenti AWS di sicurezza e conformità, come le certificazioni ISO, le attestazioni PCI DSS e i report SOC. Si tratta di report di revisori indipendenti sui controlli che AWS esegue. Artifact è anche il luogo in cui si consultano e si accettano gli accordi con AWS per il proprio account o la propria organizzazione, per esempio un business associate addendum per i dati sanitari. L'accesso avviene dalla console ed è gratuito.

Artifact dimostra che cosa è di responsabilità di **AWS**. Non dimostra che la configurazione del cliente sia conforme. Il cliente dimostra la propria parte con prove proprie, ed è di nuovo il modello di responsabilità condivisa.

### I programmi di conformità variano per servizio

AWS partecipa a molti programmi di conformità, e ogni programma elenca i servizi inclusi nell'ambito. Prima di inserire dati regolamentati in un servizio, verifichi che il servizio sia elencato per quel programma. Un servizio adatto ai dati generici potrebbe non essere ancora incluso in un determinato framework nella Region in uso.

### Crittografia in transito e a riposo

- **In transito**: i dati che passano tra i client e gli endpoint AWS usano TLS. Usi TLS anche tra i propri componenti, per esempio dall'applicazione al database.
- **A riposo**: la maggior parte dei servizi AWS di storage e database può crittografare i dati su disco. Molti lo fanno ormai per impostazione predefinita. Amazon S3, per esempio, crittografa per impostazione predefinita i nuovi oggetti.

### AWS Key Management Service

**AWS KMS** permette di creare e controllare le chiavi usate per crittografare e firmare i propri dati. Le chiavi sono protette da moduli hardware di sicurezza e non lasciano mai KMS in chiaro. Altri servizi, come Amazon S3, Amazon EBS e Amazon RDS, chiamano KMS per proteggere le proprie chiavi dati.

| Tipo di chiave | Chi la gestisce | Uso tipico |
|---|---|---|
| **Chiavi di proprietà di AWS** | AWS, usate tra molti account | Crittografia predefinita quando non serve vedere o gestire la chiave |
| **Chiavi gestite da AWS** | AWS, nell'account del cliente, per un solo servizio | Crittografia con una chiave visibile nell'account e sottoponibile ad audit |
| **Chiavi gestite dal cliente** | Il cliente | Una key policy propria, impostazioni di rotazione e la possibilità di disabilitare la chiave |

Una **key policy** decide chi può usare e gestire ciascuna chiave. Per il valutatore, le chiavi gestite dal cliente dimostrano che l'azienda controlla l'accesso alle chiavi dei dati delle carte, e ogni uso di una chiave è registrato in CloudTrail.

### Registrare attività, configurazione e prove

Diversi servizi rispondono a domande di audit diverse. Impari a conoscerli come un insieme.

| Servizio | Risponde alla domanda | Esempio |
|---|---|---|
| **AWS CloudTrail** | Chi ha fatto che cosa, quando, da dove? | La chiamata `AuthorizeSecurityGroupIngress` dell'utente dana alle 22:41 |
| **AWS Config** | Com'era questa risorsa nel tempo, e rispetta le mie regole? | Il security group prima e dopo, e una regola che segnala la porta 22 aperta a tutti |
| **Amazon CloudWatch** | Come si comporta, e qualcuno deve ricevere un avviso? | Metriche, log e allarmi per l'API dei pagamenti |
| **AWS Audit Manager** | Come raccolgo le prove e le collego a un framework? | Prove per i controlli PCI DSS raccolte in modo continuo |
| **AWS Security Hub** | Dove sono i miei risultati di sicurezza e come mi confronto con gli standard? | Una vista unica dei risultati su tutti gli account |

### CloudTrail in dettaglio

CloudTrail registra l'attività delle API nell'account: azioni dalla console, chiamate da CLI e SDK, e chiamate fatte dai servizi AWS per conto del cliente. La **Event history** nella console mostra gli ultimi 90 giorni di eventi di gestione senza costi aggiuntivi. Per una conservazione più lunga si crea un **trail** che invia i file di log a un bucket S3, oppure si usa CloudTrail Lake per interrogare gli eventi.

### Config in dettaglio

AWS Config registra la configurazione delle risorse supportate e conserva uno storico delle modifiche. Le **regole di Config** valutano le risorse rispetto alle impostazioni desiderate, come "tutti i volumi EBS crittografati" o "nessun security group consente SSH da qualsiasi indirizzo", e marcano ogni risorsa come conforme o non conforme. I **conformance pack** raggruppano le regole per un framework.

### Governance su larga scala

Le aziende più grandi usano anche **AWS Organizations** con le service control policy per bloccare azioni in tutti gli account membri, e **AWS Control Tower** per impostare un ambiente multi-account governato con guardrail. Questi argomenti tornano nelle lezioni su accessi e fatturazione.

## Come funziona nella pratica

Il team cloud risponde al valutatore punto per punto e automatizza l'anno successivo.

```text
Punto 1: prove PCI DSS di AWS
  Console: AWS Artifact > Reports > cerca "PCI"
  Scaricare l'attestazione corrente e conservarla nella cartella di audit

Punto 2: crittografia dei dati delle carte memorizzati
  Bucket S3 card-vault: crittografia predefinita SSE-KMS, chiave gestita dal cliente
  Database RDS payments: storage crittografato con la stessa famiglia di chiavi
  Key policy: solo il ruolo payments-app può decrittografare
  Prove: JSON della key policy, risultati delle regole Config, eventi Decrypt di CloudTrail

Punto 3: modifica del security group il 14
  CloudTrail: evento AuthorizeSecurityGroupIngress, utente, IP di origine, ora
  Config: cronologia della configurazione di sg-0a1b2c3d, prima e dopo
```

### Trovare la modifica in CloudTrail

Dalla CLI, l'ingegnere cerca l'evento per nome:

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

Il risultato mostra l'utente, l'ora, l'IP di origine e i parametri della richiesta, che includono la porta e l'intervallo CIDR aggiunti.

### Rendere più facile l'anno successivo

1. Creare un **organization trail** in modo che ogni account invii i log di CloudTrail a un unico bucket S3 protetto, con una conservazione lunga.
2. Attivare **AWS Config** in ogni account e Region in uso, con un conformance pack per l'ambiente dei pagamenti.
3. Impostare una valutazione di **AWS Audit Manager** con il framework PCI DSS, così le prove sono raccolte in modo continuo.
4. Mantenere il passaggio di download da Artifact nel runbook di audit, perché l'attestazione viene rinnovata ogni anno.

## Errori comuni

- **Usare CloudTrail per rispondere a "com'era".** CloudTrail registra la chiamata API. Config registra la configurazione risultante e lo stato di conformità.
- **Pensare che Artifact dimostri la conformità del cliente.** Copre solo i controlli AWS. I controlli del cliente richiedono prove proprie.
- **Affidarsi ai 90 giorni della Event history.** Gli audit spesso richiedono un anno o più; crei un trail verso S3.
- **Presumere che ogni servizio sia incluso in ogni programma.** Verifichi l'elenco dei servizi inclusi nel framework.
- **Trattare CloudWatch come log di audit.** CloudWatch serve per metriche, log e allarmi; CloudTrail è il registro delle azioni API.

## Focus sull'esame

- Sapere che AWS Artifact fornisce su richiesta i report di conformità AWS e gli accordi.
- Distinguere CloudTrail (chi ha fatto che cosa), Config (stato delle risorse e regole) e CloudWatch (prestazioni e allarmi).
- Descrivere la crittografia in transito e a riposo, e il ruolo di AWS KMS nella gestione delle chiavi.
- Riconoscere AWS Audit Manager per la raccolta continua di prove collegate ai framework.
- Capire che i requisiti di conformità variano per servizio e per programma.

## Riepilogo

- AWS Artifact offre il download gratuito dei report di audit AWS e permette di accettare gli accordi.
- AWS KMS crea e controlla le chiavi di crittografia; le key policy ne controllano l'uso.
- CloudTrail registra l'attività API; la Event history copre 90 giorni, i trail conservano i log più a lungo.
- AWS Config registra lo storico delle configurazioni e lo verifica rispetto alle regole.
- Audit Manager raccoglie le prove per i framework; Security Hub raccoglie i risultati in un'unica vista.
