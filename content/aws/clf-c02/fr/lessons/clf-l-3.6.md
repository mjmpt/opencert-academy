---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: fr
title: "Stockage sur AWS : classes S3, EBS, EFS, FSx et sauvegardes"
summary: "Choisir entre stockage objet, bloc et fichiers, appliquer des transitions S3 sans confondre rétention et sauvegarde, puis vérifier les réglages avec des lectures AWS CLI sans modifier le bucket."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Plan de sortie du serveur et conservation juridique sur dix ans
Un cabinet ferme sa salle serveur. Les contrats numérisés sont souvent consultés pendant les 30 premiers jours, moins souvent ensuite, mais doivent être conservés dix ans. La base documentaire utilise un disque persistant, les équipes Windows ont besoin d’un partage SMB lié à Active Directory, et deux agences veulent garder localement les fichiers récents malgré une liaison lente. Le ticket demande un service adapté à chaque usage, une règle de transition vérifiable et un plan de sauvegarde avec restauration testée.
:::

## Stockage objet, bloc et fichiers sur AWS

| Catégorie | Service AWS | Accès et portée | Usage du cabinet |
|---|---|---|---|
| **Objet** | **Amazon S3** | API HTTPS, bucket et clés d’objet | Contrats numérisés, archives et sauvegardes |
| **Bloc persistant** | **Amazon EBS** | Volume rattaché à EC2 dans la même AZ | Disque gp3 de la base documentaire |
| **Bloc temporaire** | **EC2 Instance Store** | Disque local à l’hôte | Cache ou espace de travail jetable ; données perdues à l’arrêt ou à la résiliation |
| **Fichiers Linux** | **Amazon EFS** | NFS partagé entre plusieurs instances | Contenu applicatif Linux accessible dans plusieurs AZ |
| **Fichiers Windows** | **Amazon FSx** | FSx for Windows File Server, SMB et Active Directory | Partages qui conservent les permissions Windows |
| **Cache hybride** | **AWS Storage Gateway** | S3 File Gateway présente S3 en partage SMB/NFS avec cache local | Agences raccordées par liaison lente |
| **Sauvegarde centralisée** | **AWS Backup** | Plans, coffres et points de restauration pour les services pris en charge | Sauvegarde quotidienne ciblée par `backup=daily` |

Un volume EBS standard est limité à une AZ et ne devient pas un partage multi-clients. Les [volumes EBS Multi-AZ](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) pris en charge répliquent les données de façon synchrone vers un standby dans une autre AZ ; celui-ci ne sert pas de lectures ou d’écritures avant un basculement. Pour un système de fichiers Linux partagé, évaluez EFS. Pour SMB et les ACL Windows intégrées à Active Directory, évaluez FSx for Windows File Server.

## Choisir une classe de stockage Amazon S3

| Classe | Profil d’accès | Délai de récupération et point à vérifier |
|---|---|---|
| **S3 Standard** | Données consultées fréquemment | Accès en millisecondes, adaptée aux nouveaux scans actifs |
| **S3 Intelligent-Tiering** | Accès inconnu ou changeant | Déplace automatiquement les objets selon leur usage ; frais de surveillance et options de niveaux à examiner |
| **S3 Standard-IA** | Accès peu fréquent avec lecture immédiate | Millisecondes ; frais de récupération et durée minimale à intégrer au coût |
| **S3 One Zone-IA** | Données peu fréquentes et recréables | Une seule AZ, donc pas l’unique copie d’un contrat irremplaçable |
| **S3 Express One Zone** | Accès très fréquent à latence très faible | Classe haute performance dans une AZ |
| **S3 Glacier Instant Retrieval** | Archive consultée environ chaque trimestre, immédiate | Millisecondes, avec coûts de récupération à comparer |
| **S3 Glacier Flexible Retrieval** | Archive rarement lue | Récupération en minutes ou heures selon l’option |
| **S3 Glacier Deep Archive** | Conservation longue avec délai de plusieurs heures acceptable | Coût de stockage le plus bas, pas un accès instantané |

