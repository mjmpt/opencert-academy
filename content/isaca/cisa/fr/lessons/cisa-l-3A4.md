---
id: cisa-l-3A4
exam: cisa
lang: fr
title: Intégrer les contrôles au système avant sa mise en production
summary: Une université développe un portail de demandes de bourses. Les exigences mentionnent l’équité de l’examen et la
  sécurité des dossiers, mais la conception ne définit ni preuve d’approbation, ni rôles d’accès, ni traitement des exceptions.
---
:::brief Scénario opérationnel
Une université développe un portail de demandes de bourses. Les exigences mentionnent l’équité de l’examen et la sécurité des dossiers, mais la conception ne définit ni preuve d’approbation, ni rôles d’accès, ni traitement des exceptions.
:::

## Identifier les contrôles à partir des risques, pas de la liste des fonctions

L’identification des contrôles commence par les objectifs métier, les risques, les obligations et les limites du système. La liste des fonctions décrit ce que le portail doit faire. La conception des contrôles explique comment le système et le personnel préviendront, détecteront et corrigeront les erreurs ou abus tout en assurant ces fonctions.

Le portail doit permettre un examen équitable et protéger les dossiers des étudiants. Le projet doit recenser des risques comme la consultation non autorisée, les conflits d’intérêts des évaluateurs, les demandes perdues, les notes modifiées et les décisions incomplètes. Pour chaque risque, définir l’objectif de contrôle et choisir des mesures adaptées. « Ajouter un accès par rôle » est un choix de conception. « Seuls les évaluateurs désignés peuvent voir un dossier, et les modifications de note sont attribuables et vérifiables » est un objectif plus facilement testable.

:::brief Des rôles existent, mais aucune règle d’affectation
La conception définit les rôles d’« évaluateur » et d’« administrateur ». Elle ne précise pas qui affecte les évaluateurs, comment les conflits sont vérifiés ni quand l’accès prend fin. La liste des rôles ne garantit pas à elle seule un accès équitable et limité. Le projet doit prévoir une procédure d’affectation, une vérification des conflits, une preuve d’approbation et la révocation de l’accès à la clôture du cycle d’examen.
:::

## Transformer les risques en objectifs de contrôle vérifiables

Décrire ce qui doit être vrai. Un objectif peut exiger que les demandes soient complètes avant examen, que les évaluateurs n’accèdent qu’aux dossiers attribués, que les modifications de notes soient attribuables et que les décisions finales soient conservées avec leurs pièces justificatives. Relier les objectifs aux risques et aux exigences afin d’évaluer la suffisance des contrôles.

Envisager les mesures préventives, détectives et correctives. La validation des entrées peut empêcher les dépôts incomplets. La vérification des conflits peut empêcher une personne non admissible de noter un dossier. Un journal d’audit peut détecter une modification ultérieure. Une procédure de correction documentée peut remédier à une erreur. La conception doit expliquer comment ces activités s’articulent et qui en est responsable.

Les objectifs doivent inclure les étapes manuelles. Le système peut imposer l’affectation d’un évaluateur, mais une personne peut approuver cette affectation. La conception doit préciser qui donne cette approbation manuelle, quelles preuves sont conservées et quoi faire si l’approbateur n’est pas disponible. Un écran affichant « approuvé » ne prouve pas que l’approbation était autorisée.

## Concevoir selon les frontières et les flux de données

Les contrôles doivent couvrir l’ensemble du processus, notamment les services externes, interfaces, stockages, administrateurs et rapports en aval. Repérer où l’information entre, change et sort. Déterminer quels composants appliquent les accès, enregistrent les événements et attribuent le suivi des exceptions.

Pour la notation des demandes, la conception doit protéger la saisie des notes, conserver l’historique des changements et limiter la finalisation. Si un fournisseur d’identité externe authentifie les utilisateurs, le portail doit encore gérer correctement l’attribution des rôles et les sessions. Si un fournisseur héberge la base de données, les clauses du contrat et les preuves du fournisseur font partie de l’assurance de conception.

Les contrôles d’interface comptent aussi. Un message peut échouer, être dupliqué ou arriver dans le désordre. Définir la validation, les files d’erreurs, le rapprochement et les responsabilités. Si l’état d’une demande est synchronisé avec une plateforme de rapports, tester que l’état et la décision conservent leur sens pendant le transfert.

## Équilibrer la rigueur et la facilité d’utilisation

Des contrôles trop faibles ne traitent pas le risque. Des contrôles excessifs peuvent bloquer le travail légitime et inciter à des contournements. L’équipe de conception doit tenir compte du risque, du volume, de l’impact, des rôles, de la capacité de soutien et des contraintes opérationnelles. Une double revue manuelle peut convenir à une décision importante, mais être lourde pour toute petite mise à jour.

Évaluer la séparation des tâches. La personne qui saisit une note ne devrait peut-être pas être la seule à approuver l’attribution finale. Dans un petit service, la séparation complète peut être irréalisable. Une revue compensatoire peut apporter un regard indépendant si elle est rapide, s’appuie sur les bonnes preuves et laisse une trace. Le contrôle doit expliquer comment traiter les conflits.

