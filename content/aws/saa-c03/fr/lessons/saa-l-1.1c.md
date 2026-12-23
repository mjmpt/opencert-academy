---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: fr
title: "Sécurité multi-comptes : Organizations, SCP, Control Tower, Identity Center et fédération"
summary: "Séparez les garde-fous de compte de l'accès des utilisateurs et vérifiez les contrôles hérités le long d'une hiérarchie AWS Organizations."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Deux comptes AWS acquis doivent suivre les garde-fous de production
Une entreprise acquiert un service qui utilise deux comptes AWS. Les ressources de production doivent rejoindre la conception existante de journalisation et d'accès. Les développeurs ont besoin de permissions d'expérimentation plus larges dans un sandbox dédié. L'auditeur demande comment savoir si une restriction est héritée d'une unité organisationnelle, si les bons ingénieurs ont accès au compte et si un déploiement a été bloqué ou simplement signalé.
:::

## Définissez les limites et responsabilités des comptes

AWS Organizations regroupe les comptes en unités organisationnelles (OU). Commencez par des groupes basés sur des besoins communs, tels que la production et le sandbox. Un compte sépare la propriété des ressources et crée une limite pour de nombreux quotas de service et permissions. Une OU regroupe des comptes pour une gestion commune des politiques. Conservez des comptes distincts pour des responsabilités telles que l'archivage des journaux et l'audit lorsque l'organisation exige des opérateurs distincts et une séparation plus stricte. Déterminez où s'effectuent la création de comptes, les changements de politiques et l'administration déléguée.

Utilisez AWS Control Tower lorsque l'équipe a besoin d'une configuration gérée de landing zone et d'une intégration répétable des comptes. Account Factory prend en charge le provisionnement standardisé des comptes. Définissez quelles ressources de base, quels rôles autorisés et quels paramètres de journalisation doivent exister avant qu'une équipe reçoive son compte. Lors de l'intégration d'un compte existant, comparez ses ressources et sa configuration actuelles aux exigences de la landing zone et vérifiez leur compatibilité. Consignez l'OU exacte et les garde-fous avant de le déplacer. Certaines applications dépendent d'une permission autorisée dans une OU et restreinte dans une autre : testez donc d'abord leurs chemins documentés.

| Question | Mécanisme | Preuve |
|---|---|---|
| Que peut tenter au maximum un principal couvert dans ce compte membre ? | Service control policy | SCP directes et héritées et requête vérifiée avec le principal prévu |
| Quelles permissions restent possibles sur une ressource couverte de l'organisation ? | Resource control policy | Périmètre de services pris en charge et garde-fous côté ressource |
| Quels employés peuvent ouvrir une session de compte avec un rôle attribué ? | Permission set et affectation IAM Identity Center | Appartenance au groupe, affectation au compte et connexion attendue réussie |
| Une ressource compatible provisionnée par modèle peut-elle valider une référence avant création ? | Contrôle proactif Control Tower | Résultat de provisionnement CloudFormation pour le modèle testé |
| Les ressources déjà déployées respectent-elles une règle ? | Contrôle détective | Un constat ou résultat de conformité avec un responsable de réponse consigné |

## Séparez le garde-fou de l'octroi réel

Une SCP limite les permissions maximales possibles des principaux concernés dans les comptes membres. Elle n'accorde pas ces permissions. Par exemple, un permission set Identity Center peut autoriser la description d'instances EC2 tandis qu'une politique d'OU restreint les actions hors de la conception de déploiement approuvée. Les utilisateurs et rôles du compte de gestion Organizations ne sont pas affectés par les SCP. Utilisez des identités de pratique soigneusement limitées dans un compte membre pour tester le garde-fou et réservez le compte de gestion aux tâches organisationnelles requises.

Une RCP définit les permissions maximales disponibles sur les ressources prises en charge dans l'organisation. Les RCP constituent un type de politique distinct pour le côté ressource de l'accès. Vérifiez la liste actuelle des services pris en charge avant de vous appuyer dessus. Une RCP n'accorde pas à elle seule l'accès à un ingénieur. Examinez les changements d'autorisation de ressource avec les politiques IAM qui accordent les permissions et les contrôles de compte applicables. Une politique copiée avec une portée de ressources large peut affecter des applications non listées dans le ticket de changement d'origine. Commencez par une OU sandbox et testez le chemin approuvé de l'application ainsi qu'une requête refusée.

