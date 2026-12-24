---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: fr
title: "Services d’IA et d’apprentissage automatique sur AWS"
summary: "Services d’IA prêts à l’emploi pour documents, texte, images, parole et chat ; Amazon Bedrock et Amazon Q pour l’IA générative ; Amazon SageMaker AI pour construire des modèles personnalisés."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Automatiser les demandes d’indemnisation sans perdre le contrôle humain
L’assureur traite chaque jour 5 000 formulaires de sinistre numérisés. Les clients doivent pouvoir déclarer un sinistre par téléphone en dehors des heures ouvrables. Les équipes veulent repérer le sentiment dans les plaintes, résumer de longs dossiers et entraîner un modèle de fraude sur les résultats historiques autorisés. Le choix doit distinguer les API d’IA prêtes à l’emploi, les applications génératives avec modèles de fondation et le développement de modèles personnalisés. L’automatisation peut préparer ou signaler une information ; un responsable de sinistre conserve la décision défavorable.
:::

## Trois niveaux d’IA et de machine learning sur AWS

| Niveau | Utilisateur type | Compétence et infrastructure | Services AWS |
|---|---|---|---|
| **1. Services d’IA prêts à l’emploi** | Développeur qui appelle une API gérée | Pas d’expertise ML ; pas de cluster à administrer | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate, Kendra |
| **2. IA générative** | Développeurs, équipes informatiques et utilisateurs métier | Prompts, intégration et contrôle des accès ; pas de GPU à gérer | Amazon Bedrock, Amazon Q |
| **3. Plateforme de ML personnalisé** | Data scientists et ingénieurs ML | Préparer, entraîner, évaluer, régler et déployer des modèles | Amazon SageMaker AI |

Le niveau le plus personnalisable n’est pas automatiquement le meilleur. Une API gérée peut déjà remplir une tâche commune. Une plateforme de modèle personnalisé est utile lorsque les données et le cas métier exigent une prédiction que les services prêts à l’emploi ne fournissent pas. Pour chaque demande, commencez par le résultat attendu, les données permises, la personne qui vérifiera le résultat et l’échec qui impose une revue manuelle.

## Comparer rapidement les services d’IA CLF-C02

| Besoin métier | Service AWS exact | Différence à retenir |
|---|---|---|
| Extraire du texte imprimé ou manuscrit, des formulaires et tableaux de PDF numérisés | **Amazon Textract** | Renvoie des blocs structurés et relations de formulaire, au-delà d’un OCR brut |
| Détecter sentiment, entités, expressions clés ou langue dans du texte | **Amazon Comprehend** | NLP pour comprendre le texte et trier des messages de plainte |
| Analyser images et vidéos : objets, scènes, visages ou contenu inapproprié | **Amazon Rekognition** | Vision par ordinateur pour examiner, par exemple, des photos de dommages |
| Construire un chatbot conversationnel vocal ou textuel | **Amazon Lex** | Interface conversationnelle qui peut s’intégrer à Amazon Connect |
| Convertir du texte en parole | **Amazon Polly** | Lit le statut d’un dossier par téléphone |
| Convertir une parole enregistrée en texte | **Amazon Transcribe** | Produit des transcriptions consultables |
| Traduire entre langues | **Amazon Translate** | Traduction automatique neuronale |
| Chercher en langage naturel dans des documents d’entreprise | **Amazon Kendra** | Recherche intelligente dans les dépôts de contrats et de politiques |
| Construire une application générative avec des modèles de fondation via une API | **Amazon Bedrock** | Accès géré aux modèles, bases de connaissances et agents |
| Fournir un assistant génératif prêt à l’emploi | **Amazon Q** | Q Developer pour le code et AWS ; Q Business pour les connaissances d’entreprise avec contrôle d’accès |
| Construire, entraîner, régler et déployer un modèle personnalisé | **Amazon SageMaker AI** | Notebooks, tâches d’entraînement, réglage et endpoints d’inférence |

