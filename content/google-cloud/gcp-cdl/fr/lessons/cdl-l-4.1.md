---
id: cdl-l-4.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.1]
lang: fr
title: "Migrer vers le cloud : vocabulaire de migration et bases du calcul"
summary: "Charges de travail, découverte et évaluation, approches de migration de retire à reimagine, et termes du calcul (VM, conteneurs, microservices, serverless, Spot VM, Kubernetes, autoscaling, équilibrage de charge, services gérés)."
origin: ai-draft
sources:
  - url: https://cloud.google.com/architecture/migration-to-gcp-getting-started
    title: "\"Migrate to Google Cloud: Get started (Cloud Architecture Center)\""
    checked: 2026-11-24
    expect: ["rehost", "replatform", "refactor"]
  - url: https://cloud.google.com/migration-center/docs/migration-center-overview
    title: "Migration Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Migration Center"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs", "preempt"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes"]
  - url: https://cloud.google.com/load-balancing/docs/load-balancing-overview
    title: "Cloud Load Balancing overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["load balancing"]
  - url: https://cloud.google.com/compute/docs/instance-groups
    title: "Instance groups (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["autoscaling"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fermer deux salles serveurs en vingt-quatre mois
Une entreprise industrielle exploite 220 serveurs dans deux salles vieillissantes : ERP principal, outil de rapports d'atelier oublié depuis plus d'un an, portail de commandes monolithique vieux de dix ans, machines de rendu nocturne et mainframe de paie historique. La direction impose de quitter les deux salles en vingt-quatre mois. Le responsable de migration reçoit un ticket : « Inventorier chaque charge et s'entendre sur sa destination avec un vocabulaire cloud commun à la finance, à l'IT et aux partenaires. »
:::

## Charges de travail, découverte et six approches de migration

Un plan de migration s'organise par **charge de travail**, c'est-à-dire une application avec ses bases, stockage, liens réseau et responsables métier, jamais serveur par serveur. La **découverte et l'évaluation** viennent d'abord : répertorier les applications actives, mesurer CPU, mémoire et stockage réellement utilisés, cartographier les dépendances cachées et estimer le coût de fonctionnement cloud. Sur Google Cloud, **Migration Center** automatise la découverte des actifs, le dimensionnement à partir des performances et l'estimation du coût total de possession (TCO), avant de déplacer une VM.

| Approche | Changement dans l'application | Vitesse | Avantage métier cloud |
|---|---|---|---|
| **Retire** (retirer) | Arrêt complet, données archivées | Immédiate | Économies et risques réduits sans délai |
| **Retain** (conserver) | Reste provisoirement sur site | Sans changement | Aucun changement immédiat, par exemple conformité ou mainframe |
| **Rehost** (réhéberger, lift and shift) | Aucun ou peu de changement de code, VM cloud | Rapide | Sortie rapide du centre de données |
| **Replatform** (replateformer, déplacer et améliorer) | Remplacer des composants par des services gérés, comme Cloud SQL | Moyenne | Moins de correctifs et de sauvegardes à gérer |
| **Refactor** (refactoriser) | Restructurer le code en microservices ou conteneurs | Plus lente | Mise à l'échelle élastique et livraisons plus rapides |
| **Reimagine** (réimaginer) | Repenser le processus métier avec cloud, données et IA | La plus lente | Valeur nouvelle et transformatrice |

*Terminologie :* le Cloud Architecture Center de Google appelle replatform « lift and optimize » et emploie « move and improve » pour refactor. Le guide Cloud Digital Leader associe « move and improve » à replatform. Vérifiez le vocabulaire dans les énoncés de travail avec les partenaires.

