---
id: saa-l-1.3b
exam: saa-c03
lang: fr
title: "Chiffrement des données en transit: TLS, ACM, rotation des clés et secrets"
summary: "Sécurisez les données en mouvement avec TLS et AWS Certificate Manager, imposez HTTPS et gérez le renouvellement des certificats et la rotation des secrets."
---

## Scénario

Un éditeur SaaS sert ses clients en HTTPS via un Application Load Balancer et CloudFront. Le trimestre dernier, un certificat expiré a mis la page de connexion hors service pendant trois heures parce qu'un développeur l'avait importé manuellement. L'application communique également avec une base de données RDS sur une connexion non chiffrée, et les mots de passe de base de données n'ont pas changé depuis le lancement du système. L'équipe souhaite des certificats qui se renouvellent automatiquement, un chiffrement à chaque saut et des secrets qui tournent régulièrement.

## Ce qu'il faut savoir

### Chiffrement en transit

Les données en transit traversent les réseaux entre les utilisateurs et votre périphérie, entre vos niveaux applicatifs et entre votre site et AWS. TLS (Transport Layer Security) assure la confidentialité, l'intégrité et l'authentification du serveur. Planifiez le chiffrement sur quatre trajets:

1. **Client vers périphérie**: HTTPS sur CloudFront, ALB, NLB (écouteur TLS) ou API Gateway.
2. **Périphérie vers origine**: CloudFront vers ALB ou S3 en HTTPS. Définissez la politique de protocole d'origine sur HTTPS uniquement.
3. **Entre les niveaux**: application vers base de données avec TLS, application vers SQS ou S3 via des points de terminaison HTTPS.
4. **Liaisons hybrides**: Site-to-Site VPN (IPsec) chiffre le trafic. Direct Connect est privé mais n'est pas chiffré par défaut; ajoutez donc un VPN par-dessus, ou utilisez MACsec sur les connexions dédiées prises en charge.

### AWS Certificate Manager

ACM provisionne, stocke et renouvelle les certificats X.509 destinés aux services AWS. Trois types existent:

| Type | Source | Renouvellement | Où l'utiliser |
|---|---|---|---|
| Certificat public émis par ACM | Autorité de certification approuvée par Amazon | Automatique, tant que la validation DNS ou par e-mail fonctionne encore | CloudFront, ALB, NLB, API Gateway, App Runner et autres services intégrés |
| Certificat importé | Votre propre autorité ou un fournisseur | Vous renouvelez et réimportez | Mêmes services, mais le renouvellement est manuel |
| Certificat privé (AWS Private CA) | Votre hiérarchie d'autorité privée | Renouvellement géré pour les certificats privés émis par ACM | Charges de travail internes, appareils, maillages de services |

Les certificats publics d'ACM sont gratuits pour les services intégrés. Ils ne peuvent pas être exportés pour être installés sur une instance EC2, une limitation importante à l'examen: pour un certificat sur un serveur Web à l'intérieur d'une instance, utilisez une option exportable (un certificat public payant exportable là où il est proposé, un certificat privé ou un certificat importé) ou terminez plutôt TLS sur un équilibreur de charge. La **validation DNS** avec un enregistrement CNAME dans Route 53 est privilégiée, car elle permet à ACM de renouveler sans intervention humaine. Pour CloudFront, le certificat doit être demandé dans USA Est (Virginie du Nord). Pour un ALB régional, il doit se trouver dans la même Région que l'équilibreur de charge.

### Imposer le chiffrement

- **S3**: une politique de compartiment avec `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` et un refus explicite bloque le HTTP en clair.
- **CloudFront**: politique de protocole de spectateur "Redirect HTTP to HTTPS" ou "HTTPS only".
- **ALB**: un écouteur HTTP sur le port 80 qui redirige vers 443, et une politique de sécurité qui désactive les anciennes versions TLS.
- **RDS**: définissez le paramètre qui exige SSL (`rds.force_ssl` pour PostgreSQL, `require_secure_transport` pour MySQL) et téléchargez le bundle CA de la Région afin que les clients puissent vérifier le serveur.
- **API Gateway** et les URL de fonction Lambda n'acceptent que HTTPS.

### Rotation des clés et des certificats

Pour les clés KMS gérées par le client, la rotation automatique crée un nouveau matériel de clé selon un calendrier (la valeur par défaut est chaque année, et vous pouvez choisir une période de 90 à 2 560 jours). L'ID et l'ARN de la clé restent identiques et l'ancien matériel demeure disponible pour déchiffrer les données plus anciennes. La rotation automatique s'applique aux clés symétriques dont le matériel est généré par KMS. Pour le matériel de clé importé et les clés asymétriques, la rotation est manuelle: vous créez une nouvelle clé et faites pointer un alias vers elle. Les clés gérées par AWS tournent automatiquement chaque année, les clés détenues par AWS selon le calendrier d'AWS.

