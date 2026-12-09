---
id: ccst-l-1.5
exam: ccst-net
lang: fr
title: "Applications et protocoles"
summary: "Décrire TCP, UDP, FTP, SFTP, TFTP, HTTP, HTTPS, DHCP, DNS, ICMP et NTP selon leur fonction, transport, port et fiabilité."
---

## Scénario

Un utilisateur signale que le lecteur partagé fonctionne, que les pages web se chargent lentement, que l'horloge de l'imprimante dérive de plusieurs minutes et qu'un nouvel ordinateur portable affiche une adresse commençant par 169.254. Cinq plaintes semblent sans rapport jusqu'à ce que les noms de protocoles les classent. Le lecteur partagé utilise des services de fichiers sur TCP. Les pages web utilisent HTTP sur TCP, sécurisé en HTTPS. La dérive horaire pointe vers NTP. Une adresse dans `169.254.0.0/16` signale un échec DHCP et un adressage automatique local. Chaque protocole possède un rôle, un transport et des ports courants. Le support de premier niveau consiste largement à reconnaître quel service nommé est responsable du symptôme.

## Ce qu'il faut savoir

### Choix du transport : fiabilité TCP contre rapidité UDP

TCP fournit un flux d'octets orienté connexion et fiable. Les extrémités effectuent une négociation en trois temps (three-way handshake), les numéros de séquence ordonnent le flux, les accusés de réception confirment la bonne réception, les segments perdus sont retransmis, et les contrôles de flux et de congestion régulent l'envoi. TCP convient au trafic web, au transfert de fichiers, à l'envoi de courriels, au shell sécurisé et à tout service où des octets manquants corrompraient le résultat. Le coût est la surcharge et le blocage en tête de file : un segment perdu peut retarder les données suivantes jusqu'à l'arrivée de la retransmission, car l'application réceptrice attend les octets dans l'ordre.

UDP fournit des datagrammes sans connexion, sans poignée de main, sans retransmission et sans garantie d'ordre. La taille d'en-tête est réduite et la latence est prévisible, ce qui convient aux requêtes DNS, à DHCP, à NTP, aux médias en continu, à la voix et aux jeux en ligne. Les applications qui nécessitent de la fiabilité sur UDP doivent l'implémenter elles-mêmes ou tolérer des pertes occasionnelles. DNS utilise principalement le port UDP 53 pour les requêtes courtes et bascule sur TCP pour les réponses volumineuses ou les transferts de zone. Les offres et requêtes DHCP circulent en diffusion UDP. NTP utilise le port UDP 123 avec des horodatages échangés dans les deux sens.

Un réflexe utile pour l'examen associe chaque application à son transport. FTP, SFTP, HTTP, HTTPS, SSH et SMTP fonctionnent sur TCP. DNS, DHCP, TFTP, les requêtes SNMP, NTP, les médias RTP et les outils reposant sur ICMP fonctionnent par datagrammes, ICMP lui-même se situant à côté d'IP plutôt qu'à l'intérieur de TCP ou UDP. TFTP est l'exception instructive parmi les noms de transfert de fichiers : malgré sa fonction de transfert, il emprunte le port UDP 69 et sacrifie les fonctionnalités au profit de la simplicité, ce qui explique sa présence dans les contextes de démarrage réseau et de configuration d'équipements.

### Protocoles de transfert de fichiers et du web

FTP est un protocole de transfert de fichiers ancien utilisant le port TCP 21 pour le contrôle et des connexions de données séparées. Il transmet les identifiants et le contenu des fichiers sans chiffrement, sauf ajout explicite d'une variante sécurisée. SFTP est un protocole différent malgré un nom similaire. SFTP s'exécute comme sous-système de SSH sur le port TCP 22 et chiffre les identifiants comme les données. FTPS encapsule FTP dans TLS et constitue une troisième variante. Les questions d'examen exploitent ces noms quasi identiques. Associez la propriété de sécurité : FTP en clair expose les données, SFTP sécurise le transfert de fichiers dans SSH, FTPS sécurise FTP avec des certificats.

HTTP est le protocole de transfert web défini par une sémantique de requêtes et de réponses, des méthodes telles que GET et POST, des codes d'état et des en-têtes. HTTP en clair utilise le port TCP 80 et transporte un contenu lisible par tout équipement sur le chemin. HTTPS encapsule HTTP dans TLS sur le port TCP 443, en authentifiant le serveur par un certificat et en chiffrant l'échange. Un avertissement de certificat dans un navigateur signale un problème d'identité HTTPS, et non une panne Ethernet. Les redirections du port 80 vers le port 443 correspondent au comportement normal d'un site, tandis qu'une règle bloquant le port 443 provoque un échec de connexion après la réussite du DNS et du routage.

Les tâches de support liées au transfert de fichiers suivent les ports des protocoles. Un pare-feu autorisant le port 22 mais bloquant le port 21 interrompt FTP alors que SFTP fonctionne. Les connexions de données FTP en mode passif ou actif compliquent les règles de pare-feu car les canaux de données utilisent des ports et des directions supplémentaires. TFTP ne requiert ni authentification ni chiffrement : son créneau restant est donc le provisionnement d'équipements sur un réseau local de confiance. Les recommandations du centre d'assistance ne doivent jamais faire transiter d'identifiants de production en FTP clair ou en TFTP lorsque SFTP ou un transfert géré HTTPS est disponible.

### Protocoles d'infrastructure derrière chaque symptôme