```oca-walkthrough
{
  "id": "cdl-4-1-migration-flow",
  "mode": "flow",
  "title": "Cycle de migration Google Cloud",
  "caption": "Parcourez les quatre phases structurées recommandées pour transférer en sécurité les charges d'entreprise hors des centres vieillissants.",
  "trademark": "Cycle de migration illustratif basé sur les conseils du Google Cloud Architecture Center. Google Cloud et Migration Center sont des marques de Google LLC. OpenCert Academy n'est pas affiliée à Google.",
  "nodes": [
    { "id": "assess", "label": "1. Évaluer" },
    { "id": "plan", "label": "2. Planifier" },
    { "id": "deploy", "label": "3. Déployer" },
    { "id": "optimize", "label": "4. Optimiser" }
  ],
  "steps": [
    {
      "label": "1. Évaluer avec Migration Center",
      "note": "Découvrir les charges, recueillir leur utilisation réelle, cartographier les dépendances et estimer le TCO Google Cloud avant de toucher la production.",
      "activeNodes": ["assess"],
      "badge": "Découverte"
    },
    {
      "label": "2. Planifier la fondation et les vagues",
      "note": "Établir IAM, réseau, budgets et garde-fous de sécurité. Regrouper les charges en vagues, en commençant par des pilotes à faible risque.",
      "activeNodes": ["assess", "plan"],
      "activeEdge": "assess->plan",
      "badge": "Zone d'atterrissage"
    },
    {
      "label": "3. Déployer vague par vague",
      "note": "Effectuer les bascules rehost, replatform ou refactor dans des fenêtres convenues avec des conditions de retour documentées.",
      "activeNodes": ["plan", "deploy"],
      "activeEdge": "plan->deploy",
      "badge": "Bascule"
    },
    {
      "label": "4. Optimiser coûts et opérations",
      "note": "Redimensionner les VM, adopter Spot VM ou remises d'engagement, moderniser les bases et automatiser le suivi des SLO.",
      "activeNodes": ["deploy", "optimize"],
      "activeEdge": "deploy->optimize",
      "badge": "FinOps et SRE"
    }
  ]
}
```

## Vocabulaire de calcul essentiel aux migrations

- **Machine virtuelle (VM)** : ordinateur logiciel isolé qui exécute un système invité sur du matériel physique, avec **Compute Engine**.
- **Conteneurs et conteneurisation** : paquets applicatifs légers et portables partageant le noyau du système hôte, exécutés de la même façon sur un ordinateur portable, sur site et dans le cloud.
- **Microservices** : découpage d'un grand système monolithique en petits services déployables indépendamment et communiquant par API.
- **Calcul sans serveur** : exécuter du code ou des conteneurs sans gérer serveurs ou clusters. Les plateformes s'adaptent souvent jusqu'à zéro et facturent l'usage, comme **Cloud Run**.
- **Spot VM** : capacité Compute Engine inutilisée fortement remisée que Google peut **préempter**, donc arrêter ou récupérer à court préavis. Convient aux tâches par lots tolérantes aux interruptions, rendus et tests sans état, pas aux bases toujours disponibles.
- **Kubernetes** : plateforme open source d'orchestration de conteneurs, proposée par **Google Kubernetes Engine (GKE)**.
- **Mise à l'échelle automatique** : ajout ou retrait automatique d'instances selon CPU, mémoire ou requêtes avec des **groupes d'instances gérés**.
- **Équilibrage de charge** : répartition du trafic entrant entre les instances backend saines par **Cloud Load Balancing**.
- **Services gérés** : offres cloud où Google gère correctifs, réplication, sauvegardes et disponibilité, comme **Cloud SQL** et **BigQuery**.

## Plan de destination après quatre semaines avec Migration Center

```text
Charge de travail               Utilisateurs  Choix        Architecture cible
------------------------------  ------------  -----------  --------------------------------------------
Rapports d'atelier anciens      0             Retire       Désactiver, archiver vers Cloud Storage
Mainframe de paie               RH            Retain       Garder sur site, réévaluer en année 2
ERP certifié par l'éditeur      600           Rehost       VM Compute Engine avec image certifiée
Base relationnelle ERP          ERP           Replatform   Cloud SQL, correctifs et sauvegardes gérés
Portail de commande monolithique 2 000        Refactor     Microservices conteneurs sur GKE
Tableurs de devis manuels       Ventes        Reimagine    Cloud Run et rédaction Gemini
Rendus nocturnes par lots       Ingénierie    Rehost       Spot VM dans un groupe géré
```

Un ordre judicieux renforce la confiance. Déplacez d'abord les réhébergements à faible risque pour valider IAM, VPC et alertes de facturation, puis les bases gérées et enfin les projets de refactorisation et de réimagination.

## Construire une zone d'atterrissage avant la première vague

