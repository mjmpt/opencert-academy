---
id: itil-l-5.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-5.2]
lang: fr
title: "Cartographie et gestion des flux de valeur"
summary: "Expliquer l'objectif de la cartographie et de la gestion, le lien entre les deux et les éléments d'une carte utile."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Value Stream Mapping and Management", "identify, map, and manage value streams"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue d'attente sur brancard à la sortie d'hospitalisation
Après un hiver de lourdes attentes sur brancard aux urgences, une équipe hospitalière a esquissé son parcours de sortie de patients sur un tableau blanc de salle de réunion montrant douze cases et trois flèches. Personne n'a consigné les minutes réelles de travail, les minutes d'attente en file, les responsables par étape ni la fréquence à laquelle la pharmacie renvoyait les comptes rendus en service faute de signatures de posologie. Deux mois plus tard le tableau était périmé et les goulots s'étaient déplacés. Transformer une affiche figée en moteur opérationnel suppose d'associer la **cartographie des flux de valeur** à une **gestion continue des flux de valeur**.
:::

## La cartographie diagnostique ; la gestion pérennise

La relation entre **cartographie des flux de valeur (VSM)** et **gestion des flux de valeur** est directe et complémentaire :
- La **cartographie des flux de valeur** établit une visibilité mesurée de bout en bout de l'**état actuel** (où le travail attend, rebondit ou bloque) et définit un **état futur** étayé par des preuves visant la contrainte réelle.
- La **gestion des flux de valeur** est la discipline hebdomadaire ou mensuelle continue de gouvernance qui examine les métriques de flux en direct, lève les blocages, suit la migration des goulots et actualise la carte selon l'évolution de la demande, des effectifs et des fournisseurs.

Cartographier une fois sans gestion continue laisse les équipes corriger le goulot du trimestre précédent tandis que l'attente migre en aval. Dans le parcours de sortie hospitalière, supprimer les 38 % de renvois de pharmacie réduit fortement la file pharmaceutique, ce qui révèle aussitôt que la planification du transport sanitaire externe, jusqu'alors masquée par les délais de pharmacie, est devenue la nouvelle contrainte bloquant la libération des lits d'urgences. Seule une **gestion continue des flux de valeur** détecte ce basculement en quelques jours au lieu d'attendre la crise de l'hiver suivant.

### Collecter de vraies preuves de l'état actuel sans freiner les services cliniques

Les équipes hospitalières redoutent souvent la VSM parce qu'elles imaginent des mois de consultants armés de chronomètres. En pratique, une cartographie efficace échantillonne **20 à 30 sorties récentes achevées** directement depuis les horodatages du dossier patient informatisé, de la pharmacie et du transport, complétées par une visite de 45 minutes avec une infirmière de service, un pharmacien et un régulateur de transport. Échantillonner des sorties réelles en heures de pointe (lundi matin et vendredi après-midi) évite que les moyennes calmes du dimanche soir masquent les files qui bloquent vraiment les patients aux urgences.

