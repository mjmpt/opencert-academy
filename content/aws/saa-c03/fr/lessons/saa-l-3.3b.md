---
id: saa-l-3.3b
exam: saa-c03
lang: fr
title: "Performances des bases de données : réplicas en lecture, mise en cache, gestion des connexions et migration"
summary: "Améliorez les performances des bases de données avec les réplicas en lecture, ElastiCache et DAX, RDS Proxy, un stockage adapté et la bonne stratégie de migration avec DMS."
---

## Scénario

Un site de réservation de voyages constate un ralentissement de sa base de données relationnelle au début de chaque promotion saisonnière. La surveillance montre que 85 % des requêtes sont des lectures de tables de tarifs qui changent toutes les quelques minutes, que l'application ouvre une nouvelle connexion pour chaque requête, et qu'une seconde équipe souhaite déplacer une base de reporting Oracle sur site vers AWS avec un temps d'arrêt minimal. Vous devez supprimer la pression en lecture, maîtriser les connexions et planifier la migration.

## Ce qu'il faut savoir

### Lire les symptômes

Identifiez le goulot d'étranglement avant de choisir un outil. CloudWatch et Performance Insights indiquent le CPU, la mémoire, les IOPS, la latence, le nombre de connexions, les événements d'attente et les requêtes SQL les plus coûteuses. Si le CPU est élevé à cause de lectures identiques répétées, la mise en cache aide. Si les lectures sont nombreuses mais différentes, les réplicas aident. Si les connexions posent problème, un proxy aide. Si une seule requête lente domine, un index ou une réécriture de requête aide en premier. L'augmentation de la taille de l'instance (une classe plus grande) est la réponse verticale simple, mais elle a une limite supérieure.

### Réplicas en lecture

Un réplica en lecture traite les requêtes en lecture seule à partir d'une copie du nœud principal, répliquée de manière asynchrone. Dans RDS, vous créez des réplicas pour MySQL, MariaDB, PostgreSQL, Oracle et SQL Server, dans la même Région ou dans une autre (réplicas inter-Régions). Chaque réplica possède son propre point de terminaison, et l'application choisit où envoyer les requêtes ou utilise un point de terminaison proxy lecteur. Les réplicas peuvent être promus en bases autonomes. Dans Aurora, les réplicas partagent le volume du cluster ; le décalage est donc généralement de l'ordre de la milliseconde, et le **point de terminaison de lecteur** répartit la charge entre eux. Aurora Auto Scaling ajoute ou supprime des réplicas selon le CPU ou les connexions.

Utilisez des réplicas en lecture pour : les charges orientées lecture, les requêtes de reporting et d'analytique qui ralentiraient le nœud principal, le service des utilisateurs dans une autre Région et comme élément d'un plan de reprise après sinistre. N'attendez pas d'eux qu'ils fassent évoluer les écritures, et concevez l'application pour le **décalage de réplication** : un utilisateur qui vient d'enregistrer une réservation ne doit pas lire une ancienne copie. Lisez vos propres écritures sur le nœud principal pendant quelques secondes, ou dirigez cette session vers le nœud d'écriture.

### Mise en cache avec ElastiCache et DAX

Un cache sert les lectures fréquentes depuis la mémoire. **ElastiCache** (Redis OSS ou Valkey, Memcached) se place à côté de RDS ou Aurora : l'application vérifie d'abord le cache (chargement paresseux), met à jour lors des écritures (write-through) et définit un TTL. Redis prend en charge la réplication, le basculement Multi-AZ, la persistance et des types riches tels que les ensembles triés et les flux. Memcached est multithread et simple. Les options sans serveur évoluent automatiquement.

**DynamoDB Accelerator (DAX)** est un cache en mémoire write-through conçu pour DynamoDB. Il réduit la latence de lecture de la milliseconde à la microseconde et est compatible avec l'API : l'application remplace le client DynamoDB par le client DAX. Il convient aux lectures répétées des mêmes éléments sur des charges orientées lecture. Il n'aide pas pour les lectures à cohérence forte qui contournent le cache ni pour les charges orientées écriture.

| Question | Utiliser |
|---|---|
| Lectures répétées de données relationnelles évoluant rarement | ElastiCache devant RDS ou Aurora |
| Lectures répétées d'éléments DynamoDB | DAX |
| Nombreuses lectures différentes, tolérant quelques secondes de décalage | Réplicas en lecture |
| Magasin de sessions, classements | ElastiCache for Redis ou MemoryDB |
| Réponses HTTP, ressources statiques | CloudFront |

### Gestion des connexions avec RDS Proxy

Les bases de données gèrent un nombre limité de connexions simultanées. Les fonctions Lambda et les grands parcs de conteneurs peuvent en ouvrir des milliers. **RDS Proxy** met en pool et partage les connexions, les maintient actives, réduit le CPU utilisé pour l'ouverture et la fermeture des connexions et prend en charge l'authentification IAM et Secrets Manager. Il offre également un basculement plus rapide et plus fluide. Il prend en charge MySQL, PostgreSQL, MariaDB et SQL Server sur RDS et Aurora. Associez-le à Lambda lorsque celui-ci se connecte à une base de données dans un VPC.