Avant toute migration de production, l'équipe plateforme établit une **zone d'atterrissage Google Cloud** réutilisable dans la hiérarchie des ressources. Cette base configure une seule fois quatre piliers partagés :

- **Identités et IAM** : authentification unique fédérée avec les groupes RH, MFA ou validation en deux étapes obligatoire, aucun droit `Owner` permanent pour les tâches quotidiennes.
- **Réseau et connectivité** : plages CIDR VPC sans chevauchement, Private Google Access, Cloud VPN ou Interconnect vers le site et pare-feu entrant par défaut refusé.
- **Facturation et FinOps** : comptes de facturation liés, budgets de dossier avec alertes à 50 %, 90 % et 100 %, étiquettes `owner` et `cost-center` obligatoires, export de facturation vers BigQuery.
- **Journaux et posture** : journaux Cloud Audit Logs centralisés dans un projet d'archive immuable et règles Organization Policy limitant les régions et bloquant le stockage public.

## Arbitrer vitesse et dette technique entre les vagues

Pendant une migration, de nombreuses organisations paient des **coûts en double** : bail des centres existants et facture cloud, jusqu'à l'arrêt des anciens racks. Retirer tôt les applications inutilisées et réhéberger d'abord les serveurs liés à un éditeur réduit rapidement le risque de sortie. Après la fermeture, planifiez un sprint d'optimisation : redimensionner les VM trop grandes, déplacer les traitements par lots vers **Spot VM** et convertir les applications compatibles vers **Cloud SQL**, **GKE** ou **Cloud Run**.

## Mesurer la préparation des vagues et les critères de retour

Traitez chaque vague comme un ticket de changement avec des conditions explicites : tests des dépendances terminés, restauration de sauvegarde vérifiée dans la région cible, tableaux de surveillance à jour, vérifications de santé de l'équilibreur et **condition de retour arrière** décrivant comment rétablir DNS ou routage sur site si latence ou erreurs dépassent les seuils. Répéter sur une charge non critique transforme les sorties risquées en opérations prévisibles.

## Former les personnes et gouverner les partenaires

Même un plan **Migration Center** techniquement solide ralentit si les équipes ne savent pas exploiter les nouveaux outils. Organisez une formation par rôle avant l'arrivée des charges de production : IAM, pare-feu VPC, Cloud Monitoring et tableaux FinOps. Définissez les responsabilités RACI du partenaire dans chaque contrat : qui vérifie la bascule, assure l'assistance après migration, remet les procédures et réalise les revues de sécurité. Le savoir-faire doit rester dans l'organisation après le départ des consultants.

## Suivre la valeur au-delà de la fermeture des centres

Mesurez les résultats qui intéressent la direction : proportion de racks retirés à temps, délai de reprise après incident, fréquence des déploiements et coût d'infrastructure unitaire après redimensionnement. Associez la fermeture des salles à des indicateurs de coût et de fiabilité pour garder le soutien de l'ingénierie, de la finance et des opérations. Après chaque vague, consignez les enseignements afin que les bascules suivantes soient plus rapides et prévisibles.

:::predict Un ingénieur veut exploiter la base ERP principale de production sur des Spot VM pour économiser 70 % du calcul mensuel. Pourquoi le comité rejette-t-il ce choix ?
**Google peut préempter une Spot VM à tout moment** pour récupérer la capacité disponible. Les bases qui exigent une disponibilité permanente ont besoin de VM classiques, éventuellement avec remise d'engagement, ou de **Cloud SQL** géré. Réservez les Spot VM aux lots interruptibles et tolérants aux pannes.
:::

:::warning Omettre la découverte rompt les dépendances cachées lors d'une bascule
Arrêter un serveur « silencieux » sans cartographier ses appelants provoque des pannes discrètes le lundi matin. Utilisez toujours la découverte et la cartographie de dépendances **Migration Center** avant de fixer le calendrier des vagues.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-4.1
Distinguez **retire, retain, rehost, replatform, refactor et reimagine**, expliquez l'intérêt de la **découverte et évaluation** avec **Migration Center**, et définissez **VM, conteneurs, microservices, sans serveur, Spot VM, Kubernetes, mise à l'échelle automatique, équilibrage de charge et services gérés** en termes métier simples.
:::
