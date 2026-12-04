---
id: cdl-l-2.3
exam: gcp-cdl
lang: fr
title: "Analytique intelligente et streaming : Looker, BigQuery, Pub/Sub, Dataflow et Managed Service for Apache Spark"
summary: "Comment Looker apporte des données gouvernées à chaque équipe, pourquoi l'analytique en streaming temps réel compte, et quels produits Google Cloud construisent des pipelines de données modernes."
---

## Scénario

Une entreprise de VTC constate des erreurs de tarification dynamique le vendredi soir. Les chauffeurs se plaignent que l'application affichait une forte demande dans un quartier alors que les passagers se trouvaient en réalité dans un autre. La cause est simple : les rapports de demande sont construits une fois par nuit à partir des données de la veille. Pendant ce temps, les responsables de chaque ville envoient des courriels à l'équipe data pour obtenir des tableaux sur mesure, et cette équipe a un retard de trois semaines. Le directeur des opérations écrit au directeur des données : « Nous avons besoin de données de demande en direct, et les responsables de ville doivent répondre à leurs propres questions. »

Deux idées résolvent ce problème : l'**analytique en streaming** pour les données en direct, et la **business intelligence (BI)** que chacun peut utiliser en toute sécurité.

## Ce qu'il faut savoir

### Looker et la démocratisation des données

**Looker** est la plateforme de business intelligence de Google Cloud. Son idée centrale est une **couche sémantique**, écrite dans un langage de modélisation appelé **LookML**. Les experts des données définissent une fois les indicateurs métier, comme « passager actif » ou « course terminée », et Looker génère le SQL pour chaque question.

Démocratiser les données signifie que davantage de personnes peuvent explorer et utiliser les données sans écrire de SQL ni attendre l'équipe data. Looker le permet tout en gardant tout le monde sur les mêmes définitions. Un responsable de ville filtre les courses par quartier et par heure ; le chiffre correspond à ce que voit la finance, car les deux utilisent le même modèle.

### BigQuery plus Looker

Looker interroge les données là où elles se trouvent : avec BigQuery, il lit directement l'entrepôt au lieu de copier des extraits. Le guide de l'examen met en avant trois apports :

- **Rapports et tableaux de bord en temps réel** sur des données fraîches dans BigQuery.
- **Exploration en libre-service** pour les utilisateurs métier, sur des indicateurs gouvernés.
- **Intégration des données dans les flux de travail**, comme des envois planifiés, des alertes lorsqu'un indicateur franchit un seuil, ou l'intégration d'informations dans d'autres applications.

### Pourquoi le streaming temps réel compte

Le traitement par lots collecte les données puis les traite plus tard, par exemple chaque nuit. Le **streaming** traite les événements en continu, au fur et à mesure de leur arrivée. De nombreuses décisions perdent de la valeur à chaque minute de retard :

- La tarification et l'équilibrage de la demande dans le VTC ou le commerce de détail.
- La détection de fraude sur les paiements par carte.
- La surveillance des machines et des capteurs pour prévenir les pannes.
- La personnalisation d'une offre pendant que le client est encore dans l'application.

L'analytique temps réel permet à une entreprise de réagir tant que l'événement compte encore.

### Produits qui modernisent les pipelines de données

- **Pub/Sub** est un service de messagerie asynchrone et évolutif. Les producteurs (comme l'application des passagers) publient des messages d'événements dans un topic ; les abonnés les reçoivent. Il découple les systèmes : l'application n'attend pas le traitement en aval, et il absorbe les pics de charge.
- **Dataflow** est un service entièrement géré de traitement de données en flux et par lots, fondé sur le modèle open source **Apache Beam**. Il nettoie, enrichit, agrège et fenêtre les événements, puis écrit les résultats dans des stockages comme BigQuery. Il adapte automatiquement le nombre de workers.
- **Managed Service for Apache Spark** exécute Apache Spark et des outils open source associés (comme Hadoop) sous forme de service géré. Il convient aux équipes qui ont déjà des tâches Spark et veulent les migrer sans les réécrire, ou qui ont besoin de l'écosystème Spark pour le traitement de données et le machine learning. (Ce service s'appelait auparavant Dataproc.)
- **BigQuery** stocke et analyse les résultats, y compris les données diffusées en continu.

| Produit | Rôle dans le pipeline | À choisir quand |
|---|---|---|
| Pub/Sub | Ingérer et livrer des messages d'événements | De nombreux producteurs envoient des événements ; vous avez besoin de découplage |
| Dataflow | Traiter des flux et des lots (Apache Beam) | Vous avez besoin d'une transformation gérée et auto-adaptative |
| Managed Service for Apache Spark | Exécuter des charges Spark et Hadoop | Code Spark existant ou compétences Spark |
| BigQuery | Stocker et analyser | Analyse SQL sur de grands volumes de données fraîches |
| Looker | Modéliser, visualiser, partager | BI en libre-service gouvernée et tableaux de bord |

