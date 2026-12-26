---
id: aif-l-2.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.2
lang: fr
title: Ce que l'IA générative fait bien, où elle échoue, et comment choisir et mesurer un modèle
summary: Les avantages et les limites de la GenAI (hallucinations, interprétabilité, inexactitude, non-déterminisme), les critères de sélection
  d'un modèle et les métriques métier qui démontrent la valeur.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - hallucinations
  - nondeterminism
- url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
  title: Generative AI Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - generative ai lens
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Inference request parameters (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - temperature
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Contextual grounding check (Amazon Bedrock Guardrails)
  checked: 2026-11-24
  expect:
  - contextual grounding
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
La direction d'un commerçant en ligne a approuvé un budget GenAI pour l'année. Trois équipes présentent un projet lors de la même réunion. Le marketing veut des descriptions de produits pour 50 000 articles du catalogue en six langues. Le service juridique veut un outil qui indique aux clients leur droit exact au remboursement selon le droit de la consommation. Le service client veut un assistant de chat pour répondre aux questions « où est ma commande ». Le directeur financier demande au responsable de l'IA : « Lesquels de ces projets vont réellement fonctionner, qu'est-ce qui peut mal tourner, quel modèle chacun doit-il utiliser et comment saurons-nous s'il a été rentable ? »
:::

## Ce qu'il faut savoir

### Avantages de la GenAI

- **Adaptabilité** : un même FM peut résumer, traduire, classifier, extraire et rédiger, souvent avec un simple changement d'invite. Pas besoin d'un modèle distinct par tâche.
- **Réactivité** : il répond en quelques secondes, à toute heure, et passe à l'échelle pour de nombreux utilisateurs simultanés.
- **Capacité conversationnelle** : les utilisateurs posent des questions en langage naturel et enchaînent les précisions, sans apprendre de langage de requête.
- **Génération de contenu** : brouillons, descriptions, code, images et résumés sont produits rapidement, afin que les équipes éditent au lieu de partir d'une page blanche.
- **Faible barrière d'entrée** : des modèles pré-entraînés via une API permettent à une petite équipe de bâtir un prototype en quelques jours.

### Inconvénients et limites

- **Hallucinations** : le modèle produit un texte fluide et assuré qui est faux, comme une politique, une citation ou une fonctionnalité inventée. Il prédit des jetons plausibles ; il ne vérifie pas les faits.
- **Inexactitude** : même sans inventer, les réponses peuvent être obsolètes (les connaissances s'arrêtent à la date limite d'entraînement), incomplètes ou erronées dans les détails.
- **Non-déterminisme** : une même invite peut donner des réponses différentes d'une exécution à l'autre, surtout avec une température élevée. Cela complique les tests et l'audit.
- **Interprétabilité** : il est difficile d'expliquer pourquoi un grand modèle a produit une sortie donnée. Des milliards de paramètres ne se traduisent pas en raisons lisibles par l'humain.
- **Autres limites** : biais hérités des données d'entraînement, sensibilité à la formulation de l'invite, coût et latence des grands modèles, et limites de la fenêtre de contexte.

Ancrer les réponses dans des sources fiables (récupération), baisser la température, valider les sorties et maintenir un humain dans la boucle réduisent ces risques mais ne les suppriment pas.

### Faire correspondre les cas d'usage aux points forts

| Cas d'usage | Adéquation | Pourquoi |
|---|---|---|
| Descriptions de produits en six langues | Bonne | Génération et traduction de contenu ; un relecteur contrôle par échantillon ; les petites erreurs sont corrigeables |
| Droit exact au remboursement selon la loi | Faible tel que formulé | Exige une réponse exacte et auditable ; le risque d'hallucination est un risque juridique. Utilisez des règles pour la décision, et la GenAI uniquement pour expliquer le résultat |
| Chat « où est ma commande » | Bonne avec ancrage | Conversationnel ; la réponse doit provenir du système de commandes via un outil ou une récupération, pas de la mémoire du modèle |

### Critères de sélection d'un modèle

- **Type de modèle et modalité** : texte, image, embeddings, multimodal.
- **Capacités** : qualité de raisonnement, langues, utilisation d'outils, taille de la fenêtre de contexte.
- **Exigences de performance** : qualité sur votre propre jeu de test, pas seulement sur des benchmarks publics.
- **Latence** : délai jusqu'au premier jeton et temps total de réponse ; les petits modèles sont généralement plus rapides.
- **Coût** : prix par jeton d'entrée et de sortie, ou par image ; le volume compte.
- **Contraintes** : longueur maximale d'entrée et de sortie, disponibilité par Région, quotas.
- **Conformité** : résidence des données, conditions de licence, conditions du fournisseur, certifications requises.
- **Complexité et taille du modèle** : plus grand n'est pas toujours meilleur ; un modèle plus petit peut atteindre le seuil requis pour une fraction du coût.
- **Personnalisation** : possibilité d'ajuster finement (fine-tune) le modèle si les invites ne suffisent pas.

### Valeur métier et métriques

Le guide d'examen énumère des métriques pour démontrer la valeur :

- **Efficacité** : temps économisé par tâche, tickets traités par conseiller.
- **Précision (Accuracy)** : part des réponses jugées correctes par des relecteurs ou des contrôles.
- **Taux de conversion** : part des visiteurs qui achètent après avoir lu les nouvelles descriptions ou utilisé l'assistant.
- **Revenu moyen par utilisateur (ARPU)** : chiffre d'affaires divisé par les utilisateurs actifs.
- **Valeur vie client (CLV)** : chiffre d'affaires total attendu d'un client sur la durée de la relation.
- **Retour sur investissement (ROI)** : bénéfice moins coût, divisé par le coût.
- **Performance inter-domaines** : capacité d'un même modèle à servir plusieurs tâches ou services, ce qui répartit son coût.

## Comment cela fonctionne en pratique

Le responsable de l'IA répond au directeur financier par une évaluation d'une page.

```text
Projets GenAI : évaluation (comité de direction, T1)

1. Descriptions de produits (marketing)
   Verdict : GO
   Modèle : modèle texte de taille moyenne, solide en multilingue, inférence par lots pour le coût
   Contrôles : modèle de style, échantillon de relecture humaine de 5 %, liste d'allégations interdites
   Métriques : heures économisées pour 1 000 articles, taux de conversion sur les pages mises à jour vs témoin

2. Droit au remboursement (juridique)
   Verdict : RECONCEVOIR
   Logique de décision : moteur de règles (loi exacte), pas le modèle
   Rôle de la GenAI : expliquer le résultat du moteur de règles en langage clair, ancré dans ce résultat
   Métriques : taux de réclamation, escalades juridiques

3. Chat statut de commande (service client)
   Verdict : GO avec ancrage
   Modèle : petit modèle rapide avec utilisation d'outils
   Ancrage : le statut de commande est toujours récupéré depuis l'API commandes, jamais généré
   Contrôles : température basse, vérification d'ancrage contextuel, transfert vers un humain
   Métriques : taux de résolution autonome, satisfaction client, coût par conversation
```

### Tester le non-déterminisme avant le lancement

Pour le chat de statut de commande, l'équipe envoie les mêmes 100 questions de test cinq fois chacune. Avec une température de 0,8, les réponses varient dans leur formulation et parfois dans les faits. À faible température, la formulation varie peu et chaque fait de commande correspond à l'API car le modèle se contente de reformuler ce que l'outil a renvoyé. L'équipe conserve le réglage bas et ajoute un contrôle qui bloque toute réponse dont le numéro de commande ou la date ne correspond pas au résultat de l'outil.

### Mesurer la rentabilité

Le marketing réalise un test A/B : la moitié des pages du catalogue reçoit les nouvelles descriptions, l'autre moitié conserve les anciennes. Après quatre semaines, la conversion sur les nouvelles pages est comparée au groupe témoin. Le volet coûts inclut les jetons du modèle, le temps de relecture et l'ingénierie. Cela fournit un chiffre de ROI que le directeur financier peut vérifier, au lieu d'une affirmation générale selon laquelle « l'IA a aidé ».

### Exemple détaillé : distinguer la génération d’une décision juridique

L’équipe de rédaction des descriptions de produits du détaillant peut utiliser un modèle pour préparer des textes, car les réviseurs peuvent corriger la formulation avant publication. L’équipe devrait mesurer le temps de révision, l’exactitude des affirmations et le taux de conversion, puis comparer ces résultats aux pages qui conservent les descriptions actuelles. La prise en charge de six langues est une exigence pour le choix du modèle. L’évaluation comparative doit donc noter chaque langue au lieu de s’appuyer sur un résultat en anglais. Un modèle peu coûteux qui omet des caractéristiques de produits dans une langue ne répond pas au besoin de l’entreprise.

Le coût d’une erreur concernant le droit au remboursement est différent. Un moteur de règles devrait déterminer précisément le droit à partir de données d’entrée approuvées et de la politique en vigueur. Le modèle peut expliquer le résultat en termes simples, mais il ne devrait pas déduire le montant du remboursement d’une conversation. Pour le suivi des commandes, l’assistant peut répondre de façon conversationnelle après avoir récupéré les données à jour dans l’API des commandes. Un contrôle de validation devrait comparer les identifiants et les dates de la réponse provisoire avec la réponse de l’outil. Si le contrôle échoue, l’assistant devrait demander à une personne de procéder à une vérification.

Pour chaque proposition, consigner une référence de départ avant le lancement. Les descriptions de produits nécessitent un groupe témoin et un échantillon de révision défini. L’assistance pour les commandes nécessite des questions de test répétées, car les réponses peuvent varier d’une exécution à l’autre. L’équipe devrait présenter ensemble l’exactitude des réponses, le temps de réponse, le coût par conversation, l’effort de révision et les résultats pour les clients. Ces mesures montrent si le modèle convient à la tâche et si ses avantages couvrent les coûts du modèle, de l’ingénierie et de la révision.

:::predict L’assistant de suivi des commandes renvoie une date de commande différente de celle de l’API des commandes, même si sa réponse paraît sûre d’elle. L’équipe devrait-elle ajuster la formulation ou bloquer la réponse ?
La bloquer et transmettre le cas pour révision, car l’API est la source des données actuelles sur la commande et une formulation fluide ne prouve pas l’exactitude. Maintenir la validation liée aux identifiants et aux dates renvoyés, puis inclure ce cas dans les tests répétés pour mesurer si le contrôle repère des écarts similaires.
:::

:::warning Pièges courants
- **Utiliser la GenAI pour des décisions exactes et auditables.** Laissez les règles ou les systèmes classiques décider ; laissez la GenAI expliquer.
- **Faire confiance à un texte fluide.** La fluidité n'est pas l'exactitude. Ancrez les réponses et validez les faits.
- **Ne tester qu'une seule fois.** Une sortie non déterministe exige des exécutions répétées et un jeu de test.
- **Choisir le plus grand modèle par défaut.** Mesurez la qualité, la latence et le coût sur vos propres données ; un modèle plus petit l'emporte souvent.
- **Ne mesurer que des scores techniques.** La direction finance des résultats : conversion, efficacité, chiffre d'affaires, ROI.
:::

:::exam-lens Points clés de l'examen
- Énumérer les avantages de la GenAI : adaptabilité, réactivité, conversation et génération de contenu.
- Identifier les inconvénients : hallucinations, interprétabilité, inexactitude et non-déterminisme, et comment les atténuer.
- Choisir un modèle selon le type, les capacités, la performance, la latence, le coût, les contraintes, la conformité et la complexité.
- Sélectionner des métriques métier telles que l'efficacité, la précision, le taux de conversion, l'ARPU, la CLV et le ROI.
:::

## Résumé

- La GenAI est flexible, rapide et conversationnelle, et peut rédiger des brouillons de contenu à grande échelle.
- Elle peut halluciner, se tromper, varier d'une exécution à l'autre et résister à l'explication.
- Associez-la à des tâches où une réponse relue ou ancrée est acceptable ; utilisez des règles pour des résultats exacts.
- Sélectionnez les modèles selon la qualité mesurée, la latence, le coût et la conformité, et non selon la taille seule.
- Démontrez la valeur avec des métriques métier telles que la conversion, l'efficacité et le ROI.
