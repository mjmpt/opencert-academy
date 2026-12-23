---
id: clf-l-3.6
exam: clf-c02
lang: fr
title: "Stockage sur AWS : classes de stockage S3, EBS, EFS, FSx et sauvegardes"
summary: "Stockage d'objets, par blocs et de fichiers, comment les classes de stockage S3 et les règles de cycle de vie échangent le coût contre la rapidité d'accès, et les options de stockage hybride et de sauvegarde."
---

## Scénario

Un cabinet d'avocats ferme sa salle serveur. Il conserve des contrats numérisés que les avocats ouvrent souvent pendant le premier mois, rarement ensuite, et presque jamais après un an, mais le cabinet doit les garder dix ans. Son application de gestion documentaire fonctionnera sur EC2 et a besoin d'un disque rapide pour sa base de données. Les utilisateurs Windows veulent un lecteur partagé avec les mêmes permissions de dossiers qu'aujourd'hui. Deux agences aux liaisons lentes veulent un accès local aux fichiers récents. Le responsable informatique reçoit un ticket : « Un service de stockage par besoin, un plan de coûts pour les contrats, et un plan de sauvegarde qui couvre tout cela ».

## Ce qu'il faut savoir

### Trois types de stockage

| Type | Mode de stockage des données | Services AWS | Accès |
|---|---|---|---|
| **Objet** | Objets entiers avec leurs métadonnées, dans un bucket à plat | **Amazon S3** | API HTTP, depuis n'importe où avec les autorisations |
| **Bloc** | Blocs de taille fixe sur un volume, comme un disque dur | **Amazon EBS**, stockage d'instance | Rattaché à une instance EC2 |
| **Fichier** | Fichiers et dossiers dans un système de fichiers partagé | **Amazon EFS**, **Amazon FSx** | Monté par plusieurs serveurs via NFS ou SMB |

### Amazon S3

**Amazon Simple Storage Service (Amazon S3)** stocke des objets dans des **buckets**. Chaque objet possède une clé (son nom), les données et des métadonnées. S3 passe à l'échelle sans limites qu'il vous faudrait prévoir, et il est conçu pour une durabilité très élevée grâce à une redondance des données. Il sert aux sauvegardes, aux lacs de données, aux sites statiques, aux médias et aux fichiers d'application. L'accès se contrôle avec des politiques IAM, des politiques de bucket et les réglages Block Public Access.

### Classes de stockage S3

| Classe | Idéale pour | Remarque |
|---|---|---|
| **S3 Standard** | Données fréquemment consultées | Pas de frais de récupération |
| **S3 Intelligent-Tiering** | Modèles d'accès inconnus ou changeants | Déplace automatiquement les objets entre les niveaux d'accès |
| **S3 Standard-IA** | Données rarement consultées mais qui doivent être lues rapidement | Prix de stockage plus bas, frais de récupération |
| **S3 One Zone-IA** | Données rarement consultées et re-créables | Stockées dans une seule zone de disponibilité |
| **S3 Express One Zone** | Très faible latence pour les données fréquemment utilisées dans une AZ | Classe haute performance |
| **S3 Glacier Instant Retrieval** | Données d'archive lues environ une fois par trimestre, nécessaires en millisecondes | Prix d'archive, accès immédiat |
| **S3 Glacier Flexible Retrieval** | Archives lues rarement, des minutes à des heures acceptables | Faible coût |
| **S3 Glacier Deep Archive** | Conservation à long terme, lue une ou deux fois par an, des heures acceptables | Coût le plus bas |

### Cycle de vie S3

