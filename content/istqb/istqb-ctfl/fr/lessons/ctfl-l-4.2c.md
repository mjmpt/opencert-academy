---
id: ctfl-l-4.2c
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.2]
lang: fr
title: "Tests de transition d’état : diagrammes, tables d’état et critères de couverture"
summary: "Modélisez le cycle de vie d’un système avec des états, événements, gardes et actions, traduisez les diagrammes d’état en tables révélant les transitions invalides, puis comparez les couvertures de tous les états, transitions valides (0-switch), toutes les transitions et séquences multi-switch."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Test Analysis]
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [black box testing, functional]
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [verification, confirmation]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un remboursement en double causé par une transition d’état illégale
Une boutique en ligne modélise les commandes qui passent de `Draft` à `Paid`, `Shipped` et `Delivered`, avec une action `Cancel` disponible avant l’expédition. Après un délai d’attente sur mobile, un client touche deux fois **Cancel** alors qu’un employé d’entrepôt vient de marquer le colis `Shipped`. L’API n’interdit pas `Cancel` depuis l’état `Shipped` et rembourse donc intégralement une commande déjà dans le camion de livraison. Les tests de transition d’état cartographient les parcours valides et les sauts interdits afin de détecter les défauts de cycle de vie avant la mise en production.
:::

## Éléments d’un modèle de transition d’état (FL-4.2.4)

De nombreux composants logiciels réagissent à l’**historique** autant qu’à l’entrée présente. Le même appel `cancel()` réussit pour une commande `Paid` et doit échouer pour une commande `Delivered`. Les **tests de transition d’état** modélisent ces comportements avec quatre concepts :

- **État** : situation dans laquelle le système attend des événements, par exemple `Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`.
- **Événement** : déclencheur interne ou externe susceptible d’initier une transition, comme `pay`, `ship`, `deliver`, `cancel`.
- **Condition de garde** : condition booléenne entre crochets (`[guard]`) qui doit être vraie pour déclencher la transition, par exemple `[payment approved]` ou `[stock reserved]`.
- **Action** : opération exécutée pendant la transition, écrite après une barre oblique (`/action`), telle que `/charge card` ou `/send receipt`.

La syntaxe standard d’une étiquette de transition rassemble ces éléments :

```text
event [guard condition] / action
```

La garde et l’action sont facultatives. Omettez-les lorsqu’elles n’existent pas ou n’aident pas à atteindre l’objectif de test. Les transitions sont modélisées comme des changements instantanés de l’état source vers l’état cible.

### Parcours interactif du cycle de vie d’une commande

Suivez les transitions valides du cycle de vie d’une commande en ligne :

```oca-walkthrough
{
  "id": "ctfl-l-4-2c-state-flow",
  "mode": "flow",
  "platform": "Machine à états du cycle de vie d’une commande",
  "title": "États et transitions valides d’une commande en ligne",
  "caption": "Suivez comment les événements, gardes et actions font passer une commande de Draft à Delivered ou Cancelled.",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à ISTQB ni approuvée par ISTQB.",
  "nodes": [
    {"id": "draft", "label": "Draft", "sub": "Panier créé"},
    {"id": "paid", "label": "Paid", "sub": "Fonds autorisés"},
    {"id": "shipped", "label": "Shipped", "sub": "Remis au transporteur"},
    {"id": "delivered", "label": "Delivered", "sub": "Réception confirmée"},
    {"id": "cancelled", "label": "Cancelled", "sub": "Commande clôturée"}
  ],
  "steps": [
    {"label": "Draft -> Paid", "note": "Événement : submit_payment [card approved] / capture_funds. Fait passer la commande de Draft à Paid et verrouille les prix des articles.", "activeNodes": ["draft", "paid"]},
    {"label": "Paid -> Shipped", "note": "Événement : dispatch [inventory picked] / notify_carrier. Une fois la commande expédiée, l’annulation standard par le client n’est plus autorisée.", "activeNodes": ["paid", "shipped"]},
    {"label": "Shipped -> Delivered", "note": "Événement : confirm_delivery / close_invoice. Termine le cycle normal d’exécution de la commande.", "activeNodes": ["shipped", "delivered"]},
    {"label": "Draft -> Cancelled", "note": "Événement : cancel / release_cart. Les brouillons impayés abandonnés ou retirés se terminent sans remboursement.", "activeNodes": ["draft", "cancelled"]},
    {"label": "Paid -> Cancelled", "note": "Événement : cancel [before pickup] / issue_refund. Annule le paiement et remet le stock en inventaire si l’action précède l’expédition.", "activeNodes": ["paid", "cancelled"]}
  ]
}
```

