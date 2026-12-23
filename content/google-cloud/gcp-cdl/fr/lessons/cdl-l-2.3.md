---
id: cdl-l-2.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.3]
lang: fr
title: "Analytique intelligente et streaming : Looker, BigQuery, Pub/Sub, Dataflow et Managed Service for Apache Spark"
summary: "Comment Looker apporte des données gouvernées à chaque équipe, pourquoi l'analytique en streaming temps réel compte, et quels produits Google Cloud construisent des pipelines de données modernes."
origin: ai-draft
sources:
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker", "LookML"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "What is Pub/Sub? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Pub/Sub", "asynchronous"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apache Beam", "streaming"]
  - url: https://cloud.google.com/dataproc/docs/concepts/overview
    title: "Managed Service for Apache Spark on clusters overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["managed service for apache spark"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retard de tarification et trois semaines d'attente BI
Une plateforme de covoiturage reçoit des plaintes le vendredi soir : les conducteurs poursuivent des zones de forte demande qui ont disparu depuis des heures, car les tableaux de bord ne sont recalculés qu'une fois par nuit à partir de l'export de la veille. En parallèle, les responsables régionaux demandent des tableurs ponctuels à l'équipe centrale de données, qui a trois semaines de retard. La direction des opérations regroupe les problèmes : « Fournissez des indicateurs de demande en direct en quelques minutes et laissez les responsables métier répondre à leurs questions sans compromettre la cohérence des mesures. »
:::

## Looker et l'analyse en libre-service gouvernée

**Looker** est la plateforme moderne d'informatique décisionnelle (BI) et de données de Google Cloud. Sa base distinctive est une **couche sémantique** centralisée, définie en **LookML**. Les ingénieurs de données déclarent une fois les définitions métier de référence, comme les formules de « conducteur actif », « trajet terminé » ou « revenu net ». Looker génère ensuite dynamiquement du SQL sur les données en direct.

Cette approche **démocratise les données** en sécurité. Des responsables non techniques explorent des filtres par ville et programment des alertes sans écrire de SQL ni envoyer un courriel à un analyste. Toutes les équipes voient pourtant les mêmes chiffres, car chaque graphique utilise le même modèle LookML gouverné. Associé directement à **BigQuery**, Looker interroge les tables récentes de l'entrepôt sans disperser des exports CSV périmés sur les ordinateurs. Trois capacités métier en découlent :

- **Tableaux en temps réel** : visibilité des indicateurs opérationnels et de direction à mesure que les événements arrivent.
- **Exploration en libre-service gouvernée** : les unités métier font leurs analyses tout en partageant une seule source de vérité.
- **Intégration aux flux de travail** : alertes automatiques par seuil vers Slack, courriel ou webhook, briefings PDF planifiés et analyses intégrées à des portails client.

## Traitement par lots et pipelines en flux continu

Le **traitement par lots** accumule des transactions et les transforme périodiquement, par exemple chaque heure ou nuit. Il convient aux clôtures comptables mensuelles, résumés de paie et grands réentraînements ML planifiés. L'**analyse en flux continu** traite les événements sans interruption, dès qu'ils arrivent. Elle est importante quand la valeur d'une observation diminue rapidement :

- Tarification dynamique et équilibre offre-demande en covoiturage ou commerce électronique.
- Blocage d'une fraude de carte avant le règlement.
- Maintenance prédictive à partir de capteurs industriels et données de flotte.
- Personnalisation dans l'application pendant qu'un client consulte son panier.

La question d'architecture est simple : **combien de temps la réponse à cette question garde-t-elle sa valeur ?** Si quelques minutes comptent, traitez en flux. Si le lendemain suffit, le traitement par lots coûte souvent moins cher à exploiter.

| Produit de pipeline | Rôle principal | Quand le choisir |
|---|---|---|
| **Pub/Sub** | Ingestion et messagerie asynchrones et évolutives | Découpler de nombreux producteurs des consommateurs |
| **Dataflow** | Traitement par lots et flux Apache Beam entièrement géré et à mise à l'échelle automatique | Transformations unifiées sans gestion de cluster |
| **Managed Service for Apache Spark** | Écosystème Apache Spark et Hadoop géré | Migrer du code Spark ou préserver ces compétences |
| **BigQuery** | Entrepôt de données d'entreprise sans serveur | Stocker et interroger en SQL de grands jeux récents |
| **Looker** | Couche sémantique BI gouvernée, tableaux et alertes | Rapports en libre-service aux définitions partagées |

