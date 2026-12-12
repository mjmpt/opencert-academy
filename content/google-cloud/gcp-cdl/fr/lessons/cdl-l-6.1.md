---
id: cdl-l-6.1
exam: gcp-cdl
lang: fr
title: "Maîtriser les coûts cloud : de CapEx à OpEx, gouvernance financière, hiérarchie des ressources et contrôle de la consommation"
summary: "Comment le passage au cloud fait basculer les CapEx vers les OpEx et modifie le TCO, qui doit gérer les coûts cloud, comment les personnes, les processus et la technologie maîtrisent les dépenses, comment la hiérarchie des ressources aide, et quels outils contrôlent la consommation."
---

## Scénario

Six mois après leur migration vers Google Cloud, une entreprise de formation en ligne reçoit une facture supérieure de 40 % à ce qui était prévu. La finance ne peut pas dire quelle équipe en est à l'origine. Un environnement de test a fait tourner de grosses VM tout le week-end. Un projet de data science a entraîné des modèles sur des GPU coûteux sans date de fin. Personne n'a reçu d'alerte. Le directeur financier envoie un courriel au CTO dont l'objet est « Qui est responsable de la facture cloud ? » et demande un plan de maîtrise des coûts pour le prochain comité de pilotage.

## Ce qu'il faut savoir

### Des CapEx aux OpEx

Les **dépenses d'investissement (CapEx, capital expenditure)** sont des sommes dépensées d'avance pour des actifs durables, comme des serveurs, des baies de stockage et de l'espace en centre de données. Vous achetez pour le pic attendu, puis amortissez les actifs sur plusieurs années. Les **dépenses d'exploitation (OpEx, operational expenditure)** sont des dépenses continues pour des services consommés au fil de l'usage, comme une facture cloud mensuelle.

Passer au cloud fait basculer la plus grande part des dépenses informatiques des CapEx vers les OpEx. Cela apporte des bénéfices clairs : pas d'achats importants, pas de paiement pour une capacité inutilisée, et des dépenses qui suivent la demande. Cela introduit aussi un nouveau risque : une dépense est facile à lancer et facile à oublier. Dans un centre de données, un projet avait besoin d'un bon de commande pour du matériel. Dans le cloud, un ingénieur peut lancer une ressource coûteuse en une minute.

### Coût total de possession (TCO)

Le **TCO** est le coût complet de l'exécution d'une charge de travail dans la durée, et pas seulement le prix des serveurs. Sur site, le TCO comprend le matériel, les licences logicielles, l'énergie, le refroidissement, l'espace, le personnel, la maintenance et les cycles de renouvellement. Dans le cloud, une grande partie de ces coûts est incluse dans le prix du service, et les coûts restants sont votre consommation, vos licences et les personnes qui exploitent et optimisent l'ensemble. Une comparaison équitable compte tous ces coûts des deux côtés. Le TCO du cloud est souvent plus bas, mais uniquement lorsque la consommation est gérée.

### Gouvernance financière du cloud

Google recommande de traiter le coût comme une responsabilité partagée, avec une propriété claire :

- **Identifier qui gère les coûts cloud** : en général une équipe centrale (souvent appelée équipe FinOps ou équipe de coûts cloud) qui définit la politique et les outils, les responsables finance, technologie et métier étant chacun comptables de leur part. Chaque projet doit avoir un propriétaire qui répond de ses dépenses.
- **Utiliser les outils de gestion des coûts de Google Cloud** : rapports Cloud Billing, budgets et alertes, export de facturation vers BigQuery pour une analyse détaillée, libellés pour étiqueter les coûts par équipe ou par produit, et recommandations pour les ressources inactives ou surdimensionnées.

### Personnes, processus et technologie

La maîtrise des coûts exige les trois :

- **Personnes** : des ingénieurs qui voient le coût de leurs choix, des partenaires financiers qui comprennent la tarification cloud, et des dirigeants qui parrainent la démarche. La formation et des objectifs partagés comptent.
- **Processus** : revues régulières des coûts, budgets par équipe, règles d'étiquetage, approbation des ressources coûteuses et nettoyage des ressources inutilisées.
- **Technologie** : les outils qui appliquent et rapportent, comme les budgets, les quotas, les libellés et les rapports.

Un outil sans processus est ignoré. Un processus sans personnes qui s'en soucient n'est qu'une liste de contrôle que personne ne suit.

### La hiérarchie des ressources

Google Cloud organise les ressources selon une hiérarchie parent-enfant :

- **Nœud d'organisation** : la racine, rattachée au domaine de l'entreprise.
- **Dossiers** : groupes facultatifs, souvent par service, par unité métier ou par environnement. Les dossiers peuvent contenir d'autres dossiers.
- **Projets** : l'unité de base pour activer des services, gérer des ressources et facturer. Chaque ressource appartient à un projet.
- **Ressources** : VM, buckets, bases de données, etc.

Avantages cités par l'examen :

- **Contrôle d'accès** : accorder des rôles IAM au niveau qui convient.
- **Héritage et propagation** : les politiques définies sur l'organisation ou un dossier descendent vers tout ce qui se trouve en dessous, si bien qu'une règle définie une fois s'applique partout.
- **Sécurité et conformité** : les politiques d'organisation (comme les régions autorisées) s'appliquent de façon cohérente.
- **Visibilité et audit** : les coûts et les journaux peuvent être consultés par projet ou par dossier, ce qui montre qui dépense quoi.

