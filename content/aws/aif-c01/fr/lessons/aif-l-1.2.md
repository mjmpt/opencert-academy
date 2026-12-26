---
id: aif-l-1.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: fr
title: Cas d'usage pratiques de l'IA, quand ne pas utiliser l'IA et choix de la technique ML
summary: Où l'IA apporte de la valeur, quand une règle ou un rapport surpasse un modèle, et comment associer une question métier à la régression,
  à la classification ou au clustering.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - regression, classification, clustering
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
  title: Metrics and validation (Amazon SageMaker Autopilot)
  checked: 2026-11-24
  expect:
  - regression
  - binary classification
  - multiclass classification
- url: https://docs.aws.amazon.com/personalize/latest/dg/what-is-personalize.html
  title: What is Amazon Personalize?
  checked: 2026-11-24
  expect:
  - personalize
  - recommendations
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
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
Une entreprise de logistique dispose d'un backlog de douze « idées d'IA » après un atelier stratégique. Le DSI demande à l'équipe d'architecture de les trier avant le prochain comité de pilotage. Certains éléments sont de bons candidats : prédire le nombre de colis que chaque dépôt recevra la semaine prochaine, signaler les colis endommagés à partir des caméras du convoyeur, regrouper les clients selon leur comportement d'expédition. D'autres sont douteux : « utiliser l'IA pour calculer la TVA sur les factures », « utiliser l'IA pour décider quel chauffeur est légalement autorisé à conduire ce soir », et « utiliser l'IA pour notre rapport mensuel de chiffre d'affaires ». L'équipe a besoin d'une méthode claire pour dire oui, non ou « utilisez quelque chose de plus simple », et pour chaque oui, indiquer quelle technique de ML s'applique.
:::

## Ce qu'il faut savoir

### Où l'IA et le ML apportent de la valeur

Le guide d'examen cite trois grandes catégories de valeur :

- **Assister les décisions humaines.** Le modèle classe, attribue un score ou suggère, et une personne décide. Un gestionnaire de sinistres voit un score de risque de fraude ; un médecin voit une zone mise en évidence sur un examen.
- **Passage à l'échelle (Scalability).** Un modèle peut examiner chaque transaction, chaque image ou chaque ticket de support, à toute heure, ce qu'aucune équipe ne peut faire manuellement.
- **Automatisation.** Des tâches répétitives de jugement, comme le routage des e-mails vers la bonne file ou l'extraction de champs depuis des formulaires, peuvent s'exécuter sans intervention humaine pour les cas courants.

L'IA convient particulièrement lorsque le problème présente un **motif caché dans les données**, que les règles sont trop nombreuses ou trop floues pour être écrites à la main, qu'il existe suffisamment de **bonnes données**, et qu'une réponse probabiliste juste la plupart du temps est acceptable.

### Quand l'IA n'est pas le bon outil

- **Un résultat spécifique et exact est exigé.** La TVA est définie par la loi sous forme de formule. Un moteur de règles ou un simple calcul donne la réponse exacte à chaque fois. Un modèle donne une prédiction généralement proche, ce qui n'est pas suffisant.
- **Les règles sont connues et stables.** La réglementation sur les temps de conduite est constituée de règles écrites. Codez-les ; n'entraînez pas un modèle pour les deviner.
- **Le coût dépasse le bénéfice.** Un modèle nécessite la collecte de données, l'étiquetage, l'entraînement, l'hébergement, la surveillance et le réentraînement. Si le gain métier est faible, une **analyse coûts-bénéfices** dira non.
- **Il n'y a pas assez de données, ou les données sont de mauvaise qualité.** Un modèle entraîné sur vingt exemples ou sur un historique biaisé ne sera d'aucune aide.
- **Une explicabilité totale est obligatoire et le modèle ne peut pas la fournir.** Certaines décisions réglementées nécessitent une raison claire qu'une personne puisse vérifier.
- **Un rapport répond à la question.** Le chiffre d'affaires mensuel est une somme sur des données connues. Un tableau de bord ou une requête SQL suffit, sans aucune prédiction.

### Les trois techniques fondamentales

