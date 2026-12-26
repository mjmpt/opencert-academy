---
id: az700-l-core-3b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: fr
title: Utiliser Route Server et NAT Gateway pour répondre à des besoins réseau distincts
summary: Échanger des routes dynamiquement avec des NVA prises en charge et fournir une traduction source sortante gérée pour certains sous-réseaux.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/route-server/overview
  title: Azure Route Server overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure Route Server is a fully managed Azure service
- url: https://learn.microsoft.com/en-us/azure/virtual-network/nat-gateway/nat-overview
  title: Azure NAT Gateway overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - A NAT gateway doesn't permit unsolicited inbound connections from the internet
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
Une entreprise de médias exploite deux appliances réseau virtuelles de hub qui échangent des routes avec des charges de travail Azure. Une fenêtre de maintenance approche, et l’équipe réseau veut cesser de maintenir des routes statiques sur chaque appliance. Un sous-réseau d’application distinct a besoin d’adresses source sortantes prévisibles pour une liste d’autorisation de fournisseur. Vous devez déterminer où Azure Route Server intervient et si NAT Gateway répond au second besoin.
:::

## Ce que vous devez savoir

### Azure Route Server échange des routes

Azure Route Server est un service géré qui permet le routage dynamique entre une appliance réseau virtuelle et un réseau virtuel Azure. Il utilise le Border Gateway Protocol (BGP) pour échanger des routes avec les appliances réseau virtuelles prises en charge. L’appliance annonce des préfixes à Route Server, et Route Server peut annoncer à l’appliance les routes du réseau virtuel Azure. Cela réduit le besoin de maintenir manuellement les listes de routes sur l’appliance lorsque les préfixes des réseaux connectés changent.

Route Server est un service d’échange de routes du plan de contrôle. Il n’inspecte pas les paquets, ne filtre pas le trafic, ne fournit pas de traduction pour le trafic sortant vers Internet et ne remplace pas un pare-feu. La NVA reste responsable du transfert et de toute stratégie de sécurité. Une route apprise par BGP peut influer sur l’ensemble de routes, mais le plan de données nécessite toujours un prochain saut valide, le transfert par l’appliance et une sélection de route compatible au niveau du sous-réseau.

Une architecture courante place Route Server et les NVA dans un VNet hub. L’appliance établit une relation d’homologation avec Route Server à l’aide de BGP. L’architecture doit tenir compte de la configuration BGP prise en charge par le fournisseur de l’appliance ainsi que des exigences de déploiement d’Azure Route Server. Le déploiement nécessite un sous-réseau dédié nommé AzureRouteServerSubnet, avec le dimensionnement d’adresses requis et des contraintes de service. N’y placez pas de charges de travail sans rapport. Vérifiez les exigences actuelles de déploiement avant d’allouer la plage du hub.

Route Server est utile lorsqu’une NVA doit apprendre dynamiquement les routes d’un VNet Azure ou qu’Azure doit apprendre les routes annoncées par la NVA. Il n’est pas automatiquement nécessaire pour chaque architecture hub-and-spoke. Une topologie réduite et fixe peut être plus simple à gérer avec des UDR. Une topologie dynamique avec des préfixes ou des appliances qui changent peut bénéficier de l’échange de routes, à condition que la NVA prenne en charge le comportement BGP requis.

### NAT Gateway fournit une traduction source sortante

Azure NAT Gateway est un service géré de connectivité sortante pour un sous-réseau. Il effectue la traduction d’adresses réseau source pour les flux sortants et utilise des adresses IP publiques associées ou un préfixe d’adresses IP publiques comme adresse source externe. Cette solution est utile lorsqu’un service externe exige un ensemble stable d’adresses source pour les ajouter à une liste d’autorisation. L’association au sous-réseau détermine quel trafic de charge de travail utilise NAT Gateway.

NAT Gateway n’accepte pas les connexions entrantes non sollicitées. Ce n’est ni un équilibreur de charge, ni un pare-feu entrant, ni un substitut à une passerelle VPN. Il ne sélectionne pas non plus des routes arbitraires via une NVA. Le routage et la traduction sortante sont des décisions liées, mais distinctes : une route détermine le prochain saut, tandis que NAT Gateway effectue la traduction sortante pour le trafic pris en charge provenant de son sous-réseau associé.

NAT Gateway peut utiliser plusieurs adresses IP publiques ou un préfixe afin d’offrir une capacité SNAT sortante. L’ensemble des adresses source externes est ainsi explicite, mais le partenaire qui les utilise doit autoriser chaque adresse attribuée. Si la stabilité des adresses est importante, évitez de dépendre d’une adresse que l’équipe pourrait ensuite détacher. Documentez la propriété des ressources et mettez à jour les listes d’autorisation des partenaires avant de modifier les ressources d’adresses IP publiques associées.

