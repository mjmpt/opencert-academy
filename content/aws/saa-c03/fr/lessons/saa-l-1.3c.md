---
id: saa-l-1.3c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: fr
title: "Protection, gouvernance et récupération des données : contrôles S3, Object Lock, Backup et conformité"
summary: "Appliquez les contrôles d'accès, de rétention, de classification, de sauvegarde et de réplication pour répondre aux exigences de conformité et de récupération."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html
    title: "Locking objects with Object Lock"
    checked: 2026-12-23
    expect: ["object lock", "compliance mode"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/Versioning.html
    title: "Retaining multiple versions of objects with S3 Versioning"
    checked: 2026-12-23
    expect: ["versioning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
    title: "Replicating objects within and across Regions"
    checked: 2026-12-23
    expect: ["replication"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup?"
    checked: 2026-12-23
    expect: ["backup plan", "vault"]
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact?"
    checked: 2026-12-23
    expect: ["compliance"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-object-lock-configuration.html
    title: "Get the Object Lock configuration with AWS CLI"
    checked: 2026-12-23
    expect: ["get-object-lock-configuration", "defaultretention"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock-configure.html
    title: "Configuring S3 Object Lock"
    checked: 2026-12-23
    expect: ["existing s3 bucket", "object lock"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/point-in-time-recovery.html
    title: "Continuous backups and point-in-time recovery"
    checked: 2026-12-23
    expect: ["snapshot backups", "point-in-time recovery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Scénario

Une banque régionale doit conserver ses dossiers de prêt inchangés pendant sept ans, prouver que personne y compris les administrateurs ne les a modifiés, restaurer une base de données à n'importe quel instant des 35 derniers jours après une mise à jour erronée et garder une copie des données critiques dans une seconde Région. Elle a aussi besoin des rapports de conformité publiés par AWS sur ses propres contrôles pour ses auditeurs. La conception doit relier règles de rétention, contrôle d'accès et récupération.

## Ce qu'il faut savoir

### Classification et gouvernance des données

La gouvernance commence par savoir quelles données vous détenez. Classez les données par sensibilité (publiques, internes, confidentielles, réglementées) et étiquetez-les avec des tags afin que les politiques suivent les tags. Amazon Macie repère les données sensibles dans S3. Le contrôle d'accès basé sur les attributs (ABAC) permet aux politiques IAM de comparer un tag de principal à un tag de ressource. AWS Lake Formation ajoute des permissions par colonne et par ligne pour les lacs de données. Les politiques de tags AWS Organizations assurent la cohérence. AWS Config et Security Hub vérifient que compartiments et volumes sont chiffrés et non publics.

### Contrôler l'accès aux données S3

S3 fournit plusieurs couches évaluées ensemble :

- **Block Public Access** au niveau compte et compartiment prime sur les ACL et politiques publiques. Activez-le sur tous les comptes sauf si un compartiment doit être public.
- **Politiques de compartiment** pour l'accès inter-comptes et conditionnel (`aws:SourceVpce`, `aws:PrincipalOrgID`, `aws:SecureTransport`).
- **Object Ownership** réglé sur « bucket owner enforced » désactive les ACL afin que les politiques soient le seul contrôle d'accès.
- **Access points** donnant à chaque application son propre nom et sa propre politique pour un compartiment partagé.
- **URL présignées** offrant un accès temporaire à un objet.
- **MFA Delete** (avec versionnement) exigeant la MFA pour supprimer des versions ou modifier le versionnement.

### Rétention et immuabilité

**S3 Versioning** conserve chaque version d'un objet afin d'annuler un écrasement ou une suppression. Une suppression ajoute un marqueur de suppression sans effacer les données. **S3 Object Lock** fournit une protection WORM (write once, read many) sur les compartiments versionnés. Il propose deux modes :

| Mode | Qui peut retirer la protection avant la fin | Usage typique |
|---|---|---|
| Governance | Utilisateurs disposant d'une permission spéciale (`s3:BypassGovernanceRetention`) | Règles internes de rétention avec échappatoire |
| Compliance | Personne, y compris l'utilisateur root. La durée de rétention ne peut être raccourcie. | Réglementations exigeant l'immuabilité |

Une **conservation légale** (legal hold) est indépendante des durées de rétention. Elle empêche la suppression jusqu'à son retrait et n'a pas de date d'expiration. **S3 Glacier Vault Lock** offre un verrouillage similaire pour les coffres S3 Glacier. Les **règles de cycle de vie** S3 peuvent transférer des objets et expirer des versions éligibles. L'expiration d'une version courante peut créer un marqueur de suppression. Les versions protégées restent récupérables par ID de version jusqu'à ce que leur rétention et toute conservation légale autorisent la suppression.

### Sauvegarde et réplication

**AWS Backup** est un service central de politique de sauvegarde pour de nombreux services : EC2 et EBS, RDS et Aurora, DynamoDB, EFS, FSx, S3, DocumentDB, Neptune, Storage Gateway et d'autres. Un **plan de sauvegarde** définit calendrier, fenêtre, cycle de vie (transition vers stockage froid et expiration) et règles de copie. Les sauvegardes sont stockées dans un **coffre** (backup vault), verrouillable par **Vault Lock** (WORM) et copiable entre Régions et comptes. Backup prend en charge les politiques d'organisation et les cadres d'audit via **Backup Audit Manager**.

Les options natives des services comptent aussi :

- Les **sauvegardes automatisées RDS** offrent la restauration ponctuelle dans la période de rétention (1 à 35 jours) et les **instantanés manuels** restent jusqu'à suppression.
- Les **instantanés EBS** sont incrémentaux et stockés dans S3. Amazon Data Lifecycle Manager les automatise.
- **DynamoDB** dispose de sauvegardes à la demande et d'une restauration ponctuelle sur une fenêtre configurable de 1 à 35 jours.
- **Réplication S3** : Cross-Region Replication (CRR) et Same-Region Replication (SRR) copient les nouveaux objets de façon asynchrone et nécessitent le versionnement sur les deux compartiments. Les objets existants se copient avec Batch Replication. Replication Time Control ajoute un objectif de 15 minutes pour la majorité des objets.

### Répondre aux exigences de conformité

AWS applique la responsabilité partagée : AWS certifie l'infrastructure et vous configurez votre charge de travail. **AWS Artifact** est le portail des rapports de conformité AWS (SOC, PCI, ISO) et accords. **AWS Audit Manager** collecte les preuves de vos propres contrôles. Les **packs de conformité Config** et les normes Security Hub vérifient la configuration. Le choix des Régions et les SCP limitant les Régions aident pour la résidence des données.

## Comment cela fonctionne en pratique

Conception pour la banque :

1. Activez le versionnement et Object Lock sur un nouveau compartiment à usage général, ou évaluez la procédure documentée pour un compartiment existant. Réglez une rétention par défaut de sept ans en mode Compliance.
2. Activez Block Public Access, la propriété bucket-owner-enforced et SSE-KMS avec une clé gérée par le client.
3. Configurez CRR vers un compartiment dans une seconde Région, avec une clé réplique dans cette Région.
4. Configurez les transitions de cycle de vie après 90 jours et définissez séparément l'expiration des versions non courantes. Vérifiez que les versions conservées et conservations légales survivent à la politique de cycle de vie.
5. Utilisez la sauvegarde continue avec rétention de 35 jours pour la base source prise en charge. Ajoutez une règle quotidienne d'instantané et copiez-la vers un coffre verrouillé dans la Région de récupération. Traitez la copie comme un point de récupération distinct.
6. Téléchargez les rapports AWS SOC et PCI depuis AWS Artifact pour les auditeurs et mappez les contrôles de la banque dans Audit Manager.

Adapté de l'exemple AWS CLI `get-object-lock-configuration`. Utilisez un compartiment de formation versionné à usage général ayant déjà Object Lock activé. Fournissez son véritable ID de compte. La commande affiche la valeur par défaut du compartiment sans modifier la rétention ni accéder aux objets.

```bash
aws s3api get-object-lock-configuration \
  --bucket amzn-s3-demo-bucket \
  --expected-bucket-owner 111122223333 \
  --query 'ObjectLockConfiguration.{Enabled:ObjectLockEnabled,Mode:Rule.DefaultRetention.Mode,Years:Rule.DefaultRetention.Years}' \
  --output json
```

Pour la configuration bancaire, attendez `Enabled`, `COMPLIANCE` et `7`. Un champ par défaut manquant impose d'examiner la règle du compartiment. Vérifiez une version d'objet séparément car des réglages explicites au niveau version peuvent primer. Approuvez un changement d'application uniquement après vérification réglementaire, test sur des données courtes et confirmation du contrôle de la clé réplique pour toute la durée de rétention.

Lors d'une répétition de récupération, consignez l'horodatage choisi, l'heure réelle de fin et la première transaction valide connue. Si l'instantané copié date de 01:00 et la mise à jour erronée de 14:00, utilisez la sauvegarde continue source pour restaurer avant 14:00 quand la source est disponible. Si la Région source est indisponible, la copie de 01:00 offre un point de récupération différent. Testez les deux chemins et notez les deux résultats mesurés.

## Pièges courants

- **Choisir le mode Governance quand le régulateur exige l'immuabilité.** Le mode Compliance ne peut être contourné par personne.
- **Activer Object Lock après coup sans planification.** Il exige le versionnement et doit être planifié avant de charger les données.
- **Attendre que la réplication copie automatiquement suppressions ou objets existants.** Les objets existants exigent Batch Replication et les marqueurs de suppression ne sont pas répliqués par défaut.
- **Garder les sauvegardes uniquement dans le même compte et la même Région.** Un incident de compte ou régional touche aussi les sauvegardes. Copiez inter-comptes et inter-Régions.
- **Confondre Artifact et Audit Manager.** Artifact fournit les rapports AWS. Audit Manager rassemble vos preuves.
- **Compter sur les ACL.** Désactivez-les avec bucket owner enforced et utilisez des politiques.

## Objectif d'examen

- Choisir les modes Object Lock, legal hold et Vault Lock pour les exigences de rétention.
- Combiner versionnement, MFA Delete et réplication contre la suppression.
- Choisir AWS Backup pour une sauvegarde centrale par politique et les options natives pour la restauration ponctuelle.
- Utiliser Artifact pour les documents de conformité AWS et Macie, Config et Lake Formation pour la gouvernance.
- Concevoir des copies inter-Régions et inter-comptes pour la récupération.

## Résumé

- Classez et étiquetez les données, puis appliquez l'accès via politiques, Block Public Access et tags.
- Le versionnement protège contre l'écrasement et la suppression. Object Lock fournit une rétention WORM en mode governance ou compliance.
- AWS Backup centralise plans de sauvegarde, coffres, copies inter-Régions et Vault Lock.
- La réplication S3 exige le versionnement et couvre par défaut les nouveaux objets.
- RDS et DynamoDB offrent la restauration ponctuelle jusqu'à 35 jours.
- Artifact fournit les rapports de conformité AWS et Audit Manager collecte les preuves de vos contrôles.
