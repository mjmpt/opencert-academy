---
id: saa-l-3.5b
exam: saa-c03
lang: fr
title: "Lacs de données, transformation et analytique : S3, Glue, Lake Formation, Athena, EMR et QuickSight"
summary: "Construisez et sécurisez un lac de données, transformez les données entre formats et choisissez les services de requête et de visualisation."
---

## Scénario

Une chaîne de distribution souhaite disposer d'un emplacement unique pour les données de ventes issues des magasins, du site web et de son CRM. Aujourd'hui, les analystes copient des exports CSV sur leurs ordinateurs portables. Les requêtes portant sur une année de CSV dans S3 prennent plusieurs minutes et coûtent cher. L'équipe de conformité veut que les données financières ne soient visibles que par le groupe finance, et le marketing ne doit pas voir les adresses e-mail des clients. Vous devez concevoir un lac de données avec des couches de transformation, d'interrogation et de visualisation.

## Ce qu'il faut savoir

### Éléments constitutifs d'un lac de données

Un **lac de données** stocke les données brutes et traitées dans leur format d'origine à toute échelle, généralement dans Amazon S3, et s'appuie sur des services distincts pour le catalogage, la transformation, la gouvernance, l'interrogation et la visualisation. Zones typiques : brute (atterrissage), nettoyée ou organisée (formats normalisés) et consommation (agrégats pour le reporting). S3 offre durabilité, faible coût, classes de stockage et notifications d'événements. Partitionnez les données selon des colonnes telles que la date, par exemple `s3://lake/sales/year=2026/month=11/`, afin que les requêtes ne parcourent que ce dont elles ont besoin.

### Formats de données

Le format modifie le coût et la vitesse. **CSV** et **JSON** sont orientés lignes, lisibles et lents à parcourir. **Apache Parquet** et **ORC** sont des formats **orientés colonnes** et compressés qui permettent à une requête de ne lire que les colonnes nécessaires, ce qui réduit les octets parcourus et le coût. Convertir le CSV en Parquet avec compression et partitionnement constitue l'optimisation standard. Avro convient au streaming orienté lignes et à l'évolution de schéma. Les formats de table comme Apache Iceberg ajoutent les transactions ACID, l'évolution de schéma et le voyage dans le temps sur S3.

### AWS Glue

Glue est un service d'intégration de données sans serveur. Composants :

- **Glue Data Catalog** : référentiel central de métadonnées (bases de données, tables, schémas, partitions) utilisé par Athena, Redshift Spectrum, EMR et Lake Formation.
- **Crawlers** : analysent les données dans S3 ou les bases de données, déduisent les schémas et créent ou mettent à jour les tables du catalogue.
- **Tâches ETL** : tâches Spark (Python ou Scala) ou shell Python qui extraient, transforment et chargent. Glue Studio et Glue DataBrew proposent une préparation visuelle et sans code. Les signets de tâche (job bookmarks) suivent les données déjà traitées afin qu'une tâche ne lise que les nouvelles données.
- **Workflows et déclencheurs**, ainsi que les règles **Glue Data Quality**.

Utilisez Glue pour l'ETL sans serveur et le catalogage. Utilisez EMR pour un contrôle plus fin des frameworks Spark, Hive et Presto ainsi que pour des clusters personnalisés.

### Amazon Athena

Athena exécute du SQL standard directement sur des données dans S3 sans serveur, en utilisant le Glue Data Catalog. Vous payez par quantité de données parcourues, de sorte que Parquet, la compression et les partitions réduisent considérablement le coût. Il prend en charge les requêtes fédérées vers d'autres sources, les groupes de travail pour maîtriser les coûts et CTAS (create table as select) pour convertir les formats. Choisissez Athena pour les requêtes ponctuelles et occasionnelles sur un lac.

### Amazon Redshift

Redshift est un entrepôt de données en colonnes et massivement parallèle pour du SQL complexe rapide et de nombreux utilisateurs simultanés, avec Redshift Serverless, **Spectrum** pour interroger les données S3 et les vues matérialisées. Choisissez-le pour l'analytique et la BI répétitives et critiques en performances. Athena convient aux requêtes ponctuelles et peu fréquentes, tandis que Redshift convient au reporting intensif, fréquent et à forte concurrence.

### AWS Lake Formation

Lake Formation construit et sécurise les lacs de données. Il enregistre les emplacements S3 et fournit des **autorisations granulaires** (au niveau base de données, table, colonne, ligne et cellule) via un modèle d'octroi centralisé plutôt qu'en rédigeant des politiques S3 et IAM par équipe. Il prend en charge le contrôle d'accès basé sur les balises et le partage intercompte, et applique les autorisations pour Athena, Redshift Spectrum, EMR et Glue. Les filtres de données masquent les colonnes sensibles, comme l'adresse e-mail client, au marketing.

### Amazon EMR

