---
id: saa-l-2.1b
exam: saa-c03
lang: fr
title: "Architectures sans serveur : Lambda, Fargate, API Gateway et Step Functions"
summary: "Déterminez quand utiliser le calcul sans serveur et concevez des API et des workflows avec Lambda, API Gateway et Step Functions."
---

## Scénario

Une startup développe le backend d'une application de partage de photos. Le trafic comporte des pics : presque nul la nuit et de fortes rafales après les campagnes d'e-mails marketing. L'équipe de quatre personnes ne dispose d'aucun personnel d'exploitation. Les photos téléversées doivent être redimensionnées, analysées et indexées, et le parcours d'inscription d'un nouvel utilisateur comporte plusieurs étapes susceptibles d'échouer et devant être réessayées. Ils souhaitent ne gérer aucun serveur à corriger, des coûts proportionnels à l'usage et une architecture capable d'évoluer sans planification de capacité.

## Ce qu'il faut savoir

### Ce que signifie « sans serveur »

Un service sans serveur (serverless) ne comporte aucun serveur à provisionner ou corriger, s'adapte automatiquement à la demande, intègre une haute disponibilité native et facture à l'usage plutôt que pour une capacité inactive. Les principales briques sans serveur sur AWS sont Lambda (calcul), Fargate (conteneurs), API Gateway (API), Step Functions (workflows), DynamoDB, S3, SQS, SNS, EventBridge et Aurora Serverless.

### AWS Lambda

Lambda exécute votre code en réponse à des événements, sous forme de fonctions. Propriétés clés :

- **Déclencheurs** : événements S3, API Gateway, SQS, SNS, EventBridge, DynamoDB Streams, Kinesis et bien d'autres.
- **Configuration** : mémoire de 128 MB à 10 240 MB. Le CPU est alloué proportionnellement à la mémoire, si bien qu'une fonction limitée par le CPU est souvent plus rapide et parfois moins coûteuse avec davantage de mémoire. Une invocation Lambda Event Functions à la demande peut durer jusqu'à 30 minutes. Sur Lambda Managed Instances, les invocations asynchrones et celles des mappages de sources d'événements compatibles peuvent durer jusqu'à 90 minutes. Stockage éphémère jusqu'à 10 240 MB dans `/tmp`.
- **Concurrence** : chaque requête simultanée nécessite un environnement d'exécution. Un compte dispose d'un quota régional de concurrence par défaut (1 000 par Région, extensible sur demande). La **concurrence réservée (reserved concurrency)** garantit et plafonne la part d'une fonction. La **concurrence provisionnée (provisioned concurrency)** maintient des environnements initialisés pour supprimer la latence de démarrage à froid.
- **Démarrages à froid (cold starts)** : la première requête dans un nouvel environnement subit un délai d'initialisation. Réduisez-le avec des paquets plus petits, des moteurs d'exécution plus légers, la concurrence provisionnée ou SnapStart sur les runtimes pris en charge.
- **Types d'invocation** : synchrone (API Gateway attend), asynchrone (S3 et SNS, avec nouvelles tentatives et une DLQ ou destination en cas d'échec) et mappage de source d'événements (Lambda interroge SQS, Kinesis, DynamoDB Streams).
- **Accès VPC** : une fonction peut se rattacher à des sous-réseaux privés pour joindre une base de données RDS. Utilisez RDS Proxy pour éviter d'épuiser les connexions à la base.
- **Couches (Layers) et images de conteneur** empaquettent les dépendances. Les fonctions Lambda sont sans état : l'état réside dans DynamoDB, S3 ou ElastiCache.

Lambda convient aux tâches courtes, événementielles et à trafic irrégulier. Pour un processus qui doit s'exécuter plus longtemps sans interruption, comparez la limite du mode d'invocation et la durée requise pour une tâche Fargate.

### AWS Fargate

Fargate est un moteur de calcul sans serveur pour les conteneurs sur ECS et EKS. Vous définissez le CPU et la mémoire par tâche ou pod, et AWS les exécute sans que vous ayez à gérer d'instances EC2. Il convient aux services de longue durée, aux tâches dépassant les limites de Lambda et aux équipes qui utilisent déjà des conteneurs.

### Amazon API Gateway

API Gateway crée, publie et sécurise des API à toute échelle.

| Type | Usage |
|---|---|
| REST API | Ensemble complet de fonctionnalités : clés d'API, plans d'utilisation, validation des requêtes, mise en cache, WAF, politiques de ressource, API privées |
| HTTP API | Coût et latence réduits, autorisateurs JWT, fonctionnalités plus simples |
| WebSocket API | Communication bidirectionnelle, messagerie instantanée et tableaux de bord en direct |

Il s'intègre avec Lambda, des backends HTTP, d'autres services AWS et des ressources VPC via des liens VPC. Fonctionnalités à connaître : limitation de débit (limite par défaut au niveau du compte avec surcharges par étape et par méthode), un **cache** de réponses pour les REST API, les étapes et déploiements canari, les autorisateurs (IAM, Cognito, Lambda), et la transformation des requêtes et réponses. API Gateway renvoie le code HTTP 429 en cas de limitation de débit.

### AWS Step Functions

