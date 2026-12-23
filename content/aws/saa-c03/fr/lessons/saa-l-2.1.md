---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: fr
title: "Couplage faible : SQS, SNS, EventBridge et conception événementielle"
summary: "Découplez les composants applicatifs avec des files d'attente, des rubriques et des bus d'événements afin que chaque partie puisse évoluer, tomber en panne et changer indépendamment."

sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon SQS?"
    checked: 2026-12-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-12-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-12-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-12-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-23
    expect: ["eventbridge", "event bus"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html
    title: "Amazon SQS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["send-message", "receive-message", "delete-message"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sqs/delete-message.html
    title: "AWS CLI command reference: delete-message"
    checked: 2026-12-23
    expect: ["receipthandle", "most recent"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-23
    expect: ["visibility timeout", "delete"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Exactly-once processing in Amazon SQS"
    checked: 2026-12-23
    expect: ["deduplication interval", "message deduplication id"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering-scope.html
    title: "Amazon SNS subscription filter policy scope"
    checked: 2026-12-23
    expect: ["messageattributes", "messagebody"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/subscribe-sqs-queue-to-sns-topic.html
    title: "Subscribing an Amazon SQS queue to an Amazon SNS topic"
    checked: 2026-12-23
    expect: ["sqs:sendmessage", "access policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incident à la caisse en ligne : le traitement des factures est bloqué
Une boutique en ligne accepte les commandes, produit une facture et envoie une confirmation avant de répondre au navigateur. Lors d'une promotion, le service de facturation manque de processus disponibles. Les clients voient leurs requêtes expirer et réessayent. L'équipe des paiements observe deux tentatives pour certaines commandes. Le ticket demande de confirmer l'enregistrement durable de la commande pendant que les traitements en aval rattrapent leur retard. La confirmation doit indiquer si le paiement est en attente ou effectué.
:::

## Séparer l'acceptation de la commande des tâches en arrière-plan

Validez la commande et décidez de l'accepter dans le traitement de la requête. Toute commande acceptée doit être enregistrée durablement. Si l'autorisation de paiement est asynchrone, affichez un état de paiement en attente. Après l'autorisation, la facturation et l'envoi du courriel peuvent suivre des processus indépendants. Confirmer le paiement avant d'en recevoir le résultat reste une erreur de l'application même si la file d'attente fonctionne comme prévu.

Publier un événement et enregistrer une commande sont deux opérations distinctes. Si la commande est enregistrée et que la publication échoue, les systèmes en aval doivent attendre une nouvelle tentative du producteur. Une solution consiste à enregistrer une entrée outbox avec la commande, au cours de la même transaction. Un processus de publication distinct transmet l'événement au service de messagerie et note son envoi. Un nouvel essai après la transmission mais avant l'enregistrement du succès peut entraîner une nouvelle livraison. Conservez un identifiant stable de commande ou d'événement pour que les consommateurs détectent les doublons. L'enregistrement durable permet aussi à l'assistance de consulter l'état d'une commande indépendamment de la file d'attente.

## Choisir le mode de transmission adapté au consommateur

| Besoin | Service | Contrôle à effectuer |
|---|---|---|
| Conserver les tâches de facturation jusqu'à ce qu'un processus soit disponible | Amazon SQS | Le processus traite l'élément puis le supprime explicitement après réussite |
| Livrer le même événement à la facturation et aux notifications de façon indépendante | Amazon SNS avec des abonnements SQS séparés | Chaque équipe reçoit un exemplaire dans sa file et gère ses propres réessais |
| Envoyer des événements d'entrepôt vers plusieurs cibles selon leurs champs | Amazon EventBridge | L'événement correspond au modèle de la règle et atteint la cible prévue |

Une file SQS standard convient si les factures peuvent être produites dans n'importe quel ordre et si la répétition d'un même identifiant de commande ne crée pas de doublon. Deux processus qui lisent une seule file se répartissent le travail. Si le service d'expédition et le service d'e-mail ont chacun besoin d'une copie, abonnez une file par système à la rubrique SNS. Un retard du service d'e-mail augmente alors sa propre file d'attente sans bloquer l'expédition. EventBridge est adapté au routage selon plusieurs champs. Une règle peut par exemple envoyer les commandes d'une application à un service d'audit, tandis qu'une autre dirige les événements d'entrepôt.

Un filtre d'abonnement SNS examine les attributs des messages à moins que l'abonnement définisse `FilterPolicyScope` sur `MessageBody`. Si l'application écrit le champ `total` dans le corps JSON, configurez le filtre pour qu'il examine le corps ou publiez `total` sous forme d'attribut. Un envoi direct vers SQS permet de vérifier le processus qui lit la file. Pour tester tout l'abonnement, publiez aussi vers SNS et vérifiez que la politique de la file autorise l'ARN de la rubrique visée à appeler `sqs:SendMessage`.

## Suivre un message dans la file de facturation

Le guide AWS CLI donne des [exemples de commandes Amazon SQS](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) pour envoyer, recevoir et supprimer des messages. Cette simulation adapte les trois opérations à un exemple de facturation. Les ressources et les sorties sont illustratives. Vous pouvez suivre la présentation sans compte AWS et sans installation d'AWS CLI.

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "Envoyer, recevoir et acquitter une tâche de facturation",
  "caption": "Séquence adaptée des exemples Amazon SQS pour AWS CLI v2.",
  "trademark": "Amazon SQS et AWS sont des marques commerciales d'Amazon.com, Inc. ou de ses sociétés affiliées. OpenCert Academy n'est pas affiliée à AWS.",
  "nodes": [
    {
      "id": "send",
      "label": "Envoyer",
      "sub": "send-message"
    },
    {
      "id": "receive",
      "label": "Recevoir",
      "sub": "receive-message"
    },
    {
      "id": "commit",
      "label": "Enregistrer la facture",
      "sub": "Commande ORD-1042"
    },
    {
      "id": "delete",
      "label": "Acquitter",
      "sub": "delete-message"
    }
  ],
  "steps": [
    {
      "label": "Envoyer la tâche",
      "note": "Le producteur envoie un identifiant de commande. SQS attribue un MessageId.",
      "activeNodes": [
        "send"
      ]
    },
    {
      "label": "Lire la tâche",
      "note": "La réponse contient le corps, le MessageId et le descripteur de réception de cette livraison. Le délai de visibilité commence.",
      "activeNodes": [
        "receive"
      ]
    },
    {
      "label": "Enregistrer la facture",
      "note": "Le processus enregistre la facture avec l'identifiant stable de la commande. Si le délai de visibilité expire, un processus qui reçoit à nouveau le message peut retrouver la facture enregistrée.",
      "activeNodes": [
        "commit"
      ]
    },
    {
      "label": "Supprimer cette livraison",
      "note": "Une fois la facture enregistrée de manière durable, fournissez le dernier descripteur de réception à delete-message. Le MessageId identifie le message et le descripteur permet d'acquitter la livraison.",
      "activeNodes": [
        "delete"
      ]
    }
  ]
}
```

Dans un environnement de test AWS, partez d'une file standard existante. Remplacez `queue_url` par son URL et utilisez la Région de la file. L'identité de test doit pouvoir effectuer les trois opérations sur cette file. Utilisez un message jetable puisque la dernière commande le supprime. Le numéro de commande représente l'identifiant métier réel utilisé par le système.

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

La première commande renvoie un `MessageId`. La seconde renvoie au plus un message disponible avec son `Body` et son `ReceiptHandle`. Un autre processus peut recevoir le message avant vous. La réponse peut donc être vide même si l'envoi a réussi. Pour suivre une seule livraison, répétez le test sans autre consommateur de la file. L'attente de dix secondes s'applique à la requête de réception. Le délai de visibilité de soixante secondes s'applique au message reçu. Réglez le délai de réponse HTTP du client au-delà du temps d'interrogation.

Après avoir enregistré la facture, utilisez le `ReceiptHandle` copié dans sa réponse de réception pour acquitter la livraison. Si le message est relivré, utilisez le descripteur associé à la livraison la plus récente. La commande ne produit aucune sortie en cas de réussite. L'utilisation d'un ancien descripteur peut sembler réussir alors que le message demeure dans la file.

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## Prévoir les relivraisons et enquêter à partir de la file

Supposons que le processus reçoive la commande à 10:00:00 et enregistre la facture à 10:00:16. Il s'arrête avant la demande de suppression. Vers 10:01:00, après expiration du délai de visibilité, un autre processus peut recevoir la même tâche. Il recherche la facture avec l'identifiant stable de la commande et acquitte sa propre livraison. Une clé unique dans la base de données empêche deux lignes de facture si les traitements se chevauchent. Appliquez aussi une stratégie de gestion des doublons aux autres effets, comme l'envoi de la facture par courriel.

Les files FIFO préservent l'ordre des messages à l'intérieur d'un groupe. Par exemple, toutes les modifications d'une commande peuvent utiliser le même identifiant de groupe, tandis que les autres commandes ont leur propre groupe. Une file FIFO déduplique les envois répétés pendant sa fenêtre de cinq minutes. Cela couvre les nouvelles tentatives d'envoi durant l'intervalle. Si un consommateur perd le descripteur de réception ou s'arrête après avoir traité le message, il peut tout de même recevoir le message de nouveau. La facturation doit donc gérer les relivraisons.

Configurez une dead-letter queue si l'équipe doit examiner les tâches reçues plusieurs fois sans succès. Par exemple, fixez `maxReceiveCount` à cinq et vérifiez un identifiant de client non valide avant de renvoyer le message. Créez d'abord la dead-letter queue. Choisissez un seuil de réception qui permet de reprendre après des pannes transitoires. Pour une file standard, la durée de conservation de la dead-letter queue doit dépasser celle de la file source, puisque l'expiration est calculée à partir de l'heure initiale de mise en file.

En cas d'incident, comparez l'âge de la tâche la plus ancienne avec l'échéance métier. Analysez aussi le temps de traitement et les erreurs des consommateurs. Si la file grossit pendant une promotion, elle peut nécessiter plus de capacité. Une seule tâche invalide peut demander une correction des données. L'interrogation longue réduit les requêtes de réception vides. Attendre plus longtemps ne corrige pas un processus qui dépasse sans cesse son délai avant d'enregistrer son travail.

:::predict La facture existe, mais le processus s'est arrêté avant `delete-message`. Que se passe-t-il après l'expiration du délai de visibilité ?
La tâche peut de nouveau être reçue. Le prochain consommateur recherche la facture à l'aide de l'identifiant stable de la commande et supprime le message avec le descripteur associé à sa propre réception.
:::

:::exam-lens Identifier la limite d'intégration à modifier
Utilisez une file d'attente pour conserver des tâches, une rubrique pour fournir des copies à des abonnés indépendants et un bus d'événements quand les règles choisissent les cibles selon l'événement. Si une option suppose qu'un délai de visibilité élimine tous les effets en double, cherchez comment le consommateur garantit l'idempotence. Si l'ordre compte, identifiez les messages qui doivent rester ensemble avant de choisir le groupe.
:::
