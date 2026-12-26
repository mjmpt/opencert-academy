---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: fr
title: Concevoir des passerelles VPN Azure de site à site
summary: Choisir un modèle VPN de site à site, une configuration de passerelle et une conception de disponibilité, puis dépanner ses routes et
  le chemin du tunnel.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
Un distributeur régional de pièces détachées migre ses systèmes d’inventaire et d’expédition vers Azure. Son centre de données dispose de deux circuits Internet et d’une paire de pare-feu de périphérie, tandis que l’application Azure doit rester accessible pendant la maintenance planifiée de l’un ou l’autre appareil de périphérie. Un examen de conception révèle que la connexion à une seule passerelle VPN proposée créerait un point de défaillance unique caché. Vous devez choisir la configuration de la passerelle, sélectionner un SKU adapté et créer le côté Azure d’une connexion de site à site (S2S) sans confondre la redondance de la passerelle avec la disponibilité complète de l’application.
:::

## Ce que vous devez savoir

### Retracer la connexion avant de choisir les ressources

Un VPN S2S utilise un tunnel IPsec sur Internet public entre une passerelle de réseau virtuel Azure et un appareil VPN de périphérie client. La passerelle Azure est déployée dans un sous-réseau dédié `GatewaySubnet` ; l’appareil client est représenté dans Azure par une passerelle de réseau local. La passerelle de réseau local est un objet de configuration. Elle enregistre l’adresse IP publique de l’appareil VPN distant et les préfixes d’adresses privées accessibles derrière cet appareil. Ce n’est pas une appliance virtuelle et elle ne crée pas le tunnel à elle seule.

La passerelle de réseau virtuel Azure est le point de terminaison VPN géré. Elle appartient à un réseau virtuel et est associée au sous-réseau de passerelle de ce réseau. L’appareil VPN doit disposer d’un point de terminaison public accessible depuis Azure et d’une configuration IPsec/IKE compatible. Les deux côtés doivent utiliser des propositions correspondantes, une clé prépartagée ou un autre matériel d’authentification configuré, ainsi que des sélecteurs de trafic cohérents ou un comportement d’échange de routes cohérent. Un tunnel peut apparaître comme connecté alors que le trafic de l’application échoue encore, car les préfixes annoncés, les routes effectives, les règles de sécurité ou le pare-feu de l’hôte sont incorrects.

Considérez le chemin comme une séquence : sous-réseau de l’application, route effective, passerelle VPN Azure, chemin Internet chiffré, passerelle client, route distante et destination. Testez chaque limite. Cela évite une erreur courante du support : modifier sans cesse les paramètres cryptographiques alors que la véritable panne vient d’un préfixe qui se chevauche ou d’une route de retour manquante.

### Distinguer la résilience des instances de passerelle de la résilience du site

Un SKU de passerelle VPN détermine les fonctionnalités et les caractéristiques de capacité. Choisissez-le en fonction du débit requis, du nombre de tunnels, de la prise en charge des fonctionnalités et de la conception de disponibilité indiqués dans la documentation Azure actuelle. Ne choisissez pas uniquement en fonction du nom. Les familles de SKU et leurs fonctionnalités évoluent, et certaines fonctions de passerelle exigent une génération ou un modèle de déploiement particulier. Vérifiez le tableau actuel des fonctionnalités avant un déploiement en production et confirmez que le SKU prévu prend en charge à la fois le type de VPN requis et le mode de redondance.

Pour la disponibilité, distinguez le mode actif-en attente du mode actif-actif. En mode actif-en attente, Azure exploite une instance principale et une instance de secours. Un basculement planifié ou imprévu change l’instance qui traite le trafic. En mode actif-actif, les deux instances de passerelle peuvent établir des tunnels, et l’appareil client doit établir un tunnel vers chaque instance Azure. La périphérie client doit également disposer d’appareils ou d’interfaces redondants si la conception prétend offrir une disponibilité de bout en bout. Deux instances Azure reliées à un seul pare-feu client hors tension ne protègent pas l’extrémité distante.

Le déploiement d’une passerelle redondante entre zones répond aux défaillances de zone de disponibilité lorsque cette option est prise en charge. Il s’agit d’un aspect de conception distinct de la présence de deux appareils de périphérie client. Une conception résiliente consigne la défaillance tolérée : maintenance d’une instance, panne d’une zone Azure, défaillance d’un appareil client ou perte d’un circuit Internet. Elle associe ensuite chaque défaillance à un chemin de secours testé. Évitez de promettre un basculement sans interruption sans vérifier la convergence des routes et le comportement de nouvelle tentative de l’application.

### Choisir délibérément un VPN basé sur des règles ou sur des routes

