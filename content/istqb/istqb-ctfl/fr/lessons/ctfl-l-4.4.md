---
id: ctfl-l-4.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.4]
lang: fr
title: "Techniques de test fondées sur l’expérience : prédiction des erreurs, exploration et listes de contrôle"
summary: "Distinguez la prédiction des erreurs et les tests d’attaque par défaut, menez des tests exploratoires structurés avec des chartes et des bilans de session, puis concevez des listes de contrôle concises et utiles qui complètent les tests boîte noire et boîte blanche formels."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Test Analysis]
  - url: https://csrc.nist.gov/glossary/term/defect
    title: "Defect glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [defect]
  - url: https://csrc.nist.gov/glossary/term/penetration_testing
    title: "Penetration testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect: [penetration testing, security]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un défaut absent de toutes les spécifications
Un outil de téléversement de documents réussit tous les tests de classes d’équivalence, de valeurs limites et de branches unitaires. Quelques minutes après le lancement bêta, une testeuse QA expérimentée dépose un PDF vide nommé `Q4 report (final)%.pdf`, perd le Wi-Fi en cours de transfert puis se reconnecte. La barre de progression reste bloquée à 99 % et verrouille le dossier de brouillons de l’utilisateur. Les spécifications formelles mentionnent rarement les réseaux mobiles instables ou les noms de fichier encodés en pourcentage. Les techniques fondées sur l’expérience les ciblent délibérément.
:::

## Vue d’ensemble des techniques fondées sur l’expérience

Les **techniques de test fondées sur l’expérience** mobilisent les connaissances du domaine, l’intuition, les défauts historiques et les capacités d’investigation du testeur pour concevoir et exécuter des tests. Elles ne remplacent pas les techniques boîte noire ou boîte blanche. Elles les **complètent** en révélant des modes de défaillance inattendus que les modèles systématiques et l’analyse du code peuvent ignorer.

| Technique | Mécanisme principal | Niveau de structure | Atout principal | Limite principale |
|---|---|---|---|---|
| **Prédiction des erreurs** | Anticiper les erreurs probables et créer des **tests d’attaque par défaut** ciblés | Faible, ou guidé par des taxonomies de défauts | Détecte vite les pièges classiques et les groupes de défauts déjà observés | Dépend fortement du souvenir des échecs passés |
| **Test exploratoire** | Concevoir, exécuter et évaluer les tests **simultanément** tout en apprenant | Faible à modéré, plus structuré avec des chartes de session | Utile lorsque les spécifications manquent, évoluent vite ou que le délai est court | Reproduction moins facile, dépend des compétences du testeur |
| **Test fondé sur une liste de contrôle** | Suivre une liste organisée de conditions ou questions tirées de l’expérience | Modéré | Fournit des consignes répétables sans scripts détaillés longs à préparer | Risque de vieillissement, d’enflure ou de profondeur inégale si les éléments sont vagues |

## Prédiction des erreurs et tests d’attaque par défaut (FL-4.4.1)

La **prédiction des erreurs** anticipe les endroits où les erreurs, défauts et défaillances sont les plus probables, à partir de trois sources de connaissances :

1. **Le comportement passé de l’application** : zones sujettes aux régressions répétées ou modules hérités fragiles.
2. **Les erreurs fréquentes des développeurs** : boucles décalées d’une unité, déréférencement de valeur nulle, hypothèses de fuseau horaire, contrôles d’autorisation oubliés.
3. **Les défauts observés dans des applications similaires** : incidents du secteur, particularités des navigateurs, nouvelles tentatives de webhook de paiement, courses concurrentes d’écriture.

### Catégories courantes de tests d’attaque par défaut

Le syllabus CTFL v4.0 met en avant six catégories récurrentes :

