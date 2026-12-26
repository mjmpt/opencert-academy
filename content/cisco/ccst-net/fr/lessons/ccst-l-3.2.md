---
id: ccst-l-3.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.2
lang: fr
title: Technologies Wi-Fi, cellulaires et filaires
summary: Différencier les technologies réseau Wi-Fi, cellulaires et filaires, y compris les bandes 802.11, le cuivre, la fibre optique et les
  sources d'interférence.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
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
Une tablette d'entrepôt fonctionne rapidement sur le Wi-Fi du quai de chargement, ralentit près du four à micro-ondes de la salle de pause et retrouve un fonctionnement parfait en données cellulaires à l'extérieur du bâtiment. Le poste fixe de bureau placé à côté de la tablette ne change jamais de vitesse parce qu'il passe par un câble. Même organisation, trois technologies, trois comportements. L'Ethernet filaire isole le trafic dans un câble. Le Wi-Fi partage le spectre radio avec les voisins et les appareils électroménagers. Le cellulaire utilise un réseau d'opérateur conçu pour la mobilité sur de vastes zones. L'examen attend une maîtrise des bandes de fréquences, une conscience des interférences et une justification claire du rôle de chaque technologie.
:::

## Ce qu'il faut savoir

### Atouts du filaire cuivre et de la fibre optique

L'Ethernet sur paire torsadée fournit un chemin guidé privé entre les extrémités. Le signal reste à l'intérieur du câble, la captation d'interférences est limitée par le torsadage et le choix de blindage, et les liaisons commutées en full duplex évitent les collisions entre stations. La négociation de vitesse est visible dans les paramètres d'interface. La fibre optique étend les avantages du filaire sur de longues distances et entre bâtiments avec une immunité totale aux bruits électriques. Les pannes filaires sont généralement binaires et locales : liaison active ou absente, erreurs dues à un câble endommagé ou erreur au panneau de brassage. Cette prévisibilité explique pourquoi les serveurs, les imprimantes et les points d'accès eux-mêmes privilégient les liaisons montantes filaires.

Les limites du filaire sont physiques. Les câbles doivent atteindre les équipements, les parcours ont des longueurs maximales et les cordons posés dans des zones publiques finissent endommagés ou débranchés. Déplacer un bureau implique de déplacer une prise ou d'ajouter un switch. La mobilité est nulle. Le coût par prise grimpe lorsque les bâtiments sont anciens ou difficiles d'accès. Aucune de ces limites ne pénalise un serveur fixe. Toutes pénalisent un lecteur portatif, un ordinateur portable visiteur ou une caméra installée là où personne ne tirera de câble.

La latence sur un Ethernet filaire sain est faible et stable. La mise en file d'attente sur les ports de switch en cas de congestion constitue la principale variable. La gigue reste minime par rapport à un canal radio partagé. Pour la qualité vocale, les transferts de fichiers et le trafic de virtualisation, les chemins filaires offrent la référence stable permettant de juger les résultats sans fil. Une règle de support en découle : validez le service en filaire d'abord lorsqu'un appareil offre les deux options, puis dépannez le chemin radio en sachant que l'application fonctionne.

### Bandes Wi-Fi, canaux et interférences

Le Wi-Fi fonctionne selon la norme IEEE 802.11. La bande des 2,4 GHz offre une portée plus grande et une meilleure pénétration des murs, avec moins de canaux qui se chevauchent en pratique, ne laissant qu'un petit ensemble de canaux non chevauchants pour une conception propre, couramment les canaux 1, 6 et 11 dans les domaines réglementaires qui les autorisent. La bande des 5 GHz offre davantage de canaux et des canaux plus larges pour des débits plus élevés avec une portée effective plus courte. La bande des 6 GHz ajoute du spectre neuf pour les appareils de génération Wi-Fi 6E avec des canaux larges et une courte portée adaptée aux salles denses. Le pilotage de bande (band steering) peut orienter automatiquement les clients compatibles vers les bandes plus rapides.

Les sources d'interférence varient selon la bande. La bande des 2,4 GHz partage son espace avec les fours à micro-ondes, le Bluetooth, les téléphones sans fil et les réseaux voisins. Les plans de canaux saturés en immeuble expliquent un Wi-Fi lent le soir qui redevient normal à midi. La bande des 5 GHz subit des règles d'évitement radar sur certains canaux ainsi que l'atténuation par les murs et le métal. La force du signal seule est trompeuse : un canal puissant mais congestionné offre un faible débit. L'utilisation du canal, les taux de retransmission et le nombre de clients font partie des preuves sans fil au même titre que les barres de signal.

La capacité sans fil est partagée et fonctionne en pratique en half duplex. Un point d'accès sert les clients associés à tour de rôle, et chaque émission d'un client peut être entendue par les autres. L'adaptation de débit réduit la vitesse de modulation lorsque la qualité du signal baisse, protégeant la liaison au prix du temps d'antenne. Un client éloigné à bas débit consomme un temps d'antenne disproportionné pour tout le voisinage. Le placement compte plus que la surenchère de puissance d'émission entre points d'accès voisins. Une approche par étude de site (site survey) vaut mieux que les suppositions pour les plaintes sans fil récurrentes.

### Réseaux cellulaires pour la mobilité étendue

Le service cellulaire utilise du spectre sous licence via des stations de base d'opérateur et un cœur de réseau conçu pour le déplacement entre cellules. Les générations nommées 4G LTE et 5G NR arbitrent entre couverture, débit et latence selon les classes d'appareils. Un téléphone, une tablette, un routeur de véhicule ou une liaison de secours sur routeur peut atteindre Internet et les VPN partout où la couverture existe. Le cellulaire constitue une technologie WAN du point de vue du campus. Il se paie par abonnement et dépend de la couverture opérateur, de la congestion et des politiques de données plutôt que des propriétaires du bâtiment.

