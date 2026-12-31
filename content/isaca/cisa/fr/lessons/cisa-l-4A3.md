---
id: cisa-l-4A3
exam: cisa
lang: fr
title: Maîtriser les traitements planifiés et l’automatisation en production
summary: Le traitement de règlement nocturne d’un assureur manque parfois le fichier d’un partenaire. Le personnel le relance
  manuellement, sans pouvoir montrer si des opérations en double ont été créées ni qui a approuvé la relance.
---
:::brief Scénario opérationnel
Le traitement de règlement nocturne d’un assureur manque parfois le fichier d’un partenaire. Le personnel le relance manuellement, sans pouvoir montrer si des opérations en double ont été créées ni qui a approuvé la relance.
:::

## Les traitements automatisés sont des processus de production

Les traitements planifiés déplacent, transforment, rapprochent et présentent des données sans démarrage manuel à chaque étape. L’automatisation améliore la cohérence et le volume, mais un échec peut retarder ou corrompre les opérations. L’organisation doit connaître la fonction de chaque traitement critique, ses dépendances, son responsable et la gestion des échecs.

Le traitement de règlement manque parfois le fichier du partenaire. Le personnel le relance, sans savoir si cela crée des doublons. L’audit suit le traitement depuis l’horaire jusqu’à la réception des entrées, l’exécution, les sorties, le rapprochement et la résolution des exceptions. L’état « terminé » du planificateur ne prouve pas l’obtention du bon résultat métier.

:::brief Une relance traite deux fois le fichier de la veille
La première exécution a expiré après avoir écrit une partie des sorties. Un opérateur a redémarré le traitement depuis le début. Le système a accepté des doublons, car il ne vérifiait pas si les étapes précédentes étaient validées. La conception doit définir les points de reprise, le traitement des transactions et le rapprochement afin d’éviter la répétition du travail accompli.
:::

## Tenir un inventaire et un calendrier des traitements

Identifier les traitements importants, leurs responsables, fonctions, entrées, sorties, dépendances, fréquence et criticité. L’inventaire inclut les tâches gérées par les applications, systèmes d’exploitation, outils de flux, plateformes infonuagiques et fournisseurs. Des scripts cachés ou automatisations personnelles peuvent être oubliés si les responsabilités sont floues.

Les horaires tiennent compte des dépendances et fenêtres de traitement. Un règlement peut dépendre de la réception d’un fichier, de la disponibilité de la base et d’un rapprochement en aval. Si le partenaire transmet le fichier en retard, le planificateur doit alerter un responsable ou appliquer un scénario approuvé. Vérifier la planification et les conflits de ressources ou de cohérence des données entre traitements qui se chevauchent.

Comparer les calendriers documentés à la configuration système. Repérer tâches désactivées, traitements obsolètes, horaires en double et changements non documentés. Confirmer que chaque responsable peut expliquer la fonction et les sorties. Un traitement sans responsable peut continuer longtemps après la modification du processus métier.

## Maîtriser les accès et changements de l’automatisation

Les définitions de traitements, scripts, horaires, identifiants et destinations de sortie sont des configurations sensibles. Limiter les personnes autorisées à créer, modifier, approuver et exécuter des traitements de production. Les changements doivent être testés et consignés. Les comptes opérateur partagés compliquent l’identification de la personne ayant modifié ou relancé un traitement.

Séparer développement et production lorsque possible. Les développeurs ne doivent pas modifier silencieusement un traitement de production pour résoudre un incident. Les changements urgents suivent une voie approuvée puis une revue rétrospective. Vérifier que les dossiers de livraison identifient le script ou la configuration exacte.

Protéger les identifiants de service et limiter leurs droits aux besoins du traitement. Examiner les personnes autorisées à les consulter ou renouveler. Si le traitement fonctionne avec un compte administrateur étendu, déterminer si des droits plus restreints sont possibles et si les activités restent attribuables.

