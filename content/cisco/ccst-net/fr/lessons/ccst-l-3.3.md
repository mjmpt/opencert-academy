---
id: ccst-l-3.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.3
lang: fr
title: Équipements terminaux sur le réseau
summary: Décrire les équipements terminaux, notamment les appareils IoT, ordinateurs, appareils mobiles, téléphones IP, imprimantes et serveurs
  selon leur rôle et leurs besoins de support.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Un ticket des services généraux mentionne un lecteur de badge qui ne remonte plus rien, une imprimante disparue de la file d'attente, un téléphone sans tonalité et un serveur avec un disque en panne. Quatre appareils, une seule armoire de brassage, quatre parcours de support différents. Les ordinateurs naviguent et calculent. Les téléphones transportent la voix. Les imprimantes acceptent les travaux. Les serveurs hébergent des services partagés. Les appareils de l'Internet des objets (IoT) mesurent et signalent avec des interfaces minimales. Nommer le type de terminal indique au technicien quels identifiants, protocoles et pièces de rechange s'appliquent. Deviner fait perdre le déplacement, car une imprimante ne se redémarre pas via une session de navigateur qu'elle n'a jamais eue.
:::

## Ce qu'il faut savoir

### Terminaux utilisateurs : ordinateurs et appareils mobiles

Les ordinateurs fixes et portables sont des terminaux polyvalents. Ils exécutent les applications utilisateur, conservent des données soumises à des règles et offrent la surface de diagnostic la plus riche : journaux du système d'exploitation, utilitaires réseau, caches de navigateur et outils de sécurité du poste. Les ordinateurs gérés reçoivent correctifs, certificats et paramètres depuis des systèmes centraux. Les appareils personnels sur le même LAN obtiennent souvent un accès réseau avec moins de contrôles dans le cadre des politiques BYOD. L'effort de support varie selon les droits d'administration. Un ordinateur portable d'entreprise verrouillé et un ordinateur domestique ouvert appellent des échanges différents.

Les appareils mobiles regroupent téléphones et tablettes se déplaçant entre cellules Wi-Fi, couverture cellulaire et périphériques Bluetooth. Leurs contraintes sont la batterie, la connectivité intermittente, des consoles d'administration plus réduites et des règles d'énergie système qui mettent en pause le trafic en arrière-plan. L'enrôlement dans une gestion des appareils mobiles (MDM) fournit les profils Wi-Fi, les paramètres VPN, les certificats et l'effacement à distance des données d'entreprise. Un téléphone qui accède à la messagerie en données cellulaires mais échoue sur le Wi-Fi du bureau prouve que le chemin vers la boîte aux lettres fonctionne et isole la panne sur l'association WLAN, les certificats ou la stratégie locale.

La diversité des périphériques complique les deux catégories. Les stations d'accueil transforment un seul port d'ordinateur portable en Ethernet, écrans et ports USB. Les casques passent par le Bluetooth, l'audio USB ou le matériel de téléphone IP. Les imprimantes et scanners se raccordent par le réseau ou en USB local. Chaque périphérique hérite du chemin réseau du terminal ou tombe en panne indépendamment de lui. Les notes de ticket doivent nommer exactement l'appareil testé. La phrase indiquant que le réseau de l'ordinateur est en panne masque si le défaut a coupé l'Ethernet, le Wi-Fi, l'appairage Bluetooth ou un pilote de station d'accueil.

### Terminaux d'infrastructure : serveurs, imprimantes et téléphones

Les serveurs fournissent des services partagés : partages de fichiers, annuaire, DNS, DHCP, applications web, bases de données et services d'impression. Plusieurs clients dépendent de chaque serveur, si bien que les pannes serveur se présentent comme des incidents multi-utilisateurs. Le support serveur ajoute la vérification des sauvegardes, la supervision des services, le contrôle des ressources et les fenêtres de maintenance. Un serveur qui répond au ping mais refuse les connexions peut souffrir d'un défaut d'annuaire, d'horloge ou d'application plutôt que d'une panne réseau. L'architecture de redondance détermine si la perte d'un serveur provoque une coupure ou passe inaperçue.

