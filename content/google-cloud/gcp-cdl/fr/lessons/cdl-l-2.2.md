---
id: cdl-l-2.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: fr
title: "Choisir un produit de données Google Cloud : Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery et Cloud Storage"
summary: "Données relationnelles et non relationnelles, SQL et NoSQL, stockage d'objets, et le produit de données Google Cloud qui convient à chaque cas d'usage métier."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/alloydb/docs/overview
    title: "AlloyDB overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["PostgreSQL"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Spanner", "horizontal"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Bigtable", "low latency"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["document"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console
    title: "Load and query data (BigQuery documentation)"
    checked: 2026-12-23
    expect: ["Preview table data", "Query table data", "assigned_sex_at_birth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue d'architecture : cinq charges, aucune base universelle
Une entreprise mondiale de voyages refond sa plateforme numérique et présente cinq charges au comité d'architecture : un moteur de réservation mondial exigeant une cohérence forte sans interruption, une application mobile d'itinéraire avec synchronisation hors ligne dans les avions, des flux rapides de capteurs de vol provenant de compagnies partenaires, un système financier exigeant déjà construit sur PostgreSQL, et un entrepôt couvrant dix ans de réservations. La présidente donne une consigne claire : « Arrêtez de faire entrer chaque charge dans une seule base. Associez chaque besoin métier au bon produit de données géré de Google Cloud. »
:::

## Modèles de données : relationnel, NoSQL et stockage objet

Pour choisir le bon service géré, maîtrisez quatre notions de base :

- **Base de données relationnelle** : stocke des enregistrements structurés dans des tables de lignes et de colonnes reliées par des clés. Elle impose des schémas stricts et l'intégrité transactionnelle : un paiement et une réservation de siège sont validés ensemble ou annulés ensemble.
- **SQL (Structured Query Language)** : langage standard ouvert pour interroger et gérer les données relationnelles avec différents outils et fournisseurs.
- **Base non relationnelle (NoSQL)** : organise les données comme documents, paires clé-valeur ou colonnes larges plutôt que dans des tables normalisées rigides. Elle privilégie la montée en charge horizontale, la faible latence et des schémas évolutifs.
- **Stockage objet** : conserve des objets binaires non structurés, comme images, PDF, vidéos, sauvegardes et données brutes, dans des **buckets** plats avec des métadonnées. Il ne sert pas à effectuer des requêtes ligne par ligne comme une base.

## Comparer sept produits de données phares de Google Cloud

| Produit | Modèle et catégorie | Atout métier | Exemple de voyage |
|---|---|---|---|
| **Cloud SQL** | Relationnel géré : MySQL, PostgreSQL, SQL Server | Applications d'entreprise standard et migration facile | CRM régional du bureau |
| **AlloyDB for PostgreSQL** | Compatible PostgreSQL, hautes performances | PostgreSQL exigeant et analyses mixtes en temps réel | Grand livre financier avec rapports à jour |
| **Spanner** | Relationnel distribué mondial, **échelle horizontale** | Cohérence forte, SQL, disponibilité mondiale 99,999 % | Réservations de vols mondiales |
| **Bigtable** | NoSQL géré en **colonnes larges** | Échelle massive et recherches par clé en quelques millisecondes | Télémétrie de vol des partenaires |
| **Firestore** | Base NoSQL **document** sans serveur | Synchronisation temps réel et **mode hors ligne mobile** | Itinéraire mobile |
| **BigQuery** | **Entrepôt de données** d'entreprise sans serveur | Analyses SQL à l'échelle pétaoctet, BI et ML intégré | Dix ans de réservations |
| **Cloud Storage** | **Stockage objet** évolutif | Médias, sauvegardes, archives et lacs bruts | Cartes d'embarquement et photos d'hôtel |

Ces services sont **entièrement gérés** ou **sans serveur**. Google Cloud prend en charge le provisionnement des serveurs, les correctifs du système, la réplication et la durabilité. Les équipes clientes peuvent se concentrer sur le modèle de données, les règles de sécurité et la valeur métier.

### Comparer l’aperçu de la table et les résultats dans BigQuery

L’entreprise de voyages prévoit d’analyser plusieurs années de réservations dans son entrepôt. Un petit jeu de données public permet de repérer où examiner les colonnes d’origine et où lire un rapport. Les captures viennent du guide Google sur les prénoms de naissance. Ce guide charge la table d’exemple `babynames.names_2024`.

```oca-walkthrough
{
  "id": "cdl-l-2-2-bigquery-console",
  "mode": "screen",
  "platform": "Google Cloud console: BigQuery",
  "title": "Comparer l’aperçu de la table et les résultats dans BigQuery",
  "trademark": "Google a publié ces deux captures dans son guide BigQuery. Elles sont reproduites ici à des fins pédagogiques conformément aux consignes de Google. Le surlignage est affiché séparément. Google Cloud and BigQuery are trademarks of Google LLC.",
  "steps": [
    {
      "label": "Ouvrir Preview",
      "img": "/static/course/gcp-cdl/bigquery-table-preview.webp",
      "alt": "Ouvrir Preview",
      "hotspots": [
        {
          "x": 32.02846975,
          "y": 0.79681275,
          "w": 16.72597865,
          "h": 14.34262948
        }
      ],
      "note": "Consultez les colonnes name, assigned_sex_at_birth et count dans quelques lignes de la table avant d’écrire la requête."
    },
    {
      "label": "Ouvrir Results",
      "img": "/static/course/gcp-cdl/bigquery-query-results.webp",
      "alt": "Ouvrir Results",
      "hotspots": [
        {
          "x": 38.52242744,
          "y": 19.26229508,
          "w": 23.4828496,
          "h": 14.75409836
        }
      ],
      "note": "Une fois la requête exécutée, lisez les cinq lignes filtrées et triées dans Results."
    }
  ]
}
```

```sql
SELECT name, count
FROM `babynames.names_2024`
WHERE assigned_sex_at_birth = 'M'
ORDER BY count DESC
LIMIT 5;
```

L’onglet Preview montre des lignes de la table, dont certaines seront écartées par le filtre. Dans l’éditeur SQL, l’exemple sélectionne les naissances de sexe masculin assigné, trie les lignes par count et renvoie cinq prénoms. L’onglet Results affiche les lignes renvoyées par cette exécution de la requête.

Crédit des captures ([Google BigQuery documentation](https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console), [Google screenshot guidance](https://about.google/brand-resource-center/guidance/)).

## Traduire les choix techniques en arguments pour la direction

Pour présenter la décision aux dirigeants de l'entreprise de voyage, évitez le jargon des bases et commencez par les capacités métier :

```text
Système                  Produit choisi           Justification métier
-----------------------  -----------------------  ----------------------------------------------
Réservations mondiales   Spanner                  Échelle mondiale sans séparer la base par pays
Itinéraires mobiles      Firestore                Synchronisation hors ligne pendant les vols
Télémétrie aérienne      Bigtable                 Ingestion de capteurs, lectures en millisecondes
Finance PostgreSQL       AlloyDB for PostgreSQL   Garder PostgreSQL avec rapports accélérés
Bureau régional          Cloud SQL (MySQL)        Service géré, sans correctifs système
Entrepôt BI sur 10 ans   BigQuery                 Hub SQL sans serveur pour finance et marketing
Documents et images      Cloud Storage            Stockage objet durable pour tous types de fichiers
```

Séparer les **bases opérationnelles** des **entrepôts analytiques** empêche les analyses longues de ralentir les clients. Les regroupements de dix ans dans **BigQuery** ne perturbent pas les paiements traités dans **Spanner** ou **Cloud SQL**.

## Comparer plus en détail le relationnel et NoSQL

Les dirigeants demandent souvent pourquoi une seule base ne convient pas à toutes les applications. Chaque modèle répond à des contraintes différentes :

- **Cloud SQL** convient aux charges MySQL, PostgreSQL ou SQL Server existantes dans une région. Google Cloud gère les sauvegardes automatiques, la récupération à un instant donné, les correctifs et le basculement haute disponibilité entre zones. Une petite équipe réduit ainsi les tâches DBA courantes.
- **AlloyDB for PostgreSQL** vise les applications PostgreSQL qui dépassent les performances d'une instance standard ou exigent le **traitement transactionnel et analytique hybride (HTAP)** sans mettre en place des pipelines ETL nocturnes complexes. Les équipes gardent la compatibilité PostgreSQL et leurs habitudes de développement.
- **Spanner** résout un problème distribué difficile : fournir simultanément une **échelle horizontale mondiale** et une **cohérence SQL relationnelle stricte**. Les détaillants, banques et plateformes de réservation évitent ainsi le partitionnement manuel fragile par pays.
- **Bigtable** abandonne les jointures SQL riches au profit du débit et d'une **latence stable de quelques millisecondes** sur des pétaoctets de colonnes larges. La télémétrie, les capteurs IoT, les flux de clics et les caractéristiques anti-fraude temps réel lui conviennent.
- **Firestore** supprime l'administration des serveurs pour les applications **web et mobiles**. Les écouteurs temps réel envoient les modifications aux écrans connectés ; la persistance **hors ligne** garde l'application réactive dans un avion, un métro ou une zone mal couverte.

## Placer les données, sauvegardes et cycles de vie

Les bases et le stockage objet forment une architecture cohérente. Les enregistrements opérationnels vont dans **Cloud SQL**, **AlloyDB**, **Spanner**, **Bigtable** ou **Firestore**. Les pièces volumineuses, comme reçus, PDF, photos haute définition et vidéos, vont dans des buckets **Cloud Storage** ; la ligne de base conserve un pointeur ou une URL. Les sauvegardes des bases restent petites et rapides, tandis que **Cloud Storage** gère durabilité, niveaux de cycle de vie et diffusion CDN.

Pour chaque choix, vérifiez la **résidence régionale** et les paramètres de **haute disponibilité** face aux règles et attentes des clients. La réplication gérée protège des pannes matérielles, mais pas des suppressions accidentelles ou erreurs de schéma. Planifiez des sauvegardes et testez-les régulièrement dans des projets de reprise isolés.

## Pourquoi les services gérés réduisent le délai de livraison

Héberger des grappes de bases sur des VM oblige les ingénieurs expérimentés à gérer noyaux, capacité de stockage, bascules et appels nocturnes. Des services Google Cloud **entièrement gérés** et **sans serveur** transfèrent cette maintenance à Google pour que les équipes améliorent l'expérience client, accélèrent les rapports et construisent des données adaptées à l'IA.

Avant une migration, notez quatre faits pour chaque base : **taille totale**, **transactions par seconde en pointe**, **interruption acceptable** et **compatibilité du moteur**. Ces mesures aident à départager Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore et BigQuery sans preuve de concept interminable. Réexaminez les choix chaque année selon le nombre d'utilisateurs, l'expansion géographique et les besoins analytiques.

Vérifiez aussi les voies d'**exportation et d'interopérabilité**. Les moteurs SQL standard, comme Cloud SQL, AlloyDB, Spanner et BigQuery, se connectent aux outils BI, de migration et de reprise, ce qui réduit le coût d'un changement ultérieur. Une documentation cohérente facilite les transferts d'exploitation lorsque les charges grandissent.

:::predict Une développeuse propose de stocker directement des images d'hôtel de 5 Mo dans une colonne PostgreSQL Cloud SQL et d'exécuter des analyses marketing sur dix ans dans cette même instance de production. Quelles sont les deux meilleures options ?
Placez les fichiers dans **Cloud Storage** et gardez seulement leur URL ou leurs métadonnées dans Cloud SQL. Répliquez les ventes historiques vers **BigQuery** pour que les rapports s'exécutent sur un entrepôt sans serveur, sans surcharger les transactions client actives.
:::

:::warning Ne surdimensionnez pas Spanner et n'utilisez pas BigQuery pour OLTP
**Spanner** convient à l'échelle horizontale multirégionale. Le choisir pour un CRM régional modeste ajoute coût et complexité alors que **Cloud SQL** suffit. À l'inverse, n'utilisez pas **BigQuery** comme base transactionnelle pour des paiements en direct.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-2.2
Retenez le besoin associé à chaque produit : **Cloud SQL**, MySQL, PostgreSQL ou SQL Server gérés ; **AlloyDB**, PostgreSQL haute performance et analyses mixtes ; **Spanner**, relationnel mondial horizontal ; **Bigtable**, NoSQL massif à faible latence pour télémétrie ; **Firestore**, documents NoSQL sans serveur et mode mobile hors ligne ; **BigQuery**, entrepôt SQL sans serveur ; **Cloud Storage**, stockage objet non structuré.
:::
