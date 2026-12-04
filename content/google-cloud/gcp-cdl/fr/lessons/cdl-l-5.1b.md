---
id: cdl-l-5.1b
exam: gcp-cdl
lang: fr
title: "Identité et opérations de sécurité : authentification, autorisation, audit, IAM et termes SecOps"
summary: "En quoi l'authentification, l'autorisation et l'audit diffèrent, comment fonctionnent l'authentification multifacteur et la vérification en deux étapes, comment IAM accorde le moindre privilège, et les termes des opérations de sécurité : posture, renseignement sur les menaces et réponse aux menaces."
---

## Scénario

Un auditeur examine la configuration Google Cloud d'une entreprise de logiciels et rédige trois constats. Premièrement, douze ingénieurs ont le rôle Propriétaire sur le projet de production « parce que c'était plus simple ». Deuxièmement, deux anciens prestataires ont encore des comptes actifs. Troisièmement, quand l'auditeur a demandé qui avait supprimé une sauvegarde de base de données le mois dernier, personne n'a pu répondre rapidement. Le RSSI ouvre un ticket de remédiation : « Corriger qui peut se connecter, ce qu'il peut faire, et comment prouver ce qui s'est passé. »

Ces trois constats correspondent exactement aux trois notions de cette leçon : l'**authentification**, l'**autorisation** et l'**audit**.

## Ce qu'il faut savoir

### Authentification : qui êtes-vous ?

L'**authentification** vérifie l'identité d'un utilisateur ou d'un service. Les mots de passe seuls sont faibles, car ils peuvent être devinés, réutilisés ou volés par hameçonnage.

- **Authentification multifacteur (MFA)** exige deux types de preuves différents ou plus : quelque chose que vous connaissez (un mot de passe), quelque chose que vous possédez (un téléphone ou une clé de sécurité) et quelque chose que vous êtes (une empreinte digitale).
- **Vérification en deux étapes (2SV)** est le nom donné par Google à l'ajout d'une seconde étape après le mot de passe, comme une invite sur un téléphone, un code ou une clé de sécurité matérielle. Les clés de sécurité sont l'option la plus forte contre l'hameçonnage.

Pour le deuxième constat de l'auditeur, la correction commence ici : supprimer les comptes des prestataires et exiger la 2SV pour tous les autres.

### Autorisation : que pouvez-vous faire ?

L'**autorisation** décide de ce qu'une identité authentifiée a le droit de faire. Dans Google Cloud, cela relève d'**Identity and Access Management (IAM)**.

IAM repose sur trois éléments :

- Un **principal** : celui qui obtient l'accès, comme un utilisateur, un groupe ou un compte de service (une identité utilisée par une application).
- Un **rôle** : un ensemble de permissions, comme « consulter les objets Cloud Storage » ou « administrer Cloud SQL ».
- Une **ressource** : ce à quoi l'accès s'applique, comme un projet, un dossier, un bucket ou une base de données.

Une **politique d'autorisation** lie des principaux à des rôles sur une ressource. Les politiques définies sur une organisation ou un dossier sont héritées par les projets et les ressources situés en dessous.

Types de rôles :

| Type de rôle | Exemple | Quand l'utiliser |
|---|---|---|
| Rôles de base | Propriétaire, Éditeur, Lecteur | Très larges ; à éviter en production |
| Rôles prédéfinis | Client Cloud SQL, Lecteur d'objets Storage | La plupart des besoins ; gérés par Google |
| Rôles personnalisés | Un rôle avec exactement les permissions que vous listez | Quand les rôles prédéfinis en donnent trop |

Le **moindre privilège** consiste à accorder le rôle le plus étroit sur la plus petite ressource qui permet à quelqu'un de faire son travail. Douze Propriétaires sur la production va à l'encontre de ce principe. Une meilleure conception donne à la plupart des ingénieurs le rôle Lecteur plus des rôles prédéfinis précis, et n'accorde des rôles d'administration supplémentaires à un petit groupe d'astreinte que lorsque c'est nécessaire.

### Audit : qu'est-ce qui s'est passé ?

L'**audit** enregistre qui a fait quoi, où et quand, afin de pouvoir enquêter et prouver la conformité. Sur Google Cloud, les **Cloud Audit Logs** enregistrent l'activité dans Cloud Logging. Les principaux types sont :

- **Journaux Admin Activity** : modifications de la configuration ou des métadonnées, comme la création d'une VM ou la modification d'une politique IAM. Toujours actifs.
- **Journaux Data Access** : lectures de la configuration ou des données, et modifications de données déclenchées par un utilisateur. Souvent à activer, car ils peuvent être volumineux.
- **Journaux System Event** : actions effectuées par les systèmes de Google, comme la migration à chaud d'une VM.
- **Journaux Policy Denied** : requêtes refusées à cause d'une politique de sécurité.

Grâce à ces journaux, la question de la suppression de la sauvegarde devient une recherche de deux minutes.

