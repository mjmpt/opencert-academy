---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: fr
title: "Choisir des bases performantes : moteurs, relationnel ou non relationnel et options spécialisées"
summary: "Associez modèle de données, schéma d'accès et fraîcheur requise à une base, puis vérifiez le coût d'une lecture représentative."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Le lancement d'un jeu réunit quatre charges de base de données
Un jeu mobile a besoin de lire les profils par identifiant de joueur, de gérer un registre d'inventaire pour les achats, de produire un classement et d'exécuter un rapport nocturne de rétention. Le prototype initial place tout dans une instance MySQL. Le rapport lit assez de données pour retarder les demandes de profil pendant la pointe du soir. Le ticket d'architecture demande un modèle de données distinct et une vérification des performances pour chaque flux.
:::

## Définir d'abord le contrat de lecture et d'écriture

Décrivez les informations que l'application connaît avant sa requête. Une lecture de profil connaît l'identifiant du joueur et récupère un seul élément. Le classement demande les cent meilleurs scores et tolère un court délai de mise à jour. Un achat doit enregistrer ensemble une commande et une modification d'inventaire. Le rapport de rétention parcourt l'historique des événements, regroupe les enregistrements et joint plusieurs jeux de données. Chaque opération a une forme de requête et une exigence de cohérence différentes. Reprendre le schéma d'une opération pour les autres systèmes peut rendre les nouveaux chemins de lecture et d'écriture coûteux ou difficiles à vérifier.

| Opération | Option à évaluer | Raison de l'examiner |
|---|---|---|
| Lire ou modifier un joueur par identifiant stable | DynamoDB | Lecture directe d'un élément et répartition du trafic sur les clés de nombreux joueurs |
| Enregistrer un achat et rapprocher l'inventaire correspondant | Amazon RDS ou Amazon Aurora | Schéma relationnel, jointures, contraintes et sémantique transactionnelle |
| Classer des scores avec des mises à jour rapides et une lecture en mémoire | ElastiCache avec un moteur compatible ou MemoryDB | Déterminer si un autre stockage est la source de vérité ou si une base primaire en mémoire durable est nécessaire |
| Parcourir et agréger l'historique de rétention | Redshift ou conception analytique avec Athena et S3 | Exécuter le traitement analytique séparément du chemin des profils et des achats |

Amazon RDS fournit des moteurs relationnels gérés. Choisissez le moteur selon la compatibilité applicative, les fonctions SQL et les exigences de migration. Aurora propose des moteurs compatibles avec MySQL et PostgreSQL, ainsi qu'un volume de cluster distribué. La taille maximale de volume prise en charge varie selon la version du moteur. La documentation AWS actuelle indique jusqu'à 256 Tio pour certaines versions compatibles et des limites inférieures, notamment 128 Tio, pour d'autres. Vérifiez la prise en charge des extensions et des limites de taille avec la version exacte du moteur. Utilisez l'instance d'écriture du cluster pour une lecture qui doit refléter l'achat tout juste validé.

Pour le classement, un ensemble trié peut conserver un score et fournir des opérations de rang. Vérifiez le comportement lorsque deux joueurs ont le même score ou lorsqu'une mise à jour arrive deux fois. Déterminez si le classement peut être reconstruit à partir d'un ensemble durable de résultats de partie. Un classement reconstructible peut se trouver derrière un cache. Un service dont les structures en mémoire sont la base primaire exige une conception de durabilité. Amazon MemoryDB est compatible avec Valkey et Redis OSS. Comparez les versions du moteur et des commandes au client de l'application, puis incluez une requête de classement représentative dans le test de performance.

Des bases spécialisées représentent directement d'autres modèles d'accès. Amazon Neptune convient au parcours de relations. Amazon DocumentDB convient aux charges documentaires compatibles avec les fonctions MongoDB prises en charge, après vérification de compatibilité. Amazon OpenSearch Service convient à la recherche et à l'analytique des journaux. Évaluez une offre de séries temporelles pour les métriques horodatées. Amazon Timestream for LiveAnalytics a fermé l'accès aux nouveaux clients en juin 2025. Vérifiez donc quelle option de séries temporelles est disponible pour un nouveau déploiement.

## Mesurer la capacité de lecture sur une clé DynamoDB représentative

Modélisez la table des profils autour de la clé déjà connue du service. Avec une clé de partition `playerId`, une requête peut récupérer l'élément du joueur concerné. Si la table utilise aussi une clé de tri, fournissez les deux éléments à `GetItem`. Si l'équipe d'assistance doit lister de nombreux joueurs selon une autre clé, créez un chemin de requête adapté et incluez son coût et son effet sur les écritures. Évitez de concentrer tous les événements d'une journée chargée sur une seule clé. Un grand nombre de valeurs distinctes n'aide que si le trafic est effectivement réparti entre elles.

