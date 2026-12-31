---
id: cisa-l-3B2
exam: cisa
lang: fr
title: Maîtriser la configuration et la livraison en production
summary: Une banque prévoit de déployer une mise à jour de son service de prêts. La version testée a réussi, mais le paquet
  de livraison a été recompilé après un changement de dépendance et la fiche de configuration n’a pas été mise à jour.
---
:::brief Scénario opérationnel
Une banque prévoit de déployer une mise à jour de son service de prêts. La version testée a réussi, mais le paquet de livraison a été recompilé après un changement de dépendance et la fiche de configuration n’a pas été mise à jour.
:::

## Une livraison est une modification maîtrisée d’une configuration connue

La gestion des configurations et des livraisons maintient un lien fiable entre les exigences approuvées, les composants du système, les changements testés et l’état de production. Une référence de configuration consigne le point de départ approuvé. La gestion des changements évalue et autorise les modifications proposées. La gestion des livraisons coordonne l’empaquetage, les tests, le déploiement, les communications et le retour arrière.

Le paquet de la banque a été recompilé après un changement de dépendance. Le résultat de test antérieur peut ne plus s’appliquer au nouvel artefact. L’auditeur détermine ce qui a changé, qui l’a approuvé, si les tests concernés ont été répétés et si la configuration de production correspondra au paquet autorisé.

:::brief L’empreinte de livraison ne correspond pas au dossier de test
L’environnement de test a utilisé un paquet, alors que la production doit recevoir un paquet avec un identifiant de compilation différent. Le développeur affirme que seul un composant logiciel a été mis à jour. Le responsable de livraison vérifie le changement de dépendance, en évalue l’impact et exige des tests appropriés avant le déploiement. Une explication ne remplace pas une preuve de version.
:::

## Maintenir une référence connue

Une référence identifie la configuration approuvée d’un système ou d’un composant à un moment donné. Elle peut couvrir les versions logicielles, paramètres, dépendances, interfaces, rôles d’accès et infrastructures. L’organisation doit désigner son responsable, expliquer son approbation et préciser comment détecter les écarts.

Les références doivent refléter la production. Un document de configuration standard ne montre pas nécessairement ce qui est réellement déployé. Comparer les paramètres approuvés aux dossiers système, dépôts de configuration, artefacts de déploiement et outils de surveillance. Examiner les différences. Certaines peuvent être des exceptions autorisées, d’autres un écart ou un changement non documenté.

Les éléments de configuration doivent avoir des identifiants et des relations. Une livraison peut dépendre d’un schéma de base de données, d’une image de système d’exploitation, d’une bibliothèque tierce et de paramètres de fonction. Si l’équipe ne peut identifier les composants d’une livraison, elle ne peut déterminer sûrement l’effet d’un changement ni reproduire la compilation.

## Évaluer et autoriser les changements proposés

Les demandes de changement doivent décrire le motif, le périmètre, les composants touchés, le risque, le plan de test, les étapes de mise en œuvre, le retour arrière et les approbations. Le réviseur évalue les impacts métier, de sécurité, de confidentialité, de capacité, de compatibilité et de dépendances. L’approbation précède la mise en œuvre, sauf procédure d’urgence définie.

La mise à jour de bibliothèque peut affecter les vulnérabilités, la compatibilité et le comportement à l’exécution. Le dossier doit préciser la version de dépendance, sa source, l’analyse d’impact, les résultats des tests et l’approbation. Un numéro de version mineure ne prouve pas un faible risque. Déterminer le composant modifié et les contrôles qui en dépendent.

Séparer les tâches lorsque cela est possible. Pour un changement à haut risque, la personne qui le demande, le développe, l’approuve, le teste et le déploie ne devrait pas être la même. Une petite équipe peut avoir besoin d’une revue compensatoire, comme une approbation indépendante et une inspection après déploiement. Les changements urgents doivent faire rapidement l’objet d’une revue rétrospective et d’une comparaison aux critères autorisés.

| Contrôle de livraison | Question d’audit | Preuve |
| --- | --- | --- |
| Référence | L’état approuvé est-il connu et à jour? | Fiche de configuration, dépôt, comparaison à la production |
| Demande | Le périmètre, les risques et l’impact sont-ils consignés? | Demande, composants touchés, évaluation |
| Approbation | L’autorité compétente a-t-elle approuvé avant le déploiement? | Approbation, attribution des rôles, historique des exceptions |
| Tests | Les tests couvrent-ils l’artefact réellement modifié? | Identifiant de compilation, résultats, défauts, nouveau test |
| Déploiement | La production a-t-elle reçu le paquet autorisé? | Manifeste, journaux de déploiement, vérification de configuration |
| Retour arrière | Le service peut-il se rétablir après un échec? | Procédure de retour, preuve de restauration, responsable de décision |

## Protéger l’intégrité des compilations et des paquets

