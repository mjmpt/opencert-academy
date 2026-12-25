---
id: itil-l-6.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.1]
lang: fr
title: "L'IA et le cycle de vie des produits et des services"
summary: "Définissez l'IA, l'IA générative, l'IA agentique et la maturité de l'IA, puis expliquez comment l'IA assiste les activités du cycle de vie et l'automatisation."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI-enabled environments", "manage digital products and services"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["automate work, enhance decision-making", "designing, delivering, managing, and improving"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue après le pilote du copilote du support
Un service desk de vente au détail teste un copilote d'IA qui résume les incidents, propose des articles de connaissance et suggère des causes probables à partir des tickets passés. La lecture des tickets prend moins de temps. Mais lorsque les données historiques sont rares, l'outil invente avec aplomb des résolutions et les inscrit directement dans les tickets actifs. Pour faire de l'IA une capacité fiable du cycle de vie, l'équipe doit distinguer l'IA, l'IA générative, l'IA agentique et la maturité de l'IA, puis définir des contrôles opérationnels.
:::

## Distinguer quatre notions clés de l'IA dans ITIL (Version 5)

Ces notions évitent de confondre un assistant qui rédige du texte avec un agent autonome qui enchaîne des actions, ou de prendre l'achat d'un nouveau modèle pour une preuve de maturité organisationnelle.

| Notion | Définition opérationnelle | Exemple de gestion des services | Limite à surveiller |
|---|---|---|---|
| **Intelligence artificielle (IA)** | Systèmes qui accomplissent des tâches sensibles au contexte, comme la classification, la prédiction, la détection d'anomalies ou le résumé | Orienter les incidents vers la bonne file ou prévoir la saturation d'un disque | Catégorie générale. Elle n'implique pas une autorité autonome |
| **IA générative (GenAI)** | IA qui crée du contenu, comme du texte, du code, des résumés ou des brouillons de connaissances, à partir de régularités apprises | Rédiger un résumé de résolution ou une mise à jour destinée au client | Produit un brouillon plausible, mais peut halluciner si les données sources sont pauvres |
| **IA agentique** | Systèmes d'IA qui planifient un flux en plusieurs étapes, appellent des outils ou des API et poursuivent un objectif avec une supervision humaine limitée à chaque étape | Lire une alerte, interroger la télémétrie, consulter les dépendances CMDB et préparer un ticket de changement | Exige des permissions strictes, des traces d'audit et des limites d'action explicites |
| **Maturité de l'IA** | Degré de fiabilité, de cohérence et de sûreté avec lequel l'organisation intègre l'IA à des flux de valeur gouvernés | Outils approuvés, personnel formé, exactitude échantillonnée, responsables nommés et mécanisme d'arrêt | **Propriété de l'organisation, pas numéro de version du modèle** |

## Où l'IA assiste le cycle de vie des produits et des services

L'IA peut apporter une valeur mesurable à chaque étape, à condition qu'une personne reste responsable des engagements envers les consommateurs et des enregistrements officiels.

| Étape du cycle de vie | Assistance possible | Décision qui reste sous responsabilité humaine |
|---|---|---|
| **Découvrir** | Regrouper des milliers de tickets, conversations et enquêtes pour repérer les demandes et les défaillances émergentes | Décider quels constats justifient un financement et un périmètre stratégique |
| **Concevoir** | Résumer les compromis, préparer une liste d'exigences et modéliser des scénarios de capacité | Valider les arbitrages juridiques, d'accessibilité et de risque |
| **Acquérir et construire** | Préparer des cas de test, des scripts de configuration et des notes de version | Réviser, tester et approuver le code de production |
| **Exploiter, fournir et soutenir** | Corréler des événements de surveillance, résumer de longs historiques d'incident et suggérer des solutions de contournement connues | Tenir les engagements envers les clients, décider des priorités et mettre à jour les enregistrements officiels |

## Garde-fous : assistance, seuils et preuves

Automatiser des résultats d'IA non mesurés dans les enregistrements officiels étend la corruption silencieuse des données à grande vitesse. Dans le pilote du commerce de détail, les agents lisaient moins longtemps les tickets, mais les dossiers historiques lacunaires poussaient le modèle à inventer des clés de registre et des codes de remboursement. Ces erreurs nuisaient ensuite aux escalades client. Une adoption sûre s'appuie sur des garde-fous concrets :

1. **Commencer par des tâches réversibles et peu risquées.** Résumer un ticket en interne ou proposer un brouillon de connaissance avant d'autoriser une action destinée au client ou une modification de configuration de production.
2. **Exiger des sources et des seuils de confiance.** N'accepter automatiquement que les résultats fiables et réversibles. Orienter les résultats peu fiables ou susceptibles d'affecter un consommateur vers une revue humaine. Signaler tout brouillon sans identifiant de ticket cité ni article de connaissance vérifié.
3. **Échantillonner l'exactitude et corriger les données à la source.** Examiner des résultats chaque semaine et relier les hallucinations à des données CMDB ou de connaissance insuffisantes. Une erreur peut révéler une cartographie de service incomplète, et pas seulement un problème d'invite.
4. **Nommer un responsable, conserver un journal et prévoir un arrêt.** Gérer chaque copilote comme un composant de service : journaliser les invites et les actions, documenter son chemin d'incident et donner à un responsable désigné le pouvoir de le suspendre.

