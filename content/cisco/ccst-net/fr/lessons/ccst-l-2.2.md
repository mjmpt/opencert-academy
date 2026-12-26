---
id: ccst-l-2.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.2
lang: fr
title: Formats de sous-réseaux IPv4 et notation CIDR
summary: Identifier les formats de sous-réseaux IPv4 à l'aide des masques, de la notation slash, des adresses réseau et de diffusion, des domaines
  de diffusion et de la méthode sans calculatrice.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://www.rfc-editor.org/rfc/rfc1918.txt
  title: Address Allocation for Private Internets (RFC 1918)
  checked: 2026-12-09
  expect:
  - private address space
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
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
Un technicien hérite d'une armoire de commutation sans documentation. Un PC affiche `192.168.10.77` avec le masque `255.255.255.0`. Un autre affiche `192.168.11.20` avec le même masque. Une imprimante en `192.168.10.250` refuse le trafic du second PC tout en fonctionnant pour le premier. Un débutant suppose que l'imprimante est en panne. L'arithmétique des sous-réseaux dit le contraire : le premier PC et l'imprimante partagent un réseau, le second PC se trouve sur le réseau voisin et le trafic entre eux nécessite un routeur. La notation slash (CIDR) compresse ce calcul en un seul nombre, et l'examen attend une conversion fluide entre masques et longueurs de préfixe.
:::

## Ce qu'il faut savoir

### Réseau, diffusion et plage d'hôtes utilisables

Une adresse IPv4 comporte 32 bits écrits sous forme de quatre octets décimaux. Un masque de sous-réseau indique quels bits appartiennent à la partie réseau et lesquels appartiennent à la partie hôte. Un bit de masque à 1 signifie réseau. Un bit de masque à 0 signifie hôte. L'adresse réseau a tous ses bits hôtes à zéro. L'adresse de diffusion (broadcast) a tous ses bits hôtes à un. Les adresses d'hôtes utilisables se situent entre ces deux bornes pour les sous-réseaux ordinaires. Par exemple, `192.168.10.0/24` possède le masque `255.255.255.0`, le réseau `192.168.10.0`, la diffusion `192.168.10.255` et les hôtes utilisables `192.168.10.1` à `192.168.10.254`.

La notation slash indique le nombre de bits réseau. `/24` signifie 24 bits réseau et 8 bits hôtes, donnant 256 adresses au total et 254 généralement utilisables. `/25` signifie 25 bits réseau et 7 bits hôtes, donnant 128 adresses et 126 utilisables, et divise un ancien `/24` en réseaux `.0` et `.128`. `/16` donne 65536 adresses. `/30` donne 4 adresses dont 2 utilisables, une taille classique pour une liaison point à point entre routeurs. Un plus grand nombre d'hôtes exige un nombre de préfixe plus petit, car moins de bits du masque sont consacrés à la partie réseau.

Les hôtes doivent s'accorder sur l'adresse et le masque ensemble. Un hôte en `192.168.10.77/24` considère que `192.168.10.250` est local. Un hôte en `192.168.11.20/24` considère la même imprimante comme distante et envoie ses trames vers une passerelle par défaut. S'il n'existe aucun chemin par routeur, la communication échoue malgré un câblage parfait. Des masques incohérents constituent une panne subtile classique : un côté pense être local, l'autre pense être distant, et un sens de trafic peut parfois sembler fonctionner via un routeur tandis que l'autre échoue.

### Domaines de diffusion et rôle du masque

Un domaine de diffusion (broadcast domain) est l'ensemble des interfaces qui reçoivent une trame de diffusion de couche 2. Les commutateurs transfèrent les diffusions sur chaque port du même VLAN. Les routeurs ne transfèrent pas les diffusions ordinaires entre sous-réseaux. Un sous-réseau correspond normalement à un domaine de diffusion, bien qu'une conception VLAN puisse associer plusieurs sous-réseaux à un même domaine de diffusion dans de mauvaises pratiques. Les requêtes de diffusion DHCP restent donc à l'intérieur du sous-réseau local à moins qu'un agent relais ne les transfère. Un PC qui ne fonctionne qu'après la saisie d'une adresse statique souffre peut-être d'un échec de livraison de diffusion DHCP à travers une frontière routée sans relais.

Le découpage en sous-réseaux (subnetting) divise un grand réseau en domaines de diffusion plus petits afin de limiter le trafic de diffusion, améliorer la structure d'adressage et s'aligner sur les sites physiques. Cela implique des contraintes : chaque nouveau sous-réseau nécessite des interfaces de routeur ou des adresses de passerelle, les plans d'adressage doivent éviter les chevauchements et l'agrégation demande réflexion pour les tables de routage. Le masquage de sous-réseau à longueur variable (VLSM) attribue différentes longueurs de préfixe selon les besoins, comme `/24` pour un VLAN utilisateur, `/27` pour un petit groupe de serveurs et `/30` pour des liaisons entre routeurs. Les questions d'examen récompensent le calcul de la taille de bloc à partir de l'octet intéressant.

L'octet intéressant est le premier octet où le masque ne vaut ni 0 ni 255. La taille de bloc vaut 256 moins la valeur du masque dans cet octet. Avec le masque `255.255.255.192`, la taille de bloc est 64, donc les réseaux commencent à `.0`, `.64`, `.128` et `.192` dans le dernier octet. Avec le masque `255.255.224.0`, la taille de bloc est 32 dans le troisième octet. Les frontières réseau tombent toujours sur des multiples de la taille de bloc. Cette seule règle résout la majorité des questions sans calculatrice.

### Méthode de calcul sans calculatrice

