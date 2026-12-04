---
id: saa-l-1.3c
exam: saa-c03
lang: fr
title: "Protection des données, gouvernance et reprise : contrôles S3, Object Lock, Backup et conformité"
summary: "Appliquez des contrôles d'accès aux données, de rétention, de classification, de sauvegarde et de réplication pour répondre aux exigences de conformité et de reprise."
---

## Scénario

Une banque régionale doit conserver les dossiers de prêts sans modification pendant sept ans, prouver que personne, y compris les administrateurs, ne les a modifiés, restaurer une base de données à n'importe quel moment des 35 derniers jours après une mise à jour erronée et conserver une copie des données critiques dans une deuxième Région. Elle a également besoin des rapports de conformité que AWS publie sur ses propres contrôles pour ses auditeurs internes. La conception doit relier les règles de rétention, le contrôle d'accès et la reprise.

## Ce qu'il faut savoir

### Classification des données et gouvernance

La gouvernance commence par savoir quelles données vous détenez. Classez les données par sensibilité (public, interne, confidentiel, réglementé) et étiquetez-les avec des tags afin que les politiques puissent suivre ces tags. Amazon Macie détecte les données sensibles dans S3. Le contrôle d'accès basé sur les attributs (ABAC) permet aux politiques IAM de comparer un tag de principal avec un tag de ressource. AWS Lake Formation ajoute des autorisations au niveau des colonnes et des lignes pour les lacs de données. Les politiques de tags d'AWS Organizations garantissent la cohérence des tags. AWS Config et Security Hub vérifient que les compartiments et les volumes sont chiffrés et ne sont pas publics.

### Contrôler l'accès aux données S3

S3 fournit plusieurs couches évaluées ensemble :

- **Block Public Access** au niveau du compte et du compartiment supplante les ACL et politiques publiques. Activez-le pour tous les comptes, sauf si un compartiment doit être public.
- **Politiques de compartiment** pour l'accès intercompte et conditionnel (`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- **Object Ownership** défini sur « bucket owner enforced » désactive les ACL afin que les politiques soient le seul contrôle d'accès.
- **Access Points** attribuent à chaque application son propre nom et sa propre politique pour un compartiment partagé.
- **URL présignées** donnent un accès limité dans le temps à un seul objet.
- **MFA Delete** (avec le versioning) exige une authentification MFA pour supprimer des versions ou modifier le versioning.

### Rétention et immuabilité

**S3 Versioning** conserve chaque version d'un objet, ce qui permet d'annuler un écrasement ou une suppression. Une suppression ajoute un marqueur de suppression plutôt que d'effacer les données. **S3 Object Lock** offre une protection WORM (write once, read many) et fonctionne sur les compartiments avec versioning. Il dispose de deux modes de rétention :

| Mode | Qui peut lever la protection avant l'échéance | Usage typique |
|---|---|---|
| Governance | Les utilisateurs disposant d'une autorisation spéciale (`s3:BypassGovernanceRetention`) | Règles de rétention internes avec possibilité de dérogation |
| Compliance | Personne, y compris l'utilisateur root. La période de rétention ne peut pas être raccourcie. | Réglementations exigeant l'immuabilité |

Une **conservation légale (legal hold)** est distincte des périodes de rétention. Elle empêche la suppression jusqu'à son retrait et n'a pas de date d'expiration. **S3 Glacier Vault Lock** offre un verrouillage similaire pour les coffres S3 Glacier. Les **règles de cycle de vie** S3 déplacent et font expirer les objets afin que les données soient supprimées à la fin de la période de rétention.

### Sauvegarde et réplication

**AWS Backup** est un service centralisé de gestion des politiques de sauvegarde pour de nombreux services : EC2 et EBS, RDS et Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway et d'autres. Un **plan de sauvegarde (backup plan)** définit la planification, la fenêtre, le cycle de vie (transition vers le stockage froid et expiration) et les règles de copie. Les sauvegardes sont placées dans un **coffre de sauvegarde (backup vault)**, qui peut être verrouillé avec **Vault Lock** (WORM) et copié entre Régions et entre comptes. Backup prend en charge les politiques à l'échelle de l'organisation et les cadres d'audit via **Backup Audit Manager**.

Les options natives des services sont également importantes :

