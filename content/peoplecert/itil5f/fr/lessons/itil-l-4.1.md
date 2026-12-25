---
id: itil-l-4.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-4.1]
lang: fr
title: "Le système de valeur ITIL"
summary: "Expliquer les composants du système de valeur ITIL et son objectif."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["ITIL Value System", "value chain activities"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The ITIL Value System and its role in translating opportunity and demand into value", "The four dimensions shaping digital product and service management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Alignement du modèle opérationnel chez un distributeur national
Un distributeur national a exploité pendant des années les terminaux de point de vente en magasin, les services web de commerce électronique et l'informatique logistique des entrepôts selon trois manuels de direction distincts. Chaque silo optimisait ses propres indicateurs, les fournisseurs communs recevaient des avis de changement contradictoires et trois initiatives d'amélioration se disputaient les mêmes spécialistes de bases de données. Le directeur des opérations a besoin d'une vision unique et cohérente du système montrant comment l'**opportunité et la demande** se transforment en **valeur**, sans laisser les silos locaux tirer dans des directions opposées.
:::

## Comment le système de valeur ITIL transforme l'opportunité et la demande en valeur

Le **système de valeur ITIL** (souvent abrégé **SVS** ou système de valeur) décrit comment chaque composant et activité d'une organisation coopèrent comme un système coordonné pour convertir l'**opportunité** (nouvelles ouvertures de marché, potentiel d'automatisation ou gains d'efficacité) et la **demande** (besoins des consommateurs, incidents de support, demandes de changement ou obligations réglementaires) en **valeur** réelle.

Son objectif central est la **cohérence organisationnelle** : remplacer l'optimisation locale en silo par une orientation partagée, des limites claires, une exécution coordonnée et un apprentissage à l'échelle du système. Dans le cas du distributeur national, les équipes TPV en magasin, e-commerce et chaîne d'approvisionnement fonctionnaient auparavant comme trois îlots déconnectés. Même lorsque chaque îlot atteignait ses propres objectifs trimestriels, des avis contradictoires envoyés aux fournisseurs provoquaient des pannes d'entrepôt le vendredi et les ingénieurs bases de données recevaient trois priorités incompatibles simultanément. Relier toutes les équipes au sein d'un seul système de valeur résout ces défaillances sans fusionner chaque spécialiste dans une même ligne hiérarchique plate.

### Suivre l'opportunité et la demande à travers une boucle de gouvernance retail

Observez comment un déclencheur concret unique, comme un pic de retrait en magasin pendant les fêtes ou une mise à jour de conformité des cartes de paiement, traverse le système de valeur lorsqu'il fonctionne comme prévu :
1. **L'opportunité et la demande arrivent** : le commerce électronique anticipe le pic de trafic de retrait tandis que l'exploitation des magasins signale la lenteur de réconciliation des caisses. Les deux déclencheurs entrent dans une file d'admission unique et visible plutôt que dans trois tableurs départementaux séparés.
2. **Les principes directeurs et la gouvernance évaluent la priorité** : la direction examine chaque demande au regard de la valeur consommateur et de la capacité partagée en bases de données, fixe des limites explicites de sécurité et de risque de changement, puis écarte les retouches à faible valeur qui satureraient les spécialistes communs.
3. **La chaîne de valeur et les pratiques de gestion délivrent** : les activités de la chaîne de valeur coordonnent l'engagement des parties prenantes, la planification, la construction et les tests, la transition et le support en magasin, en mobilisant de façon cohérente l'habilitation des changements, la gestion des fournisseurs et la gestion des incidents en magasin, sur le web et en entrepôt.
4. **L'amélioration continue vérifie les résultats effectifs** : les files réelles en caisse, les délais de préparation en entrepôt et les tendances d'incidents retournent dans le système de valeur afin que le cycle suivant supprime les goulots d'étranglement racines plutôt que de répéter des correctifs locaux.

```oca-walkthrough
{
  "id": "itil-l-4-1-value-system",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value System",
  "title": "De l'opportunité et la demande à la valeur via les cinq composants du système de valeur",
  "caption": "L'opportunité et la demande entrent dans le système de valeur, où principes directeurs, gouvernance, chaîne de valeur, pratiques et amélioration continue se coordonnent pour créer de la valeur.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "in", "role": "Entrées", "label": "Opportunité et demande" },
    { "id": "gov", "role": "Orienter", "label": "Principes et gouvernance" },
    { "id": "vc", "role": "Exécuter", "label": "Chaîne de valeur et pratiques" },
    { "id": "ci", "role": "Apprendre", "label": "Amélioration continue" },
    { "id": "val", "role": "Sortie", "label": "Valeur" }
  ],
  "edges": [
    { "from": "in", "to": "gov", "label": "filtrer et prioriser" },
    { "from": "gov", "to": "vc", "label": "direction et limites" },
    { "from": "vc", "to": "ci", "label": "preuves en direct" },
    { "from": "ci", "to": "val", "label": "résultats durables" }
  ],
  "steps": [
    {
      "label": "1. L'opportunité et la demande déclenchent le système",
      "note": "Le travail n'entre que lorsqu'une demande réelle de consommateur, une obligation réglementaire, un écart de performance ou une opportunité stratégique apparaît. Filtrer les entrées évite que le bruit à faible valeur ne sature des spécialistes rares.",
      "activeNodes": ["in"],
      "states": { "in": "Déclencheurs filtrés" },
      "badge": "L'agitation sans déclencheur gaspille une capacité rare"
    },
    {
      "label": "2. Principes directeurs et gouvernance orientent les choix",
      "note": "Les principes directeurs assurent des décisions cohérentes entre équipes, tandis que la gouvernance fixe les limites d'autorité, les bornes de conformité et la responsabilité entre magasins, e-commerce et logistique.",
      "activeNodes": ["in", "gov"],
      "activeEdge": "in->gov",
      "states": { "gov": "Limites et priorités fixées" },
      "badge": "Met fin aux avis contradictoires aux fournisseurs"
    },
    {
      "label": "3. La chaîne de valeur et les pratiques exécutent le travail",
      "note": "Les activités de la chaîne de valeur coordonnent le flux de bout en bout (engager, planifier, concevoir, construire, fournir et supporter), en s'appuyant sur des pratiques éprouvées (incidents, changement, fournisseurs, problèmes) pour une exécution homogène.",
      "activeNodes": ["gov", "vc"],
      "activeEdge": "gov->vc",
      "states": { "vc": "Livraison coordonnée" },
      "badge": "Les pratiques apportent des capacités éprouvées dans le flux"
    },
    {
      "label": "4. L'amélioration continue transforme les retours en valeur durable",
      "note": "Les preuves de performance issues des magasins, du e-commerce et des entrepôts alimentent l'amélioration continue sur tous les composants afin que la valeur réalisée progresse constamment.",
      "activeNodes": ["vc", "ci", "val"],
      "activeEdge": "ci->val",
      "states": { "ci": "Apprentissage transverse", "val": "Valeur cohérente" },
      "badge": "Le système de valeur est un système d'exploitation, pas un organigramme"
    }
  ]
}
```

## Ce à quoi répond chacun des cinq composants du système de valeur

Mélanger orientation, gouvernance, exécution et apprentissage crée des réunions où personne ne sait qui décide de quoi. Classez chaque action de gestion selon son composant exact :

| Composant du système de valeur | Question de gestion à laquelle il répond | Exemple concret chez le distributeur |
|---|---|---|
| **Principes directeurs** | Qu'est-ce qui caractérise une bonne décision en toute situation ? | Se concentrer sur la valeur, collaborer et promouvoir la visibilité entre équipes magasin et web |
| **Gouvernance** | Qui dirige, fixe les limites, contrôle la conformité et rend compte ? | Limites unifiées d'autorité sur les changements et politique de communication fournisseurs |
| **Chaîne de valeur** | Quelles activités connectées convertissent la demande en produits et services actifs ? | Engager l'exploitation magasin, planifier les mises en production, obtenir ou construire, fournir et supporter |
| **Pratiques de gestion** | Quels ensembles éprouvés de ressources organisationnelles réalisent le travail récurrent avec cohérence ? | Gestion des incidents, habilitation des changements, gestion des problèmes, gestion des fournisseurs |
| **Amélioration continue** | Qu'est-ce que les preuves de performance invitent à affiner ensuite sur chaque composant ? | Orienter les défauts d'encaissement multicanal vers des propriétaires d'amélioration nommés |

## Discipline d'entrée : opportunité et demande sont des déclencheurs, pas du travail automatique

Toute demande bruyante ne mérite pas un effort immédiat d'ingénierie. L'**opportunité et la demande** sont des intrants qui entrent dans le système de valeur, où la **gouvernance** et les **principes directeurs** priorisent, ordonnancent et financent ce qui pénètre dans la chaîne de valeur. Sans discipline d'entrée, les demandes locales urgentes privent les améliorations stratégiques transverses de la capacité partagée en bases de données et réseau.

### Mener un audit transverse du système de valeur pour le distributeur

Avant d'approuver le calendrier des mises en production du prochain trimestre, le directeur des opérations teste le système de valeur unifié à l'aide de quatre contrôles opérationnels sur les équipes TPV, e-commerce et entrepôts :

```text
Registre d’alignement du système de valeur du distributeur :
- Entrée partagée : backlog unique priorisé pour les équipes d’ingénierie des TPV, du web et des bases de données d’entrepôt
- Limites de gouvernance : fenêtre de changement fournisseur unifiée et niveaux de risque remplaçant les avis contradictoires
- Flux de la chaîne de valeur : cartographie Impliquer -> Planifier -> Acquérir/Construire -> Transition -> Fournir et soutenir
- Alignement des pratiques : guides d’habilitation des changements, d’incident, de problème et de fournisseur adaptés une seule fois
- Boucle d’amélioration : revue hebdomadaire des défauts de caisse et d’inventaire entre canaux, avec responsables nommés
```

Chaque contrôle cible une défaillance précise en silo de l'année passée. L'admission partagée empêche trois responsables de réserver trois fois les mêmes ingénieurs bases de données. Les fenêtres unifiées de changement fournisseurs évitent que des partenaires externes reçoivent des consignes contradictoires le vendredi après-midi. Diriger les défauts d'encaissement multicanal vers une file d'amélioration unique garantit qu'une promotion web ne perturbe jamais silencieusement les encaissements en magasin.

### Relier la chaîne de valeur et les pratiques de gestion sans brouiller les rôles

Observez comment le distributeur distingue les activités de la **chaîne de valeur** des **pratiques de gestion** lors d'une revue mensuelle. Lorsqu'un terminal de paiement en magasin tombe en panne pendant le pic du samedi, l'activité **fournir et supporter** de la chaîne de valeur invoque la **gestion des incidents** (rétablir l'encaissement en 15 minutes), le **centre de services** (informer clairement les responsables de magasin) et la **gestion des fournisseurs** (mobiliser le prestataire du terminal sous SLA). Si trois magasins rencontrent le même bogue de micrologiciel, la **gestion des problèmes** pilote un correctif permanent via **obtenir ou construire** et l'**habilitation des changements**, tandis que l'**amélioration continue** vérifie que les pannes du week-end ont réellement diminué partout. Aucun composant ne remplace l'autre ; les pratiques fournissent les ressources spécialisées dont dépendent les flux de la chaîne de valeur. De même, la **gouvernance** n'applique jamais elle-même de correctifs : elle fixe la règle de risque exigeant des tests en laboratoire sur deux modèles de terminaux avant tout déploiement national.

