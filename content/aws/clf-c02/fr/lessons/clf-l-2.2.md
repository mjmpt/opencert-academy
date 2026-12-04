---
id: clf-l-2.2
exam: clf-c02
lang: fr
title: "Sécurité, gouvernance et conformité : Artifact, chiffrement, CloudTrail et Config"
summary: "Où trouver les rapports de conformité d'AWS, comment les données sont chiffrées en transit et au repos avec AWS KMS, et quels services enregistrent l'activité, la configuration et les preuves d'audit."
---

## Scénario

Une entreprise de paiement se prépare à son évaluation annuelle PCI DSS. L'évaluateur envoie une liste de trois éléments. Premièrement, la preuve qu'AWS lui-même respecte PCI DSS pour l'infrastructure utilisée par l'entreprise. Deuxièmement, la preuve que les données de cartes stockées sont chiffrées et que l'entreprise contrôle les clés. Troisièmement, un relevé de la personne qui a modifié le groupe de sécurité devant l'API de paiement le 14 du mois dernier, avec l'état du groupe avant et après. Le responsable conformité transmet la liste à l'équipe cloud avec une note : « Dites-moi quel service AWS me donne chaque réponse, et mettez tout en place pour que l'an prochain ne prenne qu'un après-midi. »

## Ce qu'il faut savoir

### Documents de conformité : AWS Artifact

**AWS Artifact** fournit, à la demande, le téléchargement des documents de sécurité et de conformité d'AWS, comme les certifications ISO, les attestations PCI DSS et les rapports SOC. Ce sont des rapports d'auditeurs indépendants sur les contrôles qu'AWS exécute. Artifact sert aussi à consulter et à accepter les accords conclus avec AWS pour votre compte ou votre organisation, par exemple un avenant d'associé commercial pour les données de santé. L'accès se fait depuis la console et il est gratuit.

Artifact prouve ce dont **AWS** est responsable. Il ne prouve pas que votre propre configuration est conforme. Vous montrez votre part avec vos propres preuves, ce qui revient au modèle de responsabilité partagée.

### Les programmes de conformité varient selon le service

AWS participe à de nombreux programmes de conformité, et chaque programme liste les services couverts. Avant de placer des données réglementées dans un service, vérifiez que ce service figure dans la liste de ce programme. Un service adapté à des données générales peut ne pas encore être couvert par un référentiel précis dans votre Région.

### Chiffrement en transit et au repos

- **En transit** : les données qui circulent entre les clients et les points de terminaison AWS utilisent TLS. Vous utilisez aussi TLS entre vos propres composants, par exemple entre l'application et la base de données.
- **Au repos** : la plupart des services de stockage et de bases de données d'AWS peuvent chiffrer les données sur disque. Beaucoup le font désormais par défaut. Amazon S3, par exemple, chiffre les nouveaux objets par défaut.

### AWS Key Management Service

**AWS KMS** vous permet de créer et de contrôler les clés qui servent à chiffrer et à signer vos données. Les clés sont protégées par des modules de sécurité matériels et ne quittent jamais KMS en clair. D'autres services, comme Amazon S3, Amazon EBS et Amazon RDS, font appel à KMS pour protéger leurs clés de données.

| Type de clé | Qui la gère | Usage typique |
|---|---|---|
| **Clés détenues par AWS** | AWS, utilisées pour de nombreux comptes | Chiffrement par défaut lorsque vous n'avez pas besoin de voir ou de gérer la clé |
| **Clés gérées par AWS** | AWS, dans votre compte, pour un seul service | Chiffrement avec une clé visible dans votre compte et auditable |
| **Clés gérées par le client** | Vous | Votre propre politique de clé, vos réglages de rotation et la possibilité de désactiver la clé |

Une **politique de clé** définit qui peut utiliser et gérer chaque clé. Pour l'évaluateur, les clés gérées par le client montrent que l'entreprise contrôle l'accès aux clés des données de cartes, et chaque utilisation d'une clé est journalisée dans CloudTrail.

### Enregistrer l'activité, la configuration et les preuves

Plusieurs services répondent à des questions d'audit différentes. Apprenez-les comme un ensemble.

| Service | Répond à la question | Exemple |
|---|---|---|
| **AWS CloudTrail** | Qui a fait quoi, quand, et depuis où ? | L'appel `AuthorizeSecurityGroupIngress` de l'utilisateur dana à 22 h 41 |
| **AWS Config** | À quoi ressemblait cette ressource au fil du temps, et respecte-t-elle mes règles ? | Le groupe de sécurité avant et après, et une règle qui signale le port 22 ouvert à tous |
| **Amazon CloudWatch** | Quelles sont ses performances, et faut-il alerter quelqu'un ? | Métriques, journaux et alarmes de l'API de paiement |
| **AWS Audit Manager** | Comment collecter des preuves et les relier à un référentiel ? | Preuves des contrôles PCI DSS collectées en continu |
| **AWS Security Hub** | Où sont mes constats de sécurité, et comment me situer par rapport aux normes ? | Une vue unique des constats sur tous les comptes |

