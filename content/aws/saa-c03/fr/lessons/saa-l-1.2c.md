---
id: saa-l-1.2c
exam: saa-c03
lang: fr
title: "Services de détection des menaces et de gouvernance: GuardDuty, Macie, Inspector, Security Hub, Config et CloudTrail"
summary: "Choisissez les services de sécurité AWS qui détectent les menaces, trouvent les données sensibles, recherchent les vulnérabilités et enregistrent l'activité."
---

## Scénario

Une entreprise de logistique reçoit une alerte d'un client: une instance EC2 de son compte contacte un pool connu de minage de cryptomonnaie. Personne ne l'a remarqué pendant une semaine. Le responsable de la sécurité découvre également qu'un compartiment S3 contient des feuilles de calcul de clients avec des numéros d'identification nationaux, que plusieurs AMI exécutent des paquets vulnérables et que personne ne peut dire qui a supprimé un groupe de sécurité le mois dernier. L'équipe dispose d'un budget pour des services gérés, pas pour construire un pipeline de détection.

## Ce qu'il faut savoir

L'examen décrit de nombreux services de sécurité par cas d'usage. Une méthode fiable pour les distinguer consiste à demander à quelle question chacun répond.

| Question | Service |
|---|---|
| Quelqu'un attaque-t-il ou utilise-t-il abusivement mon compte ou mes charges de travail en ce moment? | Amazon GuardDuty |
| Où sont stockées les données sensibles dans S3? | Amazon Macie |
| Mes instances, images de conteneurs et fonctions Lambda sont-elles vulnérables? | Amazon Inspector |
| Quelle est la posture de sécurité combinée entre les comptes et les services? | AWS Security Hub |
| Qui a appelé quelle API, d'où et quand? | AWS CloudTrail |
| Quelle est la configuration de mes ressources et a-t-elle dérivé par rapport aux règles? | AWS Config |
| Qu'est-ce qui a causé une constatation et jusqu'où s'est-elle propagée? | Amazon Detective |

### Amazon GuardDuty

GuardDuty est un service géré de détection des menaces. Il analyse les événements de gestion et de données CloudTrail, les journaux de flux VPC, les journaux de requêtes DNS et, avec des plans de protection facultatifs, les événements de données S3, les journaux d'audit EKS et l'activité d'exécution, l'activité de connexion RDS, l'activité réseau Lambda et les logiciels malveillants dans les volumes EBS ou les objets S3. Il utilise des flux de renseignements sur les menaces et le machine learning, et produit des constatations (findings) avec un niveau de gravité. Vous n'installez pas d'agents pour les sources de données de base et vous n'avez pas besoin d'activer les journaux vous-même. Dans une organisation, un compte administrateur délégué peut activer GuardDuty pour tous les comptes membres. Les constatations peuvent déclencher des règles EventBridge qui invoquent Lambda ou Systems Manager pour isoler une instance.

### Amazon Macie

Macie découvre et protège les données sensibles dans Amazon S3. Il inventorie les compartiments, signale ceux qui sont publics ou non chiffrés et exécute des tâches de découverte utilisant des identificateurs de données gérés (par exemple numéros de carte de crédit et identifiants nationaux) ainsi que des identificateurs personnalisés. Les résultats sont des constatations envoyées à Security Hub et EventBridge. Utilisez Macie lorsque l'exigence est de "trouver des informations personnellement identifiables dans S3".

### Amazon Inspector

Inspector recherche les vulnérabilités logicielles et l'exposition réseau involontaire dans les instances Amazon EC2, les images de conteneurs dans Amazon ECR et les fonctions AWS Lambda. Il s'exécute en continu et relance une analyse lorsqu'une nouvelle vulnérabilité est publiée ou que la charge de travail change. Les constatations incluent un score de risque basé sur l'exploitabilité et l'exposition. L'analyse EC2 utilise l'agent Systems Manager, ou une méthode sans agent pour les instances qui n'en disposent pas.

### AWS Security Hub

Security Hub collecte les constatations provenant de GuardDuty, Inspector, Macie, Firewall Manager, IAM Access Analyzer et de produits partenaires, les normalise dans un format standard et exécute des contrôles automatisés par rapport à des normes telles qu'AWS Foundational Security Best Practices et le CIS AWS Foundations Benchmark. Il fournit un score et un emplacement unique pour visualiser les tendances entre comptes et Régions.

### AWS CloudTrail

CloudTrail enregistre les appels d'API et les actions de console sous forme d'événements. Les **événements de gestion** (plan de contrôle, par exemple `CreateBucket`) sont journalisés par défaut dans l'historique des événements de 90 jours. Les **événements de données** (par exemple S3 `GetObject` et Lambda `Invoke`) engendrent des frais supplémentaires et doivent être activés. Un **journal de suivi (trail)** distribue les événements vers S3, éventuellement vers CloudWatch Logs, et peut couvrir toutes les Régions ainsi que l'ensemble de l'organisation. Activez la validation des fichiers journaux pour détecter toute falsification, chiffrez avec KMS et envoyez les journaux vers un compte distinct d'archivage des journaux à l'accès restreint. CloudTrail Lake propose des requêtes SQL sur les événements.