### Réglage du stockage et des instances

Adaptez le stockage aux E/S : gp3 pour un usage général avec IOPS ajustables, io2 pour des IOPS élevées et soutenues. Le stockage Aurora évolue automatiquement et sa configuration I/O-Optimized supprime les frais par E/S pour les charges intensives. Utilisez des classes d'instances disposant d'assez de mémoire pour que l'ensemble de travail tienne dans le pool de tampons. Activez **Performance Insights** et la surveillance améliorée pour la visibilité. Les groupes de paramètres contiennent les réglages du moteur. Pour DynamoDB, les performances reposent sur une bonne conception des clés, une capacité suffisante (ou à la demande), l'évitement des partitions chaudes et l'utilisation d'index.

### Migration avec AWS DMS et SCT

**AWS Database Migration Service (DMS)** déplace les données d'une source vers une cible à l'aide d'une instance de réplication (ou DMS Serverless). Il effectue un **chargement complet** puis une **capture des données modifiées (CDC)** en continu, afin que la source reste en ligne jusqu'au basculement avec un temps d'arrêt minimal. Pour les migrations **homogènes**, DMS peut déplacer les données directement et des outils natifs (tels que `pg_dump` ou Oracle Data Pump) peuvent aider. Pour les migrations **hétérogènes**, **AWS Schema Conversion Tool (SCT)** ou DMS Schema Conversion convertit les schémas, le code et les procédures stockées, et signale ce qui nécessite une reprise manuelle. DMS charge également des données dans S3, Redshift, DynamoDB et des flux.

## Comment cela fonctionne en pratique

Correction du site de réservation :

1. Activez Performance Insights et confirmez que la requête de consultation des tarifs représente 70 % de la charge.
2. Ajoutez un cluster ElastiCache for Redis avec Multi-AZ. Mettez les résultats de tarifs en cache pendant 120 secondes par chargement paresseux.
3. Créez deux réplicas Aurora et envoyez le trafic de recherche et de reporting vers le point de terminaison de lecteur. Conservez les lectures de confirmation de réservation sur le nœud d'écriture.
4. Placez un RDS Proxy devant le cluster. L'application et la fonction Lambda d'alerte de prix se connectent au point de terminaison du proxy.
5. Pour la base de reporting Oracle : exécutez SCT pour évaluer la conversion vers Aurora PostgreSQL, convertissez le schéma, lancez un chargement complet DMS avec CDC et basculez pendant une courte fenêtre.

```bash
aws rds create-db-instance --db-instance-identifier fares-r1 --db-cluster-identifier fares-cluster \
  --db-instance-class db.r6g.xlarge --engine aurora-postgresql
aws rds create-db-proxy --db-proxy-name fares-proxy --engine-family POSTGRESQL \
  --auth '[{"AuthScheme":"SECRETS","SecretArn":"arn:aws:secretsmanager:eu-west-1:111122223333:secret:fares-db","IAMAuth":"DISABLED"}]' \
  --role-arn arn:aws:iam::111122223333:role/proxy-secrets --vpc-subnet-ids subnet-0a subnet-0b
```

Vérification du cache dans le code applicatif avec repli :

```python
fare = cache.get(key)
if fare is None:
    fare = reader_db.fetch_fare(route)
    cache.setex(key, 120, fare)
```

## Pièges courants

- **Ajouter des réplicas pour un problème d'écriture.** Les réplicas n'absorbent que les lectures.
- **Lire des données tout juste écrites depuis un réplica.** Le décalage affiche d'anciennes données. Lisez sur le nœud d'écriture lorsque nécessaire.
- **Mettre en cache sans TTL ni invalidation.** Les tarifs et les stocks deviennent obsolètes.
- **Ouvrir une connexion par invocation Lambda.** Utilisez RDS Proxy.
- **Utiliser DMS sans convertir le schéma entre moteurs différents.** DMS déplace les données, SCT convertit la structure.
- **Optimiser l'infrastructure avant la requête.** Un index manquant l'emporte sur n'importe quelle instance plus grande.

## Points clés de l'examen

- Choisir les réplicas en lecture, la mise en cache ou un proxy selon le symptôme (lectures, lectures répétées, connexions).
- Choisir DAX pour DynamoDB et ElastiCache pour les caches relationnels.
- Configurer les lecteurs Aurora et le point de terminaison de lecteur, et comprendre le décalage de réplication.
- Planifier les migrations homogènes et hétérogènes avec DMS et SCT, avec CDC pour un temps d'arrêt minimal.
- Adapter les paramètres de stockage et d'instance au schéma d'E/S.

## Résumé

- Diagnostiquez d'abord : Performance Insights et CloudWatch montrent où passe le temps.
- Les réplicas en lecture font évoluer les lectures de façon asynchrone. Les réplicas Aurora partagent le stockage et offrent un faible décalage.
- ElastiCache et DAX servent les lectures répétées depuis la mémoire.
- RDS Proxy met les connexions en pool pour Lambda et les grands parcs.
- DMS avec CDC migre avec peu de temps d'arrêt. SCT convertit les schémas entre moteurs.
- Optimisez les requêtes et les index avant d'augmenter le matériel.