### Lots et streaming côte à côte

Le streaming ne remplace pas le traitement par lots partout. Les rapports financiers mensuels, les synthèses fiscales annuelles et l'entraînement de grands modèles peuvent se faire par lots, car personne n'a besoin de la réponse en quelques secondes, et les tâches par lots coûtent souvent moins cher. Une bonne conception pose une question par cas d'usage : à quelle vitesse la valeur de cette réponse diminue-t-elle ? Si la réponse est « en quelques minutes », diffusez en streaming. Si elle peut attendre demain, le traitement par lots suffit. Dataflow aide ici, car le même modèle de pipeline Apache Beam fonctionne dans les deux modes, si bien qu'une équipe n'a pas à apprendre deux outils.

### Qui utilise quoi

Les ingénieurs données construisent et exploitent les pipelines avec Pub/Sub, Dataflow et Managed Service for Apache Spark. Les analystes et les modélisateurs de données écrivent le LookML qui définit les indicateurs partagés. Les utilisateurs métier ouvrent les tableaux de bord et les explorations Looker, configurent des alertes et planifient des rapports. Les dirigeants voient les mêmes chiffres lors de leur revue hebdomadaire. Chaque groupe travaille à son propre niveau, et tous lisent les mêmes données gouvernées dans BigQuery. C'est ce que l'examen entend par une analytique intelligente qui crée de la valeur pour l'ensemble de l'entreprise.

## Comment cela fonctionne en pratique

L'équipe data conçoit un pipeline de demande en direct.

```text
Appli passager / appli chauffeur
   | événements trip_requested, driver_location
   v
Topic Pub/Sub : ride-events
   v
Job de streaming Dataflow
   + supprimer les événements mal formés
   + associer le GPS à un quartier
   + compter les demandes et les chauffeurs libres par quartier, fenêtres de 1 minute
   v
Table BigQuery : demand_by_district (mise à jour chaque minute)
   v
Looker
   + modèle LookML : « demandes ouvertes », « chauffeurs disponibles », « ratio de demande »
   + tableau de bord par ville, actualisation automatique
   + alerte : ratio de demande > 2,0 pendant 5 minutes -> notifier les opérations de la ville
```

### Ce qui change pour l'entreprise

La tarification dynamique utilise désormais des données vieilles d'une minute, au lieu de celles de la veille. Les responsables de ville ouvrent leur propre tableau de bord Looker et filtrent par quartier et par heure. L'arriéré de l'équipe data diminue, car chacun répond à ses propres questions avec des définitions partagées.

### Où s'intègre Spark

L'entreprise dispose aussi d'une ancienne tâche Spark qui calcule chaque semaine les notes des chauffeurs. La réécrire n'est pas une priorité : elle passe donc telle quelle sur Managed Service for Apache Spark, en lisant et en écrivant des tables BigQuery. La compatibilité open source protège l'investissement.

## Pièges courants

- **Réduire la BI à des graphiques.** La valeur de Looker tient aux indicateurs partagés et gouvernés et à l'intégration dans les flux de travail, pas seulement aux visuels.
- **Utiliser le traitement par lots quand les minutes comptent.** Si la décision expire vite, utilisez le streaming.
- **Confondre Pub/Sub et traitement.** Pub/Sub déplace les messages ; Dataflow les transforme.
- **Réécrire des tâches Spark qui fonctionnent sans raison.** Managed Service for Apache Spark les exécute telles quelles.
- **Copier les données dans de nombreux extraits.** Interroger BigQuery directement évite les copies obsolètes et contradictoires.

## Points clés de l'examen

- Expliquer comment Looker démocratise les données grâce à un modèle sémantique partagé.
- Décrire la valeur de Looker sur BigQuery : tableaux de bord temps réel, libre-service et intégration des flux de travail.
- Expliquer pourquoi l'analytique en streaming compte pour les décisions sensibles au temps.
- Associer Pub/Sub, Dataflow et Managed Service for Apache Spark à leur rôle dans le pipeline.

## Résumé

- Looker donne à chacun un accès gouverné aux données grâce aux modèles LookML.
- Looker sur BigQuery fournit des tableaux de bord frais, des alertes et des informations intégrées.
- Le streaming traite les événements au moment où ils arrivent ; le traitement par lots les traite plus tard.
- Pub/Sub ingère les événements, Dataflow les traite, BigQuery les stocke et les analyse.
- Managed Service for Apache Spark exécute les charges Spark et Hadoop existantes.
