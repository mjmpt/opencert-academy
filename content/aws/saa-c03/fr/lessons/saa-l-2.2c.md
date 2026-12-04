---
id: saa-l-2.2c
exam: saa-c03
lang: fr
title: "Couche de données résiliente : RDS Multi-AZ, Aurora, DynamoDB, durabilité S3 et RDS Proxy"
summary: "Choisissez les options de base de données et de stockage qui maintiennent les données disponibles et durables face aux pannes, et utilisez des proxys pour protéger la base de données lors d'un basculement."
---

## Scénario

Une plateforme de commerce électronique dispose d'une couche applicative sans état qui évolue bien, mais la base de données des commandes est une instance RDS MySQL unique. Lors d'un événement de maintenance, la base de données a redémarré et l'application a ouvert des milliers de nouvelles connexions, ce qui l'a maintenue hors service pendant 20 minutes. L'historique des commandes se trouve dans S3 et une table de sessions dans DynamoDB. L'équipe souhaite un basculement en environ une minute sans intervention manuelle et sans perte de commandes validées.

## Ce qu'il faut savoir

### Durabilité et disponibilité

La **durabilité** représente la probabilité que les données stockées survivent. La **disponibilité** indique si vous pouvez y accéder immédiatement. Amazon S3 est conçu pour une durabilité de 99,999999999 % (11 neuf) en stockant les données de manière redondante sur plusieurs périphériques et dans au moins trois zones de disponibilité (AZ) pour la plupart des classes de stockage (S3 One Zone-IA utilise une seule AZ). Les caractéristiques de disponibilité varient selon la classe. Les volumes EBS sont répliqués au sein de leur AZ ; une panne d'AZ peut donc rendre un volume inaccessible. Utilisez des instantanés (stockés dans S3) et des architectures multi-AZ pour assurer la résilience.

### RDS Multi-AZ

Dans un **déploiement d'instance RDS Multi-AZ**, une instance principale dispose d'une instance de secours **synchrone** dans une autre AZ. Les écritures sont validées sur les deux instances, il n'y a aucun décalage de réplication et le basculement se produit automatiquement en cas de panne d'instance, de panne d'AZ, d'application de correctifs au système d'exploitation ou de problème de stockage. Le point de terminaison DNS bascule vers l'instance de secours, généralement en quelques minutes. L'instance de secours ne traite pas les lectures dans ce mode ; elle existe uniquement pour la disponibilité. Il existe également un déploiement **de cluster de bases de données Multi-AZ** (pour MySQL et PostgreSQL) avec un nœud d'écriture et deux nœuds de secours lisibles dans différentes AZ, offrant un basculement plus rapide et une mise à l'échelle en lecture. Les sauvegardes et la restauration à un instant donné protègent contre les erreurs logiques, ce que Multi-AZ ne fait pas.

### Amazon Aurora

Aurora stocke les données dans un volume de cluster partagé, répliqué en six exemplaires dans trois AZ, avec auto-réparation. Les instances (un nœud d'écriture et jusqu'à de nombreux réplicas Aurora) se connectent à ce volume. Si le nœud d'écriture tombe en panne, un réplica Aurora est promu, généralement en moins d'une minute ; en l'absence de réplica, Aurora crée une nouvelle instance, ce qui prend plus de temps. Les applications utilisent le **point de terminaison de cluster** pour les écritures et le **point de terminaison de lecteur** pour les lectures à charge répartie. **Aurora Global Database** réplique vers plusieurs Régions secondaires avec un décalage typique inférieur à la seconde, prend en charge le basculement inter-Régions et permet des lectures locales dans chaque Région. **Aurora Serverless v2** adapte la capacité par paliers fins pour les charges de travail variables. **Backtrack** (pour Aurora MySQL) ramène une base de données à un état antérieur sur place sans restauration depuis une sauvegarde.

### Amazon DynamoDB

