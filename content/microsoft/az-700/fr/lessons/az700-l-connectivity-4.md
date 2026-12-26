---
id: az700-l-connectivity-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: fr
title: Architecture, références SKU et services de hub Virtual WAN
summary: Choisir une architecture Virtual WAN et déployer des passerelles de hub à grande échelle adaptées aux besoins de connectivité des succursales
  et du cloud.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-about
  title: What is Azure Virtual WAN?
  checked: '2026-12-12'
  expect:
  - Azure Virtual WAN is a networking service that brings many networking
  - Connectivity automation from Virtual WAN Partner devices
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-site-to-site-portal
  title: Create a site-to-site connection using Virtual WAN
  checked: '2026-12-12'
  expect:
  - use Virtual WAN to connect to your resources
  - Create a virtual WAN Configure virtual hub Basic settings
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub?view=azure-cli-latest
  title: Azure CLI virtual hub reference
  checked: '2026-12-12'
  expect:
  - az network vhub list List virtual hubs. Extension GA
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
Un détaillant exploite 140 magasins, une équipe à distance et des charges de travail réparties dans plusieurs régions Azure. Chaque magasin dispose d’une appliance SD-WAN gérée, et l’équipe de sécurité souhaite centraliser l’inspection de certains trafics. La conception actuelle utilise des passerelles VPN configurées individuellement et de nombreuses routes maintenues manuellement. L’équipe plateforme évalue Virtual WAN et doit déterminer le SKU, la disposition des hubs et la capacité des passerelles adaptés aux exigences du service.
:::

## Ce que vous devez savoir

### Virtual WAN est une architecture d’orchestration et de transit

Azure Virtual WAN regroupe la connectivité des succursales, le VPN des utilisateurs distants, ExpressRoute, le transit VNet, le routage et les services de sécurité au sein d’une architecture basée sur des hubs. Une ressource Virtual WAN est le conteneur global du plan de contrôle. Un hub virtuel est une structure réseau régionale gérée par Microsoft qui héberge des passerelles et un routeur de hub. Les réseaux virtuels et les sites de succursale se connectent aux hubs en tant que spokes.

Virtual WAN est utile lorsqu’une organisation a besoin d’une connectivité gérée de façon centralisée entre de nombreuses succursales, de nombreux utilisateurs et plusieurs réseaux Azure. Il automatise certaines parties du modèle de connectivité, mais ne supprime ni la conception des routes, ni la planification des adresses, ni les dépendances aux fournisseurs, ni les tests opérationnels. Un hub n’est pas identique à un VNet géré par le client. L’espace d’adressage du hub doit être planifié pour éviter tout conflit avec les réseaux connectés.

### Basic et Standard répondent à des architectures différentes

Basic est conçu pour une architecture VPN site à site limitée. Standard prend en charge les capacités Virtual WAN plus étendues utilisées dans les conceptions de transit de production, notamment plusieurs types de passerelles, la connectivité VNet et le routage avancé des hubs. Vérifiez la matrice actuelle des fonctionnalités avant de choisir un SKU, car la disponibilité de certains services peut évoluer.

Le type de Virtual WAN est une décision qui engage le cycle de vie. Une conception nécessitant une connectivité VNet transitive, l’intégration d’ExpressRoute, l’accès des utilisateurs distants ou le routage avancé des hubs requiert généralement Standard. Ne supposez pas qu’un WAN Basic pourra ensuite fournir toutes les fonctionnalités Standard sans migration. Faites votre choix en fonction des services requis et du modèle de connectivité, et non simplement du nombre de sites.

### Les hubs sont régionaux et la capacité des passerelles est explicite

