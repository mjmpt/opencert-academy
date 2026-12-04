---
id: saa-l-2.2d
exam: saa-c03
lang: fr
title: "Infrastructure immuable, automatisation, quotas et surveillance pour la fiabilité"
summary: "Maintenez la cohérence de l'infrastructure grâce au code et à l'automatisation, gérez les quotas de service, et utilisez la surveillance et le traçage pour détecter les pannes tôt, y compris pour les applications héritées."
---

## Scénario

Le parc de production d'une entreprise de logiciels a dérivé : trois serveurs exécutent des versions de bibliothèques légèrement différentes parce que des ingénieurs les ont corrigés manuellement. Un déploiement raté la semaine dernière a mis l'application hors service, la restauration a pris deux heures et l'alarme de surveillance ne s'est déclenchée qu'après les appels des clients. Lors d'un exercice, la Région de secours n'a pas pu lancer ses instances car le quota du compte pour cette famille d'instances n'était que de 5. On vous demande de rendre la plateforme reproductible, observable et prête à monter en charge en cas d'urgence.

## Ce qu'il faut savoir

### Infrastructure immuable

Dans une infrastructure **mutable**, vous modifiez les serveurs sur place : correction, édition, redémarrage. Avec le temps, ils dérivent et deviennent des « flocons de neige » uniques. Dans une infrastructure **immuable**, vous ne modifiez jamais un serveur en cours d'exécution. Vous construisez une nouvelle image, lancez de nouvelles instances à partir de celle-ci et supprimez les anciennes. Avantages : environnements identiques, restauration facile (conservez l'image précédente), aucune dérive de configuration et artefacts testés. Sur AWS, cela signifie des AMI de référence construites avec EC2 Image Builder, des images de conteneurs dans ECR et des modèles de lancement référencés par des groupes Auto Scaling. Une nouvelle version est déployée avec une **actualisation d'instances** ASG, un déploiement bleu/vert (CodeDeploy, Elastic Beanstalk, ECS) ou un DNS pondéré et des mises en production canari. Revenir en arrière consiste à revenir à l'image antérieure.

### Infrastructure en tant que code et automatisation

**AWS CloudFormation** crée, met à jour et supprime des **piles** (stacks) à partir de modèles en JSON ou YAML. Il gère les dépendances, prend en charge les jeux de modifications pour prévisualiser les mises à jour, la restauration en cas d'échec et la **détection de dérive** pour repérer les changements manuels. **StackSets** déploie des piles dans plusieurs comptes et Régions. L'AWS CDK génère des modèles à partir de langages de programmation. Autres outils d'automatisation : AWS Systems Manager (runbooks Automation, Patch Manager, State Manager, Session Manager), la correction automatique AWS Config et l'auto-réparation Auto Scaling. L'automatisation de la construction et de la récupération de l'infrastructure garantit l'intégrité : les environnements des Régions principale et de reprise après sinistre proviennent du même modèle et sont donc identiques.

### Quotas de service et limitation de débit

Chaque service AWS possède des **quotas** (anciennement limites) par compte et par Région, certains ajustables et d'autres fixes. Exemples : quotas de vCPU EC2 par groupe de familles d'instances, VPC par Région, adresses IP Elastic, simultanéité Lambda. **Service Quotas** vous permet de consulter et de demander des augmentations et de définir des alarmes CloudWatch sur l'utilisation. Les services **limitent également le débit** (throttling) des appels d'API et des requêtes, en répondant par des erreurs telles que HTTP 429 ou `ThrottlingException`. Les architectures fiables demandent les quotas à l'avance, en particulier dans une Région de secours où vous prévoyez de monter en charge uniquement lors d'un sinistre, utilisent des nouvelles tentatives avec intervalle exponentiel et gigue (jitter), et recourent à des files d'attente ou à la mise en cache pour lisser les pics. Les SDK AWS réessaient automatiquement avec un intervalle exponentiel.

### Surveillance et visibilité des charges de travail

La fiabilité nécessite des mesures et des alertes.

- **Amazon CloudWatch** collecte les métriques, les journaux et les événements et déclenche des **alarmes**. Utilisez des alarmes composites pour réduire le bruit, des tableaux de bord pour la vue opérationnelle, Logs Insights pour les requêtes et des filtres de métriques pour transformer des motifs de journaux en métriques. Les **canaris** Synthetics exécutent des vérifications scriptées sur les points de terminaison, tandis que RUM et Application Signals ajoutent une visibilité côté utilisateur réel et niveau service.
- **AWS X-Ray** trace les requêtes à travers les services, en affichant une carte des services, la latence par segment et les erreurs. Il identifie quel appel en aval est lent. Le traçage basé sur OpenTelemetry est également pris en charge.
- **AWS CloudTrail** enregistre l'activité des API. **AWS Config** suit la configuration.
- **AWS Health** et le tableau de bord Health affichent les événements affectant vos ressources, tels que la maintenance planifiée. Trusted Advisor fournit des vérifications, notamment sur les quotas de service et la tolérance aux pannes.
- **Métriques basées sur les objectifs métier** : choisissez des indicateurs qui correspondent à ce qui compte pour l'entreprise, tels que le taux de réussite des commandes, la latence p99, l'âge des files d'attente ou la consommation du budget d'erreur, et pas uniquement le CPU.

