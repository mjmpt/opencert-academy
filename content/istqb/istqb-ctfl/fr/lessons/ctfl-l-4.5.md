---
id: ctfl-l-4.5
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.5]
lang: fr
title: "Approches de test fondées sur la collaboration : stories utilisateur, critères d’acceptation et ATDD"
summary: "Passer de la détection des défauts à leur prévention par la rédaction collaborative de stories utilisateur (3C et INVEST), distinguer les critères d’acceptation orientés scénario et règles, puis dériver des tests ATDD positifs, négatifs et non fonctionnels avant le codage."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect: [working software, customer collaboration]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: [Product Backlog, Definition of Done, Scrum Team]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [traceability, requirements]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Trois rôles découvrent deux sens de « remboursement instantané »
Une responsable produit demande des remboursements instantanés pour les commandes annulées. Les développeurs comprennent qu’un webhook asynchrone doit être émis sous cinq minutes. Les testeurs supposent que les fonds doivent apparaître avant l’arrêt de l’indicateur de chargement. Le support client s’attend aussi à pouvoir effectuer des remboursements partiels. Rédiger les tests après le codage garantit du travail à refaire. En réunissant métier, développement et test avant l’implémentation, l’équipe clarifie chaque règle et transforme les exemples partagés en tests exécutables.
:::

## Prévenir les défauts par la collaboration

Les techniques boîte noire, boîte blanche et fondées sur l’expérience visent surtout à **détecter les défauts** lorsqu’une spécification ou une version du produit existe. Les **approches de test fondées sur la collaboration** ajoutent un levier puissant : **prévenir les défauts**. En réunissant tôt les représentants métier, les développeurs et les testeurs pour clarifier les exigences et rédiger ensemble des exemples concrets, l’équipe élimine l’ambiguïté avant qu’une ligne de code défectueuse soit écrite.

Cette approche s’appuie sur les principes Agile de **collaboration avec le client** et de responsabilité partagée dans l’**équipe Scrum** et le **backlog produit**.

## Rédiger des stories utilisateur en collaboration (FL-4.5.1)

Une **story utilisateur** décrit une fonctionnalité distincte utile à un utilisateur ou à un acheteur du système. Le modèle courant exprime le **qui**, le **quoi** et le **pourquoi** :

> *« En tant que [rôle], je veux [objectif/fonctionnalité], afin de [valeur métier obtenue]. »*

Exemple : *« En tant que cliente habituée, je veux pouvoir annuler moi-même une commande non expédiée, afin de corriger une erreur sans attendre le support. »*

### Les 3C de chaque story utilisateur

Les **3C** de Ron Jeffries rappellent que le ticket écrit ne constitue jamais à lui seul l’exigence complète :

| C | Signification | Artefact ou activité concrète |
|---|---|---|
| **Card** | Support concis décrivant la story | Fiche, pense-bête ou élément du backlog produit dans un outil de suivi |
| **Conversation** | Dialogue continu sur l’utilisation réelle du logiciel | Raffinement du backlog, cartographie d’exemples, réflexion collective, carte mentale, orale ou documentée |
| **Confirmation** | Conditions concrètes prouvant que la story est terminée | **Critères d’acceptation** utilisés pour la validation et les tests d’acceptation |

La rédaction collaborative utilise souvent le **brainstorming** et les **cartes mentales**. Réunir les **trois perspectives** des « trois amigos », **métier**, **développement** et **test**, construit une compréhension commune. Le métier explique la valeur, les développeurs évaluent la faisabilité et les limites, et les testeurs repèrent les chemins négatifs manquants et les lacunes de testabilité.

### Critères de qualité INVEST

Une bonne story utilisateur répond à l’acronyme **INVEST** (Bill Wake) :

| Lettre | Propriété | Vérification pendant le raffinement |
|---|---|---|
| **I** | **Independent** (indépendante) | Peut-elle être développée et livrée sans attendre une autre story non commencée ? |
| **N** | **Negotiable** (négociable) | Décrit-elle le résultat sans figer prématurément l’interface ou le code ? |
| **V** | **Valuable** (porteuse de valeur) | Apporte-t-elle un bénéfice clair à l’utilisateur final ou à l’acheteur ? |
| **E** | **Estimable** (estimable) | L’équipe comprend-elle assez le périmètre pour estimer l’effort ? |
| **S** | **Small** (petite) | Est-elle assez limitée pour tenir dans une seule itération ? |
| **T** | **Testable** (testable) | Les parties prenantes savent-elles distinguer clairement réussite et échec ? |

