---
id: az700-l-connectivity-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: fr
title: Routage des hubs virtuels et appareils virtuels réseau
summary: Contrôlez les tables de routage de Virtual WAN, la propagation et les chemins NVA tiers pour garantir un transit prévisible dans le cloud.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-virtual-hub-routing
  title: About virtual hub routing
  checked: '2026-12-12'
  expect:
  - The routing capabilities in a virtual hub are provided by a router
  - A virtual hub can contain multiple gateways
  - A route includes its name, a label, a destination type
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/about-nva-hub
  title: About NVAs in a Virtual WAN hub
  checked: '2026-12-12'
  expect:
  - Customers can deploy select Network Virtual Appliances
  - Not all Network Virtual Appliances in Azure Marketplace
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub/route-table?view=azure-cli-latest
  title: Azure CLI virtual hub route table reference
  checked: '2026-12-12'
  expect:
  - List all route tables in the virtual hub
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
Une entreprise de logiciels connecte des VNets de développement, de production et de services partagés à un hub Virtual WAN. Un NVA de pare-feu tiers inspecte le trafic entre certains niveaux applicatifs et un centre de données connecté par ExpressRoute. Après une mise à jour des routes, un spoke atteint le centre de données, mais le trafic retour n’arrive pas. L’ingénieur réseau doit examiner l’association des routes, leur propagation et le comportement du prochain saut sans envoyer chaque préfixe à travers le NVA.
:::

## Ce qu’il faut savoir

### Le routeur du hub assure le transit

Un hub virtuel contient un routeur géré par Microsoft qui prend en charge le routage entre les passerelles et les réseaux virtuels connectés. Il peut assurer le transit entre les VNets et les passerelles connectés. La table de routage du hub représente les destinations et les prochains sauts utilisés par les ressources connectées au hub. Elle ne remplace pas l’examen des routes sur la carte réseau du spoke, le NVA, le routeur sur site et le sous-réseau de l’application.

Le routage du hub virtuel utilise des tables de routage et des étiquettes de route pour déterminer les routes associées à une connexion et celles qu’elle propage. L’association contrôle la table de routage utilisée par le trafic entrant via une connexion. La propagation contrôle les tables de routage qui apprennent les préfixes de la connexion. Il s’agit d’opérations distinctes. Une connexion peut utiliser une table de routage tout en propageant ses routes vers d’autres tables.

### L’association et la propagation des routes définissent une stratégie

Commencez par les exigences de trafic. Déterminez quels VNets, branches et passerelles doivent communiquer directement, lesquels doivent passer par l’inspection et lesquels doivent être isolés. Définissez ensuite des tables de routage et des étiquettes pour représenter ces groupes. Évitez une conception où toutes les connexions partagent une table par défaut simplement parce que c’est le paramètre initial le plus simple.

Une route contient un préfixe de destination et des informations sur le prochain saut. Lorsque plusieurs routes correspondent, la route sélectionnée dépend de la spécificité du préfixe et du comportement du routage. Une route propagée absente de la table attendue ne peut pas transporter le trafic. Une route qui pointe vers un NVA peut tout de même échouer si le NVA ne possède pas de route de retour, si une stratégie de sécurité bloque le flux ou si l’appliance n’est pas configurée selon le modèle d’intégration choisi.

Prévoyez des chemins symétriques lorsque l’inspection avec état est utilisée. Si le flux aller traverse le NVA, mais que la réponse le contourne, le pare-feu peut interrompre la session. Pour chaque flux requis, suivez la source, la destination, le prochain saut à l’aller et le prochain saut au retour. Vérifiez que la route aux deux extrémités est conforme à la stratégie d’inspection.

### Intégrer un NVA pour certains chemins cloud

Virtual WAN prend en charge l’intégration de NVA tiers dans un hub virtuel pour des modèles de connectivité et de sécurité. Le modèle de déploiement et les produits pris en charge déterminent comment l’appliance est provisionnée, mise à l’échelle et gérée. Suivez les instructions d’intégration à jour du fournisseur ainsi que la matrice de prise en charge Microsoft pour le produit choisi. Ne partez pas du principe qu’une machine virtuelle générique placée dans un hub bénéficie de la même intégration au routage géré qu’une offre NVA prise en charge.

Selon l’architecture et la configuration, le chemin du NVA peut servir à inspecter le trafic entre une branche et un VNet, entre deux VNets ou d’autres flux approuvés. Définissez les classes de trafic avant de modifier la propagation. Acheminez uniquement les destinations pertinentes via l’appliance. Maintenez l’accessibilité du trafic de gestion et d’intégrité, et fournissez des chemins de retour explicites. Si le NVA effectue une traduction d’adresses réseau source (SNAT), documentez les effets sur les journaux, les listes d’autorisation et le dépannage.

### Diagnostiquer en partant de l’état des routes

Lorsqu’un spoke ne peut pas atteindre une destination, vérifiez d’abord que la connexion au VNet est provisionnée et associée à la table de routage prévue. Vérifiez si le préfixe de destination apparaît dans cette table et si le prochain saut sélectionné correspond à la conception. Examinez ensuite la route et la stratégie du NVA, la passerelle en aval ou le routeur sur site, ainsi que la route de retour. Les routes effectives sur la carte réseau d’une machine virtuelle permettent de déterminer si les routes de sous-réseau, les routes système ou les UDR modifient le chemin attendu.

Network Watcher et les outils de dépannage des connexions peuvent aider à isoler les problèmes de chemin Azure, mais ils ne prouvent pas que la stratégie de l’appliance tierce autorise le flux. Recoupez les éléments de preuve des routes avec les journaux de session de l’appliance et les captures de paquets, lorsque cela est approuvé. Notez les horodatages et les détails du quintuple réseau pour que les équipes Azure et du fournisseur puissent rapprocher les éléments de preuve.

