---
id: az700-l-private-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-2
lang: fr
title: Contrôler l’accès aux services Azure avec des points de terminaison de service et des stratégies de point de terminaison
summary: Utilisez des points de terminaison de service de sous-réseau pour identifier le trafic de réseau virtuel approuvé, puis restreignez l’accès
  pris en charge à Azure Storage avec des stratégies de point de terminaison de service.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoints-overview
  title: Azure virtual network service endpoints overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - secure and direct connectivity to Azure services over an optimized route
  - secure critical Azure service resources exclusively to your virtual networks
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies-overview
  title: Virtual network service endpoint policies for Azure Storage (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Endpoint policies allow you to specify the Azure Storage accounts
  - restricts access to all the other storage accounts
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-service-endpoint-policies
  title: Create and associate service endpoint policies (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - enable service endpoint for Azure Storage
  - Create a service endpoint policy to allow access only
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scénario
Une équipe d’analytique régionale exécute des workers de traitement par lots dans un sous-réseau et écrit des rapports dans Azure Storage. Les workers doivent également lire un compte de configuration partagé. Un examen de sécurité révèle que le sous-réseau peut accéder à d’autres comptes Storage de la même région, ce qui crée une voie d’exfiltration de données évitable. La modification réseau doit limiter le sous-réseau aux comptes approuvés sans changer les applications pour utiliser des adresses de points de terminaison privés.
:::

## Ce que vous devez savoir

### Les points de terminaison de service identifient un sous-réseau auprès d’un service Azure

Un point de terminaison de service est activé pour un service sur un sous-réseau de réseau virtuel. Il étend l’identité du sous-réseau à ce service Azure pris en charge via le réseau principal Azure. Lorsqu’une charge de travail se connecte au point de terminaison public du service, Azure peut associer le trafic au réseau virtuel et au sous-réseau d’origine. La ressource de service peut alors utiliser son pare-feu réseau pour autoriser ce sous-réseau et refuser les autres sources réseau.

Cela modifie l’identité réseau utilisée par le pare-feu du service. Cela ne place pas d’adresse IP privée du compte Storage dans le réseau virtuel. L’application continue d’utiliser le nom d’hôte normal du service et l’adresse du point de terminaison public. Le trafic reste sur le réseau de Microsoft après avoir quitté le réseau virtuel, mais la conception avec un point de terminaison de service ne doit pas être décrite comme un point de terminaison privé ni comme un mécanisme de traduction d’adresses.

Les points de terminaison de service sont configurés par sous-réseau et par service. L’activation d’un point de terminaison pour Microsoft.Storage n’accorde pas automatiquement l’accès à tous les comptes Storage. Elle rend l’identité du sous-réseau disponible pour les règles d’accès réseau prises en charge. Le pare-feu du compte Storage doit toujours comporter une règle qui autorise le réseau virtuel ou le sous-réseau prévu. Un sous-réseau peut avoir plusieurs points de terminaison de service pour différents services Azure.

Les stratégies de point de terminaison de service ajoutent un deuxième contrôle, plus ciblé, pour Azure Storage. Une stratégie associée au sous-réseau peut spécifier les ID de ressources Storage autorisés. Sans ce filtre, un point de terminaison de service et une règle de pare-feu Storage limitée à un réseau virtuel peuvent toujours autoriser l’accès à des comptes Storage qui ne figurent pas dans la liste approuvée, selon les règles réseau définies sur le compte. La stratégie limite le trafic sortant du sous-réseau aux ressources Storage configurées. Considérez-la comme une limite de sortie et alignez le pare-feu du compte Storage sur la même conception réseau approuvée.

### Distinguer les contrôles selon leur emplacement d’application

Le sous-réseau héberge la configuration du point de terminaison et la stratégie de point de terminaison de service. Le compte Storage de destination dispose de sa propre configuration d’accès réseau. Ces contrôles répondent à des questions différentes. La stratégie du sous-réseau indique les ressources Storage prises en charge que le trafic de ce sous-réseau peut atteindre. Le pare-feu de destination indique quels réseaux peuvent atteindre ce compte. Les deux côtés doivent autoriser le flux prévu.

Les stratégies de point de terminaison sont propres à un service. La fonctionnalité de stratégie documentée couvre Azure Storage. Ne supposez pas que le même objet de stratégie filtre Key Vault, SQL Database ou le trafic Internet arbitraire. Pour les destinations qui nécessitent un adressage privé ou un comportement DNS privé, évaluez séparément Private Link et les points de terminaison privés. Pour le trafic général du sous-réseau, utilisez des groupes de sécurité réseau, le routage et d’autres contrôles de sortie appropriés.

| Contrôle | Appliqué à | Décision principale | Adressage vu par l’application |
| --- | --- | --- | --- |
| Point de terminaison de service | Sous-réseau et pare-feu du service de destination | Ce sous-réseau est-il une source réseau autorisée ? | Point de terminaison public et nom d’hôte du service |
| Stratégie de point de terminaison de service | Sous-réseau | Quelles ressources Storage prises en charge ce sous-réseau peut-il atteindre ? | Point de terminaison public et nom d’hôte du service |
| Point de terminaison privé | Sous-réseau du réseau virtuel et ressource Private Link | Les clients peuvent-ils atteindre le service via son point de terminaison privé ? | Adresse IP privée via la conception DNS du point de terminaison |
| Groupe de sécurité réseau | Sous-réseau ou interface réseau | Quels flux d’adresses IP, de protocoles et de ports sont autorisés ? | Ne fournit pas de liste d’autorisation propre aux ressources de service |

Une stratégie de point de terminaison est utile lorsqu’un sous-réseau a besoin d’une connectivité par point de terminaison de service, mais ne doit pas avoir un accès étendu aux comptes Storage. Un point de terminaison privé constitue un choix différent lorsque la conception exige un chemin par IP privée vers une ressource de service particulière. Ne vous décidez pas uniquement en fonction du mot « privé » dans une exigence. Déterminez si l’exigence porte sur l’identité du sous-réseau, les ressources de destination autorisées ou l’adressage privé.

### Définitions de stratégie et portée des ressources

Une stratégie de point de terminaison de service contient des définitions qui identifient un service et les ressources de ce service autorisées par la stratégie. Pour Storage, les entrées de ressources utilisent des ID de ressources Azure. Cette méthode est plus précise qu’une balise de service NSG, telle qu’une balise Storage régionale. Une balise de service peut regrouper un vaste ensemble d’adresses de service, mais elle n’identifie pas un compte unique. Une définition de stratégie peut nommer les comptes approuvés.

La stratégie ne remplace pas l’identité ni l’autorisation des données. Un chemin réseau autorisé n’accorde pas à une identité managée ou à un utilisateur l’accès aux blobs. À l’inverse, des autorisations RBAC correctes ne rendent pas fonctionnel un chemin réseau bloqué. La connectivité réseau et l’autorisation du plan de données restent des contrôles distincts. Prévoyez les deux lors du dépannage d’une application qui reçoit une erreur d’autorisation ou de connectivité.

## Fonctionnement en pratique

Supposons que le sous-réseau `analytics` de `vnet-data-east` ait deux comptes Storage approuvés : `streporting` et `stconfig`. La modification se limite à ce sous-réseau. Commencez par consigner les paramètres actuels des points de terminaison et des stratégies du sous-réseau, confirmer que les deux comptes Storage se trouvent dans l’environnement prévu et identifier les destinations actuelles des applications. Les modifications de l’accès réseau peuvent interrompre les charges de travail. Planifiez donc une fenêtre de maintenance et conservez la configuration précédente pour le retour arrière.

Activez le point de terminaison de service Microsoft.Storage sur le sous-réseau. Dans le portail Azure, ouvrez le réseau virtuel, choisissez Subnets, ouvrez `analytics`, puis sélectionnez Microsoft.Storage sous service endpoints. Enregistrez le sous-réseau. Créez ensuite une stratégie de point de terminaison de service avec une définition contenant les ID de ressources Storage approuvés. Associez cette stratégie à `analytics`. La séquence exacte dans le portail peut varier à mesure que l’interface évolue. Vérifiez donc la configuration obtenue du sous-réseau au lieu de vous fier uniquement à une notification de réussite de l’enregistrement.

Voici une séquence Azure CLI illustrative :

```bash
az network vnet subnet update \\
  --resource-group rg-network \\
  --vnet-name vnet-data-east \\
  --name analytics \\
  --service-endpoints Microsoft.Storage \\
  --service-endpoint-policy endpoint-policy-storage
```

La stratégie et ses définitions doivent exister avant l’association. Une définition utilise un ID de ressource, et non le nom d’affichage d’un compte. Voici un exemple d’ID de ressource :

```text
/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-data/providers/Microsoft.Storage/storageAccounts/streporting
```

L’identifiant ci-dessus est fourni à titre illustratif. Remplacez-le par les valeurs réelles de l’abonnement, du groupe de ressources et du compte du déploiement. Vérifiez que le service de la définition de stratégie est Microsoft.Storage et que chaque ID de ressource correspond à un compte approuvé. Ne copiez pas un identifiant d’exemple dans un environnement de production.

Configurez ensuite les règles d’accès réseau de chaque compte Storage afin d’accepter le réseau virtuel ou le sous-réseau selon les exigences de la conception. La stratégie de point de terminaison ne constitue pas à elle seule la règle du pare-feu de destination. Confirmez que l’identité managée de la charge de travail, ou une autre identité approuvée, dispose des autorisations de données nécessaires. Testez les lectures depuis `stconfig` et les écritures vers `streporting`, puis testez une requête contrôlée vers un compte non approuvé et confirmez que la stratégie réseau la bloque.

La vérification doit observer à la fois le chemin autorisé attendu et le chemin refusé. Contrôlez le point de terminaison du sous-réseau et l’association de la stratégie, la configuration réseau de Storage et les journaux de l’application. Si une requête vers un compte valide échoue, examinez séparément la résolution DNS, la sélection de l’itinéraire, les règles du pare-feu Storage, l’association de la stratégie et l’autorisation de l’identité. Évitez les règles d’autorisation temporaires trop larges pendant le diagnostic. Si le processus de modification approuvé en exige une, supprimez-la avant de clôturer la modification.

### Exemple de séquence de décision

1. L’exigence indique qu’un sous-réseau doit accéder à un compte Storage via le chemin du point de terminaison de service. Activez Microsoft.Storage sur ce sous-réseau.
2. L’exigence nomme une liste de comptes approuvés. Ajoutez leurs ID de ressources à la définition de stratégie du point de terminaison.
3. Le compte Storage doit accepter le sous-réseau. Configurez la règle réseau du compte en conséquence.
4. La charge de travail a toujours besoin de droits sur le plan de données. Attribuez et vérifiez son rôle de données Storage ou une autre autorisation approuvée.
5. Testez un compte autorisé et un compte non répertorié depuis le même sous-réseau.

Cette séquence rend les contrôles explicites. Une connexion fonctionnelle à un compte approuvé ne prouve pas que la destination non approuvée est bloquée. Une requête bloquée ne prouve pas à elle seule que le compte prévu est correctement autorisé.

:::predict Un sous-réseau de stockage utilise un point de terminaison de service et son NSG autorise la charge de travail, mais un test atteint des comptes au-delà des deux approuvés pour cette application. Quel contrôle supplémentaire faut-il vérifier ?
Vérifiez la stratégie Azure Storage service endpoint appliquée au sous-réseau et confirmez qu'elle ne nomme que les ressources approuvées. Le point de terminaison identifie le sous-réseau auprès du service ; il ne le limite pas à deux comptes. Testez un compte approuvé et un compte non approuvé, et consignez les deux résultats. Distinguez les preuves DNS, de routage, NSG et de stratégie de service afin de ne pas confondre un chemin fonctionnel avec l'autorisation de ressource.
:::

```oca-lab
{
  "id": "az700-storage-endpoint-policy-scope",
  "type": "branch",
  "title": "Restreindre le point de terminaison de service au stockage approuvé",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Le point de terminaison de service Azure Storage est activé dans le sous-réseau applicatif, mais un test atteint des comptes autres que les deux approuvés pour cette charge de travail. Que doit modifier le propriétaire ?",
      "choices": [
        {
          "label": "Ajouter des autorisations NSG plus larges pour les comptes approuvés et supposer qu'elles limitent la destination du service de stockage.",
          "verdict": "avoid",
          "outcome": "La modification du NSG n'exprime pas la liste de ressources Azure Storage autorisées requise.",
          "explain": "Les NSG filtrent les flux réseau. Utilisez la stratégie de point de terminaison prise en charge pour définir le périmètre des ressources, en gardant le NSG comme contrôle de flux distinct."
        },
        {
          "label": "Appliquer au sous-réseau une stratégie de point de terminaison de service qui autorise uniquement les ressources de stockage approuvées, puis tester les destinations autorisées et refusées.",
          "verdict": "best",
          "outcome": "Le service peut identifier le sous-réseau et la stratégie réduit le périmètre des ressources de stockage autorisées.",
          "explain": "Un point de terminaison de service seul ne restreint pas le sous-réseau à certains comptes. La stratégie de point de terminaison ajoute cette limite ; vérifiez les accès positifs et négatifs.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Après l'association de la stratégie, le lot approuvé échoue toujours alors que le compte sans rapport est refusé. Que faut-il vérifier avant de modifier la liste d'autorisation ?",
      "choices": [
        {
          "label": "Ajouter temporairement tous les comptes de stockage pour terminer le lot, puis revoir la stratégie plus tard.",
          "verdict": "avoid",
          "outcome": "La modification temporaire supprime la limite en cours d'analyse et risque de rester en place.",
          "explain": "N'élargissez pas l'accès pour masquer une incohérence. Gardez l'ensemble approuvé intact et vérifiez le sous-réseau source ainsi que l'association de la stratégie."
        },
        {
          "label": "Confirmer que la charge de travail utilise le sous-réseau où sont configurés le point de terminaison et la stratégie, puis vérifier les identifiants de ressources approuvés.",
          "verdict": "best",
          "outcome": "Le propriétaire peut détecter une incohérence d'emplacement ou d'identifiant sans élargir l'accès à d'autres comptes.",
          "explain": "La stratégie s'applique dans le sous-réseau et le périmètre de ressources configurés. Vérifiez le chemin source réel et les identifiants approuvés avant de modifier la liste d'autorisation."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Confondre un point de terminaison de service avec un point de terminaison privé.** L’application se connecte toujours au nom d’hôte du service et à son point de terminaison public. Choisissez Private Link lorsque l’adressage par point de terminaison privé est requis.
- **Supposer que le point de terminaison verrouille à lui seul le compte.** Configurez le pare-feu du service de destination. Le point de terminaison fournit l’identité du sous-réseau pour ce contrôle.
- **Utiliser une balise de service régionale comme liste d’autorisation de comptes.** Une balise régionale peut représenter de nombreuses adresses de service. Utilisez les définitions de ressources des stratégies de point de terminaison prises en charge pour établir une liste d’autorisation de ressources Storage.
- **Associer une stratégie au mauvais sous-réseau.** La stratégie filtre le trafic du sous-réseau qui lui est associé. Vérifiez le réseau virtuel et le sous-réseau exacts après le déploiement.
- **Supposer que l’autorisation réseau accorde l’accès aux données.** Les contrôles réseau et l’autorisation Storage sont distincts. Vérifiez les deux couches.
- **Appliquer par analogie la fonctionnalité de stratégie Storage à un autre service.** Vérifiez que le service est pris en charge par les stratégies de point de terminaison avant de baser la conception sur cette fonctionnalité.
:::

:::exam-lens Points clés de l’examen
- Reconnaître qu’un point de terminaison de service associe l’identité d’un sous-réseau au trafic vers un service Azure pris en charge.
- Distinguer le point de terminaison de service du point de terminaison privé selon l’adressage et le modèle de connexion.
- Choisir une stratégie de point de terminaison de service lorsque l’accès sortant à Azure Storage doit être limité à des ressources nommées.
- Identifier l’association au sous-réseau et le pare-feu de destination comme deux points de configuration distincts.
- Maintenir une distinction entre le filtrage réseau et l’autorisation des données basée sur l’identité.
:::

## Résumé

- Un point de terminaison de service étend l’identité d’un sous-réseau à un service Azure pris en charge via le réseau principal Azure.
- Avec un point de terminaison de service, le nom d’hôte du service et son point de terminaison public restent utilisés.
- Une stratégie de point de terminaison de service peut limiter le trafic sortant du sous-réseau à des ressources Azure Storage spécifiées.
- Configurez à la fois le côté du sous-réseau et les règles réseau du compte Storage.
- Validez une destination autorisée et une destination non répertoriée.
- L’accès réseau ne remplace pas l’autorisation des données Storage.
