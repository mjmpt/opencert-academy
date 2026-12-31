---
id: ctfl-l-5.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.4, ctfl-5.5]
lang: fr
title: "Gestion de configuration des éléments de test et processus de gestion des défauts"
summary: "Utiliser références, contrôle de version et traçabilité pour maintenir la cohérence des éléments de test, puis rédiger des rapports de défaut complets et reproductibles et les gérer dans un processus de triage clair."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "NIST CSRC Glossary: Configuration Management"
    checked: '2026-12-30'
    expect: [configuration management, control]
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "NIST CSRC Glossary: Traceability"
    checked: '2026-12-30'
    expect: [traceability, requirements]
  - url: https://git-scm.com/book/en/v2/Getting-Started-About-Version-Control
    title: "Pro Git: About Version Control"
    checked: '2026-12-30'
    expect: [version control, revision]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Défaillance fantôme sur le portail de résultats d’un laboratoire hospitalier
Une testeuse d’intégration exécute une suite de régression sur la compilation `v4.2.1-rc3` et constate que les rapports PDF de laboratoire ont perdu leur colonne d’intervalles de référence. Elle ouvre vite un ticket « PDF cassé, priorité élevée » sans identifiant de compilation, version de navigateur, ID de commande d’exemple ni étapes de reproduction. Le développeur affecté récupère la dernière branche `main` (`v4.2.2-dev`), consulte le PDF d’un autre patient, voit la colonne et marque le ticket « Impossible à reproduire ». Deux jours plus tard, l’hôpital rejette la version candidate après que des médecins ont signalé l’absence de la colonne sur des données proches de la production. La **gestion de configuration** et la **gestion des défauts** ont échoué dans le même incident.
:::

## Contribution de la gestion de configuration aux tests

La **gestion de configuration (CM)** identifie, contrôle et suit les produits de travail pendant le développement et les tests (FL-5.4.1, K2). En test, ces produits sont les **éléments de configuration** : plans et stratégies de test, conditions et cas de test, scripts, jeux de données, résultats, journaux, rapports et composants logiciels testés, souvent appelés **éléments de test**.

Les ressources complexes, comme un environnement complet de test de préproduction, sont également suivies comme des éléments composites. La CM consigne chaque composant (version du moteur de base, empreinte d’image de conteneur, correctifs OS, valeurs des indicateurs de fonctionnalité, version du service simulé), leurs versions exactes et leurs relations.

Lorsqu’un élément de configuration est revu et formellement approuvé pour les tests, il devient une **référence**. Ensuite, toute modification doit suivre un processus de changement contrôlé plutôt qu’une édition ponctuelle et silencieuse. Comme la CM consigne chaque passage d’une référence à la suivante, l’équipe peut **revenir à une référence précédente** pour reproduire un ancien résultat, confirmer une régression ou réussir un audit réglementaire externe.

Pour appuyer efficacement les tests, la CM garantit trois choses :

- **Identification unique et contrôle de version** : chaque élément, y compris chaque élément testé, reçoit un ID et un numéro de version uniques ; toutes les modifications sont suivies par contrôle de version.
- **Suivi des changements et cartographie des relations** : la CM indique quelles versions ont changé, pourquoi, par qui et comment les artefacts sont reliés. Par exemple, l’exigence `REQ-214` correspond au cas `TC-089`, exécuté sur le service `pdf-renderer:4.2.1-rc3` avec le jeu `lab-panel-v2.json`. Cela préserve la **traçabilité** du processus de test.
- **Références non ambiguës dans les éléments de test** : cas, journaux et rapports de défaut pointent vers des versions et ID précis, pas vers des libellés vagues comme « préproduction la plus récente » ou « le tableur envoyé par John la semaine dernière ».

Dans les pipelines DevOps modernes, la CM automatisée s’intègre à l’intégration, à la livraison et au déploiement continus. Les commits Git versionnent le code avec les scripts automatisés, les registres de conteneurs figent des empreintes d’image immuables et les modèles d’infrastructure sous forme de code recréent à la demande des environnements de test éphémères identiques.

:::predict Une testeuse met à jour un script de régression automatisé pour un bouton de paiement redessiné sur une branche de fonctionnalité, mais exécute le nouveau script sur une ancienne branche de version dont la mise en page n’a pas changé. Tous les tests échouent. Quelle garantie CM a manqué ?
**L’alignement des versions et les références non ambiguës entre éléments de configuration.** Les scripts et l’élément testé (branche de version de l’application) doivent être versionnés ensemble ou associés à des références compatibles, afin que la bonne version des éléments de test s’exécute sur la bonne compilation.
:::

## Processus de gestion des défauts, de découverte à clôture

