---
id: itil-l-7.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.1]
lang: fr
title: "ITIL et DevOps"
summary: "Expliquez comment ITIL et DevOps se complètent dans le cycle de vie des produits et des services."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "FAQ ITIL (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Blocage entre le pipeline de publication et le comité des changements
Une équipe d'ingénierie produit numérique construit et teste plusieurs fois par jour avec des pipelines CI/CD automatisés. Pourtant, les publications attendent trois semaines une signature mensuelle du comité consultatif des changements. Les opérations résistent aux déploiements rapides, car l'ingénierie livre sans tableaux de surveillance, sans guides de support et sans retour arrière testé. Pour sortir de l'impasse, il faut reconnaître qu'**ITIL et DevOps sont complémentaires** dans un même cycle de vie des produits et des services.
:::

## Complémentarité, pas rivalité : les apports à un même cycle de vie

Présenter « ITIL contre DevOps » comme une rivalité est une erreur classique. Les deux approches résolvent des parties différentes de la création de valeur numérique de bout en bout :

- **DevOps sans discipline de service ITIL** livre vite du code accompagné d'une dette opérationnelle mal documentée, sans alignement fournisseur ni seuils de risque clairs, et avec une reprise d'incident inconstante.
- **ITIL sans le retour rapide de DevOps** gouverne des lots de publication rares et lents. Les équipes apprennent des réactions des consommateurs des mois plus tard et s'appuient sur des documents manuels au lieu de preuves automatisées.

Dans un cycle de vie commun, **DevOps apporte la vitesse, l'automatisation et le retour rapide**. **ITIL apporte les objectifs de service, la gouvernance des risques et les pratiques structurées du cycle de vie**. Ensemble, ces apports réduisent la file d'attente de trois semaines du comité sans exposer la production à des déploiements impossibles à surveiller ou à récupérer.

### L'habilitation des changements graduée par le risque accélère CI/CD

Un comité mensuel traite parfois une petite correction CSS comme une migration risquée de schéma de base de données de paiement. Une **habilitation des changements graduée par le risque** relie mieux les deux contextes :

- **Changements standard préautorisés :** les publications courantes et réversibles qui passent les tests automatisés, les contrôles de sécurité, la revue par les pairs et la vérification du retour arrière peuvent être déployées par le pipeline si le service reste dans son budget mensuel d'erreurs.
- **Changements normaux évalués selon le risque :** une modification de schéma à fort impact, un remplacement de passerelle de paiement tierce ou un changement réglementaire reçoit une revue ciblée par les pairs et les responsables du risque, appuyée par les mêmes preuves du pipeline plutôt que par des formulaires manuels.
- **Changements d'urgence :** une correction critique d'incident suit une voie accélérée avec l'approbation d'un responsable de service nommé et une documentation obligatoire après mise en œuvre. La vitesse n'efface pas la traçabilité.

## Points d'articulation entre DevOps et les pratiques ITIL

| Capacité du cycle de vie | Apport de DevOps | Apport d'ITIL | Résultat combiné |
|---|---|---|---|
| **Décisions de changement** | Tests automatisés, revue de code, analyses de sécurité et journaux de déploiement immuables | Niveaux de risque, préautorisation des changements standard et gouvernance de l'**habilitation des changements** | Les changements peu risqués passent avec les preuves vérifiées ; les plus risqués sont escaladés proprement |
| **Fiabilité et exploitabilité** | Infrastructure as code, télémétrie, retour arrière automatisé et responsabilité produit d'astreinte | **Objectifs de niveau de service (SLO)**, budgets d'erreurs et responsabilité d'un responsable de service | Surveillance, guides d'exploitation et retour arrière font partie du critère de fin avant publication |
| **Apprentissage des défaillances** | Revues d'incident sans blâme et corrections rapides | **Gestion des incidents**, **gestion des problèmes** et **amélioration continue** | Les incidents répétés deviennent des corrections permanentes dans le backlog produit |
| **Mesure de la valeur** | Fréquence de déploiement, délai de changement et temps moyen de rétablissement | Résultats consommateurs de bout en bout, expérience et coût total du service | La vitesse et la stabilité progressent ensemble au lieu de se sacrifier l'une l'autre |

## Remplacer les murs de transfert par une responsabilité partagée

Le transfert traditionnel, où l'ingénierie « jette le code par-dessus le mur » aux opérations, ralentit les publications et fragilise la production. Une adoption conjointe de DevOps et d'ITIL supprime ce mur de deux façons :

1. **Les preuves automatisées remplacent les signatures papier.** L'habilitation des changements consomme les résultats CI/CD, les revues par les pairs et l'état du budget d'erreurs depuis le pipeline, au lieu de demander des captures d'écran pour des formulaires.
2. **La responsabilité du service est partagée.** Les équipes produit incluent la surveillance, les alertes, les guides et les tests de retour arrière dans chaque sprint. Un responsable de service suit les résultats consommateurs, les dépendances fournisseurs et l'amélioration continue pendant tout le cycle de vie.

