---
id: ctfl-l-4.2b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: fr
title: "Tests par tables de décision : tables complètes, réduites, à entrées limitées et étendues"
summary: "Modélisez des règles métier complexes à plusieurs conditions avec des tables de décision à entrées limitées et étendues, éliminez les règles impossibles, réduisez les colonnes redondantes, calculez la couverture des règles réalisables et exercez-vous avec un évaluateur interactif de politiques de paiement."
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
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un conflit de promotions passé inaperçu pendant les achats des fêtes
Une équipe de commerce électronique définit trois règles de promotion distinctes : les membres du programme de fidélité obtiennent 10 % de remise, les commandes d’au moins `$100` bénéficient de la livraison gratuite, et les articles en vente éclair ne peuvent pas cumuler la remise membre. Personne ne rassemble les trois règles au même endroit. Le week-end du lancement, un membre achète pour `$120` d’électronique en vente éclair et reçoit à la fois la remise interdite et la livraison express gratuite. La finance suspend les promotions après avoir constaté la baisse de marge. Les tables de décision transforment des règles textuelles emmêlées en une matrice sans ambiguïté qui révèle les combinaisons manquantes ou contradictoires.
:::

## Quand utiliser les tests par tables de décision (FL-4.2.3)

Le partitionnement en classes d’équivalence et l’analyse des valeurs limites sont efficaces sur des champs et des plages individuels. Les logiciels métier combinent souvent **plusieurs conditions en interaction** pour déterminer les actions à exécuter. Le **test par tables de décision** est une technique boîte noire conçue pour les exigences dont les résultats dépendent de combinaisons de conditions.

Une table de décision organise la logique en lignes et en colonnes :

- **Lignes du haut (conditions)** : entrées, indicateurs ou prédicats métier évalués avant l’action.
- **Lignes du bas (actions)** : résultats, calculs, autorisations ou changements d’état.
- **Colonnes (règles de décision)** : chaque colonne décrit une combinaison unique de valeurs de condition et les actions exactes à exécuter.

Les tables de décision servent aussi à la **revue statique** des exigences. Des cellules d’action vides peuvent révéler des omissions, des règles en double avec des sorties différentes révèlent des contradictions, et des colonnes impossibles exposent des formulations imprécises.

### Notation standard CTFL v4.0

| Section | Symbole | Signification |
|---|---|---|
| **Condition** | `T` | La condition est vraie (satisfaite) |
| **Condition** | `F` | La condition est fausse (non satisfaite) |
| **Condition** | `-` | **Sans importance** : la valeur ne change pas le résultat de l’action |
| **Condition** | `N/A` | **Impossible** : la condition ne peut logiquement pas être vraie ou applicable dans cette règle |
| **Action** | `X` | L’action doit être exécutée |
| **Action** | *(vide)* | L’action ne doit **pas** être exécutée |

Une équipe peut adopter d’autres symboles, comme `Y`/`N` ou `Oui`/`Non`, si la légende reste sans ambiguïté.

## Tables de décision à entrées limitées et étendues

La structure dépend du fait que les lignes contiennent des indicateurs booléens ou des catégories à plusieurs valeurs :

| Caractéristique | Table à entrées limitées | Table à entrées étendues |
|---|---|---|
| **Valeurs des conditions** | Strictement booléennes (`T`, `F`, ainsi que `-` ou `N/A`) | Plusieurs valeurs (plages, classes, codes distincts comme `Gold`, `Silver`, `Guest`) |
| **Valeurs des actions** | Strictement booléennes (`X` ou cellule vide) | Plusieurs valeurs, comme les remises `0%`, `10%`, `20%` ou la livraison `Standard`, `Express` |
| **Nombre de règles dans la table complète** | `2^n` pour `n` conditions booléennes | Produit du nombre de valeurs (`k1 * k2 * ... * kn`) |
| **Cas adapté** | Indicateurs de politique binaires, conditions d’admissibilité, contrôles d’accès | Tarification par niveau, tranches d’imposition, matrices de livraison |

Par exemple, une table de livraison à **entrées étendues** peut représenter les valeurs `< $50`, `$50 to $99`, `>= $100` dans une seule ligne `Order total`, au lieu de créer trois lignes booléennes. Les tables étendues restent compactes lorsque les entrées correspondent à des classes d’équivalence simples.

## Exemple détaillé : table de décision complète et réduite

Considérons une règle de paiement en ligne avec **trois conditions booléennes** (`n = 3`), soit `2^3 = 8` colonnes dans une **table complète non réduite** :

