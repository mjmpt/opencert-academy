---
id: saa-l-2.1
exam: saa-c03
lang: fr
title: "Couplage faible : SQS, SNS, EventBridge et conception événementielle"
summary: "Découplez les composants applicatifs avec des files d'attente, des rubriques et des bus d'événements afin que chaque partie puisse évoluer, tomber en panne et changer indépendamment."
---

## Scénario

Une boutique en ligne traite les commandes dans une seule application web monolithique. Lorsque le prestataire de paiement est lent, le passage en caisse se bloque. Lorsque l'équipe marketing lance une promotion, les mêmes serveurs qui affichent les pages génèrent également les factures et envoient les e-mails, ce qui provoque leur saturation. Une modification du code de facturation nécessite un redéploiement complet de toute l'application. Vous devez restructurer le flux de commande afin qu'un composant lent ou défaillant ne bloque pas les autres et que chaque partie évolue séparément.

## Ce qu'il faut savoir

### Le couplage fort et ses inconvénients

Deux composants sont en **couplage fort** lorsque l'un appelle l'autre directement et attend la réponse. Si le destinataire est lent, l'appelant est lent. Si le destinataire est indisponible, l'appelant échoue. Tous deux doivent monter en charge ensemble. Le **couplage faible** place un intermédiaire entre eux. L'émetteur transmet un message et poursuit son travail. Le récepteur le traite lorsqu'il le peut. Chaque côté peut échouer, évoluer, être déployé et remplacé indépendamment. Le couplage faible est un principe clé de fiabilité et de performance du Well-Architected Framework.

### Files d'attente : Amazon SQS

Amazon SQS est une file d'attente de messages entièrement gérée. Un producteur envoie des messages, les consommateurs interrogent la file, les traitent et les suppriment. La file stocke les messages de manière durable sur plusieurs zones de disponibilité. Points essentiels :

- Les **files Standard** offrent un débit presque illimité, une livraison au moins une fois et un ordre au mieux. Les consommateurs doivent être idempotents, car un message peut arriver deux fois.
- Les **files FIFO** préservent l'ordre au sein d'un groupe de messages et prennent en charge le traitement exactement une fois (avec déduplication), avec un débit inférieur aux files Standard. Leur nom se termine par `.fifo`.
- Le **délai de visibilité (visibility timeout)** masque un message aux autres consommateurs pendant qu'un consommateur le traite. Si le consommateur ne le supprime pas à temps, il réapparaît. Définissez-le plus long que le temps de traitement.
- La **scrutation longue (long polling)** (`ReceiveMessageWaitTimeSeconds` jusqu'à 20 secondes) réduit les réponses vides et les coûts.
- Une **file de lettres mortes (DLQ)** reçoit les messages dont le traitement a échoué après un nombre défini de tentatives (`maxReceiveCount`). Utilisez-la pour isoler les messages empoisonnés et déclencher des alarmes sur les échecs.
- Les **files à délai** et les minuteurs de messages reportent la livraison. La rétention est configurable d'une minute à 14 jours.

Une file sert aussi de tampon. Lorsque le producteur est plus rapide que les consommateurs, les messages s'accumulent et la métrique de **profondeur de file** augmente. Un groupe Auto Scaling peut ajuster les consommateurs selon le nombre de messages par instance.

### Rubriques : Amazon SNS

Amazon SNS est un service de publication/abonnement. Un éditeur envoie un message à une **rubrique (topic)** et SNS pousse une copie vers chaque abonné : files SQS, fonctions Lambda, points de terminaison HTTP, e-mail, SMS et notifications push mobiles. C'est le modèle **fan-out**. Le schéma courant consiste à relier SNS à plusieurs files SQS afin que chaque système en aval dispose de son propre tampon durable et de son propre comportement de nouvelle tentative. Le **filtrage de messages** permet à un abonné de ne recevoir que les messages dont les attributs correspondent à sa politique de filtrage. Les rubriques SNS FIFO préservent l'ordre et dédupliquent pour les files FIFO.

### Événements : Amazon EventBridge

EventBridge est un bus d'événements sans serveur. Les événements proviennent des services AWS (par exemple un changement d'état EC2 ou un constat GuardDuty), de vos applications et de partenaires SaaS. Les **règles** associent les événements à des motifs et les acheminent vers des cibles (Lambda, SQS, Step Functions, destinations d'API et bien d'autres). EventBridge fournit également **Scheduler** pour les tâches planifiées de type cron ou ponctuelles et **Pipes** pour les intégrations point à point avec filtrage et enrichissement. Choisissez EventBridge lorsque vous avez besoin d'un routage riche basé sur le contenu de l'événement, de nombreux événements de services AWS, d'une intégration SaaS ou de schémas, et SNS lorsque vous avez besoin d'une diffusion fan-out à haut volume du même message vers de nombreux points de terminaison.

### Comparaison des services