Le meilleur tarif de stockage n’est pas à lui seul un bon choix. Les avocats qui doivent lire un contrat le jour même ne peuvent pas dépendre d’une restauration qui prend des heures. One Zone-IA convient uniquement à une donnée que l’équipe peut recréer et dont le risque d’une seule AZ est accepté. Pour un accès imprévisible, Intelligent-Tiering peut réduire les déplacements manuels, mais l’équipe doit quand même vérifier les frais et les options activées.

## Automatiser le vieillissement des contrats avec S3 Lifecycle

Les règles S3 Lifecycle peuvent faire transiter des objets vers d’autres classes ou les rendre admissibles à l’expiration, selon un filtre et l’âge de l’objet. Cet exemple ne définit que des transitions pour le préfixe `scans/`. Il ne définit aucune suppression automatique. Avant d’ajouter une expiration, le propriétaire des dossiers doit confirmer le point de départ de la conservation, les obligations de retenue et le processus de libération. Pour protéger une version contre la suppression, évaluez [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) et ses contrôles au niveau de la version.

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

La configuration ci-dessus est un exemple de transitions. Elle ne constitue pas un plan de restauration, une preuve de sauvegarde AWS Backup, ni une instruction de suppression après dix ans. Une politique de production doit cibler le préfixe ou les tags approuvés et reprendre exactement le calendrier juridique. Dans un bucket versionné, examinez aussi les actions sur les versions actuelles et non actuelles : une règle d’expiration mal comprise peut laisser d’anciennes versions en place ou les rendre indisponibles trop tôt.

## Lire les contrôles de stockage sans modifier le bucket

