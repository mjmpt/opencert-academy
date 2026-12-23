---
id: cdl-l-4.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-4.2]
lang: fr
title: "Développement d'applications modernes et produits hybrides ou multicloud"
summary: "Pourquoi les microservices et les services gérés accélèrent la livraison et réduisent les coûts, et quels produits Google Cloud fonctionnent dans des environnements hybrides et multicloud (GKE Enterprise, AlloyDB Omni, BigQuery Omni, Cloud SQL, Looker)."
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
  - url: https://cloud.google.com/alloydb/omni/docs/overview
    title: "AlloyDB Omni overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["AlloyDB Omni"]
  - url: https://cloud.google.com/bigquery/docs/omni-introduction
    title: "Introduction to BigQuery Omni (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["BigQuery Omni", "AWS", "Azure"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Une banque veut des versions hebdomadaires et des données localisées
Une banque européenne met à jour son application bancaire mobile seulement quatre fois par an : chaque grande version bloque les équipes dès qu'un bogue apparaît. Les règles nationales imposent de garder les dossiers clients principaux dans les centres de données du pays. Une activité cartes acquise récemment conserve ses journaux dans un autre cloud public. Le mémo du CTO exige trois résultats : « Publier chaque semaine, conserver les dossiers réglementés dans le pays et analyser les données de tous les clouds sans déplacer de grands fichiers. »
:::

## Comment le développement moderne accélère l'activité

L'ingénierie cloud-native remplace les versions monolithiques fragiles par cinq résultats métier mesurables :

| Modèle monolithique historique | Approche cloud-native | Gain métier |
|---|---|---|
| Grande version trimestrielle | **Microservices** livrés séparément | Mise en marché plus rapide et rayon d'impact limité |
| Serveurs et bases autogérés | Services **gérés ou sans serveur** et CI/CD | Les ingénieurs créent des fonctions au lieu d'appliquer des correctifs |
| Toute l'application mise à l'échelle pour un écran chargé | Seuls les services occupés montent en charge | **Coûts optimisés** et dépenses prévisibles |
| Un bogue fait tomber tout le portail | Isolement entre services | **Évolutivité et résilience** accrues |
| Listes de contrôle manuelles | Conteneurs standard et pipelines automatisés | **Efficacité opérationnelle** améliorée |

Séparer l'application bancaire en `accounts`, `payments` et `notifications` permet de publier en quelques minutes un changement mineur de notification, sans refaire les tests complets des paiements.

## Produits Google Cloud pour le mode hybride et multicloud

Les règles, acquisitions et systèmes historiques obligent la plupart des grandes entreprises à exploiter plusieurs environnements durant des années. Google Cloud propose des services qui unifient l'exploitation, les bases et les analyses entre site local et clouds publics :

| Produit | Environnements pris en charge | Valeur métier principale |
|---|---|---|
| **GKE Enterprise** | Google Cloud, sur site, AWS et Azure | Parc Kubernetes cohérent, politique, sécurité et exploitation centralisées |
| **AlloyDB Omni** | Site local, périphérie, autres clouds et ordinateurs | Performances compatibles PostgreSQL où les données doivent rester |
| **BigQuery Omni** | **Amazon S3** et **Azure Blob Storage** | Interroger les données multicloud sur place en SQL BigQuery, sans copie massive |
| **Cloud SQL** | Google Cloud géré et connectivité hybride | Moteurs MySQL, PostgreSQL et SQL Server portables |
| **Looker** | BigQuery, AlloyDB, Snowflake, AWS, Azure et autres | Une couche sémantique gouvernée pour des indicateurs cohérents |

Les **conteneurs et standards ouverts** rendent cette stratégie durable. Une image OCI peut fonctionner dans GKE Google Cloud, dans un cluster GKE Enterprise au centre national et sur d'autres plateformes Kubernetes. Une équipe plateforme peut appliquer les mêmes règles et réduire l'enfermement propriétaire.

## Architecture cible de la banque européenne

```text
Services bancaires mobiles, versions indépendantes hebdomadaires :
  accounts-svc       -> GKE Google Cloud       déploiements CI/CD chaque semaine
  payments-svc       -> GKE Google Cloud       mise à l'échelle aux jours de paie
  notifications-svc  -> Cloud Run              mise à zéro la nuit

Base réglementée des clients, conservée dans le pays :
  AlloyDB Omni dans le centre national
  Nœuds Kubernetes locaux gérés dans le même parc GKE Enterprise

Activité cartes acquise, données dans un autre cloud public :
  Journaux bruts conservés dans le stockage objet existant
  BigQuery Omni interroge les objets dans la région AWS prise en charge

Rapports communs de direction :
  Modèle sémantique Looker sur BigQuery, BigQuery Omni et AlloyDB Omni
  Définition canonique d'« actif » pour toutes les unités
```

Une équipe plateforme centrale qui exploite GKE Enterprise et les garde-fous CI/CD partagés permet aux équipes produit de publier chaque semaine sans maîtriser séparément trois chaînes d'outils cloud.

