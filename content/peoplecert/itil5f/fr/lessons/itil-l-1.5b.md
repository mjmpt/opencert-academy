---
id: itil-l-1.5b
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.5]
lang: fr
title: "Clients, utilisateurs, sponsors et partenaires"
summary: "Distinguez client, utilisateur, sponsor et partenaire dans les décisions liées aux relations de service."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["Who is ITIL (Version 5) aimed at overall", "continual improvement"]
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Différend sur le calcul scientifique universitaire
Une université exploite un service de calcul haute performance utilisé quotidiennement par des doctorants, financé sur les budgets des facultés, parrainé par le vice-président délégué et co-exploité avec un partenaire cloud externe. Pour réduire la dépense trimestrielle, la direction abaisse les quotas de stockage du jour au lendemain. Le sponsor salue l'économie budgétaire, les chercheurs perdent des simulations en cours et achètent du stockage cloud personnel sans autorisation, et le partenaire externe signale le non-respect d'une clause d'engagement minimal. Distinguer les voix de **client**, **utilisateur**, **sponsor** et **partenaire** est indispensable avant tout arbitrage de service.
:::

## Séparer le versant consommateur : Client, Utilisateur et Sponsor

« Consommateur de service » est un terme générique qui recouvre trois rôles distincts dont les priorités s'opposent souvent dans les grandes organisations :

| Rôle consommateur | Exemple universitaire | Angle prioritaire | Autorité de décision habituelle |
|---|---|---|---|
| **Utilisateur (User)** | Doctorants exécutant des simulations | Réalisation quotidienne des tâches, rapidité, fiabilité et clarté | Utilise le service, remonte l'expérience, adopte ou crée des contournements |
| **Client (Customer)** | Gestionnaires budgétaires de faculté fixant les besoins | Exigences de service et résultats face à la dépense globale | Définit les exigences, choisit les offres et valide le financement départemental |
| **Sponsor** | Vice-président délégué soutenant l'IT recherche | Alignement stratégique, risque institutionnel et retour sur investissement | Autorise le budget global et porte l'engagement institutionnel |

Notez combien **le pouvoir d'achat diffère de l'expérience d'usage**. Une coupe de quota qui ravit le **sponsor** sur une présentation financière peut néanmoins ruiner les résultats quotidiens de l'**utilisateur**, provoquant du shadow IT qui efface l'économie apparente. Lorsque les doctorants perdent des calculs actifs du jour au lendemain, ils n'acceptent pas passivement un ralentissement : ils utilisent les cartes bancaires de laboratoire pour louer des espaces cloud externes non autorisés, créant de nouveaux risques de sécurité et de gouvernance des données en plus de coûts doublons. Une gouvernance efficace met ouvertement les deux réalités sur la table afin que le **propriétaire de service** responsable conçoive des mesures d'atténuation (niveaux d'archivage, délais de grâce pour terminer les tâches et préavis de migration de 30 jours) avant d'appliquer les restrictions budgétaires.

En pratique, séparer ces trois voix consommatrices évite trois erreurs fréquentes de décision :
- **Coupes budgétaires sans protection des travaux** : Des sponsors approuvent une baisse en pourcentage sans que personne n'organise la migration sûre des tâches actives.
- **Surenchère fonctionnelle non financée** : Des utilisateurs réclament des performances premium sans accord budgétaire du client, rendant l'exploitation financièrement intenable.
- **Absence de communication de transition** : Les clients signent des changements de règle avec l'IT, tandis que les utilisateurs quotidiens les découvrent au moment où leur flux en production casse.

## Fournisseurs externes (Suppliers) contre Partenaires sur le versant externe

Toutes les organisations externes ne relèvent pas du même modèle de gouvernance :

- **Fournisseur externe (Supplier)** : fournit des biens ou services clairement délimités selon un contrat formel assorti de spécifications, livrables et pénalités de niveau de service définis (par exemple, livraison standard de portables ou liaisons réseau normalisées). Les évolutions passent surtout par avenants contractuels et avoirs de SLA.
- **Partenaire (Partner)** : collabore étroitement avec l'organisation vers un **résultat métier partagé**, impliquant généralement planification conjointe, transparence sur la feuille de route et clauses de risque ou gouvernance partagés (par exemple, un partenaire cloud scientifique qui coconçoit l'architecture du cluster, la capacité de débordement et les contrôles de résidence des données).

Traiter un **partenaire** stratégique comme un fournisseur transactionnel à distance prive d'une résolution conjointe des problèmes et expose à enfreindre des clauses de préavis ou d'engagement minimal. À l'inverse, traiter un **fournisseur externe** étroit comme un partenaire ouvert crée des attentes informelles que personne n'a budgétées au contrat. Avant d'annoncer toute modification de quota, de palier ou d'architecture, le propriétaire de service vérifie délais de préavis et obligations conjointes avec les achats et le responsable de compte du partenaire.

## Évolution du poids des rôles sur le cycle de vie du service

Les mêmes personnes occupent ces rôles tout au long de l'année, mais leur poids opérationnel change selon la phase :

1. **Phase de stratégie et d'investissement** : Les rôles **Sponsor** et **Client** dominent les décisions sur le financement, les priorités et les critères d'acceptation.
2. **Phase de conception et de transition** : **Client**, **représentants des Utilisateurs** et **Partenaires** façonnent flux de travail, clauses de préavis et contrôles de préparation.
3. **Exploitation en production et amélioration** : Les **Utilisateurs** fournissent les preuves quotidiennes les plus nettes via adoption, défauts et contournements, tandis que **Client** et **Sponsor** vérifient si la valeur continue justifie la dépense.

