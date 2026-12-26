---
id: ccst-l-5.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.2
lang: fr
title: Capture de paquets avec Wireshark
summary: Réaliser une capture de paquets avec Wireshark, appliquer des filtres de capture et d'affichage, et enregistrer les captures dans un
  fichier pour analyse.
origin: ai-draft
sources:
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
- url: https://man7.org/linux/man-pages/man8/tcpdump.8.html
  title: tcpdump(8) Linux manual page
  checked: 2026-12-09
  expect:
  - capture file
  - network interface
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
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
Une session de bureau à distance subit des saccades pendant exactement dix secondes toutes les heures. Les pertes de ping semblent aléatoires et chaque redémarrage paraît aider jusqu'au cycle suivant. L'équipe réseau soupçonne des retransmissions et des réinitialisations que de simples bilans de ping masquent. La preuve décisive se trouve un niveau plus bas, dans les trames elles-mêmes. Wireshark enregistre le trafic en direct depuis une interface choisie, décode les protocoles et sauvegarde la session pour inspection. La compétence attendue au niveau débutant consiste à lancer la bonne capture, reproduire la panne, arrêter proprement, sauvegarder le fichier et noter l'hôte de capture, l'interface, les filtres et la fenêtre temporelle afin que les preuves restent interprétables.
:::

## Ce qu'il faut savoir

### Filtres de capture et filtres d'affichage

Un filtre de capture décide quels paquets sont enregistrés. Il utilise la syntaxe Berkeley Packet Filter (BPF) dans les options de capture de Wireshark et s'applique avant le stockage, ce qui réduit la taille du fichier et le bruit. Parmi les exemples figurent les filtres d'adresse d'hôte comme `host 192.168.20.25`, les filtres de port comme `port 443` et les formes composées reliées par les opérateurs `and` ou `or`. Un filtre de capture trop large noie une interface chargée sous des trames sans rapport. Un filtre trop étroit risque d'exclure complètement la conversation défaillante. Choisissez en fonction de la panne : l'hôte et le port du service suffisent généralement.

Un filtre d'affichage décide quels paquets déjà capturés sont montrés à l'écran après coup. Il utilise la syntaxe d'affichage Wireshark comme `ip.addr`, `tcp.port`, `http.request`, `dns.flags.response` et des opérateurs de comparaison. Les filtres d'affichage sont réversibles et sûrs à expérimenter pendant l'analyse. Les filtres de capture sont irréversibles dès lors qu'une classe de paquets n'a jamais été enregistrée. Consignez les deux expressions de filtre dans le ticket. Lorsque la panne disparaît pendant la capture, les filtres et l'heure de début sur l'interface permettent de savoir si le test couvrait bien le chemin défaillant.

Le mode promiscuous et l'emplacement de la capture déterminent l'exhaustivité. Un port de commutateur ne délivre normalement que le trafic destiné à l'hôte rattaché plus les diffusions. Capturer sur un poste terminal permet de voir clairement les conversations de cet hôte. Capturer sur un tap réseau ou un port miroir (SPAN) de commutateur permet d'observer plus largement les flux choisis. La capture sans fil nécessite la prise en charge du mode monitor pour les trames de gestion. Indiquez honnêtement le point de capture dans vos notes. L'absence d'une classe de paquets sur une capture de terminal prouve peu de choses sur les autres segments.

### Mener une session de capture rigoureuse

Sélectionnez la bonne interface sur l'écran d'accueil ou dans les options de capture. Le graphique d'interface affiche le débit de paquets en direct, ce qui aide à confirmer que l'adaptateur choisi transporte le trafic visé. Saisissez un filtre de capture lorsque la catégorie de panne est connue. Démarrez la capture. Reproduisez la panne en exécutant l'action utilisateur initiale, idéalement avec un collègue qui chronomètre l'événement. Arrêtez la capture rapidement après le succès ou l'échec. Les captures longues sur des interfaces chargées grossissent vite et les règles de confidentialité limitent la rétention, donc des fichiers courts et ciblés sont préférables.

Les volets Packet list, Packet details et Packet bytes décodent chaque trame par couche protocolaire. La colonne des protocoles dans la liste des paquets montre la pile de protocoles de chaque trame, comme Ethernet, IP, TCP et TLS. Les statistiques Conversations et Endpoints résument les hôtes et les flux. Follow TCP stream reconstitue une conversation sélectionnée pour en inspecter le contenu dans le respect de la politique interne. Les vues d'objets exportés récupèrent les fichiers transférés dans des protocoles en clair. Aucune de ces vues n'a d'intérêt tant que la capture ne contient pas réellement la fenêtre de la panne.

