---
id: cdl-l-3.2b
exam: gcp-cdl
lang: fr
title: "Construire avec vos propres données : Gemini Enterprise Agent Platform, Agent Studio, AutoML et BigQuery ML"
summary: "Ce que fait Gemini Enterprise Agent Platform, comment Agent Studio et AutoML permettent aux équipes de construire des modèles et des agents sur leurs propres données, et comment BigQuery ML exécute le machine learning avec SQL."
---

## Scénario

Une chaîne de clubs de fitness perd des adhérents chaque mois de janvier. L'équipe des adhésions conserve toutes les données des membres dans BigQuery : visites, cours, paiements et réclamations. Les analystes maîtrisent bien le SQL, mais n'ont jamais entraîné de modèle. L'équipe marketing souhaite par ailleurs un assistant qui répond aux questions des membres sur les horaires des cours et les règles d'adhésion, à partir des documents de politique du club. Le directeur des opérations ouvre une demande de projet : « Prédire qui va résilier pour pouvoir l'appeler en premier, et offrir aux membres un assistant qui connaît nos règles. Sans nouvelle équipe de data science. »

## Ce qu'il faut savoir

### Gemini Enterprise Agent Platform

**Gemini Enterprise Agent Platform** est la plateforme unifiée de Google Cloud pour construire, déployer et gérer des modèles de machine learning, des applications d'IA générative et des agents d'IA. Au lieu d'outils distincts pour chaque étape, une seule plateforme couvre tout le cycle de vie :

- **Accès aux modèles** : Gemini et de nombreux autres modèles Google, partenaires et open source, disponibles via Model Garden.
- **Construction d'agents et d'applications génératives** : concevoir des prompts, ancrer les réponses dans les données de l'entreprise, connecter des outils et tester les agents.
- **Entraînement de modèles personnalisés** : avec AutoML en low-code, ou avec du code personnalisé dans des frameworks populaires.
- **Déploiement et service** : faire tourner les modèles derrière des points d'accès qui passent à l'échelle.
- **Opérations (MLOps)** : pipelines, supervision, évaluation et gouvernance des modèles en production.

Les cas d'usage métier comprennent les agents de service client, le traitement de documents, les recommandations personnalisées, la prévision de la demande, la détection de fraude et les assistants de connaissances internes.

### Agent Studio

**Agent Studio**, sur Agent Platform, est l'espace de travail où les équipes conçoivent, testent et affinent les prompts, les modèles et les agents. Une équipe peut essayer différents modèles, donner des instructions à un agent, le connecter aux sources de données de l'entreprise pour que ses réponses soient ancrées dans les documents du club, et évaluer les résultats avant la mise en service. Comme il est en grande partie visuel et fondé sur des prompts, les équipes produit et métier peuvent y participer, et pas seulement les ingénieurs.

### AutoML

**AutoML**, sur Agent Platform, entraîne des modèles personnalisés sur vos propres données étiquetées avec peu ou pas de code. Vous fournissez un jeu de données et la cible à prédire ; AutoML gère la création de variables, la sélection du modèle et le réglage. Les objectifs courants sont :

- **Classification** : prédire une catégorie, comme « va résilier » ou « va rester ».
- **Régression** : prédire un nombre, comme les dépenses du mois suivant.
- **Prévision** : prédire une série de valeurs futures, comme la demande quotidienne sur trois mois.

AutoML convient aux équipes disposant de bonnes données et d'une cible claire, mais d'une expertise ML limitée. La qualité du résultat dépend toujours de la qualité et de la taille des données d'entraînement.

### BigQuery ML

**BigQuery ML** permet de créer, entraîner et exécuter des modèles de machine learning directement dans BigQuery, avec le **SQL** standard. Les données n'ont pas besoin d'être exportées vers un autre outil, ce qui fait gagner du temps et réduit les déplacements de données ainsi que le risque de gouvernance associé. Les analystes qui connaissent le SQL peuvent :

- Entraîner des modèles tels que la régression linéaire et logistique, le clustering, les arbres boostés et la prévision de séries temporelles.
- Évaluer les modèles et produire des prédictions avec des fonctions SQL.
- Appeler Gemini et d'autres modèles depuis le SQL pour des tâches comme résumer le texte d'une colonne.

La liberté d'expérimenter est un avantage clé : un analyste peut tester un modèle en un après-midi, le comparer à un autre et itérer sans déplacer les données.