Les imprimantes réseau sont des serveurs spécialisés dotés d'un moteur d'impression. Elles écoutent les protocoles d'impression, conservent les travaux en file, signalent l'état du papier et du toner et exposent souvent une page web d'administration. Les pannes d'impression se répartissent entre pannes de file sur le poste client, pannes du spouleur sur le serveur d'impression et pannes matérielles sur l'imprimante elle-même. L'adressage statique ou les réservations DHCP maintiennent des adresses stables afin que les utilisateurs retrouvent les imprimantes après redémarrage. Une imprimante qui change d'adresse chaque nuit génère une confusion récurrente que les réservations suppriment définitivement.

Les téléphones IP sont des terminaux vocaux qui s'enregistrent auprès d'un système de contrôle d'appels sur le LAN ou le WAN. Ils séparent les VLAN voix des données sous les téléphones de bureau, tirent leur alimentation par Ethernet (PoE) lorsque celle-ci est prise en charge et exigent un traitement de qualité de service (QoS) pour les flux vocaux. Un téléphone sans tonalité peut manquer de PoE, de marquage VLAN, d'options DHCP permettant de découvrir le contrôleur d'appels ou d'identifiants d'enregistrement. Une panne de combiné reste locale à un bureau. Une panne du contrôle d'appels rend muet tout un étage. La catégorie de terminal oriente vers les premières vérifications.

### IoT et terminaux spécialisés

Les appareils de l'Internet des objets (IoT) comprennent capteurs, caméras, lecteurs de badges, thermostats, équipements médicaux, contrôleurs industriels, éclairages connectés et appareils électroménagers dotés d'interfaces réseau. Beaucoup exécutent des logiciels embarqués aux fonctions restreintes, avec des correctifs peu fréquents, des identifiants par défaut laissés inchangés et des protocoles antérieurs aux exigences de sécurité modernes. Leur modèle de support repose d'abord sur l'inventaire : connaître la liste des appareils, leurs adresses, leurs responsables, leurs circuits de mise à jour et leur placement réseau avant que les incidents n'imposent de les découvrir. Des appareils IoT non gérés sur les VLAN utilisateurs constituent un risque de sécurité autant qu'un angle mort du support.

Les terminaux spécialisés sacrifient la polyvalence au profit d'un usage ciblé. Les terminaux de paiement protègent les flux de données bancaires, les imprimantes d'étiquettes servent les entrepôts, les caisses enregistreuses mêlent rôles d'ordinateur et de périphérique, et les lecteurs d'affichage dynamique diffusent des médias en boucle depuis des serveurs. Des contrats de support fournisseur encadrent souvent ces catégories. Les équipes de support trient par impact, préservent les journaux et sollicitent les fournisseurs avec les modèles exacts et les versions de micrologiciel. Photographier les étiquettes et noter les numéros de série évite des déplacements supplémentaires.

Chaque terminal a besoin d'une identité réseau : une adresse, un nom lorsque c'est possible, un relevé de port de switch ou d'association sans fil et un propriétaire. Les outils de billetterie qui capturent ces champs transforment les pannes répétées en tendances exploitables. Une panne d'imprimante liée à un seul port de switch met en cause le câblage. La même panne d'imprimante qui suit l'appareil lors d'un déplacement met en cause l'appareil. Les fiches de terminaux transforment les anecdotes en preuves adaptées au raisonnement de scénario d'examen comme à l'escalade fournisseur réelle.

## Comment cela fonctionne en pratique

Faites l'inventaire des terminaux d'un switch depuis un PC d'administration Windows à l'aide du cache ARP, puis associez chaque adresse à une classe d'appareil par test de service.

```
Inventaire des voisins Windows
arp -a
ipconfig

Inventaire des voisins Linux
ip neighbor show
ip address show

Hypothèses de service selon le comportement des ports
Page d’administration sur le port 443 : imprimante ou téléphone possible
Port 22 ouvert avec bannière : serveur ou appareil IoT possible
Activité sur le port 5060 ou 5061 : système de téléphonie IP possible
```