- Les **sauvegardes automatisées RDS** offrent une récupération à un instant donné dans la période de rétention (1 à 35 jours) et les **instantanés manuels** restent jusqu'à leur suppression.
- Les **instantanés EBS** sont incrémentiels et stockés dans S3 en arrière-plan. Amazon Data Lifecycle Manager les automatise.
- **DynamoDB** dispose de sauvegardes à la demande et d'une récupération à un instant donné sur les 35 derniers jours.
- **S3 Replication** : Cross-Region Replication (CRR) et Same-Region Replication (SRR) copient les nouveaux objets de manière asynchrone et nécessitent le versioning sur les deux compartiments. Les objets existants sont copiés avec Batch Replication. Replication Time Control ajoute un objectif de 15 minutes pour la réplication de la plupart des objets.

### Répondre aux exigences de conformité

AWS applique la responsabilité partagée : AWS certifie l'infrastructure et vous devez configurer votre charge de travail. **AWS Artifact** est le portail des rapports de conformité AWS (SOC, PCI, ISO) et des accords. **AWS Audit Manager** collecte les preuves de vos propres contrôles. Les **packs de conformité Config** et les normes Security Hub vérifient la configuration. Le choix de la Région et les politiques de contrôle de service (SCP) limitant les Régions aident à respecter les exigences de résidence des données.

## Comment cela fonctionne en pratique

Conception pour la banque :

1. Créez un compartiment avec le versioning et Object Lock activés dès la création. Définissez une rétention par défaut de sept ans en mode Compliance.
2. Activez Block Public Access, la propriété « bucket owner enforced » et SSE-KMS avec une clé gérée par le client.
3. Configurez CRR vers un compartiment dans une deuxième Région, avec une clé de réplique dans cette Région.
4. Ajoutez une règle de cycle de vie qui déplace les objets vers S3 Glacier Flexible Retrieval après 90 jours et fait expirer les versions actuelles à la fin de la période de rétention.
5. Créez un plan AWS Backup pour la base de données RDS : sauvegarde quotidienne avec rétention de 35 jours, copie vers un coffre dans une autre Région et coffre verrouillé.
6. Téléchargez les rapports AWS SOC et PCI depuis AWS Artifact pour les auditeurs et mappez les contrôles propres à la banque dans Audit Manager.

La rétention par défaut peut être définie depuis la CLI :

```bash
aws s3api put-object-lock-configuration --bucket loan-records-prod \
  --object-lock-configuration '{"ObjectLockEnabled":"Enabled","Rule":{"DefaultRetention":{"Mode":"COMPLIANCE","Years":7}}}'
```

Restauration à un instant donné de la mise à jour erronée :

```bash
aws rds restore-db-instance-to-point-in-time --source-db-instance-identifier loans-db \
  --target-db-instance-identifier loans-db-restore --restore-time 2026-11-20T09:15:00Z
```

## Pièges courants

- **Choisir le mode Governance lorsque le régulateur exige l'immuabilité.** Le mode Compliance est celui que personne ne peut contourner.
- **Activer Object Lock après la création du compartiment sans planification.** Il exige le versioning, et vous devez le planifier avant de charger des données.
- **Attendre de la réplication qu'elle copie automatiquement les suppressions ou les objets existants.** Les objets existants nécessitent Batch Replication, et les marqueurs de suppression ne sont pas répliqués par défaut.
- **Conserver les sauvegardes uniquement dans le même compte et la même Région.** Une compromission du compte ou un incident régional affecte aussi les sauvegardes. Copiez entre comptes et entre Régions.
- **Confondre Artifact et Audit Manager.** Artifact fournit les rapports d'AWS. Audit Manager rassemble vos preuves.
- **S'appuyer sur les ACL.** Désactivez-les avec « bucket owner enforced » et utilisez des politiques.

## Points clés de l'examen

- Choisissez les modes d'Object Lock, les conservations légales et Vault Lock pour les exigences de rétention.
- Combinez versioning, MFA Delete et réplication pour la protection contre la suppression.
- Choisissez AWS Backup pour une sauvegarde centralisée basée sur des politiques, et les fonctionnalités natives pour la récupération à un instant donné.
- Utilisez Artifact pour les documents de conformité AWS et Macie, Config et Lake Formation pour la gouvernance.
- Concevez des copies inter-Régions et intercomptes pour la reprise.

## Résumé

- Classez et étiquetez les données, puis appliquez les contrôles d'accès via les politiques, Block Public Access et les tags.
- Le versioning protège contre l'écrasement et la suppression. Object Lock offre une rétention WORM en mode Governance ou Compliance.
- AWS Backup centralise les plans de sauvegarde, les coffres, les copies inter-Régions et Vault Lock.
- La réplication S3 nécessite le versioning et couvre par défaut les nouveaux objets.
- RDS et DynamoDB offrent une récupération à un instant donné jusqu'à 35 jours.
- Artifact fournit les rapports de conformité AWS, Audit Manager collecte les preuves pour vos contrôles.