La propriété **Testable** est un signal d’alerte : si les parties prenantes ne savent pas expliquer comment tester une story, celle-ci est généralement **floue**, **sans valeur réelle pour l’utilisateur**, ou révèle un besoin d’aide pour formuler des vérifications concrètes.

:::predict Un élément du backlog indique : « Mettre à niveau la couche de cache de la base de données pour améliorer l’évolutivité. » Quelles propriétés INVEST sont les plus faibles ?
La propriété **Valuable** échoue, car aucun bénéfice pour un utilisateur ou l’entreprise n’est associé à un rôle. **Testable** échoue également, car « améliorer l’évolutivité » ne définit aucun seuil mesurable. **Small** et **Estimable** peuvent aussi être faibles tant que la story n’est pas précisée par une cible de latence ou de débit.
:::

## Formats des critères d’acceptation (FL-4.5.2)

Les **critères d’acceptation** définissent les conditions précises qu’une implémentation doit satisfaire pour que les parties prenantes acceptent une story utilisateur. En test, ils représentent les **conditions de test** dérivées de sa phase **Conversation**.

Ils servent à :

1. **Définir le périmètre** : préciser ce qui appartient à la story et ce qui relève d’un ticket ultérieur.
2. **Établir un consensus** : aligner métier, développeurs et testeurs sur une cible sans ambiguïté.
3. **Couvrir les scénarios positifs et négatifs** : inclure les parcours attendus, la gestion d’erreurs et les règles de rejet.
4. **Piloter les tests d’acceptation** : servir de base directe aux tests d’acceptation et à l’ATDD.
5. **Améliorer la planification et l’estimation** : révéler les complexités cachées avant l’engagement dans le sprint.

### Formats orientés scénario et orientés règles

Les équipes documentent généralement les critères selon l’un de deux styles, même si tout format clair et sans ambiguïté convient :

| Format | Structure | Adapté à | Exemple (annulation autonome d’une commande) |
|---|---|---|---|
| **Orienté scénario** *(par exemple Given/When/Then de BDD)* | `Given` [précondition/contexte], `When` [action/événement], `Then` [résultat attendu] | Parcours utilisateur, comportement dépendant de l’état, automatisation BDD exécutable | **Étant donné** une commande au statut `Paid` et non expédiée, **quand** le client clique sur `Cancel order`, **alors** le statut devient `Cancelled` et un remboursement intégral est mis en file d’attente |
| **Orienté règles** *(liste ou tableau entrées-sorties)* | Règles à puces ou matrice compacte de conditions et résultats | Validation, formules métier, tableaux de paramètres, règles sur plusieurs champs | Seules les commandes `Draft` ou `Paid` peuvent être annulées ; les commandes `Shipped` ou `Delivered` affichent un message orientant l’utilisateur vers les retours |

Une même story peut combiner les formats : une courte liste de règles pour les limites de la politique et deux ou trois scénarios Given/When/Then pour les principaux parcours de bout en bout.

## Développement piloté par les tests d’acceptation (ATDD) (FL-4.5.3)

L’**ATDD** est une pratique collaborative **de test avant codage**. Des personnes aux perspectives différentes, client/métier, développement et test, créent des cas de test d’acceptation **avant l’implémentation de la story utilisateur**.

### Étapes du processus ATDD

1. **Atelier de spécification** : métier, développeurs et testeurs analysent la story et rédigent ou affinent ensemble ses critères. Les règles manquantes, contradictions et formulations vagues sont résolues pendant l’échange.
2. **Créer des cas de test (exemples)** : l’équipe entière ou le testeur transforme les critères en cas de test concrets, souvent appelés **exemples**, car l’exemple et le test sont le même artefact en ATDD. Les techniques classiques, EP, BVA, tables de décision, transitions d’état et intuition face aux erreurs, aident à choisir des valeurs précises sans gonfler les tests.
3. **Ordonner les cas stratégiquement** :
   - Commencer par des cas **positifs** qui confirment le parcours normal.
   - Ajouter des cas **négatifs** qui vérifient les rejets, états invalides, autorisations et échecs aux limites.
   - Ajouter si nécessaire des contrôles de qualité **non fonctionnels**, comme les délais de réponse, l’accessibilité ou l’utilisabilité.
