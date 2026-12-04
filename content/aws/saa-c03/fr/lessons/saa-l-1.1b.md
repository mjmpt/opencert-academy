---
id: saa-l-1.1b
exam: saa-c03
lang: fr
title: "Rôles, STS et accès inter-comptes: contrôle d'accès basé sur les rôles"
summary: "Utilisez les rôles IAM, AWS STS, le changement de rôle, les ID externes et les politiques basées sur les ressources pour accorder un accès temporaire et délimité dans un compte et entre comptes."
---

## Scénario

Un détaillant héberge ses charges de travail de production dans un compte AWS et l'équipe d'analyse dans un autre. L'équipe d'analyse a besoin d'un accès en lecture à un compartiment S3 de production et à une table DynamoDB, et un fournisseur tiers de surveillance a besoin d'un accès en lecture seule aux métriques CloudWatch. La configuration actuelle comporte un utilisateur IAM par analyste en production, avec des clés partagées dans un canal de discussion. L'équipe de sécurité souhaite que chaque accès soit temporaire, auditable et révocable en une seule étape.

## Ce qu'il faut savoir

### Ce qu'est un rôle

Un rôle IAM possède deux types de politiques. La **politique de permissions** indique ce que le rôle peut faire. La **politique d'approbation** (une politique basée sur les ressources attachée au rôle) indique qui peut l'assumer. Un rôle ne possède ni mot de passe ni clés d'accès à long terme. Un mandant (principal) qui l'assume appelle AWS Security Token Service (STS), et STS renvoie des informations d'identification temporaires: un ID de clé d'accès, une clé d'accès secrète et un jeton de session, valables pendant une durée limitée. La durée de session par défaut pour `AssumeRole` est d'une heure, et la durée maximale de session du rôle est configurable (jusqu'à 12 heures).

Le mandant qui assume un rôle peut être un utilisateur ou un rôle IAM dans le même compte, un mandant dans un autre compte, un service AWS (par exemple le service Lambda ou EC2) ou un fournisseur d'identité externe via la fédération.

### Opérations STS à connaître

| API | Utilisation |
|---|---|
| `AssumeRole` | Un mandant dans votre compte ou un autre compte prend un rôle. L'appel courant pour l'accès inter-comptes. |
| `AssumeRoleWithSAML` | Un utilisateur authentifié par un fournisseur d'identité SAML 2.0 prend un rôle. |
| `AssumeRoleWithWebIdentity` | Un utilisateur authentifié par un fournisseur d'identité Web (par exemple OIDC) prend un rôle. Amazon Cognito encapsule cet appel pour les applications mobiles et Web. |
| `GetSessionToken` | Un utilisateur IAM obtient des informations d'identification temporaires, souvent pour prouver la MFA. |
| `GetFederationToken` | Un courtier personnalisé obtient des informations d'identification pour un utilisateur fédéré. |

### Rôles de service, profils d'instance et rôles liés à un service

Un **rôle de service** est un rôle qu'un service AWS assume pour agir dans votre compte, par exemple un rôle utilisé par CloudFormation pour créer des ressources. Un **profil d'instance** est le conteneur qui transmet un rôle à une instance EC2, de sorte que l'application lit les informations d'identification depuis le service de métadonnées d'instance et ne stocke jamais de clés. Les fonctions Lambda disposent d'un rôle d'exécution. Les tâches ECS disposent d'un rôle de tâche. Un **rôle lié à un service** est prédéfini par un service, il est créé pour vous et vous ne pouvez pas modifier ses permissions. Les pods EKS peuvent obtenir des rôles pour les comptes de service, afin que chaque charge de travail dispose de ses propres permissions.

### Accès inter-comptes avec des rôles

Il existe deux façons de permettre à un autre compte d'utiliser une ressource.

1. **Rôle dans le compte de la ressource.** Le compte de production crée un rôle dont la politique d'approbation désigne le compte d'analyse (ou un rôle spécifique dans celui-ci). Les analystes assument ce rôle et la politique de permissions limite ce qu'ils peuvent lire. Leur politique basée sur l'identité dans le compte d'analyse doit également autoriser `sts:AssumeRole` sur l'ARN de ce rôle. Lorsqu'ils assument le rôle, ils abandonnent leurs permissions d'origine pour la session et utilisent uniquement celles du rôle.
2. **Politique basée sur les ressources.** Certains services vous permettent de désigner directement un mandant d'un autre compte dans la politique de ressource (politique de compartiment S3, politique de file d'attente SQS, politique de clé KMS, politique de rubrique SNS, politique de ressource Lambda). L'appelant conserve sa propre identité et ses propres permissions. Pour une requête inter-comptes, les deux côtés doivent l'autoriser: la politique de ressource dans le compte propriétaire et une politique basée sur l'identité dans le compte de l'appelant.

Les rôles conviennent aux situations où une personne ou un outil a besoin de plusieurs services dans l'autre compte. Les politiques de ressources conviennent à une ressource unique utilisée par de nombreux comptes, ou aux services où l'appelant doit conserver sa propre identité, par exemple un compartiment S3 recevant des journaux de plusieurs comptes.

### Tiers et problème du député confus

