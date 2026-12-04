---
id: saa-l-3.5
exam: saa-c03
lang: fr
title: "Ingestion et streaming de données : Kinesis, Firehose, MSK et modèles d'ingestion"
summary: "Sélectionnez les services de streaming et d'ingestion selon la fréquence, le volume, l'ordonnancement et les consommateurs, et sécurisez les points d'ingestion."
---

## Scénario

Une entreprise de compteurs intelligents collecte des relevés de deux millions d'appareils chaque minute. L'équipe analytique souhaite des tableaux de bord en quelques secondes, une copie de chaque enregistrement dans S3 pour une analyse ultérieure, et une alerte lorsqu'un relevé est hors plage. L'architecture actuelle écrit chaque relevé directement dans une base de données relationnelle, qui peine lors des pics de charge. On vous demande de concevoir la couche d'ingestion.

## Ce qu'il faut savoir

### Modèles d'ingestion

Choisissez le modèle selon la fréquence et le volume des données ainsi que la rapidité requise :

| Modèle | Fréquence | Exemples | Services |
|---|---|---|---|
| Lot (batch) | Périodique (horaire, quotidienne) | Exports de bases de données, journaux, dépôts de fichiers | DataSync, Transfer Family, téléversements S3, Glue, DMS |
| Micro-lot ou quasi temps réel | De quelques secondes à quelques minutes | Flux de clics vers un lac de données | Data Firehose |
| Streaming (temps réel) | Continu, inférieur à la seconde | Télémétrie IoT, détection de fraude, journaux | Kinesis Data Streams, MSK |
| Capture des données modifiées (CDC) | Continu | Réplication de bases de données | DMS, DynamoDB Streams |

Sécurité de l'ingestion : authentifiez les producteurs (IAM, Cognito, X.509 pour l'IoT), chiffrez en transit et au repos avec KMS, restreignez les points de terminaison avec des points de terminaison VPC et des politiques de ressources, et appliquez le moindre privilège aux producteurs et consommateurs.

### Amazon Kinesis Data Streams

Kinesis Data Streams ingère et stocke des enregistrements ordonnés en vue de leur relecture. Un flux est constitué de **shards** (en mode provisionné), chaque shard acceptant jusqu'à 1 Mo par seconde ou 1 000 enregistrements par seconde en écriture et prenant en charge jusqu'à 2 Mo par seconde en lecture. Le mode à la demande met les shards à l'échelle automatiquement. La **clé de partition** détermine le shard, et les enregistrements ayant la même clé restent ordonnés. La rétention est de 24 heures par défaut et peut être étendue jusqu'à 365 jours. Les consommateurs lisent via la bibliothèque Kinesis Client Library, les mappages de source d'événements Lambda ou le **fan-out amélioré**, qui attribue à chaque consommateur un débit de lecture dédié. Utilisez-le lorsque vous avez besoin de traitement en temps réel, de relecture, de plusieurs consommateurs indépendants et d'une logique personnalisée.

### Amazon Data Firehose

Firehose (anciennement Kinesis Data Firehose) est un service de livraison entièrement géré. Il met en tampon les données entrantes par taille ou par durée, les transforme éventuellement avec Lambda, convertit les formats (JSON vers Parquet ou ORC), les compresse et les livre vers S3, Redshift, OpenSearch Service, Splunk, des tables Apache Iceberg et des points de terminaison HTTP. Il n'y a aucun shard à gérer, et la livraison s'effectue en quasi temps réel avec une mise en tampon de quelques secondes à quelques minutes. Utilisez-le pour déposer des données en streaming dans un lac de données. Il n'offre ni relecture ni consommateurs personnalisés.

### Amazon MSK (Managed Streaming for Apache Kafka)

Amazon MSK exécute des clusters Apache Kafka (provisionnés ou sans serveur). Choisissez-le lorsque vous utilisez déjà des API, des connecteurs et des outils Kafka, ou lorsque vous avez besoin d'un très grand nombre de rubriques et de groupes de consommateurs avec la sémantique Kafka. MSK Connect exécute les connecteurs Kafka Connect. Kinesis est plus simple à exploiter, tandis que MSK apporte la compatibilité.

### Traitement de flux avec Amazon Managed Service for Apache Flink

Flink traite les flux avec SQL ou Java et Python pour calculer des agrégations fenêtrées, des jointures et la détection d'anomalies. Il lit depuis Kinesis ou MSK et écrit vers S3, Kinesis, OpenSearch ou des bases de données.

### Comparaison des services

| Exigence | Choix |
|---|---|
| Traitement personnalisé en temps réel, relecture, plusieurs consommateurs | Kinesis Data Streams |
| Chargement de données en streaming dans S3 ou Redshift sans code | Data Firehose |
| Applications Kafka existantes | Amazon MSK |
| Analytique fenêtrée sur flux | Managed Service for Apache Flink |
| File de travail découplée, sans ordre entre consommateurs | SQS |
| Appareils IoT avec prise en charge de protocoles et règles | AWS IoT Core |