| Catégorie | Exemples classiques à vérifier |
|---|---|
| **Entrées** | Entrée valide rejetée à tort, chaîne vide, paramètre requis absent, Unicode ou emoji inattendu, espaces au début ou à la fin |
| **Sorties** | Arrondi décimal tronqué, encodage de caractères incorrect, date au mauvais format local, résumé en cache périmé |
| **Logique** | Branche `else` ou cas par défaut absent, condition booléenne inversée, mauvais opérateur (`&&` au lieu de `||`), vérification d’état omise |
| **Calculs** | Division par zéro, dépassement d’entier, dérive de précision flottante (`0.1 + 0.2`), opérande incorrect dans une formule de taxe |
| **Interfaces** | Nombre ou type de paramètres incompatible, arguments inversés, jeton d’API expiré, gestion inadéquate d’un HTTP `429` ou d’un délai d’attente |
| **Données** | Valeur par défaut non initialisée, clé primaire dupliquée, clé étrangère orpheline, migration corrompue de null à zéro |

### Structurer la prédiction avec des tests d’attaque

Les **tests d’attaque par défaut** rendent l’intuition ponctuelle répétable. Les testeurs créent ou adoptent une **liste écrite d’erreurs, défauts et défaillances plausibles**, fondée sur :

- l’expérience de test personnelle et collective ;
- les suivis de défauts et analyses d’incidents de production ;
- les connaissances publiques sur les défaillances courantes, par exemple les pratiques de sécurité OWASP pendant les tests d’intrusion et les revues de sécurité.

Pour chaque élément, le testeur conçoit des cas ciblés qui tentent de provoquer l’erreur ou de révéler la défaillance associée. Par exemple, un test d’attaque sur un sélecteur de date vérifie systématiquement le 29 février d’années bissextiles et non bissextiles, les heures manquantes lors du passage à l’heure d’été et les retours à minuit UTC.

:::predict Une équipe constate régulièrement des défauts de cache de navigateur périmé après les déploiements. Comment transformer cet historique en test d’attaque ?
Ajoutez un contrôle concret d’invalidation du cache à la liste de l’équipe, par exemple : *« Charger l’application avant le déploiement, déployer une modification incompatible de la charge utile d’API, puis envoyer le formulaire sans actualiser complètement la page. »* Répétez ce test à chaque version importante afin de convertir l’expérience passée en prévention structurée.
:::

## Tests exploratoires et tests fondés sur des sessions (FL-4.4.2)

Lors d’un **test exploratoire**, le testeur **conçoit, exécute et évalue simultanément les tests** tout en découvrant le comportement du logiciel. Au lieu de suivre un script figé, chaque observation guide l’expérience suivante. Après avoir remarqué qu’un aperçu de grand CSV tourne lentement, un testeur peut tenter d’annuler le transfert ou d’ouvrir un second onglet sur le même enregistrement.

Le test exploratoire est particulièrement utile lorsque :

- les spécifications sont **absentes, incomplètes ou changent rapidement** ;
- les tests doivent être menés sous une **forte contrainte de temps** ;
- l’équipe veut **compléter les suites scriptées** par une investigation humaine nouvelle.

Son efficacité dépend de testeurs **expérimentés**, qui associent connaissances du domaine, analyse, curiosité et créativité. Ils peuvent appliquer des techniques formelles pendant l’exploration, par exemple en repérant un champ entier et en vérifiant ses limites.

### Structurer l’exploration avec des tests fondés sur des sessions

Une exploration sans cadre peut perdre son objectif et laisser les parties prenantes dans le doute sur la couverture obtenue. Les **tests fondés sur des sessions** ajoutent une structure légère sans limiter l’adaptation :

1. **Charte de test** : mission concise définissant des **objectifs de test** clairs, traités comme des conditions de test de haut niveau.
2. **Durée limitée** : durée fixe, généralement de 45 à 90 minutes, pour protéger le temps de concentration.
3. **Fiche de session** : notes légères sur les étapes explorées, éléments de couverture exercés, questions ouvertes, défauts trouvés et répartition du temps.
4. **Bilan** : courte discussion après la session où le testeur présente les résultats, les risques et les idées de suivi aux parties prenantes, comme les développeurs ou le responsable produit.

| Élément de charte | Exemple concret (module de coupon au paiement) |
|---|---|
| **Cible / périmètre** | Champ de code promotionnel et recalcul du sous-total du panier sur le Web mobile |
| **Ressources / outils** | Deux comptes de test (invité, membre), codes expirés, valides et cumulables, limitation du réseau |
| **Mission / objectif** | Repérer les erreurs d’arrondi, doubles envois et messages de refus imprécis lors de l’ajout ou du retrait d’un coupon |
| **Durée** | 60 minutes, plus 10 minutes de bilan avec le développeur du paiement |

