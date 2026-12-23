---
id: saa-l-3.3
exam: saa-c03
lang: fr
title: "Choisir des bases de données haute performance : moteurs, relationnel contre non relationnel et options spécialisées"
summary: "Sélectionnez le type de base de données, le service et le moteur adaptés au modèle de données et au schéma d'accès."
---

## Scénario

Une société de jeux mobiles développe trois nouvelles fonctionnalités : les profils et l'inventaire des joueurs (des millions de recherches par identifiant de joueur avec une latence de quelques millisecondes), un classement mis à jour en permanence et consulté par tout le monde, et une tâche de reporting nocturne qui joint des milliards d'événements pour identifier les tendances de rétention. L'équipe propose une seule grande base de données MySQL pour tout cela. Vous devez associer chaque exigence au magasin de données et au moteur appropriés.

## Ce qu'il faut savoir

### Partir du schéma d'accès

Le choix de la base de données découle des questions que pose l'application. Posez-vous les questions suivantes :

- **Modèle de données** : tables avec relations et jointures, documents, clé-valeur, graphe, séries temporelles, colonnes larges.
- **Schéma d'accès** : orienté lecture ou orienté écriture, recherches ponctuelles ou requêtes complexes, OLTP (nombreuses petites transactions) ou OLAP (grands balayages analytiques).
- **Cohérence et transactions** : cohérence forte, transactions ACID sur plusieurs lignes ou tables.
- **Échelle et latence** : taille, requêtes par seconde, distribution mondiale.
- **Modèle opérationnel** : géré, sans serveur, compatibilité avec un moteur existant.

### Relationnel : Amazon RDS et Aurora

**Amazon RDS** gère MySQL, MariaDB, PostgreSQL, Oracle Database, SQL Server et Db2 : provisionnement, application de correctifs, sauvegardes, Multi-AZ et réplicas en lecture. Vous choisissez une classe d'instance et un stockage (gp3, io2, etc.). **Amazon Aurora** est le moteur relationnel natif cloud d'AWS compatible avec MySQL et PostgreSQL. Il stocke les données dans un volume de cluster distribué qui croît automatiquement par segments (jusqu'à 256 Tio selon la version, avec un plafond inférieur pour certaines versions) et offre un débit plusieurs fois supérieur à celui de MySQL et PostgreSQL standard selon AWS. Aurora ajoute une promotion rapide des réplicas, les réplicas Aurora, Global Database, Serverless v2 et Aurora I/O-Optimized pour les charges intensives en E/S. Utilisez des bases relationnelles pour les données structurées, les jointures et les transactions.

**Choix du moteur** : le choix entre MySQL et PostgreSQL dépend principalement des compétences existantes et des fonctionnalités (PostgreSQL propose des types de données et extensions plus riches, comme PostGIS). Oracle et SQL Server sont choisis pour la compatibilité applicative ou les licences. Pour les **migrations homogènes** (même moteur, par exemple Oracle vers RDS for Oracle), utilisez les outils natifs ou AWS DMS. Pour les **migrations hétérogènes** (Oracle vers Aurora PostgreSQL), utilisez AWS Schema Conversion Tool ou DMS Schema Conversion avec DMS pour transférer les données.

### Non relationnel : DynamoDB

DynamoDB est une base de données clé-valeur et document sans serveur offrant une latence de quelques millisecondes à toute échelle, avec réplication multi-AZ automatique. Les données sont organisées par une **clé de partition** (et une clé de tri facultative). Les requêtes sont efficaces lorsqu'elles utilisent la clé. Concevez la table autour des schémas d'accès plutôt qu'autour des entités, et évitez les partitions chaudes en choisissant des clés à forte cardinalité. Fonctionnalités : **modes de capacité** (à la demande, facturé par requête et adapté au trafic imprévisible, et provisionné avec mise à l'échelle automatique pour le trafic prévisible), index secondaires globaux, index secondaires locaux, **transactions**, TTL, Streams, tables globales, **DAX** pour des lectures de l'ordre de la microseconde et restauration à un instant donné. DynamoDB est mal adapté aux jointures ad hoc et à l'analytique complexe.

### Autres bases de données spécialisées

| Besoin | Service |
|---|---|
| Mise en cache en mémoire, classements, sessions, latence inférieure à la milliseconde | Amazon ElastiCache (Redis OSS ou Valkey, Memcached), Amazon MemoryDB (base de données principale durable compatible Redis) |
| Analytique, entrepôt de données sur des données structurées | Amazon Redshift (en colonnes, traitement massivement parallèle, Redshift Serverless, Spectrum pour S3) |
| Documents compatibles MongoDB | Amazon DocumentDB |
| Colonnes larges, compatible Cassandra | Amazon Keyspaces |
| Relations de graphe | Amazon Neptune |
| Séries temporelles (IoT, métriques) | Amazon Timestream for InfluxDB. Timestream for LiveAnalytics est réservé aux clients existants. |
| Recherche et analytique de journaux | Amazon OpenSearch Service |

