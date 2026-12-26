---
id: az700-l-core-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: fr
title: Planifier les sous-réseaux délégués et les ressources d’adresses IP publiques
summary: Associer les limites des sous-réseaux aux exigences des services Azure, distinguer les sous-réseaux de service partagés et dédiés, et
  planifier les préfixes d’adresses IP publiques et les préfixes d’adresses personnalisés.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/subnet-delegation-overview
  title: Subnet delegation overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - enables you to designate a specific subnet
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-address-prefix
  title: Public IP address prefixes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - is a reserved range of public IP addresses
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
Un prestataire de soins de santé standardise les plans de sous-réseaux pour une nouvelle région Azure. Son équipe plateforme souhaite placer un service d’application délégué, des Private Endpoints, Azure Firewall et une Application Gateway dans un seul grand sous-réseau afin de simplifier la gestion des adresses. L’architecte de sécurité rejette la proposition, car la propriété des services et les exigences de stratégie diffèrent. Il demande un plan révisé qui prend aussi en charge des listes d’autorisation sortantes stables.
:::

## Ce que vous devez savoir

### Le périmètre du guide d’étude concernant l’adressage IP

Le guide d’étude AZ-700 du 27 juillet 2026 couvre la segmentation réseau et les espaces d’adressage, la création de VNet, le sous-réseautage pour les passerelles, les Private Endpoints, les points de terminaison de service, les pare-feu, Application Gateway, les services de plateforme intégrés à VNet et Azure Bastion. Il mentionne également la délégation de sous-réseau, les sous-réseaux partagés ou dédiés, les préfixes d’adresses IP publiques, les préfixes d’adresses IP personnalisés, la création d’adresses IP publiques et leur association aux ressources. Ces décisions sont liées, mais chacune a ses propres contraintes. Un sous-réseau n’est pas interchangeable simplement parce que sa plage CIDR est assez grande.

Créez un plan d’adressage qui consigne l’usage, le propriétaire, le préfixe, le groupe de sécurité réseau, la table de routage, la délégation et le statut partagé ou dédié de chaque sous-réseau. Une courte fiche de conception empêche une équipe ultérieure de consommer les adresses dont un service managé a besoin. Elle facilite aussi les revues lorsque l’empreinte du service évolue.

### Sous-réseaux délégués

La délégation de sous-réseau donne à un service Azure nommé l’autorisation de créer des ressources propres à ce service dans un sous-réseau. Il s’agit d’une association explicite entre un sous-réseau et un espace de noms de délégation de service. La délégation peut permettre à un service de plateforme d’appliquer la configuration réseau dont il a besoin et limiter les autres ressources pouvant y être placées. Les opérations prises en charge et les restrictions exactes dépendent du service. Consultez la documentation réseau actuelle du service avant de choisir un préfixe ou d’ajouter d’autres ressources.

La délégation n’est pas équivalente à un point de terminaison de service. Un point de terminaison de service étend l’identité d’un sous-réseau à un service Azure pris en charge via le réseau dorsal Azure et permet aux règles réseau de limiter ce service à certains VNets. La délégation réserve une relation de sous-réseau à un service déployé dans le VNet. Un Private Endpoint crée une carte réseau privée dans votre VNet pour une instance de service spécifique. Ces mécanismes répondent à des besoins différents de placement réseau et de contrôle d’accès.

Certains services intégrés nécessitent un sous-réseau délégué dédié. D’autres prennent en charge un sous-réseau partagé ou imposent des conditions particulières au partage. Ne déduisez jamais qu’un sous-réseau peut être partagé du simple fait qu’il est généralement possible d’y placer plusieurs ressources. Consultez les exigences propres au service et vérifiez que les stratégies réseau, tables de routage, NSG ou paramètres de délégation sont compatibles avec les autres ressources prévues.

### Limites des sous-réseaux dédiés

Un sous-réseau dédié sépare les ressources dont les règles de service ou la propriété des changements diffèrent. Azure Firewall utilise un sous-réseau nommé spécialement, AzureFirewallSubnet, et un déploiement d’Application Gateway nécessite un sous-réseau pour ses instances. Azure Bastion utilise AzureBastionSubnet. Ces noms de sous-réseau propres aux services et leurs tailles minimales doivent être vérifiés dans la documentation actuelle des services. Ce ne sont pas de simples étiquettes applicables à n’importe quelle plage disponible.

Un sous-réseau de passerelle est également distinct d’un sous-réseau de charge de travail. Une passerelle de réseau virtuel est déployée dans le sous-réseau nommé GatewaySubnet. N’y placez pas de charges de travail sans rapport. Prévoyez une capacité suffisante pour la mise à l’échelle de la passerelle et les changements de SKU, et respectez les exigences actuelles concernant les groupes de sécurité réseau et les tables de routage. Les Private Endpoints disposent de leurs propres adresses d’interface réseau. Le dimensionnement de leur sous-réseau doit donc tenir compte du nombre de points de terminaison et de sa croissance. Les stratégies réseau des Private Endpoints peuvent être configurées au niveau du sous-réseau, ce qui influe sur l’application des NSG et des tables de routage.

