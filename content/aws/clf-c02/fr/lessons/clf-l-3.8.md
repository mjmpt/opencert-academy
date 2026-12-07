---
id: clf-l-3.8
exam: clf-c02
lang: fr
title: "Autres services du périmètre : messagerie, applications métier, outils développeur, informatique de l'utilisateur final et IoT"
summary: "SQS, SNS et EventBridge pour découpler, Amazon Connect et Amazon SES pour les besoins métier, CodeBuild, CodePipeline et X-Ray pour les développeurs, WorkSpaces, Amplify et AWS IoT Core."
---

## Scénario

Le service de commandes d'une entreprise de e-commerce plante chaque fois que le système de l'entrepôt ralentit, car chaque commande attend la réponse de l'entrepôt avant de confirmer au client. Le service client veut un centre de contact dans le cloud à la place de son ancien système téléphonique. Le marketing doit envoyer des e-mails de confirmation de commande à grande échelle. Des prestataires installés dans un autre pays ont besoin d'un bureau Windows avec les outils de l'entreprise, sans qu'on leur envoie d'ordinateurs portables. Les développeurs veulent des builds automatisés et un moyen de voir quelle partie du paiement est lente. L'équipe plateforme reçoit ces cinq demandes lors d'une même réunion de planification de sprint.

## Ce qu'il faut savoir

### Intégration des applications

Le découplage signifie que les composants communiquent via une mémoire tampon ou un courtier, au lieu de s'appeler directement. Si une partie ralentit ou tombe en panne, les autres continuent de fonctionner.

| Service | Modèle | Fonctionnement | Exemple |
|---|---|---|---|
| **Amazon SQS** | **File d'attente** | Un producteur envoie des messages dans une file ; un consommateur les récupère quand il est prêt et les supprime après traitement | Les commandes attendent dans une file jusqu'à ce que l'entrepôt les prenne en charge |
| **Amazon SNS** | **Publication et abonnement** | Un éditeur envoie un message à une rubrique ; SNS pousse une copie à chaque abonné (e-mail, SMS, HTTP, SQS, Lambda) | « Commande expédiée » part en même temps vers le client et vers l'analytique |
| **Amazon EventBridge** | **Bus d'événements** | Les événements des services AWS, de vos applications et des partenaires SaaS sont filtrés par des règles et acheminés vers des cibles | Quand un paiement échoue, lancer une fonction Lambda |

SQS propose des **files standard** à très haut débit et des **files FIFO** qui conservent l'ordre et traitent chaque message une seule fois. Une file conserve les messages pendant une durée de rétention que vous définissez. Un consommateur lent rattrape donc son retard plus tard, au lieu de perdre du travail.

### Applications métier

- **Amazon Connect** est un centre de contact dans le cloud pour la voix et le chat. Vous payez ce que vous utilisez, sans matériel téléphonique. Il peut s'appuyer sur des bots Amazon Lex pour le libre-service.
- **Amazon Simple Email Service (Amazon SES)** envoie des e-mails transactionnels et marketing à grande échelle, et peut aussi en recevoir.

### Outils pour les développeurs

| Service | Rôle |
|---|---|
| **AWS CodeBuild** | Compile le code source, exécute les tests et produit les artefacts de build, sans serveur de build à gérer |
| **AWS CodePipeline** | Automatise le flux de publication, de la source au build, aux tests et au déploiement |
| **AWS CodeDeploy** | Automatise les déploiements sur EC2, les serveurs sur site, Lambda et ECS |
| **AWS X-Ray** | Trace les requêtes à travers une application distribuée pour repérer les composants lents ou défaillants |

### Informatique de l'utilisateur final

- **Amazon WorkSpaces** fournit des bureaux virtuels, Windows ou Linux, auxquels les utilisateurs accèdent depuis presque n'importe quel appareil. Les données restent dans AWS, et non sur l'appareil.
- La famille WorkSpaces comprend aussi la diffusion d'applications, qui diffuse une seule application de bureau vers un navigateur, et **Amazon WorkSpaces Secure Browser**, un navigateur géré pour accéder aux sites internes et aux applications SaaS depuis des appareils non gérés.

### Front-end, mobile et IoT

- **AWS Amplify** crée, héberge et met à l'échelle des applications web, avec une base de données Postgres gérée et une authentification des utilisateurs, toutes reliées aux services AWS.
- **AWS AppSync** fournit des API GraphQL gérées pour les applications.
- **AWS IoT Core** connecte les appareils au cloud, leur permet d'envoyer et de recevoir des messages de manière sécurisée, et achemine leurs données vers d'autres services AWS.

### Accompagnement des clients

La liste des tâches mentionne aussi l'accompagnement des clients, c'est-à-dire AWS Support. Ce sujet est traité dans la leçon sur le support.

### Pourquoi le découplage compte pour la fiabilité

