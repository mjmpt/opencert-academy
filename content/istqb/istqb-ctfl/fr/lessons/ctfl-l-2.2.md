---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: fr
title: "Niveaux et types de test, tests de confirmation et de régression"
summary: "Distinguer les cinq niveaux de test CTFL v4.0.1, classer les quatre types de test principaux à différents niveaux et différencier le test de confirmation du test de régression dans les processus réels de CI et de livraison."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect:
      - unit test
      - integration test
      - system test
      - regression
      - hermetic
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Panne pendant les fêtes chez PeakGear Commerce
PeakGear Commerce met à jour son microservice de réservation des stocks avant les soldes d’hiver. Tous les tests unitaires des développeurs réussissent, mais pendant les tests de charge, la vitrine perd 12 % des commandes lorsqu’elle communique avec l’API du progiciel externe de l’entrepôt. Les responsables se demandent pourquoi les tests ont « réussi » si le contrat d’API externe est cassé, si les tests de performance relèvent des tests unitaires ou système, et pourquoi l’équipe relance les anciennes vérifications du paiement après avoir corrigé une seule ligne. Distinguer **niveaux de test**, **types de test**, **tests de confirmation** et **tests de régression** clarifie la situation.
:::

## Les cinq niveaux de test CTFL v4.0.1

Les **niveaux de test** regroupent des activités de test gérées ensemble. Chaque niveau possède des attributs distincts afin d’éviter les lacunes et les répétitions inutiles : **objet de test, objectifs, base de test, défauts ou défaillances typiques, approche et responsabilités**. Les niveaux peuvent se **chevaucher dans le temps**. Par exemple, les tests de composants et la planification des tests d’acceptation peuvent avancer simultanément dans des sprints Agile.

CTFL v4.0.1 définit **cinq niveaux distincts**, en séparant les tests d’intégration de composants des tests d’intégration système :

| Niveau de test | Objet de test | Objectif principal | Base de test typique | Responsable habituel |
|---|---|---|---|---|
| **1. Test de composants** *(test unitaire)* | Modules, classes ou fonctions isolés | Vérifier logique interne, calculs et gestion des erreurs, et détecter tôt les défauts | Conception détaillée, code, spécifications de composants et modèles de données | Développeurs, généralement avec des frameworks et harnais unitaires |
| **2. Test d’intégration de composants** | Interfaces et interactions entre composants internes | Trouver les incompatibilités d’interface, erreurs de format et défauts d’ordre d’appel avec des stratégies descendantes, ascendantes ou globales | Conception logicielle ou système, diagrammes de séquence, contrats d’API internes | Développeurs, souvent avec des mocks ou stubs des composants voisins |
| **3. Test système** | Système ou produit complet et intégré | Valider le comportement global de bout en bout, les parcours fonctionnels et les qualités non fonctionnelles dans un environnement représentatif | Spécifications système, récits utilisateur, analyse des risques, architecture | Équipe de test indépendante ou QA intégrée, qui peut simuler des sous-systèmes externes |
| **4. Test d’intégration système** | Interfaces entre le système testé et des systèmes ou services **externes** | Vérifier l’échange réel de données, l’authentification, les nouvelles tentatives et délais d’attente avec des ERP, passerelles de paiement ou API partenaires | Spécifications d’interface, schémas OpenAPI ou de messages, SLA, protocoles réseau | Équipe de test ou spécialistes de l’intégration dans un environnement proche de la production |
| **5. Test d’acceptation** | Système complet vu sous l’angle utilisateur, métier ou opérationnel | Valider l’aptitude au déploiement et donner confiance aux parties prenantes que les besoins sont satisfaits | Processus métier, besoins utilisateur, contrats, réglementation, procédures opérationnelles | Utilisateurs prévus, responsables produit, opérations, clients ou régulateurs |

### Formes de test d’acceptation

CTFL v4.0.1 présente six formes courantes de test d’acceptation selon les personnes qui valident l’aptitude :

