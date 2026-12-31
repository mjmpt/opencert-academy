---
id: cisa-l-4A8
exam: cisa
lang: fr
title: Maîtriser les changements, configurations et correctifs en exploitation
summary: Une banque déclare un correctif critique installé, mais son inventaire d’actifs est incomplet et un responsable signale
  une modification de configuration.
---
:::brief Scénario opérationnel
Une banque déclare un correctif critique installé, mais son inventaire d’actifs est incomplet et un responsable signale une modification de configuration.
:::

## Maîtriser l’état des systèmes de production

La gestion des changements régit les modifications des systèmes, configurations, services et processus d’exploitation. La gestion de configuration consigne les états approuvés et suit les écarts. La gestion des correctifs évalue et applique les mises à jour réparant des défauts ou vulnérabilités. Ces activités répondent à des questions distinctes : qu’est-ce qui a changé, quel état est approuvé et quelle mise à jour doit être appliquée?

La banque déclare un correctif critique installé, mais l’inventaire est incomplet et un responsable signale une modification. L’auditeur détermine les actifs concernés, les versions appliquées, l’autorisation des changements et la conformité de la production à la référence approuvée.

:::brief Le tableau des correctifs est vert, mais un serveur manque
Le tableau indique 98 % d’achèvement. Les deux pour cent restants comprennent un serveur exposé à Internet absent de l’inventaire. L’équipe ne sait pas si l’appareil a été retiré ou oublié. Il faut rapprocher les actifs et attribuer les exceptions avant de conclure que les correctifs sont installés.
:::

## Maintenir les références de configuration

Une référence consigne la configuration approuvée d’un système ou composant : versions, paramètres, rôles d’accès, services et dépendances pertinents. Elle a un responsable et est revue lors des changements système. La comparer à l’état réel de production au moyen de dossiers techniques fiables ou d’une surveillance de configuration.

Enquêter sur les écarts. Il peut s’agir d’exceptions approuvées, de changements urgents ou de dérives. Un écart n’est pas automatiquement un échec, mais doit avoir un motif, un responsable, une approbation et une évaluation du risque. Des différences inexpliquées affaiblissent la sécurité et compliquent la reprise.

Les dossiers de configuration soutiennent la réponse aux incidents et la gestion des correctifs. Sans connaissance des versions système et applicatives d’un appareil, l’organisation ne peut évaluer sûrement son exposition. Rapprocher l’inventaire aux outils de terminaux, journaux réseau, comptes infonuagiques et achats.

## Évaluer et approuver les changements

Une demande précise le but, les actifs touchés, le risque, les étapes, les tests, l’approbation et le retour arrière. La revue précède la mise en œuvre, sauf procédure d’urgence maîtrisée. L’approbateur doit comprendre l’impact métier et les dépendances.

La modification de configuration de la banque peut toucher le service sans faire partie du correctif. La retracer jusqu’à une demande et vérifier ses tests et son approbation. Examiner les personnes autorisées à modifier la production, l’attribution des journaux et le besoin de revue indépendante.

Les changements urgents sont limités au nécessaire et documentés. Une revue ultérieure vérifie la modification réelle, les preuves de test, l’impact et le besoin durable. Un paramètre temporaire ne doit pas devenir permanent sans évaluation.

| Processus | Question de contrôle | Preuve |
| --- | --- | --- |
| Inventaire | Tous les actifs pertinents sont-ils connus? | Inventaires rapprochés, découverte |
| Référence | L’état visé est-il approuvé? | Dossier de configuration, responsable et version |
| Changement | La modification a-t-elle été évaluée et autorisée? | Demande, risque, approbation, test |
| Correctif | La bonne mise à jour vise-t-elle le bon actif? | Applicabilité, journal de déploiement, version |
| Exception | Les retards et échecs sont-ils visibles et attribués? | Motif, mesure compensatoire, date de revue |
| Vérification | La production correspond-elle à l’état attendu? | Analyse, comparaison, test de service |

## Hiérarchiser les correctifs selon les risques