| Besoin | Service | Pourquoi |
|---|---|---|
| Mettre en tampon le travail pour que les consommateurs évoluent et réessayent | SQS | Modèle pull, durable, métrique de file d'attente |
| Diffuser un message vers de nombreux abonnés | SNS | Modèle push, fan-out, filtrage |
| Router des événements par contenu, réagir aux événements AWS ou SaaS | EventBridge | Règles, cibles, registre de schémas |
| Ordre strict et déduplication | SQS FIFO ou SNS FIFO | ID de groupe de messages |
| Flux avec relecture et lecteurs multiples | Kinesis Data Streams | Traité dans les leçons sur l'ingestion de données |

### Architecture événementielle

Dans une conception événementielle, les composants émettent des événements qui décrivent ce qui s'est passé (« OrderPlaced ») et d'autres réagissent. Les producteurs ignorent qui consomme l'événement. De nouveaux consommateurs peuvent être ajoutés sans modifier le producteur. Les compromis sont la cohérence à terme, un traçage plus complexe (utilisez X-Ray et des ID de corrélation) et la nécessité de gestionnaires idempotents.

## Comment cela fonctionne en pratique

Restructurer la boutique :

1. La couche web valide la commande, l'écrit dans DynamoDB et publie un événement `OrderPlaced` dans une rubrique SNS, puis renvoie une page de confirmation.
2. La rubrique diffuse en fan-out vers trois files SQS : `payments`, `invoices` et `emails`. Chacune possède une DLQ avec `maxReceiveCount` défini sur 5.
3. Un groupe de consommateurs composé d'instances EC2 (ou de fonctions Lambda) lit chaque file. Les workers de facturation montent en charge selon la charge en attente par instance. Des factures lentes ne ralentissent plus le passage en caisse.
4. Une alarme CloudWatch surveille `ApproximateAgeOfOldestMessage` pour chaque file ainsi que la profondeur de la DLQ.
5. EventBridge achemine l'événement `OrderShipped` du système d'entrepôt vers la file des e-mails et vers une fonction Lambda d'analytique.

Créer une file avec une DLQ depuis la CLI :

```bash
aws sqs create-queue --queue-name invoices-dlq
aws sqs create-queue --queue-name invoices \
  --attributes '{"VisibilityTimeout":"120","ReceiveMessageWaitTimeSeconds":"20","RedrivePolicy":"{\"deadLetterTargetArn\":\"arn:aws:sqs:eu-west-1:111122223333:invoices-dlq\",\"maxReceiveCount\":\"5\"}"}'
```

Abonner une file à une rubrique avec un filtre sur la valeur de la commande :

```bash
aws sns subscribe --topic-arn arn:aws:sns:eu-west-1:111122223333:orders \
  --protocol sqs --notification-endpoint arn:aws:sqs:eu-west-1:111122223333:invoices \
  --attributes '{"FilterPolicy":"{\"total\":[{\"numeric\":[\">=\",100]}]}"}'
```

La file a également besoin d'une politique de file autorisant la rubrique à lui envoyer des messages.

## Pièges courants

- **Délai de visibilité plus court que le temps de traitement.** Le message réapparaît et est traité deux fois. Rendez de toute façon les gestionnaires idempotents.
- **Utiliser SQS Standard lorsque l'ordre compte.** Utilisez FIFO avec un ID de groupe de messages et acceptez un débit moindre.
- **Absence de file de lettres mortes.** Un seul message empoisonné boucle indéfiniment et masque les vrais problèmes.
- **Utiliser la scrutation courte partout.** Elle renvoie des réponses vides et coûte plus cher. Utilisez la scrutation longue.
- **Appeler des services en aval de manière synchrone « juste cette fois ».** Un seul appel synchrone réintroduit le couplage.
- **Oublier la politique de file pour SNS.** L'abonnement existe mais la livraison échoue silencieusement.

## Points clés de l'examen

- Identifiez le service de découplage d'après le besoin : tampon (SQS), fan-out (SNS), routage d'événements (EventBridge).
- Choisissez entre files Standard et FIFO, et configurez correctement le délai de visibilité, la DLQ et la scrutation longue.
- Combinez SNS et SQS pour un fan-out avec des nouvelles tentatives indépendantes.
- Faites évoluer les consommateurs selon la profondeur de la file, et non uniquement selon le CPU.
- Expliquez les avantages de l'architecture événementielle et la nécessité de l'idempotence.

## Résumé

- Le couplage faible permet aux composants d'échouer, d'évoluer et d'être déployés indépendamment.
- SQS met le travail en tampon (pull). SNS diffuse les messages (push). EventBridge achemine les événements selon leur contenu.
- Les files Standard fonctionnent au moins une fois et sans ordre garanti. Les files FIFO sont ordonnées et dédupliquées.
- Les files de lettres mortes et les alarmes rendent les pannes visibles.
- La profondeur de la file pilote la mise à l'échelle des consommateurs.
- Les systèmes événementiels nécessitent des gestionnaires idempotents et un bon traçage.