Créez des hubs dans les régions Azure où l’organisation a besoin de transit réseau. Déployez les types de passerelles requis dans chaque hub, par exemple VPN site à site, VPN point à site ou ExpressRoute. Un hub peut héberger plusieurs types de passerelles. Chaque passerelle dispose de sa propre configuration d’unités de mise à l’échelle et de son propre comportement en matière de capacité. Les unités de mise à l’échelle ne sont pas une mesure universelle commune à tous les types de passerelles. Utilisez donc les recommandations de dimensionnement correspondant au service concerné.

Estimez le nombre de succursales, la simultanéité des utilisateurs distants, le débit, le nombre de routes et la charge attendue en cas de basculement. Une passerelle dimensionnée uniquement selon l’utilisation moyenne peut être insuffisante lors d’un incident régional. Tenez compte du nombre de tunnels VPN et des capacités des appareils connectés dans les succursales. La présence d’une passerelle dans un hub ne rend pas tous les spokes accessibles tant que les associations, la propagation et l’intention de routage ne sont pas configurées.

### Choisissez délibérément les types d’architecture et les services

La topologie Virtual WAN peut s’organiser autour d’un hub unique ou de plusieurs hubs régionaux. Un hub unique réduit le nombre de structures, mais crée un domaine de défaillance et de distance plus vaste. Plusieurs hubs peuvent rapprocher le transit des charges de travail et des succursales, mais nécessitent des décisions claires sur les routes et les stratégies inter-hubs.

L’ensemble de services peut inclure la connectivité VPN, ExpressRoute, le transit VNet, Azure Firewall et des appliances virtuelles réseau tierces. Choisissez les services en fonction des flux de trafic. Par exemple, un magasin peut se connecter par SD-WAN à un hub VPN, tandis qu’un VNet d’application Azure se connecte au même hub pour le transit. Si l’inspection est obligatoire, acheminez le trafic concerné par le chemin Azure Firewall ou NVA choisi, puis vérifiez le routage de retour.

| Besoin | Élément de conception Virtual WAN | Question de conception |
| --- | --- | --- |
| Connectivité entre les succursales et Azure | Passerelle VPN site à site ou automatisation partenaire | Combien de sites et de tunnels doivent être pris en charge ? |
| Accès des employés à distance | Passerelle point à site | Quelle authentification et quelle capacité client sont nécessaires ? |
| Accès par circuit privé | Passerelle ExpressRoute | Quels circuits, régions et routes sont nécessaires ? |
| Transit VNet | Hub Standard et connexions VNet | Quels spokes peuvent communiquer, et par quel chemin ? |
| Inspection centralisée | Azure Firewall ou intégration NVA prise en charge | Quels préfixes de route doivent traverser l’inspection ? |
| Récupération régionale | Plusieurs hubs et chemins alternatifs testés | Que se passe-t-il si un hub ou une région devient indisponible ? |

## Fonctionnement en pratique

Le détaillant commence avec deux hubs Virtual WAN Standard proches de ses principales régions Azure. L’équipe réseau répertorie les emplacements des magasins, les types d’appareils des succursales, la simultanéité des utilisateurs, les préfixes des applications et les dépendances régionales. Elle identifie les magasins qui utilisent l’automatisation partenaire et ceux qui nécessitent des tunnels site à site configurés manuellement.

L’équipe plateforme crée la ressource Virtual WAN et les hubs régionaux avec des espaces d’adressage sans chevauchement. Elle déploie les passerelles VPN et ExpressRoute nécessaires, en sélectionnant les unités de mise à l’échelle à partir des recommandations de capacité actuelles et des pics mesurés. Chaque VNet est connecté au hub prévu. L’équipe définit ensuite les associations et la propagation des routes afin que les routes des magasins, des VNet et des utilisateurs distants ne soient visibles que là où cela est nécessaire.

Une feuille de travail opérationnelle peut consigner la conception :

```text
Référence SKU WAN : Standard
Région du hub : North Europe, préfixe du hub : 10.250.0.0/23
Connectivité des succursales : SD-WAN partenaire vers passerelle VPN site à site
Connectivité Azure : VNet spokes reliés au hub régional
Inspection : préfixes Internet et est-ouest sélectionnés via NVA
Validation : route de succursale, route effective VNet, chemin retour, basculement
```

