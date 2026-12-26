---
id: aif-l-3.4
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.4
lang: fr
title: 'Évaluer les modèles de fondation : revue humaine, benchmarks, évaluations Bedrock et métriques'
summary: Comment évaluer les sorties d'un FM avec une revue human-in-the-loop, des jeux de données de référence et les évaluations Amazon Bedrock,
  et ce que mesurent ROUGE, BLEU, BERTScore et LLM-as-a-judge.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-11-24
  expect:
  - evaluation
  - judge model
  - human workers
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - rouge
  - bertscore
  - llm-as-a-judge
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
  title: Amazon Augmented AI for human review (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - human review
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
Une entreprise de médias souhaite utiliser un modèle de fondation pour rédiger les courts résumés qui figurent sous chaque article d'actualité et pour les traduire en allemand et en français. La rédactrice en chef n'approuvera rien sans preuves : "Montrez-moi que les résumés sont exacts et conformes à notre ton, et que les traductions sont bonnes, avant d'en publier un seul." L'ingénieure ML dispose de trois modèles candidats et de deux semaines. Elle a besoin d'un plan d'évaluation auquel la direction puisse faire confiance et que l'équipe puisse relancer chaque fois qu'un modèle ou un prompt change.
:::

## Ce qu'il faut savoir

### Approches d'évaluation

| Approche | Ce que c'est | Point fort | Point faible |
|---|---|---|---|
| Évaluation human-in-the-loop | Des personnes notent ou comparent les sorties selon des critères | Juge les nuances, le ton, l'exactitude factuelle | Lente, coûteuse, peut varier selon les évaluateurs |
| Jeux de données de référence (benchmarks) | Jeux de données publics standard avec réponses connues ou sorties de référence | Comparables entre modèles, reproductibles | Peuvent ne pas correspondre à votre domaine ; les modèles peuvent déjà les avoir vus |
| Votre propre jeu de test | Prompts réels issus de votre cas d'usage avec réponses de référence | Le plus pertinent | Demande un effort de construction et de maintenance |
| Métriques automatiques | Des algorithmes comparent la sortie aux références | Rapides, économiques, reproductibles | Manquent le sens et le ton |
| LLM-as-a-judge | Un second modèle note les sorties selon des critères et explique le score | Passe à l'échelle comme l'automatisation, plus proche du jugement humain | Le juge a ses propres biais ; vérifiez par échantillonnage humain |

De bons plans les combinent : métriques automatiques et juge LLM sur des centaines d'exemples, plus une revue humaine sur un échantillon.

### Évaluations Amazon Bedrock

Les évaluations Amazon Bedrock peuvent évaluer des modèles et des bases de connaissances, y compris des modèles et sources RAG externes à Bedrock si vous fournissez leurs réponses :

- **Tâches d'évaluation programmatique (automatique) de modèle** : notent un modèle sur une tâche à l'aide de jeux de données intégrés ou de votre propre jeu de prompts.
- **Tâches d'évaluation humaine** : font appel à une équipe d'évaluateurs, vos propres employés ou des experts métier, pour noter les réponses selon les métriques que vous définissez.
- **Évaluations par modèle juge (judge-model)** : utilisent un second LLM pour noter chaque réponse et fournir une explication.
- **Évaluations RAG** : mesurent si une base de connaissances récupère des informations pertinentes et si les réponses générées sont correctes et utiles.

Les résultats se présentent sous forme de rapport avec des scores par métrique, permettant de comparer les modèles côte à côte. Pour la revue humaine de prédictions individuelles en production, Amazon Augmented AI (Amazon A2I) fournit des workflows de vérification humaine.

### Métriques pour le texte généré

| Métrique | Ce qu'elle mesure | Tâche typique |
|---|---|---|
| ROUGE (Recall-Oriented Understudy for Gisting Evaluation) | Chevauchement de mots ou de séquences de mots entre le texte généré et une référence, avec un accent sur le rappel (recall) | Résumé |
| BLEU (Bilingual Evaluation Understudy) | Chevauchement de séquences de mots avec des traductions de référence, avec un accent sur la précision | Traduction automatique |
| BERTScore | Similarité sémantique entre le texte généré et la référence à l'aide d'embeddings, afin que les paraphrases obtiennent tout de même un bon score | Résumés, réponses, traduction |
| LLM-as-a-judge | Un modèle note des critères tels que l'exactitude, l'exhaustivité, l'utilité et la nocivité | Réponses ouvertes, discussion |

D'autres mesures courantes incluent l'exactitude sur les tâches de classification ou de questions-réponses, la robustesse (la sortie reste-t-elle correcte lorsque le prompt change légèrement ?) et la toxicité.

ROUGE et BLEU récompensent les mots identiques. Un résumé qui dit la même chose avec d'autres mots peut recevoir un score faible. BERTScore et les juges LLM gèrent mieux le sens, mais doivent être vérifiés par rapport au jugement humain.

### Construire un bon jeu de test

La qualité d'une évaluation dépend davantage du jeu de test que de la métrique. Un jeu de test utile provient de requêtes réelles, et non de requêtes inventées, et couvre les cas simples, les cas difficiles et les cas limites : articles très longs, articles riches en chiffres, sujets sensibles et contenus dans chaque langue cible. Chaque élément nécessite une réponse de référence rédigée ou approuvée par un expert, afin que les métriques automatiques et les juges disposent d'un point de comparaison. Gardez le jeu de test séparé de tout exemple utilisé dans les prompts ou le fine-tuning, sans quoi les scores mesurent la mémorisation et non la capacité. Versionnez le jeu de test comme du code et ajoutez de nouveaux éléments lorsque la production révèle une défaillance non couverte.

### Concevoir une évaluation humaine

Les notes humaines ne sont cohérentes que si les consignes le sont. Fournissez aux évaluateurs une grille courte avec des échelles claires, par exemple "exactitude : 1 = contient une affirmation fausse, 5 = entièrement exact", ainsi que quelques exemples déjà notés. Utilisez au moins deux évaluateurs par élément sur un échantillon et vérifiez leur degré d'accord. Masquez quel modèle a produit quelle sortie, afin que les évaluateurs ne soient pas influencés par leurs attentes. Les tâches d'évaluation humaine d'Amazon Bedrock vous permettent de définir les métriques et la méthode de notation pour votre équipe de travail.

## Comment cela fonctionne en pratique

L'ingénieure ML élabore le plan d'évaluation.

```text
Évaluation de résumés et traductions d'articles (EVAL-31)

Jeu de test    400 articles récents avec résumés rédigés par les éditeurs (référence)
               150 de ces résumés avec traductions professionnelles DE et FR
Candidats      Modèle A (grand), Modèle B (moyen), Modèle C (petit)
Prompt         même modèle de prompt, temperature 0.2, max 60 mots

Automatique    tâche d'évaluation programmatique Bedrock : résumé sur le jeu personnalisé
               ROUGE-L et BERTScore par rapport aux résumés des éditeurs
               BLEU pour DE et FR par rapport aux traductions professionnelles
Juge LLM       tâche judge-model Bedrock : exactitude (aucun fait absent de l'article),
               exhaustivité, style maison ; note de 1 à 5 avec explication
Humain         tâche d'évaluation humaine Bedrock : 3 éditeurs notent 60 résumés par modèle
               (exactitude, ton, publiable oui/non)
Seuil requis   zéro erreur factuelle dans l'échantillon humain ; exactitude juge >= 4.5 ;
               publiable >= 90%
```

### Résultats

```text
Modèle  ROUGE-L  BERTScore  BLEU-DE  BLEU-FR  Exactitude juge  Éditeurs : publier
A       0.41     0.90       0.38     0.42     4.7              94%
B       0.39     0.89       0.36     0.41     4.6              92%
C       0.33     0.85       0.27     0.31     4.0              71%
```

Le modèle C échoue au seuil requis. Les modèles A et B sont proches sur chaque mesure, et B est moins cher et plus rapide, donc B est retenu. Une remarque d'un éditeur montre pourquoi les humains comptent : le modèle A a employé une fois une formulation que les éditeurs jugent sensationnaliste. Aucune métrique automatique ne l'avait détectée.

### Relancer l'évaluation

Le jeu de test, le prompt et les paramètres de tâche sont sauvegardés. Lorsque l'équipe modifie le prompt ou qu'une nouvelle version de modèle apparaît, elle relance les mêmes tâches et compare par rapport à cette référence avant de basculer.

:::predict L’équipe devrait-elle choisir le modèle A parce qu’il obtient le meilleur score ROUGE-L ?
Éléments : A obtient un score ROUGE-L de 0.41, contre 0.39 pour B ; B obtient un BERTScore de 0.89, une note de justesse de 4.6 attribuée par les évaluateurs et 92 pour cent d’approbation des réviseurs, des résultats proches des valeurs correspondantes de A, soit 0.90, 4.7 et 94 pour cent. Commencez par appliquer le seuil de réussite indiqué, qui exige notamment zéro erreur factuelle dans l’échantillon évalué par des humains. Si A et B réussissent tous deux, l’écart de qualité mesuré est faible et le coût inférieur ainsi que le temps de réponse plus court de B correspondent au compromis annoncé par l’équipe. Vérifiez qu’aucune erreur factuelle ne figure dans l’échantillon humain avant de changer de modèle. ROUGE-L mesure le chevauchement avec la formulation de référence ; son avance ne suffit donc pas à établir l’exactitude, le ton ou l’aptitude à la publication. Conservez le même jeu de test et relancez-le après toute modification du modèle ou de l’invite.
:::

```oca-lab
{
  "id": "aif34-branch-evaluation-choice",
  "type": "branch",
  "title": "Choisir une décision d’évaluation",
  "start": "metric",
  "nodes": {
    "metric": {
      "prompt": "Le modèle A devance l’autre de 0.02 en ROUGE-L, mais les deux candidats obtiennent des résultats proches pour la note des évaluateurs et l’approbation des réviseurs. Quels éléments doivent guider le choix ?",
      "choices": [
        {
          "label": "Choisir A uniquement parce que sa valeur ROUGE-L est la plus élevée.",
          "verdict": "avoid",
          "outcome": "Ce choix ignore l’examen humain et les autres critères.",
          "explain": "ROUGE-L mesure le chevauchement des séquences de mots avec les références."
        },
        {
          "label": "Vérifier le seuil d’erreurs factuelles de l’évaluation humaine et comparer l’ensemble des mesures avant de tenir compte du coût et de la rapidité.",
          "verdict": "best",
          "outcome": "La décision tient compte du seuil de qualité et des compromis opérationnels de l’équipe.",
          "explain": "Le chevauchement seul ne permet pas d’établir l’exactitude factuelle ni le respect du style de l’organisation.",
          "next": "rerun"
        }
      ]
    },
    "rerun": {
      "prompt": "L’invite est modifiée avant le lancement. Comment l’équipe doit-elle vérifier l’absence de régression ?",
      "choices": [
        {
          "label": "Créer un nouvel échantillon plus facile et comparer les scores bruts.",
          "verdict": "avoid",
          "outcome": "La comparaison ne permet pas d’isoler l’effet de la modification de l’invite.",
          "explain": "Un échantillon différent modifie la base de comparaison."
        },
        {
          "label": "Relancer le jeu de test enregistré avec les mêmes paramètres d’évaluation et comparer les résultats à la référence.",
          "verdict": "best",
          "outcome": "La nouvelle invite est comparée à partir d’éléments reproductibles.",
          "explain": "Conserver le jeu de données et les paramètres permet d’interpréter la modification."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **S'appuyer uniquement sur des benchmarks publics.** Ils montrent la capacité générale, pas la performance sur votre contenu et votre style.
- **Considérer ROUGE ou BLEU comme la vérité absolue.** Ils comptent les mots qui se chevauchent et manquent les paraphrases correctes ainsi que les erreurs factuelles.
- **Sauter la revue humaine.** Le ton, la sensibilité et les erreurs factuelles subtiles nécessitent des personnes, au moins sur un échantillon.
- **Faire confiance aveuglément à un juge LLM.** Vérifiez ses scores par rapport aux notes humaines avant de vous y fier.
- **N'évaluer qu'une seule fois.** Relancez les évaluations chaque fois que le modèle, le prompt ou les données changent.
:::

:::exam-lens Points clés de l'examen
- Choisir entre évaluation humaine, jeux de données de référence, métriques automatiques et LLM-as-a-judge pour un scénario donné.
- Décrire ce qu'offrent les évaluations Amazon Bedrock : évaluations programmatiques, humaines, par modèle juge et RAG.
- Associer ROUGE au résumé, BLEU à la traduction et BERTScore à la similarité sémantique.
- Expliquer les limites des métriques basées sur le chevauchement.
:::

## Résumé

- Combinez métriques automatiques, juge LLM et revue humaine pour obtenir une évaluation fiable.
- Les évaluations Bedrock exécutent des tâches d'évaluation programmatiques, humaines, par modèle juge et RAG et produisent des scores.
- ROUGE mesure le chevauchement pour les résumés, BLEU pour les traductions, et BERTScore mesure le sens.
- LLM-as-a-judge met la notation de niveau humain à l'échelle mais nécessite des vérifications ponctuelles humaines.
- Conservez le jeu de test et relancez les évaluations à chaque changement.
