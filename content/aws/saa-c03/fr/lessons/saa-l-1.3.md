---
id: saa-l-1.3
exam: saa-c03
lang: fr
title: "Chiffrement des données au repos: AWS KMS, politiques de clé et chiffrement du stockage"
summary: "Choisissez le chiffrement et la gestion des clés adaptés pour les données au repos, y compris les types de clés KMS, les politiques de clé, les autorisations (grants) et le chiffrement dans S3, EBS, RDS et DynamoDB."
---

## Scénario

Une entreprise de paiements stocke des enregistrements liés aux cartes dans S3, des volumes EBS, des bases de données RDS et des tables DynamoDB. Un auditeur pose trois questions: qui peut utiliser les clés de chiffrement, l'entreprise peut-elle prouver qu'une clé n'a été utilisée que par une application approuvée, et l'entreprise peut-elle désactiver l'accès à toutes les données d'un client à la demande? La configuration actuelle repose sur des clés de chiffrement par défaut que personne ne gère.

## Ce qu'il faut savoir

### Pourquoi chiffrer au repos et où résident les clés

Le chiffrement au repos protège les données stockées en cas d'exposition des supports ou des sauvegardes. La question de conception porte sur qui contrôle la clé. AWS KMS est le service géré permettant de créer et de contrôler les clés. Les clés KMS ne quittent jamais KMS en clair. Les services appellent KMS pour chiffrer de petites clés de données, et les données elles-mêmes sont chiffrées avec ces clés de données. Ce modèle est le **chiffrement par enveloppe**: une clé de données chiffre les données, et une clé KMS chiffre la clé de données. La clé de données chiffrée est stockée à côté des données.

### Types de clés KMS

| Type | Qui la gère | Rotation | Coût et contrôle |
|---|---|---|---|
| Clé détenue par AWS (AWS owned key) | AWS, partagée entre comptes, invisible pour vous | AWS décide | Sans frais, aucun contrôle ni audit |
| Clé gérée par AWS (`aws/s3`, `aws/ebs`, etc.) | AWS la crée dans votre compte | Rotation automatique chaque année | Visible, vous ne pouvez pas modifier sa politique |
| Clé gérée par le client (Customer managed key) | Vous | Rotation automatique facultative (par défaut un an, configurable), ou manuelle | Frais mensuels et par requête, contrôle total de la politique |

Les clés sont **symétriques** (AES-256-GCM, par défaut et utilisées par la plupart des services) ou **asymétriques** (RSA ou ECC, pour la signature ou le chiffrement hors d'AWS). Le matériel de clé peut être généré par KMS, importé (votre propre matériel) ou conservé dans un magasin de clés personnalisé adossé à CloudHSM. Les clés multi-Régions partagent le même ID et le même matériel de clé dans plusieurs Régions, pour la réplication inter-Régions et la reprise après sinistre.

### Politiques de clé, autorisations (grants) et IAM

Chaque clé KMS possède une **politique de clé**, le contrôle d'accès principal. Une politique de clé qui autorise le mandant racine (`root`) du compte permet également aux politiques IAM d'accorder l'accès à la clé. Sans cette déclaration, les politiques IAM seules ne font rien pour cette clé. L'accès résulte donc de la combinaison de la politique de clé, des politiques IAM et des **autorisations (grants)** (permissions temporaires et programmatiques créées par des services tels qu'EBS et RDS lorsqu'ils utilisent une clé en votre nom). Séparez les tâches dans la politique de clé: les administrateurs de clé (créer, faire tourner, désactiver) ne sont pas nécessairement des utilisateurs de clé (chiffrer, déchiffrer, générer une clé de données). Utilisez des conditions telles que `kms:ViaService` pour n'autoriser une clé que via S3 ou EBS, et `kms:EncryptionContext` pour lier l'utilisation à un contexte. Pour une utilisation inter-comptes, la politique de clé doit autoriser l'autre compte et l'autre compte doit accorder l'accès à ses mandants dans IAM.

La désactivation d'une clé ou la planification de sa suppression (période d'attente de 7 à 30 jours) rend toutes les données chiffrées avec elle illisibles. C'est la réponse par "effacement cryptographique" (crypto-shredding) à la troisième question de l'auditeur, mais aussi un risque si cela est fait par erreur.

### Chiffrement dans les principaux services de stockage

- **Amazon S3**: tous les nouveaux objets sont chiffrés au repos par défaut avec **SSE-S3** (clés gérées par S3, AES-256). Alternatives: **SSE-KMS** (clé KMS, avec audit dans CloudTrail et contrôle par clé), **DSSE-KMS** (deux couches), **SSE-C** (clé fournie par le client à chaque requête) et chiffrement côté client. Les clés de compartiment S3 (Bucket Keys) réduisent les coûts de requêtes KMS pour SSE-KMS.
- **Amazon EBS**: le chiffrement utilise KMS et protège le volume, ses instantanés, les données transitant entre le volume et l'instance ainsi que les volumes créés à partir des instantanés. Vous pouvez activer le chiffrement par défaut au niveau du compte par Région. Le chiffrement n'a pas d'impact notable sur les performances sur les types d'instances actuels. Un instantané non chiffré peut être copié en un instantané chiffré.
- **Amazon RDS et Aurora**: le chiffrement est choisi au moment de la création. Les sauvegardes, instantanés, réplicas en lecture et journaux d'une instance chiffrée sont chiffrés. Pour chiffrer une base de données existante non chiffrée, copiez un instantané avec le chiffrement activé et restaurez-le.
- **Amazon DynamoDB**: toujours chiffré au repos. Vous choisissez une clé détenue par AWS (par défaut), une clé gérée par AWS ou une clé gérée par le client.
- **Amazon EFS et FSx**: chiffrement au repos défini lors de la création du système de fichiers, avec des clés KMS.
- **CloudTrail, CloudWatch Logs, Secrets Manager, SQS, SNS, variables d'environnement Lambda** prennent tous en charge KMS.

