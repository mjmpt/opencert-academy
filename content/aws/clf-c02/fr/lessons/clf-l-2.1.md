---
id: clf-l-2.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.1]
lang: fr
title: "Le modèle de responsabilité partagée d'AWS : la sécurité du cloud, la sécurité dans le cloud"
summary: "Ce qu'AWS sécurise, ce que le client sécurise, comment la limite se déplace entre Amazon EC2, Amazon RDS, AWS Lambda et Amazon S3, et quels contrôles sont partagés."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-risk-and-compliance/shared-responsibility-model.html
    title: "Shared responsibility model (AWS Risk and Compliance whitepaper)"
    checked: 2026-11-24
    expect: ["security of the cloud", "security in the cloud"]
  - url: https://aws.amazon.com/compliance/shared-responsibility-model/
    title: "Shared Responsibility Model (AWS compliance page)"
    checked: 2026-11-24
    expect: ["Security in the Cloud"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/sec-shared-responsibility.html
    title: "The shared responsibility model for security (AWS Well-Architected)"
    checked: 2026-12-24
    expect: ["guest operating system", "database engine", "Customers are responsible for managing their data"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/runtime-management-configure-settings.html
    title: "Managing Lambda runtime updates (AWS Lambda Developer Guide)"
    checked: 2026-12-24
    expect: ["Auto runtime update mode", "publishing updated base images"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html
    title: "Backup retention period (Amazon RDS User Guide)"
    checked: 2026-12-24
    expect: ["backup retention period", "can't disable automated backups"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring default encryption (Amazon S3 User Guide)"
    checked: 2026-12-24
    expect: ["new objects are automatically encrypted", "AWS Key Management Service"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Démarrage de l’audit de sécurité fintech
Un auditeur externe pose trois questions précises à une jeune fintech : qui applique les correctifs Linux sur les serveurs web Amazon EC2, qui met à jour le moteur PostgreSQL d’Amazon RDS, et qui décide si le bucket Amazon S3 contenant les relevés clients est public ? Répondre « AWS gère la sécurité » ne suffit pas. Pour chaque tâche, le responsable doit identifier la limite exacte du modèle de responsabilité partagée AWS.
:::

## Responsabilité de la sécurité du cloud et dans le cloud

```oca-walkthrough
{
  "id": "clf-l-2-1-shared-resp-flow",
  "mode": "flow",
  "platform": "AWS Shared Responsibility Model",
  "title": "Comment la responsabilité de la sécurité du cloud et dans le cloud évolue selon le service AWS",
  "caption": "En passant d’Amazon EC2 à RDS, Lambda puis S3, AWS gère une part plus importante de la pile. Les données, l’accès IAM et les choix de chiffrement restent toujours sous la responsabilité du client.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "ec2",
      "role": "Infrastructure (IaaS)",
      "label": "Amazon EC2"
    },
    {
      "id": "rds",
      "role": "Base de données managée",
      "label": "Amazon RDS"
    },
    {
      "id": "lam",
      "role": "Sans serveur",
      "label": "AWS Lambda"
    },
    {
      "id": "s3",
      "role": "Stockage abstrait",
      "label": "Amazon S3"
    }
  ],
  "edges": [
    {
      "from": "ec2",
      "to": "rds",
      "label": "AWS prend en charge le système et le moteur BD"
    },
    {
      "from": "rds",
      "to": "lam",
      "label": "AWS prend en charge le runtime et la mise à l’échelle"
    },
    {
      "from": "lam",
      "to": "s3",
      "label": "AWS prend en charge la couche stockage"
    }
  ],
  "steps": [
    {
      "label": "1. Amazon EC2 : le client corrige l’OS invité et configure les Security Groups",
      "note": "AWS sécurise le centre de données, l’hôte et l’hyperviseur. Le client corrige l’OS invité Linux ou Windows, configure les Security Groups, gère IAM et chiffre les données.",
      "activeNodes": [
        "ec2"
      ],
      "states": {
        "ec2": "OS invité = client"
      },
      "badge": "Plus de flexibilité, donc une part opérationnelle plus importante pour le client."
    },
    {
      "label": "2. Amazon RDS : AWS gère les correctifs de l’hôte et du moteur pendant la fenêtre choisie",
      "note": "AWS exploite les mises à jour du moteur et les sauvegardes automatisées lorsqu’elles sont activées. Le client choisit la fenêtre de maintenance, vérifie la rétention, teste la restauration et gère les utilisateurs, règles réseau, chiffrement et données de la base.",
      "activeNodes": [
        "ec2",
        "rds"
      ],
      "activeEdge": "ec2->rds",
      "states": {
        "rds": "Moteur BD = AWS"
      },
      "badge": "Le client reste responsable des règles réseau, du chiffrement et des utilisateurs de la base."
    },
    {
      "label": "3. AWS Lambda : AWS maintient la plateforme et les runtimes managés",
      "note": "AWS exploite les hôtes sous-jacents. La fonction utilise le runtime managé en mode Auto. Avec une fonction fondée sur un conteneur, le propriétaire reconstruit et redéploie une image à jour. Le code, les dépendances, IAM et les données restent sous la responsabilité du client.",
      "activeNodes": [
        "rds",
        "lam"
      ],
      "activeEdge": "rds->lam",
      "states": {
        "lam": "Code et IAM = client"
      },
      "badge": "Aucun serveur à corriger, mais le code et les permissions IAM restent à votre charge."
    },
    {
      "label": "4. Amazon S3 : le client gère les bucket policies, Block Public Access et les données",
      "note": "AWS exploite le stockage et chiffre les nouveaux objets au repos. Le client vérifie S3 Block Public Access et les bucket policies, choisit les clés AWS KMS nécessaires et classe les données.",
      "activeNodes": [
        "lam",
        "s3"
      ],
      "activeEdge": "lam->s3",
      "states": {
        "s3": "Données et accès = client"
      },
      "badge": "Les données, l’accès IAM et les choix de chiffrement ne sont jamais transférés à AWS."
    }
  ]
}
```

## Ce qu'il faut savoir

### Deux côtés d'un même modèle

AWS répartit la sécurité et la conformité en deux parties :

- **AWS est responsable de la sécurité du cloud.** Cela couvre l'infrastructure qui fait tourner tous les services AWS : les installations, les hôtes physiques, le réseau, la couche de virtualisation et les logiciels qui font fonctionner les parties managées de chaque service.
- **Le client est responsable de la sécurité dans le cloud.** Cela couvre ce que vous placez sur AWS et la manière dont vous le configurez : vos données, les réglages d'identité et d'accès, les systèmes d'exploitation que vous gérez, les règles réseau, le code applicatif et les choix de chiffrement.

Le modèle réduit le travail du client, car AWS prend en charge les couches physiques et d'infrastructure. Il ne supprime pas le travail du client. Un bucket mal configuré reste un problème du client, même s'il tourne sur le matériel d'AWS.

### Ce qu'AWS couvre

- **Sécurité physique** des centres de données : contrôle d'accès, gardiennage, caméras, contrôles environnementaux.
- **Matériel et infrastructure** : serveurs, dispositifs de stockage, équipements réseau, ainsi que leur maintenance et leur mise au rebut.
- **Infrastructure mondiale** : Régions, zones de disponibilité et points de présence.
- **Couche de virtualisation** : l'hyperviseur qui sépare les instances d'un client de celles d'un autre.
- **Logiciels des services managés** : par exemple l'application des correctifs du moteur de base de données sur Amazon RDS, ou l'environnement d'exécution sur AWS Lambda.

### Ce que couvre le client

- **Données client** : ce qui est stocké, qui peut les lire, et si elles sont chiffrées.
- **Gestion des identités et des accès** : utilisateurs, rôles, politiques, MFA.
- **Systèmes d'exploitation invités** et logiciels des instances que vous gérez, y compris les correctifs.
- **Configuration du réseau et du pare-feu** : groupes de sécurité, listes de contrôle d'accès réseau, routes.
- **Choix de chiffrement côté client et côté serveur**, et protection du trafic réseau.

### La limite se déplace avec le service

Plus AWS gère un service, plus il prend en charge de la pile. La part du client ne tombe jamais à zéro.

| Service | Pris en charge par AWS | Pris en charge par le client |
|---|---|---|
| **Amazon EC2** (infrastructure as a service) | Hôte physique, hyperviseur, réseau | Correctifs du système invité, logiciels installés, groupes de sécurité, IAM, données |
| **Amazon RDS** (base de données managée) | Hôte, système d'exploitation, correctifs du moteur de base de données, sauvegardes automatisées | Utilisateurs et permissions de la base, accès réseau, réglages de chiffrement, données |
| **AWS Lambda** (sans serveur) | Serveurs, système d'exploitation, correctifs de l'environnement d'exécution, mise à l'échelle | Code des fonctions, permissions des fonctions, données traitées |
| **Amazon S3** (stockage d'objets) | Infrastructure de stockage, durabilité | Politiques de bucket, réglages Block Public Access, choix du chiffrement, données |

### Contrôles partagés

Certains contrôles ont une part de chaque côté. AWS les appelle des contrôles partagés :

- **Gestion des correctifs** : AWS applique les correctifs de l'infrastructure ; vous appliquez ceux de vos systèmes d'exploitation invités et de vos applications.
- **Gestion de la configuration** : AWS configure ses dispositifs d'infrastructure ; vous configurez vos systèmes d'exploitation, vos bases de données et vos applications.
- **Sensibilisation et formation** : AWS forme ses employés ; vous formez les vôtres.

Il existe aussi des **contrôles hérités**, que le client reprend entièrement à AWS, comme les contrôles physiques et environnementaux. Le client ne teste pas les serrures des portes du centre de données ; il s'appuie pour cela sur les rapports de conformité d'AWS.

### Toujours du ressort du client

Quel que soit le service, trois éléments restent du ressort du client : les **données**, l'**accès** à ces données, et la décision de les **chiffrer** lorsque le service propose ce choix. C'est le moyen le plus court de retenir le modèle.

## Appliquer la limite de responsabilité aux quatre services

| Élément d’audit | Responsabilité AWS | Responsabilité client | Preuve utile |
|---|---|---|---|
| Amazon EC2 | Installations, hôtes, réseau et virtualisation | Correctifs Linux/Windows invités, paquets, Security Groups, IAM et données | Inventaire de correctifs, règles entrantes approuvées, rôle et chiffrement |
| Amazon RDS | Infrastructure, système hôte et maintenance du moteur géré | Utilisateurs, droits, données, réseau, chiffrement et fenêtre de maintenance | Version moteur, fenêtre, revue des comptes et état de chiffrement |
| AWS Lambda | Serveurs, système et plateforme d’exécution managée | Code, déclencheurs, permissions du rôle, dépendances et données | Version déployée, déclencheurs, politique du rôle et test d’entrée/sortie |
| Amazon S3 | Infrastructure de stockage et durabilité | Classification, accès objets, bucket policy, Block Public Access et chiffrement | Revue des accès publics, configuration de chiffrement et propriétaire |

Une requête en lecture seule peut appuyer l’audit du réglage account-level S3 Block Public Access. Elle ne décrit pas chaque bucket policy, access point, objet ni identité de charge de travail. Un résultat réussi prouve uniquement que l’appelant a lu ce réglage à cet instant. Il ne prouve pas que toutes les voies d’accès sont privées.

```bash
aws s3control get-public-access-block --account-id 111122223333
```

Avant l’audit, le propriétaire consigne le compte, la Région, l’identifiant de ressource, l’heure d’observation et le réviseur. Pour EC2, l’équipe cliente garde les preuves de correctifs invités. Pour RDS, elle relève le moteur, la fenêtre et les comptes de base. Pour Lambda, elle consigne la version, les sources d’événements et le rôle d’exécution. Pour S3, elle vérifie les politiques et les accès publics. AWS Artifact documente les contrôles physiques et d’infrastructure AWS, mais ne remplace pas ces preuves du client.

## Pièges courants

- **Penser qu'AWS applique les correctifs des systèmes invités EC2.** Sur EC2, le système d'exploitation est à vous. AWS n'applique les correctifs que sur l'hôte et l'hyperviseur.
- **Penser qu'un service managé transfère la responsabilité des données à AWS.** Les données, les accès et les choix de chiffrement restent au client dans tous les services.
- **Considérer l'accès public de S3 comme un réglage d'AWS.** Les politiques de bucket et Block Public Access sont une configuration du client.
- **Oublier les contrôles partagés.** La gestion des correctifs, de la configuration et de la formation ont chacune une part AWS et une part client.
- **Supposer que la répartition est la même pour tous les services.** Elle se déplace : EC2 vous laisse plus de tâches que RDS, et RDS plus que Lambda.

## Points clés de l'examen

- Attribuer une tâche à AWS ou au client, par exemple la sécurité physique à AWS et les règles de groupes de sécurité au client.
- Expliquer comment la responsabilité se répartit entre EC2, RDS, Lambda et S3.
- Reconnaître les contrôles partagés, comme la gestion des correctifs et la gestion de la configuration.
- Savoir que les données du client, IAM et les choix de chiffrement restent toujours au client.
- Utiliser correctement les expressions sécurité du cloud et sécurité dans le cloud.

## Résumé

- AWS sécurise le cloud : installations, matériel, réseau, hyperviseur et logiciels des services managés.
- Le client sécurise ce qu'il place dans le cloud : données, identités, configuration, système d'exploitation invité et code.
- Plus un service est managé, plus AWS en prend en charge, mais jamais les décisions sur les données et les accès du client.
- La gestion des correctifs, la gestion de la configuration et la formation sont des contrôles partagés.
- Les rapports de conformité d'AWS Artifact couvrent les contrôles que les clients héritent d'AWS.

:::predict Avant de vérifier : une instance Amazon EC2 sous Ubuntu et une base Amazon RDS sous PostgreSQL doivent recevoir leurs correctifs. Qui applique les correctifs Linux de l’instance et ceux du moteur PostgreSQL ?
Le client corrige l’OS invité Ubuntu d’EC2. AWS applique les correctifs du moteur PostgreSQL de RDS pendant la fenêtre choisie par le client.
:::
:::warning Pièges du modèle de responsabilité partagée
- AWS gère l’hyperviseur EC2, pas les correctifs du système invité.
- Le client configure les bucket policies et S3 Block Public Access, même si AWS exploite le stockage.
- La gestion des correctifs, de la configuration et la sensibilisation couvrent des couches distinctes des deux côtés.
:::
:::exam-lens CLF-C02 Domaine 2 (clf-2.1), repères d’examen
AWS = sécurité du cloud : installations, matériel, infrastructure mondiale, hyperviseur et couche managée. Client = sécurité dans le cloud : données, IAM, OS invité, règles réseau et choix de chiffrement. Ces responsabilités client subsistent avec chaque service.
:::
