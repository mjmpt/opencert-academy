---
id: aif-l-1.2b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: fr
title: Services d'IA gérés AWS et choix entre ML traditionnel ou modèle de fondation
summary: Ce que font Amazon Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize et SageMaker AI, et comment la réglementation,
  l'explicabilité et les opérations déterminent le choix entre ML classique et modèle de fondation.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend?
  checked: 2026-11-24
  expect:
  - comprehend
  - natural language
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe?
  checked: 2026-11-24
  expect:
  - transcribe
  - speech
- url: https://docs.aws.amazon.com/translate/latest/dg/what-is.html
  title: What is Amazon Translate?
  checked: 2026-11-24
  expect:
  - translate
- url: https://docs.aws.amazon.com/polly/latest/dg/what-is.html
  title: What is Amazon Polly?
  checked: 2026-11-24
  expect:
  - polly
  - speech
- url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
  title: What is Amazon Lex V2?
  checked: 2026-11-24
  expect:
  - lex
  - conversational
- url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
  title: What is Amazon Rekognition?
  checked: 2026-11-24
  expect:
  - rekognition
- url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
  title: What is Amazon Textract?
  checked: 2026-11-24
  expect:
  - textract
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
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
Le centre de contacts d'une compagnie d'assurances souhaite se moderniser. Le cahier des charges liste six besoins : transformer chaque appel enregistré en texte, détecter si le client était en colère, traduire les courriers de clients rédigés en portugais ou en polonais, lire les formulaires de sinistre qui arrivent sous forme de PDF numérisés, proposer un robot vocal capable de prendre une première déclaration de sinistre par téléphone, et attribuer un score de risque de fraude à chaque dossier. La directrice informatique dispose d'une petite équipe sans data scientists. Sa question lors de la revue d'architecture : « Lesquels de ces besoins pouvons-nous acheter sous forme de service AWS prêt à l'emploi, lesquels nécessitent un modèle personnalisé, et où un modèle de fondation est-il pertinent ? »
:::

## Ce qu'il faut savoir

### Services d'IA gérés : pré-entraînés, appelés par API

AWS propose des services d'IA dotés de modèles déjà entraînés par AWS. Vous envoyez des données à une API et obtenez un résultat. Vous n'avez besoin ni d'expertise en ML, ni de données d'entraînement, ni de serveurs. Voici les services que l'examen attend que vous reconnaissiez :

| Service | Ce qu'il fait | Usage dans le centre de contacts |
|---|---|---|
| Amazon Transcribe | Reconnaissance vocale automatique : parole vers texte | Transcrire les appels enregistrés |
| Amazon Comprehend | NLP : sentiment, entités, phrases clés, détection de langue, détection de PII, classification personnalisée | Détecter les appelants en colère, repérer les numéros de police dans le texte |
| Amazon Translate | Traduction automatique neuronale entre langues | Traduire les courriers clients |
| Amazon Polly | Synthèse vocale (texte vers parole) : voix réalistes | Lire les réponses à voix haute dans le robot vocal |
| Amazon Lex | Construire des interfaces conversationnelles (chatbots et robots vocaux) avec intentions et emplacements (slots) | Robot téléphonique de première déclaration de sinistre |
| Amazon Rekognition | Analyse d'images et de vidéos : objets, visages, texte dans les images, modération de contenu | Vérifier des photos de dommages sur un véhicule |
| Amazon Textract | Extraire du texte imprimé et manuscrit, des formulaires et des tableaux depuis des documents | Lire des formulaires de sinistre numérisés |
| Amazon Personalize | Recommandations personnalisées en temps réel à partir des données d'interaction | Suggérer des garanties complémentaires pertinentes |

Ces services constituent généralement la voie la plus rapide et la moins chère lorsque le problème correspond à ce qu'ils font. Plusieurs peuvent être combinés : Transcribe transforme un appel en texte, Comprehend évalue le sentiment et Translate gère les autres langues.

### Amazon SageMaker AI : construire votre propre modèle

**Amazon SageMaker AI** est la plateforme pour construire, entraîner et déployer vos propres modèles ML. Utilisez-le lorsqu'aucun service géré ne convient, par exemple pour un modèle de fraude entraîné sur votre propre historique de sinistres. Il couvre la préparation des données, l'entraînement, le réglage, le déploiement sur des points de terminaison et la surveillance. Il demande plus de compétences que les services gérés, mais offre un contrôle total sur les données, l'algorithme et le modèle.

### Modèles de fondation (FM)

