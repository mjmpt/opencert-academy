---
id: clf-l-2.3
exam: clf-c02
lang: fr
title: "Gestion des accès : utilisateurs IAM, rôles, politiques, utilisateur root et IAM Identity Center"
summary: "Qui peut faire quoi dans un compte AWS, pourquoi l'utilisateur root reste sous clé, comment fonctionnent les politiques, les rôles et le moindre privilège, et la place d'IAM Identity Center et de Secrets Manager."
---

## Scénario

Une agence de marketing a ouvert son compte AWS il y a deux ans avec l'adresse e-mail du fondateur. Tout le monde ouvre encore une session avec cet utilisateur root et un mot de passe partagé. La clé d'accès du script de reporting nocturne est collée dans un document partagé, et un prestataire parti au printemps connaît toujours le mot de passe. Un client a programmé un audit de sécurité pour le mois prochain. Le nouveau responsable informatique reçoit un ticket : « Corrigez les accès avant l'audit. Personne n'utilise root, chacun a sa propre session, et le script cesse d'utiliser une clé stockée. »

## Ce qu'il faut savoir

### L'utilisateur root

L'adresse e-mail et le mot de passe utilisés pour créer le compte appartiennent à l'**utilisateur root**. Il a un accès complet à tous les services et ressources du compte, et les politiques IAM du compte ne peuvent pas le restreindre. Du fait de ce pouvoir, AWS recommande :

- Protéger l'utilisateur root avec la **MFA**. AWS impose la MFA pour les utilisateurs root, mais vous devez tout de même enregistrer et protéger le dispositif.
- Ne pas créer de clés d'accès pour l'utilisateur root.
- Ne l'utiliser que pour les tâches qui l'exigent, et utiliser d'autres identités pour le travail courant.

Les tâches qui exigent root incluent la modification de l'adresse e-mail ou du mot de passe root, la fermeture du compte, la restauration des permissions lorsque le seul administrateur IAM s'est verrouillé dehors, et la modification d'une politique de bucket S3 qui refuse tous les principals. La documentation IAM tient la liste complète.

### Les briques d'IAM

**AWS Identity and Access Management (IAM)** contrôle qui peut ouvrir une session (authentification) et ce qu'il peut faire (autorisation).

| Élément | Ce que c'est | Usage |
|---|---|---|
| **Utilisateur IAM** | Une identité avec des identifiants de longue durée dans un compte | Cas rares qui ne peuvent pas utiliser la fédération ou les rôles |
| **Groupe IAM** | Un ensemble d'utilisateurs qui partagent des politiques | Accorder les mêmes permissions à plusieurs utilisateurs |
| **Rôle IAM** | Une identité qu'une personne ou un service endosse, avec des identifiants temporaires | Charges de travail sur AWS, accès entre comptes, collaborateurs fédérés |
| **Politique IAM** | Un document JSON qui autorise ou refuse des actions sur des ressources | Définir les permissions |

### Le fonctionnement des politiques

Une politique contient des instructions. Chaque instruction comporte un **Effect** (Allow ou Deny), des **Actions** (comme `s3:GetObject`), des **Resources** (comme un bucket) et des **Conditions** facultatives. Par défaut, les requêtes sont refusées. Un Allow explicite accorde l'accès, et un Deny explicite l'emporte toujours sur un Allow.

Les **politiques gérées par AWS** sont rédigées et mises à jour par AWS pour les fonctions professionnelles courantes. Les **politiques gérées par le client** sont les vôtres et peuvent être plus précises. Commencez par les politiques gérées par AWS pour démarrer, puis passez à des politiques gérées par le client qui n'accordent que le nécessaire.

### Bonnes pratiques testées à l'examen

- **Moindre privilège** : n'accorder que les permissions qu'une tâche exige, puis affiner à partir des données d'accès.
- **Identifiants temporaires** : les personnes ouvrent une session par fédération, les charges de travail utilisent des rôles. Une instance EC2 ou une fonction Lambda reçoit un rôle IAM au lieu d'une clé d'accès stockée.
- **MFA** pour chaque personne qui a un accès à la console, et surtout pour root.
- **Supprimer ce qui n'est pas utilisé** : utilisateurs, rôles, clés et permissions. IAM affiche des informations de dernière utilisation pour aider.
- **Utiliser des conditions** pour ajouter des garde-fous, comme exiger la MFA ou un réseau précis.

### IAM Identity Center

**AWS IAM Identity Center** est la méthode recommandée pour donner aux collaborateurs accès à de nombreux comptes AWS et applications. Les utilisateurs ouvrent une session une seule fois, avec l'annuaire d'Identity Center ou avec un fournisseur d'identité externe comme Microsoft Entra ID ou Okta. Les **ensembles d'autorisations** définissent ce qu'un utilisateur peut faire dans chaque compte, et Identity Center crée les rôles correspondants. Lorsqu'une personne quitte l'entreprise, sa désactivation dans le fournisseur d'identité supprime son accès partout.