- **Test d’acceptation utilisateur (UAT)** : des utilisateurs métier réels ou représentatifs vérifient que les tâches quotidiennes répondent aux besoins opérationnels.
- **Test d’acceptation opérationnelle (OAT)** : les équipes d’exploitation ou SRE vérifient sauvegardes, reprise après sinistre, basculement, alertes de supervision, tâches de maintenance et correctifs de sécurité.
- **Test d’acceptation contractuelle** : vérifie que les livrables respectent les critères explicites inscrits dans un contrat fournisseur-client.
- **Test d’acceptation réglementaire** : démontre le respect de règles légales, sectorielles ou de sécurité, par exemple HIPAA, PCI DSS ou des règles aéronautiques.
- **Test alpha** : effectué par des utilisateurs potentiels ou existants, ou par un groupe indépendant, dans l’organisation du développeur avant la diffusion large.
- **Test bêta** : effectué par des clients ou utilisateurs externes dans leurs propres lieux et conditions réelles.

:::exam-lens Intégration de composants ou intégration système
Repérez la **frontière** décrite dans la question. Tester les appels entre deux classes internes de PeakGear (`OrderService` -> `DiscountCalculator`) est un **test d’intégration de composants**. Tester les appels entre la plateforme commerciale achevée de PeakGear et un progiciel externe d’entrepôt ou un prestataire de paiement est un **test d’intégration système**.
:::

## Les quatre types de test principaux et leurs niveaux

Les **niveaux de test** indiquent *où et à quelle portée* on teste. Les **types de test** regroupent les activités visant des **caractéristiques de qualité** particulières. La plupart des types s’appliquent à **chaque niveau**, même si certains sont plus visibles à un niveau précis, comme l’utilisabilité au niveau système ou acceptation.

CTFL v4.0.1 couvre quatre types principaux :

1. **Test fonctionnel** : évalue *ce que* le logiciel doit faire. Ses objectifs incluent l’exhaustivité, la correction et l’adéquation fonctionnelles. Par exemple, vérifier que PeakGear calcule correctement les taxes de vente selon l’État et bloque les quantités négatives.
2. **Test non fonctionnel** : évalue *la qualité avec laquelle* le logiciel fonctionne dans des conditions réalistes, et non seulement l’existence d’une fonction. Cela inclut l’efficacité des performances, la fiabilité, la sécurité, l’utilisabilité, la compatibilité, la maintenabilité et la portabilité, souvent associées aux caractéristiques ISO/IEC 25010. Vérifier la capacité à servir 5 000 acheteurs simultanés pendant les fêtes est un test non fonctionnel.
3. **Test boîte noire** : test fondé sur les spécifications, dérivé de la documentation **externe** comme les exigences, récits utilisateur, spécifications d’API et parcours utilisateur, **sans examiner la structure interne ou le code source**. Une refactorisation interne ne change pas les attentes boîte noire si les contrats externes restent identiques.
4. **Test boîte blanche** : test fondé sur la structure, dérivé de détails **internes** tels que branches du code, graphes de flux, schémas de base de données ou architecture. Mesurer si les tests unitaires couvrent chaque branche `if/else` de `DiscountCalculator` relève de la boîte blanche.

### Combiner les niveaux et les types dans une matrice

Ne considérez pas les types et les niveaux comme des catégories mutuellement exclusives. Ils forment une **grille** :

| Niveau | Exemple fonctionnel | Exemple non fonctionnel | Exemple boîte noire | Exemple boîte blanche |
|---|---|---|---|---|
| **Composant** | Le calculateur de taxe renvoie 8 % pour un code postal donné | Microbenchmark vérifiant qu’une boucle s’exécute en moins de 1 ms | Valeurs limites données dans la documentation de fonction | Couverture de 100 % des branches de la logique fiscale |
| **Système** | Un acheteur termine le paiement avec une carte enregistrée | Test de charge soutenant 5 000 RPS sous 300 ms au 95e centile | Scénario de paiement de bout en bout dérivé d’un récit utilisateur | Journaux confirmant l’activation du circuit breaker de nouvelle tentative |
| **Acceptation** | Un responsable d’entrepôt approuve un retour en lot | Audit d’accessibilité compatible avec lecteur d’écran réussi selon WCAG | Liste de contrôle métier exécutée par les utilisateurs UAT | Rare, se concentre généralement sur la valeur externe |

