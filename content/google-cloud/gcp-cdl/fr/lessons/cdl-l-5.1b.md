---
id: cdl-l-5.1b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.1]
lang: fr
title: "Identité et opérations de sécurité : authentification, autorisation, audit, IAM et termes SecOps"
summary: "En quoi l'authentification, l'autorisation et l'audit diffèrent, comment fonctionnent l'authentification multifacteur et la vérification en deux étapes, comment IAM accorde le moindre privilège, et les termes des opérations de sécurité : posture, renseignement sur les menaces et réponse aux menaces."
origin: ai-draft
sources:
  - url: https://cloud.google.com/iam/docs/overview
    title: "IAM overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["IAM", "role", "principal"]
  - url: https://cloud.google.com/iam/docs/using-iam-securely
    title: "Use IAM securely (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["least privilege"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Audit Logs", "Admin Activity"]
  - url: https://cloud.google.com/learn/what-is-zero-trust
    title: "What is zero trust security? (Google Cloud)"
    checked: 2026-11-24
    expect: ["zero trust"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
  - url: https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access
    title: "Troubleshoot IAM permissions (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Policy Troubleshooter", "Access state", "Deny rules"]
  - url: https://cloud.google.com/sql/docs/mysql/audit-logging
    title: "Cloud SQL for MySQL audit logging (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["cloudsql.backupRuns.delete", "Admin activity"]
  - url: https://cloud.google.com/iap/docs/concepts-overview
    title: "Identity-Aware Proxy overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Context-aware access"]
  - url: https://cloud.google.com/sql/docs/postgres/pg-audit
    title: "Audit for PostgreSQL using pgAudit (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["pgaudit.log", "Data Access audit logs"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois constats d’audit : douze Owner, des ex-contractuels, aucune trace de suppression
Un auditeur externe examine l'environnement Google Cloud d'un éditeur logiciel et relève trois problèmes importants. Douze ingénieurs ont le rôle très large **Owner** en production « par commodité ». Deux anciens contractuels ont encore des identifiants actifs. Plus grave, personne ne sait qui a supprimé une sauvegarde de base critique le mois dernier. La RSSI ouvre un ticket de correction autour de trois piliers : **authentification**, **autorisation** et **audit**.
:::

## Comparer authentification, autorisation et audit

| Pilier de sécurité | Question principale | Mécanisme Google Cloud |
|---|---|---|
| **Authentification** | Qui êtes-vous ? | Connexion Google avec **MFA ou validation en deux étapes (2SV)**, clés de sécurité FIDO2 |
| **Autorisation** | Que pouvez-vous faire ? | Règles d'autorisation ou refus **Cloud IAM** liant principaux, rôles et ressources |
| **Audit** | Qu'avez-vous fait ? | **Cloud Audit Logs** : Admin Activity, Data Access, System Event, Policy Denied |

L'**authentification** prouve l'identité avec **MFA**, qui combine des facteurs de catégories différentes : quelque chose que l'on connaît, possède ou est. Google appelle son mécanisme **validation en deux étapes (2SV)**. Pour les administrateurs, les clés matérielles de sécurité offrent une forte protection contre l'hameçonnage.

L'**autorisation** passe par **Identity and Access Management (IAM)** et trois éléments : un **principal** (utilisateur, groupe ou compte de service), un **rôle** (ensemble d'autorisations) et une **ressource** (organisation, dossier, projet, bucket ou table). Les règles définies plus haut dans la hiérarchie sont héritées en dessous.

| Type de rôle IAM | Exemples | Recommandation en production |
|---|---|---|
| **Rôles de base** | `Owner`, `Editor`, `Viewer` | Trop larges ; éviter, sauf Owner de secours contrôlé |
| **Rôles prédéfinis** | `Cloud SQL Client`, `Storage Object Viewer` | Maintenus par Google ; choix favori pour le moindre privilège |
| **Rôles personnalisés** | Liste étroite de permissions choisies | À utiliser si les rôles prédéfinis accordent trop de droits |

Attribuez les rôles à des **groupes** plutôt qu'aux personnes. Les revues trimestrielles prennent moins de temps et le retrait des droits suit les changements d'identité et d'appartenance aux groupes après leur propagation.

### Lire une décision IAM dans Policy Troubleshooter

Pour le ticket d'audit de l'hôpital, ouvrez **Policy Troubleshooter**. Choisissez Manual, fournissez le principal, le nom complet de la ressource et la permission, puis lancez Check access. Les deux captures officielles montrent des exemples de formation distincts. Suivez chaque étape pour noter la décision et la règle correspondante.

