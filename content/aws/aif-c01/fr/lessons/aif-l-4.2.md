---
id: aif-l-4.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-4.2
lang: fr
title: 'Modèles transparents et explicables : outils, compromis et conception centrée sur l''humain'
summary: La différence entre modèles transparents et opaques, les outils qui les documentent et les expliquent (SageMaker Model Cards, évaluations
  Bedrock, Clarify, modèles ouverts et licences), le compromis entre interprétabilité et performance, et la conception centrée sur l'humain pour
  une IA explicable.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-11-24
  expect:
  - model cards
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain4.html
  title: AIF-C01 exam guide, Domain 4 (AWS)
  checked: 2026-11-24
  expect:
  - sagemaker model cards
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-11-24
  expect:
  - evaluation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-model-explainability.html
  title: Model explainability (Amazon SageMaker Clarify)
  checked: 2026-11-24
  expect:
  - shap
  - feature attribution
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
Un organisme de crédit à la consommation refuse une demande de prêt en ligne. Le client se plaint auprès du régulateur : "un ordinateur a dit non et personne n'a su m'expliquer pourquoi". Le régulateur demande au prêteur de montrer comment le modèle de crédit prend ses décisions, sur quelles données il a été entraîné, comment il a été testé et ce qui est communiqué aux clients. L'équipe de gestion du risque modèle constate que la documentation du modèle consiste en une présentation vieille de deux ans et que la lettre envoyée au client indique uniquement "votre demande ne répondait pas à nos critères". La responsable du risque modèle doit corriger à la fois les preuves documentaires et l'expérience client.
:::

## Ce qu'il faut savoir

### Transparent et explicable contre opaque

- Un modèle **transparent** est un modèle dont le fonctionnement peut être inspecté et compris : vous voyez comment les entrées conduisent aux sorties. Un arbre de décision court ou un modèle linéaire comportant peu de variables est transparent : chaque poids ou règle peut être lu.
- Un modèle **explicable** est un modèle pour lequel vous pouvez fournir une raison utile à une sortie donnée, même si le modèle lui-même est complexe. Les outils d'explication estiment quelles entrées ont le plus pesé dans une décision.
- Un modèle **opaque** (boîte noire), tel qu'un réseau de neurones profond ou un grand modèle de fondation, comporte des millions ou des milliards de paramètres. Personne ne peut lire directement son raisonnement.

La transparence couvre également le **processus** : quelles données ont été utilisées, qui a construit le modèle, comment il a été testé, quelles sont ses limites et qui l'a approuvé.

### Pourquoi cela compte

- **Réglementation** : les décisions liées au crédit, à l'assurance, à l'embauche et à la santé exigent souvent une justification compréhensible par la personne concernée.
- **Confiance** : les clients et les collaborateurs acceptent mieux les décisions qu'ils comprennent.
- **Débogage** : les explications révèlent lorsqu'un modèle s'appuie sur une variable erronée ou injuste.
- **Responsabilité (accountability)** : les modèles documentés ont des propriétaires et des approbations formelles.

### Outils pour la transparence et l'explicabilité

| Outil | Ce qu'il fournit |
|---|---|
| Amazon SageMaker Model Cards | Un endroit unique pour documenter un modèle : usage prévu, niveau de risque, détails d'entraînement, résultats d'évaluation, propriétaires, approbations |
| Amazon SageMaker Clarify | Attributions de variables basées sur SHAP (valeurs de Shapley) pour l'ensemble du modèle et pour chaque prédiction, plus des graphiques de dépendance partielle (n'est plus ouvert aux nouveaux clients) |
| Évaluations Amazon Bedrock | Résultats d'évaluation documentés et reproductibles pour les FM et les bases de connaissances |
| Modèles open source | Poids et architecture publiés que vous pouvez inspecter et tester |
| Données et documentation ouvertes | Informations publiées sur les sources des données d'entraînement |
| Licences | Conditions claires sur la façon dont un modèle et ses sorties peuvent être utilisés |

**SHAP** repose sur la valeur de Shapley issue de la théorie des jeux coopératifs. Il attribue à chaque variable une valeur d'importance pour une prédiction précise, par exemple "le ratio dette/revenu a le plus fait baisser ce score".

### Les compromis

