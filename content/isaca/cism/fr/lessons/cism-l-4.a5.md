---
id: cism-l-4.a5
exam: cism
lang: fr
title: Classer les incidents de manière cohérente et les transmettre à la bonne équipe
summary: Définir les catégories, critères de gravité, besoins de preuves et voies d’escalade que les équipes peuvent appliquer.
---

## Utiliser des catégories communes pour coordonner la réponse

La classification des incidents donne aux équipes un langage commun pour décrire les événements et les transmettre aux responsables d’action. Les catégories distinguent des activités comme l’accès non autorisé, les logiciels malveillants, l’exposition de données, l’interruption de service ou la violation de politique. La gravité décrit l’impact et l’urgence. Catégorie et gravité aident à définir propriétaires, escalade, communication et traitement des preuves.

Les deux équipes ont classé différemment le même schéma de connexion. Cela crée des réponses et rapports incohérents. Avant d’attribuer une faute, vérifiez si les deux équipes ont utilisé les mêmes preuves, le même contexte d’actif et les mêmes critères. Une alerte peu fiable peut rester un événement à surveiller. Une preuve de compromission de compte touchant un service critique peut exiger une coordination immédiate.

Le système de classification soutient les décisions. Si les étiquettes ne changent ni les personnes qui agissent, ni le délai, ni les informations collectées, elles ajoutent peut-être de la complexité sans valeur. Définissez l’objectif de chaque catégorie et niveau de gravité.

## Définir les critères de gravité

La gravité peut tenir compte de l’impact sur le service, de la sensibilité de l’information, de la population touchée, des privilèges, de l’activité de menace, de la durée et de la difficulté de reprise. L’organisation fixe des critères compréhensibles et utilisables. Le score d’un fournisseur peut éclairer l’analyse sans déterminer automatiquement la gravité.

Définissez des exemples et les limites entre niveaux. Une connexion soupçonnée depuis un emplacement inhabituel peut nécessiter une enquête. La compromission confirmée d’un compte privilégié peut déclencher l’intervention du responsable d’incident et du propriétaire du service. Une panne étendue peut exiger une action de continuité même sans activité malveillante confirmée. Les critères soutiennent la sécurité et la coordination métier.

| Critère | Questions à poser | Exemples de preuves |
| --- | --- | --- |
| Impact sur le service | Quel processus métier est touché ? | Rapport du propriétaire, état du service, arriéré de transactions |
| Exposition de l’information | Quelles données peuvent être consultées ou modifiées ? | Journaux d’accès, dossiers touchés, classification des données |
| Périmètre | Combien d’identités, systèmes ou utilisateurs sont concernés ? | Dossiers d’identité et d’actifs |
| Urgence | Le préjudice est-il en cours ou susceptible d’augmenter ? | Activité actuelle, persistance de l’attaquant, échéances |
| Confiance | Qu’est-ce qui est confirmé et qu’est-ce qui reste hypothétique ? | Télémétrie corrélée et notes d’enquête |

N’attendez pas une certitude parfaite avant d’escalader un événement crédible à fort impact. La classification peut évoluer avec les preuves. L’étiquette initiale peut être marquée provisoire. Conservez le motif d’un reclassement pour que les futurs réviseurs comprennent la décision.

## Créer un parcours d’acheminement clair

Pour chaque catégorie et gravité, identifiez le rôle destinataire, le délai de réponse, les renseignements requis et la voie d’escalade. Les analystes savent quels incidents exigent le propriétaire du service, le juridique, la vie privée, les communications ou la direction. Le plan prévoit un autre parcours si une équipe est indisponible.

Un système de tickets consigne l’heure, la source, l’actif touché, le comportement observé, la confiance, la gravité initiale, les actions et le propriétaire. Évitez les données sensibles inutiles. Reliez les alertes et incidents apparentés pour les analyser ensemble. Plusieurs événements de faible gravité peuvent révéler un problème plus large.

En cas de désaccord, utilisez le processus défini. Le responsable d’incident ou l’autorité désignée examine les preuves et applique les critères. Le désaccord ne doit pas retarder le confinement d’une menace crédible contre un service critique. Consignez la décision provisoire et réexaminez-la lorsque les faits évoluent.

## Distinguer événements, incidents et crises

Un événement est une occurrence observable. Un incident est un événement ou ensemble d’événements répondant aux critères d’intervention de l’organisation. Une crise peut exiger une coordination exécutive en raison d’un impact métier étendu. Les organisations peuvent utiliser d’autres termes ; elles les définissent donc.

