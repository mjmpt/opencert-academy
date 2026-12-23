---
id: cdl-l-2.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.1]
lang: fr
title: "Le rôle des données : bases de données, entrepôts, lacs, types de données, chaîne d'approvisionnement des données et gouvernance"
summary: "Pourquoi les données comptent, en quoi les bases de données, les entrepôts de données et les lacs de données diffèrent, quels types de données existent, comment les données vont de leur création à l'action, et pourquoi la gouvernance et l'ouverture évitent les silos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-a-data-lake
    title: "What is a data lake? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data lake"]
  - url: https://cloud.google.com/learn/what-is-a-data-warehouse
    title: "What is a data warehouse? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/knowledge-catalog/docs/metadata-overview
    title: "About metadata in Knowledge Catalog (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Knowledge Catalog", "formerly Dataplex Universal Catalog"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket données : quatre définitions contradictoires du « total des ventes »
Une chaîne d'épiceries exploitant 300 magasins collecte des données partout : les caisses écrivent les ventes dans des bases locales, l'application de fidélité consigne les clics séparément, le marketing achète des jeux météo et démographiques, et les camions transmettent leur position GPS. Pourtant, à la réunion du lundi, chaque service présente un tableur différent sur le « total des ventes ». La nouvelle directrice des données ouvre un ticket de modernisation : « Construire une vue unique, gouvernée et fiable pour prévoir la demande et automatiser le réapprovisionnement grâce à l'IA. »
:::

## Quatre façons dont les données créent de la valeur

Le stockage brut coûte de l'argent. Des données bien organisées créent un avantage concurrentiel mesurable :

- **Informations métier en temps réel** : repérer une rupture de stock de pain dans des magasins urbains avant midi, pendant qu'un responsable peut encore agir.
- **Identification des tendances** : détecter sur plusieurs mois l'évolution des préférences, comme la hausse de la demande de produits végétaux.
- **Décisions stratégiques éclairées** : étayer les projets d'expansion, les prix et les négociations fournisseurs avec des éléments vérifiables plutôt qu'avec l'intuition.
- **Alimentation de l'IA et du machine learning** : les modèles prédictifs et l'IA générative s'appuient sur les données de l'entreprise. Des données bruyantes, isolées ou incomplètes produisent des résultats peu fiables.

## Bases de données, entrepôts, lacs de données et lakehouses

Choisir le bon dépôt évite de forcer un outil à remplir des rôles incompatibles :

| Type de dépôt | Contenu | Optimisation principale | Utilisateur habituel |
|---|---|---|---|
| **Base opérationnelle** | Transactions structurées en cours | Petites lectures et écritures rapides avec cohérence | Applications actives, caisse, ERP, réservations |
| **Entrepôt de données** | Historique structuré, nettoyé et préparé | Requêtes analytiques complexes et tableaux BI, comme BigQuery | Analystes, dirigeants et équipes BI |
| **Lac de données** | Fichiers bruts structurés, semi-structurés ou non structurés | Stockage durable peu coûteux et exploration ouverte, comme Cloud Storage | Ingénieurs et spécialistes des données, équipes ML |
| **Lakehouse** | Architecture unifiée du lac brut et de l'entrepôt préparé | Plan de requête gouverné sur des formats de tables ouverts | Analystes BI et équipes IA |

Les bases transactionnelles soutiennent les opérations quotidiennes (`INSERT` un reçu, `UPDATE` le stock). Les entrepôts analytiques agrègent des millions ou milliards de lignes historiques, par exemple la somme des ventes hebdomadaires par région sur cinq ans. Les lacs stockent à moindre coût des journaux JSON, images de caméras, PDF et données de capteurs bruts, jusqu'à ce que l'équipe décide comment les transformer.

## Classer les données par origine et structure

Les responsables des données classent les jeux selon **deux dimensions indépendantes** pour aligner contrats, confidentialité et stockage.

**Selon l'origine :**

- **Données de première partie** : recueillies directement par l'organisation auprès de ses clients, applications et capteurs, comme les reçus de caisse ou les interactions avec l'application de fidélité. Leur pertinence et leur propriété sont généralement claires.
- **Données de deuxième partie** : données de première partie d'une autre organisation, partagées directement dans le cadre d'un partenariat fiable, comme les calendriers de livraison d'un fournisseur de boulangerie.
- **Données de troisième partie** : agrégées et vendues par des courtiers externes qui n'ont pas généré l'interaction initiale, comme des profils démographiques ou des données météo.

**Selon la structure :**

- **Données structurées** : organisées en tables aux colonnes et types définis, comme les journaux financiers, références de stock et transactions de vente.
- **Données semi-structurées** : emploient des clés, balises ou structures imbriquées flexibles sans colonnes fixes, comme les télémétries JSON mobiles, factures XML et journaux serveur.
- **Données non structurées** : ne suivent aucun schéma prédéfini, comme les photos de produits, avis clients, enregistrements d'appels et contrats PDF. Une grande partie des données d'entreprise est non structurée ; l'IA moderne peut aider à en extraire de la valeur.

## Les six étapes de la chaîne de données et l'activation

Les données ne produisent un retour métier que si elles vont jusqu'à leur **activation** :

