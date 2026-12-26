---
id: aif-l-1.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: fr
title: 'Cycle de vie du développement IA/ML : étapes du pipeline, sources de modèles et options de production'
summary: Les étapes d'un pipeline ML de l'objectif métier à la surveillance, l'origine des modèles, la manière dont ils sont servis en production
  et les services AWS qui soutiennent chaque étape.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/feature-store.html
  title: Amazon SageMaker Feature Store
  checked: 2026-11-24
  expect:
  - feature store
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - kiro
  - amazon quick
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
Un fournisseur d'électricité souhaite prédire quels transformateurs de son réseau risquent de tomber en panne dans les 90 prochains jours, afin que les équipes de terrain puissent les remplacer avant une coupure. Un data scientist a construit un modèle prometteur dans un notebook au trimestre dernier, mais personne ne sait comment le mettre en production, qui en est responsable ni comment maintenir sa précision. Le responsable des opérations ouvre un ticket : « Il nous faut un processus répétable, des données jusqu'au modèle en production, avec des étapes claires et des services AWS nommés, avant de financer la phase deux. » L'architecte cloud définit le cycle de vie.
:::

## Ce qu'il faut savoir

### Les étapes d'un pipeline ML

Le Machine Learning Lens d'AWS Well-Architected décrit le cycle de vie ML comme un ensemble de phases. Concrètement :

1. **Objectif métier et cadrage du problème.** Quelle décision le modèle va-t-il appuyer, et comment mesurer le succès ? « Réduire de 20 % les pannes imprévues de transformateurs » est un objectif. Le cadrage le transforme en tâche ML : classification binaire, panne dans les 90 jours oui ou non.
2. **Collecte des données.** Rassembler les relevés de capteurs, les dossiers de maintenance, la météo et l'âge des équipements depuis leurs systèmes sources vers un stockage central tel qu'Amazon S3.
3. **Préparation des données (prétraitement).** Nettoyer les valeurs manquantes, corriger les unités, joindre les sources et diviser en ensembles d'entraînement, de validation et de test.
4. **Ingénierie des caractéristiques (Feature engineering).** Transformer les données brutes en entrées exploitables par le modèle, comme « température moyenne de l'huile sur 30 jours » ou « années depuis le dernier entretien ». Les caractéristiques peuvent être stockées et partagées dans un magasin de caractéristiques (Feature Store).
5. **Étiquetage.** Pour l'apprentissage supervisé, chaque exemple d'entraînement a besoin de la bonne réponse. Ici : ce transformateur est-il tombé en panne dans les 90 jours suivant le relevé ?
6. **Entraînement du modèle.** Exécuter l'algorithme sur les données d'entraînement.
7. **Réglage des hyperparamètres.** Tester différents paramètres de l'algorithme (tels que la profondeur d'arbre ou le taux d'apprentissage) et conserver les meilleurs.
8. **Évaluation.** Mesurer le modèle sur des données qu'il n'a jamais vues, à l'aide des métriques choisies lors du cadrage.
9. **Déploiement.** Rendre le modèle disponible pour l'inférence : un point de terminaison, une tâche par lots ou une API.
10. **Surveillance et retour d'information.** Observer le modèle en production, détecter les dérives des données ou de la qualité, et réinjecter de nouvelles données étiquetées dans le réentraînement.

Le pipeline est une boucle, pas une ligne droite. Les résultats de la surveillance renvoient du travail vers la collecte de données et l'entraînement.

### Services AWS pour chaque étape

| Étape | Service ou fonctionnalité AWS |
|---|---|
| Collecter et stocker les données | Amazon S3, AWS Glue |
| Préparer les données | SageMaker Data Wrangler, AWS Glue |
| Stocker et partager les caractéristiques | SageMaker Feature Store |
| Étiqueter les données | SageMaker Ground Truth |
| Entraîner et régler | Tâches d'entraînement SageMaker AI, réglage automatique de modèle |
| Construire sans code | SageMaker Canvas |
| Modèles pré-entraînés et ouverts | SageMaker JumpStart, Amazon Bedrock |
| Enregistrer et approuver les modèles | SageMaker Model Registry |
| Déployer | Points de terminaison SageMaker AI, batch transform |
| Surveiller | SageMaker Model Monitor |
| Automatiser l'ensemble du flux | SageMaker Pipelines |

