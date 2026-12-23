---
id: saa-l-3.4b
exam: saa-c03
lang: fr
title: "Réseaux en périphérie et hybrides : CloudFront, Global Accelerator, choix d'équilibreur de charge, VPN et Direct Connect"
summary: "Choisissez les services en périphérie, les équilibreurs de charge et la connectivité hybride pour réduire la latence et faire évoluer l'accès réseau."
---

## Scénario

Un studio de jeux multijoueurs héberge des serveurs à Francfort et en Virginie. Les joueurs en Asie constatent une latence de 250 ms et des pertes de paquets sporadiques sur Internet public. Le site marketing du studio mélange contenu statique et dynamique, servi depuis une seule région. Le bureau du studio a également besoin d'une connexion privée stable et rapide vers ses VPC AWS pour des artefacts de compilation de plusieurs téraoctets par jour. Vous devez choisir les bonnes options en périphérie, d'équilibrage de charge et de connectivité hybride.

## Ce qu'il faut savoir

### Amazon CloudFront

CloudFront est un réseau de diffusion de contenu comptant des centaines d'emplacements périphériques. Il met en cache le contenu HTTP et HTTPS et accélère également les requêtes dynamiques en terminant la connexion du spectateur à proximité et en utilisant le réseau AWS jusqu'à l'origine. Utilisez-le pour les sites web, les API, le streaming vidéo, les téléchargements de logiciels et le contenu statique S3. Fonctionnalités : politiques de cache et de requête d'origine, TTL, invalidations, URL et cookies signés, chiffrement au niveau des champs, groupes d'origines pour le basculement, prise en charge WebSocket, Lambda@Edge et CloudFront Functions, intégration WAF et Shield, et contrôle d'accès à l'origine pour S3. C'est une bonne réponse pour la latence HTTP et pour réduire la charge sur les origines.

### AWS Global Accelerator

Global Accelerator fournit deux adresses IP **anycast** statiques devant votre application. Le trafic entre dans le réseau mondial AWS à l'emplacement périphérique le plus proche et circule sur la dorsale jusqu'au point de terminaison sain : ALB, NLB, instances EC2 ou adresses IP Elastic dans une ou plusieurs régions. Il prend en charge TCP et UDP, ce qui convient aux jeux, à la VoIP et à l'IoT. Les vérifications d'état et les **cadrans de trafic (traffic dials)** basculent le trafic entre régions en quelques secondes, sans délai de mise en cache DNS. Il améliore les performances et permet un basculement rapide pour le trafic non HTTP et pour le HTTP nécessitant des IP statiques.

| Besoin | CloudFront | Global Accelerator |
|---|---|---|
| Mettre en cache le contenu HTTP statique et dynamique | Oui | Pas de mise en cache |
| Protocoles | HTTP, HTTPS, WebSocket | TCP, UDP |
| IP anycast statiques | Non (noms DNS) | Oui, deux |
| Basculement régional rapide sans TTL DNS | Groupes d'origines | Oui, intégré |
| Cas d'usage typique | Sites web, médias, API | Jeux, VoIP, non-HTTP, listes d'autorisation IP statiques |

### Choisir l'équilibreur de charge

Pour le backend du site marketing, un ALB avec routage basé sur les chemins est adapté. Pour le trafic UDP et TCP des serveurs de jeu avec IP statiques, utilisez un NLB, éventuellement derrière Global Accelerator. Gateway Load Balancer convient aux boîtiers d'inspection. Placez les équilibreurs de charge dans des sous-réseaux publics s'ils sont exposés sur Internet et dans des sous-réseaux privés s'ils sont internes. Activez plusieurs AZ, l'équilibrage interzones le cas échéant et le déchargement TLS avec des certificats ACM. Utilisez des groupes cibles pondérés pour les déploiements bleu/vert et canari.

### Site-to-Site VPN

AWS Site-to-Site VPN crée des tunnels IPsec sur Internet entre votre réseau et une passerelle privée virtuelle ou une passerelle de transit. Chaque connexion comporte deux tunnels dans des AZ distinctes pour la redondance. La mise en place est rapide et peu coûteuse. Le débit est limité par tunnel (un tunnel standard atteint environ 1,25 Gbit/s), et la qualité dépend d'Internet. Avec une passerelle de transit, le routage **ECMP (Equal Cost Multipath)** peut agréger plusieurs tunnels pour augmenter la bande passante. Le routage utilise BGP (dynamique) ou des routes statiques. **Accelerated VPN** achemine le tunnel via les emplacements périphériques Global Accelerator pour de meilleures performances. **AWS Client VPN** est un VPN géré pour les utilisateurs individuels. Pour une connexion via Transit Gateway ou AWS Cloud WAN, un Large Bandwidth Tunnel pris en charge offre jusqu'à 5 Gbit/s. Mesurez le débit réel de la liaison.

### AWS Direct Connect

Direct Connect fournit une connexion réseau privée dédiée de votre site (ou d'un site partenaire) vers AWS, avec une latence et une bande passante constantes : des connexions dédiées à 1, 10 ou 100 Gbit/s (et plus selon l'offre), ainsi que des connexions hébergées via des partenaires à des débits inférieurs. Il utilise des interfaces virtuelles :