### CloudTrail en détail

CloudTrail enregistre l'activité des API dans votre compte : actions de la console, appels de la CLI et du SDK, et appels effectués par les services AWS pour votre compte. L'**historique des événements** de la console affiche sans surcoût les événements de gestion des 90 derniers jours. Pour une conservation plus longue, vous créez un **journal de suivi** (trail) qui livre les fichiers journaux dans un bucket S3, ou vous utilisez CloudTrail Lake pour interroger les événements.

### Config en détail

AWS Config enregistre la configuration des ressources prises en charge et conserve un historique des modifications. Les **règles Config** évaluent les ressources par rapport aux réglages souhaités, par exemple « tous les volumes EBS sont chiffrés » ou « aucun groupe de sécurité n'autorise SSH depuis n'importe où », et marquent chaque ressource comme conforme ou non conforme. Les **packs de conformité** regroupent des règles pour un référentiel.

### Gouvernance à grande échelle

Les grandes entreprises utilisent aussi **AWS Organizations** avec des politiques de contrôle de service pour bloquer certaines actions dans tous les comptes membres, et **AWS Control Tower** pour mettre en place un environnement multicompte encadré par des garde-fous. Ces notions reviendront dans les leçons sur les accès et la facturation.

## Comment cela fonctionne en pratique

L'équipe cloud répond à l'évaluateur point par point et automatise l'année suivante.

```text
Point 1 : preuves PCI DSS d'AWS
  Console : AWS Artifact > Reports > rechercher "PCI"
  Télécharger l'attestation en vigueur, la ranger dans le dossier d'audit

Point 2 : chiffrement des données de carte stockées
  Bucket S3 card-vault : chiffrement par défaut SSE-KMS, clé gérée par le client
  Base RDS payments : stockage chiffré avec la même famille de clés
  Politique de clé : seul le rôle payments-app peut déchiffrer
  Preuves : JSON de la politique de clé, résultats des règles Config, événements Decrypt de CloudTrail

Point 3 : modification du groupe de sécurité le 14
  CloudTrail : événement AuthorizeSecurityGroupIngress, utilisateur, IP source, heure
  Config : historique de configuration de sg-0a1b2c3d, avant et après
```

### Retrouver la modification dans CloudTrail

Depuis la CLI, l'ingénieur recherche l'événement par son nom :

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

Le résultat indique l'utilisateur, l'heure, l'IP source et les paramètres de la requête, qui comprennent le port et la plage CIDR ajoutés.

### Simplifier l'année suivante

1. Créer un **journal de suivi d'organisation** pour que chaque compte envoie ses journaux CloudTrail vers un seul bucket S3 protégé, avec une longue conservation.
2. Activer **AWS Config** dans chaque compte et chaque Région utilisés, avec un pack de conformité pour l'environnement de paiement.
3. Mettre en place une évaluation **AWS Audit Manager** avec le référentiel PCI DSS, pour que les preuves soient collectées en continu.
4. Conserver l'étape de téléchargement Artifact dans le runbook d'audit, car l'attestation est renouvelée chaque année.

## Pièges courants

- **Utiliser CloudTrail pour savoir « à quoi cela ressemblait ».** CloudTrail enregistre l'appel d'API. Config enregistre la configuration obtenue et l'état de conformité.
- **Penser qu'Artifact prouve votre conformité.** Il ne couvre que les contrôles d'AWS. Vos propres contrôles exigent vos propres preuves.
- **S'appuyer sur 90 jours d'historique des événements.** Les audits demandent souvent un an ou plus ; créez un journal de suivi vers S3.
- **Supposer que chaque service est couvert par chaque programme.** Vérifiez la liste des services couverts pour le référentiel concerné.
- **Considérer CloudWatch comme le journal d'audit.** CloudWatch sert aux métriques, aux journaux et aux alarmes ; CloudTrail est le registre des actions d'API.

## Points clés de l'examen

- Savoir qu'AWS Artifact fournit à la demande les rapports de conformité d'AWS et les accords.
- Distinguer CloudTrail (qui a fait quoi), Config (état et règles des ressources) et CloudWatch (performances et alarmes).
- Décrire le chiffrement en transit et au repos, et le rôle d'AWS KMS dans la gestion des clés.
- Reconnaître AWS Audit Manager pour la collecte continue de preuves reliées à des référentiels.
- Comprendre que les exigences de conformité diffèrent selon le service et le programme.

## Résumé

- AWS Artifact fournit gratuitement les rapports d'audit d'AWS et permet d'accepter des accords.
- AWS KMS crée et contrôle les clés de chiffrement ; les politiques de clés contrôlent leur usage.
- CloudTrail enregistre l'activité d'API ; l'historique des événements couvre 90 jours, les journaux de suivi conservent les journaux plus longtemps.
- AWS Config enregistre l'historique de configuration et le vérifie par rapport à des règles.
- Audit Manager collecte les preuves pour les référentiels ; Security Hub regroupe les constats dans une vue unique.
