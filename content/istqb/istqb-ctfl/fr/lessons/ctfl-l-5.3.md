---
id: ctfl-l-5.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.3]
lang: fr
title: "Surveillance, contrôle et clôture des tests, métriques et rapports"
summary: "Relier les données de surveillance aux directives de contrôle, connaître les sept catégories de métriques, comparer les rapports d’avancement et de clôture et choisir des canaux de communication adaptés au public."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Managing The Test Activities]
  - url: https://docs.gitlab.com/ci/testing/unit_test_reports/
    title: "Unit test reports (GitLab Docs)"
    checked: '2026-12-30'
    expect: [unit test, junit, pipeline, report]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Dérive des indicateurs en milieu de sprint dans une équipe SaaS de paie
À mi-parcours d’un sprint de deux semaines, l’équipe d’une plateforme de paie voit son graphique d’exécution automatisée passer régulièrement de 40 % à 75 %. La direction pense que la version est en avance. Pourtant, le tableau de bord CI indique 14 nouveaux défauts fiscaux de gravité élevée en attente de triage, deux environnements bloquants en panne pendant la nuit et aucun script d’impôt d’État à haut risque exécuté, car les testeurs ont privilégié les parcours heureux rapides. Le pourcentage brut semblait rassurant, mais des métriques mal choisies et des rapports faibles ont masqué le risque réel jusqu’à la fin du sprint.
:::

## Boucler la boucle : surveillance, contrôle et clôture

Trois activités de gestion liées maintiennent les tests alignés sur les objectifs du projet :

- La **surveillance des tests** recueille en continu des données factuelles sur la progression, la qualité du produit, les risques, les défauts et l’utilisation des ressources. Elle compare l’activité réelle au plan et vérifie l’atteinte des critères de sortie, comme la couverture des risques, des exigences ou des critères d’acceptation.
- Le **contrôle des tests** agit sur ces données par des **directives de contrôle**, c’est-à-dire des consignes et ajustements correctifs précis qui réorientent les tests. On peut réordonner les tests lorsqu’un risque devient un problème actif, réévaluer les critères d’entrée après des reprises répétées, corriger le calendrier après un retard d’environnement, ajouter des spécialistes pour lever un blocage ou demander une révision des critères de sortie si le périmètre a réellement changé.
- La **clôture des tests** survient à la fin d’un jalon, d’une itération, d’un niveau de test ou du projet. Elle rassemble et archive les éléments de test, vérifie le traitement ou le report des défauts, consigne les enseignements utiles aux prochaines versions, compare les résultats au plan initial et produit le rapport final.

Sans surveillance, le contrôle devient une conjecture. Sans contrôle, la surveillance se résume à produire des graphiques auxquels personne ne donne suite.

## Métriques utilisées en test

Pour surveiller objectivement, les équipes collectent des **métriques de test** quantitatives plutôt que de se fier uniquement à leur intuition (FL-5.3.1, K1). CTFL v4.0 présente sept familles principales :

| Catégorie | Question principale | Exemples |
|---|---|---|
| **Progression du projet** | Le travail global avance-t-il selon le plan ? | Taux d’achèvement des tâches, ressources utilisées, effort consommé comparé au budget prévu |
| **Progression des tests** | Où en sont les activités de test planifiées ? | Pourcentage de cas exécutés, réussis, échoués ou bloqués ; pourcentage automatisé |
| **Qualité du produit** | Le logiciel satisfait-il les objectifs de qualité ? | Disponibilité, temps moyen de réponse, indicateurs de fiabilité, temps moyen entre défaillances |
| **Défauts** | Quel est le volume, la tendance et l’efficacité de détection ? | Défauts trouvés et corrigés, densité par KLOC ou story point, pourcentage de détection des défauts (DDP), défauts ouverts par gravité |
| **Risques** | Quel risque produit reste sans traitement ? | Niveau de risque résiduel, zones à risque élevé non testées, pourcentage de risques critiques atténués |
| **Couverture** | Dans quelle mesure la base de test ou le code a-t-il été exercé ? | Couverture des exigences, stories et critères d’acceptation, des instructions et des branches |
| **Coûts** | Le budget de test est-il investi efficacement ? | Coût total des tests, coût par défaut détecté, coût organisationnel de la qualité (prévention, évaluation, défaillances internes et externes) |