### Secrets: Secrets Manager et Parameter Store

Les mots de passe et clés d'API n'ont pas leur place dans le code, les AMI ou les fichiers d'environnement. **AWS Secrets Manager** stocke les secrets chiffrés avec KMS, contrôle l'accès avec IAM et les politiques de ressources, réplique les secrets entre Régions et les fait tourner selon un calendrier avec une fonction Lambda. Il dispose de modèles de rotation intégrés pour Amazon RDS, Aurora, Redshift et DocumentDB. **Systems Manager Parameter Store** stocke la configuration et les secrets sous forme de String, StringList ou SecureString (KMS), avec un niveau standard gratuit, mais sans rotation native. Choisissez Secrets Manager lorsque la rotation et la réplication inter-Régions comptent, et Parameter Store pour une configuration simple à moindre coût.

## Comment cela fonctionne en pratique

Correction pour l'éditeur SaaS:

1. Demandez un certificat public dans ACM pour `app.example.com` avec la validation DNS. Dans Route 53, choisissez "Create records in Route 53" afin que l'enregistrement de validation existe de façon permanente.
2. Attachez le certificat à l'écouteur HTTPS de l'ALB (et un second certificat dans `us-east-1` à CloudFront).
3. Définissez la politique de spectateur CloudFront pour rediriger vers HTTPS et la politique d'origine sur HTTPS uniquement.
4. Activez l'application de SSL dans le groupe de paramètres RDS et mettez à jour la chaîne de connexion de l'application pour vérifier le certificat du serveur.
5. Déplacez le mot de passe de la base de données dans Secrets Manager. Activez la rotation tous les 30 jours à l'aide du modèle RDS et faites en sorte que l'application récupère le secret au démarrage.
6. Ajoutez une alarme Amazon EventBridge ou CloudWatch sur la métrique ACM `DaysToExpiry` pour les certificats importés.

```bash
aws acm request-certificate --domain-name app.example.com --validation-method DNS
aws secretsmanager rotate-secret --secret-id prod/app/db --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:SecretsManagerRDSRotation --rotation-rules AutomaticallyAfterDays=30
```

Le code de l'application récupère la valeur actuelle afin de continuer à fonctionner après chaque rotation:

```python
import boto3, json
secret = boto3.client("secretsmanager").get_secret_value(SecretId="prod/app/db")
creds = json.loads(secret["SecretString"])
```

## Pièges courants

- **Importer des certificats manuellement.** Ils expirent. Utilisez des certificats publics ACM avec validation DNS.
- **Demander le certificat CloudFront dans la mauvaise Région.** Il doit se trouver dans USA Est (Virginie du Nord).
- **Essayer d'exporter un certificat public ACM pour un serveur EC2.** Terminez TLS sur un équilibreur de charge ou utilisez un certificat installable.
- **Supposer que Direct Connect est chiffré.** Il est privé, pas chiffré.
- **Coder en dur les mots de passe de base de données.** Ils ne peuvent pas tourner sans redéploiement. Utilisez Secrets Manager.
- **Oublier de mettre à jour les clients après rotation.** Les applications doivent récupérer le secret à nouveau et ne pas le mettre en cache indéfiniment.

## Points clés de l'examen

- Choisissez ACM pour les certificats gérés et retenez la règle de Région pour CloudFront.
- Imposez HTTPS en périphérie, dans les politiques S3 et dans les connexions aux bases de données.
- Ajoutez le chiffrement aux liaisons hybrides (VPN sur Direct Connect).
- Choisissez Secrets Manager pour la rotation automatique et Parameter Store pour la configuration simple.
- Distinguez la rotation KMS automatique de la rotation manuelle.

## Résumé

- Chiffrez chaque saut: client vers périphérie, périphérie vers origine, niveau à niveau et liaisons hybrides.
- ACM délivre et renouvelle les certificats pour les services intégrés. La validation DNS maintient les renouvellements automatiques.
- Imposez TLS via les règles d'écouteur, les politiques de spectateur, `aws:SecureTransport` et les paramètres de base de données.
- Les clés KMS gérées par le client peuvent tourner automatiquement. Les clés importées et asymétriques tournent manuellement.
- Secrets Manager fait tourner les secrets et les réplique. Parameter Store est plus léger et n'a pas de rotation native.
- Direct Connect nécessite une couche supplémentaire si le chiffrement est requis.
