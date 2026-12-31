---
id: ctfl-l-4.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.3]
lang: fr
title: "Tests boîte blanche : couverture des instructions, des branches et valeur pratique"
summary: "Expliquez les tests d’instructions et de branches à l’aide de graphes de flux de contrôle, démontrez pourquoi 100 % de couverture des branches garantit 100 % de couverture des instructions, mais pas l’inverse, évaluez les avantages et angles morts des tests boîte blanche et atteignez la couverture complète des branches en Python."
origin: ai-draft
sources:
  - url: https://coverage.readthedocs.io/en/latest/branch.html
    title: "Branch coverage documentation (coverage.py)"
    checked: '2026-12-30'
    expect: [branch coverage, statement, exit]
  - url: https://coverage.readthedocs.io/en/latest/
    title: "coverage.py overview documentation"
    checked: '2026-12-30'
    expect: [code coverage, branch coverage, coverage.py]
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [white box testing, internal]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un tableau de facturation affiché en vert à 100 % juste avant une panne fiscale
Une équipe SaaS exige une couverture de lignes de 100 % dans CI avant de fusionner les demandes d’extraction. Un développeur écrit une fonction qui initialise `tax_rate = 0`, vérifie `if is_taxable:` pour récupérer le taux de l’État, sans branche `else`, puis divise par `net_amount`. Un test unitaire transmet `is_taxable = True` et `net_amount = 100` et colore toutes les lignes exécutables en vert. Lorsqu’une organisation à but non lucratif exonérée de taxe passe commande, la branche implicite `False` jamais testée laisse un défaut d’arrondi non géré atteindre la production.
:::

## Tests et couverture des instructions (FL-4.3.1)

Les techniques boîte blanche, également appelées techniques fondées sur la structure, analysent la **structure interne** du code au lieu de s’appuyer uniquement sur les spécifications externes. Dans CTFL v4.0, deux techniques constituent les bases du programme : les **tests d’instructions** et les **tests de branches**. Les secteurs critiques pour la sécurité et spécialisés utilisent des critères plus stricts comme MC/DC ou la couverture des réseaux neuronaux, hors du périmètre Foundation Level.

Dans les **tests d’instructions**, les **éléments de couverture** sont les **instructions exécutables** de l’objet de test. Les déclarations, commentaires et lignes vides ne sont pas exécutables. La mesure indique combien de ces instructions ont été exécutées au moins une fois :

```text
Statement Coverage (%) = (Exercised executable statements / Total executable statements) * 100
```

Une couverture des instructions de **100 %** signifie que chaque instruction exécutable a tourné au moins une fois. Si une ligne contient un défaut de syntaxe ou de logique qui provoque systématiquement une exception lorsqu’elle s’exécute, son exécution révèle le défaut.

### Ce que la couverture des instructions à 100 % ne détecte pas

La couverture complète est utile, mais ne garantit jamais l’absence de défauts, pour deux raisons :

1. **Défauts dépendant des données** : `ratio = total / count` s’exécute sans erreur lorsque `count = 4`, ce qui peut donner une couverture complète tout en masquant une division par zéro lorsque `count = 0`.
2. **Résultats de décision non testés** : lorsqu’un `if` n’a pas de bloc `else`, un test qui rend la condition vraie peut exécuter chaque ligne de la fonction sans **tester le résultat lorsque la condition est fausse**.

:::predict Considérez une fonction de trois lignes : `fee = 5`, `if amount < 50: fee = fee + 10`, `return fee`. Si un test appelle la fonction avec `amount = 20`, quelle couverture des instructions obtient-on ?
**100 % de couverture des instructions.** Chaque ligne exécutable est exécutée avec `amount = 20`. Pourtant, le chemin implicite `False` (lorsque `amount >= 50`) n’a jamais été exercé. La moitié de la logique de décision reste donc sans test.
:::

## Tests et couverture des branches (FL-4.3.2)

Pour modéliser les résultats de décision avec rigueur, les testeurs boîte blanche représentent le code par un **graphe de flux de contrôle (CFG)**. Ses nœuds représentent des blocs d’instructions et ses arêtes les transferts de contrôle possibles.

Une **branche** est un **transfert de contrôle entre deux nœuds** du graphe. Il en existe deux formes :

