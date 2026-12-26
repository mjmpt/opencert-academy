---
id: ccst-l-1.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.1
lang: fr
title: Modèles, trames, paquets et adressage
summary: Expliquer les modèles TCP/IP et OSI ainsi que la manière dont les trames, paquets, segments, adresses et ports transportent les données
  entre les terminaux.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc826.txt
  title: Ethernet Address Resolution Protocol (RFC 826)
  checked: 2026-12-09
  expect:
  - Address Resolution Protocol
  - Ethernet address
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
Un ticket du centre d'assistance indique qu'un ordinateur portable peut ouvrir un dossier partagé sur un serveur du même bureau, mais ne parvient pas à atteindre un portail fournisseur sur Internet. La première ligne du ticket mentionne une adresse IP valide sur l'ordinateur portable. Un nouveau technicien est tenté de réinstaller le navigateur. À la place, le technicien senior demande l'adresse de l'ordinateur portable, le masque de sous-réseau, la passerelle par défaut et le résultat d'un ping vers la passerelle. Ces quatre éléments révèlent un problème lié aux couches réseau. L'envoi de données repose sur une chaîne de décisions : quelle application parle en premier, quel protocole de transport achemine les octets, quelle adresse réseau localise l'hôte distant et quelle trame locale assure chaque saut. Le travail de premier niveau Cisco commence par nommer correctement chaque couche afin de situer la panne dans la bonne couche plutôt que de deviner au hasard.
:::

## Ce qu'il faut savoir

### Deux modèles qui décrivent le même travail

Le modèle OSI divise la communication en sept couches : Application, Présentation, Session, Transport, Réseau (Network), Liaison de données (Data Link) et Physique (Physical). Le modèle TCP/IP utilisé en pratique comporte quatre couches : Application, Transport, Internet et Accès réseau (Network Access). Les questions d'examen intervertissent souvent les noms, il est donc essentiel de fixer la correspondance : les couches OSI Application, Présentation et Session se regroupent dans la couche Application de TCP/IP. La couche OSI Transport correspond à TCP/IP Transport. La couche OSI Réseau correspond à TCP/IP Internet. Les couches OSI Liaison de données et Physique correspondent ensemble à TCP/IP Accès réseau. Ces modèles sont des outils pédagogiques. Les protocoles réels ne remplissent pas toujours exactement chaque case OSI, et un même protocole peut couvrir plusieurs couches en pratique.

Les moyens mnémotechniques aident sous la pression du temps, mais la fonction compte plus que la formule. Les couches supérieures du modèle OSI préparent les données pour les utilisateurs et les applications. La couche Transport achemine les conversations entre processus. La couche Réseau achemine les paquets entre réseaux. Les couches inférieures transportent les trames sur un lien local et transforment les bits en signaux sur le support. Lorsqu'une question mentionne une adresse MAC, pensez Liaison de données. Lorsqu'elle mentionne une adresse IP et le routage, pensez Réseau. Lorsqu'elle mentionne des ports et une livraison fiable, pensez Transport. Lorsqu'elle mentionne des services HTTP, DNS ou DHCP, pensez Application. Ce réflexe permet de résoudre la plupart des questions d'identification de couches.

Les termes trame, paquet, segment et donnée désignent les mêmes octets à différentes étapes. Une application crée des données (data). TCP découpe ces données en segments et ajoute des en-têtes de transport. IP place chaque segment dans un paquet muni d'adresses IP source et de destination. Ethernet place chaque paquet dans une trame munie d'adresses MAC source et de destination pour le saut suivant sur le réseau local. Le mot segment appartient à TCP, paquet appartient à IP, trame (frame) appartient à Ethernet et aux autres technologies de liaison, et bit appartient au signal physique. UDP utilise le terme datagramme au niveau Transport, bien que les réponses d'examen acceptent souvent paquet comme terme général.

### L'adressage à chaque couche

Chaque couche qui achemine du trafic a besoin d'une adresse adaptée à sa portée. Une adresse MAC est une adresse matérielle gravée dans une interface réseau, généralement écrite sous forme de six paires de chiffres hexadécimaux, comme `00:1A:2B:3C:4D:5E`. Les commutateurs (switches) apprennent les adresses MAC pour transférer les trames au sein d'un LAN. Une adresse MAC est locale au lien. Elle change saut par saut lorsqu'un paquet traverse des routeurs, car chaque routeur crée une nouvelle trame pour le lien suivant. Une adresse IP est logique et hiérarchique. Les routeurs utilisent l'adresse IP de destination pour choisir le réseau suivant, et cette adresse IP de destination reste généralement inchangée de la source jusqu'à l'hôte final.

