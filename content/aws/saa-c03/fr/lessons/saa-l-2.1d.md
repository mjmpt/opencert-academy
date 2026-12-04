---
id: saa-l-2.1d
exam: saa-c03
lang: fr
title: "Mise à l'échelle et équilibrage de charge : Auto Scaling, types d'ELB et stratégies de scaling"
summary: "Choisissez la mise à l'échelle horizontale ou verticale, configurez des politiques Auto Scaling et sélectionnez le bon type d'Elastic Load Balancing."
---

## Scénario

Une application de billetterie fonctionne sur une seule grande instance EC2. Lors de l'ouverture des ventes, le CPU atteint 100 % et le site se fige. Un ingénieur propose d'acheter une instance encore plus grande. L'architecte propose plusieurs petites instances derrière un équilibreur de charge qui s'ajoutent lorsque la charge monte et disparaissent lorsqu'elle baisse, sans qu'aucun client ne voie de page d'erreur. Deuxième exigence : un service de jeu en temps réel sur la même plateforme a besoin d'un équilibreur de charge capable de gérer des millions de connexions TCP avec des adresses IP statiques.

## Ce qu'il faut savoir

### Mise à l'échelle verticale et horizontale

La **mise à l'échelle verticale** (scale up) consiste à utiliser une instance plus grande : davantage de CPU, de mémoire ou de stockage. Elle est simple mais possède une limite supérieure, nécessite un arrêt et un redémarrage pour la plupart des changements et laisse un point de défaillance unique. La **mise à l'échelle horizontale** (scale out) ajoute davantage de copies d'un composant derrière un équilibreur de charge. Elle n'a presque aucun plafond, améliore la disponibilité entre zones de disponibilité et fonctionne au mieux pour les couches sans état. Les bases de données constituent l'exception habituelle : elles montent d'abord en charge verticalement, puis horizontalement via des réplicas en lecture, le partitionnement (sharding) ou des moteurs distribués.

### Amazon EC2 Auto Scaling

Un **groupe Auto Scaling (ASG)** maintient un parc d'instances EC2 entre une taille minimale et une taille maximale, autour d'une capacité souhaitée. Il remplace les instances défaillantes, les répartit dans les sous-réseaux (zones de disponibilité) que vous choisissez et les enregistre dans les groupes cibles d'équilibreurs de charge. Il lance les instances à partir d'un **modèle de lancement (launch template)**, qui définit l'AMI, le type d'instance, les groupes de sécurité et les données utilisateur. Une politique d'instances mixtes combine des capacités On-Demand et Spot ainsi que plusieurs types d'instances.

Politiques de mise à l'échelle :

| Politique | Fonctionnement | Usage |
|---|---|---|
| Suivi de cible (Target tracking) | Maintient une métrique proche d'une cible, par exemple 50 % de CPU moyen ou 1 000 requêtes par cible | Choix par défaut, le plus simple à exploiter |
| Mise à l'échelle par paliers (Step scaling) | Ajoute ou retire de la capacité par paliers selon l'ampleur de l'alarme | Contrôle fin des réactions |
| Mise à l'échelle simple (Simple scaling) | Un ajustement par alarme, avec période de stabilisation | Hérité, privilégiez les autres |
| Mise à l'échelle planifiée (Scheduled scaling) | Modifie la capacité à des heures fixées | Pics prévisibles comme un lundi matin |
| Mise à l'échelle prédictive (Predictive scaling) | Utilise le machine learning sur l'historique pour ajuster la capacité avant la demande | Cycles quotidiens ou hebdomadaires réguliers |

Paramètres utiles : **contrôles d'intégrité** (état EC2 par défaut, contrôles d'intégrité ELB lorsque le groupe se trouve derrière un équilibreur de charge), délai de **préchauffage (warm-up)** afin qu'une nouvelle instance ne compte pas dans les métriques avant d'être prête, périodes de **refroidissement (cooldown)**, **actualisation d'instances** pour un remplacement progressif après un changement d'AMI, **hooks de cycle de vie** pour exécuter des actions au lancement ou à l'arrêt, et **warm pools** d'instances pré-initialisées pour une montée en charge plus rapide. Les bonnes métriques de mise à l'échelle sont l'utilisation du CPU, le nombre de requêtes par cible (`ALBRequestCountPerTarget`) et, pour les workers de file d'attente, la charge en attente par instance basée sur la profondeur de file SQS.

D'autres services évoluent avec **Application Auto Scaling** : services ECS, capacité DynamoDB, réplicas Aurora, concurrence provisionnée Lambda et bien d'autres.

### Elastic Load Balancing

Elastic Load Balancing répartit le trafic entre des cibles dans plusieurs zones de disponibilité et vérifie leur intégrité. Il en existe quatre types.

| Type | Couche | Atouts | Usage typique |
|---|---|---|---|
| Application Load Balancer (ALB) | 7 (HTTP, HTTPS, gRPC) | Routage par chemin et hôte, règles d'en-tête et de requête, redirections, authentification avec Cognito ou OIDC, WebSockets, cibles Lambda, WAF | Applications web, microservices, conteneurs |
| Network Load Balancer (NLB) | 4 (TCP, UDP, TLS) | Très haut débit et faible latence, une IP statique ou Elastic IP par AZ, préserve l'IP client, PrivateLink | Jeux, IoT, protocoles non HTTP, IP fixes |
| Gateway Load Balancer (GWLB) | 3 (paquets IP, GENEVE) | Insertion transparente d'appliances virtuelles tierces comme des pare-feu et systèmes d'inspection | Appliances de sécurité |
| Classic Load Balancer | 4 et 7 | Hérité | Charges existantes uniquement |

