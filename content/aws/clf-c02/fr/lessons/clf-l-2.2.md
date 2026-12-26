---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: fr
title: "Sécurité, gouvernance et conformité : Artifact, chiffrement, CloudTrail et Config"
summary: "Où trouver les rapports de conformité d'AWS, comment les données sont chiffrées en transit et au repos avec AWS KMS, et quels services enregistrent l'activité, la configuration et les preuves d'audit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Liste de contrôle PCI DSS annuelle
Un prestataire de paiement prépare son audit PCI DSS et doit fournir trois éléments : une preuve indépendante que l’infrastructure AWS respecte PCI DSS, la preuve que les données de carte sont chiffrées avec des clés contrôlées par le client, puis l’historique de la personne ayant modifié un Security Group le 14 du mois précédent et l’état du groupe avant et après. Chaque question correspond à une source de gouvernance ou d’audit différente.
:::

## Ce qu'il faut savoir

### Documents de conformité : AWS Artifact

**AWS Artifact** fournit, à la demande, le téléchargement des documents de sécurité et de conformité d'AWS, comme les certifications ISO, les attestations PCI DSS et les rapports SOC. Ce sont des rapports d'auditeurs indépendants sur les contrôles qu'AWS exécute. Artifact sert aussi à consulter et à accepter les accords conclus avec AWS pour votre compte ou votre organisation, par exemple un avenant d'associé commercial pour les données de santé. L'accès se fait depuis la console et il est gratuit.

Artifact prouve ce dont **AWS** est responsable. Il ne prouve pas que votre propre configuration est conforme. Vous montrez votre part avec vos propres preuves, ce qui revient au modèle de responsabilité partagée.

### Les programmes de conformité varient selon le service

AWS participe à de nombreux programmes de conformité, et chaque programme liste les services couverts. Avant de placer des données réglementées dans un service, vérifiez que ce service figure dans la liste de ce programme. Un service adapté à des données générales peut ne pas encore être couvert par un référentiel précis dans votre Région.

### Chiffrement en transit et au repos

- **En transit** : les données qui circulent entre les clients et les points de terminaison AWS utilisent TLS. Vous utilisez aussi TLS entre vos propres composants, par exemple entre l'application et la base de données.
- **Au repos** : la plupart des services de stockage et de bases de données d'AWS peuvent chiffrer les données sur disque. Beaucoup le font désormais par défaut. Amazon S3, par exemple, chiffre les nouveaux objets par défaut.

### AWS Key Management Service

**AWS KMS** vous permet de créer et de contrôler les clés qui servent à chiffrer et à signer vos données. Les clés sont protégées par des modules de sécurité matériels et ne quittent jamais KMS en clair. D'autres services, comme Amazon S3, Amazon EBS et Amazon RDS, font appel à KMS pour protéger leurs clés de données.

| Type de clé | Qui la gère | Usage typique |
|---|---|---|
| **Clés détenues par AWS** | AWS, utilisées pour de nombreux comptes | Chiffrement par défaut lorsque vous n'avez pas besoin de voir ou de gérer la clé |
| **Clés gérées par AWS** | AWS, dans votre compte, pour un seul service | Chiffrement avec une clé visible dans votre compte et auditable |
| **Clés gérées par le client** | Vous | Votre propre politique de clé, vos réglages de rotation et la possibilité de désactiver la clé |

Une **politique de clé** définit qui peut utiliser et gérer chaque clé. Pour l'évaluateur, les clés gérées par le client montrent que l'entreprise contrôle l'accès aux clés des données de cartes, et chaque utilisation d'une clé est journalisée dans CloudTrail.

### Enregistrer l'activité, la configuration et les preuves

Plusieurs services répondent à des questions d'audit différentes. Apprenez-les comme un ensemble.

| Service | Répond à la question | Exemple |
|---|---|---|
| **AWS CloudTrail** | Qui a fait quoi, quand, et depuis où ? | L'appel `AuthorizeSecurityGroupIngress` de l'utilisateur dana à 22 h 41 |
| **AWS Config** | À quoi ressemblait cette ressource au fil du temps, et respecte-t-elle mes règles ? | Le groupe de sécurité avant et après, et une règle qui signale le port 22 ouvert à tous |
| **Amazon CloudWatch** | Quelles sont ses performances, et faut-il alerter quelqu'un ? | Métriques, journaux et alarmes de l'API de paiement |
| **AWS Audit Manager** | Comment collecter des preuves et les relier à un référentiel ? | Preuves des contrôles PCI DSS collectées en continu |
| **AWS Security Hub** | Où sont mes constats de sécurité, et comment me situer par rapport aux normes ? | Une vue unique des constats sur tous les comptes |

### CloudTrail en détail

CloudTrail enregistre l'activité des API dans votre compte : actions de la console, appels de la CLI et du SDK, et appels effectués par les services AWS pour votre compte. L'**historique des événements** de la console affiche sans surcoût les événements de gestion des 90 derniers jours. Pour une conservation plus longue, vous créez un **journal de suivi** (trail) qui livre les fichiers journaux dans un bucket S3, ou vous utilisez CloudTrail Lake pour interroger les événements.

### Config en détail

AWS Config enregistre la configuration des ressources prises en charge et conserve un historique des modifications. Les **règles Config** évaluent les ressources par rapport aux réglages souhaités, par exemple « tous les volumes EBS sont chiffrés » ou « aucun groupe de sécurité n'autorise SSH depuis n'importe où », et marquent chaque ressource comme conforme ou non conforme. Les **packs de conformité** regroupent des règles pour un référentiel.

### Gouvernance à grande échelle

