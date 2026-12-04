---
id: saa-l-4.3
exam: saa-c03
lang: fr
title: "Bases de données optimisées pour les coûts : modes de capacité, options sans serveur, capacité réservée et bon moteur"
summary: "Comment réduire les coûts de bases de données sur AWS en choisissant le bon moteur, le mode de capacité DynamoDB, Aurora Serverless v2, les instances réservées, les réplicas en lecture et la mise en cache, ainsi qu'en dimensionnant stockage et sauvegardes."
---

## Scénario

Une startup SaaS exploite trois bases de données. Une grande instance RDS for PostgreSQL sert l'application principale ; le CPU est en moyenne à 20 % mais connaît des pics lors des rapports de fin de mois. Une table DynamoDB pour les données de session est provisionnée en permanence pour le trafic de pointe, bien que le trafic ne soit élevé que pendant les heures ouvrées européennes. Et un cluster Aurora de développement tourne 24/7 alors que les développeurs l'utilisent quelques heures par jour. Les fondateurs souhaitent réduire la facture de bases de données sans ralentir le produit.

## Ce qu'il faut savoir

### Choisir d'abord le bon moteur

L'optimisation la moins coûteuse consiste à utiliser la base de données adaptée à la charge de travail :

| Besoin | Bon choix | Pourquoi |
|---|---|---|
| Relationnel, transactions, jointures | Amazon RDS ou Aurora | Moteurs SQL gérés |
| Clé-valeur ou document à toute échelle | Amazon DynamoDB | Sans serveur, paiement à la requête ou à la capacité |
| Analytique sur de grands jeux de données | Amazon Redshift, ou Athena sur S3 | En colonnes ou requête sur place |
| Mise en cache des lectures fréquentes | Amazon ElastiCache | En mémoire, réduit la charge sur la base |
| Séries temporelles, graphes, registre | Services dédiés | Évite de les forcer dans un seul moteur |

Exécuter l'analytique sur la base OLTP de production impose souvent une instance surdimensionnée. Déplacer le reporting vers un réplica en lecture ou vers des services d'analytique permet de réduire l'instance principale.

### Modes de capacité DynamoDB

- **On-demand** : paiement par requête de lecture et d'écriture ; aucune planification de capacité. Idéal pour les charges inconnues, irrégulières ou nouvelles.
- **Provisioned** : définissez des unités de capacité de lecture et d'écriture ; utilisez l'**auto scaling** pour suivre une utilisation cible. Moins cher pour un trafic prévisible et régulier. La **capacité réservée** accorde une remise supplémentaire pour un débit provisionné engagé.
- Classes de tables : **Standard** et **Standard-Infrequent Access** (coût de stockage moindre pour les tables surtout stockées plutôt que lues).
- **TTL** supprime automatiquement les éléments expirés sans coût d'écriture, ce qui convient aux sessions.

### Options relationnelles

- **Dimensionnez correctement** les instances à l'aide de CloudWatch et Performance Insights.
- Les **Reserved Instances** pour RDS et Aurora offrent des remises pour 1 ou 3 ans d'utilisation régulière.
- **Aurora Serverless v2** adapte la capacité par unités de capacité Aurora granulaires (ACU) entre un minimum et un maximum, afin de payer ce que vous consommez. Utile pour les charges variables et le développement.
- Les **réplicas en lecture** déchargent le trafic de lecture afin que le primaire puisse être plus petit ; les réplicas ont un coût, ajoutez-les donc pour une réelle charge de lecture.
- **Stockage** : stockage gp3 pour RDS lorsque c'est adapté ; supprimez les instantanés manuels devenus inutiles ; réglez la rétention des sauvegardes automatiques selon la politique requise.
- **Arrêtez** les instances RDS hors production lorsqu'elles ne servent pas (elles redémarrent automatiquement après un certain délai, planifiez donc les arrêts).

### Mise en cache

**ElastiCache** (Redis OSS, Valkey ou Memcached) stocke les lectures fréquentes en mémoire. Un cache peut réduire la taille des instances de base de données et le nombre de réplicas en lecture, tout en améliorant la latence. **DynamoDB Accelerator (DAX)** met en cache les lectures DynamoDB. La mise en cache ajoute du coût et de la complexité ; utilisez-la lorsque les profils de lecture se répètent.

## Comment cela fonctionne en pratique

Le plan de la startup :