| Contrôle du traitement | Question d’audit | Preuve |
| --- | --- | --- |
| Horaire | Le moment respecte-t-il les dépendances et fenêtres métier? | Configuration, historique, carte des dépendances |
| Entrées | Le fichier ou les données attendus sont-ils complets et valides? | Réception, validation, totaux source |
| Exécution | Les exécutions sont-elles identifiables et maîtrisées? | Journaux, identité opérateur, historique des changements |
| Échec | Les erreurs sont-elles détectées et attribuées? | Alertes, incidents, règles de nouvelle tentative |
| Relance | La reprise évite-t-elle doublons et omissions? | Procédure, contrôles d’idempotence, rapprochement |
| Sortie | Le résultat arrive-t-il à la bonne destination et est-il rapproché? | Dossiers de sortie, totaux, confirmation en aval |

## Surveiller la fin du traitement et le résultat métier

La surveillance consigne le démarrage, la fin, la durée, l’état, les volumes pertinents et les exceptions. Un traitement peut se terminer avec des avertissements ou des sorties partielles. Les seuils doivent refléter l’impact métier. Un fichier de paiement manquant peut exiger une alerte immédiate, contrairement à un rapport secondaire.

Le responsable examine les exceptions et documente leur traitement. Vérifier que les alertes parviennent à un canal surveillé et que les échecs répétés sont analysés. Si les opérateurs effacent des avertissements pour vider la file, vérifier l’enquête sur la cause et le rapprochement des dossiers.

Rapprocher sorties, sources et dossiers en aval lorsque l’intégrité compte. Un code de retour positif peut seulement montrer que le programme s’est exécuté. Il ne prouve pas que le partenaire a reçu un fichier complet ni que les totaux en aval concordent.

## Concevoir une reprise sûre

Les procédures de reprise précisent le point de redémarrage et le traitement du travail partiel. L’organisation peut utiliser des transactions, points de contrôle, détection des doublons ou rapprochements. La conception doit correspondre au système et aux données. Une relance manuelle sans preuve peut créer des opérations manquantes, doubles ou désordonnées.

Tester les scénarios d’échec. Simuler si possible une entrée indisponible, un stockage plein, une connexion interrompue, un dossier invalide et une exécution partielle. Vérifier que le traitement s’arrête sans danger, alerte le responsable, conserve un état clair et peut reprendre. Une exécution normale réussie ne teste pas la reprise.

Pour les traitements gérés par un fournisseur, établir quelles traces sont accessibles. Confirmer les responsabilités d’approbation de relance, d’avis client et de rapprochement. L’organisation ne doit pas dépendre sans surveillance d’un processus opaque pour une transaction critique.

## Examiner l’échec du règlement

L’auditeur choisit plusieurs nuits d’échec et de relance. Il compare les heures de réception partenaire, journaux de planification, volumes d’entrée, totaux de sortie, actions d’opérateur et rapprochements en aval. Une relance a démarré après l’écriture partielle des sorties. L’équipe vérifie la détection des doublons et l’approbateur du redémarrage.

Si le processus ne conserve pas de point de reprise, l’organisation a besoin d’une méthode maîtrisée. L’auditeur peut signaler le risque de doublons ou d’omissions et recommander des critères de reprise, une responsabilité d’alerte et un rapprochement de bout en bout. Le suivi teste un échec et confirme que le traitement reprend sans altérer les résultats.

## Examiner les échecs et exceptions répétés

Des échecs répétés peuvent révéler un problème de dépendance, de capacité, de planification ou de reprise. Comparer les incidents au fil du temps, repérer les traitements souvent relancés et vérifier l’achèvement des corrections. Une solution temporaire peut maintenir les opérations tout en conservant le risque. Le responsable fixe une limite de durée et corrige le défaut, au lieu de normaliser le traitement d’urgence.

## Ce que cet objectif évalue

Rechercher des responsables, des horaires et changements contrôlés, des entrées complètes, une exécution surveillée, une reprise sûre et des sorties rapprochées. Un état réussi ne convainc pas si le résultat métier n’a pas été vérifié.

:::exam-lens Suivre le traitement de l’entrée à la sortie rapprochée
Choisir l’action qui vérifie les dépendances, autorisations, échecs, relances et résultats en aval. L’automatisation exige les mêmes responsabilités et preuves opérationnelles qu’un processus manuel.
:::