| Option | Qui l'utilise | Où vivent les données | Idéal pour |
|---|---|---|---|
| Gemini avec ancrage (Agent Studio) | Développeurs, équipes métier | Vos documents et bases de données | Assistants et agents sur la connaissance de l'entreprise |
| AutoML | Analystes, développeurs | Jeux de données d'Agent Platform | Prédiction personnalisée avec peu de code |
| BigQuery ML | Analystes SQL | BigQuery | ML rapide sur les données d'entrepôt, sans export |
| Entraînement personnalisé | Ingénieurs ML | N'importe lequel | Contrôle total, architectures de modèles uniques |

### MLOps en termes simples

Un modèle n'est pas terminé une fois entraîné. Le comportement des clients évolue, donc un modèle de résiliation entraîné l'année précédente se dégrade lentement. Le MLOps est la pratique qui consiste à exploiter les modèles en production comme n'importe quel autre système : versionner les données et les modèles, réentraîner selon un calendrier, surveiller la qualité des prédictions et revenir en arrière en cas de mauvais modèle. Agent Platform inclut des pipelines, un registre de modèles et une supervision pour cela. Pour la chaîne de fitness, un pipeline de réentraînement mensuel et un tableau de bord de la précision des prédictions suffisent à garder le modèle utile. Les responsables métier doivent demander qui possède le modèle après sa mise en service, tout comme ils demandent qui possède une application.

## Comment cela fonctionne en pratique

Les analystes construisent le modèle de résiliation dans BigQuery ML.

```sql
-- Train a model that predicts cancellation
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

### Transformer le score en action

Chaque matin, les membres dont la probabilité prédite de résiliation est élevée apparaissent sur une liste d'appels pour le responsable du club. Un tableau de bord Looker suit combien de membres appelés restent. Le modèle est réentraîné chaque mois à mesure que de nouvelles données arrivent.

### Construire l'assistant des membres

L'équipe marketing utilise Agent Studio. Elle choisit un modèle Gemini, rédige les instructions (« répondre uniquement à partir des politiques du club, être amical, transmettre les litiges de facturation au personnel »), connecte les documents de politique et l'horaire des cours comme sources de données, et teste cinquante questions courantes. Après validation par le service juridique, l'assistant est mis en ligne sur le site du club.

### Quand ils choisiraient plutôt AutoML

Si l'équipe des opérations veut plus tard classer des photos d'équipements de salle de sport endommagés signalés par les membres, le SQL n'est pas le bon outil. La classification d'images avec AutoML, entraînée sur des photos étiquetées, conviendrait mieux.

## Pièges courants

- **Exporter les données de l'entrepôt juste pour entraîner un modèle simple.** BigQuery ML entraîne là où les données se trouvent déjà.
- **Supposer qu'AutoML ne nécessite pas de bonnes données.** Il réduit le code, mais pas le besoin de données propres, étiquetées et représentatives.
- **Affiner ou entraîner un modèle alors que l'ancrage suffit.** Pour répondre à partir de documents d'entreprise, ancrer un modèle de fondation est en général plus rapide et plus facile à garder à jour.
- **Mettre un agent en production sans évaluation.** Testez les questions courantes et les cas délicats, et définissez les transferts vers des personnes.
- **Considérer la plateforme comme réservée aux data scientists.** Agent Platform sert aussi les développeurs, les analystes et les équipes métier.

## Points clés de l'examen

- Décrire ce que fait Gemini Enterprise Agent Platform sur l'ensemble du cycle de vie de l'IA, et nommer des cas d'usage.
- Expliquer comment Agent Studio et AutoML aident à construire des modèles et des agents sur les données de l'entreprise.
- Expliquer comment BigQuery ML entraîne et exécute des modèles avec le SQL standard dans BigQuery.
- Choisir entre l'ancrage d'un modèle de fondation, AutoML, BigQuery ML et l'entraînement personnalisé.

## Résumé

- Gemini Enterprise Agent Platform unifie les modèles, les agents, l'entraînement, le service et le MLOps.
- Agent Studio est l'endroit où les équipes conçoivent, ancrent et testent les prompts et les agents.
- AutoML entraîne des modèles personnalisés sur vos données avec peu de code.
- BigQuery ML crée et exécute des modèles en SQL là où vivent les données.
- Choisissez l'option qui correspond à vos compétences, à l'emplacement de vos données et au caractère unique de votre besoin.
