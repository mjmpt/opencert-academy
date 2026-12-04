---
id: clf-l-2.1
exam: clf-c02
lang: it
title: "Il modello di responsabilità condivisa di AWS: sicurezza del cloud, sicurezza nel cloud"
summary: "Che cosa protegge AWS, che cosa protegge il cliente, come si sposta il confine tra Amazon EC2, Amazon RDS, AWS Lambda e Amazon S3, e quali controlli sono condivisi."
---

## Scenario

Un revisore che esamina una startup fintech pone tre domande nella riunione di avvio. Chi applica le patch al sistema operativo dei server web EC2 della startup? Chi applica le patch al motore del database dietro l'istanza Amazon RDS della startup? Chi decide se il bucket S3 con gli estratti conto dei clienti è pubblico? Il responsabile della sicurezza della startup ha una settimana per inviare risposte scritte, e il revisore ha chiarito che "AWS si occupa della sicurezza" non è una risposta. Il responsabile deve tracciare il confine tra AWS e la startup per ogni servizio che l'azienda usa.

## Cosa è necessario sapere

### Due lati dello stesso modello

AWS divide la sicurezza e la conformità in due parti:

- **AWS è responsabile della sicurezza del cloud.** Riguarda l'infrastruttura che esegue tutti i servizi AWS: le strutture, gli host fisici, la rete, il livello di virtualizzazione e il software che esegue le parti gestite di ciascun servizio.
- **Il cliente è responsabile della sicurezza nel cloud.** Riguarda ciò che il cliente inserisce in AWS e il modo in cui lo configura: i suoi dati, le impostazioni di identità e accesso, i sistemi operativi che gestisce, le regole di rete, il codice applicativo e le scelte di crittografia.

Il modello riduce il lavoro del cliente, perché AWS si fa carico dei livelli fisici e infrastrutturali. Non elimina il lavoro del cliente. Un bucket configurato male è un problema del cliente anche se gira su hardware AWS.

### Che cosa copre AWS

- **Sicurezza fisica** dei data center: controllo degli accessi, guardie, telecamere, controlli ambientali.
- **Hardware e infrastruttura**: server, dispositivi di storage, apparecchiature di rete, e la loro manutenzione e dismissione.
- **Infrastruttura globale**: Region, Availability Zone e edge location.
- **Livello di virtualizzazione**: l'hypervisor che separa le istanze di un cliente da quelle di un altro.
- **Software dei servizi gestiti**: per esempio l'applicazione delle patch al motore del database su Amazon RDS o il runtime su AWS Lambda.

### Che cosa copre il cliente

- **Dati del cliente**: che cosa viene memorizzato, chi può leggerlo e se è crittografato.
- **Gestione di identità e accessi**: utenti, ruoli, policy, MFA.
- **Sistemi operativi guest** e software sulle istanze che gestisce, comprese le patch.
- **Configurazione di rete e firewall**: security group, network ACL, route.
- **Scelte di crittografia lato client e lato server**, e protezione del traffico di rete.

### Il confine si sposta con il servizio

Più AWS gestisce, più dello stack si fa carico. La parte del cliente non scende mai a zero.

| Servizio | Gestisce AWS | Gestisce il cliente |
|---|---|---|
| **Amazon EC2** (infrastruttura come servizio) | Host fisico, hypervisor, rete | Patch del sistema operativo guest, software installato, security group, IAM, dati |
| **Amazon RDS** (database gestito) | Host, sistema operativo, patch del motore del database, backup automatici | Utenti e permessi del database, accesso di rete, impostazioni di crittografia, dati |
| **AWS Lambda** (serverless) | Server, sistema operativo, patch del runtime, scalabilità | Codice della funzione, permessi della funzione, dati che tratta |
| **Amazon S3** (storage a oggetti) | Infrastruttura di storage, durabilità | Policy del bucket, impostazioni di Block Public Access, scelta della crittografia, dati |

### Controlli condivisi

Alcuni controlli hanno una parte per ciascun lato. AWS li chiama controlli condivisi:

- **Gestione delle patch**: AWS applica le patch all'infrastruttura; il cliente applica le patch ai sistemi operativi guest e alle applicazioni.
- **Gestione della configurazione**: AWS configura i propri dispositivi infrastrutturali; il cliente configura i sistemi operativi, i database e le applicazioni.
- **Consapevolezza e formazione**: AWS forma i propri dipendenti; il cliente forma i propri.