```text
Contrat de publication DevOps et ITIL :
- Cible :       SLO de paiement à 99,9 % et budget d'erreurs mensuel défini par le responsable
- Preuve :      tests automatisés, analyse de sécurité, revue par les pairs, retour arrière vérifié
- Règle :       autoriser automatiquement le niveau standard si le pipeline passe et le budget restant > 20 %
- Retour :      lier les incidents P1/P2 et les problèmes au backlog du prochain sprint
```

### Appliquer les budgets d'erreurs et le critère de fin

Supposons que trois déploiements rapides provoquent des délais d'attente du paiement et consomment 85 % du budget d'erreurs mensuel en dix jours. Il n'en reste que 15 %, sous le seuil de 20 %. L'autorisation automatique est alors suspendue. La capacité du sprint passe des nouvelles fonctions à l'analyse des causes par la gestion des problèmes, à l'amélioration de la télémétrie et au renforcement du retour arrière, jusqu'à la stabilisation du service.

Pour évaluer le partenariat chaque mois, vérifiez trois faits opérationnels :

1. La proportion de publications standard du pipeline déployées sans délai d'un comité manuel, tout en respectant le SLO de 99,9 %.
2. La présence d'alertes de surveillance, de guides de support et de scripts de retour arrière testés dans le critère de fin de chaque sprint.
3. La proportion des causes racines d'incidents récurrents P1/P2 transférées directement au backlog du prochain sprint produit.

### Rendre réelle la responsabilité de construction et d'exploitation

Supprimer le mur de transfert ne consiste pas à renommer l'équipe des opérations « DevOps ». Dans l'équipe produit numérique, chaque sprint réserve explicitement du temps à la préparation opérationnelle et à la fiabilité :

- **Inclure l'exploitabilité dans le critère de fin.** Une fonction de paiement n'est pas terminée à la fusion du code dans main. Des alertes de santé automatisées, des guides de support à jour et un retour arrière vérifié doivent accompagner la même pull request.
- **Relier les revues sans blâme à la gestion des problèmes.** Après un déploiement qui provoque des erreurs de paiement, ingénieurs et analystes support font une revue commune de 30 minutes dans les 48 heures. Ils isolent les causes et ajoutent des tests de régression au pipeline au lieu de se renvoyer la faute entre files de tickets.
- **Utiliser un tableau de résultats commun.** Gestionnaires produit et responsables des opérations examinent ensemble la fréquence et le délai des déploiements, le taux de paiements terminés, l'état du budget d'erreurs et le coût de support par transaction. Cela évite de célébrer 20 déploiements hebdomadaires pendant que la fiabilité pour les clients se dégrade.

### Distinguer les réponses d'examen proches pour itil-7.1

- Rejetez les options qui présentent DevOps comme un remplacement d'ITIL ou imposent la signature manuelle du comité pour chaque publication CI/CD courante.
- Préférez les options où les preuves de test, de sécurité et de revue CI/CD alimentent directement une habilitation des changements graduée, gouvernée par des SLO et budgets d'erreurs.
- Choisissez la responsabilité partagée du cycle de vie, avec surveillance, guides et retour arrière intégrés, et la gestion des problèmes qui alimente les backlogs produit.

:::predict Prédisez avant de vérifier : une équipe automatise le déploiement continu et publie 20 fois par semaine, mais les échecs de paiement client doublent. Elle a ignoré son budget d'erreurs et omis les tableaux de surveillance. Quel volet du partenariat DevOps et ITIL manque ?
**La gouvernance de service ITIL et les objectifs de fiabilité : SLO, budget d'erreurs, normes d'exploitabilité et retour de la gestion des problèmes.** L'automatisation exécute les étapes répétables de construction et de déploiement. La gouvernance ITIL définit les seuils de résultat et les contrôles de risque que le pipeline doit prouver avant de publier.
:::

:::warning Anti-modèles fréquents avec ITIL et DevOps
- Traiter ITIL et DevOps comme incompatibles. Ils renforcent ensemble un cycle de vie.
- Envoyer toutes les publications automatisées peu risquées à un comité mensuel. Utilisez les preuves du pipeline et une autorisation graduée par risque.
- Mesurer seulement le nombre de déploiements. Une fréquence élevée sans résultat consommateur ni mesure de stabilité décrit du mouvement, pas de la valeur.
- Laisser les incidents récurrents dans les files du service desk. Reliez la gestion des problèmes aux backlogs d'ingénierie produit.
:::

:::exam-lens Repères pour l'objectif itil-7.1 d'ITIL Foundation (Version 5)
- Choisissez la **complémentarité** : ITIL et DevOps travaillent dans un même cycle de vie.
- Repérez les articulations : preuves CI/CD vers l'habilitation des changements, SLO et budgets d'erreurs comme critères de publication, données d'incident et de problème vers les backlogs produit.
- Préférez une responsabilité partagée et l'exploitabilité intégrée aux murs entre construction et exploitation.
:::
