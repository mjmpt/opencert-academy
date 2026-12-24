---
id: pmp-l-prc-7
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-7]
lang: fr
title: "Planifier et optimiser la qualité : exigences et processus"
summary: "Recueillir les exigences de qualité, planifier les processus et outils de qualité et exécuter le plan qualité."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "People 33%", "Process 41%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Scénario du projet
Un fournisseur d’appareils médicaux déploie un tableau de bord alimenté par des instruments de laboratoire. Les hôpitaux attendent des indicateurs d’exactitude conformes à leur convention de couleurs et une piste d’audit complète. Les organismes de réglementation exigent la traçabilité de l’étalonnage et l’historique contrôlé des modifications. Les cliniciens ont besoin d’un délai défini entre le prélèvement et le rapport lisible. La première version réussit les tests fonctionnels, mais deux hôpitaux la refusent : les couleurs des indicateurs sont inversées et la piste d’audit ne permet pas de retrouver qui a modifié un résultat. La responsable qualité doit recueillir les exigences par partie prenante, préparer les contrôles qui détecteront ces défauts avant l’acceptation et faire vivre le plan qualité pendant tout le développement.
:::

## Exigences de qualité et processus adaptés à l’usage

### Recueillir séparément les exigences de chaque partie prenante

**Chaque groupe juge des attributs différents.** Une exigence de qualité décrit une caractéristique attendue du livrable et, lorsqu’il y a lieu, la norme applicable. Les hôpitaux demandent la convention de couleurs approuvée et une piste d’audit complète. Les organismes de réglementation demandent des preuves d’étalonnage traçables et un historique des changements contrôlé. Les cliniciens demandent un délai maximal entre le prélèvement et la disponibilité d’un rapport lisible. Un objectif unique de « satisfaction des utilisateurs » aurait masqué chacune des causes de refus, puisque les critères ont des propriétaires différents. Pour chaque exigence, consignez sa source, la clause ou norme applicable, sa mesure et son point d’acceptation. Le plan de test et l’acceptation hospitalière peuvent alors appliquer les mêmes critères vérifiables.

Jugez le recueil à la présence d’une partie prenante source, d’une norme lorsqu’elle s’applique et d’un critère mesurable pour chaque exigence.

### Intégrer la qualité aux processus au lieu de la tester seulement à la fin

**Planifier la qualité, c’est choisir comment prévenir et détecter les défauts.** Pour les couleurs, prévoyez une revue de conception avant le développement. Pour l’historique, automatisez un test de reconstruction de la piste d’audit. Reliez l’étalonnage à une porte de version et définissez comment échantillonner le délai de traitement. Les deux rejets étaient détectables tôt : une revue des couleurs et un test de reconstruction auraient coûté bien moins cher qu’un refus hospitalier et la reprise associée. Comparez les coûts par étape. La prévention mobilise du temps d’analyse, la détection du temps d’exécution, tandis qu’un défaut externe peut coûter la confiance des hôpitaux et déclencher des pénalités. Le plan doit affecter l’effort là où le coût total de la qualité diminue, et non là où l’équipe a simplement l’habitude de tester.

Jugez le plan selon que chaque exigence majeure correspond à un contrôle préventif ou détectif avant la fin de la construction.

### Choisir les outils selon le mode de défaillance

**Un outil doit produire une preuve utile à une décision.** Des feuilles de contrôle comptent les erreurs d’indicateur par clinique. Une analyse cause-effet structure les raisons pour lesquelles l’historique ne peut pas être reconstitué. Des cartes de contrôle suivent les délais par heure. Un diagramme de flux rend visible le chemin d’une modification et peut montrer l’étape d’audit manquante. Pour chaque choix, inscrivez dans le plan qualité le défaut visé, l’outil et la décision qui suivra son résultat. Si la carte révèle une variation concentrée sur une équipe de nuit, la réponse peut être une revue des effectifs, pas le classement du graphique. Les outils doivent soutenir une action opérationnelle.

