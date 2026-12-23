---
id: saa-l-4.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.1]
lang: fr
title: "Stockage optimisé pour les coûts : classes S3, règles de cycle de vie et volumes EBS dimensionnés"
summary: "Estimez les économies de stockage selon les accès, la rétention et le temps nécessaire pour restaurer un échantillon."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes"
    checked: 2026-12-23
    expect: ["intelligent-tiering", "glacier", "minimum storage duration"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-transition-general-considerations.html
    title: "Transitioning objects using Amazon S3 Lifecycle"
    checked: 2026-12-23
    expect: ["128 kb", "transition request"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html
    title: "Examples of S3 Lifecycle configurations"
    checked: 2026-12-23
    expect: ["abortincompletemultipartupload", "noncurrent"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "AWS CLI reference: get-bucket-lifecycle-configuration"
    checked: 2026-12-23
    expect: ["lifecycle configuration", "rules"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["gp3", "io2"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-modify-volume.html
    title: "Modify a volume with Elastic Volumes"
    checked: 2026-12-23
    expect: ["can't decrease", "volume size"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/snapshot-archive.html
    title: "Archive Amazon EBS snapshots"
    checked: 2026-12-23
    expect: ["full snapshot", "archive tier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Les anciennes séquences coûtent cher, mais les monteurs en ont encore besoin
Une entreprise de médias conserve dans un même compartiment S3 les séquences de montage récentes et les originaux à long terme. Les coûts de stockage augmentent alors que la plupart des objets de plus de six mois sont rarement utilisés. Les monteurs ont besoin immédiatement des séquences des deux derniers mois. Les anciens projets peuvent attendre une restauration d'archive si le délai est documenté. Le même compte contient des volumes EBS provisionnés pour des bases de données dont les besoins ont changé. L'équipe doit comparer le coût total et tester une restauration avant de déplacer l'archive.
:::

## Regrouper les objets selon les lectures attendues et le délai de restauration

| Profil d'accès | Classe S3 à évaluer | Point de prix ou de délai |
|---|---|---|
| Montage fréquent et imprévisible des nouveaux projets | S3 Standard | Accès immédiat sans frais de récupération par Go |
| Profil d'accès changeant après publication | S3 Intelligent-Tiering | Frais de surveillance et d'automatisation pour les objets admissibles ; délai de restauration pour les niveaux d'archive facultatifs |
| Accès immédiat à d'anciens projets lors de lectures occasionnelles | S3 Standard-IA | Récupération par Go et frais de durée minimale ou de taille minimale d'objet |
| Jeu de données recréable, rarement utilisé | S3 One Zone-IA | Coût de stockage inférieur, mais stockage limité à une seule AZ |
| Récupération immédiate occasionnelle d'un objet d'archive | S3 Glacier Instant Retrieval | Durée minimale, taille minimale facturable de l'objet et frais de récupération |
| Originaux pouvant attendre une restauration | S3 Glacier Flexible Retrieval ou S3 Glacier Deep Archive | Délai de restauration, options de récupération et durée minimale de stockage |

Demandez au responsable juridique ou de la conservation quels objets doivent être gardés et pendant combien de temps. Demandez aux monteurs quel délai de restauration compte pour les séquences les plus anciennes. Ces réponses définissent les données qu'il est possible de déplacer, d'expirer ou de restaurer. Calculez le coût par groupe d'objets, plutôt qu'en appliquant un prix de stockage unique à tout le compartiment. Séparez les octets stockés, les nombres d'objets, les requêtes d'ingestion et de transition, le volume récupéré, la durée minimale et les versions non courantes conservées. Un tarif de stockage faible par Go peut coûter davantage au total si chaque objet est petit, lu souvent ou supprimé avant la durée minimale.

Par exemple, deux règles peuvent réduire de façon similaire la facture mensuelle des anciennes séquences. Avec S3 Glacier Flexible Retrieval, la restauration doit toutefois être terminée avant que le monteur puisse lire l'original. Si un ancien fichier doit être ouvert instantanément plusieurs fois par semaine, un niveau à accès immédiat peut être préférable en exploitation. Appuyez-vous sur les accès enregistrés pendant la période précédente et incluez un mois de restauration inhabituellement chargé dans la comparaison. Mesurez, lors d'une répétition isolée, le délai d'ingestion, de recherche, de restauration et d'ouverture des séquences.

## Adapter une règle Lifecycle à un préfixe admissible

AWS fournit des [exemples de configuration Lifecycle](https://docs.aws.amazon.com/AmazonS3/latest/userguide/lifecycle-configuration-examples.html) pour transférer des objets et interrompre les chargements partitionnés incomplets. Ce JSON illustratif adapte ces exemples à un préfixe d'entraînement et définit deux actions distinctes. Utilisez-le comme support de revue. Les âges sont choisis pour l'exercice. Avant de modifier un compartiment existant, examinez toute sa configuration.

```json
{
  "Rules": [
    {
      "ID": "training-footage-transition",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "Transitions": [
        {"Days": 60, "StorageClass": "STANDARD_IA"},
        {"Days": 180, "StorageClass": "GLACIER"}
      ]
    },
    {
      "ID": "training-abort-incomplete-upload",
      "Filter": {"Prefix": "training/footage/"},
      "Status": "Enabled",
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }
  ]
}
```

Les âges de transition sont calculés depuis la création de l'objet. Au jour 180, un objet admissible passé en Standard-IA au jour 60 y est resté environ 120 jours. Vérifiez les transitions autorisées et les frais de suppression anticipée pour les classes choisies, y compris les règles qui pourraient supprimer l'objet actuel avant l'échéance de conservation. L'action d'interruption supprime les parties d'un chargement incomplet après l'âge spécifié, mais conserve les séquences dont le chargement est terminé. Vérifiez la durée des chargements actifs avant de choisir sept jours. La documentation AWS précise aussi que cette action ne peut pas utiliser de filtre fondé sur une balise.

S3 applique une taille minimale d'objet par défaut aux nouvelles configurations Lifecycle de transition et à celles qui sont modifiées. Par défaut, les objets de moins de 128 Ko ne sont pas transférés. Certaines anciennes configurations peuvent avoir une autre valeur par défaut et un filtre de taille explicite peut modifier le comportement selon les règles documentées. Comptez séparément les petits objets dans l'estimation. Un million de petits fichiers annexes peut produire bien moins d'économies que le même nombre de gros fichiers vidéo. Si le versioning est activé, examinez séparément les versions actuelles et non courantes. Définissez la rétention des versions non courantes selon la politique métier et vérifiez qu'une version récupérable subsiste après le changement.

La [référence AWS CLI get-bucket-lifecycle-configuration](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html) décrit l'opération en lecture seule qui permet d'inspecter les paramètres installés. Utilisez un profil de test configuré et un compartiment d'entraînement existant.

```bash
aws s3api get-bucket-lifecycle-configuration --bucket studio-archive-training \
  --query 'Rules[].{ID:ID,Status:Status,Prefix:Filter.Prefix,Transitions:Transitions,Abort:AbortIncompleteMultipartUpload}' \
  --output json
```

Confirmez que le préfixe cible exclut les séquences actives et que les données à conserver sont couvertes par leurs règles de rétention. Après que la transition est admissible, inspectez la classe de stockage d'un objet témoin dans le compartiment d'entraînement. Une configuration valide prouve que la règle existe. Elle ne prouve pas qu'un objet prévu a déjà été traité. Avant de comparer une facture ultérieure, consignez les jours attendus et les changements observés dans le ticket.

## Dimensionner correctement les stockages par blocs et par fichiers à partir de mesures

Pour un volume EBS candidat, collectez les valeurs maximales et habituelles d'IOPS, de débit et de latence, ainsi que les limites de l'instance à laquelle le volume est attaché. Avant de réduire les performances provisionnées d'io2, vérifiez si gp3 répond aux besoins mesurés. Un changement de type de volume peut modifier la latence. Confirmez le comportement de la charge dans un environnement de test. Elastic Volumes peut modifier le type, la capacité ou les performances d'un volume admissible sans remplacer l'instance lorsque les conditions sont prises en charge. La taille d'un volume EBS ne peut pas être réduite sur place. Pour l'espace provisionné inutilisé, planifiez la migration vers un volume plus petit ou étudiez un type de volume adaptatif compatible avec les spécifications en vigueur.

Comptabilisez les sauvegardes séparément du stockage actif. Les snapshots EBS standard sont incrémentiels. Un snapshot archivé est converti en snapshot complet dans le niveau d'archive et doit être restauré vers le niveau standard avant un usage courant. Comparez un snapshot ancien rarement restauré aux snapshots incrémentiels qui seraient conservés autrement, en tenant compte de la période minimale d'archivage applicable. Testez une restauration représentative pour mesurer l'attente, puis créez un volume temporaire depuis le snapshot restauré. Ne clôturez pas la politique de reprise avant qu'un opérateur puisse trouver le bon snapshot et vérifier ses données.

:::exam-lens Choisir le coût le plus bas qui respecte le besoin d'accès
Incluez les frais de requête et de récupération, la durée minimale et les délais de reprise. Associez une règle Lifecycle à un jeu de données admissible et vérifiez les transitions ainsi que les versions conservées. Dimensionnez les performances des volumes EBS actifs, puis testez séparément la reprise depuis les sauvegardes.
:::

## Mesurer les économies réellement obtenues avec le profil d'accès

Lors du premier mois de revue, sélectionnez une cohorte représentative et consignez le nombre initial d'objets et leur taille, les objets transférés, les requêtes de récupération et les octets récupérés. Rendez les périodes comparables en rapportant les résultats aux octets conservés et aux requêtes servies. Avant de conclure à une baisse du coût total, vérifiez sur la facture les frais de transition et de récupération.

Lorsque les objets sont versionnés, échantillonnez séparément les versions anciennes et actuelles. Un filtre qui correspond à une clé actuelle peut laisser s'accumuler les versions non courantes si aucune action ne les concerne. Notez les dates auxquelles les versions sont devenues non courantes afin que les réviseurs puissent prévoir leur admissibilité. Convenez avec le propriétaire des données d'une durée de conservation autorisée avant de changer l'expiration. Si les tests de récupération ne respectent pas le délai, gardez la cohorte urgente dans une classe adaptée et recalculez le modèle pour les autres objets.
:::