## Diagrammes d’état et tables d’état

Un **diagramme d’état** donne rapidement aux parties prenantes une vue des parcours valides. Son angle mort est ce qu’il ne dessine pas : les transitions interdites passent facilement inaperçues puisqu’elles n’apparaissent pas sous forme de flèches.

Une **table d’état** représente la même information sous forme de tableau. Ses **lignes** sont les états courants, ses **colonnes** les événements, y compris les variantes de garde si nécessaire, et ses **cellules** les états cibles et actions. Les **cellules vides révèlent explicitement les transitions invalides**, qui doivent être rejetées ou ignorées proprement.

| État courant \ Événement | `submit_payment` | `dispatch` | `confirm_delivery` | `cancel` |
|---|---|---|---|---|
| **Draft** | Paid / `capture_funds` | *(invalide)* | *(invalide)* | Cancelled / `release_cart` |
| **Paid** | *(invalide)* | Shipped / `notify_carrier` | *(invalide)* | Cancelled / `issue_refund` |
| **Shipped** | *(invalide)* | *(invalide)* | Delivered / `close_invoice` | *(invalide)* |
| **Delivered** | *(invalide)* | *(invalide)* | *(invalide)* | *(invalide)* |
| **Cancelled** | *(invalide)* | *(invalide)* | *(invalide)* | *(invalide)* |

Le décompte est immédiat :

- **États au total** : `5` (`Draft`, `Paid`, `Shipped`, `Delivered`, `Cancelled`).
- **Transitions valides** : `5` cellules remplies (`Draft->Paid`, `Draft->Cancelled`, `Paid->Shipped`, `Paid->Cancelled`, `Shipped->Delivered`).
- **Transitions invalides** : `15` cellules vides (`5 * 4 = 20` cellules au total moins `5` transitions valides).

Un cas de test issu d’un modèle d’état est généralement une **séquence d’événements** partant d’un état initial et vérifiant les états et actions obtenus à chaque étape. Un cas peut exercer plusieurs transitions, par exemple `Draft -> Paid -> Shipped -> Delivered`, qui couvre 3 transitions valides.

:::warning Testez une seule transition invalide par cas
Lors de la vérification des transitions invalides, ne placez **qu’une tentative invalide** dans chaque cas de test. Si vous enchaînez deux tentatives et que la première provoque un plantage ou corrompt la commande, vous ne saurez pas si le second contrôle fonctionne. Isoler les transitions évite le **masquage de défauts**, lorsqu’un défaut en cache un autre.
:::

## Comparaison des critères de couverture

CTFL v4.0 présente trois critères formels, du plus faible au plus fort :

| Critère | Éléments de couverture | Formule | Force et usage courant |
|---|---|---|---|
| **Couverture de tous les états** | Chaque état distinct | `(États visités / Nombre total d’états) * 100` | **La plus faible** : tous les états peuvent être visités sans parcourir toutes les flèches valides |
| **Couverture des transitions valides** *(0-switch)* | Chaque transition valide | `(Transitions valides exercées / Nombre total de transitions valides) * 100` | **La plus courante** : garantit une couverture de tous les états à 100 % |
| **Couverture de toutes les transitions** | Chaque cellule de la table (valide et invalide) | `((Transitions valides + tentatives invalides) / Nombre total de cellules) * 100` | **La plus forte des trois** : couvre les états et transitions valides, référence des logiciels critiques pour la mission ou la sécurité |

