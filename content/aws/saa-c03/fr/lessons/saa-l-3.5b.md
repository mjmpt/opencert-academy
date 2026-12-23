---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: fr
title: "Lacs de données, transformation et analytique : S3, Glue, Lake Formation, Athena, EMR et AWS Quick Sight"
summary: "Transformez un jeu de données de test dans Athena, comparez les résultats des requêtes et vérifiez ce que différents profils analytiques peuvent lire."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Le marketing a besoin des totaux de ventes sans les adresses e-mail des clients
Un détaillant dépose dans S3 les transactions de ses magasins et de son site Web. Les analystes parcourent un an de fichiers CSV pour produire un tableau de bord quotidien. Le marketing a besoin des totaux par magasin. La finance a besoin des détails des transactions pour le rapprochement. Le ticket de changement demande de réduire le volume de données analysées, de conserver les imports d'origine et de démontrer que le marketing ne peut pas lire des informations client inutiles dans les chemins de données partagés.
:::

## Définir les données d'entrée conservées et la sortie analytique

Utilisez un emplacement S3 brut pour conserver les fichiers tels qu'ils ont été reçus. Ajoutez un emplacement organisé pour les enregistrements normalisés et une couche de consommation distincte pour les agrégats ou les vues restreintes. La copie brute permet de retraiter les données après un problème de schéma ou une transformation en échec. Réservez son usage aux personnes et aux traitements autorisés. Enregistrez le schéma source, l'emplacement et les partitions dans le Glue Data Catalog d'AWS. Un crawler peut déduire les définitions, mais l'équipe doit confronter les changements de schéma aux types attendus. Par exemple, un identifiant commençant par des zéros peut être interprété à tort comme une valeur numérique. Vérifiez que des valeurs représentatives survivent à la conversion.

Un format en colonnes tel que Parquet regroupe les valeurs par colonne. Selon le format et l'organisation du stockage, une requête qui sélectionne une partie des colonnes peut lire moins de données qu'avec le CSV orienté lignes. Le partitionnement par jour peut permettre à une requête d'ignorer les autres jours si elle filtre sur la clé de partition. Une demande portant sur toute l'année doit toujours lire un volume plus important. Évitez de créer un fichier par transaction. Un très grand nombre de petits objets peut augmenter le coût de planification et d'accès aux fichiers. Mesurez les performances avec des tailles de fichiers réalistes et les filtres courants des requêtes.

| Travail analytique | Option AWS | Vérification |
|---|---|---|
| Cataloguer des fichiers S3 et créer des transformations reproductibles | Glue Data Catalog et tâches AWS Glue | Schéma, enregistrement des partitions, résultats de tâche et validation des sorties |
| Exécuter ponctuellement du SQL directement sur les données S3 | Amazon Athena | Octets analysés, filtres de partition, groupe de travail et résultats |
| Effectuer des rapports analytiques répétés et concurrents | Amazon Redshift ou Redshift Serverless | Performances des requêtes, concurrence des charges et coût de la configuration choisie |
| Exécuter une transformation Spark ou Hive personnalisée | Amazon EMR ou EMR Serverless | Version d'exécution prise en charge, utilisation des ressources et exactitude de la sortie |
| Contrôler l'accès aux données du lac cataloguées | AWS Lake Formation si le chemin est pris en charge | Accès pour chaque identité, colonnes, lignes et emplacements S3 sous-jacents |
| Présenter un tableau de bord analytique | AWS Quick Sight | Autorisations du jeu de données, accès des lecteurs et délai d'actualisation |

## Adapter l'exemple de format CTAS du fournisseur dans Athena

L'[exemple Athena de format et de compression CTAS](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html) écrit une table dérivée au format Parquet avec la compression Snappy. Cette adaptation sélectionne une journée dans une table hypothétique de ventes brutes et projette un sous-ensemble de colonnes pour un export d'entraînement. Le schéma source utilise `sale_day` comme colonne de partition chaîne et `gross_amount` comme décimal. La base d'entraînement `curated` et la table brute `raw.sales_csv` doivent exister avant l'exécution. Utilisez un groupe de travail Athena et une identité de test disposant des autorisations nécessaires dans un environnement réel. La commande crée une table de catalogue et écrit les données dérivées dans S3.

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

L'exemple omet `external_location` pour convenir à un groupe de travail qui impose un emplacement de résultats de requête. Athena déduit l'emplacement de la nouvelle table depuis l'emplacement des résultats configuré pour le groupe. Si le groupe de travail autorise un appelant à préciser la destination CTAS, utilisez un préfixe vide. Athena ne remplace pas les données d'un `external_location` déjà rempli. Une opération échouée peut laisser des fichiers, examinez donc la destination ou reprenez avec une table dédiée et un chemin nettoyé. Séparez la sortie des fichiers bruts et vérifiez que l'emplacement des résultats suit lui aussi les règles d'accès et de rétention de l'équipe.

