---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: fr
title: "Couche de données résiliente : RDS Multi-AZ, Aurora, DynamoDB, durabilité S3 et RDS Proxy"
summary: "Choisissez les options de protection des données et de basculement, puis vérifiez que l'application se reconnecte et protège les commandes validées."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Les commandes sont restées hors ligne après le redémarrage de la base
Un détaillant possède une couche web sans état et une seule base RDS for MySQL. Pendant la maintenance, la base redémarre. Les serveurs web ouvrent des connexions simultanément et le paiement reste indisponible pendant 20 minutes. L'équipe doit raccourcir la reprise après panne d'instance tout en préservant les commandes validées et prouver qu'une restauration ultérieure corrige une mise à jour massive erronée.
:::

## Attribuez une exigence de reprise à chaque magasin de données

Une ligne de commande représente une transaction devant survivre à la panne d'un hôte de base de données. Une session peut avoir une autre exigence si le client peut se reconnecter. Un objet facture requiert une conservation durable et un moyen de retrouver une version antérieure après écrasement. Commencez par une attente distincte de perte et de reprise pour chaque élément afin de comparer la politique de stockage au comportement attendu.

La durabilité porte sur la survie des octets stockés. La disponibilité porte sur la réussite d'une requête au moment où elle est effectuée. Amazon S3 Standard est conçu pour 99,999999999 pour cent de durabilité et 99,99 pour cent de disponibilité par an. S3 Standard supporte la perte d'une AZ entière. S3 One Zone-IA stocke de façon redondante dans une seule AZ et convient aux données recréables. Pour l'historique des factures, choisissez une classe répondant à l'exigence AZ et activez S3 Versioning si vous devez retrouver d'anciennes versions. Testez comment un opérateur localise et restaure une version antérieure.

Une instance EC2 avec un volume EBS mono-AZ reste soumise à la limite AZ de ce volume. Un instantané fournit un point de reprise pour créer un autre volume sans rejouer les commandes postérieures. Les volumes Multi-AZ compatibles gp3 et io2 peuvent répliquer de façon synchrone vers une AZ de secours. Le [guide des volumes EBS Multi-AZ](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) explique comment basculer le volume, le monter sur une instance de secours et redémarrer l'application. La réplique de secours n'est ni lisible ni inscriptible avant basculement. Pour des fichiers partagés actifs entre AZ, évaluez Regional Amazon EFS ou un déploiement Multi-AZ Amazon FSx adapté au protocole.

## Sélectionnez la disposition de la base et l'endpoint

Un déploiement d'instance RDS Multi-AZ possède une instance de secours synchrone dans une autre AZ. RDS peut basculer vers elle. Les lectures applicatives utilisent l'instance principale car la secours est dédiée au basculement. S'il faut servir des lectures depuis les instances de secours, un cluster RDS Multi-AZ compatible offre un nœud d'écriture et deux nœuds de secours lisibles dans trois AZ. Vérifiez moteur, version et Région avant ce choix. Un réplica en lecture asynchrone est une autre option pour délester les lectures, avec son propre délai et sa promotion.

Aurora réplique le volume de cluster sur des nœuds de stockage dans plusieurs AZ même avec une seule instance DB. Pour le basculement calcul, placez un Aurora Replica dans une autre AZ que le nœud d'écriture. Aurora promeut un réplica existant ; sans réplica, la création d'une instance de remplacement prend plus longtemps. Utilisez l'endpoint de cluster pour les écritures de commandes afin de vous reconnecter au nouveau nœud d'écriture avec la même adresse. Utilisez l'endpoint lecteur pour les rapports tolérant un décalage. Il répartit les connexions : un client gardant une connexion persistante ne doit pas attendre que chaque requête change de réplica.

Aurora Global Database ajoute des Régions secondaires pour les lectures et la reprise après sinistre. La réplication depuis la Région principale est asynchrone. Une bascule planifiée (switchover) et un basculement non planifié sont distincts. Lors d'un exercice, mesurez la dernière transaction récupérée et le délai de reprise des écritures dans la Région choisie.

## Inspectez la configuration de connexion avant le test de basculement

Le [guide des endpoints Aurora](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing) montre comment récupérer les attributs d'endpoint avec `describe-db-clusters`. Cette version en lecture seule limite l'inspection à un cluster sandbox et sélectionne ses endpoints et membres. Remplacez `orders-training` et la Région.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

Notez le membre marqué writer et les endpoints avant l'exercice. Après un basculement approuvé en sandbox, réinspectez la sortie. Vérifiez que le membre sélectionné détient le rôle writer et que l'application utilise toujours l'endpoint de cluster ou son proxy prévu. Notez quelle instance et quelle AZ hébergeaient chaque membre. La seule liste des membres ne prouve ni le placement sur AZ distinctes ni la reprise du paiement client.

RDS Proxy regroupe et réutilise les connexions. Cela évite qu'une rafale de connexions courtes sature la base et réduit la perturbation lors d'un changement de nœud d'écriture. Certains comportements applicatifs épinglent (pinning) une session client à une connexion. Mesurez le nombre de connexions et le pinning avec le vrai pilote avant de supposer qu'un petit pool suffit. Une transaction interrompue peut encore renvoyer une erreur : si son issue est incertaine, recherchez l'ID stable de soumission client avant de réessayer et gardez une contrainte unique en base.

Si un paiement perd sa connexion avant l'accusé de commit, une nouvelle tentative avec le même ID vérifie si la commande existe déjà. Utilisez l'endpoint d'écriture pour ce contrôle afin d'éviter le retard d'un réplica de rapport. Instrumentez séparément l'acquisition de connexion et l'exécution transactionnelle pour distinguer contention de pool, promotion et requête lourde.

## Séparez basculement, réplication et restauration ponctuelle

Pour des sessions DynamoDB multi-Régions, choisissez le mode de cohérence des global tables à la création. Multi-Region eventual consistency (MREC) réplique de façon asynchrone avec résolution last-writer-wins. Multi-Region strong consistency (MRSC) est une option distincte avec ses exigences de réplicas et Régions. Vérifiez les Régions prises en charge et la compatibilité avec le budget de latence. Une table mono-Région peut toujours utiliser DynamoDB point-in-time recovery (PITR) de 1 à 35 jours. Lors d'une restauration vers une nouvelle table, testez son raccordement et ses paramètres avant de servir le trafic.

Une mauvaise mise à jour SQL se reflète presque immédiatement sur les copies redondantes. Répétez la restauration à un instant antérieur à une mise à jour erronée sur une base isolée et comparez un échantillon d'ID et totaux. Lors du test de basculement distinct, notez l'heure de la dernière commande confirmée, de la première reconnexion, de la première écriture réussie après panne et du nombre de doublons.

:::exam-lens Choisissez le mécanisme adapté à la panne décrite
Utilisez une instance de secours pour le basculement automatique, un réplica lisible ou endpoint lecteur pour la lecture et un point de reprise pour la perte logique. Ajoutez RDS Proxy si la pression des connexions participe à la panne. Demandez si la résilience visée couvre des AZ ou des Régions entières avant de choisir le mode de base.
:::
