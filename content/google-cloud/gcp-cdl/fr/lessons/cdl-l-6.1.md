---
id: cdl-l-6.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.1]
lang: fr
title: "Maîtriser les coûts cloud : de CapEx à OpEx, gouvernance financière, hiérarchie des ressources et contrôle de la consommation"
summary: "Comment le passage au cloud fait basculer les CapEx vers les OpEx et modifie le TCO, qui doit gérer les coûts cloud, comment les personnes, les processus et la technologie maîtrisent les dépenses, comment la hiérarchie des ressources aide, et quels outils contrôlent la consommation."
origin: ai-draft
sources:
  - url: https://cloud.google.com/resource-manager/docs/cloud-platform-resource-hierarchy
    title: "Resource hierarchy (Resource Manager documentation)"
    checked: 2026-11-24
    expect: ["organization", "folders", "projects"]
  - url: https://cloud.google.com/billing/docs/how-to/budgets
    title: "Create, edit, or delete budgets and budget alerts (Cloud Billing documentation)"
    checked: 2026-12-12
    expect: ["threshold", "forecasted"]
  - url: https://cloud.google.com/docs/quotas/overview
    title: "Cloud Quotas overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["quota"]
  - url: https://cloud.google.com/billing/docs/reports
    title: "View your Cloud Billing reports and cost trends (Cloud Billing documentation)"
    checked: 2026-11-24
    expect: ["reports"]
  - url: https://cloud.google.com/compute/docs/instances/spot
    title: "Spot VMs (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["Spot VMs"]
  - url: https://cloud.google.com/blog/products/compute/introducing-dynamic-workload-scheduler
    title: "Introducing Dynamic Workload Scheduler (Google Cloud blog)"
    checked: 2026-11-24
    expect: ["Dynamic Workload Scheduler", "Flex Start"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Courriel du comité : « Qui est responsable de la facture cloud ? »
Six mois après la migration vers Google Cloud, une entreprise de formation en ligne reçoit une facture 40 % au-dessus des prévisions. La finance ne sait pas quel service a provoqué le dépassement : un projet de test a laissé de grandes VM allumées tout le week-end, et une équipe de science des données a lancé des grappes GPU coûteuses sans date d'arrêt ni alerte budget. Le CFO demande au CTO : « Fournissez avant la clôture du mois prochain un plan de gouvernance financière cloud qui définit la responsabilité, les garde-fous et la visibilité des dépenses. »
:::

## Passer du CapEx à l'OpEx et comprendre le TCO

Les **dépenses d'investissement (CapEx)** achètent d'avance des serveurs et racks dimensionnés pour un pic futur, puis amortis durant plusieurs années. Les **dépenses d'exploitation (OpEx)** paient sur les factures mensuelles les ressources cloud consommées. Ce changement évite l'achat de matériel inutilisé, mais supprime les délais de bons de commande : des ingénieurs peuvent lancer des GPU coûteux en quelques secondes et oublier de les arrêter la nuit.

Le **coût total de possession (TCO)** compare toutes les dépenses sur le cycle de vie. Le TCO sur site inclut matériel, licences système, espace, alimentation, refroidissement, personnel et renouvellement. Le TCO cloud comprend consommation, licences gérées, réseau et travail FinOps. Le cloud réduit le TCO **seulement si l'usage est maîtrisé**.

Une gouvernance financière cloud efficace (**FinOps**) réunit **personnes** (ingénieurs attentifs aux coûts, partenaires finance et dirigeants), **processus** (étiquettes, budgets, revues mensuelles et nettoyage) et **technologie** (labels, exports de facturation, quotas et recommandations).

## Hiérarchie des ressources Google Cloud

Google Cloud organise les ressources dans une hiérarchie parent-enfant qui fournit **contrôle d'accès**, **héritage des règles**, **limites de conformité** et **visibilité des coûts** :

```oca-walkthrough
{
  "id": "cdl-6-1-resource-hierarchy-flow",
  "mode": "flow",
  "title": "Hiérarchie des ressources Google Cloud et héritage",
  "caption": "Les règles, permissions IAM et contraintes d'organisation descendent de la racine Organization aux ressources facturables.",
  "trademark": "Schéma illustratif de hiérarchie pour Google Cloud Digital Leader. Google Cloud et Resource Manager sont des marques de Google LLC. OpenCert Academy n'est pas affiliée à Google.",
  "nodes": [
    { "id": "org", "label": "Nœud organisation" },
    { "id": "folder", "label": "Dossiers (service / environnement)" },
    { "id": "proj", "label": "Projets (unité de facturation)" },
    { "id": "res", "label": "Ressources (VM et bases)" }
  ],
  "steps": [
    {
      "label": "1. Racine de l'organisation",
      "note": "Associée au domaine d'entreprise, par exemple example-edu.com. Définissez une fois les règles globales, régions autorisées ou blocage du stockage public.",
      "activeNodes": ["org"],
      "badge": "Racine globale"
    },
    {
      "label": "2. Dossiers pour la structure",
      "note": "Regroupez les services ou environnements, comme production, hors production et science des données. Les dossiers peuvent être imbriqués et transmettre IAM vers le bas.",
      "activeNodes": ["org", "folder"],
      "activeEdge": "org->folder",
      "badge": "Héritage"
    },
    {
      "label": "3. Projets, facturation et API",
      "note": "L'activation de service, les quotas et l'attribution de facturation sont liés au projet. Des labels identifient le propriétaire et le centre de coûts.",
      "activeNodes": ["folder", "proj"],
      "activeEdge": "folder->proj",
      "badge": "Responsable et budget"
    },
    {
      "label": "4. Ressources facturables",
      "note": "VM, buckets Cloud Storage, jeux BigQuery et GPU résident dans un projet et héritent des règles définies plus haut.",
      "activeNodes": ["proj", "res"],
      "activeEdge": "proj->res",
      "badge": "Piste d'audit complète"
    }
  ]
}
```

## Comparer les outils de contrôle de consommation

| Outil | Fonction principale | Exemple opérationnel |
|---|---|---|
| **Quotas de ressources** | Plafonner l'utilisation maximale dans un projet, ajustable à la baisse | Limiter les GPU de bac à sable |
| **Budgets avec alertes** | Courriels ou Pub/Sub sur dépenses réelles ou **prévues** | Alertes initiales à **50 %, 90 % et 100 %** |
| **Budgets avec plafond de dépense** | Limiter certains services pris en charge au plafond défini | Réduire automatiquement l'usage API pris en charge |
| **Rapports Cloud Billing** | Visualiser tendances par projet, service, SKU et **label** | Repérer vite les VM de test du week-end |
| **Dynamic Workload Scheduler** | Réserver efficacement des GPU/TPU rares avec Flex Start ou Calendar | Planifier un entraînement de modèle |
| **Spot VM** | Capacité de calcul disponible et fortement remisée | Traitement par lots tolérant aux pannes et tests CI |

Différence importante : les budgets standard **avec alertes** préviennent, mais **n'arrêtent pas automatiquement les dépenses**. Pour un plafonnement automatique, utilisez les plafonds pris en charge, des quotas stricts ou un événement Pub/Sub de budget avec une automatisation maison, qui peut avoir du délai et n'est pas une coupure de facturation garantie.

## Appliquer FinOps aux personnes, processus et technologies

Les outils ne suffisent pas si la culture d'ingénierie ignore les factures. Un programme **FinOps** aligne trois piliers :

- **Personnes** : associer les analystes finance, familiers des prévisions et TCO, aux ingénieurs cloud responsables des tailles, classes de stockage et calendriers, sous un parrainage visible. Montrer chaque semaine le coût des décisions aux équipes produit au lieu d'attendre deux mois.
- **Processus** : tenir une revue mensuelle légère, exiger un **propriétaire de projet** et un label `cost-center` avant provisionnement, approuver les demandes GPU coûteuses, arrêter les environnements de test hors heures et retirer les disques orphelins, IP statiques et instantanés périmés.
- **Technologie** : exporter **Cloud Billing vers BigQuery** pour découper les données dans **Looker**, attacher les seuils d'alerte (50 %, 90 %, 100 % réels et prévisions), imposer des **quotas** prudents en bac à sable et agir sur les recommandations automatiques de dimensionnement.

## Comment la hiérarchie clarifie sécurité et coûts

La structure **Organization -> Folders -> Projects -> Resources** évite le désordre. Les dossiers logiques, comme production, hors production, science de données ou services, permettent de définir les **Organization Policies** à la racine (régions, buckets publics, IP externes) et de les hériter automatiquement. Chaque charge ou expérience isolée dans son **projet** sépare attribution de facture, activation d'API, rayon d'impact et IAM. La finance peut alors identifier l'équipe responsable d'une hausse mensuelle.

## Choisir une tarification selon la prévisibilité du calcul

L'optimisation associe profil de charge et mode de prix :

- **À la demande** : grande flexibilité sans engagement, adaptée aux expériences brèves, pilotes imprévisibles et lancements sans historique.
- **Remises d'utilisation engagée (CUD)** : réduction en contrepartie d'un engagement stable sur un ou trois ans, adaptée aux bases de production, nœuds GKE et serveurs web actifs en permanence.
- **Spot VM** : capacité disponible fortement remisée, que Google peut reprendre. Adaptée au rendu sans état, builds CI/CD et entraînement ML avec points de reprise.
- **Dynamic Workload Scheduler** : planifie des GPU et TPU rares avec **Flex Start** (attendre une capacité moins coûteuse) et **Calendar** (réserver des créneaux garantis).

Associer labels, hiérarchie, budgets, quotas et tarification dimensionnée transforme l'OpEx imprévisible en investissement aligné sur l'activité.

## Suivre l'économie unitaire plutôt que le total brut

Une entreprise numérique en croissance s'attend à voir les dépenses augmenter avec le nombre de clients payants. Une équipe **FinOps** mature suit l'**économie unitaire** (coût par élève actif, appel API ou commande) avec le total. Si la facture monte de 20 % alors que les élèves doublent, l'efficacité s'est améliorée. Des indicateurs de coût unitaire partagés chaque trimestre alignent **finance, ingénierie et produit** sur une croissance rentable plutôt que sur des gels réactifs.

Associez les indicateurs à un nettoyage automatisé : supprimer disques sans attache, libérer IP statiques, expirer instantanés de test et appliquer les règles de cycle de vie **Cloud Storage** réduit la facture sans toucher la fiabilité des clients, archives réglementaires ou vitesse des développeurs. La responsabilité partagée transforme la maîtrise des coûts en habitude quotidienne.

## Appliquer FinOps dans l'entreprise de formation

```text
Hiérarchie : example-edu.com -> dossiers production, non-prod, data-science
Labels :     owner et cost-center obligatoires sur chaque projet
Budgets :    50 %, 90 %, 100 % réels + 110 % prévus -> responsable et FinOps
Quotas :     quota GPU réduit en data-science ; CPU limité hors production
Planning :   arrêt automatique des VM non-prod à 20 h et le week-end
Calcul :     Dynamic Workload Scheduler et Spot VM pour ML relançable
Visibilité : rapports Cloud Billing par label et export BigQuery pour tableaux
```

Le mois suivant, une alerte de budget à 50 % à mi-mois incite l'équipe de données à suspendre tôt une expérience peu utile. La facture finit à **moins de 5 % du budget**, chaque SKU majeur étant associé à un responsable métier.

:::predict Une équipe fixe un budget avec alertes de 10 000 USD et laisse quatre GPU allumés tout un week-end. Google Cloud les éteindra-t-il automatiquement au plafond ?
**Non.** Les budgets standard avec alertes envoient des notifications seulement. Associez-les à des **quotas**, à l'arrêt planifié hors heures ou à un budget plafond pour les services compatibles.
:::

:::warning Ne négligez pas le propriétaire de projet ni les labels de coûts obligatoires
Les dépenses sans **responsable** ni label **cost-center** deviennent des lignes orphelines impossibles à expliquer. Exigez les labels à la création du projet et tenez des revues mensuelles avec les équipes.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-6.1
Comparez **CapEx et OpEx** ainsi que le **TCO**, expliquez les trois piliers FinOps (**personnes, processus, technologie**), suivez la hiérarchie **Organization, Folder, Project, Resource** et distinguez **quotas**, **budgets avec alertes réelles et prévues**, **budgets plafond**, rapports de facturation, **Dynamic Workload Scheduler** et **Spot VM**.
:::
