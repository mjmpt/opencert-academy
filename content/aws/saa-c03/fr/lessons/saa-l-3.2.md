---
id: saa-l-3.2
exam: saa-c03
lang: fr
title: "Calcul haute performance : types d'instances EC2, groupes de placement et mise à l'échelle élastique"
summary: "Sélectionnez les familles, tailles et fonctionnalités d'instances EC2 adaptées à la charge de travail, et concevez un calcul élastique avec Auto Scaling."
---

## Scénario

Un laboratoire de génomique exécute trois types de tâches sur EC2 : une analyse en mémoire gourmande portant sur des ensembles de données de 600 Go, une simulation fortement couplée sur 64 nœuds qui échangent des messages en permanence, et un portail web qui n'est sollicité qu'aux heures de bureau. Chaque tâche s'exécute actuellement sur le même type d'instance à usage général, et la simulation est lente en raison de la latence réseau entre nœuds. On vous demande de choisir les types d'instances et les fonctionnalités adaptés à chacun.

## Ce qu'il faut savoir

### Familles d'instances EC2

Le nom d'un type d'instance encode la famille, la génération, les attributs et la taille, par exemple `m7g.xlarge` : famille `m`, génération 7, attribut `g` (processeur Graviton), taille `xlarge`. Les familles sont regroupées par usage :

| Catégorie | Familles (exemples) | Point fort | Usage |
|---|---|---|---|
| Usage général | M, T | Équilibre entre CPU, mémoire et réseau. La famille T permet les rafales avec des crédits CPU | Serveurs web, petites bases de données, développement et test |
| Optimisées pour le calcul | C | Ratio CPU élevé par rapport à la mémoire | Traitement par lots, encodage multimédia, modélisation scientifique, serveurs de jeux |
| Optimisées pour la mémoire | R, X, z | Mémoire élevée par vCPU | Bases de données et caches en mémoire, analytique volumineuse |
| Optimisées pour le stockage | I, D, H | NVMe local rapide ou HDD dense, IOPS élevées | NoSQL, entrepôts de données, systèmes de fichiers distribués |
| Calcul accéléré | P, G, Inf, Trn, F | GPU, AWS Inferentia et Trainium, FPGA | Entraînement et inférence de machine learning, graphismes |
| Calcul haute performance | Hpc | Ajustées pour le HPC fortement couplé | Simulations, dynamique des fluides (CFD) |

Options de processeur : Intel, AMD et **AWS Graviton** (Arm), qui offre souvent un meilleur rapport prix/performance pour les charges Linux compatibles Arm. Les suffixes de lettres indiquent des fonctionnalités : `a` AMD, `g` Graviton, `i` Intel, `d` disque local, `n` mise en réseau améliorée, `e` mémoire ou stockage supplémentaire.

Le **système Nitro** décharge la virtualisation vers du matériel dédié, offrant des performances proches du matériel nu, une mise en réseau améliorée et une optimisation EBS. La **mise en réseau améliorée** (ENA) et **Elastic Fabric Adapter (EFA)** fournissent un débit élevé et une faible latence, et EFA prend en charge le contournement du système d'exploitation pour MPI et le machine learning.

### Instances à capacité extensible (Burstable)

Les instances de la famille T accumulent des crédits CPU lorsqu'elles sont inactives et les dépensent sous charge. Elles conviennent aux charges avec pics et faible moyenne comme le portail. Si les crédits s'épuisent, les performances retombent au niveau de référence (ou, en mode illimité, vous payez le surplus). Une charge constamment sollicitée doit plutôt utiliser M ou C.

### Groupes de placement

Les groupes de placement influencent l'endroit où s'exécutent les instances sur le matériel :

| Stratégie | Effet | Usage |
|---|---|---|
| Cluster | Regroupe les instances à proximité dans une AZ, réseau à faible latence et haut débit | HPC fortement couplé, simulations |
| Spread | Chaque instance sur un matériel distinct, jusqu'à sept par AZ et par groupe | Quelques instances critiques qui ne doivent pas tomber en panne ensemble |
| Partition | Groupes d'instances en partitions sur des racks matériels séparés | Grands magasins distribués tels que Hadoop, Cassandra, Kafka |

Pour la simulation à 64 nœuds, un groupe de placement cluster avec des instances compatibles EFA dans une seule AZ offre la latence la plus faible. Compromis : tous les nœuds partagent une AZ et le matériel, utilisez-le donc pour des tâches pouvant être relancées.

### Adapter les ressources à la demande

Dimensionnez au plus juste à partir de mesures, et non d'estimations. Utilisez les métriques CloudWatch (CPU, mémoire via l'agent, réseau), les recommandations AWS Compute Optimizer et les tests de charge. Une tâche limitée par la mémoire n'accélérera pas avec plus de vCPU. Une tâche limitée par le CPU ne tirera pas parti d'instances optimisées pour la mémoire.

### Mise à l'échelle élastique

