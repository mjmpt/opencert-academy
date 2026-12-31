---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: fr
title: "Techniques d’estimation, priorisation des tests, pyramide des tests et quadrants"
summary: "Calculer l’effort de test avec ratios, extrapolation, Wideband Delphi et estimation PERT à trois points ; prioriser les suites par risque, couverture et exigences ; appliquer la pyramide des tests et les quadrants."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Managing The Test Activities]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Google SRE Book: Testing for Reliability"
    checked: '2026-12-30'
    expect: [unit test, integration test, system test, regression]
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: [continuous delivery, changing requirements, regular intervals]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Estimer et ordonner les tests QA d’une version d’optimisation de tournées
Un transporteur prépare une version majeure de sa plateforme d’optimisation des tournées. La direction pose deux questions : combien d’heures-personnes de test faut-il et quels tests lancer en premier si la fenêtre de livraison est réduite de moitié ? Les données historiques indiquent deux heures de test pour trois heures de développement, tandis que des ingénieurs seniors ne s’accordent pas sur le temps requis pour vérifier le nouveau moteur de routage de matières dangereuses. L’estimation structurée, des règles de priorité explicites, la pyramide et les quadrants de test fournissent des chiffres honnêtes et un ordre d’exécution justifiable.
:::

## Estimer l’effort de test avec quatre techniques

L’**estimation de l’effort de test** prévoit le travail nécessaire pour atteindre les objectifs d’un projet ou d’une version (FL-5.1.4, K3). Toute estimation repose sur des hypothèses et comporte de l’incertitude : présentez toujours les hypothèses avec le chiffre. Une règle améliore immédiatement la précision : **les petites tâches s’estiment plus facilement que les grandes**. Découpez les grands chantiers (« tester la réécriture de la facturation ») en tâches concrètes avant d’estimer les heures.

CTFL v4.0 présente quatre techniques, classées comme **fondées sur des métriques** (historique ou mesures observées) et **fondées sur l’expertise** (expérience humaine) :

| Technique | Catégorie | Fonctionnement | Exemple |
|---|---|---|---|
| **Ratios** | Métriques | Déduit des ratios standards de projets internes passés, source la plus fiable, et les applique aux estimations connues du nouveau projet. | Ratio historique développement/test `3:2`. Pour 600 jours-personnes de développement, l’effort de test estimé est `600*(2/3)=400` jours-personnes. |
| **Extrapolation** | Métriques | Recueille tôt des mesures du projet *en cours* et projette mathématiquement l’effort restant. Convient aux cycles itératifs. | Les tests ont duré 38, 42 et 40 heures lors des trois derniers sprints. L’effort du prochain sprint est la moyenne : `(38+42+40)/3=40` heures. |
| **Wideband Delphi** | Expertise | Méthode itérative de consensus : estimation individuelle et isolée, partage des résultats, discussion des écarts hors des limites convenues, puis nouvelle estimation individuelle jusqu’au consensus. **Planning Poker** est sa variante Agile populaire avec cartes. | Cinq testeurs estiment une migration de sécurité (`4, 6, 8, 8, 21` heures). Après discussion du surcroît de préparation d’un test d’intrusion, le deuxième tour anonyme converge à `13` heures. |
| **Estimation à trois points (PERT)** | Expertise | Recueille trois valeurs : optimiste (`a`), la plus probable (`m`) et pessimiste (`b`). Calcule la moyenne pondérée `E=(a+4*m+b)/6` et l’écart-type `SD=(b-a)/6`. | Pour `a=6`, `m=9`, `b=18` heures : `E=(6+4*9+18)/6=10` heures et `SD=(18-6)/6=2` heures, soit `10±2` heures-personnes (`8` à `12`). |

L’**écart-type (`SD`)** est l’avantage caractéristique de l’estimation à trois points : contrairement à une valeur unique, `SD=(b-a)/6` indique l’étendue de l’incertitude. Deux tâches peuvent avoir la même estimation attendue (`E=10` heures), mais celle avec `a=8, m=10, b=12` (`SD=0.67`) est bien plus prévisible que celle avec `a=2, m=8, b=26` (`SD=4`).