- **Interprétabilité contre performance** : les modèles plus simples et transparents sont plus faciles à expliquer mais peuvent être moins précis sur des données complexes. Les modèles complexes peuvent obtenir de meilleurs scores mais sont plus difficiles à expliquer. Mesurez les deux : si un modèle transparent se situe dans une marge acceptable par rapport au modèle complexe, le modèle transparent peut être le meilleur choix pour une décision réglementée.
- **Sécurité contre transparence** : publier chaque détail des garde-fous d'un modèle ou de ses données d'entraînement peut aider des attaquants à les contourner ou exposer des données privées. Une partie de la transparence est destinée aux auditeurs plutôt qu'au grand public.
- **Les explications sont des approximations** : les attributions de variables décrivent le comportement du modèle ; elles ne prouvent pas une causalité.

### Conception centrée sur l'humain pour une IA explicable

- **Transparence des décisions de l'IA** : informez les personnes lorsque l'IA intervient et indiquez ce qu'elle a décidé, en langage clair, avec les principales raisons.
- **Explications exploitables (actionnables)** : précisez ce qui modifierait le résultat ("un solde de carte de crédit plus bas améliorerait votre résultat"), et non une liste d'éléments internes du modèle.
- **Mécanismes de retour utilisateur** : permettez aux utilisateurs de contester, corriger ou faire appel d'une décision, et acheminez ce retour vers un humain puis vers l'amélioration du modèle.
- **Niveau de détail adapté à chaque public** : les clients ont besoin de raisons simples ; les auditeurs ont besoin d'une documentation complète et des résultats de tests.
- **Supervision humaine** : une personne peut examiner et annuler les décisions à fort impact.

## Comment cela fonctionne en pratique

L'équipe de risque modèle reconstitue les preuves et le courrier destiné au client.

```text
Modèle de crédit : dossier de transparence (demande régulateur REG-88)

SageMaker Model Card : credit-score-v7
  Usage prévu        Prêts personnels non garantis jusqu'à 25 000 ; pas pour les prêts immobiliers
  Niveau de risque   Élevé
  Données d'entr.    Demandes 2019-2025, 1.2 M lignes ; sources et exclusions listées
  Variables          24 (aucun attribut protégé ; revue des variables proxy jointe)
  Algorithme         Arbres à gradient boosté (Gradient-boosted trees)
  Évaluation         AUC 0.81 sur jeu de test 2025 ; résultats par sous-groupes âge et genre
  Explicabilité      Attributions SHAP calculées par décision et conservées 7 ans
  Propriétaire       Modélisation risque crédit / Comité risque modèle, 2026-03-14
  Limites            Dossiers de crédit peu fournis moins fiables ; envoyés en revue manuelle

Comparaison conservée au dossier
  Régression logistique (transparente) : AUC 0.78
  Arbres boostés + SHAP (retenu) :       AUC 0.81
  Justification : gain jugé significatif ; explicabilité assurée via SHAP par décision
```

### Le nouveau courrier client

```text
Nous n'avons pas été en mesure d'approuver votre demande de prêt du 12 novembre.
Les principales raisons étaient :
  1. Vos soldes actuels de cartes de crédit sont élevés par rapport à vos revenus.
  2. Vous avez eu deux retards de paiement au cours des 12 derniers mois.
Ce qui pourrait aider : réduire les soldes de cartes ou disposer d'un historique plus
long de paiements à échéance.
Vous pouvez demander à un membre de notre équipe de réexaminer cette décision :
répondez à ce courrier ou appelez-nous. Une personne, et non l'ordinateur, étudiera votre dossier.
```

Les raisons proviennent des principales attributions SHAP pour cette demande, traduites en langage clair. La voie de recours constitue un mécanisme de retour utilisateur : chaque appel est consigné, examiné par une personne, et les résultats alimentent la revue trimestrielle du modèle.

### Ce que reçoit le régulateur

La Model Card, les résultats d'évaluation et par sous-groupes, un échantillon de décisions avec leurs attributions, le modèle de courrier et les statistiques de recours. Chaque élément répond à l'une des questions du régulateur.

### Étude de cas sur l’examen d’une demande d’explication

Un dossier d’explication doit répondre aux questions différentes de chaque public. Un client a besoin d’une raison concise et exacte, ainsi que d’un moyen de contester une décision lourde de conséquences. Une personne chargée de l’examen des risques liés au modèle a besoin de la version, de l’usage prévu, de la population évaluée, des résultats par sous-groupe, de la méthode d’attribution des caractéristiques, des limites et du dossier d’approbation. Une personne ingénieure a besoin de détails suffisants pour reproduire une prédiction précise et examiner une caractéristique au comportement inattendu. Répéter les mêmes détails bruts du modèle dans chaque réponse ne constitue pas une transparence utile. L’équipe doit décider quels éléments de preuve sont publics, lesquels sont accessibles à une personne concernée et lesquels doivent figurer dans un dossier d’audit à accès contrôlé.