```oca-walkthrough
{
  "id": "itil-l-5-2-vsm-flow",
  "mode": "flow",
  "platform": "ITIL (Version 5) Value Stream Mapping & Management",
  "title": "Flux de sortie hospitalière : révéler attentes cachées et boucles de reprise",
  "caption": "Séparer le temps de travail du temps d'attente en file et des reprises par renvoi révèle la vraie contrainte de sortie afin que le pilotage hebdomadaire corrige la bonne étape.",
  "trademark": "Illustrative service management schematic. ITIL is a registered trademark of PeopleCert. OpenCert Academy is not affiliated with or endorsed by PeopleCert.",
  "nodes": [
    { "id": "trig", "role": "Déclencheur", "label": "Décision de sortie" },
    { "id": "ward", "role": "Étape 1 (Service)", "label": "Compte rendu de sortie" },
    { "id": "pharm", "role": "Étape 2 (Pharmacie)", "label": "Délivrance traitement" },
    { "id": "trans", "role": "Étape 3 (Fournisseur)", "label": "Transport sanitaire" },
    { "id": "bed", "role": "Résultat", "label": "Lit libéré" }
  ],
  "edges": [
    { "from": "trig", "to": "ward", "label": "attente 25m" },
    { "from": "ward", "to": "pharm", "label": "38% de renvois" },
    { "from": "pharm", "to": "trans", "label": "attente 95m" },
    { "from": "trans", "to": "bed", "label": "propre et libre" }
  ],
  "steps": [
    {
      "label": "1. Ancrer la carte sur le déclencheur et l'état actuel mesuré",
      "note": "Parcourez 20 sorties récentes à l'aide des horodatages réels du système au lieu d'estimations. Consignez séparément les minutes de travail actif et les minutes d'attente en file à chaque étape.",
      "activeNodes": ["trig", "ward"],
      "activeEdge": "trig->ward",
      "states": { "trig": "Signature médicale", "ward": "Travail 15m / Attente 25m" },
      "badge": "Des cases sans temps mesurés sont des avis, pas une carte"
    },
    {
      "label": "2. Exposer la contrainte mesurée et la boucle de reprise",
      "note": "La mesure révèle que 38 % des synthèses de service reviennent de la Pharmacie faute de signatures, remplissant les files et ajoutant plus de 95 minutes de délai en aval.",
      "activeNodes": ["ward", "pharm"],
      "activeEdge": "ward->pharm",
      "states": { "pharm": "Boucle de reprise détectée" },
      "badge": "Corriger la complétude en service réduit vite l'attente pharmacie"
    },
    {
      "label": "3. Inclure fournisseurs externes et relais habilitants",
      "note": "La programmation du transport sanitaire externe est cartographiée avec son propre responsable et son attente afin que les goulots externes restent visibles face aux services internes.",
      "activeNodes": ["pharm", "trans"],
      "activeEdge": "pharm->trans",
      "states": { "trans": "SLA fournisseur suivi" },
      "badge": "Omettre les fournisseurs cache des attentes réelles du patient"
    },
    {
      "label": "4. Gérer chaque semaine l'état futur à mesure que les contraintes migrent",
      "note": "Le propriétaire du flux examine chaque semaine délai global, taux de renvoi et lits libérés, mettant à jour la carte lorsque le goulot passe de la Pharmacie au Transport.",
      "activeNodes": ["trans", "bed"],
      "activeEdge": "trans->bed",
      "states": { "bed": "Revue VSM hebdomadaire" },
      "badge": "La cartographie diagnostique ; la gestion pérennise le flux"
    }
  ]
}
```

## Éléments essentiels d'une carte de flux de valeur exploitable

Un croquis de salle aux cases anonymes ne peut pas orienter l'investissement. Une carte exploitable consigne six éléments précis reliés à des sources de données datées :

| Élément de carte | Ce qui doit être capturé | Décision qu'il éclaire |
|---|---|---|
| **Déclencheur et résultat** | Événement exact de départ (ordre médical de sortie) et résultat consommateur (sortie sûre + lit libéré) | Délimite proprement les bornes de bout en bout |
| **Étapes et propriétaires nommés** | Chaque étape interne, habilitante et de fournisseur externe avec un propriétaire responsable | Montre exactement qui peut modifier une étape défaillante |
| **Temps de travail face à attente** | Minutes actives de traitement séparées des minutes en file d'attente (y compris en pointe, jamais seules les périodes calmes) | Révèle où s'accumule réellement le délai écoulé |
| **Relais et boucles de reprise** | Nombre de renvois, pourcentage complet et exact (`%C&A`) et motifs principaux de rejet | Localise où les données manquantes engorgent l'amont |
| **Source de données et date** | Source applicative et date d'échantillonnage | Évite d'agir sur des chiffres obsolètes vieux de six mois |
| **Métriques de résultat et de flux** | Temps total de flux, débit (sorties/jour), taux de reprise et garde-fou qualité (suivi des réadmissions) | Prouve si les évolutions d'état futur ont vraiment amélioré la valeur |

## Concevoir l'état futur à partir de la réalité mesurée

Concevez l'**état futur** en ciblant la plus forte attente ou boucle de reprise mesurée par de petits changements réversibles (tels qu'un contrôle obligatoire de complétude en service avant transfert vers la pharmacie), plutôt que d'engager une refonte hospitalière disruptive de douze mois. Nommez un **propriétaire du flux de valeur** pour vérifier si la contrainte se déplace ailleurs après le premier correctif.

### Animer le point hebdomadaire de gestion du flux de valeur à l'hôpital

Une fois le contrôle de complétude en service activé, le propriétaire du flux anime un point hebdomadaire de 20 minutes avec les responsables Service, Pharmacie et Transport Sanitaire autour de quatre chiffres sur un tableau commun :

```text
Tableau de bord hebdomadaire VSM des sorties hospitalières :
- Durée du flux : ordre de sortie du médecin -> lit libéré (référence 265m -> actuel 175m)
- Reprises (%C&A) : service -> taux de transfert sans reprise vers la pharmacie (référence 62% -> actuel 91%)
- Attente déplacée : pharmacie -> attente du transport (en hausse jusqu’à 95m pendant le changement d’équipe de 16:00)
- Garde-fou de sécurité : taux de réadmission imprévue sur 7 jours stable (aucune sortie prématurée)
```