Les règles **S3 Lifecycle** déplacent les objets vers des classes moins chères à mesure qu'ils vieillissent (**actions de transition**) et les suppriment lorsqu'ils ne sont plus nécessaires (**actions d'expiration**). Les règles peuvent viser un bucket entier, un préfixe ou les objets portant une étiquette. C'est ainsi que le plan des contrats fonctionne, sans que personne ne déplace les fichiers à la main.

### Amazon EBS et stockage d'instance

**Amazon Elastic Block Store (Amazon EBS)** fournit des volumes de stockage par blocs pour les instances EC2. Un volume Single-AZ se rattache à une instance EC2 dans la même zone de disponibilité. EBS Multi-AZ réplique de façon synchrone les volumes gp3 et io2 compatibles vers une deuxième zone de la même Région. La réplique de secours ne traite les lectures et écritures qu'après le basculement. Il conserve ses données lorsque l'instance s'arrête. Les **instantanés** sont des sauvegardes ponctuelles d'un volume, stockées par AWS, que vous pouvez copier vers d'autres Régions. Les types de volumes diffèrent par leurs performances et leur prix, du SSD à usage général au SSD à IOPS provisionnées pour les bases de données exigeantes.

Le **stockage d'instance** est un disque temporaire attaché physiquement à l'hôte. Ses données sont perdues lorsque l'instance s'arrête ou est résiliée. Réservez-le aux caches et aux données de travail temporaires.

### Stockage de fichiers : Amazon EFS et Amazon FSx

- **Amazon EFS** est un système de fichiers élastique et serverless pour les charges de travail Linux via NFS. Plusieurs instances réparties entre les zones de disponibilité peuvent le monter en même temps, et il grandit et rétrécit automatiquement.
- **Amazon FSx** propose des systèmes de fichiers entièrement gérés, basés sur des systèmes de fichiers connus : **FSx for Windows File Server** (SMB, intégration à Active Directory, permissions Windows), **FSx for Lustre** (calcul haute performance), **FSx for NetApp ONTAP** et **FSx for OpenZFS**.

### Stockage hybride : AWS Storage Gateway

**AWS Storage Gateway** donne aux applications sur site un accès au stockage cloud. **Amazon S3 File Gateway** présente les buckets S3 comme un partage de fichiers NFS ou SMB dans le bureau, avec un cache local pour les fichiers récents. D'autres types de passerelles servent pour les volumes et les sauvegardes sur bandes virtuelles.

### Sauvegardes : AWS Backup

**AWS Backup** centralise et automatise les sauvegardes de services comme EBS, EFS, FSx, RDS, DynamoDB et S3. Un **plan de sauvegarde** définit la planification, la durée de conservation et les règles de copie, et vous affectez les ressources par étiquette. Les coffres de sauvegarde contiennent les points de restauration, que vous pouvez copier vers une autre Région ou un autre compte.

## Comment cela fonctionne en pratique

Le responsable informatique rédige le plan de stockage.

```text
Besoin                        Service                         Réglage
Contrats numérisés            Bucket Amazon S3 contracts-prod Règle de cycle de vie ci-dessous
Disque de base de données     Volume Amazon EBS gp3           Chiffré, instantanés quotidiens
Lecteur partagé Windows       FSx for Windows File Server     Rattaché à l'AD du cabinet,
                                                              déploiement Multi-AZ
Agences                       Amazon S3 File Gateway          Partage SMB, cache local
Sauvegardes                   AWS Backup                      Plan par tag backup=daily
```

### La règle de cycle de vie des contrats

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

Les nouveaux scans commencent dans S3 Standard pendant que les avocats les utilisent. Après 30 jours, ils passent en Standard-IA, toujours lisibles en millisecondes. Après un an, ils passent en Glacier Deep Archive, la classe la moins chère, où une restauration prend des heures. Après dix ans, ils expirent. Le cabinet prévient les avocats que les contrats de plus d'un an nécessitent une demande de restauration.

### Le plan de sauvegarde

Le plan AWS Backup s'exécute chaque jour à 1 h, conserve les sauvegardes quotidiennes pendant 35 jours et les sauvegardes mensuelles pendant sept ans, et copie les points de restauration mensuels vers une seconde Région. Chaque volume EBS et le système de fichiers FSx portent l'étiquette `backup=daily`, si bien que les nouvelles ressources sont incluses automatiquement.

## Pièges courants

- **Utiliser le stockage d'instance pour des données qu'il faut conserver.** Elles sont perdues lorsque l'instance s'arrête.
- **S'attendre à ce qu'un volume EBS se rattache à plusieurs instances ou à une autre AZ.** Utilisez EFS ou FSx pour les fichiers partagés ; utilisez les instantanés pour déplacer un volume.
- **Choisir EFS pour des partages de fichiers Windows.** EFS est du NFS pour Linux ; les partages SMB Windows utilisent FSx for Windows File Server.
- **Archiver dans Deep Archive des données dont les gens ont besoin en quelques minutes.** Les restaurations prennent des heures ; utilisez Glacier Instant Retrieval ou Standard-IA.
- **Mettre l'unique copie de données importantes dans One Zone-IA.** Elle ne vit que dans une AZ ; réservez-la aux données que vous pouvez re-créer.

## Points clés de l'examen

- Distinguer le stockage d'objets, par blocs et de fichiers, et les associer à S3, EBS et EFS ou FSx.
- Choisir une classe de stockage S3 selon la fréquence d'accès et le délai de récupération.
- Expliquer comment les règles S3 Lifecycle déplacent et expirent les objets.
- Savoir que le stockage d'instance est temporaire, et qu'EBS persiste indépendamment de l'instance.
- Reconnaître Storage Gateway pour l'accès hybride et AWS Backup pour la gestion centralisée des sauvegardes.

## Résumé

- S3 est un stockage d'objets dans des buckets ; EBS est un stockage par blocs pour une instance ; EFS et FSx sont des systèmes de fichiers partagés.
- Les classes S3 vont de Standard, pour les accès fréquents, à Glacier Deep Archive, pour le coût le plus bas.
- Les règles de cycle de vie transfèrent et expirent les objets automatiquement, selon leur âge, leur préfixe ou leur étiquette.
- FSx for Windows File Server sert des partages SMB avec les permissions Windows ; EFS sert Linux via NFS.
- Storage Gateway relie les sites sur site au stockage cloud ; AWS Backup centralise les plans de sauvegarde.