Le scénario de paie montre le piège classique d’une **métrique flatteuse unique**. Exécuter 75 % des tests ne dit presque rien si ces tests couvrent des écrans à faible risque et qu’aucun test de calcul d’impôt d’État n’a été lancé. Associez progression et **risque**, **défauts** et **couverture** pour obtenir une image équilibrée. De même, compter les bogues sans tenir compte de leur gravité ni du **pourcentage de détection des défauts** (part des défauts trouvés avant livraison plutôt que signalés par les clients) valorise les coquilles mineures et masque les pannes échappées.

:::predict Une équipe affirme que ses tests unitaires automatisés CI couvrent 92 % des instructions du code, mais les clients signalent encore chaque mois des retenues de paie erronées. Quelles deux perspectives de métriques manquantes expliquent ce problème ?
La **couverture des exigences et des risques** peut être incomplète si les branches ou cas limites fiscaux n’ont jamais été spécifiés ou testés. Les **métriques de défauts**, comme le DDP et les défauts échappés en production, indiquent si les tests détectent des défaillances importantes plutôt que d’exécuter des lignes avec des assertions faibles.
:::

## Rapports d’avancement et rapports de clôture

Le reporting transforme des métriques brutes en récits structurés pour les décisions humaines (FL-5.3.2, K2). CTFL v4.0 distingue deux rapports principaux. Dans ISO/IEC/IEEE 29119-3, les rapports d’avancement sont nommés *rapports de statut des tests*.

| Attribut | Rapport d’avancement | Rapport de clôture |
|---|---|---|
| **Moment** | Périodiquement pendant la surveillance et le contrôle actifs : chaque jour, sprint ou semaine | Une fois à la clôture du projet, de la version, du niveau ou du cycle, idéalement après les critères de sortie |
| **But** | Soutenir le **contrôle continu** et signaler tôt les écarts pour ajuster calendrier, ressources, périmètre ou plans | Résumer les tests achevés, évaluer la qualité au regard des objectifs et critères de sortie et éclairer les cycles futurs |
| **Sources** | Outils de suivi, tableaux de bord CI, suivi des défauts et journaux quotidiens d’environnement | Rapports d’avancement agrégés, backlog final des défauts, instantanés de couverture et notes de rétrospective |
| **Contenu central** | Période, progression par rapport au plan et écarts, obstacles et solutions, métriques actuelles, risques nouveaux ou modifiés, tests prévus pour la prochaine période | Résumé pour la direction, évaluation des tests et de la qualité contre le plan et les critères, écarts de calendrier, durée et effort, obstacles, métriques consolidées, risques non atténués et défauts non corrigés, **enseignements tirés** |
| **Forme et rythme** | Fréquent, souvent léger ou informel au sein d’une équipe Agile, ou bref résumé pour les responsables | Modèle formel produit à chaque jalon, archivé pour audit et estimation historique |

Les deux rapports partagent des métriques, des obstacles et des écarts. Les questions d’examen portent souvent sur ce qui les distingue : seul le **rapport d’avancement** prévoit la prochaine période pour guider les directives de contrôle. Seul le **rapport de clôture** évalue l’atteinte finale des critères de sortie, répertorie les risques et défauts reportés et consigne les **enseignements tirés**.

## Adapter la communication de statut au public

Un rapport exact échoue aussi s’il arrive dans un format inadapté, au mauvais rythme ou noyé dans un jargon ignoré par le lecteur (FL-5.3.3, K2). Cinq canaux sont courants :