Step Functions orchestre des workflows sous forme de **machines à états** définies en Amazon States Language. Les états incluent Task, Choice, Parallel, Map, Wait, Pass, Succeed et Fail. Les mécanismes intégrés de nouvelle tentative et d'interception (Retry et Catch), la gestion des erreurs et l'historique visuel d'exécution évitent d'écrire du code de coordination personnalisé. Deux types de workflows existent :

| Type | Durée | Usage typique |
|---|---|---|
| Standard | Jusqu'à un an, exécution du workflow exactement une fois | Processus métier longs, validation humaine |
| Express | Jusqu'à cinq minutes, au moins une fois, débits très élevés | Traitement de flux de données, IoT, gestion d'événements à fort volume |

Step Functions s'intègre directement à plus de 200 services AWS, de sorte que de nombreuses étapes ne nécessitent aucun code Lambda. Utilisez-le plutôt que d'enchaîner des fonctions Lambda qui s'appellent directement, ce qui crée du couplage et masque les pannes.

### Autres briques gérées

AWS Transfer Family propose des points de terminaison SFTP, FTPS et FTP gérés adossés à S3 ou EFS, afin qu'une intégration avec un partenaire historique ne nécessite aucun serveur. Amazon Cognito gère l'authentification. AWS AppSync fournit un service GraphQL géré. Choisir des **services gérés spécialisés** supprime la charge d'exploitation : utilisez DynamoDB plutôt qu'un magasin clé-valeur autogéré, et SQS plutôt qu'un courtier autogéré.

## Comment cela fonctionne en pratique

Pipeline photo :

1. L'application mobile téléverse une photo vers S3 à l'aide d'une URL présignée.
2. L'événement S3 invoque une fonction Lambda qui crée des miniatures (mémoire définie sur 1 024 MB après tests).
3. Un workflow Step Functions Standard s'exécute : analyser l'image avec Amazon Rekognition, aiguiller selon le résultat avec un état Choice, écrire les métadonnées dans DynamoDB et notifier l'utilisateur via SNS. Chaque tâche dispose d'une politique Retry avec backoff exponentiel et d'un bloc Catch redirigeant vers un gestionnaire d'échec.
4. API Gateway (HTTP API avec un autorisateur JWT issu de Cognito) expose la liste des photos depuis une fonction Lambda qui lit DynamoDB.
5. Une concurrence réservée de 200 sur la fonction de miniatures protège la base de données et les autres fonctions contre un afflux soudain.

Extrait d'une machine à états avec nouvelle tentative :

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": { "FunctionName": "scan-image", "Payload.$": "$" },
      "Retry": [{ "ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2, "MaxAttempts": 3, "BackoffRate": 2 }],
      "Catch": [{ "ErrorEquals": ["States.ALL"], "Next": "NotifyFailure" }],
      "Next": "SaveMetadata"
    },
    "SaveMetadata": { "Type": "Succeed" },
    "NotifyFailure": { "Type": "Fail" }
  }
}
```

Définir la mémoire et le délai d'expiration depuis la CLI :

```bash
aws lambda update-function-configuration --function-name thumbnailer --memory-size 1024 --timeout 60
```

## Pièges courants

- **Utiliser Lambda pour une tâche qui dure une heure.** Vérifiez la limite de durée du mode d'invocation avant de lui attribuer une tâche longue. Si la tâche dépasse cette limite, envisagez Fargate ou Batch.
- **Laisser Lambda monter en charge directement vers une base de données.** Des milliers de connexions simultanées peuvent saturer RDS. Utilisez RDS Proxy ou la concurrence réservée.
- **Stocker l'état dans la fonction.** Les environnements sont réutilisés ou détruits à tout moment. Utilisez DynamoDB ou S3.
- **Enchaîner des fonctions par des appels directs.** Utilisez Step Functions ou des files d'attente.
- **Considérer les clés d'API comme une authentification.** Utilisez des autorisateurs.
- **Ignorer les démarrages à froid sur les chemins critiques pour la latence.** Utilisez la concurrence provisionnée ou un autre modèle de calcul.

## Points clés de l'examen

- Déterminez quand le sans serveur convient et quand les conteneurs ou les instances conviennent mieux.
- Dimensionnez Lambda avec la mémoire, le délai d'expiration et la concurrence, et connaissez ses limites.
- Choisissez le type d'API Gateway et une méthode d'autorisation.
- Sélectionnez Step Functions pour l'orchestration, en distinguant Standard et Express.
- Utilisez Transfer Family et d'autres services gérés plutôt que des serveurs autogérés.

## Résumé

- Les services sans serveur évoluent automatiquement, ne nécessitent aucun correctif et facturent à l'usage.
- Lambda exécute du code événementiel court : jusqu'à 30 minutes par invocation à la demande, jusqu'à 10 240 MB, contrôles de concurrence.
- Fargate exécute des conteneurs sans serveur et n'a pas de limite de durée courte.
- API Gateway publie des API REST, HTTP et WebSocket avec limitation de débit, mise en cache et autorisateurs.
- Step Functions coordonne les étapes avec nouvelles tentatives et gestion des erreurs.
- Utilisez des services gérés spécialisés pour réduire les opérations.