| Technique | Sortie | Type d'apprentissage | Exemple de question |
|---|---|---|---|
| Régression | Un nombre sur une échelle continue | Supervisé | Combien de colis le dépôt 7 recevra-t-il lundi prochain ? |
| Classification | Une catégorie (binaire ou multiclasse) | Supervisé | Ce colis est-il endommagé ou intact ? Vers laquelle des cinq files cet e-mail doit-il aller ? |
| Clustering | Groupes d'éléments similaires, sans étiquettes fournies | Non supervisé | Quels groupes naturels existent parmi nos clients professionnels ? |

- La **régression** prédit une quantité : un prix, une demande, un délai de livraison. La **prévision (Forecasting)** est une régression sur des données de séries temporelles.
- La **classification** prédit une étiquette. La classification **binaire** comporte deux classes (fraude ou non). La classification **multiclasse** en comporte plus de deux (quelle catégorie de produit).
- Le **clustering** regroupe des enregistrements par similarité sans connaître les groupes à l'avance. Le marketing nomme ensuite ces clusters et les exploite.

### Applications concrètes à reconnaître

- **Vision par ordinateur** : détection de défauts sur une ligne de production, lecture de plaques d'immatriculation, comptage de personnes dans un magasin.
- **NLP** : sentiment d'avis clients, extraction de noms et de dates dans des contrats, classification de tickets de support.
- **Reconnaissance vocale** : transformation d'enregistrements d'appels en texte pour la recherche et la conformité.
- **Systèmes de recommandation** : « les clients qui ont acheté ceci ont aussi acheté cela », prochaine vidéo à regarder. Amazon Personalize est le service AWS géré dédié.
- **Détection de fraude** : évaluation des paiements, des demandes d'indemnisation ou des créations de comptes.
- **Prévision (Forecasting)** : demande, effectifs, charge énergétique.
- **Bases de connaissances** : réponse à des questions à partir de documents d'entreprise avec un modèle GenAI ancré dans ces documents.
- **IA agentique** : un assistant qui accomplit une tâche en plusieurs étapes, comme reprogrammer une livraison, en appelant des systèmes pour le compte de l'utilisateur.

## Comment cela fonctionne en pratique

L'équipe d'architecture établit un tableau de tri pour le comité de pilotage.

```text
Tri du backlog IA (comité de pilotage, semaine 47)

ID  Idée                                      Verdict       Technique / alternative
01  Colis par dépôt la semaine prochaine      OUI           Régression (prévision sur série temporelle)
02  Colis endommagé depuis caméra             OUI           Classification (vision par ordinateur)
03  Regrouper les clients par comportement    OUI           Clustering (non supervisé)
04  Calculer la TVA sur les factures          NON           Moteur de règles : formule légale exacte
05  Chauffeur légalement autorisé ce soir     NON           Moteur de règles sur les heures légales
06  Rapport mensuel de chiffre d'affaires     NON           Requête SQL + tableau de bord
07  Router les e-mails de support             OUI           Classification multiclasse (NLP)
08  Prédire le délai de livraison par colis   OUI           Régression
09  Suggérer des services au paiement         OUI           Système de recommandation
10  Assistant de chat pour le suivi           OUI           GenAI ancrée dans l'API de suivi
11  Repérer un usage inhabituel de carte carburant OUI      Détection d'anomalies / classification
12  Remplacer entièrement les répartiteurs    PAS MAINTENANT Commencer par l'aide à la décision, mesurer
```

### Comment l'équipe a décidé

Pour chaque idée, elle a posé quatre questions dans l'ordre. La réponse est-elle définie par une règle ou une formule exacte ? Si oui, pas de ML. Existe-t-il suffisamment de données historiques avec les étiquettes nécessaires ? Si non, commencez par collecter les données. Une réponse probabiliste est-elle acceptable, avec une personne ou une solution de repli en cas d'erreur ? Si non, reconsidérez le projet. Le gain attendu couvre-t-il le coût complet de construction et d'exploitation du modèle ? Ce n'est qu'ensuite qu'elle a choisi la technique selon la forme de la sortie : un nombre signifie régression, une catégorie signifie classification, des groupes inconnus signifient clustering.

### Une vérification rapide coûts-bénéfices pour l'idée 02

