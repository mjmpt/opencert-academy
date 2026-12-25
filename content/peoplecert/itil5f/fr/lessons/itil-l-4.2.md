---
id: itil-l-4.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.2]
lang: fr
title: "Les sept principes directeurs"
summary: "Expliquer les sept principes directeurs et comment ils interagissent dans la prise de décision."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Guiding Principles", "make better decisions"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue d'automatisation du rapprochement des factures
Un centre de services partagés financiers prévoit d'automatiser le rapprochement des factures fournisseurs. Lors de la réunion de lancement, l'exploitation invoque « se concentrer sur la valeur » pour exiger une vitesse immédiate, les comptables invoquent « opter pour la simplicité et la pratique » pour défendre d'anciennes validations manuelles et l'audit interne exige qu'aucun changement n'avance sans preuves transparentes. Lorsque les équipes brandissent les principes directeurs d'ITIL comme des slogans isolés, les décisions s'enlisent. Une gestion efficace applique les **sept principes directeurs** ensemble comme un système interactif.
:::

## Les sept principes directeurs d'ITIL en action

Chaque principe directeur est une recommandation universelle qui guide les décisions, quelle que soit la taille de l'organisation, sa pile technique ou sa structure de gouvernance. Connaissez précisément les sept intitulés et associez chacun à des comportements concrets observables :

| Principe directeur | Comportement observable en pratique | Application au rapprochement des factures |
|---|---|---|
| **1. Se concentrer sur la valeur** | Relier directement ou indirectement chaque activité aux résultats, coûts, risques et à l'expérience du consommateur | Définir un gain de temps de cycle et une baisse d'erreurs validés par l'audit, non un nombre brut d'automatisations |
| **2. Commencer là où vous êtes** | Mesurer et observer directement la réalité actuelle avant de tout reconstruire ; réutiliser ce qui fonctionne | Inventorier les contrôles de factures existants, les taux d'exception et le savoir des équipes avant de reconcevoir |
| **3. Progresser par itérations avec des retours** | Découper les grands changements en petits incréments testables et s'adapter selon les retours réels | Piloter le rapprochement automatisé sur une seule famille de fournisseurs à faible risque avant le déploiement global |
| **4. Collaborer et promouvoir la visibilité** | Associer tôt les groupes concernés et publier ouvertement le travail réel, les goulots et les indicateurs | Partager chaque semaine la précision du pilote et les tendances d'exceptions avec la finance, l'audit et les fournisseurs |
| **5. Penser et travailler de façon holistique** | Examiner comment personnes, processus, technologies et partenaires interagissent sur tout le flux | Prendre en compte ensemble les pics de fin de mois, les délais de paiement fournisseurs et les pistes d'audit |
| **6. Opter pour la simplicité et la pratique** | Employer le nombre minimal d'étapes nécessaires au résultat ; supprimer les étapes sans valeur ajoutée | Éliminer les visas manuels redondants tout en conservant les contrôles légaux obligatoires |
| **7. Optimiser et automatiser** | Simplifier et stabiliser d'abord le flux de travail, puis automatiser les tâches répétitives bien maîtrisées | Automatiser des règles de facturation éprouvées à faible exception uniquement après avoir éliminé l'encombrement manuel |

## Séquencer les principes plutôt que citer des slogans isolés

Les décisions réelles reposent rarement sur un seul principe. Appliquer un principe sans les autres entraîne des échecs prévisibles :
- **Automatiser sans simplifier** (**Optimiser et automatiser** sans **Opter pour la simplicité et la pratique**) exécute un processus défaillant plus vite et multiplie les exceptions erronées.
- **Simplifier sans vérifier la réalité** (**Opter pour la simplicité et la pratique** sans **Commencer là où vous êtes**) supprime accidentellement un contrôle manuel imposé par une règle fiscale ou légale contraignante.
- **Itérer sans visibilité** (**Progresser par itérations** sans **Collaborer et promouvoir la visibilité**) inquiète les auditeurs et partenaires confrontés à des évolutions rapides sans preuves partagées.

Placez en tête le principe qui répond au risque principal du scénario, puis utilisez les six autres comme garde-fous. Voyez comment chaque garde-fou corrige une décision étroite dans le projet de rapprochement des factures :
- Quand l'exploitation réclame un déploiement instantané au nom de **Se concentrer sur la valeur**, **Commencer là où vous êtes** impose de mesurer d'abord les 35 % actuels d'exceptions manuelles pour ne pas figer des erreurs de codes fiscaux dans le code.
- Quand les comptables défendent les 19 signatures historiques au nom de **Opter pour la simplicité et la pratique** (« ne changez pas notre routine »), **Collaborer et promouvoir la visibilité** réunit audit interne et comptabilité devant un même tableau pour séparer les contrôles légaux obligatoires des habitudes anciennes.
- Quand l'ingénierie veut livrer un seul grand lot d'automatisation sur six mois, **Progresser par itérations avec des retours** découpe le déploiement sur une seule catégorie de fournisseurs à faible risque, prouvant la précision réelle en deux semaines avant d'élargir.
- Quand les développeurs écrivent des scripts RPA directement par-dessus des validations chaotiques par e-mail, **Penser et travailler de façon holistique** associé à **Optimiser et automatiser** impose de standardiser d'abord les formats entrants de factures et de supprimer les étapes redondantes avant d'écrire du code d'automatisation.

## Ancrer les principes dans les routines quotidiennes

