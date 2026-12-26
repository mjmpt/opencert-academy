---
id: aif-l-2.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: fr
title: 'Concepts de l''IA générative : jetons, plongements, transformeurs, cycle de vie des FM et tarification par jeton'
summary: Les briques de base de la GenAI (jetons, découpage en segments, plongements, vecteurs, transformeurs, modèles multimodaux et de diffusion),
  le cycle de vie des modèles de fondation, la tarification par jeton et l'ingénierie de contexte.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - token-based pricing
  - context engineering
  - diffusion models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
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
L'équipe support d'un éditeur de logiciels souhaite un assistant qui réponde aux questions des clients à partir de 4 000 pages de manuels produit. Le contrôleur financier a vu la première facture d'un pilote de deux semaines et demande pourquoi la note a triplé alors que l'équipe « n'a fait qu'ajouter les manuels à l'invite ». La responsable d'ingénierie entend également des mots comme « tokens », « embeddings » et « context window » dans chaque réunion sans pouvoir les expliquer à la finance. Elle ouvre un ticket pour l'architecte cloud : « Expliquez les bases de la GenAI, comment nous sommes facturés et comment nous pouvons maîtriser les coûts sans nuire à la qualité. »
:::

## Ce qu'il faut savoir

### Jetons (Tokens)