Une alerte de sécurité peut être un faux positif, une anomalie bénigne ou une preuve d’incident. L’organisation prévoit une voie d’enquête sans appeler chaque alerte un incident majeur. Inversement, un événement qui touche la sécurité, des données sensibles ou une disponibilité critique peut exiger une escalade avant que le périmètre complet soit connu.

Ne confondez pas la classification avec les décisions de notification juridique. Un incident de gravité élevée ne déclenche pas forcément une obligation de déclaration donnée, et un événement plus limité peut atteindre un seuil contractuel. Les conseillers juridiques et de la vie privée évaluent les obligations applicables selon les faits et délais.

## Vérifier la cohérence et la qualité

Examinez un échantillon d’incidents classés dans différentes équipes. Comparez les étiquettes initiales, preuves, délais d’escalade et constats ultérieurs. Si les cas similaires sont traités différemment, déterminez si les critères manquent de clarté, si le personnel a besoin de pratique ou si le contexte système manquait.

Suivez les taux de reclassement, retards d’escalade et incidents sans champs requis. Ne traitez pas la baisse des incidents graves comme une amélioration automatique. Les équipes peuvent simplement les sous-classer. Associez les indicateurs à l’examen des dossiers et à l’impact métier.

Mettez la taxonomie à jour lorsque la technologie, les menaces ou obligations changent. Un nouveau service peut exiger une catégorie pour les fournisseurs ou les identités. Maintenez des noms et champs cohérents entre outils. Retirez les étiquettes périmées et informez le personnel des changements.

## Appliquer la perspective de l’examen

Lorsque les équipes classent différemment le même événement, établissez des critères communs fondés sur l’impact, le périmètre, l’urgence, les preuves et la confiance. Définissez qui peut changer la gravité et comment l’événement atteint les décideurs appropriés. Réexaminez la classification à mesure que les faits évoluent.

Une bonne réponse ne s’appuie pas uniquement sur un score fournisseur et n’attend pas une certitude complète avant d’escalader une activité crédible à fort impact. Elle sépare la catégorisation de la notification juridique et s’assure que l’acheminement mène à une action responsable.

:::brief Calibrage de classification
Le responsable de réponse examine les preuves des deux équipes, applique les critères communs et marque la gravité initiale comme provisoire. L’événement est transmis aux responsables identité et service. Une mise à jour ultérieure du périmètre modifie la catégorie, avec le motif et la voie de notification consignés.
:::

## Calibrer les catégories entre outils et régions

Les outils d’incident ont souvent des étiquettes par défaut différentes. Une plateforme peut nommer un événement « critique » alors que la taxonomie d’entreprise dit « élevé ». Faites correspondre les libellés locaux aux définitions communes et préservez la valeur source. L’organisation peut ainsi comparer les rapports sans prétendre que des échelles différentes ont le même sens.

Organisez des calibrages avec les analystes, propriétaires de service et responsables d’incident. Présentez un cas type et demandez à chaque groupe de le classer selon les critères écrits. Comparez les preuves utilisées. Si une définition dépend du nombre de clients, des privilèges ou du type de données, fournissez des exemples et des limites claires. Révisez la taxonomie si les équipes interprètent régulièrement une même règle différemment.

Vérifiez si la classification influe sur les obligations de déclaration. La gravité peut déclencher une escalade interne, mais la notification juridique ou contractuelle dépend souvent de faits précis. Le dossier d’incident transmet ces questions aux propriétaires qualifiés. La catégorie soutient la revue sans la remplacer.

## Consigner les décisions provisoires

La classification peut changer lorsque de nouvelles preuves apparaissent. Conservez la catégorie initiale, son auteur et le motif. Lorsque le responsable d’incident change la gravité, indiquez les faits modifiés et les actions d’escalade ou de communication qui en découlent. Cette trace d’audit utile aide les équipes à comprendre l’accélération ou le ralentissement de la réponse.

La taxonomie ne doit pas être si complexe que les intervenants doivent chercher un manuel pendant un événement rapide. Fournissez un petit ensemble de catégories principales et des critères clairs, avec des sous-catégories détaillées lorsqu’elles soutiennent l’analyse. Révisez la taxonomie avec ses utilisateurs, notamment les équipes régionales et les propriétaires de services.