:::predict Un développeur examine les blocs `catch` d’une fonction interne de nouvelle tentative de paiement et écrit des tests pour déclencher chaque branche de gestion d’erreur afin que la latence reste inférieure à 50 ms en cas de délai d’attente. Quels niveau et types de test s’appliquent ?
**Test de composants**, car une seule fonction est isolée. Il combine le **test boîte blanche**, dérivé des branches internes `catch`, et le **test non fonctionnel**, qui vérifie le budget de latence ou d’efficacité des performances, ainsi que le comportement fonctionnel de gestion des erreurs.
:::

## Test de confirmation et test de régression

Lorsqu’une modification de code est intégrée, pour corriger un défaut ou ajouter une fonctionnalité, deux contrôles distincts protègent la qualité de livraison :

| Dimension | Test de confirmation *(nouveau test)* | Test de régression |
|---|---|---|
| **But principal** | Confirmer que le **défaut initial a bien été corrigé** | Vérifier que la modification n’a **pas cassé des parties inchangées** du logiciel ou des systèmes connectés |
| **Tests exécutés** | Le ou les tests qui **échouaient auparavant**, avec de nouveaux tests reproduisant le bogue si nécessaire | Tests auparavant réussis couvrant les zones touchées, dépendances partagées et parcours critiques |
| **Portée** | Étroitement ciblée sur le défaut résolu | Plus large : composant modifié, modules voisins et parfois systèmes externes liés |
| **Utilité de l’automatisation** | Utile si le bogue est reproductible dans un script, mais une exécution manuelle peut suffire pour vérifier | **Excellent candidat à l’automatisation** : les suites se répètent et s’enrichissent au fil des versions |
| **Rôle de l’analyse d’impact** | Généralement inutile puisque le défaut ciblé est connu | Essentielle pour choisir un sous-ensemble pertinent si la suite complète est trop lente à chaque commit |

Chez PeakGear Commerce, corriger la perte de réservations ERP déclenche les **deux** types :
1. **Test de confirmation** : relancer le scénario exact de délai d’attente ERP qui faisait perdre 12 % des commandes et vérifier qu’aucune commande ne disparaît.
2. **Test de régression** : exécuter la suite automatisée plus large sur les totaux de panier, cumuls de promotions, captures de paiement, reçus par e-mail et réapprovisionnement des stocks, pour vérifier que le correctif n’a pas créé de réservations en double ni ralenti le paiement.

:::warning Garder en tête le principe 5 avec les suites de régression qui grandissent
Les suites de régression s’étoffent naturellement à chaque livraison. Exécuter manuellement chaque test devient vite trop coûteux. Automatisez les tests de régression stables et utiles dans CI/CD, surtout avec DevOps, puis utilisez **l’analyse d’impact** et la priorisation des risques pour approfondir les vérifications là où les changements récents peuvent avoir un grand rayon d’impact.
:::

:::exam-lens Attention au terme « re-tester »
CTFL emploie le **test de confirmation**, parfois appelé simplement re-test, pour vérifier strictement qu’un *défaut connu a été corrigé*. Vérifier que *d’autres fonctionnalités fonctionnent toujours* après la correction est toujours un **test de régression**. Si une question décrit le lancement d’une suite après une mise à jour de système d’exploitation ou d’environnement pour détecter les effets secondaires, il s’agit d’un **test de régression**, qui fait aussi partie des tests de maintenance.
:::

## Aligner niveaux, types et tests de modification

Un vocabulaire précis résout rapidement la confusion de PeakGear : les tests unitaires isolent la logique et peuvent viser les branches internes ; les tests d’intégration système protègent explicitement le contrat de l’ERP externe ; les tests de charge non fonctionnels mesurent la capacité aux heures de pointe ; les tests d’acceptation confirment la préparation opérationnelle réelle ; et les pipelines CI exécutent automatiquement les tests de confirmation et de régression à chaque correctif.
