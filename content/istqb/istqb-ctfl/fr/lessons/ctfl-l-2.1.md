---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: fr
title: "Tester selon les modèles de SDLC : approches test-first et pipelines DevOps"
summary: "Expliquer comment les cycles de vie séquentiels, itératifs et incrémentaux influencent les tests, rappeler les bonnes pratiques universelles du SDLC, distinguer TDD, ATDD et BDD, et évaluer les avantages et risques de DevOps pour les tests."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Software Development Life Cycle (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - software development life cycle
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Continuous Integration (DORA)"
    checked: '2026-12-30'
    expect:
      - continuous integration
      - automated
      - trunk
  - url: https://dora.dev/capabilities/test-automation/
    title: "Test Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - test automation
      - automated tests
      - feedback
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - responding to change
      - customer collaboration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Deux modèles de livraison dans une même fintech, LedgerLink
LedgerLink exploite deux produits très différents. Sa passerelle centrale de règlement des virements est livrée deux fois par an sous une surveillance bancaire stricte, selon un cycle de vie séquentiel avec des jalons de phase. Son application Web de facturation destinée aux clients est déployée plusieurs fois par jour via un pipeline CI/CD. Un directeur de l’ingénierie récemment promu tente d’imposer les mêmes rituels de sprint, calendriers de régression et formulaires d’approbation manuelle aux deux équipes. L’application Web ralentit fortement et l’équipe de règlement s’inquiète de l’absence de jalons réglementaires de sortie. Comprendre comment le choix du SDLC modifie les tests évite ce décalage.
:::

## Comment le SDLC choisi façonne les tests

Un modèle de **cycle de vie de développement logiciel (SDLC)** décrit les étapes, leur ordre et la fréquence des retours utilisés pour transformer des idées en logiciel déployé. Qu’une équipe adopte un **modèle séquentiel** (comme Waterfall ou le modèle en V), un **modèle itératif** (comme le prototypage ou Spiral), ou un **modèle incrémental ou Agile** (comme Scrum ou Kanban), le SDLC choisi influence directement plusieurs aspects des tests :

- **Portée et calendrier des activités de test** : les modèles séquentiels concentrent souvent l’exécution dynamique des tests vers la fin du projet, une fois les phases terminées. Les modèles itératifs et incrémentaux exécutent des activités de test en continu dans chaque cycle court.
- **Niveau de détail de la documentation de test** : les projets à jalons de phase tiennent généralement des plans de test détaillés dès le départ, des matrices de traçabilité et des rapports formels de sortie. Les équipes Agile privilégient une documentation vivante et légère, des critères partagés dans les récits utilisateur et des contrôles exécutables automatisés.
- **Choix des techniques et de l’approche de test** : les livraisons séquentielles à forte exigence d’assurance mettent l’accent sur une conception formelle fondée sur les spécifications et sur des preuves d’audit complètes. Les équipes incrémentales qui évoluent rapidement s’appuient davantage sur des contrôles fondés sur les risques, des tests exploratoires et une protection automatisée contre les régressions.
- **Étendue de l’automatisation des tests** : des livraisons fréquentes rendent une automatisation importante nécessaire pour exécuter les suites de régression en quelques minutes plutôt qu’en plusieurs jours. Un build ponctuel ou rarement modifié peut justifier un investissement moindre.
- **Rôle et responsabilités du testeur** : dans une équipe séquentielle, une équipe de test dédiée travaille souvent dans des phases isolées après un transfert. Dans les équipes Agile et DevOps, les testeurs sont intégrés aux équipes pluridisciplinaires, collaborent sur les exigences et accompagnent les développeurs dans les pratiques de qualité.

| Style de SDLC | Rythme de livraison | Moment de l’exécution dynamique | Documentation habituelle | Stratégie de régression |
|---|---|---|---|---|
| **Séquentiel (Waterfall / modèle en V)** | Phases linéaires, grandes livraisons peu fréquentes | Après l’implémentation de chaque phase ou build correspondant | Plans de test et matrices détaillés, approbations formelles de phase | Régression manuelle ou automatisée planifiée avant une livraison majeure |
| **Itératif** | Cycles répétés qui améliorent le système entier ou un prototype | Dans chaque itération, à mesure que les fonctionnalités évoluent | Documentation de niveau intermédiaire, mise à jour à mesure que les prototypes mûrissent | Suite de régression qui s’étend aux processus stabilisés |
| **Incrémental / Agile (Scrum, Kanban)** | Itérations courtes et fixes qui livrent des incréments prêts à l’emploi | En continu dans chaque sprint, avec chevauchement des niveaux de test | Documentation légère, critères d’acceptation, documents vivants | Régression CI largement automatisée à chaque fusion ou chaque nuit |

## Bonnes pratiques de test communes à tous les SDLC

Malgré les différences de rythme et d’outils, **quatre bonnes pratiques de test s’appliquent à tous les modèles de SDLC**, qu’ils soient séquentiels, Agile ou DevOps :

1. **Toute activité de développement logiciel a une activité de test correspondante**, afin que le contrôle qualité couvre chaque artefact produit, des premières exigences aux paquets de déploiement.
2. **Chaque niveau de test a des objectifs spécifiques à ce niveau**. Par exemple, les tests de composants isolent des fonctions, tandis que les tests d’acceptation vérifient que le produit est prêt pour les utilisateurs métier. Cela évite les angles morts et les répétitions inutiles.
3. **L’analyse et la conception des tests d’un niveau commencent pendant l’activité de développement correspondante**. C’est une application concrète du déplacement des tests vers l’amont : on rédige les conditions de test système pendant la rédaction des spécifications système, et non après la fin du code.
4. **Les testeurs participent aux revues des produits d’activités dès que des brouillons existent**, ce qui permet de détecter les ambiguïtés, les cas limites oubliés et les problèmes de testabilité tant que les changements restent peu coûteux.

:::exam-lens Bonnes pratiques ou choix propres au SDLC
Si une question CTFL demande quelle pratique de test s’applique à **tous les modèles de SDLC**, repérez ces quatre principes universels : activités de test correspondantes, objectifs propres à chaque niveau, analyse et conception précoces alignées sur les activités de développement, et participation précoce des testeurs aux revues de brouillons. Une documentation abondante et les rituels Scrum dépendent du contexte et ne sont pas universels.
:::

## Approches test-first : TDD, ATDD et BDD

Trois approches de développement courantes utilisent les tests pour **piloter** le codage et la conception, au lieu de les traiter comme une activité ajoutée après l’implémentation. Elles illustrent toutes le **principe de test précoce** et le déplacement des tests vers l’amont, car les équipes définissent des attentes exécutables *avant* d’écrire le code de production.

### Développement piloté par les tests (TDD)

Le **TDD** s’applique au niveau du développeur ou du composant, dans une boucle courte rouge, vert, refactorisation :
1. Écrire un petit test automatisé décrivant un comportement souhaité et qui échoue pour le moment (rouge).
2. Écrire juste assez de code de production pour réussir ce test (vert).
3. Refactoriser le code tout en gardant tous les tests réussis.

Le TDD favorise une conception plus propre et modulaire, et produit automatiquement une suite rapide de tests de régression au niveau des composants.

### Développement piloté par les tests d’acceptation (ATDD)

L’**ATDD** réunit développeurs, testeurs et parties prenantes métier, parfois appelés les « trois amigos », *avant* de coder un récit utilisateur. Ensemble, ils dérivent des critères d’acceptation concrets et des tests d’acceptation exécutables qui décrivent le comportement attendu par les utilisateurs réels. Le codage s’appuie sur ces tests partagés, ce qui réduit les malentendus entre les attentes métier et le code livré.

### Développement piloté par le comportement (BDD)

Le **BDD** exprime le comportement souhaité de l’application en **langage naturel simple et structuré**, souvent selon la syntaxe Given/When/Then. Les parties prenantes non techniques, les responsables produit, les testeurs et les développeurs peuvent lire ces descriptions et s’y accorder. Ces scénarios lisibles sont souvent convertis directement en tests d’acceptation automatisés et servent de documentation vivante du comportement système.

| Approche | Niveau principalement visé | Collaborateurs principaux | Premier artefact rédigé | Avantage principal |
|---|---|---|---|---|
| **TDD** | Code et comportement des composants | Développeurs | Test unitaire ou de composant qui échoue | Conception modulaire propre et retour rapide aux développeurs |
| **ATDD** | Récit utilisateur et acceptation | Métier, développement et test | Tests d’acceptation partagés dérivés des critères du récit | Évite les exigences mal comprises avant le codage |
| **BDD** | Comportement système décrit dans le domaine métier | Parties prenantes, produit, développement et test | Scénarios en langage naturel structuré, par exemple Given/When/Then | Compréhension commune en langage courant et documentation vivante |

:::predict L’équipe de facturation de LedgerLink veut que les responsables produit, les analystes de conformité et les ingénieurs s’accordent en langage courant sur les règles d’approbation des factures avant l’écriture du moindre code d’API, puis automatise ces scénarios. Quelle approche test-first convient le mieux ?
**Le développement piloté par le comportement (BDD)**, étroitement lié à la collaboration de l’ATDD. Le BDD utilise explicitement des scénarios en langage naturel que les parties prenantes techniques et non techniques comprennent, et que les outils peuvent automatiser comme contrôles exécutables.
:::

## DevOps et ses effets sur les tests

**DevOps** est une approche organisationnelle et culturelle qui aligne le développement, y compris les tests, et les opérations sur des objectifs de livraison communs. Au lieu de traiter l’assurance qualité et les opérations comme des gardiens distincts intervenant après le codage, DevOps met l’accent sur **l’autonomie des équipes, des boucles de retour rapides, des chaînes d’outils intégrées, l’intégration continue (CI) et la livraison continue (CD)**.

### Avantages de DevOps pour les tests

- **Retour rapide sur la qualité du code** : les builds CI automatisés exécutent des tests unitaires, de composants, d’analyse statique et d’intégration sur chaque commit de la branche principale, et détectent les régressions en quelques minutes.
- **Déplacement renforcé des tests vers l’amont** : les développeurs soumettent du code de meilleure qualité accompagné de contrôles automatisés avant la fusion, ce qui évite qu’un build cassé bloque les collègues.
- **Pipelines automatisés et environnements reproductibles** : l’infrastructure en tant que code et l’automatisation des déploiements réduisent les écarts entre les environnements de test et de production, notamment le classique « ça marche sur ma machine ».
- **Visibilité non fonctionnelle** : les pipelines automatisés exposent en continu les mesures de performance, de sécurité et de fiabilité, au lieu d’attendre une phase de test tardive avant lancement.
- **Moins de risques liés aux régressions répétitives** : exécuter fréquemment des suites de régression automatisées réduit le risque qu’un commit mineur casse des fonctionnalités éprouvées.

### Risques et difficultés de DevOps pour les tests

DevOps n’est pas une solution magique gratuite. CTFL met en évidence des compromis que les équipes doivent gérer explicitement :

- **Coût de mise en place et de maintenance du pipeline** : concevoir, sécuriser et maintenir un pipeline CI/CD fiable exige un investissement d’ingénierie dédié.
- **Exigences liées aux outils d’intégration continue** : les équipes doivent introduire, configurer et maintenir des frameworks de test automatisés, des environnements temporaires et des registres d’artefacts.
- **Effort d’automatisation et instabilité des tests** : des suites rapides et fiables exigent une maintenance rigoureuse. Des tests automatisés mal conçus provoquent de fausses alertes et ralentissent chaque fusion.
- **Les tests manuels restent utiles** : une automatisation importante ne supprime pas le besoin de tests exploratoires manuels, d’évaluation de l’ergonomie ni d’examen de parcours utilisateur complexes, surtout lorsque les exigences évoluent rapidement.

:::warning Un pipeline CI vert ne signifie pas qu’aucun test manuel n’est nécessaire
L’équipe de facturation de LedgerLink célèbre parfois une automatisation complète du pipeline tout en négligeant les sessions exploratoires. Les contrôles automatisés détectent efficacement les régressions connues. Des personnes expérimentées restent nécessaires pour découvrir les frictions inattendues dans les processus, les messages d’erreur confus et les cas limites non scénarisés.
:::

## Adapter la stratégie aux deux produits de LedgerLink

En comprenant comment le SDLC détermine les tests, LedgerLink cesse d’imposer un modèle rigide unique à ses deux produits. Sa passerelle de règlement des virements, livrée deux fois par an, conserve la traçabilité structurée du modèle en V, les rapports formels de fin de phase et les contrôles d’acceptation réglementaires. Elle déplace toutefois plus tôt les revues statiques et l’analyse des tests, dès la rédaction des exigences. De son côté, l’application Web de facturation s’appuie sur TDD, des scénarios BDD, des contrôles de régression automatisés dans CI/CD et des tests exploratoires ciblés dans des incréments courts. Les deux produits appliquent les quatre pratiques de test universelles du SDLC, selon un rythme et un niveau de détail adaptés à leur contexte.
