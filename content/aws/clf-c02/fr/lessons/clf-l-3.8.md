---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: fr
title: "Autres services AWS : messagerie, outils développeur, postes virtuels et IoT"
summary: "Distinguer SQS, SNS et EventBridge, puis choisir les services AWS pour centres de contact, e-mail, développement, postes virtuels, applications web, traces et appareils IoT."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lot de services pour la plateforme de commerce électronique
Le service de commande plante lorsque l’entrepôt ralentit, car il attend sa réponse avant de confirmer l’achat. Le service client veut un centre de contact cloud ; le marketing envoie des e-mails de confirmation à grande échelle. Des prestataires à l’étranger ont besoin d’un poste Windows avec les outils de l’entreprise sans recevoir un ordinateur portable. Les développeurs veulent automatiser les compilations et repérer l’étape lente d’un paiement. La conception doit découpler les composants, tracer les appels et choisir un produit adapté à chaque demande.
:::

## Découpler des applications distribuées avec SQS, SNS et EventBridge

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "Intégration d’applications AWS (SQS et SNS)",
  "title": "Découpler les commandes avec Amazon SQS et diffuser les avis d’expédition avec Amazon SNS",
  "caption": "Amazon SQS met en mémoire tampon les commandes pour qu’un entrepôt lent ne bloque pas la caisse. Amazon SNS envoie un événement d’expédition à plusieurs abonnés.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "ord",
      "role": "Producteur",
      "label": "API de commande"
    },
    {
      "id": "sqs",
      "role": "File interrogée par le consommateur",
      "label": "Amazon SQS"
    },
    {
      "id": "wh",
      "role": "Consommateur",
      "label": "Agent d’entrepôt"
    },
    {
      "id": "sns",
      "role": "Diffusion publication/abonnement",
      "label": "Sujet Amazon SNS"
    },
    {
      "id": "sub",
      "role": "Abonnés",
      "label": "E-mail client + analytique"
    }
  ],
  "edges": [
    {
      "from": "ord",
      "to": "sqs",
      "label": "send-message"
    },
    {
      "from": "sqs",
      "to": "wh",
      "label": "interroger à son rythme"
    },
    {
      "from": "wh",
      "to": "sns",
      "label": "publier expédié"
    },
    {
      "from": "sns",
      "to": "sub",
      "label": "diffusion push"
    }
  ],
  "steps": [
    {
      "label": "1. Mettre les commandes en tampon de façon asynchrone (Amazon SQS)",
      "note": "La caisse dépose la commande dans Amazon SQS et confirme sa réception. FIFO préserve l’ordre dans un groupe et déduplique les envois. Le consommateur rend les effets de la commande idempotents.",
      "activeNodes": [
        "ord",
        "sqs"
      ],
      "activeEdge": "ord->sqs",
      "states": {
        "sqs": "Commandes conservées en file"
      },
      "badge": "Si l’entrepôt ralentit, les commandes attendent dans SQS sans bloquer la caisse"
    },
    {
      "label": "2. Récupérer et traiter à un rythme soutenable (entrepôt)",
      "note": "Les agents d’entrepôt interrogent SQS, traitent les commandes à leur rythme puis suppriment chaque message terminé. La file absorbe les pointes des ventes flash.",
      "activeNodes": [
        "sqs",
        "wh"
      ],
      "activeEdge": "sqs->wh",
      "states": {
        "wh": "Interroge et supprime le message"
      },
      "badge": "SQS est une file interrogée ; SNS diffuse en mode push"
    },
    {
      "label": "3. Diffuser les événements d’expédition à plusieurs consommateurs (Amazon SNS)",
      "note": "À l’expédition, l’entrepôt publie une fois dans un sujet SNS. SNS transmet le message au flux e-mail Amazon SES et à une file analytique sans modifier le code de l’entrepôt.",
      "activeNodes": [
        "wh",
        "sns",
        "sub"
      ],
      "activeEdge": "sns->sub",
      "states": {
        "sns": "1 publication -> N cibles"
      },
      "badge": "Utilisez Amazon EventBridge pour router des événements structurés AWS et SaaS selon des règles"
    }
  ]
}
```

SQS est une file que le consommateur interroge ; elle absorbe les variations de débit entre la caisse et l’entrepôt. SNS est un modèle publication/abonnement qui pousse une notification à plusieurs abonnés. EventBridge est un bus qui sélectionne et route des événements selon des règles, y compris des événements de partenaires SaaS. Ces services n’ont pas le même rôle et peuvent participer à un même flux.

## Référence des services pour la tâche 3.8 CLF-C02

| Catégorie | Service AWS | Rôle principal et mots-clés d’examen |
|---|---|---|
| Messagerie et intégration | **Amazon SQS** | File gérée interrogée par le consommateur ; Standard ou FIFO |
| Messagerie et intégration | **Amazon SNS** | Publication/abonnement et diffusion push vers SMS, e-mail, HTTP, Lambda ou SQS |
| Messagerie et intégration | **Amazon EventBridge** | Bus serverless qui filtre les événements AWS, personnalisés et partenaires SaaS avec des règles |
| Applications métier | **Amazon Connect** | Centre de contact vocal et chat, intégrable à Amazon Lex |
| Applications métier | **Amazon SES** | Envoi et réception d’e-mails transactionnels et marketing à volume élevé |
| Développement et traçage | **AWS CodeBuild** | Exécute compilations et tests unitaires |
| Développement et traçage | **AWS CodePipeline** | Orchestre les étapes source, build, test et déploiement |
| Développement et traçage | **AWS CodeDeploy** | Automatise des déploiements vers EC2, site local, Lambda et ECS |
| Développement et traçage | **AWS X-Ray** | Suit les requêtes distribuées pour repérer les appels lents ou en échec |
| Informatique utilisateur | **Amazon WorkSpaces** | Bureaux virtuels Windows ou Linux gérés ; transfert de données selon les contrôles et emplacements configurés |
| Informatique utilisateur | **Amazon WorkSpaces Secure Browser** | Navigateur sécurisé géré pour les applications web internes depuis des appareils non gérés |
| Web, mobile et IoT | **AWS Amplify** | Outils pour applications web complètes et hébergement de leur interface |
| Web, mobile et IoT | **AWS AppSync** | API GraphQL serverless gérées |
| Web, mobile et IoT | **AWS IoT Core** | Connecte des appareils IoT aux services AWS de façon sécurisée |

Pour la commande fictive A-1042, le producteur peut envoyer un petit élément de travail avec `SendMessage` à SQS. Le consommateur de l’entrepôt le traite séparément. La lecture de file plus bas donne une indication de retard sans envoyer ni recevoir un message.

:::predict Avant de vérifier : les développeurs doivent identifier l’étape de microservice responsable de 80 % du délai de paiement et router un échec de paiement venant d’un SaaS vers Lambda selon des règles de motif. Quels services exacts répondent à ces deux besoins ?
**1. AWS X-Ray** pour les traces distribuées et les cartes de service. **2. Amazon EventBridge** pour le bus serverless qui route les événements AWS, personnalisés et SaaS selon des règles.
:::

:::warning Confusions fréquentes sur l’intégration et les outils développeur
- SNS pousse les notifications ; SQS conserve le travail jusqu’à ce qu’un consommateur l’interroge.
- CodeBuild compile et teste, CodePipeline orchestre les étapes de livraison et X-Ray trace les requêtes.
- WorkSpaces fournit un poste virtuel complet. Pour un simple accès à des applications web internes depuis un appareil non géré, évaluez WorkSpaces Secure Browser.
:::

:::exam-lens CLF-C02 Domaine 3 (clf-3.8)
Séparez SQS (file interrogée, Standard/FIFO), SNS (diffusion push) et EventBridge (bus d’événements avec règles). Connect concerne les centres de contact, SES l’e-mail, CodeBuild les builds et tests, CodePipeline l’orchestration, CodeDeploy les déploiements et X-Ray les traces. WorkSpaces et WorkSpaces Secure Browser couvrent respectivement les postes virtuels et la navigation sécurisée. Amplify aide au développement et à l’hébergement web ; AppSync fournit GraphQL ; IoT Core connecte les appareils.
:::

## Lire l’état d’une file sans recevoir de message

L’équipe de commande observe des retards et veut savoir si la file grossit. L’opérateur peut lire des attributs SQS sans appeler `ReceiveMessage` : aucun message ne devient temporairement invisible et aucun consommateur ne voit son état modifié par cette inspection. L’URL et les valeurs sont des données de formation fictives.

```bash
# Lire uniquement des compteurs approximatifs. Cette commande ne reçoit ni ne supprime de message.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

