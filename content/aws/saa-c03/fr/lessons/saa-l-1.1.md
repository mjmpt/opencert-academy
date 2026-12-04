---
id: saa-l-1.1
exam: saa-c03
lang: fr
title: "Sécurisation de l'accès aux ressources AWS: identités IAM, politiques et logique d'évaluation"
summary: "Définissez qui et quoi peut accéder aux ressources AWS: utilisateur root, utilisateurs IAM, groupes, politiques, MFA et comment AWS décide d'autoriser ou de refuser."
---

## Scénario

Une entreprise de médias gère 14 comptes AWS. Des développeurs conservent des clés d'accès à longue durée de vie sur leurs ordinateurs portables. Un ingénieur de support détient le mot de passe de l'utilisateur root du compte principal dans un tableur partagé. Une nouvelle règle de conformité stipule que personne ne doit disposer de plus d'accès que nécessaire pour son travail, que chaque utilisateur humain utilise la MFA et qu'un développeur capable de créer des rôles IAM ne doit pas pouvoir s'octroyer des droits d'administrateur. On vous demande de repenser le modèle d'autorisation avant le prochain audit.

## Ce qu'il faut savoir

### Les identités dans un compte

Chaque compte AWS démarre avec un **utilisateur root**, l'identité liée à l'adresse e-mail utilisée pour créer le compte. Il dispose d'un accès complet et sans restriction, et certaines tâches ne peuvent être effectuées que par lui, comme la clôture du compte ou la modification du plan de support. Traitez-le comme une identité de secours d'urgence. Activez la MFA, supprimez toutes ses clés d'accès, stockez les informations d'identification dans un coffre-fort et ne l'utilisez pas pour le travail quotidien.

Un **utilisateur IAM** est une identité à long terme dotée d'un nom et d'informations d'identification (mot de passe de console, clés d'accès ou les deux). La bonne pratique AWS consiste à éviter les utilisateurs IAM pour les personnes et à privilégier la fédération avec des informations d'identification temporaires. Les utilisateurs IAM existent toujours pour les outils hérités qui ne peuvent pas assumer un rôle. Un **groupe IAM** est un ensemble d'utilisateurs IAM. Vous y attachez des politiques et chaque membre en hérite. Un groupe ne peut pas être un mandant (principal) dans une politique de ressource, et les groupes ne peuvent pas contenir d'autres groupes.

Un **rôle IAM** est une identité dotée de permissions mais sans informations d'identification permanentes. Quiconque ou quoi que ce soit autorisé à l'assumer reçoit des informations d'identification temporaires. Les rôles sont abordés dans la leçon suivante. Pour cette leçon, rappelez-vous que les utilisateurs doivent accéder à AWS par le biais d'un rôle ou d'IAM Identity Center, et que les charges de travail doivent utiliser des rôles.

### Politiques: le langage des permissions

Une politique est un document JSON composé de déclarations (statements). Chaque déclaration possède un `Effect` (Allow ou Deny), une `Action`, une `Resource` et éventuellement un `Principal` et une `Condition`. AWS définit plusieurs types de politiques, et l'examen s'attend à ce que vous sachiez lequel répond à quel problème de conception.

| Type de politique | Attaché à | Ce qu'il fait |
|---|---|---|
| Politique basée sur l'identité | Utilisateur, groupe ou rôle | Accorde des permissions à cette identité. Des variantes gérées par AWS, gérées par le client et en ligne existent. |
| Politique basée sur les ressources | Une ressource telle qu'un compartiment S3, une file d'attente SQS ou une clé KMS | Accorde des permissions aux mandants répertoriés, y compris ceux d'autres comptes. |
| Limite de permissions | Utilisateur ou rôle | Définit les permissions maximales qu'une politique basée sur l'identité peut accorder à cette identité. Elle n'accorde rien par elle-même. |
| Politique de contrôle de service (SCP) | Racine d'organisation, OU ou compte | Définit les permissions maximales pour les comptes dans AWS Organizations. Elle n'accorde rien par elle-même. |
| Politique de session | Une session de rôle ou session fédérée | Limite davantage les permissions d'une session temporaire unique. |

