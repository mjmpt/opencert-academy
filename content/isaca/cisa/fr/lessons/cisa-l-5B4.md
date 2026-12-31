---
id: cisa-l-5B4
exam: cisa
lang: fr
title: Évaluer les outils et opérations de surveillance de sécurité
summary: La console reçoit les événements des serveurs essentiels, mais les journaux d’identité sont retardés et aucun responsable
  de la file d’alertes n’est désigné pour les fins de semaine.
---
:::brief Scénario opérationnel
La console reçoit les événements des serveurs essentiels, mais les journaux d’identité arrivent en retard et la file d’alertes n’a aucun responsable désigné pour les fins de semaine. La direction affirme que la surveillance est centralisée, mais les analystes ne peuvent relier fiablement les authentifications aux changements serveur.
:::

## Définir les résultats de surveillance

La surveillance recueille et évalue des informations afin de repérer une activité suspecte, un échec de contrôle ou une situation exigeant une réponse. Elle doit appuyer des décisions rapides et exactes. Les outils agrègent événements, corrèlent signaux et créent alertes, mais qualité des données, responsabilités, cas d’usage et procédures déterminent son efficacité.

Commencer par les actifs critiques, menaces, objectifs de contrôle et scénarios d’incident. Définir ce qu’il faut détecter, le délai et le responsable de l’action. La surveillance de changements privilégiés peut nécessiter d’autres sources et escalades que la détection générale de logiciels malveillants. Le résultat attendu se relie au risque et à l’impact métier.

La console centralisée ne garantit pas la couverture. Les données d’identité sont tardives et ne se relient pas sûrement aux changements serveur. L’auditeur examine sources, heures, contexte d’identité, règles, responsabilité de file et dossiers de réponse.

## Évaluer les sources et la qualité des données

Inventorier les sources et les comparer à l’architecture, aux actifs, identités, applications, services infonuagiques, contrôles réseau, terminaux et fournisseurs. Repérer sources absentes ou périmées et systèmes sans événements attendus. La collecte échouée est surveillée et attribuée.

Examiner champs, heures, identifiants, gravité et conservation. Des heures et correspondances d’identité cohérentes aident à reconstituer les faits. Vérifier la synchronisation, les délais de réception et la perte de contexte pendant la normalisation. Comparer des journaux bruts à leur affichage central.

Protéger l’accès. Les données de surveillance peuvent contenir renseignements opérationnels ou personnels sensibles. Examiner les personnes autorisées à consulter, modifier, exporter ou supprimer les événements, les traces administratives et les durées utiles aux enquêtes. La plateforme de journalisation est elle-même une cible importante.

## Évaluer les cas de détection et alertes

Un cas de détection définit comportement ou condition, sources, logique, seuil, gravité, responsable et réponse. Examiner son adaptation aux menaces, à l’architecture et aux processus actuels. Une règle copiée peut créer du bruit ou manquer le comportement propre à l’organisation.

Inspecter changements, tests, réglages et approbations. Examiner le traitement des faux positifs et négatifs. Moins d’alertes peut refléter un meilleur réglage ou une détection affaiblie. Comparer les règles aux incidents, tests et commentaires des analystes.

La gravité oriente l’action sans remplacer le jugement. Examiner priorité, délais, escalade et couverture hors heures. La file de fin de semaine n’a pas de responsable. Déterminer si un fournisseur ou une équipe de garde prend le relais et tester la réception des alertes. Une file sans destinataire responsable n’est qu’un dépôt.

## Suivre les alertes dans l’enquête

Échantillonner des alertes de leur création à la clôture. Vérifier accusé, triage, preuves, escalade, confinement, décision et leçons. La raison de clôture est documentée et les récurrences ou tendances non résolues parviennent à la direction. Examiner les alertes rétrogradées ou supprimées.

