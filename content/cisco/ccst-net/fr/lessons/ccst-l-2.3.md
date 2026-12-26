---
id: ccst-l-2.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.3
lang: fr
title: Adresses IPv6 et formats de préfixe
summary: Identifier les types d'adresses et formats de préfixe IPv6, incluant la compression, la portée lien local, le bouclage, l'unicast global
  et l'autoconfiguration.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8200.txt
  title: Internet Protocol Version 6 Specification (RFC 8200)
  checked: 2026-12-09
  expect:
  - Internet Protocol Version 6
  - IPv6 header
- url: https://www.rfc-editor.org/rfc/rfc4861.txt
  title: Neighbor Discovery for IP Version 6 (RFC 4861)
  checked: 2026-12-09
  expect:
  - Neighbor Discovery
  - IPv6
- url: https://www.rfc-editor.org/rfc/rfc4862.txt
  title: IPv6 Stateless Address Autoconfiguration (RFC 4862)
  checked: 2026-12-09
  expect:
  - Stateless Address Autoconfiguration
  - IPv6 addresses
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
Un ordinateur portable moderne affiche deux adresses sur une même interface : une longue adresse hexadécimale commençant par `2400` et une adresse plus courte débutant par `fe80`. Un technicien débutant qualifie la seconde d'invalide parce qu'elle ne ressemble pas aux adresses mémorisées d'IPv4. Toutes deux sont valides. L'une est une adresse unicast globale routée à travers les réseaux. L'autre est une adresse lien local (link-local), utilisable uniquement sur le lien local et associée à la découverte des voisins (Neighbor Discovery). IPv6 supprime le NAT de l'architecture courante, étend l'espace d'adressage au-delà de l'épuisement et écrit les adresses sous une forme hexadécimale étendue qui récompense la maîtrise des règles de compression.
:::

## Ce qu'il faut savoir

### Format, compression et zéros initiaux

Une adresse IPv6 comporte 128 bits écrits en huit groupes de quatre chiffres hexadécimaux séparés par des deux-points, comme `2001:0db8:0000:0000:0000:ff00:0042:8329`. Les zéros initiaux à l'intérieur d'un groupe peuvent être omis : `2001:db8:0:0:0:ff00:42:8329` représente donc la même adresse. Une suite unique de groupes consécutifs ne contenant que des zéros peut être remplacée par un double deux-points (`::`), une seule fois dans une adresse. L'adresse composée uniquement de zéros écrite `::` est l'adresse non spécifiée. L'adresse de bouclage (loopback) est `::1`. Les erreurs de compression dans les questions d'examen incluent l'utilisation de `::` deux fois, ce qui rend l'adresse ambiguë, ou le remplacement d'un seul groupe nul par `::` alors que des zéros explicites seraient plus clairs.

Les chiffres hexadécimaux vont de `0` à `9` et de `a` à `f` pour chaque quartet. Chaque groupe contient 16 bits. Huit groupes forment les 128 bits complets. La notation mixte avec une adresse IPv4 finale apparaît dans des contextes de transition et doit être reconnue sans appréhension. La casse n'a pas d'importance dans les groupes hexadécimaux. Un préfixe indique les bits réseau de tête, écrit sous la forme adresse slash longueur, comme `2001:db8:85a3::/48` pour une allocation de type site ou `2400:cb00:2048:1::/64` pour un seul LAN. Les LAN utilisent couramment `/64`, ce qui laisse 64 bits d'identifiant d'interface pour les hôtes.

Le raisonnement par préfixe remplace le raisonnement par masque de sous-réseau. Comparer les N premiers bits détermine si deux adresses partagent un réseau. Un LAN `/64` signifie que les quatre premiers groupes constituent la partie réseau dans les allocations habituelles. Les hôtes construisent les identifiants d'interface via l'autoconfiguration sans état, les extensions de confidentialité ou l'attribution DHCPv6. Le personnel de support lit le préfixe pour décider d'une livraison locale ou distante, puis utilise la découverte des voisins pour résoudre le prochain saut lien local.

