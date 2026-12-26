---
id: aif-l-3.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.3
lang: fr
title: Entraînement et fine-tuning de modèles de fondation, et préparation des données
summary: Pré-entraînement, fine-tuning, pré-entraînement continu, distillation et fine-tuning par renforcement, les méthodes de fine-tuning (instruction
  tuning, adaptation au domaine, apprentissage par transfert), et la manière de sélectionner, gouverner, dimensionner et étiqueter les données,
  y compris le RLHF.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - fine-tuning
  - reinforcement fine-tuning
  - distillation
  - labeled
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/model-distillation.html
  title: Model distillation (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - distillation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/how-it-works-training.html
  title: Train a model with Amazon SageMaker AI
  checked: 2026-11-24
  expect:
  - training
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - instruction tuning
  - transfer learning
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
Un cabinet d'avocats utilise un modèle de fondation généraliste pour rédiger les premières versions des courriers clients. Les associés apprécient la rapidité, mais pas le résultat : les courriers ne respectent pas la structure du cabinet, utilisent l'orthographe américaine pour des clients britanniques et omettent les clauses de réserve habituelles du cabinet. L'ajout de longs exemples dans le prompt aide, mais rend chaque appel lent et coûteux. Le responsable de la gestion des connaissances propose de personnaliser un modèle et demande un plan à l'équipe informatique : "Quel type d'entraînement nous faut-il, quelles données devons-nous préparer et quelle gouvernance s'applique, sachant qu'il s'agit de correspondances clients ?"
:::

## Ce qu'il faut savoir

### Les éléments clés de l'entraînement d'un FM

- **Pré-entraînement (pre-training)** : entraîner un modèle de zéro sur un jeu de données très vaste, général et majoritairement non étiqueté (textes du web, livres, code) afin qu'il apprenne le langage en général. Cela exige une puissance de calcul massive et est réalisé par les fournisseurs de modèles, non par la plupart des clients.
- **Fine-tuning** : prendre un modèle pré-entraîné et poursuivre son entraînement sur un jeu de données plus petit, spécifique à une tâche et généralement **étiqueté**, composé de paires prompt et réponse. Les poids du modèle changent afin qu'il devienne meilleur sur cette tâche.
- **Pré-entraînement continu (continued pre-training)** : poursuivre l'entraînement du modèle pré-entraîné sur de grands volumes de texte de domaine **non étiqueté**, tels que des décisions de justice ou de la littérature médicale, afin qu'il apprenne le vocabulaire et les connaissances de ce domaine.
- **Distillation** : transférer les connaissances d'un grand modèle **enseignant (teacher)** vers un modèle **élève (student)** plus petit. Amazon Bedrock génère des réponses à partir du modèle enseignant pour vos prompts et affine le modèle élève sur celles-ci, offrant un modèle plus rapide et moins coûteux pour ce cas d'usage.

Amazon Bedrock répertorie actuellement le fine-tuning supervisé, le fine-tuning par renforcement et la distillation parmi ses méthodes de personnalisation. Le fine-tuning par renforcement apprend à partir de scores renvoyés par des fonctions de récompense que vous définissez, plutôt qu'à partir de réponses étiquetées fixes.

### Méthodes de fine-tuning

| Méthode | Principe | Exemple |
|---|---|---|
| Instruction tuning | Entraîner sur de nombreux exemples d'instructions et de réponses idéales pour que le modèle suive les instructions d'une manière définie | "Rédigez un courrier confirmant..." donne un courrier au style du cabinet |
| Adaptation au domaine | Adapter le modèle au langage et aux conventions d'un secteur | Terminologie juridique, orthographe britannique, style de citation |
| Apprentissage par transfert (transfer learning) | Réutiliser ce qu'un modèle a appris sur une tâche comme point de départ pour une autre | Partir d'un modèle généraliste et l'adapter à la rédaction de courriers |
| Pré-entraînement continu | Fournir du texte de domaine non étiqueté pour approfondir la connaissance métier | Des milliers de jugements passés anonymisés |

Le fine-tuning lui-même est une forme d'apprentissage par transfert : les connaissances générales sont transférées et les nouvelles données façonnent le comportement.

### Préparer les données pour le fine-tuning

Le guide d'examen mentionne les aspects essentiels :

- **Curation des données** : sélectionner des exemples pertinents et de haute qualité. Supprimer les doublons, erreurs, modèles obsolètes et tout ce que vous ne voudriez pas voir copié par le modèle. La qualité prime sur la quantité.
- **Gouvernance** : confirmer que vous avez le droit d'utiliser les données, supprimer ou masquer les informations personnelles et confidentielles, tracer l'origine des données, contrôler qui peut y accéder et respecter les règles de conservation.
- **Volume (taille)** : suffisamment d'exemples pour couvrir la variété de la tâche. Quelques centaines à quelques milliers de bonnes paires constituent une plage de départ courante pour le fine-tuning ; le pré-entraînement continu nécessite beaucoup plus de texte. Vérifiez les limites documentées du modèle.
- **Étiquetage (labeling)** : pour le fine-tuning supervisé, chaque exemple nécessite une réponse correcte. Des experts les rédigent ou les approuvent. Des outils tels qu'Amazon SageMaker Ground Truth peuvent gérer le travail d'étiquetage.
- **Représentativité** : les données doivent refléter les demandes réelles : tous les types de courriers, types de clients et cas limites. Si 90 % des exemples concernent un seul type de courrier, le modèle sera faible sur les autres.
- **Séparation (splits)** : conservez les exemples de validation et de test séparés des données d'entraînement.

### Apprentissage par renforcement à partir du retour humain (RLHF)

Le **RLHF (Reinforcement Learning from Human Feedback)** aligne un modèle sur les préférences humaines. Des personnes comparent ou classent plusieurs réponses d'un modèle à un même prompt. Ces classements servent à entraîner un modèle de récompense, puis le FM est optimisé pour produire des réponses obtenant un score élevé auprès de ce modèle de récompense. Les fournisseurs de modèles utilisent le RLHF pour rendre les modèles plus utiles et plus sûrs. Côté clients, le même principe apparaît sous forme de collecte de données de préférence humaine ou de fine-tuning par renforcement basé sur des récompenses.

### Comparaison des coûts et des efforts

| Approche | Données nécessaires | Coût relatif |
|---|---|---|
| Prompting avec exemples | Quelques exemples | Le plus faible, mais ajoute des jetons à chaque appel |
| Fine-tuning | Des centaines à des milliers de paires étiquetées | Modéré : entraînement par jeton traité, stockage du modèle, hébergement |
| Distillation | Prompts (le modèle enseignant rédige les réponses) | Entraînement modéré, puis inférence moins coûteuse |
| Pré-entraînement continu | Grand corpus de domaine non étiqueté | Élevé |
| Pré-entraînement | Immense corpus général | Le plus élevé |

Amazon Bedrock facture l'entraînement de modèle en fonction des jetons traités (jetons des données d'entraînement multipliés par le nombre d'époques), plus un stockage mensuel pour le modèle personnalisé.

## Comment cela fonctionne en pratique

L'équipe informatique rédige le plan de personnalisation.

```text
Modèle de rédaction de courriers : plan de personnalisation (KM-77)

Objectif      Courriers au format du cabinet, orthographe britannique, clauses standard
Méthode       Fine-tuning supervisé (instruction tuning) sur un modèle de base Bedrock
Pourquoi pas  Pré-entraînement continu : le problème porte sur le style et le format,
              pas sur les connaissances juridiques
              RAG : les clauses et la structure relèvent du comportement ; la RAG reste
              réservée plus tard aux faits des dossiers

Données
  Source      12 000 courriers envoyés (2022-2026), export GED
  Curation    conserver uniquement les courriers validés par les associés -> 3 100
              supprimer doublons et modèles remplacés -> 2 400
  Gouvernance noms clients, adresses, numéros de dossier masqués par script + contrôle manuel
              validation juridique de l'utilisation des correspondances pour l'entraînement
              bucket d'entraînement chiffré avec KMS, accès : 3 ingénieurs nommés
  Format      JSONL, un enregistrement par ligne : {"prompt": "...", "completion": "..."}
  Étiquettes  prompt = instruction rédigée par les collaborateurs ; completion = courrier validé
  Équilibre   8 types de courriers, 250 à 350 exemples chacun
  Répartition 2 000 entraînement / 200 validation / 200 test (jeu de test intact)

Évaluation    les associés notent 100 courriers de test : structure, orthographe, clauses, exactitude
Déploiement   modèle personnalisé ; capacité d'inférence selon les règles Bedrock dédiées
```

### Ce à quoi ressemble un enregistrement d'entraînement

```text
{"prompt": "Rédigez un courrier au client confirmant la réception du bail signé et expliquant la prochaine étape (enregistrement). Le client est un particulier britannique.",
 "completion": "Dear [CLIENT NAME],\n\nThank you for returning the signed lease, which
 we received on [DATE]. ... This letter does not constitute advice on matters outside
 the scope of our engagement.\n\nYours sincerely,\n[FEE EARNER]"}
```

### Ce que les associés ont constaté

Après le fine-tuning, 91 courriers de test sur 100 respectaient la structure du cabinet et incluaient les bonnes clauses, contre 54 avec le modèle de base et un prompt court. Les prompts sont devenus beaucoup plus courts parce que le style ne nécessitait plus de longs exemples à chaque appel, réduisant ainsi les jetons en entrée par courrier.

:::predict L’équipe du cabinet d’avocats devrait-elle affiner son modèle pour qu’il mémorise les échéances actuelles de dépôt ?
Éléments : les exemples proposés enseignent la structure des lettres et le placement des réserves, tandis que le cabinet traite aussi des détails de dossiers et des échéances juridiques qui évoluent. Conservez les faits changeants dans une source de récupération approuvée ou dans le contexte du dossier examiné, et utilisez l’affinage uniquement pour renforcer des comportements de réponse stables, comme la structure et le ton. Avant l’entraînement, vérifiez que chaque exemple est autorisé, à jour pour le comportement enseigné, correctement étiqueté et représentatif des types de lettres. Réservez des exemples distincts pour l’évaluation. Après l’entraînement, comparez le modèle affiné au modèle de base avec les mêmes invites et les mêmes critères d’examen. Un score élevé sur les exemples utilisés pour l’entraînement ne prouve pas que le modèle traitera correctement un nouveau dossier. Le personnel juridique reste responsable de la vérification des affirmations de fond avant l’envoi d’une lettre.
:::

:::warning Pièges courants
- **Utiliser le fine-tuning pour ajouter des faits évolutifs.** Les lois et les détails des dossiers changent ; utilisez la RAG pour les faits et le fine-tuning pour le comportement.
- **Entraîner sur des données non vérifiées.** Le modèle copie les erreurs et les anciens modèles de documents. Effectuez la curation d'abord.
- **Négliger la gouvernance.** Les données clients ou personnelles dans les jeux d'entraînement exigent une base légale, un masquage et un contrôle d'accès.
- **Exemples déséquilibrés.** Un modèle entraîné principalement sur un seul type de courrier obtient de mauvais résultats sur les autres.
- **Confondre pré-entraînement continu et fine-tuning.** Le pré-entraînement continu utilise du texte de domaine non étiqueté ; le fine-tuning utilise des paires prompt et réponse étiquetées.
:::

:::exam-lens Points clés de l'examen
- Distinguer pré-entraînement, fine-tuning, pré-entraînement continu et distillation.
- Décrire l'instruction tuning, l'adaptation au domaine et l'apprentissage par transfert.
- Expliquer la préparation des données : curation, gouvernance, volume, étiquetage et représentativité.
- Décrire le RLHF et expliquer pourquoi il aligne les modèles sur les préférences humaines.
:::

## Résumé

- Le pré-entraînement développe les capacités générales ; le fine-tuning adapte le comportement avec des exemples étiquetés.
- Le pré-entraînement continu ajoute des connaissances métier à partir de texte non étiqueté ; la distillation fait agir un modèle plus petit comme un plus grand.
- De bonnes données de fine-tuning sont sélectionnées, gouvernées, étiquetées, équilibrées et représentatives.
- Le RLHF utilise des classements humains pour entraîner un signal de récompense qui façonne le comportement du modèle.
- L'entraînement est facturé aux jetons traités, et les modèles personnalisés ajoutent des coûts de stockage et d'hébergement.
