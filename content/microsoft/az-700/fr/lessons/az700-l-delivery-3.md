---
id: az700-l-delivery-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-3
lang: fr
title: Configurer les routes, les origines, TLS, la mise en cache et les règles de Front Door
summary: Construisez le chemin d’une requête Front Door depuis le point de terminaison et le domaine jusqu’aux routes et aux groupes d’origines,
  puis configurez TLS, la mise en cache, l’accélération et les règles d’URL.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-overview
  title: Azure Front Door overview (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Front Door is an advanced content delivery network
  - Azure Front Door provides efficient content delivery through global
  - Terminate SSL offload at the edge and use integrated certificate management
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-endpoints
  title: Configure an Azure Front Door route (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Configure all URL path patterns that this route accepts
  - Azure Front Door determines the traffic based on exact match first
  - Specify whether HTTPS is enforced for the incoming HTTP requests
- url: https://learn.microsoft.com/en-us/azure/frontdoor/how-to-configure-origin
  title: How to configure an origin for Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Before you can create an Azure Front Door origin
  - With this value you can set primary, secondary, and backup origins
  - Assign weights to your origins to determine how traffic gets distributed
- url: https://learn.microsoft.com/en-us/azure/frontdoor/standard-premium/how-to-configure-https-custom-domain
  title: Configure HTTPS on a custom domain (Microsoft Learn)
  checked: '2026-12-17'
  expect:
  - an Azure Front Door-managed certificate
  - customer-managed certificate (BYOC)
- url: https://learn.microsoft.com/en-us/azure/frontdoor/front-door-caching
  title: Caching with Azure Front Door (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - When caching is configured on your route, the edge site
  - Static assets such as images, CSS, and JavaScript files
  - Only requests that use the GET request method are cacheable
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
Une entreprise régionale de médias déplace son portail client derrière Azure Front Door. Le ticket de changement demande un nom d’hôte global, deux origines web dans des régions distinctes, HTTPS pour les clients et une redirection depuis l’ancien nom d’hôte. Le responsable de mise en production veut également que les ressources statiques soient mises en cache à proximité des utilisateurs, tandis que les appels API continuent d’atteindre l’application. Vous devez construire le chemin de la requête, du point de terminaison au groupe d’origines, puis configurer TLS et les règles sans confondre le comportement de la périphérie avec celui de l’application.
:::

## Ce qu’il faut savoir

### La place de Front Door dans le chemin de la requête

Azure Front Door est un service mondial de distribution d’applications au niveau HTTP. Un client résout un point de terminaison Front Door et se connecte à un point de présence périphérique. Front Door évalue la requête en fonction des domaines, des routes, des règles et de la configuration des origines, puis la transmet à une origine si elle n’est pas servie depuis le cache. L’utilisateur voit le nom d’hôte public. Le backend reçoit une requête transmise par le service Front Door. Cela diffère d’un équilibreur de charge régional de couche 4, qui répartit les flux TCP ou UDP sans évaluer les chemins d’URL ni les noms d’hôte HTTP.

Considérez la configuration comme une chaîne. Un point de terminaison fournit au déploiement un nom accessible à l’échelle mondiale. Un domaine personnalisé permet au service de répondre pour un nom d’hôte contrôlé par votre organisation. Une route associe un ou plusieurs domaines et des modèles de chemin à un groupe d’origines et définit le protocole, le transfert et le comportement de mise en cache. Un jeu de règles peut modifier certaines requêtes avant ou pendant le routage. Une origine est une adresse de backend réelle. Un groupe d’origines rassemble des origines et contrôle leur sélection en fonction de leur état de santé. L’absence d’un seul maillon peut rendre un backend sain inaccessible via le nom d’hôte attendu.

Front Door n’est pas un serveur d’applications. Il ne corrige pas une réponse de l’application, ne rend pas magiquement public un backend privé et ne transforme pas un service avec état en service sans état. L’application reste responsable de l’authentification, de l’autorisation, de la gestion des sessions et des codes de réponse appropriés. Front Door peut améliorer le point d’entrée, la distribution mondiale, l’accélération et les règles à la périphérie. Séparez ces responsabilités lorsque vous dessinez l’architecture et diagnostiquez une requête en échec.

### Sélectionner le niveau selon les fonctionnalités requises

Le guide d’étude attend de vous que vous choisissiez un niveau en fonction des exigences. Comparez les fonctionnalités demandées au lieu de choisir par habitude. Standard est conçu pour les besoins courants de distribution de contenu et d’accélération d’applications. Premium ajoute des fonctionnalités de sécurité et de connectivité privée, notamment l’accès aux origines via Private Link lorsque cette fonctionnalité est prise en charge. Le niveau Premium est pertinent lorsque l’origine ne doit pas accepter d’accès public direct et que le chemin de la requête doit utiliser une connexion privée gérée. Vérifiez la prise en charge du type d’origine et de la région avant de garantir qu’une combinaison d’origines privées précise est disponible.

Le choix d’un niveau a des conséquences qui dépassent le prix. Il détermine les fonctionnalités configurables et la limite de sécurité applicable. Une origine publique peut être restreinte pour n’accepter que le trafic Front Door au moyen des contrôles de protection des origines pris en charge, mais cela n’équivaut pas à un point de terminaison privé. Private Link fournit un chemin réseau privé vers une origine prise en charge. Si la politique exige que le service n’expose aucun réseau public, documentez précisément cette exigence et choisissez une conception Premium prise en charge. Si l’origine est déjà privée derrière un équilibreur de charge interne ou un service de plateforme pris en charge, vérifiez l’intégration spécifique de l’origine avant de créer la route.

### Origines et groupes d’origines

Une origine est la destination que Front Door contacte. Selon le type d’origine pris en charge, il peut s’agir du nom d’hôte ou de l’adresse d’un service d’application, d’un point de terminaison de stockage ou d’un autre backend. Le nom d’hôte de l’origine, le nom du certificat, l’en-tête d’hôte HTTP et le nom de l’écouteur du backend ont des rôles liés, mais distincts. Pour HTTPS, le certificat présenté par l’origine doit être valide pour le nom utilisé par Front Door afin de valider la connexion au backend. L’en-tête d’hôte envoyé à l’application doit également correspondre à la manière dont celle-ci achemine les requêtes. Une incohérence peut provoquer un échec TLS, l’affichage d’un site par défaut ou une erreur de l’application, même si le DNS et la connectivité réseau fonctionnent.

Un groupe d’origines est un ensemble logique de backends. Il peut inclure des sondes d’intégrité et des paramètres d’équilibrage de charge. Les vérifications d’intégrité aident Front Door à éviter d’envoyer de nouvelles requêtes à une origine non saine. Elles ne prouvent pas que chaque transaction client fonctionne. Une sonde qui demande `/health` peut réussir alors qu’une route de paiement dépendant d’une base de données échoue. Choisissez un chemin léger qui reflète un état de disponibilité pertinent, sans qu’une défaillance passagère d’une dépendance exclue toutes les origines. Configurez délibérément le protocole, le chemin, l’intervalle et la réponse attendue de la sonde, puis observez les journaux du backend pendant un test contrôlé.

Les priorités et les pondérations répondent à des besoins de distribution différents. La priorité indique l’ordre de basculement. La pondération influe sur la distribution du trafic entre les origines éligibles de même priorité. Si deux origines doivent partager la charge normale, attribuez-leur la priorité prévue et des pondérations relatives appropriées. Si l’une est en attente, définissez une préférence inférieure au moyen de la configuration de priorité prise en charge. L’état de santé fait toujours partie des critères d’éligibilité. Ne comptez pas sur la pondération pour envoyer du trafic à une origine primaire non saine.

### Les routes mettent en correspondance les requêtes

Une route associe un domaine à des modèles de chemin et à un groupe d’origines. Une requête doit correspondre au domaine configuré et au comportement des chemins pour être transférée comme prévu. Une route pour `/images/*` peut diriger les requêtes d’images vers un groupe d’origines de stockage, tandis que `/api/*` peut cibler le groupe de l’application. L’ordre des routes et les modèles qui se chevauchent doivent être examinés, car une correspondance générale peut intercepter les requêtes destinées à un comportement plus précis. Testez des URL représentatives, notamment le chemin racine, un chemin imbriqué, des chaînes de requête et un chemin inconnu.

Une route contrôle également le traitement du protocole. Décidez si les requêtes HTTP sont redirigées vers HTTPS ou acceptées, puis définissez le protocole de transfert vers l’origine. La terminaison HTTPS à la périphérie chiffre la connexion entre le client et Front Door. TLS de bout en bout chiffre également la connexion entre Front Door et l’origine. Pour les identifiants client ou les données sensibles, activez HTTPS sur les deux segments. La terminaison TLS à la périphérie ne signifie pas que la connexion au backend est automatiquement chiffrée.

Les domaines personnalisés nécessitent une preuve de contrôle et une configuration DNS. L’enregistrement DNS public dirige le nom personnalisé vers le point de terminaison Front Door selon la méthode d’enregistrement prise en charge. Le domaine doit être associé au point de terminaison et à la route concernés. Le provisionnement du certificat et la validation du domaine ont leur propre état. Une modification DNS peut mettre du temps à se propager dans les caches. Vérifiez donc l’enregistrement faisant autorité et l’état du domaine Front Door au lieu de modifier sans cesse des paramètres de route sans rapport.

### Règles, mise en cache et accélération

Un jeu de règles traite les transformations des requêtes ou des réponses selon des conditions. Il peut notamment servir à rediriger, réécrire des URL, modifier des en-têtes et changer sélectivement le comportement de routage. Une redirection demande au client d’envoyer une nouvelle requête à une autre URL. Une réécriture modifie l’URL utilisée pour le routage vers l’origine, tout en conservant l’URL visible par le client. Choisissez entre les deux selon que le navigateur doit afficher et demander la nouvelle adresse. Une redirection peut affecter les favoris et les caches du client. Une réécriture est utile lorsque le chemin du backend diffère du chemin public.

La mise en cache convient lorsqu’une réponse peut être réutilisée sans risque pour les requêtes ultérieures. Les images statiques, les scripts versionnés et les téléchargements publics en sont des exemples courants. Les réponses personnalisées liées à un compte et les données transactionnelles qui changent rapidement ne devraient généralement pas être mises en cache sans clé de cache et stratégie de réponse soigneusement conçues. Le comportement du cache dépend des en-têtes de réponse de l’origine et des paramètres de route. Un résultat issu du cache peut masquer un problème de déploiement ou de configuration de l’origine pendant un test. Utilisez un objet de test unique ou une purge contrôlée pour valider une réponse modifiée, et ne supposez jamais qu’une réponse réussie de la périphérie prouve qu’une nouvelle récupération depuis l’origine a eu lieu.

L’accélération du trafic réduit la distance ou le coût réseau entre un utilisateur et l’application grâce au réseau mondial de la périphérie. Elle ne réduit pas le temps de traitement propre à l’application et ne corrige pas une requête lente à la base de données. Mesurez le chemin complet, notamment le DNS du client, la réponse de la périphérie, le temps de l’origine et les dépendances de l’application. Ne présentez pas l’accélération comme une garantie de latence réduite pour chaque utilisateur ou chaque requête.

### Comparer les décisions

| Exigence | Choix de configuration | Raison |
| --- | --- | --- |
| Un point d’entrée public pour l’application dans plusieurs régions | Point de terminaison Front Door avec une route | Point d’entrée HTTP mondial et sélection de l’origine |
| Le chemin d’URL envoie les requêtes à différents backends | Routes distinctes ou comportement défini par des règles | Front Door peut évaluer les propriétés des requêtes HTTP |
| L’adresse du navigateur doit changer vers une URL de remplacement | Règle de redirection | Le client reçoit une réponse de redirection |
| Le chemin du backend change tandis que l’URL publique reste identique | Règle de réécriture | Le client continue d’utiliser l’URL d’origine |
| L’origine ne doit pas exposer d’accès public entrant | Origine Private Link Premium prise en charge | Utilise une connexion privée pour les types d’origine pris en charge |
| Un script public immuable peut être réutilisé | Mise en cache de la route configurée pour ce contenu | Les requêtes répétées peuvent être servies à la périphérie |
| Réponse d’API propre à un client | Désactiver ou contrôler strictement la mise en cache | Évite de servir la réponse d’un utilisateur à un autre |

## Fonctionnement en pratique

Supposons que `portal.contoso.example` serve l’interface client. L’application dispose de deux origines, `portal-east.azurewebsites.net` et `portal-west.azurewebsites.net`. Une origine de stockage sert les ressources versionnées sous `/assets/`. La route publique envoie `/assets/*` à un groupe d’origines de stockage et les autres chemins au groupe d’origines de l’application. Les deux origines de l’application utilisent HTTPS. L’origine est est principale et l’origine ouest est prévue pour le basculement.

Commencez par créer le profil Front Door au niveau répondant aux exigences de sécurité des origines et de distribution. Créez un point de terminaison, puis définissez les deux groupes d’origines. Ajoutez chaque origine de l’application avec le nom d’hôte d’origine et l’en-tête d’hôte du backend corrects. Définissez HTTPS comme protocole de l’origine et validez le nom du certificat. Configurez les priorités des origines est et ouest pour représenter le comportement principal et de basculement. N’ajoutez un chemin de sonde d’intégrité tel que `/ready` qu’après confirmation de l’équipe applicative qu’il reflète la disponibilité pour le trafic client.

Ajoutez ensuite le domaine personnalisé. Effectuez la validation du domaine demandée par le service, créez l’enregistrement DNS à l’aide de la valeur du point de terminaison, puis attendez que le domaine soit accepté. Associez le domaine à la route appropriée. N’utilisez pas une bascule DNS en production comme premier test. Effectuez un test avec le point de terminaison généré ou un nom d’hôte de préproduction, examinez l’état du domaine et de la route Front Door, puis demandez à un client d’appeler le chemin racine et un chemin d’API imbriqué.

Créez un comportement de route sous forme de correspondance facile à examiner. La route de l’application inclut le domaine personnalisé, le groupe d’origines de l’application et les modèles de chemin prévus. La route des ressources inclut `/assets/*`, le groupe d’origines de stockage et un comportement de mise en cache adapté aux fichiers versionnés immuables. Activez la redirection HTTPS si les requêtes HTTP doivent toujours passer à l’URL sécurisée. Créez un jeu de règles distinct pour la redirection de l’ancien nom d’hôte et vérifiez que l’URL cible est absolue et utilise HTTPS.

Une séquence de validation utile consiste à examiner les en-têtes de réponse, l’état et les journaux du backend, plutôt qu’à se fier au simple affichage ponctuel d’une page :

```text
curl -I https://portal.contoso.example/
curl -I https://portal.contoso.example/api/status
curl -I https://portal.contoso.example/assets/app.8f31.js
```

La première réponse devrait atteindre la route de l’application. La réponse de l’API ne devrait pas être mise en cache de façon inattendue. Selon le comportement de mise en cache configuré et la réponse, les en-têtes liés au cache peuvent apparaître sur la ressource versionnée après plusieurs requêtes. Dans les journaux de l’application, vérifiez l’hôte et le chemin transférés. Dans la surveillance Front Door, comparez l’état de santé des origines et les résultats des requêtes. Si l’origine renvoie une erreur de certificat, vérifiez le nom d’hôte de l’origine, le sujet du certificat TLS et l’en-tête d’hôte du backend. Si le trafic atteint la mauvaise origine, examinez la correspondance des routes et la priorité du groupe d’origines avant de modifier le DNS.

Testez séparément la redirection de l’ancien nom d’hôte. Une redirection permanente peut être mémorisée par les navigateurs. Commencez donc avec un domaine de test temporaire ou utilisez un client qui ne conserve pas l’état de redirection. Vérifiez la valeur `Location`, puis confirmez la route de destination. Si une réécriture est utilisée, vérifiez que l’adresse du navigateur reste inchangée et que l’origine reçoit le chemin réécrit attendu par l’application.

:::predict Une route du portail multimédia sert `/assets/*` depuis un groupe d’origines de stockage et `/api/*` depuis deux origines applicatives régionales. Après un déploiement, les utilisateurs signalent des ressources obsolètes tandis que les réponses API restent actuelles. Que faut-il examiner d’abord ?
Examinez le comportement de cache de la route des ressources et les en-têtes de réponse de la ressource versionnée exacte, puis déterminez si le test reçoit un résultat du cache de périphérie. Front Door peut servir une réponse mise en cache sans nouvelle récupération auprès de l’origine ; une réponse réussie ne prouve donc pas que l’origine de stockage possède le nouvel objet. Comparez une ressource versionnée unique ou utilisez la procédure contrôlée de purge du cache de l’équipe, et confirmez que la route envoie `/assets/*` au groupe d’origines de stockage prévu. Vérifiez séparément le comportement API, car ces réponses ne doivent pas hériter des hypothèses de cache des ressources statiques. Si l’origine renvoie elle-même un contenu obsolète lors d’une vérification directe contrôlée, examinez le déploiement. Si seule la réponse de périphérie est obsolète, examinez les paramètres de cache et de route avant de modifier les priorités d’origine ou DNS.
:::
```oca-lab
{
  "id": "az700-delivery3-frontdoor-cache-v1",
  "type": "branch",
  "title": "Tracer une réponse de ressource obsolète",
  "start": "asset",
  "nodes": {
    "asset": {
      "prompt": "Après le déploiement du portail, `/assets/app.js` semble ancien au point de terminaison Front Door. L’origine de stockage possède une nouvelle compilation. Que doit examiner l’ingénieur en premier ?",
      "choices": [
        {
          "label": "Modifier la priorité de l’origine avant d’examiner la route de la ressource.",
          "verdict": "avoid",
          "outcome": "La préférence de basculement est modifiée sans preuve d’un problème de santé de l’origine.",
          "explain": "Le symptôme concerne le contenu de ressource mis en cache, pas l’admissibilité de l’origine."
        },
        {
          "label": "Vérifier le comportement du cache de la route, les en-têtes de réponse et si le test reçoit un résultat du cache de périphérie.",
          "verdict": "best",
          "outcome": "L’équipe peut distinguer la livraison depuis le cache d’un problème de déploiement de l’origine.",
          "explain": "Un résultat du cache peut renvoyer du contenu sans nouvelle récupération auprès de l’origine.",
          "next": "api"
        }
      ]
    },
    "api": {
      "prompt": "La même version fournit des réponses API actuelles. Comment vérifier la route API pendant l’examen du cache des ressources ?",
      "choices": [
        {
          "label": "Tester un chemin API et examiner séparément sa route, ses en-têtes de réponse et les journaux backend.",
          "verdict": "best",
          "outcome": "Le routage API est vérifié sans supposer qu’il utilise le cache des ressources statiques.",
          "explain": "Des routes et sémantiques de réponse différentes peuvent avoir des paramètres de cache distincts."
        },
        {
          "label": "Supposer que la réponse API prouve que la requête de ressource a récupéré le stockage récemment.",
          "verdict": "avoid",
          "outcome": "Les éléments d’une route sont appliqués à une autre route.",
          "explain": "Les chemins de ressource et d’API utilisent des routes et comportements de cache différents."
        }
      ]
    }
  }
}
```

:::warning Erreurs fréquentes
- Traiter Front Door comme un équilibreur de charge de couche 4. Utilisez-le pour le routage au niveau HTTP et utilisez un service de couche 4 lorsque l’exigence concerne la répartition brute du trafic TCP ou UDP.
- Choisir un niveau avant d’avoir défini par écrit la sécurité requise pour l’origine. Vérifiez si Private Link est obligatoire et si le type d’origine choisi est pris en charge.
- Définir un nom d’hôte d’origine tout en conservant un en-tête d’hôte incohérent pour l’application. Vérifiez séparément la validation du nom TLS et le routage de l’hôte virtuel de l’application.
- Utiliser une sonde d’intégrité superficielle qui confirme l’existence du processus alors que l’application ne peut pas traiter les requêtes. Choisissez et testez un point de terminaison de disponibilité avec le responsable de l’application.
- Mettre en cache des réponses personnalisées ou transactionnelles. Déterminez si une réponse peut être mise en cache selon sa sémantique et vérifiez les en-têtes et le comportement de la clé de cache.
- Confondre redirection et réécriture. Une redirection modifie la destination de la requête du client. Une réécriture modifie ce que Front Door envoie à l’origine.
:::

:::exam-lens Points clés pour l’examen
- Associez les exigences de distribution HTTP mondiale à Front Door et distinguez-le de l’équilibrage régional de couche 4.
- Choisissez un niveau selon les fonctionnalités de sécurité et de distribution requises, notamment la connectivité privée aux origines prise en charge.
- Suivez séparément le point de terminaison, le domaine personnalisé, la route, le groupe d’origines et l’origine comme objets de configuration.
- Choisissez le comportement de l’intégrité, de la priorité et de la pondération des origines pour répondre aux besoins de distribution normale et de basculement.
- Distinguez TLS à la périphérie de TLS de bout en bout et choisissez entre redirection et réécriture selon le comportement visible par le client.
- Déterminez quelles réponses peuvent être mises en cache et sachez que l’accélération ne corrige pas un traitement lent de l’application.
:::

## Résumé

- Front Door assure la distribution mondiale d’applications HTTP via des points de terminaison, des domaines, des routes, des groupes d’origines et des origines.
- Les routes mettent les requêtes en correspondance et sélectionnent les groupes d’origines. Les groupes d’origines définissent l’intégrité des backends et leur mode de sélection.
- La priorité représente la préférence de basculement, tandis que la pondération contrôle la répartition relative entre les origines éligibles.
- HTTPS entre le client et la périphérie ne chiffre pas à lui seul la connexion entre la périphérie et l’origine.
- Les redirections changent la destination du client, tandis que les réécritures modifient le chemin de la requête vers l’origine.
- Mettez uniquement en cache le contenu dont la réutilisation est sans risque pour les utilisateurs et la sémantique des réponses de l’application.