Fonctionnalités communes à la famille : **équilibrage inter-zones** (activé par défaut pour ALB, facultatif pour NLB, avec possibles frais de transfert de données), **drainage des connexions** (délai de désenregistrement) pour terminer les requêtes en cours, **sessions persistantes (sticky sessions)** par cookies (à n'utiliser que lorsque l'état ne peut pas être externalisé), terminaison TLS avec certificats ACM et **contrôles d'intégrité** au niveau du groupe cible.

### Principes qui assurent le bon fonctionnement du scaling

- Gardez les serveurs d'application **sans état**. Placez les sessions dans ElastiCache ou DynamoDB, et les fichiers dans S3 ou EFS.
- Mettez à l'échelle selon une métrique qui reflète le véritable goulot d'étranglement.
- Répartissez sur au moins deux zones de disponibilité. Configurez l'ASG pour utiliser des sous-réseaux dans chacune.
- Testez la réduction d'échelle avec autant de soin que l'extension. L'arrêt doit être progressif.
- Tenez compte des limites en aval : les bases de données et les API tierces doivent aussi être protégées contre un parc en croissance.

## Comment cela fonctionne en pratique

Pour l'application de billetterie :

1. Créez un modèle de lancement à partir d'une AMI de référence contenant l'application installée et un script de données utilisateur qui la démarre.
2. Créez un ALB sur trois sous-réseaux publics avec un écouteur HTTPS, un certificat ACM et un groupe cible doté d'un contrôle d'intégrité sur `/health`.
3. Créez un ASG sur trois sous-réseaux privés : min 3, souhaité 3, max 30, rattaché au groupe cible, en utilisant les contrôles d'intégrité ELB.
4. Ajoutez une politique de suivi de cible sur un CPU moyen de 50 % et une autre sur `ALBRequestCountPerTarget` à 500.
5. Ajoutez une action planifiée qui relève le minimum à 12 trente minutes avant l'heure connue d'ouverture des ventes.
6. Créez un NLB avec des adresses Elastic IP pour le service de jeu, un écouteur TCP sur le port du jeu et un groupe cible de serveurs de jeu.

```bash
aws autoscaling put-scaling-policy --auto-scaling-group-name tickets-asg \
  --policy-name cpu50 --policy-type TargetTrackingScaling \
  --target-tracking-configuration '{"PredefinedMetricSpecification":{"PredefinedMetricType":"ASGAverageCPUUtilization"},"TargetValue":50.0}'

aws autoscaling put-scheduled-update-group-action --auto-scaling-group-name tickets-asg \
  --scheduled-action-name onsale --start-time 2026-12-01T08:30:00Z --min-size 12
```

Lors d'un pic, le nombre de requêtes ALB augmente, le suivi de cible ajoute des instances, elles réussissent le contrôle d'intégrité après le préchauffage et reçoivent du trafic. Lorsque le pic retombe, la réduction retire les instances après le délai de désenregistrement.

## Pièges courants

- **Mettre à l'échelle sur la mauvaise métrique.** Le CPU n'est pas significatif pour une couche limitée par les E/S ou par une file d'attente. Utilisez le nombre de requêtes ou la charge en attente dans la file.
- **Utiliser les sessions persistantes comme stratégie d'état.** La perte d'une instance fait perdre les sessions et crée un déséquilibre de charge.
- **Utiliser un ALB lorsque des IP statiques sont requises.** Les IP d'un ALB changent. Utilisez un NLB (ou Global Accelerator devant).
- **Une seule zone de disponibilité dans l'ASG.** La panne d'une seule AZ supprime toute la capacité.
- **Réduction d'échelle trop agressive.** Des périodes de refroidissement courtes provoquent des oscillations. Utilisez le suivi de cible et un préchauffage adapté.
- **Aucun préchauffage d'instance ni délai de grâce d'intégrité.** Les nouvelles instances sont marquées défaillantes et remplacées en boucle.

## Points clés de l'examen

- Choisissez la mise à l'échelle horizontale pour les couches sans état et sachez où la mise à l'échelle verticale reste pertinente.
- Sélectionnez la bonne politique : suivi de cible, paliers, planifiée ou prédictive.
- Associez le type d'équilibreur de charge au besoin : routage couche 7, TCP avec IP statiques, insertion d'appliances.
- Combinez ASG, contrôles d'intégrité ELB et plusieurs zones de disponibilité pour la disponibilité.
- Mettez à l'échelle les workers selon la profondeur de la file et gardez les couches sans état.

## Résumé

- Faites évoluer horizontalement les couches sans état et verticalement les bases de données jusqu'à avoir besoin de réplicas ou de partitionnement.
- Les groupes Auto Scaling maintiennent la capacité entre un minimum et un maximum, sur plusieurs AZ, à partir d'un modèle de lancement.
- Le suivi de cible est la politique par défaut. Les politiques planifiée et prédictive gèrent les schémas connus.
- L'ALB route en couche 7, le NLB en couche 4 avec IP statiques, le GWLB insère des appliances.
- Utilisez les contrôles d'intégrité ELB, le préchauffage et le drainage des connexions.
- Choisissez des métriques de mise à l'échelle qui reflètent le véritable goulot d'étranglement.