L'[exemple AWS CLI DynamoDB GetItem](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html) récupère un élément et indique la capacité de lecture consommée. L'adaptation en lecture seule ci-dessous suppose qu'une table d'entraînement existe déjà, avec une clé de partition chaîne `playerId` et sans clé de tri. Remplacez le nom de table, l'identifiant du joueur de test et la région. Pour le calcul d'exemple, utilisez un profil jetable dont la taille d'élément mesurée est comprise entre 4 et 8 Ko.

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

Le [guide DynamoDB de lecture et d'écriture](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html) décrit les lectures par unités de 4 Ko. Pour un élément de 6 Ko, arrondissez à deux unités. Dans cet exemple, une lecture fortement cohérente consomme deux unités. Une lecture éventuellement cohérente du même élément en consomme une, et une lecture transactionnelle de taille équivalente en consomme quatre. En mode provisionné, environ 500 lectures fortement cohérentes de ces éléments par seconde requièrent 1 000 unités de capacité de lecture pour ces requêtes. Le trafic d'autres parties de la table et de ses index nécessite aussi de la capacité. La commande en lecture seule projette la consommation réelle sans afficher le profil.

La capacité à la demande est utile lorsque les arrivées sont difficiles à prévoir. Elle reste soumise à des quotas et à un comportement de montée en capacité. Exercez la pointe attendue et surveillez les requêtes limitées ainsi que leur latence. Le mode provisionné permet de définir une capacité pour une demande stable et d'utiliser Auto Scaling. Dans les deux modes, modélisez la taille des éléments, le débit maximal et l'amplification des écritures liées aux index. Un test de charge avec uniquement de petits profils ne représente pas une table de production comportant de grands attributs d'inventaire.

Pour l'inventaire, comparez le coût d'une lecture de profil contenant tous les éléments historiques au coût d'une clé qui récupère uniquement l'équipement actif. Si les contrôles de limite et la plupart des écrans de jeu n'ont besoin que de cet équipement, il peut mériter un élément distinct des objets cosmétiques archivés. Utilisez les tailles réelles des attributs sérialisés lors de la mesure. Vérifiez si les données du joueur restent sous le premier seuil d'unité de lecture et ce qui se produit quand les joueurs ajoutent des objets. Préservez les règles transactionnelles ou de validation des modifications couvrant plusieurs éléments.

## Vérifier les frontières entre services avec transactions et analytique

Lors de l'exercice, créez un paiement synthétique et une modification d'inventaire, puis vérifiez que l'application enregistre les deux selon le contrat transactionnel convenu. Contrôlez une lecture de profil avec le niveau de cohérence approprié. Envoyez deux fois le même résultat de partie et confirmez que le classement suit la politique de mise à jour voulue. Avant de tester un volume de production, exécutez la requête de rétention sur un petit ensemble connu d'événements. Consignez le nombre d'enregistrements analysés et rejetés ainsi que l'heure limite du rapport. Ces éléments permettent de vérifier séparément la base et l'analytique.

Pour comparer l'application repensée au prototype, exécutez le rapport de rétention pendant le même trafic contrôlé de joueurs que dans le test d'origine. Mesurez séparément le délai de fin du rapport et la latence des lectures de profil. Avant de modifier la taille de la base des profils, examinez si une dépendance d'ingestion commune est saturée. Vérifiez que le rapport nocturne isolé utilise toujours l'historique des achats et des joueurs attendu lorsque certains événements arrivent en retard.

Si la lecture directe d'un élément doit avoir une latence de l'ordre de la microseconde, mesurez la part des lectures répétées qui peut tolérer une cohérence éventuelle avant de choisir un accélérateur. Un cache manquant ou une lecture fortement cohérente peut nécessiter un accès à la table DynamoDB sous-jacente. Comparez la charge mixte complète, pas seulement les requêtes en cache. Si un élément grossit beaucoup au fil du temps, séparez les données rarement utilisées par le chemin du profil afin que les lectures répétées restent légères, si le modèle d'accès le permet.

:::exam-lens Décider selon le schéma d'accès et l'exigence d'exactitude
Utilisez un stockage relationnel pour les transactions et jointures de l'application, DynamoDB pour un accès conçu autour des clés et un moteur analytique pour les grands scans. Plusieurs formes de charge peuvent exploiter le même historique d'événements avec des représentations différentes. Vérifiez la cohérence et la taille des éléments avant de convertir un taux de requêtes en estimation de capacité.
:::