```oca-walkthrough
{
  "id": "cdl-l-5-1b-iam-troubleshooter",
  "mode": "screen",
  "platform": "Google Cloud console: Policy Troubleshooter",
  "title": "Lire une décision d’accès IAM dans Policy Troubleshooter",
  "trademark": "Google a fourni ces captures, reproduites sans modification selon ses consignes pour les captures pédagogiques. La surbrillance est rendue séparément. Google Cloud est une marque de Google LLC.",
  "steps": [
    {
      "label": "Ouvrir Tell me more",
      "img": "/static/course/gcp-cdl/iam-access-state.webp",
      "alt": "Ouvrir Tell me more",
      "hotspots": [
        {
          "x": 78.68217054,
          "y": 58.68544601,
          "w": 12.1124031,
          "h": 15.02347418
        }
      ],
      "note": "Dans cet exemple, une limite d’accès du principal interdit l’accès. L’évaluation Deny en vert indique que les règles de refus n’ont pas bloqué la requête. Le résultat final indique tout de même Cannot access."
    },
    {
      "label": "Ouvrir See deny rule sur la première ligne",
      "img": "/static/course/gcp-cdl/iam-deny-rules.webp",
      "alt": "Ouvrir See deny rule sur la première ligne",
      "hotspots": [
        {
          "x": 81.96125908,
          "y": 48.97435897,
          "w": 12.34866828,
          "h": 6.92307692
        }
      ],
      "note": "Cet autre exemple montre un refus explicite sur la première ligne. Ouvrez la règle correspondante pour vérifier principal et permission. Une ligne Unknown signifie que vous ne disposez pas des éléments nécessaires pour évaluer cette règle."
    }
  ]
}
```

Notez dans le ticket le principal, la ressource, la permission et l'heure. Pour l'enquête de sauvegarde, vérifiez séparément ce qui s'est passé dans **Cloud Audit Logs**. Dans Logs Explorer, filtrez la méthode documentée de suppression de sauvegarde Cloud SQL. Cette requête est en lecture seule :

```text
log_id("cloudaudit.googleapis.com/activity")
protoPayload.methodName="cloudsql.backupRuns.delete"
```