### Améliorer la fiabilité des applications héritées

Lorsque vous ne pouvez pas modifier l'application, entourez-la de services AWS :

| Problème | Option |
|---|---|
| Un serveur unique ne peut pas être mis à l'échelle | Groupe Auto Scaling de taille 1 avec un modèle de lancement pour l'auto-réparation, plus des instantanés EBS |
| Nécessite une IP fixe | Network Load Balancer avec des adresses IP Elastic, ou une IP Elastic réassociée lors du basculement |
| Nécessite des fichiers partagés | EFS ou FSx |
| Échecs de connexion à la base de données lors du basculement | RDS Proxy |
| Aucune haute disponibilité intégrée | Elastic Disaster Recovery, récupération automatique EC2, ou Windows Server Failover Clustering sur FSx ou EC2 entre AZ |
| Dépendance codée en dur sur site | VPN ou Direct Connect, Storage Gateway, Route 53 Resolver |

La **récupération automatique** EC2 redémarre une instance défaillante sur un autre matériel avec le même identifiant d'instance, les mêmes adresses IP et les mêmes volumes EBS attachés. Elle est configurée avec une action d'alarme CloudWatch sur la vérification d'état du système.

## Comment cela fonctionne en pratique

Rendez la plateforme reproductible et observable :

1. Définissez le VPC, l'ASG, l'ALB et les alarmes dans un modèle CloudFormation stocké dans Git. Examinez les changements via des jeux de modifications dans le pipeline.
2. Construisez une AMI de référence chaque semaine avec EC2 Image Builder. Mettez à jour la version du modèle de lancement, puis lancez une actualisation d'instances ASG avec un pourcentage minimal sain de 90.
3. Utilisez le déploiement bleu/vert CodeDeploy pour l'application. Si le nouvel environnement échoue à ses vérifications d'état, le trafic ne bascule jamais.
4. Activez la détection de dérive et une règle Config qui signale les instances lancées en dehors de l'ASG.
5. Dans la Région de secours, demandez des augmentations de quotas pour la famille de vCPU dont vous aurez besoin, et ajoutez une alarme Service Quotas à 80 % d'utilisation.
6. Ajoutez des alarmes CloudWatch sur les métriques métier (taux de réussite du paiement) et les erreurs 5xx de l'ALB, ainsi que le traçage X-Ray sur la couche API.

```bash
aws autoscaling start-instance-refresh --auto-scaling-group-name web-asg \
  --preferences '{"MinHealthyPercentage":90,"InstanceWarmup":120}'

aws service-quotas request-service-quota-increase --service-code ec2 \
  --quota-code L-1216C47A --desired-value 256
```

La dernière commande augmente le quota d'instances Standard à la demande en cours d'exécution (vérifiez le code dans la console ou avec `list-service-quotas`).

## Pièges courants

- **Corriger les serveurs manuellement.** Ils dérivent. Préparez une image et remplacez les serveurs.
- **Oublier les quotas dans la Région de reprise après sinistre.** Une reprise qui ne peut pas lancer d'instances n'est pas une reprise.
- **Placer des alarmes uniquement sur l'infrastructure.** Les clients ressentent les erreurs et la latence. Déclenchez des alarmes sur ces indicateurs également.
- **Réessayer sans intervalle exponentiel.** Cela amplifie une panne. Utilisez un intervalle exponentiel et une gigue.
- **Déployer des modèles sans jeux de modifications.** Une mise à jour peut remplacer une base de données. Prévisualisez les changements.
- **Absence de traçage dans les microservices.** Sans lui, trouver la dépendance lente prend des heures.

## Points clés de l'examen

- Privilégier les déploiements immuables (nouvelle AMI ou image, bleu/vert) aux modifications sur place.
- Utiliser CloudFormation, Systems Manager et Config pour maintenir la cohérence de l'infrastructure.
- Planifier les quotas et la gestion de la limitation de débit pour les environnements de secours.
- Choisir CloudWatch, X-Ray, CloudTrail et Health pour la visibilité, et définir les métriques selon les besoins métier.
- Améliorer les applications héritées avec Auto Scaling de taille 1, la récupération automatique, EFS, NLB et RDS Proxy.

## Résumé

- L'infrastructure immuable remplace les serveurs au lieu de les modifier, offrant reproductibilité et restauration rapide.
- CloudFormation et Systems Manager automatisent la création, l'application de correctifs et la détection de dérive.
- Les quotas et la limitation de débit doivent être planifiés, en particulier pour les Régions de reprise.
- Les alarmes CloudWatch, les traces X-Ray et AWS Health fournissent une alerte précoce.
- Définissez les métriques de fiabilité à partir des objectifs métier.
- Les applications héritées gagnent en fiabilité grâce aux services d'enveloppe sans modification du code.
