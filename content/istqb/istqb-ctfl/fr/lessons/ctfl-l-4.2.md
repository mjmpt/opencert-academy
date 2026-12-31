---
id: ctfl-l-4.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: fr
title: "Partitionnement en classes d’équivalence et analyse des valeurs limites (2 valeurs et 3 valeurs)"
summary: "Partitionnez les entrées et sorties en classes d’équivalence disjointes, calculez la couverture EP et Each Choice, puis dérivez des tests BVA à 2 et 3 valeurs avec des calculs de couverture détaillés."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest unit testing framework (Python Docs)"
    checked: '2026-12-30'
    expect:
      - test case
      - test suite
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un défaut de décalage d’une unité sur le montant minimal d’un coupon
Un service de paiement d’un détaillant accorde une remise de fidélité de 10 % pour les montants entiers de commande compris entre `$10` et `$50`, bornes incluses. Les montants inférieurs à `$10` ne donnent droit à aucune remise, et ceux supérieurs à `$50` relèvent d’un autre niveau. Un développeur écrit par erreur `if total < 50:` au lieu de `if total <= 50:`. Un test rapide avec `$25` réussit, mais chaque client dont la commande atteint exactement `$50` reçoit le mauvais niveau. Le partitionnement en classes d’équivalence organise les plages et l’analyse des valeurs limites cible les bords où se cachent les erreurs de décalage d’une unité.
:::

## Principes du partitionnement en classes d’équivalence (FL-4.2.1)

Le **partitionnement en classes d’équivalence (EP)** divise les données en sous-ensembles appelés **classes d’équivalence**, selon l’hypothèse que l’objet de test traite tous les membres d’une classe de la même façon. Si le test d’une valeur représentative révèle un défaut, toute autre valeur de la même classe devrait révéler ce défaut. Tester une valeur par classe offre donc une couverture étendue avec peu de répétitions.

Les classes peuvent décrire presque tout élément de données : entrées utilisateur, sorties, paramètres de configuration, états internes, intervalles temporels ou champs d’API. Elles peuvent être :

- **Continues ou discrètes** (plages de températures ou quantités entières)
- **Ordonnées ou non ordonnées** (âges numériques ou codes de moyen de paiement tels que `CARD`, `BANK`, `CASH`)
- **Finies ou infinies** (codes HTTP valides ou tous les entiers supérieurs à `100`)

Deux règles mathématiques définissent un partitionnement valide : les classes doivent être **non vides** et **ne jamais se chevaucher**. Chaque valeur du domaine appartient à une seule classe.

### Classes valides et invalides

- Les **classes valides** contiennent les valeurs que la spécification prévoit d’accepter et de traiter normalement.
- Les **classes invalides** contiennent les valeurs à rejeter, ignorer ou traiter par un chemin d’erreur, ainsi que celles dont le traitement n’est pas défini par la spécification. Convenez explicitement de ce qui est valide pour chaque fonctionnalité. Une organisation peut considérer zéro invalide pour une quantité, alors qu’une autre l’utilise pour vider un panier.

### Exemple détaillé : quantité entière commandée (1 à 100)

Une API d’entrepôt accepte un entier `quantity` compris entre `1` et `100`, bornes incluses. Les commandes de `1` à `10` bénéficient d’une livraison standard, celles de `11` à `100` d’une livraison en gros, et les valeurs hors de `1..100` sont rejetées.

| ID de classe | Plage / valeurs | Validité | Comportement attendu | Valeur représentative |
|---|---|---|---|---|
| **P1** | `< 1` (par exemple `0`, `-5`) | Invalide | Renvoyer `400 Bad Request` | `0` |
| **P2** | `1` à `10` | Valide | Accepter avec livraison standard | `5` |
| **P3** | `11` à `100` | Valide | Accepter avec livraison en gros | `42` |
| **P4** | `> 100` (par exemple `101`, `500`) | Invalide | Renvoyer `400 Bad Request` | `150` |

Gardez les **classes invalides séparées** au lieu de regrouper `< 1` et `> 100` dans une seule classe invalide générique. Tester seulement `0` ne vérifierait jamais l’existence du contrôle de rejet de la limite supérieure.

### Mesurer la couverture EP et Each Choice

Avec EP, chaque classe identifiée, valide ou invalide, est un **élément de couverture** :

```text
EP Coverage (%) = (Number of exercised partitions / Total number of identified partitions) * 100
```

Si une suite de tests exerce `5` et `42` dans le tableau ci-dessus, elle couvre P2 et P3, mais pas P1 ni P4. Sa couverture EP est `2 / 4 * 100 = 50%`. Une **couverture EP de 100 %** exige d’exercer chaque classe valide et invalide au moins une fois.

Lorsqu’une fonctionnalité a **plusieurs paramètres indépendants**, par exemple `quantity` avec 4 classes et `region` avec 3, le critère combiné le plus simple est la **couverture Each Choice**. Chaque classe de chaque paramètre doit apparaître dans au moins un cas de test. Dans cet exemple, **4 cas de test** suffisent pour atteindre 100 % en répétant une valeur de région dans le quatrième cas, au lieu de couvrir les `4 * 3 = 12` paires. Each Choice ne vérifie **pas** les combinaisons de paramètres. Utilisez des tables de décision ou des approches par paires lorsque les interactions présentent un risque.

