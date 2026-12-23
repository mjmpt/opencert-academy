---
id: cdl-l-3.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: fr
title: "Choisir l'IA de Google Cloud : considérations stratégiques, API préentraînées, Gemini et AI Hypercomputer"
summary: "Comment peser la rapidité, l'effort, la différenciation, les compétences et la flexibilité lors du choix d'une approche d'IA, quelle API préentraînée ou quel modèle convient à un cas d'usage, et ce qu'apporte AI Hypercomputer."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["gemini enterprise agent platform"]
  - url: https://cloud.google.com/vision/docs/features-list
    title: "Cloud Vision API features (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["label", "text"]
  - url: https://cloud.google.com/translate/docs/overview
    title: "Cloud Translation overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["translation"]
  - url: https://cloud.google.com/speech-to-text/docs
    title: "Speech-to-Text documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["Speech-to-Text"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["TPU"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["AI Hypercomputer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Quatre propositions IA, une petite équipe ML
Un transporteur régional de colis ajoute quatre projets à sa feuille de route : transcrire et traduire les appels des conducteurs en cinq langues, lire les étiquettes abîmées depuis les photos de l'entrepôt, proposer un chatbot sympathique pour les mises à jour d'expédition et prévoir des tarifs de fret à partir de dix ans d'historique de routes propriétaire. L'entreprise a une petite équipe d'ingénieurs ML. Le CTO doit choisir les capacités prêtes à l'emploi, celles à ancrer dans des modèles de fondation et celles qui justifient un entraînement personnalisé.
:::

## Cinq facteurs stratégiques pour choisir une approche IA

Google Cloud présente les choix d'architecture IA selon cinq compromis métier :

- **Vitesse de mise en œuvre** : délai avant la valeur attendue. Une API préentraînée s'intègre en quelques jours ; un entraînement personnalisé peut prendre des mois.
- **Effort de développement** : charge nécessaire pour créer, tester, surveiller et réentraîner un modèle.
- **Différenciation métier possible** : les données propriétaires donnent-elles un avantage durable ? Lire une étiquette est une tâche générique ; le prix des routes propres peut améliorer les marges.
- **Compétences techniques requises** : associer le choix aux analystes SQL, développeurs ou spécialistes ML disponibles.
- **Choix et flexibilité** : capacité d'adopter des modèles Google, partenaires ou ouverts et d'en changer plus tard.

| Approche IA | Vitesse de lancement | Effort | Différenciation | Compétences requises |
|---|---|---|---|---|
| **API préentraînée** | La plus rapide | Le plus faible | Faible, tâche générique | Développement applicatif |
| **Modèle de fondation Gemini et ancrage** | Rapide | Faible à moyen | Moyenne | Développeurs et conception d'invites |
| **Personnalisation légère AutoML ou BigQuery ML** | Moyenne | Moyen | Élevée | Analystes ou compétences ML limitées |
| **Entraînement entièrement personnalisé** | Le plus lent | Le plus élevé | La plus élevée | Ingénieurs ML et spécialistes des données |

## API préentraînées, Gemini et ancrage

Les **API préentraînées** donnent rapidement des résultats issus de modèles entraînés par Google, sans jeu de données d'entraînement à fournir :

- **Vision API** détecte des étiquettes, objets, logos, visages, points de repère et texte imprimé ou manuscrit par OCR.
- **Cloud Translation API** traduit du texte dans de nombreuses langues.
- **Speech-to-Text API** convertit une parole enregistrée ou diffusée en transcription.
- **Agent Platform API** fournit un accès programmatique unifié aux fonctions et modèles de Gemini Enterprise Agent Platform.

**Gemini** est la famille de modèles de fondation multimodaux de Google. Elle raisonne sur le texte, le code, l'image, l'audio et la vidéo. Avec **Gemini Enterprise Agent Platform**, les équipes connectent Gemini, des modèles partenaires ou ouverts aux données internes en direct grâce à l'**ancrage**. Les réponses peuvent ainsi refléter l'état récent d'un colis sans réentraîner les poids du modèle. Envisagez le **réglage fin** ou l'entraînement personnalisé seulement si invites et ancrage ne suffisent pas.

