---
id: cism-l-1.b2
exam: cism
lang: fr
title: Aligner les décisions de sécurité sur l’architecture d’entreprise
summary: Utiliser les capacités métier, les dépendances et les frontières de confiance pour orienter l’architecture de sécurité dans une entreprise en évolution.
---

## Lire l’architecture comme une carte métier

L’architecture d’entreprise décrit les liens entre les capacités métier, l’information, les applications et la technologie. L’architecture de sécurité doit s’aligner sur cette vue d’ensemble. Elle explique comment l’organisation protège ces capacités et ces informations à travers les systèmes qui les soutiennent. Une conception de sécurité sans lien avec l’architecture d’entreprise peut manquer des dépendances, dupliquer les contrôles ou imposer une restriction qui bloque un processus nécessaire.

Le service d’exécution des commandes du détaillant ne se limite pas à une application infonuagique. Il dépend des identités, des événements de paiement, des interfaces fournisseurs, de la connectivité des entrepôts, des données d’inventaire et des communications avec les clients. La direction de la sécurité doit comprendre quelles capacités dépendent de chaque composant et les conséquences métier d’une défaillance. Le travail d’architecture part du résultat du service et de ses dépendances, pas d’un schéma de produits.

Demandez aux propriétaires métier de décrire les processus critiques et les interruptions acceptables. Demandez aux propriétaires de systèmes quelles informations sont traitées, quelles relations de confiance existent et quels services sont en amont ou en aval. Demandez aux équipes techniques où l’identité est vérifiée, où les données sont copiées et ce qui se passe lorsqu’une dépendance est indisponible. Ces points de vue forment une carte commune. Sans eux, les revues de sécurité ne testent souvent que les composants les plus faciles à voir.

## Relier les capacités métier aux systèmes et à l’information

Commencez par les capacités nécessaires à l’organisation, comme passer commande, valider le paiement, mettre à jour le stock et prévenir les clients. Reliez chaque capacité aux processus, aux personnes, aux applications, aux données et à l’infrastructure qui la soutiennent. Indiquez les services externes et les solutions manuelles de repli. Il ne s’agit pas de documenter chaque détail technique, mais de repérer les parcours critiques et les décisions de sécurité qui les touchent.

Pour chaque flux important, précisez quelles informations traversent une frontière, pourquoi elles sont nécessaires, qui peut y accéder et comment l’organisation vérifie le destinataire. Un événement de paiement peut circuler du service de commande à un prestataire de paiement, puis à un système de rapprochement. Chaque transmission a un propriétaire et un objectif. Si l’architecture indique seulement « intégration de paiement », les personnes chargées de la revue ne peuvent pas évaluer les accès, l’intégrité ou le comportement en cas de panne.

Utilisez des étiquettes cohérentes pour les systèmes et les données. Un schéma distingue la production des environnements de test, les données clients de la télémétrie opérationnelle et les services internes des points d’accès fournisseurs. Si la même étiquette désigne des choses différentes selon les équipes, le schéma induira en erreur. Associez un propriétaire et une date à chaque vue. L’architecture est un modèle de travail qui évolue avec l’entreprise.

## Identifier les frontières de confiance et les responsabilités de contrôle

Une frontière de confiance est un point où les hypothèses relatives à l’identité, au contrôle ou à la responsabilité changent. Il peut s’agir d’une interface de programmation accessible sur Internet, d’une connexion à un fournisseur, d’un plan d’administration distinct ou du passage entre le service du client et celui d’un prestataire. La conception de sécurité indique ce qui doit être vérifié à chaque frontière. Ne supposez pas qu’un emplacement réseau prouve qu’un utilisateur ou une charge de travail est autorisé.

Dans l’architecture du détaillant, les appareils d’entrepôt peuvent avoir des fonctions limitées tout en se connectant au service de commande. L’interface de programmation du fournisseur peut être exploitée hors du contrôle direct du détaillant. Un prestataire de paiement peut renvoyer des événements d’état qui influent sur l’exécution des commandes. L’architecture précise les identités des utilisateurs et des services, les données autorisées, les méthodes d’authentification, les contrôles d’intégrité, la surveillance et la gestion des défaillances. Les contrôles exacts dépendent du risque et de l’environnement, mais la décision doit être explicite.

Une frontière de responsabilité est aussi importante qu’une frontière technique. Le fournisseur infonuagique peut exploiter l’infrastructure, tandis que le détaillant configure les identités et les accès applicatifs. Le fournisseur peut sécuriser son point d’accès, tandis que le détaillant contrôle les données transmises. La description des responsabilités partagées doit être propre au service et au contrat. « Le fournisseur gère la sécurité » est trop vague pour orienter la mise en œuvre ou la revue.

| Question d’architecture | Pourquoi elle compte | Preuve à demander |
| --- | --- | --- |
| Quelle capacité métier dépend du composant ? | Établit l’impact et la priorité | Cartographie du service et confirmation du propriétaire métier |
| Que traverse chaque frontière ? | Révèle l’exposition et la protection requise | Flux de données avec objectif et classification |
| Quelle identité peut lancer l’action ? | Établit les hypothèses d’autorisation | Parcours d’identité utilisateur et de charge de travail |
| Qui exploite chaque mesure de protection ? | Évite les lacunes de responsabilité des contrôles | Matrice des responsabilités et conditions de service |
| Que se passe-t-il lorsqu’une dépendance échoue ? | Révèle la résilience et les solutions de repli dangereuses | Scénario de défaillance et conception de reprise |

