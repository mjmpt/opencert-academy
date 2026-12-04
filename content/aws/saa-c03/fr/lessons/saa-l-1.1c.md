---
id: saa-l-1.1c
exam: saa-c03
lang: fr
title: "Sécurité multi-comptes: Organizations, SCP, Control Tower, Identity Center et fédération"
summary: "Concevez une stratégie de sécurité pour de nombreux comptes AWS avec Organizations, les politiques de contrôle de service, Control Tower, IAM Identity Center et la fédération d'annuaires."
---

## Scénario

Une entreprise de technologie financière est passée de 3 à 40 comptes AWS en deux ans. Chaque compte possède ses propres utilisateurs IAM. Certaines équipes ont désactivé CloudTrail pour économiser de l'argent, un compte s'exécute dans une Région non approuvée et l'équipe d'audit ne parvient pas à obtenir la liste de qui peut accéder à quoi. Le CISO demande une structure où les nouveaux comptes arrivent avec des garde-fous déjà en place, où le personnel se connecte une seule fois et où certaines actions sont bloquées pour tout le monde, y compris les administrateurs de compte.

## Ce qu'il faut savoir

### Pourquoi plusieurs comptes

Un compte AWS constitue la frontière d'isolation la plus forte pour les permissions, les quotas, la facturation et le rayon d'impact. Les entreprises séparent les comptes par environnement (production, test), par charge de travail, par équipe et par fonction (sécurité, journalisation, services partagés). Une compromission ou une erreur dans un compte ne se propage pas dans un autre. Le coût réside dans la charge de gestion, qu'AWS Organizations, Control Tower et IAM Identity Center sont conçus pour supprimer.

### AWS Organizations

AWS Organizations vous permet de créer ou d'inviter des comptes au sein d'une **organisation** dotée d'un **compte de gestion** au sommet. Les comptes se trouvent dans des **unités d'organisation (OU)**, qui peuvent être imbriquées. Vous attachez des politiques à la racine, à une OU ou à un compte, et les politiques sont héritées vers le bas. Organizations offre également la facturation consolidée, de sorte qu'un compte payeur reçoit la facture combinée et que les remises sur volume s'appliquent entre les comptes. Organizations prend en charge plusieurs types de politiques, notamment les politiques de contrôle de service (SCP), les politiques de balisage, les politiques de sauvegarde et les politiques de désactivation des services d'IA.

Une disposition courante comprend des OU telles que Security, Infrastructure, Workloads (avec Prod et NonProd en dessous), Sandbox et Suspended. Le compte de gestion ne doit héberger aucune charge de travail. Réservez-le à la facturation et à l'administration de l'organisation.

### Politiques de contrôle de service

Une SCP est un garde-fou sur les permissions maximales disponibles pour les utilisateurs et rôles IAM dans les comptes membres. Propriétés importantes:

- Les SCP n'accordent jamais de permissions. Une identité a besoin à la fois d'une autorisation dans ses propres politiques et d'aucun blocage de la SCP.
- Les SCP s'appliquent à chaque mandant du compte membre, y compris l'utilisateur root du compte. Elles ne s'appliquent pas au compte de gestion.
- Elles n'affectent pas les rôles liés à un service.
- Les permissions effectives correspondent à l'intersection des SCP à chaque niveau, de la racine jusqu'au compte.
- Deux stratégies courantes existent. La **liste de refus** (deny list) conserve la politique par défaut `FullAWSAccess` et ajoute des refus explicites. La **liste d'autorisation** (allow list) supprime `FullAWSAccess` et répertorie uniquement les services autorisés. Les listes de refus sont plus simples à maintenir.

Utilisations typiques des SCP: empêcher de quitter l'organisation, empêcher la désactivation de CloudTrail, GuardDuty ou Config, restreindre les Régions avec `aws:RequestedRegion`, exiger le chiffrement et bloquer la création d'utilisateurs IAM avec clés d'accès.

### AWS Control Tower

Control Tower configure et gouverne un environnement multi-comptes, appelé **landing zone**, à l'aide de plans de référence respectant les bonnes pratiques. Il crée la structure d'OU, un compte d'archivage des journaux et un compte d'audit, active CloudTrail et Config sur tous les comptes, et configure IAM Identity Center. Les **contrôles** (anciennement appelés garde-fous) sont préventifs (implémentés sous forme de SCP ou de politiques de contrôle de ressources), détectifs (implémentés avec des règles AWS Config) ou proactifs (hooks CloudFormation). **Account Factory** provisionne de nouveaux comptes conformes à la ligne de base. Choisissez Control Tower lorsque vous souhaitez une ligne de base gouvernée sans la construire vous-même, et Organizations seul lorsque vous avez besoin d'une structure personnalisée et que vous gérerez la ligne de base par code.

### IAM Identity Center