La déduplication FIFO couvre les renvois admissibles pendant une fenêtre de cinq minutes. Si le consommateur reçoit une commande et omet de supprimer le message avant la fin du délai de visibilité, la commande peut être reçue de nouveau. Utilisez son identifiant pour éviter de répéter un effet métier, comme une réservation de stock.

`ApproximateNumberOfMessages` indique environ le nombre disponible pour récupération. `ApproximateNumberOfMessagesNotVisible` estime le nombre en traitement ou encore dans la période d’invisibilité. `ApproximateNumberOfMessagesDelayed` estime ceux qui sont retardés et pas encore disponibles. Ces valeurs sont approximatives du fait de l’architecture distribuée de SQS. Elles servent à observer une tendance, pas à établir un registre comptable ni à prouver que 42 commandes uniques restent dans la file. Après l’arrêt des producteurs, les compteurs peuvent nécessiter au moins une minute pour converger ; une observation isolée ne suffit donc pas à confirmer qu’une file est vide.

Un contrôle positif est de lire ces attributs et de laisser les messages disponibles à leurs consommateurs. Un contrôle négatif est d’utiliser `receive-message` pour « regarder la file ». Cette opération rend les messages invisibles pendant le visibility timeout et peut perturber un agent de production, même sans les supprimer. Si le nombre reste élevé sur plusieurs observations, examinez la santé des consommateurs et leur débit, puis vérifiez la configuration dead-letter et la redrive policy. Une DLQ vide ne prouve pas que toutes les commandes sont terminées. Standard favorise le débit et peut livrer des doublons ou dans le désordre. FIFO prend en charge l’ordre dans les groupes de messages et la déduplication, mais le traitement applicatif doit rester idempotent : ne promettez pas une transaction métier exécutée une seule fois à partir du seul type de file.