Un numéro de port identifie un processus ou un service sur un hôte, par exemple le port 443 pour HTTPS ou le port 53 pour DNS. Les numéros de port vont de 0 à 65535. Les ports bien connus (well-known ports) se situent en dessous de 1024. Une adresse IP associée à un port est souvent appelée un point de terminaison socket. Une conversation complète est identifiée par la paire de points de terminaison et le protocole de transport. Cette distinction explique pourquoi deux onglets de navigateur peuvent communiquer simultanément avec la même adresse de serveur web : l'adresse IP du serveur est partagée, tandis que les ports sources diffèrent. Les questions portant sur les connexions simultanées évaluent généralement la compréhension des ports sources.

L'adressage explique également la surcharge d'encapsulation (overhead). Chaque couche ajoute un en-tête, et certaines ajoutent une queue de trame (trailer). Ethernet ajoute une queue de trame pour le contrôle d'erreur. TCP retransmet les segments perdus. La fragmentation IP peut diviser un grand paquet en paquets plus petits lorsqu'un lien ne peut pas transporter la taille d'origine. Cette surcharge est le prix de la fiabilité, du routage et de la livraison locale. Sur un petit LAN de bureau, la surcharge est rarement la cause signalée d'une panne. Sur un lien WAN contraint, elle peut compter dans les calculs de débit utile et pour les problèmes de MTU (Maximum Transmission Unit).

### L'encapsulation lors d'un trajet à travers un routeur

Suivons une requête web d'un ordinateur portable vers un serveur via un routeur. Le navigateur construit une requête HTTP. TCP segmente la requête et ajoute les ports source et de destination ainsi que les informations de séquence. IP ajoute les adresses source et de destination. L'ordinateur portable compare l'adresse IP de destination à son propre sous-réseau. Comme le serveur est distant, l'ordinateur envoie la trame vers l'adresse MAC de la passerelle par défaut, qu'il apprend via ARP. Le routeur lit le paquet IP, décrémente la valeur TTL (Time to Live), choisit le saut suivant et construit une nouvelle trame Ethernet vers ce saut. Les couches au-dessus d'IP restent intactes tandis que la couche liaison est reconstruite à chaque routeur.

Ce trajet explique une règle de diagnostic courante. Si un appareil peut joindre sa passerelle mais pas Internet, le lien local et la livraison des trames fonctionnent : la panne se situe donc au niveau du routage réseau, des règles de pare-feu, du NAT ou du chemin du fournisseur. Si un appareil ne peut pas joindre sa passerelle, la panne se situe généralement au niveau du câble, de l'association Wi-Fi, du port de commutateur, du VLAN ou de l'attribution d'adresse, avant même que le routage n'intervienne. Le vocabulaire des couches transforme une panne vague en une liste courte d'hypothèses. Les scénarios d'examen récompensent ce positionnement rigoureux.

Les équipements correspondent eux aussi aux couches. Un concentrateur (hub) répète des bits et ne comprend aucune adresse. Un commutateur (switch) transfère des trames à l'aide des adresses MAC à la couche Liaison de données. Un routeur achemine des paquets à l'aide des adresses IP à la couche Réseau. Un commutateur de couche 3 route des paquets et commute des trames. Un pare-feu qui filtre par port opère principalement au niveau Transport et au-dessus, tandis qu'un équipement qui filtre par adresse IP opère au niveau Réseau. Nommer la couche de l'équipement évite les réponses erronées qui utiliseraient des tables MAC pour router entre sous-réseaux ou du routage IP pour transférer des trames dans un même domaine de diffusion.

## Comment cela fonctionne en pratique

Vous êtes à un bureau avec un ordinateur portable Windows qui doit joindre un serveur de fichiers à l'adresse `192.168.10.25` depuis l'ordinateur à l'adresse `192.168.10.40` avec le masque `255.255.255.0`. Vous vérifiez l'adresse avec `ipconfig`, puis confirmez la livraison locale avec `ping` et le cache ARP.

```
Session de travail Windows
ipconfig
ping 192.168.10.25
arp -a

Session de travail Linux
ip address show
ping -c 4 192.168.10.25
ip neighbor show
```

La sortie d'`ipconfig` affiche l'adresse IPv4, le masque de sous-réseau et la passerelle par défaut. Un `ping` réussi vers un serveur du même sous-réseau prouve la livraison IP et la livraison des trames sur le lien local. Le cache ARP montre l'adresse MAC associée à l'adresse IP du serveur, ce qui prouve que la résolution de couche Liaison de données a fonctionné. `ip neighbor show` est l'équivalent Linux pour consulter ce même cache. Si le `ping` échoue sur le même sous-réseau, vérifiez l'état du lien câblé ou Wi-Fi, l'état du port sur le commutateur, l'appartenance au VLAN et si l'adresse et le masque appartiennent bien au même sous-réseau avant d'incriminer l'application serveur.

