---
id: saa-l-2.1e
exam: saa-c03
lang: fr
title: "Conception multicouche, mise en cache, accélération en périphérie et réplicas en lecture"
summary: "Concevez des architectures multicouches et appliquez la mise en cache, la diffusion de contenu, les réplicas en lecture et le bon type de stockage à chaque couche."
---

## Scénario

Un site d'actualités sert des millions de lecteurs. La page d'accueil est assemblée à chaque requête à partir d'une base de données relationnelle qui tourne à 90 % de CPU. Les images sont stockées sur les disques locaux des serveurs web, si bien qu'un nouveau serveur doit les copier avant de pouvoir servir. Les lecteurs en Asie se plaignent de pages lentes alors que les serveurs se trouvent en Irlande. Vous devez appliquer la mise en cache à plusieurs couches, déplacer le contenu statique vers le stockage adapté et décharger les lectures de la base de données.

## Ce qu'il faut savoir

### Architecture multicouche

Une conception multicouche sépare les responsabilités en niveaux : présentation (web), application (logique métier) et données. Chaque couche peut évoluer, être sécurisée et modifiée séparément. Correspondance typique sur AWS : CloudFront et ALB en périphérie et en entrée, EC2, conteneurs ou Lambda dans la couche applicative, et RDS, Aurora ou DynamoDB dans la couche données, avec des caches entre elles. Placez chaque couche dans ses propres sous-réseaux et n'autorisez la connexion qu'à la couche située au-dessus, à l'aide de références de groupes de sécurité.

### Stratégies de mise en cache

La mise en cache stocke une copie des données plus près du consommateur ou sur un support plus rapide. Elle peut intervenir à plusieurs niveaux :

| Couche | Service | Ce qu'il met en cache |
|---|---|---|
| Navigateur et périphérie | CloudFront | Contenu web statique et dynamique dans les emplacements périphériques mondiaux |
| API | Cache API Gateway | Réponses des méthodes REST API, avec un TTL |
| Application | ElastiCache for Redis OSS ou Valkey, ElastiCache for Memcached | Résultats de requêtes, données de session, fragments calculés |
| DynamoDB | DynamoDB Accelerator (DAX) | Lectures en microsecondes pour DynamoDB sans modifier le modèle de données |
| Base de données | Réplicas en lecture, réplicas Aurora | Pas un cache, mais décharge les lectures |

Stratégies à connaître :

- **Chargement paresseux (lazy loading / cache-aside)** : l'application vérifie le cache et, en cas d'absence, lit la base de données et remplit le cache. Seules les données demandées sont mises en cache, mais un défaut de cache coûte trois allers-retours et les données peuvent devenir obsolètes.
- **Écriture simultanée (write-through)** : chaque écriture va au cache et à la base de données, de sorte que le cache reste à jour mais contient des données qui ne seront peut-être jamais lues.
- **TTL (durée de vie)** : fait expirer les entrées pour limiter l'obsolescence.

ElastiCache propose Redis OSS/Valkey (types de données riches, persistance, réplication, basculement Multi-AZ, pub/sub) et Memcached (simple, multithread, sans réplication). Choisissez les moteurs compatibles Redis pour la plupart des conceptions et Memcached pour des caches simples partitionnés horizontalement.

### Accélération en périphérie avec CloudFront

Amazon CloudFront est un réseau de diffusion de contenu. Les requêtes sont acheminées vers l'emplacement périphérique le plus proche. Il met en cache le contenu selon une clé de cache, contrôlée par des politiques de cache, des TTL et des invalidations. Il prend en charge HTTPS, WAF, les URL signées, Lambda@Edge et CloudFront Functions pour une logique légère sur les requêtes, ainsi que le basculement d'origine entre deux origines. Il accélère aussi le contenu dynamique, car les connexions vers l'origine empruntent le réseau AWS. AWS Global Accelerator (traité dans les leçons réseau) constitue l'alternative pour les besoins non HTTP ou d'IP statiques.

### Réplicas en lecture

Un **réplica en lecture (read replica)** est une copie d'une base de données qui sert le trafic de lecture. RDS prend en charge les réplicas en lecture pour MySQL, MariaDB, PostgreSQL, Oracle et SQL Server, y compris les réplicas inter-Régions. La réplication est asynchrone, donc les réplicas peuvent accuser un léger retard, et une application doit tolérer des lectures légèrement obsolètes. Les réplicas en lecture augmentent la capacité de lecture, pas d'écriture, et peuvent être promus en bases autonomes (une étape possible de reprise après sinistre). Aurora dispose d'Aurora Replicas qui partagent le même volume de stockage, ce qui réduit le délai de réplication, et servent de cibles de basculement. L'application a besoin de points de terminaison distincts : le point de terminaison d'écriture pour les écritures et un point de terminaison de lecture qui répartit les lectures. Une **instance de secours Multi-AZ** est différente : elle sert à la haute disponibilité et ne traite pas les lectures dans un déploiement RDS Multi-AZ standard.

