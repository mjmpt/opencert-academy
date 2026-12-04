---
id: saa-l-2.1c
exam: saa-c03
lang: fr
title: "Conteneurs sur AWS : ECS, EKS, Fargate, ECR et conteneurisation d'applications"
summary: "Déterminez quand utiliser des conteneurs, orchestrez-les avec ECS ou EKS et planifiez la migration d'une application existante vers des conteneurs."
---

## Scénario

Une banque exécute une application Java sur une paire de grandes instances EC2. Les mises en production prennent un week-end entier, les instances sont inactives 70 % du temps et une mise à jour de dépendance a déjà provoqué une panne en production parce que les serveurs de test et de production différaient. L'équipe d'architecture souhaite empaqueter l'application sous forme de conteneurs, exécuter plusieurs services côte à côte, faire évoluer chaque service séparément et éviter de gérer un parc de serveurs. Certains développeurs maîtrisent déjà Kubernetes.

## Ce qu'il faut savoir

### Pourquoi utiliser des conteneurs

Un conteneur empaquette une application avec ses bibliothèques et s'exécute comme un processus isolé sur un noyau de système d'exploitation partagé. Les conteneurs démarrent en quelques secondes, consomment moins de ressources que les machines virtuelles, fonctionnent à l'identique partout et permettent de regrouper de nombreux services sur un même hôte. Ils conviennent naturellement aux microservices : de petits services déployables indépendamment, chacun avec son propre cycle de mise à l'échelle et de livraison. Une image de conteneur est immuable. Le déploiement consiste à remplacer les conteneurs en cours d'exécution par une nouvelle image, ce qui favorise une **infrastructure immuable**.

### Amazon ECR

Amazon Elastic Container Registry stocke, analyse et gère les images de conteneur. Il prend en charge les dépôts privés et publics, l'analyse d'images (avec Inspector), les politiques de cycle de vie pour faire expirer les anciennes images, les tags immuables et la réplication entre Régions et entre comptes. ECS, EKS, Fargate et les images de conteneur Lambda y puisent leurs images.

### Amazon ECS

Amazon Elastic Container Service est l'orchestrateur natif d'AWS. Concepts clés :