DynamoDB réplique automatiquement les données dans trois AZ au sein d'une Région et offre un SLA de haute disponibilité. La **restauration à un instant donné** restaure une table à n'importe quelle seconde des 35 derniers jours. Les **sauvegardes à la demande** conservent des copies complètes. Les **tables globales** répliquent entre Régions avec des écritures multi-actives (le dernier rédacteur l'emporte), offrant un accès local à faible latence et une résilience régionale avec un RPO d'environ une seconde. Les **flux (Streams)** capturent les modifications d'éléments. Pour la mise en cache, DAX se place en frontal.

### RDS Proxy et gestion des connexions

Une base de données dispose d'un nombre fini de connexions, et chaque connexion consomme de la mémoire. Lorsque de nombreuses instances d'application ou fonctions Lambda ouvrent des connexions simultanément, la base de données peut être saturée. **RDS Proxy** est un gestionnaire de pool de connexions géré placé entre l'application et RDS ou Aurora. Il maintient un pool de connexions établies et multiplexe les sessions applicatives sur celles-ci. Lors d'un basculement, le proxy maintient les connexions applicatives ouvertes et se reconnecte au nouveau nœud principal, réduisant le temps de basculement et évitant la tempête de connexions. Il s'intègre avec Secrets Manager et l'authentification IAM, et peut exiger TLS. Il est déployé dans le même VPC et les applications se connectent au point de terminaison du proxy. Utilisez-le pour Lambda et pour les applications ayant de nombreuses connexions de courte durée.

### Résilience du stockage et des fichiers

- **EFS** stocke les données dans plusieurs AZ d'une Région (ou dans une seule AZ avec les classes One Zone), et peut répliquer vers une autre Région.
- **FSx** propose des systèmes de fichiers Multi-AZ pour les options Windows File Server, ONTAP et OpenZFS.
- Les instantanés **EBS** peuvent être copiés entre Régions. Multi-Attach (volumes io1 et io2) permet à quelques instances Nitro d'une même AZ de partager un volume pour les applications en cluster.
- **S3** : le gestionnaire de versions (versioning), la réplication (CRR et SRR) et Object Lock ajoutent une protection contre la suppression, et les classes de stockage multi-AZ assurent la résilience en cas de perte d'une AZ.

### Choix de la solution

| Exigence | Option |
|---|---|
| Relationnel, basculement automatique d'AZ, même moteur | RDS Multi-AZ |
| Basculement plus rapide, forte mise à l'échelle en lecture, natif cloud | Aurora avec réplicas |
| Reprise après sinistre relationnelle inter-Régions avec faible RPO | Aurora Global Database ou réplica en lecture inter-Régions |
| Clé-valeur, multi-Régions actif-actif | Tables globales DynamoDB |
| Nombreuses connexions de courte durée ou Lambda | RDS Proxy |
| Système de fichiers partagé entre AZ | EFS ou FSx Multi-AZ |

## Comment cela fonctionne en pratique

Corrigez la base de données de commerce électronique :

1. Convertissez l'instance MySQL en Aurora MySQL avec un nœud d'écriture dans l'AZ a et un nœud de lecture dans l'AZ b (utilisez une restauration d'instantané ou un réplica en lecture Aurora de l'instance RDS, puis promouvez-le).
2. Créez un RDS Proxy pour le cluster avec les identifiants dans Secrets Manager. L'application se connecte au point de terminaison du proxy avec TLS.
3. Dirigez les rapports en lecture seule vers le point de terminaison de lecteur.
4. Activez une rétention de sauvegarde à un instant donné de 14 jours et copiez les instantanés vers une autre Région avec AWS Backup.
5. Activez la restauration à un instant donné DynamoDB sur la table de sessions, et convertissez-la en table globale si les sessions doivent survivre à la perte d'une Région.
6. Testez le basculement depuis la console ou la CLI pendant une fenêtre calme et mesurez le temps de récupération :

```bash
aws rds failover-db-cluster --db-cluster-identifier orders-cluster
aws dynamodb update-continuous-backups --table-name sessions \
  --point-in-time-recovery-specification PointInTimeRecoveryEnabled=true
```

L'application doit se reconnecter avec des nouvelles tentatives et un intervalle exponentiel, afin qu'un basculement soit une courte pause plutôt qu'une panne.

## Pièges courants

- **Traiter l'instance de secours Multi-AZ comme un réplica en lecture.** Dans le déploiement d'instance, elle ne traite aucune lecture.
- **Attendre de Multi-AZ qu'il couvre les suppressions accidentelles.** Utilisez les sauvegardes, la restauration à un instant donné et les instantanés.
- **Coder en dur les points de terminaison d'instance.** Utilisez les points de terminaison de cluster, de lecteur et de proxy afin que le basculement soit transparent.
- **Laisser Lambda se connecter directement à une petite base de données.** Utilisez RDS Proxy.
- **Confondre durabilité et disponibilité.** Onze neuf de durabilité ne signifient pas que les données sont accessibles pendant une panne.
- **Ignorer le décalage de réplication dans les architectures inter-Régions.** Il détermine votre RPO réel.

## Points clés de l'examen

- Choisir RDS Multi-AZ, Aurora et les tables globales DynamoDB selon les besoins annoncés de disponibilité et de RPO.
- Distinguer Multi-AZ (disponibilité) des réplicas en lecture (performance).
- Utiliser RDS Proxy pour absorber les tempêtes de connexions et réduire l'impact des basculements.
- Connaître la conception de durabilité de S3 et savoir quand la réplication ou le versioning est nécessaire.
- Reconnaître les fenêtres de restauration à un instant donné et les fonctionnalités de sauvegarde.

## Résumé

- RDS Multi-AZ offre une instance de secours synchrone et un basculement automatique. Il ne sert pas les lectures en mode instance.
- Aurora utilise un volume partagé à six copies, une promotion rapide des réplicas et Global Database pour la reprise après sinistre régionale.
- DynamoDB est multi-AZ par défaut, avec une restauration à un instant donné sur 35 jours et des tables globales multi-actives.
- RDS Proxy met les connexions en pool et fluidifie les basculements.
- La durabilité de S3 est de onze neuf. Le versioning et la réplication protègent contre les pertes logiques.
- Utilisez des points de terminaison qui suivent le basculement, et réessayez avec un intervalle exponentiel.
