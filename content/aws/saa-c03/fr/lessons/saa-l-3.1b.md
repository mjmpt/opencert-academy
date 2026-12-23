---
id: saa-l-3.1b
exam: saa-c03
lang: fr
title: "Performances S3, stockage hybride et transfert de données : Storage Gateway, DataSync et Transfer Family"
summary: "Obtenez les meilleures performances d'Amazon S3 et connectez les environnements sur site avec AWS Storage Gateway, DataSync et Transfer Family."
---

## Scénario

Un studio de cinéma conserve des séquences vidéo brutes sur site et effectue le rendu dans AWS. Les monteurs doivent ouvrir des fichiers depuis un partage local soutenu par le stockage cloud, les envois des équipes distantes sur d'autres continents sont lents, et un partenaire livre des lots quotidiens par SFTP vers un serveur que le studio ne veut plus maintenir. Dix pétaoctets de séquences archivées doivent également être transférés vers S3 au cours des prochains mois. Vous devez choisir les services adaptés à chaque flux.

## Ce qu'il faut savoir

### Comment S3 monte en charge

Amazon S3 stocke des objets (jusqu'à 48,8 Tio chacun avec le chargement partitionné) dans des compartiments. Il adapte le débit de requêtes par **préfixe** : la partie de la clé située avant le nom de l'objet. Une application peut atteindre des milliers de requêtes par seconde et par préfixe, et les répartir sur plusieurs préfixes pour augmenter le total ; un lac de données comportant de nombreux préfixes peut ainsi atteindre des débits agrégés très élevés. S3 offre une cohérence forte pour les lectures après écriture et les listages. Vous n'avez plus besoin de préfixes de clés aléatoires pour les performances, mais un partitionnement judicieux (par date ou par client) facilite toujours l'accès parallèle.

Techniques de performance :

- Le **téléchargement partitionné (Multipart upload)** découpe les objets volumineux (recommandé au-delà de 100 Mo, obligatoire au-delà de 5 Go) et envoie les parties en parallèle, en ne réessayant que les parties en échec.
- Les **récupérations par plage d'octets (Byte-range fetches)** téléchargent des parties d'un objet en parallèle, ou uniquement l'en-tête nécessaire.
- **S3 Transfer Acceleration** achemine les envois via l'emplacement périphérique CloudFront le plus proche puis sur le réseau dorsal AWS, ce qui accélère les transferts longue distance vers un compartiment. Ce service est facturé et s'active par compartiment.
- Le **parallélisme et les clients basés sur AWS CRT** utilisent plusieurs connexions pour saturer le réseau.
- Athena peut interroger les données nécessaires. S3 Select reste accessible aux clients qui l'utilisent déjà.
- **CloudFront** met les objets en cache à proximité des lecteurs.
- **S3 Express One Zone** est une classe de stockage haute performance mono-AZ destinée aux charges sensibles à la latence avec un accès de l'ordre de quelques millisecondes, à l'aide de compartiments de répertoires.
- **Mountpoint for Amazon S3** présente un compartiment comme un système de fichiers local pour les charges orientées lecture sur Linux.

### Stockage hybride avec AWS Storage Gateway

Storage Gateway connecte les applications sur site au stockage cloud via une appliance locale (machine virtuelle, appliance matérielle) ou sur EC2. Types de passerelles :

| Passerelle | Présente | Soutenue par | Usage |
|---|---|---|---|
| S3 File Gateway | Partages NFS ou SMB | Objets S3, avec un cache local | Partages de fichiers, sauvegardes, ingestion de lac de données |
| Volume Gateway | Volumes iSCSI | Volumes en cache ou stockés avec instantanés EBS dans S3 | Sauvegardes de stockage bloc, reprise après sinistre |
| Tape Gateway | Bibliothèque de bandes virtuelle | S3 et Glacier | Remplacement des sauvegardes sur bande physique |

La mise en cache locale conserve les données récemment utilisées sur site pour offrir une faible latence. Utilisez Storage Gateway lorsque les applications continuent de s'exécuter sur site et ont besoin d'une connexion continue au stockage AWS.

### AWS DataSync

DataSync est un service de transfert de données géré permettant de déplacer de grands volumes de données entre un stockage sur site (NFS, SMB, HDFS, magasins d'objets), d'autres clouds et le stockage AWS (S3, EFS, FSx). Un **agent** logiciel à la source lit les données, et DataSync gère la planification, le parallélisme, le chiffrement en transit, la vérification d'intégrité et la limitation de bande passante. Il est plus rapide que les outils de copie ponctuels et convient aux migrations uniques comme à la réplication récurrente. Il peut également transférer des données entre services de stockage AWS.

### AWS Transfer Family

Transfer Family fournit des points de terminaison gérés **SFTP, FTPS, FTP et AS2** qui stockent les données dans S3 ou EFS. Les partenaires continuent d'utiliser leurs clients existants et le studio supprime le serveur. L'authentification peut s'appuyer sur des utilisateurs gérés par le service, Active Directory ou un fournisseur d'identité personnalisé via API Gateway et Lambda. Il prend en charge les points de terminaison VPC et les adresses IP fixes avec des adresses IP Elastic.

### AWS Snow Family

AWS Snowball Edge est réservé aux clients existants. Comparez les mesures d'une liaison plus rapide avec une option de transfert physique disponible. Avec AWS Data Transfer Terminal, le client apporte ses propres périphériques et vérifie les conditions d'accès.

### Choix de la solution

| Besoin | Service |
|---|---|
| Partage local soutenu par le stockage cloud avec un cache | Storage Gateway (S3 File Gateway) |
| Copie en masse ponctuelle ou planifiée vers S3, EFS ou FSx | DataSync |
| Partenaires utilisant SFTP ou FTP | Transfer Family |
| Pétaoctets avec réseau faible | Transfert physique accessible ou liaison à capacité supérieure |
| Envois longue distance plus rapides vers un compartiment | S3 Transfer Acceleration |
| Accès applicatif temps réel à faible latence | S3 Express One Zone ou EBS ou FSx |

## Comment cela fonctionne en pratique

Pour le studio :

1. Déployez une VM S3 File Gateway sur site avec un disque de cache de 2 To. Les monteurs montent le partage SMB. Les fichiers apparaissent comme des objets dans S3 pour la ferme de rendu.
2. Activez Transfer Acceleration sur le compartiment d'envoi, et demandez aux équipes distantes d'utiliser le point de terminaison accéléré avec le téléchargement partitionné.
3. Créez un serveur SFTP Transfer Family avec un point de terminaison VPC, une adresse IP Elastic et un utilisateur géré par le service mappé à un dossier dans S3 pour le partenaire.
4. Mesurez le débit de DataSync sur une liaison candidate. Donnez la priorité aux livraisons urgentes et comparez les options pour l'ensemble des archives.

```bash
aws s3 cp footage.mov s3://studio-uploads/ --endpoint-url https://studio-uploads.s3-accelerate.amazonaws.com
aws datasync create-task --source-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0src \
  --destination-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0dst \
  --name archive-to-s3 --options VerifyMode=ONLY_FILES_TRANSFERRED,BytesPerSecond=-1
```

Le débit réel et l'échéance permettent d'évaluer si un transfert physique accessible est nécessaire.

## Pièges courants

- **Envois monothread de fichiers volumineux.** Utilisez le téléchargement partitionné et le parallélisme.
- **Activer Transfer Acceleration pour des clients dans la même Région.** Cela n'aide que sur de longues distances et entraîne un coût supplémentaire.
- **Utiliser Storage Gateway pour une migration unique.** Mesurez le débit de DataSync sur une liaison candidate. Donnez la priorité aux livraisons urgentes et comparez les options pour l'ensemble des archives.
- **Traiter S3 comme un système de fichiers avec verrouillage POSIX.** Utilisez EFS ou FSx lorsque cela est nécessaire.
- **Exploiter un serveur SFTP autogéré.** Transfer Family supprime l'application de correctifs et passe à l'échelle.
- **Ignorer le calcul réseau.** La taille des données divisée par la bande passante réelle détermine si un transfert physique est nécessaire.

## Points clés de l'examen

- Choisir Storage Gateway, DataSync, Transfer Family ou Transfer Acceleration selon le scénario.
- Appliquer les techniques de performance S3 : téléchargement partitionné, requêtes parallèles, récupérations par plage d'octets, préfixes.
- Sélectionner des solutions de stockage hybride pour les usages fichier, bloc et bande.
- Déterminer un stockage qui passe à l'échelle pour l'avenir avec S3.
- Calculer le temps de transfert pour trancher entre transfert réseau et transfert physique.

## Résumé

- S3 monte en charge par préfixe et parallélisme. Le téléchargement partitionné et Transfer Acceleration accélèrent les envois volumineux et distants.
- Storage Gateway maintient l'accès sur site au stockage cloud avec un cache local.
- DataSync transfère de grands ensembles de données avec parallélisme, contrôles d'intégrité et planification.
- Transfer Family fournit des services SFTP, FTPS, FTP et AS2 gérés vers S3 ou EFS.
- Le débit réel et l'échéance permettent d'évaluer si un transfert physique accessible est nécessaire.
- Calculez toujours la bande passante par rapport à la taille des données.