### AWS Config

Config enregistre les modifications de configuration des ressources prises en charge et conserve un historique. Les **règles Config** évaluent les ressources par rapport aux paramètres souhaités (par exemple "les compartiments S3 doivent avoir le chiffrement activé" ou "les groupes de sécurité ne doivent pas autoriser 0.0.0.0/0 sur le port 22"). Les **actions de correction** utilisent des documents Systems Manager Automation pour corriger la non-conformité. Les **packs de conformité** regroupent des règles. Les agrégateurs collectent les données depuis de nombreux comptes.

### Autres services de la même famille

- **Amazon Detective** construit un graphe à partir de CloudTrail, des journaux de flux VPC et des constatations GuardDuty pour rechercher la cause profonde.
- **IAM Access Analyzer** détecte les ressources partagées en dehors de votre zone de confiance et les accès inutilisés.
- **AWS Systems Manager Patch Manager** applique les correctifs. Inspector détecte la vulnérabilité, Patch Manager la corrige.
- **Amazon Security Lake** centralise les données de sécurité dans un format standard (OCSF) dans votre compte.

## Comment cela fonctionne en pratique

Plan d'intervention pour l'incident de minage, bâti à partir de services gérés:

1. Activez GuardDuty dans tous les comptes et Régions avec l'administrateur délégué de l'organisation. Des constatations telles que `CryptoCurrency:EC2/BitcoinTool.B!DNS` apparaissent dans la console.
2. Créez une règle EventBridge correspondant aux constatations GuardDuty de gravité élevée.
3. Ciblez une fonction Lambda (ou SSM Automation) qui remplace le groupe de sécurité de l'instance par un groupe d'isolement, prend un instantané des volumes et balise l'instance.
4. Activez Macie sur le compartiment contenant les feuilles de calcul et lancez une tâche de découverte. Corrigez le compartiment avec le chiffrement et une politique plus stricte.
5. Activez Inspector pour EC2 et ECR. Utilisez les constatations pour prioriser l'application des correctifs et construire une nouvelle AMI de référence.
6. Consultez l'historique des événements CloudTrail pour `DeleteSecurityGroup` et lisez `userIdentity` pour trouver qui l'a fait.
7. Utilisez Config pour voir à quoi ressemblait le groupe de sécurité avant la modification et ajoutez une règle pour alerter en cas de SSH ouvert.

Un modèle d'événement EventBridge pour les constatations GuardDuty de gravité 7 ou plus:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": { "severity": [{ "numeric": [">=", 7] }] }
}
```

Rechercher un événement depuis la CLI:

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup \
  --max-results 5
```

## Pièges courants

- **Utiliser GuardDuty pour trouver des données sensibles.** C'est le rôle de Macie. GuardDuty détecte les menaces.
- **Attendre de CloudTrail qu'il génère des alertes.** Il enregistre. Associez-le à des filtres métriques CloudWatch, EventBridge ou GuardDuty.
- **Laisser les événements de données désactivés.** Les événements de gestion n'indiquent pas qui a lu un objet S3.
- **Conserver les trails dans le même compte que celui accessible aux attaquants.** Envoyez les journaux vers un compte d'archivage des journaux verrouillé.
- **Confondre Config et CloudTrail.** CloudTrail indique qui a fait quoi. Config indique à quoi ressemble la ressource et si elle est conforme.
- **Activer les services dans une seule Région.** Les menaces apparaissent aussi dans les Régions inutilisées.

## Points clés de l'examen

- Associez une exigence à GuardDuty, Macie, Inspector, Security Hub, Detective, Config ou CloudTrail.
- Concevez une correction automatisée avec EventBridge, Lambda et Systems Manager.
- Centralisez les journaux et les constatations entre les comptes grâce aux fonctionnalités au niveau de l'organisation.
- Protégez les journaux d'audit par validation, chiffrement KMS et compte distinct.
- Choisissez les règles Config pour la dérive de conformité et CloudTrail pour l'audit des API.

## Résumé

- GuardDuty détecte les menaces à partir des journaux et flux, Macie trouve les données sensibles dans S3, Inspector détecte les vulnérabilités.
- Security Hub agrège les constatations et vérifie les normes. Detective aide à l'investigation.
- CloudTrail enregistre l'activité API. Les événements de gestion sont activés par défaut dans l'historique des événements, les événements de données sont sur activation volontaire.
- Config suit l'état des ressources et évalue les règles, avec correction facultative.
- EventBridge relie les constatations à une réponse automatisée.
- Activez les services dans tous les comptes et toutes les Régions via l'organisation.