```oca-lab
{
  "id": "cdl-3-2-ai-choice-branch",
  "type": "branch",
  "title": "Arbre de décision : choisir une offre IA Google Cloud",
  "prompt": "Associez un problème métier réel à l'approche Google Cloud qui fournit la différenciation requise avec le moins de délai et d'effort.",
  "trademark": "Exercice illustratif de sélection IA pour Google Cloud Digital Leader. Google Cloud, Gemini, Vision API, Cloud Translation API, Speech-to-Text, BigQuery ML et AI Hypercomputer sont des marques de Google LLC. OpenCert Academy n'est pas affiliée à Google.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "La tâche est-elle courante et peu différenciante, comme lire une étiquette, traduire ou transcrire ?",
      "choices": [
        {
          "label": "Oui : vision, traduction ou transcription standard",
          "outcome": "API préentraînée (Vision, Translation ou Speech-to-Text)",
          "verdict": "best",
          "explain": "Choisissez une API prête à l'emploi. Elle peut être lancée en quelques jours sans entraînement ML et libère les ingénieurs pour les tâches différenciantes."
        },
        {
          "label": "Non : connaissances métier, raisonnement personnalisé ou prédiction propriétaire nécessaires",
          "next": "a2"
        },
        {
          "label": "Entraîner un modèle OCR pour des étiquettes imprimées courantes avant de tester Vision API",
          "outcome": "Entraînement supplémentaire avant de valider le besoin",
          "verdict": "avoid",
          "explain": "Testez d’abord Vision API sur des étiquettes représentatives. Annoter des données et exploiter un modèle personnalisé demande du travail. Envisagez cet entraînement si le test ne satisfait pas votre objectif mesuré de précision."
        }
      ]
    },
    "a2": {
      "prompt": "Que doit produire l'application ?",
      "choices": [
        {
          "label": "Réponses de conversation, résumés ou brouillons appuyés sur des documents et bases internes en direct",
          "outcome": "Gemini via Agent Platform avec ancrage",
          "verdict": "best",
          "explain": "L'ancrage connecte Gemini aux dossiers internes récents au moment de la requête, avec bien moins d'effort qu'un réentraînement personnalisé."
        },
        {
          "label": "Prédictions numériques ou classifications à partir de tables structurées propriétaires",
          "outcome": "BigQuery ML ou AutoML",
          "verdict": "best",
          "explain": "Commencez par BigQuery ML, avec SQL là où sont les données, ou AutoML plutôt que par un réseau neuronal entièrement personnalisé."
        },
        {
          "label": "Modèle propriétaire très spécialisé exigeant un contrôle complet et des GPU ou TPU",
          "outcome": "Entraînement personnalisé sur Agent Platform et AI Hypercomputer",
          "verdict": "best",
          "explain": "Réservez l'entraînement personnalisé aux avantages concurrentiels majeurs soutenus par des ingénieurs ML dédiés."
        }
      ]
    }
  }
}
```

## AI Hypercomputer : matériel, logiciels ouverts et consommation flexible

Quand les équipes entraînent ou servent de grands modèles de fondation ou des modèles personnalisés, **AI Hypercomputer** réunit trois couches dans un système de supercalcul intégré :

- **Matériel optimisé pour la performance** : GPU haute performance et **TPU (Tensor Processing Unit)** personnalisés par Google, conçus pour les calculs des réseaux neuronaux à grande échelle.
- **Logiciels ouverts et orchestration** : prise en charge directe de PyTorch, JAX, TensorFlow et Kubernetes avec **GKE**.
- **Modes de consommation flexibles** : capacité à la demande, remises pour usage engagé, **Spot VM** pour entraînement tolérant aux interruptions et **Dynamic Workload Scheduler** pour réserver des accélérateurs rares.

La plupart des entreprises utilisent AI Hypercomputer **indirectement** via des services gérés comme Gemini. Les équipes spécialisées accèdent aux accélérateurs directement pour entraîner à grande échelle des modèles propriétaires.

## Prioriser les quatre propositions du transporteur

```text
Proposition                 Différencie ?  Voie Google Cloud recommandée              Délai
--------------------------  -------------  -----------------------------------------  ---------
Transcriptions d'appels     Non            Speech-to-Text et Cloud Translation API   2 semaines
Étiquettes abîmées          Non            Vision API, détection de texte OCR        2 semaines
Chat de suivi d'expédition  Modérément     Gemini sur Agent Platform, ancrage base   1 mois
Prix de routes propriétaire Oui            Modèle personnalisé, Spot GPU             1 trimestre
```