Ces adresses et choix de services sont des exemples, pas des commandes de déploiement. Avant de créer les ressources, l’équipe vérifie la disponibilité dans les régions, la capacité des préfixes de hub, les options de mise à l’échelle des passerelles, les autorisations, les quotas et la disponibilité des fournisseurs. Elle crée une succursale pilote et un spoke de test, valide le trafic dans les deux sens, puis étend le déploiement par groupes contrôlés. La surveillance doit inclure l’état des tunnels, les changements de routes, les métriques des passerelles et l’accessibilité au niveau des applications.

### Examiner l’inventaire des hubs avec Azure CLI

Le groupe de commandes Virtual WAN est fourni par l’extension CLI virtual-wan. Répertoriez les hubs dans le groupe de ressources sélectionné avant de les comparer à la conception régionale :

```bash
az network vhub list --resource-group rg-network --output table
```

Cette commande d’inventaire est en lecture seule. Vérifiez la région et le préfixe d’adresse de chaque hub par rapport à la feuille de calcul de capacité et au registre IPAM.

### Cas pratique : transformer les besoins des magasins en tests de hub

Le nombre de 140 magasins du détaillant ne suffit pas à déterminer la capacité. Recueillez le nombre de connexions simultanées, la bande passante attendue, le sens du trafic, le placement régional des charges de travail et les flux qui doivent passer par l'inspection centralisée. Distinguez le transit magasin-Azure de l'accès des utilisateurs distants, car ils peuvent utiliser des services de passerelle et des stratégies différents. Définissez quelles tables de routage du hub reçoivent les préfixes des magasins et quels préfixes de charges de travail elles peuvent apprendre ; maintenez une limite explicite pour les flux qui ne doivent pas transiter vers un autre segment. Associez chaque charge de travail régionale au hub prévu et identifiez le comportement des routes en cas d'indisponibilité d'une région ou d'un chemin fournisseur. L'équipe plateforme doit réaliser un pilote avec des magasins représentatifs et une charge de travail contrôlée, inspecter les routes effectives et consigner le débit et les observations de basculement avant l'extension. Validez le chemin d'inspection avec du trafic de test approuvé et confirmez que le trafic non sélectionné suit la route documentée. Le dimensionnement et le SKU de la passerelle doivent découler de ces mesures et des fonctionnalités requises, pas d'une correspondance supposée avec le nombre de magasins. Cela fournit aux achats une décision justifiable et aux opérations une liste de migration reproductible.