### Types de stockage et caractéristiques

| Type | Service | Accès | Usage typique |
|---|---|---|---|
| Objet | Amazon S3 | API HTTP, échelle illimitée, par objet | Images, médias, sauvegardes, lacs de données, sites web statiques |
| Bloc | Amazon EBS, stockage d'instance | Rattaché à une instance (EBS Multi-Attach dans des cas limités) | Volumes d'amorçage, bases de données, E/S aléatoires à faible latence |
| Fichier | Amazon EFS, Amazon FSx | Partagé par de nombreux clients via NFS ou SMB | Contenu partagé, répertoires personnels, applications migrées par lift-and-shift |

Déplacer les images utilisateur des disques d'instance vers S3 (et les servir via CloudFront) supprime l'état de la couche web et permet une mise à l'échelle libre.

### Services spécialisés

Choisissez le service de données adapté au schéma d'accès : DynamoDB pour du clé-valeur à grande échelle, ElastiCache pour le stockage en mémoire, OpenSearch Service pour la recherche, Redshift pour l'analytique, Neptune pour les graphes, Timestream pour les séries temporelles. Évitez de tout forcer dans une seule base de données relationnelle.

## Comment cela fonctionne en pratique

Améliorer le site d'actualités :

1. Placez CloudFront devant l'ALB avec une politique de cache qui conserve la page d'accueil pendant 60 secondes et les images pendant un jour. Origine : S3 pour les images (avec OAC) et ALB pour les pages.
2. Déplacez les images vers S3 et mettez à jour l'application pour qu'elle y écrive. Supprimez la dépendance au disque local.
3. Ajoutez un cluster ElastiCache for Redis. L'application met en cache le résultat de la requête de page d'accueil avec un TTL de 30 secondes en chargement paresseux.
4. Ajoutez deux réplicas en lecture RDS dans différentes AZ. Dirigez les requêtes de rapports et de recherche vers les points de terminaison des réplicas.
5. Stockez les sessions dans ElastiCache afin que n'importe quel serveur web puisse servir n'importe quel lecteur.
6. Surveillez `CacheHitRate` dans CloudFront, `CacheHits` et `Evictions` dans ElastiCache et `ReplicaLag` dans RDS.

Un extrait de chargement paresseux :

```python
def get_article(article_id):
    key = f"article:{article_id}"
    cached = redis.get(key)
    if cached:
        return json.loads(cached)
    row = db.query_one("SELECT * FROM articles WHERE id = %s", article_id)
    redis.setex(key, 300, json.dumps(row))
    return row
```

Créer un réplica en lecture depuis la CLI :

```bash
aws rds create-db-instance-read-replica --db-instance-identifier news-db-r1 --source-db-instance-identifier news-db
```

## Pièges courants

- **Mettre en cache sans plan d'invalidation.** Les utilisateurs voient du contenu obsolète. Utilisez des TTL et des invalidations ciblées.
- **Utiliser des réplicas en lecture pour la haute disponibilité.** Multi-AZ sert au basculement. Les réplicas servent à la montée en charge des lectures (bien qu'ils puissent être promus).
- **Supposer que les réplicas sont toujours à jour.** La réplication asynchrone peut avoir du retard.
- **Mettre en cache des pages personnalisées en périphérie par erreur.** Incluez les bons en-têtes ou cookies dans la clé de cache, ou contournez le cache.
- **Conserver les sessions en mémoire locale.** Une instance retirée lors de la réduction d'échelle les perd.
- **Choisir EFS pour ce que S3 fait mieux.** Le stockage objet coûte moins cher et évolue mieux pour le contenu statique.

## Points clés de l'examen

- Choisissez la couche de mise en cache : CloudFront, cache API Gateway, ElastiCache ou DAX.
- Distinguez le chargement paresseux et l'écriture simultanée, ainsi que Redis et Memcached.
- Déterminez quand les réplicas en lecture aident et quand Multi-AZ ou la mise en cache est la solution.
- Associez les types de stockage (objet, bloc, fichier) aux besoins de la charge de travail.
- Concevez des architectures multicouches où les niveaux sont sans état et évolutifs séparément.

## Résumé

- Les architectures multicouches séparent les couches web, application et données pour une mise à l'échelle et une sécurité indépendantes.
- Mettez en cache en périphérie (CloudFront), dans l'application (ElastiCache), pour DynamoDB (DAX) et au niveau de l'API.
- Le chargement paresseux remplit le cache à la demande. L'écriture simultanée le maintient à jour. Le TTL limite l'obsolescence.
- Les réplicas en lecture font évoluer les lectures de façon asynchrone. Multi-AZ fournit le basculement.
- Les stockages objet, bloc et fichier répondent à des schémas d'accès différents.
- Privilégiez des services de données spécialisés pour chaque schéma d'accès.
