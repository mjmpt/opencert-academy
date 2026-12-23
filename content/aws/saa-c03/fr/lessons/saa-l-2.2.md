---
id: saa-l-2.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: fr
title: "Bases de la haute disponibilité : Régions, zones de disponibilité, Route 53 et suppression des points de défaillance uniques"
summary: "Concevez des architectures résistant aux pannes de composants et de zones de disponibilité avec plusieurs AZ, équilibrage de charge, contrôles de santé et routage Route 53."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_fault_isolation_multiaz_region_system.html
    title: "REL10-BP01 Deploy the workload to multiple locations"
    checked: 2026-12-23
    expect: ["availability zones", "multiple locations"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups"
    checked: 2026-12-23
    expect: ["fails open", "target.responsecodemismatch"]
  - url: https://docs.aws.amazon.com/Route53/latest/APIReference/API_AliasTarget.html
    title: "Route 53 AliasTarget API reference"
    checked: 2026-12-23
    expect: ["evaluatetargethealth", "target groups"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/routing-policy.html
    title: "Choosing a routing policy"
    checked: 2026-12-23
    expect: ["latency", "weighted", "geolocation"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/health-checks-how-route-53-chooses-records.html
    title: "How Amazon Route 53 chooses records when health checking is configured"
    checked: 2026-12-23
    expect: ["evaluate target health", "secondary record"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "AWS CLI reference: elbv2 describe-target-health"
    checked: 2026-12-23
    expect: ["--target-group-arn", "targethealthdescriptions"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un portail de sinistres a perdu sa seule zone de disponibilité
Un assureur exécute son portail et sa base MySQL sur une seule instance EC2. Un incident électrique met le portail hors ligne pendant cinq heures. Le ticket demande de permettre aux clients de continuer à soumettre des sinistres si une seule zone de disponibilité échoue. L'entreprise vise 99,95 pour cent de disponibilité annuelle. Les gestionnaires doivent aussi savoir clairement si un sinistre envoyé au moment d'une panne a été enregistré.
:::

## Suivez le sinistre du navigateur au stockage durable

Une Région contient plusieurs zones de disponibilité (AZ). Une instance EC2 et un volume EBS mono-AZ résident chacun dans une seule AZ. Un sous-réseau appartient à une seule AZ : choisir deux sous-réseaux de la même AZ donne seulement deux plages réseau dans la même frontière de panne. Un Application Load Balancer (ALB) et un groupe EC2 Auto Scaling peuvent couvrir des sous-réseaux dans différentes AZ. Côté données, un déploiement RDS Multi-AZ fournit une instance de secours dans une autre AZ. Utilisez l'endpoint de la base plutôt que l'adresse actuelle de l'instance. Placez les téléversements dans une classe S3 stockant les données de façon redondante entre AZ. Pour un service auto-géré s'appuyant sur du stockage bloc, EBS propose aussi des volumes Multi-AZ sur configurations compatibles. Planifiez la reprise calcul et applicative séparément du basculement de volume.

Le portail doit survivre au niveau d'un sinistre, incluant le téléversement d'un document et l'enregistrement correspondant en base. Un client perdant la réponse HTTP après validation peut réessayer. Un ID de soumission généré côté client permet à l'application de retrouver la première tentative au lieu de créer un doublon. L'état de session doit aussi survivre au changement de cible. Si un navigateur se reconnecte sur une autre instance, celle-ci doit retrouver la session dans un stockage partagé ou la valider à partir de la requête client.

Cherchez les dépendances hors du chemin évident navigateur vers base. Le portail peut devoir joindre un service externe de vérification d'adresse. Avec des NAT gateways publics zonaux, donnez à chaque AZ sa propre passerelle et une route locale. Sinon, si le Regional NAT gateway convient, un seul ID de passerelle régionale peut fournir une sortie multi-AZ. En mode automatique, la passerelle s'étend aux AZ contenant des charges de travail. Le [guide utilisateur VPC](https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html) explique les deux modes et leurs routages. Testez les appels sortants depuis chaque sous-réseau survivant en tenant compte d'éventuelles listes d'adresses autorisées.

## Réservez la capacité avant la panne

Supposons que les tests montrent un pic de 180 requêtes par seconde et une capacité sûre de 90 requêtes par seconde par AZ sur trois AZ. La flotte porte normalement 60 requêtes par seconde par AZ. Si une AZ tombe, les deux AZ saines gèrent 90 chacune. Cela couvre exactement le pic selon ces hypothèses. Ajoutez une marge pour le trafic inégal, un déploiement simultané et la contention des connexions base de données. Visez à continuer à servir depuis la capacité saine existante pendant l'arrêt de l'AZ affectée. Lancer une nouvelle instance peut prendre plus longtemps que tolérable.

À 99,95 pour cent de disponibilité annuelle, le budget illustratif est d'environ 4 heures et 23 minutes sur 365 jours. L'incident de cinq heures le dépasse déjà. Un calcul approximatif pour des dépendances indépendantes en série (99,99 pour cent web et 99,95 pour cent base) donne environ 99,94 pour cent au total. Cela montre pourquoi améliorer une couche rarement en panne apporte peu si la reprise la plus lente est la base de données. Un accord de niveau de service se mesure selon ses propres termes. Suivez l'objectif en comptant les transactions réussies depuis une sonde externe et la télémétrie de production.

:::predict Une flotte sur trois AZ exige 180 requêtes/s en pic. Chaque AZ supporte 75. Peut-elle perdre une AZ en pic ?
Les deux AZ survivantes supportent au total 150 requêtes par seconde. Augmentez la capacité préprovisionnée par AZ, réduisez la charge de pointe ou prévoyez un mode dégradé ramenant la demande dans la capacité.
:::

## Inspectez le groupe cible pendant le changement

Adaptez le premier [exemple target-health d'AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html#examples) pour un listener de sinistres en sandbox. La commande est en lecture seule. Remplacez l'ARN du groupe cible et utilisez sa Région. Le numéro de compte et les identifiants sont illustratifs.

```bash
target_group_arn='arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/claims-training/73e2d6bc24d8a067'
aws elbv2 describe-target-health --region eu-west-1 \
  --target-group-arn "$target_group_arn" \
  --query 'TargetHealthDescriptions[].{Target:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

La sortie simulée ci-dessous projette l'ID de cible, l'état et la raison selon le schéma de réponse. Les cibles saines n'ont pas de code de raison. La seconde cible a renvoyé un code hors du sélecteur de succès configuré.

```json
[
  {"Target": "i-0123456789abcdef0", "State": "healthy", "Reason": null},
  {"Target": "i-0fedcba9876543210", "State": "unhealthy", "Reason": "Target.ResponseCodeMismatch"}
]
```

Si toutes les nouvelles cibles renvoient une redirection sur le chemin de santé, vérifiez port, chemin et codes acceptés. Confirmez que ce chemin teste réellement la disponibilité. Sondez séparément la transaction complète afin qu'une panne de base reste visible. Si toutes les cibles d'un groupe sont défaillantes sur toutes les AZ activées, ALB peut passer en fail open et continuer de les router. Voir des requêtes atteindre une cible malsaine pendant une panne globale est donc possible. Diagnostiquez les codes de réponse plutôt que d'élargir le sélecteur pour obtenir un tableau vert.

## Choisissez une décision DNS pour chaque endpoint

Les contrôles de cible déterminent si un ALB envoie une requête à un backend précis. Route 53 sélectionne une réponse DNS. Quand un alias Route 53 pointe vers un ALB avec `EvaluateTargetHealth`, chaque groupe cible associé contenant des cibles enregistrées doit avoir une cible saine, et un groupe associé sans cible est considéré malsain. Avant d'attacher un groupe pendant un déploiement, examinez l'impact sur l'alias d'un groupe vide. Pour une paire de basculement, conservez un secondaire sain et testez sa santé séparément des cibles individuelles de l'ALB.

Un résolveur récursif peut encore renvoyer une réponse mise en cache après changement de choix Route 53. L'application doit aussi gérer les nouvelles tentatives et connexions existantes. Mesurez depuis un client utilisant son résolveur normal et avec une nouvelle requête DNS. Un endpoint de maintenance doit indiquer si les sinistres peuvent être acceptés. Une page saine réduit la confusion durant une panne régionale, tandis que l'objectif de soumission exige une pile de reprise fonctionnelle.

| Exigence DNS | Politique Route 53 | Décision opérationnelle |
|---|---|---|
| Utiliser un endpoint de secours si le principal est malsain | Failover | Vérifiez le comportement en panne principale, y compris si le secondaire échoue aussi |
| Déplacer une part des réponses DNS durant un changement | Weighted | Confirmez les taux réels car le cache DNS sépare poids et volume |
| Préférer la Région de plus faible latence pour l'utilisateur | Latency | Déployez des piles prêtes dans les Régions candidates |
| Diriger les utilisateurs selon leur position géographique | Geolocation | Prévoyez un enregistrement par défaut pour les lieux sans correspondance |

## Exécutez le test d'acceptation mono-AZ

Utilisez un exercice approuvé en environnement isolé pour retirer du service les cibles applicatives d'une AZ. Consignez cibles saines par AZ, taux de succès des sinistres, temps de reprise et identifiants des tests. Comparez résultats de téléversement et base de données pour chaque sinistre accepté. Incluez un appel sortant de vérification afin de déceler une dépendance de routage oubliée. Restaurez ensuite l'AZ et confirmez le retour de la capacité saine avant la panne suivante. La reprise régionale exige un exercice distinct.

:::exam-lens Adaptez la frontière de déploiement à la panne
Plusieurs instances dans une AZ améliorent la redondance d'instance. Survivre à la perte d'une AZ exige une capacité prête et un chemin de données survivant dans une autre AZ. La santé ALB contrôle la sélection de cible tandis que la santé Route 53 contrôle la sélection DNS. Choisissez la politique et le mécanisme correspondant à la panne décrite.
:::
