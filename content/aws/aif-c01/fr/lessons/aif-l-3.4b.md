---
id: aif-l-3.4b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.4
lang: fr
title: 'Évaluer les applications FM et les résultats métier : RAG, agents, workflows et métriques d''alignement'
summary: Comment évaluer une application FM complète (récupération et génération RAG, agents et workflows en plusieurs étapes), et comment démontrer
  qu'elle atteint les objectifs métier grâce au taux de réalisation des tâches, à la satisfaction des utilisateurs, au coût par interaction et
  à la productivité.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
  title: Evaluate RAG sources with Amazon Bedrock evaluations
  checked: 2026-11-24
  expect:
  - retrieve only
  - retrieve and generate
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/evaluations.html
  title: AgentCore Evaluations (Amazon Bedrock AgentCore)
  checked: 2026-11-24
  expect:
  - evaluations
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
  title: AgentCore Observability (Amazon Bedrock AgentCore)
  checked: 2026-11-24
  expect:
  - observability
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - task completion rate
  - cost per interaction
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
Un opérateur télécom a lancé il y a trois mois un assistant IA dans son application. Il répond aux questions à partir d'une base de connaissances et peut également agir : changer de forfait mobile, commander une carte SIM ou planifier l'intervention d'un technicien. Le modèle a obtenu de bons résultats lors des tests avant lancement. Aujourd'hui, le conseil d'administration demande un bilan trimestriel : "Est-ce que cela fonctionne, pour les clients et pour nous ?" La responsable produit numérique découvre que l'équipe n'a jamais mesuré que la qualité des réponses du modèle sur un jeu de test fixe. Personne n'a mesuré si les clients menaient réellement leurs tâches à bien, combien coûte chaque conversation ou quelle étape échoue en cas de problème.
:::

## Ce qu'il faut savoir

### Pourquoi le score du modèle ne suffit pas

Un modèle de fondation n'est qu'un composant d'une application. Un assistant RAG peut échouer parce que la récupération a trouvé le mauvais document, même si le modèle rédige bien. Un agent peut échouer parce qu'il a appelé le mauvais outil ou que l'outil a renvoyé une erreur. Un workflow peut échouer lors d'une transition entre deux étapes. Évaluer l'application signifie mesurer chaque composant ainsi que le résultat de bout en bout.

### Évaluer les applications RAG

Évaluez la récupération et la génération séparément, puis ensemble.

- **Qualité de la récupération** : le système a-t-il extrait les passages contenant la réponse ? Les mesures incluent la pertinence du contexte (les segments récupérés portent-ils sur la question ?) et la couverture du contexte (contiennent-ils tout ce qui est nécessaire ?).
- **Qualité de la génération** : la réponse est-elle exacte, complète, fidèle au texte récupéré (sans faits ajoutés) et utile ?
- **Qualité des citations** : les citations renvoient-elles aux passages qui étayent les affirmations ?

Les évaluations Amazon Bedrock prennent en charge deux types de tâches d'évaluation RAG : **retrieve only**, qui évalue ce que renvoie la base de connaissances, et **retrieve and generate**, qui évalue la récupération plus la réponse générée. Vous fournissez des prompts avec vérité terrain (passages ou réponses attendus), et la tâche calcule des métriques en utilisant un LLM comme évaluateur. Vous pouvez évaluer une base de connaissances Bedrock ou importer des réponses d'un système RAG externe.

### Évaluer les agents

Les agents nécessitent des vérifications au niveau de la trajectoire, pas seulement sur la réponse finale :

- **Réussite de la tâche** : l'agent a-t-il atteint l'objectif ?
- **Sélection des outils** : a-t-il appelé le bon outil avec des paramètres corrects ?
- **Efficacité par étapes** : combien d'étapes et de jetons a-t-il utilisés ?
- **Sécurité** : est-il resté conforme à la politique, a-t-il demandé confirmation lorsque c'était requis et refusé les demandes hors périmètre ?
- **Gestion des erreurs** : s'est-il remis des pannes d'outils ou a-t-il transmis le dossier à un humain ?

**AgentCore Evaluations** mesure la qualité avec laquelle les agents et les outils exécutent les tâches, gèrent les cas limites et maintiennent des sorties fiables, en travaillant sur les sessions, les traces et les spans. **AgentCore Observability** trace chaque étape du workflow d'un agent afin que vous puissiez inspecter le chemin d'exécution et localiser les défaillances.

### Évaluer les workflows

Pour les workflows en plusieurs étapes (par exemple classifier, récupérer, rédiger, approuver), mesurez la sortie de chaque étape et le taux de réussite de bout en bout. Identifiez d'abord l'étape présentant le taux d'échec le plus élevé ; un meilleur modèle répare rarement une transition défaillante.

### Le FM répond-il aux objectifs métier ?

Le guide d'examen aborde ce point à travers la productivité, l'engagement des utilisateurs et l'ingénierie des tâches (task engineering) :

- **Productivité** : temps économisé par tâche, tâches traitées par employé, réduction du temps de traitement.
- **Engagement des utilisateurs** : utilisation répétée, durée des conversations, part des utilisateurs qui reviennent.
- **Ingénierie des tâches** : la conception des tâches permet-elle au FM de les accomplir de manière fiable : périmètre clair, bons outils, transitions correctes ?

### Métriques d'alignement avec les objectifs métier