La découverte de défauts étant un objectif central des tests, l’équipe a besoin d’un **processus de gestion des défauts** commun à toutes les parties prenantes (FL-5.5.1, K3). Précision terminologique du CTFL : quand un testeur consigne pour la première fois une observation inattendue, il s’agit strictement d’une **anomalie**. ISO/IEC/IEEE 29119-3 appelle les rapports de défaut des rapports d’incident. Le triage et l’enquête peuvent confirmer un défaut réel dans le code ou conclure à un faux positif causé par des données incorrectes, un problème d’environnement, une mauvaise compréhension de l’utilisateur ou une demande de changement non approuvée.

Les anomalies peuvent être signalées à toutes les phases du cycle de développement. Les constats de **test statique**, comme les alertes d’analyse statique ou les défauts de revue, devraient idéalement suivre un processus similaire pour ne rien perdre.

Un processus de gestion des défauts définit au minimum :

1. **Règles de classification** (gravité, priorité, composant affecté, catégorie de cause racine).
2. **Cycle de vie** permettant à chaque rapport d’aller de la découverte à la clôture :
   - **Consigner (nouveau/ouvert)** : documenter l’anomalie avec des preuves et assez de détails pour la reproduire.
   - **Analyser et classer** : reproduire le comportement, éliminer doublons et faux positifs, attribuer gravité et priorité et relier exigences ou risques concernés.
   - **Décider de la réponse** : corriger maintenant, reporter à une version ultérieure, marquer comme doublon, rejeter (ce n’est pas un défaut ou le comportement est conforme) ou convertir en demande de changement.
   - **Corriger et confirmer** : le développeur corrige ; le testeur effectue un test de confirmation (retest) sur la compilation corrigée puis une régression des zones touchées.
   - **Clore ou rouvrir** : clore si le test de confirmation réussit ; rouvrir avec des preuves récentes si l’échec persiste.

Les bons rapports de défaut servent trois objectifs distincts : fournir aux développeurs des preuves précises pour diagnostiquer et corriger rapidement ; donner des données objectives sur la qualité du produit (nombre de défauts ouverts, tendances par gravité et densité) ; révéler des tendances qui améliorent le processus de développement et de test, par exemple des erreurs de configuration répétées révélant l’absence d’automatisation CM ou des exigences ambiguës.

## Anatomie d’un rapport de défaut complet

Comparer un ticket vague à un rapport complet de test dynamique CTFL v4.0 montre comment l’exhaustivité réduit le temps de triage :

| Champ du rapport | Rôle | Exemple du portail de laboratoire |
|---|---|---|
| **Identifiant unique** | Suit sans ambiguïté le rapport dans les outils, commits et notes de version | `DEF-4812` |
| **Titre (résumé)** | Décrit en une ligne le composant, la condition et l’échec | `PDF lab report omits reference-range column for chemistry panels with >12 analytes` |
| **Date, organisation, auteur et rôle** | Établit responsabilité et piste d’audit, souvent ajoutées automatiquement | `2026-12-28`, Clinical IT QA, Maya Chen (Integration Tester) |
| **Objet et environnement de test** | Version exacte et OS, navigateur, base, options et matériel | `pdf-renderer:4.2.1-rc3`, `portal-api:4.2.1-rc3`, Chrome 131 sur Windows 11, cluster de préproduction `eu-west-2` |
| **Contexte du défaut** | Cas, activité, phase du cycle, technique, liste ou données synthétiques | Test d’intégration système, `TC-PDF-014` (BVA >12 lignes), jeu synthétique `chem-panel-15.json` |
| **Description et preuves de reproduction** | Étapes numérotées et journaux, export de base, captures ou vidéos joints | 1. Se connecter comme `clinician_qa` 2. Ouvrir la commande `ORD-9021` 3. Cliquer sur Export PDF. Pièces jointes : `def4812-missing-col.png`, `renderer-err.log` |
| **Résultats attendu et réel** | Explique pourquoi l’observation est un échec | **Attendu :** la colonne d’intervalles apparaît en page 1 et se poursuit proprement en page 2. **Réel :** titre et valeurs disparaissent quand le nombre de lignes dépasse 12. |
| **Gravité (impact)** | Ampleur de l’impact négatif sur les parties prenantes, l’exploitation ou les exigences | `Élevée` (un clinicien peut mal interpréter un résultat hors intervalle sans consultation manuelle) |
| **Priorité (urgence de correction)** | Urgence métier et calendrier de résolution | `Urgente / P1` (bloque la prochaine mise en service hospitalière) |
| **État** | Position actuelle dans le cycle | `Ouvert`, puis `En attente de correction`, `En attente du test de confirmation`, `Rouvert`, `Clos`, `Reporté`, `Doublon` ou `Rejeté` |
| **Références** | Liens vers cas, exigences, risques ou défauts connexes | `REQ-LAB-044`, `TC-PDF-014`, `RISK-09` |

