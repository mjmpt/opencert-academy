---
id: az700-l-private-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: fr
title: Publier un service avec Azure Private Link service
summary: Créer un Private Link service côté fournisseur derrière un Standard Load Balancer, gérer les approbations et planifier la connexion du
  point de terminaison côté consommateur.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-service-overview
  title: What is Azure Private Link service? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link service is the reference to your own service
  - Your service that is running behind Azure Standard Load Balancer
  - Consumers to your service can access it privately from their own VNets
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
Une plateforme financière expose une API de rapports utilisée par des applications dans plusieurs abonnements Azure. L’équipe de service publie actuellement un point de terminaison public et partage des clés d’accès avec chaque consommateur. L’équipe de sécurité veut que chaque consommateur se connecte par son propre réseau virtuel et que le fournisseur approuve chaque connexion. Vous devez concevoir le côté fournisseur avec Azure Private Link service et expliquer le processus de connexion du point de terminaison privé côté consommateur.
:::

## Ce qu’il faut savoir

### Rôles du consommateur et du fournisseur

Azure Private Link fournit une connectivité privée entre un réseau virtuel consommateur et un service pris en charge. Un point de terminaison privé est une interface réseau dans le réseau virtuel du consommateur, dotée d’une adresse IP privée. Il représente le service auprès des clients de ce réseau. Le consommateur initie la connexion. Le fournisseur ne reçoit pas de route générale vers le réseau du consommateur, et la connexion circule dans un seul sens, du consommateur vers le service.

Pour les services de la plateforme Azure, le consommateur sélectionne une ressource prise en charge et un sous-ressource cible lors de la création du point de terminaison. Pour un service appartenant à votre organisation ou à un partenaire, le fournisseur peut publier un Private Link service derrière un Standard Load Balancer. Les consommateurs créent des points de terminaison privés à l’aide de l’ID de ressource du service ou de son alias. Ce modèle permet à différents réseaux consommateurs d’accéder au fournisseur sans apparier chaque VNet consommateur ni exposer l’application comme un service public.

Un Private Link service n’est pas la même ressource qu’un point de terminaison privé. Le fournisseur crée le service et contrôle l’acceptation des connexions. Le consommateur crée le point de terminaison et contrôle son emplacement dans le sous-réseau local ainsi que son intégration DNS. Gardez ces responsabilités distinctes dans les diagrammes et les procédures. Le fournisseur doit communiquer l’alias ou l’URI de ressource par un canal distinct et définir les personnes habilitées à approuver les demandes. Le consommateur doit confirmer l’authenticité de la cible avant de demander l’accès.

### Créer le service côté fournisseur

L’architecture standard côté fournisseur place l’application derrière un Azure Standard Load Balancer. Le Private Link service référence une configuration IP frontend de cet équilibreur de charge et utilise une configuration d’adresse IP NAT provenant d’un sous-réseau du fournisseur. Le trafic des consommateurs apparaît au service comme provenant du pool d’adresses NAT. L’application doit donc traiter ces adresses source comme celles du chemin Private Link service et ne pas supposer que l’adresse d’origine du client est visible sur le backend.

Planifiez la capacité du sous-réseau NAT et la propriété des adresses avant de créer le service. Microsoft recommande de rendre disponibles au moins huit adresses IP NAT dans le sous-réseau pour un déploiement standard. Les adresses NAT ne sont pas celles des points de terminaison des consommateurs. Elles sont utilisées côté fournisseur pour le trafic traduit. Évitez les chevauchements et ne les réutilisez pas sans précaution dans d’autres conceptions. Si le service est déployé sur plusieurs configurations frontend ou connaît un volume élevé de connexions, évaluez les exigences documentées en matière de mise à l’échelle et de sous-réseau pour la topologie réelle.