Un programme identifie les mises à jour applicables, évalue le risque, hiérarchise, teste, déploie et vérifie. La priorité peut dépendre de la gravité, de l’exposition, des exploits connus, de la criticité, des contrôles compensatoires et des contraintes d’exploitation. Un calendrier uniforme est simple à gérer, mais peut laisser un système exposé à haut risque sans traitement.

L’auditeur examine la détermination de l’applicabilité et des échéances. Un avis fournisseur peut concerner certaines versions seulement. Un résultat d’analyse doit être rapproché de la configuration de l’actif. Si une mise à jour ne peut être appliquée, consigner le motif, l’autorité d’acceptation, les protections et la date de réexamen.

Les tests sont proportionnés. Un service critique peut exiger une validation dans un environnement représentatif. Les résultats identifient la compilation, configuration, dépendances et défauts. La réussite sur une autre version ne suffit pas à autoriser le déploiement en production.

## Vérifier le déploiement et surveiller les exceptions

Les preuves identifient l’actif cible, le paquet ou la version, la date, l’opérateur ou l’automatisation et le résultat. Vérifier un échantillon de façon indépendante. Un tableau central peut indiquer une réussite si un appareil n’a pas communiqué ou si l’analyse ne voit pas un composant. Rapprocher les résultats aux versions réelles et à l’état de service.

Les actifs en échec, différés ou exclus nécessitent un suivi. Leur attribuer un responsable et une date. Vérifier si l’appareil est actif, s’il peut être isolé et si la surveillance compensatoire fonctionne. Les exceptions expirées sont escaladées, pas renouvelées silencieusement.

Surveiller la dérive de configuration et les changements non autorisés après le déploiement. Un correctif peut modifier les paramètres ou interrompre le service. Confirmer que le système reste dans la référence et que les responsables examinent les changements importants. Refaire les tests après une évolution majeure de configuration.

## Examiner le rapport de correctifs bancaire

L’auditeur rapproche la liste de correctifs à l’inventaire et à la découverte des terminaux. Il sélectionne un serveur critique et compare le paquet déclaré à sa version réelle. L’équipe examine la demande, les tests, le journal de déploiement et l’avis du responsable sur la configuration.

Le serveur manquant est actif et exposé à Internet. Le rapport indique que la population est incomplète et qu’un actif n’est pas vérifié, sans prétendre que les autres correctifs ont échoué. La réponse attribue un responsable, évalue l’exposition, applique une mise à jour ou protection autorisée et rapproche l’inventaire.

## Examiner les mesures et leur dénominateur

Les rapports présentent la population applicable, l’état d’installation, l’ancienneté, la gravité et les exceptions. Un pourcentage élevé peut cacher quelques systèmes exposés importants. Vérifier la construction du dénominateur, l’inclusion des appareils sans communication et le classement des actifs sans analyse comme inconnus, pas conformes. Suivre les exceptions par responsable et ancienneté. Les dirigeants ont besoin d’informations pour prioriser les risques et vérifier la résolution des retards.

## Confirmer que les exceptions restent temporaires

Une mise à jour différée a un motif documenté, une mesure compensatoire, un responsable redevable et une date de revue. Réévaluer la décision après tout changement d’exposition, d’information sur les exploits, d’usage système ou de situation métier. Si l’isolation protège temporairement un appareil, vérifier qu’elle est surveillée et ne peut pas être contournée par une autre interface. L’exception se clôt à l’installation, au retrait de l’actif ou lorsqu’une décision autorisée remplace le traitement prévu.

## Ce que cet objectif évalue

Rechercher un périmètre d’actifs exact, des références approuvées, des changements contrôlés, des correctifs hiérarchisés selon le risque, un déploiement vérifié et des exceptions gérées. Un pourcentage n’est pas fiable si la population est incomplète.

:::exam-lens Vérifier l’actif et son état réel
Choisir l’action qui rapproche la population, vérifie le changement autorisé et la version installée et suit les exceptions. Un rapport vert n’est utile que si son périmètre et ses données sont fiables.
:::
