---
id: ctfl-l-5.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.2]
lang: fr
title: "Gestion des risques : risques projet, risques produit, analyse et contrôle"
summary: "Calculer le niveau de risque à partir de la probabilité et de l’impact, distinguer risques projet et produit, utiliser l’analyse des risques produit pour définir le périmètre et l’exhaustivité des tests, puis choisir une réponse : atténuation, acceptation, transfert ou plan d’urgence."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Managing The Test Activities]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "NIST CSRC Glossary: Risk Management"
    checked: '2026-12-30'
    expect: [risk management]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Triage sous contrainte de délai sur une plateforme de télémédecine
Un fournisseur de télémédecine déploie un module renouvelé de renouvellement d’ordonnances dans 40 cliniques. Il ne reste que cinq jours de test. L’équipe QA repère douze problèmes potentiels : une alerte d’interaction médicamenteuse pourrait ne pas se déclencher, le personnel d’accueil pourrait mal comprendre la fenêtre de confirmation, le fournisseur de la passerelle SMS de préproduction a deux jours de retard et l’ingénieur principal en automatisation est en congé maladie imprévu. Tester chaque écran avec le même niveau de détail est impossible. La gestion des risques aide l’équipe à distinguer les menaces de livraison des menaces de qualité et à consacrer le temps limité aux conséquences les plus graves.
:::

## Attributs du risque et calcul de son niveau

En test logiciel, un **risque** est un événement, danger, menace ou situation future dont la réalisation aurait un effet défavorable (FL-5.2.1, K1). Dès qu’un problème se produit, ce n’est plus un risque : c’est un **problème actif** qu’il faut traiter.

Deux attributs fondamentaux décrivent chaque risque :

- **Probabilité du risque** : chance que l’événement défavorable survienne. Mathématiquement, elle est strictement comprise entre zéro et un (0 < p < 1). Une probabilité de 0 décrit l’impossible et une probabilité de 1 une certitude, pas un risque incertain.
- **Impact du risque (préjudice)** : gravité des conséquences si le risque se réalise, mesurée en pertes financières, retard, perturbation des utilisateurs, amendes réglementaires, atteinte à la réputation ou préjudice de sécurité.

La combinaison de la probabilité et de l’impact donne le **niveau de risque**, score de priorité qui sert à choisir l’urgence et l’ampleur de la réponse. Un niveau élevé demande un traitement plus fort et une attention plus précoce.

Trois méthodes permettent de déterminer ce niveau :

- **Quantitative** : multiplie probabilité et impact numériques. Par exemple, une probabilité de 0.4 multipliée par un coût de panne de `$50,000` donne une exposition attendue de `$20,000`.
- **Qualitative** : associe des catégories comme Faible, Moyen et Élevé dans une **matrice des risques**. Une probabilité élevée combinée à un impact élevé peut donner un niveau Critique.
- **Hybride** : utilise des échelles numériques, par exemple de 1 à 5 pour la probabilité et l’impact, calcule un score entre 1 et 25, puis regroupe les résultats en bandes colorées Faible, Moyen, Élevé et Critique.

L’utilisation de l’analyse et du contrôle des risques pour sélectionner, prioriser et gérer les activités de test s’appelle le **test fondé sur les risques**. Il applique directement le principe selon lequel les tests exhaustifs sont impossibles, en consacrant les vérifications les plus poussées aux défaillances qui feraient le plus de dégâts.

## Risques projet et risques produit

ISTQB CTFL v4.0 distingue deux catégories de risques de test (FL-5.2.2, K2). Les confondre mène à de mauvaises réponses : davantage de tests de valeurs limites ne résoudront pas le manque de personnel chez un fournisseur.

