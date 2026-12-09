---
id: ccst-l-1.3
exam: ccst-net
lang: fr
title: "Portée des réseaux LAN, WAN, MAN, CAN, PAN et WLAN"
summary: "Distinguer LAN, WAN, MAN, CAN, PAN et WLAN selon la géographie et la propriété, et associer les topologies physiques et logiques courantes."
---

## Scénario

Un petit commerçant dispose d'une caisse, d'un PC de bureau arrière et d'un terminal de paiement par carte dans une boutique. Il possède également une deuxième boutique à l'autre bout de la ville sur le même réseau d'opérateur et un serveur d'entrepôt que le personnel joint via un VPN. Un nouvel employé appelle tout « le réseau » et demande pourquoi le terminal de paiement fonctionne pendant une panne Internet alors que le serveur d'entrepôt ne répond plus. La notion de portée explique la différence. Le trafic local à l'intérieur de la boutique reste sur l'équipement local. Le trafic distant traverse les chemins de l'opérateur ou du VPN. L'examen attend des termes de portée précis : PAN au bureau, LAN dans un bâtiment, CAN sur un campus, MAN à l'échelle d'une ville, WAN sur de vastes zones et WLAN pour la couverture locale sans fil.

## Ce qu'il faut savoir

### Les termes de portée selon la géographie et le contrôle

Un réseau personnel, ou PAN (Personal Area Network), couvre quelques mètres autour d'une personne, généralement des liaisons Bluetooth entre un téléphone, un casque, une montre et un ordinateur portable. Un réseau local, ou LAN (Local Area Network), couvre un bâtiment ou un site contigu sous une administration unique. Un réseau de campus, ou CAN (Campus Area Network), relie plusieurs bâtiments d'une même organisation, comme un campus universitaire doté de sa propre fibre optique entre bâtiments. Un réseau métropolitain, ou MAN (Metropolitan Area Network), s'étend sur une ville, souvent construit par un opérateur comme service pour plusieurs clients. Un réseau étendu, ou WAN (Wide Area Network), couvre des régions ou des pays et utilise couramment des circuits d'opérateur, Internet ou des tunnels VPN par-dessus.

La portée concerne l'étendue et l'administration, et non une technologie unique. Un LAN peut être filaire, sans fil ou les deux. Un LAN domestique utilise les mêmes principes d'acheminement qu'un LAN d'entreprise. Un lien WAN peut être une fibre dédiée, un accès Internet haut débit, des données cellulaires ou une liaison satellite. La propriété compte pour le dépannage. À l'intérieur d'un LAN, l'organisation possède les commutateurs, le câblage et l'adressage. À travers un WAN, l'opérateur possède une partie du chemin : il faut donc recueillir des preuves aux points de démarcation et mentionner le circuit ou le service dans les tickets.

WLAN signifie LAN sans fil (Wireless LAN). Il s'agit d'un LAN dont la couche d'accès utilise la radio, généralement le Wi-Fi IEEE 802.11. Le mot WLAN ne signifie pas zone étendue, malgré la présence de la lettre W. Un WLAN à l'intérieur d'une boutique reste un LAN. Les données mobiles cellulaires constituent un service WAN sans fil fourni par un opérateur. Un PAN Bluetooth, un WLAN Wi-Fi, un LAN Ethernet filaire et un WAN d'opérateur sont quatre portées différentes qui peuvent toutes coexister simultanément sur un même ordinateur portable.

### Topologie physique et topologie logique

La topologie physique décrit la manière dont les appareils et les câbles sont réellement disposés. La topologie logique décrit la manière dont les trames circulent. Une topologie physique en étoile relie chaque appareil à un commutateur central, ce qui correspond au modèle habituel au bureau et à domicile. Une topologie en bus utilisait historiquement un câble partagé unique muni de terminateurs. Une topologie en anneau fait circuler les données en boucle. Une topologie maillée (mesh) relie de nombreux appareils par plusieurs chemins. Topologie physique et topologie logique peuvent différer : des appareils câblés en étoile sur un concentrateur partageaient un seul domaine de collision, et les anciens réseaux Ethernet se comportaient logiquement comme un bus partagé même lorsque le câblage ressemblait à une étoile.

Les liaisons point à point transportent le trafic entre exactement deux extrémités, comme deux routeurs reliés par un circuit loué ou deux bâtiments reliés par une paire de fibres. Les architectures multipoint partagent un support entre plusieurs stations. L'Ethernet commuté moderne est multipoint à l'échelle du LAN avec un commutateur arbitrant les trames, tandis que chaque lien d'accès est logiquement point à point entre l'hôte et le commutateur. Les questions d'examen testent souvent cette distinction avec des schémas. Comptez les câbles pour la forme physique. Suivez le chemin des trames pour le comportement logique.

Le choix de la topologie arbitre entre coût, résilience et simplicité. Le câblage en étoile est peu coûteux à étendre et une prise défectueuse affecte rarement les autres prises. Les conceptions en anneau et maillées ajoutent de la redondance de chemin au prix d'un coût et d'une complexité accrus. Les chaînes en guirlande (daisy chains) de petits commutateurs sont fréquentes sous les bureaux, mais créent des points de défaillance uniques où un commutateur débranché isole tout ce qui se trouve en aval. Dans un ticket, un schéma montrant des commutateurs de bureau en chaîne explique mieux des coupures intermittentes de toute une rangée que n'importe quel paramètre individuel sur un poste.