Les politiques gérées par AWS constituent un bon point de départ. Les politiques gérées par le client sont préférables pour la production car vous contrôlez leur contenu et leur version, et vous pouvez les attacher à de nombreuses identités. Les politiques en ligne appartiennent à une seule identité et disparaissent avec elle. Utilisez-les uniquement lorsqu'un lien strict de un à un est recherché.

### Comment AWS évalue une requête

Lorsqu'un mandant effectue une requête, AWS construit un contexte de requête (qui, quelle action, quelle ressource, quelles conditions) et évalue toutes les politiques applicables. La logique est courte et mérite d'être mémorisée:

1. Par défaut, chaque requête est refusée. C'est le **refus implicite**.
2. Un **refus explicite** dans n'importe quelle politique applicable met fin à l'évaluation. Le refus l'emporte toujours.
3. Sinon, la requête nécessite une autorisation. Au sein d'un même compte, une autorisation dans une politique basée sur l'identité ou une politique basée sur les ressources suffit, tant qu'aucune limite, SCP ou politique de session ne la bloque.
4. Si l'identité possède une limite de permissions ou si le compte se trouve sous une SCP, l'action doit également être autorisée par ces politiques. La permission effective est l'intersection.

Les conditions affinent les déclarations. Les clés de condition courantes sont `aws:SourceIp`, `aws:MultiFactorAuthPresent`, `aws:PrincipalOrgID`, `aws:RequestedRegion` et `aws:SecureTransport`. Une condition permet d'indiquer "autoriser cela uniquement depuis la plage d'entreprise, uniquement avec la MFA, uniquement au sein de notre organisation".

### Authentification multifacteur (MFA)

La MFA ajoute une seconde preuve d'identité. AWS prend en charge les passkeys et les clés de sécurité FIDO, les applications d'authentification virtuelles et les jetons TOTP matériels. Pour l'utilisateur root et pour tout humain disposant d'un accès à la console, la MFA constitue la base minimale. Vous pouvez imposer la MFA avec une politique qui refuse toutes les actions, à l'exception de celles nécessaires pour configurer un appareil lorsque `aws:MultiFactorAuthPresent` est faux.

### Moindre privilège en pratique

Le moindre privilège consiste à accorder uniquement les permissions nécessaires à la tâche. Vous les connaissez rarement exactement dès le premier jour. La démarche habituelle consiste à démarrer avec une politique de fonction gérée par AWS, à observer ce qui est réellement utilisé, puis à restreindre. IAM Access Analyzer peut générer une politique à partir de l'activité CloudTrail, signaler les accès inutilisés et identifier les ressources partagées en dehors de votre compte ou de votre organisation. Examinez les informations de dernière utilisation pour les utilisateurs, les rôles et les clés d'accès, et supprimez ce qui est obsolète.

### Limites de permissions pour l'administration déléguée

Supposons que vous souhaitiez permettre aux développeurs de créer leurs propres rôles pour des fonctions Lambda sans pouvoir s'élever au rang d'administrateur. Donnez aux développeurs une politique qui autorise `iam:CreateRole` et `iam:AttachRolePolicy` uniquement lorsque la requête définit une limite de permissions spécifique, en utilisant la clé de condition `iam:PermissionsBoundary`. Tout rôle qu'ils créent est alors plafonné par cette limite, quelles que soient les politiques qu'ils y attachent.

## Comment cela fonctionne en pratique