Lorsqu'un fournisseur assume un rôle dans votre compte, il existe un risque appelé **député confus** (confused deputy): un autre client du même fournisseur pourrait amener ce fournisseur à utiliser son propre ARN de rôle contre votre compte. La défense est l'**ID externe**. Vous générez une valeur unique, ajoutez une condition `sts:ExternalId` à la politique d'approbation et transmettez la valeur au fournisseur. Le fournisseur doit la présenter lorsqu'il assume le rôle. Dans le même esprit, utilisez les conditions `aws:SourceArn` et `aws:SourceAccount` lorsqu'un service AWS agit en votre nom.

### Changement de rôle dans la console

Un utilisateur connecté avec un compte peut basculer vers un rôle dans un autre compte. La console affiche le rôle actif dans la bannière et l'utilisateur peut revenir en arrière. CloudTrail enregistre les appels `AssumeRole` avec l'identité d'origine, ce qui vous permet de tracer qui a fait quoi. Définir un nom de session ou exiger `sts:SourceIdentity` aide à garder cette piste claire.

### Limiter qui peut assumer un rôle

Les conditions des politiques d'approbation peuvent exiger la MFA (`aws:MultiFactorAuthPresent`), limiter à votre organisation (`aws:PrincipalOrgID`) et restreindre à des mandants nommés. Privilégiez la désignation d'un rôle ou d'une organisation, et évitez de faire confiance à la racine (`root`) d'un compte entier à moins de contrôler également ce que les administrateurs de ce compte délèguent.

## Comment cela fonctionne en pratique

Objectif: les analystes du compte `222233334444` lisent le compartiment `orders-prod` dans le compte de production `111122223333`.

Politique d'approbation sur le rôle de production `AnalyticsReadOnly`:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "AWS": "arn:aws:iam::222233334444:role/AnalystsFederated" },
    "Action": "sts:AssumeRole",
    "Condition": { "Bool": { "aws:MultiFactorAuthPresent": "true" } }
  }]
}
```

Politique de permissions sur le même rôle:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject", "s3:ListBucket"],
    "Resource": ["arn:aws:s3:::orders-prod", "arn:aws:s3:::orders-prod/*"]
  }]
}
```

Un analyste exécute ensuite:

```bash
aws sts assume-role \
  --role-arn arn:aws:iam::111122223333:role/AnalyticsReadOnly \
  --role-session-name asmith-q3-report
```

La réponse contient des informations d'identification temporaires qui expirent. Pour supprimer l'accès, supprimez la relation d'approbation ou le rôle. Aucune clé n'existe nulle part, rien n'a donc besoin d'être traqué.

Pour le fournisseur de surveillance, créez un rôle avec `CloudWatchReadOnlyAccess` et une politique d'approbation désignant le compte du fournisseur avec une condition `StringEquals` sur `sts:ExternalId`. Envoyez l'ID externe via un canal sécurisé et ne le réutilisez jamais entre fournisseurs.

## Pièges courants

- **N'accorder que la moitié de la permission inter-comptes.** Une politique d'approbation de rôle sans autorisation dans le compte de l'appelant (ou une politique de compartiment sans autorisation côté appelant) échoue toujours. Vérifiez les deux côtés.
- **Des clés pour des tiers.** Ne créez pas d'utilisateurs IAM pour les fournisseurs. Utilisez un rôle avec un ID externe.
- **Durées de session longues par défaut.** Gardez des sessions courtes sauf si une tâche en exige réellement davantage, et attendez-vous à ce que les sessions de rôles enchaînés soient limitées à une heure.
- **Faire confiance à `root` d'un autre compte de manière trop permissive.** N'importe quel administrateur de ce compte peut alors déléguer l'accès. Désignez un rôle précis lorsque vous le pouvez.
- **Confondre approbation et permissions.** La politique d'approbation décide qui peut assumer. La politique de permissions décide ce que la session peut faire.
- **Stocker manuellement des informations d'identification d'instance.** Utilisez le profil d'instance. Ne copiez jamais les informations d'identification d'un rôle dans un fichier.

## Points clés de l'examen

- Choisissez les rôles avec des informations d'identification temporaires plutôt que des utilisateurs IAM pour les charges de travail, l'accès inter-comptes et les tiers.
- Expliquez la différence entre politique d'approbation et politique de permissions, et quand un ID externe est requis.
- Choisissez entre un rôle inter-comptes et une politique basée sur les ressources.
- Identifiez l'appel STS qui correspond à SAML, à l'identité Web et à l'accès inter-comptes simple.
- Concevez un contrôle d'accès basé sur les rôles qui soit auditable via CloudTrail.

## Résumé

- Un rôle possède une politique d'approbation (qui) et des permissions (quoi). STS délivre des informations d'identification temporaires.
- EC2 utilise des profils d'instance, Lambda utilise des rôles d'exécution, ECS utilise des rôles de tâche.
- L'accès inter-comptes fonctionne via un rôle assumable ou une politique basée sur les ressources, et les deux comptes doivent l'autoriser.
- Utilisez un ID externe pour les tiers afin d'éviter le problème du député confus.
- Les conditions sur les politiques d'approbation (MFA, ID d'organisation, ARN source) restreignent qui peut assumer un rôle.
- L'accès temporaire est révocable en une seule étape, et CloudTrail enregistre chaque prise de rôle.
