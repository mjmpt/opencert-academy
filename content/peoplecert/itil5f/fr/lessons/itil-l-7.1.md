---
id: itil-l-7.1
exam: itil5f
lang: fr
title: "ITIL avec DevOps"
summary: "Expliquez la manière dont ITIL et DevOps se complètent dans le cycle de vie des produits et des services."
---

## Scénario

Un groupe logiciel livre des constructions quotidiennes pendant que l'exploitation des services mène toujours des comités mensuels de changement et des approbations sur papier. Les publications passent bien dans le développement, puis bloquent à l'introduction en service, car la surveillance, les indications de support et les plans de retour en arrière arrivent tard. Les deux responsables cessent de débattre pour savoir quel processus gagne. Ils cartographient un seul cycle de vie où les pratiques DevOps alimentent les pratiques ITIL : les pipelines produisent une preuve, les opérations fixent des objectifs de service et les incidents reviennent comme des correctifs produit au lieu de blâme.

## Ce qu'il faut savoir

### Un seul cycle de vie, des forces complémentaires

ITIL et DevOps sont complémentaires lorsqu'ils sont appliqués dans un seul cycle de vie des produits et des services. DevOps apporte un retour rapide, des pipelines automatisés de construction et de test, l'infrastructure comme code et une propriété étroite des résultats par les équipes produit. ITIL apporte des objectifs de service, la gouvernance, la discipline des fournisseurs et des risques, et des pratiques structurées pour les incidents, les problèmes, les changements et l'amélioration continue. Aucun ne remplace l'autre. DevOps sans discipline de service livre vite dans une dette opérationnelle. ITIL sans retour DevOps gouverne un pipeline lent qui apprend trop tard.

Choisissez la complémentarité plutôt que la substitution. Les options d'examen qui forcent un choix entre ITIL et DevOps décrivent en général le piège, et non la réponse.

### Où les pratiques s'emboîtent

Les pratiques ITIL s'emboîtent avec les routines DevOps en des points concrets. L'habilitation des changements consomme une preuve de pipeline comme des tests automatisés, une revue par les pairs et un historique de déploiement au lieu de recueillir des signatures. La gestion des incidents alimente les backlogs produit avec des données sur la cause des échecs, tandis que la gestion des problèmes transforme les incidents répétés en correctifs d'ingénierie. Les objectifs de niveau de service fixent des cibles de fiabilité contre lesquelles les pipelines testent. Les revues d'amélioration continue combinent les métriques de fourniture avec les résultats de service, afin que la vitesse et la stabilité s'améliorent ensemble plutôt qu'en arbitrage.

Nommez le point d'emboîtement dans un scénario : une preuve de pipeline vers les décisions de changement, des données d'incident vers des éléments de backlog, des objectifs de service vers des tests de pipeline.

### Une responsabilité partagée bat les murs de transfert

La propriété à la DevOps signifie que les équipes produit portent les services en exploitation avec une surveillance, des manuels et une préparation du support intégrés. La propriété de service ITIL signifie qu'un responsable nommé surveille les résultats, l'expérience et l'amélioration continue entre les fournisseurs et les équipes. La combinaison supprime le mur où le développement déclare terminé et où les opérations héritent de surprises. Les rotations d'astreinte, les revues sans blâme et des objectifs de service possédés conjointement rendent le modèle partagé réel. La gouvernance assure alors les résultats et le risque sans reconstruire le mur sous forme de paperasse.

Préférez les options avec une propriété conjointe, des objectifs partagés et des boucles de retour. Écartez les modèles de transfert où chaque côté optimise seulement sa propre étape.

### L'automatisation sert des résultats gouvernés

L'automatisation de pipeline excelle dans les mécaniques répétables : construire, tester, déployer et revenir en arrière. La gouvernance ITIL décide quels résultats l'automatisation doit prouver avant la publication et quels risques exigent un jugement humain. Une preuve automatisée permet à l'habilitation des changements d'avancer à la vitesse du pipeline tout en gardant la qualité d'audit. Des pratiques de fiabilité comme les budgets d'erreurs transforment les objectifs de service en décisions de publication. La paire fonctionne lorsque l'automatisation fournit une preuve et que la gouvernance fournit des seuils, au lieu que l'un ou l'autre côté revendique tout le travail.

Associez chaque affirmation d'automatisation au résultat gouverné qu'elle prouve. La vitesse avec une preuve est le modèle complémentaire.