- **Définition de tâche (Task definition)** : le modèle (images, CPU, mémoire, ports, environnement, rôles IAM, journalisation).
- **Tâche (Task)** : une instance en cours d'exécution d'une définition de tâche. Un **service** maintient un nombre souhaité de tâches actives, remplace celles qui échouent et s'intègre aux équilibreurs de charge et à Application Auto Scaling.
- **Cluster** : regroupement logique de tâches et de services.
- **Types de lancement et capacité** : **Fargate** (sans serveur, aucune instance à gérer), **EC2** (vous gérez les instances de conteneur, ce qui donne le contrôle sur les types d'instances, les GPU et la tarification Spot ou Reserved) et ECS Anywhere pour les serveurs sur site.
- Le **rôle de tâche (task role)** accorde des autorisations AWS aux conteneurs. Le **rôle d'exécution de tâche (task execution role)** permet à ECS d'extraire des images et d'écrire des journaux.
- Le mode réseau `awsvpc` attribue à chaque tâche sa propre interface réseau et son propre groupe de sécurité.

### Amazon EKS

Amazon Elastic Kubernetes Service exécute un plan de contrôle Kubernetes géré. Vous exécutez des charges de travail sous forme de pods sur des groupes de nœuds gérés (EC2), sur Fargate ou sur EKS Auto Mode, qui gère les nœuds à votre place. Choisissez EKS lorsque vous avez besoin des API Kubernetes, de manifestes et charts Helm existants, de portabilité avec d'autres clouds ou des clusters sur site, ou de l'écosystème Kubernetes. EKS Distro et EKS Anywhere exécutent la même distribution hors d'AWS. Les rôles IAM pour comptes de service ou EKS Pod Identity donnent aux pods des autorisations AWS individuelles.

### ECS contre EKS et Fargate contre EC2

| Question | Choix |
|---|---|
| Chemin le plus simple, uniquement AWS, petite équipe | ECS |
| Compétences Kubernetes, portabilité multicloud ou hybride | EKS |
| Aucune gestion de serveur, charge variable | Fargate (avec ECS ou EKS) |
| Utilisation élevée constante, GPU, tarification Spot, types d'instances précis | Capacité EC2 |
| Petite application web à conteneur unique avec configuration minimale | AWS App Runner |

### Migrer des applications vers des conteneurs

Parcours de migration pratique :

1. **Évaluer** l'application. Est-elle sans état ? Où stocke-t-elle les données de session, les fichiers et la configuration ? Les éléments avec état doivent sortir du conteneur : sessions vers ElastiCache ou DynamoDB, fichiers vers S3 ou EFS, configuration vers Parameter Store ou Secrets Manager.
2. **Conteneuriser** : rédigez un Dockerfile, construisez l'image et poussez-la vers ECR. AWS App2Container peut analyser des applications Java et .NET sur des serveurs et générer des images de conteneur et des artefacts de déploiement.
3. **Déployer** sur ECS ou EKS derrière un Application Load Balancer, avec des déploiements progressifs ou bleu/vert (CodeDeploy prend en charge le bleu/vert sur ECS).
4. **Mettre à l'échelle** avec l'auto scaling de service sur le CPU, la mémoire ou le nombre de requêtes par cible.
5. **Observer** avec CloudWatch Container Insights et X-Ray.

Les charges de travail avec état restent possibles : des volumes EFS se rattachent à ECS et EKS (y compris Fargate) pour les fichiers partagés, et des volumes EBS peuvent se rattacher aux tâches ECS et aux pods EKS. Les bases de données restent généralement sur des services gérés comme RDS.

### Principes de conception des microservices

Chaque service possède ses données et expose une API ou des événements. Les services sont **sans état** dans la mesure du possible afin que n'importe quelle copie puisse traiter n'importe quelle requête et que le remplacement soit peu coûteux. Ils communiquent via des équilibreurs de charge, des files d'attente ou des événements (leçons précédentes). Ils sont déployés et mis à l'échelle indépendamment. Utilisez un maillage de services ou AWS Cloud Map pour la découverte de services si nécessaire, et ECS Service Connect pour une découverte simple au sein d'ECS.

## Comment cela fonctionne en pratique

Conteneuriser l'application de la banque :

1. Rédigez un Dockerfile qui compile le JAR dans une image d'exécution allégée. Construisez et poussez :

```bash
aws ecr create-repository --repository-name bank/payments
aws ecr get-login-password | docker login --username AWS --password-stdin 111122223333.dkr.ecr.eu-west-1.amazonaws.com
docker build -t bank/payments .
docker tag bank/payments:latest 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
```

2. Enregistrez une définition de tâche avec 1 vCPU et 2 GB de mémoire, un rôle de tâche autorisant la lecture d'un secret et un pilote de journalisation vers CloudWatch Logs.
3. Créez un service ECS sur Fargate avec trois tâches réparties dans des sous-réseaux privés sur trois zones de disponibilité, derrière un groupe cible ALB avec contrôles d'intégrité.
4. Attachez une mise à l'échelle par suivi de cible sur le nombre de requêtes ALB par cible.
5. Déplacez le stockage des sessions vers ElastiCache et les fichiers téléversés vers S3 afin que les tâches restent sans état.
6. Utilisez le déploiement bleu/vert de CodeDeploy pour qu'une mauvaise version revienne automatiquement en arrière.

L'équipe qui souhaite utiliser Kubernetes peut suivre les mêmes étapes sur EKS avec des profils Fargate, et le manifeste Deployment remplace la définition de tâche.

## Pièges courants

- **Stocker l'état à l'intérieur du conteneur.** Il disparaît lorsque la tâche est remplacée.
- **Un énorme conteneur contenant plusieurs processus.** Séparez par responsabilité afin que chaque partie évolue et tombe en panne séparément.
- **Choisir EKS sans compétences Kubernetes.** ECS est plus simple lorsque la portabilité n'est pas requise.
- **Confondre les rôles.** Le rôle de tâche est destiné à l'application. Le rôle d'exécution est destiné à ECS lui-même.
- **Placer des tâches dans des sous-réseaux publics avec des IP publiques.** Utilisez des sous-réseaux privés et un ALB.
- **Exécuter des conteneurs en tant que root avec un tag `latest` mutable.** Figez les versions et utilisez des tags immuables.

## Points clés de l'examen

- Déterminez si une charge de travail doit utiliser des conteneurs, et arbitrez entre ECS et EKS.
- Choisissez Fargate pour éviter la gestion de serveurs et EC2 pour le contrôle ou le coût sur les charges stables.
- Expliquez comment migrer une application : externaliser l'état, construire vers ECR, déployer derrière un équilibreur de charge.
- Appliquez les rôles de tâche et le réseau privé pour la sécurité.
- Reliez les conteneurs avec des files d'attente, des événements et des équilibreurs de charge pour un couplage faible.

## Résumé

- Les conteneurs empaquettent les applications pour un déploiement cohérent, rapide et dense, et conviennent aux microservices.
- ECR stocke les images. ECS est l'orchestrateur natif d'AWS. EKS exécute Kubernetes géré.
- Fargate supprime la gestion des nœuds. La capacité EC2 offre contrôle et options tarifaires.
- La migration implique d'externaliser l'état et la configuration avant de conteneuriser.
- Les rôles de tâche et les sous-réseaux privés sécurisent les conteneurs.
- Les images immuables facilitent les déploiements sûrs et les retours arrière.
