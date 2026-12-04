---
id: clf-l-3.4
exam: clf-c02
lang: fr
title: "Bases de données sur AWS : RDS, Aurora, DynamoDB et moteurs spécialisés"
summary: "Bases auto-gérées ou managées, relationnel ou NoSQL, quel moteur spécialisé convient au cache, aux graphes ou aux documents, et comment AWS DMS déplace une base avec peu d'interruption."
---

## Scénario

Une entreprise de réservation de voyages fait tourner Oracle sur deux serveurs dans son propre centre de données. L'équipe base de données passe deux jours par trimestre à appliquer des correctifs et à vérifier les sauvegardes, et une panne de disque l'an dernier a provoqué six heures d'arrêt. La nouvelle application mobile a besoin d'un magasin pour le panier d'achat qui répond en quelques millisecondes, à n'importe quelle échelle, y compris pendant les ventes flash. L'équipe antifraude veut repérer les réseaux de comptes liés qui partagent des cartes, des appareils et des adresses. Le responsable des données reçoit un ticket : « Proposer une base de données pour chaque besoin, et un moyen de migrer Oracle avec moins d'une heure d'arrêt ».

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

## Comment cela fonctionne en pratique

Le responsable des données rédige la proposition.

```text
Besoin                        Service                       Raison
Base de réservations (Oracle) Amazon RDS for Oracle,        Même moteur, correctifs et sauvegardes gérés, veille dans la 2e zone
                              Multi-AZ
Panier d'achat                Amazon DynamoDB, à la demande Millisecondes à toute échelle,
                                                            sans serveurs, paiement à la requête
Cache de session et recherche Amazon ElastiCache (Valkey)   Lectures en microsecondes pour les données chaudes
Réseaux de fraude             Amazon Neptune                Requêtes de graphe sur les cartes,
                                                            appareils et adresses partagés
Migration                     AWS DMS, chargement complet   La source reste active, bascule en
                              puis réplication continue     une courte fenêtre de changement
```

### Le plan de bascule Oracle

1. Créez l'instance RDS for Oracle en Multi-AZ, avec une durée de conservation des sauvegardes et une fenêtre de maintenance en dehors des heures de pointe des réservations.
2. Créez une instance de réplication DMS, les points de terminaison source et cible, et une tâche avec **chargement complet et capture des modifications de données**.
3. Laissez le chargement complet se terminer pendant que les réservations continuent sur les anciens serveurs. DMS applique ensuite les modifications en cours.
4. Pendant la fenêtre de bascule, arrêtez les écritures sur la source, laissez DMS appliquer les dernières modifications, pointez l'application vers le point de terminaison RDS et testez.
5. Gardez les anciens serveurs en lecture seule pendant une semaine, comme solution de repli.

### Les réglages que l'équipe décide encore

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

La commande montre ce qu'un service managé vous demande encore de décider : moteur, taille, stockage, Multi-AZ, durée de conservation des sauvegardes et chiffrement. Le mot de passe maître est stocké dans AWS Secrets Manager et non sur la ligne de commande.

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