```text
Colis endommagés manqués aujourd'hui :     environ 1 200 par mois
Coût moyen d'une réclamation par colis manqué : 40 (unités monétaires)
Perte mensuelle :                           48 000
Coût estimé du modèle (caméras amorties, hébergement, surveillance) : 9 000 par mois
Taux de détection attendu en pilote :       70 % -> économie d'environ 33 600
Bénéfice mensuel net :                      environ 24 600 -> passer au pilote
```

Ces chiffres sont des estimations, mais les mettre par écrit transforme « l'IA semble prometteuse » en une décision que le comité de pilotage peut vérifier après le pilote.

### Exemple guidé : trier le carnet de demandes selon l’incertitude et les conséquences

Pour chaque élément du carnet, consignez le résultat demandé, la source de référence et le coût d’une réponse erronée. Une estimation du volume de colis peut tolérer une fourchette de prévision si les responsables des dépôts peuvent ajuster les effectifs. Un classificateur d’images peut acheminer les dommages probables vers une inspection si les cas incertains restent vérifiables. Le regroupement de clients peut être utile à l’exploration, mais l’équipe a besoin d’un responsable métier pour interpréter les groupes avant d’agir. En revanche, le calcul des taxes et l’admissibilité des conducteurs reposent sur des règles faisant autorité qui doivent être appliquées uniformément, tandis que le chiffre d’affaires mensuel se calcule à partir des transactions enregistrées. Ces tâches ne tirent aucun avantage d’un motif probabiliste lorsqu’une requête exacte ou une règle suffit à fournir la réponse. Vérifiez ensuite s’il existe des données historiques représentatives et suffisamment propres, et si l’entreprise peut mesurer un bénéfice justifiant les coûts de collecte, d’annotation, d’hébergement et de surveillance. Pour les idées retenues, choisissez une technique adaptée à la cible : une quantité continue, une catégorie connue ou des groupes de similarité sans étiquettes. Consignez la solution de repli lorsque le niveau de confiance est faible et indiquez qui vérifie les exceptions. Cette fiche aide l’équipe d’architecture à écarter les usages inadaptés en donnant ses raisons, au lieu de traiter chaque suggestion d’atelier comme un projet de modèle.

### Note de révision : rendre la décision mesurable

Avant d’approuver une proposition, convenez d’une référence de comparaison et d’un critère d’arrêt. Pour les prévisions de colis, comparez l’erreur à la méthode de planification actuelle du dépôt et mesurez si le personnel peut utiliser le résultat à temps. Pour la détection des dommages, évaluez la précision et le rappel sur des images représentatives de l’éclairage, des angles de caméra et de l’état des colis réellement observés sur les convoyeurs ; envoyez les cas incertains en inspection. Pour les segments de clientèle, vérifiez que les groupes sont assez stables pour être interprétés et qu’un responsable marketing peut expliquer un usage approprié. Estimez également l’effort d’annotation et de vérification continue, ainsi que les frais d’inférence. Si l’échantillon historique ne couvre pas les pointes saisonnières ou contient des décisions biaisées, l’équipe devrait recueillir de meilleures données probantes avant l’entraînement. Ainsi, la discussion d’architecture reste ancrée dans un résultat métier vérifiable plutôt que dans la simple présence d’un modèle dans la conception.

