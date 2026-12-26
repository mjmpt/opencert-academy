---
id: ccst-l-5.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.5
lang: fr
title: Commandes Cisco show pour recueillir des preuves sur les équipements
summary: Exécuter et interpréter les commandes Cisco show de base, notamment show run, show cdp neighbors, show ip interface brief, show ip route,
  show version et show mac address-table.
origin: ai-draft
sources:
- url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
  title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
  checked: 2026-12-26
  expect: ["show ip interface brief", "IP-Address"]
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
Lors d'un appel, un ingénieur demande cinq relevés sur un commutateur de succursale avant d'autoriser une intervention sur site. Le résumé `ip interface brief` pour repérer le port inactif. La liste des voisins pour prouver les correspondances de câblage. La table de routage pour expliquer un sous-réseau manquant. La configuration active pour auditer le changement. La sortie `version` pour confirmer la version logicielle et la durée de fonctionnement. Chaque commande répond à une question précise. Les techniciens débutants capables d'exécuter les commandes `show` sur directive préservent le temps des experts et recueillent des preuves auxquelles les ingénieurs font confiance. La nature en lecture seule des commandes `show` les rend sûres à demander largement et puissantes lorsqu'elles sont combinées.
:::

## Ce qu'il faut savoir

### Preuves d'interface et de voisinage

`show ip interface brief` résume chaque interface avec son adresse IP, son état opérationnel et l'état du protocole de ligne. `up up` signifie que le lien et le protocole fonctionnent sainement. `down down` signifie généralement l'absence de lien physique ou un port désactivé administrativement combiné à une absence de signal. `up down` signifie généralement qu'un signal de lien existe alors que le protocole de ligne a échoué, par exemple lors d'une incompatibilité de keepalive ou d'encapsulation sur des liaisons série, ou d'un problème de vitesse et de duplex sur certains supports. La mention `administratively down` distingue les fermetures intentionnelles des pannes. Ce tableau synthétique est la première capture demandée par tout diagnostic à distance.

`show cdp neighbors` liste les voisins Cisco Discovery Protocol directement connectés avec l'identifiant d'équipement, l'interface locale, le port distant, les capacités et la plateforme. Les preuves de voisinage démontrent l'adjacence physique et l'identité des équipements sans se fier aux étiquettes de câbles. Un commutateur censé être relié à un autre commutateur mais qui liste un poste de travail révèle instantanément une erreur de brassage. CDP fonctionne au niveau 2 et ne nécessite aucune joignabilité IP. Les laboratoires et les sites multifournisseurs utilisent également les voisins LLDP via la commande analogue `show lldp neighbors`. L'absence de voisins sur un port dont le voyant de lien est allumé suggère une découverte désactivée, un pair qui ne parle pas le protocole ou un terminal silencieux.

Les compteurs d'interface complètent la vue synthétique. `show interfaces` ajoute les totaux de paquets, les erreurs, les rejets, les réinitialisations et les heures de dernière entrée ou sortie. Des erreurs d'entrée en hausse sur un port mettent en cause le câblage ou les optiques. Des rejets en sortie mettent en cause la congestion. Des collisions sur d'anciennes liaisons half-duplex mettent en cause une incompatibilité de duplex. Des relevés de compteurs avant et après un test transforment des impressions en taux mesurables. Les ingénieurs gravissent cette échelle uniquement jusqu'où le symptôme l'exige, ce qui explique pourquoi la preuve synthétique arrive en premier.

### Preuves de routage et d'adressage

`show ip route` affiche la table de routage avec des codes indiquant les sources connectées, statiques et apprises dynamiquement. La mention `Gateway of last resort` désigne la route par défaut. Chaque entrée comporte le préfixe, le masque, le prochain saut ou l'interface de sortie, ainsi que les valeurs de distance et de métrique entre crochets. L'ordre de lecture suit la correspondance au préfixe le plus long dans la logique de transfert, et non l'ordre d'affichage. Un sous-réseau de succursale absent alors qu'une route par défaut est présente suggère une agrégation vers une route par défaut dont le côté distant ne peut pas assurer le retour, ou une route statique saisie vers le mauvais prochain saut. Les routes connectées prouvent uniquement l'adressage de l'interface, jamais la santé de bout en bout.

