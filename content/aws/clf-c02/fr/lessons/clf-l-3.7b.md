---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: fr
title: "Services d’analytique AWS : Kinesis, Glue, Athena, Redshift, EMR et AWS Quick"
summary: "Suivre la chaîne analytique des flux et données S3 jusqu’aux requêtes, entrepôts et tableaux de bord, puis inspecter les métadonnées d’une requête Athena déjà exécutée."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lac de données des sinistres et flux télématiques
L’assureur possède six ans de fichiers CSV et Parquet dans Amazon S3, mais les responsables attendent une semaine avant de pouvoir les interroger. Quarante mille voitures assurées envoient des mesures de conduite toutes les quelques secondes ; des alertes de sécurité doivent arriver en moins d’une minute. La finance a besoin d’un tableau mensuel des coûts par région. La conception doit séparer ingestion en temps réel, stockage, catalogage, SQL et visualisation, sans prétendre qu’un rapport par lots déclenche une alerte instantanée.
:::

## Parcourir la chaîne analytique AWS des événements aux tableaux de bord

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "Chaîne analytique et de flux AWS sans serveur",
  "title": "Des flux télématiques et lacs S3 aux requêtes SQL et tableaux AWS Quick Sight",
  "caption": "Kinesis et Data Firehose livrent les flux dans S3. AWS Glue explore les schémas et convertit le CSV en Parquet. Amazon Athena exécute du SQL serverless sur S3 et AWS Quick Sight affiche les tableaux de bord.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "kin",
      "role": "Flux en temps réel",
      "label": "Kinesis & Data Firehose"
    },
    {
      "id": "s3",
      "role": "Lac de données",
      "label": "Amazon S3"
    },
    {
      "id": "glue",
      "role": "Catalogue et ETL",
      "label": "AWS Glue"
    },
    {
      "id": "ath",
      "role": "SQL sans serveur",
      "label": "Amazon Athena"
    },
    {
      "id": "qs",
      "role": "Tableaux BI",
      "label": "AWS Quick Sight"
    }
  ],
  "edges": [
    {
      "from": "kin",
      "to": "s3",
      "label": "livrer le flux"
    },
    {
      "from": "s3",
      "to": "glue",
      "label": "explorer et convertir en Parquet"
    },
    {
      "from": "glue",
      "to": "ath",
      "label": "tables du Data Catalog"
    },
    {
      "from": "ath",
      "to": "qs",
      "label": "rapports visuels"
    }
  ],
  "steps": [
    {
      "label": "1. Collecter et traiter les flux en temps réel (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams reçoit les mesures de 40 000 voitures afin que Lambda signale un freinage brusque en quelques secondes. Amazon Data Firehose livre en continu les flux bruts dans Amazon S3.",
      "activeNodes": [
        "kin",
        "s3"
      ],
      "activeEdge": "kin->s3",
      "states": {
        "kin": "Alertes en moins d’une minute",
        "s3": "Données brutes dans le lac"
      },
      "badge": "Utilisez Kinesis lorsque les données doivent être traitées dès leur arrivée"
    },
    {
      "label": "2. Découvrir les schémas et convertir en Parquet (AWS Glue)",
      "note": "Les crawlers serverless AWS Glue déduisent les schémas dans le Glue Data Catalog. Les tâches ETL nocturnes convertissent les gros CSV en fichiers Parquet compressés et partitionnés.",
      "activeNodes": [
        "s3",
        "glue"
      ],
      "activeEdge": "s3->glue",
      "states": {
        "glue": "CSV -> Parquet partitionné"
      },
      "badge": "Parquet et le partitionnement réduisent fortement les données analysées par SQL"
    },
    {
      "label": "3. Exécuter du SQL sur S3 avec facturation par requête (Amazon Athena)",
      "note": "Amazon Athena exécute du SQL standard directement sur S3 avec le Glue Data Catalog, sans serveur à gérer ni données à charger. La facturation dépend des données analysées.",
      "activeNodes": [
        "glue",
        "ath"
      ],
      "activeEdge": "glue->ath",
      "states": {
        "ath": "SQL facturé par requête"
      },
      "badge": "Envisagez Amazon Redshift si les rapports BI concurrents justifient un entrepôt"
    },
    {
      "label": "4. Partager des tableaux BI dans le navigateur (AWS Quick Sight)",
      "note": "AWS Quick Sight se connecte à Athena, Redshift ou S3 afin que la finance consulte les coûts par région sans écrire de SQL ni accéder aux buckets bruts.",
      "activeNodes": [
        "ath",
        "qs"
      ],
      "activeEdge": "ath->qs",
      "states": {
        "qs": "Tableau de bord finance actif"
      },
      "badge": "Visualisez les résultats sans déplacer les données brutes vers des feuilles de calcul"
    }
  ]
}
```

Le schéma représente des rôles complémentaires. Kinesis Data Streams reçoit les données qui doivent être traitées au fil de leur arrivée. Data Firehose gère la livraison vers les destinations prises en charge. Glue fournit le catalogue et les transformations, Athena exécute SQL sur les données, et AWS Quick Sight expose les visualisations aux utilisateurs métier. Il n’est pas nécessaire de déplacer toutes les données brutes dans un entrepôt pour répondre à une requête ponctuelle.

## Choisir entre services analytiques et de requête AWS

| Besoin analytique | Service AWS | Différence à retenir |
|---|---|---|
| Ingestion et traitement de flux en temps réel | **Kinesis Data Streams** / **Amazon Data Firehose** | Kinesis pour traiter rapidement à l’arrivée ; Firehose pour livrer un flux vers S3, Redshift ou OpenSearch |
| ETL serverless et catalogue de métadonnées | **AWS Glue** | Crawlers, Data Catalog et transformations ETL |
| SQL ponctuel serverless directement sur S3 | **Amazon Athena** | Aucun serveur ou chargement à gérer ; coût selon les données analysées |
| Entrepôt analytique en colonnes à grande échelle | **Amazon Redshift** | Rapports SQL complexes et forte concurrence |
| Traitement Spark ou Hadoop | **Amazon EMR** | Frameworks de données massives gérés |
| Recherche plein texte et journaux applicatifs | **Amazon OpenSearch Service** | Recherche et tableaux opérationnels |
| Tableaux de bord de business intelligence | **AWS Quick Sight** | Visualisations et analyses dans le navigateur, au sein de AWS Quick |

Voici une requête Athena d’exemple, limitée à la partition Parquet de 2026. La requête agrège les sinistres par région et classe le coût total. La partition évite de lire les autres années si les données et les définitions de table sont correctement organisées.

```sql
-- Requête serverless Athena limitée à la partition Parquet 2026 dans S3
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict Avant de vérifier : une analyste exécute dix requêtes SQL ponctuelles par semaine sur des fichiers Parquet déjà dans S3 sans administrer de serveurs. Une autre équipe produit des rapports BI quotidiens, lourds et concurrents sur 50 To structurés. Quels services conviennent ?
**1. Amazon Athena** pour du SQL serverless ponctuel directement sur S3. **2. Amazon Redshift** pour l’entrepôt structuré et les rapports lourds à forte concurrence.
:::

