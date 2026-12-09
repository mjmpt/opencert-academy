---
id: ccst-l-2.2b
exam: ccst-net
lang: fr
title: "Atelier de sous-réseaux : dimensionner, découper et vérifier"
summary: "Pratiquer le dimensionnement, le découpage, les attributions VLSM et la vérification des sous-réseaux IPv4 sans calculatrice."
---

## Scénario

Une entreprise comptant quatre sites a besoin de plans d'adressage avant l'arrivée des routeurs. Le siège nécessite 180 hôtes. Chaque succursale nécessite 50 hôtes. Les imprimantes ont besoin de plages stables. Les liaisons entre routeurs ont besoin de tout petits sous-réseaux. La réunion de conception produit un tableau blanc rempli de chiffres et trois avis différents sur chaque limite. Un atelier méthodique tranche le débat grâce aux tailles de blocs, aux nombres d'hôtes et aux tables réseau écrites. Les questions de sous-réseaux à l'examen sont ce même atelier condensé en questions individuelles. La fluidité vient de la répétition d'une procédure vérifiée jusqu'à voir les limites au premier coup d'œil.

## Ce qu'il faut savoir

### Dimensionner les sous-réseaux selon les besoins en hôtes

Commencez par le besoin le plus grand. Il faut 180 hôtes utilisables plus la passerelle et une marge pour l'infrastructure. Ajoutez mentalement le réseau et la diffusion : au minimum 182 adresses. Sept bits hôtes donnent 128 adresses au total, c'est insuffisant. Huit bits hôtes donnent 256 adresses au total et 254 utilisables, noté `/24`. Le siège prend donc un `/24`. Chaque succursale nécessite 50 hôtes utilisables. Six bits hôtes donnent 64 adresses au total et 62 utilisables, noté `/26`. Un `/27` ne donne que 30 adresses utilisables et échoue au besoin bien qu'il paraisse proche sur le papier. Les liaisons entre routeurs nécessitent 2 hôtes utilisables. Deux bits hôtes donnent 4 adresses au total et 2 utilisables, noté `/30`, sauf si une norme d'éditeur réserve des liaisons point à point `/31` par choix d'architecture.

La marge de croissance fait partie du besoin. Une succursale à 50 hôtes aujourd'hui qui recrute activement peut dépasser un `/26` en un an, imposant un réadressage douloureux en pleine expansion. Les concepteurs expérimentés s'informent des prévisions d'effectifs et ajoutent un palier de taille lorsque l'espace d'adressage est abondant. L'espace privé est vaste dans les blocs RFC 1918 : gaspiller un bloc `/24` sur une succursale en croissance coûte donc moins cher que de réadresser pendant l'expansion. La rareté des adresses publiques inverse ce calcul. Consignez les hypothèses dans le plan afin que les équipes futures puissent vérifier l'intention.

L'allocation de blocs d'adresses à partir d'un réseau parent doit respecter les alignements. Depuis `192.168.0.0/22`, qui couvre quatre blocs de taille `/24` dans le troisième octet avec le masque `255.255.252.0`, attribuez `192.168.0.0/24` au siège, `192.168.1.0/26` et des blocs `/26` frères aux succursales, et réservez l'espace restant pour la croissance et les liaisons. Les allocations qui se chevauchent sont des erreurs de conception qui deviennent plus tard des incidents de routage. Un tableau d'allocation écrit avec parent, préfixe, réseau, diffusion, plage utilisable, passerelle et usage évite les conflits de chevauchement.

### Découpage et conception à longueur variable

Diviser un réseau en sous-réseaux enfants égaux consiste à emprunter des bits hôtes pour le sous-réseau. Diviser `192.168.10.0/24` en quatre réseaux `/26` utilise deux bits empruntés et produit les réseaux `.0`, `.64`, `.128` et `.192` de 62 hôtes utilisables chacun. Diviser en huit réseaux `/27` utilise trois bits empruntés. Les questions d'examen indiquent le nombre d'enfants ou la taille d'enfant et attendent le calcul des bits empruntés ainsi que la liste des limites. Des enfants inégaux nécessitent le VLSM (Variable Length Subnet Masking), où les plus grands sous-réseaux sont alloués en premier sur des frontières alignées tandis que les plus petits comblent les espaces restants sans chevauchement.

L'ordre d'allocation VLSM est déterminant. Allouez d'abord le plus grand besoin. Placez chaque bloc à la prochaine frontière alignée pour sa taille. Consignez les adresses de diffusion pour prouver l'absence de chevauchement. Exemple depuis `10.20.0.0/24` : les ventes ont besoin de 100 hôtes et prennent `10.20.0.0/25` avec utilisables `.1` à `.126`. Le support a besoin de 50 hôtes et prend `10.20.0.128/26` avec utilisables `.129` à `.190`. Un groupe d'imprimantes a besoin de 20 hôtes et prend `10.20.0.192/27` avec utilisables `.193` à `.222`. Une liaison routeur prend `10.20.0.224/30` avec utilisables `.225` et `.226`. L'espace restant `.228` à `.255` reste réservé. Chaque limite s'aligne sur sa taille de bloc, ce qui vérifie le plan visuellement.

