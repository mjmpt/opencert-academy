---
id: saa-l-4.1
exam: saa-c03
lang: fr
title: "Stockage optimisé pour les coûts : classes de stockage S3, politiques de cycle de vie et dimensionnement EBS"
summary: "Comment réduire les coûts de stockage sur AWS en adaptant les classes S3 aux profils d'accès, en automatisant les transitions avec des règles de cycle de vie, en choisissant les types de volumes EBS et en maîtrisant la croissance des sauvegardes et instantanés."
---

## Scénario

La facture AWS d'une entreprise de médias montre que le stockage coûte désormais plus cher que le calcul. Elle conserve 900 To de vidéo dans S3 Standard, bien que l'analyse indique que 80 % des objets n'ont pas été lus depuis plus de six mois. Chaque instance EC2 utilise des volumes io1 « parce qu'ils sont rapides », la plupart à moins de 10 % de leurs IOPS provisionnées, et des instantanés EBS nocturnes ont été conservés indéfiniment. Le directeur financier demande à l'architecte un plan pour réduire les dépenses de stockage sans perdre de données ni perturber le flux de montage.

## Ce qu'il faut savoir

### Classes de stockage S3

Amazon S3 propose des classes de stockage avec des tarifs différents pour le stockage, la récupération et la durée minimale. Choisir la bonne classe pour chaque profil d'accès représente la plus grande économie de stockage.

| Classe | Accès typique | Remarques |
|---|---|---|
| S3 Standard | Fréquent | Faible latence, aucuns frais de récupération |
| S3 Intelligent-Tiering | Inconnu ou évolutif | Déplace automatiquement les objets entre niveaux d'accès moyennant de faibles frais de surveillance ; aucuns frais de récupération |
| S3 Standard-IA | Peu fréquent, mais rapide si nécessaire | Tarif de stockage réduit, frais de récupération, durée minimale de stockage et facturation de taille minimale d'objet |
| S3 One Zone-IA | Données peu fréquentes et recréables | Stocké dans une seule zone de disponibilité ; coût réduit, moindre résilience |
| S3 Glacier Instant Retrieval | Rare, mais nécessite un accès en millisecondes | Tarification d'archive avec lectures instantanées |
| S3 Glacier Flexible Retrieval | Archive ; de quelques minutes à quelques heures | Coût de stockage inférieur ; options de récupération à différentes vitesses |
| S3 Glacier Deep Archive | Archive à long terme ; plusieurs heures | Coût de stockage le plus bas |
| S3 Express One Zone | Très faible latence, une seule AZ | Classe de performance, et non de réduction des coûts |

Les classes d'accès peu fréquent et d'archive facturent la récupération et imposent des **durées minimales de stockage**. Y déplacer de petits objets ou des objets à courte durée de vie peut coûter plus cher que de les laisser dans Standard. Intelligent-Tiering convient aux données dont le profil d'accès est imprévisible.

### Politiques de cycle de vie

Les règles **S3 Lifecycle** appliquent automatiquement des actions aux objets selon leur âge, leur préfixe ou leur balise :

- Les **actions de transition** déplacent les objets vers une classe moins coûteuse après un certain nombre de jours.
- Les **actions d'expiration** suppriment des objets, d'anciennes versions ou des chargements partitionnés incomplets.

Lorsque le **versioning** est activé, les anciennes versions continuent d'accumuler des coûts ; ajoutez des règles pour faire expirer les **versions non courantes** après une durée définie. Supprimez également les **chargements partitionnés incomplets**, invisibles dans les listes normales mais toujours facturés. **S3 Storage Lens** et **Storage Class Analysis** montrent les profils d'accès et aident à décider du moment de la transition.

### Stockage par blocs : types de volumes EBS

| Type | Usage | Remarques sur les coûts |
|---|---|---|
| gp3 (General Purpose SSD) | La plupart des charges de travail | Performances de base incluses ; les IOPS et le débit peuvent être augmentés indépendamment de la taille |
| gp2 | Ancien usage général | Performances liées à la taille ; gp3 est généralement moins cher |
| io2 / io1 (Provisioned IOPS SSD) | Bases de données nécessitant des IOPS élevées et constantes | Vous payez les IOPS provisionnées, qu'elles soient utilisées ou non |
| st1 (Throughput Optimized HDD) | Grandes charges séquentielles telles que les journaux | Faible coût par Go |
| sc1 (Cold HDD) | Données rarement consultées | Coût EBS le plus bas |

Le bon dimensionnement consiste à choisir le type et la taille qui répondent aux besoins mesurés. Les métriques CloudWatch telles que `VolumeReadOps`, `VolumeWriteOps` et le débit montrent l'utilisation réelle. Passer de io1 à gp3 lorsque les besoins en IOPS sont modérés réduit souvent fortement les coûts. **Elastic Volumes** permet de modifier le type et la taille sans détacher le volume.

### Stockage de fichiers

