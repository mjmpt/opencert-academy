---
id: az700-l-core-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: fr
title: Connecter des VNets et contrôler le trafic avec le peering et les routes
summary: Utilisez le peering de VNet, le transit de passerelle, le chaînage de services et les itinéraires définis par l’utilisateur pour créer
  et dépanner des chemins de trafic maîtrisés.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-peering-overview
  title: Virtual network peering (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - keeping all traffic on Microsoft's private backbone infrastructure
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-udr-overview
  title: User-defined routes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - You can override some of the Azure system routes with custom routes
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
Un prestataire de santé régional transfère son application de gestion des demandes de remboursement vers Azure. Le VNet de l’application doit accéder à un VNet de services partagés et envoyer le trafic destiné à l’inspection par un pare-feu virtuel situé dans le hub. Un schéma de peering direct semble fonctionner, mais le trafic d’un spoke ne peut pas atteindre un second spoke en passant par le hub. Vous devez expliciter le modèle de transfert avant la fenêtre de changement.
:::

## Ce qu’il faut savoir

### Le peering fournit une connectivité privée directe

Le peering de réseaux virtuels Azure connecte deux VNets sur le réseau principal Microsoft. Les VNets restent des ressources distinctes, mais leurs espaces d’adressage deviennent accessibles via la relation de peering, selon les itinéraires effectifs et les règles de sécurité. Le peering est utile lorsque les charges de travail ont besoin d’une connectivité privée à faible latence sans passerelle VPN entre les VNets. Il ne fusionne ni les espaces d’adressage, ni les limites des sous-réseaux, ni les groupes de sécurité réseau.

Le peering n’est pas transitif. Si le VNet A est appairé avec le VNet hub B, et que B est appairé avec le VNet C, A n’obtient pas automatiquement un itinéraire vers C via B. Ce comportement évite de confondre un schéma avec deux lignes de peering avec un routeur généraliste. Si les spokes doivent communiquer, mettez en œuvre une conception de transfert explicite, par exemple une appliance réseau virtuelle (NVA) dans le hub avec des itinéraires définis par l’utilisateur, ou utilisez une architecture de connectivité gérée qui prend en charge la propagation d’itinéraires requise.

Avant de créer un peering, vérifiez que les deux VNets utilisent des préfixes issus des plages allouées par l’organisation et que les paramètres de connexion correspondent au sens de trafic prévu. Le peering est représenté par des ressources jumelées. Chaque côté possède ses propres paramètres et son propre état. Coordonnez l’approbation lorsque la propriété est répartie entre plusieurs équipes.

### Transit de passerelle et chaînage de services

Un peering peut autoriser un VNet à utiliser une passerelle située dans le VNet appairé. Le VNet qui possède la passerelle active le transit de passerelle sur son peering. Le VNet qui utilise cette passerelle active l’utilisation de la passerelle distante. C’est ce qu’on appelle le transit de passerelle. Cette configuration peut centraliser la connectivité aux réseaux locaux, mais elle ne transforme pas le hub en routeur de transit général pour tous les spokes appairés.

Le chaînage de services achemine le trafic d’un spoke via un service situé dans un autre VNet, souvent un pare-feu ou une NVA. Le peering fournit le chemin privé entre les VNets. Les tables de routage déterminent si un sous-réseau envoie le trafic concerné vers l’appliance. Le transfert IP doit également être activé sur l’interface réseau de l’appliance, et son système d’exploitation ou sa configuration d’appliance virtuelle doit transférer les paquets. Un itinéraire vers une appliance ne suffit pas si celle-ci ne peut pas transférer le trafic ou si le chemin de retour est différent.

Pour le transit de passerelle, vérifiez les deux côtés du peering et les annonces d’itinéraires de la passerelle. Pour le chaînage de services via une NVA, vérifiez la table de routage du spoke, le paramètre de transfert de l’appliance, les groupes de sécurité réseau, la stratégie du pare-feu et l’itinéraire de retour. Ces contrôles répondent à des problèmes différents. Le peering établit l’accessibilité, un itinéraire choisit le prochain saut, et l’appliance applique son propre comportement de transfert et d’inspection.

### Gérer la topologie à grande échelle avec Azure Virtual Network Manager

Azure Virtual Network Manager centralise le regroupement et la configuration des VNets sur plusieurs abonnements et locataires. Les groupes réseau définissent les VNets qui participent à une topologie. Une configuration de connectivité peut définir une topologie maillée ou hub-and-spoke, puis être déployée dans le périmètre prévu. Cette solution est utile lorsqu’une organisation doit gérer une topologie cohérente sur de nombreux abonnements, plutôt que de créer chaque peering manuellement.

Une configuration hub-and-spoke établit la connectivité entre les spokes et un hub. Selon les paramètres choisis, les spokes peuvent aussi bénéficier d’une connectivité directe entre eux, et un spoke peut utiliser la passerelle du hub. Il s’agit d’un paramètre explicite de topologie gérée, et non d’une modification de la règle générale selon laquelle le peering seul n’est pas transitif. Avant le déploiement, vérifiez l’appartenance aux groupes, les choix de topologie, le périmètre de déploiement et les connexions obtenues. Virtual Network Manager coordonne la connectivité. Les UDR et les appliances déterminent toujours l’inspection du trafic et le choix des itinéraires lorsque cela est nécessaire.

### Les itinéraires définis par l’utilisateur contrôlent les prochains sauts des sous-réseaux

Azure crée des itinéraires système pour les réseaux connectés et les comportements de la plateforme. Une table de routage avec des itinéraires définis par l’utilisateur (UDR) peut remplacer les itinéraires système applicables à un sous-réseau. Un itinéraire comprend un préfixe d’adresse et un type de prochain saut, ainsi qu’une adresse de prochain saut lorsqu’elle est requise. Associez la table de routage au sous-réseau dont le trafic sortant doit suivre ce chemin. Les tables de routage ne s’attachent pas à un VNet entier comme une stratégie de routage unique.

Les types de prochain saut habituels comprennent Virtual network, Virtual network gateway, Internet et Virtual appliance. Un itinéraire vers une appliance virtuelle indique l’adresse IP privée de l’appliance. Le prochain saut choisi doit correspondre au chemin prévu et être accessible. Par exemple, un itinéraire par défaut 0.0.0.0/0 vers un pare-feu du hub envoie le trafic IPv4 non associé à un itinéraire plus précis vers ce pare-feu, tandis qu’un itinéraire plus spécifique peut préserver un chemin direct pour un préfixe donné. La correspondance du préfixe le plus long sélectionne l’itinéraire applicable le plus spécifique. En cas de préfixes identiques, les règles de sélection d’itinéraires Azure s’appliquent et doivent être vérifiées dans les itinéraires effectifs.

Le tunneling forcé est une conception de routage dans laquelle le trafic destiné à Internet est envoyé vers un réseau local ou un point d’inspection, plutôt que directement vers Internet. Un UDR peut diriger 0.0.0.0/0 vers une passerelle de réseau virtuel ou une NVA, mais vérifiez les exigences de la plateforme pour le sous-réseau. Certains services gérés nécessitent des itinéraires ou des points de terminaison de service spécifiques, et les paramètres de propagation des itinéraires peuvent affecter l’ensemble des itinéraires effectifs. Ne partez pas du principe qu’un itinéraire par défaut remplace tous les comportements propres à la plateforme.

La propagation des itinéraires appris par la passerelle peut être activée ou désactivée sur une table de routage. La désactivation de la propagation peut empêcher l’apparition des itinéraires de la passerelle dans les itinéraires effectifs du sous-réseau. Cela peut être utile dans les conceptions volontairement isolées, mais aussi interrompre une connectivité attendue. Après avoir associé une table, examinez les itinéraires effectifs sur une interface réseau. La liste des itinéraires configurés n’est qu’une donnée d’entrée. La vue des itinéraires effectifs montre le résultat combiné pertinent pour cette interface.

### Dépanner en suivant le chemin des paquets

Commencez par les adresses IP source et destination, puis identifiez le sous-réseau de chaque interface. Déterminez l’itinéraire attendu à la source, puis vérifiez l’itinéraire effectif et le prochain saut. Vérifiez que le peering est connecté et que les plages d’adresses ne se chevauchent pas. Si l’itinéraire pointe vers un pare-feu, confirmez que celui-ci dispose d’un itinéraire vers la destination et que sa stratégie de sécurité autorise le flux. Enfin, testez le chemin de retour. La réussite de l’itinéraire sortant ne prouve pas que la destination peut répondre via un chemin compatible.

Les outils Network Watcher permettent d’isoler les différentes couches. IP flow verify détermine si les règles de groupe de sécurité réseau autorisent ou refusent un paquet pour une interface et un flux spécifiés. Next hop indique le prochain saut sélectionné par Azure depuis l’interface réseau d’une machine virtuelle vers une adresse de destination. Connection troubleshoot teste la connectivité entre une machine virtuelle Azure et une cible, et peut signaler un problème sur le chemin. Utilisez l’outil dont la fonction correspond au problème. Un résultat autorisé par le NSG ne prouve pas que DNS résout le nom, que le pare-feu autorise le trafic ou que la destination écoute sur le port.

## Fonctionnement en pratique

Un sous-réseau spoke à 10.42.1.0/24 doit envoyer le trafic destiné à la base de données des demandes de remboursement, à l’adresse 10.80.4.10, via une NVA du hub à l’adresse 10.40.1.4. Le hub et le spoke sont appairés, et la table de routage du spoke est associée au sous-réseau de l’application. Un itinéraire correspondant au préfixe de la base de données dirige les paquets vers la NVA. Dans Azure CLI, la table de routage et l’itinéraire peuvent être créés comme suit :

```bash
az network route-table create \
  --resource-group rg-network-prod \
  --name rt-claims-spoke \
  --location eastus

az network route-table route create \
  --resource-group rg-network-prod \
  --route-table-name rt-claims-spoke \
  --name claims-db-via-hub-nva \
  --address-prefix 10.80.4.0/24 \
  --next-hop-type VirtualAppliance \
  --next-hop-ip-address 10.40.1.4

az network vnet subnet update \
  --resource-group rg-claims-prod \
  --vnet-name vnet-claims-east \
  --name snet-app \
  --route-table rt-claims-spoke
```

Les commandes créent et associent des ressources du plan de contrôle. Elles ne configurent pas le transfert des paquets sur la NVA, n’autorisent pas le trafic dans le pare-feu et ne créent pas le peering. Ces tâches constituent des éléments de changement distincts. Avant le déploiement, vérifiez que 10.40.1.4 est bien l’interface de l’appliance prévue, que le préfixe de l’itinéraire n’est pas plus large que nécessaire et que la NVA dispose d’un itinéraire vers 10.80.4.0/24.

Après l’association, consultez les itinéraires effectifs de l’interface de la machine virtuelle dans le portail, dans la zone de support et de dépannage de l’interface réseau, ou interrogez la table de routage via Azure CLI. Next hop de Network Watcher peut confirmer le prochain saut sélectionné pour une destination. Exécutez IP flow verify séparément lorsqu’un NSG peut bloquer le paquet. Consignez l’adresse IP source, l’adresse IP de destination, le protocole et le port de destination dans le ticket pour rendre le test reproductible.

La revue teste ensuite un flux représentatif dans les deux sens. Depuis la machine virtuelle, une tentative de connexion TCP à l’adresse de la base de données doit passer par la NVA. Sur la NVA, les journaux doivent afficher les adresses source et destination correspondantes. Le sous-réseau de la base de données doit disposer d’un itinéraire de retour vers le spoke, soit via le comportement de peering attendu, soit via un itinéraire correspondant vers l’appliance, selon la topologie. Si le paquet de retour contourne un pare-feu à état, la connexion d’origine peut échouer même si le paquet aller a été accepté.

| Choix de conception | À utiliser lorsque | Vérifications avant approbation |
| --- | --- | --- |
| Peering direct de VNet | Deux VNets ont besoin d’une connectivité privée et n’ont pas besoin d’un saut de transit | Préfixes sans chevauchement, états des deux peerings, NSG et itinéraires effectifs |
| Transit de passerelle | Un spoke doit utiliser la passerelle VPN ou ExpressRoute d’un VNet appairé | Transit activé du côté de la passerelle, utilisation de la passerelle distante activée du côté du spoke |
| Chaînage de services via une NVA | Le trafic doit passer par un service d’inspection ou une appliance personnalisée | Association UDR, transfert IP, stratégie de l’appliance et chemin de retour symétrique |
| UDR vers une passerelle | Un sous-réseau nécessite un itinéraire délibéré vers une passerelle locale | Propagation des itinéraires de la passerelle, objectif de tunneling forcé et contraintes propres aux services |

:::predict Le spoke de réclamations `10.42.1.0/24` dispose d'une route vers `10.80.4.0/24` via le NVA du hub `10.40.1.4`, mais la connexion échoue après que le chemin aller atteint l'appliance. Que doit vérifier le responsable du changement avant de modifier la route ?

Confirmez que la table de routage est associée au sous-réseau source, que l'interface et la stratégie du NVA autorisent le flux prévu et que la route de retour côté base de données traverse le chemin d'inspection compatible du hub. Comparez les routes effectives et les traces de l'appliance dans les deux sens. Une entrée de route ou l'état du peering ne garantit pas une connectivité de bout en bout.
:::

:::warning Pièges courants
- Supposer que le peering avec le hub connecte automatiquement les spokes. Le peering n’est pas transitif, il faut donc ajouter une architecture de routage explicite.
- Considérer le peering comme un pare-feu. Les groupes de sécurité réseau et les règles de l’appliance contrôlent toujours le trafic.
- Ajouter un UDR sans associer sa table de routage au sous-réseau source. L’itinéraire n’a alors aucun effet sur ce sous-réseau.
- Envoyer le trafic vers une NVA sans activer le transfert ou autoriser le flux dans sa stratégie. Vérifiez les paramètres de l’appliance et de son interface Azure.
- Dépanner uniquement l’itinéraire aller. L’inspection à état nécessite souvent un chemin de retour compatible.
- Considérer un résultat NSG autorisé comme une preuve de bout en bout. Vérifiez séparément DNS, le routage, la stratégie du pare-feu, l’état de l’écouteur et l’itinéraire de réponse.
:::

:::exam-lens Points clés pour l’examen
- Reconnaître que le peering de VNet n’est pas transitif et nécessite des espaces d’adressage sans chevauchement.
- Choisir les paramètres de transit de passerelle lorsqu’un spoke doit utiliser la passerelle d’un VNet appairé.
- Utiliser les UDR pour choisir un prochain saut pour un sous-réseau et déterminer où associer la table de routage.
- Distinguer le peering direct du chaînage de services via une NVA.
- Choisir les diagnostics Network Watcher selon que la question porte sur le filtrage NSG, le prochain saut sélectionné ou la connectivité de bout en bout.
:::

## Résumé

- Le peering crée une connectivité privée directe, mais ne fournit pas de transit automatique via un hub.
- Le transit de passerelle partage la connectivité de passerelle via des paramètres de peering explicites.
- Les UDR modifient le prochain saut du trafic d’un sous-réseau lorsque la table de routage est associée.
- Le routage via une NVA nécessite le transfert, une stratégie et un chemin de retour valide.
- Les outils Network Watcher répondent à des questions de diagnostic différentes. Utilisez le résultat correspondant à la couche suspectée.
