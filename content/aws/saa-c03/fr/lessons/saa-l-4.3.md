---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: fr
title: "Bases de données optimisées pour les coûts : modes de capacité, options sans serveur et engagements"
summary: "Mesurez l'utilisation des bases et la latence applicative avant de comparer la capacité à la demande, la pause sans serveur, le cache et les engagements tarifaires."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois bases sont facturées, mais une seule est constamment occupée
Une entreprise logicielle exploite une base de production RDS PostgreSQL, une table de sessions DynamoDB et un cluster Aurora de développement. La moyenne mensuelle du CPU de production semble faible, alors que les rapports de la finance provoquent des pointes en fin de mois. La table de sessions connaît une pointe les jours ouvrés et une longue période calme. Les développeurs utilisent Aurora quelques heures par jour. Le ticket demande de réduire les coûts sans augmenter les délais d'attente des clients ni compromettre la clôture mensuelle.
:::

## Comparer les facteurs de coût de chaque charge

Examinez le calcul, les requêtes, le stockage, les E/S, les transferts de données et les sauvegardes conservées. Ajoutez le coût prévu d'un réplica supplémentaire ou d'un cache avant de lui attribuer les économies d'une base primaire plus petite. Prévoyez la capacité nécessaire aux rapports et au basculement sous une charge active représentative. Par exemple, une base à 20 % de CPU en moyenne peut être correctement dimensionnée si elle frôle la saturation pendant la période critique des rapports ou si le vrai goulot d'étranglement est la mémoire. Utilisez CloudWatch Database Insights et les métriques applicatives pour repérer les opérations exécutées pendant la pointe. Comparez une requête indexée ou le déplacement du rapport avant d'augmenter la base primaire.

| Comportement de la charge | Option à envisager | Éléments à comparer |
|---|---|---|
| Transactions prévisibles avec une utilisation durable des ressources | RDS ou Aurora provisionné et dimensionné, avec options tarifaires admissibles | CPU, attentes, E/S de stockage et utilisation après la pointe des rapports |
| Lectures et écritures incertaines ou intermittentes sur une table DynamoDB | Capacité à la demande | Coût du mélange réel de requêtes, pointe précédente et limitations mesurées |
| Base DynamoDB prévisible avec des pointes quotidiennes | Capacité provisionnée avec Auto Scaling ou planification adaptée | Unités provisionnées et utilisées, capacité pendant les premières minutes de la pointe |
| Cluster de développement inactif pendant des heures | Pause et reprise prises en charge pour Aurora Serverless v2 | Capacité réelle, durée d'inactivité et latence de reconnexion |
| Lectures répétées pouvant tolérer des données anciennes sur une base primaire occupée | Essai mesuré d'un cache | Coût supplémentaire, latence, taux de succès et effet des démarrages à froid |

Certains rapports peuvent s'exécuter sur un réplica si le rapport et son heure limite tolèrent les mises à jour asynchrones. D'autres peuvent passer par une voie analytique distincte, comme un entrepôt ou un export S3 organisé. Lors de la répétition de clôture mensuelle, vérifiez les totaux du rapport et le temps de réponse de l'application. Un lecteur ajoute du calcul et peut-être d'autres frais. Comparez donc le coût total à la configuration précédente. Pour un cluster Aurora, comparez les frais d'E/S Aurora Standard au coût total des instances et du stockage Aurora I/O-Optimized pour une charge identique.

## Dimensionner la capacité des sessions à partir de l'historique des requêtes

DynamoDB à la demande facture les unités de requête de lecture et d'écriture. Vérifiez l'admissibilité actuelle et le tarif de la classe de table, la taille des éléments et l'empreinte régionale réels. À débit d'événements identique, la consommation d'unités peut changer si les éléments de session grossissent ou si un index ajoute des écritures. Le mode provisionné facture la capacité de débit configurée. Auto Scaling peut suivre une utilisation cible, mais il ne connaît pas instantanément une pointe qui commence à la même heure chaque jour ouvré. Utilisez l'historique du trafic pour choisir la fenêtre de capacité et comparez-la aux limitations et à la latence observées. Le mode à la demande s'adapte au trafic, tout en restant soumis à un comportement de montée en capacité et à des limites de service.