4. **Garder un périmètre strict et éviter les redondances** : exprimer les tests en langage naturel, avec préconditions, entrées et postconditions accessibles à toutes les parties prenantes. Couvrir chaque caractéristique de la story sans sortir de son périmètre, et ne pas répéter la vérification d’une même caractéristique.
5. **Implémenter et automatiser** : avec un format de cadre d’automatisation comme Gherkin/Cucumber ou des spécifications tabulaires, les développeurs écrivent le code de production et le code d’assemblage de l’automatisation. Les tests d’acceptation deviennent des **exigences exécutables** qui maintiennent une traçabilité vivante entre règles métier et logiciel opérationnel.

### Exemple ATDD : utilisation d’un coupon de commerce électronique

**Story utilisateur** : *« En tant que cliente connectée, je veux appliquer un code promotionnel en pourcentage au paiement, afin d’obtenir une remise admissible sur le sous-total de ma commande. »*

**Critères orientés règles** :
- Les codes actifs et valides réduisent le sous-total des articles, hors livraison, pour les paniers d’au moins `$50.00`.
- Les codes expirés ou les paniers inférieurs à `$50.00` sont rejetés avec une raison claire et les totaux restent inchangés.
- Un seul code promotionnel s’applique à une commande.
- La validation répond en moins de 500 ms sous charge normale.

**Cas ATDD dérivés (ordre positif -> négatif -> non fonctionnel)** :

| ID | Type | Technique | Given (précondition) | When (entrée/action) | Then (postcondition/résultat attendu) |
|---|---|---|---|---|---|
| **AT-1** | Positif | EP (valide) | Utilisateur connecté, sous-total `$100.00`, code actif de 10 % `SAVE10` | Applique `SAVE10` | Remise `$10.00` affichée ; sous-total `$90.00` ; livraison inchangée |
| **AT-2** | Positif (limite) | BVA à 2 valeurs | Utilisateur connecté, sous-total exactement `$50.00`, code actif `SAVE10` | Applique `SAVE10` | Remise `$5.00` affichée ; sous-total `$45.00` |
| **AT-3** | Négatif | BVA à 2 valeurs | Utilisateur connecté, sous-total `$49.99`, code actif `SAVE10` | Applique `SAVE10` | Rejet avec message de dépense minimale ; total toujours `$49.99` |
| **AT-4** | Négatif | EP (invalide) | Utilisateur connecté, sous-total `$100.00`, code expiré `OLD20` | Applique `OLD20` | Rejet avec message d’expiration ; remise toujours `$0.00` |
| **AT-5** | Négatif | Règle / intuition face aux erreurs | Utilisateur connecté, panier `$100.00` avec `SAVE10` déjà appliqué | Tente d’appliquer un second code `BONUS5` | Rejet ou demande de confirmation pour remplacer le code ; les remises ne se cumulent pas |
| **AT-6** | Non fonctionnel | Contrôle des performances | Utilisateur connecté, panier `$100.00`, code actif `SAVE10` | Envoie le code promotionnel | Résultat de remise affiché en moins de `500 ms` |

Cet exemple respecte les règles ATDD : chaque ligne est facile à lire, la précision boîte noire (`$50.00` contre `$49.99`) évite des erreurs de limite avant le codage, aucun test ne répète une autre règle, et rien ne dépasse la story du coupon. Les remboursements de cartes-cadeaux relèvent par exemple d’une story distincte.

:::warning Ne pas transformer les ateliers ATDD en scripts de clics d’interface interminables
Rédiger les tests d’acceptation autour du **comportement métier** (préconditions, entrées et postconditions attendues), et non de sélecteurs CSS fragiles ou de coordonnées de pixels. Lier les exigences exécutables aux détails de l’interface entraîne beaucoup de maintenance dès qu’un bouton se déplace.
:::

:::exam-lens Pièges d’examen CTFL v4.0 du chapitre 4.5
- **Prévention et détection des défauts** : les approches collaboratives visent à **prévenir les défauts** par une compréhension commune, contrairement aux techniques axées seulement sur la détection.
- **3C** : **Card**, **Conversation**, **Confirmation**. Les critères d’acceptation correspondent à **Confirmation**.
- **INVEST** : **Independent, Negotiable, Valuable, Estimable, Small, Testable**.
- **Formats d’acceptation** : **orienté scénario** (`Given/When/Then`) ou **orienté règles** (liste ou tableau de correspondance entrées-sorties).
- **Ordre et rigueur ATDD** : atelier de spécification, puis tests **positifs**, **négatifs** et enfin **non fonctionnels**. Aucun doublon et aucun test hors du périmètre de la story utilisateur.
:::