Des principes affichés au mur ne changent rien. Ils transforment les résultats lorsqu'ils s'intègrent aux cérémonies existantes de gouvernance et d'exploitation :
- **Revues de planification** : demandent *Quel résultat consommateur cela sert-il (**Se concentrer sur la valeur**) et quels actifs ou données éprouvés de l'exploitation actuelle pouvons-nous réutiliser (**Commencer là où vous êtes**) ?*
- **Revues de conception et d'architecture** : demandent *Comment cela affecte-t-il les fournisseurs en amont, la clôture mensuelle et les pistes d'audit (**Penser et travailler de façon holistique**), et quelles étapes manuelles redondantes pouvons-nous retirer avant d'automatiser (**Opter pour la simplicité et la pratique** suivi d'**Optimiser et automatiser**) ?*
- **Revues de sprint et de mise en production** : demandent *Quel retour réel est arrivé du dernier petit incrément et quelles parties prenantes ont encore besoin d'un accès ouvert aux tendances d'exceptions (**Progresser par itérations avec des retours** et **Collaborer et promouvoir la visibilité**) ?*

### Mener le pilote de rapprochement des factures avec les sept principes

```text
Compte rendu du pilote de rapprochement des factures (7 principes appliqués) :
- Se concentrer sur la valeur : objectif = cycle de paiement fournisseur plus court et aucune exception d’audit
- Commencer là où vous êtes : 19 étapes observées -> 6 contrôles légaux conservés, 7 approbations redondantes supprimées
- Itérer et promouvoir la visibilité : pilote sur 1 catégorie fournisseur pendant 14 jours ; journal quotidien des exceptions consultable en audit
- Penser globalement et optimiser : standardiser la réception des PDF fournisseurs avant de configurer les règles de rapprochement RPA
```

Au bout de quatorze jours, l'équipe des services financiers partagés examine le nombre d'exceptions et les minutes gagnées conjointement avec l'audit interne. Comme les validations redondantes ont été retirées d'abord et la réception fournisseurs standardisée, l'automatisation traite les correspondances simples de manière fiable tandis que les écarts fiscaux complexes restent dirigés vers des gestionnaires formés.

### Éviter le détournement des principes lors de coupes budgétaires et d'incidents urgents

Sous pression budgétaire trimestrielle, des équipes invoquent souvent **Opter pour la simplicité et la pratique** pour justifier de sauter des revues par les pairs, ou citent **Progresser par itérations avec des retours** pour livrer aux comptables des flux insuffisamment testés sans formation. Ces raccourcis enfreignent **Se concentrer sur la valeur** et **Penser et travailler de façon holistique**, car ils reportent des heures cachées de correction d'erreurs sur le personnel en aval. Chaque fois qu'une équipe propose de supprimer une étape, vérifiez d'abord si elle protège une piste d'audit obligatoire, un contrôle de sécurité consommateur ou un contrat de données en amont. La simplicité supprime le gaspillage, jamais les contrôles essentiels de risque.

### Différencier des options d'examen proches sur itil-4.2

Les scénarios d'examen sur les sept principes directeurs vérifient autant l'identification exacte du principe que le **bon ordonnancement** :
- Placez **Commencer là où vous êtes** avant toute refonte de zéro, et placez **Opter pour la simplicité et la pratique** ainsi qu'**Optimiser** strictement avant **Automatiser**.
- Rejetez les options où une équipe brandit un principe (comme **Se concentrer sur la valeur** pour aller vite ou **Optimiser et automatiser** pour réduire les coûts) afin de contourner des contrôles légaux essentiels, ignorer la réalité actuelle ou cacher le travail aux parties concernées.
- Préférez les choix qui combinent **plusieurs principes ensemble** comme garde-fous mutuels à travers des itérations courtes et visibles.

:::predict Anticipez avant de vérifier : un responsable informatique veut déployer immédiatement une automatisation robotisée des processus (RPA) sur un circuit manuel d'approbation de factures en 19 étapes présentant 35 % de reprises et trois signatures managériales redondantes. Quels deux principes directeurs montrent pourquoi automatiser tout de suite suit le mauvais ordre ?
**Opter pour la simplicité et la pratique** et **Optimiser et automatiser.** Vous devez d'abord **optimiser et simplifier** le flux de travail (en supprimant les validations redondantes et en stabilisant les causes de ces 35 % de reprises) avant d'automatiser ; automatiser un processus défectueux ne fait que produire des erreurs plus vite.
:::

:::warning Erreurs courantes avec les principes directeurs
- **Traiter les principes comme des slogans concurrents** : l'absolutisme d'un seul principe ignore les garde-fous apportés par les six autres.
- **Automatiser des flux désordonnés** : simplifiez et stabilisez toujours avant d'introduire l'automatisation.
- **Jeter des contrôles qui fonctionnent** : `Commencer là où vous êtes` exige d'observer directement ce qui fonctionne déjà (et pourquoi les contrôles légaux existent) avant de reconcevoir.
- **Prendre les principes pour des scripts d'exécution** : les principes se situent au niveau d'orientation du système de valeur ; les activités de la chaîne de valeur et les pratiques exécutent le travail.
:::

:::exam-lens Points de décision de l'objectif itil-4.2 d'ITIL Foundation (Version 5)
- Reconnaissez les **sept principes directeurs** par leur nom exact et reliez chacun à un comportement opérationnel concret.
- Ordonnez **Opter pour la simplicité et la pratique** et **Optimiser** strictement avant **Automatiser**.
- Recherchez les réponses qui **combinent plusieurs principes** (par exemple itérer avec des retours visibles en partant de la réalité observée) plutôt que de laisser un principe écraser tous les autres.
:::