Le ticket demande une preuve que le versioning et les règles Lifecycle sont configurés. Commencez par des requêtes en lecture seule. Le bucket et les réponses ci-dessous sont des fixtures de formation simulées, et non un bucket client. La première lecture récupère seulement l’état du versioning. La seconde affiche l’identifiant, l’état, le préfixe et la transition de la règle afin que l’équipe compare la configuration au ticket.

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "Inspecter les preuves de versioning et de cycle de vie",
  "prompt": "Vérifiez l’état du versioning du bucket d’archive de formation, puis inspectez sa transition de cycle de vie. N’écrivez rien, ne supprimez rien et ne modifiez pas la configuration du bucket.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "Contrôle en lecture seule du stockage AWS CloudShell",
  "envBadge": "Simulation locale de formation",
  "welcome": "Exemple d’archive de formation. Bucket : oca-training-archive-example. Cette simulation n’envoie aucune requête AWS et ne change aucun état du bucket.",
  "helpText": "L’étape 1 lit le versioning. L’étape 2 lit les règles de cycle de vie. Une règle de transition ne prouve pas qu’une sauvegarde ou une restauration a réussi.",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "Étape 1 : récupérez le champ Status du versioning pour ce bucket de formation exact.",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "La réponse simulée indique que le versioning est activé. Il peut conserver les anciennes versions d’un objet après remplacement, mais cela ne prouve ni qu’une restauration a été testée ni qu’une sauvegarde distincte existe.",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "Le ticket demande une preuve en lecture seule. Ne modifiez pas la configuration du versioning du bucket."
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "Conservez le bucket de formation exact, la projection d’état et la Région indiqués dans l’indice."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Le versioning est la première étape active. Lisez son état avant d’inspecter la règle de cycle de vie."
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "Étape 2 : après le contrôle du versioning, listez l’ID, l’état, le préfixe et la transition de la règle de cycle de vie configurée pour le même bucket.",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "La règle simulée vise le préfixe logs/ et fait passer les objets correspondants après 90 jours. Avant toute modification, vérifiez que le préfixe et le délai correspondent à la politique de conservation approuvée.",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "La lecture du versioning est terminée. Poursuivez avec la lecture du cycle de vie pour le même bucket de formation."
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "Cet exercice est une inspection, pas une modification. Utilisez l’opération get pour lire la règle actuelle."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Conservez le bucket exact, la projection du préfixe et le format de sortie afin de comparer la règle au ticket."
        }
      ]
    }
  ]
}
```

La réponse du premier contrôle indique `Enabled`. Cela peut permettre de retrouver une ancienne version après remplacement d’une clé, mais ne prouve pas qu’une restauration a été essayée ni qu’une sauvegarde indépendante existe. La deuxième réponse montre une règle active pour `logs/`, avec transition vers `GLACIER` après 90 jours. Cette règle ne vise pas le préfixe `scans/` des contrats. Elle ne constitue donc pas une preuve que le plan de conservation des contrats est correctement appliqué.

Une transition Lifecycle n’est pas un travail de sauvegarde terminé. AWS Backup gère des plans et des recovery points pour les ressources prises en charge ; versioning conserve des versions d’objets suivant la configuration du bucket. Pour tester une restauration, sélectionnez un point de récupération approuvé, restaurez vers un emplacement isolé, vérifiez un fichier et ses permissions, puis mesurez le temps de reprise. Ne remplacez pas le bucket des contrats en production pour un essai.
S3 Object Lock protège des versions d’objet individuelles dans un bucket avec versioning. Une rétention par défaut du bucket s’applique aux nouvelles versions créées pendant que cette configuration est active ; elle ne transforme pas un préfixe ou un dossier en objet verrouillé. Une legal hold sur une version reste active jusqu’à sa levée, sans date de fin automatique. En mode Governance, un principal disposant de la permission de contournement peut modifier ou retirer la protection. En mode Compliance, la version protégée ne peut pas être supprimée ou raccourcie avant l’échéance, même par le root du compte. Le verrouillage d’une version n’empêche pas à lui seul la création d’une nouvelle version sous la même clé ou d’un delete marker. Le propriétaire juridique doit donc vérifier la version concernée, la date `retain-until` et les permissions, au lieu de conclure qu’un objet nommé est immuable.

Pour le cabinet, validez la classe et le délai de récupération par rapport au besoin juridique avant de réduire le coût. Standard peut convenir au premier mois. Standard-IA peut être envisagé lorsque les lectures deviennent rares, avec les frais et durées minimales de stockage pris en compte. Deep Archive convient seulement si le délai de restauration de plusieurs heures est acceptable. Documentez le propriétaire ayant approuvé le calendrier, le préfixe ciblé, l’heure d’évaluation, et l’emplacement isolé où le test de récupération sera effectué.

:::predict Avant de vérifier : quinze instances EC2 Windows doivent monter en même temps un système de fichiers SMB avec permissions Active Directory. Le cabinet cherche aussi une classe S3 pour des accès totalement imprévisibles. Quels deux services exacts choisissez-vous ?
**Amazon FSx for Windows File Server** fournit le partage SMB et l’intégration Active Directory. **Amazon S3 Intelligent-Tiering** déplace les objets entre niveaux d’accès lorsque le profil change. EFS vise le NFS Linux, et One Zone-IA n’est pas une classe adaptée à l’unique copie d’un contrat important.
:::

:::warning Pièges d’examen sur le stockage AWS
- EC2 Instance Store est temporaire ; utilisez EBS pour un disque persistant.
- EFS sert des systèmes de fichiers NFS Linux. Pour les partages Windows SMB/AD, choisissez FSx for Windows File Server.
- One Zone-IA ne stocke les données que dans une AZ ; réservez-la aux données recréables.
- Glacier Deep Archive implique une restauration de plusieurs heures. Pour un accès d’archive immédiat, comparez Glacier Instant Retrieval.
- Une transition Lifecycle ne prouve ni une sauvegarde réussie ni une restauration testée ; contrôlez séparément la politique de conservation des versions.
:::

:::exam-lens CLF-C02 Domaine 3 (clf-3.6)
Distinguez S3 objet, EBS bloc persistant, Instance Store temporaire, EFS NFS Linux et FSx pour SMB/AD Windows. Choisissez une classe S3 selon la fréquence d’accès, les frais et le délai de récupération. S3 Lifecycle effectue des transitions et peut appliquer des expirations configurées ; vérifiez le filtre, l’âge et l’interaction avec le versioning. Storage Gateway relie un site au stockage cloud et AWS Backup centralise des plans et points de restauration. Une classe de stockage, des versions d’objet et une sauvegarde répondent à des besoins différents.
:::
