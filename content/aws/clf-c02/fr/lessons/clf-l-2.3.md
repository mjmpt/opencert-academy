---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: fr
title: "Gestion des accès : utilisateurs IAM, rôles, politiques, utilisateur root et IAM Identity Center"
summary: "Qui peut faire quoi dans un compte AWS, pourquoi l'utilisateur root reste sous clé, comment fonctionnent les politiques, les rôles et le moindre privilège, et la place d'IAM Identity Center et de Secrets Manager."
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

:::brief Remédiation des accès avant audit
Une agence de marketing utilise encore l’utilisateur root avec un mot de passe partagé. Une clé d’accès du script de reporting est enregistrée dans un document partagé, et un prestataire parti depuis plusieurs mois peut encore se connecter. Avant l’audit, le responsable doit attribuer des identités nominatives, déplacer le script vers un rôle aux permissions minimales et retirer l’ancien accès selon le processus de révocation documenté.
:::

## Ce qu'il faut savoir

### L'utilisateur root

L'adresse e-mail et le mot de passe utilisés pour créer le compte appartiennent à l'**utilisateur root**. Il a un accès complet à tous les services et ressources du compte, et les politiques IAM du compte ne peuvent pas le restreindre. Du fait de ce pouvoir, AWS recommande :

- Protéger l'utilisateur root avec la **MFA**. AWS impose la MFA pour les utilisateurs root, mais vous devez tout de même enregistrer et protéger le dispositif.
- Ne pas créer de clés d'accès pour l'utilisateur root.
- Ne l'utiliser que pour les tâches qui l'exigent, et utiliser d'autres identités pour le travail courant.

Les tâches qui exigent root incluent la modification de l'adresse e-mail ou du mot de passe root, la fermeture du compte, la restauration des permissions lorsque le seul administrateur IAM s'est verrouillé dehors, et la modification d'une politique de bucket S3 qui refuse tous les principals. La documentation IAM tient la liste complète.

### Les briques d'IAM

**AWS Identity and Access Management (IAM)** contrôle qui peut ouvrir une session (authentification) et ce qu'il peut faire (autorisation).

| Élément | Ce que c'est | Usage |
|---|---|---|
| **Utilisateur IAM** | Une identité avec des identifiants de longue durée dans un compte | Cas rares qui ne peuvent pas utiliser la fédération ou les rôles |
| **Groupe IAM** | Un ensemble d'utilisateurs qui partagent des politiques | Accorder les mêmes permissions à plusieurs utilisateurs |
| **Rôle IAM** | Une identité qu'une personne ou un service endosse, avec des identifiants temporaires | Charges de travail sur AWS, accès entre comptes, collaborateurs fédérés |
| **Politique IAM** | Un document JSON qui autorise ou refuse des actions sur des ressources | Définir les permissions |

### Le fonctionnement des politiques

Une politique contient des instructions. Chaque instruction comporte un **Effect** (Allow ou Deny), des **Actions** (comme `s3:GetObject`), des **Resources** (comme un bucket) et des **Conditions** facultatives. Par défaut, les requêtes sont refusées. Un Allow explicite accorde l'accès, et un Deny explicite l'emporte toujours sur un Allow.

Les **politiques gérées par AWS** sont rédigées et mises à jour par AWS pour les fonctions professionnelles courantes. Les **politiques gérées par le client** sont les vôtres et peuvent être plus précises. Commencez par les politiques gérées par AWS pour démarrer, puis passez à des politiques gérées par le client qui n'accordent que le nécessaire.

### Bonnes pratiques testées à l'examen

- **Moindre privilège** : n'accorder que les permissions qu'une tâche exige, puis affiner à partir des données d'accès.
- **Identifiants temporaires** : les personnes ouvrent une session par fédération, les charges de travail utilisent des rôles. Une instance EC2 ou une fonction Lambda reçoit un rôle IAM au lieu d'une clé d'accès stockée.
- **MFA** pour chaque personne qui a un accès à la console, et surtout pour root.
- **Supprimer ce qui n'est pas utilisé** : utilisateurs, rôles, clés et permissions. IAM affiche des informations de dernière utilisation pour aider.
- **Utiliser des conditions** pour ajouter des garde-fous, comme exiger la MFA ou un réseau précis.

### IAM Identity Center

**AWS IAM Identity Center** est la méthode recommandée pour donner aux collaborateurs accès à de nombreux comptes AWS et applications. Les utilisateurs ouvrent une session une seule fois, avec l'annuaire d'Identity Center ou avec un fournisseur d'identité externe comme Microsoft Entra ID ou Okta. Les **ensembles d'autorisations** définissent ce qu'un utilisateur peut faire dans chaque compte, et Identity Center crée les rôles correspondants. Lorsqu'une personne quitte l'entreprise, sa désactivation dans le fournisseur d'identité supprime son accès partout.

