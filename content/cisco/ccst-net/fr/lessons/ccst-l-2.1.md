---
id: ccst-l-2.1
exam: ccst-net
lang: fr
title: "Adresses IPv4 privées, publiques et NAT"
summary: "Comparer les adresses IPv4 privées et publiques, les classes d'adresses et les concepts NAT incluant la portée de traduction et le mappage de ports."
---

## Scénario

Un bureau à domicile compte douze ordinateurs portables du personnel derrière un seul routeur haut débit. Une seule adresse IPv4 publique appartient au routeur côté Internet. Chaque portable affiche une adresse `192.168` sur le réseau interne, et un fournisseur demande l'adresse publique d'un ordinateur précis pour une vérification de licence. Le technicien doit expliquer que les ordinateurs portables ne possèdent pas chacun une adresse publique. Leurs adresses privées sont traduites au niveau du routeur, plusieurs vers une, à l'aide des numéros de port pour séparer le trafic de retour. Cette seule idée explique le partage d'Internet à domicile, l'adressage VPN de succursale et pourquoi deux sites peuvent utiliser les mêmes plages privées en interne.

## Ce qu'il faut savoir

### Les adresses publiques sont routées globalement, les adresses privées sont locales

Les adresses IPv4 publiques sont allouées depuis l'espace unicast mondial et sont routables sur Internet. Les fournisseurs d'accès obtiennent des blocs via les registres régionaux et attribuent des adresses ou des blocs plus larges aux clients. Une adresse publique doit être unique dans le monde entier. Les adresses IPv4 privées de la RFC 1918 sont réservées à un usage local et ne sont jamais routées sur l'Internet public en tant que telles. Les organisations peuvent réutiliser les mêmes plages privées sur de nombreux sites car l'espace privé s'alloue librement localement sans enregistrement.

Les trois blocs IPv4 privés sont `10.0.0.0/8` couvrant `10.0.0.0` à `10.255.255.255`, `172.16.0.0/12` couvrant `172.16.0.0` à `172.31.255.255` et `192.168.0.0/16` couvrant `192.168.0.0` à `192.168.255.255`. Notez que le bloc intermédiaire s'arrête à `172.31`, donc `172.32.0.0` est publique. L'espace de bouclage (loopback) `127.0.0.0/8` n'est ni un espace privé ni un espace Internet public. L'espace lien local `169.254.0.0/16` sert à l'autoconfiguration sur un seul lien. Les questions d'examen placent des adresses pièges proches des bornes comme `172.32.1.1` pour tester la précision des plages.

Les classes d'adresses constituent un cadre pédagogique historique. La classe A désignait à l'origine un premier bit à 0 et une partie réseau par défaut en `/8`, la classe B un motif initial `10` avec `/16`, la classe C un motif initial `110` avec `/24`, la classe D le multicast et la classe E les adresses réservées. Le routage moderne utilise le routage sans classe (CIDR) avec des longueurs de préfixe : les noms de classes subsistent donc surtout comme vocabulaire d'examen et valeurs par défaut d'anciennes questions. Ne laissez jamais une étiquette de classe supplanter un masque de sous-réseau explicite. Une adresse `192.168` avec un masque `/25` forme deux sous-réseaux, quoi qu'en suggère son historique de classe.

### Le NAT traduit les adresses internes privées vers des adresses externes publiques

La traduction d'adresses réseau (NAT) sur un routeur domestique ou de bureau associe des adresses et ports privés internes à l'adresse publique du routeur et à des numéros de port temporaires. La forme courante est le NAT overload, aussi appelé PAT (Port Address Translation). Vingt portables peuvent partager une seule adresse publique car chaque flux sortant reçoit un port source public distinct. Le trafic de retour correspond à l'entrée de la table de traduction selon le protocole, l'adresse et le port, puis le routeur réécrit la destination vers le bon hôte privé. La table de traduction est un état conservé en mémoire du routeur et effacé lorsque les flux se terminent ou que le routeur redémarre.

Le NAT statique associe de façon permanente une adresse privée à une adresse publique, généralement pour publier un serveur interne. Le NAT dynamique puise dans un pool d'adresses publiques, une par hôte interne à la fois. Le NAPT surcharge de nombreux hôtes internes sur moins d'adresses publiques grâce aux ports. Le double NAT se produit lorsque deux routeurs appliquent le NAT en série, ce qui est courant lorsqu'un routeur d'opérateur précède un routeur client. Le double NAT laisse passer le trafic sortant ordinaire, mais la redirection de ports entrante et certains trafics VPN ou de jeu nécessitent des entrées supplémentaires sur les deux couches.

Le NAT réécrit également les sommes de contrôle et suit les sessions pour TCP et UDP. Certains protocoles intègrent des adresses IP dans leur charge utile, comme l'ancien mode actif de FTP et certains protocoles vocaux. Le NAT ordinaire peut casser ces adresses intégrées à moins qu'une passerelle applicative (ALG) n'intervienne. Cette fragilité explique pourquoi les conceptions modernes préfèrent des protocoles tolérant le NAT, IPv6 sans NAT ou des proxys explicites. Les questions de niveau débutant testent généralement l'idée d'adresse partagée et la distinction par port plutôt que la réécriture de charge utile.