| Couche | Protocole ou élément typique | Adresse utilisée | Exemple d'équipement |
| --- | --- | --- | --- |
| Application | HTTP, DNS, DHCP | Nom de service et port | Processus de serveur web |
| Transport | TCP, UDP | Numéro de port | Pile réseau du système d'exploitation |
| Réseau | IPv4, IPv6, ICMP | Adresse IP | Routeur |
| Liaison de données | Ethernet, Wi-Fi | Adresse MAC | Commutateur (switch) |
| Physique | Cuivre, fibre, radio | Signal sur le support | Câble ou point d'accès |

### Analyse guidée d’un ticket : suivre dans l’ordre la décision concernant la destination

L’ordinateur portable peut ouvrir un dossier partagé sur un serveur local. Son interface réseau n’est donc pas simplement déconnectée. Cette observation ne prouve pas que le chemin vers Internet fonctionne, car une destination locale et un portail fournisseur peuvent utiliser des adresses de destination et des prochains sauts différents. Notez l’adresse et le masque de l’ordinateur, puis déterminez si le nom du portail fournisseur correspond à une adresse. Vérifiez la passerelle par défaut et confirmez que l’ordinateur peut la joindre. Si la passerelle répond, mais pas l’adresse distante, vérifiez si la route au-delà du réseau local est disponible et si l’échec se produit aussi avec l’adresse IP plutôt qu’avec le nom. Faites correspondre chaque test à la couche qu’il mesure : une nouvelle tentative de l’application ne corrige pas un masque erroné, et une réponse à la requête ping de la passerelle ne prouve pas que l’application distante fonctionne correctement. Un ticket clair consigne l’adresse source, la destination, le test, le résultat et l’heure. Ces éléments permettent de cerner la prochaine équipe responsable sans modifier prématurément la configuration. Le technicien peut alors distinguer un problème d’adressage local, un problème de routage ou une défaillance propre à l’application, au lieu de réinstaller un navigateur sur la base d’un seul symptôme.

:::predict L’ordinateur portable ouvre le partage du bureau, mais pas le portail fournisseur. Il a une adresse IP valide, mais le ticket ne précise ni son masque ni sa passerelle, et ne contient aucun test de la passerelle. Que doit recueillir le technicien ensuite ?
Consignez toute la configuration d’adressage, vérifiez que la passerelle par défaut est joignable, puis comparez la résolution de nom avec un test vers une adresse IP distante. Ces résultats permettent de distinguer les défauts d’adressage local et de prochain saut des problèmes DNS ou applicatifs. Le fait que le partage fonctionne ne prouve pas que l’accès à Internet est possible.
:::

:::warning Pièges courants
- Appeler une trame un paquet au niveau Liaison de données, ou un segment au niveau Réseau, ce qui fait perdre le point à l'examen.
- Supposer que l'adresse MAC de destination reste inchangée après un routeur. Elle est reconstruite à chaque saut.
- Confondre les numéros de port et les adresses IP lorsqu'une question décrit deux onglets accédant au même serveur.
- Considérer le modèle OSI comme une série de boîtes physiquement séparées dans un système d'exploitation réel.
- Accuser la couche Application alors que le `ping` vers sa propre passerelle échoue déjà.
:::

:::exam-lens Points clés de l'examen
- Connaître les couches TCP/IP et associer chaque couche OSI à son équivalent TCP/IP.
- Nommer l'unité de données à chaque couche : donnée, segment ou datagramme, paquet, trame, bit.
- Associer les adresses MAC à la Liaison de données, les adresses IP au Réseau et les ports au Transport.
- Expliquer pourquoi l'adresse IP source reste constante à travers les routeurs tandis que les adresses MAC changent à chaque saut.
- Utiliser l'accessibilité de la passerelle pour séparer les problèmes de liaison des problèmes de routage.
:::

## Résumé

- TCP/IP comporte quatre couches : Application, Transport, Internet et Accès réseau.
- Les données TCP deviennent des segments, IP transporte des paquets et Ethernet transporte des trames.
- Un commutateur transfère par adresse MAC, un routeur achemine par adresse IP et un numéro de port identifie un service sur un hôte.
- Un paquet distant est encapsulé dans une trame destinée à l'adresse MAC de la passerelle sur le premier lien.
- Chaque routeur reconstruit la trame tout en conservant la destination du paquet IP intacte.
