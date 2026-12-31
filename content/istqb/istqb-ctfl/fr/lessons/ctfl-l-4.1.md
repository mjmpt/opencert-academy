---
id: ctfl-l-4.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.1]
lang: fr
title: "Vue d’ensemble des techniques de test : catégories boîte noire, boîte blanche et fondées sur l’expérience"
summary: "Comprenez comment les techniques de test systématiques guident l’analyse et la conception des tests, distinguez les catégories boîte noire, boîte blanche et fondées sur l’expérience, et choisissez la bonne combinaison selon le contexte du projet."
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
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Tester un simulateur de prêt immobilier, au hasard ou avec méthode
Une équipe fintech lance un simulateur de capacité d’emprunt qui prend en compte le revenu du demandeur, son score de crédit, le pourcentage d’apport, la durée du prêt et le type de bien. Tester toutes les combinaisons numériques est mathématiquement impossible. Quelques clics improvisés couvrent des parcours simples et ratent un cas limite où un prêt sans apport destiné aux anciens combattants se heurte au seuil maximal du ratio dette/revenu. Les techniques de test systématiques remplacent les suppositions par un ensemble concis et justifiable de cas de test associés à des éléments de couverture mesurables.
:::

## Pourquoi utiliser des techniques de test systématiques

Les tests exhaustifs sont impossibles pour les logiciels non triviaux. Les techniques de test aident à résoudre deux problèmes essentiels de manière disciplinée et reproductible :

- **Analyse de test ("quoi tester")** : extraire des **conditions de test** vérifiables et définir des **éléments de couverture** explicites à partir de la base de test ou de la conception interne.
- **Conception de test ("comment tester")** : sélectionner des **données de test** concrètes et composer un ensemble relativement petit, mais suffisant, de **cas de test** qui exercent ces éléments de couverture.

Au lieu d’inventer cinquante scénarios aléatoires qui vérifient tous la même règle en laissant une autre branche intacte, une technique structurée élimine les répétitions et fournit une mesure claire pour décider de l’arrêt : la **couverture**, soit le pourcentage des éléments de couverture identifiés qu’exerce une suite de tests.

La norme **ISO/IEC/IEEE 29119-4** répertorie les techniques formelles de test logiciel utilisées dans le secteur. Le syllabus CTFL v4.0 classe les techniques fondamentales en trois catégories complémentaires : **boîte noire**, **boîte blanche** et **fondées sur l’expérience**. Il présente ensuite des approches collaboratives visant à prévenir les défauts avant l’écriture du code.

## Comparaison des trois catégories de techniques de test (FL-4.1.1)

Chaque catégorie considère l’objet de test sous un angle différent, s’appuie sur des artefacts distincts et révèle des types de défauts différents.

| Caractéristique | Boîte noire (fondée sur la spécification) | Boîte blanche (fondée sur la structure) | Fondée sur l’expérience |
|---|---|---|---|
| **Base principale** | Comportement externe spécifié (exigences, récits utilisateur, spécifications d’API, modèles) | Structure et traitement internes (code source, flux de contrôle, architecture) | Connaissances du testeur, intuition métier, défauts historiques et capacité d’investigation |
| **Référence à l’implémentation interne ?** | Non | Oui | Pas nécessairement ; des indices externes ou internes peuvent être examinés |
| **Moment où les tests peuvent être créés** | Dès que les spécifications ou exigences existent, tôt dans le SDLC | Après la rédaction de la conception interne ou du code source | À tout moment, particulièrement utile avec des délais serrés ou une documentation limitée |
| **Résistance à la refactorisation** | Élevée ; les tests restent valides si le code change sans modifier le comportement requis | Plus faible ; une restructuration interne ou une modification des branches exige souvent de mettre les tests à jour | Moyenne ; elle dépend de l’adaptation humaine et de l’apprentissage continu tiré des défauts |
| **Mesure objective de la couverture ?** | Oui (partitions, limites, règles de décision, états et transitions) | Oui (instructions, branches, chemins) | Limitée (éléments de listes de contrôle, réalisation de charte, notes de couverture de session) |
| **Angle mort** | Branches défensives non implémentées ou non documentées et code mort | Défauts d’omission (exigences que les développeurs ont oublié de coder) | Forte dépendance aux compétences individuelles, répétition à l’identique difficile |
| **Techniques CTFL v4.0** | Partition d’équivalence, analyse des valeurs limites, tables de décision, transitions d’état | Test des instructions, test des branches | Prédiction des erreurs, test exploratoire, test fondé sur des listes de contrôle |

### Techniques de test boîte noire (fondées sur la spécification)

