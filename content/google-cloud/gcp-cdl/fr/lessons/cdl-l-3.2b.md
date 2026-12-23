---
id: cdl-l-3.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: fr
title: "Construire avec vos propres données : Gemini Enterprise Agent Platform, Agent Studio, AutoML et BigQuery ML"
summary: "Ce que fait Gemini Enterprise Agent Platform, comment Agent Studio et AutoML permettent aux équipes de construire des modèles et des agents sur leurs propres données, et comment BigQuery ML exécute le machine learning avec SQL."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Gemini Enterprise Agent Platform", "AutoML"]
  - url: https://cloud.google.com/vertex-ai/docs/beginner/beginners-guide
    title: "Beginner's guide to AutoML (Gemini Enterprise Agent Platform documentation)"
    checked: 2026-11-24
    expect: ["AutoML"]
  - url: https://cloud.google.com/bigquery/docs/bqml-introduction
    title: "Introduction to AI and ML in BigQuery (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["SQL", "BigQuery ML"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Garder les membres d'une salle de sport grâce au SQL existant
Une chaîne régionale de salles de sport perd des membres chaque janvier après les fortes inscriptions du Nouvel An. Chaque visite, réservation de cours, paiement et réclamation se trouve déjà dans **BigQuery**. Les analystes métier maîtrisent SQL, mais pas les bibliothèques ML Python. Le marketing veut aussi un assistant web répondant aux questions sur la base des politiques officielles et des horaires de cours. Le directeur des opérations fixe une contrainte : livrer vite les deux fonctions sans embaucher une nouvelle équipe de science des données.
:::

## Gemini Enterprise Agent Platform et Agent Studio

**Gemini Enterprise Agent Platform** réunit le cycle de vie IA et ML de Google Cloud dans un environnement gouverné, au lieu d'assembler des outils isolés :

- **Accès aux modèles avec Model Garden** : choisir Gemini, des modèles de fondation partenaires ou ouverts à travers une API cohérente.
- **Agents et applications génératives** : concevoir des invites, ancrer les réponses dans les documents ou bases de l'entreprise, relier des outils et tester le comportement.
- **Entraînement personnalisé** : créer des modèles prédictifs avec **AutoML** à faible code ou entraîner avec PyTorch et TensorFlow.
- **Déploiement et service** : exposer des points de prédiction gérés et évolutifs, protégés par IAM et les contrôles VPC.
- **Cycle MLOps** : automatiser les pipelines, versions de registre de modèles, surveillance de dérive et gouvernance.

Dans cette plateforme, **Agent Studio** fournit un espace visuel où développeurs, analystes et responsables produit prototypent des invites, comparent les réponses des modèles, relient des sources de connaissance pour l'**ancrage** et évaluent le comportement avant de publier un assistant.

## AutoML et BigQuery ML

Deux voies accessibles permettent aux organisations sans grande équipe ML de créer des modèles prédictifs à partir de leurs propres données :

| Capacité | **Agent Studio (Gemini)** | **AutoML** | **BigQuery ML** | **Entraînement personnalisé** |
|---|---|---|---|---|
| Constructeur principal | Développeurs et produit | Analystes, développeurs | **Analystes SQL** | Ingénieurs ML |
| Emplacement des données | Documents et bases connectés | Jeux de Agent Platform | Directement dans **BigQuery** | Toute source de stockage |
| Adapté à | Assistants et agents de connaissance | ML tabulaire ou image avec peu de code | Attrition et prévisions par SQL | Architectures nouvelles |
| Code requis | Faible, visuel et invites | Très faible, interface ou API | SQL standard seulement | Python et frameworks complets |

**AutoML** automatise l'ingénierie des caractéristiques, le choix d'algorithme et le réglage des hyperparamètres pour trois objectifs : **classification** (catégorie, par exemple « annulera » ou « restera »), **régression** (valeur continue, comme les dépenses du mois prochain) et **prévision** (série temporelle future, comme la demande hebdomadaire de cours). La qualité dépend toujours de données d'entraînement propres et étiquetées.

**BigQuery ML** évite les déplacements inutiles de données. Les analystes créent, évaluent et exécutent des modèles dans l'entrepôt avec du **SQL** (`CREATE MODEL`, `ML.PREDICT`). Les tables client sensibles restent dans le périmètre de gouvernance BigQuery. L'expérimentation passe de semaines à quelques heures et le risque de conformité diminue. Les équipes peuvent aussi appeler **Gemini** depuis SQL pour résumer de grands volumes de commentaires.

## Pourquoi MLOps reste nécessaire après le lancement

