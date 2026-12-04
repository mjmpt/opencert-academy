---
id: clf-l-3.7
exam: clf-c02
lang: fr
title: "Services d'IA et d'apprentissage automatique sur AWS"
summary: "Services d'IA prêts à l'emploi pour les documents, le texte, les images, la parole et le chat, Amazon SageMaker AI pour construire vos propres modèles, et Amazon Bedrock et Amazon Q pour l'IA générative."
---

## Scénario

Une compagnie d'assurance reçoit chaque jour 5 000 formulaires de sinistre sous forme de PDF numérisés, et des employés saisissent à la main les champs dans le système de gestion des sinistres. Les clients veulent déclarer un sinistre par téléphone en dehors des heures de bureau. L'équipe réclamations lit chaque e-mail pour repérer les messages en colère, et l'équipe data science, composée de deux personnes, veut construire un modèle qui prédit quels sinistres sont susceptibles d'être frauduleux. Le directeur des opérations demande à l'architecte cloud quels services AWS aident chaque groupe, et lesquels exigent des compétences en apprentissage automatique.

## Ce qu'il faut savoir

### Trois niveaux d'IA sur AWS

AWS propose l'IA et l'apprentissage automatique à trois niveaux. Plus vous construisez vous-même, plus vous gagnez en contrôle, et plus vous avez besoin de compétences.

| Niveau | Ce que vous obtenez | Compétences requises | Exemples |
|---|---|---|---|
| **Services d'IA** | Un modèle entraîné derrière une API pour une tâche courante | Les développeurs appellent une API ; aucune compétence en ML | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate |
| **Services d'IA générative** | Modèles de fondation et assistants | Rédaction de requêtes (prompts), intégration aux applications | Amazon Bedrock, Amazon Q |
| **Plateforme de ML** | Outils pour construire, entraîner et déployer vos propres modèles | Data scientists et ingénieurs ML | Amazon SageMaker AI |

### Services d'IA prêts à l'emploi

| Service | Tâche | Exemple dans l'assurance |
|---|---|---|
| **Amazon Textract** | Extraire le texte imprimé et manuscrit, les formulaires et les tableaux des documents numérisés | Lire les champs du formulaire de sinistre |
| **Amazon Comprehend** | Traitement du langage naturel : entités, expressions clés, sentiment, langue | Signaler les e-mails en colère grâce à un sentiment négatif |
| **Amazon Rekognition** | Analyser les images et les vidéos : objets, scènes, visages, texte, contenus inappropriés | Vérifier que les photos de dégâts montrent bien un véhicule |
| **Amazon Lex** | Créer des interfaces conversationnelles (chatbots) par la voix et par le texte | Déclaration de sinistre par téléphone en dehors des heures de bureau |
| **Amazon Polly** | Transformer le texte en parole naturelle | Lire l'état du sinistre à voix haute sur la ligne téléphonique |
| **Amazon Transcribe** | Transformer la parole en texte | Transcrire les appels enregistrés pour les revoir |
| **Amazon Translate** | Traduire le texte d'une langue à l'autre | Traduire les sinistres envoyés dans d'autres langues |
| **Amazon Kendra** | Recherche intelligente dans les documents de l'entreprise | Rechercher dans les contrats d'assurance par question |

Ces services sont facturés à l'usage. Vous envoyez des données à l'API, et vous recevez des résultats. Vous ne choisissez pas de serveurs et vous n'entraînez pas de modèles, même si certains services vous permettent d'ajouter des étiquettes ou des vocabulaires personnalisés.

### Amazon SageMaker AI

**Amazon SageMaker AI** est un service entièrement géré pour construire, entraîner et déployer des modèles d'apprentissage automatique. Il fournit des notebooks pour la préparation des données, un entraînement managé sur un calcul extensible, le réglage automatique des modèles et des points de terminaison pour servir les prédictions. Les data scientists y recourent lorsqu'aucun service prêt à l'emploi ne convient, par exemple pour un modèle de fraude entraîné sur l'historique de sinistres de l'entreprise. SageMaker AI supprime le travail de construction et d'exploitation de l'infrastructure de ML ; il ne supprime pas le besoin de comprendre les données et le modèle.

### Amazon Bedrock

**Amazon Bedrock** donne accès à des **modèles de fondation** d'Amazon et d'autres entreprises d'IA, par une seule API. Vous pouvez les utiliser pour générer du texte, résumer, répondre à des questions et construire des agents, sans gérer d'infrastructure. Vous pouvez personnaliser les modèles avec vos propres données et les relier aux connaissances de l'entreprise grâce à la recherche augmentée. Bedrock convient aux applications d'IA générative, comme la rédaction de réponses aux clients ou le résumé de longs dossiers de sinistre.

### Amazon Q

