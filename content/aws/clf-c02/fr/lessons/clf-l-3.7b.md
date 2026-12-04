---
id: clf-l-3.7b
exam: clf-c02
lang: fr
title: "Services d'analytique sur AWS : Kinesis, Glue, Athena, Redshift, EMR et Amazon Quick"
summary: "La chaîne d'analytique, de la collecte des données en flux jusqu'au catalogage, à l'interrogation, à l'entrepôt et aux tableaux de bord, et comment choisir entre Athena, Redshift, EMR et OpenSearch."
---

## Scénario

La même compagnie d'assurance dispose de plusieurs années de données de sinistres stockées sous forme de fichiers CSV et Parquet dans Amazon S3. Personne en dehors de l'équipe de développement ne peut les interroger, si bien que les responsables attendent une semaine pour chaque rapport. L'équipe télématique collecte aussi des données de conduite à partir d'appareils installés dans 40 000 voitures assurées, soit environ une mesure par voiture toutes les quelques secondes, et veut repérer une conduite dangereuse en moins d'une minute. L'équipe finance veut un tableau de bord mensuel du coût des sinistres par région. Le responsable analytique reçoit un ticket : « Rendre les données S3 interrogeables en SQL, traiter les données des voitures en temps réel et fournir à la finance un tableau de bord, sans acheter de centre de données ».

## Ce qu'il faut savoir

### La chaîne d'analytique

La plupart des conceptions analytiques suivent les mêmes étapes. Chaque service AWS couvre une ou deux d'entre elles.

| Étape | Question | Services |
|---|---|---|
| **Collecter** | Comment les données arrivent-elles, par lots ou en flux continu ? | Amazon Kinesis, Amazon Data Firehose, AWS DataSync |
| **Stocker** | Où les données résident-elles ? | Amazon S3 (lac de données), Amazon Redshift |
| **Cataloguer et transformer** | Que contiennent les données, et comment les nettoyer ? | AWS Glue |
| **Interroger et traiter** | Comment poser des questions aux données ? | Amazon Athena, Amazon Redshift, Amazon EMR, Amazon OpenSearch Service |
| **Visualiser** | Comment les personnes voient-elles les réponses ? | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** collecte et traite en temps réel de grands flux d'enregistrements de données. Les producteurs, comme les appareils installés dans les voitures, écrivent des enregistrements dans un flux. Les consommateurs, comme une fonction Lambda ou une application d'analytique, les lisent et agissent dessus en quelques secondes. **Amazon Data Firehose** (anciennement Kinesis Data Firehose) charge les données en flux vers des destinations comme S3, Redshift ou OpenSearch, avec peu de configuration. Utilisez Kinesis lorsque les données doivent être traitées à leur arrivée, et non des heures plus tard.

### AWS Glue

**AWS Glue** est un service serverless d'intégration de données. Ses composants :

- Les **crawlers** parcourent les données dans S3 et dans d'autres magasins, et déduisent le schéma.
- Le **AWS Glue Data Catalog** conserve les définitions de tables, afin que d'autres services, comme Athena et Redshift, sachent ce que contiennent les fichiers.
- Les **tâches ETL** extraient, transforment et chargent les données, par exemple pour convertir du CSV en Parquet ou joindre deux sources.

Glue est souvent la première étape qui rend un lac de données exploitable.

### Amazon Athena

**Amazon Athena** est un service de requêtes interactif et serverless, qui exécute du SQL standard directement sur les données d'Amazon S3. Il n'y a rien à charger et aucun serveur à gérer. Vous payez les données que chaque requête analyse, si bien que les formats en colonnes compressés, comme Parquet, et les données partitionnées réduisent le coût. Athena convient aux questions ponctuelles sur un lac de données.

### Amazon Redshift

**Amazon Redshift** est un entrepôt de données managé, d'une capacité de l'ordre du pétaoctet. Il stocke les données dans un format en colonnes optimisé pour des requêtes analytiques complexes sur de grands jeux de données, et de nombreux utilisateurs peuvent lancer des rapports en même temps. **Redshift Serverless** supprime le besoin de dimensionner des clusters. Choisissez Redshift pour des rapports complexes et fréquents sur des données structurées, lorsque la performance compte.

### Amazon EMR et Amazon OpenSearch Service

- **Amazon EMR** exécute des frameworks de données massives, comme Apache Spark et Apache Hadoop, sous forme de service managé, pour le traitement à grande échelle et la préparation pour l'apprentissage automatique.
- **Amazon OpenSearch Service** fournit la recherche et l'analyse de journaux, souvent utilisées pour les journaux d'applications et la recherche plein texte.

### Amazon Quick