## Comparer l’état actuel et l’état cible

Les décisions d’architecture interviennent souvent pendant une migration. Décrivez l’état actuel et ses dépendances et contrôles importants. Décrivez ensuite l’état cible et le parcours de transition. Un schéma cible seul peut masquer des risques temporaires. Une migration peut exécuter en parallèle les anciens et nouveaux services d’identité, copier des dossiers dans un environnement de préparation ou autoriser une connexion fournisseur provisoire.

Pour chaque transition, identifiez les mouvements de données, les accès, la journalisation, le retour arrière et les propriétaires des exceptions. Définissez l’expiration des parcours temporaires. Si une équipe ne peut pas respecter la conception cible avant le lancement, documentez la lacune et les options possibles. Une exception de sécurité a un propriétaire, une justification, des mesures de protection et un déclencheur de revue. Elle ne doit pas devenir une partie permanente et invisible de l’architecture cible.

Comparez les options aux résultats métier et aux contraintes. Un service centralisé peut améliorer la cohérence, mais créer un point de concentration. Un service régional distinct peut réduire la latence ou satisfaire une exigence de localisation, mais produire une couverture inégale des contrôles. Une intégration fournisseur peut alléger la charge interne, mais ajouter des dépendances et des besoins d’assurance. La direction de la sécurité expose ces compromis au décideur au lieu de déclarer une architecture universellement correcte.

## Utiliser l’architecture pour guider le choix des contrôles

L’architecture aide à placer les contrôles aux frontières qu’ils doivent protéger. Les contrôles d’identité se trouvent aux parcours d’accès pertinents. La protection des données suit l’information dans le stockage, le transfert et l’utilisation. La surveillance couvre les actions et dépendances critiques. Les mesures de résilience reflètent les modes de défaillance et de reprise d’un service métier. Évitez de choisir des contrôles dans un catalogue sans vérifier qu’ils traitent le risque réel.

Pour le service de commande, l’équipe suit une commande depuis la saisie par le client jusqu’à la confirmation du paiement, l’exécution en entrepôt et l’avis au client. À chaque étape, elle demande ce qui pourrait être modifié, exposé, retardé ou mal acheminé. Elle identifie les personnes qui peuvent apporter des changements d’administration. Elle détermine si les événements du fournisseur sont authentifiés et si des événements en double ou en retard peuvent créer des commandes erronées. Elle consigne les décisions de conception et les propriétaires. Cette analyse peut révéler un risque lié à la logique métier qu’un schéma réseau ne montre pas.

L’architecture de sécurité doit également respecter les normes de l’entreprise. Réutilisez les modèles approuvés lorsqu’ils conviennent. Si une nouvelle exigence rend un modèle inadapté, documentez le motif et transmettez l’exception à l’autorité compétente. Réutiliser ne signifie pas copier un contrôle sans vérifier les nouvelles données, les utilisateurs, les dépendances ou les menaces.

## Gouverner l’architecture dans la durée

Les changements importants déclenchent une revue d’architecture avant que les engagements deviennent difficiles à inverser. Les déclencheurs peuvent inclure une nouvelle capacité métier, une acquisition, un changement de fournisseur, une nouvelle catégorie d’information, une menace importante ou une modification des exigences juridiques. L’organisation définit qui lance la revue et quelles informations sont nécessaires. Les décisions d’architecture restent liées aux décisions de risque et aux approbations d’investissement.

Après la mise en service, comparez le service déployé à la vue approuvée. Échantillonnez les identités, les intégrations, les destinations de données et la journalisation réelles. Si la production diffère, déterminez si l’écart est approuvé, accidentel ou révélateur d’hypothèses de conception erronées. Mettez à jour les schémas et les dossiers de contrôle lorsque le changement est accepté. Une architecture obsolète peut rendre la réponse aux incidents et la planification future peu fiables.

Pendant un incident, la carte d’architecture aide à repérer les services touchés et les parties externes. Elle peut aussi montrer les dépendances de reprise. C’est une raison de maintenir une vue compacte et exacte au lieu de créer un schéma uniquement pour approuver un projet. Les propriétaires doivent pouvoir l’utiliser pour planifier les changements et gérer les interruptions.

## Appliquer la perspective de l’examen

Lorsqu’un scénario décrit une nouvelle technologie ou une migration, repérez la capacité métier, le flux de données, le parcours d’identité, la frontière de confiance et les dépendances externes. Déterminez ensuite si l’architecture de sécurité s’aligne sur l’architecture d’entreprise et si les propriétaires peuvent exploiter les contrôles choisis. Un schéma de boîtes ou une liste de fonctions fournisseur ne suffit pas.

Si l’architecture entre en conflit avec les besoins métier, clarifiez le résultat et présentez des options avec leurs effets sur le risque et les opérations. Si la conception change après approbation, réévaluez les hypothèses et mettez à jour les responsabilités de contrôle concernées. La meilleure réponse produit une décision d’architecture traçable, utilisable par les propriétaires métier et les opérateurs.

:::brief Revue d’architecture
Le détaillant ajoute une cartographie des parcours de commande, de paiement, d’entrepôt et de fournisseur. Chaque frontière possède un propriétaire désigné et un besoin de preuve. Le plan de migration inclut les parcours temporaires, les conditions de retour arrière et les dates de revue. Le comité de mise en production peut maintenant voir quels résultats de service dépendent de chaque décision de sécurité.
:::