```oca-walkthrough
{
  "id": "cdl-2-3-streaming-pipeline-flow",
  "mode": "flow",
  "title": "Pipeline d'analyse temps réel du covoiturage",
  "caption": "Suivez les trajets en direct depuis les applications mobiles vers l'ingestion asynchrone, la transformation en flux, l'entrepôt sans serveur et la BI gouvernée.",
  "trademark": "Pipeline illustratif d'analyse intelligente Google Cloud. Google Cloud, Pub/Sub, Dataflow, BigQuery et Looker sont des marques de Google LLC. OpenCert Academy n'est pas affiliée à Google.",
  "nodes": [
    { "id": "pubsub", "label": "Pub/Sub (ingestion)" },
    { "id": "dataflow", "label": "Dataflow (transformation)" },
    { "id": "bq", "label": "BigQuery (analyse)" },
    { "id": "looker", "label": "Looker (activation BI)" }
  ],
  "steps": [
    {
      "label": "1. Capture asynchrone des événements",
      "note": "Les applications des conducteurs et passagers publient les événements trip_requested et GPS dans un sujet Pub/Sub. Elles n'attendent pas les analyses suivantes.",
      "activeNodes": ["pubsub"],
      "badge": "Découplage"
    },
    {
      "label": "2. Traitement par fenêtres du flux",
      "note": "Dataflow (Apache Beam) filtre les événements mal formés, associe les coordonnées aux quartiers et agrège automatiquement des fenêtres offre-demande d'une minute.",
      "activeNodes": ["pubsub", "dataflow"],
      "activeEdge": "pubsub->dataflow",
      "badge": "Mise à l'échelle automatique"
    },
    {
      "label": "3. Chargement continu dans l'entrepôt",
      "note": "Les agrégats propres par quartier et par minute arrivent directement dans les tables BigQuery, prêts à être interrogés en SQL avec l'historique des trajets.",
      "activeNodes": ["dataflow", "bq"],
      "activeEdge": "dataflow->bq",
      "badge": "Données récentes"
    },
    {
      "label": "4. BI et alertes en libre-service",
      "note": "Looker interroge BigQuery à l'aide des mesures LookML. Les tableaux des opérations urbaines s'actualisent et déclenchent une alerte si le ratio de demande dépasse 2,0.",
      "activeNodes": ["bq", "looker"],
      "activeEdge": "bq->looker",
      "badge": "LookML"
    }
  ]
}
```

## Préserver Spark tout en ajoutant les flux

Tous les travaux analytiques ne demandent pas une réécriture sur Apache Beam. Si l'entreprise hérite d'un travail Apache Spark hebdomadaire qui calcule la note des conducteurs, le déplacer vers **Managed Service for Apache Spark** conserve les compétences de l'équipe et les bibliothèques open source. Google Cloud prend en charge le provisionnement, la mise à l'échelle et la maintenance des clusters.

## Qui exploite chaque couche d'une équipe analytique moderne

Des responsabilités claires gardent la plateforme de flux utile après son lancement. Les **ingénieurs de données** maintiennent les sujets Pub/Sub, les travaux Dataflow et Spark. Les **ingénieurs analytiques** créent les définitions LookML et les versionnent dans Git. Les **analystes métier et responsables urbains** explorent les tableaux gouvernés et déclenchent des alertes. Les **dirigeants** examinent les mêmes indicateurs validés lors des réunions de planification hebdomadaires.

## Pourquoi Apache Beam et SQL ouverts préservent l'agilité

