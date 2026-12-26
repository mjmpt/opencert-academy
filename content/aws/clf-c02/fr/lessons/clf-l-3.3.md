---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: fr
title: "Calcul sur AWS : EC2, conteneurs, Lambda, Auto Scaling et équilibreurs de charge"
summary: "Familles d'instances EC2, quand utiliser des conteneurs ou du serverless, comment Auto Scaling et Elastic Load Balancing fonctionnent ensemble, et les options de plateforme plus simples."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Modernisation du calcul d’une plateforme média
Une entreprise média retire des serveurs vieillissants qui hébergent trois charges différentes : un frontal web dont le trafic triple à midi et tombe presque à zéro la nuit, un traitement vidéo nocturne de deux heures limité par le processeur, et un petit script qui redimensionne quelques centaines d’images envoyées chaque jour. Une bonne combinaison d’instances EC2, Auto Scaling avec Elastic Load Balancing, conteneurs/Fargate et AWS Lambda doit éviter les astreintes nocturnes et le calcul inactif.
:::

## Faire fonctionner ensemble ELB, EC2 Auto Scaling et Lambda

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Associer Application Load Balancer, EC2 Auto Scaling et AWS Lambda pilotée par événements",
  "caption": "Exemple de site média. Application Load Balancer vérifie les cibles web, Auto Scaling maintient la capacité, et les uploads S3 déclenchent une fonction Lambda Event Function.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "alb",
      "role": "HTTP/HTTPS couche 7",
      "label": "Application Load Balancer"
    },
    {
      "id": "asg",
      "role": "Min. 2 / max. 10",
      "label": "EC2 Auto Scaling (Multi-AZ)"
    },
    {
      "id": "s3",
      "role": "Déclencheur d’événement",
      "label": "S3 Upload Bucket"
    },
    {
      "id": "lam",
      "role": "Fonction à la demande",
      "label": "AWS Lambda Resize"
    }
  ],
  "edges": [
    {
      "from": "alb",
      "to": "asg",
      "label": "cibles enregistrées"
    },
    {
      "from": "asg",
      "to": "s3",
      "label": "image envoyée par un éditeur"
    },
    {
      "from": "s3",
      "to": "lam",
      "label": "invocation par événement"
    }
  ],
  "steps": [
    {
      "label": "1. Répartir HTTP vers des cibles saines (Elastic Load Balancing)",
      "note": "Application Load Balancer peut router les requêtes HTTP par nom d’hôte ou chemin. Il les envoie normalement aux cibles saines. Si toutes les cibles d’un groupe échouent aux health checks dans les zones activées, l’équilibreur peut passer en fail open et router vers ces cibles.",
      "activeNodes": [
        "alb"
      ],
      "states": {
        "alb": "Health checks actifs"
      },
      "badge": "ELB répartit le trafic ; Auto Scaling modifie le nombre d’instances."
    },
    {
      "label": "2. Augmenter la capacité à midi et remplacer les pannes (EC2 Auto Scaling)",
      "note": "Le groupe lance les instances depuis un template dans deux Availability Zones. Dans cet exemple, minimum 2 et maximum 10 ; une target-tracking policy CPU à 50 % est configurée séparément. Les health checks du groupe peuvent provoquer le remplacement d’instances défaillantes.",
      "activeNodes": [
        "alb",
        "asg"
      ],
      "activeEdge": "alb->asg",
      "states": {
        "asg": "2 → 8 → 2 instances"
      },
      "badge": "Vérifiez que l’instance de remplacement devient saine."
    },
    {
      "label": "3. Redimensionner une image après upload S3 (AWS Lambda)",
      "note": "La notification upload appelle la fonction Lambda Event Function à la demande. Son timeout maximal est de 30 minutes. Ce modèle utilise des frais de requête et de calcul à la demande ; le traitement d’image prend bien moins que la durée maximale.",
      "activeNodes": [
        "s3",
        "lam"
      ],
      "activeEdge": "s3->lam",
      "states": {
        "lam": "Paiement par requête et ms"
      },
      "badge": "Le transcodage de deux heures est un traitement batch séparé."
    }
  ]
}
```

## Ce qu'il faut savoir

### Amazon EC2

**Amazon Elastic Compute Cloud (Amazon EC2)** fournit des serveurs virtuels appelés **instances**. Vous choisissez une **Amazon Machine Image (AMI)** qui contient le système d'exploitation, un **type d'instance** qui définit le processeur et la mémoire, le stockage, le réseau et un groupe de sécurité. Vous gérez le système d'exploitation et tout ce qui s'y trouve. EC2 convient aux charges de travail qui exigent un contrôle complet, un système d'exploitation précis, ou des logiciels qui attendent un serveur.

### Familles d'instances

Les types d'instances sont regroupés en familles selon leurs points forts.

| Famille | Point fort | Charges de travail typiques |
|---|---|---|
| **Usage général** | Équilibre entre processeur, mémoire et réseau | Serveurs web, petites bases de données, développement |
| **Optimisée pour le calcul** | Performance processeur élevée | Traitement par lots, encodage vidéo, serveurs de jeu, modélisation scientifique |
| **Optimisée pour la mémoire** | Grande mémoire pour les jeux de données gardés en mémoire | Bases de données en mémoire, analyse de mégadonnées en temps réel |
| **Optimisée pour le stockage** | Entrées-sorties disque locales, rapides et nombreuses | Entrepôts de données, traitement de journaux, grosses bases transactionnelles |
| **Calcul accéléré** | GPU ou autres accélérateurs matériels | Apprentissage automatique, rendu graphique, traitement vidéo |

Le transcodage vidéo convient à une instance optimisée pour le calcul. Le frontal web convient à l'usage général.

### Conteneurs

Un conteneur regroupe une application avec ses bibliothèques, afin qu'elle fonctionne partout de la même façon. AWS propose :

- **Amazon Elastic Container Service (Amazon ECS)** : le service d'orchestration de conteneurs propre à AWS.
- **Amazon Elastic Kubernetes Service (Amazon EKS)** : Kubernetes géré, pour les équipes qui utilisent déjà Kubernetes ou veulent son écosystème.
- **AWS Fargate** : un moteur de calcul serverless pour les conteneurs sur ECS et EKS. Vous définissez le processeur et la mémoire de chaque tâche, sans gérer les instances EC2 sous-jacentes.
- **Amazon Elastic Container Registry (Amazon ECR)** : stocke les images de conteneurs.

Avec ECS ou EKS, vous pouvez faire tourner les conteneurs sur des instances EC2 que vous gérez, ou sur Fargate, où AWS gère les serveurs.

### Calcul serverless : AWS Lambda

**AWS Lambda** exécute votre code sans que vous ayez à provisionner ni gérer de serveurs. Une fonction démarre à l'arrivée d'un événement, comme l'envoi d'un fichier dans S3, un appel d'API ou une planification. Lambda s'adapte en lançant davantage de copies en parallèle, et vous payez le nombre de requêtes et le temps de calcul utilisé. Les Lambda Event Functions à la demande acceptent jusqu'à 30 minutes par invocation. Avec Lambda Managed Instances, les invocations asynchrones et les mappages de sources d'événements compatibles peuvent aller jusqu'à 90 minutes, à l'exception des mappages Amazon MQ et Amazon DocumentDB. Les invocations synchrones restent limitées à 30 minutes. Le code de redimensionnement d'images est un cas classique de Lambda : il tourne quelques centaines de fois par jour et la facturation à la demande de cet exemple dépend des requêtes et du temps d'exécution.

### Comparer les options de calcul

| Option | Vous gérez | Mise à l'échelle | Idéal pour |
|---|---|---|---|
| **EC2** | Système d'exploitation, correctifs, environnement d'exécution, application | Groupes Auto Scaling | Contrôle complet, serveurs qui tournent longtemps |
| **ECS ou EKS sur EC2** | Instances et conteneurs | Mise à l'échelle du cluster et du service | Conteneurs avec contrôle sur les hôtes |
| **Fargate** | Uniquement les conteneurs | Par tâche | Conteneurs sans serveurs à gérer |
| **Lambda** | Uniquement le code | Automatique, par requête | Tâches courtes déclenchées par des événements |

### Amazon EC2 Auto Scaling

Un **groupe Auto Scaling** maintient en fonctionnement un nombre défini d'instances saines. Vous fixez un minimum, un maximum et une capacité souhaitée. Si une instance échoue à un contrôle de santé, le groupe la remplace. Les **politiques de mise à l'échelle** ajoutent ou retirent des instances, par exemple pour maintenir l'utilisation moyenne du processeur autour de 50 pour cent. Un **modèle de lancement** indique au groupe quelle AMI, quel type d'instance et quel groupe de sécurité utiliser.

### Elastic Load Balancing

**Elastic Load Balancing (ELB)** répartit le trafic entrant entre des cibles saines, dans plusieurs zones de disponibilité.

| Équilibreur de charge | Couche | Usage |
|---|---|---|
| **Application Load Balancer** | HTTP et HTTPS (couche 7) | Applications web ; routage selon le chemin ou le nom d'hôte |
| **Network Load Balancer** | TCP et UDP (couche 4) | Performance très élevée, adresses IP fixes, protocoles non HTTP |
| **Gateway Load Balancer** | Trafic réseau vers des appliances | Pare-feu et outils d'inspection tiers |

Auto Scaling et ELB fonctionnent en binôme : le groupe ajoute et remplace les instances, et l'équilibreur de charge n'envoie du trafic qu'aux instances saines.

### Options de plateforme plus simples

- **AWS Elastic Beanstalk** : vous envoyez le code de votre application, et le service provisionne et gère pour vous les instances, l'équilibreur de charge et Auto Scaling. Vous pouvez toujours voir et modifier les ressources sous-jacentes.
- **Amazon Lightsail** : serveurs virtuels simples, à forfait mensuel fixe, pour les petits sites et les applications simples.
- **AWS Batch** : exécute des tâches de calcul par lots à n'importe quelle échelle et gère le calcul à votre place.

## Choisir une famille d’instances EC2 adaptée

| Famille EC2 | Atout matériel | Charges de travail fréquentes |
|---|---|---|
| Usage général | Équilibre CPU, mémoire et réseau | Serveurs web, petites bases, développement/test |
| Optimisée pour le calcul | CPU haute performance | Batch, transcodage vidéo, jeux, modélisation scientifique |
| Optimisée pour la mémoire | Grande mémoire par rapport au CPU | Base en mémoire et analyse temps réel |
| Optimisée pour le stockage | Nombreuses E/S locales NVMe/SSD | Entrepôt, journaux, base transactionnelle locale |
| Calcul accéléré | GPU ou accélérateur spécialisé | ML, rendu 3D et traitement vidéo |

Le frontal web correspond à l’usage général ; le transcodage de deux heures est limité par le CPU et relève davantage d’une instance optimisée pour le calcul ou d’un job batch. ECS orchestre les conteneurs et EKS fournit Kubernetes géré. Fargate est le moteur de calcul serverless pour les tâches ECS/EKS, pas un orchestrateur. AWS Batch planifie du calcul batch ; Elastic Beanstalk automatise l’orchestration PaaS ; Lightsail propose des offres groupées simples.

## Inspecter séparément la capacité web et la santé des cibles

Le groupe de formation `web-asg` est lu dans `eu-west-1`. La première commande affiche capacité souhaitée, minimum, maximum, cycle de vie et target groups. La deuxième vérifie la santé dans le groupe de cibles attendu. Les noms et l’ARN sont des fixtures de formation ; adaptez-les uniquement dans un bac à sable autorisé.

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

Le ticket attend Desired 2, Min 2 et Max 10. Si une cible est `unhealthy` avec `Target.ResponseCodeMismatch`, l’acceptation échoue : inspectez le chemin du health check et la réponse HTTP de l’application avant d’approuver. Une réponse vide impose de vérifier compte, Région et nom du groupe. Si toutes les cibles échouent aux health checks, l’ALB peut passer en fail open ; une requête applicative distincte reste nécessaire pour vérifier ce que voient les utilisateurs. La grace period de 600 secondes est une valeur de scénario, pas une recommandation universelle, et une CPU target-tracking policy doit être configurée séparément.

## Définir le timeout de la fonction d’image

Le guide AWS [Lambda timeout](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) fixe le maximum d’une invocation on-demand Event Function à 1 800 secondes. Mesurez fichiers habituels et entrées maximales, puis réservez du temps pour les lectures S3 lentes. Une invocation synchrone peut avoir un timeout appelant plus court. Pour l’upload S3 asynchrone, l’utilisateur n’attend pas la miniature.

AWS documente jusqu’à 90 minutes pour les invocations asynchrones et certains event source mappings sur Lambda Managed Instances. Cette durée plus longue exclut Amazon MQ et Amazon DocumentDB event source mappings ; les invocations synchrones restent limitées à 30 minutes. Le traitement vidéo de deux heures dépasse ces durées et doit être un job batch séparé. Écrivez les images redimensionnées dans un bucket destination distinct : réécrire dans le même bucket peut déclencher une boucle si la notification couvre aussi la sortie. Le guide AWS [S3 notifications with Lambda](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html) décrit le risque et le filtrage par préfixe.

## Pièges courants

- **Faire tourner du code court et déclenché par des événements sur une instance EC2 toujours active.** AWS gère les serveurs de Lambda. L'activation de Provisioned Concurrency entraîne des frais distincts.
- **Mettre deux heures de transcodage vidéo dans une seule invocation.** Utilisez EC2, Fargate, AWS Batch ou découpez le travail.
- **Confondre Auto Scaling et équilibrage de charge.** Auto Scaling modifie le nombre d'instances. ELB répartit le trafic entre elles.
- **Croire que Fargate est un orchestrateur de conteneurs distinct.** Fargate est le moteur de calcul serverless pour ECS et EKS.
- **Placer toutes les instances dans une seule zone de disponibilité.** Répartissez le groupe Auto Scaling sur au moins deux AZ pour la haute disponibilité.

## Points clés de l'examen

- Associer une charge de travail à une famille d'instances EC2.
- Choisir entre EC2, des conteneurs sur ECS ou EKS, Fargate et Lambda pour un besoin décrit.
- Expliquer comment les groupes Auto Scaling apportent l'élasticité et remplacent les instances défaillantes.
- Décrire le rôle d'Elastic Load Balancing et quand utiliser un Application ou un Network Load Balancer.
- Reconnaître Elastic Beanstalk et Lightsail comme des moyens plus simples de faire tourner une application.

## Résumé

- EC2 fournit des serveurs virtuels regroupés en familles : usage général, calcul, mémoire, stockage et calcul accéléré.
- ECS et EKS exécutent des conteneurs ; Fargate les exécute sans serveurs à gérer.
- Lambda exécute du code déclenché par des événements. Vérifiez la durée maximale qui s'applique à votre type d'invocation.
- Auto Scaling ajuste le nombre d'instances et remplace celles qui échouent ; ELB répartit le trafic entre les cibles saines.
- Elastic Beanstalk et Lightsail simplifient l'exécution d'une application lorsque vous n'avez pas besoin d'un contrôle total.

:::predict Avant de vérifier : l’équipe veut exécuter des microservices conteneurisés avec Amazon ECS sans provisionner, corriger ni dimensionner des hôtes EC2 sous-jacents. Quel moteur de calcul associer à ECS ?
AWS Fargate. ECS orchestre les tâches ; Fargate exécute leurs conteneurs sans hôtes EC2 gérés par le client.
:::
:::warning Pièges sur le calcul AWS
- Un transcodage unique de deux heures dépasse le maximum d’une fonction on-demand. Utilisez un job batch ou des unités plus courtes et reprenables.
- Auto Scaling ajoute, retire ou remplace la capacité ; Elastic Load Balancing répartit les requêtes vers les cibles saines.
- ECS et EKS orchestrent les conteneurs ; Fargate fournit le calcul serverless pour leurs conteneurs sans instances EC2.
:::
:::exam-lens CLF-C02 Domaine 3 (clf-3.3), repères d’examen
Retenez les cinq familles EC2 : usage général, calcul, mémoire, stockage et calcul accéléré/GPU. Distinguez ECS, EKS, Fargate, ECR et Lambda. Application Load Balancer traite HTTP/HTTPS couche 7 ; Network Load Balancer traite TCP/UDP couche 4 avec IP statiques ; Gateway Load Balancer sert aux appliances d’inspection. Beanstalk, Lightsail et AWS Batch répondent à d’autres besoins de plateforme.
:::
