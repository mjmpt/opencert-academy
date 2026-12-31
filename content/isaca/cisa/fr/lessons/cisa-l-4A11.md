---
id: cisa-l-4A11
exam: cisa
lang: fr
title: Auditer l’administration et les contrôles des bases de données
summary: La base de facturation a de vastes accès administrateur et des dossiers de changement incohérents. Les rapports de
  fin de mois diffèrent parfois des totaux applicatifs.
---
:::brief Scénario opérationnel
La base de facturation a de vastes accès administrateur et des dossiers de changement incohérents. Les rapports de fin de mois diffèrent parfois des totaux applicatifs. L’équipe dit corriger les écarts manuellement, sans pouvoir présenter une piste de rapprochement uniforme.
:::

## Commencer par le service de données et ses responsables

La gestion des bases de données porte sur la plateforme, les structures de données, les pratiques d’exploitation et les personnes chargées de préserver des renseignements fiables et protégés. L’audit commence par le service métier qui dépend de la base. Le serveur peut paraître sain alors que l’application renvoie des résultats incomplets, qu’un traitement omet des dossiers ou qu’un opérateur privilégié modifie des données sans trace redevable.

Cartographier le service depuis la transaction utilisateur jusqu’aux données stockées et retour. Identifier application, moteur, hébergement, interfaces, traitements, extractions de rapports et dépendances de reprise. Confirmer qui est responsable des données, qui approuve les règles métier, qui administre la base et qui déploie les changements applicatifs. Les responsabilités peuvent être partagées entre équipes et fournisseurs. Relever les chevauchements et les cas où une personne peut demander, approuver, exécuter et vérifier un changement sensible.

Les totaux de fin de mois diffèrent. Ne pas supposer que la base seule est en cause. Suivre une transaction échantillonnée à travers la validation applicative, l’enregistrement en base, l’interface aval et le rapport. Établir la source faisant autorité pour chaque champ et le rapprochement attendu entre composants. L’objectif de contrôle devient alors vérifiable.

## Examiner l’architecture et la gouvernance de configuration

Vérifier que les instances et schémas sont inventoriés, classifiés et attribués. Une copie de développement inconnue peut contenir des données de production ou une configuration non soutenue. Comparer l’inventaire aux dossiers infonuagiques ou d’infrastructure, à l’architecture et aux connexions observées. Examiner l’approbation des bases nouvelles et le retrait des anciennes, y compris le traitement des données.

La gouvernance définit versions, paramètres, extensions, exposition réseau, authentification, intégration de sauvegarde et surveillance approuvés. Le paramètre sûr dépend du moteur, du besoin métier et des conseils fournisseur. Une référence générique ne prouve pas l’adéquation. Examiner un échantillon de configuration, le comparer à la référence et relier les écarts aux décisions de risque et protections compensatoires.

Les modifications de schémas, procédures stockées, index, options ou voies d’accès peuvent affecter confidentialité, intégrité, disponibilité et comportement applicatif. Vérifier si elles sont demandées, testées, approuvées, séparées de l’exécution en production et revues ensuite. Les urgences nécessitent une revue ultérieure. Comparer des tickets approuvés aux changements déployés et à l’historique de version. Un ticket fermé ne prouve pas que le bon artefact est arrivé sur la bonne instance.

## Tester les accès privilégiés et applicatifs

Établir la vue d’accès à partir des comptes natifs, groupes d’annuaire, identités de service, rôles applicatifs et outils d’administration. Comparer les accès aux fonctions et approbations des responsables. Une appartenance étendue au groupe administrateur peut masquer des privilèges inutiles, mais le nom d’un rôle ne décrit pas ses capacités réelles. Examiner les permissions effectives et l’activité de comptes à haut risque.

