---
id: az700-l-delivery-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-2
lang: fr
title: Configurer TLS et le comportement de réécriture d’Application Gateway
summary: Choisissez où le TLS prend fin, préservez le chiffrement sécurisé du backend lorsque nécessaire et appliquez les règles de réécriture
  au bon moment du traitement des requêtes.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/application-gateway/configuration-http-settings
  title: Azure Application Gateway HTTP settings configuration (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - for layer 7 proxy configurations that support HTTP and HTTPS protocols
  - for layer 4 proxy (preview) configurations that support TLS
  - host name application gateway allows for the connection
  - pick host name from backend address
- url: https://learn.microsoft.com/en-us/azure/application-gateway/rewrite-http-headers-url
  title: Rewrite HTTP headers and URL on your application gateway (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - add, remove, or update HTTP request and response headers
  - rewrite the host name, path, and query string of the request URL
  - routing rule can have only one rewrite associated with it
  - application gateway evaluates the contents of the http(s) requests and responses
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
Un portail de santé a transféré son point de terminaison TLS public vers Application Gateway. Un contrôle de conformité révèle que le trafic entre la passerelle et le service de dossiers médicaux utilise encore HTTP. Une application héritée doit également ajouter un en-tête de réponse et faire correspondre un ancien chemin d’URL à une nouvelle route. L’ingénieur réseau doit corriger la sécurité du transport tout en limitant les réécritures afin d’éviter de modifier des requêtes sans rapport.
:::

## Ce qu’il faut savoir

### Le TLS se configure de part et d’autre de la passerelle

Un écouteur HTTPS accepte le trafic client chiffré et utilise un certificat pour mettre fin au TLS sur Application Gateway. Cette terminaison permet à la passerelle d’inspecter les attributs des requêtes HTTP afin de prendre des décisions de routage et de stratégie. La connexion au backend se configure séparément dans les paramètres du backend. Si le backend utilise également HTTPS, le chiffrement se poursuit entre la passerelle et le serveur. Il s’agit d’un TLS de bout en bout composé de deux sessions TLS distinctes, et non d’une négociation de protocole ininterrompue entre le client et le backend.

Le certificat de l’écouteur doit correspondre au nom d’hôte public et être valide pour établir la confiance des clients. Pour le HTTPS du backend, Application Gateway doit pouvoir établir et valider la connexion au backend conformément à sa configuration et aux exigences de la plateforme. La gestion des noms d’hôte est importante, car le backend peut sélectionner un site en fonction du SNI TLS ou de l’en-tête HTTP Host. Définissez délibérément le nom d’hôte du backend lorsque l’adresse du pool est une adresse IP ou un nom interne différent de celui du site public. Ne contournez pas une incompatibilité de certificat en désactivant la validation sans conception de sécurité approuvée.

Les paramètres HTTP définissent également le port du backend, le délai d’expiration des requêtes, l’affinité, le drainage des connexions et d’autres comportements de connexion. Le port frontal et le port du backend n’ont pas besoin d’être identiques. Par exemple, un écouteur public peut accepter les connexions sur 443 et se connecter à un backend sur 8443, si le service et les règles de sécurité réseau le permettent. Documentez séparément les deux segments pour éviter de supposer que le TLS de l’écouteur chiffre automatiquement le trafic du backend.

### Les ensembles de réécriture modifient les données HTTP

Les règles de réécriture peuvent ajouter, supprimer ou mettre à jour des en-têtes de requête et de réponse, ainsi que réécrire les valeurs du chemin d’URL ou de la chaîne de requête. Un ensemble de règles de réécriture est associé à une règle de routage. Les conditions inspectent les données de requête ou de réponse et déterminent si une action doit être exécutée. Cette fonction est utile pour ajouter un en-tête de corrélation, supprimer un en-tête identifiant le serveur ou faire correspondre un ancien chemin à une route du backend sans modifier l’URL visible par le client.

Il ne faut pas confondre les réécritures et les redirections. Une réécriture modifie ce qu’Application Gateway transmet dans le flux de la requête. Une redirection renvoie une réponse qui indique au client d’envoyer une nouvelle requête à une autre URL. Cela a des effets sur la barre d’adresse du navigateur, les caches, les liens relatifs et le comportement de l’application. Les expressions et conditions de réécriture d’URL doivent être testées avec des chemins encodés, des chaînes de requête et des en-têtes qui peuvent être absents. Évitez les modèles trop généraux qui réécrivent involontairement les fichiers statiques ou les contrôles d’intégrité.

L’ordre des opérations influe sur le résultat. Une condition doit évaluer la valeur d’origine ou la valeur courante voulue, et le backend de destination doit accepter le chemin réécrit. Une réécriture d’en-tête de réponse ne peut pas corriger une négociation TLS avec le backend, car elle intervient après la réception d’une réponse du backend. De même, une réécriture d’URL ne modifie pas la résolution DNS et ne crée pas de point de terminaison. Associez chaque transformation à une règle de routage précise et utilisez une matrice de tests pour les requêtes correspondantes et non correspondantes.

### Comparer les actions TLS et URL

| Exigence | Configuration | Effet |
| --- | --- | --- |
| Chiffrer le trafic entre le navigateur et la passerelle | Écouteur HTTPS avec certificat | Le TLS prend fin sur la passerelle |
| Chiffrer le trafic entre la passerelle et le backend | Paramètre HTTPS du backend | Une connexion TLS distincte protège le segment vers le backend |
| Le site du backend exige un nom d’hôte précis | Comportement du nom d’hôte du backend | Aligne l’identité de la connexion sur la gestion du nom d’hôte par l’application |
| Modifier un en-tête avant le transfert | Réécriture d’en-tête de requête | Le backend reçoit l’en-tête modifié |
| Modifier un en-tête envoyé au client | Réécriture d’en-tête de réponse | Le client voit l’en-tête de réponse modifié |
| Modifier l’URL du backend sans navigation du navigateur | Réécriture d’URL | La passerelle transmet un chemin ou une requête modifiés |
| Envoyer le navigateur vers une autre URL | Action de redirection | Le client envoie une nouvelle requête à la destination |

## Fonctionnement en pratique

L’écouteur du portail accepte le HTTPS pour `records.fabrikam.example` sur le port 443. Le certificat est associé à l’écouteur. Le service backend écoute en HTTPS sur le port 8443 et présente un certificat pour `records.internal.fabrikam.example`. L’opérateur configure le HTTPS du backend sur le port 8443 et définit le comportement du nom d’hôte du backend avec le nom interne attendu par ce service. Le groupe de sécurité réseau autorise le sous-réseau de la passerelle à accéder au port 8443, et la sonde utilise le même protocole et les mêmes exigences de nom d’hôte.

La passerelle n’est pas considérée comme saine simplement parce que la machine virtuelle répond au ping. L’ingénieur valide la chaîne de certificats et le nom du backend, vérifie la valeur de l’hôte configurée et confirme que la sonde d’intégrité atteint le point de terminaison de disponibilité attendu. Si le service utilise une autorité de certification privée, l’équipe suit la configuration de confiance prise en charge pour la génération et le SKU de sa passerelle. Elle ne revient pas silencieusement à HTTP en clair pour faire passer la sonde au vert.

L’application héritée reçoit `/member/records/v1?id=42` de la part d’anciens clients, mais le backend sert désormais `/records?id=42`. Une condition de réécriture d’URL correspond à l’ancien préfixe de chemin et ne modifie que le composant du chemin. La chaîne de requête est conservée. La règle de routage reste associée au même pool de backends et au même paramètre de backend. L’ingénieur teste l’ancien chemin, un chemin moderne, une chaîne de requête avec plusieurs paramètres et une requête sans le paramètre facultatif.

Un en-tête de réponse supplémentaire est ajouté pour prendre en charge un système de surveillance en aval. La règle vérifie le code d’état de la réponse ou une autre condition pertinente avant de définir l’en-tête. L’équipe vérifie que l’action n’écrase pas involontairement un en-tête de sécurité existant. Selon la sémantique HTTP, les noms d’en-tête ne sont pas sensibles à la casse, mais la règle configurée doit malgré tout utiliser une orthographe cohérente pour faciliter la revue. L’éditeur d’ensembles de règles de réécriture du portail présente les conditions et les actions. Les modèles de déploiement peuvent encoder les mêmes relations entre ressources pour permettre des déploiements reproductibles.

La matrice de validation comprend une négociation TLS externe, l’inspection du nom d’hôte et de la date d’expiration du certificat, l’état de la sonde du backend, une réécriture correspondante, une requête non correspondante et le chemin final du backend dans le journal d’accès de l’application. Pendant le déploiement, un nom d’hôte canari utilise le nouvel ensemble de règles. Si une réécriture envoie du trafic valide vers une route inexistante, retirez l’association de la réécriture ou rétablissez l’ensemble précédent tout en conservant l’écouteur et le pool de backends. Le retour arrière se limite ainsi au comportement modifié.

:::predict L’écouteur `records.fabrikam.example` termine le TLS client, mais les requêtes vers le service des dossiers échouent depuis que la connexion passerelle-backend est passée au HTTPS sur le port 8443. Le certificat backend porte le nom `records.internal.fabrikam.example`. Quelles vérifications permettent de distinguer un problème d’identité TLS d’un problème de réécriture ?
Examinez d’abord les éléments TLS backend : vérifiez que le paramètre backend utilise HTTPS sur 8443, que le comportement du nom d’hôte configuré correspond au certificat et aux attentes du service et que la sonde utilise le nom d’hôte et le chemin de disponibilité requis. Confirmez que le sous-réseau de la passerelle peut joindre ce port. Examinez ensuite le journal applicatif pour le chemin backend et comparez une requête héritée avec une requête qui ne correspond pas à la condition. Une réécriture ne touche que les requêtes qui satisfont sa condition, et une action sur l’en-tête de réponse ne peut corriger une négociation échouée avant toute réponse backend. Préservez la chaîne de requête si la règle ne change que le chemin. Cette séquence établit si l’échec survient lors de la connexion backend ou après l’arrivée de la requête à l’application.
:::

:::warning Pièges fréquents
- Supposer qu’un écouteur HTTPS chiffre automatiquement le segment entre la passerelle et le backend.
- Configurer le HTTPS du backend sans faire correspondre le nom d’hôte, le certificat, le port et les exigences de la sonde.
- Utiliser une réécriture d’URL alors que l’exigence est de faire naviguer le client vers une nouvelle adresse.
- Modifier un en-tête de réponse pour corriger une défaillance qui survient avant qu’une réponse du backend existe.
- Réécrire un modèle de chemin trop général qui englobe également les contrôles d’intégrité ou les ressources statiques.
- Oublier de conserver ou de transformer intentionnellement les paramètres de requête lors d’une réécriture d’URL.
:::

:::exam-lens Points clés pour l’examen
- Traitez le TLS de l’écouteur et celui du backend comme des décisions de configuration indépendantes.
- Faites correspondre le comportement du nom d’hôte et du port du backend au certificat et à l’application du backend.
- Distinguez une réécriture d’URL interne d’une redirection visible par le client.
- Identifiez les cas d’utilisation et les conditions des réécritures d’en-têtes de requête et de réponse.
- Validez les réécritures avec du trafic correspondant et non correspondant.
:::

## Résumé

- Un écouteur HTTPS met fin à la session TLS du client sur Application Gateway.
- Les paramètres HTTPS du backend créent une connexion chiffrée distincte entre la passerelle et le serveur.
- Le nom d’hôte, le certificat, le port et les paramètres de sonde doivent être cohérents pour que les backends TLS soient sains.
- Les ensembles de réécriture peuvent modifier les en-têtes et les composants d’URL au sein d’une règle de routage.
- Les redirections demandent au client d’envoyer une nouvelle requête. Les réécritures ne le font pas.
- Des conditions ciblées et une matrice de tests précise réduisent les transformations involontaires.