### Différencier des options d'examen proches sur itil-4.1

Les questions d'examen sur le système de valeur ITIL vérifient si vous tracez précisément les frontières entre composants et écartez les confusions avec un organigramme :
- Séparez nettement les **entrées** (**opportunité et demande**) et la **sortie** (**valeur**) des **cinq composants internes** (**principes directeurs**, **gouvernance**, **chaîne de valeur**, **pratiques de gestion**, **amélioration continue**).
- Reliez les indices du scénario au bon composant : bornes politiques et limites de risque désignent la **gouvernance** ; repères réutilisables pour les choix quotidiens désignent les **principes directeurs** ; activités de livraison de bout en bout désignent la **chaîne de valeur** ; ressources de capacité récurrente désignent les **pratiques de gestion** ; ajustement fondé sur des preuves d'un cycle à l'autre désigne l'**amélioration continue**.
- Rejetez les options affirmant que le système de valeur impose de scinder les équipes en cinq départements hiérarchiques séparés ; les composants interagissent simultanément dans toutes les équipes pour abolir les silos.

:::predict Anticipez avant de vérifier : un directeur propose de corriger les avis fournisseurs contradictoires en réorganisant l'entreprise en cinq départements hiérarchiques rigides nommés « Département Gouvernance », « Département Chaîne de valeur », « Département Pratiques », « Département Principes » et « Département Amélioration ». Pourquoi cela interprète-t-il mal le système de valeur ITIL ?
**Le système de valeur décrit des capacités et des flux en interaction, et non un organigramme hiérarchique.** Découper les composants en cinq départements isolés recréerait de nouveaux silos ; au contraire, principes directeurs, pratiques, gouvernance et amélioration continue opèrent ensemble dans toutes les équipes.
:::

