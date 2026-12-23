---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: fr
title: "Architectures serverless : Lambda, Fargate, API Gateway et Step Functions"
summary: "Séparez le traitement des requêtes du traitement asynchrone des médias et vérifiez le comportement de nouvelle tentative dans un flux Step Functions."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Les téléversements arrivent plus vite que les workers ne peuvent les traiter
Une petite équipe média accepte des téléversements de photos. Après une campagne, le backend expire pendant qu'il crée des miniatures et analyse les images. L'équipe souhaite que les utilisateurs voient un téléversement durable avec un statut en attente, puis le résultat une fois le traitement terminé. Il faut gérer les répétitions et inspecter les tâches échouées sans maintenir une flotte de serveurs web.
:::

## Décidez quand le navigateur peut partir

L'utilisateur demande l'autorisation de téléverser, envoie l'objet dans S3 avec l'URL présignée reçue, puis demande à l'API le statut du traitement. Stockez le statut de façon durable avec un ID de téléversement stable. Le service peut accuser réception du stockage tout en affichant que le traitement est en attente. Un worker peut consommer une notification de téléversement ou une tâche en file et utiliser l'ID pour éviter de créer plusieurs enregistrements publics. Avant de lancer une autre tâche après un délai expiré, le worker peut inspecter quelles étapes sont déjà enregistrées.

Utilisez une HTTP API Amazon API Gateway pour une API de statut simple avec un authorizer JWT et une intégration Lambda. Si le besoin inclut des plans d'utilisation API Gateway avec clés API, un cache API géré ou des fonctionnalités réservées aux REST API, choisissez une REST API. Les clés API identifient les clients pour les plans d'utilisation et un authorizer contrôle l'accès. Utilisez une WebSocket API si l'application nécessite une connexion bidirectionnelle pour des mises à jour de progression en direct. L'interrogation régulière d'un endpoint de statut est une alternative si une connexion persistante n'est pas nécessaire.

Prévoyez où le client découvre la contre-pression. API Gateway peut limiter les requêtes entrantes. Un appelant recevant HTTP 429 peut attendre et réessayer avec une limite. Une file offre un endroit séparé pour conserver le travail accepté jusqu'à ce que les workers soient prêts. Gardez les métriques d'ancienneté de la file et d'échec visibles pour l'équipe. Une réponse réussie de l'API de téléversement ne prouve pas que l'analyse en file a progressé.

## Fixez des limites pour les charges en rafale et longues

| Travail | Option AWS | Limite de conception |
|---|---|---|
| Redimensionner une miniature en secondes | Lambda | Choisissez mémoire, délai d'expiration et concurrence d'après le travail mesuré |
| Transcoder un lot pouvant durer 100 minutes | Tâche Fargate avec ECS | Dimensionnez CPU et mémoire et observez la fin de la tâche |
| Attendre plusieurs étapes et consigner les échecs | Step Functions | Choisissez le type de flux et définissez nouvelles tentatives et captures |
| Retenir des tâches quand le service aval est saturé | SQS | Suivez le retard et rendez le worker sûr en cas de répétition |

Une invocation Lambda Event Function à la demande peut s'exécuter jusqu'à 30 minutes. Lambda Managed Instances prend également en charge jusqu'à 30 minutes pour les invocations synchrones et jusqu'à 90 minutes pour les invocations asynchrones et de mappage de source d'événements éligibles. Les mappages de source d'événements Amazon MQ et Amazon DocumentDB font exception à la limite de 90 minutes. Pour les fonctions à la demande, la mémoire configurée détermine aussi l'allocation CPU. Essayez un réglage mémoire supérieur dans un environnement de formation, puis comparez durée et coût de calcul sur le même jeu d'entrées avant de choisir. Le stockage temporaire peut garder des fichiers intermédiaires pendant le traitement. Écrivez les enregistrements finaux et objets dérivés de façon durable afin qu'un environnement d'exécution puisse être remplacé sans perte d'état.

La concurrence réservée Lambda réserve une part de la concurrence du compte à une fonction et plafonne son nombre d'exécutions simultanées. Utilisez-la pour protéger une base de données ou autre dépendance après avoir mesuré un niveau approprié. La concurrence provisionnée initialise des environnements à l'avance pour des besoins de démarrage prévisibles et entraîne un coût de capacité. Si l'API doit répondre vite sur les statuts alors que les miniatures arrivent par rafales, utilisez des fonctions distinctes avec des réglages de concurrence différents. Confirmez les quotas de compte et Région avant de configurer les réservations.