### Secrets et clés

**AWS Secrets Manager** stocke des secrets comme des mots de passe de base de données et des clés d'API, contrôle qui peut les lire avec IAM, et peut les **faire tourner** (rotation) automatiquement. **AWS Systems Manager Parameter Store** stocke des valeurs de configuration et des secrets plus simples. Les applications récupèrent le secret à l'exécution, si bien qu'il ne se trouve jamais dans le code ni dans un document partagé.

### Comparer les façons d'accorder un accès

| Besoin | Meilleur choix |
|---|---|
| Accès du personnel à plusieurs comptes avec une seule session | IAM Identity Center avec des ensembles d'autorisations |
| Une instance EC2 qui lit depuis S3 | Rôle IAM attaché à l'instance |
| Un compte partenaire qui lit un seul bucket | Rôle IAM entre comptes ou politique de bucket |
| Un outil tiers qui ne peut pas utiliser de rôles | Utilisateur IAM avec une politique étroite et des clés renouvelées, en dernier recours |

## Lab interactif : appliquer l’évaluation IAM au moindre privilège

Le rôle `reporting_lambda_role` commence avec une ancienne autorisation de suppression. Activez uniquement les règles nécessaires : lecture de l’objet d’entrée `campaigns/q4.csv`, écriture de `reports/q4.csv`, refus de supprimer l’entrée et absence d’autorisation `s3:ListBucket`. Ce lab évalue des demandes sur un seul rôle. Il ne simule pas les conditions, permissions boundaries, politiques d’organisation ni bucket policies.

```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "Évaluation IAM : permissions minimales et refus explicite",
  "prompt": "Activez les règles minimales pour que le rôle Lambda lise campaigns/q4.csv et écrive reports/q4.csv, sans pouvoir supprimer le fichier source ni lister le bucket.",
  "trademark": "Simulated AWS IAM policy exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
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
      "label": "Le rôle Lambda lit agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "Un Allow explicite autorise la lecture de l’objet source désigné."
    },
    {
      "label": "Le rôle Lambda écrit dans agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "Activez iam-lambda-write-reports pour autoriser l’écriture des rapports terminés."
    },
    {
      "label": "Le rôle Lambda tente s3:DeleteObject sur agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "Activez iam-explicit-deny-delete-campaign ou désactivez l’ancien Allow : un Deny explicite l’emporte toujours sur un Allow."
    },
    {
      "label": "Le rôle Lambda tente de lister le bucket source",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "Le traitement lit une clé connue. Aucune règle n’accorde l’action bucket-level ListBucket."
    }
  ]
}
```

## Écrire une identity policy S3 limitée

Consultez les [exemples AWS de policies d’identité Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) pour associer chaque action au bon type de ressource. La fonction reçoit les deux clés depuis la configuration du travail. Elle n’a pas besoin de parcourir les buckets. Chaque action utilise l’ARN de l’objet nommé ; aucune action ListBucket ni wildcard n’est nécessaire. L’exemple suppose un compte unique et des objets ordinaires sans permission KMS supplémentaire.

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

Attachez ces permissions au rôle d’exécution. Séparément, sa trust policy autorise le service Lambda à l’endosser. Cette relation répond à « qui peut obtenir le rôle ? » ; la permission policy répond à « que peut faire le rôle ? ». Retirez l’ancien droit de suppression s’il n’est plus requis. Pendant la transition, un Deny explicite limité à la clé source l’emporte sur un Allow correspondant. Testez aussi la liste du bucket et la lecture d’un objet non lié pour prouver que l’accès reste limité.

## Auditer les identifiants de compte avec IAM Credential Report

Après la migration du script, un opérateur autorisé peut récupérer un rapport récent selon la [procédure AWS de rapport d’identifiants](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html) pour examiner l’état des mots de passe et des clés IAM. La sortie est encodée en Base64 et doit être conservée dans un emplacement d’audit approuvé. Le rapport peut être réutilisé s’il a été généré récemment ; vérifiez son horodatage avant de le considérer comme preuve d’une modification récente. Il ne remplace ni l’examen des affectations IAM Identity Center, ni celui des trust policies, ni celui des bucket policies.

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

## Comparer identity policies, resource policies et trust policies

