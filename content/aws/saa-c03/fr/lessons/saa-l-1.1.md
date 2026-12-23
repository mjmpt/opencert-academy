---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: fr
title: "Sécuriser l'accès aux ressources AWS : identités IAM, politiques et logique d'évaluation"
summary: "Concevez un rôle AWS à moindre privilège, validez sa politique d'identité et vérifiez à la fois les opérations autorisées et refusées."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-23
    expect: ["temporary credentials", "least-privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_testing-policies.html
    title: "IAM policy testing with the IAM policy simulator"
    checked: 2026-12-23
    expect: ["policy simulator", "live aws environment"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html
    title: "IAM Access Analyzer examples using AWS CLI"
    checked: 2026-12-23
    expect: ["validate-policy", "policy-document"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief L'audit demande qui peut télécharger les rapports financiers
Une entreprise de médias trouve des identifiants AWS permanents sur des ordinateurs portables de développeurs et aucun responsable clair pour les accès hérités. Le service financier demande à l'équipe d'accorder à un exécuteur de rapprochement un accès en lecture aux rapports approuvés et de laisser les autres données restreintes. Il doit aussi démontrer que les employés utilisent des sessions temporaires et que les nouvelles charges de travail ne reçoivent que les permissions inscrites dans leurs tickets de support.
:::

## Choisissez l'identité avant d'écrire les permissions

Utilisez l'utilisateur root du compte AWS pour les tâches au niveau du compte qui l'exigent. Protégez sa connexion, imposez la MFA et supprimez toute clé d'accès root. Conservez une procédure de récupération autorisée pour le compte. Dans une organisation qui gère de façon centralisée l'accès root des comptes membres, examinez l'approche de l'organisation concernant les identifiants root des membres et les tâches privilégiées. L'administration courante relève d'un rôle administratif attribué séparément avec des sessions identifiables et journalisées.

Utilisez la fédération, comme IAM Identity Center, pour les employés qui accèdent à AWS. Ils se connectent via le fournisseur d'identité configuré et obtiennent des sessions temporaires avec l'accès approuvé. Associez la MFA au flux de connexion configuré et testez-la avec une identité de test dédiée. Un utilisateur IAM est une identité persistante et peut être nécessaire pour un outil hérité documenté, mais appliquez le moindre privilège et un plan revu par un responsable pour tous les identifiants qu'il nécessite. Un groupe IAM regroupe des utilisateurs IAM pour attribuer des permissions. Il ne peut pas être lui-même un principal dans une politique de ressource.

Les charges de travail reçoivent leurs permissions via un rôle IAM pris en charge par leur service de calcul. Le rôle comporte une politique de confiance qui détermine qui ou quoi peut l'assumer et une politique de permissions qui détermine les actions que la session résultante peut effectuer. Séparez le rôle de l'application de la personne qui la déploie afin que chacun dispose uniquement des permissions requises. Dans le ticket financier, la tâche de rapprochement doit lire les rapports stockés. La personne qui la déploie peut avoir besoin de permissions de compilation et de déploiement distinctes sans conserver non plus l'autorisation de lire les rapports.

## Appliquez l'évaluation de politique à une requête concrète

| Politique | Objectif | Question à vérifier |
|---|---|---|
| Politique basée sur l'identité | Accorde des permissions sélectionnées à un utilisateur, un groupe ou un rôle | L'action demandée est-elle autorisée pour la ressource exacte ? |
| Politique basée sur les ressources | Contrôle quels principaux peuvent atteindre une ressource compatible | La ressource fait-elle confiance à l'identité ou au compte prévu ? |
| Permissions boundary | Limite les permissions basées sur l'identité qu'un utilisateur ou un rôle peut recevoir | L'identité déléguée est-elle restreinte à l'ensemble de permissions approuvé ? |
| Service control policy | Fixe une limite maximale de permissions pour les comptes couverts dans une organisation | Le garde-fou autorise-t-il l'activité dans ce compte membre ? |
| Resource control policy | Fixe les permissions disponibles sur les ressources couvertes dans une organisation | Le garde-fou côté ressource autorise-t-il l'opération demandée ? |
| Politique de session | Limite les permissions pour une session temporaire | L'action correspond-elle au périmètre de la session actuelle ? |

Commencez par la requête exacte. Consignez le principal, l'action, la ressource et toutes les valeurs de condition utilisées par la politique. Par défaut, les requêtes sont refusées. Un refus explicite applicable l'emporte sur une autorisation. Pour une identité autorisée par une politique d'identité, évaluez également son permissions boundary et les contrôles organisationnels applicables en plus de cette politique. Dans une configuration réelle, une politique de ressource ou une relation de confiance inter-comptes et une exigence d'autorisation propre au service peuvent également influencer le résultat. Consultez la documentation d'évaluation pour savoir quelles politiques s'appliquent à ce principal et à cette ressource plutôt que de considérer un petit exercice comme un simulateur complet de politiques AWS.

Lorsque vous déléguez la création de rôles, exigez un permissions boundary approuvé le cas échéant et limitez qui peut modifier la limite ou la relation de confiance. Un permissions boundary seul n'accorde aucune permission. Si le rôle a besoin d'un nouveau chemin de données, examinez la demande de permission au regard de la charge de travail attendue et conservez la version précédente fonctionnelle de la politique. Évaluez la réutilisation et le périmètre d'une politique gérée par le client avant d'attacher une politique gérée large à tout un groupe.

## Adaptez l'exemple de politique S3 du fournisseur

Les [exemples de politiques basées sur l'identité Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) montrent des permissions d'objets limitées à un préfixe. Cette adaptation vise l'exécuteur de tâche qui récupère des objets avec des clés connues dans le préfixe de formation approuvé. Enregistrez-la sous `reports-read.json` dans un répertoire de pratique. Le nom du compartiment est illustratif. Le listage d'un compartiment S3 utilise un ARN de compartiment et l'action `s3:ListBucket`. La lecture d'un objet connu utilise plutôt `s3:GetObject` et un ARN d'objet. Le ticket de l'exécuteur demande la lecture d'objets sans opération de listage distincte.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadApprovedReports",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::finance-training/approved/*"
    }
  ]
}
```

L'[exemple de validation de politique AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html) utilise la commande `validate-policy` d'IAM Access Analyzer. Cette variante sélectionne explicitement `IDENTITY_POLICY` car l'exemple vise les permissions d'un rôle. Exécutez-la avec une identité AWS CLI v2 autorisée dans un environnement sandbox. La commande analyse le document local sans l'attacher ni accorder de permission.

```bash
aws accessanalyzer validate-policy --region eu-west-1 \
  --policy-type IDENTITY_POLICY --policy-document file://reports-read.json
```

Examinez les résultats de validation et comparez l'action autorisée et l'ARN au ticket de la tâche. La validation vérifie le document par rapport à la grammaire et aux bonnes pratiques des politiques IAM. Vérifiez l'accès réel séparément car le résultat ne représente pas toutes les politiques et conditions d'accès dans un compte déployé. Dans un sandbox contenant des rapports synthétiques, assumez le rôle de formation et lisez un objet connu dans `approved/`. Essayez un objet connu dans un autre préfixe de test et vérifiez que l'accès est refusé. Vérifiez également qu'une opération d'écriture reste hors des actions autorisées. Si la lecture approuvée échoue, examinez le principal exact et le contexte de la requête, les permissions du rôle et les contrôles sur le compartiment. Consignez les résultats observés sans exposer le contenu des rapports.

Gardez les preuves de permissions de la tâche à jour. Le responsable du rôle révise la liste des actions approuvées et retire les privilèges lorsque la tâche évolue. Les constats d'IAM Access Analyzer, l'activité CloudTrail et les données de dernier accès peuvent guider la revue. Certaines opérations sont peu fréquentes, comme la récupération périodique. Vérifiez ces cas d'usage avec l'équipe responsable avant de décider si une permission apparemment inutilisée peut être retirée sans risque. Une revue distingue l'accès requis pour les opérations courantes de l'accès d'urgence régi par un flux distinct.

:::exam-lens Associez le type de politique à la décision d'accès
Identifiez l'acteur et la requête exacte. Une politique de confiance contrôle qui peut assumer un rôle. Les politiques d'identité ou de ressource fournissent les permissions, et les limites et contrôles d'organisation restreignent le périmètre le cas échéant. Une conception vérifiée à moindre privilège comprend un accès attendu réussi et la preuve que les actions hors périmètre sont refusées.
:::

## Retestez lorsque la charge de travail ou le chemin change

Exécutez la vérification de politique avec le même rôle que celui qu'utilisera la charge de travail. Un développeur lançant une commande avec un profil administratif exerce un ensemble différent de permissions et ne peut pas vérifier le déploiement. Placez deux objets dans le même compartiment de formation. Mettez-en un dans le préfixe approuvé et l'autre à côté. La lecture autorisée doit renvoyer l'objet approuvé. La lecture adjacente doit renvoyer une erreur d'autorisation. Consignez l'ARN du rôle, le compartiment et la clé d'objet pour chaque test. Gardez le contenu des objets hors du ticket.

Le responsable du changement peut ensuite examiner un suivi courant. La charge de travail doit trouver des rapports à l'aide d'un préfixe de date. Ajouter `s3:ListBucket` sur le compartiment approuvé est un changement distinct de l'ajout de `s3:GetObject` sur un ARN d'objet. Évaluez le filtre de préfixe prévu et incluez une tentative de listage sur un préfixe voisin lors du test suivant. Conservez les permissions du chemin de lecture précédemment déployé pendant tout le test.