Un **jeton (token)** est l'unité de texte qu'un modèle de langage lit et écrit. Il s'agit souvent d'un mot ou d'une partie de mot, plus la ponctuation. En anglais, on estime grossièrement qu'un jeton correspond à environ trois quarts d'un mot, mais chaque modèle possède son propre segmenteur (tokenizer), donc les décomptes varient d'un modèle à l'autre. Chaque requête comporte des **jetons d'entrée (input tokens)** (l'invite, y compris les instructions et les documents que vous y collez) et des **jetons de sortie (output tokens)** (la réponse du modèle).

Chaque modèle dispose d'une **fenêtre de contexte (context window)** : le nombre maximal de jetons qu'il peut prendre en compte dans une seule requête, entrée et sortie cumulées. Un contexte plus long vous permet d'inclure davantage de contenu, mais coûte plus cher et peut ralentir le modèle.

### Découpage en segments (Chunking)

Les documents volumineux ne tiennent pas dans une invite, et tous les envoyer à chaque fois est un gaspillage. Le **découpage (chunking)** divise les documents en morceaux plus petits, par exemple de quelques centaines de jetons chacun, souvent avec un léger chevauchement. Chaque segment peut ensuite être indexé, et seuls les segments pertinents sont envoyés au modèle. Amazon Bedrock Knowledge Bases propose des stratégies de découpage telles que le découpage à taille fixe, hiérarchique et sémantique.

### Plongements (Embeddings) et vecteurs

Un **plongement (embedding)** est une liste de nombres (un **vecteur**) qui représente le sens d'un texte, d'une image ou d'une autre donnée. Un **modèle d'embeddings** le génère. Les textes ayant un sens proche obtiennent des vecteurs proches l'un de l'autre, même s'ils ne partagent aucun mot. « Comment réinitialiser mon mot de passe ? » et « J'ai oublié mon identifiant » se retrouvent proches l'un de l'autre. Les vecteurs sont stockés dans une **base de données vectorielle** et recherchés par similarité. C'est ainsi qu'un système trouve le bon extrait de manuel pour une question.

### Transformeurs (Transformers), LLM et modèles de fondation

- Un **transformeur (transformer)** est l'architecture de réseau de neurones derrière les LLM modernes. Son idée clé, l'**attention**, permet au modèle de pondérer dans quelle mesure chaque jeton de l'entrée est lié à tous les autres jetons, ce qui lui permet de capter le contexte sur des textes longs.
- Un **grand modèle de langage (LLM)** est un transformeur entraîné sur d'immenses volumes de texte pour prédire le jeton suivant. Ce simple objectif, à grande échelle, lui confère la capacité de répondre, résumer, traduire et écrire du code.
- Un **modèle de fondation (FM)** est un grand modèle pré-entraîné sur des données variées qui peut être adapté à de nombreuses tâches. Les LLM sont un type de FM.
- Un **modèle multimodal** accepte ou produit plus d'un type de données, par exemple du texte et des images ensemble : décrire une photo ou répondre à une question sur un graphique.
- Un **modèle de diffusion** génère des images (et d'autres médias) en apprenant à retirer du bruit étape par étape. Il part d'un bruit aléatoire et l'affine en une image correspondant à l'invite textuelle.

### L'ingénierie d'invite en une ligne

L'**ingénierie d'invite (prompt engineering)** consiste à concevoir l'entrée (instructions, contexte, exemples, format) afin que le modèle produise une sortie utile. Elle est traitée en profondeur dans le domaine 3.

### Cas d'usage typiques de la GenAI

Génération de texte, d'images, de vidéo et d'audio ; synthèse ; assistants d'IA et chatbots ; traduction ; génération de code ; agents de service client ; recherche sémantique ; moteurs de recommandation.

### Le cycle de vie d'un modèle de fondation

| Étape | Ce qui se passe |
|---|---|
| Sélection des données | Choisir et nettoyer de grandes données d'entraînement diversifiées |
| Sélection du modèle | Choisir une architecture ou un FM existant adapté à la tâche |
| Pré-entraînement | Entraîner sur de vastes données non étiquetées (très coûteux, effectué par les fournisseurs de modèles) |
| Ajustement fin (Fine-tuning) | Adapter le modèle avec des données plus restreintes propres à la tâche ou au domaine |
| Évaluation | Tester la qualité, la sécurité et le coût par rapport à des références et à vos propres données |
| Déploiement | Le rendre disponible via une API ou un point de terminaison |
| Retour d'information (Feedback) | Recueillir les avis utilisateurs et les erreurs pour améliorer les invites, les données ou le modèle |

### Tarification par jeton

La plupart des FM gérés, y compris les modèles à la demande dans Amazon Bedrock, sont facturés **par jeton**, avec des tarifs distincts pour les jetons d'entrée et les jetons de sortie. Les jetons de sortie coûtent généralement plus cher par jeton que les jetons d'entrée. Cela a des effets directs :

- **Les invites longues coûtent de l'argent à chaque appel.** Coller un manuel de 30 000 jetons dans chaque question facture 30 000 jetons d'entrée par question.
- **Les réponses longues coûtent plus cher et prennent plus de temps.** La sortie est générée jeton par jeton, donc la latence augmente avec la longueur de la réponse.
- **Les modèles plus grands coûtent généralement plus cher par jeton** et répondent plus lentement que les modèles plus petits.

### Ingénierie de contexte (Context engineering)

L'**ingénierie de contexte** consiste à décider ce qui entre dans la fenêtre de contexte du modèle pour chaque requête : les instructions système, les segments pertinents récupérés, l'historique de conversation, les résultats d'outils et la question de l'utilisateur. Une bonne ingénierie de contexte donne au modèle exactement ce dont il a besoin et rien de plus. Elle améliore la précision (moins de bruit, moins de contradictions), réduit le coût (moins de jetons d'entrée) et diminue la latence.

## Comment cela fonctionne en pratique

L'architecte extrait les décomptes de jetons des journaux du pilote et compare deux conceptions.

```text
Conception pilote A : section complète du manuel collée dans chaque invite
  Instructions système          800 jetons
  Sections de manuel collées 28 000 jetons
  Question                       60 jetons
  Réponse                       400 jetons
  Par question : 28 860 en entrée + 400 en sortie
  Questions par jour : 3 000
  Jetons d'entrée quotidiens : 86 580 000
  Jetons de sortie quotidiens : 1 200 000

Conception B : découpage + plongements des manuels, envoi des 5 segments les plus pertinents
  Instructions système          800 jetons
  Segments récupérés (5 x 300) 1 500 jetons
  Question                       60 jetons
  Réponse (plafonnée)           300 jetons
  Par question : 2 360 en entrée + 300 en sortie
  Jetons d'entrée quotidiens :  7 080 000
  Jetons de sortie quotidiens :   900 000
  En plus : plongements initiaux pour 4 000 pages, faible coût quotidien pour les nouvelles pages
```

La conception B réduit les jetons d'entrée quotidiens de plus de 90 %. Comme seuls les segments pertinents sont transmis, le modèle a également moins de texte sans rapport susceptible de l'induire en erreur, et les réponses s'améliorent.

### Expliquer cela à la finance

L'architecte envoie trois points au contrôleur financier. La facture a augmenté parce que chaque question transportait une grande tranche des manuels en tant que jetons d'entrée. La solution est la récupération (retrieval) : stocker les manuels sous forme d'embeddings, trouver les quelques segments correspondant à chaque question et n'envoyer que ceux-ci. L'équipe va également plafonner la longueur des réponses et utiliser un modèle plus petit pour les questions simples, ce qui réduit le coût de sortie et la latence.

### Vérifier la qualité

Avant de basculer, l'équipe exécute 200 vraies questions passées dans les deux conceptions et demande à deux ingénieurs support de noter les réponses. La conception B obtient une note égale ou supérieure sur 93 % d'entre elles, pour une fraction du coût.

:::predict L’équipe d’assistance insérait 28 000 jetons de texte tiré des manuels d’assistance dans chacune de ses 3 000 demandes quotidiennes, alors que les réponses pertinentes du pilote provenaient généralement de quelques sections. Quelle conception l’architecte devrait-il recommander, et pourquoi ?
Utiliser la recherche dans des manuels découpés en segments et envoyer uniquement les segments pertinents avec la question. Cela réduit la taille des données d’entrée répétées, diminue les frais liés aux tokens et la latence, et fournit au modèle un contexte lié à la demande d’assistance. Avant de remplacer le pilote, l’équipe devrait comparer la qualité de la recherche et le nombre total de tokens sur les mêmes questions.
:::

:::warning Pièges courants
- **Traiter les jetons comme des mots.** Le nombre de jetons dépend du segmenteur ; estimez-le avec les compteurs propres du modèle issus des journaux.
- **Ignorer les jetons de sortie.** Ils sont généralement facturés plus cher par jeton et déterminent la latence.
- **Bourrer la fenêtre de contexte.** Plus de contexte n'est pas toujours meilleur. Le texte non pertinent augmente le coût et peut réduire la précision.
- **Confondre les embeddings avec la réponse générée.** Les embeddings sont des vecteurs utilisés pour la recherche et la similarité ; ce ne sont pas des textes destinés aux utilisateurs.
- **Confondre modèles de diffusion et transformeurs.** Les modèles de diffusion sont le choix courant pour la génération d'images par débruitage ; les transformeurs dominent le texte.
:::

:::exam-lens Points clés de l'examen
- Définir jetons, découpage (chunking), embeddings, vecteurs, transformeurs, LLM, FM, modèles multimodaux et de diffusion.
- Reconnaître les cas d'usage de la GenAI tels que la synthèse, les assistants, la traduction, la génération de code et la recherche.
- Placer les étapes du cycle de vie des FM dans l'ordre, de la sélection des données au retour d'information.
- Expliquer comment la tarification par jeton en entrée et en sortie affecte le coût et la latence.
- Décrire l'ingénierie de contexte et pourquoi elle améliore la qualité et le coût.
:::

## Résumé

- Les jetons sont l'unité de facturation et de traitement ; l'entrée et la sortie sont comptées séparément.
- Le découpage et les embeddings vous permettent de trouver et d'envoyer uniquement les extraits pertinents de documents volumineux.
- Les transformeurs utilisent l'attention et alimentent les LLM ; les modèles de diffusion génèrent des images à partir de bruit.
- Le cycle de vie des FM va de la sélection des données et du modèle au retour d'information en passant par le pré-entraînement, l'ajustement fin, l'évaluation et le déploiement.
- L'ingénierie de contexte place les bonnes informations, et uniquement celles-ci, dans chaque requête.