:::warning Ne pas confondre gravité et priorité
La **gravité** mesure l’**impact** technique ou sur les parties prenantes. La **priorité** indique **quand** corriger. Une faute dans le pied de page d’un petit outil interne a une gravité et une priorité faibles. Une faute dans le nom d’entreprise sur l’écran de lancement réglementaire peut avoir une faible gravité technique, mais une priorité métier élevée. À l’inverse, un plantage limité à un script de migration obsolète pour un seul client peut être de gravité élevée et de faible priorité.
:::

## Scénario interactif : exhaustivité du rapport et triage

Suivez l’incident du portail de laboratoire et faites avancer le rapport sans perdre de temps ni masquer un défaut qui bloque la livraison.

```oca-lab
{
  "id": "ctfl-l-5-4-defect-triage",
  "type": "branch",
  "title": "Exhaustivité du rapport et processus de triage des défauts",
  "prompt": "Une testeuse a soumis un ticket de deux mots (« PDF cassé, priorité élevée ») et un développeur d’une branche plus récente a répondu « Impossible à reproduire ». Guidez correctement le triage.",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à l’ISTQB ni approuvée par celui-ci.",
  "start": "intake",
  "nodes": {
    "intake": {
      "prompt": "En tant que responsable du triage face au ticket incomplet, quelle est la meilleure action immédiate ?",
      "choices": [
        {
          "label": "Clore immédiatement le ticket comme Rejeté pour qu’il n’augmente plus le nombre de défauts ouverts",
          "verdict": "avoid",
          "outcome": "Un défaut clinique potentiellement grave est écarté sans enquête",
          "explain": "Clore une anomalie non examinée pour embellir les métriques masque un vrai risque. Un champ manquant indique qu’il faut obtenir des preuves, pas rejeter prématurément."
        },
        {
          "label": "Demander les champs CM et reproduction manquants : ID exact de compilation/environnement, jeu de données, étapes numérotées, résultats attendu et réel, journaux ou captures",
          "next": "retest",
          "verdict": "best",
          "outcome": "Preuves reproductibles recueillies sur la référence exacte",
          "explain": "Le triage garde l’anomalie visible et recueille des références de version non ambiguës (`pdf-renderer:4.2.1-rc3`), les données (`chem-panel-15.json`), le comportement attendu et réel et les journaux, afin que les développeurs reproduisent le même échec."
        },
        {
          "label": "Affecter le ticket simultanément à tous les développeurs backend et lui attribuer P0 sans reproduction",
          "verdict": "avoid",
          "outcome": "Plusieurs équipes sont sollicitées sans détails exploitables",
          "explain": "Augmenter la priorité sans ID de compilation, étapes ni journaux gaspille du temps. Les équipes ne peuvent même pas vérifier si elles utilisent la référence en échec."
        }
      ]
    },
    "retest": {
      "prompt": "Les développeurs ont récupéré la référence `pdf-renderer:4.2.1-rc3`, reproduit le défaut avec `chem-panel-15.json` et fusionné une correction dans `4.2.1-rc4`. Qu’est-ce qui permet de clore le rapport ?",
      "choices": [
        {
          "label": "Passer directement le rapport à Clos dès la fusion de la demande de modification par le développeur",
          "verdict": "avoid",
          "outcome": "Les tests de confirmation et de régression ont été omis",
          "explain": "La fusion du code ne confirme pas que le défaut est corrigé dans un élément de test compilé. Le rapport doit passer à « En attente du test de confirmation » jusqu’à la vérification de la correction dans l’environnement cible."
        },
        {
          "label": "Définir l’état « En attente du test de confirmation », relancer `TC-PDF-014` et les tests de régression PDF associés sur `4.2.1-rc4`, puis clore uniquement si le résultat attendu est obtenu",
          "verdict": "best",
          "outcome": "Clôture vérifiée et traçabilité préservée",
          "explain": "Le test de confirmation sur la référence corrigée prouve la disparition de l’échec initial, la régression protège les mises en page proches et l’ID de compilation réussi préserve la traçabilité CM avant clôture."
        }
      ]
    }
  }
}
```

:::exam-lens Attentes CTFL v4.0 sur les sections 5.4 et 5.5
En **gestion de configuration (5.4)**, repérez les termes **élément de configuration**, **référence** (élément approuvé modifiable uniquement par contrôle de changement), **retour à une version précédente pour reproduire** et **traçabilité**. En **gestion des défauts (5.5, K3)**, les scénarios demandent souvent d’identifier un champ essentiel manquant (compilation/environnement, attendu et réel, étapes de reproduction, gravité et priorité, journaux/captures ou références) ou de choisir le prochain état du cycle. Ne clôturez jamais avant la réussite du test de confirmation et triez les anomalies de façon cohérente en test dynamique comme statique.
:::
