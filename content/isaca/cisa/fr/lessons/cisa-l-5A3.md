---
id: cisa-l-5A3
exam: cisa
lang: fr
title: Auditer la gestion des identités et des accès
summary: Un employé des finances passe à un rôle de rapports, mais garde ses anciens droits de paiement. Un compte partagé
  d’intégration n’a ni responsable documenté ni historique de revue.
---
:::brief Scénario opérationnel
Un employé des finances passe à un rôle de rapports, mais conserve ses anciens droits de paiement. Un compte partagé d’intégration n’a pas de responsable ni d’historique de revue. Les gestionnaires pensent que la certification annuelle couvre les deux situations, mais la dernière revue excluait les identités de service.
:::

## Suivre l’identité de la demande à la révocation

La gestion des identités et des accès (IAM) régit qui ou quoi accède aux systèmes et informations, dans quel but et sous quelles conditions. L’audit suit le cycle depuis la preuve d’identité et la demande jusqu’à l’approbation, l’attribution, l’authentification, l’autorisation, la revue, la modification et le retrait. Chaque étape a un responsable et des preuves adaptées au risque.

Commencer par les sources d’identité et l’inventaire des comptes. Repérer employés, sous-traitants, fournisseurs, clients, identités de service, comptes d’urgence et utilisateurs privilégiés. Comparer les sources autorisées du personnel et des fournisseurs aux annuaires et applications importantes. Un inventaire incomplet rend la revue d’accès peu fiable, car la population entière est invisible.

Les droits de l’employé transféré sont évalués selon son rôle actuel, pas seulement son statut d’emploi. Examiner la communication des changements de rôle, le retrait des anciens accès et l’approbation des nouveaux. Une personne peut rester employée tout en conservant des droits désormais inappropriés.

## Évaluer l’approbation et le moindre privilège

Une demande d’accès indique la ressource, la justification métier, le rôle demandé, la durée temporaire et l’approbateur responsable. L’approbateur juge le besoin métier. Pour un accès sensible, envisager aussi l’approbation du responsable système ou données. Comparer les droits demandés aux permissions effectives.

Le moindre privilège limite l’accès aux besoins des fonctions attribuées. Les rôles peuvent uniformiser les permissions, mais doivent évoluer avec le travail. Examiner les membres, groupes hérités, exceptions et conflits de fonctions. Un titre seul ne prouve pas l’adéquation d’un rôle.

La séparation des tâches réduit le risque qu’une personne engage et dissimule une transaction irrégulière. Repérer les combinaisons critiques, comme créer un fournisseur et approuver son paiement. Vérifier si les permissions permettent ces actions conflictuelles et comment les exceptions sont approuvées, surveillées et revues. Les contrôles compensatoires doivent avoir des preuves de fonctionnement.

## Tester l’authentification et les accès privilégiés

L’authentification établit ou vérifie l’identité. Examiner les méthodes pour systèmes importants, accès distant, administration et récupération. Évaluer facteurs, inscription, récupération, sessions et exceptions selon le risque. Une connexion renforcée ne compense pas une autorisation trop large après connexion.

Les accès privilégiés exigent des tests ciblés, car les administrateurs peuvent modifier contrôles, données et configuration. Identifier les groupes et attributions directs, notamment consoles infonuagiques, bases, réseaux et gestion des terminaux. Vérifier l’attribution individuelle, l’approbation, la surveillance et la recertification. Un accès administratif partagé complique l’enquête sans attribution compensatoire.

Les comptes d’urgence sont contrôlés et testés. Examiner garde, approbation, avis d’usage, journalisation, revue après usage et renouvellement des secrets. Vérifier le fonctionnement en cas de panne de la plateforme d’identité normale. Un secret scellé ne sert à rien si les intervenants ne peuvent le récupérer; un secret partagé sans restriction crée une exposition.

## Revoir les identités non humaines et externes

Les comptes de service, identifiants API, identités de charge de travail et utilisateurs d’intégration peuvent avoir des accès persistants ou étendus. Chacun a un responsable, un but documenté, des permissions approuvées et un cycle de vie. Examiner stockage des secrets, renouvellement, interdiction de connexion interactive au besoin, surveillance et retrait lors de changement d’intégration.