Le cellulaire excelle pour les équipes sur le terrain, les véhicules, les sites éphémères, les routeurs de basculement et les objets connectés (IoT) devant remonter des données depuis des lieux dispersés. Il est moins adapté en coût à grande échelle, en couverture intérieure dans les bâtiments blindés et en régularité de latence comparé à la fibre filaire. Des répéteurs et des antennes externes modifient toutefois certains cas en bâtiment. Les routeurs double WAN peuvent basculer automatiquement le trafic haut débit vers le cellulaire en cas de coupure. Les tickets doivent préciser si le trafic passait par le Wi-Fi, l'Ethernet ou le cellulaire avant que quiconque ne déclare l'application lente.

Le périmètre de sécurité suit la technologie. Les chemins cellulaires traversent l'infrastructure d'un opérateur hors du contrôle de l'organisation jusqu'à atteindre une passerelle VPN ou un service cloud. Le protocole WPA protège les associations Wi-Fi. Le chiffrement cellulaire protège la liaison radio vers l'opérateur. La confidentialité organisationnelle exige toujours TLS ou un VPN sur l'une ou l'autre option sans fil. Les ports filaires nécessitent 802.1X ou un contrôle physique pour une discipline d'accès équivalente. Le choix technologique et la couche de sécurité ne doivent jamais être confondus dans les réponses d'examen.

## Comment cela fonctionne en pratique

Comparez les technologies depuis un même ordinateur portable Windows en forçant un test filaire, un test Wi-Fi et un test par partage de connexion cellulaire vers le même serveur. Relevez l'interface et le débit à chaque fois.

```
Vérification d’interface Windows
netsh wlan show interfaces
ipconfig

Vérification radio Linux
ip link show
iw dev wlan0 link

Scénario de test
Filaire : chronométrer la copie d’un fichier vers le serveur
Wi-Fi près du point d’accès : répéter le chronométrage
Wi-Fi à côté du four à micro-ondes : répéter le chronométrage
Point d’accès mobile : répéter le chronométrage
```

Le comportement Wi-Fi varie selon l'emplacement et l'activité des appareils voisins, tandis que les résultats filaires restent constants. La sortie `iw dev` sous Linux affiche le signal et le débit d'émission vers le point d'accès associé. Un test par point d'accès cellulaire prouve la santé de l'application indépendamment des réseaux du bâtiment. Lorsque seule la position Wi-Fi en salle de pause échoue, les interférences et la congestion des canaux passent en tête des causes probables. Lorsque toutes les technologies échouent vers un même serveur, le serveur ou son chemin détient la panne.

| Technologie | Portée | Comportement de partage | Meilleur usage |
| --- | --- | --- | --- |
| Ethernet filaire cuivre | LAN | Chemin commuté privé | Postes fixes et serveurs |
| Fibre optique | LAN, CAN, WAN | Chemin guidé privé | Dorsales et longues liaisons |
| Wi-Fi 802.11 | WLAN | Temps d'antenne radio partagé | Clients mobiles dans un bâtiment |
| Cellulaire | WAN | Réseau partagé opérateur | Terrain et liaisons de secours |

:::predict Constat : la tablette de l’entrepôt ralentit en Wi-Fi près du four à micro-ondes de la salle de pause, fonctionne en réseau cellulaire à l’extérieur, et l’ordinateur de bureau filaire à proximité reste stable. Quel chemin le technicien doit-il examiner en premier ?
Examinez d’abord la bande Wi-Fi de la tablette, le canal et les conditions radio locales. Le résultat en réseau cellulaire montre que la tâche peut réussir par un autre chemin d’accès, et l’ordinateur filaire fournit un point de comparaison local stable. Consignez l’emplacement de la tablette, la bande, le canal, le signal et l’heure, puis répétez la même tâche sur Ethernet si possible. Cette tendance oriente vers un problème du chemin sans fil, sans toutefois identifier encore un réglage précis du point d’accès.
:::

:::warning Pièges courants
- Appeler le service cellulaire un WLAN parce qu'aucun câble n'est visible.
- Faire confiance aux barres de signal sans vérifier l'utilisation du canal ni les retransmissions.
- Attendre la portée du 2,4 GHz avec le débit du 6 GHz dans la même pièce.
- Accuser l'application avant de disposer d'un test de référence filaire.
- Augmenter la puissance d'un point d'accès vers les voisins et aggraver la congestion.
:::

:::exam-lens Points clés de l'examen
- Les liaisons filaires sont privées, guidées et stables.
- Le 2,4 GHz porte plus loin. Les bandes 5 GHz et 6 GHz offrent davantage de capacité et de canaux.
- Les micro-ondes, le Bluetooth et les réseaux voisins perturbent le 2,4 GHz.
- Le cellulaire offre une mobilité WAN opérateur avec un coût d'abonnement.
- Validez les services en filaire avant de déboguer les chemins radio.
:::

## Résumé

- La technologie détermine conjointement les interférences, le partage, la mobilité et le coût.
- Le choix de bande arbitre entre portée et capacité de canaux.
- La voix et les transferts volumineux préfèrent le filaire ou des cellules 5 GHz propres.
- Les preuves incluent le débit, le signal, le canal et l'emplacement.
- Un test filaire de référence isole rapidement la santé de l'application.