Fargate fournit le calcul pour les conteneurs dans des services tels qu'Amazon ECS. L'équipe fournit l'image et les besoins de la tâche (CPU et mémoire) et AWS gère le calcul sous-jacent. Une tâche de transcodage ininterrompue de 100 minutes peut s'exécuter en tant que tâche ECS car elle dépasse la plus longue invocation Event Function décrite ci-dessus. Gardez les journaux applicatifs et l'état des tâches hors du conteneur. Décidez comment l'appelant sait qu'une tâche Fargate s'est arrêtée, comment les résultats intermédiaires sont écrits et quelles tâches échouées peuvent être retentées.

## Adaptez l'exemple de nouvelle tentative bornée du fournisseur

Le guide AWS Step Functions propose un [exemple Retry avec MaxDelaySeconds](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html) et un [exemple optimisé d'invocation Lambda](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html). Combinez ces modèles dans un flux JSONPath d'exemple. Le nom de fonction et le flux sont illustratifs. Donnez à un flux réel la permission d'appeler sa fonction Lambda précise et vérifiez le contrat de réponse avant déploiement.

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

Si Lambda limite l'appel à chaque tentative, les attentes avant nouvelle tentative sont de deux, quatre et cinq secondes. Le budget est de trois tentatives supplémentaires après l'invocation initiale. Lorsque les tentatives sont épuisées, le bloc Catch enregistre l'erreur dans `scanError` sur une entrée de type objet et transfère le contrôle à `ProcessingFailed`. Une réponse réussie met fin à cet exemple. Dans le système complet, reliez ce résultat réussi à une étape décidant du sort de l'analyse et mettant à jour le statut. Une image mal formée qui échouera toujours diffère d'une limitation temporaire. Des tentatives supplémentaires sur une panne permanente consomment du temps sans récupérer la tâche.

Pour vérifier la définition sans créer de machine à états, enregistrez le JSON sous `photo-scan.asl.json` et utilisez la [commande de validation documentée](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html). Utilisez des identifiants AWS CLI v2 configurés dans votre sandbox et sa Région.

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

Inspectez le résultat et les diagnostics. Un résultat `OK` peut encore contenir des avertissements. Une validation syntaxique réussie ne teste ni le rôle d'exécution, ni la fonction réelle, ni sa réponse. Dans un exercice isolé, testez le cas réussi et une défaillance temporaire contrôlée. Confirmez que des événements en double pour un téléversement ne publient pas plusieurs enregistrements. Conservez le même ID de téléversement à chaque étape afin qu'une nouvelle tentative reconnaisse toute opération déjà terminée.

Utilisez un objet de formation connu et notez l'heure d'acceptation par l'API, l'heure de démarrage de la première tâche et l'heure d'affichage du statut final. Lors de l'exercice d'échec, conservez l'ID de téléversement, le nom d'erreur et le minutage des tentatives. Cela permet de distinguer un retard en file d'attente des délais de nouvelles tentatives après le démarrage du flux. En cas de rejeu, réutilisez son ID et assurez-vous qu'une miniature ou fiche de métadonnées terminée soit reconnue. Par exemple, une miniature peut utiliser une clé basée sur la version de l'objet d'entrée et les dimensions choisies. Vérifiez que la nouvelle tentative n'écrase pas une sortie plus récente si l'utilisateur a envoyé une image de remplacement.

L'exemple capture les erreurs gérables au niveau de la tâche. Examinez les règles documentées de correspondance des erreurs avant d'utiliser `States.ALL` comme repli général. Maintenez une alarme pour les exécutions qui se terminent sans écrire de statut applicatif final.

## Choisissez un type de flux selon le processus métier

Step Functions Standard fournit un historique d'exécution durable, prend en charge des flux allant jusqu'à un an et peut attendre des activités comme une revue. L'exécution d'un flux Standard a une sémantique exactly-once, tandis que les nouvelles tentatives configurées peuvent réinvoquer une tâche intentionnellement. Concevez les opérations externes pour reconnaître le travail répété. Les flux Express durent jusqu'à cinq minutes. Express asynchrone offre une exécution at-least-once. Express synchrone offre une exécution at-most-once. Leurs exigences de nouvelle tentative, journalisation et intégration méritent une vérification distincte avant de changer de type de flux. Choisissez le type selon la durée maximale, le modèle d'intégration et l'effet métier d'une répétition.

:::exam-lens Associez traitement, orchestration et admission à des exigences distinctes
Une requête peut répondre pendant que le travail aval continue. Une fonction Lambda exécute une tâche, Step Functions coordonne les étapes et une file tamponne le travail. Une tâche dépassant la limite de temps Lambda nécessite un environnement d'exécution adapté à sa durée. Lorsqu'une question exige des nouvelles tentatives fiables, vérifiez ce qu'une répétition ferait aux données déjà écrites.
:::
