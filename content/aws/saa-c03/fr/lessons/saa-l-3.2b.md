---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: fr
title: "Calcul événementiel, par lots et big data : dimensionnement Lambda, AWS Batch, EMR et Fargate"
summary: "Choisissez un modèle de calcul AWS pour les événements, les tâches planifiées ou l'analytique distribuée, puis mesurez son échéance et son débit."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois charges média partagent une échéance
Une entreprise de médias reçoit des clips tout au long de la journée et publie un rapport qualité chaque matin. Chaque nouveau clip a besoin d'un contrôle léger de ses métadonnées. Le transcodage complet peut prendre plus d'une heure par entrée et doit finir avant la publication. L'équipe des rapports agrège plusieurs jours d'événements avec Spark. Elle veut limiter le travail d'infrastructure, signaler le fichier en échec et reproduire les hypothèses de capacité qui appuient son engagement de livraison.
:::

## Mesurer la forme des tâches avant de choisir le calcul

| Besoin | Option de calcul | Principal critère de dimensionnement |
|---|---|---|
| Valider les métadonnées de chaque envoi à l'arrivée des événements | AWS Lambda Event Functions | Durée d'invocation, mémoire, concurrence et comportement de la source d'événements |
| Planifier de nombreuses tâches conteneurisées liées avec des règles de reprise et de file | AWS Batch | Ordre de la file, capacité de l'environnement, vCPU et mémoire par tâche, échéance |
| Lancer une tâche conteneur autonome de longue durée | Amazon ECS sur AWS Fargate | CPU, mémoire, temps de démarrage, état applicatif et besoin d'un ordonnanceur externe |
| Exécuter une agrégation Spark distribuée existante | Amazon EMR Serverless | Workers, tâches parallèles, placement des données, coût de démarrage et données temporaires |

Pour le contrôle des métadonnées, utilisez une petite fonction Lambda avec une source d'événements adaptée. Enregistrez comme identifiant la clé et la version de l'objet d'entrée afin que le consommateur reconnaisse un résultat déjà traité. Si un fichier est mal formé, l'état de la tâche doit indiquer lequel. Une vague d'envois peut tout de même provoquer une accumulation d'événements. Dans un flux asynchrone, surveillez l'âge et les erreurs de la file ou du chemin d'événements plutôt que de mesurer le traitement au nombre d'envois dont l'accusé de réception a réussi.

Une Lambda Event Function à la demande peut durer jusqu'à 30 minutes par invocation. Lambda Managed Instances autorise jusqu'à 30 minutes pour les appels synchrones et 90 minutes pour les appels asynchrones admissibles et les event source mappings. Les consignes Lambda Managed Instances documentent des exceptions pour les event source mappings Amazon MQ et Amazon DocumentDB. L'appelant synchrone peut avoir une attente autorisée plus courte. Le timeout de la fonction ne détermine donc pas à lui seul le délai maximal de toute la requête. Pour un transcodage soutenu de 100 minutes sans interruption, choisissez une solution conteneurisée. Pour un travail admissible de moins de 90 minutes, comparez le coût et le mode d'exploitation de Managed Instances aux exigences de durée, de runtime et de traitement des événements.

## Inspecter une version déployée avant de régler la mémoire

L'[exemple AWS CLI get-function-configuration](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html) inspecte une version publiée en ajoutant son numéro au nom de la fonction. Cette adaptation en lecture seule concerne la fonction de métadonnées média et ne sélectionne que le runtime, la mémoire et le timeout. Utilisez un profil de test configuré et remplacez la version publiée d'entraînement et la région par vos valeurs.

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

La version compte car la configuration candidate peut être dans une nouvelle version publiée alors que la source d'événements de production appelle encore la version précédente ou cible un alias. Consignez la cible de la source d'événements et la version réellement exécutée pendant l'exercice. Un timeout configuré est une limite supérieure. Évaluez l'effet du dimensionnement de mémoire à partir de la durée observée.

Pour Lambda à la demande, le CPU attribué augmente proportionnellement à la mémoire. Supposons qu'un même jeu d'entrées demande 1,2 seconde avec 512 Mo et 0,5 seconde avec 1 024 Mo. En unités simplifiées mémoire-durée, la première configuration consomme environ 0,6 Go-seconde et la seconde environ 0,5 Go-seconde. La facturation réelle peut inclure d'autres facteurs. Comparez la mémoire configurée et la durée facturée pour des fichiers représentatifs. Incluez le fichier le plus volumineux et les erreurs causées par des dépendances lentes. Le réglage de mémoire peut accélérer moins fortement une tâche en attente d'une API en aval qu'une transformation limitée par le CPU.