Le cache ARP ou de voisinage liste les adresses qui ont réellement échangé sur la liaison, y compris les imprimantes et téléphones que les utilisateurs oublient de mentionner. Une page d'administration web sur une imprimante confirme son identité plus vite que les étiquettes d'inventaire dans un placard sombre. Les systèmes téléphoniques se signalent par leur trafic d'enregistrement et leurs paramètres dédiés de contrôle d'appels. Les serveurs révèlent leurs rôles par leurs noms DNS et leurs ports de service ouverts. Inventoriez d'abord, remplacez ensuite, reconfigurez en dernier. Cette séquence évite de remplacer du matériel sain pour une panne de câblage.

| Classe de terminal | Rôle principal | Surface de support typique | Indice de portée de panne |
| --- | --- | --- | --- |
| Ordinateur | Applications et données utilisateur | Journaux OS et utilitaires | Un utilisateur ou un bureau |
| Appareil mobile | Accès nomade | Profil MDM et état radio | Suit la personne |
| Serveur | Services partagés | Santé des services et sauvegardes | Nombreux utilisateurs à la fois |
| Imprimante | Sortie imprimée | File, spouleur, page appareil | Impressions KO, navigation OK |
| Téléphone IP | Appels vocaux | Enregistrement et VLAN | Tonalité et qualité d'appel |
| Appareil IoT | Mesurer, contrôler, remonter | Console fournisseur, inventaire | Fonction ciblée, heures atypiques |

:::predict Constat : quatre signalements proviennent d’un même local de commutation : un lecteur de badge a cessé de transmettre, une imprimante a disparu de la file d’attente, un téléphone n’a pas de tonalité et un serveur signale une panne de disque. Le technicien doit-il traiter ces incidents comme une seule panne réseau ?
Non. Les symptômes concernent des rôles de terminaux et des voies de prise en charge différentes. Vérifiez la joignabilité du lecteur de badge ainsi que le responsable ou le fournisseur à contacter, distinguez la file d’impression ou le spouleur de l’imprimante elle-même, vérifiez l’alimentation et l’enregistrement du téléphone, puis suivez la procédure d’incident de stockage du serveur. Déterminez si d’autres utilisateurs que ceux de ces appareils sont touchés avant de déclarer une panne réseau commune. Consignez pour chaque appareil son identité, son adresse, son emplacement et l’étendue du problème.
:::

:::warning Pièges courants
- Traiter une imprimante comme un petit ordinateur doté d'une ouverture de session classique.
- Ignorer l'inventaire IoT jusqu'à ce qu'un appareil inconnu provoque un incident.
- Dépanner un combiné téléphonique alors que l'enregistrement au contrôleur d'appels a échoué dans tout le bâtiment.
- Laisser le DHCP renuméroter les imprimantes chaque nuit au lieu de réserver leurs adresses.
- Tester le réseau sans nommer quelle classe de terminal a échoué.
:::

:::exam-lens Points clés de l'examen
- Les ordinateurs et mobiles servent les utilisateurs. Les serveurs servent tout le monde.
- Les imprimantes exposent des files et des pages d'administration. Les téléphones exposent un état d'enregistrement.
- Les appareils IoT exigent un inventaire, des responsables et des circuits de mise à jour.
- Les fiches de terminaux relient adresse, port et propriétaire pour les pannes répétées.
- L'étendue de la panne révèle la classe d'appareil avant de sortir les outils.
:::

## Résumé

- Nommez la classe de terminal pour choisir les premiers tests.
- L'état de gestion détermine les preuves et contrôles disponibles.
- Les serveurs concentrent l'impact. Les imprimantes et téléphones l'isolent.
- La croissance de l'IoT fait de l'inventaire un devoir de sécurité.
- Les réservations d'adresses stabilisent les imprimantes et les équipements spécialisés.
