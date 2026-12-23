---
id: cdl-l-1.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: fr
title: "Modèles de cloud et modèles de service : privé, hybride, multicloud, IaaS, PaaS et SaaS"
summary: "Quand une organisation choisit un cloud privé, hybride ou multicloud, et comment IaaS, PaaS et SaaS répartissent le travail entre le client et le fournisseur."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-hybrid-cloud
    title: "What is hybrid cloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["hybrid cloud"]
  - url: https://cloud.google.com/learn/what-is-multicloud
    title: "What is multicloud? (Google Cloud)"
    checked: 2026-11-24
    expect: ["multicloud"]
  - url: https://cloud.google.com/learn/paas-vs-iaas-vs-saas
    title: "PaaS vs IaaS vs SaaS vs CaaS (Google Cloud)"
    checked: 2026-11-24
    expect: ["Infrastructure as a service", "Platform as a service", "Software as a service"]
  - url: https://cloud.google.com/learn/what-is-cloud-computing
    title: "What is cloud computing? (Google Cloud)"
    checked: 2026-11-24
    expect: ["cloud computing"]
  - url: https://cloud.google.com/network-connectivity/docs/interconnect/concepts/overview
    title: "Cloud Interconnect overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Encrypt Cloud Interconnect traffic", "HA VPN over Cloud Interconnect"]
  - url: https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe
    title: "gcloud compute instances describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a virtual machine instance"]
  - url: https://cloud.google.com/sdk/gcloud/reference/run/services/describe
    title: "gcloud run services describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["omitting metadata specific to this deployment and status info"]
  - url: https://cloud.google.com/run/docs/reference/rest/v1/namespaces.services
    title: "Cloud Run v1 Service resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["latestReadyRevisionName"]
  - url: https://cloud.google.com/run/docs/managing/revisions
    title: "Manage Cloud Run revisions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["immutable revision"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "Cloud Run overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["fully managed application platform"]
  - url: https://cloud.google.com/compute/docs/reference/rest/v1/instances
    title: "Compute Engine v1 Instance resource (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["disks[].boot"]
  - url: https://cloud.google.com/run/docs/logging
    title: "Logging and viewing logs in Cloud Run (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Logs Explorer", "Cloud Run Revision"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois contraintes de déploiement dans un groupe hospitalier
Un groupe hospitalier régional fait face à trois réalités d'architecture. Premièrement, sa base de dossiers médicaux doit rester dans son propre centre de données jusqu'à la clôture d'un contrôle réglementaire. Deuxièmement, l'équipe d'analyse clinique souhaite étudier des cohortes désidentifiées avec BigQuery et les modèles d'IA de Google Cloud. Troisièmement, le groupe vient d'acquérir une petite chaîne de cliniques dont la plateforme de rendez-vous fonctionne chez un autre fournisseur de cloud public. Le DSI ouvre un ticket d'architecture : « Précisez quel modèle de cloud décrit notre environnement et attribuez le meilleur modèle de service à chaque charge de travail à venir. »
:::

## Modèles de déploiement : où s'exécutent les charges de travail

Deux axes distincts permettent de classer l'architecture cloud. Les **modèles de déploiement cloud** décrivent *où* l'infrastructure s'exécute et qui la partage. Les **modèles de service** décrivent *quelle part* de la pile logicielle et matérielle le fournisseur exploite pour le client.

- **Cloud privé** : infrastructure de type cloud dédiée à une seule organisation, sur site ou dans un centre hébergé. Elle offre l'automatisation et le libre-service avec un contrôle maximal, mais l'organisation garde les dépenses d'achat matériel, la planification de capacité et la charge des correctifs.
- **Cloud hybride** : associe des systèmes sur site ou un cloud privé à un **cloud public**, pour que les charges puissent utiliser des services dans les deux environnements. L'hôpital qui garde localement les dossiers médicaux tout en analysant des copies dans Google Cloud a un environnement **hybride** classique.
- **Multicloud** : utilise simultanément les services d'**au moins deux fournisseurs de cloud public**. Les organisations le choisissent pour accéder aux meilleurs outils de chaque fournisseur, satisfaire des exigences régionales, réduire l'enfermement propriétaire ou intégrer une acquisition, comme la chaîne de cliniques de l'hôpital.

