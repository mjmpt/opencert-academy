---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: fr
title: "Conteneurs sur AWS : ECS, EKS, Fargate, ECR et migration d'applications vers les conteneurs"
summary: "Choisissez une plateforme de conteneurs AWS et diagnostiquez comment une mise en ligne place, démarre et vérifie de nouvelles tâches de service."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon Elastic Container Service?"
    checked: 2026-12-23
    expect: ["task definition", "cluster"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-12-23
    expect: ["kubernetes", "auto mode"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/fargate.html
    title: "Simplify EKS compute management with AWS Fargate"
    checked: 2026-12-23
    expect: ["fargate profile", "daemonsets"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-23
    expect: ["container images", "repository"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html
    title: "Amazon ECS task execution IAM role"
    checked: 2026-12-23
    expect: ["task execution role", "logs"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html
    title: "Amazon ECS task networking options for Fargate"
    checked: 2026-12-23
    expect: ["elastic network interface", "vpc endpoint"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html
    title: "How the Amazon ECS deployment circuit breaker detects failures"
    checked: 2026-12-23
    expect: ["deployment circuit breaker", "rollback"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html
    title: "Amazon ECS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["describe-services", "deployment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Une mise en ligne de paiements doit remplacer les nœuds en toute sécurité
Une banque exécute un service de paiements Java sur deux instances EC2. Les environnements de test et de production utilisent des versions de bibliothèques différentes après des correctifs manuels. La prochaine version regroupe les dépendances dans une image de conteneur. Les opérateurs doivent expliquer pourquoi une ancienne version reçoit encore du trafic alors que la nouvelle image existe dans Amazon ECR.
:::

## Choisissez qui gère l'ordonnancement et le calcul

Une image de conteneur regroupe l'application et ses dépendances d'exécution. Le conteneur fonctionne sur un noyau et une architecture CPU compatibles. Publiez une nouvelle image depuis une compilation répétable. Utilisez un digest ou une étiquette immuable pour qu'un déploiement et un retour arrière puissent désigner un artefact identifiable. Une tâche peut encore dépendre d'une configuration externe, de permissions d'accès et de services de données joignables. Incluez ces dépendances dans le journal de version car deux tâches exécutant la même image peuvent se comporter différemment si ces entrées varient.

Amazon ECS utilise une définition de tâche pour décrire conteneurs, ressources, réseau, permissions et journalisation. Une tâche est l'unité active créée à partir de cette définition. Un service ECS maintient le nombre souhaité de tâches et gère leur remplacement. Les services ECS peuvent enregistrer les tâches dans un groupe cible d'équilibreur de charge afin que l'application reste accessible pendant les remplacements. Un cluster ECS regroupe tâches et services avec leur configuration de calcul.

Amazon EKS fournit un plan de contrôle Kubernetes géré. Choisissez-le lorsque les charges existantes reposent sur des API, manifestes et outils Kubernetes ou lorsque l'équipe exploite déjà Kubernetes. Le calcul peut inclure des groupes de nœuds gérés EKS, EKS Auto Mode ou des charges éligibles sur Fargate. Un pod sur EKS Fargate doit correspondre à un profil Fargate. Si l'application nécessite des DaemonSets, des conteneurs privilégiés ou des pods adossés à EBS, choisissez une option de calcul compatible autre qu'EKS Fargate.

| Exigence d'atelier | Choix | Ce que l'équipe gère encore |
|---|---|---|
| Exécuter un service intégré à AWS sans gérer d'hôtes | ECS sur Fargate | Définition de tâche, ressources, chemins réseau et comportement du service |
| Utiliser des manifestes Kubernetes existants avec charges de nœud | EKS avec calcul de nœuds compatible | Manifestes de charge Kubernetes et configuration du service |
| Contrôler la sélection d'instances EC2 dans une flotte ECS | ECS sur capacité EC2 | La capacité EC2 et son cycle de vie, en plus des définitions de tâche |
| Stocker et distribuer une image de conteneur versionnée | Amazon ECR | Compilation de l'image, comportement du dépôt et références de version |

## Planifiez l'accès pour le téléchargement et pour l'application

Amazon ECR stocke les images. Le rôle d'exécution de tâche ECS permet à l'agent d'effectuer les opérations requises comme le téléchargement depuis un dépôt ECR privé ou l'écriture des journaux de conteneur. Le rôle de tâche accorde des permissions à l'application tournant dans le conteneur. Par exemple, une tâche de paiement peut disposer du rôle d'exécution pour télécharger l'image et du rôle de tâche distinct pour lire sa configuration. Vérifiez quelle identité exécute une opération en échec avant de modifier une politique.

Les tâches Fargate utilisent un réseau au niveau tâche avec une interface réseau élastique. Une tâche en sous-réseau privé a besoin d'un chemin vers les services qu'elle appelle. Une combinaison appropriée de VPC endpoints ou de sortie NAT prend en charge le téléchargement d'image, les journaux et autres dépendances. Si le téléchargement échoue, vérifiez si la tâche peut résoudre et atteindre le registre ainsi que les endpoints de stockage de couches requis, puis contrôlez le rôle d'exécution. Si la tâche démarre mais ne peut lire un élément DynamoDB, examinez le rôle de tâche et le chemin réseau utilisés par l'application.

Externalisez l'état avant de remplacer la première tâche de production. Pour la banque, une tâche peut lancer un paiement et une autre traiter la requête HTTP suivante. L'ID de transaction et son état appartiennent à un service durable. Stockez les sessions utilisateurs de façon centralisée si la continuité l'exige, et placez les fichiers téléversés dans un stockage partagé adapté. La migration vers des conteneurs peut initialement laisser l'application Java en un seul service. Découpez-la quand la propriété des versions, la mise à l'échelle et les frontières de données le justifient.

## Inspectez le service ECS avant de tout remplacer

Le [guide ECS pour AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html) montre `describe-services` pour un service. Cette adaptation en lecture seule sélectionne un cluster de formation nommé et un service de paiement. Remplacez par les noms de votre sandbox. La requête projette la définition de tâche active, les déploiements et l'événement le plus récent.

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

Dans cette simulation, l'ancienne révision exécute encore deux tâches. Le nouveau déploiement principal n'a pas encore démarré ses tâches cibles. L'apparition de la nouvelle révision prouve qu'ECS a accepté la mise à jour, pas que les nouveaux conteneurs savent traiter des paiements.

```json
{
  "Desired": 2,
  "Running": 2,
  "TaskDefinition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42",
  "Deployments": [
    {"Status": "PRIMARY", "Rollout": "IN_PROGRESS", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42", "Running": 0},
    {"Status": "ACTIVE", "Rollout": "COMPLETED", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:41", "Running": 2}
  ],
  "Event": null
}
```

L'exemple omet un événement pour souligner que l'état projeté seul n'identifie pas la cause. Vérifiez les événements du service, puis la raison d'arrêt de la tâche et les journaux applicatifs. Une image impossible à télécharger demande une correction différente d'un conteneur qui démarre puis échoue au contrôle de santé du groupe cible. Une impossibilité de placer de nouvelles tâches peut plutôt révéler un manque d'adresses utilisables ou de capacité. Comparez les résultats du groupe cible pour les nouvelles tâches aux lignes de journal du conteneur sur le même intervalle. Conservez la révision et l'ID de tâche dans le dossier d'incident.

Prolongez l'exercice avec deux définitions de tâche jetables. Dans l'une, faites pointer la référence d'image vers une étiquette volontairement absente du dépôt de formation. Dans l'autre, fournissez une image valide écoutant sur un port différent du contrôle de santé configuré. Comparez les étapes d'échec. Le premier exemple ne peut pas démarrer le conteneur attendu. Le second démarre un conteneur dont la cible ne devient jamais saine. Revenez à la définition fonctionnelle et vérifiez que l'application retrouve le nombre sain prévu. Cet exercice aide l'opérateur à distinguer un problème de livraison d'image d'un problème sur le chemin de requête.

## Vérifiez la mise en ligne depuis un client de paiement

Pour une mise à jour progressive ECS, un disjoncteur de déploiement (deployment circuit breaker) peut détecter un déploiement qui n'arrive pas à se stabiliser. Si le retour arrière automatique est activé et qu'un déploiement précédent terminé existe, ECS peut le restaurer. L'équipe doit encore vérifier le résultat côté client. Une nouvelle tâche peut réussir un contrôle de santé léger mais utiliser un schéma de base incompatible. Exécutez un paiement synthétique en formation avant d'autoriser la progression. Conservez son ID de transaction et vérifiez que l'application lit la transaction après bascule vers la nouvelle révision. Répétez sur la version de retour arrière.

Supposons que deux tâches exécutent l'ancienne image et que le groupe accepte une tâche supplémentaire pendant la mise à jour. Une troisième tâche peut recevoir du trafic une fois ses vérifications passées. Le service peut ensuite retirer une ancienne tâche tout en maintenant la capacité prévue. Si la nouvelle révision échoue au contrôle de santé, confirmez que les cibles saines précédentes restent disponibles et identifiez l'étape en échec via l'événement de service. Veillez à ce que la politique de mise à l'échelle mesure une demande pertinente et laisse de la capacité pour le déploiement et le retour arrière.

Consignez ensemble le digest d'image et la révision de définition de tâche. Vérifiez la version cible enregistrée après retour arrière afin de confirmer l'artefact réellement atteint par les clients.

:::exam-lens Distinguez registre, orchestrateur et capacité
ECR stocke l'image, ECS ou EKS planifient la charge de travail et Fargate ou la capacité de nœuds l'exécutent. Choisissez la combinaison adaptée aux interfaces et exigences opérationnelles de l'application. Diagnostiquez une version par la frontière observée : téléchargement, placement, démarrage du conteneur, santé de l'équilibreur ou requête métier en échec.
:::
