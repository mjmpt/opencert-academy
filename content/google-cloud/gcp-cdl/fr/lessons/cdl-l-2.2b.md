---
id: cdl-l-2.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: fr
title: "Classes de stockage Cloud Storage, Autoclass et migration de bases de données vers Google Cloud"
summary: "Comment Standard, Nearline, Coldline et Archive arbitrent le prix du stockage contre l'accès, ce que fait Autoclass, et les moyens de migrer ou de moderniser une base de données existante."
origin: ai-draft
sources:
  - url: https://cloud.google.com/storage/docs/storage-classes
    title: "Storage classes (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Nearline", "Coldline", "Archive", "30-day", "90-day", "365-day"]
  - url: https://cloud.google.com/storage/docs/autoclass
    title: "Autoclass (Cloud Storage documentation)"
    checked: 2026-11-24
    expect: ["Autoclass"]
  - url: https://cloud.google.com/database-migration/docs/overview
    title: "Database Migration Service overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Database Migration Service", "minimal downtime"]
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/storage/docs/availability-durability
    title: "Data availability and durability (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["asynchronous", "replication"]
  - url: https://cloud.google.com/database-migration/docs/mysql/promote-migration
    title: "Promote a MySQL migration (Database Migration Service documentation)"
    checked: 2026-12-23
    expect: ["Stop all writes", "replication delay"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES
    title: "gcloud storage objects describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["describe a Cloud Storage object", "--raw"]
  - url: https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES
    title: "gcloud storage buckets describe (Google Cloud CLI)"
    checked: 2026-12-23
    expect: ["Describe a Cloud Storage bucket", "--raw"]
  - url: https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status
    title: "View a bucket's Autoclass status (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["terminalStorageClass", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket
    title: "Get the lifecycle configuration for a bucket (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["lifecycle_config", "gcloud storage buckets describe"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/objects#resource
    title: "Cloud Storage JSON API Objects resource"
    checked: 2026-12-23
    expect: ["storageClass", "timeCreated"]
  - url: https://cloud.google.com/storage/docs/json_api/v1/buckets#resource
    title: "Cloud Storage JSON API Buckets resource"
    checked: 2026-12-23
    expect: ["autoclass.terminalStorageClass", "lifecycle"]
  - url: https://cloud.google.com/storage/docs/object-holds
    title: "Object holds (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["individual objects", "temporary holds"]
  - url: https://cloud.google.com/storage/docs/lifecycle
    title: "Object Lifecycle Management (Cloud Storage documentation)"
    checked: 2026-12-23
    expect: ["SetStorageClass", "object hold"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue des coûts de stockage et garantie MySQL expirante
Un cabinet régional a pour politique interne de conserver chaque dossier client pendant au moins sept ans après sa clôture. Les dossiers actifs sont ouverts chaque jour par les avocats, les dossiers clos sont consultés parfois pour un appel, et les dossiers de plus de trois ans sont presque jamais ouverts, mais ne peuvent pas être supprimés. En parallèle, la facturation fonctionne sur un serveur MySQL ancien dont la garantie expire le trimestre prochain. Le responsable IT reçoit deux tickets liés : réduire sans risque les coûts de stockage à long terme et migrer la base de facturation avec peu d'interruption.
:::

## Classes Cloud Storage : adapter le prix à la fréquence d'accès

Chaque objet dans **Cloud Storage** a une **classe de stockage**. Les quatre classes offrent une durabilité élevée et un accès rapide en millisecondes. Lire un objet Archive prend des millisecondes, pas des heures. Ce qui change, c'est le **tarif mensuel de stockage**, les **frais de récupération** et la **durée minimale de stockage**. Si vous supprimez ou déplacez un objet avant la fin de cette durée, vous payez les jours restants.

| Classe | Durée minimale | Fréquence d'accès visée | Exemple du cabinet |
|---|---|---|---|
| **Standard** | Aucune | Fréquente, données « chaudes » | Dossiers actifs et ressources du site |
| **Nearline** | **30 jours** | Environ une fois par mois ou moins | Sauvegardes mensuelles récentes |
| **Coldline** | **90 jours** | Environ une fois par trimestre ou moins | Dossiers clos âgés de 1 à 3 ans |
| **Archive** | **365 jours** | Moins d'une fois par an | Archives légales de 3 à 7 ans |

Les classes froides coûtent **moins cher par gigaoctet stocké**, mais **plus cher par lecture ou récupération**. Mettre des rapports consultés souvent dans Archive peut augmenter la facture mensuelle une fois les frais de récupération appliqués.

### Object Lifecycle Management et Autoclass

Cloud Storage fournit deux mécanismes pour déplacer les objets entre classes :

- **Object Lifecycle Management** exécute des règles explicites définies par un administrateur, par exemple « passer à Coldline après 365 jours, à Archive après 1 095 jours, sans définir de suppression automatique ». Ce choix convient aux règles de conservation et à la baisse d'accès prévisibles.
- **Autoclass** observe les accès réels et déplace automatiquement les objets inactifs vers des classes plus froides, puis les objets consultés vers Standard selon ses règles de transition. Ce choix convient à un bucket mixte dont l'équipe ne peut pas prévoir quels dossiers seront moins consultés.

Choisissez **Object Lifecycle Management** lorsque la conformité impose un calendrier fixe. Choisissez **Autoclass** quand les habitudes d'accès sont inconnues ou variables.

## Inspecter les métadonnées Cloud Storage avec gcloud

Toutes les commandes du terminal sont en lecture seule. Chacune précise `--project`, afin que la cible ne dépende pas du projet actif dans la configuration gcloud. `--raw` demande les métadonnées au format renvoyé par l'API Cloud Storage. Les noms de champs diffèrent alors du format normalisé du CLI : la réponse brute utilise `storageClass`, `timeCreated` et `terminalStorageClass`, alors que la sortie standard peut afficher `storage_class`. Les résultats ci-dessous sont des simulations abrégées des métadonnées API ; les valeurs réelles dépendent du bucket.

Commencez par `storageClass` et `timeCreated` de l'objet lui-même. L'objet exemple, créé en juin 2024, indique maintenant `COLDLINE`. Cela concorde avec les règles du bucket présentées ensuite : passage à Coldline après 365 jours, puis à Archive après 1 095 jours. Ne déduisez pas la classe actuelle d'un objet à partir de la classe par défaut du bucket. Pour un bucket Autoclass, examinez séparément le champ `autoclass`. `storageClass: STANDARD` est le défaut de bucket requis avec Autoclass ; il ne prouve pas que chaque objet est Standard. La simple lecture des métadonnées ne déclenche pas non plus une transition Autoclass.

```oca-lab
{
  "id": "cdl-l-2-2b-gcloud-storage-evidence",
  "type": "terminal",
  "title": "Inspecter les métadonnées des objets et buckets Cloud Storage",
  "prompt": "Lisez les métadonnées d’un objet, les paramètres Autoclass et les règles de cycle de vie des buckets simulés. Ne modifiez aucune ressource.",
  "promptText": "gcloud-review$",
  "hostTitle": "Google Cloud CLI",
  "envBadge": "Projet simulé : oca-law-review-2026",
  "welcome": "Simulation de Google Cloud CLI. Toutes les commandes sont en lecture seule. Les noms et résultats sont adaptés et ne représentent pas des ressources actives.",
  "helpText": "Utilisez Hint pour la commande exacte de l’étape actuelle. Les commandes inspectent uniquement des métadonnées simulées.",
  "trademark": "Google Cloud et Cloud Storage sont des marques de Google LLC. OpenCert Academy est indépendant.",
  "commands": {
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw": "# MÉTADONNÉES API BRUTES SIMULÉES ET ABRÉGÉES\nbucket: firm-case-files\nname: closed/2024/appeal-0042/brief.pdf\nsize: '1048576'\ntimeCreated: '2024-06-15T09:30:00+00:00'\nstorageClass: COLDLINE",
    "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw": "# MÉTADONNÉES API BRUTES SIMULÉES ET ABRÉGÉES\nname: firm-scans-misc\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nautoclass:\n  enabled: true\n  terminalStorageClass: ARCHIVE\n  toggleTime: '2026-12-01T10:00:00+00:00'",
    "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw": "# MÉTADONNÉES API BRUTES SIMULÉES ET ABRÉGÉES\nname: firm-case-files\nlocation: EUROPE-WEST2\nstorageClass: STANDARD\nlifecycle:\n  rule:\n  - action:\n      type: SetStorageClass\n      storageClass: COLDLINE\n    condition:\n      age: 365\n  - action:\n      type: SetStorageClass\n      storageClass: ARCHIVE\n    condition:\n      age: 1095",
    "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/missing.pdf --project=oca-law-review-2026 --raw": "# CHEMIN NÉGATIF SIMULÉ\nERREUR : objet introuvable (HTTP 404 simulé ; le diagnostic CLI exact varie selon la version du SDK).",
    "gcloud storage objects describe --help": "# EXTRAIT D’AIDE SIMULÉ, fondé sur la référence officielle de commande\ngcloud storage objects describe URL [--raw] [GCLOUD_WIDE_FLAG ...]\nDécrit un objet Cloud Storage.\n--raw: Affiche les métadonnées au format renvoyé par l’API sans les normaliser."
  },
  "tasks": [
    {
      "id": "inspect-object-class",
      "prompt": "Étape 1 : inspectez le dossier d’appel clos de 2024. Notez storageClass et timeCreated indiqués. Ne déduisez pas sa classe du défaut du bucket.",
      "hint": "gcloud storage objects describe gs://firm-case-files/closed/2024/appeal-0042/brief.pdf --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+objects\\s+describe\\s+gs://firm-case-files/closed/2024/appeal-0042/brief\\.pdf\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "L’objet indique lui-même storageClass COLDLINE et une date timeCreated de juin 2024. Ses métadonnées actuelles prouvent sa classe présente.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files",
          "why": "Les métadonnées du bucket montrent le défaut et les règles de cycle de vie, pas la classe actuelle de cet objet. Inspectez l’URI avec objects describe."
        },
        {
          "match": "missing\\.pdf",
          "why": "Ce chemin adapté est volontairement absent et renvoie le 404 simulé. Vérifiez le bucket et le nom de l’objet, puis réessayez l’URI brief.pdf indiqué."
        }
      ]
    },
    {
      "id": "inspect-autoclass",
      "prompt": "Étape 2 : inspectez firm-scans-misc. Confirmez si Autoclass est activé et relevez terminalStorageClass. Expliquez ce que storageClass STANDARD du bucket indique ou n’indique pas.",
      "hint": "gcloud storage buckets describe gs://firm-scans-misc --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-scans-misc\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "Autoclass est activé et ARCHIVE est la classe terminale. STANDARD est le défaut du bucket ; cela ne révèle pas la classe actuelle de chaque objet.",
      "diagnostics": [
        {
          "match": "^gcloud\\s+storage\\s+objects\\s+describe",
          "why": "Les métadonnées d’objet répondent pour un seul objet. Cette étape porte sur la configuration Autoclass du bucket."
        }
      ]
    },
    {
      "id": "inspect-lifecycle",
      "prompt": "Étape 3 : inspectez firm-case-files. Comparez les règles SetStorageClass d’âge 365 et 1095 à la classe COLDLINE actuelle de l’objet. Indiquez la transition ultérieure configurée et rappelez-vous que les actions de cycle de vie sont asynchrones.",
      "hint": "gcloud storage buckets describe gs://firm-case-files --project=oca-law-review-2026 --raw",
      "accept": [
        "^gcloud\\s+storage\\s+buckets\\s+describe\\s+gs://firm-case-files\\s+--project=oca-law-review-2026\\s+--raw$"
      ],
      "success": "Les règles configurées passent les objets admissibles à COLDLINE à 365 jours puis à ARCHIVE à 1095 jours. Ce changement ne configure que des transitions de classe. L’objet simulé de 2024 est COLDLINE ; les métadonnées du bucket ne garantissent pas une transition immédiate au seuil exact."
    }
  ]
}
```

Les commandes répondent à trois questions : quelle classe cet objet indique-t-il maintenant, comment Autoclass gère-t-il un autre bucket et quelles actions de cycle de vie sont configurées pour l'archive juridique ? Google documente la commande [`gcloud storage objects describe`](https://cloud.google.com/sdk/gcloud/reference/storage/objects/describe#EXAMPLES), notamment `--raw`, et [`gcloud storage buckets describe`](https://cloud.google.com/sdk/gcloud/reference/storage/buckets/describe#EXAMPLES). Les guides Cloud Storage décrivent la commande d'état [Autoclass](https://cloud.google.com/storage/docs/using-autoclass#view_a_buckets_autoclass_status) et la récupération d'une [configuration de cycle de vie](https://cloud.google.com/storage/docs/managing-lifecycles#get_the_lifecycle_configuration_for_a_bucket). Le guide de cycle de vie nomme `lifecycle_config` dans le champ CLI normalisé ; la représentation API brute utilise `lifecycle`. Les exemples `--help` et objet manquant permettent de distinguer syntaxe documentée et chemin erroné. Tous les noms et résultats restent simulés.

## Trois voies pour migrer ou moderniser une base de données

Migrer une base de matériel vieillissant vers Google Cloud implique souvent de choisir entre rapidité de déplacement et économies d'exploitation à long terme :

| Voie | Effort de mise en œuvre | Responsable de l'exploitation | Situation adaptée |
|---|---|---|---|
| **Lift and shift vers une VM** Compute Engine | Faible | Client : système, correctifs, sauvegardes | Sortie rapide du centre ou ancienne version non prise en charge |
| **Service géré, même moteur** Cloud SQL ou AlloyDB | Faible à moyen | Google Cloud : correctifs, haute disponibilité, sauvegardes | MySQL, PostgreSQL ou SQL Server standard |
| **Modernisation vers un nouveau moteur** AlloyDB ou Spanner | Élevé | Google Cloud | Supprimer des licences propriétaires coûteuses ou gagner une portée mondiale |

**Database Migration Service (DMS)** accélère les migrations vers un service géré avec une **interruption minimale**. Il copie d'abord une image complète puis réplique en continu les changements, pour que la base du cabinet continue de servir les transactions jusqu'à une courte fenêtre de bascule.

- **Migration homogène** : source et cible utilisent la même famille de moteurs, comme MySQL vers Cloud SQL for MySQL ou PostgreSQL vers Cloud SQL ou AlloyDB for PostgreSQL. Le risque et les changements applicatifs sont limités.
- **Migration hétérogène** : la source et la cible utilisent des moteurs différents, par exemple Oracle historique vers PostgreSQL sur AlloyDB ou Cloud SQL. Des fonctions de conversion automatisée des schémas et du code peuvent aider, y compris l'assistance de conversion par Gemini.

## Choisir l'emplacement du bucket avec sa classe

L'optimisation associe **classe de stockage** et **emplacement du bucket**. Les buckets **régionaux** conservent les données de façon redondante dans une région, à faible coût et avec une latence intéressante pour un calcul local comme BigQuery ou GKE. Les buckets **à double région** répliquent de façon asynchrone entre deux régions spécifiques. Vérifiez le délai de réplication et les régions par rapport aux objectifs de reprise et de résidence. Les buckets **multirégionaux** répartissent les copies sur une grande zone, par exemple l'UE ou les États-Unis, pour servir les lecteurs répartis. Choisissez le plus petit emplacement qui respecte disponibilité, latence et obligations de résidence.

:::predict Un développeur place des journaux quotidiens, consultés chaque matin par les tableaux d'analyse, dans Archive pour « économiser sur le stockage ». Quel effet cela peut-il avoir sur la facture ?
La facture totale **risque d'augmenter**. Archive entraîne des frais de récupération élevés et une durée minimale de **365 jours**. Les lectures quotidiennes et les rotations avant échéance peuvent effacer l'économie du tarif de stockage. Gardez les journaux chauds dans **Standard** tant qu'ils sont consultés souvent.
:::

## Exécuter le changement CR-2208 au cabinet

```text
CR-2208 : optimisation des dossiers et migration de la base de facturation

Partie A : Cloud Storage
  Bucket : firm-case-files (régional : europe-west2)
    Classe initiale : Standard
    Règle de cycle de vie 1 : âge 365 jours   -> Coldline
    Règle de cycle de vie 2 : âge 1 095 jours -> Archive
    Suppression : hors de ce changement, après vérification de la clôture du dossier et des suspensions
  Bucket : firm-scans-misc -> Autoclass activé (accès imprévisible)

Partie B : migration de base de facturation
  Source : MySQL 8.0 autogéré sur serveur de bureau en fin de garantie
  Cible : Cloud SQL for MySQL (haute disponibilité régionale activée)
  Outil : Database Migration Service (réplication continue homogène)
  Bascule : copie complète -> réplication CDC continue -> vérifier les rapports ->
            courte suspension des écritures vendredi à 18 h -> promouvoir le réplica -> modifier le DNS applicatif
  Interruption prévue : la mesurer lors d'une répétition de bascule
```

La migration **homogène** et l'automatisation des transitions de classe réduisent la maintenance matérielle, retirent à l'équipe le travail de correctifs MySQL et limitent les frais de stockage, sans changer les outils quotidiens des avocats.

## Préparer la bascule et vérifier une interruption minimale

Un projet **Database Migration Service** traite la bascule comme un changement répété, pas comme un saut risqué :

1. **Réseau et IAM** : vérifier la connectivité privée par Cloud VPN, Interconnect ou appairage VPC, et créer des comptes de réplication à privilèges minimaux sur la source.
2. **Chargement initial et retard CDC** : laisser la réplication continue copier l'historique et confirmer que le retard tombe près de zéro seconde sous le trafic de pointe.
3. **Tests applicatifs** : diriger des versions de préproduction vers un clone promu pour vérifier plans de requête, latence, encodage et exports de rapports nocturnes.
4. **Courte suspension et promotion** : arrêter les écritures sur la source MySQL et attendre un retard de réplication nul. Promouvoir la cible Cloud SQL, puis diriger l'application vers la nouvelle base principale.
5. **Retour arrière prêt** : garder la source en lecture seule après le lancement. Après l'acceptation d'écritures sur la nouvelle base, revenir à l'ancienne exige un plan de rapprochement ou de réplication inverse. Répétez ce processus avant la fenêtre pour garder la facturation cohérente.

## Garde-fous de gouvernance pour la conservation et les litiges

Ne définissez pas de suppression dans ce changement. Le cabinet calcule la conservation à partir de la clôture du dossier, alors que la condition `age` du cycle de vie part de la création de l'objet. Vérifiez la date de clôture enregistrée avant de proposer une règle de suppression. Une [suspension temporaire d'objet](https://cloud.google.com/storage/docs/object-holds) s'applique à un objet précis et bloque sa suppression ou son remplacement tant qu'elle est active. Examinez séparément les politiques de conservation applicables. Contrôlez un échantillon de métadonnées pour vérifier les changements de classe réussis et utilisez Cloud Billing pour repérer les frais inattendus.

:::warning Archive reste rapide à lire, ce n'est pas une bande hors ligne
Contrairement aux bandes hors ligne qui prennent des heures à restaurer, **Cloud Storage Archive** sert les objets avec une **latence de quelques millisecondes**. Le compromis porte sur le prix : frais de lecture plus élevés et **durée minimale de 365 jours**, qui pénalisent les lectures fréquentes et les suppressions précoces.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-2.2b
Retenez les durées minimales exactes : **Standard**, aucune ; **Nearline**, 30 jours ; **Coldline**, 90 jours ; **Archive**, 365 jours. Distinguez **Object Lifecycle Management**, fondé sur des règles, d'**Autoclass**, fondé sur les accès observés. Comparez une migration **lift and shift vers VM**, une migration **vers un service géré avec le même moteur** et la **modernisation**, avec **Database Migration Service** pour les chemins homogènes ou hétérogènes.
:::