| Notion | Question à laquelle elle répond | Exemple Google Cloud |
|---|---|---|
| Authentification | Qui êtes-vous ? | Connexion à un compte Google avec la 2SV ou une clé de sécurité |
| Autorisation | Que pouvez-vous faire ? | Liaison d'un rôle IAM sur un projet |
| Audit | Qu'avez-vous fait ? | Entrée Cloud Audit Logs dans Cloud Logging |

### Zero trust en pratique

Dans un modèle **zero trust**, le fait d'être sur le réseau de l'entreprise n'accorde aucun accès. Chaque requête est vérifiée à l'aide de l'identité, de l'état de l'appareil et du contexte. Google a conçu cette approche pour son propre personnel (connue sous le nom de BeyondCorp). Sur Google Cloud, Identity-Aware Proxy l'applique aux applications : les utilisateurs accèdent aux applications internes sans VPN, une fois leur identité et leur contexte vérifiés.

### Termes des opérations de sécurité (SecOps)

- **Posture de sécurité** : la solidité globale de votre sécurité à un instant donné : configurations, vulnérabilités, contrôles et risques. Des outils comme Security Command Center la mesurent et l'améliorent.
- **Renseignement sur les menaces (threat intelligence)** : informations sur les attaquants, leurs méthodes et leurs indicateurs (comme des adresses IP malveillantes ou des empreintes de fichiers) qui aident à anticiper et à détecter les attaques.
- **Réponse aux menaces (threat response)** : les actions menées lorsqu'une menace est détectée : enquêter, contenir, éliminer et rétablir, puis en tirer des leçons.

## Comment cela fonctionne en pratique

L'équipe cloud traite les constats de l'audit.

```text
Constat 1 : 12 Propriétaires sur la production
  retirer roles/owner aux personnes physiques
  accorder au groupe eng-prod-viewers  -> roles/viewer
  accorder au groupe eng-oncall        -> rôles d'administration prédéfinis précis
  compte d'urgence : Propriétaire, clé de sécurité uniquement, toute utilisation déclenche une alerte
Constat 2 : anciens prestataires encore actifs
  désactiver les comptes ; l'offboarding RH déclenche désormais le retrait de tous les groupes
  imposer la vérification en deux étapes pour chaque compte de l'organisation
Constat 3 : qui a supprimé la sauvegarde ?
  interroger Cloud Audit Logs (Admin Activity) pour la méthode de suppression de la sauvegarde
  résultat : principal, heure et IP source trouvés en moins de 2 minutes
  activer les journaux Data Access sur les bases de production
Revue : revue trimestrielle des accès par propriétaire de groupe
```

### Pourquoi des groupes et non des personnes

Accorder les rôles à des groupes plutôt qu'à des personnes simplifie les revues : le propriétaire du groupe confirme chaque trimestre les membres, et les personnes qui partent disparaissent de toutes les attributions lorsqu'elles quittent le groupe.

### Mesurer le résultat

Lors de l'audit de suivi, il n'existe plus qu'un seul compte Propriétaire d'urgence protégé par une clé de sécurité, chaque compte humain utilise la 2SV, et les preuves d'audit sont produites en quelques minutes. La posture de sécurité s'est améliorée sans ralentir les ingénieurs.

## Pièges courants

- **Confondre authentification et autorisation.** Se connecter prouve son identité ; cela n'accorde aucune permission.
- **Utiliser les rôles de base en production.** Propriétaire et Éditeur accordent bien plus que ce dont la plupart des personnes ont besoin.
- **Accorder des accès à des personnes plutôt qu'à des groupes.** Utilisez des groupes pour que les accès suivent l'appartenance aux équipes.
- **Laisser les journaux Data Access désactivés pour les données sensibles.** Sans eux, vous ne pouvez pas montrer qui a lu les données.
- **S'appuyer sur les codes SMS pour les administrateurs.** Privilégiez les clés de sécurité pour les comptes privilégiés.

## Points clés de l'examen

- Distinguer authentification, autorisation et audit, avec des exemples.
- Expliquer l'authentification multifacteur et la vérification en deux étapes, et pourquoi elles bloquent la plupart des prises de contrôle de comptes.
- Décrire les principaux, les rôles et les ressources d'IAM, et la façon dont le moindre privilège est appliqué.
- Définir la posture de sécurité, le renseignement sur les menaces et la réponse aux menaces.

## Résumé

- L'authentification prouve l'identité ; la MFA et la 2SV la rendent solide.
- L'autorisation accorde des permissions ; IAM lie des principaux à des rôles sur des ressources.
- L'audit enregistre les actions ; Cloud Audit Logs répondent à la question de qui a fait quoi et quand.
- Moindre privilège : rôle le plus étroit, périmètre le plus petit, accordé à des groupes.
- Le zero trust vérifie chaque requête, quelle que soit la position réseau.
- Termes SecOps : posture, renseignement sur les menaces, réponse aux menaces.
