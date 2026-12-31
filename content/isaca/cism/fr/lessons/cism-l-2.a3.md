---
id: cism-l-2.a3
exam: cism
lang: fr
title: Évaluer le risque informationnel dans un contexte métier cohérent
summary: Utiliser les actifs, scénarios, impacts, vraisemblances et hypothèses pour éclairer les décisions de risque.
---

## Partir d’une décision définie

L’évaluation des risques soutient une décision. Une équipe peut devoir choisir le premier service à améliorer, décider du lancement d’un changement ou déterminer si un contrôle réduit suffisamment l’exposition pour que le propriétaire accepte le risque restant. Sans objectif décisionnel, l’évaluation peut devenir un ensemble de notes sans utilité claire pour la gestion.

Le comité de l’hôpital doit prioriser les traitements. Il ne suffit pas de placer trois systèmes sur une carte thermique. Le portail peut influer sur l’accès des patients, le système de paie sur la rémunération du personnel et le service d’imagerie sur les décisions cliniques. Les conséquences métier diffèrent. Les propriétaires expliquent les effets d’une interruption ou d’une compromission sur les services, les personnes, les obligations juridiques et les options de reprise.

Définissez le périmètre et l’horizon temporel. Identifiez les systèmes, processus métier, informations, interfaces, emplacements et dépendances inclus. Indiquez les exclusions. Précisez si l’évaluation concerne les opérations actuelles, un changement planifié ou un scénario de menace futur. Deux équipes ne peuvent comparer équitablement leurs résultats si l’une évalue un service entier et l’autre un seul serveur.

## Construire un scénario de risque

Un scénario décrit un événement ou une situation, les actifs ou processus touchés et les conséquences pour l’organisation. Il doit être assez précis pour être analysé. « Cyberattaque » est trop général. « Un attaquant utilise une identité d’assistance compromise pour modifier la configuration du portail, retarder l’accès des patients et exposer leurs dossiers » donne aux responsables un parcours à examiner.

Identifiez les sources de menace et événements pertinents, les vulnérabilités ou situations, les contrôles existants et les effets probables. Ne supposez pas qu’une menace devient un incident simplement parce qu’elle existe. Examinez l’exposition de l’organisation et la capacité des mesures actuelles à prévenir ou détecter l’événement et en réduire l’impact. Notez les dépendances comme les services d’identité, les fournisseurs, les réseaux et les procédures du personnel.

Pour le service d’imagerie, un scénario peut combiner une défaillance de stockage et une procédure de reprise non testée. Un autre peut concerner la modification non autorisée d’un flux de travail d’imagerie. Ces scénarios exigent des contrôles et des propriétaires métier différents. Les réunir dans une note élevée rend l’attribution des actions plus difficile.

## Estimer vraisemblance et impact en exposant les hypothèses

La vraisemblance et l’impact sont des estimations. Une méthode définit ses échelles et les preuves requises. La vraisemblance peut tenir compte des capacités de la menace, de l’exposition, de la fréquence et du fonctionnement des contrôles. L’impact peut inclure les soins, les retards opérationnels, les pertes financières, les conséquences juridiques, la confiance des clients ou la sécurité. N’utilisez pas une échelle numérique sans expliquer le sens de chaque niveau.

| Dimension | Questions au propriétaire du service | Exemple de preuve |
| --- | --- | --- |
| Menace et exposition | Le parcours est-il accessible, utilisé ou contrôlé par une partie externe ? | Architecture, journaux d’accès, frontière fournisseur |
| Vulnérabilité | Quelle situation permet le scénario ? | Résultats de tests, configuration, revue du processus |
| Contrôles existants | Qu’est-ce qui réduit la probabilité ou la conséquence ? | Dossiers d’exploitation, échantillons d’alertes, tests de reprise |
| Impact | Quels résultats métier peuvent être touchés ? | Analyse du propriétaire de processus, dépendances du service |
| Incertitude | Quelles hypothèses ne sont pas vérifiées ? | Preuves manquantes, déclarations de propriétaires, limites des tests |

Appliquez des critères cohérents aux services, sans imposer des hypothèses de risque identiques. Une méthode commune facilite la comparaison, mais n’efface pas le contexte métier. L’hôpital peut partager une échelle d’impact tout en expliquant pourquoi la disponibilité de l’imagerie affecte les opérations cliniques différemment du traitement des salaires.

Évitez la fausse précision. Si les preuves ne justifient pas une probabilité précise, utilisez les catégories qualitatives définies par l’organisation et indiquez le niveau de confiance. Un score de 17 n’est pas plus exact que « élevé » si les données sont supposées. Expliquez le fondement, la source, la date et l’incertitude. Une analyse de sensibilité peut montrer comment la décision évolue si une hypothèse change.

## Évaluer les contrôles et le risque résiduel

Évaluez les contrôles par rapport au scénario. Un contrôle peut réduire la probabilité, l’impact ou les deux. Son existence ne prouve pas son efficacité. Vérifiez qu’il est conçu pour le parcours concerné, mis en œuvre dans tout le périmètre annoncé et exploité comme prévu. Séparez les preuves de contrôle des conclusions sur le risque.