Activez Time To Live (TTL) de DynamoDB pour les sessions qui peuvent expirer. Stockez l'expiration comme un nombre DynamoDB contenant des secondes Unix epoch. L'expiration logique et la suppression physique sont deux événements distincts. L'application doit appliquer la date d'expiration lors de la lecture, car la suppression TTL peut prendre quelques jours. Tenez compte du stockage conservé jusqu'au nettoyage. Si la table est répliquée dans d'autres régions, vérifiez la prise en charge TTL et les frais du mode global table choisi, y compris les suppressions répliquées.

## Inspecter la configuration de pause du cluster de développement

AWS documente [Aurora à zéro ACU](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html) pour certaines configurations de moteur prises en charge. Sur les clusters admissibles, définissez la capacité minimale à zéro si la charge peut tolérer le délai de reprise. Une capacité minimale de 0,5 ACU conserve un plancher non nul. Certaines connexions ou configurations empêchent la pause automatique, notamment un RDS Proxy associé qui garde des connexions ouvertes. Inspectez les paramètres réels du cluster et l'activité observée, sans supposer que le calcul d'un environnement de développement s'arrête simplement parce qu'il est peu utilisé.

La [référence AWS CLI describe-db-clusters](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html) décrit ces valeurs dans `ServerlessV2ScalingConfiguration`. Cette commande en lecture seule suppose qu'un cluster d'entraînement existe déjà. Remplacez le nom illustratif du cluster et la région par ceux de votre environnement de test.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

Avec une valeur minimale zéro prise en charge et un intervalle d'inactivité configuré, testez le moment réel de la pause de l'instance. Consultez Database Insights et les métriques de capacité du cluster, puis mesurez le temps entre la première connexion et la première requête réussie après la reprise. Incluez le stockage, les sauvegardes et les autres frais persistants dans la comparaison. Une vérification qui se reconnecte chaque minute peut modifier le comportement d'une base de développement autrement inactive. Testez le modèle de connexion équivalent à celui de production avant de décider combien de calcul inactif le changement économise.

## Examiner les engagements une fois la charge stabilisée

Les Reserved DB Instances accordent une remise de facturation pour l'utilisation RDS admissible et correspondante, selon leurs conditions. AWS propose aussi des Database Savings Plans pour l'utilisation admissible de services de base de données listés et de générations d'instances actuelles. Comparez la couverture tarifaire du plan et l'utilisation admissible aux changements prévus par l'organisation. Un engagement ne supprime pas les autres composantes de la facture. Validez l'admissibilité de l'utilisation actuelle et n'incluez pas le stockage objet, les snapshots ou les transferts dans la base engagée. Conservez la prévision et les hypothèses avec le dossier d'approbation.

Après l'essai, examinez le temps de réponse des requêtes de fin de mois, la latence utilisateur, la consommation DynamoDB et la capacité de développement. Comparez les coûts pour une charge et une rétention comparables. Une ligne de facturation peut baisser tandis que le coût global augmente parce que le traitement est déplacé vers un autre service. Ajoutez le cache, les transferts, les analyses et les snapshots conservés avant de déclarer les économies. Vérifiez que le plan préserve la possibilité de restaurer les sauvegardes restantes.

:::exam-lens Réduire les dépenses en repérant la ressource inutilisée
Choisissez le mode de capacité DynamoDB à partir de la demande réelle en requêtes. Utilisez la mise à l'échelle et la pause Aurora Serverless v2 lorsque la charge et le cluster les prennent en charge. Adaptez les lectures économiques et les réplicas au profil réel des requêtes. Faites d'un engagement tarifaire la dernière étape, après vérification de la capacité nécessaire.
:::

## Inclure les fenêtres de maintenance et les coûts des exercices de reprise

Avant de comparer la facture de base de données du mois suivant, attribuez une balise de charge à chaque cluster d'entraînement et consignez les périodes de facturation couvrant une relecture, une restauration de snapshot, une migration de schéma ou un test de réplica. Pendant une validation, un cluster peut effectuer bien plus de lectures qu'une nuit ordinaire. Intégrez cette activité au trafic normal pour projeter les coûts mensuels. Conservez une seconde projection fondée sur la croissance attendue des utilisateurs.

Pour le cluster de développement, mesurez le délai entre la première tentative de connexion après une période calme et une requête réussie. Définissez séparément un critère d'acceptation pour le temps de réponse applicatif. La pause peut réduire la consommation de calcul alors qu'une nouvelle tentative retarde la première requête. Si le flux de travail des développeurs tolère ce délai, gardez la configuration dans cet environnement et vérifiez périodiquement que les périodes calmes se produisent encore.
