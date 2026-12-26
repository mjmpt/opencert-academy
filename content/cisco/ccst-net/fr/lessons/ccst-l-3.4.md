---
id: ccst-l-3.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.4
lang: fr
title: Configuration et vérification de la connectivité sur les systèmes clients
summary: Montrer comment configurer et vérifier la connectivité réseau sur Windows, Linux, macOS, Android et iOS à l'aide des utilitaires courants
  et des réglages sans fil.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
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
Un kit pour nouvel arrivant comprend un ordinateur portable Windows, une station Linux, un Mac emprunté au design, un téléphone Android et un iPhone de test. Chaque appareil doit rejoindre le Wi-Fi du bureau, recevoir une adresse par DHCP, résoudre le nom du serveur de fichiers et prouver son accessibilité avant la clôture du ticket de remise. Les écrans de paramètres diffèrent fortement. La logique est identique partout : rejoindre le bon réseau, obtenir une adresse, confirmer la passerelle, confirmer le DNS, confirmer la destination. La compétence de premier niveau consiste à dérouler ces mêmes cinq vérifications sur n'importe lequel de ces systèmes sans chercher des menus identiques.
:::

## Ce qu'il faut savoir

### Les cinq vérifications qui ne changent jamais

La première vérification est l'association ou la liaison. Sur les réseaux filaires, le voyant de liaison et la vitesse négociée prouvent le chemin du câble. En Wi-Fi, le client doit s'associer à l'identifiant de réseau (SSID) visé et s'authentifier. La deuxième vérification est l'adressage. Le DHCP doit fournir une adresse IPv4, un masque, une passerelle et un serveur DNS, ou un profil géré doit fournir des paramètres équivalents. Une adresse de repli 169.254 sous Windows signale un échec DHCP même lorsque l'association a réussi. La troisième vérification est la joignabilité de la passerelle, normalement via un ping vers l'adresse de la passerelle par défaut.

La quatrième vérification est la résolution de noms. Effectuez un ping sur la destination par son nom. La réussite par adresse IP avec échec par nom isole le DNS. La cinquième vérification est l'accessibilité de la destination sur le véritable port de service, par exemple en consultant une page web interne ou en ouvrant un partage de fichiers par son nom. Les utilitaires des systèmes d'exploitation diffèrent, mais chacun expose les informations d'adresse, de passerelle, de résolveur et des outils de test. Les techniciens qui mémorisent les résultats attendus plutôt que l'arborescence des menus passent d'une plateforme à l'autre sans difficulté.

Les réglages sans fil du client méritent une attention précoce. La préférence de bande, la rotation d'adresse privée sur les téléphones, les règles de connexion automatique VPN et les certificats expirés imitent chacun une panne réseau. Un téléphone connecté au mauvais réseau masqué avec un signal fort l'emporte parfois sur le bon réseau au signal faible dans la logique par défaut de certains clients. Nommer le réseau connecté dans le ticket évite des heures d'hypothèses côté serveur. Photographiez l'écran Wi-Fi lorsqu'un utilisateur ne parvient pas à décrire l'état en termes réseau.

### Utilitaires Windows, Linux et macOS

Windows expose les informations d'adressage via les Paramètres, le Panneau de configuration et la commande `ipconfig`. `ipconfig` affiche les adresses IPv4 et IPv6, les masques, les passerelles et les serveurs DNS sous forme compacte. `ipconfig /all` ajoute l'état DHCP, les durées de bail, l'adresse MAC et les détails de carte réseau. `ping` teste l'accessibilité par écho. `tracert` révèle les sauts routés. `nslookup` interroge directement un serveur DNS choisi. `netsh wlan show interfaces` indique le réseau Wi-Fi connecté, la bande, le canal, le signal et les débits de réception ou d'émission, ce qui constitue le moyen le plus rapide de confirmer que le portable a rejoint le réseau prévu à un débit cohérent.

Linux expose les mêmes informations via la famille de commandes `ip`. `ip address show` liste les interfaces, les adresses et l'état de liaison. `ip route show` liste les routes par défaut et connectées. `ip neighbor show` liste les adresses de couche liaison résolues. `ping` envoie des requêtes d'écho ICMP avec contrôle du nombre d'envois. `resolvectl status` sur les systèmes basés sur systemd affiche les serveurs DNS par interface, les caches et les domaines appris. Les gestionnaires réseau graphiques reflètent ces éléments dans les panneaux de configuration. Les sorties de commandes ont toute leur place dans les tickets car des captures d'écran de fenêtres sont plus difficiles à comparer entre visites.

macOS place l'état réseau dans Réglages Système et les panneaux Réseau, avec les rôles intégrés de chaque interface, notamment Wi-Fi, Ethernet, VPN et adaptateurs sur station d'accueil. Les outils de terminal incluent `ifconfig` pour les détails d'interface, `route -n get default` pour la passerelle par défaut, `ping` pour les tests d'écho et les commandes `scutil` et `networksetup` pour une inspection approfondie. Maintenir la touche Option en ouvrant le menu Wi-Fi révèle le canal, la bande et les débits négociés sur les versions prises en charge. Les noms changent selon la plateforme. Les cinq vérifications restent la liste de contrôle.

### Vérifications clients sur Android et iOS