`show running-config` affiche la configuration active incluant les interfaces, l'adressage, l'appartenance aux VLAN, les références aux listes d'accès et les paramètres d'administration. Des formes d'affichage sélectives existent pour cibler une section précise, comme les sections d'interface et les blocs de fonctionnalités, afin de garder les réponses lisibles. La configuration active (running) diffère de la configuration de démarrage (startup) enregistrée pour le redémarrage. Les modifications vivent en mémoire active tant qu'elles ne sont pas sauvegardées. Les audits comparent l'état actif à l'état prévu issu du dossier de changement. Les secrets apparaissent masqués dans les sorties modernes, et les exports bruts restent soumis à la politique de manipulation.

`show ip interface` ajoute l'adresse par interface, le masque, les adresses de relais (helpers) et l'adressage secondaire au-delà du format bref. `show arp` et les vues de voisins IPv6 listent les correspondances résolues de niveau 3 vers niveau 2 sur les équipements routés, l'équivalent côté routeur des tables MAC des commutateurs. La configuration d'adresse helper explique le fonctionnement du DHCP à travers les sous-réseaux lorsque les relais opèrent. Chaque commande développe un aspect dont la nécessité a été prouvée par le résumé bref, plutôt que de le remplacer.

### Preuves d'identité, de tables de commutation et de version

`show version` indique le modèle matériel, la version logicielle et le nom de l'image, le registre de configuration, la durée de fonctionnement (uptime), la raison du dernier redémarrage et les numéros de série. La preuve de version détermine quelles fonctionnalités et quelle syntaxe de commande s'appliquent. La durée de fonctionnement sépare une instabilité chronique d'un équipement redémarré cinq minutes plus tôt. Les codes de raison du dernier redémarrage, tels qu'une coupure électrique ou un rechargement par l'utilisateur, orientent la question suivante. Les résumés de licences et de mémoire sur les plateformes plus importantes complètent le portrait d'identité. Photographier l'étiquette frontale et coller la sortie de `show version` clôt définitivement les débats d'identité.

`show mac address-table` liste les adresses MAC apprises avec les affectations de VLAN et de port, ainsi que les entrées statiques. Les entrées dynamiques expirent après un délai d'inactivité. Les entrées statiques persistent par conception. Les adresses sécurisées apparaissent liées aux ports lorsque `port-security` s'applique. Le dépannage utilise la table pour prouver où un équipement silencieux a parlé pour la dernière fois et quel VLAN lui appartient. L'absence d'entrée pour un équipement actif pointe vers les schémas de trafic, un débordement de table ou une mise hors service par `port-security`. Les directives de l'ingénieur encadrent toute action d'effacement, car vider les tables provoque des tempêtes d'inondation maîtrisée sur des commutateurs chargés.

`show vlan brief` résume les VLAN, leur état et les ports membres en mode accès. La vérification des trunks utilise `show interfaces trunk` sous la direction de l'ingénieur. L'état Spanning Tree apparaît via les résumés `show spanning-tree` lorsque des boucles ou des ports bloqués compliquent les symptômes. La discipline au niveau débutant reste constante : exécuter la commande en lecture seule indiquée par l'ingénieur, coller toute la sortie pertinente, ne rien modifier et indiquer l'heure ainsi que le nom d'hôte de l'équipement à côté des preuves. La maîtrise des commandes `show` transforme les ingénieurs distants en partenaires plutôt qu'en donneurs d'ordres frustrés.

## Comment cela fonctionne en pratique

Recueillez les cinq relevés standard sur un commutateur de laboratoire via une session console ou SSH. Les commandes sont présentées sous forme de séquence textuelle pour la pratique des tickets.

```
Session de collecte des preuves du labo
show version
show ip interface brief
show cdp neighbors
show ip route
show mac address-table
show running-config interface gigabitethernet1/0/24
```

La sortie `version` confirme le modèle, la branche logicielle et la durée de fonctionnement avant toute interprétation. `ip interface brief` localise les ports inactifs. Les voisins prouvent les partenaires physiques. La table de routage explique l'accessibilité des sous-réseaux depuis cet équipement. Le placement dans la table MAC prouve le VLAN et le port pour un hôte connu. La section active de l'interface prouve l'adressage, le mode switchport et l'état `shutdown` du port suspect. Cinq commandes, cinq faits indépendants. Combinées, elles cernent généralement la panne avant même d'envisager toute modification de configuration.

