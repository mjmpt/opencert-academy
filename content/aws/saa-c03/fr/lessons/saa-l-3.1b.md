---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: fr
title: "Performances S3, stockage hybride et mouvement des données : Storage Gateway, DataSync et Transfer Family"
summary: "Distinguez l'accès hybride continu, les transferts partenaires et la migration en volume, puis validez les performances Amazon S3 et le débit des transferts."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices for optimizing Amazon S3 performance"
    checked: 2026-12-23
    expect: ["partitioned prefix", "503"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/upload-objects.html
    title: "Uploading S3 objects"
    checked: 2026-12-23
    expect: ["50 tb", "5 gb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits"
    checked: 2026-12-23
    expect: ["48.8 tib", "10,000"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html
    title: "Enabling and using S3 Transfer Acceleration"
    checked: 2026-12-23
    expect: ["use_accelerate_endpoint", "s3-accelerate.amazonaws.com"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-12-23
    expect: ["storage gateway", "file gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/choosing-task-mode.html
    title: "Choosing an AWS DataSync task mode"
    checked: 2026-12-23
    expect: ["enhanced mode", "basic mode"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-12-23
    expect: ["sftp", "as2"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/create-as2-transfer-server.html
    title: "Create a Transfer Family AS2 server"
    checked: 2026-12-23
    expect: ["vpc hosted", "amazon s3"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["new customers", "data transfer terminal"]
  - url: https://docs.aws.amazon.com/datatransferterminal/latest/userguide/what-is-dtt.html
    title: "What is AWS Data Transfer Terminal?"
    checked: 2026-12-23
    expect: ["reservation", "enterprise support"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un studio doit résoudre quatre problèmes de mouvement de données
Un studio de cinéma monte encore ses séquences depuis un partage de fichiers sur site. Des équipes distantes téléversent des clips depuis d'autres continents, un partenaire envoie chaque jour un paquet SFTP et l'équipe d'archivage doit transférer dix pétaoctets. Le ticket d'exploitation demande une preuve d'achèvement pour chaque chemin. Les séquences les plus récentes doivent être accessibles aux tâches de rendu avant que la copie de l'archive complète soit terminée.
:::

## Identifier ce que chaque client cherche à faire

| Charge de travail | Option à envisager | Vérifications pour le studio |
|---|---|---|
| Les monteurs continuent d'utiliser un partage local avec des objets stockés dans le cloud | S3 File Gateway | Comportement du cache, fin du téléversement et accès depuis les clients locaux |
| Les équipes distantes téléversent de gros objets dans un compartiment général pris en charge | S3 Transfer Acceleration et multipart upload | Durée, taux de réussite et coût par rapport au chemin standard |
| Un partenaire envoie un paquet SFTP avec son client existant | AWS Transfer Family | Accessibilité du point de terminaison, association d'identité et arrivée à l'emplacement prévu |
| Copier une grande archive sur le réseau disponible | AWS DataSync | Débit effectif, nombre de fichiers, autorisations et résultats de vérification |
| La capacité réseau ne permet pas de respecter l'échéance | Connectivité accrue ou option de transfert physique admissible | Disponibilité, débit d'ingestion mesuré, manutention et vérification |

S3 File Gateway expose un partage NFS ou SMB et utilise le stockage d'objets S3 avec un cache local. Déterminez qui modifie les fichiers sur ce chemin et à quel moment les consommateurs cloud doivent voir l'objet complet. Un partage Gateway ne rend pas les écritures effectuées directement dans S3 identiques à des modifications concurrentes sur un serveur de fichiers local. Pour les autres interfaces, Volume Gateway expose des volumes blocs iSCSI et Tape Gateway présente une bibliothèque de bandes virtuelle. Choisissez l'interface utilisée par le système existant, puis répétez l'accès à un échantillon de contenu restauré.

AWS Transfer Family prend en charge la connexion SFTP du partenaire. Confirmez la compatibilité du protocole, du type de point de terminaison, du fournisseur d'identité et du service de stockage. Par exemple, un serveur AS2 utilise un stockage S3 et un point de terminaison hébergé dans un VPC. Le serveur SFTP du studio peut aussi écrire dans S3 avec une identité et un répertoire associés au partenaire. Vérifiez que le partenaire peut téléverser vers son chemin dédié et que l'équipe d'ingestion retrouve les fichiers complets attendus. Testez le refus d'un chemin de destination avec une identité d'entraînement jetable et corrigez ses autorisations avant l'intégration des utilisateurs de production.

## Régler les performances S3 selon le profil des requêtes

Utilisez des préfixes de clés qui permettent aux travailleurs de lire en parallèle des groupes d'objets différents. S3 augmente le débit en réponse à la demande de requêtes. La documentation du service fournit des taux de référence par préfixe partitionné, notamment au moins 3 500 requêtes par seconde liées à l'écriture ou 11 000 requêtes GET ou HEAD par seconde. Un nouveau trafic peut dépasser la mise à l'échelle initiale et produire des réponses HTTP 503 Slow Down. Augmentez progressivement la concurrence dans un exercice représentatif et surveillez le volume de données, le temps de réponse et les nouvelles tentatives. Utilisez des reprises avec délai exponentiel et jitter pour éviter que plusieurs clients repartent ensemble.

Multipart upload permet d'envoyer indépendamment et en parallèle les parties d'un gros objet. Si le transfert est interrompu, renvoyez la partie en échec. La documentation AWS actuelle indique une limite de 5 Go pour un PUT unique et une taille maximale de 48,8 Tio pour un objet envoyé en plusieurs parties. Vérifiez la taille des parties et leur nombre total autorisés pour le client de transfert. Prévoyez assez de mémoire ou d'espace disque pour traiter les parties concurrentes. Envisagez une règle Lifecycle de compartiment pour interrompre les chargements incomplets après une durée appropriée. Pour évaluer le débit, distinguez les objets terminés des parties toujours en cours.

Les requêtes GET avec une plage d'octets permettent de ne récupérer que les octets nécessaires au lecteur. Si les données sont structurées pour l'analyse, évaluez un moteur de requête capable de lire le jeu de données voulu, comme Athena. Amazon S3 Select reste disponible aux clients qui l'utilisent déjà, mais AWS ne propose plus cette fonctionnalité aux nouveaux clients. Si les consommateurs ont besoin d'un système de fichiers POSIX ou SMB partagé plutôt que d'une lecture d'objets, testez un service prenant en charge leur sémantique de fichiers.

## Comparer les chemins de téléversement standard et accéléré

Le [guide AWS S3 Transfer Acceleration](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html) montre comment le paramètre AWS CLI `use_accelerate_endpoint` sélectionne le point de terminaison accéléré. Adaptez l'approche à profils distincts pour un environnement de test où Transfer Acceleration est déjà activé. Remplacez le compartiment illustratif et fournissez un échantillon jetable. Les profils doivent utiliser des identifiants de test et viser la même région du compartiment. Les commandes de configuration ne modifient que les deux profils locaux nommés. Les commandes de copie écrivent deux objets d'entraînement.

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

Exécutez le test depuis l'emplacement distant où les équipes signalent des téléversements lents. Conservez constants le fichier source, le compartiment, le client, la connexion et les paramètres CLI autres que l'accélération. Alternez l'ordre sur plusieurs essais, car le trafic en arrière-plan peut modifier le débit observé. Vérifiez que les deux objets de destination ont la taille et l'intégrité attendues. Transfer Acceleration a un coût et son bénéfice varie selon le chemin. Conservez les temps mesurés et l'estimation des frais avant d'adopter le profil accéléré.

## Dimensionner la migration d'archive à partir du débit effectif

DataSync peut déplacer des données selon un calendrier entre des emplacements pris en charge. Vérifiez si la tâche nécessite un agent et choisissez un mode compatible. Enhanced mode peut faire se chevaucher le listage, la préparation, le transfert et la vérification. Basic mode exécute ces étapes l'une après l'autre et impose des quotas de nombre d'éléments. Pour Enhanced mode, les sources sur site NFS, SMB ou HDFS nécessitent l'agent approprié. Commencez par un échantillon de répertoires proche de la production, comprenant des chemins imbriqués et de nombreux petits fichiers. Consignez les résultats du transfert et de la vérification, estimez le nombre d'objets et prévoyez la passe incrémentale finale après la copie principale.

Supposons que l'archive contienne dix pétaoctets décimaux et que la liaison du studio fournisse un débit effectif de 800 mégabits par seconde vers le service de migration. Divisez le nombre total d'octets multiplié par huit par le débit en bits par seconde. Le transfert prendrait environ cent millions de secondes, soit 3,17 ans en continu. Avec un débit effectif de 25 gigabits par seconde, la charge utile seule prendrait environ 37 jours. Ajoutez du temps pour les listes de fichiers, la surcharge des petits fichiers, les lectures source, les tâches en échec, la vérification et les changements créés pendant la poursuite de la production. Donnez la priorité aux séquences non rendues pour que la livraison suivante n'attende pas l'archive ancienne.

AWS Snowball Edge est réservé aux clients existants selon l'évolution de sa disponibilité AWS. Un nouveau client peut évaluer une connexion plus rapide, une offre de migration partenaire ou un site AWS Data Transfer Terminal disponible. Un terminal est un site réservable où le client apporte ses propres supports de stockage et utilise un accès haut débit vers AWS. Vérifiez les conditions d'accès actuelles. La documentation AWS limite l'accès direct aux clients AWS Enterprise Support et demande aux autres de contacter AWS Support. Pour un transfert en terminal, incluez le transport et la préparation des données en plus du temps de téléversement.

:::exam-lens Faire correspondre l'interface, le modèle de transfert et l'échéance
Storage Gateway prend en charge un accès hybride continu. DataSync transfère un jeu de données entre des emplacements pris en charge. Transfer Family répond au protocole de transfert d'un partenaire. Multipart upload et Transfer Acceleration améliorent les performances d'un téléversement individuel. Choisissez le chemin de migration à partir du débit effectif de l'application et de la disponibilité actuelle des produits.
:::