:::warning Confusions fréquentes sur l’analytique
- Athena interroge des données stockées ; pour des alertes de télémétrie en temps réel, utilisez Kinesis Data Streams.
- AWS Quick est la plateforme plus large. **AWS Quick Sight** est la fonction BI de visualisation, pas une base de données.
- Convertir le CSV brut en Parquet et partitionner les données peut réduire le volume analysé par Athena ; vérifiez la partition et le filtre réels.
:::

:::exam-lens CLF-C02 Domaine 3 (clf-3.7 analytique)
Kinesis et Firehose concernent les flux ; Glue fournit ETL et Data Catalog ; Athena est du SQL serverless sur S3 facturé selon la requête ; Redshift sert d’entrepôt, EMR exécute Spark/Hadoop et OpenSearch la recherche ou l’analytique opérationnelle. AWS Quick est la plateforme, tandis qu’AWS Quick Sight est sa fonction BI de tableaux de bord.
:::

## Inspecter une exécution Athena sans lancer de requête

Une analyste finance signale qu’un rapport mensuel Athena a analysé 18 Gio au lieu des 2 Gio attendus. Avant de modifier une table ou de relancer le SQL, l’opérateur inspecte les métadonnées de l’exécution terminée. L’identifiant est fictif et vient d’un enregistrement de formation. `get-query-execution` lit cette exécution enregistrée : il ne soumet pas de SQL, ne lit pas les lignes de résultat et ne modifie pas la table. Le compte, la Région, les droits de workgroup et l’identifiant doivent correspondre à un enregistrement visible par l’appelant.

