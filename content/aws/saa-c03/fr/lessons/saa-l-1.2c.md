---
id: saa-l-1.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: fr
title: "Détection des menaces et gouvernance : GuardDuty, Macie, Inspector, Security Hub CSPM, Config et CloudTrail"
summary: "Associez chaque service de sécurité AWS aux preuves qu'il produit et vérifiez un flux allant de la détection à la revue avec un constat de formation."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty?"
    checked: 2026-12-23
    expect: ["foundational data sources", "findings"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html
    title: "GuardDuty examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-findings", "detector-id"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector?"
    checked: 2026-12-23
    expect: ["amazon ec2", "amazon ecr", "lambda"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-23
    expect: ["sensitive data", "amazon s3"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "Introduction to AWS Security Hub CSPM"
    checked: 2026-12-23
    expect: ["security hub cspm", "aggregation"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What is AWS Config?"
    checked: 2026-12-23
    expect: ["configuration", "compliance"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What is AWS CloudTrail?"
    checked: 2026-12-23
    expect: ["cloudtrail", "events"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief La file de sécurité contient plusieurs constats sur le même compte
Un détaillant reçoit un constat de détection de menace, un constat de vulnérabilité d'image et un rapport indiquant qu'un compartiment S3 contient des données sensibles. L'audit demande aussi qui a modifié un security group. Le ticket de réponse doit identifier le service ayant produit chaque signal, le propriétaire de la ressource concernée et la façon dont l'équipe vérifiera la résolution.
:::

## Sélectionnez la source de preuve à partir de la question

| Question | Service | Preuve |
|---|---|---|
| Existe-t-il une activité nécessitant une enquête sur les menaces ? | Amazon GuardDuty | Un constat de détection de menace avec contexte de service, de ressource et d'événement |
| Quelle charge de travail compatible présente une vulnérabilité logicielle ou exposition non souhaitée ? | Amazon Inspector | Un constat pour une instance EC2, image ECR ou fonction Lambda compatible |
| Où le patrimoine S3 pourrait-il contenir des données sensibles ? | Amazon Macie | Résultats de découverte ou constat de données sensibles |
| La configuration actuelle de la ressource respectait-elle la règle approuvée ? | AWS Config | Historique de configuration et de conformité des ressources enregistrées compatibles |
| Qui a effectué une requête API ou de compte enregistrée ? | AWS CloudTrail | Un événement avec identité, heure et détails API enregistrés |
| Comment examiner en un seul endroit les constats et contrôles de sécurité configurés ? | AWS Security Hub CSPM | Constats centraux et résultats de contrôle pour les comptes et Régions configurés |

GuardDuty utilise des sources fondamentales comprenant les événements de gestion CloudTrail, les journaux de flux VPC associés à EC2 et les journaux DNS. Les plans de protection peuvent étendre la couverture à d'autres sources pertinentes. Vérifiez l'activation et la couverture pour les comptes et Régions pris en charge par l'équipe. Un constat est un signal contextualisé destiné à l'analyste. Il ne prouve pas à lui seul un impact métier et ne désigne pas la correction appropriée. Comparez l'horodatage du constat aux changements approuvés, au compte concerné et à la session de rôle impliquée avant de décider de l'action.

Inspector analyse les charges de travail compatibles et signale les problèmes logiciels ou expositions dans le périmètre couvert. Face à une image vulnérable, vérifiez quel digest est réellement déployé, reconstruisez à partir d'une base mise à jour adaptée et contrôlez le nouveau digest déployé ainsi que l'état de la nouvelle analyse. Corriger une étiquette d'image dans un registre ne remplace pas les tâches exécutant encore d'anciennes couches. Si un problème documenté n'a pas de correctif pratique, faites suivre le dossier par le processus de revue de l'organisation et consignez la charge de travail affectée séparément du service émetteur.

Macie peut découvrir des données sensibles dans S3 via la découverte automatisée ou des tâches de découverte configurées. Confirmez la portée de recherche et l'usage éventuel d'échantillonnage. Utilisez des données synthétiques pour la formation et vérifiez que les constats arrivent dans la file de revue à accès contrôlé. Évitez d'inclure des données personnelles réelles dans les notes d'enquête. Un constat de découverte peut amener à vérifier quels principaux ont accès et si les responsables du compartiment, de la classification et de la conservation peuvent localiser l'objet en toute sécurité. Il ne détermine pas seul quel groupe métier doit voir chaque jeu de données.

## Récupérez un constat de formation depuis son compte et sa Région d'origine

L'[exemple GuardDuty d'AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_guardduty_code_examples.html) récupère les détails d'un constat existant. Cette adaptation affiche uniquement son ID, sa catégorie, sa gravité et sa dernière mise à jour. Elle suppose un détecteur existant et un constat de formation approuvé dans un sandbox. Remplacez l'ID de détecteur et l'ID de constat dans la Région appropriée. La commande lit le constat sans modifier son état.

```bash
detector_id='11111111111111111111111111111111'
finding_id='22222222222222222222222222222222'
aws guardduty get-findings --region eu-west-1 \
  --detector-id "$detector_id" --finding-ids "$finding_id" \
  --query 'Findings[].{Id:Id,Type:Type,Severity:Severity,UpdatedAt:UpdatedAt}' \
  --output json
```

Consignez le service source, l'ID du constat, le compte propriétaire, la Région et l'horodatage. Comparez-les avec la copie dans le système central si cette intégration est activée. Vérifiez que le flux de revue crée un incident pour le constat attendu et met à jour ce même incident s'il reçoit de nouveau le constat. Un événement répété peut correspondre à un état ultérieur d'un constat existant. Dédupliquez selon les identifiants sources et conservez assez de contexte pour distinguer des événements distincts touchant la même ressource.

Testez la façon dont un responsable est attribué au ticket. Par exemple, un constat ECR va au responsable du déploiement applicatif, tandis qu'un constat de classification de données va au propriétaire des données et à l'équipe sécurité cloud. Un constat grave partagé doit rejoindre rapidement le flux d'incident convenu. Notez les preuves à recueillir lors de la résolution, comme un nouvel identifiant de déploiement avec une nouvelle analyse valide ou une politique d'accès corrigée vérifiée depuis le client prévu. Assigner un ticket et prouver le rétablissement sont deux étapes distinctes.

## Comparez les changements, l'état actuel et les attentes de politique

Utilisez CloudTrail pour identifier l'activité enregistrée ayant modifié un security group et vérifier l'identité et l'heure. Utilisez AWS Config pour la configuration enregistrée de la ressource compatible avant ou après un changement, ainsi que pour la conformité par rapport à la règle attendue. Inspectez les paramètres d'enregistrement et de livraison. Certaines opérations au niveau objet exigent la collecte d'événements de données : vérifiez donc la couverture pertinente avant de supposer que la piste doit contenir un accès aux données particulier. Si un événement est absent, servez-vous des paramètres d'enregistrement et de l'état de livraison pour évaluer les preuves disponibles.

Security Hub CSPM évalue les normes de sécurité configurées et peut agréger les constats des services compatibles, comptes et Régions activés. La revue centrale simplifie l'attribution des responsables, mais le service de détection d'origine reste utile pour les détails. Avant d'annoncer une couverture à l'échelle de l'organisation, comparez les comptes membres et Régions avec l'inventaire prévu et repérez les cas où le service source était désactivé ou non configuré. Échantillonnez un constat synthétique dans chaque segment clé et vérifiez sa propagation via l'intégration configurée. Vérifiez aussi l'absence de données personnelles sensibles dans les notifications et titres d'incidents.

:::exam-lens Choisissez un service selon la preuve nécessaire
Utilisez GuardDuty pour la détection des menaces, Inspector pour les constats sur les charges de travail compatibles, Macie pour les données S3 sensibles, Config pour la configuration enregistrée et CloudTrail pour l'activité enregistrée. Utilisez Security Hub CSPM pour examiner les contrôles configurés et les constats agrégés. Vérifiez quel compte, quelle Région et quel plan de protection ont produit la preuve.
:::

## Transférez un constat avec preuves et responsable

Un intervenant doit consigner l'ARN du constat, la Région du détecteur, le compte source, le type, la ressource et la fenêtre de l'événement. Conservez les identifiants bruts de charge de travail dans le dossier d'incident restreint. Utilisez un constat de test approuvé pour la répétition. Désignez un responsable pour préserver la télémétrie et un propriétaire applicatif pour vérifier le comportement attendu de la charge de travail. Ils peuvent comparer la fenêtre du constat au calendrier des déploiements et déterminer si l'activité était attendue.

Supposons qu'un changement planifié de security group ait eu lieu sur une charge de travail adjacente durant la même heure. Récupérez l'événement API pertinent dans CloudTrail et comparez son ID de ressource et son horodatage à la ressource GuardDuty. Consultez ensuite l'historique AWS Config pour connaître l'état du security group à ce moment. Cela établit si les changements concernaient la même charge de travail. Si le lien ne peut être établi, gardez l'observation à faible confiance dans la chronologie et évitez de clore le dossier sur cette seule preuve.

Examinez la clôture à la fois dans la file de l'équipe sécurité et dans le compte concerné. Un ticket terminé doit inclure l'état de remédiation, la preuve d'une vérification de suivi et un responsable explicite pour enquêter sur toute alerte restante.
