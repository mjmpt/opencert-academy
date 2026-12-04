---
id: saa-l-3.4
exam: saa-c03
lang: fr
title: "Conception d'architecture réseau : structure VPC, adressage IP, routage, appairage et Transit Gateway"
summary: "Planifiez les plages CIDR et les niveaux de sous-réseaux VPC, et connectez de nombreux VPC avec l'appairage, Transit Gateway et les services partagés."
---

## Scénario

Un détaillant passe d'un compte AWS à douze, et chaque équipe a créé son propre VPC avec la même plage 10.0.0.0/16. Désormais, l'équipe des services partagés ne peut plus connecter les VPC, car des adresses qui se chevauchent ne peuvent pas être routées. Parallèlement, le réseau sur site doit atteindre tous les VPC, et un maillage rapide par appairage nécessiterait des dizaines de connexions. On vous demande de concevoir un plan d'adressage et une topologie capables d'évoluer jusqu'à cinquante VPC.

## Ce qu'il faut savoir

### Adressage VPC

Un VPC dispose d'un bloc CIDR IPv4 compris entre /16 et /28 (et peut avoir des blocs CIDR secondaires), ainsi que d'un bloc IPv6 facultatif. Les sous-réseaux utilisent une partie de la plage du VPC et résident dans une seule zone de disponibilité (AZ). AWS réserve cinq adresses IP dans chaque sous-réseau (les quatre premières et la dernière), de sorte qu'un /24 offre 251 adresses utilisables. Règles de planification :

- **Ne faites pas chevaucher** les plages entre les VPC ou avec les réseaux sur site que vous allez connecter. Utilisez les plages privées de la RFC 1918 : 10.0.0.0/8, 172.16.0.0/12 et 192.168.0.0/16.
- Planifiez la croissance : allouez des blocs plus grands que nécessaire (un /16 par VPC, un /20 ou /24 par sous-réseau) et réservez des plages par compte et par région dans un plan centralisé de gestion des adresses IP. **Amazon VPC IP Address Manager (IPAM)** suit et alloue les CIDR entre les comptes et les régions.
- Utilisez des **sous-réseaux distincts par niveau et par AZ** : public, application, données, et parfois des sous-réseaux pour les points de terminaison et la gestion. Dimensionnez les sous-réseaux selon le nombre d'ENI, car des services tels que Lambda dans un VPC, les pods EKS et les points de terminaison d'interface consomment des adresses.
- Envisagez IPv6 : les VPC à double pile évitent le NAT pour le trafic sortant IPv6 grâce à une passerelle Internet uniquement sortante.

### Routage

Chaque sous-réseau est associé à une table de routage. La route `local` est automatique. Ajoutez des routes vers une passerelle Internet, une passerelle NAT, une connexion d'appairage VPC, une passerelle de transit, une passerelle privée virtuelle, un point de terminaison VPC ou une interface réseau. La **correspondance du préfixe le plus long** l'emporte. Les routes ne sont pas transitives pour l'appairage : si A est appairé à B et B à C, A ne peut pas atteindre C via B. Les associations de périphérie et les tables de routage de passerelle permettent d'insérer des boîtiers d'inspection sur le chemin du trafic.

### Appairage VPC

