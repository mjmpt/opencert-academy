---
id: clf-l-2.3
exam: clf-c02
lang: it
title: "Gestione degli accessi: utenti IAM, ruoli, policy, utente root e IAM Identity Center"
summary: "Chi può fare che cosa in un account AWS, perché l'utente root resta protetto, come funzionano policy, ruoli e privilegio minimo, e dove si collocano IAM Identity Center e Secrets Manager."
---

## Scenario

Un'agenzia di marketing ha aperto il suo account AWS due anni fa con l'indirizzo e-mail del fondatore. Tutti accedono ancora come utente root con una password condivisa. La chiave di accesso per uno script di reportistica notturno è incollata in un documento condiviso, e un collaboratore uscito in primavera conosce ancora la password. Un cliente ha fissato una verifica di sicurezza per il mese prossimo. Il nuovo responsabile IT riceve un ticket: "Sistemate gli accessi prima della verifica. Nessuno usa root, ognuno ha un accesso personale, e lo script smette di usare una chiave memorizzata."

## Cosa è necessario sapere

### L'utente root

L'indirizzo e-mail e la password usati per creare l'account appartengono all'**utente root**. Ha accesso completo a tutti i servizi e le risorse dell'account, e le policy IAM dell'account non possono limitarlo. Proprio per questo potere, AWS raccomanda di:

- Proteggere l'utente root con **MFA**. AWS impone l'MFA per gli utenti root, ma è compito del cliente registrare e custodire il dispositivo.
- Non creare chiavi di accesso per l'utente root.
- Usarlo solo per le attività che lo richiedono, e usare altre identità per il lavoro quotidiano.

Le attività che richiedono root includono la modifica dell'indirizzo e-mail o della password di root, la chiusura dell'account, il ripristino dei permessi quando l'unico amministratore IAM si è bloccato fuori, e la modifica di una policy di bucket S3 che nega tutti i principal. La documentazione IAM riporta l'elenco completo.

### I componenti di IAM

**AWS Identity and Access Management (IAM)** controlla chi può accedere (autenticazione) e che cosa può fare (autorizzazione).

| Elemento | Che cos'è | A che cosa serve |
|---|---|---|
| **Utente IAM** | Un'identità con credenziali a lungo termine in un account | Casi rari che non possono usare la federazione o i ruoli |
| **Gruppo IAM** | Un insieme di utenti che condividono policy | Concedere gli stessi permessi a più utenti |
| **Ruolo IAM** | Un'identità che qualcuno o qualcosa assume, con credenziali temporanee | Carichi di lavoro su AWS, accesso tra account, personale federato |
| **Policy IAM** | Un documento JSON che consente o nega azioni su risorse | Definire i permessi |

### Come funzionano le policy

Una policy contiene dichiarazioni. Ogni dichiarazione ha un **Effect** (Allow o Deny), **Action** (come `s3:GetObject`), **Resource** (come un bucket) e, facoltativamente, **Condition**. Le richieste sono negate per impostazione predefinita. Un Allow esplicito concede l'accesso, e un Deny esplicito prevale sempre su un Allow.

Le **policy gestite da AWS** sono scritte e aggiornate da AWS per le funzioni lavorative più comuni. Le **policy gestite dal cliente** sono quelle del cliente e possono essere più precise. Si inizia con le policy gestite per partire, poi si passa a policy gestite dal cliente che concedono solo ciò che serve.

### Buone pratiche che l'esame verifica

- **Privilegio minimo**: concedere solo i permessi che un'attività richiede, poi affinarli con i dati di accesso.
- **Credenziali temporanee**: le persone accedono tramite federazione, i carichi di lavoro usano ruoli. Un'istanza EC2 o una funzione Lambda ricevono un ruolo IAM invece di una chiave di accesso memorizzata.
- **MFA** per ogni persona con accesso alla console, e soprattutto per root.
- **Eliminare ciò che non si usa**: utenti, ruoli, chiavi e permessi. IAM mostra le informazioni sull'ultimo utilizzo per aiutare.
- **Usare le condizioni** per aggiungere protezioni, come richiedere l'MFA o una specifica rete.

### IAM Identity Center

**AWS IAM Identity Center** è il modo consigliato per dare al personale l'accesso a molti account e applicazioni AWS. Gli utenti accedono una sola volta, usando la directory di Identity Center o un provider di identità esterno come Microsoft Entra ID od Okta. I **set di autorizzazioni** definiscono che cosa un utente può fare in ciascun account, e Identity Center crea i ruoli corrispondenti. Quando qualcuno lascia l'azienda, disabilitarlo nel provider di identità rimuove l'accesso ovunque.