Le guide d'examen cite également **Amazon Quick**, un espace de travail où les utilisateurs métier exploitent des données, des rapports et des assistants d'IA, et **Kiro**, un outil d'IA AWS pour les développeurs qui aide à écrire et modifier du code. Vous devez simplement situer leur rôle : Quick du côté des utilisateurs métier, Kiro du côté des développeurs, Bedrock et SageMaker AI pour construire et exécuter des modèles.

### D'où viennent les modèles

- **Modèles pré-entraînés open source ou tiers.** Vous partez d'un modèle déjà entraîné par quelqu'un d'autre sur de grands volumes de données. SageMaker JumpStart et Amazon Bedrock en proposent de nombreux. Cela économise du temps et des coûts d'entraînement.
- **Modèles ajustés (Fine-tuned).** Vous prenez un modèle pré-entraîné et poursuivez son entraînement sur vos propres données pour votre tâche.
- **Modèles personnalisés entraînés de zéro.** Vous construisez le modèle vous-même sur vos propres données. Pour des problèmes tabulaires comme la défaillance de transformateurs, c'est courant et abordable. Pour les grands modèles de fondation, l'entraînement complet de zéro en vaut rarement le coût.

### Façons d'utiliser un modèle en production

| Option | Ce que cela signifie | Compromis |
|---|---|---|
| Service d'API géré | Appeler un modèle hébergé par le fournisseur, comme un modèle de fondation dans Amazon Bedrock | Aucune infrastructure à gérer ; paiement à l'usage ; moins de contrôle sur l'environnement d'exécution |
| API auto-hébergée | Déployer le modèle sur votre propre point de terminaison, comme un point de terminaison SageMaker AI ou des conteneurs que vous exécutez | Contrôle complet et personnalisation ; vous dimensionnez, mettez à l'échelle, corrigez et payez la capacité |

## Comment cela fonctionne en pratique

L'architecte rédige le plan du cycle de vie pour la phase deux.

```text
Modèle de panne de transformateur : plan de cycle de vie (ticket OPS-3310)

Objectif    Réduire de 20 % les pannes imprévues de transformateurs en 12 mois
Cadrage     Classification binaire : panne sous 90 jours (oui/non), score hebdomadaire par équipement
Données     Exports capteurs SCADA + système de maintenance + météo -> s3://grid-ml-raw/
Préparation Tâche AWS Glue nocturne : nettoyer, joindre, agréger par équipement et par semaine
Features    oil_temp_avg_30d, load_peak_7d, age_years, days_since_service
            -> SageMaker Feature Store (partagé avec l'équipe fiabilité)
Étiquettes  Issues des historiques de pannes : failed_within_90d = 1 / 0
Entraînement Tâche d'entraînement SageMaker AI, algorithme intégré XGBoost, réglage sur le rappel (recall)
Évaluation  Année mise de côté 2025, rappel minimal 0,75 pour une précision de 0,30
Enregistrement SageMaker Model Registry, statut PendingManualApproval
Déploiement Batch transform chaque lundi à 05h00 -> liste pour les équipes de terrain
Surveillance SageMaker Model Monitor sur les données d'entrée ; revue trimestrielle du rappel
Réentraînement Chaque trimestre, ou lorsqu'une alarme de dérive se déclenche
```

### Pourquoi le traitement par lots et l'auto-hébergement ici

Les équipes de terrain planifient leur semaine le lundi matin. Personne n'a besoin d'un score en quelques millisecondes, donc un batch transform hebdomadaire coûte moins cher qu'un point de terminaison en temps réel. Le modèle est un modèle XGBoost personnalisé sur les données propres du fournisseur d'électricité : il est donc auto-hébergé sur SageMaker AI plutôt qu'appelé via une API de FM gérée.

### Qui est responsable de quoi