```text
Registre des arbitrages entre parties prenantes (changement de quota de stockage de recherche) :
- Utilisateurs (doctorants) : interruption des traitements actifs -> parcours de migration vers les archives sur 30 jours requis
- Client (facultés) : besoin de paliers prévisibles de refacturation du stockage par laboratoire
- Sponsor (vice-président adjoint) : réduction de 12 % du coût trimestriel du stockage requise
- Partenaire (fournisseur cloud) : la clause d’engagement minimal exige un préavis de 45 jours avant le passage à un palier inférieur
- Responsable redevable : le responsable du service de recherche coordonne le déploiement par étapes sans perte de traitements
```

### Résoudre l'arbitrage de stockage universitaire sans briser recherche ni contrats

À l'aide du relevé d'arbitrage ci-dessus, le Propriétaire du service Recherche séquence le changement de quota en quatre étapes concrètes au lieu d'une coupure nocturne brutale :
1. **Vérifier d'abord les clauses contractuelles du partenaire** : Confirmez le préavis de 45 jours lié à la clause d'engagement minimal cloud afin que l'université ne déclenche pas une pénalité évitable annulant les 12 % d'économie visés.
2. **Protéger les calculs actifs des utilisateurs** : Introduisez un niveau d'archivage froid et offrez aux doctorants une fenêtre de migration de 30 jours avec protection automatique des simulations en cours jusqu'à achèvement propre.
3. **Aligner les règles de refacturation clients** : Convenez de paliers prévisibles par laboratoire avec les gestionnaires budgétaires de faculté afin que les équipes très consommatrices financent leur croissance sans pénaliser les petits laboratoires.
4. **Contrôler la baisse du shadow IT** : Surveillez les dépenses cloud personnelles non autorisées et les tickets support sur les deux trimestres suivants pour prouver que la baisse des coûts tient sans nuire à la production scientifique.

### Pourquoi la confusion des rôles envenime conflits budgétaires et fournisseurs

Lorsqu'un dirigeant porte seul la casquette Sponsor sans vérifier les impacts Client et Utilisateur, les objectifs d'économie deviennent des directives fragiles. Dans le cas universitaire, le vice-président délégué voit une baisse de 12 % sur une diapositive trimestrielle, pendant que les Clients facultaires voient glisser leurs échéances de bourses et que les Utilisateurs doctorants contournent toute gouvernance du campus. Parallèlement, le Partenaire cloud invoque le préavis de 45 jours sur engagements minimums, transformant une coupure nocturne non coordonnée en différend contractuel. Rassembler les quatre angles dans un relevé partagé d'arbitrage avant d'exécuter un changement de palier ou de quota maintient alignés rigueur financière, continuité scientifique et engagements partenaires sous le Propriétaire de service.

### Différencier des options d'examen proches sur itil-1.5b

Lorsque les scénarios examinent les rôles des parties prenantes à travers des chaînes complexes de financement et de livraison, appliquez trois vérifications rapides :
- Distinguez **Utilisateur** (accomplit les tâches quotidiennes), **Client** (définit les besoins et paie sur budget départemental) et **Sponsor** (autorise l'investissement global et le cap stratégique).
- Distinguez **Fournisseur externe (Supplier)** (livrables contractuels bornés) de **Partenaire** (planification partagée, risque partagé et responsabilité conjointe du résultat).
- Rejetez les réponses où la signature budgétaire d'un Client ou Sponsor suffit sans vérifier l'impact sur les tâches Utilisateur ni les délais de préavis du Partenaire sous le Propriétaire de service responsable.

:::predict Anticipez avant de vérifier : un gestionnaire budgétaire de faculté (**client**) valide la suppression du support par messagerie instantanée en soirée pour économiser du budget, sans consulter les doctorants (**utilisateurs**) qui lancent leurs calculs de nuit sur le cluster. Deux mois plus tard, les chercheurs achètent des crédits de calcul externes sur cartes de laboratoire. Quelle erreur de gouvernance s'est produite ?
**Le pouvoir d'achat a primé sur l'expérience utilisateur sans plan explicite d'arbitrage ni d'atténuation.** Le client détient l'autorité budgétaire, mais ignorer la réalité des tâches utilisateur déclenche des contournements clandestins qui affaiblissent autant la maîtrise des coûts que la gouvernance.
:::

:::warning Pièges du mélange de rôles dans les décisions de gouvernance
- **Laisser le payeur parler au nom des utilisateurs quotidiens** : une approbation exécutive ou budgétaire ne prouve jamais que les tâches réelles continuent de fonctionner.
- **Laisser les utilisateurs engager seuls les budgets** : la frustration utilisateur est une preuve essentielle, mais les décisions financières relèvent du client et du sponsor.
- **Ignorer les clauses contraignantes du partenaire** : les partenariats collaboratifs comportent toujours des règles contractuelles de préavis, capacité et consentement à vérifier avant d'annoncer des dates.
- **Fusionner Sponsor et Propriétaire de service** : le sponsor appuie le financement ; le propriétaire de service gère le risque opérationnel et les arbitrages équilibrés.
:::

:::exam-lens Points de contrôle parties prenantes de l'objectif itil-1.5 d'ITIL Foundation (Version 5)
- Distinguez **Utilisateur** (consomme au quotidien), **Client** (définit les besoins et paie) et **Sponsor** (autorise le budget et soutient l'investissement stratégique).
- Séparez **Fournisseur externe** (livrables définis par contrat) de **Partenaire** (planification conjointe collaborative et responsabilité partagée du résultat).
- Lorsque les cibles d'économie du sponsor entrent en conflit avec l'expérience utilisateur, choisissez la réponse qui expose les deux jeux de preuves, vérifie les clauses partenaires et place l'arbitrage et l'atténuation sous le propriétaire responsable.
:::