1. **Communication orale** : points quotidiens, travail en binôme, échanges rapides et revues de sprint. Rapide et interactive, mais les décisions doivent ensuite être consignées.
2. **Tableaux de bord** : vues de pipelines CI/CD, rapports JUnit, tableaux Kanban et graphiques d’avancement. Ils favorisent la transparence continue et signalent les régressions si les couleurs sont comprises.
3. **Canaux électroniques** : fils de discussion, messagerie et résumés par courriel. Pratiques pour les mises à jour asynchrones et les blocages, mais vite bruyants sans sélection.
4. **Documentation en ligne** : wikis partagés, résumés de test versionnés et pages de préparation de livraison. Ils forment une source de référence reliant défauts, décisions de risque et preuves.
5. **Rapports formels** : documents structurés d’avancement ou de clôture conformes à ISO/IEC/IEEE 29119-3 ou aux modèles réglementaires de la santé, des finances et de l’automobile.

Le canal et le niveau de détail dépendent des besoins du **public**, de la stratégie de test, des obligations réglementaires et de la structure de l’équipe :

- **Collègues (développeurs et testeurs)** : tableaux CI en temps réel, bref échange oral et liens vers les journaux d’échec pour traiter rapidement les causes.
- **Responsables produit et parties prenantes métier** : préparation des fonctionnalités, défauts visibles aux utilisateurs, risque produit restant et critères d’acceptation, plutôt que traces de pile ou nombres de tests unitaires.
- **Direction et comités de livraison** : tendances concises sur la décision de livraison au regard des critères, écarts de coût et calendrier, risques critiques non traités et preuves de conformité.
- **Équipes réparties ou en fuseaux horaires distincts** : résumés écrits, documentation en ligne et rapports formels, car les échanges de couloir ne joignent pas les collègues endormis dans un autre fuseau.

:::warning Utiliser les métriques pour diagnostiquer, jamais pour punir
Si les primes ou évaluations dépendent directement du nombre de défauts ou de la vitesse d’exécution, les comportements se déforment : les développeurs signalent moins ouvertement les défauts et les testeurs gonflent leurs suites pour augmenter les réussites. Présentez chaque métrique comme un élément d’aide à la décision pour réduire les risques et améliorer le système de livraison.
:::

## Réécrire le point d’avancement du sprint de paie

Pour l’équipe SaaS, un rapport honnête remplace le titre trompeur « 75 % exécutés » par des informations exploitables :

- **Statut et plan** : 75 % des tests sont exécutés en nombre, mais le périmètre à haut risque est **en retard**, car les scripts d’impôt d’État (0 % exécutés) sont bloqués par deux environnements.
- **Métriques essentielles** : 14 nouveaux défauts fiscaux de gravité élevée ouverts ; délai moyen de correction de 36 heures ; couverture des exigences de calcul fiscal principal de 22 %.
- **Obstacles et solutions** : les tâches de synchronisation de la base de préproduction ont échoué pendant la nuit ; DevOps restaure un instantané avant 13:00 et les testeurs lancent localement les calculs sans état.
- **Risques nouveaux ou modifiés** : le retard des tests fiscaux augmente le risque de calcul erroné des retenues trimestrielles ; il faut restaurer l’environnement et réordonner les tests immédiatement.
- **Prochaine période et directive** : suspendre les contrôles d’interface à faible risque, affecter deux testeurs à la vérification fiscale dès que la préproduction est rétablie et réévaluer la préparation 48 heures avant la bascule.

Ce rapport d’une demi-page apporte à la direction les preuves nécessaires pour autoriser une directive de contrôle au lieu d’avancer à l’aveugle vers le lancement.

:::exam-lens Distinctions à surveiller dans la section 5.3
CTFL v4.0 associe souvent **surveillance des tests** (recueillir des informations) et **contrôle des tests** (émettre des directives correctives). Modifier l’ordre des tests, ajouter des ressources ou réviser les critères de sortie relève du **contrôle**, pas de la surveillance. Pour comparer les rapports, repérez les **tests prévus pour la période suivante** dans le rapport d’avancement, et les **enseignements tirés et l’évaluation des critères de sortie** dans le rapport de clôture. Enfin, adaptez canal, formalité et granularité des métriques au **public et à sa répartition géographique**.
:::
