---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: fr
title: "Chiffrer les données en transit : TLS, ACM, rotation des clés et secrets"
summary: "Sécurisez les données en transit avec TLS et AWS Certificate Manager, imposez HTTPS et gérez le renouvellement des certificats et la rotation des secrets."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scénario

Un fournisseur SaaS sert ses clients en HTTPS via un Application Load Balancer et CloudFront. Le trimestre dernier, un certificat expiré a mis la page de connexion hors ligne pendant trois heures parce qu'un développeur l'avait chargé manuellement. L'application communique aussi avec une base de données RDS via une connexion non chiffrée, et les mots de passe de base de données n'ont pas changé depuis le lancement du système. L'équipe souhaite des certificats à renouvellement automatique, un chiffrement sur chaque saut et des secrets à rotation automatique.

## Ce qu'il faut savoir

### Chiffrement en transit

Les données en transit traversent les réseaux entre les utilisateurs et votre périphérie, entre vos niveaux et entre votre site et AWS. TLS (Transport Layer Security) assure confidentialité, intégrité et authentification du serveur. Planifiez le chiffrement sur quatre chemins :

1. **Client vers périphérie** : HTTPS sur CloudFront, ALB, NLB (listener TLS) ou API Gateway.
2. **Périphérie vers origine** : CloudFront vers ALB ou S3 en HTTPS. Définissez la politique de protocole d'origine sur HTTPS uniquement.
3. **Entre niveaux** : application vers base de données avec TLS, application vers SQS ou S3 via des endpoints HTTPS.
4. **Liens hybrides** : Site-to-Site VPN (IPsec) chiffre le trafic. Direct Connect est privé mais non chiffré par défaut : ajoutez un VPN par-dessus ou utilisez MACsec sur les connexions dédiées compatibles.

### AWS Certificate Manager

ACM provisionne, stocke et renouvelle des certificats X.509 destinés aux services AWS. Les options de certificats comprennent les choix suivants.

| Type | Source | Renouvellement | Où l'utiliser |
|---|---|---|---|
| Certificat public émis par ACM | CA approuvée par Amazon | Automatique pour les certificats éligibles validés par DNS | CloudFront, ALB, NLB, API Gateway, App Runner et autres services intégrés |
| Certificat importé | Votre propre CA ou fournisseur | Vous renouvelez et réimportez | Mêmes services, mais renouvellement manuel |
| Certificat privé (AWS Private CA) | Votre hiérarchie de CA privée | Renouvellement géré pour les certificats privés émis par ACM | Charges de travail internes, appareils, maillages de services |

Les certificats publics d'ACM sont gratuits pour les services intégrés. Sélectionnez l'option payante de certificat public exportable lors de la demande lorsque le certificat doit être installé sur une infrastructure gérée par le client. ACM peut renouveler un certificat exportable éligible validé par DNS. Votre pipeline de déploiement doit encore installer le certificat renouvelé sur le serveur. Un certificat importé requiert un processus distinct de renouvellement et de réimportation. La **validation DNS** via un enregistrement CNAME dans Route 53 est privilégiée, car elle permet à ACM de renouveler sans intervention humaine. Pour CloudFront, le certificat doit être demandé dans US East (N. Virginia). Pour un ALB régional, il doit résider dans la même Région que l'équilibreur.

### Imposer le chiffrement

- **S3** : une politique de compartiment avec `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` et un Deny explicite bloque HTTP en clair.
- **CloudFront** : politique de protocole lecteur « Redirect HTTP to HTTPS » ou « HTTPS only ».
- **ALB** : un listener HTTP sur le port 80 redirigeant vers 443 et une politique de sécurité désactivant les anciennes versions TLS.
- **RDS** : activez le paramètre imposant SSL (`rds.force_ssl` pour PostgreSQL, `require_secure_transport` pour MySQL) et téléchargez le bundle CA de la Région pour que les clients vérifient le serveur.
- **API Gateway** et les URL de fonctions Lambda acceptent uniquement HTTPS.

### Rotation des clés et certificats

Pour les clés KMS gérées par le client, la rotation automatique crée un nouveau matériel de clé selon un calendrier (par défaut chaque année, avec une période de 90 à 2 560 jours). L'ID de clé et l'ARN restent identiques et l'ancien matériel demeure disponible pour déchiffrer les données antérieures. La rotation automatique s'applique aux clés symétriques à matériel généré par KMS. Pour les clés asymétriques, effectuez une rotation manuelle en créant une nouvelle clé et en mettant à jour les appelants ou alias. Les clés symétriques éligibles avec matériel importé prennent en charge la rotation à la demande après import d'un nouveau matériel. Les clés gérées par AWS tournent automatiquement chaque année, et les clés appartenant à AWS selon le calendrier d'AWS.

### Secrets : Secrets Manager et Parameter Store