EMR exécute Spark, Hive, Presto et d'autres moteurs à grande échelle sur des clusters ou sans serveur. Choisissez-le pour les traitements personnalisés volumineux, la préparation au machine learning et lorsque vous devez ajuster le framework. Les clusters éphémères réduisent les coûts.

### Visualisation : Amazon Quick Suite et QuickSight

Amazon Quick (le nom figurant dans le guide d'examen ; sa capacité de BI est issue d'Amazon QuickSight) propose des tableaux de bord, de l'analytique intégrée et des requêtes en langage naturel, avec des données issues d'Athena, Redshift, S3, RDS et d'autres sources. **SPICE** est le moteur en mémoire pour des tableaux de bord rapides. La sécurité au niveau des lignes restreint ce que voit chaque utilisateur. Vérifiez le nom actuel et les fonctionnalités dans la documentation lors de votre préparation.

### Choisir le bon service

| Besoin | Service |
|---|---|
| Catalogue et ETL sans serveur | Glue |
| SQL ponctuel sur S3 | Athena |
| Requêtes BI intensives et répétées, jointures, nombreux utilisateurs | Redshift |
| Traitements Spark, Hive, Presto personnalisés volumineux | EMR |
| Autorisations centralisées sur un lac de données | Lake Formation |
| Tableaux de bord et rapports | Quick (QuickSight) |
| Recherche et analytique de journaux | OpenSearch Service |

## Comment cela fonctionne en pratique

Architecture pour la chaîne de distribution :

1. Déposez les CSV bruts dans `s3://retail-lake/raw/sales/` via Firehose, DMS et DataSync, avec chiffrement SSE-KMS et Block Public Access.
2. Exécutez un crawler Glue pour enregistrer la table brute, puis une tâche ETL Glue qui convertit les CSV en Parquet partitionné dans `curated/sales/`.
3. Enregistrez l'emplacement S3 dans Lake Formation. Accordez au groupe finance l'accès aux tables financières, et attribuez au marketing un filtre de données qui exclut la colonne `email`.
4. Les analystes interrogent avec Athena via un groupe de travail doté d'une limite d'analyse par requête. Les tableaux de bord de direction se connectent à Athena ou Redshift Spectrum via Quick.
5. Utilisez des règles de cycle de vie S3 pour déplacer les données brutes vers des classes moins coûteuses après 90 jours.

CTAS pour convertir le format avec Athena :

```sql
CREATE TABLE curated.sales
WITH (format = 'PARQUET', external_location = 's3://retail-lake/curated/sales/',
      partitioned_by = ARRAY['year','month'], write_compression = 'SNAPPY') AS
SELECT order_id, store_id, amount, email, year, month
FROM raw.sales_csv;
```

Vérification des coûts : une requête sur 1 To de CSV parcourt 1 To. Après conversion en Parquet et sélection de trois colonnes sur vingt pour un mois sur douze, elle peut parcourir bien moins de 1 % de ce volume.

```bash
aws lakeformation grant-permissions --principal DataLakePrincipalIdentifier=arn:aws:iam::111122223333:role/finance \
  --permissions SELECT --resource '{"Table":{"DatabaseName":"curated","Name":"sales"}}'
```

## Pièges courants

- **Laisser les données en CSV.** Convertissez en Parquet compressé et partitionné.
- **Sur-partitionner.** Des millions de minuscules partitions ralentissent les requêtes. Partitionnez selon les colonnes sur lesquelles les requêtes filtrent.
- **Gérer les accès avec une politique de compartiment par équipe.** Utilisez Lake Formation pour le contrôle par colonne et par ligne.
- **Exécuter un crawler sur un compartiment immense à chaque requête.** Planifiez-le et utilisez la projection de partitions lorsque c'est adapté.
- **Utiliser Redshift pour des requêtes rares.** Athena ne coûte rien lorsqu'il est inactif.
- **Oublier de sécuriser le lac.** Chiffrez, bloquez l'accès public, journalisez les accès et appliquez le moindre privilège.

## Points clés de l'examen

- Construisez un lac de données avec S3, Glue Data Catalog, Lake Formation et Athena.
- Transformez les données entre formats, par exemple de CSV vers Parquet, avec Glue ou Athena CTAS.
- Choisissez Athena, Redshift, EMR ou Glue selon la tâche.
- Sécurisez le lac avec des autorisations au niveau des colonnes et des lignes.
- Choisissez une approche de visualisation et sécurisez-la avec la sécurité au niveau des lignes.

## Résumé

- Un lac de données conserve les données brutes et organisées dans S3 avec des services distincts pour chaque tâche.
- Les formats compressés orientés colonnes et les partitions réduisent le coût et la durée des requêtes.
- Glue catalogue et transforme. Athena interroge S3 sans serveur. Redshift sert la BI intensive.
- Lake Formation centralise les autorisations granulaires.
- EMR sert aux traitements personnalisés volumineux.
- Quick (QuickSight) fournit des tableaux de bord, avec une sécurité au niveau des lignes pour les lecteurs.