```bash
# Lire les métadonnées d’une requête de formation déjà terminée. Cela n’exécute pas de SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

Une fixture de formation peut renvoyer `SUCCEEDED`, `19327352832` octets analysés, soit 18 Gio, et un chemin de résultat sous un préfixe fictif `s3://training-results/`. Comparez les octets analysés, pas uniquement la durée, à la partition et aux dates attendues dans le ticket. Si les métadonnées indiquent 2 Gio et une exécution réussie, consignez ces faits et vérifiez si le coût inattendu vient d’une autre requête ou d’un autre workgroup. Si elles indiquent 18 Gio, examinez les partitions, filtres et formats avant d’autoriser une nouvelle exécution. Cette inspection ne facture pas une seconde analyse de la table. Elle ne prouve pas non plus que la requête initiale était peu coûteuse. Une exécution Athena peut entraîner des frais selon la tarification et la configuration du workgroup ; cette leçon n’en lance aucune.

## Garder distinctes les responsabilités de la chaîne analytique

Kinesis Data Streams reçoit les enregistrements à traiter à leur arrivée. Data Firehose peut les mettre en tampon et les livrer à une destination prise en charge. Ce sont des options complémentaires, pas deux noms pour la même opération. Pour la télémétrie, utilisez une voie de traitement de flux si l’application doit réagir rapidement ; utilisez une livraison gérée si le premier objectif est de déposer les données dans le lac S3. Une requête Athena nocturne ne produit pas une réponse en moins d’une minute à chaque événement.

AWS Glue réunit l’intégration des données et le catalogue. Un crawler peut déduire un schéma et mettre à jour les métadonnées ; une tâche ETL peut transformer les fichiers. Le crawler ne répare pas automatiquement les enregistrements mal formés et ne garantit pas une partition efficace. Athena exécute du SQL sur une source prise en charge, souvent dans S3, et la facturation dépend des données analysées et des règles applicables. Redshift convient aux rapports répétitifs et concurrents. EMR exécute des frameworks tels que Spark. OpenSearch Service répond aux besoins de recherche et d’analytique opérationnelle. Le propriétaire des données documente la source faisant autorité, l’emplacement des résultats et les personnes qui peuvent les lire.

Le service BI est **AWS Quick Sight**, fonctionnalité de la plateforme plus vaste **AWS Quick**. Quick Sight se connecte à des sources, prend en charge les analyses et tableaux de bord et garde le namespace `quicksight` dans les API et intégrations existantes. Un ticket demandant une carte financière régionale vise AWS Quick Sight. Une demande sur l’ensemble de la plateforme AWS Quick ne doit pas être réduite à « un service de tableaux de bord ».

Pour accepter un pilote de tableau de bord, vérifiez le compte, le mois, la devise et la dimension de coût attendus, ainsi que l’actualisation et la source de données Athena ou entrepôt. Un tableau qui se charge mais regroupe toutes les régions ou utilise une date périmée échoue au contrôle. Conservez le nom du rapport, les filtres, la source et l’heure de rafraîchissement pour que la finance puisse reproduire le résultat.

:::predict Le tableau de bord mensuel est lent. L’ingénieur doit prouver si une requête Athena antérieure s’est terminée et combien de données elle a analysé. Quelle commande est une lecture seule, et quelle opération peut engendrer de nouveaux frais de scan ?
Utilisez `aws athena get-query-execution` avec l’identifiant connu pour lire l’état et les statistiques enregistrés. Cette commande n’exécute pas de SQL. Soumettre ou relancer une requête traite les données et peut entraîner les frais de requête. Si les métadonnées indiquent un gros scan, vérifiez partitions et filtres avant de relancer.
:::

:::warning Ne confondez pas inspection des métadonnées et test de requête
Une réponse réussie à `get-query-execution` prouve que l’appelant peut lire cet enregistrement. Elle ne relance pas le SQL, ne valide pas le contenu actuel de la table et ne garantit pas le volume analysé par un nouveau rapport. Consignez le workgroup et l’identifiant avant de décider d’un test distinct.
:::

:::exam-lens Reconnaître l’analytique pour l’objectif clf-3.7
Kinesis Data Streams concerne l’ingestion et le traitement des flux ; Data Firehose leur livraison ; Glue le catalogue et les transformations ; Athena le SQL serverless, souvent sur S3 ; Redshift l’entrepôt ; EMR le big data ; OpenSearch la recherche et l’analytique opérationnelle. AWS Quick est la plateforme, AWS Quick Sight la fonction BI. `GetQueryExecution` inspecte une exécution enregistrée et n’exécute pas de SQL.
:::
