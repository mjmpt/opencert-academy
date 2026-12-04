---
id: saa-l-2.2b
exam: saa-c03
lang: fr
title: "Stratégies de reprise après sinistre : RPO, RTO et les quatre modèles de DR"
summary: "Sélectionnez une stratégie de reprise après sinistre à partir des objectifs de temps et de point de reprise, et concevez la sauvegarde et restauration, le pilot light, la veille tiède et l'actif-actif."
---

## Scénario

Un groupe hospitalier exploite son système de planification des patients dans la Région de Francfort. Après un exercice sur table, le conseil d'administration pose trois questions : quelle quantité de données pouvons-nous nous permettre de perdre, combien de temps la planification peut-elle être indisponible et combien coûte chaque niveau de protection ? Le directeur informatique fixe un objectif : ne perdre au maximum que cinq minutes de données et rétablir le service en moins d'une heure. Le plan actuel repose sur une sauvegarde nocturne copiée dans la même Région.

## Ce qu'il faut savoir

### RPO et RTO

L'**objectif de point de reprise (RPO)** est la quantité maximale acceptable de perte de données mesurée en temps. Il détermine la fréquence à laquelle les données doivent être sauvegardées ou répliquées. Un RPO de cinq minutes signifie que la copie la plus récente peut avoir au plus cinq minutes de retard. L'**objectif de temps de reprise (RTO)** est la durée maximale acceptable entre la panne et le rétablissement du service. Il détermine la part de la reprise qui doit être automatisée et la capacité déjà en cours d'exécution. Le RPO et le RTO sont des décisions métier. Des valeurs plus basses coûtent plus cher. Une charge de travail peut avoir des objectifs différents selon ses composants.

Les sinistres incluent les catastrophes naturelles, les pannes majeures d'électricité ou de réseau, les erreurs humaines (un mauvais déploiement ou des données supprimées), les actes malveillants tels que les rançongiciels et les dégradations de service régionales. Les conceptions multi-AZ protègent contre les pannes d'AZ. La reprise après sinistre vers une autre Région protège contre les incidents régionaux. Les sauvegardes immuables protègent contre la suppression et les rançongiciels.

### Les quatre stratégies de DR

Le livre blanc AWS sur la reprise après sinistre décrit quatre modèles, par ordre de coût croissant et de temps de reprise décroissant.