La qualité de la reproduction détermine la valeur probante. Notez les heures de début et de fin selon l'horloge système, le nom d'hôte, l'interface, l'adresse IP, le texte du filtre, le point de capture et l'action utilisateur exacte avec horodatage. Synchronisez les horloges avant de discuter de l'ordre entre deux captures. Enregistrez sous un nom descriptif incluant la date, l'heure et la référence de panne. Stockez le fichier à l'emplacement de preuves approuvé, jamais sur des disques personnels non gérés. Les captures de paquets contiennent des données utiles et parfois des identifiants dans les protocoles en clair, leur manipulation suit donc la politique de confidentialité.

### Enregistrer, rouvrir et lire le fichier

Enregistrez les captures au format `pcapng` par défaut lors du travail interactif, car il conserve les métadonnées d'interface et les commentaires, ou utilisez `pcap` lorsque des outils nécessitent l'ancien conteneur. File puis Save As enregistre la session pour une réouverture ultérieure sans interface active. Les options de tampon circulaire (ring buffer) font tourner les fichiers de capture pour des observations longues avec des limites de taille. Les conditions d'arrêt par durée écoulée ou nombre de paquets conviennent aux tests sans surveillance. Le fichier enregistré constitue le livrable. Une capture d'écran de paquets arrêtés sans le fichier sous-jacent ne peut pas être refiltrée par l'analyste suivant.

Après réouverture, les filtres d'affichage repèrent les retransmissions, les réinitialisations, les acquittements dupliqués, les réponses DNS et les délais de négociation. Les indicateurs `tcp.analysis` signalent visuellement les retransmissions et les mises à jour de fenêtre. Expert information agrège les problèmes protocolaires par gravité. Les colonnes de delta temporel mettent en évidence les blocages entre requête et réponse. Comparer une capture défaillante avec une capture de référence saine provenant du même hôte élimine les spéculations sur le bruit de fond normal. Les captures de référence saines sont précieuses en support et peu coûteuses à collecter pendant les périodes calmes.

`tcpdump` offre la même rigueur en ligne de commande sur Linux et les systèmes similaires. Une capture filtrée en terminal écrite dans un fichier, puis inspectée dans Wireshark, convient aux serveurs sans interface graphique. Les options de commande sélectionnent l'interface, le nombre de paquets, la limite de taille des paquets et le fichier de sortie. Les règles de confidentialité et d'autorisation s'appliquent à l'identique. En mode graphique ou textuel, la méthode reste unique : bonne interface, bon filtre, panne reproduite, arrêt propre, fichier enregistré et contexte documenté.

## Comment cela fonctionne en pratique

Capturez l'échec d'ouverture de partage depuis un hôte Windows. Filtrez au moment de la capture sur l'hôte du serveur, reproduisez l'action d'ouverture, arrêtez puis enregistrez la session.

```
Filtre de capture Wireshark
host 192.168.20.25

Filtres d’affichage appliqués après l’enregistrement
dns
tcp.port == 445
tcp.analysis.retransmission

Commande de capture équivalente dans le terminal Linux
tcpdump -i eth0 -w share-test.pcap host 192.168.20.25
```

Le filtre sur l'hôte limite l'enregistrement à la conversation avec le serveur de fichiers, gardant le fichier exploitable. Les filtres d'affichage isolent ensuite les résolutions de noms, le trafic du service de partage sur le port 445 et les retransmissions dans un même jeu de preuves enregistré. L'équivalent `tcpdump` produit un fichier que Wireshark peut ouvrir partout. Les notes de capture consignent l'interface, l'heure de début, l'action utilisateur et le nom du fichier. Un autre analyste peut ensuite rouvrir, refiltrer et vérifier chaque affirmation au lieu de se fier à un résumé oral.

| Type de filtre ou capture | Moment d'application | Style de syntaxe | Risque |
| --- | --- | --- | --- |
| Filtre de capture | Avant l'enregistrement | Expressions BPF telles que host et port | Trop étroit exclut la panne |
| Filtre d'affichage | Après la capture, à l'écran | Champs et opérateurs Wireshark | Aucun, totalement réversible |
| Capture sur terminal | Sur l'hôte affecté | Voit les flux de l'hôte et les diffusions | Manque le trafic des autres segments |
| Capture miroir ou tap | SPAN de commutateur ou tap matériel | Voit largement les flux choisis | Configuration du port nécessitant un ingénieur |

