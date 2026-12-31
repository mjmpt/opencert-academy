---
id: cisa-l-4A1
exam: cisa
lang: fr
title: Cartographier les composants d’un service informatique
summary: Une entreprise de distribution subit des retards de commandes intermittents. L’équipe applicative déclare son logiciel
  disponible et l’équipe réseau ne signale aucune panne. Le service dépend de serveurs, de stockage infonuagique, de l’identité,
  de liaisons réseau, de bases de données et d’une interface transporteur.
---
:::brief Scénario opérationnel
Une entreprise de distribution subit des retards de commandes intermittents. L’équipe applicative déclare son logiciel disponible et l’équipe réseau ne signale aucune panne. Le service dépend de serveurs, de stockage infonuagique, de l’identité, de liaisons réseau, de bases de données et d’une interface transporteur.
:::

## Un service ne se limite pas à son application

Les composants informatiques comprennent le matériel, les logiciels, les réseaux, les données, services infonuagiques, systèmes d’identité, interfaces, installations et personnes qui les exploitent. Un service métier combine plusieurs de ces composants. Examiner seulement l’application peut faire manquer la source d’un retard ou une lacune de contrôle dans une dépendance.

Le service de commandes repose sur des serveurs, le stockage, l’identité, la connectivité, une base de données et une interface transporteur. Chaque équipe déclare son composant disponible, mais les commandes sont retardées. L’auditeur cartographie le parcours de la demande client à l’exécution, identifie les responsables et examine les preuves aux frontières entre composants.

:::brief L’application fonctionne, mais les commandes sont bloquées
L’application répond correctement aux utilisateurs. Les commandes restent dans une file parce que l’interface transporteur répète l’envoi de messages en échec. Le problème traverse les frontières des applications, réseaux et fournisseurs. L’audit détermine qui surveille la file, comment les messages sont rapprochés et si les rapports de niveau de service rendent visible l’effet métier.
:::

## Définir la frontière du service

Partir du résultat métier et remonter la technologie qui le soutient. Identifier utilisateurs, processus, applications, infrastructure, données, fournisseurs et connexions externes. Inclure les composants susceptibles d’affecter la confidentialité, l’intégrité ou la disponibilité, même s’ils appartiennent à une autre équipe.

S’appuyer sur les inventaires, architectures, contrats, schémas opérationnels, chemins réseau et entretiens. Comparer les sources, car chacune peut être incomplète. Un achat peut révéler un abonnement infonuagique absent du catalogue applicatif. Un script local peut lancer un processus essentiel sans figurer dans l’architecture.

Pour chaque composant, relever le responsable, le rôle, l’emplacement, la criticité, les dépendances et l’état du soutien. Le responsable doit savoir comment le composant contribue au service et qui peut le modifier. Si l’organisation et le fournisseur se partagent les tâches, documenter la frontière et les preuves que chaque partie peut fournir.

## Comprendre les relations entre composants

Les composants échangent des données et dépendent les uns des autres. Un service d’authentification peut dépendre du DNS, de certificats, du réseau et d’un répertoire. Une base de données peut dépendre du stockage, des sauvegardes, de la surveillance et de la configuration du système d’exploitation. Même si chaque composant fonctionne seul, le service peut échouer à cause d’une relation mal maîtrisée.

Cartographier les interfaces importantes. Identifier l’origine et la destination, le protocole ou mode de transfert, le calendrier, le responsable des données, la validation, la gestion d’erreur et la surveillance. Déterminer si un transfert échoué est répété, mis en file, abandonné ou corrigé manuellement. Corroborer le schéma par des journaux ou une démonstration.

Examiner la concentration et les dépendances partagées. Plusieurs services critiques peuvent utiliser le même fournisseur d’identité, région infonuagique, transporteur réseau ou plateforme de base de données. Un composant très partagé peut élargir l’impact d’une panne ou d’un incident de sécurité. La direction doit en tenir compte dans les priorités et plans de reprise.

## Vérifier la configuration et la responsabilité des changements

La configuration influence la sécurité et le comportement du service. L’organisation doit connaître l’état approuvé, les personnes autorisées à le modifier et la façon de tester et surveiller les changements. Une étiquette d’actif ou un réglage fournisseur par défaut ne prouve pas que la configuration actuelle convient.

Choisir un composant critique et comparer son état de production à la documentation approuvée. Vérifier version, accès, capacité, surveillance et paramètres de sécurité pertinents. Examiner les écarts et confirmer leur approbation. Pour un composant géré par un fournisseur, déterminer ce que l’organisation peut inspecter directement et quelles preuves d’assurance elle reçoit.

