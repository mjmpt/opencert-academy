---
id: aif-l-1.3b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: fr
title: MLOps, métriques de modèle et métriques métier
summary: Les pratiques MLOps qui rendent le ML répétable et prêt pour la production, comment lire l'exactitude (accuracy), la précision, le rappel
  et le score F1, et les métriques métier qui montrent si un modèle mérite d'être exploité.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/mlops.html
  title: MLOps (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - mlops
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor.html
  title: Data and model quality monitoring with Amazon SageMaker Model Monitor
  checked: 2026-11-24
  expect:
  - model monitor
  - data quality
  - model quality
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/pipelines.html
  title: Amazon SageMaker Pipelines
  checked: 2026-11-24
  expect:
  - pipelines
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
  title: Model Registry (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - model registry
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
  title: Metrics and validation (Amazon SageMaker Autopilot)
  checked: 2026-11-24
  expect:
  - precision
  - recall
  - harmonic mean
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scénario
Un groupe hospitalier exploite un modèle qui prédit quels patients manqueront leur rendez-vous en consultation externe, afin que le personnel puisse les appeler la veille. Il fonctionnait bien au lancement. Six mois plus tard, les responsables de clinique se plaignent : les listes d'appels sont remplies de personnes qui viennent de toute façon, et beaucoup de patients absents n'ont jamais été appelés. Le data scientist qui a conçu le modèle est parti, le notebook d'entraînement ne s'exécute plus et personne ne sait quelle version est en production. Le nouveau responsable ML reçoit le ticket d'incident avec deux objectifs : rendre le processus répétable et prouver par des chiffres si le modèle vaut encore la peine d'être exploité.
:::

## Ce qu'il faut savoir

### Ce qu'est le MLOps

Le **MLOps** applique les principes du DevOps au Machine Learning. C'est l'ensemble des pratiques qui font passer un modèle de l'expérimentation à un système de production fiable et le maintiennent en bonne santé. Le guide d'examen répertorie les idées clés :

- **Expérimentation** : tracer chaque exécution d'entraînement, ses données, son code, ses paramètres et ses résultats, afin de pouvoir les comparer et les reproduire.
- **Processus répétables** : l'entraînement et le déploiement s'exécutent sous forme de pipelines automatisés, et non manuellement depuis un ordinateur portable.
- **Systèmes évolutifs (Scalable)** : le même pipeline fonctionne pour davantage de données, davantage de modèles et davantage d'équipes.
- **Gestion de la dette technique** : les systèmes ML accumulent une dette cachée comme des dépendances de données non documentées, du code de liaison (glue code) et des caractéristiques obsolètes. Le MLOps les rend visibles et les nettoie.
- **Préparation à la production** : modèles versionnés, approbations, plans de retour arrière, sécurité et surveillance avant qu'un modèle ne passe en production.
- **Surveillance des modèles** : observer les données d'entrée et la qualité des prédictions en production.
- **Réentraînement des modèles** : réentraîner sur des données fraîches selon un calendrier ou lorsque la surveillance révèle une dérive.

### Dérive : pourquoi les modèles se dégradent

Un modèle apprend le monde tel qu'il était dans les données d'entraînement. Lorsque le monde change, les performances diminuent.

- **Dérive des données (Data drift)** : les données d'entrée changent. Après que l'hôpital a ajouté des consultations en soirée, les horaires de rendez-vous ont changé.
- **Dérive de concept (Concept drift)** : la relation entre les entrées et le résultat change. Un nouveau service de rappel par SMS a modifié le profil des personnes qui manquent leurs rendez-vous.

**SageMaker Model Monitor** compare les données et prédictions en direct à une référence (baseline) et déclenche des alertes sur la qualité des données, la qualité du modèle, la dérive de biais et la dérive d'attribution des caractéristiques.

### MLOps sur AWS

| Besoin | Fonctionnalité SageMaker AI |
|---|---|
| Automatiser préparation, entraînement, évaluation, enregistrement | SageMaker Pipelines |
| Versionner les modèles, consigner les métriques, approuver pour la production | SageMaker Model Registry |
| Détecter la dérive et les problèmes de qualité | SageMaker Model Monitor |
| Suivre les expériences et les exécutions | Suivi d'expériences SageMaker AI |
| Infrastructure répétable | Infrastructure as Code, CI/CD |

### Métriques de performance du modèle pour la classification

Tout part de la **matrice de confusion** :

| | Réellement positif (absent) | Réellement négatif (présent) |
|---|---|---|
| Prédit positif | Vrai positif (TP) | Faux positif (FP) |
| Prédit négatif | Faux négatif (FN) | Vrai négatif (TN) |

- **Exactitude (Accuracy)** = (TP + TN) / total des prédictions. La part des prédictions justes. Trompeuse lorsque les classes sont déséquilibrées : si seulement 10 % des patients manquent leur rendez-vous, un modèle qui répond toujours « présent » a une exactitude de 90 % et est inutile.
- **Précision (Precision)** = TP / (TP + FP). Parmi les patients signalés, combien ont réellement été absents ? Une précision élevée signifie peu d'appels inutiles. Importante lorsqu'un faux positif est coûteux.
- **Rappel (Recall)** = TP / (TP + FN). Parmi les patients qui ont réellement été absents, combien avons-nous signalés ? Un rappel élevé signifie peu d'absences manquées. Important lorsqu'un faux négatif est coûteux, comme manquer un cas de cancer.
- **Score F1** = 2 x (précision x rappel) / (précision + rappel), la moyenne harmonique des deux. Utile lorsque vous avez besoin d'un équilibre et que les classes sont déséquilibrées.
- **AUC** (aire sous la courbe ROC) résume la performance sur tous les seuils. 0,5 ne vaut pas mieux que le hasard ; 1 est parfait.

Pour la régression, les métriques courantes sont **MAE**, **MSE**, **RMSE** et **R carré (R squared)** : elles mesurent l'écart entre les prédictions et les valeurs réelles.

### Métriques métier

Un modèle peut obtenir de bons scores et tout de même faire perdre de l'argent. Le guide d'examen répertorie les métriques métier à suivre parallèlement aux métriques du modèle :

- **Coût par utilisateur** ou par prédiction : coûts d'hébergement, d'inférence et de support divisés par l'utilisation.
- **Coûts de développement** : personnel, étiquetage des données, calcul pour l'entraînement.
- **Retours clients** : réclamations, scores de satisfaction, retours du personnel sur l'outil.
- **Retour sur investissement (ROI)** : (bénéfice moins coût) / coût sur une période donnée.

## Comment cela fonctionne en pratique

Le responsable ML extrait les prédictions de production du mois dernier et les présences réelles, puis calcule les métriques.

```text
Modèle d'absence : 30 derniers jours (12 000 rendez-vous)

                     Absence réelle    Présence réelle
Absence prédite           540              1 460
Présence prédite          660              9 340

Exactitude (Accuracy) = (540 + 9 340) / 12 000       = 0,82
Précision (Precision) = 540 / (540 + 1 460)          = 0,27
Rappel (Recall)       = 540 / (540 + 660)            = 0,45
F1                    = 2 x 0,27 x 0,45 / (0,27+0,45) = 0,34

Au lancement (jeu de validation) : précision 0,41, rappel 0,72, F1 0,52
```

L'exactitude semble toujours correcte à 0,82, ce qui explique pourquoi personne n'a rien remarqué. La précision et le rappel ont tous deux fortement chuté : le personnel gaspille la majorité des appels, et plus de la moitié des absents ne sont jamais appelés. Cela correspond exactement à la plainte des responsables de clinique.

### Vue métier

```text
Coût d'un créneau de rendez-vous manqué :       120
Absences évitées le mois dernier (estimation) : 540 signalés x 35 % sauvés par l'appel = 189
Bénéfice :                                      189 x 120 = 22 680
Coût : hébergement + 2 000 appels x 3 coût personnel : 1 800 + 6 000 = 7 800
ROI le mois dernier : (22 680 moins 7 800) / 7 800 = 1,9
ROI au lancement (même méthode) :               environ 3,6
```

Le modèle reste rentable, mais deux fois moins qu'au lancement.

### La correction MLOps

Le responsable ML reconstruit le processus avec un pipeline SageMaker Pipelines : extraire les 18 derniers mois de rendez-vous, préparer les caractéristiques, entraîner, évaluer sur le mois le plus récent et n'enregistrer le modèle dans le Model Registry que si le rappel atteint au moins 0,65 et la précision au moins 0,35. Un responsable approuve la nouvelle version avant le déploiement. Model Monitor s'exécute sur les données d'entrée quotidiennes avec des alertes de dérive, et le pipeline se réexécute chaque trimestre. Chaque version dispose désormais de ses données, de son code, de ses métriques et de son approbateur enregistrés.

### Exemple guidé : interpréter l’évolution des mesures selon les coûts de la clinique

Le tableau de 12 000 rendez-vous fournit des données plus utiles que la seule exactitude. Les classes sont déséquilibrées : un modèle peut donc prédire correctement de nombreuses présences tout en manquant une grande part des absences. Une précision de 0.27 signifie que seule une minorité des patients appelés avaient été correctement identifiés ; un rappel de 0.45 signifie que plus de la moitié des absences réelles n’ont pas été repérées. La baisse par rapport aux valeurs de lancement devrait déclencher une vérification des changements d’entrées, de l’étiquetage des résultats et du seuil de fonctionnement, mais elle ne permet pas d’établir une cause unique. Les consultations en soirée et les rappels sont des changements plausibles à étudier, car ils peuvent modifier les motifs d’entrée ou la relation entre les caractéristiques et la présence. Comparez la population actuelle à la référence d’entraînement et vérifiez la qualité des données avant d’interpréter un signal de dérive. Évaluez ensuite si un modèle candidat réentraîné améliore l’équilibre entre les absences manquées et les appels inutiles sur un jeu de validation adapté. Le calcul métier mérite également un examen : une estimation des rendez-vous évités ne prouve pas automatiquement que les appels en sont la cause. Suivez les résultats opérationnels observés ainsi que les mesures du modèle et les coûts, et gardez visibles la version déployée et son approbation afin que le personnel sache quels scores ont guidé son travail.

### Note de révision : garder les mesures métier à côté des scores du modèle

Avant la mise en service d’un remplacement, comparez le nombre prévu d’appels du personnel à la capacité de la clinique et confirmez que la liste de prédictions parvient à la bonne équipe à temps. Documentez le compromis accepté entre les absences manquées et les appels inutiles, puis réévaluez-le après tout changement de seuil. Une comparaison versionnée permet d’interpréter les résultats ultérieurs au lieu de transformer une évolution de mesure en remplacement inexpliqué du modèle.

:::predict Le modèle de prévision des absences affiche maintenant une exactitude de 0.82, une précision de 0.27 et un rappel de 0.45, en baisse par rapport aux valeurs de lancement, tandis que les consultations en soirée et les rappels ont changé. Que devrait examiner la responsable de l’apprentissage automatique ?
Traiter la baisse comme un problème de qualité en production malgré le chiffre d’exactitude. Comparer les entrées et les résultats actuels à la référence pour détecter une dérive des données ou du concept, vérifier les étiquettes et le comportement du seuil, puis évaluer un candidat sur des données mises de côté et comparer le coût des appels du personnel ainsi que les résultats des rendez-vous avant une mise en service approuvée.
:::

:::warning Pièges courants
- **Surveiller uniquement l'exactitude (accuracy).** Sur des données déséquilibrées, l'exactitude masque l'échec. Suivez la précision, le rappel et le F1.
- **Confondre précision et rappel.** La précision demande « parmi mes alertes, combien étaient justes ? ». Le rappel demande « parmi les cas réels, combien en ai-je détecté ? ».
- **Absence de gestion de versions pour les modèles.** Sans registre, vous ne pouvez ni savoir quel modèle est en production ni revenir en arrière.
- **Réentraîner manuellement quand quelqu'un y pense.** Utilisez un pipeline avec une planification ou un déclencheur sur dérive.
- **Ignorer les métriques métier.** Un modèle avec un bon F1 peut tout de même avoir un ROI négatif si son exploitation coûte plus cher que ce qu'il fait économiser.
:::

:::exam-lens Points clés de l'examen
- Décrire les pratiques MLOps : expérimentation, répétabilité, évolutivité, dette technique, préparation à la production, surveillance et réentraînement.
- Nommer SageMaker Pipelines, Model Registry et Model Monitor ainsi que le rôle de chacun.
- Calculer et interpréter l'exactitude, la précision, le rappel et le score F1, et choisir celui qui compte le plus selon un scénario.
- Sélectionner des métriques métier telles que le coût par utilisateur, le coût de développement, les retours clients et le ROI pour évaluer un modèle.
:::

## Résumé

- Le MLOps rend le ML répétable : pipelines, modèles versionnés, approbations, surveillance et réentraînement.
- La dérive des données et la dérive de concept dégradent les modèles ; Model Monitor les détecte.
- La précision limite les fausses alertes, le rappel limite les cas manqués, le F1 équilibre les deux ; l'exactitude trompe sur des données déséquilibrées.
- Les métriques métier comme le coût par utilisateur et le ROI décident si un modèle mérite d'être exploité.
- Conditionnez les nouvelles versions de modèle à des métriques convenues avant qu'elles n'atteignent la production.
