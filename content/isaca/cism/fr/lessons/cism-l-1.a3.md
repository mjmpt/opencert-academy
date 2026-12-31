---
id: cism-l-1.a3
exam: cism
lang: fr
title: Attribuer les droits de décision entre les équipes de sécurité et métier
summary: Clarifier la responsabilité de la sécurité entre dirigeants, propriétaires, opérateurs, conseillers et voies d’escalade.
---

## Distinguer la responsabilité de la participation

Les activités de sécurité mobilisent de nombreuses équipes. Cela ne signifie pas que chaque équipe dispose de la même autorité pour chaque décision. La responsabilité finale désigne la personne qui doit veiller à l’obtention d’un résultat et répondre d’une décision. La responsabilité opérationnelle désigne celle qui exécute une tâche. La consultation apporte une expertise à la décision. La communication informe les personnes qui ont besoin du résultat. Ces rôles peuvent se chevaucher, mais l’ambiguïté crée des lacunes.

Dans le scénario de l’acquisition, l’équipe du service d’identité peut gérer le provisionnement, tandis que les propriétaires de produits définissent les personnes qui ont besoin d’un accès. L’ingénierie de sécurité peut établir des mesures communes. Les ressources humaines peuvent transmettre les départs. Un dirigeant métier peut assumer les conséquences d’une exposition liée aux accès. Si la matrice des rôles indique seulement que « l’informatique est responsable des accès », chaque équipe peut penser qu’une autre doit agir. Un modèle utile attribue un rôle à chaque décision et précise les tâches de soutien.

La direction de la sécurité ne doit pas utiliser une matrice de responsabilités à la place d’une délégation d’autorité. Un tableau ne confère pas à un responsable des pouvoirs que la direction ne lui a pas délégués. Confirmez qui peut approuver une exception à haut risque, qui peut arrêter une mise en production et qui peut accepter le risque résiduel. Si ces droits ne sont pas clairs, l’organe de gouvernance doit les définir avant que les équipes s’appuient sur le processus.

## Organiser les rôles autour des décisions

Commencez par les décisions qui comptent pour l’organisation. Il peut s’agir d’approuver une politique, d’accepter un risque, d’accorder une exception, d’allouer des ressources, de déclarer un incident ou d’approuver une reprise. Pour chacune, consignez le décideur, les avis requis, les responsabilités de mise en œuvre, les preuves à conserver et la voie d’escalade. Évitez de commencer par une liste de titres de poste. Un même rôle peut contribuer de différentes façons à plusieurs décisions.

Une cartographie des décisions décrit les limites d’autorité. Un propriétaire de produit peut approuver l’accès à une fonctionnalité selon une norme approuvée. Il ne peut pas forcément approuver une exception touchant des données réglementées ou une autre unité métier. La cartographie indique le seuil qui déclenche l’escalade. Ce seuil peut dépendre de l’impact potentiel, de la durée, de la population touchée, des obligations juridiques ou de l’appétit pour le risque. Une mention vague comme « risque élevé » ne suffit pas si l’organisation ne définit pas comment l’évaluer.

| Décision | Rôle comptable de la décision | Rôles d’appui | Preuves à conserver |
| --- | --- | --- | --- |
| Approuver un accès standard | Propriétaire métier de l’application | Exploitation des identités, conseiller sécurité | Demande, approbation, rôle et expiration, le cas échéant |
| Approuver une exception à la politique | Propriétaire du risque délégataire | Sécurité, juridique, propriétaire du service concerné | Justification, mesures de protection, risque résiduel, déclencheur de revue |
| Désactiver l’identité d’une personne qui part | Propriétaire du processus d’identité | RH, responsable hiérarchique, opérateurs applicatifs | Événement de départ, délai d’exécution, transmissions échouées |
| Accepter une exposition à l’échelle de l’entreprise | Autorité exécutive selon les règles de gouvernance | Risques, juridique, propriétaires des services | Options, décision, services touchés, trace d’escalade |

## Adapter la structure au travail réel

La structure de gouvernance doit correspondre à la taille, aux services et au modèle opérationnel de l’organisation. Une petite entreprise peut réunir plusieurs rôles. Une grande entreprise peut les répartir entre régions et filiales. Les deux approches peuvent fonctionner si les responsabilités sont explicites et si les conflits de fonctions font l’objet d’un examen adapté.

Examinez la séparation des tâches lorsqu’une personne pourrait demander, approuver et exécuter une modification sensible sans contrôle indépendant. La séparation n’exige pas toujours plusieurs employés. Elle peut reposer sur un second approbateur, des contrôles automatisés, la journalisation ou une revue après action lorsque les effectifs sont limités. La mesure compensatoire doit tenir compte du risque et être testée. Une politique exigeant une « double approbation » ne sert à rien si le processus permet à une seule personne de terminer l’action.

Les environnements d’identité issus de l’acquisition révèlent un problème de structure. Avant de regrouper les outils, la direction détermine qui possède la politique d’identité, qui tient à jour le statut de référence des employés, qui exploite les connecteurs et qui approuve les accès métier. Un service peut avoir un propriétaire technique et un propriétaire métier distinct. Les deux sont nécessaires. La responsabilité technique ne donne pas le pouvoir de décider quels rôles métier peuvent consulter les dossiers clients.

## Rendre l’escalade utilisable