Lorsqu’un sous-réseau dispose de plusieurs mécanismes de sortie, déterminez lequel régit le flux. Azure décrit NAT Gateway comme la méthode sortante privilégiée lorsqu’elle est associée à un sous-réseau. Ne déduisez pas le chemin effectif du seul schéma. Vérifiez les tables de routage, les associations de sous-réseaux, les exigences de pare-feu et l’adresse source observée par la destination. Si la stratégie exige une inspection centralisée, acheminez le trafic via l’architecture de pare-feu prévue et vérifiez si NAT Gateway doit se trouver au niveau du sous-réseau de charge de travail ou à un autre point de sortie.

### Choisir selon le problème de transfert

Route Server répond au besoin d’échange dynamique de routes entre Azure et une NVA. NAT Gateway répond au besoin de traduction source sortante et de capacité SNAT évolutive. Un pare-feu applique des stratégies d’inspection et de filtrage. Une passerelle VPN ou ExpressRoute fournit une connectivité privée à des réseaux externes. Ces services peuvent coexister, mais aucun ne doit être choisi simplement parce que le besoin mentionne le mot réseau.

| Besoin | Service ou fonctionnalité adapté | Ce qu’il ne fait pas |
| --- | --- | --- |
| Échanger des routes dynamiquement avec une NVA | Azure Route Server avec BGP | N’inspecte pas les paquets et ne traduit pas les adresses source |
| Fournir à un sous-réseau des adresses source publiques sortantes prévisibles | NAT Gateway avec des ressources d’adresses IP publiques | N’accepte pas de nouveaux flux entrants et ne filtre pas le trafic applicatif |
| Inspecter le trafic et l’autoriser ou le refuser | Pare-feu ou NVA configurée | N’annonce pas automatiquement toutes les routes sans configuration de routage |
| Accéder en privé au réseau d’un site | Passerelle VPN ou ExpressRoute | Ne fournit pas de pool SNAT général pour l’accès à Internet |

## Fonctionnement en pratique

L’entreprise de médias utilise 10.50.0.0/16 pour son hub et ses réseaux de charge de travail. Le fournisseur de la NVA prend en charge BGP et annonce une route de synthèse de la succursale. Les ingénieurs déploient Route Server dans le sous-réseau Route Server dédié du hub, configurent le pair BGP de l’appliance et vérifient que les préfixes Azure et de la succursale attendus apparaissent des deux côtés. Ils examinent ensuite les routes effectives sur la carte réseau d’une charge de travail de test pour confirmer le prochain saut sélectionné vers une destination de la succursale.

L’application sortante a un besoin différent. Le fournisseur n’accepte le trafic que depuis une adresse source publique approuvée. L’équipe crée une adresse IP publique Standard ou un préfixe d’adresses IP publiques, crée un NAT Gateway, associe la ressource d’adresses et associe NAT Gateway au sous-réseau de l’application. Un test contrôlé depuis l’application confirme l’adresse source publique observée par le fournisseur. L’équipe consigne cette valeur dans le ticket de liste d’autorisation avant de déplacer les charges de travail de production.

Un flux de travail CLI peut créer les ressources NAT Gateway. Les noms et la région doivent correspondre au plan de déploiement :

```bash
az network public-ip create \
  --resource-group rg-edge-prod \
  --name pip-egress-prod \
  --location eastus \
  --sku Standard \
  --allocation-method Static

az network nat gateway create \
  --resource-group rg-edge-prod \
  --name nat-app-prod \
  --location eastus \
  --public-ip-addresses pip-egress-prod

az network vnet subnet update \
  --resource-group rg-app-prod \
  --vnet-name vnet-app-east \
  --name snet-workers \
  --nat-gateway nat-app-prod
```

L’ingénieur valide les associations de ressources dans le portail et teste une connexion sortante réelle. La création de NAT Gateway ne prouve pas que le bon sous-réseau l’utilise, qu’une stratégie de pare-feu autorise la connexion ou qu’une liste d’autorisation tierce a été mise à jour. Chacun de ces éléments constitue un contrôle d’acceptation distinct.

Pour Route Server, vérifiez l’état de l’homologation BGP et les routes annoncées sur la NVA. Examinez ensuite les routes apprises par Azure et les routes effectives d’une VM dans le sous-réseau visé. Si la route est présente, mais que le trafic échoue, vérifiez le transfert de la NVA et la stratégie de pare-feu au lieu de modifier BGP à répétition. Si une UDR statique remplace la route apprise prévue, révisez délibérément l’architecture de routage, puis testez de nouveau le sens retour.

Le dossier de modification doit distinguer les éléments de preuve du plan de contrôle de ceux du plan de données. Une session BGP à l’état established confirme une adjacence de routage, pas l’accessibilité de l’application. Une association NAT Gateway confirme la configuration du sous-réseau, pas la réussite d’une connexion applicative. Pendant la fenêtre de modification, recueillez les sorties de routage, les journaux de l’appliance et l’adresse de sortie observée afin de disposer d’une référence claire pour un retour arrière.