| Stratégie | Ce qui tourne dans la Région de DR | RPO et RTO typiques | Coût |
|---|---|---|---|
| Backup and restore (sauvegarde et restauration) | Rien hormis les sauvegardes (et l'infrastructure en tant que code) | RPO en heures, RTO de 24 heures ou plus | Le plus bas |
| Pilot light | Données répliquées et services centraux tels que les bases de données en cours d'exécution. Serveurs applicatifs arrêtés ou non déployés | RPO en minutes, RTO de quelques dizaines de minutes à quelques heures | Bas |
| Warm standby (veille tiède) | Une copie à échelle réduite mais entièrement fonctionnelle tournant en permanence | RPO en secondes ou minutes, RTO en minutes | Moyen |
| Multi-site active-active (actif-actif) | Capacité complète dans les deux Régions, toutes deux servant du trafic | RPO proche de zéro, RTO proche de zéro | Le plus élevé |

Au moment du basculement, le pilot light doit démarrer (ou mettre à l'échelle) les serveurs applicatifs. Le warm standby n'a qu'à augmenter l'échelle. L'actif-actif n'a qu'à détourner le trafic de la Région défaillante.

### Briques de construction pour la DR

- **Réplication des données** : S3 Cross-Region Replication, réplicas en lecture RDS inter-Régions, Aurora Global Database (délai de réplication typique inférieur à la seconde et basculement régional géré), tables globales DynamoDB (réplication multi-active), copies d'instantanés EBS, réplication EFS, réplication FSx.
- **Sauvegardes** : AWS Backup avec copie inter-Régions et intercompte et un coffre verrouillé.
- **Réplication de serveurs** : **AWS Elastic Disaster Recovery (DRS)** réplique en continu des serveurs (physiques, virtuels ou EC2) vers une zone de transit à faible coût et lance des instances de reprise à la demande, avec un RPO en secondes et un RTO en minutes. Il prend en charge les migrations sur site vers AWS et de Région à Région.
- **Infrastructure en tant que code** : CloudFormation ou Terraform pour recréer l'environnement rapidement. StackSets déploie dans de nombreux comptes et Régions.
- **Gestion du trafic** : routage Route 53 de basculement, pondéré ou par latence avec contrôles d'intégrité. Global Accelerator peut basculer le trafic entre Régions sans attendre les TTL DNS. Route 53 Application Recovery Controller coordonne le basculement.
- **Configuration et secrets** : répliquez les AMI, les paramètres, les secrets (réplicas multi-Régions Secrets Manager) et les clés KMS (clés multi-Régions).

### Choisir une stratégie

Partez du RPO et du RTO, puis vérifiez le coût. Si le RTO est en heures et le RPO d'une journée, la sauvegarde et restauration peut suffire. Si le RPO est en minutes et le RTO inférieur à une heure, le pilot light ou le warm standby avec réplication de base de données convient. Si l'activité ne tolère même pas quelques minutes, utilisez l'actif-actif en acceptant la complexité de la cohérence des données (par exemple tables globales DynamoDB ou Aurora Global Database avec transfert d'écritures). Tenez également compte des **quotas de service** dans la Région de DR : vous devez disposer des quotas et de la capacité, c'est pourquoi certaines équipes utilisent des réservations de capacité à la demande dans la Région de DR.

### Tests

Un plan non testé est un espoir. Effectuez régulièrement des exercices de basculement, testez les restaurations depuis les sauvegardes, mesurez le RTO et le RPO réels, et conservez les procédures dans un endroit qui reste accessible lorsque la Région primaire est indisponible. Automatisez le retour à la normale (failback).

## Comment cela fonctionne en pratique

Pour le groupe hospitalier (RPO 5 minutes, RTO 1 heure), choisissez **pilot light ou warm standby**. Une conception cohérente :

1. Dans la Région primaire (Francfort), conservez l'architecture sur trois AZ.
2. Dans une deuxième Région (Irlande), créez un cluster secondaire Aurora Global Database, une réplique du compartiment S3 avec CRR, une copie des AMI et la pile définie avec CloudFormation.
3. Maintenez un warm standby minimal : une petite instance applicative et l'ALB en Irlande, avec le groupe Auto Scaling à un minimum de 1 et un modèle de lancement prêt.
4. Créez un enregistrement de basculement Route 53 avec un contrôle d'intégrité sur l'ALB primaire, et une procédure pour promouvoir la base de données.
5. En cas de panne : promouvez le cluster Aurora secondaire, passez l'ASG à la taille de production (augmentez le minimum) et laissez Route 53 acheminer le trafic vers l'Irlande.

```bash
# promote the Aurora secondary Region during a disaster
aws rds failover-global-cluster --global-cluster-identifier scheduling-global \
  --target-db-cluster-identifier arn:aws:rds:eu-west-1:111122223333:cluster:scheduling-ie \
  --allow-data-loss

# scale up the standby application tier
aws autoscaling update-auto-scaling-group --auto-scaling-group-name sched-ie \
  --min-size 6 --desired-capacity 6
```

Copiez également les sauvegardes vers un coffre verrouillé dans un compte distinct, car la réplication copie les erreurs et les rançongiciels aussi fidèlement que les données saines. Organisez un game day chaque trimestre et consignez le RTO mesuré.

## Pièges courants

- **Traiter la réplication comme une sauvegarde.** Un enregistrement supprimé ou chiffré est répliqué lui aussi. Conservez des sauvegardes à un instant donné.
- **Négliger les quotas dans la Région de DR.** Vous ne pouvez pas lancer 200 instances si le quota est de 20.
- **Dépendre d'étapes manuelles dans la console lors d'un sinistre.** Automatisez et testez les procédures.
- **Choisir l'actif-actif sans stratégie de données.** Les écritures conflictuelles nécessitent des règles claires.
- **Fixer le RPO et le RTO au hasard.** Obtenez-les auprès du métier avec les arbitrages de coût.
- **Oublier les dépendances.** Le DNS, l'identité, les secrets et les certificats doivent également exister dans la Région de DR.

## Points clés de l'examen

- Déterminez quelle stratégie de DR correspond à un RPO, un RTO et un budget donnés.
- Reconnaissez les services de chaque modèle : AWS Backup, Elastic Disaster Recovery, Aurora Global Database, tables globales DynamoDB, S3 CRR, Route 53.
- Distinguez sauvegarde, réplication et haute disponibilité.
- Planifiez les quotas, la capacité et les tests dans la Région de reprise.
- Retenez que le pilot light maintient les données et services centraux actifs, tandis que le warm standby maintient une copie complète à échelle réduite.

## Résumé

- Le RPO mesure la perte de données tolérable. Le RTO mesure le temps d'indisponibilité tolérable.
- Les quatre modèles sont la sauvegarde et restauration, le pilot light, le warm standby et l'actif-actif.
- Un RPO et un RTO plus bas exigent une réplication plus continue et davantage de capacité active, et coûtent plus cher.
- Elastic Disaster Recovery réplique les serveurs en continu pour une reprise rapide.
- Les sauvegardes dans un compte et une Région distincts protègent contre la suppression et les rançongiciels.
- Testez régulièrement le basculement et le retour arrière.