Les techniques boîte noire dérivent les tests du **comportement spécifié** de l’objet de test, sans examiner son code ni son architecture interne. Comme les tests dépendent seulement des entrées, des préconditions et des résultats externes attendus, ils restent utiles même si les développeurs réécrivent entièrement l’implémentation. Par exemple, remplacer un ancien module de tarification Python par un service compilé en Rust ne rend pas caducs les tests de partitions d’équivalence, de valeurs limites et de tables de décision, tant que les règles tarifaires métier restent les mêmes.

Une spécification claire suffit pour concevoir les tests boîte noire. Les équipes peuvent donc les préparer tôt dans le SDLC, avant même le début du codage. Cela favorise directement les pratiques shift-left et le développement piloté par les tests.

### Techniques de test boîte blanche (fondées sur la structure)

Les techniques boîte blanche dérivent les tests de l’analyse de la **structure et du traitement internes** de l’objet de test. Il peut s’agir des graphes de flux de contrôle dans les fonctions, des branches conditionnelles, des boucles et des flux de données internes. Comme ces techniques exigent de connaître la structure logicielle, les tests ne peuvent être conçus qu’une fois la conception ou l’implémentation disponible.

Leur principal avantage est de mesurer ce qui a réellement été construit : les contrôles de couverture boîte blanche révèlent des branches mortes, des gestionnaires de repli peu visibles et des chemins d’erreur non exercés, même si les exigences sont vagues ou obsolètes. Leur angle mort associé concerne les **défauts d’omission**. Si un développeur oublie entièrement une remise de fidélité requise, une couverture de branches de 100 % du code existant reste verte, puisque le code manquant ne peut pas être mesuré.

### Techniques de test fondées sur l’expérience

Les techniques fondées sur l’expérience mobilisent les **connaissances, l’intuition et la reconnaissance de motifs** des testeurs expérimentés. Ceux-ci s’appuient sur le comportement passé de l’application, les erreurs courantes dans un langage donné et les modes de défaillance observés dans des systèmes similaires.

Leur efficacité dépendant beaucoup de l’expertise du testeur, ces techniques sont moins reproductibles que les méthodes formelles boîte noire ou boîte blanche. Elles révèlent néanmoins des défauts subtils et inattendus que les modèles formels ignorent, par exemple des caractères Unicode inhabituels, des courses critiques après un double-clic, une corruption après l’utilisation du bouton Retour du navigateur ou un message d’erreur confus. Elles **complètent** les tests fondés sur la spécification et sur la structure, sans les remplacer.

:::predict Un microservice de paiement est refactorisé : des boucles imbriquées sont remplacées par une bibliothèque de traitement en flux, tandis que le contrat d’API reste identique. Quelle catégorie de tests existants reste directement utilisable sans réécriture ?
Les **tests boîte noire** restent directement utilisables, car ils dépendent du comportement externe spécifié et non de l’implémentation interne. En revanche, les tests boîte blanche étroitement liés à la structure du code ou à des fonctions privées simulées nécessitent souvent des mises à jour après la refactorisation. Il faut également mesurer de nouveau la couverture sur le nouveau flux de contrôle.
:::

## Choisir et combiner les techniques selon le contexte

Aucune technique ne convient à tous les risques ou artefacts. Les testeurs expérimentés combinent les techniques selon les informations disponibles, les risques dominants et l’étape de livraison.

| Scénario de projet | Catégorie principale adaptée | Technique(s) complémentaire(s) | Pourquoi cette combinaison fonctionne |
|---|---|---|---|
| Moteur de remises à la caisse bien documenté | **Boîte noire** (tables de décision, partition d’équivalence, analyse des valeurs limites) | **Boîte blanche** (couverture de branches) et **prédiction des erreurs** | Les règles de décision couvrent les combinaisons, l’analyse des valeurs limites détecte les seuils décalés, la couverture de branches expose le code défensif caché et la prédiction des erreurs cible les coupons périmés |
| Bibliothèque utilitaire héritée, documentation obsolète, nombreuses branches | **Boîte blanche** (tests des instructions et des branches) | **Test exploratoire** | La boîte blanche établit une base objective sur les chemins réels du code ; le test exploratoire examine des usages réalistes |
| Nouveau prototype d’interface grand public, délai serré et spécifications réduites | **Fondée sur l’expérience** (exploration et listes de contrôle) | **Boîte noire** légère (partitions d’équivalence sur les formulaires essentiels) | Apprendre et tester en parallèle fait ressortir les problèmes majeurs d’ergonomie et de flux sans attendre une documentation fournie |
| Contrôleur d’état d’un dispositif médical critique pour la sécurité | **Boîte noire** (test de transition d’état, toutes les transitions) | **Boîte blanche** (couverture rigoureuse des branches et chemins) | Vérifie les séquences d’état requises, contrôle les transitions invalides en sécurité et confirme qu’aucune logique de sécurité ne reste inexercée |
| Validateur d’entrées d’une API REST à fort volume | **Boîte noire** (partition d’équivalence et analyse des valeurs limites à 3 valeurs) | **Tests d’attaque par injection et charges excessives** | Les tests systématiques des plages vérifient le contrat tandis que les attaques éprouvent la résilience de sécurité |

