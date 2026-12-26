---
id: az700-l-delivery-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-delivery-1
lang: fr
title: Choisir et configurer Azure Load Balancer pour le trafic régional
summary: Adapter la portée et la référence de Load Balancer à une charge de travail, puis définir délibérément le frontend, le backend, la sonde,
  la répartition de charge et le comportement sortant.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-overview
  title: What is Azure Load Balancer? (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - distribute Layer 4 TCP or UDP traffic
  - single point of contact for clients
  - flows are distributed according to configured
  - backend pool instances can be Azure virtual machines
- url: https://learn.microsoft.com/en-us/azure/load-balancer/load-balancer-custom-probe-overview
  title: Health probes in Azure Load Balancer (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - detects the health status of your application instances
  - sends a request to the instances to check
  - health probes support multiple protocols
  - the interval value determines how frequently the health probe checks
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
Une plateforme régionale de billetterie exécute son API sur un Virtual Machine Scale Set. Un déploiement doit maintenir le service accessible pendant le remplacement des instances, et l’équipe des opérations a besoin d’une adresse sortante stable pour la liste d’autorisation d’un partenaire de paiement. L’ingénieur réseau doit choisir la portée appropriée pour l’équilibrage de charge et définir séparément l’état de santé, la répartition entrante et la traduction sortante.
:::

## Ce qu’il faut savoir

### La frontière du service

Azure Load Balancer répartit les flux TCP ou UDP au niveau de la couche 4. Il n’inspecte pas les chemins HTTP, ne termine pas TLS et ne prend pas de décisions à partir d’un nom d’hôte. Un client accède à une adresse IP frontend et à un port. Une règle d’équilibrage de charge associe ce tuple frontend à un pool backend et à un port backend. Le service utilise une sonde d’intégrité pour déterminer quels membres du pool doivent recevoir de nouveaux flux. Le comportement des flux existants et la persistance des connexions sont distincts de la gestion des sessions applicatives. Ainsi, une conception qui nécessite le routage par chemin ou l’affinité par cookie relève d’un proxy applicatif tel qu’Application Gateway.

Le chemin des données comprend quatre éléments : la configuration de l’adresse IP frontend, le pool backend, la sonde d’intégrité et la règle. Une règle sans backend sain ne peut pas servir le trafic. Un pool backend sans règle ne reçoit aucun flux client via ce frontend. Indiquez explicitement le port d’écoute et le port backend dans les dossiers de modification. Un frontend sur TCP 443 peut être associé à un autre port backend si le service écoute réellement sur celui-ci, mais il ne déchiffre ni ne rechiffre TLS.

### Choix de la portée et de la référence

Utilisez un Load Balancer régional lorsque les instances backend se trouvent dans une seule région Azure et que vous avez besoin d’une IP virtuelle de couche 4 pour cette région. Un Load Balancer interrégional fournit un frontend global qui répartit le trafic vers des Load Balancers régionaux. Il ne remplace pas le plan de données régional : chaque région participante a toujours besoin d’un déploiement régional approprié et d’une capacité saine. La répartition interrégionale est utile pour la résilience régionale ou l’entrée globale en couche 4. Elle ne remplace pas la sélection de points de terminaison basée sur DNS lorsque les clients doivent résoudre des points de terminaison différents selon une stratégie géographique ou de performance.

Public et interne décrivent l’accessibilité du frontend. Un frontend public accepte le trafic des réseaux publics, sous réserve des autres contrôles de la conception. Un frontend interne utilise une adresse privée dans un réseau virtuel et dessert les appelants disposant d’une connectivité privée. Interne ne signifie pas qu’aucun routage ou contrôle d’accès n’est nécessaire. Le sous-réseau, les appariements, les routes et les règles de sécurité réseau déterminent toujours si un appelant peut atteindre le frontend.

La référence Standard est le choix par défaut approprié pour les nouvelles conceptions. Elle prend en charge l’ensemble moderne de fonctionnalités et un comportement sécurisé par défaut. Les ressources d’adresse IP publique et de Load Balancer de référence Basic ont été retirées en 2025. Un nouveau déploiement ne doit donc pas s’appuyer sur Basic. Le choix de la référence affecte également les fonctionnalités prises en charge, les types de backend, le comportement des zones et la compatibilité de la configuration. Vérifiez les contraintes régionales et de service en vigueur avant de modifier un frontend de production, car la migration de référence peut nécessiter un remplacement plutôt qu’un changement sur place.

### Règles, sondes et comportement des flux

Une règle d’équilibrage de charge définit le protocole et le port frontend, le port backend, le pool backend, la sonde et le comportement de répartition. Le paramètre de répartition contrôle l’affectation des nouveaux flux. Un hachage à cinq tuples utilise l’adresse IP source, le port source, l’adresse IP de destination, le port de destination et le protocole. Un mode d’affinité par IP source utilise moins de champs et peut maintenir un client dirigé vers un seul backend, mais la répartition peut être inégale lorsque de nombreux clients partagent une adresse source. Aucun des deux modes ne garantit l’état des sessions au niveau applicatif. Stockez l’état des sessions dans un service partagé ou utilisez une fonctionnalité de couche applicative si l’application en a besoin.

La sonde d’intégrité est un signal de disponibilité, pas un test synthétique complet. TCP vérifie si une connexion peut être établie. Les sondes HTTP ou HTTPS demandent un chemin et évaluent la réponse. L’application doit exposer un chemin qui reflète l’état de préparation pour ce trafic. Si une sonde vérifie uniquement qu’un processus accepte les connexions TCP, elle peut déclarer une instance saine alors que ses dépendances sont indisponibles. À l’inverse, une vérification trop stricte des dépendances peut retirer tous les backends pendant un incident affectant un service en aval partagé. Choisissez le protocole, le port, le chemin, l’intervalle et le seuil d’échec de la sonde en fonction du comportement de récupération du service.

Les règles NAT entrantes sont différentes des règles d’équilibrage de charge. Une règle NAT associe un port frontend donné à une instance et à un port backend donnés. Elle est utile pour les chemins d’administration directe ou de dépannage, même si l’accès d’administration devrait normalement passer par un service contrôlé tel que Bastion. Les règles NAT ne répartissent pas les requêtes entre un pool. Évitez d’attribuer le même protocole et port frontend à des règles incompatibles.

La connectivité sortante constitue également une conception distincte. Les règles sortantes explicites définissent la façon dont les instances backend utilisent un frontend public pour le SNAT. Cela rend l’adresse source sortante et la capacité en ports allouée plus prévisibles que si l’on s’appuie sur un comportement implicite. Estimez le nombre de connexions sortantes simultanées et la demande en ports SNAT. Si la charge de travail nécessite une connectivité sortante prévisible à grande échelle, comparez NAT Gateway aux règles sortantes de Load Balancer au lieu de supposer qu’une règle entrante fournit également l’accès sortant.

### Comparer les décisions

| Exigence | Choix de Load Balancer | Pourquoi ce choix convient |
| --- | --- | --- |
| Les clients privés ont besoin d’un point de terminaison TCP régional | Frontend régional interne | Le frontend est accessible par le routage privé |
| Les clients Internet ont besoin d’un point de terminaison TCP régional | Frontend régional public | Le frontend est adressable publiquement |
| Un point d’entrée de couche 4 couvre plusieurs régions | Load Balancer interrégional | Les Load Balancers régionaux restent les backends régionaux |
| Les requêtes client nécessitent un routage par URL ou par hôte | Application Gateway | Load Balancer n’inspecte pas les données applicatives HTTP |
| Un backend a besoin d’une correspondance de port entrant fixe | Règle NAT entrante | NAT associe un port frontend à une instance spécifique |
| Les backends ont besoin d’un comportement SNAT stable et explicite | Règle sortante explicite ou NAT Gateway | Le trafic sortant se configure séparément de la répartition entrante |

## Fonctionnement pratique

La plateforme de billetterie possède deux instances d’API dans un groupe de machines virtuelles identiques situé dans East US. L’API écoute sur TCP 8443, tandis que les clients se connectent sur TCP 443. Un point de terminaison de préparation renvoie HTTP 200 uniquement une fois que le processus a chargé sa configuration et peut traiter les requêtes. Le trafic client nécessite un frontend public Standard, et le partenaire de paiement exige une adresse source sortante connue.

L’opérateur crée d’abord un pool backend à partir du groupe de machines virtuelles identiques, puis configure la sonde sur le port d’écoute réel de l’API et sur le chemin de préparation. Une règle associe le frontend TCP 443 au backend TCP 8443. Cette correspondance explicite est utile : elle évite qu’un réviseur suppose que la machine virtuelle écoute sur 443. Dans le portail, la séquence équivalente est Load balancers, la ressource sélectionnée, Backend pools, Health probes et Load balancing rules. Le frontend est créé sous Frontend IP configuration. Les noms doivent identifier l’environnement et l’objectif, par exemple `fe-public-prod` et `probe-api-ready`.

Voici une configuration Azure CLI illustrative pour la règle :

```bash
az network lb rule create \
  --resource-group rg-ticketing-prod \
  --lb-name lb-ticketing-east \
  --name rule-https-api \
  --protocol Tcp \
  --frontend-port 443 \
  --backend-port 8443 \
  --frontend-ip-name fe-public-prod \
  --backend-pool-name pool-api \
  --probe-name probe-api-ready \
  --idle-timeout 15
```

La commande suppose que le Load Balancer, le frontend, le pool et la sonde existent déjà. Avant de l’appliquer, l’ingénieur vérifie que le frontend est Standard, que le pool contient le groupe de machines virtuelles identiques prévu et que le chemin de la sonde est accessible depuis le Load Balancer. Les règles de sécurité réseau du sous-réseau backend doivent autoriser la sonde et les flux de l’application. Une règle peut être syntaxiquement valide et ne disposer d’aucun membre sain si la sonde est bloquée ou si l’application renvoie un état inattendu.

Pour le trafic sortant du partenaire, l’ingénieur indique si la même adresse publique convient au SNAT et si la capacité en ports répond à la demande de connexions. Si une règle sortante est utilisée, son pool backend doit être le pool prévu et l’adresse publique frontend doit être celle approuvée par le partenaire. Si NAT Gateway est choisi, son association s’effectue au niveau du sous-réseau, et sa capacité d’adresses ainsi que les conséquences sur le routage sont vérifiées. Le partenaire doit ajouter à sa liste d’autorisation l’adresse réellement utilisée sur le chemin sortant, sans supposer qu’il s’agit du frontend client entrant.

Le déploiement se déroule par étapes. D’abord, déployez le point de terminaison d’intégrité et vérifiez sa réponse depuis un réseau autorisé. Ensuite, ajoutez un backend et vérifiez l’état de la sonde. Puis ajoutez la règle et testez l’écouteur public ainsi que le trafic sortant du partenaire. Enfin, augmentez la taille du pool et observez l’état de santé ainsi que la répartition des connexions. En cas de retour arrière, supprimez ou désactivez la nouvelle règle avant de modifier le frontend existant. Ne supprimez pas une adresse IP publique partagée qu’un autre service utilise encore.

:::predict L’API de gestion des tickets reçoit le trafic client sur TCP 443 en frontal, écoute sur TCP 8443 en backend et indique que tous les membres du pool sont défectueux depuis l’ajout d’une nouvelle sonde. Quels paramètres faut-il comparer pour isoler la cause probable avant de modifier la règle d’équilibrage ?
Vérifiez d’abord le protocole et le port de la sonde, le chemin de disponibilité, la réponse attendue et les règles de sécurité réseau depuis le sous-réseau Load Balancer. La correspondance des ports frontal et backend peut être correcte alors qu’une sonde visant le mauvais port ou chemin marque toutes les instances indisponibles. Confirmez que l’application renvoie sa réponse saine documentée au chemin configuré et que le pool backend contient le groupe d’instances prévu. Examinez ensuite l’état de la sonde et son association à la règle. Ne déduisez pas l’état du backend de l’état d’alimentation des VM et ne modifiez pas le SNAT sortant pour corriger un résultat de santé entrant. Quand un membre est sain, testez séparément l’écoute client et la sortie partenaire, car la distribution entrante et la traduction de source sortante ont des configurations distinctes.
:::

:::warning Erreurs courantes
- Choisir Load Balancer pour le routage par URL. Il traite les tuples de transport. Utilisez un service compatible avec HTTP lorsque le routage dépend de l’hôte ou du chemin.
- Considérer une sonde comme une transaction utilisateur complète. Une sonde doit indiquer que le backend est prêt sans qu’une panne d’une dépendance externe exclue toutes les instances.
- Supposer qu’une règle entrante donne aux instances un accès sortant. Configurez et vérifiez le SNAT séparément.
- Utiliser l’affinité par IP source à la place d’un état de session partagé. NAT, les proxys ou les réseaux d’opérateurs peuvent concentrer de nombreux utilisateurs derrière une seule adresse.
- Sélectionner un frontend interrégional sans Load Balancers régionaux et sans capacité régionale saine en backend.
- Réutiliser un port frontend de production dans une règle NAT entrante. Vérifiez l’unicité du protocole et du port avant le déploiement.
:::

:::exam-lens Points clés pour l’examen
- Associer la répartition TCP ou UDP de couche 4 à la portée appropriée de Load Balancer.
- Distinguer les frontends publics des frontends internes, ainsi que les conceptions régionales des conceptions interrégionales.
- Identifier le rôle d’un pool backend, d’une règle, d’un frontend et d’une sonde d’intégrité.
- Séparer les exigences d’équilibrage de charge, de NAT entrante et de SNAT sortant.
- Reconnaître quand le routage compatible avec HTTP nécessite Application Gateway à la place.
:::

## Résumé

- Load Balancer répartit les flux TCP et UDP au niveau de la couche 4.
- Le frontend, le pool backend, la sonde et la règle doivent correspondre sur les ports et les protocoles.
- Les choix public, interne, régional et interrégional répondent à des besoins différents d’accessibilité et de résilience.
- Les sondes déterminent l’admissibilité des backends. Elles doivent mesurer un état de préparation utile sans dépendre excessivement des services en aval.
- Le NAT entrant associe un port à une seule instance, tandis que le SNAT sortant nécessite sa propre conception.
- Standard est le choix actuel pour les nouveaux déploiements de Load Balancer.
