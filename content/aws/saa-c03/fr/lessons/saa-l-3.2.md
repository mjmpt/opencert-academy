---
id: saa-l-3.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: fr
title: "Calcul hautes performances : types EC2, groupes de placement et mise à l'échelle élastique"
summary: "Repérez la ressource limitante, comparez les types d'instances EC2 et validez le placement et la mise à l'échelle à partir des performances mesurées."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-types.html
    title: "Amazon EC2 instance types"
    checked: 2026-12-23
    expect: ["compute optimized", "memory optimized"]
  - url: https://aws.amazon.com/ec2/instance-types/r7i/
    title: "Amazon EC2 R7i instances"
    checked: 2026-12-23
    expect: ["r7i.8xlarge", "r7i.24xlarge"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html
    title: "AWS CLI reference: ec2 describe-instance-types"
    checked: 2026-12-23
    expect: ["--instance-types", "sizeinmib"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/placement-strategies.html
    title: "Placement strategies for EC2 placement groups"
    checked: 2026-12-23
    expect: ["seven running instances", "high-bisection"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/efa.html
    title: "Elastic Fabric Adapter for AI/ML and HPC workloads"
    checked: 2026-12-23
    expect: ["os-bypass", "availability zone"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/burstable-credits-baseline-concepts.html
    title: "Key concepts for burstable performance instances"
    checked: 2026-12-23
    expect: ["cpucreditbalance", "baseline utilization"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-ec2-recommendations.html
    title: "Viewing EC2 instance recommendations"
    checked: 2026-12-23
    expect: ["under-provisioned", "memory"]
  - url: https://aws.amazon.com/ec2/instance-types/inf2/
    title: "Amazon EC2 Inf2 instances"
    checked: 2026-12-23
    expect: ["inferentia2", "text summarization"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois équipes signalent des goulots EC2 différents
Un laboratoire de calcul scientifique utilise la même famille d'instances généralistes pour trois travaux. Une comparaison en mémoire atteint un jeu de travail de 600 Gio. Une simulation à 64 nœuds passe une grande partie de son temps à échanger des données entre processus. Un portail de suivi reste calme la nuit et reçoit des pointes de trafic pendant les heures de bureau. Le ticket de capacité demande un type d'instance candidat et une comparaison reproductible pour chaque charge.
:::

## Classer le goulot avec une exécution représentative

Pour l'analyse limitée par la mémoire, suivez le pic de mémoire utilisée, l'activité de swap et la durée du traitement. Une entrée de 600 Gio peut occuper plus ou moins de mémoire une fois chargée, alors mesurez le jeu de travail réel du processus. Après cette mesure, gardez de la marge pour le système d'exploitation, les processus parallèles et la croissance des données. Un nombre supérieur de vCPU ne garantit pas à lui seul que les données tiendront en mémoire. Pour la simulation, mesurez séparément le temps de calcul et l'attente de communication. Un calcul plus rapide par nœud peut laisser le cluster attendre les mêmes échanges. Suivez donc l'efficacité de mise à l'échelle lorsque vous ajoutez des processus.

Le portail a une contrainte différente. Mesurez la latence p95 et le taux de requêtes pendant les pointes. Distinguez les pics de CPU intermittents d'une charge soutenue qui risque d'épuiser les crédits CPU. Si la lenteur vient d'une reconnexion à la base de données ou de l'attente d'une API en aval, agrandir le parc Web peut augmenter la pression sur cette dépendance. Enregistrez une requête terminée et sa durée, puis décomposez les étapes lentes.

| Goulot mesuré | Catégorie d'instance à évaluer | Vérification avant engagement |
|---|---|---|
| Encodage ou analytique intensive en CPU | Optimisée pour le calcul, par exemple famille C | Durée pour la même entrée et nombre de vCPU utilisables |
| Grand jeu de travail en mémoire | Optimisée pour la mémoire, par exemple R ou X | Mémoire résidente, swap et marge du système |
| Espace de travail temporaire local à haut débit | Optimisée pour le stockage avec instance store compatible | Reprise de l'application si les données locales disparaissent |
| Inférence limitée par GPU ou accélérateur | Calcul accéléré, par exemple Inf2 pour l'inférence adaptée | Compatibilité du modèle et du runtime, débit et latence |
| Faible CPU moyen et courtes pointes | Performances extensibles, par exemple famille T compatible | Solde des crédits, capacité de base et frais de surplus |
| Simulation parallèle fortement couplée | EC2 compatible HPC avec prise en charge réseau adaptée | Durée des échanges entre nœuds et disponibilité du placement |

Un type d'instance EC2 décrit une famille, une génération, des attributs et une taille. Avant de changer d'image, comparez les architectures CPU prises en charge. On ne peut pas supposer qu'un binaire x86 ou une dépendance fonctionnera sans modification sur une instance AWS Graviton basée sur Arm. Testez la compilation et le runtime, puis comparez des charges équivalentes. Par exemple, la [page des instances AWS Inf2](https://aws.amazon.com/ec2/instance-types/inf2/) décrit AWS Inferentia2 pour les charges d'inférence, notamment le résumé de texte. Mesurez la latence et le débit des requêtes avec les mêmes longueurs d'entrée et de sortie avant de conclure que l'accélérateur corrige le goulot du service.

## Inspecter les capacités d'instance documentées

L'[exemple 1 de la commande AWS CLI describe-instance-types](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instance-types.html#examples) recherche un type d'instance spécifié. Cette adaptation en lecture seule compare deux tailles R7i pour le laboratoire. Utilisez un profil AWS CLI autorisé à décrire les types EC2 et sélectionnez la région envisagée.

```bash
aws ec2 describe-instance-types --region eu-west-1 \
  --instance-types r7i.8xlarge r7i.24xlarge \
  --query 'InstanceTypes[].{Type:InstanceType,VCPUs:VCpuInfo.DefaultVCpus,MemoryMiB:MemoryInfo.SizeInMiB}' \
  --output json
```

La sortie d'exemple projette les capacités documentées par AWS. Les résultats peuvent apparaître dans un ordre différent. La [fiche technique R7i](https://aws.amazon.com/ec2/instance-types/r7i/) indique la mémoire en Gio. Multipliez par 1 024 pour la comparer à la valeur de l'AWS CLI en Mio.

```json
[
  {"Type": "r7i.8xlarge", "VCPUs": 32, "MemoryMiB": 262144},
  {"Type": "r7i.24xlarge", "VCPUs": 96, "MemoryMiB": 786432}
]
```

L'option 256 Gio ne peut pas contenir le jeu de travail mesuré de 600 Gio. L'option 768 Gio laisse 168 Gio de marge lors de cette pointe. Recherchez les pics de mémoire simultanés en production et comparez le coût par exécution terminée. L'existence d'une spécification ne garantit pas que l'instance sera disponible dans l'AZ prévue. Vérifiez les types proposés, le quota et l'offre pour l'environnement de planification. Utilisez la même entrée et le même résultat attendu dans les deux essais pour ne pas comparer des quantités de travail différentes.

## Choisir le placement selon les échanges et les limites de panne

Un groupe de placement en cluster peut aider des nœuds fortement couplés qui communiquent souvent. Il place les instances dans un segment réseau à haut débit d'une seule AZ. Elastic Fabric Adapter (EFA) fournit un transport à faible latence aux applications et bibliothèques HPC prises en charge. Vérifiez la compatibilité des instances, de l'image et de l'application avant de le choisir. Exécutez la même simulation à 64 nœuds avec la configuration réseau prévue, puis comparez le temps d'échange et la durée totale. Tenez compte de la dépendance à une seule AZ. Conservez les points de contrôle hors de la limite de panne du travail et préparez une capacité de secours pour le prochain lancement.

Comparez le gain de vitesse à la capacité demandée. Si la simulation prend 80 minutes sur 32 nœuds et 50 minutes sur 64 nœuds, le doublement des nœuds réduit le temps d'un facteur 1,6. À titre d'approximation, la première exécution consomme 2 560 minutes-nœud et la seconde 3 200. Le résultat plus rapide peut respecter une échéance plus courte, mais consomme davantage de capacité selon ces hypothèses. Ajoutez le démarrage des travailleurs et le chargement des données à la comparaison opérationnelle. Si un troisième essai avec EFA réduit l'attente des échanges, consignez ce gain séparément de toute amélioration du calcul par nœud.

Un groupe de placement spread convient à un petit ensemble d'instances que l'application doit répartir sur des baies distinctes. Pour la dispersion au niveau des baies dans une région, la limite actuelle est de sept instances en cours par AZ et par groupe. Un groupe de placement partition sépare les baies entre partitions afin qu'un système de données distribué place ses copies dans des domaines de panne distincts. Placer deux réplicas dans la même partition contredirait cet objectif. Vérifiez le placement et la réplication de l'application, pas seulement la configuration du groupe. Utilisez plusieurs AZ si le service doit survivre à la perte d'une AZ entière.

## Tester la réponse du portail à une pointe

Les instances extensibles utilisent des crédits CPU pour dépasser leur niveau de base. En mode Standard, un solde épuisé limite les performances au niveau de base. En mode Unlimited, une utilisation soutenue au-delà du niveau de base peut entraîner des frais de surplus selon le modèle tarifaire applicable. Examinez les métriques de crédits avec la latence de l'application et la charge CPU quotidienne. Une flotte durablement très occupée peut mieux convenir à une instance généraliste ou optimisée pour le calcul qu'à une instance extensible. Pour choisir, mesurez les heures de travail utile par instance sur une journée habituelle et comparez les métriques pendant tout le cycle de demande.

Pour un portail dont la pointe de bureau est prévisible, envisagez de planifier une hausse de capacité avant l'ouverture. Utilisez le target tracking avec une métrique qui reflète la demande à mesure que le parc augmente. Vérifiez que les nouvelles instances sont saines et que la latence baisse avant le pic. Consultez aussi les recommandations AWS Compute Optimizer. Si la période d'observation manque une pointe saisonnière ou ne comprend pas les métriques de mémoire, refusez une réduction de taille qui ne satisferait pas le besoin mesuré pendant cette pointe.

Dans le dossier de mise en production, consignez l'ancien et le nouveau type d'instance, l'architecture CPU, la version logicielle, l'image, la taille d'entrée et la charge maximale. Relancez les mêmes requêtes du portail sur les deux configurations pendant la fenêtre de changement. Utilisez la latence applicative et la réussite d'une requête comme critères d'acceptation. Si le changement d'architecture ou de runtime casse une dépendance requise par le portail, revenez à l'ancien launch template.

:::exam-lens Distinguer spécification, placement et élasticité
Choisissez la catégorie d'instance selon le goulot mesuré. Utilisez le placement et une interface réseau adaptée pour répondre aux contraintes de communication ou d'isolation. Utilisez une capacité élastique pour les variations de demande. Comparez les types candidats dans la région prévue et vérifiez les performances du client ou du travail avec les mêmes données après le changement.
:::