### Calcul détaillé sur la table de commandes

Une équipe exécute **deux** cas de test depuis `Draft` :

- **TC1** : `submit_payment` -> `dispatch` -> `confirm_delivery` (visite `Draft`, `Paid`, `Shipped`, `Delivered` ; couvre 3 transitions valides).
- **TC2** : `cancel` (visite `Draft`, `Cancelled` ; couvre 1 transition valide, `Draft->Cancelled`).

Calcul des critères :

1. **Tous les états** : `{Draft, Paid, Shipped, Delivered, Cancelled}` = `5 / 5 * 100 = 100%`.
2. **Transitions valides (0-switch)** : `4` des `5` transitions valides sont couvertes. Il manque `Paid->Cancelled`. Couverture = `4 / 5 * 100 = 80%`.
3. **Toutes les transitions** : `4` valides et `0` invalide = `4 / 20 * 100 = 20%`.

Pour porter la **couverture des transitions valides à 100 %**, ajoutez **TC3** : `submit_payment` -> `cancel` (`Draft->Paid->Cancelled`), qui exerce `Paid->Cancelled`. La couverture atteint alors `5 / 5 = 100%` pour les transitions valides et `5 / 20 = 25%` pour toutes les transitions. Pour couvrir **toutes les transitions à 100 %**, il faut aussi tenter chacune des 15 cellules vides, généralement dans un test négatif isolé par cellule, vérifier le message d’erreur et confirmer que la commande reste dans son état antérieur.

:::predict Pourquoi la couverture 0-switch des transitions valides est-elle strictement plus forte que la couverture de tous les états ?
Chaque transition valide entre dans un état ou en sort. Pour couvrir toutes les transitions valides à 100 % dans un modèle connexe, les tests doivent parcourir chaque flèche, ce qui visite nécessairement chaque état. L’inverse est faux : TC1 et TC2 visitent les 5 états, mais ne testent pas le remboursement `Paid->Cancelled`.
:::

### Au-delà de 0-switch : bref aperçu des séquences 1-switch

Dans les ouvrages de test plus généraux, au-delà des trois critères principaux de CTFL v4.0, **0-switch** désigne le test de transitions valides simples (`A -> B`), tandis que **1-switch** teste des paires consécutives (`A -> B -> C`). Les séquences 1-switch détectent des défauts d’état résiduel, par exemple une commande passant de `Draft -> Paid -> Cancelled` qui ne supprime pas un indicateur de coupon avant une nouvelle commande. Pour l’examen CTFL v4.0, retenez que **la couverture des transitions valides équivaut à 0-switch** et concentrez les calculs sur les trois critères du syllabus : tous les états, les transitions valides et toutes les transitions.

## Conseil pratique : repérez les flèches distinctes dépendant d’une garde

Lorsque deux transitions ont le même état source et le même événement, mais des gardes **mutuellement exclusives**, par exemple `submit_payment [card valid]` -> `Paid` et `submit_payment [card declined]` -> `PaymentFailed`, traitez-les comme **deux transitions valides distinctes** dans le diagramme et la table. Séparez les en-têtes de colonne ou indiquez chaque garde pour qu’aucune branche ne disparaisse du calcul de couverture.

:::exam-lens Points d’examen CTFL v4.0 pour FL-4.2.4
- Mémorisez la syntaxe : **`event [guard] / action`**.
- Les **diagrammes d’état** masquent visuellement les transitions invalides ; les **tables d’état** les révèlent dans les cellules vides.
- Évitez le **masquage de défauts** en testant **une transition invalide par cas**.
- Retenez la hiérarchie : **100 % de toutes les transitions** implique **100 % des transitions valides (0-switch)**, qui implique **100 % de tous les états**.
- Distinguez le **nombre minimal de cas de test** (séquences depuis l’état initial) du **nombre d’éléments de couverture** (états ou transitions).
:::