- **C1** : le client est-il **membre du programme de fidélité** ?
- **C2** : la commande contient-elle un **article dangereux ou surdimensionné** ?
- **C3** : le sous-total est-il **`>= $100`** ?

Règles métier :
1. Les articles dangereux ou surdimensionnés ne bénéficient **jamais** de la livraison gratuite ni des remises de livraison express. Les frais de livraison s’appliquent, mais la remise de fidélité de 10 % reste disponible pour les membres admissibles.
2. Les commandes sans article dangereux d’au moins **`$100`** bénéficient de la **livraison gratuite**.
3. Les membres reçoivent une **remise de 10 %**, quel que soit le sous-total.

### Table de décision complète à entrées limitées (8 règles)

| Condition / Action | R1 | R2 | R3 | R4 | R5 | R6 | R7 | R8 |
|---|---|---|---|---|---|---|---|---|
| **C1 : membre fidélité ?** | T | T | T | T | F | F | F | F |
| **C2 : dangereux/surdimensionné ?** | T | T | F | F | T | T | F | F |
| **C3 : sous-total >= $100 ?** | T | F | T | F | T | F | T | F |
| **A1 : appliquer remise de 10 %** | X | X | X | X | | | | |
| **A2 : accorder livraison gratuite** | | | X | | | | X | |
| **A3 : facturer la livraison standard** | X | X | | X | X | X | | X |

Examinons les colonnes dont les résultats sont identiques :

- **R1 et R2** exécutent toutes deux `A1` et `A3`, quelle que soit la valeur de C3 (`T` ou `F`). Elles fusionnent en une règle où `C3 = -`.
- **R5 et R6** exécutent uniquement `A3`, quelle que soit C3 (`T` ou `F`). Elles fusionnent également en une règle où `C3 = -`.

### Table de décision réduite (6 règles)

| Condition / Action | R1+2 | R3 | R4 | R5+6 | R7 | R8 |
|---|---|---|---|---|---|---|
| **C1 : membre fidélité ?** | T | T | T | F | F | F |
| **C2 : dangereux/surdimensionné ?** | T | F | F | T | F | F |
| **C3 : sous-total >= $100 ?** | `-` | T | F | `-` | T | F |
| **A1 : appliquer remise de 10 %** | X | X | X | | | |
| **A2 : accorder livraison gratuite** | | X | | | X | |
| **A3 : facturer la livraison standard** | X | | X | X | | X |

La fusion des colonnes où une condition ne change pas le résultat réduit le nombre de tests de **8 à 6**, sans perte de complétude logique. Les algorithmes formels de minimisation algébrique dépassent le périmètre du syllabus CTFL v4.0. À l’examen, fusionnez visuellement les paires évidentes.

### Gérer les combinaisons impossibles

Ajoutons une règle de domaine à une **autre** fonctionnalité de paiement : *« Un compte invité ne peut pas avoir de niveau de fidélité. »* Si C1 est `Logged-in user?` et C2 est `Active loyalty tier?`, la combinaison `(C1 = F, C2 = T)` est **logiquement impossible**.

- Marquez la cellule de condition impossible avec `N/A` ou **supprimez la colonne entière** lors de la préparation de la suite exécutable.
- Les colonnes impossibles sont **exclues** du dénominateur de couverture, puisqu’aucune entrée de test valide ne peut les exercer.

:::predict Une table de politique commence avec 4 conditions booléennes (`2^4 = 16` colonnes). L’analyse révèle que 4 colonnes sont logiquement impossibles. Quel est le score de couverture si la suite exerce 9 colonnes réalisables distinctes ?
Le dénominateur ne comprend que les colonnes réalisables : `16-4 = 12`. La couverture vaut donc `9 / 12 * 100 = 75%` (et non `9 / 16 = 56.25%`).
:::

## Calcul de couverture et croissance exponentielle

Dans les tests par tables de décision, les **éléments de couverture** sont les colonnes contenant des combinaisons de conditions **réalisables** :

```text
Decision Table Coverage (%) = (Exercised feasible columns / Total feasible columns) * 100
```

Une **couverture de 100 %** signifie qu’au moins un cas de test exécute chaque colonne réalisable, dans la table complète réalisable ou dans sa version correctement réduite.

La table complète croît **exponentiellement** avec le nombre de conditions booléennes (`2^n`).

| Conditions booléennes (`n`) | Colonnes complètes (`2^n`) | Mesure pratique |
|---|---|---|
| 3 | 8 | Tester directement toutes les colonnes réalisables |
| 4 | 16 | Éliminer les règles impossibles et fusionner les conditions sans effet |
| 6 | 64 | Réduire les règles et prioriser les plus risquées |
| 10 | 1,024 | Séparer les tables indépendantes ou sélectionner selon le risque |