Dans une conception fortement couplée, chaque appel attend que le composant suivant réponde. Un entrepôt lent rend le service de commandes lent, et un entrepôt en panne fait tomber le service de commandes. Une file d'attente casse cette chaîne. Le service de commandes a seulement besoin que la file accepte le message. SQS est un service géré et hautement disponible, donc le service de commandes continue de fonctionner pendant la panne de l'entrepôt. C'est le principe de conception « découpler les composants » du Well-Architected Framework, appliqué avec un service géré plutôt qu'avec du code sur mesure.

### Comment les outils développeur s'articulent

Un flux de publication typique commence quand un développeur fusionne son code. CodePipeline détecte le changement dans le dépôt source et démarre le pipeline. CodeBuild compile le code et exécute les tests unitaires. Si les tests réussissent, CodeDeploy ou une autre action de déploiement met en production la nouvelle version, souvent d'abord dans une étape de test, puis en production après une approbation. X-Ray montre ensuite le comportement de la nouvelle version sous un trafic réel. Chaque outil fait une seule chose, et ensemble ils remplacent une liste de contrôle de publication manuelle.

## Comment cela fonctionne en pratique

L'équipe plateforme répond aux cinq demandes.

```text
Demande                        Service                   Remarques
Le service de commandes plante Amazon SQS queue          Le service de commandes envoie, l'entrepôt interroge
Notifications de commande      Rubrique Amazon SNS       E-mail client et file d'analyse
Centre d'appels cloud          Amazon Connect            Bot Lex pour « où est ma commande »
E-mails de confirmation        Amazon SES                Domaine d'envoi vérifié
Postes des prestataires        Amazon WorkSpaces         Offre Windows, image avec les outils de l'entreprise
Compilations et paiement lent  CodePipeline, CodeBuild,  Pipeline à chaque fusion ;
                               AWS X-Ray                 traces des requêtes de paiement
```

### Découpler le service de commandes

Avant, le service de commandes appelait l'API de l'entrepôt et attendait. Maintenant, il écrit un message dans une file et confirme la commande au client immédiatement.

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

Le travailleur de l'entrepôt interroge la file, traite chaque commande et supprime le message :

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

Si l'entrepôt est lent, les messages attendent dans la file. Le service de commandes ne plante plus, et aucune commande n'est perdue.

### Diffusion en parallèle avec SNS

Quand une commande part, l'entrepôt publie un seul message dans une rubrique SNS. La rubrique a deux abonnés : un point de terminaison e-mail pour le client et une file SQS pour l'analytique. Une publication, deux livraisons, et ajouter plus tard un troisième abonné ne demande aucune modification de code dans l'entrepôt.

### Repérer l'étape lente du paiement

Les développeurs activent le traçage X-Ray pour l'API de paiement et ses fonctions Lambda. La carte de services X-Ray montre que 80 % du temps de paiement est passé à attendre un appel de calcul de taxes, que l'équipe met en cache.

## Pièges courants

- **Utiliser SNS quand un consommateur doit traiter chaque message à son propre rythme.** SNS pousse ; SQS stocke jusqu'à ce que le consommateur tire les messages.
- **Utiliser SQS pour envoyer un message à plusieurs destinataires.** Utilisez la diffusion SNS vers plusieurs files ou points de terminaison.
- **Confondre EventBridge et SQS.** EventBridge achemine les événements vers des cibles selon des règles ; SQS met les messages en tampon pour un consommateur.
- **Choisir WorkSpaces alors que les utilisateurs n'ont besoin que d'une application ou d'un navigateur.** La diffusion d'applications ou WorkSpaces Secure Browser peut mieux convenir.
- **Croire que X-Ray construit du code.** X-Ray trace les requêtes ; CodeBuild effectue les builds et CodePipeline orchestre les publications.

## Points clés de l'examen

- Choisir SQS, SNS ou EventBridge pour le découplage, la diffusion en parallèle ou le routage d'événements.
- Reconnaître Amazon Connect pour les centres de contact et Amazon SES pour les e-mails.
- Associer CodeBuild, CodePipeline, CodeDeploy et X-Ray à leurs rôles.
- Identifier WorkSpaces et WorkSpaces Secure Browser pour l'informatique de l'utilisateur final.
- Connaître AWS Amplify pour héberger et faire évoluer des applications web avec une base de données et une authentification gérées, et AWS IoT Core pour connecter des appareils.

## Résumé

- SQS met les messages en file pour que les composants travaillent à leur propre rythme ; SNS pousse un message vers de nombreux abonnés.
- EventBridge achemine les événements venant d'AWS, de vos applications et des partenaires SaaS grâce à des règles.
- Amazon Connect est un centre de contact dans le cloud ; Amazon SES envoie des e-mails à grande échelle.
- CodeBuild construit, CodePipeline automatise les publications, X-Ray trace les requêtes.
- WorkSpaces fournit des bureaux virtuels ; Amplify crée et héberge des applications web ; IoT Core connecte les appareils.