**Dataflow**, fondé sur l'open source **Apache Beam**, apporte de la portabilité. Les équipes apprennent un seul modèle de programmation pour le **traitement par lots et en flux**. Elles évitent des pipelines parallèles qui calculent différemment les arrondis ou les fuseaux horaires. Le **fenêtrage** regroupe les événements en fenêtres d'une minute, cinq minutes ou une heure, même si un téléphone perd temporairement le réseau et envoie des événements retardés plusieurs minutes plus tard.

De même, interroger **BigQuery** depuis **Looker** évite les exports de bureau périmés copiés sur des lecteurs partagés ou dans les courriels. Quand le marketing, la finance et les opérations consultent la même couche sémantique **LookML**, la discussion passe de « quel tableur est juste ? » à « comment mieux couvrir les conducteurs le vendredi soir ? »

## Surveiller le coût et la fraîcheur des analyses

Les pipelines temps réel fonctionnent en continu ; la maîtrise des coûts est donc essentielle. Configurez les alertes **Cloud Monitoring** sur l'ancienneté des messages Pub/Sub, les limites de mise à l'échelle des workers Dataflow et l'usage des slots ou octets BigQuery. Une vague de nouvelles tentatives en amont ne fera ainsi pas grimper silencieusement la facture. Ajustez la fraîcheur au besoin métier : une latence inférieure à la seconde se justifie pour bloquer la fraude, tandis que des micro-lots horaires peuvent fournir presque la même information pour des indicateurs de direction à moindre coût.

Documentez enfin les **contrats de données** entre producteurs et consommateurs analytiques : convenez des noms de champs JSON, types et valeurs nulles avant de publier une version de l'application. Les mises à jour mobiles ne casseront pas silencieusement les analyseurs Dataflow ou tableaux Looker pendant une période de pointe.

## Relier les observations de flux aux opérations

La valeur métier arrive quand les tableaux ne dépendent plus d'un rafraîchissement manuel. Avec **Looker** relié aux tables **BigQuery** actualisées, les responsables intègrent des alertes dans les canaux d'incident, déclenchent des ajustements de prix par webhook et envoient le lundi des tableaux de bord adaptés au mobile aux directeurs régionaux. Les sujets de rejet Pub/Sub et les règles de nouvelle tentative Dataflow empêchent les messages mal formés de faire tomber le pipeline. Ils sont dirigés vers une file d'inspection pendant que les trajets valides continuent.

## Équilibrer gouvernance et latence quand l'équipe grandit

Quand davantage d'équipes utilisent les tableaux **Looker** et jeux de flux, attribuez des **SLA de pipeline** : fraîcheur attendue, par exemple une minute pour les hausses de demande et 24 heures pour les synthèses comptables mensuelles, délai de notification des changements de schéma et contacts d'escalade. Documenter les responsabilités et tester la reprise chaque trimestre garde l'analyse fiable pendant les fêtes et les changements imprévus des applications mobiles. Suivez chaque mois latence, erreurs et coût des requêtes pour maintenir vitesse et économie.

:::predict Une responsable produit propose de stocker uniquement dans BigQuery les positions brutes des conducteurs, sans Pub/Sub ni Dataflow. Pourquoi Pub/Sub et Dataflow sont-ils plus adaptés ?
**Pub/Sub découple les producteurs des pointes d'analyse** pour que les applications mobiles ne perdent pas de demandes lors d'un concert. **Dataflow** valide, enrichit et agrège les événements pendant leur transit avant d'écrire des résumés propres par minute dans **BigQuery**.
:::

:::warning Ne créez pas de copies de tableurs et ne confondez pas Pub/Sub avec le traitement
**Pub/Sub** transporte et met en attente les messages de façon fiable. Il ne fait pas les jointures, fenêtres ou nettoyages de schéma, qui relèvent de **Dataflow**. Exporter aussi des tables BigQuery vers de nombreux fichiers de bureau recrée des indicateurs contradictoires.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-2.3
Expliquez comment **Looker** et **LookML** ouvrent l'accès aux données gouvernées sans divergence des mesures. Comparez **lots et flux** et associez **Pub/Sub** à la messagerie et ingestion, **Dataflow** au traitement Apache Beam, **Managed Service for Apache Spark** aux charges Spark et Hadoop, **BigQuery** à l'entrepôt, et **Looker** à la BI.
:::