## Choisir le service d’intégration selon le modèle de communication

| Besoin | Service | Indice et limite |
|---|---|---|
| Mettre du travail en tampon en attendant un consommateur | **Amazon SQS** | Le producteur envoie, l’agent interroge et traite ; cadence producteur/consommateur découplée |
| Pousser une notification vers plusieurs abonnés | **Amazon SNS** | Un sujet diffuse vers les endpoints ; ce n’est pas une file de travail interrogée durable |
| Router des événements selon leurs attributs | **Amazon EventBridge** | Un bus applique des motifs d’événement et choisit les cibles ; ce n’est pas une file FIFO de commandes |
| Gérer les interactions d’un centre de contact | **Amazon Connect** | Flux, agents et canaux de communication ; pas une infrastructure d’e-mail |
| Envoyer des e-mails applicatifs | **Amazon SES** | L’identité et les exigences d’envoi doivent être remplies avant la production |
| Construire et héberger une application web ou mobile | **AWS Amplify** | Outils d’interface et d’application ; pas un broker de messages |
| Automatiser build et livraison | **AWS CodeBuild / AWS CodePipeline** | Build et tests d’un côté, orchestration de publication de l’autre |
| Tracer les appels d’une application distribuée | **AWS X-Ray** | Service qui reçoit et affiche les traces ; pour une nouvelle instrumentation, suivez la recommandation OpenTelemetry d’AWS au lieu de démarrer avec les anciens SDK ou daemon X-Ray |
| Fournir des postes virtuels gérés | **Amazon WorkSpaces** | Tenez compte de l’identité, du réseau et du cycle de vie |
| Connecter des appareils IoT | **AWS IoT Core** | Connectivité et messagerie pour les charges IoT |