Les sessions rendent les progrès visibles aux responsables tout en laissant les testeurs poursuivre une anomalie dès qu’elle apparaît.

:::warning Ne confondez pas test exploratoire et clics au hasard
Les clics au hasard n’ont ni charte, ni boucle d’apprentissage, ni notes, ni bilan. Un **test exploratoire** efficace est une investigation disciplinée, fondée sur des hypothèses, guidée par un objectif clair et accompagnée de découvertes consignées.
:::

## Tests fondés sur des listes de contrôle (FL-4.4.3)

Dans les **tests fondés sur des listes de contrôle**, les testeurs conçoivent, mettent en œuvre et exécutent des tests couvrant des **conditions de test tirées d’une liste**. Ces listes condensent l’expérience sur les besoins des utilisateurs, les éléments qui cassent souvent ou les heuristiques de qualité applicables à des fonctionnalités similaires, comme l’utilisabilité ou l’accessibilité.

Les listes s’appliquent aux tests **fonctionnels** et **non fonctionnels** :

- **Validation de formulaire** : *« La suppression des espaces conserve-t-elle les entrées valides ? Les messages d’erreur sont-ils accessibles au clavier ? »*
- **Sécurité avant livraison** : *« Chaque point de terminaison authentifié renvoie-t-il `403` lorsqu’il accède à l’identifiant d’une ressource d’un autre client ? »*
- **Utilisabilité** : *« L’interface indique-t-elle clairement comment récupérer après l’échec d’une action destructive ? »*

### Règles pour rédiger une liste efficace

Une bonne liste suit quelques principes éditoriaux :

- **Formulez des questions directes** vérifiables indépendamment et sans ambiguïté. Évitez les rappels vagues comme *« Tester la sécurité »*.
- **Excluez les contrôles automatisés** : ne mobilisez pas l’attention humaine sur des règles que CI, les linters ou les tests automatisés appliquent déjà de façon fiable.
- **Excluez les critères d’entrée et de sortie** : placez les conditions de préparation dans les plans de test, pas dans les listes de conditions à tester.
- **Gardez les éléments concis et actuels** : retirez ceux qui ne détectent plus de défauts une fois l’habitude acquise et ajoutez les défauts graves récemment découverts.
- **Évitez l’enflure** : les listes trop longues fatiguent et incitent à survoler. Séparez-les par fonctionnalité ou niveau de risque.

### Compromis entre variabilité et répétabilité

Quand les cas de test détaillés n’existent pas, les listes donnent des repères et une cohérence de base. Toutefois, les listes de haut niveau laissent place à l’interprétation : deux testeurs peuvent essayer des entrées ou parcours différents pour un même élément, comme *« Vérifier le comportement sans données »*.

- **Avantage** : la diversité des explorations peut offrir à l’équipe une **couverture globale plus large des défauts**.
- **Inconvénient** : la **répétabilité diminue**, et les exécutions sont moins comparables étape par étape entre versions.

Si la conformité légale ou les exigences d’audit demandent une exécution identique à chaque étape, associez les listes à des cas de test formels et scriptés.

:::exam-lens Reconnaître les techniques fondées sur l’expérience dans CTFL v4.0 FL-4.4
- **Conception, exécution et évaluation simultanées** : **test exploratoire**.
- **Durée limitée, charte, fiche de session et bilan** : **test fondé sur des sessions**.
- **Anticipation d’erreurs ou défauts courants et liste organisée** : **prédiction des erreurs / tests d’attaque par défaut**.
- **Questions directement vérifiables, mises à jour régulières, sans contrôles automatisés ni critères d’entrée-sortie, couverture plus variable** : **test fondé sur une liste de contrôle**.
- Aucune de ces techniques ne remplace les méthodes boîte noire ou boîte blanche dans les contextes réglementés. Elles les complètent et sont particulièrement utiles lorsque les spécifications manquent ou que les délais sont serrés.
:::