Esistono anche i **controlli ereditati**, che il cliente riceve interamente da AWS, come i controlli fisici e ambientali. Il cliente non verifica le serrature delle porte del data center; per questi si affida ai report di conformità di AWS.

### Sempre del cliente

Qualunque sia il servizio, tre cose restano al cliente: i **dati**, chi ha **accesso** ad essi, e la decisione di **crittografarli** quando il servizio offre la scelta. È il modo più breve per ricordare il modello.

## Come funziona nella pratica

Il responsabile della sicurezza scrive le risposte per il revisore sotto forma di matrice delle responsabilità.

```text
Responsibility matrix: statements platform

Control                         EC2 web tier   RDS database   S3 statements
Physical datacenter security    AWS            AWS            AWS
Host hardware and hypervisor    AWS            AWS            AWS
Operating system patching       Startup        AWS            n/a
Database engine patching        n/a            AWS            n/a
Maintenance window choice       n/a            Startup        n/a
Network rules (security groups) Startup        Startup        n/a
Public access to data           Startup        Startup        Startup
Encryption at rest setting      Startup        Startup        Startup
IAM users, roles, MFA           Startup        Startup        Startup
Data classification             Startup        Startup        Startup
```

### Rispondere alle tre domande

1. **Patch del sistema operativo EC2**: la startup. Usa una baseline di patch automatica e una finestra di modifica settimanale, e conserva il report come prova.
2. **Patch del motore RDS**: AWS le applica nella finestra di manutenzione che la startup sceglie. La parte della startup consiste nello scegliere la finestra e nel mantenere supportata la versione del motore.
3. **Accesso al bucket S3**: la startup. Block Public Access è attivo a livello di account, e la policy del bucket consente letture solo dal ruolo applicativo delle dichiarazioni.

### Verificare l'impostazione di S3

La console S3 mostra Block Public Access a livello di account e di bucket. Dalla CLI il responsabile acquisisce l'impostazione dell'account per la cartella delle prove:

```text
aws s3control get-public-access-block --account-id 111122223333
```

L'output mostra quattro impostazioni, tutte su true. Attivarle è una decisione del cliente, ed è il modello di responsabilità condivisa in un solo comando.

### Usare le prove AWS per i controlli AWS

Per la parte AWS della matrice, il responsabile scarica dalla AWS Artifact i report di conformità AWS pertinenti e li allega. Il revisore li accetta per i controlli fisici e infrastrutturali, che sono ereditati da AWS.

## Errori comuni

- **Pensare che AWS applichi le patch ai sistemi operativi guest di EC2.** Su EC2, il sistema operativo è del cliente. AWS applica le patch solo all'host e all'hypervisor.
- **Pensare che un servizio gestito sposti la responsabilità dei dati su AWS.** Dati, accesso e scelte di crittografia restano al cliente in ogni servizio.
- **Trattare l'accesso pubblico a S3 come un'impostazione di AWS.** Le policy del bucket e Block Public Access sono configurazioni del cliente.
- **Dimenticare i controlli condivisi.** Patch, configurazione e formazione hanno ciascuna una parte AWS e una parte del cliente.
- **Presumere che la divisione sia uguale per ogni servizio.** Il confine si sposta: EC2 lascia più lavoro al cliente rispetto a RDS, e RDS più di Lambda.

## Focus sull'esame

- Assegnare un compito ad AWS o al cliente, per esempio la sicurezza fisica ad AWS e le regole dei security group al cliente.
- Spiegare come si sposta la responsabilità tra EC2, RDS, Lambda e S3.
- Riconoscere i controlli condivisi come la gestione delle patch e la gestione della configurazione.
- Sapere che i dati del cliente, IAM e le scelte di crittografia restano sempre al cliente.
- Usare correttamente le espressioni sicurezza del cloud e sicurezza nel cloud.

## Riepilogo

- AWS protegge il cloud: strutture, hardware, rete, hypervisor e software dei servizi gestiti.
- Il cliente protegge ciò che inserisce nel cloud: dati, identità, configurazione, sistema operativo guest e codice.
- Più il servizio è gestito, più AWS si fa carico, ma mai dei dati del cliente o delle decisioni sugli accessi.
- Gestione delle patch, gestione della configurazione e formazione sono controlli condivisi.
- I report di conformità AWS in AWS Artifact coprono i controlli che i clienti ereditano da AWS.