### Planifier une capture courte autour du blocage horaire

Le ticket doit préciser quel poste de travail a subi le blocage, quel hôte distant il a contacté, quelle interface a été utilisée, quelle action l’utilisateur a effectuée et l’heure indiquée par l’horloge locale. Si le poste dispose du Wi-Fi, d’Ethernet via une station d’accueil et d’un adaptateur VPN, effectuez la capture sur l’interface qui transporte réellement le flux de bureau à distance. Les informations sur la route et l’interface aident le prochain analyste à ne pas interpréter une capture provenant d’un adaptateur inactif. Le point de capture compte également. Une capture sur le terminal peut montrer les échanges de l’hôte, mais elle ne prouve pas ce qu’un commutateur ou un autre segment a observé.

Effectuez une capture courte autour de l’événement horaire connu. Un filtre d’hôte peut réduire le trafic sans rapport, mais n’incluez le port du service qu’après avoir confirmé le transport réellement utilisé par l’application. Si le filtre est trop restrictif, les paquets nécessaires pour expliquer l’établissement de la connexion ou la résolution de noms risquent de ne pas être enregistrés. Enregistrez la capture d’origine avant d’essayer des filtres d’affichage. Vous pouvez modifier ces filtres ultérieurement, car ils masquent les paquets uniquement dans la vue actuelle. Un filtre de capture exclut définitivement des paquets des éléments de preuve enregistrés.

Lors de l’examen du fichier, comparez la minute concernée à une session normale du même poste, si les règles le permettent. Cherchez si le délai survient avant une requête, pendant l’attente d’une réponse ou au cours de retransmissions répétées. Notez l’heure et le sens des paquets, mais ne concluez pas à un blocage par un pare-feu en vous fondant uniquement sur l’absence de réponse. Le pair peut ne pas répondre à un paquet de diagnostic, ou le point de capture peut ne pas voir le chemin de retour. Consignez ce que le fichier prouve et ce qu’il ne permet pas de prouver. Les charges utiles des paquets peuvent contenir des données sensibles. Transférez donc le fichier vers l’espace de stockage des éléments de preuve approuvé et limitez l’accès au personnel de support qui en a besoin.

:::predict Une session de bureau à distance se bloque pendant dix secondes au début de chaque heure, et un bref test ping ne montre aucune perte régulière. Quel plan de capture a le plus de chances de préserver des éléments de preuve utiles sans collecter de trafic sans rapport ?
Effectuez la capture sur le terminal concerné pendant la fenêtre prévue. Utilisez un filtre de capture sur l’hôte et le port du service uniquement s’il inclut l’ensemble de l’échange, reproduisez le blocage, puis enregistrez le fichier d’origine avec les horodatages et les détails de l’interface. Utilisez ensuite des filtres d’affichage réversibles pour examiner les retransmissions, les réinitialisations et la chronologie. Un résumé ping sans anomalie n’exclut ni un blocage du transport ni un problème d’échange avec l’application.
:::

:::warning Pièges courants
- Démarrer la capture après que la panne est déjà passée.
- Filtrer si étroitement que la conversation de l'hôte défaillant est exclue.
- Enregistrer uniquement une capture d'écran au lieu du fichier de capture.
- Enregistrer pendant des heures sur une interface chargée sans rotation ni arrêt.
- Partager des fichiers de capture en dehors du circuit approuvé de gestion des preuves.
:::

:::exam-lens Points clés de l'examen
- Les filtres de capture de style BPF décident de l'enregistrement. Les filtres d'affichage décident de la visualisation.
- Sélectionnez l'interface qui transporte le trafic de la panne.
- Reproduisez l'action initiale pendant la fenêtre de capture.
- Enregistrez le fichier avec un contexte documenté.
- `tcpdump` produit des fichiers portables pour une analyse ultérieure dans Wireshark.
:::

## Résumé

- La qualité de la preuve se décide avant que l'analyse ne commence.
- La reproductibilité l'emporte sur le volume de paquets.
- Le format de fichier préserve les métadonnées pour la réouverture.
- Les références saines transforment les anomalies en écarts prouvables.
- Le respect de la confidentialité s'applique à chaque capture.