Une identity policy est attachée à un utilisateur, groupe ou rôle IAM et décrit les requêtes autorisées à cette identité. Une resource policy est attachée à une ressource, comme un bucket S3, et précise quels principaux peuvent y accéder. Une trust policy de rôle indique quel principal peut appeler `sts:AssumeRole` ; elle ne remplace pas la policy de permissions du rôle.

Cette bucket policy fictive du même compte permet au rôle de lire un objet précis et refuse les requêtes S3 sans TLS. Une permission Allow n’annule pas une autre restriction applicable. Un Deny correspondant l’emporte.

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

La trust policy illustrative nomme uniquement le principal de service Lambda. Elle ne contient aucune clé ni aucun mot de passe.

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

La fonction utilise le même compte que les buckets d’exemple. Une permission d’identité permet GetObject sur une clé d’entrée et PutObject sur une clé de rapport, sans ListBucket, suppression ni wildcard. Dans un accès intercompte, le compte de l’identité et le compte de la ressource doivent autoriser l’accès. Pour un contrôle en lecture seule, examinez séparément le rôle, ses policies et la bucket policy. `s3:ListBucket` s’applique à l’ARN du bucket ; GetObject, PutObject et DeleteObject s’appliquent aux ARN d’objets.

IAM Identity Center attribue des permission sets au personnel et fournit une fédération centralisée. Un permission set n’est pas un rôle d’exécution. Lors du départ d’un prestataire, retirez les affectations et appliquez la [procédure de révocation des sessions actives](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html). Désactiver l’identité en amont ne prouve pas qu’une session AWS déjà émise a pris fin. Vérifiez qu’aucune nouvelle session ne peut être obtenue et traitez séparément les sessions déjà actives.

## Pièges courants

- **Utiliser root pour le travail courant.** Les politiques IAM ne peuvent pas limiter root. Protégez-le avec la MFA et n'y recourez que pour les tâches réservées à root.
- **Stocker des clés d'accès sur les instances ou dans le code.** Attachez un rôle et laissez AWS fournir des identifiants temporaires.
- **Accorder AdministratorAccess pour aller plus vite.** Commencez par le moindre privilège et ajoutez des permissions quand un besoin réel apparaît.
- **Croire qu'un Allow l'emporte sur un Deny.** Un Deny explicite l'emporte toujours.
- **Créer des utilisateurs IAM dans chaque compte pour chaque personne.** Utilisez IAM Identity Center pour une ouverture de session centralisée sur tous les comptes.

## Points clés de l'examen

- Expliquer pourquoi l'utilisateur root doit être protégé par la MFA et réservé aux tâches qui l'exigent.
- Distinguer utilisateurs, groupes, rôles et politiques IAM, et choisir un rôle pour les charges de travail.
- Appliquer le moindre privilège et reconnaître les règles de refus par défaut et de refus explicite.
- Choisir IAM Identity Center pour l'authentification unique du personnel sur plusieurs comptes.
- Choisir Secrets Manager pour stocker et faire tourner les identifiants.

## Résumé

- L'utilisateur root a un accès complet et illimité ; protégez-le avec la MFA et évitez son usage quotidien.
- Les utilisateurs, groupes, rôles et politiques IAM définissent qui peut faire quoi ; les rôles fournissent des identifiants temporaires.
- Les requêtes sont refusées par défaut, Allow accorde, et un Deny explicite l'emporte toujours.
- IAM Identity Center donne au personnel une seule session pour de nombreux comptes, grâce aux ensembles d'autorisations.
- Secrets Manager stocke et fait tourner les secrets pour qu'ils ne se trouvent jamais dans le code ou les documents.

:::predict Avant de vérifier : un utilisateur IAM appartient à deux groupes. Le groupe A autorise `s3:*` sur tous les buckets ; le groupe B refuse `s3:DeleteObject` sur `arn:aws:s3:::agency-campaign-data/*`. Peut-il supprimer les objets de ce bucket ?
Non. Un Explicit Deny l’emporte toujours sur un Allow, même si les permissions proviennent de groupes différents.
:::
:::warning Pièges IAM
- Ne placez pas de clés dans le code ou sur une instance EC2 : utilisez un rôle et des identifiants temporaires.
- IAM Identity Center centralise l’accès humain ; un rôle IAM sert notamment aux charges de travail et aux accès intercomptes.
- KMS gère les clés de chiffrement ; Secrets Manager stocke des secrets et peut en configurer la rotation.
:::
:::exam-lens CLF-C02 Domaine 2 (clf-2.3), repères d’examen
Protégez l’utilisateur root avec MFA, aucune clé d’accès et des tâches root uniquement. Appliquez le moindre privilège, distinguez identity policy, resource policy et trust policy, et rappelez-vous qu’un refus explicite l’emporte toujours.
:::