Une **connexion d'appairage VPC** est une liaison privée point à point entre deux VPC, dans le même compte ou dans des comptes et régions différents. Le trafic reste sur le réseau AWS sans passerelle ni goulot d'étranglement de bande passante, et l'appairage dans une même région n'entraîne aucun coût horaire (des frais de transfert de données s'appliquent entre AZ et entre régions). Limites : pas de CIDR qui se chevauchent, pas de routage transitif, pas de routage de périphérie à périphérie via le VPN ou la passerelle Internet du pair, et chaque côté nécessite des routes et des règles de groupe de sécurité. L'appairage convient à un petit nombre de VPC. Avec N VPC, un maillage complet nécessite N(N-1)/2 connexions, ce qui devient ingérable (50 VPC nécessiteraient 1 225 connexions).

### AWS Transit Gateway

Une **passerelle de transit (Transit Gateway)** est un concentrateur régional qui relie des VPC, des connexions VPN et des passerelles Direct Connect selon un modèle en étoile. Chaque VPC crée une **pièce jointe (attachment)**. Le routage est contrôlé via des **tables de routage Transit Gateway**, qui permettent la segmentation, par exemple pour séparer la production du développement ou forcer le trafic à travers un VPC d'inspection. Propriétés :

- Routage transitif entre pièces jointes, si les tables de routage l'autorisent.
- Prise en charge de l'**appairage interrégional** entre passerelles de transit et du multicast.
- Partage entre comptes via AWS RAM.
- Facturation à l'heure par pièce jointe et par Go traité.
- Évolutivité jusqu'à des milliers de VPC, avec une bande passante élevée par pièce jointe VPC (soumise à une limite par pièce jointe).

| Fonctionnalité | Appairage VPC | Transit Gateway |
|---|---|---|
| Topologie | Point à point | En étoile |
| Transitif | Non | Oui, par table de routage |
| Échelle | Quelques VPC | Des centaines ou des milliers |
| Coût | Transfert de données uniquement (même région) | Heure par pièce jointe plus traitement des données |
| Inspection centrale | Difficile | Naturelle |
| Bande passante | Aucune limite de passerelle | Limite par pièce jointe |

### Autres modèles de connexion

**AWS PrivateLink** expose un service d'un VPC vers d'autres sous la forme d'un point de terminaison d'interface sans exposer tout le réseau, et sans contrainte de chevauchement CIDR. Il convient aux SaaS et aux services partagés consommés par de nombreux comptes. **AWS Cloud WAN** gère des réseaux mondiaux entre régions à l'aide d'une stratégie. Un **VPC partagé** (partage de sous-réseaux via RAM) permet à plusieurs comptes d'utiliser un même VPC, évitant le routage entre eux. **Network Firewall** et **Gateway Load Balancer** insèrent une inspection dans un VPC central.

### Placement des ressources

Placez les ressources là où elles répondent aux objectifs de latence, de conformité et de coût : près des utilisateurs, dans une région conforme à la résidence des données, dans les sous-réseaux du bon niveau et dans la même AZ que les partenaires très bavards pour réduire les transferts inter-AZ lorsque la résilience le permet.

## Comment cela fonctionne en pratique

Réparez le réseau du détaillant :

1. Adoptez un pool IPAM de 10.0.0.0/8 avec des allocations de /16 par VPC. Plan : production 10.16.0.0/12, développement 10.32.0.0/12 et sur site 10.0.0.0/16.
2. Réadressez les VPC qui se chevauchent (une reconstruction, car un CIDR principal ne peut pas être modifié). N'utilisez des CIDR secondaires que pour la croissance.
3. Créez une passerelle de transit dans la région principale et partagez-la avec l'organisation via RAM.
4. Attachez chaque VPC et la passerelle VPN Site-to-Site ou Direct Connect. Créez deux tables de routage : `prod` et `dev`. Associez les pièces jointes et propagez les routes afin que prod atteigne les services partagés et le réseau sur site, mais pas dev.
5. Dans chaque VPC, ajoutez une route pour 10.0.0.0/8 vers la passerelle de transit dans chaque table de routage de sous-réseau privé.

```bash
aws ec2 create-transit-gateway --description "org-hub" --options AmazonSideAsn=64512,DefaultRouteTableAssociation=disable,DefaultRouteTablePropagation=disable
aws ec2 create-transit-gateway-vpc-attachment --transit-gateway-id tgw-0abc --vpc-id vpc-0111 --subnet-ids subnet-0a subnet-0b
aws ec2 create-route --route-table-id rtb-0app1 --destination-cidr-block 10.0.0.0/8 --transit-gateway-id tgw-0abc
```

Calcul de sous-réseau : un /24 donne 256 adresses, moins 5 réservées, soit 251 utilisables. Un /20 donne 4 096 adresses, soit 4 091 utilisables.

## Pièges courants

- **CIDR qui se chevauchent.** Ils bloquent l'appairage, le VPN et les connexions Transit Gateway. Planifiez de manière centralisée.
- **S'attendre à ce que l'appairage soit transitif.** Utilisez Transit Gateway ou un appairage direct.
- **Oublier les routes des deux côtés.** Un appairage ou une pièce jointe seul ne fait rien sans routes ni règles de groupe de sécurité.
- **Sous-réseaux sous-dimensionnés.** Les pods, points de terminaison et ENI Lambda consomment des adresses.
- **Une seule table de routage plate pour tout.** Utilisez des tables de routage Transit Gateway distinctes pour appliquer la segmentation.
- **Ignorer les frais de traitement de données sur Transit Gateway.** Un trafic est-ouest important peut coûter moins cher via l'appairage.

## Points clés de l'examen

- Établissez un plan CIDR qui évite tout chevauchement et laisse de la marge pour la croissance.
- Choisissez l'appairage VPC pour quelques VPC et Transit Gateway pour les réseaux nombreux, hybrides et segmentés.
- Utilisez PrivateLink pour partager un service sans connectivité réseau complète.
- Déterminez les niveaux de sous-réseaux et le placement des ressources pour la latence et la conformité.
- Concevez un routage qui évolue à mesure que le nombre de VPC augmente.

## Résumé

- Planifiez des CIDR sans chevauchement de manière centralisée. AWS réserve cinq adresses par sous-réseau.
- Les tables de routage décident des chemins du trafic. Le préfixe le plus long l'emporte.
- L'appairage est simple, point à point et non transitif.
- Transit Gateway est le concentrateur évolutif et transitif doté d'une segmentation par table de routage.
- PrivateLink expose uniquement un service, pas le réseau.
- Les VPC partagés et Cloud WAN simplifient les réseaux multicomptes et mondiaux.
