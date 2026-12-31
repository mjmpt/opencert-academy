---
id: ctfl-l-1.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.1]
lang: fr
title: "Ce que couvre le test : objectifs, vérification, validation et débogage"
summary: "Définir le test logiciel au-delà de l'exécution des tests, relier les neuf objectifs habituels au contexte du projet, distinguer vérification et validation, et séparer test et débogage."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Fundamentals of Testing
      - Business Outcomes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Incident de promotion au paiement chez Northwind Shop
Deux heures après le déploiement d'une mise à jour saisonnière du paiement par Northwind Shop, le support reçoit 140 tickets de clients dont le code promo de 15 % disparaît lorsqu'ils changent de mode de livraison. L'équipe d'ingénierie affirme que le code a réussi toutes les assertions automatisées du pipeline de pull request, tandis que la responsable produit précise que personne n'a examiné la spécification révisée de cumul des promotions avant le développement. Avant de modifier le code de production, l'équipe doit s'entendre sur ce que les tests auraient dû détecter, sur le rôle du débogage et sur la décision que les parties prenantes doivent prendre.
:::

## Le test ne se limite pas à cliquer ou à exécuter des assertions

De nombreuses équipes utilisent le terme test logiciel comme synonyme tardif d'exécution de l'application et de vérification des indicateurs de réussite ou d'échec. Cette idée réduit le test à **l'exécution des tests** et exclut la planification, le suivi, l'analyse, la conception, l'implémentation, la clôture et les contrôles sans exécution, comme les revues d'exigences et l'analyse statique du code. Dans la terminologie ISTQB Foundation Level, le test logiciel est un ensemble coordonné d'activités qui vise à révéler les défauts et à évaluer la qualité des produits d'activités logicielles. Tout produit d'activité évalué, qu'il s'agisse d'un récit utilisateur, d'un schéma OpenAPI, d'un script de migration de base de données ou d'un service de paiement déployé, est un **objet de test**.

Le test prend deux formes générales. Le **test dynamique** exécute du code dans un environnement d'exécution, fournit des entrées et compare les résultats observés aux résultats attendus à l'aide de techniques de test structurées. Le **test statique** examine les produits d'activités sans exécuter le code : une équipe peut organiser une revue structurée d'une spécification d'architecture ou exécuter un analyseur statique sur le code source afin de repérer des défauts avant même la compilation du binaire. Comme le test implique aussi de hiérarchiser les risques, d'estimer l'effort, de planifier les environnements et de communiquer l'état d'avancement, c'est une discipline technique et une activité gérée. Les outils accélèrent l'exécution et la production de rapports, mais le test reste fondamentalement une activité intellectuelle qui exige une connaissance du domaine, un raisonnement analytique, un esprit critique et une approche systémique.

### Vérification et validation dans les versions réelles

Une autre idée répandue veut que le test vérifie seulement si le logiciel respecte les spécifications écrites. Cela relève de la **vérification**, qui consiste à déterminer si l'objet de test est conforme aux exigences spécifiées, aux contrats d'interface et aux règles de conception. La **validation** va plus loin : elle évalue si le logiciel répond réellement aux besoins des utilisateurs et des parties prenantes dans son environnement opérationnel.

Reprenons l'incident du paiement de Northwind Shop. Supposons que la spécification indique explicitement que le choix de la livraison express efface tout coupon actif, et que les ingénieurs ont implémenté cette règle sans erreur de programmation. Les contrôles automatisés réussissent (**la vérification est réussie**). Pourtant, les clients abandonnent leur panier parce que la disparition silencieuse de la remise les surprend et contredit les attentes du marketing (**la validation échoue**). Ces deux perspectives comptent avant une mise en production.

| Dimension | Vérification | Validation |
|---|---|---|
| Question centrale | L'objet de test respecte-t-il les exigences spécifiées ? | L'objet de test répond-il aux besoins des parties prenantes en situation réelle ? |
| Principales preuves | Spécifications de conception, schémas d'API, critères d'acceptation, règles réglementaires | Parcours utilisateur, essais proches de la production, retours d'utilisabilité, tests d'acceptation |
| Échec courant | Le code ignore une règle énoncée, par exemple rejette un format de promotion valide | La spécification est erronée ou incomplète, par exemple efface une remise lors du changement de livraison |
| Moment dans la livraison | Revues et contrôles de composants et du système pendant toute la livraison | Démonstrations précoces aux parties prenantes, puis contrôles d'acceptation et de préparation opérationnelle |

