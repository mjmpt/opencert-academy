---
id: clf-l-1.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-1.2]
lang: fr
title: "Bien concevoir sur AWS : les six piliers du Well-Architected Framework"
summary: "Excellence opérationnelle, sécurité, fiabilité, efficacité des performances, optimisation des coûts et durabilité, les principes de conception qui les sous-tendent, et la manière dont une revue Well-Architected transforme les constats en corrections."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
    title: "AWS Well-Architected Framework (AWS documentation)"
    checked: 2026-11-24
    expect: ["secure, reliable, efficient, cost-effective, and sustainable"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain1.html
    title: "CLF-C02 exam guide, Domain 1: Cloud Concepts"
    checked: 2026-11-24
    expect: ["Well-Architected"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/get-workload.html
    title: "get-workload (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Get an existing workload", "ReviewOwner"]
  - url: https://docs.aws.amazon.com/wellarchitected/latest/APIReference/API_ListAnswers.html
    title: "ListAnswers API and error responses (AWS documentation)"
    checked: 2026-12-24
    expect: ["ResourceNotFoundException", "The requested resource was not found"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wellarchitected/list-answers.html
    title: "list-answers (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["List of answers for a particular workload and lens", "PillarId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Analyse après incident de la plateforme de réservation dentaire
Une plateforme SaaS de réservation pour cliniques dentaires a subi deux incidents majeurs en un trimestre : un ingénieur épuisé a cassé un load balancer par une action manuelle dans la console à 02:00, puis un serveur de base de données unique est tombé sans instance de secours, ce qui a imposé cinq heures de restauration depuis la sauvegarde. Dans le même temps, la facture AWS mensuelle a augmenté de 40 % alors que le trafic restait stable. Une revue AWS Well-Architected classe les lacunes selon ses six piliers et transforme les compromis d’architecture en corrections prioritaires.
:::

## Ce qu'il faut savoir

### Ce qu'est le framework

Le **Well-Architected Framework d'AWS** est un ensemble de principes de conception, de questions et de bonnes pratiques pour construire et faire fonctionner des charges de travail dans le cloud. AWS décrit son objectif comme l'aide à construire des systèmes sécurisés, fiables, efficaces, économiques et durables. Le framework est organisé en **six piliers**. Une revue est une discussion sur les compromis entre les piliers, et non un audit avec réussite ou échec. Par exemple, une seconde zone de disponibilité améliore la fiabilité et augmente aussi le coût, et l'équipe décide si ce compromis en vaut la peine.

### Les six piliers

| Pilier | Objectif | Pratiques typiques |
|---|---|---|
| **Excellence opérationnelle** | Faire fonctionner et surveiller les systèmes, et améliorer les processus | Faire des changements petits, fréquents et réversibles. Automatiser les déploiements. Mener des revues après incident |
| **Sécurité** | Protéger les données, les systèmes et les actifs | Moindre privilège, traçabilité grâce aux journaux, chiffrement, sécurité à chaque couche |
| **Fiabilité** | Se remettre d'une panne et répondre à la demande | Reprise automatique, mise à l'échelle horizontale, sauvegardes et bascules testées |
| **Efficacité des performances** | Utiliser les ressources efficacement quand la demande évolue | Choisir le bon type de ressource, utiliser les services managés et sans serveur, tester les nouvelles options |
| **Optimisation des coûts** | Éviter les dépenses inutiles | Ne payer que ce qui est utilisé, mesurer les dépenses, dimensionner juste, éteindre les ressources inactives |
| **Durabilité** | Réduire l'impact environnemental | Augmenter le taux d'utilisation, choisir du matériel efficace et des services managés, ne garder que les données nécessaires |

### Excellence opérationnelle

Ce pilier concerne la manière dont vous faites fonctionner la charge de travail au quotidien. Les changements doivent passer par du code et des pipelines, et non par des clics manuels. Chaque changement doit être petit pour pouvoir être annulé facilement. Les équipes documentent des runbooks, surveillent des métriques et tiennent des revues sans recherche de coupable après les incidents, pour que la même panne ne se reproduise pas. La modification manuelle de l'équilibreur de charge à 2 heures est un constat classique d'excellence opérationnelle.

### Sécurité

Le pilier sécurité demande comment vous protégez les identités, les données et l'infrastructure. Les idées clés sont une base d'identité solide avec le moindre privilège, la traçabilité grâce à la journalisation, la sécurité appliquée à chaque couche (réseau, instance, application, données), le chiffrement en transit et au repos, et la préparation aux événements de sécurité. La sécurité est aussi le point où le modèle de responsabilité partagée rencontre la conception : AWS sécurise l'infrastructure, et vous sécurisez ce que vous construisez dessus.

### Fiabilité

La fiabilité signifie que la charge de travail fait ce qu'elle doit, quand elle le doit, et qu'elle se rétablit quand quelque chose casse. Les pratiques incluent l'exécution sur plusieurs zones de disponibilité, le remplacement automatique des composants défaillants, la mise à l'échelle horizontale au lieu d'un seul gros serveur, et le test des procédures de reprise avant d'en avoir besoin. L'unique serveur de base de données est un constat de fiabilité.

### Efficacité des performances

Ce pilier demande si vous utilisez les bonnes ressources pour la tâche et si vous continuez à le vérifier quand les besoins et les services évoluent. Les services sans serveur et managés suppriment souvent le besoin d'ajuster les serveurs. Utiliser des Régions et des points de présence proches des utilisateurs réduit la latence. Tester un nouveau type d'instance coûte peu dans le cloud, et les équipes doivent donc le faire.

### Optimisation des coûts

Optimiser les coûts signifie ne payer que ce qui apporte de la valeur. Les pratiques incluent la mesure du coût par charge de travail, le dimensionnement juste, le choix du bon modèle de tarification, l'arrêt des ressources inactives et l'attribution des coûts à des responsables. Une facture qui augmente de 40 pour cent avec un trafic stable pointe directement vers ce pilier.

### Durabilité

La durabilité est le pilier le plus récent. Il porte sur l'impact environnemental de la charge de travail : maximiser le taux d'utilisation pour que moins de serveurs fassent le même travail, utiliser des services managés qui partagent l'infrastructure, choisir du matériel efficace et supprimer les données dont vous n'avez plus besoin. Beaucoup de pratiques de durabilité font aussi économiser de l'argent.

### Principes de conception qui apparaissent à l'examen

- **Concevoir pour la panne** : supposer que n'importe quel composant peut tomber en panne et prévoir une reprise automatique.
- **Découpler les composants** : une file d'attente entre la couche web et le traitement des commandes signifie qu'un traitement lent ne fait pas tomber le site.
- **Mettre en œuvre l'élasticité** : ajouter et retirer des ressources selon la demande, au lieu de dimensionner pour le pic.
- **Penser en parallèle** : plusieurs petites instances valent souvent mieux qu'une grande.
- **Automatiser** : utiliser l'infrastructure as code et des pipelines pour que les environnements soient reproductibles.

### L'outil AWS Well-Architected

L'**outil AWS Well-Architected** de la console est gratuit. Vous définissez une charge de travail, répondez aux questions de chaque pilier, et l'outil liste les risques élevés et moyens, avec des liens vers des indications d'amélioration. Les **lentilles** ajoutent des questions pour des types de charges de travail précis, comme le sans serveur ou le SaaS.

## Vérifier la revue de la clinique avant de prioriser une constatation

```oca-lab
{
  "id": "clf-l-1-2-wellarchitected-terminal",
  "type": "terminal",
  "title": "Inspecter la revue Well-Architected de la clinique",
  "prompt": "Confirmez la charge Dental Booking Platform et son responsable en us-east-1. Puis listez uniquement ses réponses Reliability.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS CLI documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "Revue en lecture seule dans AWS CloudShell",
  "envBadge": "Données locales simulées",
  "welcome": "Instantané de revue de la clinique. Charge attendue : Dental Booking Platform, responsable Clinic Cloud Team, Région us-east-1. Aucune requête AWS n’est envoyée.",
  "helpText": "La tâche 1 confirme le nom de la charge, son responsable et sa Région de déploiement. La tâche 2 lit les réponses Reliability de la revue en cours. Aucune tâche ne crée de jalon Well-Architected ni n’enregistre de modification dans AWS.",
  "commands": {
    "aws wellarchitected list-answers --region us-west-2 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "An error occurred (ResourceNotFoundException) when calling the ListAnswers operation: Workload not found in us-west-2.",
    "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"security\",\n      \"QuestionId\": \"clinic-access-review-01\",\n      \"QuestionTitle\": \"Review workload access\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}"
  },
  "tasks": [
    {
      "id": "verify-clinic-workload",
      "prompt": "Tâche 1 : vérifiez ID, nom, responsable et Région de la charge clinique.",
      "hint": "aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload.{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment}' --output json",
      "accept": [
        "^aws wellarchitected get-workload --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --query 'Workload\\.\\{WorkloadId:WorkloadId,WorkloadName:WorkloadName,ReviewOwner:ReviewOwner,AwsRegions:AwsRegions,Environment:Environment\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"WorkloadName\": \"Dental Booking Platform\",\n  \"ReviewOwner\": \"Clinic Cloud Team\",\n  \"AwsRegions\": [\n    \"us-east-1\"\n  ],\n  \"Environment\": \"PRODUCTION\"\n}",
      "success": "Le nom de la charge, le responsable, l’ID et la Région correspondent au ticket de la clinique. Cela confirme quelle revue a été interrogée, mais ne prouve pas que l’architecture respecte les pratiques d’un pilier.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Vérifiez d’abord le nom de la charge et le responsable de la revue. Examinez ensuite les réponses de pilier pour cet ID de charge et cette Région précis."
        },
        {
          "match": "^aws wellarchitected get-workload",
          "why": "Conservez l’ID exact de la charge, la Région us-east-1 et les champs de requête afin de vérifier le nom, le responsable et le périmètre."
        }
      ]
    },
    {
      "id": "inspect-reliability-answers",
      "prompt": "Tâche 2 : après vérification, consultez les réponses Reliability et examinez les niveaux de risque.",
      "hint": "aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries[].{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk}}' --output json",
      "accept": [
        "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id reliability --query '\\{WorkloadId:WorkloadId,LensAlias:LensAlias,AnswerSummaries:AnswerSummaries\\[\\]\\.\\{PillarId:PillarId,QuestionId:QuestionId,QuestionTitle:QuestionTitle,IsApplicable:IsApplicable,Risk:Risk\\}\\}' --output json$"
      ],
      "output": "{\n  \"WorkloadId\": \"a1b2c3d4e5f678901234567890abcdef\",\n  \"LensAlias\": \"wellarchitected\",\n  \"AnswerSummaries\": [\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-recovery-review-01\",\n      \"QuestionTitle\": \"Test recovery procedures\",\n      \"IsApplicable\": true,\n      \"Risk\": \"HIGH\"\n    },\n    {\n      \"PillarId\": \"reliability\",\n      \"QuestionId\": \"clinic-change-review-02\",\n      \"QuestionTitle\": \"Manage change automation\",\n      \"IsApplicable\": true,\n      \"Risk\": \"MEDIUM\"\n    }\n  ]\n}",
      "success": "La requête est limitée à Reliability et renvoie deux résumés de réponse simulés. HIGH et MEDIUM sont des niveaux de risque de revue, pas une probabilité de panne, un résultat de test ni la preuve qu’un contrôle fonctionne. Lisez la réponse détaillée et ses éléments justificatifs avant de fixer une priorité de correction.",
      "diagnostics": [
        {
          "match": "^aws wellarchitected list-answers --region us-west-2",
          "why": "L’ID de charge appartient à us-east-1. Une ResourceNotFoundException dans us-west-2 ne renseigne pas sur les réponses Reliability enregistrées dans la bonne Région."
        },
        {
          "match": "^aws wellarchitected list-answers --region us-east-1 --workload-id a1b2c3d4e5f678901234567890abcdef --lens-alias wellarchitected --pillar-id security",
          "why": "Security est un autre pilier. Cette tâche demande des éléments pour Reliability, utilisez donc --pillar-id reliability."
        },
        {
          "match": "^aws wellarchitected list-answers",
          "why": "Conservez l’ID de charge vérifié, la Région, l’alias officiel de lentille wellarchitected, le pilier reliability et les cinq champs de résumé demandés."
        }
      ]
    }
  ]
}
```

`get-workload` confirme nom, responsable, ID et Région; `list-answers` renvoie les résumés du pilier demandé. Les ID sont fictifs. HIGH/MEDIUM sont des niveaux de risque, pas une probabilité de panne ni un test de reprise réussi.

## Comment cela fonctionne en pratique

L'équipe lance une revue dans l'outil Well-Architected et rédige le résultat.

```text
Charge de travail : booking-app (production, eu-west-1)
Date de revue : fenêtre de changement 14

Pilier                   Constat                                   Risque
Excellence opérationnelle  Modifications manuelles dans la console en production  Élevé
Fiabilité                Une seule instance de base de données, sans veille        Élevé
Fiabilité                Restauration depuis la sauvegarde jamais testée           Moyen
Optimisation des coûts   Instances de dev et de test actives 24h/24 et 7j/7        Élevé
Optimisation des coûts   Instances dimensionnées pour le pic de l'an dernier       Moyen
Sécurité                 Utilisateur administrateur partagé entre trois ingénieurs Élevé
Durabilité               Anciens fichiers journaux conservés indéfiniment en stockage chaud Moyen

Trois corrections prioritaires
  1. Base de données : activer une veille Multi-AZ      (fiabilité)
  2. Modifications : ne déployer que via des modèles    (excellence opérationnelle)
  3. Programmer l'arrêt des environnements de dev et de test la nuit (optimisation des coûts)
```

### Pourquoi ces trois corrections

Le directeur technique a demandé de la valeur. Le réplica Multi-AZ supprime la cause de la panne de cinq heures. Les changements par modèles suppriment la cause de la panne de 2 heures, et rendent chaque changement vérifiable. Arrêter le développement et les tests en dehors des heures de bureau réduit la plus grande part de la hausse des coûts en une seule étape. Le compte administrateur partagé présente aussi un risque élevé, si bien que le responsable sécurité le planifie pour le sprint suivant, avec des identités individuelles et la MFA.

### Les compromis que l'équipe consigne

La base de données de secours double à peu près le coût de la base, ce qui va à l'encontre de l'optimisation des coûts. L'équipe l'accepte, parce qu'une indisponibilité coûte plus cher aux cliniques. Elle le note dans la revue, pour que ce compromis soit une décision et non un accident. Après les corrections, elle relance la revue et l'enregistre comme jalon dans l'outil, pour montrer les progrès.

## Pièges courants

- **Ranger le chiffrement et le moindre privilège sous la fiabilité.** Ils relèvent de la sécurité. La fiabilité concerne la reprise après panne et la réponse à la demande.
- **Oublier la durabilité.** C'est le sixième pilier, et le plus facile à omettre d'une liste.
- **Traiter la revue comme un audit.** C'est une discussion structurée qui mène à un plan d'amélioration, et l'outil lui-même est gratuit.
- **Confondre efficacité des performances et optimisation des coûts.** Choisir le bon type d'instance pour la vitesse relève des performances. Payer moins pour le même résultat relève des coûts.
- **Corriger tout en même temps.** Le framework attend de vous que vous priorisiez les risques élevés et acceptiez certains compromis.

## Points clés de l'examen

- Nommer les six piliers et associer une pratique ou un constat au bon pilier.
- Reconnaître des principes de conception comme concevoir pour la panne, le découplage, l'élasticité et la pensée parallèle.
- Savoir que l'outil Well-Architected est un service de console gratuit pour mener des revues.
- Comprendre que les piliers peuvent entrer en conflit et que la revue consigne les compromis.
- Identifier des pratiques de durabilité, comme l'augmentation du taux d'utilisation et l'emploi de services managés.

## Résumé

- Le Well-Architected Framework comporte six piliers : excellence opérationnelle, sécurité, fiabilité, efficacité des performances, optimisation des coûts et durabilité.
- Chaque pilier a des principes de conception et des questions ; une revue fait ressortir les risques élevés et moyens.
- Les changements manuels risqués relèvent de l'excellence opérationnelle ; les points de défaillance uniques relèvent de la fiabilité.
- Les ressources inactives ou surdimensionnées sont des problèmes de coût, et souvent aussi de durabilité.
- L'outil Well-Architected gratuit enregistre les revues, les risques, les plans d'amélioration et les jalons.

:::predict Avant de vérifier: ajouter un standby Multi-AZ double l’estimation. Quels piliers sont en compromis et quel outil console gratuit suit la décision?
Reliability et Cost Optimization sont en compromis. AWS Well-Architected Tool consigne décision et jalons.
:::
:::warning Pièges Well-Architected
- Chiffrement/IAM relèvent de Security; failover/reprise de Reliability.
- Sustainability est le sixième pilier.
:::
:::exam-lens CLF-C02 Domain 1 (clf-1.2)
L’outil gratuit enregistre les risques et arbitrages, mais ne prouve pas qu’un contrôle fonctionne.
:::