**Amazon EFS** propose les classes de stockage Standard et Infrequent Access (ainsi qu'Archive) avec une gestion du cycle de vie qui déplace les fichiers non consultés pendant une période donnée. **Amazon FSx** propose des systèmes de fichiers gérés (Windows File Server, Lustre, NetApp ONTAP, OpenZFS) dotés de leurs propres options de coûts telles que la déduplication des données et les pools de capacité.

### Coûts des sauvegardes et instantanés

Les instantanés EBS sont incrémentiels, mais conserver chaque instantané quotidien indéfiniment finit par peser. Utilisez **Amazon Data Lifecycle Manager** ou des plans **AWS Backup** pour fixer la rétention, et déplacez les instantanés à long terme vers le niveau **EBS Snapshots Archive** lorsque le délai de restauration le permet. Supprimez les instantanés de volumes supprimés et les AMI que vous n'utilisez plus.

## Comment cela fonctionne en pratique

Le plan de l'entreprise de médias :

```text
1. Analyser : activer S3 Storage Class Analysis et Storage Lens sur les compartiments vidéo
   -> 80 % des objets non lus depuis 180 jours ; le montage porte sur les 60 derniers jours
2. Règle de cycle de vie sur le préfixe raw/ :
   * Jour 60 : transition vers S3 Standard-IA
   * Jour 180 : transition vers S3 Glacier Flexible Retrieval
   * Versions non courantes : expiration après 30 jours
   * Chargements partitionnés incomplets : annulation après 7 jours
3. Compartiments à profil inconnu (ressources marketing) : S3 Intelligent-Tiering
4. EBS : examiner les IOPS CloudWatch ; convertir les volumes io1 sous 3 000 IOPS vers gp3
5. Instantanés : plan AWS Backup avec rétention quotidienne de 35 jours, copies mensuelles archivées
6. Mesurer : comparer les dépenses de stockage dans Cost Explorer après un et trois mois
```

Un fragment de configuration de cycle de vie :

```text
{
  "Rules": [{
    "ID": "raw-video-tiering",
    "Filter": { "Prefix": "raw/" },
    "Status": "Enabled",
    "Transitions": [
      { "Days": 60,  "StorageClass": "STANDARD_IA" },
      { "Days": 180, "StorageClass": "GLACIER" }
    ],
    "NoncurrentVersionExpiration": { "NoncurrentDays": 30 },
    "AbortIncompleteMultipartUpload": { "DaysAfterInitiation": 7 }
  }]
}
```

Modifier le type d'un volume avec AWS CLI :

```text
aws ec2 modify-volume --volume-id vol-0abc123 --volume-type gp3 --iops 3000 --throughput 125
```

Avant d'archiver, confirmez auprès des monteurs à quelle vitesse ils ont besoin de récupérer d'anciennes séquences. Les restaurations Glacier Flexible Retrieval prennent de quelques minutes à quelques heures ; si les monteurs ont occasionnellement besoin d'un accès instantané, Glacier Instant Retrieval convient mieux malgré un prix de stockage plus élevé.

### Raisonner en coût total

La classe de stockage la moins chère n'est pas toujours le choix le plus économique. Additionnez le prix du stockage, les frais de récupération, les coûts de requête, les durées minimales et les frais de suppression anticipée, puis comparez avec le profil d'accès attendu. Une classe rarement utilisée mais fortement lue lors d'un audit annuel peut coûter plus cher que Standard-IA. Modélisez plusieurs scénarios dans l'AWS Pricing Calculator avant de modifier de grands jeux de données.

## Pièges courants

- **Faire transiter de petits objets vers les classes IA ou Glacier.** La taille minimale facturable et les frais par objet peuvent annuler les économies.
- **Oublier les versions non courantes** dans les compartiments avec versioning ; elles gonflent discrètement la facture.
- **Ignorer les chargements partitionnés incomplets.**
- **Payer pour des IOPS provisionnées inutilisées.** Mesurez, puis redimensionnez vers gp3.
- **Conserver les instantanés indéfiniment** sans politique de rétention.
- **Archiver des données nécessaires rapidement**, puis payer pour des récupérations accélérées.

## Points clés de l'examen

- Choisissez la classe de stockage S3 adaptée au profil d'accès et au besoin de durabilité.
- Concevez des règles de cycle de vie pour les transitions, l'expiration, les versions non courantes et les chargements partitionnés.
- Sélectionnez les types de volumes EBS et dimensionnez-les correctement à l'aide des métriques.
- Maîtrisez les coûts de sauvegarde et d'instantanés grâce aux politiques de rétention et aux niveaux d'archive.

## Résumé

- Adaptez les classes S3 aux profils d'accès ; utilisez Intelligent-Tiering en cas d'incertitude.
- Les règles de cycle de vie automatisent les transitions et les suppressions, y compris pour les anciennes versions.
- gp3 est le type EBS économique par défaut ; ne payez des IOPS provisionnées que lorsque c'est nécessaire.
- Définissez une rétention pour les instantanés et sauvegardes et archivez les copies à long terme.
- Comparez le coût total, y compris les frais de récupération et de durée minimale.
