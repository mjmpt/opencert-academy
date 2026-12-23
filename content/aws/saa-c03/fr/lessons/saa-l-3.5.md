---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: fr
title: "Ingestion et streaming de données : Kinesis, Firehose, MSK et modèles d'ingestion"
summary: "Choisissez un modèle d'ingestion, dimensionnez un flux selon le nombre d'enregistrements et les octets, puis traitez un lot de producteurs partiellement réussi."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Les relevés des compteurs saturent la base au début de chaque minute
Deux millions de compteurs transmettent un relevé chaque minute. L'entreprise veut déclencher des alertes en quelques secondes et conserver une copie durable pour l'analyse ultérieure. Aujourd'hui, chaque requête ouvre une connexion vers une base relationnelle. Les traitements ralentissent quand de nombreux appareils signalent leur mesure en même temps. Le ticket demande des consommateurs indépendants pour les alertes et l'archivage, la possibilité de rejouer le travail manquant et une capacité suffisante pour le nombre d'enregistrements comme pour le volume de données.
:::

## Choisir les lecteurs de l'événement et le délai attendu

Un traitement par lots peut accepter un export quotidien et traiter un fichier complet. Un traitement en streaming doit agir pendant l'arrivée des événements. Définissez séparément le délai des alertes et celui de l'archivage. Le consommateur d'alertes peut devoir examiner chaque relevé en quelques secondes. Une livraison vers S3 peut regrouper plusieurs événements dans des objets plus volumineux si les analystes peuvent attendre le tampon. Stockez l'identifiant de l'appareil, l'identifiant de l'événement et l'heure mesurée par l'appareil afin que les consommateurs détectent les répétitions et interprètent les événements tardifs.

| Besoin | Service ou modèle | Vérification |
|---|---|---|
| Plusieurs consommateurs ont besoin de relecture et de points de reprise indépendants | Kinesis Data Streams ou Amazon MSK | Chaque consommateur reprend dans la période de rétention configurée |
| Les producteurs et consommateurs existants utilisent les API Kafka | Amazon MSK | Clés de message, plan des rubriques et partitions, groupes de consommateurs et compatibilité client |
| Livrer les données tamponnées du flux à S3 | Amazon Data Firehose | Délais de livraison, résultats de conversion et enregistrements dont la livraison a échoué |
| Joindre les relevés aux seuils et calculer une fenêtre glissante | Consommateur de traitement de flux, par exemple Managed Service for Apache Flink | Résultat pour les relevés tardifs et en double, ainsi que règles de retard de la fenêtre |
| Attribuer une tâche à l'un de nombreux travailleurs | Amazon SQS | Accusé de réception et traitement sûr en cas de répétition |

Kinesis Data Streams conserve les données afin que des consommateurs indépendants puissent les lire pendant la période de rétention. Vérifiez si les consommateurs partagent le débit de lecture ou utilisent enhanced fan-out, qui dispose de son propre débit et de son coût. Amazon MSK conserve le protocole et l'écosystème Kafka pour les applications existantes. Les décalages de groupes de consommateurs font partie du mécanisme de relecture. Amazon Data Firehose gère la livraison vers les destinations prises en charge et peut transformer ou convertir les données compatibles. Conservez le flux ou une autre source faisant autorité pour les consommateurs applicatifs qui ont besoin d'une relecture indépendante. Le tampon de livraison de Firehose n'a pas le même délai qu'un consommateur sensible à la latence qui lit directement dans le flux.

## Dimensionner les limites de débit et vérifier la répartition

Deux millions d'enregistrements par minute représentent environ 33 333 enregistrements par seconde si les envois sont répartis uniformément. À 500 octets par enregistrement, le débit atteint environ 16,7 millions d'octets par seconde. En mode provisionné, chaque shard prend en charge jusqu'à 1 000 enregistrements par seconde ou 1 Mo par seconde en écriture. La limite en nombre d'enregistrements exige au moins 34 shards, même si environ 17 shards suffiraient pour le seul calcul en octets décimaux. C'est un minimum avant la marge destinée aux pointes, aux nouvelles tentatives et aux clés de partition déséquilibrées. Si deux fois le débit moyen arrive au début de la minute, avec un volume qui augmente proportionnellement, l'estimation atteint 67 shards pour la seule limite d'enregistrements.

Une clé de partition fondée sur l'identifiant de l'appareil fournit de nombreuses valeurs distinctes. Vérifiez la distribution observée. Un appareil qui émet à une fréquence exceptionnellement élevée peut tout de même imposer une charge disproportionnée à son shard. Utilisez un identifiant cohérent pour associer les événements qui doivent être traités ensemble, et conservez un horodatage ou un numéro de séquence par appareil afin de reconnaître les arrivées dans le désordre. AWS documente jusqu'à 10 MiB pour la charge utile d'un enregistrement Kinesis et décrit la prise en charge des enregistrements volumineux comme une capacité en rafale. Appuyez-vous sur les limites d'écriture soutenues et la distribution des tailles réelles pour décider comment transporter des échantillons plus volumineux. Le mode à la demande change la gestion de capacité, mais il faut toujours tenir compte des quotas, des clés très sollicitées et de la croissance prévue.

