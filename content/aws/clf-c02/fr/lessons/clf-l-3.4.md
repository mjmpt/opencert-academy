---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: fr
title: "Bases de données sur AWS : RDS, Aurora, DynamoDB et moteurs spécialisés"
summary: "Bases auto-gérées ou managées, relationnel ou NoSQL, quel moteur spécialisé convient au cache, aux graphes ou aux documents, et comment AWS DMS déplace une base avec peu d'interruption."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Modernisation de la base de données de réservation de voyages
Une plateforme de réservation utilise Oracle sur deux serveurs sur site. L’équipe DBA passe deux jours par trimestre à appliquer des correctifs et tester les sauvegardes ; une panne de disque a causé six heures d’indisponibilité l’an dernier. L’application mobile a besoin d’un panier à accès par clé en quelques millisecondes, tandis que l’équipe fraude veut analyser les liens entre cartes, appareils et comptes. Le choix de bases AWS conçues pour chaque usage et d’AWS DMS doit réduire les week-ends de maintenance et limiter l’interruption de migration à moins d’une heure.
:::

## Ce qu'il faut savoir

### Auto-gérée ou managée

Vous pouvez faire tourner une base de données sur AWS de deux façons.

| Approche | Vous gérez | AWS gère | Quand la choisir |
|---|---|---|---|
| **Base sur Amazon EC2** | Installation du moteur, correctifs, sauvegardes, réplication, basculement, système d'exploitation | Matériel, hyperviseur | Moteur ou version peu courants, accès au niveau du système d'exploitation nécessaire |
| **Service de base de données managé** | Schéma, données, utilisateurs, réglages et paramètres que vous choisissez | Provisionnement, correctifs, sauvegardes, basculement, matériel | La plupart des charges de travail, pour supprimer les tâches routinières |

Les week-ends trimestriels de correctifs et de sauvegardes sont exactement le type de travail qu'un service managé supprime.

### Bases relationnelles : Amazon RDS

Une **base de données relationnelle** stocke les données dans des tables faites de lignes et de colonnes, impose des relations et s'interroge en SQL. **Amazon Relational Database Service (Amazon RDS)** fait tourner des moteurs relationnels sous forme de service managé. Les moteurs pris en charge incluent MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server et IBM Db2. RDS prend en charge :

- **Les sauvegardes automatisées** avec restauration à un instant donné, ainsi que les instantanés manuels.
- **Les correctifs** appliqués dans une fenêtre de maintenance que vous choisissez.
- **Les déploiements Multi-AZ** : un réplica en veille dans une autre zone de disponibilité, avec basculement automatique.
- **Les réplicas en lecture** : copies qui servent le trafic de lecture et soulagent l'instance principale.

### Amazon Aurora

**Amazon Aurora** est un moteur de base relationnelle conçu par AWS pour le cloud et compatible avec **MySQL** et **PostgreSQL**. Sa couche de stockage est répartie sur plusieurs zones de disponibilité et grandit automatiquement. **Aurora Serverless** ajuste la capacité selon la demande. Choisissez Aurora lorsque vous voulez la compatibilité MySQL ou PostgreSQL avec une performance et une disponibilité supérieures à celles d'un moteur standard sur RDS.

### NoSQL : Amazon DynamoDB

Les bases **NoSQL** stockent les données dans des formats souples, comme des paires clé-valeur ou des documents, et passent à l'échelle horizontalement. **Amazon DynamoDB** est une base **NoSQL serverless** pour les données clé-valeur et documentaires. Vous créez une table et choisissez une clé primaire ; il n'y a ni serveurs ni tailles d'instances. Elle offre une performance de l'ordre de la milliseconde à n'importe quelle échelle. La capacité **à la demande** facture chaque requête, et les **tables globales** répliquent les données entre Régions. Le panier d'achat correspond à DynamoDB.

### Bases spécialisées

| Besoin | Service | Remarques |
|---|---|---|
| Cache en mémoire, magasin de sessions | **Amazon ElastiCache** | Valkey, Redis OSS ou Memcached ; lectures en microsecondes devant une base |
| Base en mémoire durable | **Amazon MemoryDB** | Compatible Valkey et Redis OSS, avec durabilité |
| Relations de graphe | **Amazon Neptune** | Réseaux de fraude, réseaux sociaux, graphes de recommandation |
| Documents JSON compatibles MongoDB | **Amazon DocumentDB** | Charges documentaires utilisant les pilotes MongoDB |
| Entrepôt de données pour l'analyse | **Amazon Redshift** | Grosses requêtes analytiques, traitées dans la leçon sur l'analytique |