Les sous-réseaux partagés réduisent le nombre de préfixes et peuvent convenir lorsque les services Azure prennent explicitement en charge le partage et que le modèle de sécurité est uniforme. Les sous-réseaux dédiés simplifient la délégation, le contrôle du routage, le dépannage et la séparation des responsabilités de changement. Ils consomment aussi de l’espace d’adressage et peuvent entraîner la création d’un nombre excessif de petites plages. Faites votre choix en fonction des contraintes de service documentées et des limites réelles des stratégies, plutôt que d’appliquer une règle générale.

### Préfixes d’adresses IP publiques

Un Public IP Prefix est une plage contiguë réservée d’adresses publiques dans une région Azure. Ce préfixe permet d’allouer des ressources d’adresses IP publiques Standard statiques à partir d’un bloc connu. Les ressources créées à partir du préfixe peuvent être attribuées à des ressources Azure prises en charge dans la même région et le même abonnement. Lorsqu’une adresse IP publique individuelle du préfixe est supprimée, elle retourne dans la plage réservée et peut être réutilisée ultérieurement. Le préfixe reste réservé jusqu’à la suppression de la ressource de préfixe.

Les tailles des préfixes sont indiquées par des longueurs CIDR. La documentation Microsoft répertorie les tailles IPv4 /28 (16 adresses), /29 (8), /30 (4) et /31 (2), ainsi que les tailles IPv6 correspondantes. Choisissez la plage la plus petite qui permet de couvrir le nombre de points de terminaison connu et la croissance prévue à court terme. La taille complète du préfixe est déduite du quota régional d’adresses IP publiques, même avant la création des adresses individuelles. La taille du préfixe ne peut pas être modifiée après sa création. Une évolution du nombre d’adresses peut donc nécessiter un autre préfixe et un plan de transition.

Un préfixe est utile lorsque plusieurs points de terminaison publics doivent provenir d’une plage connue, par exemple un ensemble d’adresses de machines virtuelles qu’un partenaire doit ajouter à sa liste d’autorisation. Il n’alloue pas automatiquement des adresses IP publiques à toutes les ressources. Créez des ressources d’adresses IP publiques individuelles à partir du préfixe et associez-les à des ressources compatibles. Avant la mise en œuvre, vérifiez le SKU, la région, le comportement des zones de disponibilité, le type de ressource et le quota.

### Préfixes d’adresses IP personnalisés

Un Custom IP Prefix, couramment appelé bring your own IP (BYOIP), permet à une organisation d’apporter dans Azure une plage IPv4 ou IPv6 publique dont elle est propriétaire. Il diffère d’un Public IP Prefix appartenant à Azure. BYOIP comporte des étapes de validation et de provisionnement. Microsoft doit vérifier le contrôle de la plage d’adresses avant de pouvoir l’annoncer depuis Azure. Le provisionnement n’est pas instantané. Il doit donc faire partie d’un plan de migration comprenant une fenêtre de bascule et une procédure de retour arrière.

Un préfixe personnalisé peut préserver la réputation d’une adresse, les listes d’autorisation existantes des clients ou une plage indépendante d’un fournisseur lorsque des charges de travail sont transférées vers Azure. Son utilisation ne signifie pas que tous les services Azure acceptent une adresse de cette plage. Confirmez le modèle de déploiement et les types de ressources pris en charge. Planifiez l’origine et l’état de l’annonce, et évitez de déplacer une adresse tant que le plan de routage externe et de DNS n’est pas prêt.

### Comparer les choix de sous-réseau et d’adresses publiques

| Choix | Objectif principal | Vérification de conception |
| --- | --- | --- |
| Sous-réseau délégué | Héberger un service de plateforme Azure pris en charge avec sa délégation | Espace de noms du service, préfixe minimal, limites de partage et de stratégie |
| Sous-réseau de service dédié | Isoler une passerelle, un pare-feu, Bastion ou une passerelle d’application | Nom de sous-réseau requis, taille, contraintes de routage et de NSG |
| Sous-réseau partagé | Placer des services compatibles sous une même limite de stratégie | Prise en charge explicite du partage et propriété clairement définie |
| Azure Public IP Prefix | Réserver une plage publique contiguë appartenant à Azure | Quota déduit pour toute la plage et taille du préfixe immuable |
| Custom IP Prefix | Annoncer depuis Azure la plage publique appartenant à une organisation | Validation de propriété, état du provisionnement et compatibilité des services |

## Fonctionnement en pratique

L’équipe plateforme reçoit un /20 approuvé pour le VNet régional. Elle réserve des préfixes distincts pour la passerelle, le pare-feu, Application Gateway, Azure Bastion et les Private Endpoints. Le propriétaire du service confirme les tailles et noms actuels dans la documentation des services Microsoft. Un service d’application managé reçoit un sous-réseau délégué uniquement après confirmation de son espace de noms de fournisseur et de ses règles de partage. La fiche du sous-réseau indique quelle équipe peut modifier son NSG et sa table de routage.