:::predict Deux NVA de hub échangent des routes BGP avec Azure, et un sous-réseau de charge de travail a besoin d'une adresse source de sortie stable pour une liste blanche fournisseur. Quels services répondent à ces deux besoins ?

Utilisez Azure Route Server pour échanger dynamiquement les routes avec les NVA compatibles BGP, puis vérifiez les routes apprises et effectives. Utilisez un NAT Gateway avec la ressource d'adresse IP publique approuvée pour l'adresse source de sortie du sous-réseau de charge de travail. Route Server n'est pas une appliance de transfert de paquets, et NAT Gateway ne fournit pas de connectivité entrante ni ne remplace la stratégie du pare-feu.
:::

```oca-lab
{
  "id": "az700-core3b-route-egress-v1",
  "type": "branch",
  "title": "Associer l'échange de routes et l'identité de sortie au besoin",
  "start": "routes",
  "nodes": {
    "routes": {
      "prompt": "Le NVA du hub prend en charge BGP et l'équipe veut arrêter de gérer des routes statiques sur chaque appliance. Que doit-elle évaluer ?",
      "choices": [
        {
          "label": "Déployer Azure Route Server dans son sous-réseau dédié, configurer le pair BGP et vérifier les préfixes annoncés et appris.",
          "verdict": "best",
          "outcome": "L'échange de routes peut être examiné à partir des traces de l'appliance et des routes Azure.",
          "explain": "Route Server échange des routes ; le NVA continue de transférer les paquets et d'appliquer sa propre stratégie.",
          "next": "egress"
        },
        {
          "label": "Utiliser NAT Gateway pour distribuer les routes BGP du NVA aux charges de travail Azure.",
          "verdict": "avoid",
          "outcome": "Le besoin d'échange de routes reste insatisfait.",
          "explain": "NAT Gateway fournit la traduction de source en sortie et n'est pas un service d'échange de routes BGP."
        }
      ]
    },
    "egress": {
      "prompt": "Un sous-réseau distinct a besoin d'une adresse source publique prévisible pour une liste blanche fournisseur. Quelle configuration le propriétaire doit-il valider ?",
      "choices": [
        {
          "label": "Associer un NAT Gateway et son adresse IP ou préfixe public Standard approuvé au sous-réseau applicatif, puis confirmer l'adresse de sortie observée.",
          "verdict": "best",
          "outcome": "Le fournisseur peut autoriser l'adresse source réellement utilisée par le sous-réseau.",
          "explain": "L'association de la ressource et un test de sortie contrôlé vérifient l'identité de sortie configurée."
        },
        {
          "label": "Compter sur Route Server pour stabiliser l'adresse source de sortie du sous-réseau.",
          "verdict": "avoid",
          "outcome": "L'exigence d'adresse de sortie n'est pas satisfaite par le seul échange de routes.",
          "explain": "Route Server échange des routes ; il n'assure pas la traduction d'adresse source NAT."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Traiter Route Server comme une appliance de transfert de paquets. La NVA continue de transférer le trafic et d’appliquer sa propre stratégie.
- Déployer Route Server sans avoir vérifié les exigences de son sous-réseau dédié. Réservez l’espace d’adressage approprié avant que le hub ne soit saturé.
- Choisir Route Server pour un ensemble de routes statique et réduit que des UDR peuvent gérer clairement. Adaptez le service à la fréquence de changement des routes et aux responsabilités opérationnelles.
- S’attendre à ce que NAT Gateway fournisse une connectivité entrante. Il sert aux flux sortants et à la traduction source.
- Supposer que NAT Gateway remplace un pare-feu ou force le trafic à passer par l’inspection. Vérifiez séparément le chemin de routage et de stratégie sélectionné.
- Mettre à jour la liste d’autorisation d’un partenaire avec une seule adresse alors que NAT Gateway peut utiliser un ensemble d’adresses. Coordonnez toutes les adresses publiques associées.
:::

:::exam-lens Points clés pour l’examen
- Identifier l’échange de routes BGP entre une NVA et Azure comme cas d’utilisation de Route Server.
- Distinguer l’échange dynamique de routes de l’inspection et du transfert de paquets.
- Choisir NAT Gateway lorsqu’un sous-réseau a besoin d’une connectivité sortante gérée et d’adresses source publiques connues.
- Écarter NAT Gateway pour l’accès entrant non sollicité ou le filtrage par pare-feu.
- Vérifier séparément l’apprentissage des routes, les routes effectives, l’association au sous-réseau et le chemin retour.
:::

## Résumé

- Route Server échange des routes avec les NVA prises en charge à l’aide de BGP.
- La NVA continue de transférer les paquets et d’appliquer sa propre stratégie.
- NAT Gateway fournit une traduction source sortante gérée pour un sous-réseau associé.
- NAT Gateway ne fournit pas d’accès entrant et ne remplace pas les contrôles d’inspection.
- Validez séparément la configuration du plan de contrôle et le comportement réel du trafic.
