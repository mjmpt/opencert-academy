---
id: saa-l-3.2b
exam: saa-c03
lang: fr
title: "Calcul par lots, big data et événementiel : dimensionnement Lambda, AWS Batch, EMR et Fargate"
summary: "Choisissez le calcul géré pour les charges par lots, analytiques et événementielles, et dimensionnez Lambda et les conteneurs pour atteindre les objectifs de performance."
---

## Scénario

Une société d'analyse marketing possède quatre charges de travail : un traitement nocturne de 40 000 fichiers image à l'aide d'un conteneur personnalisé, une tâche Spark sur plusieurs téraoctets de données de parcours de navigation, une fonction qui redimensionne des images lors du téléversement en moins d'une seconde, et un service d'API de longue durée. L'équipe exploite actuellement un seul grand cluster EC2 24 heures sur 24 pour l'ensemble et paie pour du temps d'inactivité. Vous devez associer chaque charge au service de calcul géré approprié et la dimensionner.

## Ce qu'il faut savoir

### Choisir le modèle de calcul

| Forme de la charge | Service | Pourquoi |
|---|---|---|
| Courte, déclenchée par événement, avec pics, jusqu'à 30 minutes avec Event Functions à la demande | AWS Lambda | Aucun serveur, mise à l'échelle par requête |
| Services conteneurisés de longue durée | ECS ou EKS sur Fargate | Aucune gestion de nœud, aucune limite de durée |
| File de nombreuses tâches indépendantes, conteneurs ou scripts, ordonnanceurs par lots | AWS Batch | Files de tâches, planification et gestion de capacité |
| Frameworks big data (Spark, Hive, Presto, Hadoop) | Amazon EMR | Clusters gérés, EMR Serverless, EMR sur EKS |
| Stable, contrôle total, matériel spécifique | EC2 | Flexibilité maximale |
| Orchestration d'étapes entre services | Step Functions | Machines à états avec nouvelles tentatives |

### Dimensionner AWS Lambda

Lambda dispose d'un réglage principal de performance : la **mémoire**, de 128 Mo à 10 240 Mo. La puissance CPU, la bande passante réseau et (au-delà d'un seuil) le nombre de vCPU augmentent avec la mémoire. Une fonction limitée par le CPU s'exécute souvent plus rapidement avec plus de mémoire, et comme la facturation dépend de la mémoire multipliée par la durée, le coût total peut rester identique ou diminuer. Trouvez le point optimal en testant plusieurs réglages ou en utilisant AWS Lambda Power Tuning ou Compute Optimizer for Lambda. Autres leviers :

- La **concurrence provisionnée** conserve des environnements initialisés prêts à l'emploi, supprimant les démarrages à froid pour les chemins sensibles à la latence.
- La **concurrence réservée** réserve de la capacité pour une fonction et la plafonne, protégeant ainsi les systèmes en aval.
- **SnapStart** accélère les démarrages à froid pour les environnements d'exécution pris en charge en reprenant à partir d'un instantané.
- **Architecture** : arm64 (Graviton) est souvent moins cher et plus rapide.
- **Initialisation hors du gestionnaire (handler)** : créez les clients SDK et les connexions aux bases de données une seule fois par environnement.
- **Délai d'expiration et nouvelles tentatives** : définissez un délai légèrement supérieur à la durée attendue. Pour les invocations asynchrones, configurez les tentatives et une DLQ ou une destination en cas d'échec.
- **Taille de lot du mappage de source d'événements** : pour SQS et Kinesis, des lots plus grands améliorent le débit.

### Fargate et conteneurs pour les performances

Les tailles de tâches Fargate associent vCPU et mémoire (par exemple 1 vCPU avec 2 à 8 Go). Choisissez la plus petite taille répondant au besoin mesuré. Utilisez la mise à l'échelle automatique du service selon le CPU, la mémoire ou le nombre de requêtes ALB. Fargate Spot offre des tarifs réduits pour les tâches interruptibles. Pour des GPU ou des types d'instances spécifiques, utilisez ECS sur capacité EC2.

### AWS Batch

Batch exécute des tâches de calcul par lots sous forme de conteneurs sur une capacité gérée EC2, Spot ou Fargate. Vous définissez une **définition de tâche** (image de conteneur, vCPU, mémoire, commande), des **files d'attente de tâches** avec priorités et des **environnements de calcul**. Batch lance le nombre approprié d'instances pour vider la file, puis redescend à zéro. Les **tâches en tableau (Array jobs)** exécutent des milliers de copies d'une tâche avec un index. Les dépendances entre tâches et l'intégration avec Step Functions permettent de construire des pipelines. Ce service convient au traitement nocturne d'images : soumettez 40 000 éléments sous forme de tâche en tableau et utilisez Spot pour réduire les coûts.

### Amazon EMR