| Modèle de déploiement | Lieu d'exécution des charges | Motif métier fréquent | Compromis opérationnel principal |
|---|---|---|---|
| Cloud privé | Infrastructure dédiée à une organisation | Conformité stricte, dépendances historiques, charge stable | Capacité, matériel et maintenance restent à la charge de l'organisation |
| Cloud hybride | Sur site et cloud public connecté | Migration progressive, résidence locale, absorption des pics | Deux environnements à sécuriser, surveiller et relier |
| Multicloud | Au moins deux fournisseurs de cloud public | Meilleurs outils, fusions, résilience vis-à-vis des fournisseurs | Plus de compétences et gouvernance entre clouds |

Hybride et multicloud ne s'excluent **pas mutuellement**. De grandes entreprises réglementées utilisent souvent les deux, en s'appuyant sur des standards comme les images de conteneurs OCI et sur des outils comme Kubernetes pour améliorer la portabilité.

## Modèles de service : équilibrer contrôle et effort d'exploitation

Les modèles de service répartissent les responsabilités entre le client et Google Cloud pour chaque couche de la pile technologique :

- **Infrastructure as a service (IaaS, infrastructure en tant que service)** : Google gère les installations physiques, le matériel réseau, le stockage, les serveurs et la virtualisation. Le client gère les systèmes d'exploitation invités, les correctifs, les environnements d'exécution, les applications et les données, par exemple sur des VM **Compute Engine**. Choisissez IaaS pour conserver le contrôle du système d'exploitation ou exécuter un logiciel historique certifié seulement pour certaines versions du noyau.
- **Platform as a service (PaaS, plateforme en tant que service)** : Google gère la plateforme et la mise à l’échelle. Les développeurs fournissent le code ou l’image de conteneur et configurent le service, par exemple avec **Cloud Run** ou **App Engine**. Une équipe qui fournit sa propre image en maintient les dépendances. Choisissez PaaS pour livrer plus vite et réduire l'administration des serveurs.
- **Software as a service (SaaS, logiciel en tant que service)** : Google fournit une application complète, prête à l'emploi et accessible dans un navigateur, par exemple **Google Workspace** ou **Looker**. Le client gère les comptes, les politiques d'accès et les données métier, tout en évitant presque toute maintenance d'infrastructure.

| Couche de la pile | Sur site | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Données métier et accès utilisateur | Client | Client | Client | Client |
| Code et dépendances apportées par le client | Client | Client | Client | Fournisseur |
| Entretien du système hôte ou de l’environnement géré | Client | Client | Fournisseur | Fournisseur |
| Virtualisation, serveurs et stockage | Client | Fournisseur | Fournisseur | Fournisseur |
| Centre de données physique et alimentation | Client | Fournisseur | Fournisseur | Fournisseur |

## Inspecter une VM Compute Engine et un service Cloud Run

Deux équipes se partagent la maintenance de l’hôpital. L’équipe infrastructure doit vérifier le disque de démarrage de la VM de radiologie avant une mise à jour du système invité. De son côté, l’équipe applicative vient de déployer son API de demandes de consultation sur Cloud Run. Elle doit confirmer quelle révision traite les requêtes. Le ticket de changement doit contenir les deux constats.