### Relationnel ou NoSQL

| Question | Relationnel (RDS, Aurora) | NoSQL (DynamoDB) |
|---|---|---|
| Forme des données | Schéma fixe, tables liées | Éléments souples, accès par clé |
| Requêtes | Jointures complexes et SQL ad hoc | Modèles d'accès connus, par clé |
| Mise à l'échelle | Surtout verticale, plus des réplicas en lecture | Horizontale, pratiquement illimitée |
| Usage typique | Commandes, comptabilité, ERP | Paniers, sessions, profils utilisateurs, état de jeu |

### Migrer des bases : AWS DMS

**AWS Database Migration Service (AWS DMS)** déplace les données d'une base source vers une cible sur AWS. La source reste en service pendant le transfert, et DMS peut continuer à répliquer les modifications jusqu'à la bascule, ce qui garde l'arrêt court. Il prend en charge les migrations **homogènes** (Oracle vers Oracle) et **hétérogènes** (Oracle vers Aurora PostgreSQL). Pour les migrations hétérogènes, l'**AWS Schema Conversion Tool** et la conversion de schéma DMS convertissent les objets de schéma et de code.

## Réduire l’interruption avec AWS Database Migration Service (AWS DMS)

AWS DMS charge les données puis capture les changements en continu pendant que la base source reste en ligne. Une migration homogène Oracle vers RDS Oracle conserve davantage de comportement du moteur. Une migration hétérogène Oracle vers Aurora PostgreSQL exige aussi une conversion et des essais de schéma ; DMS transporte les données, tandis que AWS Schema Conversion Tool ou DMS Schema Conversion aide à traiter procédures stockées et objets spécifiques au moteur.

La commande suivante lit la configuration d’une instance RDS de formation. Les résultats sont fictifs et ne prouvent ni un basculement réel, ni son temps de reprise, ni l’accès client à l’endpoint.