### Contrôler la consommation

| Outil | Ce qu'il fait | Exemple |
|---|---|---|
| Quotas de ressources | Limitent la quantité de ressource qu'un projet peut utiliser ; Google utilise des quotas pour garder un usage équitable et réduire les pics, et vous pouvez les abaisser vous-même | Plafonner les GPU du projet bac à sable |
| Budget avec alertes uniquement | Notifie lorsque les dépenses réelles ou prévisionnelles dépassent un seuil | Alertes à 50 %, 90 % et 100 % (valeurs par défaut) |
| Budget avec plafond de dépenses (services compatibles) | Limite l'utilisation du projet lorsque le plafond est atteint | Réduit l'utilisation des services compatibles |
| Rapports Cloud Billing | Affichent les tendances de coûts par projet, service, SKU et libellé | Repérer le pic de VM du week-end |
| Dynamic Workload Scheduler | Obtient une capacité rare de GPU et de TPU pour une tâche, avec les modes Flex Start et Calendar | Planifier efficacement l'entraînement de modèles |
| Spot VM | VM très fortement remisées pouvant être préemptées | Tâches par lots et tests qui peuvent redémarrer |

Les budgets avec alertes uniquement notifient ; ils n'arrêtent ni l'utilisation ni la facturation. Les budgets avec plafond de dépenses sont une fonction distincte pour les services compatibles et limitent l'utilisation du projet. Pour d'autres réponses automatiques, les équipes peuvent relier les notifications à Pub/Sub. Une automatisation personnalisée ne garantit pas un plafond strict des dépenses.

## Comment cela fonctionne en pratique

Le CTO présente un plan de maîtrise des coûts au comité de pilotage.

```text
Hiérarchie
  Organisation : example-edu.com
    Dossier : production   -> projets par produit
    Dossier : hors-prod    -> projets dev, test
    Dossier : data-science -> un projet par expérimentation
Propriété
  chaque projet a un libellé owner et un libellé cost-center
  le responsable FinOps (finance + plateforme) organise une revue mensuelle des coûts
Budgets
  par dossier ; alertes à 50 %, 90 %, 100 % réels et 110 % prévisionnels
  les alertes vont au propriétaire du projet et au responsable FinOps
Quotas
  data-science : quota de GPU fixé au besoin du plan approuvé
  hors-prod : quota de CPU plus bas que la production
Processus
  les VM hors-prod s'arrêtent à 20 h et le week-end (planifié)
  entraînement GPU : planifier via Dynamic Workload Scheduler ; Spot VM pour les tâches relançables
Reporting
  rapports Cloud Billing par libellé ; export de facturation vers BigQuery pour les tableaux de bord
```

### Trouver les causes du mois dernier

Les rapports Cloud Billing filtrés par projet montrent le pic du week-end dans le projet de test. Le projet de data science n'avait ni budget ni quota. Les deux ont désormais un propriétaire, des budgets et des limites.

### Le mois suivant

Les alertes à 50 % atteignent le responsable data science à mi-mois. L'équipe suspend une expérimentation peu utile. Les VM hors-prod s'arrêtent pendant la nuit. La facture se situe à moins de 5 % du plan, et la finance peut expliquer chaque ligne majeure.

## Pièges courants

- **Supposer que OpEx signifie automatiquement moins cher.** Une consommation non gérée peut coûter plus cher que l'ancien centre de données.
- **Traiter un budget avec alertes uniquement comme un plafond de dépenses.** Utilisez un budget avec plafond lorsque le service le permet, ou des quotas et une automatisation conçue avec soin pour d'autres limites.
- **Aucun propriétaire par projet.** Une dépense sans propriétaire est une dépense que personne ne contrôle.
- **Négliger les libellés.** Sans libellés, vous ne pouvez pas répartir les coûts par équipe ou par produit.
- **Utiliser des Spot VM pour un travail qui ne peut pas être interrompu.** Elles peuvent être préemptées à tout moment.
- **Ignorer l'héritage.** Définissez les politiques communes au niveau de l'organisation ou des dossiers, au lieu de projet par projet.

## Points clés de l'examen

- Expliquer comment le cloud fait basculer les CapEx vers les OpEx, et ce que cela change pour le TCO.
- Décrire la gouvernance financière du cloud : qui gère les coûts et quels outils aident.
- Reconnaître le rôle des personnes, des processus et de la technologie dans la maîtrise des coûts.
- Décrire la hiérarchie des ressources (organisation, dossiers, projets, ressources) et ses avantages.
- Choisir quotas, seuils budgétaires, rapports Billing, Dynamic Workload Scheduler ou Spot VM pour contrôler la consommation.

## Résumé

- Le cloud transforme de lourds CapEx initiaux en OpEx à la consommation.
- Le TCO compare tous les coûts dans la durée, et pas seulement le matériel.
- Donnez un propriétaire à chaque projet et organisez des revues de coûts régulières.
- La hiérarchie fait descendre les politiques et les accès, et montre les coûts par dossier et par projet.
- Les quotas limitent des ressources précises, les budgets avec alertes uniquement notifient et les budgets avec plafond limitent l'utilisation des services compatibles.
- Dynamic Workload Scheduler et les Spot VM rendent les dépenses de calcul plus efficaces.
