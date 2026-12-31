---
id: cisa-l-2A4
exam: cisa
lang: fr
title: Utiliser l’architecture d’entreprise pour évaluer l’alignement et le risque
summary: Un réseau régional de santé regroupe ses applications patient. Plusieurs sites gardent des identités distinctes,
  des flux de données en double et des rapports locaux. L’audit évalue l’architecture cible et la maîtrise des changements.
---
:::brief Scénario opérationnel
Un réseau régional de santé regroupe ses applications patient. Plusieurs sites ont des identités distinctes, des flux en double et des outils de rapport locaux. L’audit détermine si l’architecture cible soutient les objectifs métier et les changements maîtrisés.
:::

## L’architecture modélise le soutien technologique à l’entreprise

L’architecture d’entreprise décrit les relations entre capacités métier, processus, information, applications, technologie et services externes. Elle aide à comprendre l’existant, planifier une cible et maîtriser la transition. Un modèle est utile s’il guide les décisions; des schémas que personne ne maintient ne constituent pas une surveillance efficace.

Les flux patients en double et identités locales peuvent créer des dossiers incohérents, des voies d’accès supplémentaires et des coûts. Vérifier la responsabilité du modèle, sa correspondance aux services réels et son soutien à l’accès patient fiable. Examiner aussi la prise en compte des risques et capacités d’exploitation dans l’approbation de la cible.

:::brief Le schéma cible omet un rapport local
Le schéma montre un portail et un service central d’identité. Un responsable de clinique indique que le personnel utilise un outil local de rapport avec une liste de comptes séparée. Rapprocher le schéma à l’inventaire, aux achats, identités et flux de données. L’omission peut signaler Shadow IT, gouvernance incomplète ou système légitime à ajouter.
:::

## Comparer l’état actuel et la cible

L’état actuel décrit systèmes, interfaces, responsables, données, fournisseurs et dépendances. L’état cible décrit les capacités et relations visées. Le plan de transition explique le passage. Comparer les trois. Une cible approuvée sans contrôles de migration sait où aller, mais ne maîtrise pas le trajet.

Valider l’état actuel au moyen d’inventaires, schémas réseau, contrats, catalogues applicatifs, plateformes d’identité et entretiens. Rechercher tableurs officieux, outils locaux, extractions et intégrations fournisseur. Un composant peut manquer parce que son responsable est inconnu ou qu’il n’est pas considéré stratégique, créant tout de même un risque.

La cible se relie aux objectifs métier. Pour accélérer l’accès clinique, identifier systèmes et flux concernés. Pour réduire les doublons, déterminer la source de référence et le rapprochement des données locales. Un diagramme technique n’indique pas toujours la responsabilité, les mesures ou l’acceptation du risque.

## Évaluer les décisions d’architecture

Consigner les décisions permet aux équipes d’expliquer les compromis et aux réviseurs de vérifier que les besoins métier, sécurité et exploitation ont été considérés. Les décisions importantes doivent rester accessibles après le départ des participants.

La gouvernance d’architecture définit les réviseurs, normes, exceptions et dossiers de décision. Les revues ont lieu aux moments utiles : investissement, conception, changement majeur et réévaluation périodique. Les changements mineurs ne nécessitent pas tous un comité; les seuils suivent le risque et les décisions courantes sont déléguées clairement.

Sélectionner une intégration majeure et suivre dossier métier, revue, sécurité, propriété des données, contrôles d’interface, approbation et surveillance. Vérifier les pouvoirs et compétences des réviseurs, ainsi que l’approbation des risques ouverts par une personne autorisée avec date de réexamen.

Les normes peuvent couvrir technologie, identité, échanges, disponibilité et soutien. Elles sont utiles si les équipes les connaissent et si les exceptions sont maîtrisées. Comparer des systèmes aux normes pertinentes. Pour un écart, examiner motif, protections, responsable, échéance et approbation.

## Examiner les relations de données et d’applications

L’architecture des données définit information importante, sources, responsabilité, déplacements et usages. L’architecture applicative relie systèmes et fonctions métier. L’architecture technologique décrit leurs plateformes. Ces vues se raccordent. Un changement d’identité ou stockage peut toucher de nombreuses applications.

Pour les dossiers patients, déterminer la source de référence pour identité, clinique et rapport. Suivre la propagation d’une correction. Si deux systèmes modifient le même dossier, examiner conflit, rapprochement et responsabilité. Pour un composant fournisseur, déterminer les éléments observables et les preuves remises.

