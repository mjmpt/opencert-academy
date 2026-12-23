---
id: saa-l-2.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: fr
title: "Stratégies de reprise après sinistre : RPO, RTO et les quatre modèles de DR"
summary: "Choisir une stratégie et vérifier le point de reprise et le délai de restauration lors d’un exercice de panne Régionale."

sources:
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html
    title: "Disaster recovery options in the cloud"
    checked: 2026-12-23
    expect: ["pilot light", "warm standby", "backup and restore"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/business-continuity-plan-bcp.html
    title: "Business continuity plan (BCP)"
    checked: 2026-12-23
    expect: ["recovery time objective", "recovery point objective"]
  - url: https://docs.aws.amazon.com/drs/latest/userguide/what-is-drs.html
    title: "What is AWS Elastic Disaster Recovery?"
    checked: 2026-12-23
    expect: ["disaster recovery", "recovery instances"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html
    title: "AWS Backup restore testing"
    checked: 2026-12-23
    expect: ["restore testing plan", "validation"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html
    title: "AWS CLI reference: backup describe-restore-job"
    checked: 2026-12-23
    expect: ["--restore-job-id", "validationstatus"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/dns-failover.html
    title: "Configuring DNS failover"
    checked: 2026-12-23
    expect: ["health check", "failover"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Le service de rendez-vous a une heure pour se rétablir
Un groupe hospitalier gère ses rendez-vous à Francfort. En cas de panne Régionale, le groupe fixe un objectif de point de reprise de cinq minutes et un objectif de délai de reprise d'une heure. La sauvegarde nocturne reste à Francfort. Le responsable doit choisir une stratégie, essayer un rendez-vous sur le système restauré et indiquer à l'accueil quand accepter de nouvelles réservations.
:::

## Définir les deux durées avant de concevoir le site de reprise

L'objectif de point de reprise (RPO) indique la perte de données acceptable, exprimée en temps avant l'interruption. Si la panne simulée débute à 14:00 UTC, l'objectif de cinq minutes impose de récupérer les modifications faites au moins jusqu'à 13:55. Un rendez-vous créé à 13:57 dans la base de reprise est une preuve si les transactions antérieures sont conservées. Ajoutez des enregistrements ordonnés aux données de test. Vérifiez le dernier point récupérable et recherchez les éventuels manques. Prenez en compte les détails des rendez-vous et les événements nécessaires à leur traitement.

L'objectif de délai de reprise (RTO) est le délai maximal entre l'interruption et le retour au niveau de service convenu. Démarrez le chronomètre à 14:00, même si l'opérateur découvre l'alarme à 14:06. Le délai comprend la détection, la décision, la préparation des ressources, les tests de l'application et le retour du service au client. Notez le premier rendez-vous correctement enregistré dans la Région de reprise sous la charge prévue. Une base de données disponible constitue une étape de ce parcours.

Précisez le périmètre de chaque objectif. Le service peut différer les rappels pendant une demi-journée et disposer d'une seule heure pour remettre les réservations en ligne. La file d'attente des rappels a alors son propre objectif et sa procédure de retraitement. Conservez la définition de l'infrastructure, l'image de l'application, la configuration des identités et le runbook dans un emplacement accessible depuis l'environnement de reprise.

## Déterminer ce qui doit déjà être actif

Le [livre blanc AWS sur les options de reprise](https://docs.aws.amazon.com/whitepapers/latest/disaster-recovery-workloads-on-aws/disaster-recovery-options-in-the-cloud.html) compare quatre stratégies. Le RTO et le RPO réels dépendent de la charge de travail. Utilisez les mesures des exercices pour vérifier si l'implémentation respecte les objectifs.

| Stratégie | État avant le sinistre | Travail pour rétablir le service |
|---|---|---|
| Sauvegarde et restauration | Données récupérables et moyens de recréer l'environnement | Restaurer les données, déployer l'environnement et tester l'application avant d'y rediriger les utilisateurs |
| Pilot light | Données répliquées et composants essentiels pour les recevoir | Déployer ou démarrer l'application, rendre les données récupérées accessibles et augmenter la capacité |
| Warm standby | Environnement complet en service à capacité réduite | Adapter l'accès aux données au scénario de reprise et augmenter la capacité selon la demande |
| Multisite actif-actif | Plusieurs sites servent déjà le trafic de production | Adapter la capacité et le trafic en suivant le modèle d'écriture et de cohérence prévu |

Un pilot light nécessite d'activer des composants de l'application avant de servir des requêtes. Un warm standby peut déjà en traiter à capacité réduite. Dans une base de données avec un seul writer, le site de secours peut traiter des lectures et des vérifications pendant que les écritures restent dans la Région principale. Vérifiez comment les écritures requises pourront être réalisées. Si une réplique doit être promue avant d'accepter un rendez-vous, mesurez cette étape. En actif-actif, l'application doit attribuer la responsabilité des écritures ou utiliser une couche de données compatible avec les écritures concurrentes. Répartir le trafic entre deux Régions ne règle pas à lui seul les modifications simultanées d'un même rendez-vous.

Comparez le coût du site de secours avec le temps mesuré pour un pilot light. Si l'équipe a déjà répliqué les données et déploie des ressources en vingt minutes lors d'un test, mesurez aussi la suite. Dix minutes de décision, dix minutes de reprise des données et vingt minutes de vérification côté client aboutissent à une heure. Consignez ces délais dans le runbook et désignez le responsable de chaque décision. Si les activations du pilot light sont lentes ou irrégulières, envisagez un site actif à capacité réduite.

AWS Elastic Disaster Recovery réplique en continu les données des serveurs vers une zone de préparation et peut lancer des instances de reprise. Cet outil convient lorsque le serveur constitue l'unité de reprise. Mesurez l'accès des serveurs restaurés aux services partagés et la remise en place du trafic. AWS Backup peut automatiser les sauvegardes planifiées et les opérations de copie ou de restauration prises en charge. La réplication actualise les copies et peut propager une suppression accidentelle. Les points de reprise permettent de vérifier et de restaurer un état antérieur.

## Lire le test de restauration et vérifier l'application

Les [tests de restauration d'AWS Backup](https://docs.aws.amazon.com/aws-backup/latest/devguide/restore-testing.html) peuvent restaurer des points de reprise de ressources prises en charge selon un calendrier. Le service enregistre les travaux et leur heure de fin. Une validation facultative peut consigner le résultat des contrôles sur les données. Pour examiner un travail de test existant, utilisez sa Région dans un environnement isolé. La commande en lecture seule sélectionne certains champs de la [référence AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/backup/describe-restore-job.html). Remplacez l'identifiant d'exemple par celui du travail.

```bash
restore_job_id='11111111-2222-4333-8444-555555555555'
aws backup describe-restore-job --region eu-west-1 \
  --restore-job-id "$restore_job_id" \
  --query '{Status:Status,ValidationStatus:ValidationStatus,CreationDate:CreationDate,CompletionDate:CompletionDate}' \
  --output json
```

Notez les heures de création et de fin du travail, puis examinez le résultat de validation lorsqu'il est disponible. Effectuez les contrôles sur une ressource restaurée isolée avant la fin de la fenêtre de validation et le nettoyage possible de cette ressource. Utilisez des rendez-vous de test. Vérifiez que les enregistrements attendus existent, que l'application peut les ouvrir et que vous pouvez créer puis relire un rendez-vous jetable lorsque la ressource le permet. Notez l'heure du point de reprise et celle de la réservation terminée.

Si le travail réussit et que la validation échoue, vérifiez la sélection des données, les dépendances et la configuration de l'application. Si le travail échoue avant le contrôle de l'application, récupérez l'erreur de restauration. Comparez les propriétés exigées de la ressource et le point de reprise avant de relancer le test.

## Mesurer un exercice de panne Régionale

Cette simulation applique les stratégies AWS au cas de l'hôpital. Les horaires sont des observations fictives. Pour connaître les délais de votre système, mesurez un exercice adapté à sa charge de travail.

```oca-walkthrough
{
  "id": "saa-l-2-2b-dr-exercise",
  "mode": "flow",
  "platform": "AWS",
  "title": "Mesurer les deux objectifs de reprise",
  "caption": "Exercice hospitalier simulé à partir du livre blanc AWS sur la reprise après sinistre.",
  "trademark": "AWS est une marque commerciale d'Amazon.com, Inc. ou de ses sociétés affiliées. OpenCert Academy n'est pas affiliée à AWS.",
  "nodes": [
    {
      "id": "outage",
      "label": "Interruption",
      "sub": "14:00 UTC"
    },
    {
      "id": "data",
      "label": "Vérifier le point de reprise",
      "sub": "13:56 UTC"
    },
    {
      "id": "ready",
      "label": "Ouvrir le point de terminaison de reprise",
      "sub": "14:46 UTC"
    },
    {
      "id": "client",
      "label": "Terminer une réservation depuis le client",
      "sub": "14:52 UTC"
    }
  ],
  "steps": [
    {
      "label": "Démarrer la mesure du RTO",
      "note": "L'interruption débute à 14:00 UTC. Incluez le temps de détection et d'approbation.",
      "activeNodes": [
        "outage"
      ]
    },
    {
      "label": "Mesurer les données récupérées",
      "note": "Le point de reprise vérifié est à 13:56 UTC. L'écart de quatre minutes permet de respecter le RPO de cinq minutes.",
      "activeNodes": [
        "data"
      ]
    },
    {
      "label": "Vérifier le point de terminaison de reprise",
      "note": "À 14:46 UTC, l'équipe vérifie une écriture dans la Région de reprise et autorise la bascule du trafic.",
      "activeNodes": [
        "ready"
      ]
    },
    {
      "label": "Mesurer la restauration du service",
      "note": "À 14:52 UTC, la sonde externe termine une réservation au niveau de service convenu. Le RTO de 52 minutes respecte l'objectif d'une heure.",
      "activeNodes": [
        "client"
      ]
    }
  ]
}
```

Avant la bascule du trafic, vérifiez le point de reprise, le point de terminaison en écriture et les dépendances opérationnelles. Testez la modification Route 53 avec un client qui utilise son résolveur DNS normal. Certains clients peuvent conserver en cache une réponse précédente. Vérifiez comment empêcher les écritures vers l'ancien site primaire après l'interruption. Réconciliez les écritures déjà acceptées avant de rétablir le trafic vers ce site. Vérifiez la capacité, les quotas Régionaux et les accès de partenaires dans l'environnement de reprise.

Si l'exercice suivant restaure le service en 43 minutes avec un point de reprise de 13:52, le RTO d'une heure est respecté et le RPO de cinq minutes est dépassé de trois minutes. Examinez l'intervalle entre la dernière copie disponible et l'interruption. Augmenter la capacité web peut accélérer la remise en service. Réduire la perte de données demande de revoir leur capture et leur récupération.

:::exam-lens Relier le coût et le travail de reprise aux exigences
Si le scénario permet plusieurs heures pour recréer un environnement, vérifiez si les points de reprise planifiés répondent à la perte de données admise. Pour un délai plus court, identifiez les composants déjà actifs et ceux à démarrer ou à redimensionner. Comparez les données récupérées et une opération client terminée à leurs objectifs respectifs.
:::