Les grandes entreprises utilisent aussi **AWS Organizations** avec des politiques de contrôle de service pour bloquer certaines actions dans tous les comptes membres, et **AWS Control Tower** pour mettre en place un environnement multicompte encadré par des garde-fous. Ces notions reviendront dans les leçons sur les accès et la facturation.

## Séparer la preuve d’audit de l’évaluation de configuration

Pour le Security Group `sg-0123456789abcdef0`, l’auditeur pose deux questions : qui a appelé l’API qui l’a modifié, et à quoi ressemblait la ressource avant et après ? CloudTrail enregistre l’activité API et peut indiquer l’heure, l’acteur, l’adresse source et les détails de la requête. AWS Config conserve les configurations enregistrées et évalue les règles. Un résultat Config ne désigne pas à lui seul la personne qui a apporté une modification. Comparez l’heure, l’identifiant de ressource et la Région dans les deux sources.

CloudTrail Event history affiche jusqu’à 90 jours d’événements de gestion dans une Région et ne comprend pas les événements de données tels que chaque lecture d’objet S3. Une enquête sur six mois exige un trail ou un event data store configuré avant l’incident pour la durée et les types d’événements nécessaires. Les événements ne sont pas collectés rétroactivement. AWS Config doit aussi enregistrer le type de ressource et la Région concernés. Si le recorder n’était pas activé, ne présentez pas l’absence d’historique comme une preuve de conformité.

Les commandes ci-dessous consultent les événements de gestion et l’historique Config d’un Security Group fictif dans eu-west-1. Elles ne changent aucune ressource. La période illustrative est fictive ; utilisez uniquement une date et un identifiant autorisés. Un résultat vide impose de vérifier la Région, l’événement, la période et la limite de rétention avant de conclure qu’aucun changement n’a eu lieu. En cas d’AccessDenied, conservez l’erreur et demandez un rôle d’audit en lecture seule.

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```

Artifact répond à une autre question. Ses rapports et accords décrivent les contrôles AWS et les documents disponibles pour le compte ; ils ne certifient pas l’application du client. KMS protège des clés intégrées à des ressources, mais créer une clé ne l’applique pas automatiquement à chaque bucket, volume EBS ou base RDS. Vérifiez le paramètre de chiffrement réel et les permissions de la clé. Pour une enquête de six mois, conservez la demande initiale, le compte, la Région, le résultat CloudTrail ou l’archive, l’historique Config, l’évaluation de règle pertinente et l’état de chiffrement du volume.

## Pièges courants

- **Utiliser CloudTrail pour savoir « à quoi cela ressemblait ».** CloudTrail enregistre l'appel d'API. Config enregistre la configuration obtenue et l'état de conformité.
- **Penser qu'Artifact prouve votre conformité.** Il ne couvre que les contrôles d'AWS. Vos propres contrôles exigent vos propres preuves.
- **S'appuyer sur 90 jours d'historique des événements.** Les audits demandent souvent un an ou plus ; créez un journal de suivi vers S3.
- **Supposer que chaque service est couvert par chaque programme.** Vérifiez la liste des services couverts pour le référentiel concerné.
- **Considérer CloudWatch comme le journal d'audit.** CloudWatch sert aux métriques, aux journaux et aux alarmes ; CloudTrail est le registre des actions d'API.

## Points clés de l'examen

- Savoir qu'AWS Artifact fournit à la demande les rapports de conformité d'AWS et les accords.
- Distinguer CloudTrail (qui a fait quoi), Config (état et règles des ressources) et CloudWatch (performances et alarmes).
- Décrire le chiffrement en transit et au repos, et le rôle d'AWS KMS dans la gestion des clés.
- Reconnaître AWS Audit Manager pour la collecte continue de preuves reliées à des référentiels.
- Comprendre que les exigences de conformité diffèrent selon le service et le programme.

## Résumé

- AWS Artifact fournit gratuitement les rapports d'audit d'AWS et permet d'accepter des accords.
- AWS KMS crée et contrôle les clés de chiffrement ; les politiques de clés contrôlent leur usage.
- CloudTrail enregistre l'activité d'API ; l'historique des événements couvre 90 jours, les journaux de suivi conservent les journaux plus longtemps.
- AWS Config enregistre l'historique de configuration et le vérifie par rapport à des règles.
- Audit Manager collecte les preuves pour les référentiels ; Security Hub regroupe les constats dans une vue unique.

:::predict Avant de vérifier : l’auditeur demande l’historique enregistré d’un Security Group EC2 sur six mois et veut savoir si les volumes EBS satisfont une règle de chiffrement. Quel service fournit l’historique et l’évaluation ?
AWS Config, si le recorder couvrait les ressources, la Région et la période. CloudTrail identifie l’appel API et son acteur ; Config fournit les états enregistrés et l’évaluation de règle.
:::
:::warning Pièges de conformité et d’audit
- AWS Artifact prouve les contrôles AWS et fournit des accords, pas la conformité de votre application.
- CloudTrail répond à « qui a fait quoi » ; Config décrit l’état enregistré et évalue des règles ; CloudWatch mesure l’activité opérationnelle.
- Event history couvre au plus 90 jours d’événements de gestion par Région ; six mois exigent une conservation configurée à l’avance.
:::
:::exam-lens CLF-C02 Domaine 2 (clf-2.2), repères d’examen
Artifact fournit les rapports et accords AWS. KMS gère les clés, TLS protège les données en transit, CloudTrail enregistre les API, Config conserve les états et évalue des règles, CloudWatch fournit métriques, journaux et alarmes. Audit Manager aide à collecter des éléments de preuve pour les référentiels.
:::
