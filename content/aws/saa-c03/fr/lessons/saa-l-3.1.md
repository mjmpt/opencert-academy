---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: fr
title: "Stockage bloc et fichier haute performance : EBS, instance store, EFS et FSx"
summary: "Séparez les exigences d'IOPS, de débit, de latence, de partage et de panne avant de choisir un stockage bloc ou fichier."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief L'équipe a quatre demandes de stockage distinctes
Une société d'analytique exécute PostgreSQL sur EC2. Ses petites écritures aléatoires exigent une latence stable en pointe. Des traitements par lots nécessitent du débit pour de gros fichiers séquentiels. Des serveurs Linux répartis sur plusieurs AZ doivent monter un même répertoire de rapports. Une équipe Windows exige un accès SMB contrôlé par Active Directory. La demande d'achat regroupe les quatre sous le terme stockage rapide. Le ticket de changement exige une cible distincte de performance et d'accès pour chacune.
:::

## Définissez l'unité de performance et le modèle de partage

Les IOPS comptent les opérations par seconde. Le débit mesure les octets par seconde. La latence mesure la durée d'une opération. Si une application émet 18 000 opérations par seconde de 16 KiB en moyenne, la bande passante approche 281 MiB/s dans cette charge simplifiée. Vérifiez les deux valeurs car atteindre une limite réduit le nombre d'opérations accomplies. Pour une autre taille de requête, le même nombre d'opérations déplace plus ou moins de données. Mesurez le ratio lecture/écriture, la profondeur de file et la latence par centile.

Un périphérique bloc présente un volume à un système d'exploitation. Un service de fichiers expose une arborescence partagée via NFS ou SMB. Déterminez si plusieurs machines doivent lire et écrire simultanément un même répertoire. Attacher un volume bloc ne crée pas de sémantique de fichiers partagés. Même un système en cluster prenant en charge un bloc partagé exige une coordination adaptée.

| Charge de travail | Candidat | Ce que l'équipe doit tester |
|---|---|---|
| Disque système EC2 ou bloc général | EBS gp3 | Limites d'IOPS et de débit du volume et de l'instance |
| E/S transactionnelles soutenues à faible latence | EBS io2 Block Express sur instance compatible | Latence d'écriture et débit à la profondeur de file testée |
| Gros fichiers séquentiels sur EBS | EBS st1 si le profil convient | Performance sur tout le traitement, solde de rafale inclus |
| Espace temporaire régénérable | EC2 instance store | Temps de reconstruction et comportement à la perte du nœud |
| Accès concurrent Linux entre AZ | Regional Amazon EFS | Montage NFS, latence des opérations et mode de débit |
| Utilisateurs Windows avec annuaire | Amazon FSx for Windows File Server | Chemin SMB, permissions Active Directory et disponibilité |
| Calcul distribué Lustre intégré à S3 | Amazon FSx for Lustre | Débit en calcul parallèle et persistance des sorties |

## Comparez les réglages EBS aux limites réelles d'instance

La [référence EBS gp3](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html) indique 3 000 IOPS et 125 MiB/s de base. Les maxima actuels par Région AWS atteignent 80 000 IOPS et 2 000 MiB/s avec une taille suffisante et les ratios requis. AWS Outposts a ses propres limites. Relever la performance provisionnée est indépendant de l'agrandissement du disque logique, dans ces limites. À 500 IOPS par GiB, atteindre 80 000 IOPS exige au moins 160 GiB.

AWS documente que tous les volumes io2, y compris les anciens, utilisent l'architecture Block Express. Sur instances Nitro compatibles, io2 atteint jusqu'à 256 000 IOPS et 4 000 MiB/s sous les conditions documentées. Le [tableau des types de volumes EBS](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html) distingue aussi les anciennes limites gp2 et io1. Intégrez les plafonds de l'instance dans la conception : provisionner plus de volume ne dépasse jamais la limite EBS de l'instance. Testez ensemble la base et les volumes voisins partageant la bande passante.

Un volume mono-AZ stocke ses données de manière redondante dans son AZ. Là où pris en charge, les volumes Multi-AZ gp3 et io2 répliquent de façon synchrone vers une AZ de secours distincte. La réplique n'est ni lisible ni inscriptible avant basculement. Préparez et répétez la reprise applicative et d'instance dans l'AZ de secours. Mesurez la latence d'écriture de la copie inter-AZ et utilisez des instantanés pour les pertes logiques.

## Inspectez la configuration EBS utilisée lors du test

Les [exemples describe-volumes d'AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples) montrent comment sélectionner des volumes et projeter les champs. Cette version en lecture seule utilise l'ID de volume pour lire IOPS provisionnés, débit et zone. Remplacez l'ID et la Région d'exemple.

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

Cette configuration gp3 simulée est volontairement sous-dimensionnée : si l'application demande 18 000 IOPS et environ 281 MiB/s, la charge dépasse les deux valeurs provisionnées.

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

Avant de payer pour io2, comparez un gp3 bien dimensionné et io2 avec le même test représentatif. Vérifiez latence et débit sur un volume jetable avec le vrai ratio lecture/écriture. Conservez latence par centile, opérations, bande passante et type d'instance, puis ajoutez un test avec les autres volumes actifs pour observer la contention d'instance.

Pour un lot lisant de gros blocs, mesurez le débit sur toute la durée plutôt que sur la meilleure minute. Pour lire 1 024 GiB en une heure, il faut environ 291 MiB/s moyens en lecture seule. Ajoutez l'écriture si la route est partagée et gardez du temps pour le traitement applicatif. Comparez le résultat après préchauffage du cache et sur un jeu assez vaste pour révéler le stockage plus lent.

## Vérifiez le chemin de fichiers et le comportement en panne

Pour le répertoire Linux, placez une cible de montage Regional Amazon EFS dans chaque AZ cliente. Choisissez le débit Elastic lorsque l'activité varie, ou évaluez Provisioned ou Bursting selon votre profil. Montez le répertoire depuis deux sous-réseaux distincts et vérifiez lecture/écriture avec l'identité applicative. Pour Windows et Active Directory, testez l'accès SMB prévu avec FSx for Windows File Server. Vérifiez aussi l’écriture et la lecture du même rapport avec l’identité de l’application, depuis chacun des deux sous-réseaux.

Notez le temps d'ouverture d'un rapport et celui de lecture de son contenu. Un gros transfert mesure le débit, tandis que l'ouverture de nombreux petits rapports sollicite les métadonnées.

Instance store est un bloc temporaire attaché à l'hôte, utile pour un espace de travail régénérable. Une copie programmée en fin de traitement ne suffit pas si le nœud disparaît avant et que l'état intermédiaire est requis : utilisez des points de contrôle durables. Pour un calcul distribué exigeant un système parallèle haut débit lié à S3, évaluez FSx for Lustre avec le nombre prévu de clients. Simulez la perte d’un nœud après un point de contrôle. Mesurez le temps de reprise et vérifiez que le résultat attendu se retrouve dans le stockage durable.

:::exam-lens Adaptez E/S et modèle d'accès au type de stockage
Vérifiez IOPS, débit et latence indépendamment sur le volume et sur l'instance. Utilisez un stockage bloc pour un périphérique bloc et EFS ou FSx adapté lorsque les clients partagent des fichiers simultanément. Vérifiez la résilience AZ séparément de l'accès concurrent et de la restauration ponctuelle.
:::