Une fois le service créé, Azure génère un alias globalement unique. Communiquez cet alias ou l’URI de ressource aux consommateurs approuvés. Configurez soigneusement les autorisations de visibilité et d’approbation automatique. Un service peut autoriser certains abonnements à le voir ou à en faire la demande, tandis que l’approbation détermine si une connexion demandée devient utilisable. L’approbation manuelle est utile lorsqu’il faut examiner chaque client. L’approbation automatique peut réduire la charge opérationnelle pour un ensemble d’abonnements de confiance, mais elle doit être limitée aux identités prévues.

Le fournisseur peut examiner les connexions de points de terminaison privés entrantes, puis les approuver ou les rejeter. Un point de terminaison à l’état en attente ou rejeté ne peut pas transporter le trafic applicatif. L’approbation ne remplace pas l’autorisation de l’application. Une fois la connexion établie, l’application doit toujours effectuer ses propres contrôles d’identité, de jetons, de certificats ou d’autres contrôles. L’emplacement sur un réseau privé ne prouve pas qu’un appelant doit accéder aux données financières.

### Planifier le point de terminaison côté consommateur

Avant le déploiement, sélectionnez le VNet et le sous-réseau qui hébergeront l’interface réseau du point de terminaison. Le point de terminaison doit se trouver dans la même région et le même abonnement que son VNet. Vérifiez les stratégies du sous-réseau et la capacité d’adressage. Chaque point de terminaison utilise une adresse privée de ce sous-réseau pendant son cycle de vie. Le service cible peut exposer plusieurs sous-ressources, par exemple un point de terminaison vers un service de stockage particulier. La sélection d’une mauvaise sous-ressource peut créer une interface réseau valide qui n’atteint pas le composant d’application prévu.

Le consommateur fournit un ID de ressource ou un alias, une sous-ressource cible, une méthode de connexion et, facultativement, un message de demande. Si le consommateur n’a pas les droits nécessaires pour approuver la connexion côté fournisseur, utilisez le processus d’approbation manuelle et indiquez dans le message l’environnement, la charge de travail et une référence de contact. Vérifiez l’état de la connexion obtenue. Seule une connexion approuvée peut être utilisée pour envoyer du trafic.

Un point de terminaison privé est accessible depuis son VNet, depuis les VNets correctement appariés et depuis les environnements locaux connectés par VPN ou ExpressRoute. Le routage réseau et le DNS doivent tous deux fonctionner. Une adresse privée ne garantit pas à elle seule que le client résoudra le nom d’hôte du service vers cette adresse. La configuration DNS est traitée dans la leçon complémentaire, mais elle doit faire partie de la conception du point de terminaison dès le départ.

### Comparer les modèles de service endpoint et de Private Link service

| Conception | Configuration côté fournisseur | Configuration côté consommateur | Résultat réseau |
| --- | --- | --- | --- |
| Accès privé à Azure PaaS | Ressource Azure prise en charge | Point de terminaison privé vers la ressource et la sous-ressource | Interface à IP privée dans le VNet consommateur |
| Service partagé de l’organisation | Standard Load Balancer et Private Link service | Point de terminaison privé utilisant un alias ou un ID de ressource | Chemin privé du consommateur vers le service fournisseur |
| Service endpoint | Service endpoint activé sur le sous-réseau et pare-feu du service mis à jour | Pas d’interface réseau de point de terminaison ni d’approbation du fournisseur | L’identité du VNet atteint le point de terminaison public du service par le réseau Azure |
| Appairage de VNet | Espaces d’adressage des VNet et stratégies d’appairage | Relation d’appairage dans les deux réseaux | Connectivité réseau entre les VNet appariés |

Utilisez un Private Link service lorsqu’un fournisseur doit exposer son propre service de manière privée à de nombreux VNet consommateurs avec des connexions indépendantes. Utilisez des service endpoints lorsque le besoin concerne l’accès à un service Azure pris en charge, contrôlé par l’identité du sous-réseau, sans nécessiter de point de terminaison à IP privée. Utilisez l’appairage lorsque vous souhaitez une connectivité entre réseaux avec un accès routé étendu. Ces modèles répondent à des besoins différents de confiance et de routage.

## Fonctionnement en pratique