```text
RDS PostgreSQL principal (db.r6g.4xlarge, 20 % CPU) :
  * Performance Insights : les rapports de fin de mois provoquent les pics
  * Ajouter un réplica en lecture pour le reporting ; y pointer l'outil BI
  * Redimensionner le primaire vers db.r6g.2xlarge après tests ; acheter une RI 1 an pour le primaire
Table de sessions dans DynamoDB (provisionnée pour le pic 24/7) :
  * Passer en provisionné avec auto scaling (cible 70 %) ou en on-demand si le trafic est erratique
  * Activer TTL sur expires_at afin que les anciennes sessions soient supprimées gratuitement
Cluster Aurora de développement :
  * Convertir vers Aurora Serverless v2 avec min 0.5 ACU, max 8 ACU
  * Mise à l'échelle planifiée ou arrêt hors heures ouvrées lorsque pris en charge
Lectures fréquentes du catalogue produits :
  * ElastiCache devant RDS pour l'API catalogue ; taux de succès du cache de 85 % mesuré
```

Activation de DynamoDB TTL avec la CLI :

```text
aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification "Enabled=true, AttributeName=expires_at"
```

### Mesurer avant et après

Enregistrez les métriques de référence (CPU, IOPS en lecture et écriture, capacité consommée, taux de succès du cache) ainsi que le coût mensuel de chaque base de données avant les modifications. Après chaque étape, comparez les deux. Une modification de base de données qui fait économiser de l'argent mais augmente la latence pour les clients n'est pas un gain ; surveillez donc les temps de réponse de l'application parallèlement à la facture.

### Transfert de données et sauvegardes

Les coûts de base de données incluent plus que les instances. La réplication inter-AZ, les réplicas en lecture interrégionaux, les copies d'instantanés vers d'autres régions et le transfert de données vers les clients ajoutent tous des frais. Conservez les réplicas en lecture dans la même région sauf besoin de reprise après sinistre ou de latence, et fixez la rétention des sauvegardes selon les objectifs de récupération plutôt que « le plus longtemps possible ».

### Stockage, E/S et licences

Le coût d'une base de données provient aussi du stockage et des E/S. **Aurora** propose deux configurations de stockage : Aurora Standard, qui facture les requêtes d'E/S, et **Aurora I/O-Optimized**, qui supprime les frais d'E/S par requête en échange d'un prix d'instance et de stockage plus élevé ; les charges intensives en E/S économisent souvent avec I/O-Optimized. Pour RDS, choisissez le type de stockage d'après les IOPS mesurées et évitez de provisionner des IOPS inutilisées. Les moteurs commerciaux ajoutent des coûts de licence : la tarification **licence incluse** les regroupe, tandis que **BYOL (Bring Your Own License)** utilise des licences existantes. Migrer des charges adaptées de moteurs commerciaux vers des moteurs open source tels que PostgreSQL ou MySQL, ou vers Aurora, peut supprimer entièrement les coûts de licence, bien qu'il faille peser l'effort de migration.

### Archiver les anciennes données

Les anciennes lignes rarement interrogées peuvent être déplacées hors de la base chaude vers un stockage moins coûteux, comme des exports vers S3 interrogés avec Athena. Cela maintient la base principale plus petite, ce qui réduit les coûts d'instance, de stockage et de sauvegarde, et améliore souvent les performances sur les données récentes.

### Responsabilité et revue

Attribuez un propriétaire à chaque base de données et examinez son coût et son utilisation chaque trimestre avec lui. Vérifiez la couverture en instances réservées, les réplicas en lecture inutilisés, la rétention des sauvegardes, les instantanés manuels et la croissance du stockage. La plupart du gaspillage provient de ressources créées pour un court projet que personne n'a pensé à supprimer ; balisez donc les bases de données avec un projet et une date d'expiration lorsque c'est possible.

Consignez les décisions de chaque revue dans le rapport de coûts du propriétaire.

## Pièges courants

- **Provisionner DynamoDB pour le pic 24/7** au lieu d'utiliser l'auto scaling ou le mode on-demand.
- **Exécuter des rapports sur le primaire**, ce qui impose une instance surdimensionnée.
- **Acheter des RI avant de dimensionner correctement.**
- **Ajouter des réplicas en lecture à peine utilisés.**
- **Laisser les bases de développement allumées en permanence.**
- **Ignorer TTL** pour les données qui expirent naturellement.

## Points clés de l'examen

- Choisissez le moteur de base de données et le mode de capacité qui minimisent le coût pour une charge de travail.
- Comparez DynamoDB on-demand, provisionné avec auto scaling et la capacité réservée.
- Utilisez Aurora Serverless v2, les RI RDS, les réplicas en lecture et le juste dimensionnement.
- Appliquez la mise en cache avec ElastiCache ou DAX lorsqu'elle réduit le coût de la base de données.

## Résumé

- Choisissez le bon moteur avant d'optimiser les instances.
- DynamoDB on-demand convient au trafic irrégulier ; le mode provisionné avec auto scaling convient au trafic régulier.
- Aurora Serverless v2 convient aux charges variables et au développement.
- Les réplicas en lecture et les caches permettent de réduire la taille du primaire.
- Utilisez TTL, la rétention des sauvegardes et la planification pour éliminer le gaspillage.