### Types d'adresses et portées

Les adresses unicast globales (Global Unicast) sont routables sur Internet, actuellement tirées de `2000::/3` en pratique, avec des allocations familières commençant par `2001:`, `2400:` et `2600:`. Les adresses lien local commencent par `fe80::/10` et ne sont valides que sur un seul lien. Chaque interface IPv6 possède une adresse lien local. Les adresses lien local nécessitent souvent un identifiant de zone sur certains systèmes lorsque plusieurs interfaces existent, écrit avec un signe pourcentage et le nom de l'interface dans les exemples de type Linux. Le bouclage `::1` ne quitte jamais l'hôte. L'adresse non spécifiée `::` apparaît comme source avant qu'une adresse n'existe. Les adresses multicast commencent par `ff00::/8` et assurent la livraison de groupe comme la sollicitation de routeur et la découverte des voisins.

Les adresses locales uniques (ULA) issues de `fc00::/7` assurent un adressage de type privé au sein d'une organisation. Elles sont globalement uniques au sens statistique tout en n'étant pas routées sur l'Internet public. Les exemples de documentation utilisent souvent `2001:db8::/32`, un préfixe réservé à la documentation qui ne doit jamais apparaître en production. Les questions d'examen utilisent des préfixes de documentation dans les scénarios : reconnaissez donc ce bloc réservé par son usage plutôt que de prendre toute adresse `2001` pour de la documentation. Les adresses globales de production proviennent des allocations d'opérateurs.

Les adresses anycast partagent une même adresse entre un groupe de serveurs, le routage livrant le trafic au membre le plus proche. La diffusion (broadcast) n'existe pas en IPv6. Les fonctions autrefois assurées par le broadcast, notamment la résolution d'adresses et la découverte de routeurs, ont été transférées vers des groupes multicast gérés par Neighbor Discovery. Un technicien qui cherche une adresse de diffusion dans les paramètres IPv6 n'en trouvera pas, par conception. La détection d'adresse en double (DAD) s'exécute toujours avant l'utilisation d'une adresse, à l'écoute de conflits sur le lien.

### Attribution d'adresses et découverte des voisins

L'autoconfiguration d'adresse sans état, SLAAC (Stateless Address Autoconfiguration), permet à un hôte de construire une adresse globale à partir d'un préfixe annoncé par le routeur et d'un identifiant d'interface auto-généré. Les routeurs annoncent les préfixes dans des messages Router Advertisement. Les hôtes forment aussi immédiatement une adresse lien local et exécutent la détection d'adresse en double. DHCPv6 peut attribuer des adresses avec état, fournir uniquement les détails DNS pendant que SLAAC fournit les adresses, ou fonctionner en mode sans état pour d'autres paramètres selon les indicateurs. Les indicateurs Managed (M) et Other Configuration (O) dans les annonces indiquent aux hôtes quel mode suivre.

Neighbor Discovery remplace ARP par des messages ICMPv6. Neighbor Solicitation demande qui détient une adresse sur le lien. Neighbor Advertisement répond avec l'adresse de couche liaison. Router Solicitation demande aux routeurs les préfixes et paramètres par défaut. Router Advertisement les fournit périodiquement et sur demande. Les messages Redirect informent un hôte d'un meilleur premier saut sur le même lien. `ping` pour IPv6 utilise toujours l'écho ICMPv6, et des règles de pare-feu bloquant tout ICMPv6 peuvent casser la découverte et la gestion des messages de chemin, contrairement à de nombreuses habitudes IPv4.

Les hôtes double pile (dual stack) exécutent IPv4 et IPv6 ensemble. Les préférences Happy Eyeballs dans les résolveurs et navigateurs peuvent tenter IPv6 d'abord puis se replier sur IPv4. Un site avec un IPv6 défaillant peut donc présenter des lenteurs tandis qu'IPv4 répond normalement, ou inversement. Les étapes de support reflètent la logique IPv4 transposée en IPv6 : lire les adresses globales et lien local, lire la route par défaut, lancer un `ping` vers l'adresse lien local ou globale de la passerelle, tester la résolution de noms et inspecter les entrées du cache de voisins. Les commandes `ip -6 address show` et `ip -6 neighbor show` sous Linux rendent chaque portée visible.