DHCP attribue automatiquement aux clients l'adresse IP, le masque de sous-réseau, la passerelle par défaut et les adresses des serveurs DNS. L'échange classique comprend Discover, Offer, Request et Acknowledgement, souvent retenu sous l'acronyme DORA. Un client qui ne parvient pas à obtenir un bail peut configurer une adresse lien local `169.254` en IPv4. Cette adresse ne joint au mieux que les pairs du lien local, ce qui explique un ordinateur portable qui semble câblé mais n'atteint rien au-delà de son propre segment. Les minuteurs de renouvellement actualisent normalement les baux avant expiration : des pertes intermittentes d'adresse peuvent donc provenir de pannes de serveur ou de relais DHCP.

DNS traduit les noms en adresses et conserve de nombreux types d'enregistrements. Les enregistrements A et AAAA renvoient respectivement des adresses IPv4 et IPv6. Les enregistrements CNAME créent un alias d'un nom vers un autre. Les enregistrements MX désignent les serveurs de messagerie. Les enregistrements PTR assurent la résolution inverse. Les navigateurs, les systèmes d'exploitation et les serveurs mettent chacun les réponses en cache avec une durée de vie (TTL). Un `ping` par adresse IP qui réussit alors qu'un `ping` par nom échoue isole un problème DNS. Un `ping` par nom qui résout vers la mauvaise adresse pointe vers le cache, des modifications du fichier hosts ou des paramètres de résolveur mal configurés.

ICMP transporte les erreurs et les messages de diagnostic à côté d'IP. Echo Request et Echo Reply alimentent `ping`. Les messages Time Exceeded aident `traceroute` à révéler les sauts. Les codes Destination Unreachable expliquent les problèmes de réseau, d'hôte et de port. Les pare-feu limitent souvent ICMP : le silence est donc une preuve faible. NTP maintient les horloges synchronisées via le port UDP 123 et des serveurs hiérarchiques appelés strates (strata). Une dérive horaire casse la validation des certificats, la corrélation des journaux, les jetons d'authentification et les horodatages de fichiers. Un ordinateur en avance de plusieurs minutes peut rejeter des certificats HTTPS valides car le navigateur estime que le certificat n'est pas encore valide ou est déjà expiré.

## Comment cela fonctionne en pratique

Depuis un ordinateur portable Windows, testez la résolution de noms, le trafic d'écho et l'attribution d'adresse. Les résultats séparent le DNS, la gestion ICMP et l'état DHCP.

```
Windows checks
ipconfig /all
ping -n 4 192.168.20.1
ping -n 4 printer.local
nslookup fileserver
w32tm /query /status
```

Le `ping` vers la passerelle teste l'accessibilité IP locale. Le `ping` vers `printer.local` teste le nom ainsi que l'adresse résolue. `nslookup` interroge directement un serveur DNS et indique quel serveur a répondu, séparant ainsi les problèmes de cache du résolveur des problèmes de données du serveur. `ipconfig /all` montre si DHCP a fourni l'adresse, la passerelle et le serveur DNS, ou si la carte est retombée sur `169.254`. La requête d'horloge révèle l'état de synchronisation, ce qui compte lorsque des certificats HTTPS semblent invalides. Un ticket, quatre protocoles, quatre verdicts distincts.

| Service | Transport | Port courant | Rôle principal |
| --- | --- | --- | --- |
| HTTP | TCP | 80 | Transfert web en clair |
| HTTPS | TCP avec TLS | 443 | Transfert web chiffré |
| FTP | TCP | 21 contrôle | Ancien transfert de fichiers |
| SFTP | TCP SSH | 22 | Transfert de fichiers chiffré |
| TFTP | UDP | 69 | Transfert de fichiers local simple |
| DHCP | UDP | 67 et 68 | Attribution d'adresses |
| DNS | UDP surtout, TCP si besoin | 53 | Résolution de noms |
| ICMP | À côté d'IP | Aucun port | Erreurs et écho |
| NTP | UDP | 123 | Synchronisation d'horloge |

## Pièges courants

- Confondre SFTP et FTPS, ou supposer que FTP chiffre le trafic.
- Considérer ICMP comme un service TCP ou UDP doté d'un numéro de port.
- Qualifier une adresse `169.254` d'adresse Internet routée.
- Accuser les serveurs web pour des erreurs de certificat causées par des horloges décalées.
- Interpréter un `ping` échoué comme la preuve que le DNS est en panne alors que le `ping` par adresse IP échoue également.

## Points clés de l'examen

- TCP est fiable et ordonné. UDP est sans connexion et à faible surcharge.
- FTP est un transfert de fichiers TCP en clair, SFTP est un transfert via SSH sur le port 22, TFTP utilise le port UDP 69.
- HTTP port 80 est en clair, HTTPS port 443 ajoute TLS.
- DHCP fournit les données d'adressage. DNS fournit les noms. ICMP fournit les erreurs et l'écho. NTP fournit l'heure.
- Connaître parfaitement les ports 53, 67 et 68, 69, 80, 123, 443 et 22.

## Résumé

- La reconnaissance des protocoles associe rapidement chaque symptôme à son responsable.
- Un `ping` par IP réussi accompagné d'un échec par nom isole le DNS.
- Un échec DHCP laisse souvent une adresse lien local `169.254`.
- La précision de l'horloge conditionne la confiance HTTPS et la fiabilité des journaux.
- La sécurité du transfert de fichiers dépend du choix entre FTP, SFTP et FTPS.