**Amazon Q** est l'assistant d'IA générative d'AWS. **Amazon Q Developer** aide les développeurs et le personnel informatique à écrire, expliquer et dépanner du code, et à comprendre les ressources AWS. **Amazon Q Business** répond aux questions et accomplit des tâches à partir des sources de données de l'entreprise, avec des contrôles d'accès.

### Lequel choisir

| Besoin | Choisir |
|---|---|
| Une tâche courante comme l'OCR, la traduction ou la parole | Un service d'IA (Textract, Translate, Transcribe) |
| Un chatbot ou un bot vocal | Amazon Lex |
| Une application d'IA générative utilisant des modèles de fondation | Amazon Bedrock |
| Un assistant pour les développeurs ou pour les connaissances de l'entreprise | Amazon Q |
| Un modèle sur mesure entraîné sur vos propres données | Amazon SageMaker AI |

## Comment cela fonctionne en pratique

L'architecte associe le besoin de chaque équipe à un service.

```text
Équipe            Besoin                             Service
Réception sinistres Lire 5,000 formulaires numérisés par jour  Amazon Textract (formulaires et tableaux)
Centre d'appels   Déclaration vocale hors heures      Bot Amazon Lex, voix Amazon Polly,
                                                      via le centre de contacts
Réclamations      Repérer les e-mails en colère       Analyse de sentiment Amazon Comprehend
Data science      Modèle de prédiction de fraude      Amazon SageMaker AI
Gestionnaires     Résumés des longs dossiers de sinistres   Modèle de fondation Amazon Bedrock
```

### Le flux de saisie

1. Un PDF numérisé arrive dans un bucket S3.
2. Un événement S3 démarre une fonction Lambda.
3. La fonction appelle Textract pour analyser le document à la recherche de formulaires et de tableaux.
4. Textract renvoie des paires clé-valeur, comme « Policy number » et sa valeur, avec un score de confiance.
5. La fonction écrit les champs dans la base des sinistres. Les champs à faible confiance sont envoyés à un employé pour vérification.

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

Les employés cessent de saisir chaque champ et ne vérifient que ceux qui sont incertains.

### Le modèle de fraude

L'équipe data science exporte vers S3 deux années de sinistres étiquetés, prépare les caractéristiques dans un notebook SageMaker AI, entraîne un modèle sur du calcul managé, puis le déploie sur un point de terminaison. Le système de sinistres appelle ce point de terminaison pour obtenir un score de risque pour chaque nouveau sinistre. Le modèle doit être réentraîné à mesure que les schémas de fraude évoluent, ce que l'équipe planifie chaque trimestre.

### Usage responsable

L'architecte ajoute deux règles à la conception. Une personne examine tout sinistre signalé par le modèle avant qu'il ne soit refusé, et l'équipe vérifie les résultats du modèle entre différents groupes de clients afin de détecter tout biais injuste. AWS documente les pratiques d'IA responsable pour Bedrock comme pour SageMaker AI, et l'examen attend de vous que vous sachiez que la revue humaine et la surveillance restent votre responsabilité.

## Pièges courants

- **Choisir SageMaker AI pour une tâche qu'un service d'IA accomplit déjà.** Si Textract ou Translate convient, utilisez-le ; aucun entraînement n'est nécessaire.
- **Confondre Lex avec Polly et Transcribe.** Lex construit la conversation. Polly fait parler le texte. Transcribe convertit la parole en texte.
- **Croire que Bedrock entraîne des modèles à partir de zéro.** Il donne accès à des modèles de fondation existants, que vous pouvez personnaliser.
- **Confondre Comprehend et Textract.** Textract extrait le texte des documents. Comprehend trouve le sens du texte.
- **Supposer que les résultats de l'IA ne nécessitent aucune vérification.** Gardez une personne dans la boucle pour les décisions qui touchent les clients.

## Points clés de l'examen

- Associer une tâche métier à un service d'IA prêt à l'emploi, comme Textract, Comprehend, Rekognition, Lex, Polly, Transcribe ou Translate.
- Savoir que SageMaker AI sert à construire, entraîner et déployer des modèles sur mesure.
- Reconnaître Amazon Bedrock comme le service pour les modèles de fondation et les applications d'IA générative.
- Identifier Amazon Q comme l'assistant d'IA générative pour les développeurs et les utilisateurs métier.
- Comprendre que les services d'IA ne demandent aucune expertise en ML, alors que SageMaker AI en demande.

## Résumé

- Les services d'IA d'AWS exposent des modèles entraînés via des API pour les documents, le texte, les images, la parole et le chat.
- Textract lit les documents, Comprehend analyse le texte, Rekognition analyse les images et les vidéos.
- Lex construit des chatbots ; Polly parle ; Transcribe écoute ; Translate traduit.
- SageMaker AI construit, entraîne et déploie des modèles sur mesure.
- Bedrock donne accès aux modèles de fondation ; Amazon Q est l'assistant d'IA générative.