Cet ordre évite à la petite équipe ML de recréer des fonctions de perception déjà résolues. Les travaux personnalisés se concentrent sur la tarification des routes qui protège réellement la marge.

## Ancrage, réglage et maîtrise du coût

Les dirigeants passent parfois de « l'invite ne connaît pas notre politique de remboursement » à « entraînons notre propre grand modèle ». Google Cloud offre plutôt une progression où chaque étape ajoute de l'effort seulement si nécessaire :

1. **Conception des invites** : préciser directement le rôle, la forme de sortie, les contraintes et les exemples. Aucun coût d'entraînement ; quelques heures suffisent souvent.
2. **Ancrage (RAG)** : connecter Gemini à des bases internes approuvées, PDF ou index de recherche en direct au moment de la requête. Les réponses s'appuient sur les faits à jour et les hallucinations diminuent sans réentraîner les poids.
3. **Réglage fin ou par adaptateur** : adapter le comportement avec des exemples de domaine quand style, terminologie ou format doivent rester cohérents à travers des milliers d'appels.
4. **Entraînement complet personnalisé** : réserver cette option aux avantages concurrentiels propriétaires avec des données étiquetées uniques, des ingénieurs ML et les GPU ou TPU d'**AI Hypercomputer**.

Pour l'entraînement volumineux et l'inférence par lots, combiner les **Spot VM** à bas prix, mais interruptibles, avec des points de reprise réduit la facture. **Dynamic Workload Scheduler** réserve des accélérateurs rares selon les échéances. Mesurez le **coût par 1 000 requêtes** ou le **coût par ticket résolu** pour relier l'investissement IA à une marge durable.

## Prévoir les modèles hybrides, partenaires et ouverts

L'IA évolue vite ; un modèle de pointe aujourd'hui peut être dépassé dans l'année. Construire un flux autour d'un nom de modèle codé en dur crée un **enfermement** évitable. **Gemini Enterprise Agent Platform** permet d'évaluer Gemini, des modèles partenaires et des modèles à poids ouverts dans une API gouvernée. Les modèles d'invites, les bases d'ancrage et les évaluations restent portables. Ce **choix et cette flexibilité** aident à améliorer la qualité ou réduire la latence sans réécrire les applications chaque trimestre.

Associez chaque API externe ou modèle de fondation à une vérification d'usage des données et de confidentialité : confirmez les lieux de traitement régionaux, auditez les portées IAM des comptes de service et définissez des alertes de budget **Cloud Billing**.

## Lancer des pilotes rigoureux avant le déploiement d'entreprise

Lancez les projets IA sous forme de pilotes courts avec des critères de sortie mesurables. Définissez d'abord une référence de précision humaine ou de délai. Testez Vision, Translation, Speech-to-Text ou Gemini sur des cas internes réalistes. Documentez latence et coût par appel, puis ne passez en production que si les indicateurs métier s'améliorent. Le démarrage limité protège le temps des ingénieurs et renforce la confiance des dirigeants. Comparez les résultats à des mesures métier pour financer les capacités qui améliorent la rapidité client, la précision ou la marge plutôt que de suivre la nouveauté. Réévaluez les modèles chaque trimestre quand Google Cloud publie de nouvelles capacités Gemini et de nouvelles options d'accélérateurs ou d'API.

:::predict Une équipe sans ingénieur ML veut entraîner de zéro un modèle OCR personnalisé pour lire les codes-barres de l'entrepôt. Quelle recommandation est la plus judicieuse ?
Utilisez la **Cloud Vision API préentraînée**. Lire des étiquettes est une tâche générique déjà bien résolue ; l'entraînement personnalisé gaspillerait des mois et du budget sans différenciation concurrentielle.
:::

:::warning Commencez par les invites et l'ancrage avant le réglage fin
De nombreux projets d'IA générative se lancent trop tôt dans un réglage coûteux. Testez d'abord des invites claires avec un **ancrage** aux données d'entreprise en direct. Passez au réglage fin ou à un modèle personnalisé seulement si l'évaluation montre que les solutions simples échouent.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-3.2
Pesez **vitesse, effort, différenciation, expertise et flexibilité**. Associez **Vision API**, **Translation API**, **Speech-to-Text**, **Gemini et Agent Platform** et **BigQuery ML** aux scénarios. Retenez les trois piliers d'**AI Hypercomputer** : **GPU et TPU**, **logiciels ouverts** et **consommation flexible**.
:::
