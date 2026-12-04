---
id: clf-l-4.2
exam: clf-c02
lang: fr
title: "Facturation et gestion des coûts : Budgets, Cost Explorer, Pricing Calculator, Organizations et tags"
summary: "Estimer avant de construire, alerter avant de dépasser, analyser après coup, et répartir une seule facture entre de nombreux comptes et projets avec AWS Organizations et les tags d'allocation des coûts."
---

## Scénario

Le service informatique d'une université héberge des projets pour 30 groupes de recherche sur AWS. Chaque groupe a son propre compte et ses propres fonds de subvention. Le mois dernier, un groupe a laissé un cluster GPU en marche pendant un week-end férié et a dépensé tout son budget trimestriel en quatre jours. Personne ne s'en est rendu compte avant l'arrivée de la facture. Le responsable informatique reçoit un ticket du service financier : « Donnez à chaque groupe une estimation avant le début d'un projet, une alerte avant que l'argent ne soit épuisé, un rapport mensuel de qui a dépensé quoi, et une seule facture que nous pouvons répartir équitablement. »

## Ce qu'il faut savoir

### Avant, pendant et après

Les outils de coûts s'inscrivent dans une chronologie simple. Il faut savoir lequel intervient à quel moment.

| Quand | Question | Outil |
|---|---|---|
| **Avant** la construction | Combien cela coûtera-t-il ? | **AWS Pricing Calculator** |
| **Pendant** le mois | Sommes-nous sur le point de dépasser ? | **AWS Budgets** |
| **Après** coup | Où est passé l'argent, et quelle est la tendance ? | **AWS Cost Explorer** |
| **Détail** pour l'analyse | Chaque ligne de facturation, pour nos propres rapports | **AWS Cost and Usage Report** et exports de données |
| **Structure** | Comment regrouper les comptes et répartir la facture ? | **AWS Organizations**, tags d'allocation des coûts, catégories de coûts |

### AWS Pricing Calculator

**AWS Pricing Calculator** établit une **estimation** pour une architecture planifiée. Vous ajoutez des services, choisissez les Régions et saisissez l'usage, puis il affiche le coût mensuel et annuel. Vous pouvez regrouper les éléments, enregistrer l'estimation et partager un lien. Il utilise les prix publics, donc il fonctionne avant qu'une ressource n'existe. Chaque proposition de recherche reçoit une estimation jointe.

### AWS Budgets

**AWS Budgets** vous permet de définir un montant de coût ou d'usage et de recevoir des **alertes** par e-mail ou via Amazon SNS lorsque les dépenses réelles ou **prévues** franchissent un seuil, par exemple 80 % du montant mensuel. Les types de budgets incluent les budgets de coûts, d'usage, de Savings Plans et d'instances réservées. Les **actions de budget** peuvent réagir automatiquement, par exemple en appliquant une politique IAM restrictive ou en arrêtant certaines instances EC2. Une alerte de prévision aurait repéré le cluster GPU dès le premier jour.

### AWS Cost Explorer

**Cost Explorer** affiche les coûts et l'usage passés sous forme de graphiques et de tableaux, avec des filtres et un regroupement par service, compte, Région, tag et autres. Il prévoit les dépenses futures et propose des recommandations de dimensionnement et de Savings Plans. Utilisez-le pour répondre à « pourquoi la facture a-t-elle augmenté ? » et « quel compte ou quel tag a le plus dépensé ? ».

### Données de facturation détaillées

Le **AWS Cost and Usage Report (CUR)** livre les données de coûts et d'usage les plus détaillées, ligne par ligne, dans un bucket S3. Les équipes l'interrogent avec Amazon Athena ou le chargent dans un outil de BI comme Amazon Quick pour leurs propres rapports.

### AWS Organizations et facturation consolidée

**AWS Organizations** regroupe des comptes sous un seul **compte de gestion**.

- La **facturation consolidée** fournit une seule facture et un seul moyen de paiement pour tous les comptes membres. L'usage est combiné pour les paliers de tarification au volume, et les remises des instances réservées et des Savings Plans peuvent être partagées.
- Les **unités organisationnelles (UO)** regroupent les comptes, par exemple « Recherche » et « Enseignement ».
- Les **politiques de contrôle de service (SCP)** définissent les permissions maximales des comptes d'une UO, par exemple « aucun type d'instance GPU dans l'UO Enseignement ».

### Tags d'allocation des coûts

Un **tag** est un libellé composé d'une clé et d'une valeur, comme `project=genomics-lab`. Pour utiliser les tags dans la facturation, vous les **activez** comme **tags d'allocation des coûts** dans la console Billing and Cost Management. Les tags activés apparaissent dans Cost Explorer et dans le Cost and Usage Report. Il en existe deux sortes :