## Gérer les compromis réels du mode hybride et multicloud

La direction souhaite parfois un multicloud sans enfermement. Exploiter les mêmes services de production dans plusieurs clouds entraîne des coûts cachés : audits de sécurité dupliqués, frais de sortie réseau, surface d'attaque plus large et compétences plus difficiles à recruter. Les architectes pragmatiques choisissent un **multicloud ciblé** :

- **Employer la portabilité là où elle est utile** : conteneurs OCI via **GKE Enterprise**, moteurs PostgreSQL avec **Cloud SQL ou AlloyDB Omni**, SQL analytique avec **BigQuery Omni** et modèles d'infrastructure reproductibles. Évitez les intégrations propriétaires inutiles.
- **Garder le calcul près des grands volumes** : ne transférez pas 50 To chaque nuit entre clouds pour un seul rapport. **BigQuery Omni** interroge directement des données dans AWS S3 et Azure Blob Storage dans leurs régions d'origine. Il peut sélectionner et agréger les lignes avant de retourner le résultat. Les limites et frais diffèrent selon que l'on retourne des résultats ou transfère les données. Vérifiez région et coût des requêtes.
- **Unifier gouvernance et indicateurs** : centralisez les définitions BI dans **Looker** pour que les directeurs et filiales partagent les mêmes mesures de client actif, attrition et marge brute.
- **Investir dans l'ingénierie plateforme** : une petite équipe centrale entretient les modèles de conteneur, vérifications CI/CD et politiques de parc. Les développeurs gardent leur vitesse sans perdre la conformité.

## Moderniser progressivement dans un secteur réglementé

Les banques, assureurs et hôpitaux ne passent pas à des livraisons hebdomadaires du jour au lendemain. Commencez par un service client non central, comme les notifications mobiles ou le dépôt de documents, sur **Cloud Run** ou **GKE**. Reliez-le par API aux bases nationales historiques, comme **AlloyDB Omni**, et prouvez les tests automatisés, l'observabilité et le retour arrière. Après validation de stabilité par le risque et les régulateurs, migrez progressivement les domaines principaux sans risquer une panne bancaire de plusieurs jours ni une infraction.

## Appliquer des contrôles de sécurité, réseau et coût cohérents

Un environnement hybride et multicloud demande une normalisation intentionnelle :

- **Fédération d'identité unifiée** : associer le répertoire d'entreprise à Cloud IAM, aux clusters nationaux et aux comptes acquis afin qu'un départ retire rapidement tous les accès.
- **Observabilité standard** : agréger les métriques, journaux et alertes SLO de **GKE Enterprise**, **AlloyDB Omni** et **Cloud Run** dans des tableaux communs.
- **Visibilité FinOps entre clouds** : étiqueter les ressources avec `owner`, `environment` et `cost-center` chez chaque fournisseur afin que la finance mesure les coûts unitaires totaux.

Une stratégie plateforme standardisée transforme la complexité d'acquisition en agilité durable.

## Préparer les équipes au multicloud et aux microservices

Les choix techniques ne réussissent qu'avec un mode opératoire clair. Avant d'ouvrir **GKE Enterprise**, **AlloyDB Omni** ou **BigQuery Omni**, désignez une petite équipe plateforme responsable des modèles CI/CD, règles de base, mises à niveau et procédures de connectivité. Les équipes produit consomment alors des environnements en libre-service sans recréer réseau, fédération d'identité ou journaux de conformité pour chaque version.

Des revues d'architecture trimestrielles vérifient les étiquettes de résidence, les frais de sortie et les définitions Looker à mesure que l'organisation évolue. La portabilité doit continuer à offrir des délais prévisibles sans perdre le contrôle financier et de sécurité.

:::predict Une analyste veut copier chaque nuit 40 To de journaux de cartes depuis Amazon S3 vers Google Cloud pour exécuter des rapports SQL mensuels. Quel produit évite ce transfert ?
**BigQuery Omni.** Il exécute des requêtes SQL BigQuery **directement sur les données dans AWS S3 ou Azure Blob Storage**, sans copie nocturne. Budgétez séparément le calcul des requêtes et tout transfert inter-cloud que l'équipe configure.
:::

:::warning Ne découpez pas un monolithe sans CI/CD ni observabilité
Passer à vingt services sans pipeline automatisé, journaux centralisés et responsabilités d'équipe multiplie les frictions. Mettez en place automatisation et responsabilité plateforme en même temps que le découpage.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-4.2b
Reliez **microservices**, **services gérés** et **automatisation** à la rapidité, au coût, à la résilience et à l'efficacité. Associez **GKE Enterprise** au Kubernetes multicloud unifié, **AlloyDB Omni** aux performances PostgreSQL sur plusieurs environnements, **BigQuery Omni** aux requêtes sur S3 et Azure sur place, **Cloud SQL** aux moteurs portables et **Looker** à la couche sémantique partagée.
:::