| Commande | Question à laquelle elle répond | Champs clés | Usage immédiat |
| --- | --- | --- | --- |
| show version | Quel est cet équipement et ce logiciel | Modèle, image, uptime, raison de redémarrage | Contrôles d'identité et de fonctionnalités |
| show ip interface brief | Quelles interfaces sont actives | Adresse, état, protocole | Localisation de port inactif |
| show cdp neighbors | Qui est connecté physiquement | Équipement, port local, port distant | Preuve de brassage |
| show ip route | Où le trafic va ensuite | Préfixe, prochain saut, codes | Diagnostic de sous-réseau manquant |
| show mac address-table | Où les hôtes ont été appris | MAC, VLAN, port, type | Placement obsolète ou mauvais VLAN |
| show running-config | Ce qui est configuré maintenant | Sections d'interface et fonctionnalités | Audit de changement |

### Comparer l’état des interfaces aux éléments de routage

Le résultat de `show ip interface brief` peut indiquer si une interface est activée administrativement et si son protocole de ligne est actif. Il ne permet pas d’établir que l’interface possède la bonne adresse, qu’un voisin est joignable ou qu’une route existe au-delà. Suivez le chemin décrit dans le ticket : identifiez le port connecté à l’hôte, confirmez le VLAN attendu ou le contexte d’adressage à partir des enregistrements approuvés, puis examinez la table de routage pour le préfixe de destination. L’absence de ce préfixe constitue un élément utile, mais elle ne permet pas d’identifier le protocole de routage, la passerelle ou la règle qui devrait le fournir.

Utilisez `show ip route` pour consigner la meilleure route actuellement connue de l’équipement, ainsi que son prochain saut ou son interface de sortie. Si la route est absente, comparez avec un équipement pair dont le fonctionnement est confirmé ou avec la conception approuvée, puis demandez au responsable du routage de vérifier l’annonce source et la règle. Si la route existe mais que le trafic échoue toujours, consignez le prochain saut et testez la limite suivante au lieu d’ajouter une route en double. Vérifiez aussi le chemin de retour. Les éléments relatifs au routage aller ne prouvent pas à eux seuls que les réponses peuvent revenir vers l’hôte de la succursale.

Limitez la collecte aux opérations de lecture, sauf si une modification est approuvée. Une route proposée peut détourner du trafic sans rapport ou créer une asymétrie si son préfixe et son prochain saut sont devinés. Enregistrez la sortie des commandes avec le nom de l’équipement, l’heure, l’hôte source et le préfixe de destination. Ces champs permettent à un autre technicien de reproduire l’observation et de la comparer à un enregistrement de modification. N’utilisez les commandes de version ou de voisinage que pour répondre à une question précise, par exemple confirmer l’identité de l’équipement ou une connexion adjacente, et non pour remplacer les éléments manquants sur la route.

:::predict Un ticket de modification indique qu’un hôte de succursale ne peut pas joindre un sous-réseau de serveurs. L’interface connectée à l’hôte est active, mais `show ip route` ne contient aucune entrée pour le préfixe des serveurs. Quels éléments le technicien doit-il recueillir avant de proposer une modification de route ?
Consignez les sorties exactes des commandes relatives à l’interface et aux routes, avec l’identité de l’équipement et l’heure, puis vérifiez la passerelle prévue et la source de la route auprès du responsable réseau. Une interface active prouve l’état du lien, pas la joignabilité d’un sous-réseau distant. N’inventez pas de route statique à partir de la seule destination ; confirmez d’abord la topologie approuvée et le chemin de retour.
:::

:::warning Pièges courants
- Interpréter un port inactif sans vérifier l'état administratif dans la sortie synthétique.
- Faire confiance aux étiquettes de câbles plutôt qu'aux preuves de voisinage.
- Lire l'ordre d'affichage des routes au lieu de la logique du préfixe le plus long.
- Confondre la configuration active (`running-config`) avec la configuration sauvegardée (`startup-config`).
- Vider des tables ou modifier des paramètres sans consigne de l'ingénieur.
:::

:::exam-lens Points clés de l'examen
- `show ip interface brief` constitue le premier résumé de l'état des ports.
- Les voisins CDP prouvent l'adjacence physique au niveau 2.
- `show ip route` utilise des codes ainsi que la logique de correspondance au préfixe le plus long.
- `show version` fixe le contexte du modèle, du logiciel et de la durée de fonctionnement.
- Les tables MAC associent les hôtes au VLAN et au port.
:::

## Résumé

- Les commandes `show` en lecture seule permettent une collecte sûre de preuves.
- Les résumés brefs orientent vers le détail plus fin des interfaces.
- Les preuves de voisinage auditent les affirmations sur le câblage physique.
- Les sections actives auditent une interface à la fois.
- Collez les sorties avec le nom d'hôte et l'horodatage dans les tickets.