Jugez le choix d’un outil selon le mode de défaillance nommé et la décision que son résultat doit éclairer.

### Exécuter le plan et produire des preuves aux portes de décision

**Exécuter le plan signifie appliquer les contrôles et conserver leurs preuves.** À chaque porte, gardez les comptes rendus de revue avec les actions fermées, les tests de reconstruction d’audit et les signatures d’étalonnage rattachées à la version. Les revues continues détectent les dérives pendant la construction; les contrôles réglementaires vérifient les clauses recensées en planification. La nouvelle livraison est acceptée parce que les preuves de conformité des couleurs et de reconstruction accompagnent le build au lieu d’être promises plus tard. Des preuves conservées au moment de l’exécution répondent aussi rapidement à une question sur une modification, même plusieurs mois après sa mise en service.

Jugez l’exécution selon l’existence, pour chaque exigence, d’une preuve datée liée à la version qu’elle a approuvée.

## Intégrer la qualité dès la construction

Planifiez la qualité du tableau de bord à partir des exigences des parties prenantes, des processus, des outils et des preuves aux portes de décision.

1. Recueillez les exigences par groupe, avec leur source, leur mesure et leur point d’acceptation.
2. Associez chaque exigence à une prévention et à une détection adaptées au coût du défaut selon l’étape.
3. Choisissez un outil pour chaque mode de défaillance et indiquez la décision qu’il doit éclairer.
4. Inscrivez les preuves attendues aux portes : revues closes, tests de reconstruction et étalonnages signés.
5. Testez la convention de couleurs et la reconstruction d’audit sur la version actuelle, puis consignez les résultats.
6. Soumettez aux hôpitaux la version avec un dossier de preuves rattaché à son identifiant.

```text
preuves de porte du plan qualité (extrait)
convention des indicateurs : revue de conception signée, 2 défauts de couleur corrigés avant construction
audit : 40 modifications sur 40 reconstituées, preuve liée à la version 2.1
étalonnage : dossier par instrument, livraison bloquée si un dossier manque
traitement : carte de contrôle horaire, variation associée aux effectifs de nuit
acceptation : hôpitaux acceptent la version avec le dossier de preuves
```

Ces preuves montrent que la qualité a été intégrée au développement. La revue a détecté le problème de couleur assez tôt pour qu’une correction prenne quelques heures plutôt qu’un rejet. Le résultat 40 sur 40 prouve le fonctionnement sur les cas testés, au lieu de reposer sur une opinion. Le lien avec la version 2.1 permettra de répondre à une question ultérieure sur la version réellement utilisée.

| Exigence | Processus | Preuve à la porte |
|---|---|---|
| Convention des indicateurs | Revue de conception | Revue signée, défauts corrigés |
| Piste d’audit | Test de reconstruction | 40 modifications sur 40 retrouvées |
| Étalonnage | Porte de version | Signature pour chaque instrument |

## Pièges fréquents dans la livraison

- **Réduire la qualité au test final.** Un défaut de conception devient un refus au moment le plus coûteux.
- **Mélanger toutes les attentes.** Une satisfaction générale masque les critères propres à chaque partie prenante.
- **Choisir un outil à la mode.** Un graphique sans défaut ciblé ni décision attendue ne sert pas à agir.
- **Promettre les preuves plus tard.** Sans date ni version, la preuve ne résiste pas à une question ultérieure.
- **Consigner les revues sans fermer les actions.** Les équipes finissent par traiter les portes comme une formalité.

:::predict L’équipe découvre des dizaines de défauts critiques lors de l’acceptation utilisateur, juste avant le lancement, qui est retardé de trois semaines. Quel changement de pratique réduirait le risque de répétition ?
Remplacer l’inspection tardive par de la **prévention intégrée** : critères d’acceptation clairs, tests unitaires et d’intégration automatisés, revues par les pairs, portes d’intégration continue et audits réguliers du processus.
:::

