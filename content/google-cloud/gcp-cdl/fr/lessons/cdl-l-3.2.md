---
id: cdl-l-3.2
exam: gcp-cdl
lang: fr
title: "Choisir l'IA de Google Cloud : considérations stratégiques, API préentraînées, Gemini et AI Hypercomputer"
summary: "Comment peser la rapidité, l'effort, la différenciation, les compétences et la flexibilité lors du choix d'une approche d'IA, quelle API préentraînée ou quel modèle convient à un cas d'usage, et ce qu'apporte AI Hypercomputer."
---

## Scénario

Une entreprise de logistique a quatre idées d'IA sur son tableau d'innovation. Le service client veut transcrire et traduire les appels des chauffeurs dans cinq langues. L'équipe d'entrepôt veut lire les étiquettes des colis endommagés à partir de photos. Le marketing veut un chatbot qui rédige les mises à jour d'expédition sur un ton amical. L'équipe tarification veut un modèle entraîné sur dix ans de données de trajets propres à l'entreprise pour établir les prix, qu'elle considère comme son principal avantage concurrentiel. Le directeur technique dispose d'une petite équipe ML et pose la question : « Lesquelles de ces idées achetons-nous, lesquelles construisons-nous, et sur quelle base ? »

## Ce qu'il faut savoir

### Considérations stratégiques

Le guide de l'examen cite cinq facteurs à peser lors du choix d'une solution d'IA de Google Cloud :

- **Rapidité de mise en œuvre** : à quelle vitesse vous avez besoin de résultats. Les API préentraînées fonctionnent en quelques jours.
- **Effort de développement** : le travail que l'équipe doit fournir pour construire, entraîner et maintenir la solution.
- **Potentiel de différenciation métier** : l'IA procure-t-elle un avantage unique ? Lire une étiquette de colis n'est pas unique ; un modèle de tarification entraîné sur vos propres données peut l'être.
- **Besoins en expertise technique** : les compétences dont vous disposez. Une équipe sans ingénieurs ML doit commencer par des options prêtes à l'emploi.
- **Choix et flexibilité** : liberté de choisir les modèles (Google, partenaire ou open source), les outils et les options de déploiement, et de changer plus tard.

La logique générale : plus une capacité d'IA différencie l'entreprise, plus il vaut la peine de la personnaliser avec vos propres données. Les tâches courantes, qui ne différencient pas, sont mieux achetées toutes faites.

| Approche | Rapidité | Effort | Différenciation | Expertise nécessaire |
|---|---|---|---|---|
| API préentraînée | La plus rapide | Le plus faible | Faible | Développeurs |
| Modèle de fondation (comme Gemini) avec prompts et ancrage | Rapide | Faible à moyen | Moyenne | Développeurs, quelques compétences en IA |
| Modèle personnalisé en low-code (AutoML) | Moyenne | Moyen | Élevée | Analystes, un peu de ML |
| Entraînement entièrement sur mesure | La plus lente | Le plus élevé | La plus élevée | Ingénieurs ML, data scientists |

### API préentraînées

Les API préentraînées sont des modèles que Google a déjà entraînés. Vous envoyez des données et obtenez des résultats, sans entraînement nécessaire.

- **API Vision** : détecte les étiquettes, les objets, les visages, les logos et les repères dans les images, et lit le texte imprimé et manuscrit (reconnaissance optique de caractères).
- **API Cloud Translation** : traduit du texte entre de nombreuses langues.
- **API Speech-to-Text** : convertit un audio parlé en texte, comme des transcriptions d'appels.
- **API Agent Platform** : donne un accès programmatique aux modèles et aux capacités de Gemini Enterprise Agent Platform, dont Gemini.

### Gemini et modèles de fondation

**Gemini** est la famille de modèles de fondation multimodaux de Google. Il peut comprendre et générer du texte, du code et des images, et raisonner à partir de ces contenus. Via Gemini Enterprise Agent Platform, les organisations appellent Gemini et d'autres modèles Google, partenaires ou open source, ancrent les réponses dans leurs propres données et construisent des agents. Un chatbot amical de mise à jour d'expédition est un cas d'usage classique d'un modèle de fondation : pas d'entraînement, seulement de bons prompts et un ancrage dans les données d'expédition.

### Correspondance des cas d'usage

| Cas d'usage | Meilleur choix |
|---|---|
| Lire du texte sur des photos de colis | API Vision |
| Traduire les messages des chauffeurs | Cloud Translation API |
| Transcrire les appels | Speech-to-Text API |
| Rédiger des messages de statut amicaux, résumer, répondre à des questions | Gemini via Agent Platform |
| Prédire les prix à partir de vos propres données de trajets | Modèle personnalisé sur Agent Platform ou BigQuery ML |

### AI Hypercomputer

**AI Hypercomputer** est le système de supercalcul intégré de Google Cloud pour l'IA. Le guide en nomme les composants essentiels :