```bash
# Read the verified configuration of one training DB instance. This is a read-only request.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

```text
Correspondance de la base de réservation :
- Réservations principales (Oracle) -> Amazon RDS for Oracle Multi-AZ (migration active via AWS DMS)
- Panier de ventes flash -> Amazon DynamoDB (NoSQL serverless à la demande)
- Cache de sessions et de recherche -> Amazon ElastiCache (Valkey)
- Détection de réseaux de fraude -> Amazon Neptune (base de graphes)
```

## Séparer la protection contre le basculement de la capacité de lecture

Un déploiement RDS Multi-AZ standard garde un standby synchrone dans une autre Availability Zone pour la disponibilité et le basculement géré. Ce standby n’est pas un endpoint de lecture pour les rapports. Une Read Replica réplique de façon asynchrone et peut servir des requêtes en lecture seule ; ses données peuvent donc être en retard. Un cluster RDS Multi-AZ est un type distinct avec un writer et deux reader instances. Vérifiez le type de déploiement au lieu de supposer que chaque option appelée Multi-AZ offre les mêmes capacités de lecture.

Pour le système de réservation, le writer doit conserver la cohérence transactionnelle et un plan de reprise. Le panier avec trafic variable peut mieux correspondre au modèle key-value de DynamoDB. Pour les rapports multipliés par cinq, une Read Replica peut réduire la charge du writer si le délai de réplication est acceptable. Si les valeurs les plus récentes sont obligatoires, examinez d’abord plans de requête, index, connexions et fenêtre de traitement. Une replica ne corrige pas une requête qui balaie toutes les lignes.

Le résultat simulé `Status: available`, `MultiAZ: true`, `Public: false` indique l’état disponible, l’option Multi-AZ activée et l’absence d’accessibilité publique déclarée. Il ne prouve ni qu’un failover a été exercé, ni son délai, ni que les rapports respectent une cible de latence. Les identifiants `ledger-train` et `abcexample` sont fictifs.

## Planifier une migration de moteur comme un changement

Avant le chargement complet, inventoriez les tables, volumes, dépendances et responsables de reprise. Vérifiez l’état de la tâche et les statistiques de tables, puis attendez que la capture de changements se rapproche de zéro. Comparez les nombres de lignes, testez des lectures applicatives et vérifiez que les écritures effectuées pendant l’essai apparaissent sur la cible. Fixez à l’avance la fenêtre de gel des écritures, le retard maximal acceptable et le propriétaire du retour arrière.

Si la cible échoue aux contrôles, arrêtez le basculement et gardez la source comme writer de référence. Ne dirigez pas certains clients vers la cible pendant que d’autres écrivent encore sur la source. Après une écriture en production sur les deux bases, remettre seulement le DNS vers la source peut perdre ou séparer des données. Consignez chaque décision, comparez les résultats et ne basculez qu’après validation de l’application et du plan de reprise.

## Pièges courants

- **Faire tourner une base sur EC2 pour économiser sans compter le temps du personnel.** Les correctifs, les sauvegardes et le basculement représentent un vrai travail ; RDS s'en charge.
- **Confondre Multi-AZ et réplicas en lecture.** Multi-AZ sert à la disponibilité, avec basculement automatique. Les réplicas en lecture servent à mettre à l'échelle les lectures.
- **Choisir DynamoDB pour des jointures complexes et des rapports ad hoc.** NoSQL convient à des modèles d'accès connus ; le relationnel convient aux requêtes complexes.
- **Croire qu'Aurora est un dialecte SQL distinct.** Il est compatible avec MySQL et PostgreSQL.
- **Traiter ElastiCache comme le système de référence.** C'est un cache ; gardez les données faisant autorité dans une base.

## Points clés de l'examen

- Expliquer la différence entre une base sur EC2 et un service de base de données managé.
- Choisir RDS ou Aurora pour les besoins relationnels, et DynamoDB pour les besoins NoSQL serverless.
- Associer les besoins spécialisés à ElastiCache, MemoryDB, Neptune et DocumentDB.
- Savoir ce que fournissent respectivement Multi-AZ et les réplicas en lecture.
- Reconnaître AWS DMS pour migrer des bases avec un arrêt minimal, y compris entre moteurs différents.

## Résumé

- Les bases managées retirent à votre équipe le provisionnement, les correctifs, les sauvegardes et le basculement.
- RDS fait tourner MySQL, PostgreSQL, MariaDB, Oracle, SQL Server et Db2 ; Aurora est le moteur compatible MySQL et PostgreSQL d'AWS.
- DynamoDB est un NoSQL serverless avec une performance de l'ordre de la milliseconde à n'importe quelle échelle.
- ElastiCache sert de cache, Neptune gère les graphes, DocumentDB gère les documents compatibles MongoDB.
- AWS DMS migre des bases pendant que la source continue de tourner.

:::predict Avant de vérifier : une application Amazon RDS doit basculer automatiquement si une AZ échoue et absorber cinq fois plus de requêtes de rapport en lecture seule sans surcharger la base principale. Quelles deux fonctions distinctes répondent à ces besoins ?
RDS Multi-AZ fournit un standby synchrone et le basculement pour la haute disponibilité. RDS Read Replicas distribue les lectures de façon asynchrone et peut réduire la charge du writer.
:::
:::warning Pièges sur les bases de données
- Multi-AZ répond à la disponibilité et au failover ; Read Replicas à la montée en charge des lectures.
- Les jointures SQL complexes conviennent à RDS ou Aurora ; DynamoDB cible les accès par clé à grande échelle.
- ElastiCache est un cache volatil, pas une base durable. MemoryDB vise le stockage durable en mémoire compatible Valkey/Redis.
:::
:::exam-lens CLF-C02 Domaine 3 (clf-3.4), repères d’examen
RDS prend en charge les moteurs relationnels, Aurora est compatible MySQL/PostgreSQL, DynamoDB est NoSQL serverless, ElastiCache est un cache, MemoryDB une base en mémoire durable, Neptune une base graphe et DocumentDB des documents compatibles MongoDB. Multi-AZ assure le failover ; Read Replicas mettent les lectures à l’échelle. AWS DMS migre les bases ; utilisez la conversion de schéma quand le moteur change.
:::