:::exam-lens Formulation de la vérification et de la validation
Les questions CTFL décrivent souvent un système qui respecte strictement une exigence mal rédigée, puis demandent quel objectif n'a pas été atteint. Repérez les formulations telles que « respecte la spécification » (vérification) et « répond aux besoins opérationnels ou aux attentes des parties prenantes » (validation).
:::

## Relier les neuf objectifs habituels du test

Les équipes testent un logiciel pour des raisons précises, pas simplement pour s'occuper jusqu'au jour de la mise en production. Dans CTFL v4.0.1, neuf objectifs habituels orientent les priorités d'une équipe au fil d'un projet :

1. **Évaluer les produits d'activités**, notamment les exigences, récits utilisateur, schémas d'architecture et code source, avant le début de l'exécution.
2. **Provoquer des défaillances et trouver des défauts** pendant les exécutions dynamiques afin de révéler les problèmes avant les clients.
3. **Garantir la couverture requise** d'un objet de test, par exemple couvrir toutes les règles d'admissibilité aux remises ou certaines branches du code source.
4. **Réduire le niveau de risque** lié à une qualité logicielle insuffisante dans des parcours critiques comme la capture de paiement ou le calcul des taxes.
5. **Vérifier que les exigences spécifiées sont satisfaites** à l'aide de contrôles traçables associés aux spécifications fonctionnelles et non fonctionnelles.
6. **Vérifier la conformité** aux obligations contractuelles, légales et réglementaires, comme le traitement des paiements selon PCI DSS ou les normes d'accessibilité.
7. **Fournir des informations aux parties prenantes** afin que les responsables produit, ingénierie et exploitation puissent prendre des décisions de mise en production fondées sur des éléments probants.
8. **Renforcer la confiance** dans la qualité de l'objet de test lorsque les tests s'exécutent de façon fiable sur les scénarios clés sans révéler de problème grave.
9. **Valider l'exhaustivité et l'adéquation à l'usage** afin que le produit se comporte comme les parties prenantes l'attendent en situation réelle.

Le **contexte modifie l'ordre de priorité** de ces objectifs. Pour une mise à jour rapide d'un tableau de bord administratif interne, la vérification des parcours essentiels et le retour rapide sur les risques peuvent dominer. Pour une migration de grand livre bancaire, la vérification de conformité, la couverture étayée par la traçabilité et la confiance des parties prenantes deviennent prioritaires. Le cycle de vie de développement logiciel (SDLC) choisi, le niveau de test, le profil de risque du produit, la structure de l'entreprise, la pression concurrentielle et les délais de mise sur le marché influencent tous l'importance de chaque objectif.