Voici une politique qui refuse tout, sauf la configuration autonome de la MFA lorsque l'utilisateur n'a pas activé la MFA. Elle est attachée à un groupe nommé `Developers` en plus de la politique d'autorisation normale du groupe.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyAllExceptMfaSetupWithoutMfa",
      "Effect": "Deny",
      "NotAction": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ListMFADevices",
        "iam:ResyncMFADevice",
        "sts:GetSessionToken"
      ],
      "Resource": "*",
      "Condition": {
        "BoolIfExists": { "aws:MultiFactorAuthPresent": "false" }
      }
    }
  ]
}
```

Étapes pour appliquer la refonte du scénario:

1. Créez la MFA pour l'utilisateur root dans chaque compte, supprimez les clés d'accès root et stockez les identifiants dans un coffre-fort avec deux dépositaires nommés.
2. Remplacez les utilisateurs IAM par un accès fédéré (leçons suivantes). Lorsqu'un outil hérité nécessite toujours un utilisateur IAM, attribuez-lui une politique étroite et faites pivoter ses clés.
3. Placez les utilisateurs dans des groupes par fonction et attachez des politiques gérées par le client à ces groupes.
4. Ajoutez la politique d'application de la MFA ci-dessus à chaque groupe d'utilisateurs humains.
5. Créez une politique de limite de permissions répertoriant les services que les développeurs peuvent utiliser. Permettez au groupe `Developers` de créer des rôles uniquement avec cette limite attachée.
6. Activez IAM Access Analyzer. Examinez chaque mois ses résultats concernant l'accès externe et les permissions inutilisées.

Vous pouvez tester une politique avant de l'appliquer à l'aide du simulateur de politiques IAM ou via la CLI:

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:user/dev1 \
  --action-names s3:GetObject \
  --resource-arns arn:aws:s3:::reports-bucket/q3.csv
```

## Pièges courants

- **Utiliser l'utilisateur root pour les tâches de routine.** Créez un rôle administrateur ou un ensemble de permissions Identity Center et conservez l'utilisateur root pour les rares tâches qui l'exigent.
- **Croire qu'une limite ou une SCP accorde des accès.** Elles servent uniquement de plafond. Une identité a toujours besoin d'une autorisation dans ses propres politiques.
- **Oublier qu'un refus explicite l'emporte sur l'autorisation.** Un refus large dans une SCP ou une limite ne peut pas être supplanté par une autorisation étroite ailleurs.
- **Intégrer des clés d'accès dans le code ou les AMI.** Utilisez des rôles pour les charges de travail. Les clés fuient par le biais des dépôts, des journaux et des images.
- **Actions et ressources génériques (wildcards).** `"Action": "*", "Resource": "*"` est l'exact opposé du moindre privilège. Utilisez des actions, des ARN et des conditions spécifiques.
- **Ne jamais examiner les données de dernière utilisation.** Les utilisateurs et les clés inutilisés constituent un accès libre pour un attaquant. Supprimez-les.

## Points clés de l'examen

- Choisissez l'identité adaptée à un utilisateur humain, à une charge de travail et à un outil hérité, et justifiez l'évitement des clés à long terme.
- Appliquez la MFA et le durcissement de l'utilisateur root comme première réponse aux questions de protection des comptes.
- Décidez entre politiques basées sur l'identité et politiques basées sur les ressources, et utilisez des limites pour déléguer la création de rôles en toute sécurité.
- Parcourez la logique d'évaluation: refus implicite, refus explicite, intersection avec les limites et les SCP.
- Choisissez les outils de moindre privilège: IAM Access Analyzer, informations de dernière utilisation, simulateur de politiques.

## Résumé

- L'utilisateur root est réservé aux tâches d'urgence, protégé par la MFA et sans aucune clé d'accès.
- Les utilisateurs humains utilisent la fédération et les rôles. Les charges de travail utilisent des rôles. Les utilisateurs IAM avec clés constituent l'exception.
- Les politiques basées sur l'identité accordent des droits, les politiques basées sur les ressources accordent des droits inter-comptes, les limites et les SCP ne font que plafonner.
- Un refus explicite l'emporte toujours. Le comportement par défaut est un refus implicite.
- Des conditions telles que la MFA, l'IP source et l'ID d'organisation rendent les permissions précises.
- Utilisez Access Analyzer et les données de dernière utilisation pour maintenir les permissions au minimum.
