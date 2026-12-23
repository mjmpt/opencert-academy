---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: fr
title: "Performances des bases de données : réplicas en lecture, cache, connexions et migration"
summary: "Diagnostiquez la pression sur la base grâce aux requêtes et aux connexions, puis vérifiez le chemin de lecture et une bascule de migration."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Les recherches de tarifs ralentissent au début des soldes de fin d'année
Un site de voyage reçoit dix fois son trafic habituel au début d'une vente. Les recherches récupèrent souvent les mêmes itinéraires. L'application ouvre de nombreuses nouvelles connexions à la base de données. L'équipe paiement constate aussi que le récapitulatif de réservation peut brièvement afficher un état antérieur après un achat réussi. Une base de rapports distincte doit être migrée d'Oracle vers Aurora PostgreSQL. Le ticket de changement demande des preuves pour les changements de performance et la migration.
:::

## Diagnostiquer séparément la requête, la lecture et le pool de connexions

Pour les bases prises en charge, utilisez CloudWatch Database Insights afin de repérer le début de la hausse de charge et les opérations qui y contribuent. Comparez la charge et les attentes de la base avec la latence et les erreurs applicatives. Si une requête SQL représente une part disproportionnée du travail, examinez son plan d'exécution et son accès aux données. Si les recherches de tarifs répétées provoquent la charge, essayez un cache borné pour les itinéraires qui tolèrent des résultats anciens. Si les requêtes lisent de nombreuses lignes différentes et peuvent tolérer le retard de réplication, dirigez les opérations appropriées vers un lecteur. Si le nombre de connexions augmente alors que la base exécute peu de travail utile, mesurez l'acquisition et la réutilisation des connexions avant de dimensionner le calcul.

| Symptôme | Changement à tester | Preuve attendue |
|---|---|---|
| Nombreuses lectures identiques | Cache applicatif, par exemple ElastiCache | Baisse de la charge de lecture avec des résultats anciens acceptables |
| Lectures nombreuses et distinctes tolérant un retard | Réplica en lecture ou point de terminaison lecteur Aurora | Débit de rapports et retard de réplication conformes aux exigences |
| Nouvelle session de base pour chaque requête | RDS Proxy ou pool côté application | Moins de sessions à débit applicatif identique |
| Réponse lente après validation lors de la lecture du récapitulatif | Lire le résultat faisant autorité sur l'instance d'écriture | Confirmation reflétant la réservation enregistrée |
| Besoin de copier les changements pendant une migration de moteur | DMS avec conversion de schéma compatible et CDC | Rapprochement de la cible et retard mesuré avant bascule |

Un réplica d'instance de base Amazon RDS reçoit les mises à jour de façon asynchrone. Il peut décharger les lectures, mais aussi prendre du retard lorsqu'il est occupé. Les points de terminaison lecteurs Aurora distribuent les connexions aux lecteurs admissibles. Vérifiez le comportement du pool client afin que quelques connexions durables ne concentrent pas trop de requêtes sur un seul lecteur. Un point de terminaison lecteur ne garantit pas une lecture après écriture pour la confirmation de réservation. Lisez la réservation validée sur l'instance d'écriture ou renvoyez les valeurs faisant autorité issues de la transaction d'origine. Gardez un réplica pour les recherches et les rapports dont les exigences de fraîcheur tolèrent le retard observé.

## Limiter les effets des résultats périmés en cache

Pour les tarifs que l'entreprise autorise à laisser vieillir 120 secondes, mettez en cache une réponse avec les paramètres qui déterminent son résultat. Une entrée de cache d'itinéraire peut devoir distinguer la cabine, la devise et la date du voyage. Si le tarif change pendant que l'ancien résultat est en cache, la recherche peut encore renvoyer le montant précédent. Confirmez le tarif actuel au moment de l'achat et informez le voyageur d'un changement avant d'accepter le paiement. Mesurez le taux de réussite et le nombre de lectures source après un démarrage à froid. Si toutes les entrées populaires expirent ensemble, la source peut subir une rafale de lectures.

DynamoDB Accelerator (DAX) utilise un cache en mémoire pour les accès DynamoDB répétés. Une lecture éventuellement cohérente en cache peut réduire la latence. DAX transmet une lecture fortement cohérente à DynamoDB sans mettre la réponse en cache. Il peut aussi mettre en cache les réponses vides. Si un lecteur demande un élément absent avant son écriture, testez à quel moment une requête ultérieure voit le nouvel élément. Adaptez le cache à la cohérence requise et aux accès chauds et froids, puis mesurez la réponse de bout en bout.

Supposons que le site traite 1 000 recherches de trajet par minute pouvant être mises en cache. Pendant une période stable, huit cents de ces recherches réutilisent une réponse de tarif. Il reste environ 200 lectures dans le stockage sous-jacent, avant les rechargements et les opérations non mises en cache. Au début de la vente, un cache froid peut envoyer la plupart des recherches vers le stockage jusqu'au remplissage des entrées. Dans un test, préchauffez des trajets représentatifs et comparez la charge pendant leur expiration. Séparez la vérification de confirmation de réservation du résultat de recherche de tarif afin de distinguer l'amélioration due aux recherches en cache de celle qui concerne les réservations.

## Vérifier la cible RDS Proxy avec l'exemple CLI documenté