Pour une prédiction individuelle, l’attribution des caractéristiques peut montrer quelles entrées ont contribué au résultat du modèle. Elle décrit le comportement du modèle pour cette prédiction, et non une explication causale de la situation de la personne. Une attribution élevée pour une caractéristique ne prouve pas que sa modification produirait le résultat prédit. L’explication dépend aussi de la référence de départ, de la représentation des caractéristiques et de la version du modèle utilisée par l’outil. Conservez ensemble la prédiction d’origine et son attribution, indiquez la version et le contexte d’évaluation, puis demandez à une personne chargée de l’examen de comparer l’explication à la règle métier et aux données sources. Si l’explication semble s’appuyer sur un indicateur indirect invalide, consignez-le comme constat lors de l’examen du modèle au lieu de reformuler la lettre au client pour la rendre plus catégorique.

La documentation rend ces vérifications reproductibles. Une Model Card peut consigner l’usage prévu, les sources des données d’entraînement, les limites connues, les résultats des tests, le niveau de risque, le responsable et les approbations. Elle doit être mise à jour lorsque le modèle, les données ou l’usage change. Les évaluations Bedrock peuvent fournir des résultats documentés et reproductibles pour un modèle de fondation ou une base de connaissances, mais elles ne remplacent pas l’évaluation de la décision prise par l’application et de ses effets sur les utilisateurs. Pour un modèle entraîné ou hébergé ailleurs, consignez les informations disponibles sur l’architecture, la licence et les données, puis indiquez ce qui reste inconnu. Ne laissez pas entendre que les poids publiés révèlent toutes les données d’entraînement ou le raisonnement interne.

L’avantage apparent d’un modèle complexe en matière de performances doit être mis en balance avec le coût de son explication et de sa gouvernance. Comparez les modèles candidats sur les mêmes données mises de côté et selon le même objectif de décision. Demandez si l’écart est significatif pour les utilisateurs, si les performances par sous-groupe sont acceptables et si un modèle plus simple peut atteindre la qualité requise. Dans les contextes réglementés, l’examen humain et le recours font partie de la conception, ce ne sont pas des mesures ajoutées après une erreur. Consignez qui peut modifier un résultat, comment une contestation est traitée et si les retours influencent les évaluations futures. Une personne chargée de l’examen doit pouvoir retracer une décision sans exposer de renseignements privés sans rapport ni publier de détails qui affaibliraient les protections.

Un dossier d’examen utile distingue aussi les éléments de preuve concernant le modèle de ceux concernant le processus. Un score de référence stable indique les performances du modèle sur un jeu de test défini. Il ne montre pas que les entrées en direct suivent la même distribution, que l’application utilise correctement le résultat ou que l’utilisateur reçoit un avis compréhensible. Conservez la séparation des données, la définition de la mesure, la date d’évaluation et la version du modèle avec chaque résultat. Si la population réelle ou la politique de décision change, comparez-la aux hypothèses initiales et planifiez une nouvelle évaluation. Ne comparez pas le score d’un modèle candidat obtenu sur un jeu de données à celui d’un modèle antérieur obtenu sur un autre jeu en qualifiant l’écart d’amélioration du modèle.

Les explications doivent faire l’objet de leur propre contrôle qualité. Faites examiner un échantillon d’attributions par des spécialistes du domaine et à partir de scénarios vécus par les personnes concernées. Repérez les raisons instables pour des entrées presque identiques, les caractéristiques importantes manquantes ou les raisons impossibles à traduire en explication exacte et exploitable. Une personne chargée de l’examen doit pouvoir exprimer son désaccord et en consigner la raison. Si l’outil d’explication fournit une approximation, signalez cette limite lorsque c’est pertinent et ne présentez pas un classement des caractéristiques comme une affirmation causale. Ces contrôles permettent à l’équipe de donner des raisons utiles tout en distinguant une estimation, une décision de politique et un fait concernant le client.

:::predict La Model Card d’un modèle de crédit limite son usage prévu aux prêts personnels non garantis. Une équipe métier propose d’utiliser le même score pour fixer des tarifs d’assurance, car l’AUC publiée est élevée et des explications par décision sont disponibles. Que doit exiger le responsable des risques liés au modèle avant toute réutilisation ?
Ne considérez pas les performances et les explications obtenues pour les prêts comme une approbation d’un autre usage. Définissez l’usage envisagé en assurance et la population concernée, examinez les exigences juridiques et de politique, puis évaluez le modèle sur des données d’assurance représentatives, y compris les résultats par sous-groupe et les conséquences des erreurs. Documentez les nouvelles limites, le parcours d’explication et de recours, ainsi que la supervision humaine requise dans la Model Card et le dossier d’approbation. N’utilisez pas le score pour fixer les tarifs d’assurance avant que ce nouvel usage ait passé son propre examen.
:::