| Métrique | Définition | Exemple de question à laquelle elle répond |
|---|---|---|
| Taux de réalisation des tâches (task completion rate) | Part des conversations où la tâche de l'utilisateur a été accomplie sans humain | Les clients ont-ils réussi à changer de forfait ? |
| Satisfaction utilisateur | Notes, pouces vers le haut ou le bas, enquête CSAT après la discussion | Les clients ont-ils apprécié ? |
| Coût par interaction | Coût total du modèle, de la récupération, des outils et de l'hébergement divisé par les conversations | Combien nous coûte chaque conversation ? |
| Taux de résolution / déflexion | Part des demandes résolues sans agent humain | Combien d'appels avons-nous évités ? |
| Taux d'escalade | Part transférée à un humain | Où l'assistant abandonne-t-il ? |

## Comment cela fonctionne en pratique

La responsable produit met en place une revue trimestrielle à partir des traces de production et d'un nouveau jeu de test.

```text
Revue trimestrielle de l'assistant (T3) : sources de données
  Traces AgentCore Observability : 410 000 sessions
  Widget de retour application : pouce haut/bas, commentaire facultatif
  Facturation : jetons modèle, base de connaissances, hébergement, coûts Lambda des outils
  Centre de contacts : appels marqués "après assistant app"

Évaluation par composant
  RAG (tâche Bedrock retrieve-and-generate, 500 questions réelles avec vérité terrain)
    Pertinence du contexte 0.86   Exactitude 0.88   Fidélité 0.95
  Agent (AgentCore Evaluations sur 2 000 sessions échantillonnées)
    Changement de forfait :       succès 91%, moy. 4.2 étapes
    Commande SIM :                succès 88%
    Intervention technicien :     succès 63%  <- le plus bas
```

### Métriques métier

```text
                                      Résultat T3   Objectif
Taux de réalisation des tâches        74%           70%
Satisfaction utilisateur (pouce haut) 81%           80%
Coût par interaction                  0.11          0.15
Taux d'escalade                       19%           20%
Appels évités (est.)                  96 000        80 000
Coût agent de ces appels évités à 4.50 chacun : 432 000
Coût total assistant T3 (410 000 x 0.11) : 45 100
```

### Trouver l'étape faible

Les interventions technicien échouent le plus souvent. Les traces montrent que l'agent appelle `book_visit` avant de vérifier si l'adresse du client se trouve dans une zone couverte, reçoit une erreur, puis abandonne. Il s'agit d'un problème d'ingénierie des tâches, et non d'un problème de modèle. Le correctif est une modification du workflow : toujours appeler `check_coverage` d'abord, et en cas d'échec, proposer un rappel. Après cette modification, une nouvelle exécution d'AgentCore Evaluations sur les nouvelles sessions montre une hausse de la réussite des interventions technicien.

### Rapport au conseil d'administration

Le rapport tient en trois lignes : l'assistant accomplit trois tâches sur quatre sans humain, les clients l'évaluent positivement et il coûte environ un dixième de ce qu'auraient coûté les appels évités. Il mentionne également le seul flux faible et le correctif en cours.

:::predict Quel problème le responsable produit doit-il traiter en priorité après l’examen des résultats trimestriels de l’assistant ?
Éléments : le taux de réussite des visites de techniciens est de 63 pour cent, inférieur à celui des changements de forfait, à 91 pour cent, et des commandes de carte SIM, à 88 pour cent ; les traces montrent que la réservation est tentée avant la vérification de la couverture, puis l’outil renvoie une erreur. Corrigez l’ordre du processus en vérifiant d’abord la couverture et définissez une réponse sûre lorsque l’adresse se trouve hors de la zone de service. Relancez ensuite l’évaluation par échantillonnage et comparez le taux de réussite des visites de techniciens, le taux de transfert, l’achèvement des tâches et le coût par interaction. Ne déduisez pas la réussite du seul score de qualité des réponses du modèle. Une trace peut révéler l’étape défaillante, tandis que les indicateurs opérationnels montrent si la modification a amélioré la tâche du client tout en respectant les objectifs de coût. Conservez le résultat initial comme référence et vérifiez que l’échantillon de suivi comprend des adresses couvertes et hors zone.
:::

:::warning Pièges courants
- **Mesurer uniquement la qualité du modèle.** La récupération, les outils et la conception du workflow causent de nombreux échecs.
- **Juger la RAG uniquement sur la réponse.** Si la récupération est mauvaise, une réponse fluide reste fausse. Mesurez la récupération séparément.
- **Ignorer le coût par interaction.** Un assistant qui résout des tâches mais coûte plus cher qu'un agent humain ne répond pas à l'objectif.
- **Absence de traces.** Sans traces par étape, vous ne pouvez pas voir où les agents échouent.
- **Évaluation ponctuelle.** Le comportement en production dérive avec les nouveaux contenus, outils et utilisateurs ; planifiez des revues régulières.
:::

:::exam-lens Points clés de l'examen
- Expliquer comment évaluer la RAG (récupération et génération), les agents (réussite des tâches, utilisation des outils, sécurité) et les workflows (par étape et de bout en bout).
- Reconnaître les types d'évaluation RAG dans Bedrock : retrieve only et retrieve and generate.
- Déterminer si un FM atteint ses objectifs métier via la productivité, l'engagement et l'ingénierie des tâches.
- Utiliser les métriques d'alignement : taux de réalisation des tâches, satisfaction utilisateur et coût par interaction.
:::

## Résumé

- Une application FM s'évalue composant par composant et de bout en bout.
- La RAG nécessite des métriques de récupération et de génération ; Bedrock prend en charge les deux types de tâches.
- Les agents sont jugés sur la réussite des tâches, le choix des outils, l'efficacité et le respect des politiques ; les traces montrent où ils échouent.
- L'alignement métier se démontre par le taux de réalisation des tâches, la satisfaction, le coût par interaction et le taux d'escalade.
- De nombreux échecs se corrigent par une meilleure conception des tâches, et non par un modèle plus grand.