- **Branches inconditionnelles** : flux direct d’un bloc au suivant, sans décision.
- **Branches conditionnelles** : transferts déterminés par une décision, notamment :
  - résultats `True` et `False` d’un `if ... then` ou `if ... else` ;
  - différentes branches `case` et branche par défaut d’un bloc `switch`/`match` ;
  - décision d’**entrer dans une boucle ou de continuer** par rapport à la décision d’en **sortir**.

Dans les **tests de branches**, les **éléments de couverture** sont les branches du graphe :

```text
Branch Coverage (%) = (Exercised branches / Total branches) * 100
```

Une couverture de branches de **100 %** signifie que chaque transfert inconditionnel et conditionnel a été exécuté au moins une fois.

### Pourquoi 100 % de couverture des branches implique 100 % des instructions

Les questions d’examen portent souvent sur la relation d’inclusion entre les deux mesures :

> **100 % de couverture des branches garantit 100 % de couverture des instructions, mais 100 % de couverture des instructions ne garantit PAS 100 % de couverture des branches.**

Chaque instruction exécutable atteignable se trouve dans un nœud du CFG, rejoint par au moins une branche. Si vos tests parcourent **toutes les branches**, ils entrent nécessairement dans **tous les nœuds** et exécutent chaque instruction atteignable. L’inverse échoue lorsqu’une condition ne contient pas de bloc `else` : la branche vide n’a pas d’instruction supplémentaire à déclencher, de sorte que la couverture des instructions atteint 100 % tandis que celle des branches reste à 50 %.

### Exemple détaillé : comparaison des couvertures

Considérez cette fonction de remise avec deux instructions `if` indépendantes et sans `else` :

```python
def apply_discount(amount, is_member):
    discount = 0             # S1
    if amount >= 100:        # S2 (decision D1: True -> S3, False -> S4)
        discount = 10        # S3
    if is_member:            # S4 (decision D2: True -> S5, False -> S6)
        discount = discount + 5  # S5
    return discount          # S6
```

Comptons les résultats des décisions conditionnelles :
- Décision **D1** (`amount >= 100`) : branche `D1_T` vers S3 et branche `D1_F` qui saute S3 et va directement à S4.
- Décision **D2** (`is_member`) : branche `D2_T` vers S5 et branche `D2_F` qui saute S5 et va directement à S6.
- Total : **4 branches conditionnelles** (`D1_T`, `D1_F`, `D2_T`, `D2_F`).

| Entrées du test | Instructions exercées (sur 6) | Couverture des instructions | Branches exercées (sur 4) | Couverture des branches |
|---|---|---|---|---|
| `TC1: (120, True)` | S1, S2, S3, S4, S5, S6 | **100%** (6/6) | `D1_T`, `D2_T` | **50%** (2/4) |
| `TC2: (80, False)` | S1, S2, S4, S6 | 66.7% (4/6) | `D1_F`, `D2_F` | **50%** (2/4) |
| **TC1 + TC2 combinés** | S1 à S6 | **100%** (6/6) | `D1_T`, `D1_F`, `D2_T`, `D2_F` | **100%** (4/4) |

La matrice confirme les deux règles :
- **1 cas de test** (`TC1`) suffit pour une couverture des instructions de **100 %**.
- Il faut au **minimum 2 cas de test** (`TC1` et `TC2`) pour une couverture des branches de **100 %**.
- Même avec 100 % des branches, des combinaisons de chemins, comme `(120, False)` et `(80, True)`, restent non testées. Les tests de branches ne peuvent donc détecter tous les défauts liés à une combinaison précise de décisions.

### Résumé : couverture des instructions et des branches

| Dimension | Couverture des instructions | Couverture des branches |
|---|---|---|
| **Élément de couverture** | Instructions exécutables | Transferts de contrôle conditionnels et inconditionnels |
| **`else` vide implicite testé ?** | Non | Oui |
| **Inclut l’autre mesure ?** | Non, plus faible | Oui, 100 % des branches implique 100 % des instructions |
| **Garantit la détection des défauts dépendant des données (par exemple `/ 0`) ?** | Non | Non |
| **Garantit toutes les combinaisons de chemins ?** | Non | Non |
| **Outils courants** | `coverage.py`, JaCoCo, Istanbul/c8 | `coverage.py --branch`, JaCoCo, Istanbul/c8 |

## Atelier Python interactif : atteindre 100 % de couverture des branches

Le script ci-dessous suit les résultats des deux décisions (`amount >= 100` et `is_member`), vraie et fausse. La liste `cases` ne contient qu’un cas et couvre donc **2 branches sur 4 (50 %)**. Ajoutez un seul cas minimal pour exécuter les **4 branches (100 %)**.