Notez comment le **garde-fou de sécurité** (taux de réadmission imprévue à 7 jours) protège la qualité clinique contre des sorties précipitées visant seulement à embellir les minutes de libération de lits. Parallèlement, suivre l'**attente migrante** expose tout de suite le pic d'attente du transport au changement d'équipe de 16 h 00 afin que le propriétaire du flux et le prestataire ajustent les créneaux la semaine suivante.

### Éviter les trois erreurs les plus graves de cartographie des flux de valeur

Même des équipes cliniques ou informatiques motivées fragilisent la VSM lorsqu'elles négligent la discipline des données ou ignorent les transferts amont :
- **Cartographier la politique idéale au lieu du comportement réel** : dessiner sur une affiche comment la sortie *devrait* se dérouler dissimule les appels informels, doubles contrôles de médicaments et signatures manquantes qui consomment 95 minutes par patient. Suivez toujours les horodatages réels des 20 à 30 dernières sorties achevées.
- **Fusionner heures de pointe et heures creuses en une seule moyenne** : moyenner des sorties calmes de 3 h du matin avec les pointes de relève de 16 h masque exactement la saturation de file qui remplit les brancards des urgences. Mesurez explicitement les temps en fenêtre de pointe aux côtés des médianes globales.
- **Laisser les fournisseurs externes hors de la carte** : quand le transport sanitaire ou l'authentification cloud externe reste hors schéma comme une boîte noire, les équipes ne voient ni ne négocient les attentes aux frontières organisationnelles. Incluez chaque équipe habilitante interne et prestataire externe avec un responsable nommé et une source de SLA.

### Conduire une expérimentation en boucle fermée vers l'état futur

Au lieu de réécrire d'un bloc la procédure de sortie pour tout l'hôpital, le propriétaire du flux pilote le contrôle de complétude du dossier dans le service B pendant dix jours ouvrés. Infirmières et pharmaciens examinent chaque jour `%C&A` et minutes d'attente ; dès que les renvois de pharmacie passent sous 10 %, l'équipe généralise la liste de contrôle aux autres unités et s'attaque à la file de prise en charge transport de 16 h. Chaque mise à jour de carte indique la date de prélèvement et la source afin que la direction sache si les chiffres traduisent le pic hivernal récent ou une référence ancienne. Comparer chaque semaine à cette référence datée démontre si le contrôle du service B a vraiment réduit les attentes sans hausser les réadmissions.

### Différencier des options d'examen proches sur itil-5.2

Les scénarios sur la cartographie et la gestion des flux de valeur testent ce qui sépare une carte exploitable et un pilotage vivant du flux de simples fresques murales :
- Distinguez la **cartographie des flux de valeur** (produire une visibilité mesurée de l'état actuel et futur) de la **gestion des flux de valeur** (cadence continue suivant métriques de flux, garde-fous qualité et goulots qui migrent).
- Rejetez les réponses appuyées sur des schémas non mesurés, des moyennes en heures creuses ou des cartes omettant fournisseurs externes, étapes habilitantes, boucles de reprise `%C&A` ou sources datées.
- Préférez les réponses qui séparent **temps de travail actif** et **temps d'attente en file**, traitent par itérations la plus forte contrainte mesurée et associent métriques de vitesse et garde-fous qualité/sécurité sous un **propriétaire du flux de valeur** nommé.

:::predict Anticipez avant de vérifier : pourquoi la cartographie des flux de valeur impose-t-elle d'enregistrer séparément le **temps actif de travail** et le **temps d'attente en file** à chaque étape ?
Parce que dans presque tous les flux informatiques et de services, **l'attente dans les files de relais représente l'essentiel du temps total écoulé**. Fusionner travail et attente en un seul chiffre masque les files inactives et trompe les responsables en les poussant à accélérer la saisie active au lieu de supprimer attentes de transfert et reprises.
:::

:::exam-lens Points de décision de l'objectif itil-5.2 d'ITIL Foundation (Version 5)
- Distinguez la **cartographie des flux de valeur** (visibilité mesurée des états actuel et futur) de la **gestion des flux de valeur** (cadence continue examinant les métriques de flux et traitant les contraintes qui migrent).
- Retenez tous les éléments clés de la carte : **déclencheur**, **étapes et responsables** (étapes habilitantes et fournisseurs inclus), **temps de travail face à attente**, **relais et boucles de reprise**, **sources de données datées** et **métriques de résultat**.
- Fondez les évolutions vers l'état futur sur des **contraintes mesurées en période de pointe** testées par itérations plutôt que sur des esquisses figées ou des moyennes en heures calmes.
:::