Un **modèle de fondation (FM)** est un très grand modèle pré-entraîné sur des données variées, capable d'accomplir de nombreuses tâches par le biais d'invites (prompts) : résumer, répondre à des questions, rédiger, classifier, et plus encore. Sur AWS, vous accédez aux FM via **Amazon Bedrock** (API gérée) ou **SageMaker JumpStart** (déploiement de modèles dans votre propre environnement SageMaker). Les FM sont flexibles, mais ils sont plus volumineux, plus lents par appel et plus difficiles à expliquer qu'un petit modèle dédié à une tâche.

### ML traditionnel ou modèle de fondation ?

Le guide d'examen cite trois facteurs décisifs : les contraintes réglementaires, les exigences d'explicabilité et les contraintes opérationnelles.

| Facteur | Oriente vers le ML traditionnel | Oriente vers un modèle de fondation |
|---|---|---|
| Réglementation | Décisions auditées par les régulateurs (crédit, sinistres, recrutement) exigeant un modèle documenté et stable | Rédaction et synthèse où une personne relit la sortie |
| Explicabilité | Vous devez montrer quelles entrées ont motivé une décision | Une réponse plausible et relue suffit |
| Forme des données | Données structurées, tabulaires avec étiquettes | Texte non structuré, images, questions ouvertes |
| Opérations | Latence serrée, volume élevé, faible coût par appel, sortie prévisible | Nombreuses tâches variées, démarrage rapide sans données d'entraînement |
| Sortie | Un score, une classe, un nombre | Langage naturel ou contenu généré |

Un score de fraude sur des données de sinistres tabulaires est un problème de ML classique : il exige des résultats cohérents et auditables à grande échelle. Résumer un appel de 40 minutes pour le gestionnaire de sinistres est une bonne tâche pour un FM : l'entrée est non structurée, la sortie est du texte et une personne la lit.

## Comment cela fonctionne en pratique

La revue d'architecture produit une cartographie des services pour les six besoins.

```text
Modernisation du centre de contacts : carte des services (revue AR-212)

Besoin                              Approche                  Service
Enregistrements d'appels -> texte   Service d'IA géré         Amazon Transcribe
Détection de client en colère       Service d'IA géré         Amazon Comprehend (sentiment)
Courriers en portugais / polonais   Service d'IA géré         Amazon Translate
Formulaires de sinistre numérisés   Service d'IA géré         Amazon Textract (formulaires, tableaux)
Robot vocal première déclaration    Service d'IA géré         Amazon Lex + Amazon Polly
Score de risque de fraude sinistre  ML traditionnel sur mesure Amazon SageMaker AI
Résumé d'appel pour le gestionnaire Modèle de fondation        Amazon Bedrock (relecture humaine)

Compétences requises : intégration API pour 5 éléments sur 7 ; un ingénieur ML (prestation) pour le modèle de fraude.
```

### Le pipeline d'appel dans l'ordre

1. Un enregistrement d'appel arrive dans un compartiment Amazon S3.
2. Amazon Transcribe produit une transcription.
3. Si la langue n'est pas le français ou l'anglais cible, Amazon Translate convertit la transcription.
4. Amazon Comprehend renvoie le sentiment et détecte des entités telles que les numéros de police.
5. Un FM dans Amazon Bedrock rédige un court résumé de l'appel pour le gestionnaire de sinistres.
6. Les champs du dossier sont envoyés au point de terminaison de fraude SageMaker AI, qui renvoie un score de risque.

### Pourquoi le modèle de fraude n'est pas un FM

La responsable conformité exige que chaque sinistre refusé ou escaladé puisse être expliqué au client et au régulateur. Un modèle d'arbres à gradient (gradient-boosted trees) entraîné dans SageMaker AI sur des sinistres étiquetés donne un score stable, peut être expliqué avec des attributions de caractéristiques, et coûte une fraction de centime par appel. Un FM pourrait être invité à « évaluer le risque de fraude », mais ses réponses varieraient d'une exécution à l'autre, seraient difficiles à expliquer et coûteraient beaucoup plus cher pour un million de sinistres par an.

### Exemple guidé : délimiter le recours aux API et aux développements sur mesure