### Conséquences pour le travail de support

Lorsqu'un fournisseur demande l'adresse publique d'un ordinateur portable derrière un NAT de bureau, la réponse exacte est l'adresse publique de sortie du bureau à cet instant, partagée avec tous les autres hôtes. Les services de vérification d'adresse publique affichent l'adresse de traduction du routeur, pas celle du portable. Pour un accès entrant vers un hôte interne précis, les choix sont la redirection de port (port forwarding) sur le routeur, un VPN vers le LAN ou un service de tunnel. Chaque choix comporte des conséquences de sécurité qui doivent être documentées dans le ticket.

Les plages privées de deux succursales doivent différer lorsque les sites sont interconnectés via VPN ou liaisons louées. Si le siège utilise `192.168.1.0/24` et qu'une succursale a copié la même plage, le trafic routé ne peut pas distinguer les deux réseaux. Le personnel de support observe alors un fonctionnement local sur chaque site et un échec total entre sites. Le correctif consiste à réadresser un site vers un bloc planifié tel que `192.168.31.0/24`, et non à bricoler le pare-feu. Les plans d'adressage préviennent des catégories entières de pannes.

Les événements NAT ont leur place dans les tickets. Notez l'adresse interne, le port interne le cas échéant, l'adresse publique, le protocole, la destination et l'horodatage. Sans le port et l'horodatage, les journaux de l'opérateur ne permettent pas d'identifier quel hôte interne est à l'origine d'un signalement. La synchronisation horaire soutient donc la traçabilité NAT. Les analyses entrantes non sollicitées qui ne correspondent à aucune entrée de traduction sont rejetées par le comportement avec état du NAT, ce qui explique pourquoi les routeurs domestiques semblent protecteurs même si le NAT a été conçu pour partager des adresses plutôt que comme politique de sécurité.

## Comment cela fonctionne en pratique

Sur le PC de bureau, notez l'adresse privée ainsi que l'adresse publique du routeur affichée par une page de vérification externe. Sur le routeur, le principe de la table de traduction est prouvé par la réussite des flux sortants.

```
Windows inside address check
ipconfig

Router translation concept shown as text
inside local 192.168.1.45 ports 51234 to 51290
public address on WAN interface: one provider IPv4
Destination web server port 443
Return traffic matched by protocol, address, and port
```

L'ordinateur portable ne possède que l'adresse privée. Les flux web sortants réussissent parce que le routeur crée des entrées de traduction indexées par l'adresse et le port internes. Les réponses reviennent vers l'adresse publique partagée et sont réécrites vers le bon portable. Une licence fournisseur liée à une adresse publique voit le bureau comme un seul hôte. L'accès entrant depuis Internet vers le portable échoue par défaut car aucune entrée n'existe. La redirection de port, un VPN ou un tunnel sortant modifie ce comportement de façon délibérée.

| Plage | Bloc privé | Ordre de grandeur | Usage typique |
| --- | --- | --- | --- |
| `10.0.0.0/8` | `10.0.0.0` à `10.255.255.255` | Environ 16 millions | Grands réseaux d'entreprise |
| `172.16.0.0/12` | `172.16.0.0` à `172.31.255.255` | Environ 1 million | Réseaux de taille moyenne |
| `192.168.0.0/16` | `192.168.0.0` à `192.168.255.255` | 65536 adresses | Domicile et petit bureau |
| `169.254.0.0/16` | Autoconfiguration lien local | Un seul lien | Repli en cas d'échec DHCP |

## Pièges courants

- Qualifier `172.32.0.0` de privée. Le bloc privé s'arrête à `172.31.255.255`.
- Supposer que chaque portable derrière un NAT possède une adresse publique.
- Tenter de router des adresses privées sur l'Internet public. Les opérateurs les rejettent.
- Laisser les classes par défaut supplanter un masque de sous-réseau explicite dans un scénario.
- Omettre les ports et les horodatages lors du signalement d'abus liés à une traduction NAT.

## Points clés de l'examen

- Connaître précisément les trois blocs RFC 1918 et la limite de `172.16/12`.
- Le NAT overload partage une adresse publique à l'aide de ports sources distincts.
- L'état de la table de traduction associe les réponses aux hôtes internes.
- Le NAT statique publie un hôte. Le NAT dynamique utilise un pool. L'overload utilise des ports.
- Les étiquettes de classe appartiennent au passé. La longueur de préfixe décide dans les questions modernes.

## Résumé

- L'espace privé est réutilisable localement et non routé sur Internet.
- L'espace public est unique au monde et routable.
- Le NAT overload est le modèle par défaut à domicile et au bureau.
- Des plages privées qui se chevauchent cassent le routage inter-sites et exigent un réadressage.
- Consignez adresse, port, protocole et heure pour la traçabilité NAT.