:::predict Le carnet comprend la prévision du volume de colis, la détection des dommages par caméra, le regroupement de clients, le calcul exact de la TVA, l’admissibilité juridique des conducteurs et un rapport mensuel sur le chiffre d’affaires. Lesquels devraient être retenus comme candidats à l’apprentissage automatique ?
Retenez les prévisions, la classification d’images et le regroupement de clients comme pistes possibles si la qualité des données et le bénéfice mesurable sont suffisants. Utilisez des règles exactes ou un calcul pour la TVA et l’admissibilité des conducteurs, et une requête ou un tableau de bord pour le chiffre d’affaires. Faites respectivement correspondre les techniques candidates à la régression, à la classification et au regroupement non supervisé.
:::
```oca-lab
{
  "id": "aif-c01-backlog-triage",
  "type": "branch",
  "title": "Trier un carnet de demandes d’IA selon la cible et les données probantes",
  "start": "exact",
  "nodes": {
    "exact": {
      "prompt": "Le carnet logistique comprend le calcul de la TVA et l’admissibilité des conducteurs. Que devrait faire en premier l’équipe d’architecture ?",
      "choices": [
        {
          "label": "Appliquer des règles exactes pour la TVA et l’admissibilité des conducteurs, et réserver l’évaluation de l’apprentissage automatique aux tâches qui présentent un motif dans les données et un bénéfice mesurable.",
          "verdict": "best",
          "outcome": "Le carnet évite les réponses probabilistes lorsque la décision doit reposer sur des règles faisant autorité.",
          "explain": "Un modèle ne convient pas lorsqu’une règle stable ou un calcul exact fournit le résultat requis. Séparez ces éléments avant de choisir les pistes d’apprentissage automatique.",
          "next": "candidate"
        },
        {
          "label": "Entraîner un classificateur sur les anciennes factures et décisions concernant les conducteurs pour remplacer les règles actuelles.",
          "verdict": "avoid",
          "outcome": "Cette proposition risque de reproduire les incohérences historiques au lieu d’appliquer exactement les règles en vigueur.",
          "explain": "Des étiquettes historiques ne transforment pas une exigence fondée sur des règles en problème de prédiction. Gardez les décisions exactes déterministes et vérifiez si les autres cas d’usage révèlent un véritable motif."
        }
      ]
    },
    "candidate": {
      "prompt": "L’équipe envisage de prévoir le nombre de colis de la semaine prochaine pour chaque dépôt. Quelle technique et quel critère d’acceptation conviennent ?",
      "choices": [
        {
          "label": "Utiliser le regroupement et traiter l’étiquette de chaque groupe comme le nombre exact de colis prévu.",
          "verdict": "avoid",
          "outcome": "Les groupes de similarité ne fournissent pas directement de prévision numérique pour chaque dépôt.",
          "explain": "Le regroupement repère des groupes sans étiquettes ; il ne prédit pas le nombre continu de colis. Faites correspondre la méthode à la cible et évaluez le résultat."
        },
        {
          "label": "Évaluer une régression supervisée sur des nombres historiques représentatifs et mesurer l’erreur de prévision par rapport à une référence de planification.",
          "verdict": "best",
          "outcome": "L’équipe peut déterminer si une prévision numérique améliore suffisamment la planification des dépôts pour justifier son exploitation.",
          "explain": "Le nombre de colis est une quantité continue : la régression est donc une technique adaptée à envisager. Comparez-la à une référence et évaluez sa valeur métier avant le déploiement."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Utiliser le ML là où une formule existe.** Les taxes, les intérêts et les seuils légaux exigent des réponses exactes. Utilisez des règles.
- **Confondre régression et classification.** Si la sortie est un nombre sur une échelle, il s'agit d'une régression, même si vous l'arrondissez ensuite.
- **Traiter le clustering comme une classification.** Le clustering ne dispose d'aucune étiquette à l'avance. Si vous connaissez déjà les catégories et disposez d'exemples étiquetés, il s'agit d'une classification.
- **Sauter l'étape coûts-bénéfices.** Un modèle qui fait économiser moins qu'il ne coûte à exploiter est un échec, quelle que soit sa précision.
- **Promettre une automatisation complète dès le premier jour.** Commencez par assister les décisions humaines, mesurez le taux d'erreur, puis automatisez les cas courants.
:::

:::exam-lens Points clés de l'examen
- Reconnaître quand l'IA et le ML apportent de la valeur : aide à la décision, passage à l'échelle et automatisation.
- Reconnaître quand ce n'est pas le cas : résultats exacts requis, règles connues, données médiocres, coût supérieur au bénéfice.
- Choisir la régression, la classification ou le clustering selon la forme de la réponse et la présence d'étiquettes.
- Associer les applications nommées (vision, NLP, parole, recommandations, fraude, prévision, bases de connaissances, agents) à des exemples de problèmes.
:::

## Résumé

- L'IA aide les personnes à décider, étend l'examen à toutes les données et automatise les jugements routiniers.
- Si la réponse doit être exacte ou si les règles sont connues, utilisez des règles ou un rapport, pas un modèle.
- La régression prédit des nombres, la classification prédit des catégories, le clustering trouve des groupes non étiquetés.
- La prévision est une régression dans le temps ; les recommandations, le scoring de fraude et la vision sont des schémas courants.
- Comparez toujours le coût complet d'un modèle au bénéfice métier avant de construire.