### Distinguer le brouillon génératif du risque d'exécution agentique

Une assistance GenAI qui propose un résumé dans une zone de prévisualisation en lecture seule peut être vérifiée par un analyste en quelques secondes. Un flux agentique qui consulte la télémétrie, examine les dépendances CMDB et soumet un changement de production touche les systèmes actifs par API. Il lui faut donc des portées d'API à privilège minimal, des seuils d'approbation explicites par étape, des journaux d'action immuables et des coupe-circuits si le taux d'erreur augmente.

```text
Carte de garde-fous du copilote du commerce de détail :
- Périmètre : résumé interne de ticket et brouillon de connaissance avec liens sources
- Exécution : prévisualisation en lecture seule, aucune écriture directe dans un ticket clos
- Revue : validation humaine de toute réponse client et mise à jour officielle
- Indicateur : exactitude échantillonnée, minutes économisées et causes des lacunes
- Contrôle : responsable nommé, journal complet et mécanisme d'arrêt documenté
```

### Mesurer la valeur du copilote après quatre semaines

Le responsable du service desk suit plusieurs mesures ensemble au lieu de compter les résumés générés :

- **Exactitude factuelle échantillonnée** : parmi 25 résumés choisis au hasard, combien ne contiennent ni étape de dépannage inventée ni lien source invalide ?
- **Temps net de résolution** : combien de minutes s'écoulent entre l'ouverture du ticket et la résolution vérifiée, en tenant compte du travail supplémentaire causé par un brouillon erroné ?
- **Corrections des données sources** : combien de dépendances CMDB manquantes ou d'articles périmés ont été réparés après qu'une hallucination les a révélés ?

### Éviter la dérive du modèle et l'obsolescence des connaissances

Un copilote ne se dégrade pas seulement au lancement. Les produits, règles de remboursement et topologies applicatives évoluent. Sans échantillonnage continu, un outil à 94 % d'exactitude le premier mois peut tomber à 72 % lorsqu'il cite des articles retirés ou d'anciens responsables. Une revue hebdomadaire de 20 tickets, coordonnée avec l'archivage des connaissances, maintient des sources à jour. Le responsable de service doit pouvoir activer le mécanisme d'arrêt lorsque le taux d'hallucination échantillonné dépasse le seuil fixé.

### Distinguer les réponses d'examen proches pour itil-6.1

- Distinguez l'**IA** (tâches sensibles au contexte), l'**IA générative** (création de brouillons), l'**IA agentique** (exécution d'étapes par appel d'outils avec permissions strictes) et la **maturité de l'IA** (intégration organisationnelle gouvernée, jamais un achat de licence).
- Gardez la responsabilité humaine des engagements consommateurs, des arbitrages de risque et des écritures officielles pour les étapes Découvrir, Concevoir, Construire et Exploiter/Soutenir.
- Avant d'élargir l'automatisation, exigez des liens sources, des seuils de confiance, des mesures échantillonnées, des traces d'audit et un responsable ayant autorité pour arrêter le service.

:::predict Prédisez avant de vérifier : un directeur informatique achète les licences d'entreprise du dernier modèle d'IA et affirme que l'organisation a atteint une « forte maturité de l'IA ». Pourquoi cette conclusion est-elle incorrecte ?
**La maturité de l'IA est une capacité organisationnelle, pas un achat logiciel.** Elle suppose un usage courant gouverné dans les flux de valeur, des règles de données approuvées, du personnel formé, des mesures de qualité échantillonnées, une responsabilité humaine claire et un traitement des incidents lorsque l'assistance échoue.
:::

:::warning Erreurs fréquentes lors de l'adoption de l'IA
- Laisser un brouillon modifier un enregistrement officiel sans contrôle. Le modèle propose, la personne responsable vérifie et valide.
- Confondre GenAI et IA agentique. Rédiger relève du génératif ; enchaîner des appels d'outils vers un objectif relève de l'agentique et exige des permissions plus strictes.
- Omettre les liens vers les sources. Un brouillon invérifiable ralentit le support et réduit la confiance.
- Prendre un pilote réussi pour une exploitation mature. Une démonstration n'apporte ni échantillonnage continu, ni responsable, ni voie de reprise.
:::

:::exam-lens Repères pour l'objectif itil-6.1 d'ITIL Foundation (Version 5)
- Distinguez l'**IA**, l'**IA générative (GenAI)**, l'**IA agentique** et la **maturité de l'IA** dans les scénarios.
- Associez chaque étape du cycle de vie à une assistance réaliste, tout en gardant la responsabilité humaine des engagements et des enregistrements.
- Exigez des garde-fous : seuils de confiance, revue humaine, sources, journaux d'audit, échantillonnage de qualité et responsable avec mécanisme d'arrêt.
:::
