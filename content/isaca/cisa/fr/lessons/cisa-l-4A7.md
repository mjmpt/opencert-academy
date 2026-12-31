---
id: cisa-l-4A7
exam: cisa
lang: fr
title: Coordonner les incidents et enquêter sur les problèmes récurrents
summary: Le service de commandes d’un détaillant subit des retards répétés. L’exploitation ferme les tickets après redémarrage
  de la file sans vérifier les commandes perdues ni les causes récurrentes.
---
:::brief Scénario opérationnel
Le service de commandes d’un détaillant subit des retards répétés. L’exploitation ferme les tickets après redémarrage de la file sans vérifier les commandes perdues ni les causes récurrentes.
:::

## Rétablir le service et comprendre l’échec

La gestion des incidents rétablit le service ou contient un événement perturbant les opérations. La gestion des problèmes recherche les causes et prévient leur récurrence. Un incident peut être résolu avant que sa cause racine soit connue. Un problème récurrent peut exister même si chaque incident est rapidement fermé.

Le détaillant redémarre la file et ferme les tickets de retard. Des commandes peuvent rester manquantes, être dupliquées ou être livrées tard. L’auditeur vérifie la classification, la priorité, l’attribution, les communications, la résolution et la revue des incidents. Il évalue aussi si les événements répétés sont liés à une enquête de problème et à une mesure corrective.

:::brief Le redémarrage vide la file, pas la cause
La file se bloque chaque lundi après un chargement par lots. Un opérateur redémarre le service et marque le ticket résolu. Personne ne rapproche la file aux commandes ni n’examine le volume du lot. Le traitement est rétabli, mais rien n’établit l’exhaustivité des dossiers métier ou la cause de la récurrence.
:::

## Définir les catégories et niveaux de gravité

La procédure précise ce qui constitue un incident, comment en mesurer l’impact et l’urgence et qui peut déclarer un événement majeur. Les catégories orientent le travail sans masquer l’effet métier. Une alerte technique peut être peu grave jusqu’à ce qu’elle touche un processus client critique.

Les critères de gravité considèrent services, utilisateurs, sites, données, durée et conséquences opérationnelles. La procédure définit les seuils d’escalade et les obligations de communication. Si la gravité est déterminée uniquement par la personne qui reçoit le ticket, des événements semblables risquent d’être traités différemment.

Vérifier si les incidents sont enregistrés dans un système central ou coordonnés entre équipes. Le fournisseur peut ouvrir un ticket pendant que l’exploitation en consigne un autre. Relier suffisamment les dossiers pour comprendre l’impact de bout en bout et les responsabilités.

## Examiner la détection, la réponse et la clôture

La détection repose sur alertes de surveillance, soutien, plaintes, outils de sécurité, avis fournisseurs et vérifications opérationnelles. Vérifier que les événements importants atteignent un canal surveillé et que la surveillance couvre les limites du service. Un tableau de bord silencieux peut signaler un système sain ou des données absentes.

Les procédures attribuent un responsable, conservent les preuves, limitent l’impact, rétablissent le service et informent les parties concernées. Un incident majeur peut nécessiter la coordination de l’informatique, des métiers, de la sécurité, du juridique, de la confidentialité et des fournisseurs. La procédure précise qui dirige et autorise les interventions perturbatrices.

Les critères de clôture incluent la reprise et, au besoin, la vérification des dossiers métier. Le ticket conserve la chronologie, les actions, communications, impacts et résolution. L’état « fermé » ne doit pas masquer les effets client non résolus ou un contournement connu.

| Étape | Question d’audit | Preuve |
| --- | --- | --- |
| Détection | Les alertes couvrent-elles les conditions importantes du service? | Surveillance, tickets, plaintes, avis fournisseur |
| Classification | La gravité et la priorité sont-elles cohérentes? | Critères, échantillon de dossiers |
| Réponse | Les rôles, actions et communications sont-ils clairs? | Chronologie, affectations, messages, approbations |
| Reprise | Le service et les données métier sont-ils vérifiés? | Preuve de reprise, rapprochement, confirmation utilisateur |
| Clôture | Les éléments ouverts et responsables sont-ils consignés? | Critères, suivi, impact client |
| Amélioration | Les causes récurrentes sont-elles corrigées? | Dossiers de problème, analyse de cause, test d’action |