### Facteurs qui orientent le choix des techniques

Pour décider du temps à consacrer à chaque catégorie dans un projet réel, évaluez ces facteurs pratiques :

- **Type et criticité du composant** : les fonctions réglementées, financières et critiques pour la sécurité exigent des modèles boîte noire rigoureux associés à des objectifs de couverture boîte blanche mesurables.
- **Qualité et disponibilité de la base de test** : des spécifications complètes et sans ambiguïté permettent les tables de décision, les modèles d’état et l’analyse des valeurs limites. Des spécifications lacunaires favorisent l’exploration, les listes de contrôle et les ateliers collaboratifs.
- **Accès au code source et à la conception** : les binaires propriétaires d’un fournisseur limitent l’équipe aux approches boîte noire et fondées sur l’expérience ; le code interne permet d’utiliser des outils de couverture boîte blanche.
- **Connaissances et compétences de l’équipe** : la modélisation formelle demande une formation, tandis que le test exploratoire s’appuie sur une bonne connaissance métier, la curiosité et l’analyse.
- **Étape du SDLC et pression temporelle** : la planification précoce favorise la conception boîte noire ; les tests unitaires favorisent les contrôles boîte blanche ; des fenêtres de livraison courtes appellent des listes de contrôle priorisées par le risque et des chartes exploratoires limitées dans le temps.
- **Types de défauts probables** : les erreurs de décalage d’une unité orientent vers l’analyse des valeurs limites ; les combinaisons métier complexes vers les tables de décision ; les défauts de flux de vie vers les transitions d’état ; les oublis de reprise après erreur vers la couverture des branches et les tests d’attaque.

:::warning Une couverture élevée dans une catégorie ne prouve pas que le risque est faible
Atteindre 100 % de couverture des partitions d’équivalence signifie que chaque classe d’entrée a été échantillonnée une fois. Cela ne dit rien sur la précision aux limites, les interactions entre paramètres ni les chemins internes cachés. De même, une couverture de branches de 100 % ne garantit pas que les exigences sont complètes. Combinez les catégories pour que chacune compense les angles morts des autres.
:::

:::exam-lens Distinctions fondamentales pour CTFL v4.0 FL-4.1.1
- **Boîte noire = fondée sur la spécification** : s’appuie sur le *comportement spécifié*, indépendamment de l’*implémentation interne*. Résiste à la refactorisation si le comportement ne change pas.
- **Boîte blanche = fondée sur la structure** : s’appuie sur la *structure et le traitement internes*. Exige que la conception ou le code existe. Ne révèle pas automatiquement les exigences manquantes (défauts d’omission).
- **Fondée sur l’expérience** : dépend fortement des *connaissances et compétences du testeur*. Elle **complète** toujours les techniques boîte noire et boîte blanche, sans remplacer entièrement les besoins de couverture réglementaire.
- **Analyse de test et conception de test** : l’analyse répond à **quoi tester** (conditions de test) ; la conception répond à **comment tester** (cas, données et éléments de couverture).
:::

## Réunir les trois angles sur une même fonctionnalité

Reprenons le simulateur de prêt immobilier du scénario initial. Appliquer les trois catégories produit une suite concise et utile, plutôt que des centaines de clics improvisés :

1. **Boîte noire** : partitionner le revenu du demandeur, le score de crédit et la durée du prêt (partition d’équivalence) ; tester les seuils exacts, par exemple un score de crédit de 619/620/621 (analyse des valeurs limites) ; croiser le type de bien et les règles d’admissibilité de l’apport dans une table de décision.
2. **Boîte blanche** : exécuter un outil de couverture sur le module d’amortissement pendant les tests unitaires pour vérifier chaque branche, y compris le traitement du taux d’intérêt nul et les ajustements de séquestre lors des années bissextiles.
3. **Fondée sur l’expérience** : mener une session exploratoire de 45 minutes sur l’actualisation du navigateur en cours de demande, le collage de symboles monétaires, les virgules décimales internationales et les taux d’intérêt périmés en cache.

Chaque couche révèle des défauts que les deux autres laissent passer. Le temps de test limité produit ainsi une confiance plus large et mesurable.