| Concept de configuration | Effet | Question de diagnostic |
| --- | --- | --- |
| Association de table de routage | Sélectionne la table utilisée par une connexion | Quelles routes cette source utilise-t-elle ? |
| Propagation des routes | Annonce les routes d’une connexion dans des tables | Quelles tables ont appris le préfixe de destination ? |
| Étiquette de route | Regroupe le comportement de propagation des connexions | La connexion prévue appartient-elle à ce groupe de propagation ? |
| Prochain saut NVA | Envoie le trafic sélectionné via une appliance | L’appliance dispose-t-elle des routes aller et retour ? |
| Stratégie de sécurité | Autorise ou refuse les flux au niveau de l’appliance | Les journaux indiquent-ils la règle et la session attendues ? |

## Fonctionnement en pratique

L’ingénieur choisit une machine virtuelle source précise dans le VNet de développement et une adresse de service dans le centre de données. Il examine la table de routage associée à la connexion au VNet et vérifie que le préfixe du centre de données y figure. Pour cette classe de trafic, la route sélectionnée doit pointer vers le NVA. Il examine ensuite la propre table de routage du NVA et confirme qu’une route mène au chemin connecté par ExpressRoute.

Pour le sens retour, l’ingénieur vérifie que le routeur du centre de données possède une route vers le préfixe de développement via le chemin du hub prévu. Il vérifie que la réponse empruntera le même chemin d’inspection avec état. Si ce n’est pas le cas, il corrige la propagation ou la stratégie de routage conformément à la topologie approuvée. Il valide avec une connexion TCP contrôlée et rapproche le flux du journal de session du NVA.

Le rapport de dépannage doit consigner les chemins précis :

```text
Flux : 10.30.4.12:éphémère -> 10.90.8.25:443
Association spoke : rt-app-inspection
Route de destination : 10.90.0.0/16 via hub NVA
Route de sortie NVA : 10.90.0.0/16 via chemin ExpressRoute
Route retour : 10.30.0.0/16 par le même chemin d’inspection du hub
Éléments : route effective VM, table de routes du hub, journal de session NVA
```

Les valeurs sont des exemples. Utilisez des adresses approuvées et évitez d’inclure des contenus de paquets sensibles dans un ticket. Après une modification, testez les deux sens ainsi qu’un deuxième flux applicatif. Vérifiez que les préfixes sans rapport avec la modification continuent d’emprunter les chemins prévus. Enregistrez les tables de routage avant et après afin qu’un retour arrière puisse rétablir les paramètres d’association ou de propagation précédents.

### Répertorier les tables de routage avec Azure CLI

Utilisez la commande des tables de routage du hub pour examiner les tables de stratégie disponibles. Cette requête est en lecture seule.

```bash
az network vhub route-table list \
  --resource-group rg-network \
  --vhub-name hub-neu \
  --output table
```

Examinez ensuite la table concernée et comparez ses préfixes et ses prochains sauts avec le flux de trafic prévu. La requête CLI ne valide ni la stratégie de sécurité propre au NVA ni le routage de retour.

:::predict Le flux `10.30.4.12:ephemeral -> 10.90.8.25:443` sélectionne `rt-app-inspection` et un prochain saut de destination via le NVA du hub, mais le spoke ne reçoit aucune réponse. Quels éléments du chemin l'opérateur doit-il comparer ensuite ?

Vérifiez la route de sortie du NVA vers `10.90.0.0/16`, les traces de session de l'appliance et la route de retour pour `10.30.0.0/16` via le même chemin d'inspection avec état. Comparez la table de routage du hub et la route effective de la VM au flux attendu avant de modifier la propagation ou l'association. La route aller seule ne prouve pas que le paquet de retour a emprunté un chemin compatible.
:::

:::warning Pièges courants
- Confondre l’association et la propagation. L’une sélectionne la table d’une connexion, l’autre détermine où ses routes sont apprises.
- Envoyer tous les préfixes via un NVA sans vérifier sa capacité ni les routes de retour. Limitez l’inspection au trafic requis.
- Supposer que la visibilité d’une route Azure prouve qu’un paquet a traversé l’appliance. Vérifiez la stratégie du NVA et les éléments de preuve de session.
- Ignorer le routage asymétrique à travers un pare-feu avec état. Suivez les deux sens.
- Déployer un modèle d’appliance générique non pris en charge et s’attendre à une intégration gérée au hub. Confirmez le produit et la méthode de déploiement pris en charge.
- Déboguer uniquement depuis la machine virtuelle source. Examinez aussi le hub, le NVA et la route de retour côté destination.
:::

:::exam-lens Points clés de l’examen
- Expliquer le routage du hub virtuel au moyen des tables, des associations, de la propagation et des étiquettes.
- Identifier la table de routage et le prochain saut qui doivent gérer un flux.
- Intégrer un NVA tiers pris en charge pour la connectivité cloud.
- Diagnostiquer les routes manquantes et les chemins de retour asymétriques.
- Conserver une inspection sélective et vérifier les effets sur les autres routes.
:::

## Résumé

- Le routeur du hub assure le transit entre les passerelles et les VNets connectés.
- L’association et la propagation contrôlent différentes parties du comportement des routes.
- L’intégration du NVA dépend du modèle de déploiement pris en charge.
- L’inspection avec état exige l’analyse des chemins aller et retour.
- Utilisez conjointement les tables de routage, les routes effectives et les journaux de l’appliance.
- Validez les modifications ciblées dans les deux sens et conservez les éléments de preuve nécessaires au retour arrière.