:::predict Un formulaire de réservation accepte de 1 à 6 passagers inclus, sous forme d’entiers, et une classe `Economy`, `Business` ou `First`. Combien de cas de test **au minimum** permettent une couverture Each Choice de 100 % en couvrant les nombres de passagers valides et invalides ?
Le nombre de passagers a **3 classes** : invalide basse (`< 1`), valide (`1..6`) et invalide haute (`> 6`). La classe de siège a **3 classes valides** (et une classe invalide de plus si des codes incorrects sont possibles). Sans classe de siège invalide, **3 cas de test** couvrent en parallèle les trois classes de passagers et les trois classes de siège, par exemple `(0, Economy)`, `(3, Business)` et `(8, First)`. En pratique, évitez de combiner deux valeurs invalides dans un seul cas si le premier contrôle masque le second.
:::

## Analyse des valeurs limites (FL-4.2.2)

L’**analyse des valeurs limites (BVA)** concentre les données de test sur les bords des classes d’équivalence. Les développeurs placent souvent mal les opérateurs relationnels (`<` au lieu de `<=`, `>` au lieu de `>=`), commettent des erreurs d’indexation d’une unité ou oublient des contrôles de limite.

BVA s’applique **uniquement aux classes ordonnées**, où les valeurs ont une séquence significative et toutes les valeurs intermédiaires appartiennent aussi à la classe. Vous pouvez l’appliquer aux montants, âges, longueurs de chaînes et dates, mais **pas** à des ensembles non ordonnés comme les codes de pays ou les couleurs.

### BVA à 2 valeurs et BVA à 3 valeurs

CTFL v4.0 définit deux variantes de BVA, qui diffèrent par les éléments de couverture associés à chaque limite :

| Aspect | BVA à 2 valeurs | BVA à 3 valeurs |
|---|---|---|
| **Éléments par limite** | **2 éléments** : la limite et son **voisin le plus proche** dans la classe adjacente | **3 éléments** : la limite et ses **deux** voisins immédiats, un à l’intérieur et un à l’extérieur |
| **Éléments hors limite inclus ?** | Non, chaque élément se trouve sur le bord d’une classe | Oui, un voisin intérieur est inclus près de chaque limite |
| **Rigueur** | Standard, moins de tests | Plus élevée, détecte des mutations relationnelles ignorées par la BVA à 2 valeurs |
| **Formule de couverture** | `(Éléments à 2 valeurs exercés / Total des éléments à 2 valeurs) * 100` | `(Éléments à 3 valeurs exercés / Total des éléments à 3 valeurs) * 100` |

### Calcul détaillé : plage entière `[10, 50]`

Considérons un seuil entier de code promotionnel : les valeurs `< 10` sont invalides ou non admissibles, celles de `10` à `50` inclus sont admissibles et celles `> 50` sont hors de la promotion. Les limites basse et haute de la classe valide sont `10` et `50`.

| Point limite | Éléments BVA à 2 valeurs | Éléments BVA à 3 valeurs |
|---|---|---|
| Bord inférieur (`10`, invalide adjacent `9`) | `9`, `10` | `9`, `10`, `11` |
| Bord supérieur (`50`, invalide adjacent `51`) | `50`, `51` | `49`, `50`, `51` |
| **Total des éléments distincts** | **4 éléments** : `{9, 10, 50, 51}` | **6 éléments** : `{9, 10, 11, 49, 50, 51}` |

Calculons des scores de couverture :

- Une suite exécute `{10, 25, 50}`.
  - En **BVA à 2 valeurs**, les éléments exercés sont `{10, 50}` (`25` n’est pas une valeur limite). Couverture = `2 / 4 * 100 = 50%`.
  - En **BVA à 3 valeurs**, les éléments exercés sont `{10, 50}` (`25` n’est ni une limite ni un voisin). Couverture = `2 / 6 * 100 = 33.3%`.
- Une suite exécute `{9, 10, 50, 51}`.
  - En **BVA à 2 valeurs** : `4 / 4 * 100 = 100%`.
  - En **BVA à 3 valeurs** : `4 / 6 * 100 = 66.7%` (il manque `11` et `49`).

### Pourquoi la BVA à 3 valeurs détecte des défauts ignorés par celle à 2 valeurs

La spécification indique : *« Accorder le coupon lorsque `amount <= 10`. »*

Un développeur écrit par erreur `if amount == 10:` au lieu de `if amount <= 10:`.

- La **BVA à 2 valeurs** choisit `10` (limite de `<= 10`) et `11` (voisin le plus proche dans `> 10`).
  - Entrée `10` : résultat attendu accordé, résultat obtenu accordé (RÉUSSITE).
  - Entrée `11` : résultat attendu refusé, résultat obtenu refusé (RÉUSSITE).
  - Le défaut **n’est pas détecté**.
