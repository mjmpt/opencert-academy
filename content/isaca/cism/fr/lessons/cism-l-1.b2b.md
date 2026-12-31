---
id: cism-l-1.b2b
exam: cism
lang: fr
title: Gouverner l’architecture pendant une acquisition et une transition
summary: Utiliser les décisions d’architecture pour révéler les risques hérités, clarifier les frontières cibles et gérer les conditions de transition.
---

## Traiter l’acquisition comme un changement d’architecture

Une acquisition modifie les frontières métier, la technologie, les personnes, les fournisseurs, les informations et l’autorité. La question d’architecture ne concerne pas seulement les connexions réseau. Les dirigeants comprennent les capacités à réunir, les services qui restent séparés et la gestion du risque pendant la transition.

Les entreprises logistiques utilisent des modèles d’identité différents. Une fusion rapide peut créer des comptes partagés, des accès en double ou des lacunes de désactivation. Les deux entreprises peuvent dépendre du même transporteur ou fournisseur infonuagique sans voir le risque de concentration. Les hypothèses de reprise peuvent diverger. Le plan de transition exige une vue actuelle de chaque environnement avant le choix de la cible.

Désignez des propriétaires d’architecture dans les deux organisations et un promoteur exécutif autorisé à régler les décisions transversales. Incluez les propriétaires des processus métier, la sécurité, l’exploitation des identités, l’infrastructure, le juridique, les achats et la continuité. Chaque rôle apporte des informations qu’une conception limitée au réseau manquerait.

## Construire un état actuel factuel

Inventoriez les capacités métier critiques et leurs systèmes. Identifiez les identités, dépôts de données, interfaces, fournisseurs, installations et dépendances de reprise. Consignez le propriétaire de chaque service et les obligations applicables. Si l’inventaire est incomplet, indiquez la lacune et priorisez la découverte des services à fort impact.

Utilisez des schémas de différents niveaux. Une vue exécutive montre les capacités métier et principales dépendances. Une vue d’architecture montre identités, flux de données et frontières de confiance. Une vue opérationnelle montre interfaces et séquences de reprise. Chaque vue a un périmètre, une date et un propriétaire. Évitez les schémas élégants qui omettent l’incertitude connue.

Pour les entreprises acquises, suivez une expédition de la saisie de commande au travail d’entrepôt, à la transmission au transporteur, à la facturation et à l’avis client. Notez les changements d’identité, les copies de données et les systèmes susceptibles d’interrompre le processus. Cela révèle quelle intégration prioriser et quoi laisser isolé jusqu’à ce que les contrôles soient prêts.

| Question sur l’état actuel | Preuve de transition |
| --- | --- |
| Quelle identité fait autorité pour chaque employé ? | Dossiers sources, inventaire de comptes, résultats de désactivation |
| Quel service dépend de chaque fournisseur ? | Cartographie des contrats et architecture des services |
| Où les données d’expédition sont-elles copiées ou conservées ? | Flux de données et inventaire des stockages |
| Quel parcours de reprise est partagé ? | Carte des dépendances et dossier d’exercice |
| Qui possède chaque exception ? | Droits de décision et registre de risques actuel |

## Définir la cible et les états de transition

L’architecture cible décrit l’état final souhaité. Les architectures de transition décrivent les états intermédiaires. La cible peut utiliser un service d’identité partagé avec une fédération contrôlée. La transition peut conserver temporairement les comptes locaux, des frontières de locataire séparées ou des copies de données. Chaque état de transition a des protections et une condition de sortie.

Ne vous servez pas de la cible pour ignorer le risque temporaire. Une migration de six mois peut laisser actif un système de comptes ancien. Identifiez les personnes qui réexaminent les accès, approuvent les exceptions, rapprochent les journaux et déclenchent les escalades. Indiquez la fin de la conception provisoire et qui peut approuver une prolongation.

Comparez les options de transition. Une connexion rapide offre une valeur métier, mais élargit les parcours d’attaque. Une connexion par étapes limite l’exposition, mais exige une double exploitation. Une séparation temporaire des services peut préserver le contrôle tout en ralentissant les échanges. Présentez au promoteur les effets sur le service, le coût, le risque et la possibilité de revenir en arrière.

## Gouverner les identités et accès pendant l’intégration

La migration d’identité est une décision métier et de sécurité. Déterminez comment faire correspondre les utilisateurs entre organisations, quels rôles sont équivalents et quels comptes doivent être supprimés. Ne fusionnez pas les comptes simplement parce que les noms ou adresses semblent identiques. Clarifiez d’abord la propriété et l’autorité.

