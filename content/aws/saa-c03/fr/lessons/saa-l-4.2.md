---
id: saa-l-4.2
exam: saa-c03
lang: fr
title: "Calcul optimisé pour les coûts : options d'achat, Spot, Savings Plans et juste dimensionnement"
summary: "Comment réduire les coûts de calcul EC2 et de conteneurs en choisissant entre On-Demand, Savings Plans, Reserved Instances et Spot, en dimensionnant avec Compute Optimizer, en utilisant Graviton et le sans serveur, et en planifiant les ressources hors production."
---

## Scénario

Un détaillant en ligne exploite 120 instances EC2, toutes en On-Demand. Les serveurs web de production tournent en continu à environ 15 % de CPU sur de grands types d'instances. Le traitement d'images nocturne s'exécute sur une flotte qui reste inactive 20 heures par jour. Les environnements de développement et de test tournent tout le week-end. Le directeur financier demande à l'équipe d'architecture de réduire les dépenses de calcul d'un tiers ce trimestre sans nuire aux performances du site client.

## Ce qu'il faut savoir

### Options d'achat

| Option | Engagement | Remise | Idéal pour |
|---|---|---|---|
| On-Demand | Aucun | Aucune | Charges à court terme, imprévisibles ou nouvelles |
| Savings Plans (Compute) | 1 ou 3 ans sur une dépense en $/heure | Importante | Usage régulier sur EC2, Fargate et Lambda, toute famille ou région |
| Savings Plans (EC2 Instance) | 1 ou 3 ans, une famille d'instances dans une région | Plus élevée | Usage stable d'une famille précise |
| Reserved Instances (Standard, Convertible) | 1 ou 3 ans pour des attributs précis | Importante | EC2 régulier et certains services gérés tels que RDS |
| Spot Instances | Aucun | Jusqu'à de fortes remises | Travaux tolérants aux pannes, flexibles et interruptibles |
| Dedicated Hosts / Instances | Variable | Aucune (supplément) | Besoins de licence ou de conformité |

Les **Savings Plans** s'appliquent automatiquement à l'utilisation correspondante jusqu'au montant horaire engagé. Les **Compute Savings Plans** sont les plus flexibles : ils s'appliquent entre familles d'instances, tailles, systèmes d'exploitation, régions ainsi qu'à Fargate et Lambda. Les **Reserved Instances** sont liées à des attributs d'instance ; les **Convertible** RI peuvent être échangées. Les **Capacity Reservations** garantissent la capacité dans une AZ mais n'offrent aucune remise à elles seules ; combinez-les avec des Savings Plans ou des RI.

### Spot Instances

Spot exploite la capacité EC2 inutilisée avec une forte remise. AWS peut la récupérer moyennant un **préavis d'interruption de deux minutes**. Spot convient aux traitements par lots, compilations CI, rendus, big data et conteneurs sans état. Concevez pour l'interruption : enregistrez des points de reprise, utilisez des **groupes Auto Scaling à instances mixtes** (base On-Demand plus Spot), répartissez sur plusieurs types d'instances et plusieurs AZ, et utilisez la stratégie d'allocation capacity-optimized pour réduire les interruptions.

### Juste dimensionnement

**AWS Compute Optimizer** analyse les métriques CloudWatch et recommande de meilleurs types et tailles d'instances pour EC2, les groupes Auto Scaling, EBS, Lambda et ECS sur Fargate. Dimensionnez correctement avant d'acheter des engagements, sinon vous vous engagez sur du gaspillage. Installez l'agent CloudWatch pour collecter les métriques de mémoire et améliorer les recommandations.

### Choix d'architecture qui réduisent les coûts

- Les instances **Graviton** (basées sur Arm) offrent souvent un meilleur rapport prix-performance pour les charges compatibles.
- **Auto Scaling** adapte la capacité à la demande au lieu de dimensionner pour le pic toute la journée.
- Les services **sans serveur** tels que Lambda et Fargate facturent l'utilisation réelle ; utiles pour les charges irrégulières ou à faible volume.
- Les **conteneurs** regroupent davantage de charges de travail par instance.
- **Planification** : arrêtez les instances de développement et de test en dehors des heures ouvrées avec Instance Scheduler ou des règles EventBridge.

### Visibilité

Utilisez **Cost Explorer** pour visualiser l'utilisation par service, compte et balise, les **recommandations Savings Plans** pour la taille d'engagement, **AWS Budgets** pour les alertes et les **balises d'allocation des coûts** afin que chaque équipe voie ses propres dépenses.

## Comment cela fonctionne en pratique

Le plan du détaillant :