## Comment cela fonctionne en pratique

Inspectez les portées IPv6 sous Linux, puis prouvez la livraison lien local vers la passerelle voisine. Windows affiche les mêmes portées dans la sortie d'`ipconfig`.

```
Vérifications IPv6 Linux
ip -6 address show
ip -6 route show
ip -6 neighbor show

Vérification IPv6 Windows
ipconfig

Exemple d’adresse globale
2400:cb00:2048:1:8d3:1ff:fe4e:5a7b /64
Route par défaut via le prochain saut local au lien fe80
```

Une adresse globale commençant par `2400` se situe dans l'espace unicast global et est routable. Le prochain saut `fe80` est lien local, ce qui est correct pour un premier saut sur le LAN. Le cache de voisins doit lister l'adresse MAC de la passerelle en regard de cette entrée lien local une fois le trafic échangé. Un `ping` vers une adresse globale par nom teste les données DNS AAAA ainsi que la découverte. Les modes de panne se séparent nettement : aucune adresse globale suggère une panne d'annonce ou d'attribution, une adresse globale sans route suggère une panne de passerelle, et un voisin résolu sans réponse suggère une panne de lien ou de pare-feu.

| Type | Préfixe | Portée | Usage |
| --- | --- | --- | --- |
| Unicast global | `2000::/3` en pratique | Routable sur Internet | Adressage normal des hôtes |
| Lien local | `fe80::/10` | Un seul lien | Premier saut et découverte |
| Bouclage (loopback) | `::1` | L'hôte lui-même | Tests locaux |
| Multicast | `ff00::/8` | Livraison de groupe | Découverte et services |
| Local unique (ULA) | `fc00::/7` | Une organisation | Adressage de type privé |

:::predict Constat : l’ordinateur portable possède une adresse unicast globale et une adresse locale au lien fe80 sur la même interface. Quelle adresse peut servir à communiquer avec un voisin sur le lien local, et pourquoi fe80 n’est-elle pas invalide ?
L’adresse fe80 est valide pour les communications sur le lien local et la découverte des voisins. Sa portée s’arrête à ce lien : ce n’est donc pas l’adresse à utiliser pour une destination accessible par un routeur. L’adresse unicast globale peut servir aux communications routées si le préfixe et la route le permettent. Consignez les deux adresses avec leur portée au lieu de supprimer l’adresse locale au lien comme s’il s’agissait d’un doublon.
:::

:::warning Pièges courants
- Utiliser le double deux-points (`::`) deux fois dans une même adresse.
- Traiter les adresses lien local `fe80` comme des erreurs. Chaque interface en possède une.
- Chercher une adresse de diffusion (broadcast) dans les paramètres IPv6. IPv6 utilise le multicast à la place.
- Bloquer tout le trafic ICMPv6 sur un pare-feu et casser Neighbor Discovery.
- Confondre le préfixe de documentation `2001:db8::/32` avec une allocation de production.
:::

:::exam-lens Points clés de l'examen
- IPv6 compte 128 bits répartis en huit groupes hexadécimaux.
- Le double deux-points ne peut apparaître qu'une fois et compresse des groupes de zéros.
- Le lien local `fe80::/10` est automatique sur chaque interface.
- SLAAC construit des adresses globales à partir des annonces de routeur (Router Advertisements).
- Neighbor Discovery remplace ARP et s'appuie sur ICMPv6.
:::

## Résumé

- La longueur de préfixe décide d'une livraison locale ou distante.
- Les portées global, lien local, bouclage, multicast et local unique doivent être nommées correctement.
- La détection d'adresse en double protège chaque nouvelle adresse.
- Les pannes double pile peuvent se cacher derrière le repli entre familles d'adresses.
- Consultez le cache de voisins pour prouver la résolution de couche liaison en IPv6.