- Les tags **générés par AWS**, comme `aws:createdBy`.
- Les tags **définis par l'utilisateur**, que vous créez et appliquez.

Les tags ne s'appliquent pas aux coûts passés, donc activez-les tôt. Les **catégories de coûts** regroupent les coûts selon des règles, par exemple tous les comptes et tags qui appartiennent à une même faculté.

## Comment cela fonctionne en pratique

Le responsable informatique met en place les contrôles de coûts.

```text
Structure
  Compte de gestion : uni-billing (sans charges de travail)
  OU Research : 30 comptes de groupe
  OU Teaching : comptes de cours
  SCP sur Teaching : refuser les familles d'instances GPU
Tags (activés comme tags d'allocation des coûts)
  project, grant-id, owner
Par groupe
  Estimation du Pricing Calculator jointe à la proposition
  Budget mensuel de coûts = montant de la subvention / 12
    alerte 1 : réel > 50 pour cent -> responsable du groupe
    alerte 2 : prévision > 100 pour cent -> responsable du groupe et informatique
    action : au réel de 100 pour cent, appliquer la politique de refus de nouvelles instances
Mensuel
  Rapport Cost Explorer regroupé par compte et grant-id
  CUR vers S3, requête Athena pour la répartition financière
```

### Créer un budget depuis la CLI

```text
aws budgets create-budget --account-id 111122223333 --budget file://budget.json --notifications-with-subscribers file://alerts.json
```

Le fichier de budget définit le montant, l'unité de temps (mensuelle) et les filtres de coûts. Le fichier d'alertes liste les seuils, indique si chacun porte sur le réel ou sur le prévisionnel, et précise les abonnés par e-mail ou SNS. Dans la console, **Budgets** puis **Create budget** propose des modèles, dont un **budget de dépense nulle** qui alerte dès qu'un montant apparaît.

### Rejouer l'incident GPU

Avec la nouvelle configuration, le cluster GPU démarre le vendredi soir. Le samedi matin, la prévision dépasse 100 % du budget mensuel, donc le responsable du groupe et l'informatique reçoivent un e-mail. Si personne n'agit, l'action de budget applique la politique de refus quand la dépense réelle atteint le budget, et aucune nouvelle instance ne peut démarrer. Le week-end coûte une fraction de ce qu'il coûtait auparavant.

### Répartir la facture

La direction financière reçoit une seule facture consolidée. Le rapport Cost Explorer regroupé par `grant-id` montre la part de chaque subvention, et la requête CUR fournit les lignes détaillées que demandent les auditeurs. Les ressources sans tag apparaissent sous « No tag », et le responsable informatique les suit chaque mois.

## Pièges courants

- **Utiliser Cost Explorer pour empêcher les dépassements.** Il analyse les dépenses passées ; Budgets alerte et agit avant que l'argent ne soit épuisé.
- **Attendre du Pricing Calculator qu'il affiche les coûts réels.** Il estime les coûts prévus ; les coûts réels se trouvent dans Cost Explorer et sur la facture.
- **Taguer les ressources sans jamais activer les tags.** Seuls les tags d'allocation des coûts activés apparaissent dans les outils de facturation.
- **Exécuter des charges de travail dans le compte de gestion.** Réservez-le à la facturation et à la gouvernance.
- **Croire que la facturation consolidée fusionne les comptes.** Les comptes restent séparés ; seuls la facturation et les remises sont combinées.

## Points clés de l'examen

- Choisir Pricing Calculator, Budgets, Cost Explorer ou le Cost and Usage Report pour un besoin décrit.
- Expliquer la facturation consolidée, les remises au volume et les économies partagées dans AWS Organizations.
- Savoir que les tags d'allocation des coûts doivent être activés pour apparaître dans les outils de facturation.
- Reconnaître les alertes de budget sur les dépenses réelles et prévues, ainsi que les actions de budget.
- Identifier les SCP comme moyen de limiter ce que les comptes d'une organisation peuvent faire.

## Résumé

- Pricing Calculator estime avant de construire ; Budgets alerte pendant le mois ; Cost Explorer analyse après coup.
- Le Cost and Usage Report donne les données les plus détaillées, ligne par ligne.
- AWS Organizations offre une seule facture, un tarif au volume combiné et des remises partagées entre les comptes.
- Les tags d'allocation des coûts, une fois activés, répartissent les coûts par projet, équipe ou subvention.
- Les SCP et les actions de budget ajoutent des garde-fous qui arrêtent les dépassements avant la facture.
