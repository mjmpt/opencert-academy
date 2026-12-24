---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: it
title: "Gestione degli accessi: utenti IAM, ruoli, policy, utente root e IAM Identity Center"
summary: "Chi può fare cosa in un account AWS, perché l'utente root resta protetto, come funzionano policy, ruoli e minimo privilegio e dove si collocano IAM Identity Center e Secrets Manager."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Bonifica degli accessi prima dell'audit
Un'agenzia di marketing ha creato il proprio account AWS due anni fa con l'email del fondatore, e tutti condividono ancora la password di quell'**utente root**. Uno script notturno di reportistica utilizza una chiave di accesso statica incollata in un documento condiviso, e un ex collaboratore conosce ancora le credenziali. Mettere in sicurezza l'accesso AWS prima della revisione del cliente richiede di proteggere l'utente root, spostare il personale su **AWS IAM Identity Center**, sostituire le chiavi statiche con **ruoli IAM (credenziali temporanee)** e conservare i segreti residui in **AWS Secrets Manager**.
:::

## Componenti chiave di AWS IAM e igiene dell'utente root

- **AWS Account Root User**: è l'identità creata insieme all'account. I suoi permessi non derivano da policy di utenti o ruoli. Protegga le credenziali root, imponga l'MFA per l'accesso root e riservi root solo alle attività che lo richiedono. AWS Organizations può gestire centralmente l'accesso root per gli account membro.
- **IAM Identity Center** (consigliato per il personale): offre single sign-on su più account AWS utilizzando il proprio identity provider (come Microsoft Entra ID o Okta) e **permission sets** che definiscono l'accesso tramite ruoli. In caso di uscita di un collaboratore, rimuova le assegnazioni e segua la procedura di revoca delle sessioni attive quando l'accesso deve terminare prima della scadenza.
- **IAM Roles** (consigliati per workload e accesso tra account): rilasciano automaticamente **credenziali temporanee** a istanze EC2, funzioni Lambda o utenti federati, eliminando chiavi di accesso a lungo termine su server o nel codice.
- **IAM Users & Groups**: identità a lungo termine all'interno di un account; assegni le policy ai **gruppi IAM** anziché direttamente ai singoli utenti ed eviti gli utenti IAM quando è possibile usare federazione o ruoli.
- **IAM policies**: documenti JSON che descrivono richieste consentite o negate. Una statement può specificare `Effect`, `Action`, `Resource` e `Condition`. L'accesso parte da un deny implicito. Un allow applicabile può concedere l'accesso entro i limiti pertinenti. Un deny esplicito corrispondente prevale sempre su qualsiasi allow.
- **AWS Secrets Manager vs Systems Manager Parameter Store**: **Secrets Manager** archivia segreti come credenziali database e supporta la configurazione della rotazione; **Parameter Store** archivia valori di configurazione applicativa e segreti più semplici.

## Laboratorio interattivo: applicare la valutazione least-privilege in AWS IAM

