---
id: cdl-l-4.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: fr
title: "Calcul sur Google Cloud : Compute Engine, GKE, Cloud Run et Cloud Run functions"
summary: "La valeur métier de l'exécution de machines virtuelles sur Compute Engine, de conteneurs sur GKE et de code serverless sur Cloud Run et Cloud Run functions, et la façon de choisir entre eux."
origin: ai-draft
sources:
  - url: https://cloud.google.com/compute/docs/instances
    title: "Compute Engine instances (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["virtual machine"]
  - url: https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview
    title: "GKE overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Kubernetes", "Autopilot"]
  - url: https://cloud.google.com/run/docs/overview/what-is-cloud-run
    title: "What is Cloud Run (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run", "scale"]
  - url: https://cloud.google.com/functions/docs/concepts/overview
    title: "Cloud Run functions overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Run functions"]
  - url: https://docs.cloud.google.com/run/docs/configuring/execution-environments
    title: "Cloud Run execution environments"
    checked: 2026-12-23
    expect: ["sandboxed"]
  - url: https://docs.cloud.google.com/run/docs/configuring/billing-settings
    title: "Cloud Run billing settings"
    checked: 2026-12-23
    expect: ["Request-based billing"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pic de soirée électorale et mise à l'échelle manuelle
Un éditeur de médias numériques exploite son site d'actualité, un pipeline de transcodage vidéo et de petits scripts qui redimensionnent les vignettes après l'envoi d'un article. Lorsqu'une actualité majeure survient, le trafic est multiplié par dix en cinq minutes. Les ingénieurs plateforme passent la moitié de leur semaine à appliquer les correctifs aux VM et à redimensionner les clusters à la main. Après un ralentissement lors d'une soirée électorale, la direction demande d'associer chaque charge au service de calcul Google Cloud approprié avec mise à l'échelle automatique.
:::

## Comparer les quatre services de calcul principaux de Google Cloud

Chaque offre établit un compromis entre **contrôle de l'infrastructure** et **simplicité d'exploitation gérée** :

| Option | Ce que gère le client | Mise à l'échelle et facturation | Usage adapté |
|---|---|---|---|
| **Compute Engine** (VM) | Système, correctifs, logiciels et configuration d'échelle | Groupes d'instances ; facturation tant que la VM tourne | Applications historiques, contrôle OS ou GPU personnalisé |
| **GKE** (Kubernetes géré) | Charges en **Autopilot** ou pools de nœuds en **Standard** | Mise à l'échelle des pods et nœuds ; Autopilot facture les ressources demandées | Nombreux microservices portables Kubernetes |
| **Cloud Run** (conteneurs sans serveur) | Image de conteneur ou code source | Requêtes et mise à l'échelle automatiques, **jusqu'à zéro** | Applications web, API HTTP, trafic irrégulier |
| **Cloud Run functions** (pilotées par événement) | Une fonction légère | Déclenchement par événement ou HTTP ; facturation par exécution | Logique réagissant aux téléversements Cloud Storage ou Pub/Sub |

- **Compute Engine** offre la plus grande flexibilité du système, une migration lift and shift rapide, des formes personnalisées avec mémoire ou GPU, des remises d'usage engagé pour les charges continues et des **Spot VM** pour les lots interruptibles.
- **Google Kubernetes Engine (GKE)** fournit des plans de contrôle Kubernetes gérés par Google. En **Autopilot**, Google gère les nœuds, le renforcement de sécurité et l'échelle. En **Standard**, le client contrôle directement les pools de nœuds.
- **Cloud Run** exécute des conteneurs sans état derrière des points HTTPS. Il monte rapidement en charge pendant une actualité, puis redescend à zéro la nuit pour minimiser le coût d'inactivité.
- **Cloud Run functions**, anciennement Cloud Functions, exécute de petits scripts quand un fichier arrive dans Cloud Storage ou un message Pub/Sub est publié, sans serveur d'interrogation qui reste inactif.

```oca-lab
{
  "id": "cdl-4-2-compute-choice-branch",
  "type": "branch",
  "title": "Arbre de décision : choisir Compute Engine, GKE, Cloud Run ou Cloud Run functions",
  "prompt": "Choisissez le service de calcul Google Cloud le plus géré qui respecte les contraintes techniques de la charge.",
  "trademark": "Exercice illustratif de sélection du calcul pour Google Cloud Digital Leader. Google Cloud, Compute Engine, GKE, Cloud Run et Cloud Run functions sont des marques de Google LLC. OpenCert Academy n'est pas affiliée à Google.",
  "start": "c1",
  "nodes": {
    "c1": {
      "prompt": "La charge exige-t-elle le contrôle complet du système d'exploitation, un noyau personnalisé ou une image VM certifiée par l'éditeur ?",
      "choices": [
        {
          "label": "Oui, une image ou un noyau précis est requis",
          "outcome": "Compute Engine",
          "verdict": "best",
          "explain": "Compute Engine permet de choisir et de gérer le système invité. Utilisez un groupe d’instances géré pour remplacer les instances ou en ajuster le nombre à partir d’un modèle commun."
        },
        {
          "label": "Non, nous pouvons déployer du code, une fonction ou un conteneur standard",
          "next": "c2"
        },
        {
          "label": "L’application exige un noyau fourni par l’éditeur. La déployer dans un conteneur sur Cloud Run",
          "outcome": "L’environnement d’exécution ne peut pas charger le noyau requis",
          "verdict": "avoid",
          "explain": "Cloud Run exécute les conteneurs dans un environnement isolé géré par Google. Le conteneur ne démarre pas une image de système invité et ne remplace pas le noyau. Utilisez Compute Engine si l’application doit démarrer sur une image de VM certifiée par l’éditeur."
        }
      ]
    },
    "c2": {
      "prompt": "Quelle description correspond le mieux à la charge et à l'équipe d'exploitation ?",
      "choices": [
        {
          "label": "Petit script spécialisé déclenché par un téléversement ou un événement Pub/Sub",
          "outcome": "Cloud Run functions",
          "verdict": "best",
          "explain": "Cloud Run functions répond aux événements Cloud Storage ou Pub/Sub dans un environnement géré. Estimez le coût à partir de la facturation Cloud Run et des services de livraison des événements."
        },
        {
          "label": "Application web sans état, API REST ou microservice conteneurisé à trafic irrégulier",
          "outcome": "Cloud Run",
          "verdict": "best",
          "explain": "Cloud Run gère les instances de conteneur. Un service peut ramener leur nombre à zéro si son minimum est fixé à zéro."
        },
        {
          "label": "Ensemble complexe de services liés exigeant Kubernetes portable et orchestration précise",
          "outcome": "GKE, Autopilot en premier choix",
          "verdict": "best",
          "explain": "GKE Autopilot expose les API Kubernetes tandis que Google gère les nœuds, correctifs et protections de base."
        }
      ]
    }
  }
}
```

## Facturation, démarrages à froid et portabilité des conteneurs

Faire correspondre **profil du trafic et modèle tarifaire** peut économiser beaucoup. Une charge calme la nuit et soumise à des pics préfère souvent **Cloud Run**, dont la facturation suit les requêtes actives plutôt que les heures d'une VM inactive. Le compromis est le démarrage à froid : repartir de zéro peut ajouter un court délai. Pour un point de terminaison sensible à la latence, configurer un petit nombre minimal d'instances peut le réduire. Les charges lourdes et stables 24 h sur 24 coûtent souvent moins avec **Compute Engine** ou **GKE** et des remises d'utilisation engagée.

Les conteneurs **OCI** standard gardent une portabilité stratégique. Une image conçue pour **Cloud Run** peut ensuite être déployée dans **GKE** sans réécriture du code si l'équipe a besoin d'un maillage de services ou d'une orchestration multi-cluster.

## Reconcevoir la plateforme média avant les prochaines élections

```text
Charge                    Ancienne configuration   Cible Google Cloud       Gain métier principal
------------------------  -----------------------  -----------------------  ----------------------------------
Site d'actualité          6 VM dimensionnées main  Cloud Run                Pic x10, mise à zéro
Transcodage vidéo         4 VM surdimensionnées   GKE Autopilot            Conteneurs parallèles et auto-échelle
Script de vignettes       Cron dans une VM         Cloud Run functions      Déclenché par fin de dépôt Cloud Storage
Serveur publicitaire certifié 2 VM historiques     Compute Engine (MIG)     Garde l'image OS approuvée
```

Les correctifs passent de douze VM à deux. Le site absorbe automatiquement le pic multiplié par dix et les développeurs peuvent revenir sur une version conteneur en quelques minutes.

## Comparer contrôle, sécurité et compétences

Choisir une plateforme est aussi une décision sur les personnes. Posez quatre questions :

- **L'application exige-t-elle des disques locaux avec état ou un noyau particulier ?** Les ERP historiques ou pilotes de noyau Windows restent sur **Compute Engine**, avec disques persistants et instantanés dans des groupes gérés.
- **Combien de services l'équipe partage-t-elle ?** Une à cinq API sont souvent plus rapides à lancer sur **Cloud Run** sans gérer de cluster. Des dizaines de microservices avec plusieurs équipes autonomes bénéficient de l'isolation, découverte et gouvernance de **GKE**. Préférez **Autopilot**, sauf si une configuration de noyau impose les pools **Standard**.
- **L'exécution est-elle courte et pilotée par événements ?** Les tâches légères activées par dépôt de fichier, message Pub/Sub ou planification conviennent à **Cloud Run functions**, facturées pendant l'exécution.
- **Comment appliquer les frontières de sécurité ?** Pour **Compute Engine**, corrigez souvent les systèmes invités et évitez SSH public ; utilisez le tunnel Identity-Aware Proxy. Pour **GKE** et **Cloud Run**, analysez les images dans CI/CD, exécutez sans privilèges root, choisissez une base minimale et attribuez à chaque service un compte avec privilèges minimaux.

## Éviter les pièges de mise à l'échelle aux heures de pointe

Même un service à mise à l'échelle automatique rencontre des limites si ses dépendances ne suivent pas. Monter le service web **Cloud Run** de 2 à 200 conteneurs pendant une actualité peut saturer le pool de connexions d'une petite base relationnelle. Combinez l'échelle de calcul avec le **pooling de connexions**, le cache **Cloud CDN** pour les pages en lecture, **Pub/Sub** pour les tâches asynchrones et des **tests de charge** réalistes avant une élection, un lancement produit ou une période de soldes.

## Associer résilience et rapidité de livraison aux SLA

Au-delà du coût, voyez comment chaque service rend les mises en production plus sûres. **Cloud Run** permet de répartir le trafic entre versions et de revenir en arrière rapidement. Envoyez 5 % des lecteurs vers une version, vérifiez les signaux clés (latence et erreurs) et rétablissez la version précédente si les erreurs montent. **GKE** fournit déploiements progressifs, canaris et manifestes déclaratifs Kubernetes gérés avec GitOps. **Compute Engine** remplace progressivement les VM avec des modèles de **groupes d'instances gérés (MIG)** pour automatiser les correctifs au lieu de dépendre de sessions SSH manuelles.

Une règle de décision de calcul dans le manuel d'ingénierie évite de répéter les débats et accélère les nouveaux projets.

## Réviser continuellement le calcul après le lancement

Les charges évoluent. Une API de campagne saisonnière créée sur **Cloud Run** peut ensuite servir un trafic mondial stable et justifier des remises d'usage engagé ou GKE Autopilot. Des scripts par lots inactifs sur de grandes VM **Compute Engine** peuvent réduire leurs coûts après conversion en fonctions événementielles **Cloud Run functions**. Prévoyez des revues semestrielles avec les rapports **Cloud Billing**.

Reliez chaque option à **Cloud Logging**, **Cloud Monitoring** et à des comptes de service à privilèges minimaux. Un changement de plateforme ne doit pas créer de lacune de visibilité, d'alerte ou de sécurité. Des modèles de conteneurs partagés aident les équipes à démarrer proprement avec peu de maintenance.

:::predict Une petite startup de deux développeurs crée une API JSON sans état, utilisée par moments le jour et jamais la nuit. Faut-il provisionner un cluster GKE Standard de plusieurs nœuds ?
**Non.** Gérer Kubernetes ajoute une charge inutile à un petit service. Déployez le conteneur sur **Cloud Run** : Google gère l'échelle, y compris jusqu'à zéro, HTTPS et les retours arrière sans interruption.
:::

:::warning Choisissez le service le plus géré qui répond au besoin
Descendez vers les VM **Compute Engine** seulement si licence, noyau personnalisé ou matériel spécialisé imposent un contrôle de bas niveau. Commencez par **Cloud Run**, **Cloud Run functions** ou **GKE Autopilot** pour réduire l'exploitation.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-4.2
Associez les besoins à **Compute Engine** (contrôle, VM historiques, autoscaling MIG), **GKE** (Kubernetes géré, **Autopilot ou Standard**), **Cloud Run** (conteneurs sans serveur, mise à zéro) et **Cloud Run functions** (petites tâches événementielles). Comprenez comment le profil du trafic influe sur le coût entre sans serveur et VM.
:::