L’équipe chargée du trafic sortant dispose de trois machines virtuelles qui ont besoin d’adresses publiques stables pour la liste d’autorisation d’un partenaire. Elle en prévoit deux autres ultérieurement. Après avoir vérifié le quota régional et la prise en charge des adresses issues d’un préfixe par le type de ressource sélectionné, elle choisit un Public IP Prefix /29, qui fournit huit adresses. L’équipe crée ensuite des ressources d’adresses IP publiques statiques à partir du préfixe et les associe aux cartes réseau prévues. La plage complète de huit adresses du préfixe consomme le quota, même si seules trois adresses IP publiques individuelles existent aujourd’hui.

Voici un exemple de création de préfixe avec Azure CLI :

```bash
az network public-ip prefix create \
  --resource-group rg-network-prod \
  --name pip-prefix-partner-egress \
  --location eastus \
  --length 29 \
  --sku Standard \
  --version IPv4
```

La commande crée le préfixe, et non les ressources d’adresses IP publiques individuelles des machines virtuelles. L’opérateur vérifie l’état de provisionnement renvoyé par la commande, puis crée les ressources d’adresses IP publiques statiques requises à partir du préfixe, à l’aide des paramètres `public-ip create` documentés et pris en charge par la version d’Azure CLI installée. L’opérateur associe chaque adresse à la carte réseau de la machine virtuelle prévue uniquement après la revue de sécurité. Un préfixe ne constitue pas à lui seul une conception NAT de sortie, et une adresse publique au niveau de l’instance n’est peut-être pas la meilleure solution pour un service qui nécessite un SNAT sortant managé.

Pour BYOIP, l’équipe ne remplace pas directement l’espace d’adressage privé d’un VNet par sa plage d’adresses existante. Elle confirme la propriété du préfixe public et suit le processus d’intégration de Custom IP Prefix. Elle attend la fin de la validation et du provisionnement avant d’annoncer la plage depuis Azure. Elle déploie ensuite uniquement des ressources d’adresses IP publiques compatibles et planifie les changements de DNS externe et de pare-feu. Cela évite qu’une adresse soit retirée d’un fournisseur sans être encore joignable depuis l’autre.

:::predict Le VNet régional dispose d'un `/20` approuvé ; trois VM ont besoin d'une sortie stable autorisée par liste blanche partenaire, et deux autres sont prévues. Que doit vérifier le propriétaire avant de choisir le préfixe d'adresses IP publiques ?

Confirmez qu'un préfixe Public IP `/29` fournit huit adresses, vérifiez le quota régional et la prise en charge des adresses dérivées du préfixe par le type de ressource sélectionné, puis réservez les sous-réseaux délégués et de service séparés à leurs usages documentés. Consignez l'équipe responsable des modifications de stratégie de sous-réseau et associez uniquement les ressources de sortie approuvées.
:::

:::warning Pièges courants
- Traiter la délégation, les points de terminaison de service et les Private Endpoints comme des synonymes. Associez chaque exigence au mécanisme réseau pertinent.
- Placer des ressources sans rapport dans un sous-réseau réservé à un service Azure nommé. Avant le déploiement, confirmez si le service exige un sous-réseau dédié.
- Supposer que tous les services autorisent le partage des sous-réseaux. Vérifiez les exigences exactes du service et les limites de stratégie prévues.
- Dimensionner un Public IP Prefix uniquement en fonction des adresses nécessaires aujourd’hui. La taille du préfixe est fixe et sa taille complète est déduite du quota.
- Supposer qu’un Public IP Prefix crée des ressources d’adresses IP publiques individuelles. Créez et associez séparément les adresses individuelles.
- Traiter BYOIP comme un déplacement immédiat d’adresse. Terminez la validation de propriété et le provisionnement Azure avant de modifier les annonces externes.
:::

:::exam-lens Priorités pour l’examen
- Associer le sous-réseau, la délégation et les exigences de déploiement dédié ou partagé d’un service au scénario.
- Distinguer une délégation de sous-réseau d’un point de terminaison de service et d’un Private Endpoint.
- Reconnaître les cas où une plage publique contiguë connue est utile et tenir compte du quota calculé sur la taille du préfixe.
- Choisir entre Azure Public IP Prefix et Custom IP Prefix selon le propriétaire de la plage publique.
- Comprendre qu’il faut associer les ressources d’adresses IP publiques individuelles aux ressources prises en charge après la création du préfixe.
:::

## Résumé

- L’objectif de juillet 2026 couvre la planification des sous-réseaux propres aux services et le cycle de vie des ressources d’adresses IP publiques.
- La délégation est une relation entre un service et un sous-réseau, avec des contraintes définies par le fournisseur.
- Les sous-réseaux dédiés peuvent simplifier les stratégies et répondre aux exigences des services. Le partage est soumis à des conditions.
- Azure Public IP Prefix réserve une plage fixe et déduit sa taille complète du quota.
- Custom IP Prefix apporte dans Azure une plage publique détenue par l’organisation, après validation et provisionnement.
- La création du préfixe, la création des adresses IP publiques individuelles et leur association aux ressources sont des actions distinctes.
