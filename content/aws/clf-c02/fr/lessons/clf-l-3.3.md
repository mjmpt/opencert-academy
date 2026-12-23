---
id: clf-l-3.3
exam: clf-c02
lang: fr
title: "Calcul sur AWS : EC2, conteneurs, Lambda, Auto Scaling et équilibreurs de charge"
summary: "Familles d'instances EC2, quand utiliser des conteneurs ou du serverless, comment Auto Scaling et Elastic Load Balancing fonctionnent ensemble, et les options de plateforme plus simples."
---

## Scénario

Une entreprise de médias fait tourner trois charges de travail sur de vieux serveurs. Un frontal web voit son trafic tripler chaque jour à l'heure du déjeuner, puis tomber presque à zéro la nuit. Un traitement nocturne de transcodage vidéo a besoin de processeurs puissants pendant environ deux heures. Un petit morceau de code redimensionne chaque image que les éditeurs envoient, quelques centaines de fois par jour. Les serveurs doivent être remplacés, et l'architecte a un ticket : « Choisir la bonne option de calcul AWS pour chaque charge de travail, et faire en sorte que le frontal web survive à la panne d'un serveur sans que personne soit appelé en astreinte ».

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

## Comment cela fonctionne en pratique

L'architecte rédige le plan de calcul.

```text
Charge de travail   Choix                                 Pourquoi
Front web           EC2 usage général dans un groupe Auto   Pic à l'heure du déjeuner, doit survivre
                    Scaling, min 2, max 10,                 à la panne d'une instance ou d'une zone
                    derrière un Application Load Balancer
Transcodage vidéo   EC2 optimisé calcul, lancé par          Deux heures de CPU intensif chaque nuit
                    planification, arrêté après la tâche
Redimensionnement   AWS Lambda déclenché par un envoi S3    Court, piloté par événements, inactif la journée
```

### Construire le niveau web

1. Créez un modèle de lancement avec l'AMI web, un type d'instance à usage général et le groupe de sécurité web.
2. Créez un groupe Auto Scaling réparti sur deux zones de disponibilité, avec un minimum de 2, une capacité souhaitée de 2 et un maximum de 10.
3. Ajoutez une politique de suivi de cible : maintenez l'utilisation moyenne du processeur à 50 pour cent.
4. Créez un Application Load Balancer dans les sous-réseaux publics et rattachez-lui le groupe cible du groupe.

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

À l'heure du déjeuner, le processeur monte, la politique ajoute des instances, et l'équilibreur de charge commence à envoyer du trafic à chaque nouvelle instance dès qu'elle réussit ses contrôles de santé. La nuit, le groupe revient à deux instances. Si une instance tombe en panne, le groupe la remplace, et personne n'est appelé en astreinte.

### La fonction d'image

La fonction Lambda est reliée au bucket de téléversement par une notification d'événement S3. Chaque envoi exécute la fonction une fois. Il n'y a aucun serveur à corriger, et le coût mensuel correspond à quelques centaines d'invocations courtes.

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