Estimez une capacité de départ à l'aide de la concurrence. Si la fonction reçoit 200 requêtes par seconde et que chaque exécution dure en moyenne une demi-seconde, la charge stable nécessite environ 100 exécutions simultanées selon ces hypothèses. Ajoutez une marge pour la variation et vérifiez que le magasin de métadonnées en aval peut absorber le trafic. Si la concurrence réservée limite la fonction à 80, une partie du travail peut être limitée ou mise en tampon selon la configuration de l'invocation et de la file. Mesurez l'âge de la file et le taux d'achèvement en plus de la concurrence.

## Définir la file batch et les preuves d'achèvement

AWS Batch planifie les tâches. Une définition de tâche décrit notamment l'image conteneur et ses ressources. Une file de tâches transmet les soumissions à l'environnement de calcul qui lui est associé. Choisissez une capacité compatible, par exemple EC2 ou Fargate, selon le type de tâche, le budget d'exploitation et le besoin de contrôler les options d'instance. Utilisez des files distinctes lorsque les priorités de publication et de retraitement sont différentes. Vérifiez la capacité maximale et assurez-vous que les petites tâches peuvent tenir dans les ressources disponibles.

Mesurez séparément le temps d'attente de capacité et le temps de traitement. Une tâche peut manquer son échéance même si sa fonction de calcul est saine, lorsque le démarrage ou la mise en file consomme l'essentiel de la fenêtre. Supposons que le dernier envoi arrive à 03:00 et que la publication soit prévue à 06:00. Quinze minutes d'attente, 100 minutes de traitement et 20 minutes de vérification prennent 135 minutes, ce qui laisse 45 minutes pour la reprise. Un retraitement complet peut manquer l'échéance. Conservez des points de contrôle récupérables ou partitionnez le travail si l'encodeur le permet. Une reprise réussie ne doit pas publier de ressource partielle ou en double.

Si chaque encodeur a besoin de quatre vCPU et que la file doit en exécuter douze simultanément, la conception de calcul doit fournir au moins 48 vCPU pour ces tâches. Cette estimation suppose aussi que les travailleurs choisis satisfont les besoins de mémoire par tâche et que le stockage de sortie accepte des écritures simultanées. Surveillez le nombre d'encodeurs en attente et en cours, ainsi que l'attente de la tâche la plus ancienne. Ces données aident à distinguer une limite de capacité d'une entrée unique, volumineuse et lente.

Configurez les timeouts et reprises des tâches selon le comportement documenté. Le [guide AWS Batch sur les délais](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html) distingue une tentative qui échoue et peut être relancée selon la politique d'une tâche arrêtée par AWS Batch après dépassement du timeout, qui n'est pas relancée. Ne comptez pas sur des tâches exécutées sur Fargate pour dépasser 14 jours. Les tâches média sont plus courtes, mais l'équipe doit tout de même mesurer explicitement l'annulation, la reprise et le nettoyage des sorties intermédiaires.

## Vérifier le résultat Spark indépendamment de la capacité de calcul

EMR Serverless fournit un runtime pour des frameworks pris en charge comme Spark et Hive, sans cluster à exploiter. Pour le rapport qualité, associez l'application Spark aux entrées S3, aux autorisations d'exécution et au format de sortie. Une partition des entrées par date peut réduire le travail si la tâche ne lit que les derniers jours. Les performances dépendent aussi de l'organisation et du déséquilibre des données. Un état de tâche réussi indique que la requête s'est terminée sans erreur. Vérifiez les nombres de lignes et une agrégation de référence à partir d'un jeu de données contrôlé de petite taille.

L'équipe peut ensuite consigner la distribution des durées des contrôles de métadonnées, les tâches Batch les plus longues et les plus anciennes, ainsi que le résultat et l'heure de fin du traitement Spark. Effectuez un exercice avec des entrées tardives et une capacité sous pression. Vérifiez si la conception respecte encore l'heure de publication ou si elle doit appliquer une heure limite convenue. Comparez l'option de calcul au facteur limitant mesuré pour chaque charge.

:::exam-lens Faire correspondre durée d'exécution, empaquetage et planification
Lambda convient au traitement événementiel qui respecte les limites d'invocation et d'appelant. Fargate fournit le calcul conteneurisé, tandis que Batch ajoute la planification et les files de tâches. EMR Serverless convient aux frameworks analytiques distribués pris en charge. Vérifiez l'échéance en additionnant attente dans la file, démarrage, traitement et validation.
:::