Le processus de livraison doit préserver le lien entre le code source, les dépendances, la compilation, les tests et l’artefact déployé. Enregistrer versions et approbations. Restreindre les changements aux pipelines de compilation et aux dépôts de livraison. Protéger les identifiants de déploiement. Si un paquet est recompilé après les tests, établir la différence et déterminer si les tests restent valides.

Un pipeline automatisé peut rendre les compilations reproductibles, mais sa configuration et son examen restent à contrôler. Un administrateur de pipeline peut modifier les étapes ou contourner les vérifications. Vérifier qui peut le changer, si les changements sont revus et si les journaux identifient l’acteur et l’artefact.

Les composants tiers nécessitent une surveillance. Tenir un inventaire des dépendances importantes et suivre leurs mises à jour. Déterminer si l’équipe obtient les composants de sources fiables, en vérifie l’intégrité et évalue les vulnérabilités. Un correctif fournisseur peut réparer un défaut, mais aussi modifier le comportement ou exiger des tests de compatibilité.

## Planifier le déploiement et le retour arrière

Les procédures de déploiement doivent définir l’ordre, les responsabilités, le moment, la vérification, les communications et les critères de réussite. L’équipe doit connaître les conditions de suspension ou de retour arrière et le responsable de cette décision. Un retour arrière peut être difficile après une modification de schéma ou de dossiers clients. Le plan explique comment rétablir le service et préserver l’intégrité des données.

Envisager un déploiement progressif ou limité pour réduire les risques. Un pilote peut révéler des défauts avant le déploiement général, mais sa population doit être choisie et surveillée. Définir comment les résultats guideront la suite. Un déploiement par étapes qui continue automatiquement malgré des erreurs graves n’est pas une protection réelle.

Après le déploiement, vérifier l’état de production et surveiller les effets inattendus. Comparer les identifiants de version et paramètres essentiels au dossier de livraison. Examiner les incidents, erreurs, résultats des transactions et changements d’accès. Confirmer que la documentation et les supports de soutien reflètent le nouvel état.

## Traiter les changements urgents et non autorisés

Une correction urgente peut être nécessaire pendant une panne ou un incident de sécurité actif. La procédure d’urgence doit tout de même identifier un demandeur autorisé, évaluer le risque immédiat, préserver les preuves et limiter le périmètre. La revue ultérieure vérifie le changement effectué, les tests et la nécessité de le conserver.

La surveillance de configuration ou une différence entre la référence et l’état réel peut révéler un changement non autorisé. Déterminer quand il a eu lieu, qui l’a réalisé, quels systèmes sont touchés et s’il a modifié la sécurité ou le comportement métier. Ne pas supposer qu’une différence est malveillante; rechercher une approbation et évaluer l’impact.

Des changements d’urgence répétés peuvent indiquer une planification faible, un manque de capacité ou une procédure normale inefficace. Examiner les tendances et les causes. L’organisation peut devoir améliorer les environnements de test, le calendrier des livraisons, la coordination du fournisseur ou la gestion de la dette technique.

## Examiner la livraison bancaire

L’auditeur compare l’identifiant du paquet testé au manifeste de livraison. La mise à jour de dépendance a créé un nouvel artefact. L’équipe examine la demande, les renseignements sur la dépendance, l’analyse d’impact sur les tests, l’approbation et les preuves de nouveau test. Elle vérifie si le pipeline peut modifier l’artefact après son approbation et si le journal de production consigne le paquet exact.

Si la dépendance modifiée touche le service et qu’aucun test de régression pertinent n’a eu lieu, la décision de préparation manque de preuves. L’auditeur signale la lacune et le risque sans supposer que la mise à jour a causé une panne. La direction peut exiger des tests, retarder la livraison ou accepter un risque documenté par l’autorité compétente.

## Vérifier la clôture de la livraison

La clôture comprend la confirmation de l’état déployé, la mise à jour des fiches de configuration, la clôture ou l’attribution des défauts et la consignation des leçons. Un ticket marqué terminé ne prouve pas que le système correspond à la référence. Sélectionner des composants et comparer les paramètres réels à la livraison approuvée.

Le suivi vérifie que les échecs et retours arrière sont consignés et examinés. Si une livraison a été annulée, déterminer si les changements de données ou de configuration l’ont aussi été. Si une exception temporaire a été acceptée, vérifier sa date d’expiration et sa condition de réexamen.

## Ce que cet objectif évalue

Rechercher des références maîtrisées, une analyse d’impact, une approbation préalable, les tests de l’artefact réel, un déploiement sécurisé, un retour arrière et une vérification après livraison. La réussite des tests d’une ancienne compilation ne valide pas automatiquement une version de production modifiée.

:::exam-lens Suivre l’artefact approuvé jusqu’à la production
Choisir la réponse qui confirme les versions, approbations, résultats des tests, preuves de déploiement et préparation au retour arrière. Une étiquette de livraison ou l’assurance d’un développeur ne suffit pas à démontrer l’intégrité de configuration.
:::