```oca-lab
{
  "id": "aif-c01-model-explanation-review",
  "type": "branch",
  "title": "Donner une raison utile et conserver les éléments de preuve de l’examen",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un client conteste le refus d’un prêt. Le dossier actuel contient une attribution SHAP pour la décision, mais le projet de lettre énumère les noms bruts des caractéristiques et ne propose aucun moyen de recours. Que doit préparer l’équipe ?",
      "choices": [
        {
          "label": "Envoyer la liste des caractéristiques telle quelle, car l’attribution correspond exactement au raisonnement causal du modèle.",
          "verdict": "avoid",
          "outcome": "Le client reçoit du jargon et une affirmation causale que la méthode d’explication ne permet pas d’établir.",
          "explain": "L’attribution des caractéristiques décrit le comportement du modèle et constitue une approximation. Elle ne prouve pas que la modification d’une caractéristique entraînerait un résultat différent. Reformulez en langage clair les raisons étayées et conservez un moyen de demander un examen."
        },
        {
          "label": "Reformuler les raisons étayées en langage clair, préciser les principales limites et proposer un recours auprès d’une personne.",
          "verdict": "best",
          "outcome": "Le client reçoit une explication exploitable et un moyen de contester la décision.",
          "explain": "Les explications centrées sur les personnes doivent être compréhensibles et exploitables. Conservez l’attribution de la décision et la version du modèle dans le dossier à accès contrôlé destiné aux personnes chargées de l’examen, au lieu de les présenter au client comme du jargon sans explication.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Un organisme de réglementation demande comment la décision a été testée et qui a approuvé la version du modèle. Quels éléments de preuve l’équipe des risques doit-elle fournir ?",
      "choices": [
        {
          "label": "Publier tous les paramètres du modèle et l’intégralité du corpus d’entraînement interne à destination de tous les clients.",
          "verdict": "avoid",
          "outcome": "Cette divulgation peut exposer des données privées ou des détails sensibles de mise en œuvre sans répondre aux questions précises de l’organisme de réglementation.",
          "explain": "La transparence doit être adaptée au public. Les auditeurs peuvent avoir besoin d’éléments de preuve détaillés à accès contrôlé. Les clients ont besoin de raisons claires et d’un moyen de contestation, pas d’un accès sans restriction aux données internes."
        },
        {
          "label": "Fournir la Model Card actuelle, les résultats de l’évaluation et des sous-groupes, le responsable et le dossier d’approbation, ainsi qu’une décision échantillonnée avec son attribution.",
          "verdict": "best",
          "outcome": "La personne chargée de l’examen peut relier l’usage prévu et les limites aux éléments de preuve de test associés à une version et aux responsabilités.",
          "explain": "Une Model Card documente l’usage prévu, les risques, les données, les évaluations, les responsables et les approbations. Associez-la aux éléments de preuve propres à chaque décision tout en contrôlant l’accès aux détails sensibles."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Supposer qu'explicable signifie transparent.** Un modèle complexe peut être expliqué décision par décision sans être transparent dans son ensemble.
- **Choisir le modèle le plus précis sans évaluer l'explicabilité.** Dans les décisions réglementées, un léger gain de précision peut ne pas justifier un modèle opaque.
- **Explications remplies de jargon.** Les clients ont besoin de raisons simples et actionnables.
- **Absence de canal de retour.** Les utilisateurs doivent pouvoir contester et faire appel des décisions.
- **Documentation jamais mise à jour.** Tenez les Model Cards à jour à chaque version.
:::

:::exam-lens Points clés de l'examen
- Distinguer les modèles transparents, explicables et opaques.
- Identifier les outils : SageMaker Model Cards, évaluations Bedrock, Clarify, modèles open source, documentation des données et licences.
- Expliquer les compromis entre interprétabilité et performance, ainsi qu'entre sécurité et transparence.
- Décrire les principes de conception centrée sur l'humain : transparence des décisions et mécanismes de retour utilisateur.
:::

## Résumé

- Les modèles transparents peuvent être lus directement ; les modèles explicables peuvent fournir des raisons pour chaque sortie.
- Les Model Cards documentent en un seul endroit l'usage, les données, l'évaluation, les propriétaires et les limites.
- Les attributions de variables SHAP expliquent quelles entrées ont déterminé une prédiction.
- Mettez en balance l'interprétabilité face à la performance, et la transparence face à la sécurité.
- Informez les personnes lorsque l'IA décide, donnez des raisons simples et offrez une voie de recours.