Un VPN basé sur des routes utilise le transfert IP et les routes pour déterminer quel trafic entre dans le tunnel. C’est le modèle général de passerelle VPN Azure et il prend en charge un large éventail de topologies et de fonctionnalités, notamment le routage dynamique et plusieurs connexions lorsque la configuration sélectionnée le permet. Un VPN basé sur des règles utilise des sélecteurs de trafic, parfois appelés domaines de chiffrement, pour indiquer les plages d’adresses locales et distantes protégées par le tunnel. Il convient à certains appareils plus anciens et à des cas d’interopérabilité limités, mais la prise en charge des fonctionnalités est plus restreinte.

Si un pare-feu partenaire prend en charge les VPN basés sur des routes, utilisez ce modèle, sauf si une exigence documentée impose une autre solution. Si le partenaire exige des sélecteurs basés sur des règles, vérifiez la configuration Azure prise en charge pour ce mode et ses restrictions avant de vous engager. Ne déduisez pas que le mot « règle » fait référence à la stratégie Azure Firewall. Ce sont des notions sans rapport : l’une décrit la sélection du trafic IPsec, l’autre régit les règles de pare-feu.

### Prérequis d’adressage et de routage

Le VNet Azure, le site distant et tous les réseaux de transit doivent utiliser des espaces d’adresses sans chevauchement pour le routage ordinaire. Les préfixes d’adresses de la passerelle de réseau local décrivent les réseaux situés de l’autre côté du tunnel. Une erreur de préfixe peut amener Azure à envoyer le trafic dans le tunnel tandis que l’appareil distant renvoie les réponses ailleurs. Maintenez une source de référence approuvée pour les préfixes distants et les points de terminaison publics, puis mettez-la à jour selon le processus de gestion des changements lorsque le réseau du site évolue.

Une connexion basée sur des routes peut utiliser le Border Gateway Protocol (BGP) lorsque la configuration de la passerelle Azure et l’appareil client le prennent en charge. BGP échange des routes et peut réduire la maintenance manuelle des préfixes, mais il ne corrige pas un mauvais plan d’adressage et ne supprime pas la nécessité de vérifier les annonces, l’état des pairs et la sélection des routes. Sans BGP, configurez avec précision les préfixes de la passerelle de réseau local et maintenez-les à jour lorsque les réseaux distants changent.

## Fonctionnement en pratique

Le distributeur possède le VNet Azure `vnet-hub` avec la plage d’adresses `10.80.0.0/16`. Le centre de données utilise `10.20.0.0/16` et son pare-feu de périphérie a l’adresse publique `198.51.100.24`. IPAM confirme l’absence de chevauchement avec les autres réseaux connectés. L’équipe réseau a choisi une conception basée sur des routes et un SKU de passerelle dont le tableau actuel des fonctionnalités satisfait aux exigences de débit et de mode actif-actif. La séquence Azure CLI suivante illustre les ressources côté Azure. Remplacez les valeurs d’exemple par les paramètres de déploiement approuvés et consultez la référence CLI actuelle avant de les utiliser pendant une fenêtre de changement.

Créez d’abord le sous-réseau dédié à la passerelle. Un sous-réseau portant ce nom réservé est requis pour la ressource de passerelle :

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

Créez une ressource d’adresse IP publique et la passerelle de réseau virtuel. L’exemple utilise VpnGw2AZ, que Microsoft documente dans sa procédure CLI actuelle pour les passerelles basées sur des routes. Vérifiez la disponibilité et la capacité dans la région à l’aide du tableau actuel des SKU avant le déploiement.

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

Créez la passerelle de réseau local en utilisant le point de terminaison public distant et les préfixes situés derrière celui-ci. Le préfixe d’adresse indiqué ici est celui du réseau du centre de données distant, et non l’adresse publique du pare-feu :

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

Créez ensuite la connexion et fournissez une clé prépartagée protégée au moyen de la méthode approuvée de gestion des secrets. Ne placez pas de clé de production dans l’historique du shell ou dans un fichier suivi par le contrôle de version. Un déploiement opérationnel sûr doit utiliser le magasin de secrets de l’organisation ou un processus interactif sécurisé. La forme de commande ci-dessous laisse la valeur dans une variable saisie au moment de l’invite au lieu d’intégrer un secret d’exemple :

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

Pour le mode actif-actif, planifiez les deux points de terminaison publics Azure et établissez un tunnel entre chacun d’eux et l’appareil client, en suivant les directives de configuration Azure du fabricant de l’appareil. Configurez les deux côtés avec des paramètres IPsec/IKE correspondants. Validez l’état du tunnel et le trafic dans les deux sens. Depuis une machine virtuelle Azure, examinez la route effective vers une destination du centre de données, puis testez le port de l’application. Sur l’appareil client, vérifiez la route correspondante, les compteurs de stratégie de sécurité et le chemin de retour. Consignez le tunnel qui a transporté chaque test.

