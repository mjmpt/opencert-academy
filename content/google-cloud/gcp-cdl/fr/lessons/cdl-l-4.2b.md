---
id: cdl-l-4.2b
exam: gcp-cdl
lang: fr
title: "Développement d'applications modernes et produits hybrides ou multicloud"
summary: "Pourquoi les microservices et les services gérés accélèrent la livraison et réduisent les coûts, et quels produits Google Cloud fonctionnent dans des environnements hybrides et multicloud (GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL, Looker)."
---

## Scénario

Une banque européenne publie son application bancaire mobile quatre fois par an. Chaque version est un gros paquet, si bien qu'une petite correction attend des mois, et un seul bogue peut tout bloquer. La banque conserve aussi les données clients essentielles dans ses propres centres de données, en raison d'une règle nationale, et une activité de cartes récemment rachetée stocke ses données chez un autre fournisseur cloud. La note de stratégie du CTO dit : « Livrer chaque semaine, garder les données sensibles là où elles doivent rester, et analyser les données de tous nos environnements sans les recopier. »

## Ce qu'il faut savoir

### La valeur métier du développement d'applications modernes

Le guide de l'examen énumère les avantages du développement d'applications modernes. Chacun correspond à un résultat métier.

- **Architectures flexibles comme les microservices** : l'application est découpée en petits services (comptes, paiements, notifications) que les équipes modifient et livrent de façon indépendante. Une correction sur les notifications n'attend plus l'équipe paiements.
- **Déploiement accéléré grâce aux services gérés** : les équipes utilisent des bases de données gérées, des plateformes serverless et des pipelines CI/CD au lieu de construire et d'exploiter les leurs. Moins de mise en place, des versions plus rapides.
- **Optimisation des coûts** : payer ce que chaque service utilise, mettre chaque partie à l'échelle séparément, et éviter d'acheter une capacité pour les pics.
- **Évolutivité et résilience renforcées** : un service très sollicité se met à l'échelle sans mettre à l'échelle toute l'application ; un service en panne n'entraîne pas les autres.
- **Efficacité opérationnelle améliorée** : l'automatisation, les conteneurs standard et les plateformes gérées réduisent le travail manuel et les erreurs.

| Approche traditionnelle | Approche moderne | Effet métier |
|---|---|---|
| Une grande version par trimestre | Petites versions fréquentes par service | Mise sur le marché plus rapide |
| Serveurs et bases exploités en interne | Services gérés et serverless | Moins de travail d'exploitation |
| Mettre à l'échelle toute l'application pour le pic | Mettre chaque service à l'échelle à la demande | Coût réduit |
| Une panne arrête tout | Pannes isolées par service | Disponibilité accrue |

### Pourquoi les produits hybrides et multicloud comptent

Beaucoup d'organisations ne peuvent pas tout placer dans un seul cloud public. Des règles peuvent exiger que certaines données restent sur site. Des fusions apportent d'autres clouds. Certaines équipes préfèrent un service d'un autre fournisseur. Google Cloud propose des produits conçus pour fonctionner dans ces environnements, si bien que l'organisation peut utiliser un même ensemble d'outils et de compétences partout.

### Produits cités par l'examen

- **GKE Enterprise** : étend GKE pour que les organisations gèrent de façon cohérente leurs clusters Kubernetes sur Google Cloud, sur site et chez d'autres clouds, avec une politique, une sécurité et une gestion de flotte centralisées. La banque peut exécuter les mêmes services conteneurisés dans son centre de données et sur Google Cloud.
- **AlloyDB Omni** : une édition téléchargeable d'AlloyDB, compatible PostgreSQL, qui fonctionne partout : sur site, en périphérie, chez d'autres clouds ou sur un ordinateur portable. Il convient à un PostgreSQL évolutif et très performant qui doit tourner sur site pour des raisons réglementaires ou de souveraineté des données. La base de données clients essentielle de la banque peut l'utiliser dans son propre centre de données.
- **BigQuery Omni** : permet d'utiliser BigQuery pour analyser des données stockées dans Amazon S3 ou Azure Blob Storage, sans les déplacer d'abord vers Google Cloud. Les données de l'activité cartes restent chez leur fournisseur actuel, et les analystes les interrogent avec le même SQL BigQuery.
- **Cloud SQL** : MySQL, PostgreSQL et SQL Server gérés. Comme il exécute des moteurs standard, les applications et les données peuvent se déplacer entre environnements, et les applications des configurations hybrides peuvent s'y connecter par une connectivité privée.
- **Looker** : se connecte à de nombreuses bases SQL et à de nombreux entrepôts, sur Google Cloud comme chez d'autres clouds, et place par-dessus un seul modèle sémantique gouverné. Les utilisateurs métier voient des indicateurs cohérents, quel que soit l'emplacement des données.