```text
1. Visibilité : activer les balises d'allocation des coûts (team, env) ; Cost Explorer par balise
2. Juste dimensionnement : Compute Optimizer -> niveau web m5.2xlarge à 15 % CPU -> m7g.large (Graviton)
   après tests de charge ; Auto Scaling min 4, max 16, suivi de cible à 50 % CPU
3. Engagement : après dimensionnement, achat d'un Compute Savings Plan 1 an pour la base stable
   (environ 70 % de la dépense On-Demand post-dimensionnement)
4. Spot : flotte de traitement d'images en groupe Auto Scaling à politique d'instances mixtes,
   OnDemandBaseCapacity 0, Spot sur 6 types d'instances, capacity-optimized ; points de reprise vers S3
5. Planification : arrêt des instances dev/test à 19 h 00 et démarrage à 07 h 00 en semaine ; éteintes le week-end
6. Suivi : revue mensuelle des économies dans Cost Explorer ; alerte Budgets à 80 % de l'objectif
```

Un fragment de politique d'instances mixtes pour la flotte de traitement par lots :

```text
"MixedInstancesPolicy": {
  "InstancesDistribution": {
    "OnDemandBaseCapacity": 0,
    "OnDemandPercentageAboveBaseCapacity": 0,
    "SpotAllocationStrategy": "capacity-optimized"
  },
  "LaunchTemplate": {
    "Overrides": [ {"InstanceType":"c6i.xlarge"}, {"InstanceType":"c6a.xlarge"},
                   {"InstanceType":"c7g.xlarge"}, {"InstanceType":"m6i.xlarge"} ]
  }
}
```

### Calcul approximatif des économies

Si le niveau web coûte 40 000 USD par mois en On-Demand et que le juste dimensionnement le réduit de moitié à 20 000 USD, un Savings Plan couvrant 70 % de ce montant (14 000 USD) avec une remise d'environ 30 % permet d'économiser environ 4 200 USD supplémentaires. Spot pour la flotte par lots et la planification de dev/test ajoutent d'autres économies. L'ordre compte : dimensionnez d'abord, engagez-vous ensuite, puis optimisez le reste.

### Surveiller les engagements

Les engagements ne font économiser de l'argent que s'ils sont utilisés. Surveillez les rapports d'**utilisation** et de **couverture** des Savings Plans. Une faible utilisation signifie que vous vous êtes trop engagé ; une faible couverture signifie que vous pourriez vous engager davantage. Faites le point chaque trimestre et alignez les nouveaux engagements sur les migrations prévues afin de ne pas vous engager sur des familles d'instances que vous êtes sur le point de quitter.

### Coûts des conteneurs et du sans serveur

Pour les conteneurs, **ECS et EKS sur EC2** permettent d'utiliser les Savings Plans, les fournisseurs de capacité Spot et le bin packing pour remplir les instances ; **Fargate** supprime la gestion des instances et prend en charge **Fargate Spot** pour les tâches interruptibles, et les Compute Savings Plans couvrent également Fargate. Pour Lambda, le coût dépend des requêtes, de la durée et de la taille mémoire ; davantage de mémoire peut terminer plus vite et parfois coûter moins cher, ajustez donc avec des mesures réelles. Les fonctions Lambda qui s'exécutent constamment à fort volume peuvent être moins chères en conteneurs. Choisissez le modèle selon le profil d'utilisation : une charge élevée constante favorise les instances avec engagements, une charge irrégulière ou faible favorise le sans serveur.

### Gouvernance qui pérennise les économies

Les économies s'estompent lorsque personne n'en est responsable. Remettez à chaque équipe un rapport mensuel de coûts par balise, définissez des budgets AWS par compte avec alertes aux propriétaires et utilisez les politiques de contrôle des services ou de balisage d'AWS Organizations pour imposer les balises d'allocation des coûts sur les nouvelles ressources. Une courte revue mensuelle des dix plus fortes variations de coûts repère tôt le nouveau gaspillage, comme une flotte de test de charge oubliée ou une instance surdimensionnée lancée pour une démonstration.

## Pièges courants

- **Acheter des Reserved Instances ou des Savings Plans avant de dimensionner correctement.**
- **Exécuter des charges avec état sensibles aux interruptions sur Spot** sans solution de repli.
- **Utiliser un seul type d'instance Spot**, ce qui augmente les interruptions.
- **Laisser les environnements hors production allumés 24/7.**
- **Ignorer Graviton** pour les charges compatibles.
- **Absence de balisage**, si bien qu'aucune équipe n'assume ses coûts.

## Points clés de l'examen

- Choisissez entre On-Demand, Savings Plans, Reserved Instances, Spot et les options dédiées pour une charge de travail.
- Concevez des architectures basées sur Spot qui tolèrent l'interruption.
- Dimensionnez correctement avec Compute Optimizer et utilisez Auto Scaling.
- Utilisez le sans serveur, les conteneurs, Graviton et la planification pour réduire les coûts de calcul.

## Résumé

- Dimensionnez correctement d'abord, puis engagez-vous avec des Savings Plans ou des RI pour l'usage régulier.
- Spot offre de fortes remises pour les charges interruptibles et flexibles.
- Les Compute Savings Plans offrent la plus grande flexibilité entre services et régions.
- Planifiez les ressources hors production et utilisez Auto Scaling pour les charges variables.
- Suivez l'utilisation et la couverture des engagements.