La vérification exige une observation nouvelle, et non le souvenir du changement qui vient d'être fait. Rouvrez l'enregistrement du ticket pour le blocage de publication du groupe logiciel et comparez, dans les mêmes champs, la valeur avant, l'action menée et la valeur après. Vérifiez aussi la persistance, et pas seulement le résultat immédiat : un paramètre enregistré au mauvais endroit, un rôle attribué au mauvais groupe ou un document lié au mauvais enregistrement de service passera un examen rapide et échouera au prochain audit ou au prochain incident. Regardez aussi les éléments voisins. Si un enregistrement fournisseur a changé, confirmez que l'enregistrement du consommateur de service pointe toujours vers le contrat en vigueur. Si une carte de flux de valeur a changé, confirmez que le responsable et les nombres d'étapes actuels correspondent toujours au tableau de l'équipe. Si un guide de pratique a été mis à jour, confirmez que la procédure locale pointe vers la nouvelle version, et non vers une copie téléchargée que plus personne ne possède. Enregistrez la source exacte consultée, la date et le champ qui a prouvé le succès, afin qu'un relecteur puisse répéter le contrôle sans vous demander de vous reconnecter. Cette habitude transforme une réponse plausible en preuve, et c'est la preuve que récompensent les options d'examen lorsque deux choix semblent utiles mais qu'un seul correspond à l'objectif, au périmètre et à la contrainte énoncés.

## Comment cela fonctionne en pratique

Emboîtez un pipeline DevOps avec des pratiques ITIL pour un service numérique.

1. Définissez les objectifs de service et les budgets d'erreurs avec le responsable de service avant le début du travail de pipeline.
2. Branchez la preuve de pipeline (tests, revues, historique de déploiement) dans les décisions d'habilitation des changements.
3. Acheminez les incidents et les échecs répétés vers le backlog produit avec les données de cause jointes.
4. Mettez la surveillance, les manuels et les tests de retour en arrière dans la définition de terminé de chaque publication.
5. Revoyez les métriques de fourniture à côté des résultats de service dans un seul forum d'amélioration continue.
6. Gardez un responsable de service nommé responsable des résultats entre la construction, l'exploitation et les parties fournisseurs.

```text
service objectives: availability, response, error budget
pipeline evidence: tests, review, deploy history
change decision: evidence plus risk tier
feedback: incidents and problems into backlog
review: delivery metrics with service outcomes
```

Relisez le modèle : DevOps fournit un retour rapide et prouvé à l'intérieur du cycle de vie. ITIL fournit des objectifs, une gouvernance et des pratiques qui transforment ce retour en résultats de service dignes de confiance. Les scénarios récompensent les points d'emboîtement : une preuve vers le changement, des échecs vers le backlog, des objectifs vers les tests. Les scénarios punissent les murs de transfert et la rivalité entre processus, car tous deux ralentissent l'apprentissage pendant que les consommateurs ressentent le retard.

| Capacité | Contribution de DevOps | Contribution d'ITIL |
|---|---|---|
| Décisions de publication | Tests automatisés et preuve de déploiement | Niveaux de risque et gouvernance des changements |
| Fiabilité | Observabilité et retour en arrière rapide | Objectifs de service et budgets d'erreurs |
| Boucles d'apprentissage | Revues sans blâme et retour rapide | Gestion des problèmes et amélioration continue |

## Pièges courants

- **Présenter ITIL ou DevOps comme le vainqueur.** Le cycle de vie a besoin ensemble de la vitesse du retour et de la discipline de service.
- **Des comités papier de changement par-dessus la preuve de pipeline.** Les décisions fondées sur la preuve sont plus rapides et plus auditables.
- **Remettre des constructions terminées par-dessus des murs.** La propriété doit inclure l'exploitabilité dès le premier sprint.
- **Mesurer seulement les nombres de déploiements.** Associez les métriques de fourniture aux résultats de service et à l'expérience.
- **Laisser les incidents mourir dans les tickets.** Les échecs répétés doivent devenir des correctifs de backlog par la gestion des problèmes.

## Points clés de l'examen

- Expliquez la complémentarité : la vitesse de retour de DevOps avec la discipline de service d'ITIL.
- Nommez des emboîtements concrets : une preuve vers le changement, des incidents vers le backlog, des objectifs vers les tests.
- Préférez une propriété partagée et des objectifs conjoints aux murs de transfert.
- Associez l'automatisation à des résultats gouvernés et à des seuils.

## Résumé

- le blocage de publication du groupe logiciel Partez du résultat énoncé, nommez le responsable et vérifiez l'enregistrement qui prouve le résultat.
- **Un seul cycle de vie, des forces complémentaires** : ITIL et DevOps sont complémentaires lorsqu'ils sont appliqués dans un seul cycle de vie des produits et des services.
- **Où les pratiques s'emboîtent** : Les pratiques ITIL s'emboîtent avec les routines DevOps en des points concrets.
- **Une responsabilité partagée bat les murs de transfert** : La propriété à la DevOps signifie que les équipes produit portent les services en exploitation avec une surveillance, des manuels et une préparation du support intégrés.
- **L'automatisation sert des résultats gouvernés** : L'automatisation de pipeline excelle dans les mécaniques répétables : construire, tester, déployer et revenir en arrière.
- Fermez le ticket seulement lorsqu'un contrôle nouveau correspond à l'objectif et que la preuve est écrite dans l'enregistrement.