IAM Identity Center est la méthode recommandée pour offrir à vos collaborateurs un accès par authentification unique (SSO) aux comptes et applications AWS. Il repose sur Organizations. Vous connectez une source d'identité: le répertoire intégré d'Identity Center, Active Directory (via AWS Managed Microsoft AD ou AD Connector), ou un fournisseur d'identité externe prenant en charge SAML 2.0 avec provisionnement SCIM. Vous créez ensuite des **ensembles de permissions** (permission sets), qui sont des modèles de politiques, et vous attribuez des utilisateurs ou des groupes à des comptes avec un ensemble de permissions. Identity Center crée un rôle dans chaque compte cible et les utilisateurs obtiennent des informations d'identification à durée de vie limitée via le portail d'accès ou la CLI (`aws sso login`).

### Fédération et services d'annuaire

Utilisez la fédération lorsque les identités résident déjà dans un annuaire d'entreprise. Deux voies:

| Besoin | Choix |
|---|---|
| Accès des collaborateurs à de nombreux comptes et applications | IAM Identity Center avec l'IdP d'entreprise ou AD |
| Un seul compte, un IdP SAML existant, sans Identity Center | Fournisseur d'identité SAML IAM et un rôle par groupe |
| Charges de travail Windows nécessitant Active Directory dans AWS | AWS Managed Microsoft AD, avec une relation d'approbation vers l'AD sur site si nécessaire |
| Relayer les connexions vers un AD sur site existant sans copier de données | AD Connector |
| Connexion des clients de votre application | Amazon Cognito (un problème différent de l'accès des collaborateurs) |

### Partage de ressources entre comptes

AWS Resource Access Manager (RAM) partage des ressources telles que des sous-réseaux VPC, des attachements Transit Gateway, des règles Route 53 Resolver et des configurations License Manager avec d'autres comptes ou OU, sans les copier. Le partage au sein de l'organisation peut être activé une seule fois, et aucune invitation n'est nécessaire. Un compte de services partagés possède un VPC et partage ses sous-réseaux avec les comptes de charges de travail, de sorte que chaque équipe lance des ressources dans des sous-réseaux dont elle n'est pas propriétaire.

## Comment cela fonctionne en pratique

Exemple de SCP qui bloque les actions en dehors de deux Régions approuvées, avec des exceptions pour les services globaux, et protège les services de sécurité contre la désactivation. Elle est attachée à l'OU Workloads.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

Étapes de déploiement:

1. Activez Control Tower dans le compte de gestion et choisissez la Région d'accueil et les Régions gouvernées.
2. Déplacez les comptes existants dans les nouvelles OU (inscrivez-les) afin qu'ils reçoivent la ligne de base.
3. Connectez le fournisseur d'identité de l'entreprise à IAM Identity Center et activez SCIM pour synchroniser les groupes.
4. Créez des ensembles de permissions (ReadOnly, Developer, Admin) et attribuez les groupes aux comptes.
5. Attachez la SCP à l'OU Workloads après l'avoir testée sur une OU Sandbox. Une SCP erronée peut verrouiller un compte entier.
6. Supprimez les anciens utilisateurs IAM après avoir confirmé l'accès SSO.

## Pièges courants

- **Attendre d'une SCP qu'elle accorde des accès.** Elle ne fait que limiter. Sans autorisation dans IAM, rien ne fonctionne.
- **Attacher d'abord une SCP stricte à la racine.** Testez dans une OU Sandbox. Un mauvais refus bloque tout ce qui se trouve en dessous.
- **Oublier que les SCP ignorent le compte de gestion.** N'y placez aucune charge de travail.
- **Utiliser des utilisateurs IAM dans chaque compte au lieu d'Identity Center.** Cela multiplie les identifiants et le travail d'audit.
- **Confondre Cognito et Identity Center.** Cognito est destiné aux clients de votre application, Identity Center à vos collaborateurs.
- **SCP en liste d'autorisation sans suffisamment de services.** Cela casse silencieusement les nouveaux services. Privilégiez les listes de refus sauf si le régime de conformité impose une liste d'autorisation.

## Points clés de l'examen

- Recommandez Organizations avec des OU et des SCP pour les garde-fous à l'échelle de l'organisation.
- Choisissez Control Tower pour une landing zone gouvernée et Account Factory pour les nouveaux comptes.
- Choisissez IAM Identity Center pour le SSO des collaborateurs, et la bonne option d'annuaire (Managed AD, AD Connector, IdP externe).
- Prédisez les permissions effectives comme l'intersection des politiques IAM et des SCP.
- Sélectionnez RAM pour partager des ressources telles que des sous-réseaux sans les copier.

## Résumé

- Plusieurs comptes apportent l'isolation. Organizations ajoute la structure, la facturation consolidée et les politiques.
- Les SCP plafonnent les permissions pour chaque mandant dans les comptes membres, y compris root, mais n'accordent jamais de droits.
- Control Tower construit et gouverne une landing zone avec des contrôles préventifs, détectifs et proactifs.
- IAM Identity Center offre le SSO des collaborateurs avec des ensembles de permissions entre les comptes.
- Choisissez l'option d'annuaire qui correspond au système d'identité existant.
- RAM partage des ressources entre les comptes sans duplication.