Déployez les accès par étapes. Commencez par un groupe et des services limités. Confirmez authentification, autorisation, journalisation et reprise. Testez les événements d’arrivée, de mobilité et de départ dans les deux organisations. Gardez une voie de retour arrière si l’intégration crée des erreurs d’accès ou une interruption.

Les anciens comptes ont des propriétaires nommés et dates de revue. Les accès privilégiés sont séparés des accès ordinaires. Les employés externes et fournisseurs peuvent avoir des comptes dans les deux environnements. Alignez les dates de fin de contrat et les responsabilités de retrait des accès.

## Gouverner les fournisseurs et dépendances de résilience

Les acquisitions peuvent créer une concentration fournisseur cachée. Les entreprises peuvent utiliser le même hébergeur ou fournisseur d’identité selon des accords différents. Une défaillance chez ce fournisseur peut toucher davantage l’entreprise réunie que chacune auparavant. Cartographiez les fournisseurs critiques, tiers en aval, parcours de soutien et hypothèses de reprise.

Les clauses contractuelles peuvent être incompatibles. Un contrat peut imposer une voie de notification, un autre des exigences de preuve différentes. Les achats et le juridique examinent les changements. Les propriétaires métier décident si les conditions soutiennent l’architecture cible. La sécurité conseille sur le risque et les mesures.

Testez la reprise du service combiné. Un environnement de sauvegarde peut dépendre du service d’identité en migration. Un transporteur peut n’accepter que des adresses de l’ancien environnement. Exercez des transactions représentatives et vérifiez les transmissions opérationnelles avant de retirer l’ancien parcours.

## Consigner les décisions et déclencheurs de changement

Les décisions d’architecture indiquent le contexte, les options, contraintes, conséquences, propriétaires et approbations. Reliez-les aux évaluations de risque et plans d’investissement. Si une équipe déroge à la cible, consignez le motif et la condition de revue. Une exception non documentée peut devenir une architecture permanente.

Définissez les déclencheurs de réévaluation : nouveau fournisseur, changement de flux de données, incident d’accès, migration retardée, nouvelle exigence juridique ou échec de reprise. Transmettez ces signaux à des propriétaires capables d’agir. Maintenez l’architecture et l’inventaire à jour au fur et à mesure des transitions.

## Appliquer la perspective de l’examen

Lorsqu’une acquisition modifie l’architecture d’entreprise, cartographiez les capacités et dépendances actuelles avant de choisir les contrôles d’intégration. Définissez la cible et les états de transition, notamment les identités, données, fournisseurs et reprises. Désignez les propriétaires et gérez l’exposition temporaire par des mesures et conditions de sortie explicites.

Une bonne réponse ne relie pas les environnements uniquement pour accélérer une fusion. Elle séquence les changements selon les objectifs métier et le risque, valide les hypothèses et donne aux dirigeants un dossier de décision réutilisable.

:::brief Étape d’intégration
Le promoteur approuve la fédération pour un groupe limité de services, conserve les comptes privilégiés séparés pendant la première phase et exige un rapprochement des désactivations. Une transaction transporteur et un exercice de reprise doivent réussir avant le retrait de l’ancienne plateforme d’identité.
:::

## Gouverner les normes d’intégration et exceptions

Une entreprise peut définir des modèles pour la fédération d’identité, l’échange de données, la journalisation et la reprise. Ces modèles réduisent le travail de conception répétitif, mais les systèmes acquis ne peuvent pas toujours les respecter immédiatement. Le propriétaire de l’architecture distingue une exception de transition temporaire d’une conception cible permanente. Il consigne le service touché, le motif métier, les mesures, l’approbation et le déclencheur de revue.

Si un compte local doit rester pendant la migration, indiquez qui le révise, les accès qu’il garde et sa date de suppression. L’exception ne couvre pas les comptes sans rapport. Testez le processus de retrait avant de mettre l’ancien service d’identité hors service. Un dossier de transition renvoie à l’étape du projet qui met fin à l’exception.

Utilisez un forum de gouvernance pour régler les conflits entre rapidité métier et risque. Les participants examinent les options et conséquences. Le forum peut approuver un état provisoire dans les limites déléguées ou escalader à un dirigeant lorsque le risque dépasse un seuil. Conservez la décision et mettez les schémas à jour ensuite. La revue d’architecture est une pratique continue de gouvernance, pas une unique porte de projet.