Les analystes ont besoin de contexte et de pouvoir d’agir. Examiner guides, compétences, effectifs, outils et frontières avec réponse aux incidents, opérations, confidentialité et fournisseurs. Déterminer s’ils peuvent isoler un appareil, désactiver un compte ou demander une intervention urgente et qui approuve une action perturbatrice.

Si les événements d’identité arrivent tard, tester l’effet sur l’enquête. Comparer heure source, ingestion et alerte. Vérifier si le système surveille sa propre santé d’ingestion. Déterminer les enquêtes incomplètes possibles et les preuves alternatives.

| Couche | Preuve | Test d’audit |
| --- | --- | --- |
| Sources | Inventaire, connecteurs, événements bruts | Les actifs critiques sont-ils représentés? |
| Intégrité | Heures, identifiants, accès | Les événements sont-ils fiables et corrélables? |
| Détection | Cas d’usage, réglages, tests | Les scénarios pertinents sont-ils couverts? |
| Opérations | File, garde, dossiers | Chaque alerte atteint-elle un responsable? |
| Amélioration | Tendances, leçons, règles | Les preuves font-elles évoluer la surveillance? |

## Évaluer les ententes de fournisseur

Si la surveillance est externalisée, examiner périmètre, heures, accès aux données, escalade, conservation, coopération et rapports. Déterminer les preuves accessibles directement et celles dépendant du fournisseur. Le client doit comprendre si les événements essentiels sont détectés et traités.

Comparer engagements contractuels à l’exploitation. Examiner alertes, délais, cas non résolus et accès fournisseur échantillonnés. Confirmer que l’organisation reçoit les informations à temps. Un rapport comptant les tickets ne prouve ni la collecte correcte ni l’efficacité des enquêtes.

## Formuler une conclusion

Évaluer couverture, qualité, détection, gestion des alertes, personnel, soutien fournisseur et amélioration. Ne pas juger par nombre d’outils ou d’alertes. Indiquer les tests réalisés et les preuves indisponibles.

Déterminer si le retard des journaux d’identité et l’absence de garde créent des lacunes de détection ou réponse. Les recommandations peuvent améliorer surveillance des sources, corrélation, responsabilités de garde et tests de parcours identité-serveur. Le suivi examine chronologies et dossiers réels.

## Tester la fiabilité du service de surveillance

La plateforme dépend elle-même de collecteurs, capacité de file, connexions, heure, stockage et bascule. Vérifier la détection d’une source qui cesse silencieusement d’émettre. Choisir un événement connu et le suivre de la source à la console, règle, file analyste et dossier. Comparer les délais aux besoins de réponse.

Examiner maintenance planifiée et lacunes d’ingestion. Une source peut être indisponible lors d’un changement autorisé, mais l’écart doit être visible puis corrigé. Vérifier les sources alternatives utilisées pendant la panne et la mention de preuves manquantes dans les conclusions. La disponibilité de la surveillance relève aussi de la continuité, car un incident peut coïncider avec une panne de plateforme.

Pour la file de fin de semaine, examiner rotation, contacts d’escalade, fournisseur et preuves d’accusé. Demander à l’analyste de garde comment une alerte grave lui parvient. Un rôle nommé dans une procédure ne suffit pas si le canal échoue ou si personne n’a le pouvoir d’agir. Un exercice peut tester la distribution sans créer une alerte de production incontrôlée.

## Examiner les effectifs et la charge des analystes

Examiner volume, effectifs, compétences, ancienneté, escalades et cas non attribués. Une équipe peut respecter les délais en fermant des alertes faibles tandis que les enquêtes complexes attendent. Échantillonner des cas ouverts et fermés, comparer gravité et traitement et demander comment les priorités sont gérées. La direction doit savoir si la charge menace l’examen rapide.

:::exam-lens Suivre l’événement de la source à l’action
Évaluer exhaustivité, intégrité, cas de détection, responsabilité, enquête, escalade et amélioration. La collecte centralisée n’est utile que si elle permet des décisions rapides.
:::