:::predict Une tâche de test de migration a les estimations `a=5`, `m=8` et `b=23` heures-personnes. Quelles sont l’effort attendu `E` et l’incertitude de mesure `SD` ?
`E=(5+4*8+23)/6=60/6=10` heures-personnes et `SD=(23-5)/6=18/6=3` heures-personnes. Présentez `10±3` heures-personnes (`7` à `13`). La valeur pessimiste élevée fait monter `E` (`10`) au-dessus de la valeur la plus probable (`8`).
:::

## Atelier pratique : corriger l’estimateur PERT à trois points en Python

Complétez `pert_expected` et `pert_sd` dans `estimate_pert.py` avec la moyenne arithmétique pondérée CTFL v4.0 et les formules d’écart-type. Cliquez sur **Run & Check** pour vérifier les sorties de deux cas d’estimation.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Calculer l’effort PERT à trois points et l’écart-type",
  "prompt": "Modifiez pert_expected pour calculer (a+4*m+b)/6 et pert_sd pour calculer (b-a)/6 afin que les deux cas de test affichent les résultats entiers attendus.",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à l’ISTQB ni approuvée par celui-ci.",
  "hint": "Utilisez (a+4*m+b)/6 dans pert_expected et (b-a)/6 dans pert_sd. Conservez int(...) autour des valeurs renvoyées.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Remplacez les deux calculs TODO par les formules PERT de moyenne pondérée et d’écart-type."
    }
  ],
  "tests": [
    {
      "name": "Calcule correctement la moyenne PERT pondérée et SD",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "Le cas 1 (E=10, SD=2) et le cas 2 (E=12, SD=4) respectent les formules PERT.",
      "failMsg": "Sortie attendue : '10 2 12 4'. Vérifiez (a+4*m+b)/6 et (b-a)/6."
    },
    {
      "name": "Divise (b-a) par 6 pour l’écart-type",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "La formule de l’écart-type correspond à SD=(b-a)/6.",
      "failMsg": "Utilisez (b-a)/6 dans pert_sd."
    }
  ]
}
```

## Prioriser les cas de test quand le temps manque

Une fois les cas et procédures regroupés en suites, l’équipe doit choisir leur ordre d’exécution (FL-5.1.5, K3). Trois stratégies sont courantes :

1. **Priorisation fondée sur les risques** : exécute d’abord les cas couvrant les risques les plus élevés issus de l’analyse des risques produit. Pour l’application logistique, les restrictions de tunnels concernant les matières dangereuses passent avant la couleur décorative des repères cartographiques.
2. **Priorisation fondée sur la couverture** : ordonne les cas selon la couverture obtenue, par exemple instructions ou branches. Dans la variante **couverture supplémentaire**, le premier cas choisi apporte la couverture totale la plus élevée ; chaque cas suivant ajoute le plus grand nombre de lignes ou branches encore non couvertes.
3. **Priorisation fondée sur les exigences** : suit les priorités définies par les parties prenantes métier, en exécutant les cas liés aux exigences essentielles avant les améliorations moins importantes.

Deux contraintes pratiques peuvent **modifier** l’ordre de priorité pur :

- **Dépendances** : si un test prioritaire dépend d’un test moins prioritaire, par exemple l’approbation d’une expédition exige d’abord la création d’un compte transporteur valide, le prérequis doit être exécuté en premier.
- **Disponibilité des ressources** : si un environnement spécialisé, un appareil ou un expert n’est disponible que mardi matin, les cas dépendants doivent être exécutés pendant cette plage, quel que soit leur rang théorique.

## Pyramide des tests : équilibrer vitesse, isolement et portée

La **pyramide des tests**, popularisée initialement par Mike Cohn, répartit l’automatisation entre des couches de granularité différente (FL-5.1.6, K1) :

- **Base (tests unitaires/de composants)** : vérifications petites, isolées et rapides d’une fonction, classe ou module. Chaque test couvrant une petite partie, l’équipe en écrit **beaucoup** et les exécute en quelques secondes à chaque commit.
- **Milieu (tests de service, d’intégration de composants ou d’API)** : vitesse et portée intermédiaires ; vérifie les contrats et la logique métier entre services ou bases sans piloter tout un navigateur graphique.
- **Sommet (interface/bout en bout)** : vérifications étendues, lentes et moins isolées, qui traversent le système comme le ferait l’utilisateur. Chaque test couvre une grande part de fonctionnalité et est plus lent et fragile, donc l’équipe en garde **peu**, centrés sur les parcours essentiels.

En montant de la base au sommet, la **granularité diminue**, l’**isolement diminue** (davantage de dépendances externes peuvent faire échouer le test) et la durée **augmente**. Inverser la pyramide en un « cornet de glace » dominé par les tests d’interface lents retarde les retours et augmente la maintenance.

## Quadrants de test : associer types et objectifs Agile

Proposés par Brian Marick et popularisés par Lisa Crispin et Janet Gregory, les **quadrants de test** représentent les niveaux et types de test Agile sur deux axes (FL-5.1.7, K2) : le test est-il **orienté technologie** ou **orienté métier**, et **soutient-il l’équipe** (guide le développement) ou **critique-t-il le produit** (évalue le comportement réalisé) ?

| Quadrant | Orientation et objectif | Niveaux et types fréquents | Tendance d’automatisation |
|---|---|---|---|
| **Q1** | **Technologie**, **soutien à l’équipe** | Tests de composants (unitaires) et d’intégration de composants | À automatiser et intégrer directement à la CI |
| **Q2** | **Métier**, **soutien à l’équipe** | Tests fonctionnels, exemples, tests de stories utilisateur, prototypes UX, API, simulations (vérification des critères d’acceptation) | Automatisés ou manuels selon le contexte |
| **Q3** | **Métier**, **critique du produit** | Tests exploratoires, d’utilisabilité, d’acceptation utilisateur (UAT) | Orientés utilisateur, souvent manuels |
| **Q4** | **Technologie**, **critique du produit** | Tests de fumée et non fonctionnels, sauf utilisabilité : performance, charge, sécurité, fiabilité, portabilité | Souvent automatisés avec des outils spécialisés |

Un détail classique d’examen oppose Q3 à Q4 : les **tests d’utilisabilité relèvent de Q3**, car la critique métier nécessite un point de vue humain. Les autres tests non fonctionnels (charge, sécurité, stress, compatibilité) relèvent de **Q4**, orienté technologie.

:::warning Les quadrants indiquent un objectif, pas un ordre de contrôle strict
Une équipe ne termine pas Q1 avant de passer successivement à Q2, Q3 et Q4. Les équipes Agile exécutent continuellement Q1 et Q2 pendant la construction des stories, explorent l’utilisabilité en Q3 dès que des fonctions sont utilisables et lancent régulièrement les contrôles de fumée et non fonctionnels Q4 dans les pipelines CI et de préproduction.
:::

:::exam-lens Ce que CTFL v4.0 demande souvent sur les sections 5.1.4 à 5.1.7
Attendez-vous à un calcul **K3** de PERT (`E=(a+4*m+b)/6`, `SD=(b-a)/6`) ou de ratios/extrapolation. Pour la **priorisation (K3)**, il peut falloir ordonner de petits cas de test selon risque, couverture et dépendances, en respectant les prérequis. Dans la **pyramide**, associez les couches supérieures à moins d’isolement, une granularité plus faible, une exécution plus lente et moins de tests. Pour les **quadrants**, retenez **Q1 = technologie/soutien**, **Q2 = métier/soutien**, **Q3 = métier/critique (dont utilisabilité)**, **Q4 = technologie/critique (fumée et non fonctionnel sauf utilisabilité)**.
:::