:::warning Le niveau fonctionnel n’est pas la qualité
Un **niveau fonctionnel** simple peut être acceptable s’il est convenu et destiné à un budget donné. Une qualité insuffisante, avec bogues, plantages ou exigences manquées, ne l’est à aucun niveau de gamme.
:::

### Intégrer la qualité aux livraisons itératives

Dans un projet agile ou hybride, gardez une **Definition of Done** explicite et applicable à chaque sprint. Les tests de régression automatisés, revues par les pairs, analyses de sécurité et tests d’accessibilité détectent les défauts pendant que leur correction reste peu coûteuse. Ils protègent la cadence des livraisons et la confiance des clients.

### Transformer les deux refus hospitaliers en portes de livraison

La responsable qualité transforme d’abord chaque motif de refus en exigence testable. Pour les indicateurs, précisez la convention de couleurs approuvée, le sens de chaque état et les représentations qui doivent rester claires à l’écran comme à l’impression. Les hôpitaux et cliniciens valident un exemple avant le développement. Pour l’audit, définissez quelles modifications sont consignées, l’identité capturée, l’horodatage, l’ancienne valeur et les rôles habilités à consulter l’historique. Les obligations distinctes d’étalonnage et d’historique réglementaire conservent leurs propres sources traçables. Un affichage correct ne prouve ni l’exactitude du résultat sous-jacent ni la traçabilité de sa modification.

Reliez chaque exigence à un processus, un test, un responsable et une preuve de version. Une revue vérifie la correspondance des couleurs avant la construction. Un compte de test effectue une modification contrôlée, puis vérifie que l’audit restitue l’acteur, l’heure, l’ancienne et la nouvelle valeur, ainsi que le motif exigé par la spécification approuvée. Le contrôle d’étalonnage utilise le dossier actuel de chaque instrument et bloque la version si un document exigé manque ou est périmé. Le délai se mesure de l’événement de prélèvement convenu à la disponibilité du rapport lisible, selon une source de temps et des exclusions définies d’avance. Si deux hôpitaux appliquent des conventions différentes, la responsable fait résoudre l’exigence avec eux au lieu de décider localement.

L’extrait indique 40 modifications reconstituées sur 40 et un dossier d’étalonnage par instrument. Cela soutient l’acceptation seulement si les cas couvrent les parcours requis et si les preuves correspondent à cette version. Un compte sans cas, environnement, exclusions ni traitement des défauts reste faible. De même, « deux défauts de couleur corrigés » doit être appuyé par un rapport de revue fermé et un nouveau test de chaque état touché. Conservez réussites et échecs, cas, environnement, réviseur, date, identifiant du build et dérogations approuvées afin qu’une autre personne puisse reproduire le jugement.

Avant la nouvelle soumission, exécutez la suite d’acceptation convenue avec les représentants hospitaliers ou leurs délégués autorisés. La porte échoue si un indicateur obligatoire est mal associé, si une modification requise ne peut être reconstituée ou si la preuve d’étalonnage manque. Une carte des délais peut révéler une variation de nuit, mais elle ne supprime pas une limite contractuelle individuelle. Attribuez une action sur le personnel ou le processus puis répétez la mesure. L’acceptation suit un dossier complet lié au build, pas une promesse de produire les preuves plus tard. Après livraison, suivez défauts et délais par instrument, site et équipe; toute modification du processus passe par le contrôle approuvé.

:::exam-lens Ce que l’ECO de juillet 2026 évalue
- Recueillir les exigences de chaque partie prenante avec normes et critères mesurables.
- Planifier des processus de prévention et détection selon le coût du défaut par étape.
- Sélectionner des outils associés à un mode de défaillance et à une décision.
- Exécuter le plan avec des preuves datées liées à la version approuvée.
:::