## Distinguer une solution temporaire d’une correction durable

Un contournement peut réduire l’impact immédiat sans supprimer la cause. Consigner erreurs connues, étapes temporaires, risque, responsable et conditions de remplacement. Le personnel doit connaître les cas où le contournement est sûr et ceux exigeant une escalade.

L’enquête de problème cherche les tendances entre incidents, changements, composants et fournisseurs. L’analyse des causes s’appuie sur les preuves. « Erreur utilisateur » ou « problème réseau » n’est pas une cause utile sans expliquer la défaillance et l’évolution du contrôle.

Les corrections ont un responsable et une méthode de vérification. Si la file bloque parce que le lot dépasse un seuil, tester la capacité ou la planification. Si des messages sont perdus au redémarrage, modifier le traitement et le rapprochement. Confirmer que les exécutions suivantes ne reproduisent pas la situation.

## Conserver les preuves et protéger les renseignements sensibles

Les dossiers d’incident peuvent contenir des renseignements personnels, détails système ou preuves de sécurité. Limiter l’accès aux personnes qui en ont besoin et conserver les dossiers selon la politique. En cas d’incident de sécurité soupçonné, coordonner avec les spécialistes avant des actions susceptibles de modifier les preuves ou perturber les systèmes.

L’audit examine la gestion sans prendre en charge la réponse. Documenter les dossiers examinés et le fondement des conclusions. Si les preuves sont incomplètes, indiquer cette limite. Une entrevue rétrospective seule peut ne pas établir la séquence technique.

## Examiner les tendances et l’impact du service

Les mesures peuvent montrer volumes, temps de réponse et de résolution, récurrences, arriéré et impact métier. Définir chaque mesure et valider sa source. Un temps moyen plus court peut masquer quelques incidents graves. Les tickets peuvent augmenter parce que la surveillance s’est améliorée. Interpréter les tendances et examiner les écarts importants.

Les responsables de service reçoivent des informations permettant d’agir. Si des retards répétés dépassent un seuil, vérifier leur examen et l’affectation des corrections. Si le même type d’incident revient après clôture, contester le fait que le problème soit réellement résolu.

## Examiner la file de commandes

L’auditeur sélectionne des incidents du lundi et compare chronologies, horaires de lots, profondeur de file, dossiers de commande et actions de redémarrage. Il rapproche commandes source et terminées et vérifie l’escalade des échecs. Les tickets ont été fermés après le redémarrage, sans rapprochement confirmant le traitement de chaque commande.

Le constat distingue la reprise du service de l’intégrité des transactions. Il indique l’absence de rapprochement et de gestion du problème récurrent. Une action adaptée attribue un responsable, définit les décomptes et exceptions, enquête sur le déclencheur du lot et vérifie la correction lors des exécutions suivantes.

## Revoir les événements majeurs après la reprise

Une revue post-incident reconstitue la chronologie, repère les réussites et échecs et attribue les mesures correctives. Examiner le retard de détection, l’escalade, la coordination fournisseur, l’impact client et la validation de reprise. Ne pas réduire la revue à la performance d’une personne. Conception, effectifs, surveillance et procédures floues peuvent contribuer. Vérifier que les responsables disposent du temps et de l’autorité nécessaires et que les incidents répétés diminuent ou que le risque est autrement réduit.

## Ce que cet objectif évalue

Rechercher une classification cohérente, une réponse rapide, une reprise vérifiée, la conservation de preuves, l’analyse des tendances et la correction des causes. Un ticket peut être fermé alors que le problème et l’impact métier restent ouverts.

:::exam-lens Vérifier la reprise et la récurrence
Choisir la réponse qui rétablit le service, confirme les résultats métier et associe les événements répétés à une correction vérifiée. Un redémarrage rapide ne prouve pas la fiabilité du service.
:::