:::predict Une API de prise de rendez-vous médicaux réussit 98 % des contrôles fonctionnels. L'équipe juridique demande des preuves d'audit montrant que les indicateurs de consentement des patients ne peuvent pas être contournés. Quels sont les deux objectifs de test concernés ?
**Vérifier la conformité aux exigences légales et réglementaires** et **fournir des informations aux parties prenantes** (ainsi que réduire le risque d'une qualité insuffisante). Même si le comportement fonctionnel semble correct, les obligations réglementaires peuvent bloquer la mise en production.
:::

## Distinguer le test du débogage

Dans les équipes d'ingénierie très occupées, on entend souvent « je teste le bogue » alors qu'il s'agit en réalité d'attacher un débogueur et de parcourir les piles d'appels. Le test et le débogage sont des activités distinctes, avec des objectifs et des compétences différents, et souvent des responsables différents.

Lorsqu'un **test dynamique** s'exécute, son rôle est de déclencher une défaillance causée par un défaut sous-jacent et d'enregistrer des éléments observables clairs : entrées, environnement et résultats attendus et réels. Après l'observation d'une défaillance, le **débogage** prend le relais comme activité de développement visant à localiser, analyser et supprimer le défaut. La séquence habituelle du débogage dynamique comprend trois étapes :

1. **Reproduire la défaillance** : recréer les conditions exactes qui ont fait disparaître le code promo.
2. **Diagnostiquer** : examiner les journaux, les traces et les chemins de code pour isoler le défaut, par exemple une réinitialisation d'état React déclenchée lorsque le sélecteur de livraison modifie l'état du panier.
3. **Corriger le défaut** : mettre à jour l'implémentation afin que les changements de mode de livraison préservent les codes promo admissibles.

Lorsqu'un **test statique** révèle directement un défaut, comme une vérification de valeur nulle manquante signalée par un linter ou une phrase ambiguë repérée en revue de spécification, **la reproduction et le diagnostic ne sont pas nécessaires**. Le défaut est déjà visible dans le produit d'activité. Le débogage vise alors directement à le supprimer.

Après l'intégration du correctif, le test reprend sous deux formes ciblées. D'abord, le **test de confirmation** réexécute le test qui avait échoué, idéalement par la même personne que lors du test initial, pour confirmer que le défaut est réellement corrigé. Ensuite, le **test de régression** vérifie les parties non modifiées du système, par exemple le calcul des taxes, l'utilisation des cartes-cadeaux et les courriels de confirmation de commande, afin de détecter les effets secondaires involontaires du correctif.

| Activité | Déclencheur principal | Objectif central | Responsable habituel | Étape suivante |
|---|---|---|---|---|
| Test dynamique | Cas de test ou charte appliqués à un logiciel en exécution | Provoquer des défaillances et évaluer la qualité | Testeur ou développeur | Signaler la défaillance au débogage ou mettre à jour l'état de livraison |
| Test statique | Produit d'activité examiné ou analysé | Trouver directement des défauts sans exécuter le code | Réviseurs, développeurs ou outils statiques | Supprimer directement le défaut, sans reproduction nécessaire |
| Débogage | Défaillance signalée par un test dynamique ou constat statique direct | Reproduire, diagnostiquer et corriger le défaut | Développeur | Transmettre la nouvelle version au test de confirmation |
| Test de confirmation | Défaut corrigé dans une nouvelle version | Vérifier que la défaillance initiale ne se produit plus | De préférence, le testeur qui l'a trouvée | Clore le défaut et lancer les contrôles de régression |
| Test de régression | Correctif ou modification dans le système | Détecter les effets secondaires dans les zones inchangées | Suite automatisée ou testeur | Signaler l'état de préparation à la mise en production ou de nouveaux défauts |

:::warning Ne confondez pas test de confirmation et débogage
Un développeur qui parcourt le correctif dans un IDE local effectue du débogage, pas un test de confirmation indépendant. Tant que le scénario initialement défaillant n'a pas été rejoué sur la version intégrée et que les contrôles de régression n'ont pas couvert les comportements voisins, le défaut ne doit pas être déclaré résolu pour la mise en production.
:::

## Atelier interactif : trier l'échec du paiement

Parcourez l'incident Northwind Shop ci-dessous pour distinguer les objectifs du test, les constats statiques et dynamiques, le débogage et les vérifications après correction.

```oca-lab
{
  "id": "ctfl-l-1-1-triage",
  "type": "branch",
  "title": "Échec de la promotion au paiement : triage du test et du débogage",
  "prompt": "Le code promo d'un client disparaît chaque fois que le mode de livraison change chez Northwind Shop. Choisissez la bonne action à chaque étape.",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à l’ISTQB ni approuvée par celui-ci.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Le support signale que la promotion de 15 % disparaît après le passage de la livraison standard à express. Le code a réussi les tests unitaires CI. Quelle est la première étape pour passer du ticket à l'action d'ingénierie ?",
      "choices": [
        {
          "label": "Déclarer un échec du test parce que les tests unitaires ont réussi et déployer directement un correctif d'urgence",
          "verdict": "avoid",
          "outcome": "Ignore le diagnostic et risque des incidents secondaires",
          "explain": "La réussite des tests unitaires réduit seulement le risque. Elle ne prouve pas l'absence de défauts. Déployer un correctif non vérifié sans reproduire ni diagnostiquer la défaillance risque de casser le calcul des taxes ou le paiement."
        },
        {
          "label": "Reproduire la défaillance avec les entrées exactes du panier et le changement de livraison, puis diagnostiquer la modification d'état pendant le débogage",
          "next": "s2",
          "verdict": "best",
          "outcome": "Distingue clairement la défaillance observée du débogage",
          "explain": "Le test dynamique révèle la défaillance. Le débogage la reproduit ensuite, localise le défaut sous-jacent dans le code ou la gestion d'état et met en œuvre un correctif ciblé."
        },
        {
          "label": "Supprimer l'exigence de promotion de la spécification pour conserver les tests existants au vert",
          "verdict": "avoid",
          "outcome": "Sacrifie la validation au profit de la documentation",
          "explain": "Affaiblir les exigences pour correspondre au comportement défectueux masque un besoin réel des parties prenantes. Le contrôle de vérification devient vert, alors que la validation échoue nécessairement."
        }
      ]
    },
    "s2": {
      "prompt": "Pendant le diagnostic, les ingénieurs trouvent aussi une phrase ambiguë dans la spécification de la PR : « recalculer les remises lors de la mise à jour du panier », sans préciser si les promotions persistent. De quel type de constat s'agit-il ?",
      "choices": [
        {
          "label": "Une défaillance dynamique à l'exécution qui doit être reproduite en préproduction",
          "verdict": "avoid",
          "outcome": "Confond les défauts de produits d'activités statiques avec les défaillances dynamiques",
          "explain": "Une phrase ambiguë dans une spécification est un défaut trouvé dans un produit d'activité statique. Il n'est pas nécessaire d'exécuter le logiciel ou de reproduire une défaillance à l'exécution pour la clarifier et la corriger."
        },
        {
          "label": "Un défaut identifié dans un produit d'activité statique, qui peut être supprimé directement sans reproduction",
          "next": "s3",
          "verdict": "best",
          "outcome": "Traitement correct d'un constat de test statique",
          "explain": "Le test statique identifie directement les défauts dans les documents ou le code source. Le débogage peut donc supprimer l'ambiguïté sans étape de reproduction à l'exécution."
        }
      ]
    },
    "s3": {
      "prompt": "Le développeur intègre un correctif qui préserve les codes promo valides lors de la mise à jour de la livraison. Quelle paire de tests doit s'exécuter avant le déploiement du correctif par Northwind ?",
      "choices": [
        {
          "label": "Uniquement le développeur qui parcourt localement la ligne modifiée dans un débogueur",
          "verdict": "avoid",
          "outcome": "S'arrête au débogage sans confirmation indépendante",
          "explain": "L'inspection locale par le débogueur confirme l'intention du développeur, pas l'état de préparation à la mise en production. Elle omet le test formel de confirmation sur la version et le contrôle de régression des parcours voisins du paiement."
        },
        {
          "label": "Un test de confirmation du scénario initial de disparition de la promotion, idéalement par le même testeur, plus des tests de régression des taxes, frais de livraison et cartes-cadeaux",
          "verdict": "best",
          "outcome": "Cycle de test complet après correction",
          "explain": "Le test de confirmation vérifie que le défaut initial a disparu. Le test de régression vérifie que la modification de l'état du panier n'a pas cassé les calculs voisins du paiement."
        }
      ]
    }
  }
}
```

## Appliquer cette distinction dans votre équipe

Avant de lancer les tests d'un sprint ou d'une version, notez explicitement les deux ou trois principaux objectifs de test dans le plan de test ou les notes de lancement du récit. Associez les contrôles dynamiques sur les versions exécutables aux contrôles statiques des spécifications et des pull requests. Définissez clairement le relais : les testeurs et contrôles automatisés fournissent des preuves reproductibles des défaillances, les développeurs déboguent pour localiser et supprimer les défauts racines, puis les tests de confirmation et de régression valident la version avant l'approbation de mise en production.
