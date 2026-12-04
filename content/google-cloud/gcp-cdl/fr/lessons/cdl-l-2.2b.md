---
id: cdl-l-2.2b
exam: gcp-cdl
lang: fr
title: "Classes de stockage Cloud Storage, Autoclass et migration de bases de données vers Google Cloud"
summary: "Comment Standard, Nearline, Coldline et Archive arbitrent le prix du stockage contre l'accès, ce que fait Autoclass, et les moyens de migrer ou de moderniser une base de données existante."
---

## Scénario

Un cabinet d'avocats conserve chaque dossier client pendant au moins sept ans. De nouveaux dossiers sont ouverts chaque jour par les avocats. Les dossiers clos sont consultés quelques fois par an, en cas de recours. Les dossiers de plus de trois ans sont presque jamais touchés, mais doivent être conservés. Le cabinet fait aussi tourner son système de facturation sur un serveur MySQL géré en interne, dans ses bureaux, et la garantie de ce serveur prend fin le trimestre prochain. Le responsable informatique a deux tickets : « Réduire la facture de stockage sans rien perdre » et « Migrer la facturation hors de l'ancien serveur avec le moins d'interruption possible ».

## Ce qu'il faut savoir

### Classes de stockage dans Cloud Storage

Chaque objet de Cloud Storage possède une **classe de stockage**. Toutes les classes offrent la même durabilité élevée et le même accès à faible latence : vous lisez un objet Archive aussi vite qu'un objet Standard. Ce qui change, c'est le modèle de prix et l'objectif de disponibilité.

- **Standard** : aucune durée minimale de stockage et aucun frais de récupération. Idéal pour les données « chaudes » lues souvent, comme les dossiers actifs, le contenu d'un site web ou les données en cours d'analyse.
- **Nearline** : prix de stockage plus bas, des frais de récupération, et une **durée minimale de stockage de 30 jours**. Pour des données lues environ une fois par mois ou moins, comme les sauvegardes récentes.
- **Coldline** : encore plus bas, coût de récupération plus élevé, et une **durée minimale de stockage de 90 jours**. Pour des données lues environ une fois par trimestre, comme les copies de reprise après sinistre.
- **Archive** : le prix de stockage le plus bas, le coût d'accès le plus élevé, et une **durée minimale de stockage de 365 jours**. Pour des données conservées pour des raisons juridiques ou à long terme, et lues moins d'une fois par an.

La durée minimale signifie que vous payez au moins ce nombre de jours, même si vous supprimez ou déplacez l'objet plus tôt.

| Classe | Durée minimale de stockage | Accès typique | Exemple |
|---|---|---|---|
| Standard | Aucune | Fréquent | Dossiers actifs |
| Nearline | 30 jours | Environ mensuel | Sauvegardes du mois dernier |
| Coldline | 90 jours | Environ trimestriel | Dossiers clos |
| Archive | 365 jours | Moins d'une fois par an | Fichiers conservés pour obligation légale |

### Le compromis de coût

Les classes plus froides coûtent moins cher à stocker et plus cher à lire. Placer des données lues fréquemment dans Archive coûte plus cher, et non moins, à cause des frais de récupération et d'exploitation. La bonne classe dépend de la fréquence réelle de lecture des données.

### Règles de cycle de vie et Autoclass

Vous pouvez définir la classe objet par objet, ou laisser des règles le faire :

- **Object Lifecycle Management** applique les règles que vous écrivez, comme « passer en Coldline après 365 jours » ou « supprimer après sept ans ».
- **Autoclass** laisse Cloud Storage gérer la classe à votre place. Il fait passer progressivement les objets non consultés vers des classes plus froides, et remet un objet en Standard dès qu'il est lu. Il convient aux buckets dont les habitudes d'accès sont inconnues ou mélangées.

Utilisez les règles de cycle de vie lorsque vous connaissez le schéma et disposez d'une politique de conservation. Utilisez Autoclass lorsque vous ne connaissez pas le schéma et que vous voulez que Google optimise à votre place.

### Moyens de migrer une base de données

Le guide de l'examen demande comment une organisation peut **migrer ou moderniser** une base de données. Il existe trois voies courantes :

1. **Lift and shift vers une VM** : installer le même moteur de base de données sur Compute Engine. C'est le plus rapide, mais vous devez toujours appliquer les correctifs et faire les sauvegardes.
2. **Passer à un service géré avec le même moteur** : par exemple MySQL vers Cloud SQL pour MySQL, ou PostgreSQL vers AlloyDB ou Cloud SQL pour PostgreSQL. Google prend en charge l'exploitation ; l'application change à peine.
3. **Moderniser vers une autre base de données** : par exemple passer d'une base commerciale à AlloyDB compatible PostgreSQL, ou à Spanner pour une échelle mondiale. Plus de travail, mais un bénéfice à plus long terme.