Les interfaces méritent une attention particulière : un transfert peut omettre, dupliquer ou altérer des dossiers. Identifier source, destination, fréquence, erreurs, surveillance et rapprochement. Suivre un événement de la source à la cible. Un lien sur un schéma ne prouve pas l’intégrité.

| Vue d’architecture | Point d’audit | Preuve |
| --- | --- | --- |
| Capacité métier | La technologie soutient-elle le service voulu? | Stratégie, processus, mesures |
| Information | Responsabilité, qualité et circulation sont-elles comprises? | Catalogue, lignage, rapprochements |
| Application | Rôles et dépendances sont-ils connus? | Inventaire, interfaces, contrats |
| Technologie | Plateformes soutenues et maîtrisées? | Normes, configuration, cycle, capacité |
| Transition | Migrations et dépendances sont-elles gérées? | Feuille de route, approbations, tests, bascule |

## Évaluer le cycle de vie et la dette technique

Les choix d’architecture créent des responsabilités à long terme. Une plateforme peut approcher de sa fin de vie. Une solution locale répond vite, mais accroît coûts et risques futurs. Vérifier la compréhension de la dette technique, du soutien, des fournisseurs et des coûts de migration.

Examiner plans et exceptions. Repérer composants non soutenus, propriétaires des dates de migration et mesures proportionnées. Un système récent n’est pas automatiquement plus sûr. Une migration peut provoquer erreurs de conversion, lacunes d’accès ou panne; prévoir tests et retour.

L’architecture considère résilience et concentration. Plusieurs services peuvent dépendre du même fournisseur d’identité ou réseau. Déterminer si les revues considèrent reprise et capacité, pas seulement les fonctions livrées.

## Surveiller l’architecture en exploitation

Une revue périodique vérifie l’alignement continu. Règlements, acquisitions, demande, nuage, menaces et contrats peuvent changer la conception adéquate. La revue mène à une décision : maintenir, corriger, remplacer, isoler ou accepter le risque.

Les indicateurs ont des responsables : systèmes sans propriétaire, exceptions expirées, interfaces non revues, composants non soutenus ou sources de données dupliquées. Les valider et les relier aux actions. Un tableau de dette technique sans priorités ni ressources n’est pas une gouvernance.

## Examiner le réseau de santé

L’audit sélectionne une intégration d’identité patient. Il compare schémas, inventaires applicatifs, contrats et configurations, puis suit une modification d’un système source à l’identité centrale et aux rapports. Il vérifie rapprochement, exceptions, approbation et revue de sécurité et confidentialité.

Le schéma cible omet un outil de rapport local dont les comptes ne sont pas synchronisés. L’auditeur vérifie les données patient, utilisateurs, propriétaire et usages. Le constat précise l’exposition et preuves, sans prétendre qu’un seul écart rend tous les schémas inexacts.

## Évaluer les dépendances interentreprises

Les décisions tiennent compte des dépendances entre départements et fournisseurs. Un service clinique peut dépendre de l’identité centrale, d’un transporteur réseau et d’un composant de rapprochement patient fournisseur. Si chacun examine son composant, personne n’évalue le service complet. Identifier le responsable de coordination et la cohérence des contrats, procédures et surveillances. La carte montre modes d’échec et reprise. Tester la révocation d’un compte compromis dans les applications liées. Si un système conserve l’accès, le problème touche l’architecture et l’exploitation.

## Communiquer clairement les conclusions

Relier les lacunes aux objectifs et risques métier. Indiquer modèle et systèmes examinés, validation de l’état actuel et contrôles de transition testés. Distinguer schéma incomplet et échec de contrôle. Préciser données, service ou dépendance touchés et preuves de correction.

Les recommandations peuvent améliorer responsabilité, rapprochement d’inventaire, exceptions, surveillance d’interface ou cycle de vie, selon la gouvernance. L’audit ne conçoit pas chaque composant et ne devient pas responsable des décisions. La direction possède l’état cible et la réponse au risque.

## Ce que cet objectif évalue

Rechercher l’alignement des objectifs, architecture, systèmes, flux et transitions. Valider le modèle à partir des opérations. Considérer interfaces, propriétaires, exceptions et cycle de vie. Le schéma est une donnée d’audit, pas une preuve d’alignement.

:::exam-lens Tester l’architecture par un service réel
Choisir une réponse qui valide le modèle, suit une dépendance ou un flux essentiel et vérifie l’alignement des décisions. Ne pas conclure sur la seule base d’un schéma approuvé ou du nom d’un comité.
:::