| Dimension | Risques projet | Risques produit |
|---|---|---|
| **Objet** | Gestion du projet de test et du processus de livraison | Caractéristiques de qualité du logiciel lui-même, en lien avec ISO/IEC 25010 |
| **Catégories fréquentes** | Organisation : livrables en retard, estimations incorrectes, coupes budgétaires ; personnes : manque de compétences, conflit, roulement ou mauvaise communication ; technique : dérive de périmètre ou outillage insuffisant ; fournisseur : retards ou insolvabilité | Défauts fonctionnels : fonctions manquantes ou calculs erronés ; fiabilité : plantages ; efficacité des performances : lenteur ou mauvais algorithmes ; utilisabilité : interface confuse ; sécurité : vulnérabilités ; maintenabilité : architecture médiocre |
| **Conséquences** | Échéances manquées, dépassement de budget, réduction du périmètre, objectifs de test non atteints | Utilisateurs insatisfaits, perte de revenus ou de confiance, préjudice tiers, surcharge du support, coûts de maintenance, amendes, voire blessures ou décès dans un système critique |
| **Exemple télémédecine** | Retard de deux jours du fournisseur de passerelle SMS ; congé de l’ingénieur principal en automatisation | Alerte d’interaction médicamenteuse inactive ; fenêtre de confirmation déroutante pour le personnel |
| **Responsable principal de l’atténuation** | Responsable test, chef de projet, responsable livraison ou achats | Développeurs, architectes, responsable produit, spécialistes sécurité et testeurs |

Un **risque projet peut causer un risque produit** s’il n’est pas maîtrisé. Si un ingénieur en automatisation est absent et personne ne prend en charge la régression, un défaut de calcul peut passer en production. Gardez malgré tout les deux catégories distinctes dans le registre, car leurs mesures d’atténuation précoce diffèrent.

:::predict Une startup de paiement découvre deux risques le même matin : (1) la licence de son outil cloud de test de charge expire trois jours avant les tests de pointe ; (2) la logique d’arrondi monétaire pourrait perdre une fraction de cent lors des remboursements. Lequel est un risque projet et lequel un risque produit ?
L’expiration de la licence de test de charge est un **risque projet** (technique ou fournisseur) qui affecte le calendrier et la capacité d’exécution des tests. L’erreur d’arrondi monétaire est un **risque produit** (exactitude fonctionnelle) qui affecte les clients et la conformité financière.
:::

## Analyse des risques produit : identification et évaluation

La gestion des risques comprend deux activités continues : **l’analyse des risques**, pour les comprendre, et le **contrôle des risques**, pour agir et vérifier les résultats. En test, l’**analyse des risques produit** crée une compréhension commune afin de concentrer l’effort là où il réduit le plus efficacement le risque résiduel. Elle commence idéalement tôt dans le cycle de développement, lors du recueil des exigences ou de la planification de version, avant même que le code existe.

Elle comprend deux sous-activités (FL-5.2.3, K2) :

1. **Identification des risques** : dresser une liste complète des problèmes possibles. Solliciter plusieurs points de vue (responsables produit, développeurs, testeurs, support, conformité et parfois utilisateurs du domaine) par brainstorming, ateliers structurés, entretiens, examen des défauts historiques, listes de contrôle ou diagrammes de cause à effet.
2. **Évaluation des risques** : classer les risques (sécurité, performances, exactitude de facturation, etc.), attribuer probabilité et impact, calculer leur niveau, les classer par priorité et proposer des options de traitement. Les risques d’une même catégorie partagent parfois une mesure d’atténuation : les contournements d’autorisation peuvent par exemple relever d’une suite automatisée de sécurité API et d’une revue de matrice des rôles.

L’analyse des risques produit détermine directement le **périmètre** et l’**exhaustivité** des tests :