### Database Migration Service

**Database Migration Service** déplace des bases de données vers Google Cloud avec une interruption minimale. Il prend en charge :

- **Migrations homogènes** : même famille de moteurs, comme MySQL vers Cloud SQL pour MySQL, ou PostgreSQL vers AlloyDB pour PostgreSQL.
- **Migrations hétérogènes** : moteurs différents, comme Oracle vers PostgreSQL. Il aide à convertir les schémas et le code, avec des fonctions de conversion assistées par Gemini.

Il fonctionne en copiant les données existantes, puis en répliquant en continu les modifications, si bien que la source reste active jusqu'à une courte bascule.

| Voie | Effort | Exploitation ensuite | Quand c'est adapté |
|---|---|---|---|
| Base sur une VM | Faible | Vous l'exploitez | Version non prise en charge, sortie rapide du matériel |
| Même moteur, géré | Faible à moyen | Google l'exploite | MySQL, PostgreSQL, SQL Server standard |
| Nouveau moteur (modernisation) | Élevé | Google l'exploite | Réduire les coûts de licence, besoin de nouvelle échelle ou de fonctions |

## Comment cela fonctionne en pratique

Le responsable informatique rédige les deux plans dans une seule demande de changement.

```text
CR-2208  Dossiers clients et base de facturation
Partie A : stockage
  Bucket : firm-case-files (région : europe-west2)
  Nouveaux fichiers : Standard
  Règles de cycle de vie :
    âge 365 jours   -> Coldline
    âge 1095 jours  -> Archive
    âge 2555 jours  -> suppression (conservation 7 ans), sauf blocage juridique
  Bucket : firm-scans-misc  -> Autoclass activé (habitudes d'accès inconnues)
Partie B : base de facturation
  Source : MySQL 8.0 sur le serveur du bureau
  Cible : Cloud SQL pour MySQL, haute disponibilité activée
  Outil : Database Migration Service (homogène, continu)
  Étapes : copie complète -> réplication continue -> rapports de test
           -> gel des écritures vendredi 18 h -> promotion -> reconfigurer l'application
  Interruption attendue : quelques minutes pendant la bascule
```

### Pourquoi ces choix

Les dossiers actifs restent en Standard, car les avocats les ouvrent chaque jour. Après un an, la plupart des dossiers clos ne sont plus consultés : Coldline fait économiser de l'argent tout en restant lisible immédiatement si un recours arrive. Après trois ans, Archive est l'endroit le moins cher pour respecter la règle de conservation. Un bucket de scans mélangés, sans schéma clair, reçoit Autoclass.

Pour la facturation, le cabinet garde MySQL, donc une migration homogène vers Cloud SQL est la voie la moins risquée. Google prend en charge les sauvegardes, les correctifs et la bascule. La chaîne de connexion de l'application est le principal changement.

### Vérifier la facture

Le mois suivant, le rapport de stockage montre la majorité des octets en Coldline et Archive. Le cabinet cesse aussi de payer le contrat de support de l'ancien serveur. L'option de modernisation (migrer la facturation vers un autre moteur) est notée pour une revue ultérieure, et non réalisée maintenant.

## Pièges courants

- **Croire qu'Archive est lent à lire.** Dans Cloud Storage, toutes les classes offrent un accès à faible latence ; la différence porte sur le prix et la durée minimale.
- **Ignorer les durées minimales de stockage.** Déplacer ou supprimer un objet trop tôt vous facture quand même les jours restants.
- **Mettre des données fréquemment lues dans une classe froide.** Les frais de récupération peuvent dépasser l'économie de stockage.
- **Reconstruire une base de données alors qu'une migration gérée suffirait.** Commencez par la voie la moins risquée qui atteint l'objectif.
- **Prévoir une longue interruption pour la migration.** La réplication continue permet à la source de rester active jusqu'à une courte bascule.

## Points clés de l'examen

- Choisir Standard, Nearline, Coldline ou Archive selon la fréquence d'accès et la conservation.
- Retenir les durées minimales de stockage de 30, 90 et 365 jours.
- Expliquer quand Autoclass est préférable à des règles de cycle de vie écrites à la main.
- Décrire les voies pour migrer ou moderniser une base de données, et ce que fait Database Migration Service.

## Résumé

- Les classes de stockage arbitrent le prix du stockage contre le coût d'accès ; la durabilité est la même.
- Nearline, Coldline et Archive ont des durées minimales de 30, 90 et 365 jours.
- Les règles de cycle de vie appliquent des politiques connues ; Autoclass gère les classes automatiquement.
- Une base de données peut migrer vers une VM, vers un service géré du même moteur, ou vers un nouveau moteur.
- Database Migration Service prend en charge les migrations homogènes et hétérogènes avec une interruption minimale.
