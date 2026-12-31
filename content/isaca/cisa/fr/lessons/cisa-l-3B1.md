---
id: cisa-l-3B1
exam: cisa
lang: fr
title: Déterminer si un système est prêt pour sa mise en œuvre
summary: Une banque régionale prévoit de lancer un service de prêts de remplacement. Les tests fonctionnels réussissent, mais
  les résultats d’accessibilité, de sécurité, de reprise et d’acceptation par les utilisateurs sont incomplets. L’équipe de
  lancement veut maintenir la date annoncée.
---
:::brief Scénario opérationnel
Une banque régionale prévoit de lancer un service de prêts de remplacement. Les tests fonctionnels réussissent, mais les résultats d’accessibilité, de sécurité, de reprise et d’acceptation par les utilisateurs sont incomplets. L’équipe de lancement veut maintenir la date annoncée.
:::

## La préparation est une décision fondée sur des preuves

L’évaluation de préparation détermine si un système, ses contrôles, ses données et son soutien sont prêts pour la production. La réussite des tests fonctionnels n’en est qu’un aspect. L’organisation doit définir les critères de préparation avant les tests et s’appuyer sur des preuves pour juger chaque critère.

Le service de prêts de la banque n’a pas de résultats complets en accessibilité, sécurité, reprise et acceptation utilisateur. La date de lancement ne rend pas le système prêt. L’audit doit déterminer qui prend la décision de mise en service, quels critères s’appliquent, quelles preuves existent et comment les problèmes non résolus sont traités. Une livraison peut retardée, limitée ou approuvée avec une acceptation de risque autorisée, mais la décision doit éclairée.

:::brief Le rapport indique « réussi », mais le test de reprise n’a pas eu lieu
Le tableau de bord du projet affiche un état vert. L’environnement de test de reprise était indisponible; l’équipe a donc marqué le test sans objet. Le responsable de continuité des activités n’a pas été consulté. L’auditeur vérifie le critère, détermine si la reprise est dans le périmètre et évalue si un test alternatif peut produire des preuves. Un test manquant n’est pas un test réussi.
:::

## Définir les critères de préparation avant les résultats

Les critères doivent refléter les exigences métier, les objectifs de contrôle, les besoins de service et les risques de mise en œuvre. Ils peuvent inclure l’acceptation fonctionnelle, les tests de sécurité et de performance, la conversion des données, l’accessibilité, la préparation des utilisateurs et du soutien, les sauvegardes, la reprise, la surveillance et le retour arrière. Préciser le responsable, la preuve et l’état acceptable pour chaque critère.

Certains critères sont obligatoires. D’autres peuvent faire l’objet d’une dérogation approuvée. Le projet doit distinguer un défaut d’une limite acceptée. Un défaut signifie que le système ou le processus ne répond pas à une exigence. Un risque accepté correspond à une décision éclairée d’un décideur autorisé. Le chef de projet ne peut déclarer acceptable tout test échoué pour protéger le calendrier.

Définir des seuils pour les problèmes bloquants. Une grave faille d’autorisation non résolue peut empêcher le lancement. Un défaut esthétique mineur peut suivi après le déploiement s’il n’a aucun effet important. La classification doit suivre la gravité documentée et l’impact métier, et non la pression des parties prenantes ou les préférences du fournisseur.

## Tester par rapport aux exigences et aux risques

Les tests doivent être liés aux exigences approuvées et aux objectifs de contrôle. Les tests fonctionnels vérifient les opérations métier. Les tests d’intégration contrôlent les interfaces et échanges de données. Les tests de sécurité évaluent les accès, la configuration, le traitement des entrées, la journalisation et les vulnérabilités. Les tests de performance couvrent les charges prévues et de pointe. Les tests de reprise examinent la restauration et le rétablissement du service. L’acceptation utilisateur vérifie l’adéquation opérationnelle.

Aucun type de test ne prouve à lui seul que le système entier est prêt. Une démonstration réussie peut ne pas refléter la configuration de production. Une analyse de sécurité peut manquer la logique métier. L’acceptation utilisateur peut confirmer la facilité d’utilisation sans vérifier l’intégrité des données. Le dossier de préparation doit montrer la couverture et les limites dans les domaines de risque pertinents.

Les conditions de test doivent être reproductibles et représentatives. Employer des environnements et des données approuvés. Déterminer si les données de production contiennent des renseignements personnels ou sensibles et si leur usage est autorisé. Confirmer que les environnements de test ont les intégrations, rôles d’accès et configurations pertinents. Si un environnement diffère de la production, documenter la différence et évaluer son effet sur les résultats.