| Produit | Fonctionne sur | Usage métier |
|---|---|---|
| GKE Enterprise | Google Cloud, sur site, autres clouds | Une seule façon d'exécuter et de gouverner les conteneurs partout |
| AlloyDB Omni | Partout où vous pouvez l'exécuter | Performance PostgreSQL là où les données doivent rester |
| BigQuery Omni | Stockage AWS et Azure | Analyser les données en place entre clouds |
| Cloud SQL | Moteurs standard, connectivité hybride | Bases relationnelles gérées portables |
| Looker | De nombreuses bases et clouds | Un seul ensemble d'indicateurs gouvernés pour toutes les sources |

### Les conteneurs comme unité portable

Le travail hybride et multicloud fonctionne le mieux lorsque l'unité applicative est portable. Une image de conteneur construite une seule fois tourne de la même façon sur GKE dans Google Cloud, sur des clusters GKE sur site gérés dans le cadre de GKE Enterprise, et sur Kubernetes dans d'autres environnements. Cela réduit le nombre de façons différentes dont les équipes doivent construire, tester et déployer. Combiné à des standards ouverts comme SQL et PostgreSQL, cela réduit aussi l'enfermement : la banque pourrait déplacer plus tard un service ou une base de données sans la réécrire.

## Comment cela fonctionne en pratique

L'équipe d'architecture du CTO publie une image cible.

```text
Application mobile (microservices sur GKE)
  accounts-svc       GKE dans Google Cloud   versions hebdomadaires
  payments-svc       GKE dans Google Cloud   mise à l'échelle le jour de paie
  notifications-svc  Cloud Run               descente à zéro la nuit
Données clients essentielles (doivent rester dans le pays, sur site)
  AlloyDB Omni dans le centre de données de la banque
  clusters sur site gérés dans la même flotte GKE Enterprise
Activité cartes (autre fournisseur cloud)
  les données restent dans son stockage objet
  BigQuery Omni les interroge sur place
Reporting
  modèle Looker sur BigQuery, BigQuery Omni et AlloyDB
  une seule définition de « client actif » pour toutes les unités
```

### Ce qui change pour la banque

Les versions passent de trimestrielles à hebdomadaires, car chaque service se livre seul. La charge du jour de paie ne met à l'échelle que le service de paiements. Les données sensibles ne quittent jamais le pays, pourtant la même plateforme de conteneurs et les mêmes politiques s'appliquent sur site comme dans le cloud. Les analystes cessent de recopier des fichiers entre clouds ; ils interrogent les données là où elles se trouvent.

### Surveiller la complexité

Le travail hybride et multicloud ajoute des tâches de réseau, d'identité et de compétences. La banque finance une équipe plateforme chargée de la flotte GKE Enterprise et des politiques communes, afin que les équipes produit puissent se concentrer sur les fonctionnalités.

## Pièges courants

- **Découper en microservices sans automatisation.** De nombreux services ont besoin de CI/CD, de supervision et d'une propriété claire, sans quoi ils vous ralentissent.
- **Recopier les données entre clouds par habitude.** BigQuery Omni les analyse là où elles vivent.
- **Croire que les données réglementées ne peuvent pas utiliser de bases modernes.** AlloyDB Omni fonctionne sur site.
- **Considérer l'hybride comme un chaos provisoire.** Avec des outils cohérents comme GKE Enterprise, il peut constituer une architecture stable.
- **Oublier la gouvernance entre les sources.** Le modèle sémantique de Looker garde les indicateurs cohérents entre bases et clouds.

## Points clés de l'examen

- Décrire la valeur métier du développement d'applications modernes : microservices, services gérés, coût, mise à l'échelle, résilience et efficacité.
- Reconnaître GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL et Looker comme des produits pour les usages hybrides et multicloud.
- Associer une exigence hybride ou multicloud au bon produit.

## Résumé

- Les microservices et les services gérés accélèrent les versions et réduisent le travail d'exploitation.
- Chaque service se met à l'échelle et tombe en panne séparément, ce qui réduit les coûts et améliore la disponibilité.
- GKE Enterprise gère Kubernetes de façon cohérente entre les environnements.
- AlloyDB Omni fait tourner AlloyDB, compatible PostgreSQL, partout.
- BigQuery Omni analyse les données d'AWS et d'Azure sans les déplacer.
- Looker offre une vue unique et gouvernée sur de nombreuses sources de données.