Les voies d’escalade sont des contrôles opérationnels. Elles précisent les circonstances d’escalade, le destinataire, le délai de décision provisoire et la solution si l’approbateur principal est indisponible. Une voie qui aboutit à une boîte aux lettres générique n’est pas un parcours de décision. Le destinataire doit avoir l’autorité, le contexte et un délai de réponse attendu.

Pour le départ du prestataire, le processus d’identité définit le signal de départ faisant autorité et le traitement attendu. Si une application ne reçoit pas l’événement, l’opérateur suit une voie d’exception définie. Le propriétaire de l’application peut restreindre l’accès pendant que l’équipe d’identité enquête. Si le retard entraîne une exposition importante, le propriétaire du risque doit être averti. Une voie claire permet d’agir sans prétendre qu’un opérateur peut trancher toutes les questions métier et juridiques.

Utilisez les approbateurs suppléants avec soin. Ils ont besoin du contexte et d’une délégation suffisante pour décider. Consignez la durée de la délégation suppléante et les catégories de décisions couvertes. Une délégation temporaire ne doit pas devenir une structure permanente non documentée. Réexaminez-la après une réorganisation, un départ ou un changement de propriétaire de service.

## Vérifier le fonctionnement des responsabilités

Suivez de bout en bout une exception d’accès, une panne ou une modification de fournisseur récente. Déterminez qui l’a signalée, qui l’a évaluée, qui a pris la décision, qui a mis en œuvre la réponse et qui en a vérifié le résultat. Comparez les pratiques à la matrice de rôles approuvée. Un écart peut signaler un processus mal conçu, une formation manquante ou une lacune d’autorité.

Dans le cas du prestataire, échantillonnez les dossiers des RH, des services d’identité et des deux environnements produits. Comparez les horodatages des événements. Repérez l’endroit où le processus s’est arrêté. Si les RH ont envoyé l’événement à temps, mais qu’un connecteur a échoué, le propriétaire technique doit corriger le problème. Si personne n’est chargé d’examiner les échecs de connecteur, le propriétaire de gouvernance doit clarifier la responsabilité. Si la même équipe approuve et examine les preuves sans contrôle compensatoire, adaptez la conception du contrôle.

Les indicateurs doivent révéler un problème de gestion, pas seulement récompenser l’activité. Les mesures utiles peuvent comprendre les exceptions d’accès en retard par propriétaire responsable, les transmissions d’identité échouées par système et le délai entre la notification de départ faisant autorité et la désactivation vérifiée. Indiquez la population et les exceptions. Une moyenne rapide peut masquer quelques retards graves. Incluez donc les dossiers en retard et leur ancienneté.

Des entretiens peuvent vérifier la compréhension. Demandez à un responsable produit qui peut approuver un rôle temporaire, quelles informations doivent accompagner la demande et où l’escalader si le risque dépasse l’autorité locale. Demandez à un opérateur quel système fournit l’événement de départ faisant autorité. Des réponses différentes prouvent un problème de rôles ou de communication.

## Gérer les responsabilités partagées et externes

Un prestataire peut exécuter une tâche, mais l’organisation conserve les responsabilités que la loi ou le contrat lui attribue. Les propriétaires de contrats recensent les tâches du fournisseur et du client, les contacts d’escalade, les droits d’accès aux preuves et les avis de changement. Un schéma de responsabilités partagées doit être propre au service. Les déclarations générales du fournisseur ne disent pas à l’équipe qui intervient lorsqu’un contrôle échoue.

Lorsqu’un fournisseur désactive une identité, le client doit encore vérifier que le bon compte a été sélectionné, que les accès en aval ont été retirés et que les preuves sont conservées. Le contrat et la procédure opérationnelle expliquent la transmission. Le statut de réussite du fournisseur peut constituer une preuve parmi d’autres. Le client vérifie le résultat lorsque l’impact le justifie.

Pour les décisions qui impliquent plusieurs parties, attribuez la responsabilité finale à un rôle interne même si plusieurs fournisseurs contribuent. Le propriétaire interne coordonne la décision et vérifie le respect des responsabilités contractuelles. Si deux organisations sont en désaccord sur une exposition importante, appliquez la voie d’escalade et de résolution des différends prévue. Ne laissez pas la responsabilité disparaître entre les frontières du service.

## Appliquer la perspective de l’examen

Lorsqu’un scénario décrit de la confusion, une approbation tardive ou un contrôle que personne n’exploite, cherchez une réponse de gouvernance qui clarifie les droits de décision et la responsabilité. Ajouter un comité ou un outil peut complexifier la structure sans corriger la lacune. Une bonne réponse désigne un propriétaire autorisé, les rôles d’appui et un seuil d’escalade.

Distinguez la personne qui exécute un contrôle de celle qui possède le risque. L’opérateur met en œuvre et rend compte. Le propriétaire métier accepte les conséquences dans les limites de sa délégation. La sécurité conseille et surveille. Si un problème dépasse cette autorité, escaladez-le avec des preuves et des options. L’objectif n’est pas d’envoyer toutes les décisions au conseil. Il faut acheminer chacune vers le niveau le plus bas qui dispose de l’autorité appropriée, puis escalader lorsque cette limite est dépassée.

:::brief Transmission d’une exception
Le promoteur exécutif charge le propriétaire produit d’approuver les accès standard, l’exploitation des identités de désactiver les comptes et la sécurité de surveiller les exceptions. Un propriétaire du risque nommé approuve les exceptions entre services. Les équipes testent un événement de départ dans les deux environnements et consignent la preuve d’exécution avant de clore le constat de processus.
:::