1. **Création** : une vente est enregistrée, un camion transmet ses coordonnées GPS ou un client touche l'écran d'une application.
2. **Collecte** : ingestion fiable par lots ou flux en temps réel.
3. **Traitement** : nettoyage, déduplication, validation, enrichissement et transformation vers des schémas utilisables.
4. **Stockage** : conservation dans le dépôt adapté, par exemple lac brut Cloud Storage ou entrepôt préparé BigQuery.
5. **Analyse** : requêtes SQL, tableaux BI, modèles de prévision ou agents IA repèrent des tendances.
6. **Activation** : conversion en action opérationnelle, comme déclencher une commande de réapprovisionnement de pain ou envoyer une offre de fidélité ciblée.

Des données stockées en sécurité et représentées dans des tableaux de bord inutilisés ajoutent des coûts sans valeur. **L'activation** ferme la boucle.

:::predict Une équipe de vente crée un lac de données cloud avec cinq ans de reçus de caisse et envoie chaque semaine des graphiques PDF aux responsables. Les ruptures de stock ne diminuent pas. Quelle étape manque ?
**L'activation des données.** La collecte, le stockage et même la visualisation ne produisent aucun résultat opérationnel tant qu'un flux automatisé ou un processus humain n'agit pas sur les observations, par exemple en modifiant les quantités de réapprovisionnement dans le logiciel de stock.
:::

## Gouvernance, Knowledge Catalog et ouverture

La **gouvernance des données** regroupe les règles, rôles, contrôles qualité et garde-fous d'accès qui rendent les données exactes, conformes et fiables. Elle précise **qui possède chaque jeu**, **qui peut le lire ou l'exporter**, **quels contrôles qualité sont automatiques**, **combien de temps les dossiers sont gardés** et **comment les obligations de confidentialité sont respectées**. Dans Google Cloud, **Knowledge Catalog (anciennement Dataplex Universal Catalog)** centralise la découverte des métadonnées, la traçabilité, le suivi de qualité et les règles de gouvernance entre lacs et entrepôts.

L'**ouverture et l'interopérabilité** comptent également. Les **silos de données** apparaissent lorsque des services enferment leurs informations dans des outils déconnectés qui ne partagent pas leurs schémas. L'**enfermement propriétaire** rend les données difficiles ou coûteuses à exporter depuis des formats binaires fermés. Des formats ouverts, comme Parquet, Apache Iceberg et SQL standard, laissent circuler les données entre moteurs d'analyse, modèles IA et environnements multicloud.

## Résoudre le conflit sur le « total des ventes »

```text
Étape        Mise en œuvre dans la chaîne d'épiceries             Plateforme ou outil
-----------  ----------------------------------------------------  ----------------------
Création     Scan en caisse, clic d'application, GPS de camion     Systèmes de magasin, capteurs
Collecte     Ingestion d'événements en temps réel par magasin      Pipeline de flux
Traitement   Dédupliquer, normaliser taxes et devises              Jobs ETL gérés
Stockage     JSON brut vers lac, données préparées vers entrepôt   Cloud Storage, BigQuery
Analyse      Tableau de direction et prévision de la demande       Looker, BigQuery ML
Activation   Commande de pain et offre ciblée automatiques         API de stock et d'application
Gouvernance  Propriétaire du total, SLA qualité, RBAC               Knowledge Catalog
```

Avant de publier les chiffres dans les tableaux de bord, les équipes de gouvernance imposent des contrôles automatiques : aucun identifiant de magasin manquant, aucun reçu dupliqué et un retard d'ingestion maximal de 15 minutes. Les mêmes contrôles protègent les modèles d'IA contre des signaux de demande déformés.

## Développer la culture des données et réduire les silos

Une plateforme technique ne corrige pas à elle seule les rapports fragmentés. Les silos reflètent souvent les frontières de l'organigramme : le marketing protège ses exports de campagne, la finance recalcule les recettes hors ligne et les magasins conservent leurs feuilles privées. Désigner des **propriétaires de données** pour les domaines principaux (clients, commandes, stocks), publier les mesures de référence dans **Knowledge Catalog** et fournir aux analystes un libre-service gouverné réduit les rapprochements en double et renforce la confiance avant les projets d'IA. Reliez les politiques du catalogue à la traçabilité automatique afin que la finance et le juridique puissent remonter chaque indicateur à sa table de caisse d'origine. Des calendriers de conservation et l'expiration des accès protègent la confidentialité, limitent le stockage et évitent que des copies périmées guident des décisions coûteuses.

:::warning Ne confondez pas lac de données, entrepôt et gouvernance
Un **lac de données** accepte à faible coût des formats bruts et variés pour l'exploration et le ML. Un **entrepôt** contient des tables nettoyées et structurées optimisées pour les analyses SQL. La **gouvernance** va au-delà de la sécurité des accès : elle comprend les propriétaires métier, les définitions partagées du « total des ventes », la traçabilité, la qualité et la durée de conservation.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-2.1
Associez un scénario métier à une **base, un entrepôt ou un lac**, classez les données comme **première, deuxième ou troisième partie** et **structurées, semi-structurées ou non structurées**, ordonnez les **six étapes de la chaîne** en particulier l'**activation**, et expliquez comment la **gouvernance** (Knowledge Catalog) et les **formats ouverts** réduisent les silos et l'enfermement propriétaire.
:::