EMR fournit des frameworks big data gérés tels qu'Apache Spark, Hive, Presto/Trino, Flink et HBase. Options de déploiement : clusters EMR sur EC2 (persistants ou transitoires), **EMR Serverless** (soumettez une tâche sans gérer de clusters) et EMR sur EKS. Les données résident généralement dans S3 (EMR File System, EMRFS), ce qui permet d'utiliser des clusters transitoires : démarrer, traiter, écrire les résultats et résilier. Utilisez des instances Spot pour les nœuds de tâche. Comparaison avec AWS Glue : Glue est un service ETL sans serveur doté d'un catalogue de données, tandis qu'EMR offre davantage de contrôle sur le framework et le cluster.

### Calcul distribué en périphérie

CloudFront Functions et Lambda@Edge exécutent du code aux emplacements périphériques pour la réécriture d'en-têtes, les redirections et l'autorisation avec une latence minimale. **AWS Local Zones**, **Wavelength** et **Outposts** rapprochent le calcul des utilisateurs ou des données sur site. AWS IoT Greengrass exécute des fonctions sur les appareils. Choisissez-les lorsque la latence vers l'utilisateur ou la localité des données est l'exigence principale.

### Découplage pour une mise à l'échelle indépendante

Placez des files d'attente entre le producteur et ces services de calcul afin que chaque côté évolue séparément. Une file SQS avec Lambda comme consommateur adapte le nombre de fonctions au volume en attente. Une file SQS avec un groupe Auto Scaling met à l'échelle EC2 selon le volume en attente par instance.

## Comment cela fonctionne en pratique

Pour l'entreprise d'analyse :

1. Lot d'images : empaquetez le processeur d'images dans un conteneur, enregistrez une définition de tâche Batch (2 vCPU, 4 Go), créez un environnement de calcul basé sur Spot et soumettez une tâche en tableau de 40 000 éléments enfants.
2. Parcours de navigation : exécutez un cluster EMR transitoire (ou EMR Serverless) qui lit depuis S3, exécute Spark et écrit du Parquet dans S3.
3. Redimensionnement d'image au téléversement : événement S3 vers Lambda à 1 024 Mo sur arm64, avec concurrence réservée pour protéger l'API en aval.
4. Service d'API : service ECS sur Fargate avec ALB et suivi de cible sur le nombre de requêtes.

```bash
aws batch submit-job --job-name resize-nightly --job-queue spot-queue \
  --job-definition resize:3 --array-properties size=40000
aws lambda update-function-configuration --function-name resizer --memory-size 1024 --architectures arm64
aws emr-serverless start-job-run --application-id 00abc123 --execution-role-arn arn:aws:iam::111122223333:role/emr-job \
  --job-driver '{"sparkSubmit":{"entryPoint":"s3://jobs/clicks.py"}}'
```

Mesurez la fonction Lambda à 512, 1 024, 2 048 et 3 008 Mo. Si la durée à 2 048 Mo est inférieure à la moitié de la durée à 1 024 Mo, le réglage supérieur est à la fois moins cher et plus rapide.

## Pièges courants

- **Exécuter des tâches longues sur Lambda.** Une invocation Lambda Event Functions à la demande peut durer jusqu'à 30 minutes. Sur Lambda Managed Instances, les invocations asynchrones et celles des mappages de sources d'événements compatibles peuvent durer jusqu'à 90 minutes. Pour les tâches continues plus longues, comparez Batch, Fargate et EMR.
- **Laisser la mémoire par défaut à 128 Mo.** Cela limite également le CPU. Testez des tailles plus grandes.
- **Clusters EMR persistants pour des tâches nocturnes.** Utilisez des clusters transitoires ou EMR Serverless.
- **Oublier les limites de concurrence.** Une rafale d'événements peut épuiser la concurrence du compte et limiter d'autres fonctions.
- **Ignorer la gestion des interruptions Spot.** Batch réessaie, mais les tâches doivent être idempotentes.
- **Ouvrir une connexion de base de données par invocation.** Réutilisez les connexions ou utilisez RDS Proxy.

## Points clés de l'examen

- Choisir entre Lambda, Fargate, Batch, EMR et EC2 pour une charge de travail décrite.
- Dimensionner la mémoire Lambda pour atteindre les objectifs de performance et expliquer le lien avec le CPU.
- Utiliser correctement la concurrence provisionnée et la concurrence réservée.
- Choisir EMR pour Spark et Hadoop, et Glue pour l'ETL sans serveur.
- Découpler producteurs et consommateurs avec des files d'attente afin que chacun évolue indépendamment.

## Résumé

- Lambda convient aux traitements événementiels courts. La mémoire détermine le CPU, et davantage de mémoire peut revenir moins cher par tâche.
- Fargate exécute des conteneurs de longue durée sans serveurs.
- Batch met en file et exécute des tâches conteneurisées sur de la capacité gérée ou Spot.
- EMR exécute des frameworks big data, idéalement sous forme de clusters transitoires ou sans serveur.
- Le calcul en périphérie réduit la latence pour les utilisateurs et les données locales.
- Les files d'attente permettent aux producteurs et au calcul d'évoluer indépendamment.