Le fournisseur financier dispose de `vnet-provider` et d’une application derrière le Standard Load Balancer `slb-reporting`. L’application écoute sur le port backend de l’équilibreur de charge. Le fournisseur crée un Private Link service à partir du frontend voulu de l’équilibreur de charge et d’un sous-réseau NAT dédié. L’équipe alloue suffisamment d’adresses NAT, confirme qu’elles ne chevauchent pas les routes du fournisseur et configure le service pour exiger une approbation manuelle pour les nouveaux clients.

Le propriétaire du service copie l’alias généré dans le ticket d’intégration du consommateur. L’ingénieur du consommateur vérifie l’alias par le canal approuvé du fournisseur, crée un point de terminaison privé dans `vnet-finance-app`, sélectionne la sous-ressource cible documentée et fournit un message de demande tel que `finance-prod reporting API change 1842`. Le fournisseur vérifie l’abonnement, le demandeur et l’environnement prévu avant d’approuver la demande. Les deux équipes attendent que l’état de la connexion passe à approuvé et que le provisionnement du point de terminaison soit terminé.

Le fournisseur valide la santé du backend et l’autorisation de l’application. Le consommateur valide la résolution de noms et accède à l’API en utilisant son nom d’hôte de service habituel. Il ne remplace pas ce nom d’hôte par une adresse IP codée en dur, car cela contournerait le basculement fondé sur le DNS et le comportement de validation du nom de certificat. Le test du consommateur doit provenir du VNet ou d’un réseau connecté pouvant acheminer le trafic vers le point de terminaison privé.

Un bon dossier de réception contient l’ID de ressource du point de terminaison, la ressource cible, la sous-ressource, l’adresse IP privée, le résultat DNS, l’état d’approbation, la plage NAT du fournisseur et une requête authentifiée réussie vers l’application. Il contient également un test négatif montrant qu’un point de terminaison non approuvé ne peut pas se connecter. Le fournisseur surveille les demandes de connexion et rejette celles qui sont anciennes ou non reconnues. Lorsqu’un consommateur est décommissionné, les deux équipes coordonnent la suppression du point de terminaison et le nettoyage de la connexion.

Voici un schéma réseau simple :

```text
Application consommatrice -> IP de point de terminaison privé consommateur -> infrastructure Private Link
             -> IP NAT du fournisseur -> Standard Load Balancer -> instances du service
```

Les flèches indiquent le sens de la connexion. Elles ne signifient pas que le fournisseur peut initier une session vers le VNet du consommateur. Si un responsable de la sécurité demande l’adresse source d’origine du consommateur sur le backend, expliquez le comportement NAT côté fournisseur et utilisez l’identité de l’application ou un signal d’identité client pris en charge séparément pour l’attribution.

:::predict Un point de terminaison privé consommateur a une IP privée et le client résout le nom du service vers celle-ci, mais l'état de connexion fournisseur reste Pending. L'équipe applicative doit-elle d'abord dépanner l'écouteur du service ?
Vérifiez d'abord avec les deux propriétaires l'approbation côté fournisseur et le provisionnement du point de terminaison. Une approbation en attente signifie que la connexion n'est pas encore utilisable, même si le consommateur possède une interface réseau et une réponse DNS. Confirmez la ressource, l'abonnement et l'environnement prévu de la demande par le canal approuvé. Après approbation, testez la requête applicative authentifiée et conservez l'état de connexion comme preuve d'acceptation.
:::

