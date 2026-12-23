---
id: saa-l-2.1d
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: fr
title: "Mise à l'échelle et équilibrage de charge : Auto Scaling, types d'ELB et stratégies"
summary: "Choisissez un signal de mise à l'échelle et un équilibreur de charge, puis vérifiez que la nouvelle capacité arrive avant la vente de billets."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling?"
    checked: 2026-12-23
    expect: ["desired capacity", "auto scaling group"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-scaling-target-tracking.html
    title: "Target tracking scaling policies for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["albrequestcountpertarget", "resourcelabel"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html
    title: "Example scaling policies for the AWS CLI"
    checked: 2026-12-23
    expect: ["put-scaling-policy", "disablescalein"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-default-instance-warmup.html
    title: "Set the default instance warmup for an Auto Scaling group"
    checked: 2026-12-23
    expect: ["health check grace period", "instance warmup"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/ec2-auto-scaling-scheduled-scaling.html
    title: "Scheduled scaling for Amazon EC2 Auto Scaling"
    checked: 2026-12-23
    expect: ["scheduled action", "desired capacity"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/how-elastic-load-balancing-works.html
    title: "How Elastic Load Balancing works"
    checked: 2026-12-23
    expect: ["cross-zone load balancing", "availability zone"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/network/introduction.html
    title: "What is a Network Load Balancer?"
    checked: 2026-12-23
    expect: ["static ip address", "elastic ip"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief La demande de billets arrive avant que les nouveaux serveurs soient prêts
Un site de billetterie de concert ne répond plus à l'ouverture d'une vente. Son unique instance EC2 est saturée. Le ticket de mise en ligne demande plusieurs instances et une capacité suffisante avant l'arrivée des clients. La même entreprise gère aussi un service de jeu TCP dont les partenaires exigent des adresses fixes. Les équipes doivent choisir un équilibreur pour chaque charge et tester la mise à l'échelle par rapport aux temps d'arrivée.
:::

## Mettez à l'échelle là où une nouvelle copie peut traiter le travail

Augmenter la taille d'une instance donne davantage de CPU ou de mémoire à un serveur. Cela peut aider une charge nécessitant un processus unique ou davantage de mémoire, mais laisse l'instance comme unique frontière de panne. Une couche web sans état peut évoluer horizontalement en ajoutant des cibles sur plusieurs AZ. Placez les sessions ou autre état dans des services partagés si un utilisateur doit pouvoir changer de cible. Vérifiez les systèmes en aval avant d'augmenter la taille maximale de la flotte. Plus d'instances web peut créer davantage de connexions simultanées à la base de données et d'appels vers l'inventaire des billets.

Un groupe EC2 Auto Scaling gère le nombre d'instances entre ses capacités minimale et maximale. Il tente d'atteindre la capacité souhaitée avec les sous-réseaux et la configuration de lancement choisis. Utilisez un modèle de lancement (launch template) pour définir l'AMI, le type d'instance et la configuration. Attachez un groupe cible pour enregistrer les instances auprès de l'équilibreur et activez les contrôles de santé supplémentaires appropriés si le groupe doit remplacer les instances en échec ELB. Fixer la capacité souhaitée à douze demande d'amener la flotte à ce niveau. Le lancement et la préparation prennent du temps, et AWS peut rencontrer des contraintes de capacité, quotas ou adresses indisponibles.

| Besoin | Politique ou action | Ce qu'il faut mesurer |
|---|---|---|
| Maintenir le trafic par cible près d'un niveau testé | Target tracking | Requêtes par cible et succès des requêtes à l'arrivée des cibles |
| Ajouter davantage de capacité lors de dépassements importants | Step scaling | Seuils d'alarme, tailles d'ajustement et temps de rétablissement |
| Préparer une vente à une heure connue | Scheduled scaling | Cibles prêtes avant l'arrivée des clients |
| Anticiper un schéma de charge récurrent selon l'historique | Predictive scaling | Qualité des prévisions, avec contrôles dynamiques pour imprévus |

## Adaptez l'équilibreur de charge au trafic

Utilisez un Application Load Balancer pour un paiement HTTP routant les requêtes par nom d'hôte ou chemin. Il peut diriger paiement et inventaire vers des groupes cibles distincts. Utilisez un Network Load Balancer pour le trafic de jeu TCP nécessitant des adresses stables. Un NLB exposé sur internet peut utiliser une Elastic IP par AZ activée. Pour un équipement réseau virtuel nécessitant un Gateway Load Balancer, évaluez GWLB séparément. Classic Load Balancer est une option héritée pour les déploiements existants.

L'équilibrage inter-zones (cross-zone load balancing) modifie les cibles qu'un nœud individuel d'équilibreur peut choisir. Lorsqu'il est désactivé, ce nœud ne choisit que des cibles enregistrées dans son AZ. ALB active l'équilibrage inter-zones au niveau de l'équilibreur, avec des réglages de groupe cible pouvant le surcharger. Pour NLB, inspectez le réglage et assurez disponibilité et capacité dans chaque AZ activée. Dans les deux cas, testez la panne d'une AZ au niveau de trafic que les cibles restantes devront supporter. Utilisez le nom DNS habituel du service afin d'inclure DNS et cache.

## Appliquez une politique de nombre de requêtes dans un groupe de formation

L'exemple 3 du [guide des politiques de mise à l'échelle AWS CLI](https://docs.aws.amazon.com/autoscaling/ec2/userguide/examples-scaling-policies.html) utilise `ALBRequestCountPerTarget` et désactive le scale-in pour cette politique. Cette adaptation vise un objectif de formation de 500 requêtes par minute par cible. Utilisez un test de charge pour définir la valeur adaptée à votre application réelle. Enregistrez le JSON sous `ticket-target-tracking.json` et remplacez les segments d'exemple dans `ResourceLabel` par les suffixes ARN correspondants de la même association ALB existante.

```json
{
  "TargetValue": 500.0,
  "PredefinedMetricSpecification": {
    "PredefinedMetricType": "ALBRequestCountPerTarget",
    "ResourceLabel": "app/ticket-training/778d41231b141a0f/targetgroup/ticket-web/943f017f100becff"
  },
  "DisableScaleIn": true
}
```

La commande suivante crée ou met à jour la politique dans un sandbox. Utilisez un groupe déjà attaché au groupe cible. Conservez une note de nettoyage ou de retour arrière si le groupe est partagé.

```bash
aws autoscaling put-scaling-policy --region eu-west-1 \
  --auto-scaling-group-name tickets-training \
  --policy-name ticket-requests-scale-out \
  --policy-type TargetTrackingScaling \
  --target-tracking-configuration file://ticket-target-tracking.json
```

`ResourceLabel` identifie l'équilibreur de charge et son groupe cible. Un nombre total de requêtes ne peut pas diminuer simplement parce que le groupe a doublé. Les requêtes par cible diminuent lorsque des cibles s'ajoutent à demande constante, ce qui rend la métrique adaptée au target tracking quand le travail par requête est relativement uniforme. Si quelques requêtes sont coûteuses, comparez la corrélation des métriques avec la latence avant de choisir. Pour des workers de file, l'âge du plus ancien travail mesure l'attente utilisateur tandis que le backlog par worker actif reflète la pression de mise à l'échelle.

Comparez la valeur cible à une estimation de capacité. À 6 000 requêtes par minute constantes sur douze cibles saines également chargées, la moyenne est de 500 requêtes par minute par cible. Si trois cibles deviennent indisponibles, les neuf restantes reçoivent environ 667 requêtes par minute chacune sous les mêmes hypothèses simplificatrices. Choisir douze couvre le cas normal moyen. S'il faut survivre à la panne simultanée de trois cibles tout en gardant chaque cible restante près de 500, provisionnez-en au moins quinze avant la panne. Vérifiez l'estimation selon la répartition entre AZ et la latence des endpoints les plus sollicités.

## Mesurez la préparation avant et après le pic

Ce parcours illustre une répétition de vente basée sur le target tracking et le scheduled scaling d'EC2 Auto Scaling. Il montre un changement de capacité avant vente suivi de la réponse à la demande réelle.

```oca-walkthrough
{
  "id": "saa-l-2-1d-sale-capacity",
  "mode": "flow",
  "platform": "Amazon EC2 Auto Scaling",
  "title": "Arriver à l'ouverture de la vente avec des cibles prêtes",
  "caption": "Chronologie simulée à partir des guides de scheduled scaling et de target tracking AWS Auto Scaling.",
  "trademark": "Amazon EC2 et AWS sont des marques commerciales d'Amazon.com, Inc. ou de ses filiales. OpenCert Academy n'est pas affiliée à AWS.",
  "nodes": [
    {"id": "schedule", "label": "Planifier", "sub": "08:30 UTC"},
    {"id": "ready", "label": "Vérifier les cibles saines", "sub": "08:37 UTC"},
    {"id": "sale", "label": "Ouverture de la vente", "sub": "09:00 UTC"},
    {"id": "drain", "label": "Drainer après la vente", "sub": "11:00 UTC"}
  ],
  "steps": [
    {"label": "Augmenter la capacité planifiée", "note": "L'action planifiée relève les capacités minimale et souhaitée avant le pic connu.", "activeNodes": ["schedule"]},
    {"label": "Vérifier la préparation au trafic", "note": "L'équipe confirme que les cibles chaudes traitent un paiement synthétique puis vérifie la capacité par AZ.", "activeNodes": ["ready"]},
    {"label": "Suivre la demande réelle", "note": "La métrique de requêtes peut déclencher un scale-out supplémentaire jusqu'à la limite configurée du groupe.", "activeNodes": ["sale"]},
    {"label": "Restaurer prudemment la référence", "note": "La politique d'exemple ne fait que du scale-out. Abaissez le plancher planifié et réduisez la capacité une fois la demande retombée.", "activeNodes": ["drain"]}
  ]
}
```

Une cible peut passer son contrôle de santé avant d'avoir terminé tout son démarrage. Mesurez le délai jusqu'à des performances stables, puis réglez le default instance warmup en conséquence. Les périodes de grâce et de préchauffage couvrent des sujets distincts. La période de grâce protège une nouvelle instance d'un remplacement prématuré après entrée en service. Le préchauffage influe sur l'intégration dynamique de nouvelles instances et protège contre un scale-in prématuré. Confirmez que les cibles deviennent saines et que le paiement reste dans son budget de latence pendant la transition.

Une fois le pic passé, vérifiez que le plan de scale-in préserve le travail actif. Un délai de désenregistrement du groupe cible laisse le trafic en cours se terminer. Vérifiez les connexions longues et les opérations en arrière-plan. Comme la politique d'exemple désactive le scale-in, l'équipe a besoin d'un plan distinct de réduction après l'événement. Abaisser le minimum plus tard autorise la réduction sans forcer la flotte actuelle à revenir à ce minimum. Consignez qui ou quoi fixera la nouvelle capacité souhaitée et suivez les contrôles post-vente.

Dans le rapport de répétition, incluez la capacité souhaitée demandée, le nombre de cibles saines enregistrées et le résultat d'une transaction de billet réussie. Ces observations distinguent un lancement tardif d'une cible applicative défaillante et d'un service d'inventaire en aval saturé. Capturez-les aux mêmes horodatages pendant la montée et après la réduction planifiée. Modifiez un seul paramètre à la fois afin que l'essai suivant montre s'il améliore le délai de préparation ou la réponse client.

:::exam-lens Choisissez un signal de mise à l'échelle, un modèle temporel et un protocole
Une planification prépare un événement connu. Target tracking s'ajuste à la demande observée par unité de capacité. Choisissez ALB pour le routage HTTP et NLB pour le besoin TCP à adresses statiques. Vérifiez des cibles utilisables, la capacité des AZ survivantes et une requête client réussie avant de conclure que la conception résout l'incident.
:::