Le [guide de dépannage RDS Proxy](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html) utilise `describe-db-proxy-targets` pour vérifier la connexion du proxy à une base de données. Cette adaptation en lecture seule sélectionne l'identité, le rôle et l'état de santé de la cible. Remplacez le nom d'un proxy existant dans votre environnement de test et sa région.

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

Cette projection simulée montre que l'instance d'écriture enregistrée est disponible pour le proxy. L'état de santé seul ne prouve ni que le client de réservation peut se connecter au proxy, ni que l'instance d'écriture respectera la latence de requête attendue.

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxy maintient des connexions de base réutilisables. Certains comportements applicatifs attachent une session à une connexion précise. Avant de compter sur le pool pour absorber les pointes, mesurez les connexions à la base et l'attente de connexion applicative avec le vrai pilote et le modèle de requête. Dans un environnement de test, comparez une connexion directe et le point de terminaison proxy prévu sous la même pointe. Exécutez ensuite un achat représentatif et vérifiez qu'il aboutit encore lorsque le point de terminaison de la base change après un basculement approuvé.

Si la base compte 300 sessions et que la comparaison avec le proxy réduit ce nombre à 100 alors que le site termine autant de réservations, examinez l'attente de connexion et les erreurs pour confirmer que le gain tient pendant tout l'exercice. Une attente plus longue en amont peut donner l'impression que la base est moins occupée alors que les clients expirent. Pour terminer une réservation après une perte de connexion, utilisez son identifiant stable afin de vérifier si la transaction a été validée avant de répéter le paiement. Cette vérification détermine comment l'application répond au client et si une nouvelle tentative est nécessaire.

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "Suivre une réservation dans le proxy",
  "caption": "Investigation simulée fondée sur le guide AWS de dépannage RDS Proxy.",
  "trademark": "Amazon RDS and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "nodes": [
    {"id": "app", "label": "Application", "sub": "Se connecter au point de terminaison proxy"},
    {"id": "pool", "label": "Pool de connexions", "sub": "Vérifier attente et attachement"},
    {"id": "writer", "label": "Instance d'écriture", "sub": "Inspecter TargetHealth"},
    {"id": "booking", "label": "Résultat de réservation", "sub": "Confirmer la commande validée"}
  ],
  "steps": [
    {"label": "Vérifier le point de terminaison client", "note": "Les paramètres de connexion doivent utiliser le point de terminaison proxy prévu. Une cible valide peut rester inaccessible depuis ce chemin client.", "activeNodes": ["app"]},
    {"label": "Mesurer le pool en charge", "note": "Comparez le nombre de connexions à la base et l'attente de connexion applicative. Davantage de sessions attachées laisse moins de connexions réutilisables.", "activeNodes": ["pool"]},
    {"label": "Lire l'état de la cible", "note": "Inspectez TargetHealth de l'instance d'écriture. AVAILABLE signifie que le proxy peut se connecter à la cible.", "activeNodes": ["writer"]},
    {"label": "Vérifier la transaction", "note": "Utilisez l'identifiant unique de réservation pour vérifier que l'application a validé exactement l'achat attendu.", "activeNodes": ["booking"]}
  ]
}
```

## Valider une migration avant d'arrêter la source

Pour migrer d'Oracle vers Aurora PostgreSQL, évaluez la compatibilité des schémas et des procédures stockées avant le chargement. AWS DMS Schema Conversion peut aider à convertir les objets pris en charge et signaler ceux qui nécessitent un changement manuel. Pour des moteurs et configurations pris en charge, un chargement complet accompagné de change data capture (CDC) peut continuer à appliquer à la cible les changements de la source après le transfert initial. Mesurez la latence de la source et de la cible. Conservez le trafic applicatif sur la source jusqu'à ce que le schéma et les données de destination passent les vérifications de bascule.

Utilisez la [validation des données AWS DMS](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html) lorsqu'elle s'applique et vérifiez séparément les totaux métier et des enregistrements représentatifs. Pendant la bascule, suspendez les écritures selon la procédure convenue, confirmez que les changements ont atteint la cible et testez un rapport par rapport à des résultats connus. Consignez le retard, les enregistrements non concordants et la décision de poursuivre ou non. Si le test échoue, appliquez le plan de reprise répété pour la source et vérifiez comment traiter les écritures faites sur la destination pendant la fenêtre de bascule. La réplication configurée aide à réduire l'interruption. La durée de bascule dépend toujours du travail nécessaire pour valider et reconnecter l'application.

Pour cette base de rapports, comparez les billets vendus par date et par devise, ainsi que la somme des achats confirmés. Incluez dans le jeu source de test une réservation arrivée en retard et une réservation annulée. Vérifiez les prédicats équivalents dans la requête convertie et comparez les résultats au même instantané de la source. Une différence de comptage peut révéler que le filtrage ou la gestion des fuseaux horaires a changé lors de la conversion du schéma, même après le rattrapage du réplica.

:::exam-lens Choisir un changement qui corrige le goulot observé
Utilisez les éléments sur les requêtes pour régler la base, un cache pour les lectures répétées, un lecteur pour la charge de lecture adaptée et un proxy pour la pression sur les connexions. Pour une migration, distinguez la traduction du schéma, le déplacement des enregistrements, l'application des changements et la validation du nouveau chemin de lecture ou d'écriture.
:::