### Dimensionnement et capacité

Estimez le débit : nombre d'enregistrements par seconde multiplié par la taille d'un enregistrement. Pour le parc de compteurs, 2 millions d'appareils envoyant chacun un relevé de 500 octets par minute représentent environ 33 333 enregistrements par seconde et environ 16,7 Mo par seconde. Avec des shards provisionnés à 1 Mo par seconde par shard, il vous faut au moins 17 shards, avec une marge pour les pics et les clés de partition inégales. Le mode à la demande gère cela sans planification, à un coût unitaire plus élevé. Utilisez les identifiants d'appareil comme clés de partition (cardinalité élevée) pour éviter les shards saturés. Surveillez `WriteProvisionedThroughputExceeded` et `GetRecords.IteratorAgeMilliseconds` pour détecter le retard.

## Comment cela fonctionne en pratique

Architecture pour l'entreprise de compteurs :

1. Les appareils publient via AWS IoT Core. Une règle IoT écrit chaque relevé dans un flux Kinesis Data Streams (mode à la demande), avec l'identifiant de l'appareil comme clé.
2. Un consommateur Lambda (ou une application Flink) évalue les seuils et publie les alertes vers SNS.
3. Data Firehose lit depuis le même flux (en tant que consommateur) et livre des fichiers Parquet dans S3, partitionnés par date, avec un tampon de 5 minutes.
4. Un tableau de bord lit les agrégats que Flink écrit dans OpenSearch Service ou DynamoDB.
5. Tous les producteurs et consommateurs utilisent des rôles IAM avec le moindre privilège. Le flux est chiffré avec une clé KMS gérée par le client. Des points de terminaison VPC d'interface gardent le trafic des consommateurs privé.

```bash
aws kinesis create-stream --stream-name meter-readings --stream-mode-details StreamMode=ON_DEMAND
aws kinesis put-record --stream-name meter-readings --partition-key device-4417 --data "$(echo -n '{"kwh":1.82}' | base64)"
```

Résumé de la configuration du flux de livraison Firehose : source flux Kinesis, conversion du format d'enregistrement vers Parquet à l'aide d'un schéma de table Glue, préfixe S3 de destination `readings/year=!{timestamp:yyyy}/month=!{timestamp:MM}/`, tampon de 128 Mo ou 300 secondes, compression Snappy.

Lorsque vous choisissez un service d'ingestion, estimez également le coût au volume attendu : Kinesis Data Streams facture par shard ou par débit à la demande, Firehose selon les données ingérées et traitées, et MSK selon l'instance de courtier et le stockage. Une petite preuve de concept avec des données réalistes donne de meilleurs chiffres qu'une estimation approximative.

## Pièges courants

- **Écrire chaque événement directement dans une base de données.** Utilisez un flux ou une file d'attente pour absorber les pics.
- **Clés de partition mal choisies.** Les clés à faible cardinalité créent des shards saturés et une limitation du débit.
- **Utiliser Firehose alors que vous avez besoin de relecture ou de consommateurs personnalisés.** Utilisez Data Streams.
- **Sous-dimensionner les shards provisionnés.** Tenez compte des pics et des clés déséquilibrées, ou utilisez le mode à la demande.
- **Ignorer le retard des consommateurs.** Surveillez l'âge de l'itérateur. Un consommateur lent perd des données lorsque la rétention expire.
- **Laisser les points de terminaison d'ingestion ouverts.** Exigez l'authentification et le chiffrement.

## Points clés de l'examen

- Choisissez Kinesis Data Streams, Firehose, MSK ou SQS pour l'ingestion selon la latence, la relecture et les consommateurs.
- Dimensionnez les flux d'après le débit et choisissez une bonne clé de partition.
- Sélectionnez le modèle d'ingestion : lot, micro-lot, streaming.
- Sécurisez l'ingestion avec IAM, KMS et des points de terminaison VPC.
- Concevez une architecture de streaming qui dépose les données dans un lac de données et prend en charge les alertes en temps réel.

## Résumé

- Choisissez le modèle d'ingestion en fonction de la fréquence et du volume.
- Kinesis Data Streams stocke des enregistrements ordonnés pour la relecture avec plusieurs consommateurs.
- Firehose livre des données en streaming vers S3, Redshift et d'autres destinations avec transformation et conversion de format.
- MSK fournit un Kafka géré. Flink traite les flux.
- Dimensionnez les shards selon le nombre d'enregistrements par seconde et leur taille, et utilisez des clés à forte cardinalité.
- Sécurisez les producteurs, les consommateurs et les points de terminaison.