Android affiche le nom du réseau Wi-Fi connecté, la force du signal, la bande de fréquences, la vitesse de liaison ainsi que l'adresse IP, la passerelle, le préfixe et les affectations DNS dans la vue des détails réseau de la connexion enregistrée. Le mode Avion, le basculement vers les données mobiles, les profils VPN et les réglages de DNS privé par application peuvent rediriger le trafic hors du chemin du bureau. Tester en désactivant temporairement les données mobiles prouve si le chemin Wi-Fi du bureau fonctionne par lui-même. Les règles d'économiseur de batterie qui suspendent le réseau en arrière-plan expliquent les retards de messagerie qui disparaissent lorsque l'écran reste allumé.

iOS affiche le réseau rejoint, le comportement d'Assistance Wi-Fi, la rotation d'adresse Wi-Fi privée et les détails de passerelle dans une présentation moins exposée que sur ordinateur. Les vues de réglages confirment la connexion, tandis qu'une page de test sur le réseau local prouve l'accessibilité depuis l'appareil. Les adresses privées rotatives sont des fonctions normales de confidentialité et doivent être distinguées des pannes. Un réseau d'entreprise qui authentifie par adresse matérielle doit tenir compte de cette rotation ou recourir plutôt à une authentification par certificat. Nommer correctement la fonctionnalité met fin à de nombreuses fausses escalades.

L'ordre de support reste constant sur les systèmes mobiles. Confirmez le nom du réseau. Désactivez les chemins de repli le temps d'un test. Lisez l'adresse et la passerelle attribuées. Joignez un hôte de test local par adresse. Joignez-le par nom. Essayez la véritable application. Relevez la bande et le signal lorsqu'ils sont disponibles. Les agences suivent la même discipline : une panne qui suit un seul téléphone relève du profil client, tandis qu'une panne qui touche tous les téléphones d'une même pièce relève du WLAN ou de la passerelle.

## Comment cela fonctionne en pratique

Exécutez d'abord les cinq vérifications sur Windows, puis reproduisez-les sous Linux. Les captures de paquets sont inutiles lorsque les tests d'adresse, de passerelle, de résolution et de destination réussissent tous.

```
Windows
ipconfig /all
ping 192.168.20.1
ping fileserver
netsh wlan show interfaces

Linux
ip address show
ip route show
ping -c 4 192.168.20.1
ping -c 4 fileserver
ip -s link show
```

La sortie `ipconfig` de Windows nomme la carte, l'état DHCP, l'adresse, le masque, la passerelle et le DNS. Une adresse en 169.254 arrêterait la séquence à la deuxième vérification. Sous Linux, `ip route` affiche la route par défaut via la même passerelle. Les réponses de l'adresse de passerelle valident les vérifications un à trois. Un ping réussi par nom ajoute la quatrième vérification puisque la résolution a abouti. Les statistiques de liaison Linux exposent les compteurs d'erreurs qui orientent vers un souci de câblage ou de radio lorsqu'ils augmentent. Les mêmes cinq verdicts existent désormais sur deux plateformes avec deux vocabulaires.

| Plateforme | Vue des adresses | Vue de la passerelle | Test de nom |
| --- | --- | --- | --- |
| Windows | ipconfig et ipconfig /all | Affichée par carte | ping nom, nslookup |
| Linux | ip address show | ip route show default | ping nom, resolvectl status |
| macOS | Réglages réseau, ifconfig | route get default | ping nom, requêtes dans Terminal |
| Android | Détails réseau Wi-Fi | Champs de la vue détails | Navigateur ou application ping par nom |
| iOS | Réglages et détails Wi-Fi | Preuve par page de test locale | Navigateur par nom local |

:::predict Un ordinateur portable Windows possède une adresse et une passerelle valides. Le ping par adresse IP réussit, mais échoue avec le nom du serveur de fichiers. Quelle vérification faut-il effectuer ensuite ?
Comparez le serveur DNS configuré et effectuez une résolution de nom, car le test IP réussi montre déjà que le chemin vers la destination fonctionne.
:::

:::warning Pièges courants
- Tester d'abord par nom et déclarer le DNS en panne alors que l'association n'a jamais abouti.
- Se fier au basculement sur les données mobiles comme preuve que le Wi-Fi du bureau fonctionne.
- Ignorer la rotation d'adresse privée et les informations de bande sur les téléphones récents.
- Accepter une adresse en 169.254 comme un adressage attribué valide.
- Enregistrer des captures d'écran sans texte indiquant le nom du réseau, l'adresse ou la passerelle.
:::

:::exam-lens Points clés de l'examen
- Cinq vérifications : connexion, adresse, passerelle, résolution, destination.
- `ipconfig /all` ajoute les preuves du bail DHCP sous Windows.
- `ip address` et `ip route` reflètent les mêmes éléments sous Linux.
- Désactivez les chemins de repli pour un test mobile propre.
- Consignez le nom du réseau, la bande, le débit, l'adresse, la passerelle et le DNS.
:::

## Résumé

- Les plateformes diffèrent par leurs menus et s'accordent sur la logique.
- Les preuves d'adressage séparent les pannes DHCP des pannes de routage.
- Les tests par nom isolent les échecs de résolution après un succès IP.
- Les détails sans fil évitent la confusion entre réseaux.
- Un test filaire réussi reste préférable aux suppositions sans fil.