### Segreti e chiavi

**AWS Secrets Manager** memorizza segreti come password di database e chiavi API, controlla chi può leggerli con IAM e può **ruotarli** automaticamente. **AWS Systems Manager Parameter Store** memorizza valori di configurazione e segreti più semplici. Le applicazioni recuperano il segreto in fase di esecuzione, quindi non si trova mai nel codice o in un documento condiviso.

### Confrontare i modi di concedere l'accesso

| Esigenza | Scelta migliore |
|---|---|
| Accesso del personale a più account con un solo accesso | IAM Identity Center con set di autorizzazioni |
| Un'istanza EC2 che legge da S3 | Ruolo IAM collegato all'istanza |
| Un account partner che legge un solo bucket | Ruolo IAM tra account o policy del bucket |
| Uno strumento di terze parti che non può usare ruoli | Utente IAM con policy ristretta e chiavi ruotate, come ultima risorsa |

## Come funziona nella pratica

Il responsabile IT pianifica la correzione come un'unica modifica in quattro passaggi.

```text
Modifica: pulizia degli accessi AWS (account agenzia 111122223333)

Passo 1  Utente root
        Cambiare la password, registrare il dispositivo MFA, eliminare eventuali chiavi di accesso root
        Conservare i dati di recupero nella cassaforte aziendale, non in un documento condiviso
Passo 2  Accesso del personale
        Attivare IAM Identity Center, collegare il provider di identità aziendale
        Set di autorizzazioni: AdminAccess (2 persone), PowerUser (sviluppatori), ReadOnly (account manager)
Passo 3  Script di reportistica
        Spostare lo script in una funzione Lambda con un ruolo IAM
        Policy del ruolo: leggere un bucket S3, scrivere in un bucket dei report
        Eliminare la vecchia chiave di accesso
Passo 4  Verifica
        Report delle credenziali IAM, rimuovere utenti e chiavi non usati
```

### Una policy a privilegio minimo per lo script

```text
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::agency-campaign-data/*"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Resource": "arn:aws:s3:::agency-reports/*"
    }
  ]
}
```

Il ruolo può leggere un bucket e scrivere in un altro. Nient'altro è consentito, perché tutto ciò che non è consentito viene negato per impostazione predefinita.

### Verificare il risultato

La dashboard della console IAM mostra le raccomandazioni di sicurezza, come l'MFA per root. Dalla CLI:

```text
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

Il riepilogo conta utenti, ruoli e dispositivi MFA. Il report delle credenziali elenca ogni utente con l'età della password e delle chiavi e l'ultimo utilizzo, e va nel pacchetto di prove per il cliente.

## Errori comuni

- **Usare root per il lavoro quotidiano.** Root non può essere limitato dalle policy IAM. Lo protegga con l'MFA e lo usi solo per le attività riservate a root.
- **Memorizzare chiavi di accesso su istanze o nel codice.** Colleghi un ruolo e lasci che AWS fornisca credenziali temporanee.
- **Concedere AdministratorAccess per andare più in fretta.** Parta dal privilegio minimo e aggiunga permessi quando nasce un'esigenza reale.
- **Pensare che un Allow prevalga su un Deny.** Un Deny esplicito prevale sempre.
- **Creare utenti IAM in ogni account per ogni persona.** Usi IAM Identity Center per un accesso centralizzato tra account.

## Focus sull'esame

- Spiegare perché l'utente root va protetto con MFA e riservato alle attività di root.
- Distinguere utenti, gruppi, ruoli e policy IAM, e scegliere un ruolo per i carichi di lavoro.
- Applicare il privilegio minimo e riconoscere le regole di negazione predefinita e di Deny esplicito.
- Scegliere IAM Identity Center per il single sign-on del personale tra account.
- Scegliere Secrets Manager per memorizzare e ruotare le credenziali.

## Riepilogo

- L'utente root ha accesso completo e non limitabile; va protetto con MFA ed è da evitare l'uso quotidiano.
- Utenti, gruppi, ruoli e policy IAM definiscono chi può fare che cosa; i ruoli danno credenziali temporanee.
- Le richieste sono negate per impostazione predefinita, Allow concede, un Deny esplicito prevale sempre.
- IAM Identity Center dà al personale un unico accesso a molti account tramite set di autorizzazioni.
- Secrets Manager memorizza e ruota i segreti, che così non stanno mai nel codice o nei documenti.
