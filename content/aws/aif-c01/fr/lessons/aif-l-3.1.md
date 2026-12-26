---
id: aif-l-3.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: fr
title: 'Concevoir des applications FM : sélection de modèle, paramètres d''inférence, coût de personnalisation et agents'
summary: Comment choisir un modèle de fondation, ce que font la température, le top P et les limites de longueur, comment la mise en cache d'invites
  aide, comment le pré-entraînement, l'ajustement fin, l'apprentissage en contexte, le RAG et la distillation se comparent sur le coût, et où
  se situent les agents.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Inference request parameters (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - temperature
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - prompt caching
  - cache checkpoint
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - distillation
  - fine-tuning
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
  title: Amazon Bedrock Agents
  checked: 2026-11-24
  expect:
  - agents
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - prompt caching
  - in-context learning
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
L'équipe numérique d'une banque conçoit un assistant pour les chargés de clientèle. Il doit répondre aux questions sur les règles produits internes, résumer de longs comptes rendus de réunions clients, fonctionner en anglais et en espagnol, et répondre en moins de trois secondes. Le premier prototype utilisait le plus grand modèle disponible avec les paramètres par défaut : les réponses étaient bonnes mais lentes et coûteuses, et parfois « créatives » sur les taux d'intérêt. Le responsable technique reçoit un ticket de revue de conception : « Choisissez le bon modèle et les bons réglages, décidez comment le personnaliser et estimez le coût de chaque option. »
:::

## Ce qu'il faut savoir

### Critères de sélection d'un modèle de fondation

Le guide d'examen énumère les principaux critères :

- **Coût** : prix par jeton d'entrée et de sortie (ou par image), au volume attendu.
- **Modalité** : texte uniquement, images, audio, vidéo, embeddings ou multimodal.
- **Latence** : temps jusqu'au premier jeton et temps de réponse total. Les modèles plus petits sont généralement plus rapides.
- **Prise en charge multilingue** : qualité dans chaque langue dont vous avez besoin, et pas seulement « prend en charge l'espagnol ».
- **Taille et complexité du modèle** : davantage de paramètres signifie souvent un meilleur raisonnement, mais un coût et une latence plus élevés.
- **Personnalisation** : possibilité d'appliquer un ajustement fin (fine-tuning) ou une distillation si les invites ne suffisent pas.
- **Longueur d'entrée et de sortie** : la fenêtre de contexte et le nombre maximal de jetons de sortie.
- **Mise en cache d'invites (Prompt caching)** : prise en charge par le modèle de la mise en cache de préfixes d'invites répétés pour réduire le coût et la latence.

### Paramètres d'inférence

Les paramètres d'inférence modifient la manière dont le modèle choisit chaque jeton suivant. Amazon Bedrock les documente par modèle ; voici les plus courants :

| Paramètre | Effet | Usage typique |
|---|---|---|
| Température (Temperature) | Des valeurs plus élevées rendent la sortie plus aléatoire et variée ; des valeurs plus basses la rendent plus ciblée et prévisible | Basse pour les faits et les règles ; plus élevée pour le remue-méninges |
| Top P | Limite les choix aux jetons les plus probables dont les probabilités s'additionnent jusqu'à P | Plus bas pour des réponses ciblées |
| Top K | Limite les choix aux K jetons les plus probables | Plus bas pour des réponses ciblées |
| Longueur maximale (max tokens) | Plafonne le nombre de jetons de sortie | Maîtriser le coût, la latence et la verbosité |
| Séquences d'arrêt (Stop sequences) | Chaînes qui interrompent la génération lorsqu'elles sont produites | S'arrêter à la fin d'un champ ou d'une section |

La longueur d'entrée compte aussi : une invite plus longue coûte plus cher et prend plus de temps à traiter. Pour les réponses sur les règles produits de la banque, une température basse réduit les chiffres inventés. Pour les résumés de réunions, un plafond sur la longueur de sortie maintient les résumés courts et peu coûteux.

### Mise en cache d'invites (Prompt caching)

La **mise en cache d'invites** dans Amazon Bedrock permet aux modèles pris en charge de réutiliser un préfixe d'invite qui se répète d'une requête à l'autre, comme de longues instructions système ou un document de référence. Elle réduit la latence et le coût des jetons d'entrée. Vous placez un **point de contrôle de cache (cache checkpoint)** après la partie statique de l'invite ; le cache a une durée de vie (de nombreux modèles prennent en charge cinq minutes) qui se réinitialise à chaque accès réussi. Placez le contenu statique au début de l'invite et le contenu variable à la fin.

### Approches de personnalisation et leur coût

| Approche | Ce qui change | Profil de coût | Convient lorsque |
|---|---|---|---|
| Apprentissage en contexte (invites, exemples few-shot) | Rien dans le modèle ; exemples et instructions vont dans l'invite | Coût initial le plus bas ; davantage de jetons d'entrée par appel | Premier choix ; rapide à modifier |
| RAG | Rien dans le modèle ; les documents pertinents sont récupérés et ajoutés à l'invite | Modéré : embeddings, base vectorielle, récupération par appel | Les réponses doivent utiliser des documents à jour ou privés |
| Ajustement fin (Fine-tuning) | Poids du modèle ajustés avec des exemples étiquetés | Coût d'entraînement par jeton traité, stockage du modèle, souvent hébergement dédié | Style, format ou comportement cohérent impossible à obtenir par invite |
| Distillation | Un modèle élève plus petit est ajusté finement sur les réponses d'un modèle enseignant plus grand | Coût d'entraînement, puis inférence moins chère et plus rapide | Volume élevé où un petit modèle doit égaler un grand modèle sur une tâche |
| Pré-entraînement continu | Modèle entraîné davantage sur de vastes textes non étiquetés du domaine | Coût d'entraînement élevé | Vocabulaire spécialisé ou connaissances de domaine |
| Pré-entraînement de zéro | Un nouveau modèle construit sur d'immenses données | Le plus élevé de loin | Rarement justifié en dehors des fournisseurs de modèles |

La règle générale : commencez par les invites, ajoutez le RAG pour les connaissances, envisagez l'ajustement fin ou la distillation pour le comportement et le coût à grande échelle, et laissez le pré-entraînement aux fournisseurs de modèles.

### Les agents d'IA et leurs applications métier

Un **agent d'IA** utilise un FM pour planifier des étapes et appeler des outils afin d'accomplir une tâche, et non simplement répondre à une question. Les applications métier incluent les agents de service client qui modifient des commandes, les agents informatiques qui réinitialisent des accès ou ouvrent des tickets, les agents financiers qui rapprochent des factures, et les agents de recherche qui rassemblent et résument des informations. Les agents apportent de la valeur lorsqu'une tâche nécessite plusieurs étapes à travers des systèmes. Ils ajoutent également des risques, car ils agissent, et nécessitent donc des outils restreints, des approbations et une journalisation.

## Comment cela fonctionne en pratique

Le responsable technique mène un petit comparatif sur 150 questions réelles et 30 comptes rendus de réunions dans les deux langues.

```text
Comparatif de modèles (revue de conception DR-114), mêmes invites, température 0,2

Modèle        Qualité (notée)   Qualité ES   Latence p50   Coût pour 1 000 requêtes
Grand         94 %              93 %         6,8 s         élevé
Moyen         92 %              91 %         2,1 s         moyen
Petit         81 %              74 %         0,9 s         faible

Décision : modèle moyen
  Paramètres : température 0,2, top P 0,9, max tokens 400 (réponses), 250 (résumés)
  Séquence d'arrêt : "</answer>"
  Mise en cache d'invites : point de contrôle de cache après l'invite système de 3 500 jetons + résumé des règles produits
  Connaissances : RAG sur la bibliothèque des règles produits (les réponses citent l'ID de règle)
  Personnalisation : aucune pour l'instant ; réévaluer la distillation si le volume dépasse 1 M de requêtes/mois
```

### Pourquoi ne pas ajuster finement maintenant

Les erreurs de taux d'intérêt provenaient du fait que le modèle devinait des chiffres dont il ne disposait pas. L'ajustement fin lui apprendrait les règles à la date d'entraînement, et chaque changement de taux exigerait un réentraînement. Le RAG récupère le document de règle à jour pour chaque question, de sorte que les mises à jour consistent en une modification de document et non en une tâche d'entraînement. L'ajustement fin aurait du sens plus tard si l'équipe avait besoin d'un style de réponse figé que les invites ne parviennent pas à maintenir.

### Effet des paramètres

Avec une température de 0,2, le modèle s'en tient étroitement aux règles récupérées. Le plafond de 400 jetons évite les réponses longues et bavardes, ce qui a encore abaissé la latence p50 et réduit les jetons de sortie par appel d'environ un tiers. L'invite système mise en cache est lue depuis le cache sur la majorité des appels, de sorte que la grande partie fixe de chaque invite coûte moins cher et se traite plus rapidement.

:::predict Lors de l’évaluation comparative, le grand modèle obtient 94% en 6.8 secondes, tandis que le modèle moyen obtient 92% et répond en 2.1 secondes, pour un objectif de trois secondes. Lequel l’équipe devrait-elle choisir pour la conception actuelle ?
Choisir le modèle moyen, car il respecte l’objectif de temps de réponse et sa qualité mesurée est proche de celle du grand modèle, pour un coût inférieur. Conserver le jeu de tests et les notes par langue, puis réexaminer le choix si une exigence métier change ou si la surveillance révèle une qualité inférieure au seuil convenu.
:::

:::warning Pièges courants
- **Choisir le plus grand modèle par défaut.** Testez sur vos propres données ; un modèle moyen peut atteindre le niveau requis à un coût et une latence inférieurs.
- **Augmenter la température pour des tâches factuelles.** Une température plus élevée ajoute de l'aléatoire et peut accroître les détails inventés.
- **Ajuster finement pour ajouter des faits changeants.** Utilisez le RAG pour les connaissances qui évoluent ; ajustez finement pour le comportement et le format.
- **Placer le texte variable avant le texte statique.** La mise en cache d'invites fonctionne sur un préfixe stable ; modifier le début invalide le cache.
- **Traiter les agents comme des chatbots.** Les agents agissent via des outils et ont besoin de contrôles sur ce qu'ils ont le droit de faire.
:::

:::exam-lens Points clés de l'examen
- Choisir un FM selon le coût, la modalité, la latence, les langues, la taille, la personnalisation, la longueur d'entrée et de sortie et la mise en cache d'invites.
- Expliquer l'effet de la température, du top P, du top K, de la longueur maximale et des séquences d'arrêt.
- Classer les approches de personnalisation par coût : apprentissage en contexte, RAG, ajustement fin, distillation, pré-entraînement.
- Décrire ce que sont les agents d'IA et citer des applications métier.
:::

## Résumé

- Sélectionnez les modèles sur la qualité mesurée, la latence et le coût dans vos langues, et non sur la taille seule.
- Une température basse donne une sortie ciblée et répétable ; max tokens contrôle la longueur, le coût et la latence.
- La mise en cache d'invites réutilise un préfixe d'invite statique pour réduire le coût et la latence.
- Les invites et le RAG sont économiques et flexibles ; l'ajustement fin et la distillation coûtent plus cher au départ ; le pré-entraînement coûte le plus cher.
- Les agents planifient et agissent via des outils pour accomplir des tâches métier en plusieurs étapes.