Les mots de passe et clés API n'ont pas leur place dans le code, les AMI ou les fichiers d'environnement. **AWS Secrets Manager** stocke les secrets chiffrés avec KMS, contrôle l'accès par politiques IAM et de ressources, réplique les secrets entre Régions et les fait tourner selon un calendrier via une rotation gérée prise en charge ou une fonction Lambda. Il propose des modèles intégrés de rotation pour Amazon RDS, Aurora, Redshift et DocumentDB. **Systems Manager Parameter Store** stocke la configuration et les secrets en String, StringList ou SecureString (KMS), avec une offre standard gratuite, mais sans rotation native. Choisissez Secrets Manager lorsque la rotation et la réplication inter-Régions comptent, et Parameter Store pour une configuration simple à moindre coût.

## Comment cela fonctionne en pratique

Correction pour le fournisseur SaaS :

1. Demandez un certificat public dans ACM pour `app.example.com` avec validation DNS. Dans Route 53, choisissez « Create records in Route 53 » afin que l'enregistrement de validation existe en permanence.
2. Attachez le certificat au listener HTTPS de l'ALB (et un second certificat dans `us-east-1` à CloudFront).
3. Réglez la politique lecteur CloudFront sur la redirection vers HTTPS et la politique d'origine sur HTTPS uniquement.
4. Activez l'imposition SSL dans le groupe de paramètres RDS et mettez à jour la chaîne de connexion applicative pour vérifier le certificat serveur.
5. Déplacez le mot de passe de base de données dans Secrets Manager. Activez une rotation tous les 30 jours avec le modèle RDS et faites rafraîchir le secret par l'application lors des changements d'identifiants.
6. Ajoutez une alarme CloudWatch sur la métrique ACM `DaysToExpiry` pour les certificats importés. Attribuez un responsable de suivi avant la clôture de la fenêtre de changement.

Adapté de l'exemple AWS CLI `describe-certificate`. Remplacez par un ARN de certificat de votre compte de formation et utilisez un rôle en lecture seule doté de `acm:DescribeCertificate` sur cet ARN. La requête projette uniquement les métadonnées du certificat.

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

Consignez la date d'expiration et comparez l'ARN du certificat à celui réellement attaché à la distribution CloudFront. Vérifiez le listener d'origine séparément dans sa Région. Un certificat public issu d'un autre émetteur peut encore afficher `ISSUED` dans ACM tout en restant non éligible au renouvellement géré par ACM. Un inventaire de certificats et une alerte d'expiration sont utiles dans les deux cas.

Lors d'une répétition de formation, la vérification publique côté lecteur réussit, mais la sonde service vers base de données indique ne pas pouvoir vérifier le nom du serveur. Conservez le listener existant et ajustez le client de base de données avec le bon endpoint RDS et le bon bundle de confiance. Répétez ensuite la sonde depuis le sous-réseau applicatif avant d'activer TLS obligatoire pour toute la flotte.

## Pièges courants

- **Importer des certificats à la main.** Ils expirent. Utilisez des certificats publics ACM avec validation DNS.
- **Demander le certificat CloudFront dans la mauvaise Région.** Il doit être dans US East (N. Virginia).
- **Négliger l'option d'exportation lors de l'émission.** Sélectionnez à l'avance un certificat exportable pour un serveur auto-géré ou utilisez un listener intégré à ACM.
- **Supposer que Direct Connect est chiffré.** Il est privé, pas chiffré.
- **Coder en dur les mots de passe de base de données.** Ils ne peuvent pas tourner sans redéploiement. Utilisez Secrets Manager.
- **Oublier de mettre à jour les clients après rotation.** Les applications doivent relire le secret et ne pas le garder en cache indéfiniment.

## Objectif d'examen

- Choisir ACM pour les certificats gérés et connaître la règle de Région pour CloudFront.
- Imposer HTTPS en périphérie, dans les politiques S3 et sur les connexions de base de données.
- Ajouter du chiffrement aux liens hybrides (VPN sur Direct Connect).
- Choisir Secrets Manager pour la rotation automatique et Parameter Store pour une configuration simple.
- Distinguer la rotation automatique et manuelle de KMS.

## Résumé

- Chiffrez chaque saut : client vers périphérie, périphérie vers origine, entre niveaux et liens hybrides.
- ACM émet et renouvelle des certificats pour les services intégrés. La validation DNS garde les renouvellements automatiques.
- Imposez TLS via les règles de listener, politiques lecteur, `aws:SecureTransport` et paramètres de base de données.
- Les clés KMS gérées par le client peuvent tourner automatiquement. Les clés asymétriques exigent un remplacement manuel. Le matériel symétrique importé éligible prend en charge la rotation à la demande.
- Secrets Manager fait tourner et réplique les secrets. Parameter Store est plus léger et sans rotation native.
- Direct Connect nécessite une couche supplémentaire si le chiffrement est requis.