Séparer accès applicatif courant et administration de base. L’identité de l’application peut lire et modifier des dossiers définis sans disposer de droits de schéma. Les administrateurs peuvent avoir besoin de privilèges supplémentaires, mais leurs activités doivent être attribuables et contrôlées. Examiner comptes partagés ou inactifs, accès fournisseur, secrets de service, comptes d’urgence et enregistrement des sessions privilégiées.

Considérer tout le cycle : demande, approbation, attribution, revue périodique, changement de rôle, départ et accès d’urgence. Comparer les sources d’identité aux comptes et groupes de base. Vérifier la revue des exceptions et la propagation des retraits. Si le système ne permet pas une identité individuelle pour une tâche technique, rechercher des contrôles compensatoires d’attribution et de surveillance plutôt qu’accepter un compte intraçable sans analyse.

## Évaluer l’intégrité, les transactions et le rapprochement

L’intégrité dépend de la validation applicative, des contraintes, du traitement des transactions, des changements autorisés et des vérifications entre dossiers liés. Choisir des échantillons de traitement ordinaire et à fort impact. Suivre les pièces source jusqu’aux données applicatives et à l’état en base. Examiner les échecs, doublons, annulations et transactions partielles. Les exceptions ont un responsable, une échéance et une preuve de résolution.

Pour l’écart de facturation, comparer nombres et totaux aux étapes prévues. Déterminer si le rapport utilise un instantané, une réplique ou une extraction pouvant être en retard. Examiner les dossiers tardifs, corrections, arrondis et frontières horaires. Échantillonner les différences afin d’identifier une règle connue, une panne d’interface, un ajustement manuel ou une perte inexpliquée. Consigner population, critères et preuves pour permettre la reproduction du test.

Les journaux doivent répondre à la question métier. Un journal de base peut montrer une instruction ou un compte, mais il faut parfois le relier à une demande applicative, un changement approuvé ou une transaction. Vérifier la cohérence des heures, correspondances d’identité, exhaustivité, accès et conservation. Ne pas attribuer une action à une personne lorsque la trace identifie seulement un compte technique partagé.

## Évaluer la résilience et les pratiques d’exploitation

Examiner la sauvegarde et la reprise avec le responsable de service. Déterminer les données et configurations à restaurer, les dépendances et la validation d’un service restauré. La réussite d’un travail de sauvegarde ne prouve pas la possibilité de restaurer un état cohérent. Examiner les exercices, accès, contrôles d’intégrité, validations applicatives et suites données aux échecs.

La disponibilité dépend aussi de la capacité, réplication, maintenance, correctifs, surveillance et réponse aux incidents. Examiner les seuils et enquêtes de dégradation. Une réplique peut améliorer la continuité tout en reproduisant une corruption ou un changement non autorisé. Comprendre la fonction de chaque mécanisme et vérifier son fonctionnement.

Évaluer les procédures de correction directe en production. Une correction manuelle peut être justifiée si son motif, périmètre, revue indépendante, état avant et après et cohérence aval sont documentés. Des corrections répétées peuvent révéler un défaut applicatif ou de processus exigeant une analyse de cause.

## Formuler une conclusion défendable

L’auditeur combine conception et fonctionnement. Les entretiens expliquent les responsabilités, les exports montrent les accès et la configuration, les dossiers contrôlent les changements, les échantillons testent l’intégrité et les restaurations évaluent la reprise. Corroborer les affirmations importantes. Si la direction affirme une revue mensuelle des accès administrateurs, examiner la population, les exceptions et les suites.

Un constat utile précise condition, critère, cause étayée et effet métier. Ici, il peut relever des accès étendus et des changements mal reliés, susceptibles de rendre les modifications de facturation difficiles à examiner. La recommandation vise conception des rôles, revue indépendante et traçabilité. Distinguer erreurs confirmées et faiblesse créant une exposition.

:::exam-lens Suivre le cycle de vie des données
Évaluer responsabilités, configuration, accès, changements, intégrité des transactions, exploitation et reprise. Une preuve solide relie l’événement métier à une activité autorisée et confirme que les données restent complètes et utilisables.
:::