Pour le portail, l’authentification multifacteur peut réduire certains parcours de compromission de compte. Elle ne traite pas à elle seule la disponibilité du service, les modifications de configuration privilégiées ni les accès du fournisseur. Pour l’imagerie, un travail de sauvegarde ne démontre pas que le service peut être restauré dans le délai requis par le métier. Reliez chaque mesure de protection au scénario et repérez les lacunes de couverture.

Le risque résiduel est ce qui reste après prise en compte des contrôles actuels. Comparez-le à l’appétit et à la tolérance au risque de l’organisation. Le propriétaire du risque choisit de l’accepter ou de le traiter. L’analyste de sécurité soutient la décision avec des preuves et des options. La note d’évaluation n’est pas une approbation ou un rejet automatique.

## Comparer et prioriser sans cacher l’incertitude

La priorité tient compte de l’impact, de la vraisemblance, de l’urgence, des dépendances et des réponses disponibles. Un service à fort impact peut exiger une attention même si la vraisemblance est incertaine. Une échéance réglementaire connue influe sur le calendrier. Une faiblesse d’identité commune peut toucher plusieurs services. Expliquez pourquoi un élément passe avant un autre au lieu de vous appuyer uniquement sur une couleur.

Le comité peut examiner une vue de portefeuille indiquant le scénario, le service touché, les contrôles actuels, la note résiduelle, le niveau de confiance, le propriétaire et le traitement proposé. Incluez les dépendances afin de voir si une initiative réduit plusieurs risques ou crée un goulot d’étranglement. Si les équipes utilisent des méthodes incohérentes, normalisez les données avant de comparer les notes. Ne faites pas la moyenne de scores incompatibles pour produire une valeur d’entreprise trompeuse.

Examinez le coût du retard et celui du traitement. Certaines mesures réduisent rapidement l’exposition pendant la préparation d’une refonte plus large. D’autres sont inefficaces si elles ne traitent pas la cause première. Une mesure provisoire a un propriétaire et une date de revue. Le registre de risques montre la réponse provisoire et l’état cible.

## Valider auprès des propriétaires et avec les preuves

L’évaluation des risques n’est pas une simple feuille de calcul. Confirmez le scénario et l’impact avec les personnes qui exploitent le service. Demandez si la cartographie est à jour, si le contrôle fonctionne lors d’une défaillance réaliste et si la conséquence correspond aux priorités métier. Le propriétaire du système connaît les dépendances techniques, tandis qu’un responsable clinique comprend l’impact sur le service. Les deux points de vue comptent.

Résolvez les désaccords en examinant les preuves et les définitions. Si une équipe qualifie un événement de « peu probable » parce qu’aucun incident n’a été signalé, vérifiez la fiabilité de la détection et du signalement. Si une autre lui attribue une gravité extrême sur la base du pire cas hypothétique, vérifiez la plausibilité du scénario et des hypothèses d’impact. Il faut une évaluation étayée, pas un consensus forcé.

Consignez l’évolution des hypothèses. Si un test de restauration échoue, mettez à jour l’analyse du contrôle. Si l’hôpital ajoute un site d’imagerie, révisez le périmètre. Si un fournisseur modifie les accès d’assistance, réévaluez cette frontière. L’évaluation doit être réexaminée lorsque ses faits changent, pas seulement une fois par an.

## Rendre compte pour permettre une décision

Un rapport de risque doit être assez concis pour être utilisé par les dirigeants. Présentez le scénario métier, les services touchés, les preuves, l’incertitude, les lacunes de contrôle, les options, le propriétaire et la décision requise. Définissez les sigles et évitez les détails techniques qui ne changent pas le choix. Gardez les preuves détaillées à disposition des personnes qui en ont besoin.

Séparez l’exposition de l’état d’avancement des actions. « Correction achevée à 80 % » ne dit pas grand-chose du risque résiduel si le travail restant porte sur le parcours principal. Signalez si l’objectif du contrôle est atteint et quelles preuves soutiennent cette conclusion. Si un risque dépasse l’autorité déléguée, indiquez qui doit décider et à quelle échéance.

## Appliquer la perspective de l’examen

Pour évaluer un risque, commencez par le contexte et un scénario précis. Identifiez les actifs, menaces, vulnérabilités, contrôles, impacts et hypothèses. Appliquez des critères cohérents, validez auprès des propriétaires et exposez l’incertitude. Comparez ensuite le risque résiduel à l’appétit pour le risque et transmettez la décision au bon propriétaire.

L’évaluation la plus utile explique pourquoi le risque compte et quelles actions sont possibles. Une carte thermique, un nombre de résultats de scanner ou un score sans contexte ne remplace pas un scénario clair et une décision attribuée. Ne revendiquez pas une précision supérieure à celle des preuves.

:::brief Réunion de priorisation
Le comité reçoit trois scénarios propres aux services avec des définitions de notation communes. La reprise de l’imagerie reçoit le premier financement car le test de restauration a échoué et la dépendance clinique est élevée. Le portail conserve une mesure provisoire surveillée pendant la refonte de son parcours d’identité. Chaque propriétaire a un déclencheur de revue lié à de nouvelles preuves.
:::