La superposition de réseaux (supernetting) ou agrégation opère en sens inverse. Des blocs adjacents égaux et alignés peuvent être résumés en un préfixe plus large pour les tables de routage, comme quatre réseaux `/26` de succursale regroupés en un seul résumé `/24` vers le siège. Les résumés doivent couvrir chaque enfant sans englober d'espace étranger, faute de quoi le trafic destiné à des adresses tierces suit le résumé vers un trou noir. Les architectures internes résument aux frontières des sites. Les annonces externes résument en périphérie d'opérateur selon les politiques d'adressage. Les questions de premier niveau testent surtout la reconnaissance du fait que les résumés exigent des blocs complets et alignés.

### Exercices de vérification qui détectent les erreurs de limites

Vérifiez chaque allocation par quatre contrôles. L'adresse réseau a les bits hôtes à zéro. L'adresse de diffusion a les bits hôtes à un. La première utilisable suit le réseau d'une unité. La dernière utilisable précède la diffusion d'une unité. Vérifiez l'alignement en divisant la valeur de l'octet variable par la taille de bloc et en confirmant un quotient entier. Vérifiez l'absence de chevauchement en triant les réseaux par ordre numérique et en confirmant que chaque diffusion se termine avant le début du réseau suivant. Vérifiez que les passerelles se trouvent dans les plages utilisables. Vérifiez que les pools DHCP excluent les équipements réseau et les blocs d'infrastructure réservés.

Les exercices réguliers font gagner en rapidité. Convertissez un masque en préfixe en comptant les bits à 1 sur les octets. Convertissez un préfixe en nombre d'hôtes en le soustrayant de 32. Calculez la taille de bloc comme 256 moins le masque de l'octet intéressant. Listez les réseaux d'une plage en avançant par pas de la taille de bloc. Décidez si une paire d'adresses est locale ou distante en appliquant le masque aux deux adresses et en comparant les réseaux obtenus. Chaque exercice répond à une famille d'énoncés d'examen. Les cas pratiques dans les tickets forgent les mêmes réflexes sous pression réelle.

La documentation constitue le livrable de l'atelier. Publiez un tableau par site avec bloc parent, allocations, passerelles, plages DHCP, réservations et réserves de croissance. Marquez les blocs planifiés comme réservés afin qu'aucune improvisation future n'entre en collision. Révisez le tableau après chaque changement. La plupart des incidents d'adressage en production remontent à des allocations non documentées qui semblaient raisonnables localement. L'habitude d'écrire les limites transforme le sous-réseau d'un piège d'examen en sécurité opérationnelle.

## Comment cela fonctionne en pratique

Concevez le plan de l'entreprise en texte. Le bloc parent `192.168.0.0/22` dessert tous les sites. Vérifiez chaque allocation par alignement et plages utilisables.

```
Allocation table
Head office 180 hosts: 192.168.0.0/24 gateway .1 usable .1 to .254
Branch A 50 hosts: 192.168.1.0/26 gateway .1 usable .1 to .62
Branch B 50 hosts: 192.168.1.64/26 gateway .65 usable .65 to .126
Branch C growth reserve: 192.168.1.128/26 plus 192.168.1.192/26
Router links from 192.168.2.0/30 blocks stepping by 4
```

Le `/24` du siège satisfait 180 hôtes avec une marge de croissance. Les blocs `/26` des succursales satisfont 50 hôtes avec 62 utilisables chacun. La valeur 1 du troisième octet se divise par taille de bloc 64 en réseaux `.0`, `.64`, `.128` et `.192`, tous alignés. Les blocs `/30` des routeurs avancent par pas de quatre dans le troisième bloc du site. Les contrôles de chevauchement réussissent car les diffusions triées précèdent les réseaux suivants. La frontière parente `/22` sur des multiples de quatre dans le troisième octet contient chaque allocation. Un seul tableau répond au dimensionnement, au découpage et à la vérification dans un document unique.

| Besoin | Choix de préfixe | Total et utilisables | Règle de limite |
| --- | --- | --- | --- |
| 180 hôtes | `/24` | 256 total, 254 utilisables | Le troisième octet avance par pas de 1 |
| 50 hôtes | `/26` | 64 total, 62 utilisables | Le dernier octet avance par pas de 64 |
| 20 hôtes | `/27` | 32 total, 30 utilisables | Le dernier octet avance par pas de 32 |
| 2 hôtes liaison routeur | `/30` | 4 total, 2 utilisables | Le dernier octet avance par pas de 4 |

## Pièges courants

- Dimensionner sur le total d'adresses en oubliant de soustraire réseau et diffusion.
- Placer un bloc `/26` sur un décalage non aligné tel que `.32` dans son parent.
- Attribuer deux fois la même plage à deux services différents.
- Ne prévoir aucune réserve de croissance et devoir réadresser pendant l'expansion.
- Laisser les pools DHCP inclure les adresses de passerelle et d'infrastructure.

## Points clés de l'examen

- Les hôtes utilisables égalent deux puissance bits hôtes moins deux.
- La taille de bloc égale 256 moins l'octet intéressant du masque.
- Allouez d'abord les plus grands blocs dans les conceptions VLSM.
- Les limites doivent s'aligner sur des multiples de la taille de bloc.
- Les résumés exigent des blocs frères complets et alignés.

## Résumé

- Les tableaux d'allocation écrits préviennent les incidents de chevauchement.
- Les hypothèses de marge doivent figurer dans le plan.
- Les vérifications d'alignement contrôlent visuellement les frontières.
- L'inclusion dans le préfixe parent vérifie chaque sous-réseau enfant.
- Les exclusions DHCP protègent l'infrastructure fixe.
