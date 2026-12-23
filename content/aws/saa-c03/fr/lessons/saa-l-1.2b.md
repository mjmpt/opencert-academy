---
id: saa-l-1.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: fr
title: "Protéger les applications en périphérie : AWS WAF, Shield, CloudFront et autorisation API"
summary: "Choisissez un contrôle en périphérie, vérifiez un déploiement progressif d'AWS WAF et gardez l'autorisation applicative liée aux permissions de l'appelant."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html
    title: "Testing and tuning AWS WAF protections"
    checked: 2026-12-23
    expect: ["count mode", "web acl"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-rule-statement-type-rate-based.html
    title: "Using rate-based rule statements in AWS WAF"
    checked: 2026-12-23
    expect: ["evaluation window", "aggregate"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html
    title: "AWS CLI reference: wafv2 get-web-acl"
    checked: 2026-12-23
    expect: ["cloudfront", "us-east-1", "webacl"]
  - url: https://aws.amazon.com/shield/faqs/
    title: "AWS Shield frequently asked questions"
    checked: 2026-12-23
    expect: ["shield standard", "shield advanced"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
    title: "Control access to HTTP APIs with JWT authorizers"
    checked: 2026-12-23
    expect: ["issuer", "audience", "scope"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/restrict-access-to-load-balancer.html
    title: "Restrict access to an Application Load Balancer"
    checked: 2026-12-23
    expect: ["cloudfront", "origin"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un changement de protection du paiement bloque des clients légitimes
Une billetterie ajoute un groupe de règles AWS WAF avant sa prochaine vente. Un test en préproduction signale une requête de paiement légitime. Le point d'entrée public CloudFront doit continuer à acheminer les requêtes valides et les détails privés des commandes doivent rester accessibles uniquement au bon client connecté. Le ticket de changement exige des preuves séparées pour le filtre, le chemin d'origine et l'autorisation client.
:::

## Décidez quel contrôle traite quelle requête

| Exigence | Service ou contrôle | Vérification |
|---|---|---|
| Inspecter et appliquer des règles aux requêtes HTTP | Pack de protection AWS WAF, aussi appelé web ACL | Règles observées, périmètre, priorité, action et ressource associée prévue |
| Atténuer des classes d'événements de déni de service distribué | AWS Shield | Couverture du point de terminaison protégé et tout périmètre de protection Advanced choisi |
| Mettre en cache le contenu réutilisable et acheminer les requêtes d'origine | CloudFront | Comportement, restriction d'accès à l'origine et réponse client |
| Authentifier les utilisateurs et émettre des jetons applicatifs | Amazon Cognito user pool ou autre fournisseur d'identité compatible | Connexion, émetteur, audience et portée du jeton prévue |
| Appliquer la permission de l'appelant pour la commande précise | Authorizer API Gateway et autorisation applicative | Tests positifs et négatifs de l'opération protégée |

AWS WAF évalue les requêtes web envoyées vers une ressource prise en charge associée. Un pack de protection peut contenir des AWS Managed Rules, des règles personnalisées et des règles basées sur la fréquence. La priorité et l'action des règles influent sur le résultat. Si l'équipe possède une distribution CloudFront et un endpoint Regional distinct, confirmez quelle ressource est associée au pack prévu. Testez le chemin réel de la requête. La restriction d'accès à l'origine CloudFront et les règles WAF en périphérie traitent des contrôles différents. Configurez l'origine pour accepter le chemin de connexion prévu et vérifiez-le lors du déploiement. Pour une origine ALB, utilisez une restriction d'origine documentée par AWS adaptée à l'architecture au lieu de supposer que les clients utiliseront toujours l'adresse CloudFront.

AWS Shield Standard fournit des protections de base automatiques pour les services AWS pris en charge. AWS Shield Advanced répond à des exigences supplémentaires de protection DDoS pour les ressources couvertes lorsqu'il est configuré de façon appropriée. Vérifiez les conditions du service et les actifs réellement protégés avant de vous appuyer sur une protection ou capacité de réponse particulière. Un événement volumétrique distribué et une règle d'autorisation API mal configurée exigent des preuves et des responsables distincts.

## Introduisez le filtrage par étapes

Commencez par du trafic valide ordinaire en préproduction représentant paiement, connexion, recherche catalogue et requêtes partenaires attendues. Consultez le [guide de test AWS WAF](https://docs.aws.amazon.com/waf/latest/developerguide/web-acl-testing.html) et inspectez les nouvelles règles en mode comptage (count) avant de les appliquer. Incluez la revue de déploiement en production recommandée par AWS une fois le comportement de préproduction compris. Le mode count affiche les correspondances sans l'action bloquante de cette règle. Une autre règle terminale peut toujours trancher la requête. Examinez correspondances, codes d'état, latence et effet précis du changement avant d'activer un blocage.

Les règles basées sur la fréquence agrègent les requêtes selon des critères configurés, une fenêtre d'évaluation, une limite et une action. Déterminez ce que représente l'agrégation pour le site. Par exemple, de nombreux clients réels peuvent partager une adresse internet d'entreprise : un seuil basé uniquement sur l'adresse, acceptable lors d'un test individuel, peut surprendre un client professionnel. Comptez les requêtes types durant une fenêtre d'achat à partir d'échantillons approuvés et vérifiez si elles dépassent le seuil proposé. Choisissez la combinaison de protections répondant aux exigences de déploiement et consignez la raison.

Gardez un retour arrière contrôlé vers le dernier jeu de règles approuvé et vérifiez quelles règles existantes doivent rester actives après le retour arrière. Un test ne vérifiant que le code d'état attendu peut manquer une redirection ou un échec renvoyé par l'origine. Notez si la réponse provient du contrôle périphérique, de l'authorizer API ou du service métier. Comparez le résultat visible côté client et les signaux d'observabilité associés.

## Inspectez la configuration par étapes avec l'AWS CLI documentée

La [référence get-web-acl d'AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/wafv2/get-web-acl.html) utilise le nom, l'ID, le périmètre et la Région pour localiser un pack de protection WAF. Pour un pack à portée CloudFront, utilisez `CLOUDFRONT` et `us-east-1` lors de l'appel CLI. Pour une association Regional, utilisez sa Région et `REGIONAL`. Cette version en lecture seule suppose qu'un pack de formation existe déjà. Remplacez le nom et l'ID d'exemple.

```bash
aws wafv2 get-web-acl --scope CLOUDFRONT --region us-east-1 \
  --name checkout-training --id 11111111-2222-4333-8444-555555555555 \
  --query 'WebACL.{Name:Name,DefaultAction:DefaultAction,Rules:Rules[].{Name:Name,Priority:Priority,Action:Action,Override:OverrideAction}}' \
  --output json
```

Consignez si la règle visée utilise une action count ou une action d'application. Lors de l'inspection d'un groupe de règles gérées, vérifiez à la fois la surcharge du groupe et les surcharges d'action de chaque règle individuelle dans la configuration complète. La projection ci-dessus montre le réglage au niveau du groupe. Confirmez quelle distribution ou ressource Regional utilise le pack inspecté. Si le pack est correct mais que l'association cible pointe vers un autre, l'étape prévue du déploiement n'est pas active sur la route testée. Utilisez des horodatages concordants entre les métriques WAF et le service protégé pour comparer les changements.

## Autorisez le client séparément du filtrage des requêtes

Pour une HTTP API API Gateway, un authorizer JWT peut vérifier l'émetteur, l'audience et les claims de jeton pertinents d'un fournisseur d'identité. Configurez les portées d'autorisation requises sur la route protégée le cas échéant. Pour l'API de détails de commande, un client correctement authentifié n'est autorisé qu'à récupérer sa propre commande. L'application doit appliquer cette décision de propriété propre à la ressource. Testez un client valide récupérant sa commande synthétique, un client de test connecté demandant une commande qui ne lui appartient pas et une requête sans l'authentification requise. Conservez les résultats sans enregistrer de jetons ni de données sensibles de commande.

Gardez explicites les comportements de paiement, de catalogue et de compte protégé. Mettez en cache les ressources publiques versionnées lorsque pertinent et configurez les réponses privées pour éviter de partager des données propres à un client. Vérifiez que l'état d'autorisation attendu parvient à l'application lorsque la mise en cache et les options de requête d'origine interviennent. Un test positif correspond à un achat synthétique réel et une consultation de compte sous les contrôles mis à jour. Un test négatif confirme qu'une identité de test hors périmètre ne peut pas voir les données. Exécutez les deux lors de l'exercice contrôlé de mise en ligne avant d'activer les règles de blocage et après l'ajustement suivant.

:::exam-lens Choisissez le contrôle qui prend la décision demandée
WAF filtre les requêtes web, Shield traite la protection DDoS et CloudFront assure la périphérie et le chemin d'origine. Un authorizer de jeton vérifie l'accès à la route API, tandis que l'application décide toujours des enregistrements accessibles au client authentifié.
:::

## Choisissez un seuil de promotion et un déclencheur de retour arrière

Avant d'introduire une nouvelle règle WAF, capturez les requêtes autorisées par route, le statut de réponse et le nombre de correspondances WAF. Conservez la même portée Regional ou CloudFront pour l'observation et l'application. Examinez les correspondances sur un intervalle chargé et un intervalle calme. Incluez une requête de paiement via navigateur et une requête inter-services utilisant un client approuvé. Un faux positif sur la confirmation de commande peut compter comme un incident métier grave même si le taux global d'erreur reste stable.

Donnez au responsable du changement une courte liste de contrôle. Confirmez le nom et la priorité de la règle, examinez les requêtes échantillonnées avec une gestion adaptée des données sensibles, consignez l'heure de mise en ligne et identifiez qui peut restaurer le comportement count revu. Après promotion, comparez le comptage WAF avec les réponses en périphérie et les journaux applicatifs. Si une requête valide commence à échouer, identifiez d'abord la couche qui l'a rejetée. Ajustez la portée restreinte de la règle après reproduction dans un environnement de formation, puis répétez les tests de requêtes autorisées avant de promouvoir à nouveau.