### Secrets et clés

**AWS Secrets Manager** stocke des secrets comme des mots de passe de base de données et des clés d'API, contrôle qui peut les lire avec IAM, et peut les **faire tourner** (rotation) automatiquement. **AWS Systems Manager Parameter Store** stocke des valeurs de configuration et des secrets plus simples. Les applications récupèrent le secret à l'exécution, si bien qu'il ne se trouve jamais dans le code ni dans un document partagé.

### Comparer les façons d'accorder un accès

| Besoin | Meilleur choix |
|---|---|
| Accès du personnel à plusieurs comptes avec une seule session | IAM Identity Center avec des ensembles d'autorisations |
| Une instance EC2 qui lit depuis S3 | Rôle IAM attaché à l'instance |
| Un compte partenaire qui lit un seul bucket | Rôle IAM entre comptes ou politique de bucket |
| Un outil tiers qui ne peut pas utiliser de rôles | Utilisateur IAM avec une politique étroite et des clés renouvelées, en dernier recours |

## Comment cela fonctionne en pratique

Le responsable informatique prévoit la correction en un seul changement, en quatre étapes.

```text
Changement : nettoyage des accès AWS (compte de l'agence 111122223333)

Étape 1  Utilisateur root
        Changer le mot de passe, enregistrer un dispositif MFA, supprimer toutes les clés d'accès root
        Ranger les informations de récupération dans le coffre de l'entreprise, pas dans un document partagé
Étape 2  Connexion des employés
        Activer IAM Identity Center, connecter le fournisseur d'identité de l'entreprise
        Ensembles d'autorisations : AdminAccess (2 personnes), PowerUser (développeurs), ReadOnly (responsables de comptes)
Étape 3  Script de reporting
        Déplacer le script dans une fonction Lambda avec un rôle IAM
        Politique du rôle : lire un bucket S3, écrire dans un bucket de rapports
        Supprimer l'ancienne clé d'accès
Étape 4  Revue
        Rapport d'identifiants IAM, supprimer les utilisateurs et clés inutilisés
```

### Une politique de moindre privilège pour le script

```text
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::agency-campaign-data/*"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject"],
      "Resource": "arn:aws:s3:::agency-reports/*"
    }
  ]
}
```

Le rôle peut lire un bucket et écrire dans un autre. Rien d'autre n'est autorisé, car tout ce qui n'est pas autorisé est refusé par défaut.

### Vérifier le résultat

Le tableau de bord de la console IAM affiche des recommandations de sécurité, comme la MFA pour root. Depuis la CLI :

```text
aws iam get-account-summary
aws iam generate-credential-report
aws iam get-credential-report
```

Le résumé compte les utilisateurs, les rôles et les dispositifs MFA. Le rapport d'identifiants liste chaque utilisateur avec l'ancienneté de son mot de passe et de ses clés, ainsi que sa dernière utilisation, et il rejoint le dossier de preuves du client.

## Pièges courants

- **Utiliser root pour le travail courant.** Les politiques IAM ne peuvent pas limiter root. Protégez-le avec la MFA et n'y recourez que pour les tâches réservées à root.
- **Stocker des clés d'accès sur les instances ou dans le code.** Attachez un rôle et laissez AWS fournir des identifiants temporaires.
- **Accorder AdministratorAccess pour aller plus vite.** Commencez par le moindre privilège et ajoutez des permissions quand un besoin réel apparaît.
- **Croire qu'un Allow l'emporte sur un Deny.** Un Deny explicite l'emporte toujours.
- **Créer des utilisateurs IAM dans chaque compte pour chaque personne.** Utilisez IAM Identity Center pour une ouverture de session centralisée sur tous les comptes.

## Points clés de l'examen

- Expliquer pourquoi l'utilisateur root doit être protégé par la MFA et réservé aux tâches qui l'exigent.
- Distinguer utilisateurs, groupes, rôles et politiques IAM, et choisir un rôle pour les charges de travail.
- Appliquer le moindre privilège et reconnaître les règles de refus par défaut et de refus explicite.
- Choisir IAM Identity Center pour l'authentification unique du personnel sur plusieurs comptes.
- Choisir Secrets Manager pour stocker et faire tourner les identifiants.

## Résumé

- L'utilisateur root a un accès complet et illimité ; protégez-le avec la MFA et évitez son usage quotidien.
- Les utilisateurs, groupes, rôles et politiques IAM définissent qui peut faire quoi ; les rôles fournissent des identifiants temporaires.
- Les requêtes sont refusées par défaut, Allow accorde, et un Deny explicite l'emporte toujours.
- IAM Identity Center donne au personnel une seule session pour de nombreux comptes, grâce aux ensembles d'autorisations.
- Secrets Manager stocke et fait tourner les secrets pour qu'ils ne se trouvent jamais dans le code ou les documents.
