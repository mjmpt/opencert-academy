---
id: saa-l-3.1
exam: saa-c03
lang: fr
title: "Stockage bloc et fichier haute performance : EBS, instance store, EFS et FSx"
summary: "Adaptez le stockage bloc et fichier aux besoins de performance : types de volumes EBS, instance store, modes de débit EFS et gamme FSx."
---

## Scénario

Une société d'analyse financière exécute une base de données PostgreSQL sur EC2 qui nécessite des E/S disque stables à très faible latence. Ses tâches par lots écrivent de gros fichiers journaux de manière séquentielle. Vingt serveurs d'applications répartis dans trois AZ ont besoin d'un répertoire partagé pour les rapports, et une équipe Windows a besoin d'un partage de fichiers SMB avec des autorisations Active Directory. Une réponse unique « disque rapide » ne couvre pas ces quatre besoins, et vous devez choisir un type de stockage pour chacun.

## Ce qu'il faut savoir

### Caractéristiques qui orientent le choix

Les performances de stockage comportent plusieurs dimensions : les **IOPS** (opérations par seconde, importantes pour les petites lectures et écritures aléatoires comme les bases de données), le **débit** (Mo/s, important pour les grands transferts séquentiels comme les journaux et l'analytique), la **latence** (temps par opération) et l'**évolutivité** (volume maximal et nombre de clients). Le mode d'accès compte également : bloc (un hôte, volume brut), fichier (partagé, sémantique POSIX ou SMB) et objet (HTTP, abordé dans la leçon suivante).

### Amazon EBS

EBS fournit du stockage bloc pour EC2. Les volumes mono-AZ répliquent les données dans une même AZ. Les volumes gp3 et io2 Multi-AZ pris en charge répliquent les données de façon synchrone dans une AZ de secours. La réplique de secours ne peut être utilisée qu'après le basculement. Les instantanés fournissent des points de reprise.

| Type | Support | Point fort | Usage |
|---|---|---|---|
| gp3 | SSD | Base de 3 000 IOPS et 125 Mio/s. Jusqu'à 80 000 IOPS et 2 000 Mio/s avec la taille et la configuration requises dans les Régions AWS. Outposts a ses propres limites. | Par défaut pour la plupart des charges de travail, volumes de démarrage |
| gp2 | SSD | IOPS liés à la taille (crédits de rafale), plus ancien | Hérité, migrer vers gp3 |
| io2 Block Express | SSD | Tous les volumes io2 utilisent Block Express. Jusqu'à 256 000 IOPS et 4 000 Mio/s sur les instances Nitro compatibles selon la configuration. | Bases de données critiques avec IOPS soutenues |
| io1 | SSD | IOPS provisionnées, plus ancien | Hérité |
| st1 | HDD | Optimisé pour le débit à faible coût | Big data, traitement de journaux, séquentiel |
| sc1 | HDD | HDD froid au coût le plus bas | Accès peu fréquent, gros volumes séquentiels |

Règles pratiques : choisissez gp3 sauf si vous pouvez démontrer un besoin supérieur au maximum d'IOPS de gp3 ou pour Multi-Attach, auquel cas choisissez io2. Choisissez st1 pour les charges séquentielles en continu, et sc1 uniquement pour les données froides. Les volumes HDD ne peuvent pas servir de volumes de démarrage. Les performances sont également plafonnées par l'**instance** : une instance EC2 possède ses propres limites de bande passante et d'IOPS EBS, donc un volume rapide sur une petite instance est gaspillé. Les instances **optimisées pour EBS** offrent une bande passante dédiée. Vous pouvez modifier le type, la taille et les IOPS d'un volume à chaud (Elastic Volumes). **Multi-Attach** sur io1 et io2 permet à plusieurs instances Nitro dans la même AZ d'attacher un même volume pour les applications en cluster. Les instantanés sont incrémentiels, et **Fast Snapshot Restore** supprime la latence de premier accès lors de la création de volumes à partir d'instantanés.

### EC2 instance store

Le stockage d'instance (instance store) est un disque physiquement attaché à l'hôte. Il offre des IOPS et un débit très élevés sans coût supplémentaire (SSD NVMe sur les instances optimisées pour le stockage), mais les données sont **éphémères** : elles sont perdues si l'instance s'arrête, hiberne ou si le matériel tombe en panne. Utilisez-le pour les caches, les tampons, l'espace de travail temporaire et les magasins de données répliqués tels que Cassandra ou Kafka où l'application tolère la perte d'un nœud. Ne l'utilisez jamais comme unique copie de données importantes.

### Amazon EFS

Amazon EFS est un système de fichiers NFS géré et élastique pour Linux, partagé par des milliers de clients entre AZ. Il grandit et rétrécit automatiquement. Choix clés :

- **Modes de débit** : **Elastic** (adapte automatiquement le débit à la charge de travail, option recommandée par défaut pour les schémas imprévisibles ou en pics), **Provisioned** (vous définissez le débit indépendamment de la taille) et **Bursting** (le débit varie avec la taille des données stockées).
- **Mode de performance** : General Purpose (latence la plus faible, recommandé) et Max I/O pour les charges hautement parallèles, dans les configurations plus anciennes.
- **Classes de stockage** : Standard, Standard-IA, Archive et variantes One Zone, avec gestion du cycle de vie pour déplacer les fichiers froids.
- Montez avec l'assistant de montage `efs` sur TLS, avec des cibles de montage dans chaque AZ et des groupes de sécurité.

EFS fonctionne avec EC2, les conteneurs sur ECS et EKS, et Lambda. Il présente une latence par opération plus élevée qu'EBS ; un moteur de base de données sur EFS est donc généralement un mauvais choix.

### Amazon FSx

FSx fournit des systèmes de fichiers entièrement gérés reposant sur des technologies reconnues :

| Service | Protocole et fonctionnalité | Choisir quand |
|---|---|---|
| FSx for Windows File Server | SMB, Active Directory, DFS, ACL Windows, Multi-AZ | Applications Windows, partages utilisateurs, stockage partagé SQL Server |
| FSx for Lustre | Système de fichiers parallèle, latence inférieure à la milliseconde, centaines de Go/s de débit, lien avec S3 | HPC, apprentissage automatique, rendu multimédia |
| FSx for NetApp ONTAP | NFS, SMB, iSCSI, instantanés, clonage, hiérarchisation | Migration de charges NetApp, multiprotocole |
| FSx for OpenZFS | NFS, instantanés, clonage, faible latence | Migration de serveurs de fichiers ZFS ou Linux |

### Choix de la solution

| Exigence | Choix |
|---|---|
| Volume de démarrage, base de données générale | EBS gp3 |
| IOPS soutenues maximales, base de données critique | EBS io2 |
| Grand débit séquentiel à faible coût | EBS st1 |
| Espace temporaire très rapide | Instance store |
| Système de fichiers Linux partagé entre AZ | EFS |
| SMB Windows avec AD | FSx for Windows File Server |
| Espace de travail HPC lié à S3 | FSx for Lustre |
| NFS, SMB et iSCSI mixtes depuis NetApp | FSx for ONTAP |

## Comment cela fonctionne en pratique

Pour la société d'analyse :

1. Placez les données PostgreSQL sur un volume io2 dimensionné pour l'ensemble de travail, avec 20 000 IOPS provisionnées, sur une instance optimisée pour EBS dont les limites EBS sont supérieures à ce nombre. Placez le WAL sur un volume gp3 distinct.
2. Placez les journaux de traitement par lots sur un volume st1 attaché à l'instance de traitement, car les écritures sont volumineuses et séquentielles.
3. Créez un système de fichiers EFS avec débit Elastic et des cibles de montage dans trois AZ. Montez-le sur les 20 serveurs pour les rapports partagés.
4. Créez un système de fichiers FSx for Windows File Server Multi-AZ joint à l'Active Directory de l'entreprise pour le partage SMB.
5. Utilisez l'instance store sur les nœuds de cache pour les résultats de requêtes temporaires et reconstruisez-le depuis la base de données en cas de panne.

```bash
aws ec2 create-volume --availability-zone eu-west-1a --volume-type io2 --size 500 --iops 20000 --encrypted
aws ec2 modify-volume --volume-id vol-0abc1234 --volume-type gp3 --iops 6000 --throughput 250
sudo mount -t efs -o tls fs-0123456789abcdef0:/ /mnt/reports
```

Effectuez des tests de performance avec un outil tel que `fio` qui correspond à la taille de bloc et à la profondeur de file d'attente de l'application, et surveillez les métriques CloudWatch `VolumeQueueLength` et `BurstBalance` (gp2 et HDD) pour détecter la saturation.

## Pièges courants

- **Acheter des IOPS que l'instance ne peut pas fournir.** Vérifiez les limites EBS de l'instance.
- **Utiliser EFS pour une base de données transactionnelle.** La latence par opération est trop élevée.
- **Placer des données importantes sur instance store.** Elles disparaissent avec l'instance.
- **Utiliser des disques HDD pour des E/S aléatoires.** st1 et sc1 sont conçus pour le débit séquentiel.
- **Rester sur gp2 par habitude.** gp3 est généralement moins cher et plus prévisible.
- **Planifier le basculement de l'application.** Pour un volume EBS Multi-AZ, vérifiez l'instance, le système de fichiers et le démarrage de l'application dans l'AZ de secours. Pour un partage de fichiers simultané entre AZ, évaluez EFS ou FSx.

## Points clés de l'examen

- Choisir le type de volume EBS selon les besoins en IOPS, débit, latence et coût.
- Identifier quand instance store, EFS, FSx for Windows ou FSx for Lustre convient.
- Connaître les limites d'EBS attaché à une seule AZ et les plafonds de performance des instances.
- Choisir le mode de débit EFS pour les charges avec pics (Elastic).
- Identifier le stockage capable d'évoluer pour répondre aux besoins futurs.

## Résumé

- gp3 est le SSD par défaut, io2 répond aux besoins élevés et soutenus d'IOPS, st1 et sc1 aux données séquentielles et froides.
- Instance store est rapide mais éphémère.
- EFS est un système NFS partagé et élastique. FSx couvre les besoins Windows, Lustre, ONTAP et OpenZFS.
- Les limites de l'instance plafonnent les performances EBS.
- Utilisez EFS ou FSx pour le partage simultané de fichiers entre AZ.
- Adaptez le stockage au schéma d'accès, puis mesurez.