Lors de la mesure de capacité, consignez le débit moyen et la plus forte pointe de courte durée. Un service qui collecte 33 333 relevés par seconde en moyenne peut recevoir un lot bien plus grand si les appareils suivent le même top d'horloge. Si le parc peut le tolérer, échelonnez les envois et comparez la pointe obtenue. Gardez une partie de la capacité disponible pour qu'un consommateur puisse rattraper son retard. Consignez séparément les limitations d'écriture et l'âge du plus ancien relevé non traité. Une hausse de capacité en écriture ne doit pas masquer un consommateur d'alertes trop lent.

## Exécuter l'exemple du fournisseur avec des données d'entraînement

L'[exemple AWS CLI Kinesis PutRecords](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples) envoie dans un appel plusieurs enregistrements ayant des clés de partition différentes. Cette adaptation utilise un flux déjà créé dans un environnement de test et deux événements de compteur jetables. Remplacez le nom illustratif du flux et la région. Le réglage d'entrée brute permet au conteneur JSON de transporter chaque enregistrement sous forme de chaîne que la CLI envoie comme donnée binaire.

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

Le [guide AWS des producteurs](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html) montre un lot comprenant des succès et des échecs. Cette sortie simulée reprend la même forme de réponse. La première entrée a réussi. La seconde a renvoyé une erreur de débit du shard. L'ordre des résultats permet au client de faire correspondre chaque réponse à l'entrée correspondante.

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

Après le délai de reprise applicable, renvoyez l'entrée qui a échoué en conservant son identifiant d'événement. Réessayer tout le lot peut dupliquer les entrées déjà acceptées. Si le client perd la réponse complète, le résultat est incertain. Les consommateurs doivent donc traiter les événements de manière répétable en s'appuyant sur leur identifiant. Un enregistrement ultérieur peut arriver dans le flux avant la reprise d'un enregistrement plus ancien. Pour les exigences qui ne tolèrent pas ce désordre, choisissez un mécanisme d'ordonnancement adapté.

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "Traiter un lot Kinesis partiellement réussi",
  "prompt": "L'exemple AWS CLI renvoie un numéro de séquence et une erreur de débit. Décidez ce qu'il faut envoyer ensuite et comment le consommateur doit traiter les répétitions.",
  "trademark": "Amazon Kinesis and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001 a réussi et E-002 a renvoyé une erreur de débit. Que renvoyez-vous ensuite ?",
      "choices": [
        {"label":"Renvoyer E-002 avec le même identifiant après le délai d'attente","verdict":"best","explain":"La réponse identifie l'entrée en échec. Conservez l'identifiant d'événement entre les tentatives.","next":"duplicate"},
        {"label":"Renvoyer immédiatement les deux événements","verdict":"avoid","explain":"L'événement accepté peut être livré de nouveau et une reprise immédiate ajoute de la pression.","next":"response"}
      ]
    },
    "duplicate": {
      "prompt": "Après une interruption réseau, un consommateur reçoit E-002 deux fois. Comment doit-il appliquer son effet ?",
      "choices": [
        {"label":"Comparer E-002 à l'enregistrement de traitement durable","verdict":"best","explain":"Un identifiant stable permet au consommateur de détecter une livraison répétée avant d'écrire un autre résultat."},
        {"label":"Traiter la seconde livraison comme un nouveau relevé","verdict":"avoid","explain":"Une livraison répétée peut venir d'une reprise de l'événement original. Vérifiez son identifiant avant de l'appliquer.","next":"duplicate"}
      ]
    }
  }
}
```

## Observer les deux chemins consommateurs pendant la pointe

Consignez les enregistrements producteurs limités, l'âge des données de chaque consommateur d'alertes et les données les plus anciennes restant à archiver. Une opération de production réussie ne garantit pas que les deux destinations ont traité l'enregistrement. Faites passer une fenêtre de test contenant des identifiants connus dans le pipeline. Comparez les alertes aux relevés attendus hors plage et comptez les identifiants attendus dans l'archive. Reprenez un sous-ensemble depuis une position de lecture enregistrée sans déclencher d'alertes en double. Ajoutez un relevé reçu après la fenêtre temporelle prévue et vérifiez que l'application suit la règle convenue.

Limitez l'accès aux opérations attendues du producteur et du consommateur. Conservez un état durable des événements ou un mécanisme de rapprochement aval si une destination peut rejeter un enregistrement après le succès amont. Définissez des objectifs de rétention et de reprise permettant de rattraper le retard dans la fenêtre de relecture disponible. Consignez séparément le délai avant alerte, le délai avant l'objet archivé et le résultat de la relecture.

Utilisez un jeu d'entraînement comprenant un relevé normal, un autre au-delà du seuil d'alerte et un événement en double. Si le test de seuil produit une alerte et que l'archive contient deux identifiants distincts, vérifiez qu'ils correspondent aux relevés attendus. Recommencez avec une entrée volontairement retardée. Notez si elle met à jour une fenêtre calculée auparavant ou rejoint un traitement séparé des événements tardifs.

:::exam-lens Vérifier séparément la relecture, la livraison et la capacité
Utilisez un flux conservé lorsque les consommateurs ont besoin de points de reprise et de relecture. Utilisez Firehose lorsque la tâche consiste à gérer la livraison vers une destination prise en charge. Dimensionnez un flux provisionné selon les enregistrements et les octets par seconde, puis contrôlez le déséquilibre et les pointes. Inspectez chaque résultat d'une écriture par lot.
:::