### Adéquation au scénario

- Profils des joueurs par identifiant : **DynamoDB** (clé-valeur, évolutif, faible latence), éventuellement avec DAX.
- Classement : un **ensemble trié (sorted set)** Redis dans ElastiCache ou MemoryDB, qui classe et met à jour en mémoire.
- Rapports de rétention : **Redshift** ou Athena sur des données dans S3. Les requêtes analytiques lourdes n'ont pas leur place sur la base transactionnelle.
- Facturation et achats nécessitant des transactions et une intégrité relationnelle : **Aurora** ou RDS.

### Planification de la capacité de base de données

Pour RDS et Aurora, choisissez la classe d'instance (vCPU et mémoire), le type de stockage et les IOPS. Les IOPS provisionnées (io2 ou io1) conviennent aux E/S soutenues et intensives. Aurora Serverless v2 mesure la capacité en unités de capacité Aurora (ACU) qui évoluent par petits paliers. Pour DynamoDB, la capacité se mesure en **unités de capacité** de lecture et d'écriture (provisionnée) ou par requête (à la demande). Une RCU offre une lecture à cohérence forte par seconde pour des éléments jusqu'à 4 Ko, et une WCU offre une écriture par seconde pour des éléments jusqu'à 1 Ko. Les lectures à cohérence éventuelle coûtent moitié moins. Planifiez pour le pic plus la croissance, et utilisez la mise à l'échelle automatique.

## Comment cela fonctionne en pratique

Conception pour la société de jeux :

1. Créez une table DynamoDB `Players` avec la clé de partition `playerId`, le mode à la demande pour le lancement, la restauration à un instant donné activée et le TTL pour les éléments temporaires.
2. Placez DAX en frontal si les lectures de profil dominent et qu'une latence de l'ordre de la microseconde importe.
3. Créez un cluster MemoryDB ou ElastiCache for Redis pour le classement. Utilisez `ZADD` et `ZREVRANGE`.
4. Envoyez les événements de jeu en continu vers S3 via Amazon Data Firehose et interrogez-les avec Redshift ou Athena pour l'analytique de rétention.
5. Conservez les paiements dans Aurora PostgreSQL avec Multi-AZ et un point de terminaison de lecteur pour les rapports devant être cohérents avec les transactions.

```bash
aws dynamodb create-table --table-name Players \
  --attribute-definitions AttributeName=playerId,AttributeType=S \
  --key-schema AttributeName=playerId,KeyType=HASH --billing-mode PAY_PER_REQUEST
```

```text
ZADD leaderboard 4200 player:991
ZREVRANGE leaderboard 0 9 WITHSCORES
```

Exemple de capacité : un élément de 6 Ko lu avec cohérence forte nécessite 2 RCU par lecture (6 divisé par 4, arrondi au supérieur). À 500 lectures par seconde, cela représente 1 000 RCU, ou 500 RCU avec des lectures à cohérence éventuelle.

## Pièges courants

- **Une seule base de données pour chaque charge de travail.** Les besoins transactionnels, analytiques et de cache diffèrent.
- **Modéliser DynamoDB comme un schéma relationnel.** Partez des schémas d'accès.
- **Clés de partition chaudes.** Une clé telle que la date concentre les écritures. Ajoutez des suffixes ou choisissez une clé bien répartie.
- **Exécuter de l'analytique sur la base OLTP.** Cela ralentit l'application. Utilisez Redshift, Athena ou un réplica.
- **Choisir un outil de migration sans vérifier le changement de moteur.** Des moteurs différents nécessitent une conversion de schéma.
- **Ignorer la taille des éléments dans le calcul de capacité.** Les éléments volumineux multiplient les unités de capacité.

## Points clés de l'examen

- Choisir entre RDS, Aurora, DynamoDB, ElastiCache, Redshift et les autres bases de données spécialisées.
- Décider d'un moteur de base de données, notamment MySQL contre PostgreSQL et migrations homogènes contre hétérogènes.
- Planifier la capacité : classes d'instances, IOPS provisionnées, modes et unités de capacité DynamoDB.
- Reconnaître les schémas d'accès aux données : orienté lecture, orienté écriture, clé-valeur, analytique.
- Sélectionner des options de base de données sans serveur pour une charge variable.

## Résumé

- Choisissez la base de données selon le modèle de données et le schéma d'accès, et non par habitude.
- RDS et Aurora servent les charges relationnelles. Aurora ajoute l'évolutivité et la disponibilité natives du cloud.
- DynamoDB est le magasin clé-valeur et document sans serveur pour une latence de quelques millisecondes à grande échelle.
- ElastiCache et MemoryDB répondent aux besoins en mémoire. Redshift gère l'analytique.
- Les migrations homogènes utilisent des outils natifs ou DMS. Les migrations hétérogènes ajoutent la conversion de schéma.
- Planifiez la capacité avec les classes d'instances, les IOPS et les unités de capacité.
