---
id: saa-l-2.2d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: fr
title: "Infrastructure immuable, automatisation, quotas et surveillance pour la fiabilité"
summary: "Publiez une flotte reproductible et vérifiez le remplacement, la capacité de la Région de secours et la santé de l'application."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-updating-stacks-changesets.html
    title: "Update CloudFormation stacks using change sets"
    checked: 2026-12-23
    expect: ["change set", "update"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/using-cfn-stack-drift.html
    title: "Detect unmanaged configuration changes with drift detection"
    checked: 2026-12-23
    expect: ["not_checked", "drift detection"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html
    title: "Start an instance refresh"
    checked: 2026-12-23
    expect: ["instance warmup", "cloudwatch alarms"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html
    title: "Service Quotas examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-service-quota", "l-1216c47a"]
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
    title: "What is Amazon CloudWatch?"
    checked: 2026-12-23
    expect: ["alarm", "metrics"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline"
    checked: 2026-12-23
    expect: ["maintenance mode", "opentelemetry"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health?"
    checked: 2026-12-23
    expect: ["health dashboard", "events"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-instance-recover.html
    title: "Automatic instance recovery"
    checked: 2026-12-23
    expect: ["simplified automatic recovery", "cloudwatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Personne ne peut reproduire la flotte de paiement de production
Des ingénieurs ont corrigé trois serveurs de paiement séparément, laissant des versions de bibliothèques divergentes. Une mise en ligne revient en arrière après deux heures car l'équipe doit reconstruire d'anciens paquets. Dans un autre exercice, la Région de secours ne parvient pas à lancer la flotte de remplacement prévue. Le prochain changement doit prouver un déploiement répétable, une capacité de secours réaliste et une alarme détectant l'impact client.
:::

## Rendez les instances remplaçables et consignez le changement

Construisez une Amazon Machine Image (AMI) à partir d'une recette versionnée, testez-la et consignez son ID et son manifeste. EC2 Image Builder peut gérer la création. Pour un groupe Auto Scaling, faites pointer une version numérotée de launch template vers cette AMI. Séparez configuration applicative et données durables de l'image. Un remplacement doit retrouver les bons paramètres sans hériter d'une modification locale oubliée. Un launch template sain précédent et son AMI permettent de reconstruire cette version. Un changement de schéma de base exige son propre plan de retour arrière.

Placez réseau, équilibreur, groupe et alarmes dans CloudFormation pour comparer la pile déclarée à la demande de changement. Utilisez un change set pour voir si une ressource est ajoutée, modifiée, supprimée ou remplacée avant d'exécuter la mise à jour. Le remplacement d'une base ou d'un composant réseau mérite un contrôle d'interruption et de données distinct. Un change set prévisualise les changements sans garantir que le service acceptera toute la mise à jour. Suivez les événements de pile et la santé applicative.

Utilisez drift detection pour repérer les propriétés prises en charge divergeant des valeurs attendues. Déclarez explicitement les propriétés clés et vérifiez la couverture. Un statut `NOT_CHECKED` signifie que le contrôle n'a pas établi la configuration actuelle. Les paquets OS forment une couche distincte : comparez la version réelle à l'image approuvée. Après une correction manuelle d'urgence, mettez à jour la définition source et reconstruisez une image.

## Fixez une condition d'arrêt au remplacement

Un instance refresh EC2 Auto Scaling remplace les instances en série. La configuration souhaitée peut épingler une nouvelle version de launch template. Les pourcentages minimal et maximal sains régissent la capacité maintenue ou ajoutée. L'instance warmup laisse à une cible neuve le temps de se stabiliser avant de poursuivre. Choisissez-le d'après l'enregistrement, le démarrage et le chargement du cache. Attachez une alarme CloudWatch pertinente recevant des données fraîches. Le retour arrière automatique exige une configuration compatible. La [procédure d'instance refresh](https://docs.aws.amazon.com/autoscaling/ec2/userguide/start-instance-refresh.html) détaille les prérequis.

Par exemple, avec dix cibles dont neuf chaudes suffisent au pic, un minimum sain de 90 laisse zéro marge si une autre instance tombe durant le changement. Choisissez une fenêtre calme ou ajoutez de la marge. Vérifiez l'impact du maximum sain sur les lancements supplémentaires et les adresses disponibles en sous-réseau. Testez d'abord sur un petit lot avec une requête de paiement représentative.

Séparez santé de cible ALB et alarme métier. La santé de cible décide si une instance reçoit des requêtes. Un canari de paiement vérifie connexion, ajout d'un article de formation et enregistrement de commande. Un chemin de santé vert avec paiements en échec révèle une dépendance non testée. Utilisez une identité de test dédiée et des données sandbox.

## Lisez le quota appliqué dans la Région de secours

L'[exemple Service Quotas d'AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_service-quotas_code_examples.html) utilise `get-service-quota` avec le code EC2 Standard On-Demand. Exécutez cette adaptation en lecture seule dans le compte et la Région de récupération. La Région de formation est l'Irlande. Cherchez le code approprié pour toute autre catégorie ou option d'achat.

```bash
aws service-quotas get-service-quota --region eu-west-1 \
  --service-code ec2 --quota-code L-1216C47A \
  --query 'Quota.{Name:QuotaName,AppliedLimit:Value,UsageResource:UsageMetric.MetricDimensions.Resource,Adjustable:Adjustable}' \
  --output json
```

L'exemple ci-dessous illustre un résultat projeté en sandbox. Le quota compte des vCPU. `Value` représente le quota appliqué, tandis que l'utilisation actuelle se mesure séparément.

```json
{
  "Name": "Running On-Demand Standard (A, C, D, H, I, M, R, T, Z) instances",
  "AppliedLimit": 64.0,
  "UsageResource": "vCPU",
  "Adjustable": true
}
```

Supposons 40 vCPU déjà utilisés et un besoin de huit instances supplémentaires de quatre vCPU dans cette catégorie. Le plan exige 32 vCPU alors qu'il en reste 24 : consignez le déficit de huit vCPU et prévoyez une marge supplémentaire pour les pics de rafraîchissement. Une hausse de quota approuvée relève l'utilisation autorisée. Pour une capacité EC2 garantie dans une AZ précise, évaluez une réservation de capacité. Vérifiez aussi IP libres en sous-réseau, quotas d'équilibreur et capacité des dépendances.

Répétez la vérification dans le même compte et la même Région juste avant l'exercice. L'environnement principal peut cumuler d'anciennes hausses absentes en secours. Si anciennes et nouvelles cibles coexistent durant la mise en ligne, comptez les deux ensembles. Conservez l'ID de demande de toute hausse planifiée jusqu'à vérification de la valeur appliquée.

## Remontez de l'alarme à la dépendance

* Utilisez métriques et alarmes Amazon CloudWatch pour détecter hausse d'erreurs de paiement, latence ou absence de transactions réussies, avec des dimensions distinguant production et Région.
* Utilisez CloudWatch Logs Insights et le traçage distribué pour localiser l'opération lente. La nouvelle instrumentation peut envoyer ses traces vers AWS X-Ray avec OpenTelemetry. Les SDK et le démon X-Ray sont passés en mode maintenance en février 2026 : suivez le chemin de migration documenté par AWS.
* Utilisez l'activité API AWS CloudTrail et les événements CloudFormation pour repérer les changements proches de l'alarme. Consultez AWS Health pour les événements de service ou changements planifiés.
* Face à une limitation de quota en trafic normal, appliquez un backoff mesuré avec jitter borné par le délai métier. Répartissez les tâches indépendantes via une file quand le traitement asynchrone convient.

Une application héritée mono-serveur peut toujours se remplacer depuis une image connue via un groupe Auto Scaling de taille un. Prévoyez un délai de lancement et de disponibilité. Les instances EC2 compatibles offrent aussi une récupération automatique face à une panne matérielle sous-jacente. AWS distingue la récupération automatique simplifiée de l'action CloudWatch : toutes deux traitent une panne d'instance, pas la perte d'une AZ entière. Mesurez séparément délai d'alarme, délai de remplacement et premier paiement réussi.

Dans le journal de version, archivez ID d'image, version de launch template, horodatages et ID de commande synthétique. Testez le retour arrière avec ce dossier. Après remplacement, exigez à la fois un instance refresh terminé, des alarmes saines et un paiement de test réussi.

:::exam-lens Associez chaque outil à la preuve qu'il produit
Utilisez un change set pour inspecter les changements CloudFormation prévus, drift detection pour comparer les propriétés déployées prises en charge et une image répétable pour remplacer les nœuds applicatifs. Vérifiez quota appliqué et utilisation réelle dans la Région cible avant un exercice. Prouvez la reprise par une métrique métier et expliquez le minutage par les traces ou événements.
:::
