---
id: aif-l-1.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.1
lang: fr
title: 'IA, ML, apprentissage profond, IA générative et IA agentique : les termes fondamentaux'
summary: Comment les principaux termes de l'IA s'imbriquent, ce que sont les modèles, les algorithmes, l'entraînement et l'inférence, les types
  de données et d'apprentissage, et les quatre façons d'exécuter l'inférence sur AWS.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - agentic ai
  - batch, real-time, asynchronous, serverless
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/deploy-model.html
  title: Deploy models for inference (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - inference
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
  title: Asynchronous inference (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - asynchronous inference
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
  title: Serverless Inference (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - serverless inference
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/batch-transform.html
  title: Batch transform (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - batch transform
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
La directrice des opérations d'une banque de détail entend parler d'« IA », de « ML », de « GenAI » et d'« agents » dans chaque présentation de fournisseur. Elle a trois demandes de projet sur son bureau pour le prochain cycle de planification. La première est un score de fraude pour les paiements par carte, vérifié pendant que le client attend à la caisse. La deuxième est un outil qui rédige des brouillons de réponses aux e-mails des clients pour que les conseillers les approuvent. La troisième est un assistant capable d'augmenter ou de réduire de lui-même le plafond d'une carte client après une discussion. Avant de signer quoi que ce soit, elle ouvre un ticket auprès de l'équipe cloud : « Dites-moi lequel de ces projets relève de l'IA, du ML ou de la GenAI, et comment chacun fonctionnerait en production. » Cette leçon donne à l'équipe cloud le vocabulaire nécessaire pour répondre à ce ticket.
:::

## Ce qu'il faut savoir

### Comment les termes s'imbriquent

Les principaux termes forment un ensemble de cercles imbriqués. Chaque cercle intérieur est un cas particulier de celui qui l'entoure.

- **L'intelligence artificielle (IA)** est le terme le plus large. Elle couvre toute technique permettant à une machine d'accomplir des tâches qui nécessitent normalement l'intelligence humaine : reconnaître la parole, repérer des objets sur une photo, faire une recommandation, planifier un itinéraire. Un moteur de règles rédigé à la main peut aussi être qualifié d'IA.
- **Le Machine Learning (ML, apprentissage automatique)** est un sous-ensemble de l'IA. Au lieu qu'une personne rédige chaque règle, un modèle **apprend des motifs à partir des données**. Vous lui montrez des milliers d'anciens paiements par carte marqués comme frauduleux ou non, et il apprend à quoi ressemble généralement une fraude.
- **L'apprentissage profond (Deep Learning)** est un sous-ensemble du ML qui utilise des **réseaux de neurones** comportant de nombreuses couches. Chaque couche apprend une caractéristique plus abstraite que la précédente. L'apprentissage profond alimente la **vision par ordinateur** moderne (comprendre des images et des vidéos) et le **traitement du langage naturel (NLP)** (comprendre et produire du langage humain).
- **L'IA générative (GenAI)** est de l'apprentissage profond utilisé pour **créer de nouveaux contenus** : texte, images, audio, vidéo ou code. Les **grands modèles de langage (LLM)** sont des modèles génératifs pour le texte. Ils sont entraînés sur de très grands volumes de données et peuvent répondre à des questions, résumer et rédiger.
- **L'IA agentique** s'appuie sur la GenAI. Un **agent** utilise un modèle pour planifier des étapes vers un objectif, appeler des outils ou des API, observer les résultats et décider de la suite avec une certaine autonomie.

Appliqué au ticket de la directrice : le score de fraude relève du ML classique. Le rédacteur de réponses relève de la GenAI. L'assistant de plafond de carte relève de l'IA agentique, et il nécessite les contrôles les plus stricts car il entreprend des actions et ne se contente pas de produire du texte.

### Modèle, algorithme, entraînement et inférence

- Un **algorithme** est la méthode d'apprentissage, comme la régression linéaire, un arbre de décision ou une architecture de réseau de neurones.
- Un **modèle** est ce que vous obtenez après avoir exécuté cet algorithme sur des données d'entraînement. C'est un fichier de paramètres appris capable de faire des prédictions.
- **L'entraînement** est le processus de construction du modèle à partir des données. Il est généralement coûteux et effectué ponctuellement.
- **L'inférence** consiste à utiliser le modèle entraîné sur de nouvelles données pour obtenir une prédiction ou une réponse générée. Elle a lieu chaque fois qu'un utilisateur envoie une requête.

Un piège courant à l'examen consiste à confondre l'inférence et l'entraînement. L'inférence ne modifie jamais le modèle : elle se contente de l'utiliser.

### Ajustement, biais et équité

- **Surapprentissage (Overfitting)** : le modèle obtient de très bons résultats sur les données d'entraînement mais de mauvais résultats sur les nouvelles données. Il a mémorisé le bruit au lieu d'apprendre le motif général. Signes : précision élevée à l'entraînement, précision faible en validation.
- **Sous-apprentissage (Underfitting)** : le modèle obtient de mauvais résultats à la fois sur les données d'entraînement et sur les nouvelles données. Il est trop simple ou n'a pas été suffisamment entraîné.
- Un **bon ajustement (Good fit)** se situe entre les deux : il généralise sur des données qu'il n'a pas encore vues.
- Le **biais** a deux sens. En statistique, c'est une erreur systématique, souvent liée au sous-apprentissage. En IA responsable, il désigne un traitement injuste d'un groupe de personnes. L'**équité (Fairness)** signifie que les résultats ne désavantagent pas un groupe sans raison valable.

### Types de données

| Type de données | Exemple dans la banque | Remarques |
|---|---|---|
| Étiquetées (Labeled) | Anciens paiements marqués fraude ou non fraude | Nécessaires pour l'apprentissage supervisé |
| Non étiquetées (Unlabeled) | Historique brut des transactions clients | Utilisées pour le clustering et le pré-entraînement |
| Structurées / tabulaires | Lignes et colonnes dans une table de paiements | Le ML classique les traite bien |
| Séries temporelles | Retraits quotidiens d'espèces par distributeur | L'ordre temporel compte, utilisé pour la prévision |
| Non structurées : texte | E-mails clients, journaux de discussion | NLP et LLM |
| Non structurées : image | Chèques numérisés, photos de pièces d'identité | Vision par ordinateur |

### Types d'apprentissage

- **L'apprentissage supervisé** apprend à partir d'exemples étiquetés. Le modèle de fraude est supervisé : chaque ligne d'entraînement contient la bonne réponse.
- **L'apprentissage non supervisé** trouve une structure dans des données non étiquetées, par exemple regrouper des clients en segments selon leurs habitudes de dépense ou signaler des enregistrements inhabituels.
- **L'apprentissage par renforcement** apprend par essais et erreurs. Un agent entreprend des actions dans un environnement, reçoit des récompenses ou des pénalités, et apprend une politique qui maximise la récompense au fil du temps. Les robots, les jeux et certains systèmes de recommandation l'utilisent. Une idée connexe, l'apprentissage par renforcement à partir de rétroaction humaine (RLHF), sert à aligner les LLM sur les préférences humaines.

### Quatre façons d'exécuter l'inférence

Amazon SageMaker AI documente quatre options principales de déploiement. L'examen répertorie les mêmes quatre options.

| Option | Fonctionnement | Convient lorsque |
|---|---|---|
| Inférence en temps réel (Real-time) | Un point de terminaison persistant répond à chaque requête en quelques millisecondes | Trafic régulier, faible latence requise (contrôle de fraude à la caisse) |
| Inférence sans serveur (Serverless) | AWS provisionne et met à l'échelle le calcul pour vous, avec mise à zéro en cas d'inactivité | Trafic intermittent ou imprévisible pouvant tolérer un démarrage à froid |
| Inférence asynchrone (Asynchronous) | Les requêtes sont mises en file d'attente, les résultats arrivent plus tard dans Amazon S3 | Charges utiles volumineuses ou temps de traitement longs, quasi temps réel non requis |
| Transformation par lots (Batch transform) | Exécute le modèle sur un jeu de données complet, sans point de terminaison persistant | Évaluation de millions d'enregistrements pendant la nuit |

## Comment cela fonctionne en pratique

L'équipe cloud répond au ticket de la directrice par une courte classification et un plan de déploiement pour chaque projet.

```text
Ticket CHG-4471 : classifier les demandes d'IA

1. Score de fraude par carte
   Catégorie : Machine Learning (supervisé, classification binaire)
   Données : étiquetées, tabulaires (montant, commerçant, pays, heure)
   Inférence : point de terminaison en temps réel, objectif inférieur à 100 ms par appel
   Réentraînement : mensuel, sur les 12 derniers mois de paiements étiquetés

2. Rédacteur de réponses aux e-mails
   Catégorie : IA générative (LLM)
   Données : texte non structuré (e-mail client + documents de politique)
   Inférence : appels à la demande vers un modèle de fondation, un humain approuve chaque brouillon
   Risque : détails de politique inventés (hallucinations) -> ancrer les réponses dans les documents de politique

3. Assistant de plafond de carte
   Catégorie : IA agentique (LLM + outils)
   Outils : lecture du compte, API de modification de plafond
   Contrôle : la modification de plafond exige une étape d'approbation humaine
   Inférence : à la demande, plus journal d'audit de chaque appel d'outil

4. Liste nocturne d'attrition (demande supplémentaire du marketing)
   Catégorie : Machine Learning (supervisé)
   Inférence : batch transform sur tous les clients, résultats vers Amazon S3 à 02h00
```

### Pourquoi chaque choix d'inférence

Le score de fraude doit répondre pendant que le terminal de paiement attend, et le trafic est régulier toute la journée : un point de terminaison en temps réel est donc le choix naturel. La liste d'attrition n'a pas besoin de réponses en quelques secondes. L'exécuter comme une tâche par lots évite de payer un point de terminaison qui reste inactif 23 heures par jour. Si le marketing souhaite plus tard une évaluation à la demande quelques fois par jour, l'inférence sans serveur évitera les coûts d'inactivité tout en répondant aux requêtes individuelles. Si l'équipe doit un jour analyser de grands documents numérisés qui prennent plusieurs minutes chacun, l'inférence asynchrone permettra à l'appelant de soumettre la tâche et de récupérer le résultat dans Amazon S3 plus tard.

### Expliquer la situation à la directrice

L'équipe ajoute une ligne à sa réponse : les trois projets relèvent de l'IA. Deux utilisent le Machine Learning sous une forme ou une autre. Seuls le deuxième et le troisième sont génératifs, et seul le troisième agit de manière autonome. Cet ordre suit également le niveau de risque : plus il y a d'autonomie, plus il faut de contrôles.

### Exemple guidé : formuler chaque demande comme une décision opérationnelle

Les trois demandes du directeur diffèrent par ce qui se passe après la production d’un résultat. Pour le score de fraude, déterminez quelles données d’entrée sont disponibles au moment du paiement, quelle est l’échéance de la décision et quelle étiquette de résultat la banque pourra confirmer ultérieurement. Un modèle dont le résultat arrive après la décision à la caisse ne convient pas à l’exploitation, même si son score hors ligne semble élevé. Pour le brouillon de courriel, déterminez quels documents de politique peuvent être fournis comme contexte et quelle vérification l’agent effectue avant l’envoi. Pour la demande de modification de plafond, énumérez chaque action d’outil proposée, sa limite d’autorisation et l’approbation requise avant tout changement financier. Ces précisions transforment des catégories générales en une description de production : données, moment de l’inférence, responsable et conséquence d’une erreur. Un même type de modèle peut présenter des risques différents selon qu’il ne fournit qu’un conseil ou qu’un système peut agir à partir de son résultat. Demandez à l’équipe de consigner comment elle évaluera la qualité sur des données non utilisées pour l’entraînement et comment elle pourra repérer une défaillance après le lancement. Une réponse fondée sur le vocabulaire n’est utile que si elle permet de prévoir le comportement du système et ses contrôles opérationnels.

:::predict La banque demande un score de fraude sur les cartes au moment du paiement, un brouillon de réponse par courriel soumis à l’approbation d’un agent et un assistant capable de modifier les plafonds après une conversation. Comment l’équipe infonuagique devrait-elle les classer et les encadrer ?
Classez le score de fraude comme un apprentissage automatique supervisé servant à une prédiction à faible latence, le brouillon de réponse comme de l’IA générative avec vérification humaine et l’assistant qui modifie les plafonds comme une IA agentique. Exigez une étape d’approbation et une trace d’audit pour chaque modification de plafond proposée, car l’assistant peut appeler un outil d’action.
:::

:::warning Pièges courants
- **Qualifier tout projet d'IA de « GenAI ».** Un score de fraude ou une prévision de demande relève du ML classique. La GenAI vise à créer du contenu.
- **Confondre entraînement et inférence.** L'entraînement construit le modèle ; l'inférence l'utilise. Les décisions de coût et de mise à l'échelle diffèrent pour chacun.
- **Choisir un point de terminaison en temps réel pour des tâches nocturnes.** Batch transform évalue tout un jeu de données sans laisser de point de terminaison actif.
- **Attendre d'une inférence sans serveur l'absence de démarrage à froid.** Elle passe à zéro en cas d'inactivité, donc la première requête après une période d'inactivité peut être plus lente.
- **Utiliser des données non étiquetées pour une tâche supervisée.** L'apprentissage supervisé nécessite la bonne réponse dans chaque exemple d'entraînement. Sans étiquettes, vous devez d'abord étiqueter les données ou utiliser une méthode non supervisée.
- **Interpréter une précision élevée à l'entraînement comme un succès.** Vérifiez les performances sur des données mises de côté pour détecter le surapprentissage.
:::

:::exam-lens Points clés de l'examen
- Placer l'IA, le ML, l'apprentissage profond, la GenAI et l'IA agentique dans le bon ordre et les distinguer à partir d'une brève description.
- Définir modèle, algorithme, entraînement, inférence, surapprentissage, sous-apprentissage, biais et équité.
- Classer les données comme étiquetées ou non étiquetées, structurées ou non structurées, et reconnaître les données tabulaires, les séries temporelles, les images et le texte.
- Associer un problème à l'apprentissage supervisé, non supervisé ou par renforcement.
- Choisir l'inférence en temps réel, sans serveur, asynchrone ou par lots selon la latence, le trafic et la taille de la charge utile.
:::

## Résumé

- L'IA englobe le ML, le ML englobe l'apprentissage profond, et la GenAI ainsi que l'IA agentique reposent sur l'apprentissage profond.
- Un modèle est le résultat entraîné d'un algorithme ; l'inférence consiste à l'utiliser sur de nouvelles données.
- Le surapprentissage mémorise les données d'entraînement ; le sous-apprentissage est trop simple ; visez un modèle qui généralise.
- L'apprentissage supervisé nécessite des étiquettes, le non supervisé trouve des structures, et l'apprentissage par renforcement apprend grâce aux récompenses.
- Temps réel pour une faible latence régulière, sans serveur pour un trafic irrégulier, asynchrone pour les tâches volumineuses ou lentes, et par lots pour des jeux de données complets.