**Amazon Quick** (anciennement Amazon QuickSight) fournit des tableaux de bord de business intelligence et une analyse assistée par l'IA. Les utilisateurs se connectent à des sources comme Athena, Redshift ou S3, construisent des visualisations et partagent les tableaux de bord dans le navigateur. C'est ainsi que la finance voit le coût des sinistres sans écrire de SQL.

### Choisir un service de requêtes

| Besoin | Choisir | Pourquoi |
|---|---|---|
| Du SQL occasionnel sur des fichiers dans S3 | Athena | Serverless, paiement par requête, aucun chargement |
| Des rapports complexes et fréquents sur de grandes données structurées | Redshift | Entrepôt de données conçu pour la performance analytique |
| Un traitement Spark ou Hadoop personnalisé | EMR | Frameworks open source managés |
| Recherche et analyse de journaux | OpenSearch Service | Recherche plein texte et tableaux de bord de journaux |
| Réagir aux données en quelques secondes | Kinesis Data Streams | Diffusion en temps réel |

## Comment cela fonctionne en pratique

Le responsable analytique dessine la conception.

```text
Chemin par lots (fichiers de sinistres)
  Bucket S3 claims-lake/raw/        CSV et Parquet, 6 ans
  Crawler Glue                      crée les tables dans le Data Catalog
  Tâche ETL Glue (chaque nuit)      CSV vers Parquet, partitionné par année/mois
  Athena                            SQL pour les analystes et les responsables
  Amazon Quick                      tableau de bord finance, actualisé chaque jour

Chemin en flux (télématique automobile)
  Appareils                         écrivent les relevés dans Kinesis Data Streams
  Consommateur Lambda               signale les freinages brusques en quelques secondes
  Amazon Data Firehose              envoie tous les relevés vers S3 pour l'historique
```

### Première requête dans Athena

Une fois le crawler exécuté, la table `claims` apparaît dans le Data Catalog. Un analyste ouvre la console Athena et lance :

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena ne lit que la partition 2026, si bien que la requête analyse une petite partie des données et coûte peu. Les responsables obtiennent désormais leurs réponses le jour même.

### Pourquoi ne pas prendre Redshift dès le premier jour

Redshift servirait bien des rapports quotidiens lourds, pour de nombreux utilisateurs. Aujourd'hui, l'entreprise lance quelques dizaines de requêtes par jour : le modèle de paiement par requête d'Athena est donc moins cher et ne demande aucune planification de capacité. Le responsable note un déclencheur pour réexaminer le choix : si le volume ou la complexité des requêtes augmente au point que la performance souffre, il faudra charger les données curées dans Redshift Serverless.

### Le tableau de bord finance

Dans Amazon Quick, l'analyste finance se connecte à Athena comme source de données, choisit la table des sinistres curée et construit une carte du coût par région ainsi qu'une courbe de tendance mensuelle. Le tableau de bord est partagé avec les responsables finance, qui le consultent dans le navigateur sans accès aux données brutes.

## Pièges courants

- **Utiliser Redshift pour quelques requêtes ponctuelles sur des fichiers S3.** Athena est plus simple et moins cher pour cela.
- **Utiliser Athena pour des alertes en temps réel.** Athena interroge des données stockées ; Kinesis traite les flux à leur arrivée.
- **Oublier le Data Catalog.** Athena a besoin de définitions de tables, que les crawlers Glue créent.
- **Analyser du CSV brut à chaque fois.** Convertissez en Parquet et partitionnez pour réduire le coût et le temps des requêtes.
- **Confondre Amazon Quick avec une base de données.** Il visualise les données de leurs sources ; il ne remplace pas l'entrepôt.

## Points clés de l'examen

- Associer un besoin à Kinesis, Glue, Athena, Redshift, EMR, OpenSearch Service ou Amazon Quick.
- Savoir qu'Athena exécute du SQL directement sur les données S3 et facture à la requête.
- Reconnaître Glue comme le service serverless d'ETL et de catalogue de données.
- Distinguer le streaming en temps réel (Kinesis) de l'analytique par lots (Athena, Redshift).
- Identifier Amazon Quick, anciennement QuickSight, comme le service de business intelligence et de tableaux de bord.

## Résumé

- L'analytique sur AWS suit les étapes collecter, stocker, cataloguer, interroger et visualiser.
- Kinesis collecte et traite les données en flux en temps réel ; Firehose livre les flux vers le stockage.
- Glue explore, catalogue et transforme les données ; Athena interroge S3 en SQL sans chargement.
- Redshift est l'entrepôt de données pour les rapports analytiques lourds ; EMR exécute Spark et Hadoop.
- Amazon Quick transforme les résultats de requêtes en tableaux de bord partagés.