Pour la commande, l’API peut déposer un message dans SQS puis répondre sans attendre l’agent de l’entrepôt. Celui-ci traite à son propre rythme et peut publier un événement de fin dans SNS si plusieurs abonnés ont besoin d’une notification. EventBridge est utile lorsqu’il faut faire correspondre les attributs d’un événement et router vers des cibles. Ces modèles peuvent coexister, mais le choix doit suivre le besoin : tampon, diffusion ou routage selon des règles.

Le test d’acceptation contrôlé utilise un identifiant de commande fictif. Il confirme l’accusé de réception du producteur, puis vérifie l’enregistrement de fin de traitement et le résultat aval. Dans le cas négatif, l’agent est indisponible et le message reste dans la file au lieu de disparaître avec l’échec. Un second cas publie un événement qui ne doit pas correspondre à la règle EventBridge et confirme que la cible sans rapport ne s’exécute pas. Ce sont des scénarios de conception dans un environnement contrôlé, pas des commandes à lancer dans un compte de production.

:::predict Choisir la famille de services
La caisse doit mettre les commandes en attente d’un agent qui peut être temporairement hors ligne, diffuser l’avis de commande terminée à trois abonnés indépendants et router les événements AWS selon un motif. Quels trois services répondent séparément à ces besoins ?
Utilisez Amazon SQS pour la file et l’interrogation par l’agent, Amazon SNS pour la diffusion vers les abonnés et Amazon EventBridge pour le filtrage et le routage des événements. Une file ne remplace pas un sujet de diffusion et EventBridge n’est pas la file transactionnelle de l’agent.
:::

:::warning Les attributs de file ne prouvent pas l’état exact d’une livraison
Les compteurs SQS sont approximatifs et servent aux tendances opérationnelles. Ne consommez pas de message pour inspecter la file, ne déduisez pas la fin du traitement d’une file vide et ne supposez pas que le type de file remplace l’idempotence du consommateur.
:::

:::exam-lens Reconnaître les familles de services pour l’objectif clf-3.8
SQS met le travail en tampon, SNS publie à plusieurs abonnés et EventBridge route selon des motifs. Connect sert aux centres de contact, SES aux e-mails, CodeBuild et CodePipeline aux workflows de build et livraison, X-Ray aux traces, WorkSpaces aux postes virtuels, Amplify aux applications web et IoT Core aux appareils. Choisissez selon le besoin, puis vérifiez les résultats positifs et négatifs sans exposer de messages ni de données de production.
:::

### Vérifier le chemin d’instrumentation X-Ray actuel

AWS X-Ray reste le service de traçage. Cependant, les anciens X-Ray SDK et daemon sont en mode maintenance depuis le 25 février 2026. La page actuelle indique que les versions de ces composants sont limitées aux correctifs de sécurité, sans nouvelles fonctions, et ne donne pas de date de fin. AWS recommande OpenTelemetry pour instrumenter une application et envoyer les traces à X-Ray. Il faut distinguer le service de destination des anciennes bibliothèques d’instrumentation : choisir X-Ray pour recevoir et afficher des traces ne signifie pas démarrer un nouveau service avec le SDK et le daemon historiques. Le ticket de changement d’un nouveau service nomme le chemin OpenTelemetry, la destination des traces et le responsable qui valide la carte de services. Pour une application historique, consignez la version du paquet et la dépendance au daemon avant de planifier une migration prise en charge.