Les permission sets IAM Identity Center sont des ensembles réutilisables de politiques pour l'accès aux comptes AWS assignés. Affectez un groupe métier précis aux comptes prévus avec le permission set pertinent. Pour l'acquisition, donnez à l'équipe opérationnelle son accès attendu en lecture en production séparément du déploiement en sandbox. Une authentification unique réussie prouve uniquement que le fournisseur d'identité admet l'utilisateur. Confirmez que la session attribuée est disponible pour le compte prévu et qu'un autre compte est hors de l'affectation. Vérifiez la synchronisation des groupes du fournisseur d'identité et l'état de la MFA par rapport à la procédure de connexion approuvée.

## Inspectez les politiques directes et héritées pendant le déplacement

La [référence AWS CLI d'Organizations](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples) inclut un exemple qui récupère les SCP attachées directement à un compte. Cette version en lecture seule utilise un ID de compte membre illustratif et sélectionne les identifiants et les noms. Exécutez-la depuis une session autorisée d'administration de l'organisation dans un sandbox.

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

Une liste directe peut être vide ou ne contenir qu'une politique de base tandis que d'autres restrictions sont héritées. Inspectez l'OU parente du compte et chaque ancêtre jusqu'à la racine de l'organisation. Utilisez la même commande avec l'ID de l'OU ou de la racine pour inspecter les attachements directs à ces niveaux. Lisez les règles et conditions applicables dans chaque politique. Le nom d'une politique attachée ne démontre pas à lui seul les opérations qu'elle autorise. Conservez la hiérarchie, les ID de politique directs et les opérations exactes vérifiées dans le journal de changement.

Par exemple, l'OU de production autorise un flux d'audit en lecture seule dans une Région approuvée, tandis que l'OU sandbox a une autre référence. Lors du déplacement du compte acquis, examinez quelles politiques parentes vont changer, puis utilisez un déploiement ou une lecture synthétiques approuvés pour vérifier le résultat dans ce compte. Comparez le permission set utilisé par l'utilisateur avec l'identité de session de rôle dans le journal de requête. Si l'opération est refusée, conservez à la fois la déclaration de permission IAM et la référence de la politique d'organisation applicable dans la revue. Ne vous fiez pas à une reproduction depuis le compte de gestion pour déterminer si une SCP de compte membre s'applique.

## Choisissez un comportement Control Tower pour l'exigence d'assurance

Les contrôles préventifs restreignent certaines opérations. Les contrôles détectifs peuvent identifier des ressources déployées dont la configuration enfreint une règle et fournir à l'équipe des preuves à examiner. Les contrôles proactifs peuvent vérifier des déclarations de ressources prises en charge avant le provisionnement via CloudFormation. Vérifiez comment le contrôle choisi est implémenté et quels comptes et Régions il couvre. Si un ingénieur crée une ressource via un autre chemin, un contrôle proactif pour CloudFormation ne valide pas à lui seul ce chemin de déploiement.

Journalisez le premier déploiement en production du compte et vérifiez que la destination centrale de journalisation prévue reçoit son enregistrement. Attribuez un responsable pour agir sur un résultat détectif et un responsable pour approuver une exception temporaire. Répétez la façon dont l'équipe ramènera le compte à l'état approuvé antérieur si l'intégration ou un déplacement d'OU modifie de façon inattendue les permissions nécessaires. Un compte portant une étiquette correcte peut encore présenter une dérive ou une affectation de groupe manquante. Clôturez le ticket avec le comportement observé de l'application et les contrôles de compte.

:::exam-lens Localisez les octrois de permissions et les limites organisationnelles
Organizations fournit la hiérarchie. Les SCP et RCP fixent des limites dans leur périmètre pris en charge, Identity Center associe les utilisateurs et groupes aux permission sets et Control Tower fournit les contrôles de landing zone. Vérifiez le chemin des politiques héritées et la session réelle du compte avant de juger l'accès résultant.
:::

## Consignez le déplacement comme un changement

Dressez l'inventaire du compte avant le déplacement et consignez les attachements de politiques sur les deux chemins d'OU. Demandez au responsable de la charge de travail d'exécuter une vérification de production en lecture seule et son déploiement de test normal dans le compte de test approprié. Le responsable applicatif peut identifier une défaillance causée par le nouveau garde-fou avant que d'autres comptes suivent la même voie.