Les responsabilités de changement doivent être claires aux frontières. Un transporteur peut modifier le routage, alors que l’organisation contrôle la configuration de son interface. Un changement fournisseur peut toucher le système du client même si celui-ci ne l’a pas demandé. Les contrats et procédures doivent définir avis, tests et responsabilités de réponse.

| Composant | Dépendance du service | Preuve d’audit |
| --- | --- | --- |
| Application | Applique les règles et crée les commandes | Version, configuration, journaux de transaction |
| Identité | Authentifie le personnel et les comptes de service | Rôles, événements d’accès, revue d’exception |
| Base de données | Stocke les commandes et changements d’état | Schéma, accès, contrôles d’intégrité, sauvegardes |
| Réseau | Relie les utilisateurs et services dépendants | Cartographie, surveillance, capacité et incidents |
| Interface fournisseur | Transmet les commandes au transporteur | Contrat, journaux de messages, rapprochement de file |
| Personnel d’exploitation | Surveille et résout les exceptions | Guides, tickets, responsabilités et escalades |

## Évaluer le soutien, la capacité et le cycle de vie

Les composants nécessitent du soutien, des compétences, une capacité disponible et de la maintenance. Repérer le matériel ou logiciel non pris en charge, les contrats qui expirent, les limites de ressources et les dépendances à des spécialistes. Un composant ancien n’est pas automatiquement défaillant, mais ses risques et son traitement prévu doivent être compris.

Les mesures de capacité doivent refléter le service. Une utilisation moyenne du serveur peut masquer une file croissante ou une pointe de demande. Examiner volume de transactions, temps de réponse, croissance du stockage, arriéré d’interface et périodes métier. Vérifier si les seuils déclenchent une action et si les prévisions incluent les nouveaux projets.

Les ententes de soutien précisent qui répond, comment acheminer les incidents et quelles informations sont disponibles. Si l’exploitation dépend d’un employé ou fournisseur unique, évaluer la continuité. Les guides doivent refléter l’architecture actuelle et les dépendances de reprise.

## Évaluer la sécurité des composants dans leur contexte

Les contrôles de sécurité s’appliquent à l’ensemble des composants. Les accès, configurations, journaux, correctifs, protections physiques et réseau doivent correspondre aux risques. Une interface d’administration exposée ou un compte de service partagé peut affaiblir une application sécurisée. Une base de données renforcée reste vulnérable si les sauvegardes sont largement accessibles.

Adopter une approche fondée sur le risque. Repérer les données sensibles et fonctions critiques, puis examiner les composants qui les stockent, traitent, transmettent ou administrent. Vérifier que les journaux couvrent les événements importants et parviennent à un responsable. La surveillance doit franchir les frontières internes et fournisseur pour permettre la corrélation.

Ne pas supposer qu’un composant est sûr parce qu’il est infonuagique, virtualisé ou géré par un spécialiste. Déterminer sa configuration et la répartition des responsabilités. L’organisation doit conserver assez d’information pour comprendre les risques et répondre aux incidents.

## Examiner les retards de commandes

L’auditeur cartographie le parcours de la saisie à la confirmation du transporteur. L’équipe examine les journaux applicatifs, mesures de file, événements réseau, état de base de données et tickets fournisseur. Elle découvre que l’application crée les messages, que le service d’intégration répète les envois échoués et que l’exploitation ne reçoit aucune alerte lorsque l’ancienneté de la file dépasse le seuil métier.

Le constat vise le manque de surveillance et de rapprochement à l’interface. Il ne prétend pas que tous les composants applicatifs ont échoué. L’audit peut recommander un responsable, un seuil de file, une procédure d’exception et une mesure de service de bout en bout. Le suivi vérifie qu’un message échoué déclenche rapidement une alerte et que le rapprochement repère les commandes manquantes.

## Ce que cet objectif évalue

Rechercher une frontière complète, des responsables de composants, dépendances, interfaces, configurations, capacité et soutien. La meilleure réponse suit le résultat métier entre composants plutôt que de s’en remettre au rapport d’une seule équipe.

:::exam-lens Suivre le service à travers ses frontières
Choisir l’action qui cartographie les composants et interfaces derrière le processus métier, puis teste les responsabilités et preuves aux points de dépendance. La disponibilité isolée d’un composant ne prouve pas que le service de bout en bout fonctionne.
:::