Pour le centre de contact, énumérez le résultat souhaité pour chaque appel et vérifiez s’il s’agit d’une fonction standard ou d’une prédiction propre à l’entreprise. La transcription, l’analyse de sentiment, la traduction et l’extraction de texte de documents peuvent être évaluées sous forme d’appels à des API gérées, car ce sont des tâches courantes et l’équipe dispose de peu de moyens pour créer des modèles. Un robot vocal n’est pas un simple point de terminaison de transcription : il doit combiner une entrée vocale, une réponse conversationnelle et toute voie d’action approuvée. L’examen d’architecture doit donc indiquer quelles parties sont fournies par des services prêts à l’emploi et où un modèle de fondation est utile. Le score de fraude est différent, car l’entreprise a besoin d’une estimation du risque apprise à partir des résultats étiquetés de ses propres demandes d’indemnisation ; un modèle génératif polyvalent ne remplace pas cette définition de tâche. Pour chaque service, définissez quelles données quittent l’application, quel résultat est enregistré et à quel moment une personne traite les résultats incertains ou lourds de conséquences. Estimez le volume d’appels et les coûts, puis testez des échantillons représentatifs avant de prendre un engagement opérationnel. La gestion d’un service réduit le travail d’infrastructure ; elle ne supprime pas la responsabilité en matière de confidentialité, de contrôle de la qualité, de traitement des exceptions ni de décision quant à l’adéquation du résultat pour une décision d’indemnisation.

### Note de révision : protéger les limites dans le processus

Vérifiez des exemples de langues et de documents avant de les transmettre à un service, et limitez l’accès aux résultats enregistrés selon leur sensibilité. Conservez la référence du fichier d’origine avec le texte extrait afin qu’une personne chargée de la vérification puisse remonter à la source d’une erreur. Définissez le comportement en cas de nouvelle tentative après l’expiration du délai d’un service et évitez d’enregistrer des résultats en double lors de la reprise d’un processus. Pour le robot vocal, distinguez le fait de prononcer une réponse d’une action telle que la modification d’un dossier d’indemnisation ; l’autorisation et la confirmation doivent être intégrées au processus applicatif. Ces contrôles permettent à la petite équipe d’utiliser des fonctions gérées tout en gardant la responsabilité des données et de la décision métier.

:::predict L’assureur souhaite la transcription, l’analyse de sentiment, la traduction, l’extraction de formulaires numérisés, un robot vocal et un score de fraude, mais ne dispose d’aucune équipe de science des données. Que devrait distinguer l’examen d’architecture ?
Évaluer des API gérées pour les tâches courantes de transcription, d’analyse de sentiment, de traduction et d’extraction de documents ; étudier un modèle de fondation pour l’expérience conversationnelle du robot vocal avec des contrôles explicites des actions. Garder le score de fraude des demandes d’indemnisation comme problème d’apprentissage automatique supervisé sur mesure si les résultats étiquetés et la validation le permettent, au lieu de le traiter comme de la génération de texte générique.
:::

:::warning Pièges courants
- **Entraîner un modèle personnalisé pour un problème déjà résolu.** La reconnaissance vocale, la traduction et l'OCR existent déjà comme services gérés. Commencez par là.
- **Confondre Polly et Transcribe.** Transcribe transforme la parole en texte. Polly transforme le texte en parole.
- **Confondre Textract et Rekognition.** Textract lit les documents, formulaires et tableaux. Rekognition analyse les images et vidéos pour détecter des objets, des visages et des scènes.
- **Utiliser un FM pour du scoring réglementé.** Une sortie non déterministe et difficile à expliquer convient mal aux décisions auditées sur données structurées.
- **Oublier Lex pour les robots conversationnels.** Lex fournit les intentions, les emplacements (slots) et la gestion de dialogue ; c'est le service géré pour les interfaces conversationnelles.
:::

:::exam-lens Points clés de l'examen
- Associer un besoin métier à Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize ou SageMaker AI.
- Expliquer que les services d'IA gérés sont pré-entraînés et ne nécessitent aucune expertise ML, tandis que SageMaker AI sert aux modèles personnalisés.
- Choisir entre ML traditionnel et FM en fonction de la réglementation, de l'explicabilité et des contraintes opérationnelles.
- Reconnaître les pipelines combinés, tels que Transcribe puis Comprehend.
:::

## Résumé

- Les services d'IA gérés offrent des capacités pré-entraînées via une API sans entraînement.
- Transcribe : parole vers texte. Polly : texte vers parole. Translate : langues. Comprehend : analyse de texte. Lex : bots. Rekognition : images et vidéos. Textract : documents.
- SageMaker AI construit, entraîne et héberge des modèles personnalisés lorsqu'aucun service géré ne convient.
- Le ML traditionnel convient au scoring structuré, réglementé et à fort volume qui doit être expliqué.
- Les modèles de fondation conviennent aux tâches non structurées et ouvertes où une personne relit le résultat.