:::warning Antipatrons du système de valeur
- **Traiter le système de valeur comme un organigramme** : les composants représentent des fonctions système coordonnées, pas des lignes hiérarchiques.
- **Laisser la demande non filtrée inonder la chaîne de valeur** : tout déclencheur accepté consomme une capacité spécialisée limitée ; priorisez d'abord via la gouvernance et les principes.
- **Confondre pratiques de gestion et activités de la chaîne de valeur** : les pratiques sont des ensembles de ressources et de capacités mobilisés dans plusieurs activités de la chaîne de valeur.
- **Laisser les preuves d'amélioration confinées dans des services locaux** : les goulots transverses ne disparaissent que lorsque les preuves alimentent l'amélioration continue à l'échelle du système.
:::

:::exam-lens Points de décision de l'objectif itil-4.1 d'ITIL Foundation (Version 5)
- Nommez exactement les entrées (**opportunité et demande**), la sortie (**valeur**) et les **cinq composants** (**principes directeurs**, **gouvernance**, **chaîne de valeur**, **pratiques de gestion**, **amélioration continue**).
- Classez avec précision les actions du scénario : seuils d'approbation = **gouvernance** ; guides de capacité récurrente = **pratiques** ; flux de livraison de bout en bout = **chaîne de valeur** ; critères de décision = **principes directeurs** ; affinement récurrent fondé sur les preuves = **amélioration continue**.
- Reconnaissez l'objectif central du système : **éliminer les silos organisationnels** et aligner tous les composants vers une création de valeur cohérente.
:::