### Comparer les choix de déploiement

| Choix | Quand il convient | Vérification opérationnelle |
| --- | --- | --- |
| VPN basé sur des routes | L’appareil prend en charge une conception IPsec routée moderne ou le routage dynamique est nécessaire | Confirmer le SKU, la prise en charge de BGP et les routes annoncées |
| VPN basé sur des règles | Une exigence d’interopérabilité dépend de sélecteurs de trafic précis | Vérifier les restrictions Azure et la symétrie exacte des sélecteurs |
| Actif-en-attente | Une configuration client plus simple est acceptable et le basculement est testé | Confirmer le comportement de l’instance de secours et la tolérance de l’application aux nouvelles tentatives |
| Actif-actif | Les deux instances Azure doivent transporter des tunnels simultanément | Configurer les deux points de terminaison Azure et les chemins client redondants |
| Préfixes statiques | Les plages distantes changent rarement et sont gérées selon le processus de contrôle des changements | Mettre à jour les préfixes de la passerelle de réseau local après chaque changement approuvé |
| BGP | L’échange de routes est pris en charge et réduit la maintenance manuelle des routes | Vérifier l’état des pairs, les routes annoncées et les chemins sélectionnés |

:::predict La conception S2S proposée par le distributeur utilise une seule connexion à la passerelle VPN, et l'un ou l'autre pare-feu de périphérie peut faire l'objet d'une maintenance ; quelle conception de passerelle et de connexion faut-il valider ?
Utilisez une passerelle VPN active-active redondante entre zones, avec les deux pare-feu sur site représentés par des connexions prises en charge, puis vérifiez les routes et le basculement sur chaque chemin. La résilience des instances de passerelle ne prouve pas à elle seule la disponibilité de l'application ; testez le service complet pendant une fenêtre de maintenance contrôlée d'un pare-feu de périphérie.
:::

:::warning Pièges courants
- **Prendre la passerelle de réseau local pour l’appareil distant.** Il s’agit de métadonnées Azure sur le point de terminaison distant et ses préfixes. L’appareil VPN physique ou virtuel doit toujours avoir sa propre configuration.
- **Choisir un SKU de passerelle à partir d’un ancien schéma.** Revérifiez la région actuelle et la matrice des fonctionnalités. Validez ensemble les exigences de débit, de nombre de tunnels, de BGP et de redondance.
- **Qualifier un tunnel unique de hautement disponible.** Identifiez les domaines de défaillance côté Azure et côté client. Testez le chemin de secours pendant une fenêtre contrôlée.
- **Utiliser des sélecteurs basés sur des règles alors que des fonctionnalités basées sur des routes sont nécessaires.** Confirmez les exigences du partenaire et les limites Azure avant de choisir un mode.
- **Conserver des préfixes distants obsolètes dans la passerelle de réseau local.** L’établissement du tunnel ne garantit pas un routage correct. Comparez les tables de routage Azure et distantes après chaque changement réseau.
- **Modifier les paramètres IKE avant de vérifier l’accessibilité.** Vérifiez l’accessibilité du point de terminaison public, le traitement UDP/IPsec, les chevauchements d’adresses et les routes avant d’ajuster les propositions.
:::

:::exam-lens Points clés pour l’examen
- Associer la passerelle de réseau virtuel au côté Azure et la passerelle de réseau local à la description du point de terminaison distant.
- Comparer les sélecteurs basés sur des règles au transfert basé sur des routes et reconnaître les compromis fonctionnels.
- Choisir un SKU de passerelle VPN actuellement pris en charge uniquement après avoir vérifié les fonctionnalités et la capacité requises.
- Distinguer les modes actif-actif et actif-en-attente de la résilience par zone, y compris les exigences concernant la périphérie client.
- Dépanner séparément le tunnel, l’échange de routes, la route effective, la stratégie de sécurité et le chemin de retour.
- Inclure Azure Extended Network dans le périmètre des objectifs S2S et savoir quand un scénario d’extension documenté s’applique.
:::

## Résumé

- Un VPN S2S Azure relie une passerelle de réseau virtuel gérée à un appareil VPN client au moyen d’IPsec.
- La passerelle de réseau local enregistre l’adresse publique distante et les préfixes privés accessibles.
- Le SKU de passerelle, le mode de tunnel, la méthode de routage et la conception de disponibilité doivent être choisis ensemble.
- Le VPN basé sur des routes est le modèle général ; le VPN basé sur des règles répond à des besoins d’interopérabilité plus limités.
- Le mode actif-actif exige des tunnels correspondants vers les deux instances Azure et une périphérie client adaptée.
- Un tunnel connecté peut ne transporter aucun trafic applicatif si les routes, les préfixes ou les chemins de retour sont incorrects.