```oca-lab
{
  "id": "ctfl-l-4-3-branch-cov",
  "type": "code",
  "lang": "python",
  "file": "branch_cov.py",
  "title": "Atteindre 100 % de couverture des branches avec un minimum d’entrées",
  "prompt": "Ajoutez un cas à la liste cases pour que amount >= 100 et is_member prennent chacun les branches True et False, avec l’affichage : 4 100",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à ISTQB ni approuvée par ISTQB.",
  "hint": "Gardez [120, True] et ajoutez [80, False] à cases pour exécuter les deux résultats True et False de chaque décision.",
  "starter": "def hit_amount(amount):\n    if amount >= 100:\n        return 1\n    return 0\n\ndef hit_member(is_member):\n    if is_member:\n        return 1\n    return 0\n\na_true = 0\na_false = 0\nm_true = 0\nm_false = 0\n# TODO: add a second [amount, is_member] pair for the False outcomes\ncases = [[120, True]]\nfor c in cases:\n    if hit_amount(c[0]) == 1:\n        a_true = 1\n    else:\n        a_false = 1\n    if hit_member(c[1]) == 1:\n        m_true = 1\n    else:\n        m_false = 1\n\ncovered = a_true + a_false + m_true + m_false\nprint(covered, int(covered * 100 / 4))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Supprimez le commentaire TODO après avoir ajouté le second cas de test à cases."
    }
  ],
  "tests": [
    {
      "name": "Couvre 4 branches sur 4 (100 %) ",
      "expectOutput": "4 100",
      "okMsg": "Les 4 branches conditionnelles ont été exercées (100 % de couverture des branches).",
      "failMsg": "Sortie attendue : 4 100. Ajoutez un cas où amount < 100 et is_member vaut False."
    },
    {
      "name": "Utilise la fonction hit_member",
      "mustMatch": "hit_member\\(c\\[1\\]\\)",
      "failMsg": "Appelez hit_member(c[1]) au lieu de coder covered = 4 en dur."
    }
  ]
}
```

## Valeur et limites plus générales des tests boîte blanche (FL-4.3.3)

Les tests boîte blanche apportent trois avantages que les tests boîte noire seuls ne peuvent pas offrir :

1. **Utiles même si les spécifications sont faibles ou obsolètes** : l’analyse de l’implémentation permet d’examiner les branches, boucles et gestionnaires d’erreurs même si les exigences ne reflètent plus le code.
2. **Mesure objective de la couverture** : les outils signalent les lignes et branches non exercées. Les tests boîte noire seuls ne montrent pas quelle proportion du code source a réellement tourné.
3. **Application statique pendant des simulations** : il n’est pas nécessaire d’attendre une version exécutable. Une revue de pseudocode, d’organigrammes ou de code non compilable peut appliquer le raisonnement boîte blanche.

L’angle mort structurel majeur est celui des **défauts d’omission**. Si une exigence demande *« appliquer une surcharge de 5 % aux commandes internationales »* et que le développeur oublie entièrement l’instruction `if`, l’outil peut afficher 100 % de couverture sur le code existant. Les techniques boîte blanche et boîte noire doivent donc coexister dans une stratégie de test.

:::warning Ne poursuivez pas une couverture complète sans assertions utiles
Un test peut exécuter chaque branche sans vérifier les valeurs de retour, exceptions ou effets secondaires. Il atteint alors 100 % de couverture des branches et détecte 0 défaut. Mesurez la couverture pour repérer les **zones non testées**, jamais pour remplacer des assertions solides et des contrôles boîte noire fondés sur le risque.
:::

:::exam-lens Points clés CTFL v4.0 pour le chapitre 4.3
- La **couverture des branches inclut celle des instructions** : 100 % des branches implique 100 % des instructions ; l’inverse est faux.
- Retenez les **défauts d’omission** : les tests boîte blanche inspectent ce qui **existe** dans le code et repèrent mal les exigences entièrement **manquantes**.
- Le raisonnement boîte blanche s’applique aussi aux **simulations** de pseudocode ou de code non prêt pendant les revues.
- Pour les questions CFG demandant le nombre minimal de tests, vérifiez si les blocs `if` sont **séquentiels** (souvent deux tests, tout vrai et tout faux) ou **imbriqués** (comptez chaque branche distincte).
:::