Attivi o disattivi le regole per `reporting_lambda_role`. Si parte con una vecchia regola allow ancora attiva che consente di eliminare un oggetto di campagna. L'esercizio deve terminare con il ruolo in grado di leggere un oggetto di input noto e scrivere un oggetto di output noto, senza poter eliminare l'input né elencare il bucket sorgente. Il laboratorio valuta le statement corrispondenti su un solo ruolo. Non valuta condizioni, permissions boundaries, policy di organizzazione o bucket policy.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "Valutazione Least-Privilege ed Explicit Deny in AWS IAM",
  "prompt": "Attivi le regole minime affinché il ruolo Lambda possa leggere campaigns/q4.csv, scrivere reports/q4.csv e non possa né eliminare l'input né elencare il bucket sorgente.",
  "trademark": "Esercizio simulato sulle policy AWS IAM. Amazon Web Services e AWS sono marchi di Amazon.com, Inc. o delle sue affiliate. OpenCert Academy non è affiliata né approvata da Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "Il ruolo Lambda legge agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "Un Explicit Allow concede accesso in lettura all'oggetto sorgente nel bucket delle campagne."
    },
    {
      "label": "Il ruolo Lambda scrive agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "Attivi iam-lambda-write-reports affinché il ruolo possa scrivere i report completati."
    },
    {
      "label": "Il ruolo Lambda tenta s3:DeleteObject su agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "Attivi iam-explicit-deny-delete-campaign (oppure disattivi il vecchio Allow): un Explicit Deny prevale sempre su qualsiasi Allow."
    },
    {
      "label": "Il ruolo Lambda tenta di elencare il bucket sorgente",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "Il worker legge una chiave nota. Nessuna regola concede l'azione a livello di bucket ListBucket."
    }
  ]
}
```

## Scrivere la policy di identità S3 circoscritta

Utilizzi gli [esempi AWS di policy di identità Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) per identificare il tipo di risorsa per ciascuna azione. Nel ticket di reportistica la funzione Lambda riceve entrambe le chiavi oggetto dalla propria configurazione. Non esplora alcun bucket, quindi conceda accesso solo agli oggetti indicati omettendo le azioni di bucket. Questo esempio presuppone lo stesso account AWS, nomi di bucket fittizi e oggetti ordinari senza permessi KMS aggiuntivi.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

Colleghi permessi come questi al ruolo di esecuzione. Separatamente, la trust policy del ruolo consente al servizio Lambda di assumerlo. La relazione di fiducia risponde a «chi può ottenere le credenziali del ruolo?», mentre la policy dei permessi risponde a «cosa può fare il ruolo con tali credenziali?». Rimuova il vecchio permesso di eliminazione se non serve più. Durante la transizione un deny esplicito mirato su `s3:DeleteObject` prevale su un allow corrispondente.

## Gestire separatamente accesso del personale e sessioni attive

Assegni ad analisti e operatori permission set differenti in base ai compiti nei ticket. Un analista può esaminare i report ma non distribuire la funzione Lambda. Quando un collaboratore termina la collaborazione, rimuova le assegnazioni di ruolo. In caso di incidente attivo, segua la [procedura di revoca delle sessioni attive](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html) di IAM Identity Center: disabilitare l'identità presso l'identity provider non rimuove immediatamente i permessi delle sessioni di ruolo AWS già rilasciate.

Uno sviluppatore non può diventare l'utente root dell'account tramite una policy di identità inventata. Elimini l'uso quotidiano di root spostando il lavoro su ruoli assegnati e proteggendo accesso e ripristino root. Gli amministratori ordinari operano con identità individuali così che CloudTrail attribuisca ogni azione a un principal preciso.

## Verificare le credenziali dell'account con l'IAM Credential Report

Dopo la migrazione dello script di reportistica, segua la [procedura AWS per il credential report](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html) per verificare lo stato dei vecchi utenti e chiavi IAM. Chieda a un operatore autorizzato di generare il report se non ne esiste uno recente. L'esempio seguente scarica un report esistente tramite `GetCredentialReport`.

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

`get-credential-report` restituisce un contenuto CSV codificato in Base64 con stato delle password, MFA e prime due chiavi di accesso per utente IAM. Un report generato nelle ultime quattro ore può essere riutilizzato da AWS; confronti il timestamp con la modifica effettuata. Esamini separatamente le assegnazioni di IAM Identity Center e i segreti gestiti in Secrets Manager.

:::predict Preveda prima di controllare: un utente IAM appartiene a due gruppi IAM. Il gruppo A collega una policy con `Allow s3:*` su tutti i bucket, mentre il gruppo B collega una policy con `Deny s3:DeleteObject` su `arn:aws:s3:::agency-campaign-data/*`. L'utente può eliminare oggetti in `agency-campaign-data`?
**No.** Nella valutazione delle policy AWS IAM un **Explicit Deny prevale SEMPRE su qualsiasi Explicit Allow**, indipendentemente da quale policy o gruppo abbia concesso l'Allow.
:::

:::warning Trappole d'esame comuni su IAM
- **Inserire chiavi di accesso su istanze EC2 o nel codice applicativo**: colleghi un **ruolo IAM** affinché AWS fornisca automaticamente credenziali temporanee a breve durata.
- **Creare utenti IAM duplicati in ogni account per ogni dipendente**: utilizzi **AWS IAM Identity Center** per il SSO centralizzato tra account.
- **Confondere Secrets Manager con KMS**: **AWS KMS** gestisce le chiavi di crittografia; **AWS Secrets Manager** archivia segreti e supporta la rotazione configurata delle credenziali.
:::

:::exam-lens Punti di verifica CLF-C02 Dominio 2 (clf-2.3)
- Protegga l'**utente root** (MFA attivo, zero chiavi di accesso, solo compiti riservati a root).
- Preferisca **credenziali temporanee** (**ruoli IAM** per EC2/Lambda/cross-account; **IAM Identity Center** per SSO del personale).
- Conosca l'ordine di valutazione delle policy: **Implicit Deny predefinito -> Explicit Allow -> Explicit Deny vince SEMPRE**.
- Scelga **AWS Secrets Manager** quando una domanda parla di archiviare e **ruotare automaticamente** credenziali database o segreti API.
:::


## Confrontare policy di identità, policy di risorsa e trust del ruolo

Una policy basata su identità è collegata a un utente, gruppo o ruolo IAM e descrive cosa quella identità può richiedere. Una policy basata su risorsa è collegata a una risorsa, come un bucket S3, e descrive quale principal può utilizzarla e per quali azioni. Un ruolo IAM possiede anche una trust policy: tale policy di risorsa indica quale principal può chiamare `sts:AssumeRole`. La trust policy non è la policy dei permessi del ruolo. Un ruolo necessita prima di un percorso di fiducia consentito per ottenere credenziali temporanee e poi dei permessi per le azioni del servizio.

Una bucket policy è una policy basata su risorsa collegata al bucket. Questa policy fittizia nello stesso account consente al ruolo di leggere l'oggetto di input e nega richieste S3 prive di TLS verso bucket e oggetti.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

La funzione di reportistica opera nello stesso account dei due bucket di esempio. La policy di identità del ruolo consente `s3:GetObject` sulla chiave di input e `s3:PutObject` sulla chiave di report, senza `s3:ListBucket`, eliminazione o wildcard. Una bucket policy può aggiungere una restrizione lato risorsa o un deny esplicito, ma aggiungere un allow non rende il progetto least-privilege se un'altra policy concede un accesso più ampio. Negli scenari cross-account entrambi gli account devono autorizzare l'operazione.

Una trust policy rappresentativa per questa funzione nomina solo il service principal di Lambda e non contiene chiavi o password:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

La policy dei permessi resta la policy di identità su due oggetti vista prima. La statement di trust risponde a «chi può ottenere questo ruolo?», mentre le statement `s3:GetObject` e `s3:PutObject` rispondono a «cosa può fare il ruolo dopo essere stato assunto?». Il proprietario del rilascio dovrebbe verificare ruolo di esecuzione e trust principal prima dei permessi S3.

Per l'ispezione di sola lettura, esamini ruolo, policy gestite collegate e policy di risorsa separatamente. Confronti azioni e ARN esatti: `s3:ListBucket` si applica all'ARN del bucket, mentre `s3:GetObject`, `s3:PutObject` e `s3:DeleteObject` si applicano agli ARN degli oggetti.

Per il personale umano i permission set di IAM Identity Center assegnano l'accesso agli account tramite ruoli e supportano la federazione centralizzata. Un permission set non equivale a un ruolo di esecuzione di un workload. Al termine della collaborazione di un consulente, rimuova le assegnazioni e gestisca le sessioni già attive tramite la procedura documentata di revoca.

Il credential report resta utile per inventariare password e chiavi degli utenti IAM, ma non sostituisce la revisione di IAM Identity Center, del trust del ruolo o delle bucket policy S3. Conservi il report solo in un archivio di audit approvato e non inserisca mai segreti o chiavi reali in lezioni, fixture o ticket.