## Automatiser la réception des sinistres avec une supervision responsable

La commande ci-dessous analyse un document fictif d’une seule page depuis un objet S3 de formation et demande l’analyse des formulaires et tableaux. Elle retourne les types de blocs détectés et le nombre de pages, pas une décision de sinistre. L’opération peut être facturée lorsqu’elle est exécutée sur AWS. Utilisez un compte de formation autorisé et un document synthétique dans S3, dans la même Région. Pour un document de plusieurs pages, utilisez le flux asynchrone documenté au lieu de supposer qu’une requête synchrone convient.

```bash
# Extraire les formulaires et tableaux d’un sinistre fictif d’une page dans le bucket de formation.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

Une réponse d’analyse ne garantit pas que chaque champ est exact. L’équipe doit comparer les champs attendus, notamment le numéro de police et les montants, à une source de référence. Les valeurs manquantes ou à faible confiance restent des brouillons et sont envoyées à un employé. Une mesure d’acceptation utile est le taux de champs correctement extraits sur un jeu de formulaires représentatif, avec un seuil par champ et un nombre d’exceptions envoyées au contrôle humain. Si la qualité baisse pour un type de formulaire ou un groupe de clients, suspendre l’automatisation concernée et revoir l’échantillon, le modèle ou le processus.

Pour le modèle de fraude, SageMaker AI permet à l’équipe data science de préparer les variables, d’entraîner et de comparer des candidats. L’équipe définit une séparation de validation avant de regarder le résultat, vérifie les faux positifs par catégorie pertinente et fait examiner les signalements par un gestionnaire. Un score de modèle ne constitue pas à lui seul une décision de refus. Bedrock, de son côté, est à évaluer pour résumer un dossier avec un modèle de fondation ou retrouver des passages approuvés ; l’équipe configure toujours l’accès aux documents, l’ancrage des réponses et les garde-fous.

:::predict Avant de vérifier : l’équipe service client veut (1) transcrire des appels enregistrés, (2) repérer les e-mails exprimant de la colère et (3) construire un assistant génératif qui résume de longs dossiers avec des modèles de fondation sans gérer de GPU. Quels sont les trois services AWS exacts ?
**1. Amazon Transcribe** transforme la parole en texte. **2. Amazon Comprehend** analyse le sentiment et le langage. **3. Amazon Bedrock** fournit l’API gérée de modèles de fondation pour les applications génératives.
:::

:::warning Confusions fréquentes à l’examen sur l’IA et le ML
- N’utilisez pas SageMaker AI pour recréer une fonction déjà disponible dans Textract ou Translate sans besoin personnalisé démontré.
- Lex fournit l’interface conversationnelle ; Polly parle à partir du texte ; Transcribe transforme la parole en texte.
- Textract extrait le contenu et la structure d’un document ; Comprehend analyse le sens et le sentiment d’un texte.
- Bedrock donne accès à des modèles de fondation préentraînés. Il ne signifie pas que l’équipe entraîne un modèle de fondation depuis zéro.
:::

:::exam-lens CLF-C02 Domaine 3 (clf-3.7 IA/ML)
Associez Textract aux documents, Comprehend au NLP et au sentiment, Rekognition aux images et vidéos, Lex aux chatbots, Polly à la synthèse vocale, Transcribe à la transcription, Translate aux langues et Kendra à la recherche. Choisissez Bedrock pour une application générative utilisant des modèles de fondation. Choisissez SageMaker AI pour développer, entraîner, régler ou déployer un modèle personnalisé. Amazon SageMaker est la plateforme plus large ; SageMaker AI est le service d’IA nommé. Gardez une revue humaine pour les décisions importantes.
:::

## Examiner une demande d’IA avant de choisir un service

L’équipe sinistres demande un assistant qui résume les polices et suggère les passages d’un dossier à vérifier par un humain. La demande vise un modèle de fondation existant, la recherche dans des documents approuvés et un contrôle de réponse. Elle ne demande pas à l’assureur d’inventer une architecture de modèle. Amazon Bedrock est le premier service à évaluer, car il donne accès à des modèles de fondation et à des outils pour créer des applications génératives. L’équipe doit cependant configurer les modèles, les données de référence, les droits et les protections. « Géré » ne signifie pas « toujours exact » et n’autorise pas l’envoi de données sensibles sans revue de politique.

Une autre demande demande au groupe data science de prédire la fraude à partir des résultats historiques, de variables structurées et d’étiquettes autorisées de l’assureur. SageMaker AI couvre le chemin plus large de préparation, entraînement, réglage, évaluation et déploiement. Comparez les modèles sur un jeu de validation tenu à part et observez les erreurs par catégorie de sinistre. Une tâche d’entraînement ne décide pas de la politique de refus. Le gestionnaire reste responsable des décisions défavorables selon le processus de l’entreprise.

La plateforme Amazon SageMaker est plus large et comprend des capacités de données, d’analytique et d’IA. Le nom de service **Amazon SageMaker AI** désigne les fonctions de développement et de déploiement de modèles. Ne réduisez pas la plateforme entière à un notebook, et ne présentez pas Bedrock et SageMaker AI comme interchangeables. Bedrock vise les applications et agents construits autour de modèles de fondation. SageMaker AI permet des flux personnalisés, prédictifs et classiques avec davantage de contrôle de développement. Une équipe peut combiner les deux, mais cette intégration est un choix d’architecture, pas une obligation.

### Accepter, différer ou refuser le périmètre proposé

Avant de relier des dossiers clients au pilote, définissez des critères. Utilisez un petit échantillon autorisé sans identifiants personnels. Vérifiez que chaque réponse cite ou désigne une source, puis posez des questions dont la réponse n’existe pas dans le corpus approuvé. Le pilote n’est acceptable que si l’assistant refuse d’inventer une politique non étayée, respecte les droits du rôle autorisé et permet au gestionnaire de distinguer les suggestions générées du texte source. Si une réponse donne avec assurance une décision de sinistre sans preuve, arrêtez le déploiement et corrigez la recherche, le prompt ou le circuit de revue.

Gardez un ticket de validation distinct pour le modèle de fraude. Enregistrez la version du jeu de données, la date de séparation, le taux de faux positifs que l’équipe peut examiner et le seuil qui envoie un dossier en revue manuelle. Comparez le modèle de référence et le candidat sur des dossiers mis de côté. Acceptez une amélioration seulement si la mesure convenue progresse sans écart inexpliqué important pour un groupe concerné. Si le gain n’existe que sur les données d’entraînement ou si un segment subit beaucoup plus de faux positifs, refusez la mise en production et examinez données et méthode d’évaluation. Au niveau Cloud Practitioner, il faut reconnaître la catégorie de service et la limite de supervision, pas mémoriser un algorithme particulier.

:::warning Un service d’IA géré a toujours un responsable de décision
Bedrock réduit le travail d’infrastructure d’une application à modèles de fondation, et SageMaker AI peut gérer l’infrastructure de développement de modèles. Aucun ne remplace la revue des droits sur les données, des accès, de la précision, des biais, de la confidentialité et des décisions lourdes de conséquences. Gardez les textes générés au stade d’aide tant qu’un responsable n’a pas vérifié leur usage.
:::

:::exam-lens Choisir un service pour l’objectif clf-3.7
Utilisez les API prêtes à l’emploi lorsque la capacité demandée existe déjà. Choisissez Amazon Bedrock pour une application générative à modèles de fondation. Choisissez Amazon SageMaker AI pour développer, entraîner, régler ou déployer un modèle personnalisé. Distinguez la plateforme Amazon SageMaker du service SageMaker AI et conservez une supervision humaine pour les décisions importantes.
:::