### Autres services de gestion des clés

**AWS CloudHSM** vous fournit des modules de sécurité matériels dédiés et mono-locataires dans votre VPC, que vous contrôlez. Choisissez-le lorsqu'une réglementation exige la garde exclusive des clés. **AWS Encryption SDK** prend en charge le chiffrement par enveloppe côté client. Les **quotas KMS** comptent à grande échelle: des débits de requêtes élevés sur une même clé peuvent subir une limitation (throttling), ce qui constitue une autre raison d'utiliser les Bucket Keys S3 ou la mise en cache des clés de données.

## Comment cela fonctionne en pratique

Correction pour l'entreprise de paiements:

1. Créez une clé gérée par le client `payments-data` par environnement, avec une politique qui sépare les administrateurs et les utilisateurs, et activez la rotation automatique.
2. Utilisez SSE-KMS pour le compartiment S3 et définissez cette clé comme chiffrement par défaut. Ajoutez une politique de compartiment qui refuse `PutObject` sans le bon en-tête de chiffrement.
3. Activez le chiffrement par défaut EBS pour chaque Région et définissez la clé par défaut.
4. Créez de nouvelles bases de données RDS chiffrées en restaurant des copies d'instantanés chiffrées.
5. Créez les tables DynamoDB avec la clé gérée par le client.
6. Examinez CloudTrail pour vérifier les événements `Decrypt` et `GenerateDataKey` par rôle applicatif.

Déclaration de politique de clé pour la séparation des tâches:

```json
{
  "Sid": "AllowUseOfKeyViaS3AndEBS",
  "Effect": "Allow",
  "Principal": { "AWS": "arn:aws:iam::111122223333:role/payments-app" },
  "Action": ["kms:Encrypt", "kms:Decrypt", "kms:GenerateDataKey*", "kms:DescribeKey"],
  "Resource": "*",
  "Condition": { "StringEquals": { "kms:ViaService": ["s3.eu-west-1.amazonaws.com", "ec2.eu-west-1.amazonaws.com"] } }
}
```

Chiffrer un instantané EBS existant depuis la CLI:

```bash
aws ec2 copy-snapshot --source-region eu-west-1 --source-snapshot-id snap-0123456789abcdef0 \
  --encrypted --kms-key-id alias/payments-data
```

## Pièges courants

- **Supposer qu'une autorisation IAM suffit pour KMS.** La politique de clé doit également autoriser l'accès, directement ou en activant les politiques IAM.
- **Utiliser des clés gérées par AWS lorsque l'audit exige un contrôle.** Vous ne pouvez ni modifier leur politique ni les désactiver.
- **Essayer de chiffrer une instance RDS existante sur place.** Utilisez une copie d'instantané.
- **Supprimer une clé pour économiser de l'argent.** Toutes les données chiffrées avec elle deviennent irrécupérables après la période d'attente.
- **Partager un instantané chiffré avec une clé gérée par AWS.** Les autres comptes ne peuvent pas utiliser cette clé. Utilisez une clé gérée par le client.
- **Ignorer les coûts et limites de requêtes KMS.** Les Bucket Keys et la mise en cache réduisent les deux.

## Points clés de l'examen

- Choisissez le type de clé qui correspond aux exigences de contrôle, d'audit et de coût.
- Rédigez ou lisez une politique de clé, et expliquez la différence entre politique de clé, politique IAM et autorisations (grants).
- Sélectionnez les options de chiffrement par service, y compris les variantes SSE de S3, le chiffrement par défaut EBS et le chiffrement des instantanés RDS.
- Identifiez CloudHSM pour le matériel dédié et les clés multi-Régions pour les architectures inter-Régions.
- Utilisez la désactivation ou la suppression de clé pour couper l'accès aux données.

## Résumé

- KMS utilise le chiffrement par enveloppe. Les clés ne quittent jamais KMS en clair.
- Les clés gérées par le client offrent le contrôle, les paramètres de rotation, les politiques et l'audit via CloudTrail.
- Les politiques de clé constituent le contrôle principal. Les politiques IAM et les autorisations s'y ajoutent.
- S3 chiffre les nouveaux objets par défaut. EBS, RDS, EFS et DynamoDB prennent en charge les clés KMS.
- Les bases de données et volumes existants non chiffrés sont chiffrés en copiant des instantanés.
- CloudHSM fournit des modules dédiés lorsque la réglementation l'exige.
