---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: fr
title: "Rôles, STS et accès inter-comptes : contrôle d'accès basé sur les rôles"
summary: "Configurez la confiance de rôle inter-comptes, limitez la session temporaire résultante et vérifiez l'accès à l'aide d'un rôle de test autorisé."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html
    title: "Delegate access across AWS accounts using IAM roles"
    checked: 2026-12-23
    expect: ["destination account", "originating account"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_common-scenarios_third-party.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-12-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-23
    expect: ["iam:passrole", "iam:passedtoservice"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html
    title: "AWS CLI reference: sts assume-role"
    checked: 2026-12-23
    expect: ["assumedroleuser", "role chaining", "durationseconds"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/get-caller-identity.html
    title: "AWS CLI reference: sts get-caller-identity"
    checked: 2026-12-23
    expect: ["account", "arn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un exécuteur de rapports a besoin d'accéder à deux comptes
Une entreprise de médias exécute des rapports avec un rôle de charge de travail dans un compte d'opérations. Les rapports mensuels organisés résident dans un compte financier distinct. L'équipe a besoin que l'exécuteur lise les rapports approuvés et laisse les données brutes et les téléversements hors de l'autorisation d'accès. La sécurité demande aussi comment distinguer l'activité de l'exécuteur de celle d'un employé disposant d'un rôle distinct dans le compte d'opérations.
:::

## Définissez séparément l'entrée dans le rôle et l'accès ultérieur

Un rôle IAM possède une politique de confiance qui définit qui ou quoi peut l'assumer. Ses politiques de permissions contribuent à déterminer ce que la session résultante peut faire. Les identifiants temporaires émis par AWS Security Token Service représentent la session de rôle assumée. L'application sous-jacente doit utiliser un fournisseur d'identifiants pris en charge pour obtenir et renouveler les identifiants temporaires. Les employés peuvent obtenir des sessions de rôle temporaires via la fédération d'identités. Les charges de travail reçoivent un rôle approprié du service qui les exécute, tel qu'un profil d'instance EC2, un rôle de tâche ECS ou un rôle d'exécution Lambda.

Pour l'accès inter-comptes via un rôle, le compte d'origine autorise l'appelant à invoquer `sts:AssumeRole` sur le rôle de destination prévu. La politique de confiance du rôle de destination autorise le principal d'origine à l'assumer sous réserve de toute condition. Une fois l'appel réussi, AWS évalue les tentatives d'accès qui utilisent la session du rôle de destination. La politique de confiance n'accorde pas d'accès aux données à elle seule. Examinez les permissions du rôle, la politique de ressource, les exigences du service et les contrôles de compte applicables.

| Question | Configuration à inspecter | Observation en répétition |
|---|---|---|
| L'exécuteur d'opérations peut-il démarrer une session de rôle financier ? | Permission d'origine d'assumer le rôle financier précis et confiance de destination | L'appel renvoie l'identité de session de rôle prévue |
| Cette session financière peut-elle lire l'objet S3 approuvé ? | Action et périmètre de ressource demandés par le rôle de destination, plus règles de ressource applicables | Le rapport de formation connu s'ouvre correctement |
| La session peut-elle lire un rapport de formation non approuvé ou en téléverser un ? | Restrictions de moindre privilège et contrôles côté ressource | Le service rejette les requêtes hors périmètre |
| Un employé hors du groupe d'acteurs approuvé peut-il emprunter le même chemin ? | Configuration d'origine et de destination pour le rôle réel de l'employé | La tentative d'assumer le rôle est refusée |

STS renvoie un jeton de session et une expiration avec les identifiants d'accès temporaires. Les applications ont besoin de tous les éléments requis et d'un plan de renouvellement avant expiration. Gardez les identifiants temporaires hors des journaux de support et des captures d'écran. Lorsqu'une session de rôle assume déjà un autre rôle, l'enchaînement de rôles CLI et API limite la session suivante à une heure. Un travail pouvant durer plus longtemps nécessite un mécanisme de renouvellement approuvé ou un autre chemin d'identifiants désigné.

## Adaptez l'exemple de rôle approuvé du fournisseur

Le [tutoriel de délégation inter-comptes AWS](https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html) décrit un acteur d'origine qui assume un rôle dans un compte de destination pour accéder à S3. Cet exemple fait confiance à un rôle de charge de travail nommé du compte d'origine. L'ID de compte et le nom du rôle sont des espaces réservés. La politique de confiance appartient au rôle de destination. Une politique de permissions de destination distincte doit autoriser les lectures d'objets approuvées spécifiques.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::111122223333:role/ReportRunnerTraining"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

Demandez à l'équipe propriétaire du compte d'accorder à son rôle `ReportRunnerTraining` le droit `sts:AssumeRole` vers l'ARN du rôle de destination prévu. Liez les permissions dans le compte de destination aux rapports synthétiques, puis définissez la durée maximale de session du rôle selon la tâche. Évitez une confiance globale pour toute une équipe lorsque la demande désigne un seul rôle d'automatisation. Pour la traçabilité, examinez l'événement d'origine et l'identité de session de destination dans CloudTrail. Utilisez un nom de session cohérent ou un schéma pris en charge d'identité source pour aider les opérateurs à relier l'activité à la tâche déclenchante.

Dans un sandbox autorisé à deux comptes, utilisez la [commande STS assume-role](https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html) avec le profil d'origine. Cet exemple demande une session courte et affiche uniquement son identifiant de rôle. C'est une vérification d'assomption, distincte d'un test d'actions sur les ressources. Si le rôle est configuré dans un profil d'identifiants AWS CLI approuvé, exécutez les vérifications de ressources via ce profil plutôt que d'afficher ou de copier manuellement les identifiants temporaires.

```bash
aws sts assume-role --profile operations-training \
  --role-arn arn:aws:iam::444455556666:role/ApprovedReportReaderTraining \
  --role-session-name reconciliation-test \
  --duration-seconds 900 \
  --query 'AssumedRoleUser.Arn' --output text
```

Avant de tester les ressources, exécutez `aws sts get-caller-identity` avec le profil du rôle de destination et vérifiez le compte et l'ARN de la session de rôle. Lisez ensuite un objet de formation approuvé et essayez la lecture ou l'écriture hors périmètre avec le même profil. La réussite d'une assomption de rôle ne prouve pas à elle seule que la lecture de l'objet est autorisée. Un problème de renouvellement d'identifiants peut aussi arrêter une tâche même si les politiques sont correctes. Incluez un test après l'expiration de la première session courte et confirmez que la charge de travail suit le chemin de renouvellement attendu.

## Gardez l'accès tiers et le passage de rôle limités à la tâche

Lorsqu'un service tiers assume des rôles clients au nom de plusieurs clients, utilisez le modèle external ID d'AWS avec une valeur unique à la relation client. Configurez la politique de confiance pour le principal attendu du fournisseur et l'external ID. La valeur identifie la relation pour la vérification de confiance. Traitez l'authentification IAM et les permissions limitées du rôle comme les contrôles protégeant les données. Demandez au fournisseur un test de formation réussi utilisant l'ID attribué et vérifiez le refus lorsque l'ID requis est absent dans le sandbox. Lors de la fin de la relation, supprimez l'entrée de confiance et examinez toute permission indépendante sur les ressources.

Passer un rôle à un service AWS est une opération distincte. Un rôle de déploiement peut avoir besoin de la permission `iam:PassRole` pour choisir le rôle d'exécution d'une fonction Lambda. Limitez cette permission aux ARN de rôle approuvés et au service AWS de destination lorsque pris en charge. Le service Lambda assume le rôle d'exécution selon sa politique de confiance. La personne qui déploie la fonction n'a pas besoin des permissions d'exécution de la fonction dans sa propre session. Incluez l'ARN du rôle d'exécution approuvé et le service récepteur dans la revue de déploiement.

:::exam-lens Suivez le principal à chaque transfert
Vérifiez qui peut assumer le rôle, quelle session AWS crée et ce que cette session peut faire. Pour la délégation à un tiers, vérifiez l'external ID attendu côté confiance. Pour les déploiements de services, identifiez le rôle que le déployeur peut passer et le service qui l'utilisera.
:::

## Examinez ensemble l'appelant et la destination

Pendant la répétition, l'opérateur du compte source vérifie l'identité active avant de tenter le changement de rôle. L'équipe de destination possède la politique de confiance et confirme l'ARN de l'appelant. Consignez l'ARN renvoyé par l'appel d'assomption de rôle, puis utilisez un profil de formation approuvé configuré pour assumer le rôle lors d'une vérification de destination distincte en lecture seule. Un ARN de rôle renvoyé prouve que le chemin de confiance a fonctionné. La lecture de l'objet prouve l'autorisation ultérieure de l'API AWS pour cet objet. Examinez les deux résultats indépendamment.

Planifiez une seconde répétition avec un rôle que la destination n'a jamais approuvé. Le résultat attendu est un échec d'assomption de rôle. Conservez le refus attendu avec le test réussi et la décision de déploiement. Si le fournisseur externe bascule vers un nouveau rôle AWS, mettez à jour les conditions de confiance via le processus d'approbation et répétez les deux tests. Lorsque le contrat prend fin, supprimez l'entrée de confiance et examinez également tout droit permanent accordé au fournisseur via des politiques de ressource. Un changement de la confiance de rôle seule laisse d'autres chemins d'accès approuvés à revoir.