Concevoir pour les défaillances. Si le fournisseur d’identité est indisponible, le système ne doit pas accorder silencieusement des accès étendus. Si le journal d’audit est plein, le système doit alerter un responsable ou bloquer les actions sensibles selon le risque. Si une demande est déposée deux fois, il faut conserver une trace claire. Les exceptions doivent être conçues et testées, pas improvisées au lancement.

| Risque | Objectif de contrôle | Preuve de conception |
| --- | --- | --- |
| Consultation non autorisée | Limiter les dossiers aux évaluateurs désignés et approuvés | Modèle de rôles, règles d’affectation, tests d’accès |
| Conflit d’intérêts | Empêcher ou détecter les affectations conflictuelles | Critères, déclaration, trace de revue |
| Modification de note | Attribuer les changements et exiger une revue autorisée | Journal d’audit, approbation, test d’intégrité |
| Demande perdue | Confirmer la réception et rapprocher le traitement | Identifiant de reçu, surveillance des files, rapprochement |
| Finalisation incorrecte | Exiger les approbations définies avant la décision | Critères de flux, séparation des rôles, tests |

## Relier les contrôles aux exigences et aux tests

La conception des contrôles doit apparaître dans les exigences, l’architecture, les tâches de développement et les plans de test. Chaque objectif important doit avoir un test ou une procédure de revue. Une exigence sans test peut être oubliée. Un test sans exigence peut vérifier une fonction qui ne réduit aucun risque important.

Pour l’affectation des évaluateurs, tester les cas normaux, les conflits, les accès expirés et les exceptions d’urgence. Confirmer que le système bloque les affectations interdites et enregistre qui a approuvé une exception. Pour les modifications de notes, vérifier la conservation des valeurs antérieures et des raisons, ainsi que l’impossibilité pour un utilisateur de modifier les journaux. Tester les défaillances de composants et les données incomplètes.

Maintenir le lien entre risque, contrôle et test. Lorsqu’une exigence change, revoir les contrôles concernés. Lorsqu’un test échoue, corriger le défaut ou obtenir une décision de risque autorisée avant le lancement. L’état du projet ne doit pas transformer un contrôle échoué en élément vert sans preuve.

## Évaluer les responsables et le fonctionnement des contrôles

Chaque contrôle doit avoir un responsable de son exécution, de sa surveillance, du traitement des exceptions et des revues périodiques. L’équipe de développement peut mettre en œuvre une règle automatisée, mais le responsable métier définit les critères de décision et l’autorité d’exception. La sécurité et la confidentialité conseillent sur les mesures de protection. L’exploitation maintient le service. Documenter le transfert pour que les contrôles perdurent après la dissolution de l’équipe projet.

La conception doit définir les mesures et les preuves. Un contrôle d’affectation d’évaluateur nécessite une trace à examiner. Une alerte exige un responsable de réponse et une procédure de clôture. Un rôle doit être réexaminé en cas de changement de responsabilités. Si un contrôle dépend d’un fournisseur, préciser comment obtenir les preuves et répondre à une lacune.

Tenir compte de la maintenabilité. Les valeurs de configuration, correspondances de rôles, règles et interfaces changent. La conception doit expliquer l’autorisation, les tests et la documentation de ces changements. Un contrôle difficile à maintenir peut se dégrader après la mise en production. Inclure les besoins de formation et de soutien dans le plan.

## Examiner une modification de note de bourse

L’auditeur choisit une exigence de protection de l’intégrité des notes. La conception permet aux évaluateurs de modifier une note avant soumission, mais le projet n’a pas défini la conservation des anciennes valeurs. L’équipe examine le modèle de données, l’historique, les autorisations et les tests prévus. Elle vérifie si un administrateur peut modifier une note après finalisation et si la modification déclenche une alerte.

Si la conception ne permet pas de savoir qui a modifié la note, l’écart doit être signalé avant la mise en production. Un contrôle compensatoire, comme un rapport périodique, ne serait utile que s’il est complet, revu indépendamment et assez rapide pour détecter et corriger le changement. Le projet doit décider de revoir la conception ou de faire accepter le risque par l’autorité compétente.

## Décrire précisément les lacunes de conception

Décrire le risque sans objectif de contrôle ou la conception qui ne répond pas à cet objectif. Distinguer une lacune de conception d’un défaut de mise en œuvre. Un contrôle proposé mais pas encore construit peut constituer un risque de projet; un contrôle installé qui échoue au test est une situation différente. Expliquer le processus touché et les preuves.

Les recommandations peuvent clarifier les responsabilités, ajouter le traitement des exceptions, renforcer la traçabilité ou prévoir les tests manquants. Éviter de prescrire un produit précis lorsqu’il faut définir un résultat de contrôle. Le suivi doit confirmer la mise en œuvre de la conception et le comportement attendu du contrôle.

## Ce que cet objectif évalue

Rechercher des objectifs de contrôle fondés sur les risques, la couverture des interfaces et exceptions, des responsables clairs et la traçabilité de la conception aux tests. La meilleure réponse évalue l’adéquation et la testabilité des contrôles avant le lancement, sans s’en remettre à une liste de fonctions.

:::exam-lens Suivre le contrôle du risque au test
Choisir la réponse qui nomme le risque, énonce le résultat de contrôle attendu, vérifie les responsabilités et les exceptions, puis confirme que les tests couvrent la conception. Un rôle ou un paramètre ne prouve pas à lui seul que l’objectif est atteint.
:::