Le plan désigne un responsable par étape : l'équipe d'ingénierie des données gère la collecte et la préparation, le data scientist gère l'entraînement et l'évaluation, le responsable des opérations approuve les modèles dans le registre, et l'équipe plateforme gère le déploiement et la surveillance. Une responsabilité claire est ce qui a transformé un notebook en produit.

### Exemple guidé : rendre le cycle de vie vérifiable à chaque transfert

Le notebook de la compagnie d’électricité est une expérience, pas encore un processus de production. Au cadrage, consignez la période de risque, la fréquence d’évaluation et la mesure métier afin que le pipeline de données et l’évaluation servent le même objectif. Attribuez un responsable à chaque source de données et conservez un instantané reproductible ou une référence de version. La préparation devrait documenter les jointures, les valeurs manquantes et les calculs de caractéristiques afin que l’exécution suivante produise des entrées comparables. Les enregistrements d’entraînement doivent relier le code, les données et les paramètres à un artefact de modèle. L’évaluation devrait utiliser des exemples mis de côté et la mesure qui reflète le coût opérationnel des pannes manquées par rapport aux inspections inutiles. Avant le déploiement, consignez qui vérifie le résultat et approuve la mise en service. Après le lancement, enregistrez la version du modèle avec chaque score et surveillez les données d’entrée ainsi que la qualité du modèle par rapport à la référence. Un changement détecté par la surveillance devrait créer une tâche de vérification, sans réentraînement silencieux ni remplacement de l’artefact déployé. Le tableau des responsabilités de l’équipe devrait couvrir la collecte, les caractéristiques, l’entraînement, l’approbation, l’exploitation du point de terminaison ou du traitement par lots et le réentraînement. Ces traces permettent aux équipes d’exploitation d’expliquer quel modèle a produit une liste hebdomadaire, de la reproduire et de revenir à une version antérieure de mauvaise qualité. Elles révèlent aussi si le résultat du modèle justifie encore le coût de collecte et de traitement des données.

### Examen de mise en service : conserver une voie de retour arrière

La compagnie d’électricité devrait comparer les résultats du modèle candidat au processus d’exploitation actuel, et pas seulement aux mesures de son notebook. Documentez la taille attendue de la liste hebdomadaire, le coût d’envoyer des équipes sur des transformateurs en bon état et le risque de manquer une panne imminente. Conservez le modèle précédemment approuvé afin de pouvoir revenir à cette version si la nouvelle en produit un changement inattendu. Une liste de scores devrait indiquer la version du modèle et l’heure de génération, et les retours du terrain ne devraient être transmis à l’équipe comme données étiquetées qu’après validation. Ces décisions relient la surveillance technique à un responsable de service redevable et à une réponse concrète lorsque la qualité change.