- **Matériel optimisé pour la performance** : des GPU et les **TPU** (Tensor Processing Units) de Google, des puces conçues pour les calculs des réseaux de neurones.
- **Logiciels de pointe et standards ouverts** : prise en charge de frameworks ouverts comme JAX, PyTorch et TensorFlow, et d'orchestrateurs ouverts comme Kubernetes via GKE.
- **Modèles de consommation flexibles** : des moyens de maîtriser les coûts, comme l'usage à la demande, les remises d'engagement d'usage, les Spot VM, et le Dynamic Workload Scheduler pour obtenir une capacité de GPU et de TPU rare pour une tâche.

L'avantage métier est une meilleure performance et une meilleure efficacité pour l'entraînement et le service de l'IA, sans construire votre propre centre de données d'IA. La plupart des organisations utilisent AI Hypercomputer indirectement, via des services gérés ; les équipes qui entraînent de grands modèles l'utilisent directement.

### Niveaux d'ancrage et de personnalisation

Entre « utiliser tel quel » et « entraîner le sien », il existe des étapes intermédiaires. L'**ancrage** (grounding) relie un modèle de fondation à vos propres données au moment de répondre, si bien que les réponses utilisent les faits actuels de l'entreprise sans réentraînement. Le **réglage fin** (tuning) ajuste un modèle avec un plus petit ensemble de vos exemples, pour qu'il suive plus étroitement votre style ou votre domaine. Chaque étape ajoute de l'effort et du contrôle. La plupart des organisations commencent par des prompts et de l'ancrage, mesurent les résultats, et ne passent au réglage fin ou aux modèles personnalisés que si l'étape plus simple ne suffit pas.

## Comment cela fonctionne en pratique

Le directeur technique classe les quatre idées dans une grille simple.

```text
Idée                     Différencie ?    Choix                           Délai
Transcriptions d'appels + TA  non         Speech-to-Text + Translation    2 semaines
Lecture des étiquettes   non              API Vision (détection de texte) 2 semaines
Chatbot de mise à jour   un peu          Gemini sur Agent Platform,      1 mois
                                          ancré dans la base d'expédition
Modèle de prix par trajet  oui (avantage  modèle personnalisé sur Agent   1 trimestre
                           central)      Platform entraîné sur 10 ans
                                          de trajets, GPU via AI Hypercomputer
```

### Pourquoi cet ordre

Les deux premières sont des problèmes résolus. Les construire gaspillerait la petite équipe ML. Le chatbot n'a pas besoin d'entraînement : la conception des prompts et l'ancrage dans les données de l'entreprise donnent de bons résultats rapidement. Le modèle de prix est l'endroit où l'entreprise se distingue de ses concurrents, il vaut donc la peine d'un effort sur mesure. Le temps de l'équipe ML y est consacré.

### Surveiller les coûts

Pour les cycles d'entraînement du modèle de prix, l'équipe utilise des Spot VM pour les tâches qui peuvent redémarrer, et prévoit les calculs plus importants via le Dynamic Workload Scheduler lorsque les GPU sont en nombre limité. Cela maintient l'expérimentation dans le budget.

## Pièges courants

- **Construire des modèles personnalisés pour des tâches courantes.** Utilisez les API préentraînées pour les étiquettes, le texte, la traduction et la parole.
- **Entraîner un modèle quand un modèle de fondation suffirait.** Les prompts et l'ancrage répondent souvent plus vite au besoin.
- **Ignorer les compétences.** Une équipe sans ingénieurs ML ne doit pas commencer par un entraînement entièrement sur mesure.
- **Considérer AI Hypercomputer comme un produit à acheter.** C'est un système intégré de matériel, de logiciels et de modèles de consommation.
- **S'enfermer dans un seul modèle.** Le choix et la flexibilité permettent de changer de modèle quand de meilleurs apparaissent.

## Points clés de l'examen

- Peser la rapidité de mise en œuvre, l'effort de développement, la différenciation, l'expertise et la flexibilité.
- Associer Vision, Translation, Speech-to-Text, l'API Agent Platform et Gemini aux cas d'usage.
- Expliquer quand acheter une IA préentraînée et quand construire des modèles personnalisés avec vos propres données.
- Nommer les composants d'AI Hypercomputer : GPU et TPU, logiciels ouverts, consommation flexible.

## Résumé

- Achetez une IA toute faite pour les tâches courantes ; personnalisez là où l'entreprise est unique.
- Vision lit les images, Translation traduit, Speech-to-Text transcrit.
- Gemini est la famille de modèles de fondation multimodaux de Google, utilisée via Agent Platform.
- AI Hypercomputer combine GPU, TPU, logiciels ouverts et consommation flexible.
- Les compétences, le temps et la différenciation déterminent le bon niveau de personnalisation.