:::predict Le détaillant compte 140 magasins SD-WAN, des charges de travail multirégionales et doit inspecter de manière centralisée certains flux ; de nombreuses routes VPN gérées manuellement deviennent difficiles à maintenir. Quelle conception Virtual WAN l'équipe doit-elle valider ?
Évaluez Virtual WAN Standard avec des hubs régionaux et une connectivité VPN/SD-WAN adaptée, puis définissez les tables de routage et les chemins d'inspection de sécurité pour les flux sélectionnés. Dimensionnez les passerelles selon les besoins et testez la joignabilité magasin-charge de travail et le comportement d'inspection avant de migrer les passerelles configurées manuellement.
:::
```oca-lab
{
  "id": "az700-connectivity-4-vwan-hub-review",
  "type": "branch",
  "title": "Planifier les hubs Virtual WAN pour les magasins distribués",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "Le détaillant compte 140 magasins SD-WAN, plusieurs régions Azure et certains flux à inspecter de manière centralisée. Quelle étape de conception vient en premier ?",
      "choices": [
        {
          "label": "Créer un seul grand hub et propager toutes les routes partout pour réduire l'administration.",
          "verdict": "avoid",
          "outcome": "Une propagation large peut autoriser du trafic entre des segments que les exigences de sécurité visaient à isoler.",
          "explain": "La centralisation doit inclure des limites de routage explicites. Définissez les tables de routage et les chemins autorisés au lieu de supposer qu'une propagation universelle est sûre."
        },
        {
          "label": "Cartographier les préfixes des magasins et des charges de travail, les besoins de rattachement régional, le trafic simultané et les flux nécessitant une inspection.",
          "verdict": "best",
          "outcome": "Le plan des hubs repose sur les besoins de connectivité, de segmentation et de capacité mesurable.",
          "explain": "Le nombre de magasins ne suffit pas à déterminer la taille du hub ou la stratégie de routage. Inventoriez les chemins et les besoins d'inspection avant de choisir le SKU et la capacité.",
          "next": "pilot"
        }
      ]
    },
    "pilot": {
      "prompt": "La disposition du hub est définie. Que faut-il démontrer avant de migrer tous les magasins ?",
      "choices": [
        {
          "label": "Migrer d'abord tous les magasins et attendre les tickets d'assistance pour découvrir les erreurs de routage ou les lacunes d'inspection.",
          "verdict": "avoid",
          "outcome": "Une erreur de routage ou d'inspection peut toucher tout le parc avant la validation de la conception.",
          "explain": "La plateforme a besoin d'un test contrôlé représentatif avant une migration importante. Vérifiez la joignabilité, la segmentation et le basculement pendant un pilote."
        },
        {
          "label": "Piloter des chemins de magasins représentatifs et vérifier les routes effectives, l'inspection sélectionnée, le débit et le basculement vers la région prévue.",
          "verdict": "best",
          "outcome": "Les opérations ont observé des preuves pour les chemins de service et le comportement de reprise avant la migration générale.",
          "explain": "Un pilote vérifie que la configuration correspond au routage réel et aux exigences de sécurité. Consignez les résultats par rapport à la charge de travail et aux objectifs de basculement."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Choisir Basic parce qu’il prend en charge un premier site, puis découvrir plus tard que des fonctionnalités Standard sont requises. Répertoriez tous les services prévus à court terme avant le déploiement.
- Considérer Virtual WAN comme une stratégie de routage automatique. Configurez et vérifiez les associations, la propagation et l’intention de routage.
- Réutiliser une plage VNet ou sur site pour un hub. Réservez un préfixe de hub unique dans IPAM.
- Dimensionner les passerelles uniquement selon le nombre de sites. Tenez compte du débit, des tunnels, de la simultanéité et des besoins en cas de basculement.
- Supposer que toutes les fonctionnalités Virtual WAN existent dans chaque région ou chaque SKU. Vérifiez la matrice de prise en charge actuelle.
- Construire un grand hub unique sans tester l’impact de sa défaillance régionale. Définissez des chemins de récupération et mettez-les à l’épreuve.
:::

:::exam-lens Points clés pour l’examen
- Choisir Basic ou Standard selon les exigences de connectivité et de routage.
- Faire correspondre les besoins des succursales, des utilisateurs distants, des circuits privés et des VNet aux services des hubs.
- Choisir les hubs régionaux et les types de passerelles adaptés à la topologie.
- Évaluer la capacité des passerelles selon les exigences propres à chaque service.
- Repérer les enjeux de planification des adresses, de conception des routes et de résilience régionale.
:::

## Résumé

- Virtual WAN centralise la connectivité autour d’une ressource globale et de hubs régionaux.
- Standard prend en charge des capacités de transit de production et de routage plus étendues que Basic.
- Les hubs hébergent des services de passerelle et connectent les succursales aux réseaux Azure.
- La capacité des passerelles dépend du type de passerelle et du profil réel du trafic.
- L’adressage, les routes, l’inspection et le basculement restent des tâches de conception explicites.
- Testez la connectivité pilote et validez les chemins de retour avant d’étendre le déploiement.