```oca-lab
{
  "id": "az700-private-link-provider-approval",
  "type": "branch",
  "title": "Vérifier l'approbation du fournisseur et l'autorisation du consommateur",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Le point de terminaison du consommateur a une IP privée et le DNS résout son nom, mais la connexion fournisseur est Pending. Que doivent vérifier d'abord les responsables d'intégration ?",
      "choices": [
        {
          "label": "Confirmer auprès du fournisseur la ressource cible et l'abonnement, obtenir l'approbation et attendre le provisionnement de la connexion.",
          "verdict": "best",
          "outcome": "La connexion franchit la limite d'approbation prévue côté fournisseur avant le début des tests applicatifs.",
          "explain": "Le fournisseur contrôle la publication du service et l'acceptation de la connexion. L'interface réseau du consommateur et la réponse DNS ne prouvent pas que la connexion au service est utilisable.",
          "next": "second"
        },
        {
          "label": "Remplacer le point de terminaison par une route publique pour que l'application accède immédiatement au service.",
          "verdict": "avoid",
          "outcome": "Le consommateur contourne la connexion privée prévue alors que la demande fournisseur n'est pas résolue.",
          "explain": "Une demande Pending n'est pas une connexion approuvée. Confirmez la ressource cible et le demandeur par le canal approuvé, puis attendez l'approbation et le provisionnement du fournisseur."
        }
      ]
    },
    "second": {
      "prompt": "La connexion est Approved et la requête API atteint le service, qui renvoie une erreur d'autorisation. Que doivent vérifier les deux équipes ensuite ?",
      "choices": [
        {
          "label": "Approuver chaque demande de consommateur en attente, car la connectivité IP privée prouve que les clients sont fiables.",
          "verdict": "avoid",
          "outcome": "Des consommateurs non vérifiés peuvent obtenir un chemin d'accès tandis que l'erreur d'autorisation applicative demeure.",
          "explain": "Un emplacement réseau privé n'établit ni l'identité ni les droits de l'appelant. Approuvez uniquement la connexion prévue et appliquez séparément l'autorisation applicative."
        },
        {
          "label": "Examiner la décision d'identité et d'autorisation de l'application pour la requête ; conserver le chemin du point de terminaison privé inchangé.",
          "verdict": "best",
          "outcome": "Les équipes distinguent la connectivité réseau de la décision d'accès applicative au service.",
          "explain": "Private Link fournit une connectivité privée, pas une autorisation applicative. Vérifiez l'identité de l'appelant et les permissions du service sans élargir l'accès réseau."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Appeler la ressource du fournisseur un point de terminaison privé. Le fournisseur publie un Private Link service ; le consommateur crée le point de terminaison privé.
- Utiliser un Basic Load Balancer pour l’architecture standard de Private Link service. Le chemin de service documenté exige un Standard Load Balancer.
- Considérer les adresses IP NAT comme les adresses des points de terminaison des consommateurs. Ce sont des adresses source traduites côté fournisseur.
- Oublier que l’approbation en attente bloque le trafic. Vérifiez l’état de la connexion des deux côtés.
- Supposer que le fournisseur peut initier des connexions vers les consommateurs. Le consommateur initie la connexion unidirectionnelle.
- Utiliser la connectivité privée comme seul contrôle d’autorisation. Appliquez aussi l’identité de l’application et le principe du moindre privilège.
:::

:::exam-lens Points clés pour l’examen
- Distinguer le Private Link service côté fournisseur du point de terminaison privé côté consommateur.
- Repérer le Standard Load Balancer et le sous-réseau NAT du fournisseur dans l’architecture standard du service.
- Utiliser un alias ou un ID de ressource et la sous-ressource cible correcte pour la connexion du consommateur.
- Interpréter les états en attente, approuvé, rejeté et déconnecté d’une connexion.
- Choisir Private Link service, service endpoint ou l’appairage de VNet selon la portée requise et la frontière de confiance.
:::

## Résumé

- Private Link service permet à un fournisseur de proposer son propre service de manière privée aux VNet consommateurs.
- Un déploiement standard utilise un Standard Load Balancer et une configuration IP NAT côté fournisseur.
- Les consommateurs créent des points de terminaison privés et initient les connexions à l’aide d’un ID de ressource ou d’un alias.
- Le fournisseur contrôle l’approbation des demandes, tandis que l’application conserve le contrôle de l’autorisation des utilisateurs.
- Planifiez la capacité d’adressage, la sous-ressource cible, le routage et le DNS avant le déploiement en production.