Première étape : déterminer le nombre d'hôtes requis. Ajoutez deux pour le réseau et la diffusion sauf si l'énoncé précise un cas particulier. Deuxième étape : choisir le nombre de bits hôtes tel que deux puissance ce nombre, moins deux, couvre le besoin. Soixante hôtes nécessitent sept bits hôtes car 2 puissance 7 moins 2 égale 126, tandis que six bits ne donnent que 62. Troisième étape : la longueur de préfixe égale 32 moins le nombre de bits hôtes. Quatrième étape : trouver le réseau en appliquant le masque à l'adresse, ou vérifier un réseau candidat en contrôlant qu'il est un multiple de la taille de bloc.

Des vérifications sur des cas concrets évitent les erreurs. L'adresse `192.168.10.130` avec le masque `/25` appartient au réseau `192.168.10.128`, diffusion `192.168.10.255`, utilisables `.129` à `.254`. La même adresse avec `/24` appartient au réseau `192.168.10.0`. L'adresse `10.20.30.40` avec le masque `255.255.255.224` possède une taille de bloc de 32 dans le dernier octet : son réseau est donc `.32` et sa diffusion `.63`. Écrire le réseau, la diffusion, la première utilisable et la dernière utilisable pour chaque sous-réseau évite les erreurs de décalage d'une unité à l'examen comme dans les notes de ticket.

Les habitudes de documentation reflètent la méthode. Consignez l'adresse, la longueur de préfixe, le masque, la passerelle, le réseau et la diffusion pour chaque sous-réseau. Consignez quelles adresses sont réservées aux équipements réseau, serveurs, imprimantes et pools DHCP. Réservez des plages afin que DHCP n'attribue jamais l'adresse de la passerelle. La plupart des incidents d'adressage dans les petits sites sont des oublis de documentation aggravés par une faute de frappe dans un masque sur un appareil. La calculatrice de sous-réseaux est un outil de vérification, jamais un substitut à la compréhension des frontières de blocs.

## Comment cela fonctionne en pratique

Utilisez Windows pour lire une adresse et un masque actifs, puis appliquez la règle de taille de bloc pour trouver à la main ses adresses de réseau et de diffusion.

```
Vérification d’adresse Windows
ipconfig

Calcul manuel pour 192.168.10.130 avec le masque 255.255.255.192
Taille de bloc dans le dernier octet : 256 moins 192 égale 64
Réseaux : .0, .64, .128, .192
130 appartient au bloc .128
Réseau 192.168.10.128, diffusion 192.168.10.191
Plage utilisable .129 à .190
```

Le masque `255.255.255.192` correspond à un `/26`. Les bits hôtes valent six, ce qui donne 64 adresses au total et 62 utilisables. L'adresse `.130` se situe dans le réseau `.128`. Un homologue en `.70` se situe dans le réseau `.64` : le trafic entre `.130` et `.70` traverse donc un routeur bien qu'il semble appartenir à la même ancienne plage habituelle en `/24`. Ce calcul explique le comportement de l'imprimante dans le scénario sans toucher à l'imprimante. La sortie en direct d'`ipconfig` fournit l'adresse et le masque. L'arithmétique des blocs fournit le verdict.

| Préfixe | Masque | Total d'adresses | Hôtes utilisables |
| --- | --- | --- | --- |
| `/16` | `255.255.0.0` | 65536 | 65534 |
| `/24` | `255.255.255.0` | 256 | 254 |
| `/25` | `255.255.255.128` | 128 | 126 |
| `/26` | `255.255.255.192` | 64 | 62 |
| `/30` | `255.255.255.252` | 4 | 2 |

:::predict Constat : 192.168.10.77/24 atteint 192.168.10.250, contrairement à 192.168.11.20/24. Quel équipement achemine le trafic du deuxième PC vers l’imprimante ?
Le deuxième PC considère l’imprimante comme distante, car son réseau /24 est 192.168.11.0 et l’imprimante se trouve dans 192.168.10.0/24. Il envoie le trafic à sa passerelle par défaut. Vérifiez que cette passerelle dispose d’une route vers le sous-réseau de l’imprimante et que le chemin de retour de l’imprimante utilise une passerelle valide. Les adresses et les masques montrent déjà qu’il ne s’agit pas d’un échange sur le même sous-réseau. Remplacer l’imprimante ne corrigerait pas l’absence d’un chemin routé.
:::

:::warning Pièges courants
- Traiter l'adresse réseau ou l'adresse de diffusion comme une adresse d'hôte ordinaire.
- Utiliser les valeurs de classe par défaut à la place du masque indiqué.
- Oublier de soustraire deux pour le réseau et la diffusion lors du dimensionnement des sous-réseaux.
- Supposer que les mêmes trois premiers octets signifient toujours le même sous-réseau. C'est le masque qui décide.
- Attribuer des adresses statiques à l'intérieur du pool DHCP et créer des conflits d'adresses en double.
:::

:::exam-lens Points clés de l'examen
- Les bits à 1 du masque sont les bits réseau. Les bits à 0 sont les bits hôtes.
- Le chiffre après le slash compte les bits réseau sur 32.
- La taille de bloc vaut 256 moins la valeur du masque dans l'octet intéressant.
- Le nombre d'hôtes utilisables vaut normalement le total d'adresses moins deux.
- Un sous-réseau correspond normalement à un domaine de diffusion, et les routeurs arrêtent les diffusions.
:::

## Résumé

- Chaque sous-réseau exige d'identifier le réseau, la diffusion, la première utilisable et la dernière utilisable.
- La longueur de préfixe et le masque sont deux notations pour une même limite.
- Le dimensionnement des hôtes ajoute deux puis arrondit à la puissance de deux supérieure.
- Des masques incohérents créent des croyances locales unilatérales qui échouent en pratique.
- Les pools DHCP doivent exclure les passerelles et les adresses d'infrastructure réservées.
