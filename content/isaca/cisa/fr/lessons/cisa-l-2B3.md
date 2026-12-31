---
id: cisa-l-2B3
exam: cisa
lang: fr
title: Rendre les rapports de performance et de risque exploitables
summary: Une banque reçoit des tableaux mensuels sur disponibilité, projets et incidents. Plusieurs indicateurs restent verts
  alors que plaintes client et délais de reprise augmentent.
---
:::brief Scénario opérationnel
Une banque reçoit des tableaux mensuels de disponibilité, d’avancement et d’incidents. Plusieurs mesures sont vertes, mais plaintes clients et délais de reprise augmentent.
:::

## Les mesures doivent aider à décider

La surveillance informe les dirigeants de la contribution des services et investissements technologiques aux objectifs métier. Un indicateur de performance mesure résultat ou niveau de service. Un indicateur de risque signale une exposition changeante ou une menace sur l’objectif. Les termes varient; l’auditeur consulte le catalogue approuvé.

Le tableau montre disponibilité et incidents, mais plaintes et délais de reprise augmentent. Les mesures peuvent ignorer les services utilisés par les clients, le temps de reprise d’une fonction ou les incidents répétés. Un rapport mathématiquement juste peut induire en erreur s’il ne représente pas le résultat métier.

:::brief Un service vert avec une reprise qui échoue
La plateforme de paiement respecte sa cible mensuelle. Pendant un incident majeur, les transactions mettent six heures à reprendre, mais le tableau ne compte que l’indisponibilité complète du portail. Les plaintes augmentent tandis que l’indicateur reste vert. Examiner définition, chronologie, impact et réponse de la direction.
:::

## Relier les mesures aux objectifs

Partir du résultat métier. Pour des paiements fiables, identifier service, effet client, attentes de reprise et dépendances. La disponibilité des serveurs peut être pertinente mais incomplète. Les transactions réussies ou le rétablissement de la fonction donnent plus de contexte.

Chaque mesure a définition, responsable, source, calcul, fréquence, seuil et public. Documenter exclusions et hypothèses. Pour la disponibilité, définir périmètre, point de mesure, maintenance exclue et pannes partielles. Sans définition, opérations et dirigeants peuvent interpréter différemment le chiffre.

Employer un ensemble équilibré. Les résultats montrent ce qui s’est produit; les indicateurs précurseurs révèlent pression de capacité, maintenance en retard, vulnérabilités ou tests qui diminuent. Associer responsable et réponse au risque. Trop de mesures créent du bruit, trop peu cachent l’exposition. Retenir celles qui guident les décisions.

| Élément | Question d’audit | Exemple |
| --- | --- | --- |
| Objectif | Quel résultat métier la mesure soutient-elle? | Paiements clients terminés |
| Définition | Que compte-t-on exactement? | Transactions réussies par intervalle |
| Source | D’où viennent les données? | Événements rapprochés aux règlements |
| Seuil | Quand faut-il agir? | Déclenche une revue du responsable |
| Responsable | Qui enquête et décide? | Responsable des paiements |
| Action | Que déclenche le dépassement? | Analyse, correction et avis à la direction |

## Tester la source et le calcul

Tracer la mesure à ses systèmes et vérifier exhaustivité, exactitude, délai et transformations. Comparer un échantillon de valeurs aux sources. Examiner filtres, agrégations, fuseaux, ajustements manuels et exclusions. Vérifier l’inclusion des échecs, dégradations et incidents fournisseur.

Pour la disponibilité, comparer le tableau aux incidents et transactions synthétiques. Mesurer seulement la connexion réseau peut manquer les erreurs applicatives. Examiner l’approbation des fenêtres de maintenance et le classement des travaux imprévus. Ne pas modifier une mesure après panne pour embellir le résultat.

Recalculer des périodes. Vérifier numérateur et dénominateur selon la définition et rechercher doublons ou omissions. Pour des données fournisseur, déterminer sa mesure et son périmètre. Un rapport de niveau de service n’est pas nécessairement une mesure du résultat client.

## Distinguer une tendance d’un résultat isolé

Comparer aussi les périodes avant et après un changement de définition. Une amélioration apparente peut découler d’un nouveau calcul, pas d’un meilleur service. Les responsables doivent pouvoir expliquer les ruptures de série et décider si une nouvelle référence est nécessaire.

Une période peut masquer une dégradation ou amélioration. Examiner tendances, saisonnalité, références et cohérence. Un pic d’incidents peut découler d’une meilleure détection, non de davantage de pannes. Une baisse des vulnérabilités peut venir d’une analyse interrompue. Corroborer les explications.

Ventiler quand le contexte compte. Une moyenne d’entreprise peut cacher une agence, un produit ou une clientèle mal servis. Une disponibilité de 99 % peut avoir un effet grave si le pourcentage perdu touche une fonction critique. Compléter l’agrégation par exceptions importantes et contexte de service.

## Utiliser des seuils et voies d’escalade

Les seuils reflètent tolérance, exigences et autorité, et sont fixés avant les résultats. Sans réponse, un seuil n’est qu’une couleur. Identifier enquêteur, acceptation du risque, avis de direction et suivi de correction.

Vérifier l’enregistrement et le traitement des dépassements. Examiner cause, responsable, échéance et validation de clôture. Un dépassement répété peut révéler seuil irréaliste, contrôle inefficace ou manque de financement. Documenter la réponse.

Les indicateurs de risque exigent parfois du jugement. Hausse d’actifs non soutenus, correctifs retardés ou incidents fournisseur peut signaler une exposition croissante. Valider dénominateur et définition. Un nombre peut augmenter parce que la découverte s’améliore. Les dirigeants ont besoin de contexte.

## Adapter les rapports aux décideurs

Les opérations ont besoin de détails de diagnostic; les dirigeants, tendances, exceptions, effets métier et décisions; le conseil, une vue d’entreprise du risque et de la performance. Ne pas cacher des exceptions sous les moyennes ni employer des termes techniques inexpliqués.

Présenter incertitude et limites. Si données incomplètes ou service fournisseur exclu, le préciser. Éviter la fausse précision. Pour un indicateur indirect, expliquer sa portée et ses limites.

Les organes posent des questions et agissent. Les procès-verbaux montrent revue, action, acceptation ou demande d’information. L’envoi par courriel d’un tableau ne prouve pas une surveillance.

## Examiner le tableau bancaire

L’auditeur obtient la définition et suit un mois jusqu’aux mesures, incidents et règlements. Les erreurs applicatives étaient exclues et le délai s’arrêtait à la réponse du portail, avant reprise des transactions. Comparer plaintes et journaux de restauration à l’indicateur.

Le constat explique l’écart entre mesure et objectif. Recommander un indicateur de paiement réussi et une mesure distincte de reprise. La direction fixe les seuils et attribue un responsable. Le suivi valide les données et la réponse aux dépassements.

## Ce que cet objectif évalue

Rechercher mesures définies liées aux objectifs, sources fiables, seuils utiles, responsables et action sur exceptions. Un indicateur vert ne convainc pas si sa définition omet un résultat important ou si la direction ignore un risque dégradé.

:::exam-lens Suivre le chiffre jusqu’à une décision
Valider définition et données, examiner contexte et seuils et vérifier l’action du responsable. Rapporter un chiffre n’équivaut pas à surveiller la performance.
:::