Comparez les nombres d'enregistrements et les totaux bruts avec le même filtre. Utilisez un jeu d'entrée connu comprenant une commande à montant nul et une transaction corrigée. Vérifiez exactement les valeurs décimales. Les requêtes SELECT suivantes sont en lecture seule et peuvent être adaptées après la réussite de CTAS.

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

Consignez les octets analysés et la durée Athena pour des requêtes équivalentes avant et après conversion. Une comparaison entre l'analyse brute d'une année entière et une requête organisée sur une seule journée ne constitue pas, à elle seule, une preuve d'amélioration du format. Comparez d'abord des filtres équivalents et les colonnes projetées, puis mesurez l'effet supplémentaire de l'élimination de partitions. Un tableau de bord pourrait lire des totaux préagrégés de ventes, ce qui change le travail de requête et la fraîcheur des données affichées. Consignez l'heure d'actualisation de l'agrégat et le traitement d'une donnée reçue après l'heure limite.

Supposons qu'un jeu d'entraînement contienne deux transactions pour le magasin S-05, pour un total de 125,00, une troisième transaction corrigée à 0,00 et une transaction pour S-09. Un total global peut sembler correct même si une transaction est affectée au mauvais magasin. Comparez les nombres et les sommes décimales par magasin, vérifiez un identifiant de commande connu et inspectez l'enregistrement de modification du schéma. Si un fichier manque à la source, consignez cet écart séparément d'une erreur de transformation. L'analyste peut ainsi décider de façon reproductible s'il faut publier le rapport ou attendre les données manquantes.

## Appliquer des contrôles d'accès aux emplacements où les données sont lues

Lake Formation peut appliquer des autorisations granulaires aux services et chemins d'accès pris en charge en s'appuyant sur les métadonnées du Glue Data Catalog. Enregistrez les sources comme nécessaire et accordez uniquement l'accès requis aux tables, colonnes ou filtres de données. Vérifiez le mode d'accès hybride si l'équipe fait évoluer une configuration IAM existante. Les autorisations sur l'emplacement S3 brut et sur le compartiment des résultats de requêtes Athena doivent aussi être examinées. Sinon, un utilisateur pourrait lire des fichiers en dehors du chemin de requête gouverné prévu.

Pour le contrôle finance et marketing, utilisez des identités de test distinctes avec les rôles réellement attribués aux équipes. L'identité finance peut interroger les données de transactions nécessaires. L'identité marketing peut interroger les totaux organisés et doit recevoir un refus lorsqu'elle tente une opération hors de son accès autorisé. Vérifiez qu'une requête brute refusée ne laisse pas de nouvelle sortie accessible à l'identité de test. Utilisez des données client synthétiques et excluez les colonnes protégées de l'export d'entraînement. Documentez les requêtes accessibles à l'identité dans la couche sémantique ainsi que les préfixes S3 qu'elle peut lire directement.

AWS Quick Sight est la capacité de business intelligence d'AWS Quick. Certains documents antérieurs utilisent le nom Amazon QuickSight. Pour un tableau de bord, définissez les autorisations du jeu de données et des lecteurs, puis vérifiez les contrôles d'accès pris en charge par la configuration de partage et de données choisie. Contrôlez les lignes affichées à un lecteur finance autorisé et à un lecteur marketing. Vérifiez que les sources du tableau de bord respectent les mêmes limites de données. Pour un jeu de données importé, mesurez le délai d'actualisation séparément des performances des requêtes source.

Conservez dans le compte rendu d'acceptation l'opération de lecture attendue de l'analyste. La finance peut, par exemple, confirmer un identifiant de commande et comparer le total quotidien brut, tandis que le marketing compare les ventes par magasin. Consignez l'heure d'actualisation du tableau de bord à côté de la durée d'exécution Athena. Les consommateurs peuvent alors rattacher le chiffre à un instantané de données approuvé précis.

:::exam-lens Associer chaque service à son rôle dans le lac
Utilisez Glue pour cataloguer et transformer les données, Athena pour interroger en SQL les sources prises en charge et Redshift lorsque la charge analytique justifie un entrepôt. Lake Formation peut appliquer des autorisations aux chemins de données catalogués pris en charge. Comparez le coût des requêtes et les résultats des contrôles d'accès avant de considérer le changement du lac comme terminé.
:::