- **VIF privée** : vers un VPC via une passerelle privée virtuelle ou une passerelle Direct Connect.
- **VIF de transit** : vers des passerelles de transit via une passerelle Direct Connect.
- **VIF publique** : vers les services publics AWS tels que S3 avec des IP publiques.

Une **passerelle Direct Connect** se connecte à des VPC dans plusieurs régions. Direct Connect n'est **pas chiffré par défaut**. Pour le chiffrement, exécutez un VPN par-dessus ou utilisez MACsec sur les connexions dédiées prises en charge. Pour la résilience, AWS recommande des connexions redondantes sur des sites distincts, ainsi qu'un VPN en secours. Le délai de mise en service d'une nouvelle connexion peut prendre plusieurs semaines.

| Option | Délai de mise en place | Bande passante | Régularité | Chiffrement |
|---|---|---|---|---|
| Site-to-Site VPN | De quelques minutes à quelques heures | Jusqu'à 1,25 Gbit/s par tunnel standard ou 5 Gbit/s par Large Bandwidth Tunnel compatible | Variable (Internet) | IPsec |
| Direct Connect | Plusieurs semaines | De 1 à 100 Gbit/s par connexion | Constante | Facultatif (MACsec ou VPN) |
| VPN sur Direct Connect | Plusieurs semaines | Limites par tunnel | Constante | IPsec |

### AWS PrivateLink et points de terminaison

PrivateLink offre un accès privé aux services AWS, à vos propres services et aux SaaS depuis un VPC via des points de terminaison d'interface, le trafic restant hors d'Internet et sans modification de table de routage au-delà du point de terminaison. Associez un NLB (ou un GWLB) comme frontal du service dans le VPC fournisseur.

## Comment cela fonctionne en pratique

Pour le studio de jeux :

1. Créez un accélérateur Global Accelerator avec deux écouteurs (UDP 7777 et TCP 443), des groupes de points de terminaison à Francfort et en Virginie pointant vers des NLB, et un cadran de trafic à 100 % chacun. Les joueurs utilisent les deux IP statiques.
2. Placez CloudFront devant le site marketing avec une origine S3 pour les ressources statiques et une origine ALB pour les pages dynamiques. Ajoutez une liste de contrôle d'accès web (web ACL) WAF.
3. Pour le bureau, commandez une connexion dédiée Direct Connect à 10 Gbit/s sur un site proche, avec une VIF de transit vers une passerelle Direct Connect associée à la passerelle de transit.
4. Créez un Site-to-Site VPN vers la même passerelle de transit comme chemin de secours avec BGP, et utilisez une préférence locale plus élevée sur le chemin Direct Connect.
5. Surveillez `ConnectionState` et l'état du tunnel dans CloudWatch.

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

Estimez le transfert : 5 To par jour représentent 40 x 10^12 bits sur 86 400 secondes, soit environ 460 Mbit/s soutenus. Un seul lien Direct Connect à 1 Gbit/s suffit en moyenne mais laisse peu de marge, d'où l'usage de 10 Gbit/s.

## Pièges courants

- **Utiliser CloudFront pour du trafic de jeu UDP.** Il gère HTTP et HTTPS. Utilisez Global Accelerator et un NLB.
- **Supposer que Direct Connect est chiffré.** Ajoutez MACsec ou un VPN si nécessaire.
- **Un seul lien Direct Connect.** Prévoyez de la redondance sur des sites distincts, avec un secours VPN.
- **Compter sur le basculement DNS pour des coupures rapides.** Les résolveurs mettent en cache. Global Accelerator bascule sans attendre.
- **Utiliser un VPN pour un débit soutenu de plusieurs gigabits.** Utilisez Direct Connect, ou ECMP sur plusieurs tunnels au mieux.
- **Oublier la préférence de route BGP.** Les deux chemins annoncent les mêmes préfixes, donc le trafic risque de prendre le mauvais chemin.

## Points clés de l'examen

- Choisissez entre CloudFront et Global Accelerator selon le protocole, la mise en cache et le besoin d'IP statiques.
- Sélectionnez le bon équilibreur de charge pour le routage de couche 7, la couche 4 et les IP statiques.
- Choisissez entre VPN, Direct Connect et les deux combinés selon le débit, le coût, le délai de mise en place et le chiffrement.
- Utilisez PrivateLink pour l'accès privé aux services.
- Concevez pour la montée en charge à mesure que les utilisateurs et la bande passante augmentent.

## Résumé

- CloudFront met en cache et accélère le contenu HTTP depuis des emplacements périphériques.
- Global Accelerator fournit des IP anycast statiques et un basculement rapide pour TCP et UDP.
- ALB pour la couche 7, NLB pour la couche 4 et les IP statiques, GWLB pour les boîtiers.
- Site-to-Site VPN est rapide et chiffré. Direct Connect est privé et régulier, mais non chiffré par défaut.
- Combinez Direct Connect avec un VPN pour le secours ou le chiffrement.
- PrivateLink expose les services en privé sans connectivité à l'échelle du réseau.