:::predict Le modèle de transformateur semblait prometteur dans un notebook, mais personne ne peut désigner son responsable en production ni reproduire son entraînement. Quelles traces du cycle de vie la deuxième phase devrait-elle exiger ?
Exiger un pipeline reproductible et versionné, depuis les données collectées et préparées jusqu’aux caractéristiques, aux étiquettes, à l’entraînement, au réglage et à l’évaluation sur des données mises de côté. Enregistrer le modèle avec une approbation nominative, consigner la version déployée avec les scores, attribuer la responsabilité de la surveillance et du réentraînement, et définir la mesure opérationnelle qui justifie la poursuite de son utilisation.
:::
```oca-lab
{
  "id": "aif-c01-transformer-lifecycle-release",
  "type": "branch",
  "title": "Transformer le notebook sur les transformateurs en modèle de production contrôlé",
  "start": "repeat",
  "nodes": {
    "repeat": {
      "prompt": "La compagnie d’électricité dispose d’un notebook prometteur, mais ne peut pas reproduire son entraînement ni nommer le responsable du modèle. Que devrait établir en premier le plan de la deuxième phase ?",
      "choices": [
        {
          "label": "Versionner les données, le code, les caractéristiques et la configuration d’entraînement dans un pipeline reproductible avec des responsables désignés pour chaque étape.",
          "verdict": "best",
          "outcome": "L’équipe peut reproduire une exécution et déterminer qui est responsable à chaque transfert.",
          "explain": "Un notebook à lui seul ne décrit pas un processus de production reproductible. Relier les entrées, le code, les paramètres et les responsables assure la traçabilité de l’entraînement.",
          "next": "promote"
        },
        {
          "label": "Déployer directement le résultat du notebook et laisser chaque équipe de terrain décider quelle liste de scores est à jour.",
          "verdict": "avoid",
          "outcome": "Des équipes différentes pourraient agir à partir d’artefacts de modèle non suivis, sans évaluation reproductible ni responsable désigné.",
          "explain": "La production exige une version de modèle connue, un déploiement contrôlé et des responsabilités claires. Une diffusion informelle ne fournit aucune trace du cycle de vie."
        }
      ]
    },
    "promote": {
      "prompt": "L’exécution reproductible produit un modèle candidat. Quelle étape de validation doit avoir lieu avant que les équipes utilisent ses scores hebdomadaires ?",
      "choices": [
        {
          "label": "L’évaluer sur des données mises de côté selon la mesure de panne convenue, enregistrer le candidat et exiger une approbation nominative avant le déploiement.",
          "verdict": "best",
          "outcome": "L’artefact mis en service dispose de données probantes documentées et d’une personne approbatrice redevable.",
          "explain": "L’évaluation sur des données mises de côté vérifie la généralisation, et l’enregistrement avec approbation rend vérifiable le choix de production. La mesure devrait refléter l’objectif opérationnel énoncé."
        },
        {
          "label": "Mettre en service l’exécution la plus récente, car une date d’entraînement récente prouve qu’elle est plus précise.",
          "verdict": "avoid",
          "outcome": "Un modèle plus récent pourrait parvenir aux équipes sans preuve que sa qualité respecte les exigences de la compagnie d’électricité.",
          "explain": "La récence ne constitue pas un résultat d’évaluation. Comparez les performances du candidat sur des données inédites et conservez une trace d’approbation avant sa mise en service."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Sauter le cadrage du problème.** Sans cible claire ni métrique de succès, l'équipe ne peut pas juger si le modèle est suffisamment bon.
- **Laisser fuiter les données de test dans l'entraînement.** Si le jeu de test influence l'entraînement ou la conception des caractéristiques, les scores d'évaluation paraissent meilleurs que les performances réelles.
- **Considérer le déploiement comme la fin.** Les modèles se dégradent à mesure que les données changent. La surveillance et le réentraînement font partie du cycle de vie.
- **Entraîner un modèle de fondation de zéro.** Partez d'un modèle pré-entraîné et adaptez-le ; le pré-entraînement complet coûte beaucoup plus cher.
- **Confondre Ground Truth et Model Monitor.** Ground Truth étiquette les données avant l'entraînement. Model Monitor surveille les modèles après le déploiement.
:::

:::exam-lens Points clés de l'examen
- Classer les étapes du pipeline ML dans l'ordre et indiquer ce que chacune produit.
- Nommer le service AWS qui prend en charge une étape donnée (Ground Truth, Feature Store, Data Wrangler, Model Registry, Model Monitor, Pipelines).
- Décrire les sources de modèles : modèles open source pré-entraînés, modèles ajustés (fine-tuned) et entraînement personnalisé.
- Comparer un service d'API géré et une API auto-hébergée pour utiliser un modèle en production.
- Reconnaître où se situent Amazon Bedrock, SageMaker AI, Amazon Quick et Kiro.
:::

## Résumé

- Le cycle de vie ML va de l'objectif métier à la surveillance en passant par les données, les caractéristiques, l'entraînement, l'évaluation et le déploiement, puis boucle en retour.
- SageMaker AI couvre la majorité des étapes : Ground Truth, Feature Store, entraînement, Model Registry, points de terminaison, Model Monitor, Pipelines.
- Les modèles proviennent de sources pré-entraînées, d'un ajustement fin (fine-tuning) ou d'un entraînement personnalisé.
- Les API gérées suppriment la gestion d'infrastructure ; les points de terminaison auto-hébergés offrent plus de contrôle moyennant plus d'efforts.
- Désignez un responsable pour chaque étape afin que le modèle reste maintenu.