Google a fourni les captures, reproduites sans modification selon ses consignes pédagogiques. La surbrillance est rendue séparément. ([Documentation Google Policy Troubleshooter](https://docs.cloud.google.com/policy-intelligence/docs/troubleshoot-access), [consignes Google pour les captures](https://about.google/brand-resource-center/guidance/)).

## Cloud Audit Logs, zero trust et termes SecOps

**Cloud Audit Logs** fournit une visibilité dans Cloud Logging :

- **Admin Activity** : changements de configuration et de règles IAM, toujours activé sans réglage supplémentaire.
- **Data Access** : opérations de lecture et d'écriture prises en charge. Ces journaux sont activés par défaut pour BigQuery ; la plupart des autres services demandent une activation explicite.
- **System Event** : opérations automatiques de maintenance Google, par exemple migration à chaud de VM.
- **Policy Denied** : requêtes bloquées par les refus IAM ou Organization Policies.

Le **zero trust** utilise identité et contexte pour décider des accès. **Identity-Aware Proxy (IAP)** autorise l'accès aux applications protégées et peut appliquer les politiques contextuelles configurées.

Trois termes **SecOps** complètent le vocabulaire : **posture de sécurité**, niveau général de risque de configuration suivi avec **Security Command Center** ; **renseignement sur les menaces**, informations exploitables sur techniques, tactiques, procédures et indicateurs adverses ; **réponse aux menaces**, enquête, confinement, éradication, reprise et enseignements coordonnés.

## Hygiène IAM par groupe et discipline des comptes de service

Gérer les accès individuellement devient difficile quand l'équipe dépasse une douzaine de personnes. Attribuez les **rôles Cloud IAM** aux **groupes** synchronisés avec l'identité d'entreprise plutôt qu'aux adresses individuelles :

- **Intégration plus rapide** : ajouter une recrue à `group:eng-prod-viewers` applique les droits approuvés dans les projets concernés.
- **Changement de rôle plus sûr** : déplacer une personne entre groupes évite la **dérive des privilèges** hérités d'anciens dossiers.
- **Départ fiable** : désactiver son compte d'entreprise retire les accès console, jetons CLI et droits hérités quand les changements d'identité et de groupes sont propagés.
- **Revues d'accès simples** : le responsable examine l'appartenance aux groupes chaque trimestre au lieu de centaines de lignes IAM.

Les **comptes de service** non humains exigent la même attention. Donnez à chaque application, service Cloud Run ou tâche Dataflow son compte dédié au moindre privilège. Ne réutilisez pas le compte de calcul par défaut trop large. Préférez les jetons fédérés de courte durée aux clés JSON persistantes sur les ordinateurs développeur ou serveurs CI.

## Utiliser Cloud Audit Logs dans une enquête

Lors d'un incident ou d'un audit, **Cloud Audit Logs** aide à retrouver les faits :

- **Admin Activity** reste toujours actif sans configuration et enregistre créations de VM, modifications IAM, pare-feu et suppressions de sauvegardes.
- **Data Access** couvre des opérations de service, comme lire des objets Cloud Storage, selon la configuration du service. Pour les instructions PostgreSQL sur Cloud SQL, configurez **pgAudit** et activez la catégorie Data Access requise. Le journal administratif du service ne liste pas chaque requête SQL.
- **Policy Denied** révèle les scripts mal configurés ou tentatives de déplacement latéral bloquées par les règles IAM de refus ou **VPC Service Controls**.
- **System Event** aide à séparer la maintenance Google des changements client dans une analyse de cause.

## Zero trust avec BeyondCorp et Identity-Aware Proxy

Quand IAP protège l'application HTTP de l'hôpital, il vérifie qui demande l'accès et évalue la règle IAM de cette application. Les exigences d'appareil et d'emplacement proviennent des niveaux d'accès contextuels configurés. Configurez application et réseau pour que les utilisateurs passent bien par le chemin d'accès prévu.

## Présenter les indicateurs de posture au conseil

Trois mesures mensuelles rendent l'hygiène IAM visible : nombre de liaisons **Owner ou Editor** actives en production, cible zéro hors accès d'urgence ; **proportion de comptes humains protégés par 2SV ou clés de sécurité**, cible 100 % ; et **délai de révocation des droits des contractuels partis**, cible zéro jour. Associez-les aux relevés trimestriels de posture **Security Command Center**.

Pour préparer les incidents, faites répéter à deux ingénieurs au moins les requêtes **Cloud Audit Logs** Admin Activity, Data Access et Policy Denied sous contrainte de temps. Pouvoir répondre à « qui a modifié cette règle IAM, depuis quelle IP et quand ? » en moins de cinq minutes fournit des preuves utiles au ticket.

Complétez les règles IAM par des exercices d'authentification résistante à l'hameçonnage et deux tests annuels d'accès d'urgence. Des identifiants courts, des rôles de groupe prédéfinis et **Cloud Audit Logs** renforcent posture et confiance opérationnelle. Une responsabilité claire simplifie les audits et protège les données client.

## Clore les trois constats d'audit

```text
Constat 1 (12 Owner en production) :
  Retirer les liaisons de rôles Owner individuelles
  Lier group:eng-prod-viewers -> roles/cloudsql.viewer
  Lier group:eng-oncall -> rôles Cloud SQL/Run opérationnels étroits
  Garder un compte Owner d'urgence protégé par clé FIDO2 et alerte

Constat 2 (anciens contractuels actifs) :
  Désactiver les comptes ; relier la sortie RH au retrait des groupes
  Imposer la validation en deux étapes dans toute l'organisation

Constat 3 (suppression de sauvegarde sans trace) :
  Interroger Admin Activity : principal, IP et heure retrouvés en moins de 2 minutes
  Activer Data Access selon le service et vérifier pgAudit pour les instructions PostgreSQL
```

Le [rôle Cloud SQL Viewer](https://docs.cloud.google.com/iam/docs/roles-permissions/cloudsql) permet au groupe de consulter la configuration des instances. Il ne comprend ni `cloudsql.instances.connect` ni `cloudsql.instances.login`. Approuvez séparément la connexion, l’authentification à la base et les privilèges SQL.

:::predict Un ingénieur dit : « Mon authentification 2SV a réussi. Pourquoi Cloud SQL a-t-il refusé la suppression ? »
L'**authentification** a seulement confirmé l'identité. L'**autorisation Cloud IAM** a refusé l'action, car le principal ne possède pas le rôle de suppression requis selon le **moindre privilège**.
:::

:::warning Évitez les rôles de base et les attributions IAM individuelles en production
Donner directement `Owner` ou `Editor` à une personne crée des privilèges orphelins et des problèmes d'audit. Attribuez des rôles **prédéfinis ou personnalisés** à des **groupes**, imposez **2SV** et activez les journaux **Data Access** adaptés aux services de données réglementées.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-5.1b
Distinguez **authentification**, **autorisation** et **audit**. Identifiez les **principaux, rôles IAM et ressources**, expliquez **moindre privilège** et **zero trust avec IAP**, et retenez les quatre types de **Cloud Audit Logs**, la **posture**, le **renseignement sur les menaces** et la **réponse aux menaces**.
:::