Le compte partagé peut être techniquement nécessaire, mais l’absence de responsable et de revue crée une incertitude. Relier le compte à l’application, au processus et à l’équipe responsable. Vérifier si les journaux attribuent l’activité à une charge ou personne. Si plusieurs intégrations partagent l’identité, évaluer le moindre privilège et les conséquences d’enquête.

Les accès tiers sont autorisés pour un but et une période définis. Examiner intégration, authentification, supervision, sessions, retrait et fin du contrat. Une assurance fournisseur ne prouve pas que la configuration d’accès propre à l’organisation est correcte. Échantillonner des comptes et les comparer aux mandats actuels.

## Examiner les revues d’accès et la surveillance

La certification présente aux réviseurs des informations complètes et compréhensibles et demande une décision claire. Vérifier périmètre, fréquence, pouvoir du réviseur, contexte des rôles, comptes privilégiés et de service, exceptions et preuve de retrait. Une case cochée sans détails utiles sur l’identité ou les droits est une preuve faible.

Tester des décisions. Vérifier le retrait dans tous les systèmes et la responsabilité et date d’expiration ou réexamen des exceptions. Comparer les revues aux changements de rôle, départs, incidents et inventaires applicatifs. Suivre les exceptions ouvertes jusqu’aux décisions de direction.

La surveillance repère accès inhabituels, échecs de connexion, changements de privilège et abus. Évaluer événements collectés, règles d’alerte, responsables de réponse et enquêtes. Elle est proportionnée et respecte les exigences de confidentialité et de travail. Une alerte jamais triée n’est pas une détection efficace.

| Preuve IAM | Test d’audit | Lacune possible |
| --- | --- | --- |
| Dossiers d’arrivée, transfert, départ | Comparer date et changement d’accès | Le transfert conserve les anciens droits |
| Approbation et carte des rôles | Relier besoin aux droits réels | Approbation générale ou mal informée |
| Liste des comptes privilégiés | Examiner appartenance et activité | Partage empêchant l’attribution |
| Inventaire d’identités de service | Relier compte à responsable et charge | Identifiant persistant après changement |
| Preuve de certification | Tester décisions et retraits | Population incomplète présentée au réviseur |

## Conclure sur le risque d’accès

Pour l’employé des finances, comparer les droits de paiement aux tâches actuelles et vérifier si le transfert devait déclencher leur retrait. Pour le compte d’intégration, déterminer si responsabilité, périmètre et surveillance conviennent. Évaluer conception et fonctionnement. Ne pas conclure à un excès sur le seul nom technique du rôle : établir les capacités réelles et le contexte métier.

Le constat précise comptes ou population, faiblesse du processus et conséquence métier possible. Les recommandations peuvent porter sur la rapidité des transferts, l’exhaustivité de la certification, la responsabilité des identités non humaines ou la surveillance privilégiée. Le suivi vérifie les changements réels et l’inclusion des comptes autres que ceux du personnel.

## Suivre un changement d’accès entre systèmes

Choisir un transfert, départ, demande privilégiée et changement d’identité de service récents. Comparer pour chacun la demande autorisée aux groupes d’annuaire, permissions applicatives, rôles infonuagiques et date de modification effective. Noter les retards et systèmes exigeant une action séparée. Un flux central peut marquer la demande terminée alors qu’un compte applicatif reste actif.

Pour le transfert financier, déterminer si les droits de paiement ont été retirés avant le début du nouveau poste. Vérifier si la certification affichait le changement et expliquait les permissions. Si la revue a eu lieu plus tard, examiner la surveillance compensatoire de l’intervalle. Indiquer durée et capacité avec précision, sans suggérer un abus non démontré.

:::exam-lens Tester le cycle d’identité et les droits effectifs
Évaluer l’exhaustivité de la population, l’approbation, le moindre privilège, l’authentification, les comptes privilégiés et non humains, les revues et la surveillance. La gouvernance réussit lorsque les droits actuels correspondent à un besoin documenté et que les changements sont prouvés.
:::
