---
id: az700-l-core-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: fr
title: Planifier les espaces d’adressage réseau Azure et la disposition des sous-réseaux
summary: Choisir des plages d’adresses sans chevauchement, dimensionner les sous-réseaux en fonction des réservations Azure et des besoins des
  services, et planifier les ressources d’adresses IP publiques en tenant compte de la connectivité et de la résilience.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-faq
  title: Virtual Network FAQ (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A virtual network is a representation of your own network in the
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-addresses
  title: Public IP addresses (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Public IP addresses allow Internet resources to communicate inbound to Azure resources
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
Une entreprise régionale de distribution migre son application d’entrepôt vers Azure. La plage proposée, 10.40.0.0/16, chevauche celle d’un réseau partenaire qui sera connecté par VPN, et le projet de plan de sous-réseaux ne laisse aucune marge pour le déploiement de points de terminaison privés. On vous demande de réviser le plan d’adressage avant le déploiement de la zone d’atterrissage.
:::

## Ce qu’il faut savoir

### Commencer par l’attribution des adresses et la connectivité

Un réseau virtuel Azure (VNet) constitue une frontière d’adresses privées pour des ressources telles que les machines virtuelles. Son espace d’adressage comprend un ou plusieurs préfixes CIDR. Les sous-réseaux divisent cet espace en préfixes plus petits et définissent la frontière de placement des charges de travail et de certains services réseau Azure. Un VNet ne rend pas routables les réseaux qui se chevauchent. Si un VNet doit communiquer avec un autre VNet, un réseau de site ou un partenaire, les préfixes doivent être planifiés de façon à rendre la sélection des routes non ambiguë.

Inventoriez tous les réseaux susceptibles d’être connectés maintenant ou ultérieurement : VNets hub et spoke, plages sur site, réseaux de succursales, plages de partenaires, environnements appairés et pools d’adresses utilisés par des conteneurs ou des appliances. Consignez les allocations actuelles ainsi que les plages réservées pour l’avenir. Un chevauchement peut empêcher le peering ou le routage VPN de fonctionner, même si chaque côté est configuré correctement par ailleurs. La traduction d’adresses réseau peut parfois résoudre un chevauchement inévitable, mais elle ajoute de la complexité opérationnelle. Elle ne doit pas remplacer par défaut un plan d’attribution clair.

Utilisez une plage privée suffisamment grande pour la croissance attendue, sans attribuer un préfixe énorme sans en comprendre l’impact sur les tables de routage et la gouvernance. Azure permet d’ajouter des plages d’adresses à un VNet existant, sous réserve des contraintes des services, mais le redimensionnement d’un sous-réseau n’est pas une opération courante à effectuer sur place lorsque des ressources l’occupent. Concevez l’allocation initiale en tenant compte du placement ultérieur des services.

### Calculer les adresses utilisables, pas seulement la taille du préfixe

Un préfixe CIDR décrit le bloc d’adresses total. En IPv4, un /24 contient 256 adresses et un /27 en contient 32. Azure réserve cinq adresses dans chaque sous-réseau. Les quatre premières et la dernière adresse ne peuvent pas être attribuées. Un /27 fournit donc 27 adresses attribuables, et non 32. C’est important pour les petits sous-réseaux utilisés par des appliances, des hôtes de rebond ou des services d’intégration.

Planifiez en fonction du nombre d’interfaces réseau ou d’instances de service, et pas seulement du nombre de machines virtuelles visibles au premier jour. Une machine virtuelle peut avoir plusieurs NIC et configurations d’adresses IP privées. Les services de plateforme peuvent consommer des adresses lors de leur mise à l’échelle ou de leur mise à niveau. Certains sous-réseaux délégués et services réseau gérés ont des exigences minimales de préfixe. Vérifiez les exigences actuelles propres à chaque service avant de fixer les limites d’un sous-réseau.

Une conception courante sépare les sous-réseaux par fonction et par stratégie : charges de travail applicatives, services de données, gestion, pare-feu ou appliance réseau virtuelle, et points de terminaison privés. Cela permet de définir clairement où appliquer les groupes de sécurité réseau et les tables de routage. Évitez de créer un sous-réseau pour chaque machine virtuelle. Une segmentation trop fine complique la gestion des adresses et la révision des stratégies sans améliorer automatiquement la sécurité.

### Garder les sous-réseaux dans le VNet et sans chevauchement

Chaque préfixe de sous-réseau doit tenir dans une plage d’adresses attribuée à son VNet. Les sous-réseaux d’un même VNet ne peuvent pas se chevaucher. Lorsque deux VNets sont appairés, leurs espaces d’adressage ne doivent pas se chevaucher. Un VNet peut avoir plusieurs préfixes d’adresses pour faciliter la croissance ou la migration, mais ces préfixes doivent rester uniques par rapport aux réseaux connectés.

Une disposition hub et spoke réserve généralement une plage plus grande au hub et attribue des plages distinctes aux spokes. Par exemple, un hub peut utiliser 10.60.0.0/20, tandis que les spokes de charges de travail utilisent des plages /20 distinctes, comme 10.60.16.0/20 et 10.60.32.0/20. Dans chaque VNet, découpez les sous-réseaux sur des limites qui laissent de la place à la croissance des services. Ne reprenez pas cet exemple comme norme universelle. Les plages réelles doivent être vérifiées dans la source de référence IPAM de l’organisation.

### Choisir délibérément les ressources d’adresses IP publiques

Une ressource d’adresse IP publique fournit une adresse routable depuis Internet qui peut être associée aux ressources Azure prises en charge. Elle est distincte de l’adresse privée attribuée dans un VNet. N’utilisez une adresse publique que si la conception nécessite un point de terminaison accessible depuis Internet ou un modèle de trafic sortant particulier. Toute exposition publique doit s’accompagner des contrôles adaptés pour les services, le filtrage et la surveillance.

Les adresses IP publiques ont une référence SKU, une version IP, une méthode d’attribution et une préférence de routage. La référence SKU Standard est actuellement le choix par défaut pour la plupart des nouvelles conceptions. Les adresses IP publiques de référence SKU Basic ont été retirées le September 30, 2025. Un nouveau plan de déploiement ne doit donc pas dépendre de Basic. L’attribution statique maintient l’adresse stable pendant toute la durée de vie d’une ressource. L’attribution dynamique peut changer lorsque la ressource est arrêtée ou supprimée puis recréée, selon la ressource et sa configuration. Si le pare-feu d’un partenaire autorise une adresse dans sa liste, une allocation stable est importante.

Les options de déploiement redondantes entre zones ou propres à une zone influent sur la résilience dans les régions prises en charge. Une adresse IP publique redondante entre zones peut être desservie par plusieurs zones de disponibilité. Une adresse zonale est associée à une zone particulière. Vérifiez la disponibilité régionale et la prise en charge des zones par le service associé avant de faire votre choix. Une adresse publique résiliente ne rend pas à elle seule l’application résiliente. Le frontend, le backend, les sondes d’intégrité et la conception du basculement doivent également tolérer une défaillance de zone ou d’instance.

### Comparer les décisions d’allocation

| Choix de conception | À utiliser lorsque | À vérifier avant approbation |
| --- | --- | --- |
| Préfixe de VNet plus grand | Plusieurs sous-réseaux et de futures charges de travail ont besoin de marge | Chevauchement avec les réseaux connectés et échelle du routage |
| Sous-réseau plus petit | Un service au périmètre restreint a un besoin d’adresses connu et stable | Cinq adresses IPv4 réservées par Azure et exigences minimales du service |
| Adresse IP publique statique | Des enregistrements DNS, des listes d’autorisation de partenaires ou une entrée stable dépendent de l’adresse | Compatibilité de la référence SKU, prise en charge de la région et des zones |
| Adresse IP publique dynamique | Le consommateur n’a pas besoin d’une adresse fixe | Incidence de l’arrêt, du redéploiement ou de la réattribution sur l’adresse |
| Préfixe de VNet supplémentaire | L’allocation existante doit être étendue de manière planifiée | Chevauchement du peering et du VPN, contraintes de placement des sous-réseaux |

## Fonctionnement en pratique

L’équipe réseau dispose de 10.80.0.0/16 pour une nouvelle région de production. Le centre de données utilise 10.0.0.0/8, ce qui signifie que cette plage candidate chevauche l’existante et doit être rejetée. IPAM confirme que 172.22.0.0/16 n’est utilisé par aucune connexion actuelle ou planifiée. L’équipe attribue 172.22.0.0/20 au hub et 172.22.16.0/20 au premier spoke applicatif. Ce spoke a besoin d’un sous-réseau applicatif, d’un sous-réseau pour les points de terminaison privés et d’une marge pour un futur sous-réseau d’intégration.

Un /24 fournit 256 adresses IPv4 au total, dont 251 attribuables dans Azure. Cette plage est généreuse pour le premier niveau applicatif, mais peut être inutilement large si le sous-réseau doit accueillir uniquement un petit pool fixe d’appliances. Un /27 fournit 32 adresses au total, dont 27 attribuables. Avant de choisir un préfixe, l’équipe vérifie la mise à l’échelle prévue et les exigences des services. Elle ne considère pas le nombre de machines virtuelles du déploiement initial comme une estimation complète de la capacité nécessaire.

L’Azure CLI ci-dessous crée le VNet et deux sous-réseaux initiaux. Les préfixes explicites permettent aux réviseurs de comparer le plan déployé avec l’enregistrement IPAM. Cet exemple est illustratif et suppose que le groupe de ressources existe et que la région prend en charge les services prévus.

```bash
az network vnet create \
  --resource-group rg-network-prod \
  --name vnet-prod-east \
  --location eastus \
  --address-prefixes 172.22.16.0/20 \
  --subnet-name snet-app \
  --subnet-prefixes 172.22.16.0/24

az network vnet subnet create \
  --resource-group rg-network-prod \
  --vnet-name vnet-prod-east \
  --name snet-private-endpoints \
  --address-prefixes 172.22.17.0/24
```

Avant le déploiement, le réviseur vérifie les plages dans IPAM et confirme qu’aucun sous-réseau existant n’utilise l’un ou l’autre préfixe. Le sous-réseau des points de terminaison privés est séparé intentionnellement, car ses exigences en matière de stratégie réseau peuvent différer de celles du sous-réseau applicatif. L’équipe consigne le bloc 172.22.18.0/24 comme réserve pour une future intégration au lieu de créer un sous-réseau vide sans propriétaire ni objectif.

Si une application accessible depuis Internet a besoin d’un frontend stable, l’équipe crée une adresse IP publique statique Standard et l’associe au service d’entrée choisi. Une adresse stable simplifie le DNS et les listes d’autorisation de partenaires, mais le service et la région doivent prendre en charge la ressource d’adresse IP publique. La revue du déploiement vérifie également si un frontend redondant entre zones est disponible et si le backend dispose d’un basculement indépendant fondé sur l’intégrité.

:::predict La plage VNet proposée `10.40.0.0/16` chevauche une plage partenaire qui doit se connecter par VPN, tandis qu'IPAM confirme que `172.22.0.0/16` est inutilisée. Quelle décision d'adressage le réviseur doit-il exiger avant le déploiement ?

Rejetez la plage chevauchante et utilisez le plan approuvé sans chevauchement `172.22.0.0/16`. Attribuez des préfixes distincts au hub et aux spoke, prévoyez un sous-réseau séparé pour les Private Endpoints et consignez un bloc réservé à une intégration ultérieure. Vérifiez dans IPAM toutes les plages actuelles et prévues des partenaires, branches, conteneurs et VNet avant approbation.
:::

```oca-lab
{
  "id": "az700-core1-address-plan-v1",
  "type": "branch",
  "title": "Résoudre le conflit du plan d'adressage",
  "start": "overlap",
  "nodes": {
    "overlap": {
      "prompt": "Le brouillon `10.40.0.0/16` chevauche une plage partenaire nécessaire à la connectivité VPN. Que doit faire le réviseur ?",
      "choices": [
        {
          "label": "Conserver `10.40.0.0/16` parce que le partenaire utilise un autre groupe de ressources.",
          "verdict": "avoid",
          "outcome": "La collision d'adresses demeure et peut rendre ambigu le choix de route.",
          "explain": "Les limites des groupes de ressources ne modifient pas le routage des adresses et ne suppriment pas le chevauchement."
        },
        {
          "label": "Rejeter le chevauchement et approuver une plage sans chevauchement seulement après confirmation par IPAM pour toutes les connexions prévues.",
          "verdict": "best",
          "outcome": "Le plan VNet peut se connecter sans routes partenaires ambiguës.",
          "explain": "La plage candidate chevauche un pair VPN identifié ; IPAM et l'inventaire complet des connexions déterminent si une autre plage est disponible.",
          "next": "capacity"
        }
      ]
    },
    "capacity": {
      "prompt": "IPAM confirme que `172.22.0.0/16` est inutilisée. Que doit consigner le plan final ?",
      "choices": [
        {
          "label": "Attribuer toute la plage à un seul sous-réseau applicatif et revoir les limites de service après le déploiement.",
          "verdict": "avoid",
          "outcome": "Les besoins de services dédiés et la croissance future resteraient sans limite examinée.",
          "explain": "La taille et la fonction des sous-réseaux doivent être planifiées avant le déploiement, notamment les exigences de stratégie Private Endpoint et l'échelle prévue."
        },
        {
          "label": "Attribuer des préfixes de hub et de spoke examinés, réserver un sous-réseau distinct aux Private Endpoint et documenter l'espace d'intégration futur.",
          "verdict": "best",
          "outcome": "Le plan approuvé laisse une place explicite aux services réseau actuels et prévus.",
          "explain": "L'exemple de la leçon utilise des plages distinctes `/20` pour le hub et le spoke et réserve un `/24` à l'intégration, au lieu de créer un sous-réseau sans propriétaire."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Compter chaque adresse d’un sous-réseau comme attribuable. Soustrayez les cinq adresses IPv4 réservées par Azure du total de chaque sous-réseau.
- Planifier uniquement le côté Azure d’un VPN. Inventoriez les plages des partenaires, des succursales, des conteneurs et des futurs VNets avant de choisir les préfixes.
- Laisser les préfixes de sous-réseaux se chevaucher parce qu’ils se trouvent dans des groupes de ressources différents. Les limites des groupes de ressources ne changent pas le routage IP.
- Utiliser une adresse IP publique alors qu’un point de terminaison privé ou une entrée gérée répond mieux au besoin. L’accessibilité publique élargit la surface d’attaque et peut compliquer les contrôles.
- Choisir une adresse dynamique pour un point de terminaison figurant dans une liste d’autorisation de partenaire. Utilisez une allocation stable lorsque le consommateur dépend du maintien de l’adresse.
- Supposer qu’une adresse IP publique redondante entre zones suffit à assurer la disponibilité de l’application. Vérifiez également la conception du basculement du frontend et du backend.
:::

:::exam-lens Points clés pour l’examen
- Calculer la capacité IPv4 attribuable après les cinq adresses réservées par Azure.
- Repérer tout chevauchement d’adresses entre les VNets et les réseaux connectés comme un obstacle à la conception.
- Choisir des préfixes d’adresses qui laissent de la place aux sous-réseaux et à la croissance prévue des services.
- Distinguer les espaces d’adressage des VNets des préfixes plus petits attribués aux sous-réseaux.
- Choisir un comportement d’adresse IP publique statique ou dynamique, zonale ou redondante entre zones, en fonction de la dépendance indiquée et du besoin de résilience.
:::

## Résumé

- Inventoriez tous les réseaux connectés et prévus avant d’attribuer des préfixes aux VNets.
- Évitez les chevauchements entre les espaces d’adressage des VNets et leurs sous-réseaux.
- Azure réserve cinq adresses IPv4 dans chaque sous-réseau.
- Dimensionnez les sous-réseaux en fonction de l’échelle prévue des services et des exigences minimales documentées.
- N’utilisez des ressources d’adresses IP publiques que pour répondre à un besoin défini de trafic entrant ou sortant.
- Adaptez la référence SKU, la méthode d’attribution et le choix de zone de l’adresse IP publique au service et à ses utilisateurs.
