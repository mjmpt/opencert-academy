---
id: clf-l-2.1
exam: clf-c02
lang: fr
title: "Le modèle de responsabilité partagée d'AWS : la sécurité du cloud, la sécurité dans le cloud"
summary: "Ce qu'AWS sécurise, ce que le client sécurise, comment la limite se déplace entre Amazon EC2, Amazon RDS, AWS Lambda et Amazon S3, et quels contrôles sont partagés."
---

## Scénario

Un auditeur qui examine une jeune entreprise fintech pose trois questions lors de la réunion de lancement. Qui applique les correctifs du système d'exploitation de vos serveurs web EC2 ? Qui applique les correctifs du moteur de base de données derrière votre instance Amazon RDS ? Qui décide si le bucket S3 contenant les relevés clients est public ? Le responsable sécurité de la jeune entreprise dispose d'une semaine pour envoyer des réponses écrites, et l'auditeur a bien précisé que « AWS gère la sécurité » n'est pas une réponse. Le responsable doit tracer la limite entre AWS et l'entreprise pour chaque service utilisé.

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

## Comment cela fonctionne en pratique

Le responsable sécurité rédige les réponses pour l'auditeur sous forme de matrice de responsabilités.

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

### Répondre aux trois questions

1. **Correctifs du système d'exploitation EC2** : la jeune entreprise. Elle utilise une base de correctifs automatisée et une fenêtre de changement hebdomadaire, et conserve le rapport comme preuve.
2. **Correctifs du moteur RDS** : AWS les applique dans la fenêtre de maintenance que choisit la jeune entreprise. La part de l'entreprise consiste à choisir la fenêtre et à maintenir la version du moteur prise en charge.
3. **Accès au bucket S3** : la jeune entreprise. Block Public Access est activé au niveau du compte, et la politique du bucket n'autorise les lectures que depuis le rôle applicatif des relevés.

### Vérifier le réglage S3

La console S3 affiche Block Public Access au niveau du compte et du bucket. Depuis la CLI, le responsable enregistre le réglage du compte dans le dossier de preuves :

```text
aws s3control get-public-access-block --account-id 111122223333
```

La sortie affiche quatre réglages, tous à true. Les activer relève d'une décision du client, ce qui résume le modèle de responsabilité partagée en une seule commande.

### Utiliser les preuves d'AWS pour les contrôles d'AWS

Pour la partie AWS de la matrice, le responsable télécharge les rapports de conformité AWS pertinents depuis AWS Artifact et les joint au dossier. L'auditeur accepte ces rapports pour les contrôles physiques et d'infrastructure, qui sont hérités d'AWS.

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
