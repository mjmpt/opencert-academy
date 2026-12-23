---
id: saa-l-2.1e
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: fr
title: "Conception multi-niveaux, mise en cache, accélération en périphérie et réplicas en lecture"
summary: "Choisissez un chemin de lecture en périphérie, applicatif ou base de données selon la latence, la fraîcheur et le risque de partager une mauvaise réponse."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
    title: "Understand the CloudFront cache key"
    checked: 2026-12-23
    expect: ["cache key", "query strings"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html
    title: "Use managed CloudFront cache policies"
    checked: 2026-12-23
    expect: ["cachingdisabled", "4135ea2d-6df8-44a3-9df3-4b5a84be39ad"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-how-origin-request-policies-and-cache-policies-work-together.html
    title: "How CloudFront origin request policies and cache policies work together"
    checked: 2026-12-23
    expect: ["origin request policy", "cache key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html
    title: "AWS CLI reference: cloudfront get-cache-policy"
    checked: 2026-12-23
    expect: ["cachepolicyconfig", "minTTL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["asynchronous", "read replica"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un lancement produit surcharge le chemin de lecture de la boutique
Un détaillant sert photos de produits, estimations de stock et page de commande authentifiée via une seule couche applicative. Un lancement international augmente la latence et sature le pool de connexions de la base. Le ticket demande d'accélérer les lectures du catalogue public tout en préservant l'inventaire à jour lors du paiement et en gardant chaque page de commande limitée à son client.
:::

## Choisissez où les requêtes répétées peuvent partager le travail

Un cache en périphérie peut renvoyer un objet près de l'utilisateur sans solliciter l'origine. Placez les images publiques versionnées du catalogue sur un comportement CloudFront avec une politique de cache et une origine adaptées. Un cache applicatif tel qu'Amazon ElastiCache peut réutiliser un résultat de base de données ou un calcul coûteux lors de requêtes répétées. Un réplica en lecture RDS peut exécuter des requêtes sur une copie de la base. Ces mécanismes retirent différents types de travail à l'origine. Demandez-vous si vous devez réutiliser la réponse HTTP publique, l'objet calculé ou la requête complète.

| Requête | Chemin de lecture | Décision de fraîcheur ou de partage |
|---|---|---|
| Image catalogue avec version dans son chemin | CloudFront avec origine S3 | Les clients peuvent partager exactement les mêmes octets jusqu'à une nouvelle version |
| Détails produit publics tolérant une légère obsolescence | Cache applicatif sur ElastiCache | Invalidez ou laissez expirer un TTL configuré après modification du catalogue |
| Rapport interne parcourant de nombreuses commandes | Réplica en lecture RDS | Horodatez le rapport et confirmez que le retard de réplication est acceptable |
| Confirmer le stock et créer une commande | Magasin transactionnel principal | Utilisez le stock courant et enregistrez la réservation de manière atomique |
| Consulter la commande du client connecté | Requête applicative authentifiée | Gardez l'autorisation dans l'application et désactivez le cache |

Les couches indépendantes peuvent évoluer séparément. Une petite flotte applicative traite moins de requêtes une fois les images mises en cache par CloudFront. Un rapport interne tourne sur un réplica sans partager la capacité de requêtes de l'instance d'écriture. La réservation d'inventaire reste sur le chemin transactionnel. Lire un cache est une mauvaise base pour vendre un article si la valeur peut rester disponible après réservation de la dernière unité.

## Concevez ensemble la clé de cache CloudFront et la requête d'origine

Une politique de cache CloudFront définit quelles valeurs de requête entrent dans la clé de cache et la durée de vie autorisée. Une politique de requête d'origine peut transmettre des valeurs supplémentaires à l'origine sans les utiliser pour distinguer les réponses en cache. Si un paramètre de pays modifie la réponse du catalogue, incluez-le dans la clé de cache ou utilisez des chemins distincts. Si un paramètre de campagne marketing ne change pas la page, l'exclure évite de stocker de multiples copies identiques. Vérifiez chaînes de requête, en-têtes et cookies face à la réponse réelle de l'origine.

Pour le statut de commande authentifié, utilisez un comportement sans cache et configurez la transmission d'authentification requise vers l'origine. Désactiver le cache ne configure pas la transmission tout seul. Vérifiez la politique de requête d'origine et confirmez que l'application reçoit bien les informations d'authentification nécessaires. Contrôlez aussi la correspondance de chemins afin que la route protégée utilise le comportement prévu. Si l'origine sert une réponse privée, aucun autre cache partagé ne doit pouvoir la réutiliser entre utilisateurs. Un TTL minimal positif peut forcer CloudFront à mettre en cache même si l'origine demande de ne pas le faire.

AWS documente l'ID de la politique gérée [CachingDisabled](https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/using-managed-cache-policies.html#managed-cache-policy-caching-disabled). Inspectez cette politique réelle avec la commande en lecture seule [get-cache-policy](https://docs.aws.amazon.com/cli/latest/reference/cloudfront/get-cache-policy.html). Utilisez des identifiants AWS CLI v2 autorisés à lire la politique. Cela récupère la définition indépendamment du comportement qui l'utilise.

```bash
aws cloudfront get-cache-policy --id 4135ea2d-6df8-44a3-9df3-4b5a84be39ad \
  --query 'CachePolicy.CachePolicyConfig.{Name:Name,MinimumTTL:MinTTL,DefaultTTL:DefaultTTL,MaximumTTL:MaxTTL}' \
  --output json
```

Les trois TTL de cette politique valent zéro. Examinez séparément la configuration du comportement de distribution pour confirmer l'ID réellement attaché et l'origine cible. Dans un sandbox, demandez plusieurs fois un actif versionné via la même distribution CloudFront et comparez le statut de cache périphérique au nombre de requêtes d'origine. Les journaux ou métriques d'origine donnent une seconde observation lorsque les requêtes passent par plusieurs points de présence. Testez la page de commande avec deux utilisateurs synthétiques : chacun ne doit voir que ses propres données et être rejeté sur la commande d'un autre. Ne conservez pas d'en-têtes d'authentification ni de cookies dans les journaux partagés.

## Bornez le coût d'un cache applicatif froid

Le [guide de mise en cache ElastiCache Memcached](https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html) propose un pseudocode de chargement paresseux (lazy loading). Cette adaptation récupère le texte public d'un produit par marché et ID. La durée en cache est une valeur de formation ajustable selon l'exigence de fraîcheur du catalogue public. Elle suppose que l'application a déjà déterminé ce qui est partageable publiquement.

```text
key = "catalog:" + market + ":" + product_id
record = cache.get(key)
if record is missing:
    record = catalog_database.read_public_product(market, product_id)
    if record exists:
        cache.set(key, record, ttl_seconds=120)
return record
```

Un défaut de cache coûte à la fois une lecture de cache et une requête base de données, plus éventuellement une écriture en cache. Si les produits sont rarement demandés deux fois pendant leur TTL, la réutilisation reste faible. Un cache froid provoque de nombreux défauts lors d'un remplacement de nœud ou d'une nouvelle version de clés. Plafonnez les lectures concurrentes sur la base et évitez l'expiration simultanée de tout un catalogue actif. Lorsque la description d'un produit change, mettez à jour ou invalidez l'entrée et définissez l'impact d'un court échec de mise à jour. Ajoutez des compteurs et taux de défaut observables plutôt que de supposer qu'une invalidation n'échoue jamais.

Testez un produit fréquent et un produit rare. Lisez chacun avec le cache vide, répétez les lectures et comparez le nombre de requêtes base de données. Modifiez ensuite la description du produit fréquent à la source, vérifiez sa durée restante en cache et inspectez la réponse après mise à jour ou invalidation. Si le métier accepte deux minutes de délai, vérifiez si le TTL et le reste du chemin tiennent cette fenêtre. Contrôlez les deux marchés lors d'une invalidation car chacun peut avoir une clé distincte.

## Gardez la fraîcheur visible lors du délestage de requêtes base de données

Un réplica en lecture RDS reçoit les changements de façon asynchrone. Utilisez-le pour les rapports et lectures tolérant un décalage. Un client venant de passer commande peut devoir lire l'instance d'écriture pour voir la confirmation immédiatement, même si d'autres lectures vont sur un réplica. Suivez le retard de réplication et l'âge de l'enregistrement affiché. Pour un tableau de bord, affichez un horodatage d'actualisation et fixez le retard maximal toléré. Définissez la réaction en cas de dépassement, comme différer le rapport ou afficher le dernier résultat horodaté.

Un changement de performance réussi doit rapporter à la fois latence et exactitude. Consignez requêtes d'origine, taux de succès du cache applicatif, latence d'écriture base et retard du réplica avant et après déploiement sandbox. Modifiez ensuite un produit et passez une commande synthétique en observant catalogue public, page de commande et rapport. Les preuves recueillies expliquent quelle couche a servi chaque requête et quand un changement est devenu visible.

:::exam-lens Faites correspondre l'exigence de fraîcheur à la couche qui répond
CloudFront évite les allers-retours vers l'origine pour les réponses HTTP réutilisables. ElastiCache évite calculs ou requêtes répétés dans l'application. Un réplica en lecture RDS sert des lectures depuis une copie répliquée de façon asynchrone. Utilisez le chemin d'écriture pour la décision d'inventaire courant et vérifiez le comportement personnalisé séparément du cache public.
:::