### Équipements et limites à chaque portée

À l'intérieur d'un LAN, les commutateurs de couche 2 transfèrent les trames selon l'adresse MAC et les équipements de couche 3 routent entre les sous-réseaux. Les points d'accès relient les clients Wi-Fi au LAN filaire. À l'intérieur d'un CAN, les commutateurs des bâtiments se connectent via des liens fédérateurs (backbone) et le routage décide entre les sous-réseaux du campus. À l'intérieur d'un MAN ou d'un WAN, les routeurs de l'opérateur et les routeurs d'extrémité du client se rencontrent à un point de démarcation (demarcation point). Le client contrôle l'équipement de son côté. L'opérateur contrôle le service au-delà du point de transfert. Connaître cette frontière indique au technicien ce qui peut être vérifié localement et ce qui doit être escaladé avec les détails du circuit.

L'adressage suit la portée. Un LAN utilise des plages d'adresses privées distribuées par le serveur DHCP local. Chaque site d'un WAN a besoin d'un plan de routage pour que ses sous-réseaux soient joignables et sans chevauchement. Deux succursales qui utilisent toutes deux `192.168.1.0/24` ne peuvent pas router l'une vers l'autre par IP seule sans acrobaties de NAT. Les conceptions VPN attribuent donc des sous-réseaux distincts par site. Les difficultés de réadressage lors de fusions d'entreprises proviennent généralement de plages privées qui se chevauchent, choisies indépendamment sur chaque site.

Les services cloud estompent la géographie sans supprimer la portée. Un ordinateur portable dans le LAN d'une boutique atteint une application cloud via un chemin WAN ou Internet. Depuis le poste de l'utilisateur, cela semble local. Du point de vue réseau, le trafic traverse la passerelle par défaut, un pare-feu, le NAT et le chemin d'un opérateur. Les mots de portée maintiennent un dépannage rigoureux : indiquez quelle portée chaque test a couverte, comme l'appairage PAN, l'association WLAN, la commutation LAN ou le routage WAN.

## Comment cela fonctionne en pratique

Schématisez le chemin du commerçant en texte ci-dessous. La caisse joint le terminal de paiement local sur le LAN de la boutique. Le PC du bureau arrière joint le serveur d'entrepôt à travers le VPN Internet.

```
Shop LAN
Till 192.168.20.11
Card terminal 192.168.20.12
Back office PC 192.168.20.20 /24
Default gateway 192.168.20.1

Across the WAN
Warehouse server 10.30.0.25 inside the VPN
Remote subnet 10.30.0.0/24
Tunnel peer at provider edge
```

La caisse et le terminal de paiement partagent un même domaine de diffusion : les trames locales n'ont donc besoin d'aucun routeur. Le serveur d'entrepôt se trouve dans un autre sous-réseau derrière un routeur et un tunnel : le PC envoie donc les paquets à sa passerelle par défaut. Si le terminal de paiement échoue alors que le commutateur du LAN de la boutique affiche des voyants de liaison, testez la prise locale et le port du commutateur. Si seul le serveur d'entrepôt échoue, testez la passerelle, le tunnel, les règles de pare-feu et le chemin de l'opérateur. Les étiquettes de portée transforment une plainte réseau vague en vérifications LAN et WAN distinctes avec des responsables différents.

| Portée | Étendue habituelle | Supports typiques | Contrôle |
| --- | --- | --- | --- |
| PAN | Quelques mètres autour d'une personne | Radio Bluetooth | Appareils personnels |
| LAN | Un bâtiment ou un site | Ethernet, Wi-Fi | Propriétaire du site |
| CAN | Plusieurs bâtiments proches | Dorsale en fibre optique | Une organisation |
| MAN | Zone urbaine | Service fibre d'opérateur | Opérateur et client |
| WAN | Région, pays, monde | Circuits loués, Internet, VPN | Opérateur et client |

## Pièges courants

- Appeler WLAN tout service sans fil, y compris les données cellulaires WAN.
- Entendre le mot étoile et répondre bus logique sans vérifier le comportement du commutateur.
- Utiliser des sous-réseaux qui se chevauchent sur deux sites puis accuser le tunnel VPN.
- Escalader vers l'opérateur pour une panne sur une prise locale située avant le point de démarcation.
- Traiter une application cloud comme locale au LAN simplement parce que son icône se trouve sur le bureau.

## Points clés de l'examen

- PAN correspond à la portée personnelle, LAN à un site, CAN à un campus, MAN à une zone métropolitaine et WAN à une zone étendue.
- WLAN est un LAN sans fil, limité à une couverture locale.
- La topologie physique compte le câblage, la topologie logique suit la circulation des trames.
- L'Ethernet câblé en étoile via un commutateur est le modèle LAN moderne courant.
- Les plans de sous-réseaux doivent rester uniques par site pour le routage WAN.

## Résumé

- La géographie, la propriété et le plan d'adressage définissent la portée.
- Un même ordinateur portable peut utiliser simultanément des chemins PAN, WLAN, LAN et WAN.
- L'accessibilité de la passerelle teste le LAN. L'accessibilité au-delà teste le routage et les services WAN.
- Les liaisons point à point joignent deux extrémités, tandis que les LAN commutés partagent un domaine de diffusion.