- La **BVA à 3 valeurs** choisit `9`, `10` et `11`.
  - Entrée `9` : résultat attendu accordé, résultat obtenu **refusé** (ÉCHEC : défaut détecté).

Retenez ce cas : lorsqu’un opérateur erroné transforme un test de plage en test d’égalité, ou décale la plage de deux unités, la BVA à 2 valeurs peut réussir sans voir le défaut, tandis que le voisin intérieur de la BVA à 3 valeurs le détecte.

:::warning Tenez compte de la précision pour calculer les voisins
Le « voisin le plus proche » dépend de l’**incrément du type de données**. Pour des dollars entiers, le voisin sous `10` est `9`. Pour une somme arrondie à deux décimales, le voisin sous `10.00` est `9.99`, et non `9.00`. Vérifiez toujours le type et la précision définis dans la spécification avant de choisir les valeurs limites.
:::

## Atelier Python interactif : générer les ensembles BVA à 2 et 3 valeurs

Corrigez `bva_2(low, high)` et `bva_3(low, high)` ci-dessous pour qu’elles renvoient les listes exactes d’éléments de couverture BVA à 2 et 3 valeurs pour la classe entière fermée `[10, 50]`. Cliquez sur **Run & Check** pour tester votre code dans le navigateur.

```oca-lab
{
  "id": "ctfl-l-4-2-bva-lab",
  "type": "code",
  "lang": "python",
  "file": "bva_check.py",
  "title": "Générer les éléments de couverture BVA à 2 et 3 valeurs",
  "prompt": "Corrigez bva_2 et bva_3 pour qu’elles renvoient les listes triées d’éléments à 2 valeurs [9, 10, 50, 51] et à 3 valeurs [9, 10, 11, 49, 50, 51] pour la plage entière fermée [10, 50].",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à ISTQB ni approuvée par ISTQB.",
  "hint": "bva_2 renvoie [low-1, low, high, high+1]. bva_3 ajoute les voisins intérieurs low+1 et high-1.",
  "starter": "def bva_2(low, high):\n    # TODO: include low-1, low, high, and high+1\n    return [low, high]\n\ndef bva_3(low, high):\n    # TODO: include both neighbors of low and both neighbors of high\n    return [low-1, low, high, high+1]\n\nprint(bva_2(10, 50))\nprint(bva_3(10, 50))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Remplacez les deux commentaires TODO et renvoyez les listes complètes de valeurs limites."
    }
  ],
  "tests": [
    {
      "name": "Affiche les listes BVA exactes à 2 et 3 valeurs",
      "expectOutput": "[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]",
      "okMsg": "Les ensembles BVA à 2 valeurs (4 éléments) et à 3 valeurs (6 éléments) correspondent à [10, 50].",
      "failMsg": "Sortie attendue :\n[9, 10, 50, 51]\n[9, 10, 11, 49, 50, 51]"
    },
    {
      "name": "Calcule les voisins intérieurs de façon dynamique",
      "mustMatch": "low\\s*\\+\\s*1",
      "failMsg": "Utilisez low+1 et high-1 dans bva_3 au lieu de coder les nombres en dur."
    },
    {
      "name": "Aucune liste de sortie codée en dur",
      "mustNotMatch": "\\[9,\\s*10,\\s*11",
      "failMsg": "Dérivez les listes à partir des paramètres low et high plutôt que de coder les valeurs littérales."
    }
  ]
}
```

## Éviter de compter deux fois les limites partagées

Lorsque deux classes entières **valides** se touchent directement, par exemple `P1 = 1..10` et `P2 = 11..20`, leurs valeurs limites se chevauchent en BVA à 3 valeurs :

- La limite haute de P1 (`10`) produit `{9, 10, 11}` en BVA à 3 valeurs.
- La limite basse de P2 (`11`) produit `{10, 11, 12}` en BVA à 3 valeurs.
- L’ensemble **unique** des éléments de couverture à la jonction est `{9, 10, 11, 12}` (4 valeurs distinctes, pas 6).

Dédupliquez toujours les valeurs limites avant de calculer le dénominateur d’un pourcentage de couverture BVA, car chaque valeur de l’espace d’entrée ne compte qu’une fois comme élément distinct.

:::exam-lens Vérifications rapides pour CTFL v4.0 FL-4.2.1 et FL-4.2.2
- Comptez **toutes** les classes valides et invalides dans les questions de couverture EP. Vérifiez si les valeurs proposées appartiennent à la même classe ; les doublons ne comptent qu’une fois.
- Distinguez les valeurs **ordonnées et non ordonnées** : BVA ne s’applique pas aux couleurs, aux noms de systèmes d’exploitation ou aux moyens de paiement.
- Pour la **BVA à 2 ou 3 valeurs**, vérifiez si la question le précise ou décrit un défaut `if x == 10` qui exige le voisin intérieur (`9`).
- Vérifiez toujours la **précision** (`1` pour les entiers, `0.01` pour les centimes, `0.1` pour les dixièmes) avant de calculer les valeurs adjacentes.
:::