Le terminal reproduit les commandes documentées par Google pour [inspecter une instance Compute Engine](https://cloud.google.com/sdk/gcloud/reference/compute/instances/describe#EXAMPLES) et [lire un service Cloud Run](https://cloud.google.com/sdk/gcloud/reference/run/services/describe#EXAMPLES). Les noms, l’image et les résultats sont simulés. La VM se trouve dans la zone `us-central1-a`. Le service Cloud Run se trouve dans la région `us-central1`. À chaque étape, **Hint** affiche la commande complète avec le projet et le bon périmètre.

```oca-lab
{
  "id": "cdl-l-1-2-gcloud-service-responsibility",
  "type": "terminal",
  "title": "Identifier le disque de démarrage et la révision Cloud Run active",
  "prompt": "Inspectez la VM de radiologie, exportez la configuration de l’API et vérifiez quelle révision reçoit le trafic.",
  "promptText": "cloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Simulation",
  "welcome": "Simulation de Google Cloud CLI. Les résultats sont abrégés. Les commandes sont en lecture seule.",
  "helpText": "Utilisez Hint pour afficher la commande de l’étape en cours. Exécutez-la ici pour examiner la ressource simulée.",
  "trademark": "Google Cloud, Compute Engine et Cloud Run sont des marques de Google LLC. OpenCert Academy est indépendant.",
  "commands": {
    "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml": "disks:\n- boot: true\n  deviceName: radiology-viewer\n  mode: READ_WRITE\n  source: https://www.googleapis.com/compute/v1/projects/oca-hospital-review/zones/us-central1-a/disks/radiology-viewer\n  type: PERSISTENT\nname: radiology-viewer\nstatus: RUNNING",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100",
    "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml": "apiVersion: serving.knative.dev/v1\nkind: Service\nmetadata:\n  name: referrals-api\nspec:\n  template:\n    spec:\n      containers:\n      - image: us-central1-docker.pkg.dev/oca-hospital-review/apps/referrals-api:2026-12-23\n  traffic:\n  - latestRevision: true\n    percent: 100\nstatus:\n  latestCreatedRevisionName: referrals-api-00007-j7m\n  latestReadyRevisionName: referrals-api-00006-z3t\n  traffic:\n  - percent: 100\n    revisionName: referrals-api-00006-z3t"
  },
  "tasks": [
    {
      "id": "identify-vm-boot-disk",
      "prompt": "Inspectez la VM dans us-central1-a. Repérez le disque marqué boot: true.",
      "hint": "gcloud compute instances describe radiology-viewer --project=oca-hospital-review --zone=us-central1-a --format=yaml",
      "accept": [
        "^gcloud\\s+compute\\s+instances\\s+describe\\s+radiology\\-viewer\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-zone=us\\-central1\\-a\\s+\\-\\-format=yaml$"
      ],
      "success": "La VM radiology-viewer est RUNNING. Le disque persistant du même nom est son disque de démarrage."
    },
    {
      "id": "export-service-config",
      "prompt": "Exportez la configuration Cloud Run dans us-central1. Relevez l’image déclarée.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=export",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$"
      ],
      "success": "Le conteneur utilise l’image referrals-api du dépôt Artifact Registry. Cet export contient la configuration."
    },
    {
      "id": "read-serving-revision",
      "prompt": "Consultez le service avec son état complet. Comparez la dernière révision créée et celle qui reçoit le trafic.",
      "hint": "gcloud run services describe referrals-api --project=oca-hospital-review --region=us-central1 --format=yaml",
      "accept": [
        "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=yaml$"
      ],
      "success": "La révision 00007 est la dernière créée. La révision 00006 est prête et reçoit encore 100 % du trafic.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+run\\s+services\\s+describe\\s+referrals\\-api\\s+\\-\\-project=oca\\-hospital\\-review\\s+\\-\\-region=us\\-central1\\s+\\-\\-format=export$",
          "why": "Le format export omet l’état du service. Utilisez --format=yaml pour lire la révision prête et le trafic."
        }
      ]
    }
  ]
}
```

### Quels éléments joindre au ticket ?

- **VM de radiologie.** Le champ `disks[].boot` identifie le disque de démarrage. Le champ `status: RUNNING` confirme que la VM est démarrée. L’équipe infrastructure vérifie ensuite la version du système invité et les correctifs installés avant de planifier l’intervention.
- **Configuration de l’API.** Le champ `spec.template.spec.containers[].image` indique l’image déclarée pour le service. L’équipe applicative joint l’export à la revue du changement et garde la responsabilité de mettre à jour les dépendances de cette image.
- **Trafic de l’API.** Le champ `status.latestCreatedRevisionName` signale la révision nouvellement créée. Le champ `status.traffic` montre que les requêtes arrivent encore sur la révision précédente. Dans [Logs Explorer](https://cloud.google.com/run/docs/logging#viewing-logs-cloud-logging), choisissez la ressource **Cloud Run Revision** et filtrez sur `referrals-api-00007-j7m`. Relevez les événements de la nouvelle révision avant de valider le changement.

## Cartographier les charges de travail de l'hôpital

L'application des deux axes transforme un débat vague en un portefeuille que l'on peut justifier :

```text
Charge de travail                 Modèle de déploiement  Modèle de service       Justification
--------------------------------  ---------------------  ----------------------  ---------------------------------------
Base principale des dossiers      Privé / sur site       Sur site, maintien      Contrôle réglementaire en cours
Analyse de cohortes de recherche  Hybride                PaaS (BigQuery)         Interroger des copies désidentifiées
Plateforme de rendez-vous         Multicloud             SaaS (éditeur acquis)   Héritée lors du rachat de la clinique
Nouveau portail patient           Cloud public           PaaS (Cloud Run)        Petite équipe, mise à l'échelle requise
Imagerie radiologique historique  Cloud public           IaaS (Compute Engine)   L'éditeur certifie une image OS précise
Courriel et documents du personnel Cloud public          SaaS (Workspace)        Aucun intérêt à exploiter des serveurs
```

Le choix d'un modèle de service est réversible. Après l'accord du régulateur, l'hôpital pourra migrer la base des dossiers vers des services gérés. Plus tard, les ingénieurs pourront refondre le serveur de radiologie en conteneurs sur GKE ou Cloud Run pour ne plus gérer les correctifs du système d'exploitation.

## Gouvernance, identités et compromis de coût entre modèles

Passer d'un seul centre de données privé à une architecture **hybride** ou **multicloud** change les habitudes quotidiennes bien au-delà de l'hébergement des serveurs :

- **Identité et accès cohérents** : des annuaires distincts sur site, dans Google Cloud et chez un second fournisseur peuvent laisser des comptes orphelins et des lacunes d'audit. Une authentification unique centralisée et la fédération des rôles via Cloud IAM rendent le retrait des accès cohérent dans tous les environnements.
- **Réseau et latence** : prévoyez une connexion entre les systèmes sur site et le VPC cloud. Cloud VPN chiffre le trafic. Cloud Interconnect fournit une connectivité privée dont le chiffrement se configure séparément, par exemple avec HA VPN over Cloud Interconnect. Gardez les composants applicatifs qui échangent souvent près de leur base principale pour éviter des allers-retours lents entre centres de données.
- **Compétences et outils** : exploiter deux clouds publics oblige les ingénieurs à connaître plusieurs syntaxes IAM, tableaux de facturation, consoles de supervision et configurations réseau. Une plateforme de conteneurs commune et des standards SQL facilitent le travail dans les deux environnements. Testez séparément les réseaux et les règles IAM de chaque fournisseur.
- **Évolution de la responsabilité partagée** : en IaaS, les équipes continuent à gérer les calendriers de correctifs, les pare-feu des hôtes et les exercices de sauvegarde. Avec PaaS et SaaS, l'effort se déplace vers la configuration, les droits IAM minimaux, les règles de prévention des pertes de données et la surveillance des journaux d'audit.

## Évaluer les cas où le cloud privé reste pertinent

Même si le cloud public répond bien à la demande variable, à l'IA gérée et à la portée mondiale, un **cloud privé** reste adapté dans certains cas : des règles nationales de souveraineté interdisent l'hébergement externe, une charge stable tourne déjà sur du matériel amorti, ou un système industriel en temps réel exige une latence locale très faible dans une usine isolée. Réexaminez ces hypothèses chaque année, car les fournisseurs ajoutent des frontières régionales, des contrôles de souveraineté et des solutions de périphérie. Pour chaque exception, consignez un responsable, une justification de conformité et une date de révision. Une conservation temporaire sur site ne doit pas devenir une enclave oubliée qui ralentit l'analyse, la reprise après sinistre ou la création de services pour l'hôpital.

Suivre le **niveau de service** de chaque charge dans un catalogue d'architecture montre à la direction où part le temps des ingénieurs. Une migration progressive de VM IaaS vers PaaS et SaaS gérés peut récupérer des heures de maintenance pour accélérer la livraison, renforcer la sécurité par défaut et réduire les interruptions imprévues.

:::predict Une responsable de clinique dit : « Nous avons acheté une messagerie SaaS, donc Google Cloud est responsable si un employé publie un tableur de patients ou tombe dans un piège d'hameçonnage. » Est-ce exact ?
**Non.** Dans tous les modèles cloud, y compris SaaS, le client reste responsable des identités, de l'authentification multifacteur, des autorisations d'accès, de la classification des données et des règles de partage externe. Le SaaS délègue le matériel et les correctifs, jamais la gouvernance des données.
:::

:::warning Ne choisissez pas IaaS par habitude et ne confondez pas hybride avec multicloud
Les équipes habituées aux centres de données migrent parfois directement vers des VM même si **PaaS**, comme Cloud Run, évite les correctifs du système d'exploitation et met la capacité à l'échelle automatiquement. Relier son centre de données à **un seul** cloud public relève du **cloud hybride**, pas du multicloud. Le multicloud exige l'usage d'au moins deux fournisseurs de cloud public.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-1.2
Distinguez les déploiements **privé**, **hybride** et **multicloud** à partir d'indices comme la résidence locale des données, les pics de charge ou une acquisition. Associez les charges à **IaaS**, **PaaS** ou **SaaS** selon l'équilibre entre **contrôle** et **effort d'exploitation**. Retenez que les données, les utilisateurs et les décisions d'accès restent sous la responsabilité du client dans tous les modèles.
:::