- **Périmètre** : choisir les fonctions, intégrations et parcours à tester ; limiter les zones à faible risque à des vérifications de fumée légères.
- **Niveaux et types de test** : choisir composant, intégration, système ou acceptation, ainsi que les types adaptés, comme les tests de charge pour le débit ou les tests d’intrusion pour l’injection.
- **Techniques et objectifs de couverture** : appliquer des techniques plus strictes, par exemple BVA à 3 valeurs ou couverture de branches plutôt que d’instructions, à la logique à risque élevé.
- **Estimation d’effort** : affecter davantage d’heures et de cas de test aux modules risqués qu’aux pages d’information statiques.
- **Priorisation** : programmer en premier les tests des risques les plus élevés, afin de détecter tôt les défauts critiques tant qu’il reste du temps pour les corriger.
- **Activités hors test** : déterminer si des protections supplémentaires s’imposent, comme une refonte architecturale, un audit formel du code, un déploiement canari ou une formation supplémentaire.

## Contrôle des risques produit : atténuation, acceptation, transfert et urgence

Après l’analyse vient le **contrôle des risques produit** (FL-5.2.4, K2). Il combine l’**atténuation** (exécuter des actions pour diminuer le niveau) et la **surveillance** (vérifier leur effet, recueillir des données pour affiner les estimations et détecter de nouveaux risques).

Quatre stratégies s’appliquent aux risques produit analysés :

1. **Atténuation ou réduction** : diminuer activement la probabilité, l’impact ou les deux. Les tests atténuent principalement le risque produit en détectant tôt les défauts pour les corriger avant livraison. Moyens possibles : affecter des testeurs spécialisés, accroître l’indépendance, effectuer des revues statiques et analyses statiques, renforcer les techniques et objectifs de couverture, lancer des tests non fonctionnels ciblés et exécuter des suites dynamiques et de régression.
2. **Acceptation** : décider de ne pas investir davantage dans l’atténuation parce que son coût dépasse le préjudice attendu ou que le risque résiduel respecte la tolérance des parties prenantes. Cette acceptation doit être délibérée, documentée et approuvée par une personne responsable des conséquences, jamais due à une négligence involontaire.
3. **Transfert** : transférer à un tiers les conséquences financières ou opérationnelles, par exemple par une assurance responsabilité cyber, un contrat avec un prestataire de paiement externe pour l’exposition PCI liée au stockage des cartes, ou des indemnités de niveau de service avec un fournisseur. Le transfert réduit généralement l’impact pour l’organisation, sans éliminer le défaut logiciel.
4. **Planification d’urgence** : préparer une procédure de repli qui ne s’active *que si* le risque se réalise en production : indicateurs de fonctionnalité pour revenir immédiatement en arrière, coupe-circuit qui désactive un widget de recommandation surchargé ou procédure manuelle de fax à la pharmacie si la prescription électronique est indisponible.

:::warning Les tests réduisent le risque produit sans le ramener à zéro
Même des tests approfondis fondés sur les risques laissent un **risque résiduel**. Ils détectent des défauts dans les chemins et conditions examinés, mais ne peuvent prouver l’absence de toute défaillance pour chaque entrée et environnement futurs. Associez l’atténuation par les tests à une surveillance et à des procédures de retour arrière ou d’urgence claires pour les parcours critiques en production.
:::

## Scénario interactif : triage des risques produit en télémédecine

Suivez deux décisions liées au lancement du renouvellement d’ordonnances. Choisissez une réponse correspondant au type et au niveau réel du risque.