Un modèle prédictif n'est pas « terminé » quand l'entraînement initial s'achève. Les habitudes saisonnières, changements de prix et concurrents peuvent dégrader sa précision, phénomène appelé **dérive de modèle**. **MLOps** applique les pratiques d'ingénierie de production à l'IA : versionner jeux de données et artefacts, automatiser le réentraînement planifié, suivre la qualité des prédictions en direct et revenir à un modèle précédent si le nouveau se dégrade. Chaque modèle en production a un propriétaire responsable de sa précision et de son coût.

## Évaluer les annulations de la salle directement dans BigQuery

Les analystes SQL entraînent et évaluent un modèle de désabonnement par régression logistique, sans exporter un seul CSV :

```sql
-- Entraîner un classifieur de désabonnement dans BigQuery
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Évaluer les membres actuellement actifs
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

Chaque matin, les identifiants à haut risque alimentent la liste d'appels des responsables. Un tableau Looker suit l'effet sur la rétention. En parallèle, le marketing connecte Gemini dans **Agent Studio** aux politiques PDF et horaires officiels, teste cinquante questions réalistes et vérifie que les litiges de facturation passent à un humain avant de publier l'assistant. Plus tard, **AutoML** peut classifier des photos de tapis de course cassés, tâche adaptée à des images non structurées plutôt qu'à des tables SQL.

## Gouvernance, sécurité et évaluation dans Agent Platform

Les responsables évaluent la confidentialité, les accès et la traçabilité, pas seulement une démonstration de modèle. Dans **Gemini Enterprise Agent Platform**, les données restent gouvernées dans les limites du projet Google Cloud selon les privilèges minimaux **IAM**, **VPC Service Controls** et **Cloud Audit Logs**. Les points de terminaison de modèle, connecteurs de connaissance ancrée et appels d'outils héritent des contrôles d'entreprise au lieu de créer des API invisibles aux équipes IT.

Avant publication, les prototypes d'**Agent Studio** passent des suites d'évaluation structurées :

- **Ancrage factuel** : réponses fondées sur les politiques vérifiées et refus d'inventer une règle ou réduction inexistante.
- **Sécurité et conformité** : essais contre les tentatives de contournement, contenus offensants et demandes d'extraction de données personnelles.
- **Budgets de latence et coût** : mesure du temps médian et des jetons par conversation pour maîtriser les campagnes de forte audience.
- **Transfert humain clair** : litige de facturation, menace de résiliation ou colère déclenche le transfert à une personne avec un résumé concis.

## Relier MLOps aux résultats métier mesurables

Attribuez à chaque modèle déployé un tableau de bord d'**indicateurs métier**, revu chaque mois avec les mesures de précision. Prédire les annulations n'aide que si les appels sauvent des abonnements. Associer les prédictions **BigQuery ML** au suivi de rétention **Looker** montre si les appels justifient leur coût de main-d'œuvre et signale les changements saisonniers qui demandent un nouvel entraînement.

## Mettre en pratique les transferts d'agents et les retours continus

Traitez les invites, index d'ancrage et définitions de modèle comme des **logiciels de production** : gardez les modèles d'invites et requêtes SQL dans Git, exigez une revue par les pairs avant toute modification des instructions client, versionnez les instantanés de données et prévoyez un retour en un clic si la précision baisse. Quand un modèle BigQuery ML signale un faux positif ou qu'un assistant Agent Studio transmet une question inconnue, ajoutez le cas à un jeu d'évaluation. Chaque version mensuelle devient ainsi plus sûre et mieux alignée. Un propriétaire de modèle et des alertes automatiques de précision et latence évitent une dégradation invisible. Pour tout besoin de réseau neuronal personnalisé, commencez par l'option simple : SQL dans **BigQuery ML**, **AutoML** à faible code ou invites ancrées dans **Agent Studio**.

:::predict Une analyste veut prévoir le chiffre d'affaires du trimestre à partir de tables historiques propres déjà dans BigQuery, sans apprendre Python ni déplacer les données personnelles des clients. Quel outil choisir ?
**BigQuery ML.** Les analystes entraînent, évaluent et prédisent dans BigQuery avec du **SQL** standard. Cela évite les exports et conserve les règles de gouvernance.
:::

:::warning AutoML et Agent Studio réduisent le code, pas le besoin d'évaluation
Un outil à faible code n'excuse ni des étiquettes médiocres ni l'absence de tests. Avant d'ouvrir un agent génératif aux clients, évaluez cas limites, politiques de sécurité et règles de **transfert à une personne**.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-3.2b
Expliquez comment **Gemini Enterprise Agent Platform** réunit modèles, agents, entraînement, service et **MLOps**. Distinguez **Agent Studio**, pour les invites visuelles et l'ancrage, **AutoML**, pour classification, régression et prévisions à faible code, **BigQuery ML**, pour le SQL dans l'entrepôt sans export, et l'entraînement personnalisé.
:::