Diviser une grande table en tables plus petites et cohérentes, par exemple tarification d’un côté et livraison de l’autre, facilite la maintenance sans renoncer à une couverture solide.

## Atelier interactif : évaluer les règles de remise et de livraison

Utilisez l’évaluateur de politiques ci-dessous pour simuler comment des règles métier en interaction produisent des décisions **ALLOW** ou **DENY**. L’évaluation applique la priorité au refus : toute règle explicite `DENY` activée l’emporte sur une règle `ALLOW`, et les requêtes sans règle correspondante reçoivent un refus implicite. Cochez les règles pour que chaque demande de paiement obtienne le résultat attendu.

```oca-lab
{
  "id": "ctfl-l-4-2b-decision-policy",
  "type": "policy",
  "title": "Évaluateur des règles de décision pour remises et livraisons",
  "prompt": "Configurez les règles pour que les membres reçoivent des remises et la livraison gratuite sur les commandes standard, que les grandes commandes des invités aient la livraison gratuite et que les articles dangereux ainsi que les remises de fidélité accordées aux invités restent bloqués.",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à ISTQB ni approuvée par ISTQB.",
  "rules": [
    {
      "id": "r1-member-discount",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    },
    {
      "id": "r2-member-free-ship",
      "effect": "ALLOW",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r3-guest-large-free-ship",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "enabled": false
    },
    {
      "id": "r4-block-hazardous-free",
      "effect": "DENY",
      "subject": "*",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "enabled": false
    },
    {
      "id": "r5-legacy-guest-discount",
      "effect": "ALLOW",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "Cart*",
      "enabled": true
    }
  ],
  "requests": [
    {
      "label": "Un membre achète un panier standard (remise de 10 %)",
      "subject": "loyalty_member",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "La règle membre r1 active accorde la remise de fidélité de 10 %."
    },
    {
      "label": "Un membre expédie un panier standard >= $100 (livraison gratuite)",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Activez r2 pour accorder la livraison standard gratuite aux commandes de fidélité admissibles."
    },
    {
      "label": "Un invité achète un panier standard >= $100 (livraison gratuite)",
      "subject": "guest_over100",
      "action": "ship:FreeStandard",
      "resource": "CartStandard",
      "expect": "ALLOW",
      "explain": "Activez r3 pour accorder la livraison standard gratuite aux paniers d’invités admissibles."
    },
    {
      "label": "Un membre demande la livraison gratuite pour un panier dangereux",
      "subject": "loyalty_member",
      "action": "ship:FreeStandard",
      "resource": "CartHazardous",
      "expect": "DENY",
      "explain": "Activez r4 afin que la règle explicite DENY bloque les avantages de livraison pour les articles dangereux."
    },
    {
      "label": "Un invité demande une remise de fidélité de 10 % sur un panier standard",
      "subject": "guest_over100",
      "action": "apply:Discount10",
      "resource": "CartStandard",
      "expect": "DENY",
      "explain": "Désactivez l’ancienne règle mal configurée r5 pour empêcher les invités de réclamer la remise membre."
    }
  ]
}
```

Une règle explicite `DENY` pour les paniers dangereux bloque proprement la livraison gratuite, même si une règle `ALLOW` correspond au niveau du client. Cela reflète l’usage de lignes d’exception dans les tables de décision réduites des moteurs de politique réels.

:::warning Ne fusionnez pas les règles dont les effets secondaires diffèrent
Avant de fusionner deux colonnes, vérifiez que **chaque ligne d’action** correspond, y compris les journaux, notifications d’audit ou messages d’erreur. Fusionner des colonnes dont la valeur de retour principale est identique mais dont les alertes par courriel diffèrent masque discrètement un défaut.
:::

:::exam-lens Pièges des tables de décision dans CTFL v4.0 FL-4.2.3
- La taille de la table complète avec `n` conditions booléennes est **`2^n`**. Vérifiez le calcul avant de retirer les colonnes impossibles.
- **Excluez les règles impossibles** du dénominateur de couverture. Vérifiez si une règle réduite `-` représente deux colonnes fusionnées lorsque vous associez les tests aux règles.
- Distinguez les tables à **entrées limitées** (`T`/`F`, `X`/vide) des tables à **entrées étendues** (valeurs multiples, classes, plages ou résultats nommés).
- Les tables de décision révèlent particulièrement bien les **lacunes et contradictions des exigences**. Elles servent aux revues statiques et à la conception dynamique des tests.
:::