```oca-lab
{
  "id": "ctfl-l-5-2-risk-triage",
  "type": "branch",
  "title": "Triage de l’analyse et du contrôle des risques produit",
  "prompt": "Il reste cinq jours de test avant le lancement des renouvellements d’ordonnance dans 40 cliniques. Triez le scénario au risque le plus élevé et choisissez la mesure de contrôle la plus forte.",
  "trademark": "ISTQB est une marque déposée de l’International Software Testing Qualifications Board. OpenCert Academy est indépendante et n’est ni affiliée à l’ISTQB ni approuvée par celui-ci.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Quatre risques sont inscrits au tableau. Lequel exige immédiatement une atténuation du risque produit avec une conception et une exécution de tests plus approfondies ?",
      "choices": [
        {
          "label": "Le fournisseur de la passerelle SMS de préproduction a livré son environnement de test avec deux jours de retard",
          "verdict": "avoid",
          "outcome": "Un risque projet a été classé à tort comme risque produit",
          "explain": "Le retard de l’environnement du fournisseur est un risque projet (fournisseur) qui menace le calendrier. Escaladez-le à la direction de projet ou simulez temporairement la passerelle, au lieu de consacrer les heures de tests cliniques à un risque de défaut logiciel."
        },
        {
          "label": "L’alerte d’interaction médicamenteuse peut ne pas se déclencher pour des médicaments incompatibles (probabilité moyenne, impact catastrophique pour la sécurité du patient)",
          "next": "control",
          "verdict": "best",
          "outcome": "Le risque produit le plus élevé est priorisé d’abord",
          "explain": "Même avec une probabilité moyenne, un préjudice catastrophique pour le patient donne un niveau Critique. Le test fondé sur les risques place ce risque produit en tête, avec revue clinique spécialisée et couverture de test la plus stricte."
        },
        {
          "label": "La police d’une bannière marketing est un pixel plus étroite sur une ancienne tablette (faible probabilité, impact cosmétique)",
          "verdict": "avoid",
          "outcome": "Un risque cosmétique de faible impact passe avant la sécurité des patients",
          "explain": "Une probabilité faible et un impact négligeable donnent un niveau Faible. Y investir les jours limités avant livraison va à l’encontre du test fondé sur les risques. Ce risque peut être accepté avec justification ou reporté."
        }
      ]
    },
    "control": {
      "prompt": "Les développeurs ont corrigé le moteur d’alerte ; il reste trois jours avant le lancement. Quelle combinaison de mesures de contrôle produit est la plus forte ?",
      "choices": [
        {
          "label": "Transférer le risque avec la seule assurance fournisseur et sauter les tests de régression pour respecter la date de lancement",
          "verdict": "avoid",
          "outcome": "Dépendance dangereuse au transfert de risque",
          "explain": "L’assurance peut compenser des frais juridiques après un préjudice, mais elle n’empêche pas un patient de recevoir des médicaments incompatibles. Un risque élevé pour la sécurité des patients exige une atténuation active avant la livraison."
        },
        {
          "label": "Affecter un testeur indépendant connaissant le domaine, exécuter une analyse statique ainsi que des tests par table de décision et aux limites des règles d’interaction, relancer la régression et préparer un retour arrière avec indicateur de fonctionnalité",
          "verdict": "best",
          "outcome": "Atténuation en couches associée à un plan d’urgence",
          "explain": "Un contrôle solide associe des vérifications statiques préventives, des tests dynamiques ciblés à forte couverture par des testeurs compétents et indépendants, puis un plan d’urgence concret (retour arrière et contrôle manuel par un clinicien) si un cas limite inattendu apparaît en production."
        },
        {
          "label": "Accepter verbalement le risque restant pendant le point quotidien, car les développeurs ont confiance dans leur correctif",
          "verdict": "avoid",
          "outcome": "Acceptation informelle et non vérifiée du risque",
          "explain": "La confiance des développeurs ne constitue pas une preuve de test. Un risque critique pour la sécurité des patients exige une vérification formelle et une gouvernance de direction, pas une acceptation verbale informelle."
        }
      ]
    }
  }
}
```

:::exam-lens Pièges de gestion des risques au CTFL v4.0
Commencez par déterminer si l’énoncé décrit un **risque projet** (livraison, budget, effectif, fournisseur, outils ou dérive du périmètre) ou un **risque produit** (défaillance d’un attribut de qualité visible aux utilisateurs ou parties prenantes). Méfiez-vous des formulations absolues : la probabilité est entre 0 et 1, l’acceptation exige une évaluation consciente des parties prenantes et le transfert déplace les **conséquences**, pas le défaut. Enfin, la **surveillance des risques** n’est pas une formalité ponctuelle : elle vérifie l’efficacité des mesures et détecte les nouveaux risques introduits par les changements tardifs du code.
:::
