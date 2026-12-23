---
id: saa-l-1.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: fr
title: "Chiffrer les données au repos : AWS KMS, politiques de clé et chiffrement du stockage"
summary: "Choisissez une configuration de chiffrement gérée par AWS, vérifiez les permissions d'application et de clé et répétez la récupération des données."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/key-policies.html
    title: "Key policies in AWS KMS"
    checked: 2026-12-23
    expect: ["key policy", "iam policies", "grants"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["key material", "logical resource"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/default-bucket-encryption.html
    title: "Configuring S3 default encryption"
    checked: 2026-12-23
    expect: ["existing objects", "sse-kms"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/UsingKMSEncryption.html
    title: "Using server-side encryption with AWS KMS keys in Amazon S3"
    checked: 2026-12-23
    expect: ["kms:generatedatakey", "kms:decrypt", "same region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html
    title: "AWS CLI reference: get-bucket-encryption"
    checked: 2026-12-23
    expect: ["bucketkeyenabled", "kmsmasterkeyid"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-encryption.html
    title: "Amazon EBS encryption"
    checked: 2026-12-23
    expect: ["snapshot", "aws kms"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Overview.Encryption.html
    title: "Encrypting Amazon RDS resources"
    checked: 2026-12-23
    expect: ["snapshot", "kms key"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief L'équipe voit le compartiment mais ne peut pas ouvrir un rapport de formation
Une équipe financière remplace le chiffrement par défaut des rapports entrants par une clé KMS gérée par le client approuvée. Sa tâche de rapprochement en lecture seule peut encore lister les noms d'objets, mais reçoit une erreur d'accès à l'ouverture des nouveaux rapports. Les objets de la semaine précédente s'ouvrent toujours. Le ticket demande la preuve du chiffrement utilisé pour les nouveaux et anciens objets, les permissions de la tâche et la capacité de restaurer une copie dans le compte de récupération.
:::

## Définissez ce que l'équipe doit contrôler

Avec le chiffrement côté serveur, le service de stockage AWS chiffre et déchiffre les données dans le cadre de ses opérations normales. Amazon S3 chiffre les nouveaux envois par défaut avec un chiffrement côté serveur utilisant des clés gérées par S3, sauf si une autre configuration compatible s'applique. Si l'exigence demande de contrôler qui peut utiliser une clé KMS précise et quelles utilisations sont journalisées, envisagez une configuration SSE-KMS avec une clé gérée par le client. Si l'application doit chiffrer avant l'envoi, il s'agit d'une conception côté client distincte et l'application assume la gestion et la récupération de ses clés. Choisissez la configuration compatible selon les exigences de politique et le flux opérationnel.

Une politique de clé KMS constitue un contrôle principal déterminant qui peut administrer et utiliser une clé KMS. Les politiques IAM peuvent donner l'accès lorsque la politique de clé autorise leur utilisation. Les services AWS peuvent utiliser des grants KMS pour les opérations prises en charge. Séparez les responsabilités des administrateurs de clés, des administrateurs de stockage et de l'identité applicative. Un lecteur a besoin des ressources et actions requises par son flux, pas d'un contrôle large sur le cycle de vie de la clé. Consignez l'ARN de clé approuvé, la Région et le compte ou rôle de récupération devant pouvoir l'utiliser.

| Opération de stockage | Configuration à vérifier | Preuve |
|---|---|---|
| Recevoir les nouveaux rapports S3 en SSE-KMS | Paramètre par défaut du compartiment et éventuels en-têtes de chiffrement de la requête | Métadonnées réelles de chiffrement d'un nouvel envoi synthétique |
| Lire un objet SSE-KMS | Accès à l'objet S3 et permission de déchiffrement KMS sur la clé utilisée | Un client autorisé ouvre l'objet avec succès |
| Créer un instantané EBS chiffré et restaurer un volume | Réglages de clé du volume et de l'instantané, permissions de récupération prévues | Un volume de test restauré et monté dans l'environnement approuvé |
| Restaurer une sauvegarde RDS chiffrée | Chiffrement de l'instantané et flux compatible de compte et Région cibles | Une base restaurée et validée avec un enregistrement synthétique |

## Examinez séparément la permission de stockage et la permission de clé

Lister et récupérer des objets S3 sont deux actions différentes. Une identité peut être autorisée à lister un nom tout en échouant à lire l'objet. Pour un objet SSE-KMS, vérifiez l'ARN exact de l'objet et l'ARN de sa clé. Un téléchargement requiert la permission de récupérer l'objet et `kms:Decrypt` sur sa clé. Un envoi SSE-KMS requiert `kms:GenerateDataKey`. Un envoi multiparte SSE-KMS comporte à la fois les exigences documentées de clé de données et de déchiffrement. Examinez quel principal émet la requête et vérifiez ses politiques ainsi que la politique de clé KMS. Commencez par les permissions étroites nécessaires au flux réel.

Amazon S3 utilise la clé KMS dans la Région du compartiment. Une configuration définissant une clé par défaut ne modifie pas la clé déjà utilisée pour chiffrer les anciens objets. Si l'équipe n'a copié ou rechiffré qu'un sous-ensemble, deux documents du même compartiment peuvent présenter des métadonnées de clé ou de chiffrement différentes. Comparez un objet connu d'avant le changement avec un nouvel envoi synthétique. Si l'équipe de récupération a aussi besoin des anciens objets, incluez leur configuration de chiffrement et leurs clés dans la revue d'accès.

## Inspectez les paramètres de chiffrement avec l'exemple du fournisseur

L'[exemple get-bucket-encryption d'AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-encryption.html#examples) lit la configuration de chiffrement côté serveur d'un compartiment. Cette adaptation restreint la sortie aux paramètres de chiffrement et à l'indicateur de clé de compartiment. Remplacez le compartiment et la Région illustratifs par ceux de votre sandbox. L'appelant de test doit être autorisé à lire la configuration de chiffrement.

```bash
aws s3api get-bucket-encryption --region eu-west-1 \
  --bucket finance-reports-training \
  --query 'ServerSideEncryptionConfiguration.Rules[].{Algorithm:ApplyServerSideEncryptionByDefault.SSEAlgorithm,Key:ApplyServerSideEncryptionByDefault.KMSMasterKeyID,BucketKey:BucketKeyEnabled}' \
  --output json
```

La sortie simulée ci-dessous projette un paramètre par défaut SSE-KMS sur le compartiment. L'ARN identifie une clé KMS illustrative sans matériel secret. Les métadonnées d'objet S3 font l'objet d'une vérification distincte. Pour un objet de test, utilisez l'opération autorisée sur les métadonnées d'objet S3 ou la vue Propriétés afin de vérifier le chiffrement et la clé utilisés par cet objet stocké.

```json
[
  {
    "Algorithm": "aws:kms",
    "Key": "arn:aws:kms:eu-west-1:111122223333:key/11111111-2222-4333-8444-555555555555",
    "BucketKey": true
  }
]
```

Lorsqu'un transfert doit rechiffrer des données existantes, utilisez un flux compatible de copie ou de rechiffrement et évaluez les versions d'objets, la taille, les métadonnées et la rétention avant modification. Vérifiez la nouvelle version et conservez toute version exigée par la politique de récupération ou de rétention. Répétez le test avec des objets synthétiques et le rôle lecteur prévu. Séparez la validation de qui peut lire les données de test de celle de la configuration de chiffrement.

## Prouvez les chemins de récupération et de rotation

La rotation de clé renouvelle le matériel d'une clé KMS compatible tout en conservant la clé logique. AWS KMS conserve le matériel nécessaire au déchiffrement des données chiffrées avec des versions antérieures. Changer un alias vers une autre clé est une opération différente. Les anciens objets associés à la clé précédente continuent de nécessiter cette clé. Notez quels ID de clé restent requis par les objets ou instantanés conservés avant toute suppression ou modification de politique. Si une ancienne clé devient inutilisable, une sauvegarde peut exister tout en étant illisible pour le rôle de récupération approuvé.

Pour une restauration inter-comptes, vérifiez si le service de stockage exige que l'instantané ou l'objet source soit partagé, copié ou rechiffré avec une clé de destination, ainsi que les droits nécessaires au destinataire sur les deux clés. Suivez la procédure fournisseur du service et du type de clé concernés. L'équipe de récupération doit prouver l'accès en restaurant un échantillon synthétique isolé avec sa propre session courte prévue. Confirmez qu'elle peut monter un volume de test ou interroger la ligne attendue tandis qu'un autre rôle reste hors du droit d'accès. Conservez les délais d'expiration et horodatages de récupération avec le résultat.

:::exam-lens Suivez les données requises à travers les politiques de stockage et de clé
Vérifiez quelle clé s'applique à chaque objet stocké, qui peut l'utiliser et quelle procédure de récupération compatible s'applique. Les réglages par défaut du compartiment régissent les nouvelles opérations selon leurs règles documentées. La rotation et le changement de clé sélectionnée ont des effets distincts sur le texte chiffré existant.
:::

## Vérifiez le chiffrement sur la copie de destination

Pendant la répétition de récupération, choisissez un objet de formation chiffré avec la clé principale et suivez-le jusqu'au compartiment de destination. Consignez le rôle de récupération approuvé, l'ARN de clé attendu et la version d'objet. Un réglage au niveau du compartiment prouve la façon dont les nouveaux envois acceptés seront chiffrés par défaut. Inspectez séparément les métadonnées de l'objet choisi pour déterminer comment cette version a été chiffrée, puis lisez-le avec le rôle de récupération.

Testez un second rôle dépourvu d'accès aux données. Une lecture réussie par un administrateur de déploiement ne démontre pas que le rôle de récupération possède toutes les permissions requises. Un refus de lecture pour un rôle sans rapport appuie la séparation des tâches. Conservez ces résultats avec l'environnement et l'heure du test afin de comparer tout futur changement de politique de clé ou de compartiment.
