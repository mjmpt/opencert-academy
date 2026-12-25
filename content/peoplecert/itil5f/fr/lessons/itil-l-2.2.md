---
id: itil-l-2.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-2.2]
lang: fr
title: "Facteurs internes et externes à travers les dimensions"
summary: "Analysez les facteurs internes et externes qui influencent les quatre dimensions."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["four dimensions", "Organizations and People"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["Alignment between governance, practices and continual improvement", "Holistic thinking across people, technology and partners"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue de planification pour le support bancaire en soirée
Une banque régionale souhaite lancer un support élargi en soirée pour les comptes de petites entreprises après le lancement par un concurrent d'une entrée en relation mobile instantanée. En interne, la banque fait face à des pénuries d'effectifs en soirée, des écrans anciens de vérification d'identité et une politique de risque rédigée strictement pour les horaires d'agence. À l'externe, une nouvelle réglementation bancaire vise les PME, un éditeur logiciel central a augmenté ses tarifs annuels de 18 % et les dirigeants de PME attendent un service mobile prioritaire. Avant de financer le déploiement, la direction doit distinguer **facteurs internes** et **facteurs externes** et relier chaque pression directement aux **quatre dimensions**.
:::

## Distinguer facteurs internes et facteurs externes

Les quatre dimensions n'évoluent pas en vase clos. Contraintes internes et forces externes (souvent analysées via **PESTLE** : facteurs Politiques, Économiques, Sociaux, Technologiques, Légaux et Environnementaux) remodèlent sans cesse coûts, risques et conception de service.

| Classification | Origine et maîtrise | Exemples du scénario bancaire | Réponse managériale adaptée |
|---|---|---|---|
| **Facteur interne** | Naît à l'intérieur de l'organisation ; maîtrisable par un propriétaire interne responsable (même si l'évolution est politiquement lente) | Manque d'effectifs en soirée, contrôles d'identité anciens, politique de risque calée sur l'agence | Nommer un propriétaire interne, financer un changement ou palliatif concret et suivre l'exécution |
| **Facteur externe** | Pèse depuis l'extérieur ; ne peut être commandé directement | Nouvelle loi PME, offre mobile concurrente, hausse tarifaire de 18 % de l'éditeur, attentes mobiles | Adapter le design de service, renégocier avec les partenaires, couvrir la capacité ou ajuster le périmètre |

Attention à une frontière subtile de classement : **séparez le déclencheur externe de la réponse interne**. Une hausse de prix éditeur ou une nouvelle loi bancaire est un **facteur externe** ; revoir les validations internes ou réorganiser les horaires d'équipe pour l'absorber constitue une **réponse interne** portée par un propriétaire nommé.

Voyez pourquoi cette distinction modifie la responsabilité en pratique. Lorsqu'un cadre qualifie de « contrainte externe » une politique interne lente de risque, les équipes la jugent intouchable et abandonnent le support du soir. Classer correctement cette politique comme **interne** désigne le responsable Risques comme propriétaire et ouvre des pistes concrètes : plafonds encadrés en soirée, contrôles anti-fraude automatisés et délégation actualisée d'approbation. À l'inverse, traiter une nouvelle loi bancaire nationale comme un sujet négociable en comité interne gaspille des semaines avant que la direction juridique n'impose les échéances légales obligatoires.

Examiner les rubriques **PESTLE** aide à détecter les pressions externes avant le lancement :
- **Politique et Légal** : Nouvelles protections bancaires PME, obligations d'archivage d'audit et délais légaux de réponse aux contestations.
- **Économique** : Hausse annuelle de 18 % de l'éditeur central et tensions sur les salaires en horaire décalé.
- **Social et Technologique** : Dirigeants de petites entreprises travaillant après 18 h qui attendent une souscription mobile instantanée et un suivi en direct.
- **Environnemental** : Baisse des déplacements physiques en agence pour de simples vérifications de dossier en soirée.

## Relier les facteurs aux quatre dimensions

Énumérer des tendances externes sur des diapositives ne produit rien tant que chaque pression n'est pas reliée aux dimensions précises et à l'indicateur de résultat qu'elle menace :

| Facteur | Origine | Dimension principale sous pression | Décision interne financée |
|---|---|---|---|
| Pénurie d'effectifs le soir | Interne | **Organisations et Personnes** | Financer des rotations de soirée et polyvalences de spécialistes d'agence |
| Contrôle d'identité hérité | Interne | **Information et Technologie** | Automatiser la vérification d'identité par API le soir pour supprimer les blocages |
| Politique de risque heures d'agence | Interne | **Flux de valeur et Processus** | Actualiser les seuils d'approbation risque pour horaires étendus |
| Nouvelle réglementation PME | Externe (Légal) | **Flux de valeur et Processus** + **Organisations et Personnes** | Intégrer les contrôles légaux obligatoires dans les parcours d'ouverture |
| Hausse de 18 % de l'éditeur | Externe (Économique) | **Partenaires et Fournisseurs** | Revoir les tranches contractuelles, retirer les modules inutilisés, négocier un plafond pluriannuel |
| Lancement mobile concurrent | Externe (Social / Tech) | **Flux de valeur et Processus** + **Information et Technologie** | Prioriser la rapidité de souscription mobile et des retours d'état limpides |

## Tenir un registre vivant des facteurs plutôt qu'un atelier ponctuel

Marchés externes, lois et tensions d'emploi évoluent chaque trimestre. Une affiche PESTLE réalisée une fois au lancement devient caduque en quelques mois et laisse les équipes réagir dans l'urgence.

Une gouvernance mûre tient un **registre léger des facteurs** rattaché à la planification trimestrielle :
- Chaque facteur significatif précise son **origine** (interne ou externe), sa **date de preuve** (avis réglementaire, courrier fournisseur) et la **dimension touchée**.
- Chaque facteur possède un **responsable de veille** et un **déclencheur de revue** (par exemple renouvellement éditeur moins 120 jours ou publication d'un projet de décret).
- Les facteurs impossibles à modifier aussitôt portent un **enregistrement explicite de contingence ou d'acceptation de risque** plutôt qu'un espoir tacite.

```text
Extrait du registre des facteurs pour les services bancaires du soir :
- Facteurs internes : couverture du personnel (responsable des opérations), contrôle d’identité hérité (responsable technique), horaires de politique (responsable des risques)
- Facteurs externes suivis : avis réglementaire (juridique, revue au T3), renouvellement fournisseur à +18 % (responsable fournisseurs, T-120 j)
- Règle : la date de lancement reste bloquée tant que les réponses internes aux quatre dimensions ne sont pas financées
```

### Valider la préparation avant l'ouverture du support en soirée

Avant de fixer une date publique d'ouverture pour l'amplitude vesperale, le responsable planification audite le registre selon quatre vérifications :
1. **Confirmation des propriétaires** : Confirmez que chaque contrainte interne (astreinte du soir, API automatisée d'identité, politique de risque révisée) dispose d'un propriétaire nommé, d'heures financées et d'une date testée d'achèvement.
2. **Alignement des échéances externes** : Vérifiez avec le Juridique que les contrôles obligatoires d'entrée en relation coïncident exactement avec la date d'effet de la nouvelle réglementation PME.
3. **Contrôle de marge fournisseur** : Vérifiez si la révision des tranches par le responsable fournisseurs compense la hausse de 18 % avant que le volume du soir n'augmente la consommation de licences.
4. **Déclencheur continu de veille** : Programmez la prochaine revue trimestrielle des facteurs et gardez active l'alerte T-120 jours sur le renouvellement afin qu'aucune évolution externe ne prenne le service au dépourvu.

### Tracer les impacts en cascade lorsque facteurs externes et internes entrent en collision

Les pressions externes frappent rarement une seule dimension isolément. Lorsque les dirigeants de PME attendent une entrée en relation mobile instantanée (**facteur externe Social/Technologique**) au moment exact où une loi bancaire renforce le justificatif d'identité (**facteur externe Légal**), ces deux forces heurtent de front écrans anciens de vérification (**Information et Technologie**) et validations calées sur les heures d'agence (**Flux de valeur et Processus**). Cartographier ensemble ces deux pressions évite de bâtir un écran rapide illégal comme de maintenir des validations manuelles lentes qui poussent les clients vers les concurrents.

### Différencier des options d'examen proches sur itil-2.2

Les scénarios sur les facteurs internes et externes testent la justesse de classement et la discipline de responsabilité :
- Classez culture interne, systèmes hérités, manque de personnel et politiques internes comme **facteurs internes** (maîtrisables en interne, même lents à faire évoluer).
- Classez lois, régulateurs, concurrents, prix de marché et tendances macro économiques ou technologiques comme **facteurs externes** (forces PESTLE demandant adaptation plutôt qu'ordre direct).
- Retenez les options reliant chaque facteur important aux **quatre dimensions** affectées, attribuant un propriétaire à la réponse interne et maintenant un rythme de revue récurrent plutôt qu'une planche d'ouverture unique.

:::predict Anticipez avant de vérifier : un directeur des opérations déclare « notre vieille politique de risque limitée aux heures d'agence est une contrainte externe que nous ne pouvons pas changer avant d'ouvrir la banque du soir ». Comment le responsable planification doit-il classer cette politique ?
**Comme un facteur interne.** Même lorsqu'une politique interne semble rigide ou politiquement lente à réviser, elle est rédigée et gouvernée au sein de l'organisation ; un responsable interne des risques peut donc la réviser, l'amender ou accorder des exceptions encadrées pour la soirée (contrairement à une loi externe édictée par le régulateur).
:::

:::warning Pièges d'analyse des facteurs en revue de gouvernance
- **Qualifier d'« externes » des habitudes internes difficiles** : systèmes hérités et vieilles règles internes ont des propriétaires internes capables de les changer.
- **Traiter réglementation ou prix de marché comme maîtrisables** : les organisations s'adaptent aux facteurs externes par des réponses internes pilotées ; elles ne commandent ni aux législateurs ni aux concurrents.
- **Lister des tendances PESTLE sans impact dimensionnel** : des tendances non reliées aux dimensions produisent du commentaire au lieu de décisions concrètes d'effectifs, flux, technologie ou fournisseurs.
- **Analyser l'environnement une seule fois au lancement** : sans déclencheur récurrent de revue, évolutions légales et hausses fournisseurs surgissent comme des crises.
:::

:::exam-lens Points de contrôle de l'objectif itil-2.2 d'ITIL Foundation (Version 5)
- Classez avec exactitude les facteurs en **internes** (maîtrisables au sein de l'organisation) contre **externes** (forces PESTLE venant de l'extérieur).
- Distinguez un **facteur externe** (hausse tarifaire d'un fournisseur ou nouvelle loi) de la **réponse interne** (refonte des flux, financement d'équipes, renégociation).
- Préférez les réponses qui relient chaque facteur majeur aux **quatre dimensions** touchées, à un propriétaire responsable et à une cadence régulière de revue.
:::