| Domaine de préparation | Preuves à examiner | Question de décision |
| --- | --- | --- |
| Fonction métier | Traçabilité des exigences, résultats, acceptation utilisateur | Les parcours critiques se comportent-ils comme approuvés? |
| Sécurité et confidentialité | Résultats d’évaluation, tests d’accès, traitement des défauts | Les expositions importantes sont-elles corrigées ou acceptées par une autorité? |
| Conversion des données | Rapprochement, échantillonnage, dossiers d’exception | Les données converties sont-elles assez complètes et exactes? |
| Exploitation | Procédures, surveillance, formation, responsabilités | Le personnel peut-il exploiter et soutenir le service? |
| Résilience | Sauvegarde, restauration, basculement, preuves de reprise | Le service peut-il reprendre dans les délais approuvés? |
| Contrôle de livraison | Approbation, configuration, retour arrière | La version prévue peut-elle être déployée en sécurité? |

## Évaluer le traitement des défauts

Les défauts doivent être consignés avec leur gravité, l’exigence concernée, le responsable, l’état, l’échéance et la preuve de nouveau test. Vérifier que les corrections résolvent le problème sans introduire de régression. L’état « fermé » dans un outil ne prouve pas qu’un défaut est corrigé. Examiner le nouveau test et la version destinée à la production.

Les tendances comptent. De nombreux défauts mineurs dans un composant peuvent révéler un problème de qualité plus vaste. Des échecs répétés dans les tests d’accès peuvent montrer que le modèle de rôles est incomplet. Un arriéré n’est acceptable que si l’organisation comprend les risques, hiérarchise les travaux et autorise toute exposition résiduelle.

Les vulnérabilités non résolues doivent être contextualisées. Déterminer les composants touchés, l’exposition, la possibilité d’exploitation, les protections compensatoires et les plans de réponse. L’auditeur ne décide pas de l’acceptation du risque, mais vérifie que l’autorité responsable a reçu suffisamment d’informations et a agi dans les limites déléguées.

## Confirmer la préparation opérationnelle

L’exploitation doit savoir surveiller, soutenir et rétablir le service. Examiner les guides d’exploitation, l’acheminement des demandes au centre de services, les alertes, les contacts d’escalade, les seuils de capacité, les calendriers de sauvegarde et les responsabilités de maintenance. Vérifier que l’équipe a les accès et la formation nécessaires. Si le soutien dépend d’un fournisseur, vérifier les contacts, niveaux de service et accès aux preuves.

Le processus métier doit aussi être prêt. Les utilisateurs peuvent avoir besoin de formation, de procédures révisées, de communications aux clients et d’un traitement des exceptions. Un système techniquement correct peut provoquer des erreurs si le personnel ne connaît pas les nouveaux flux. Tester la préparation utilisateur par tâches réalistes et observer les résultats.

## Rendre la décision de lancement traçable

L’autorité de livraison doit recevoir un résumé de préparation concis présentant les critères satisfaits, les tests échoués ou incomplets, les défauts importants, les dépendances et les mesures proposées. La trace de décision indique l’approbateur, la date, les conditions et les risques acceptés. En cas de déploiement progressif, définir le groupe, la surveillance, les critères de retour arrière et l’autorité pouvant suspendre l’expansion.

L’auditeur peut comparer la version approuvée à la version testée. Si le code ou la configuration a changé après les tests, déterminer si des tests de régression ont eu lieu. L’approbation des tests d’une version antérieure ne s’applique pas automatiquement à la version candidate.

## Examiner le lancement de la banque

L’équipe suit une exigence de prêt à haut risque dans les cas de test et les résultats. Les tests fonctionnels ont réussi, mais un test d’accès par rôle a échoué pour un évaluateur délégué. Le défaut est marqué corrigé, mais le nouveau test porte sur une autre version. L’auditeur vérifie la version candidate à la production, confirme la preuve du nouveau test et évalue si le traitement des exceptions a été testé.

L’équipe examine aussi les preuves de reprise et de soutien. Si les tests de reprise sont incomplets, les dirigeants doivent décider si le service peut lancé avec un périmètre de transactions limité et des mesures compensatoires, ou si la date doit reportée. Le rapport indique la lacune de preuve et son effet métier. L’audit ne prend pas la décision de mise en production à la place de la direction.

## Ce que cet objectif évalue

Rechercher des critères préalables, la couverture des risques métier et de contrôle, des preuves de test fiables, les nouveaux tests de défauts, la préparation opérationnelle et une décision autorisée. La meilleure réponse distingue un test incomplet d’un résultat réussi et vérifie que la version testée correspond à la livraison.

:::exam-lens Suivre la préparation de la version candidate
Choisir l’action qui vérifie les critères et les preuves de la version réelle, évalue les défauts et dépendances ouverts et confirme une décision de lancement autorisée. Un calendrier ou un voyant de tableau de bord ne prouve pas la préparation.
:::