Les groupes Auto Scaling, abordés précédemment, ajoutent et retirent de la capacité. Pour les performances, choisissez des métriques qui révèlent la saturation avant que les utilisateurs ne la ressentent : CPU moyen, nombre de requêtes par cible, E/S réseau ou métriques personnalisées telles que la profondeur de file d'attente et la latence. La **mise à l'échelle prédictive** prépare la capacité avant les pics cycliques. Les **groupes tièdes (Warm pools)** raccourcissent le démarrage. Les **groupes d'instances mixtes** diversifient les types d'instances et les pools de capacité pour augmenter les chances d'obtenir de la capacité. AWS Auto Scaling (la fonctionnalité de plans de mise à l'échelle) peut coordonner la mise à l'échelle de plusieurs ressources, et Application Auto Scaling gère ECS, DynamoDB et d'autres services.

### Autres fonctionnalités de performance

- La mise en **veille prolongée (Hibernate)** sauvegarde la RAM sur EBS et reprend rapidement, ce qui est utile pour les applications lentes à démarrer.
- Pour un modèle de résumé de texte, testez les instances **EC2 Inf2**. Leurs puces AWS Inferentia2 accélèrent l’inférence. Comparez la latence à fréquence de requêtes égale.
- Les **hôtes et instances dédiés** répondent à des besoins de licences et de conformité, et non de performance.
- **Nitro Enclaves** isole les traitements sensibles.
- Les **réservations de capacité (Capacity Reservations)** garantissent la capacité dans une AZ.

## Comment cela fonctionne en pratique

Corrigez la configuration du laboratoire de génomique :

1. Analyse en mémoire : passez de `m6i.4xlarge` à une instance `r7i.24xlarge`. Mesurez avec l'agent CloudWatch : l'utilisation mémoire était de 95 % tandis que le CPU était à 20 %, ce qui révèle un goulot d'étranglement mémoire. Vérifiez que les 768 Gio offrent la marge requise pour l'ensemble de données de 600 Go en mémoire.
2. Simulation : créez un groupe de placement cluster et lancez 64 instances `hpc7a` ou `c7gn` avec EFA dans une seule AZ. Utilisez FSx for Lustre pour les données partagées.
3. Portail : utilisez des instances `t4g.medium` (Graviton, capacité extensible) dans un groupe Auto Scaling avec une action planifiée augmentant la capacité minimale à 07h30 et un suivi de cible à 45 % de CPU.
4. Examinez les résultats de Compute Optimizer chaque mois.

```bash
aws ec2 create-placement-group --group-name sim-cluster --strategy cluster
aws ec2 run-instances --image-id ami-0abc1234 --instance-type hpc7a.96xlarge --count 64 \
  --placement GroupName=sim-cluster --network-interfaces DeviceIndex=0,InterfaceType=efa,SubnetId=subnet-0abc1234
```

Vérifiez les détails de l'instance avant le lancement avec :

```bash
aws ec2 describe-instance-types --instance-types r7i.24xlarge --query "InstanceTypes[].[VCpuInfo.DefaultVCpus,MemoryInfo.SizeInMiB]"
```

Mesurez le résultat après toute modification du type d'instance ou de la politique de mise à l'échelle, à l'aide du même test de charge qu'auparavant, afin de vérifier que le gain est réel.

## Pièges courants

- **Choisir uniquement selon le nombre de vCPU.** Les limites de mémoire, de réseau et de stockage déterminent de nombreux résultats.
- **Exécuter des charges stables sur des instances à capacité extensible.** Les crédits s'épuisent.
- **Placement en cluster sans plan de nouvelle tentative.** Une erreur de capacité dans une AZ bloque le lancement. Lancez toutes les instances ensemble et prévoyez une solution de repli.
- **Répartir des nœuds sensibles à la latence entre plusieurs AZ.** La latence et le coût inter-AZ pénalisent les tâches fortement couplées.
- **Ignorer Graviton.** De nombreuses charges Linux s'y exécutent plus vite et à moindre coût après une recompilation ou un changement d'image de base.
- **Métriques mémoire non collectées.** EC2 ne transmet pas la mémoire à CloudWatch par défaut. Installez l'agent.

## Points clés de l'examen

- Sélectionner la famille d'instances selon le goulot d'étranglement de la charge : calcul, mémoire, stockage ou accélérateurs.
- Choisir un type de groupe de placement pour la latence, l'isolation des pannes ou les grands systèmes distribués.
- Utiliser EFA et la mise en réseau améliorée pour le HPC et le machine learning.
- Décider quand les instances à capacité extensible conviennent.
- Choisir des métriques et des politiques de mise à l'échelle adaptées aux schémas de demande.

## Résumé

- Les familles d'instances ciblent les besoins de calcul, mémoire, stockage, accélérateur et HPC. Graviton offre un bon rapport prix/performance.
- Les instances T à capacité extensible conviennent aux charges avec pics et faible moyenne.
- Les groupes de placement cluster, spread et partition contrôlent la latence et les domaines de défaillance.
- Dimensionnez au plus juste à l'aide des métriques et de Compute Optimizer.
- Auto Scaling avec la bonne métrique maintient des performances stables lorsque la demande varie.
- EFA et Nitro fournissent la mise en réseau pour le HPC et le ML.
