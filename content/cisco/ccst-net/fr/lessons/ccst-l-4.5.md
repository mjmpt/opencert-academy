---
id: ccst-l-4.5
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.5
lang: fr
title: Notions de base de la commutation
summary: Expliquer les tables d'adresses MAC, le filtrage MAC et les bases des VLAN, incluant la portée de diffusion et les ports trunk par rapport
  aux ports d'accès.
origin: ai-draft
sources:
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
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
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
Un switch de laboratoire commence la matinée sans connaître aucune adresse. En quelques minutes, les PC branchés, une imprimante et une passerelle routeur apparaissent tous dans sa table de transfert. Dans l'après-midi, l'enseignant déplace un PC vers une autre prise murale et la même adresse apparaît sur un nouveau port tandis que le trafic continue de circuler. La commutation repose sur un apprentissage à mémoire courte. Comprendre cette mémoire explique la circulation normale du trafic, les mystères d'adresses dupliquées, les réactions de sécurité de port et l'utilité des VLAN. L'examen attend la logique de la table MAC sans exiger de mémoriser champ par champ les écrans d'un constructeur.
:::

## Ce qu'il faut savoir

### Comment un switch apprend et transfère

Un switch construit une table d'adresses MAC associant les adresses MAC source aux ports d'entrée et aux identifiants de VLAN. Chaque trame arrivant sur un port apprend au switch que cette source se trouve derrière ce port dans ce VLAN. Lorsqu'une trame arrive pour une destination connue, le switch la transmet uniquement sur le port appris. Les trames unicast inconnues sont inondées dans le VLAN jusqu'à ce que l'apprentissage rattrape la situation. Les trames de diffusion (broadcast) sont par définition inondées vers tous les ports du VLAN. Le traitement du multicast varie de l'inondation à des mécanismes d'écoute (snooping) qui limitent la diffusion aux ports intéressés.

Les entrées de table expirent après un délai d'inactivité (aging timer), couramment quelques minutes par défaut sur de nombreuses plateformes. Un équipement silencieux peut nécessiter une nouvelle inondation tant qu'il n'émet pas à nouveau. Un équipement déplacé enseigne son nouveau port dès sa prochaine trame sortante, raison pour laquelle rebrancher un PC déplacé rétablit généralement le transfert sans intervention de l'administrateur. Un équipement qui n'émet jamais ne peut pas être appris : des appareils de test silencieux peuvent ainsi paraître injoignables jusqu'à ce qu'ils répondent ou émettent. Les outils de découverte lancent donc d'abord un ping puis lisent les tables ensuite.

Les liaisons commutées en full duplex ont supprimé les domaines de collision de l'Ethernet courant. Chaque port de switch constitue son propre domaine de collision avec un chemin dédié. La bande passante d'un port n'est partagée qu'avec l'équipement situé à l'autre extrémité. La congestion se manifeste alors par des pertes en file de sortie sur les ports chargés plutôt que par des collisions sur un câble partagé. Les concentrateurs (hubs), à l'inverse, répétaient les bits vers tout le monde et n'apprenaient rien. Les comparaisons d'examen entre le comportement d'un hub et celui d'un switch restent fréquentes.

### Filtrage MAC et notions de sécurité de port

Le filtrage MAC compare les adresses source des trames à des listes autorisées. Des entrées statiques peuvent attacher une adresse MAC à un port pour un poste de laboratoire ou un serveur fixe. La sécurité de port (port security) limite le nombre d'adresses MAC autorisées par port et réagit aux violations en rejetant le trafic, en générant des alertes ou en désactivant le port en mode err-disabled selon la configuration. Un petit switch de bureau cascadé derrière un port sécurisé peut dépasser une limite d'une seule adresse avec plusieurs appareils connectés. Les symptômes du ticket montrent alors des voyants de liaison allumés mais un chemin de données muet.

Le filtrage par adresse MAC reste un contrôle d'identité faible car les adresses peuvent être usurpées par logiciel sur de nombreux systèmes d'exploitation. Il convient à la discipline de laboratoire, à l'attachement simple d'appareils et à la limitation des incidents. Il ne remplace pas l'authentification 802.1X, les certificats ni les politiques de pare-feu pour un véritable contrôle d'accès. Les adresses sécurisées statiques survivent aux redémarrages sur les ports configurés pour les enregistrer. L'apprentissage persistant (sticky learning) inscrit les adresses apprises dynamiquement dans la configuration active lorsqu'il est pris en charge. Les directives d'un ingénieur sont requises avant de modifier les réactions de sécurité sur les ports de production.

Les attaques par saturation de table d'adresses inondent un switch de fausses adresses source jusqu'à remplir sa table et dégrader son fonctionnement vers l'inondation générale. Les limites de sécurité de port, le contrôle de tempête (storm control) pour les taux de diffusion et la supervision de la taille de table protègent les petits réseaux. Le personnel de premier niveau reconnaît plutôt le symptôme : le trafic fonctionne un jour calme et s'effondre sous une charge inconnue. L'escalade inclut le modèle du switch, le nombre d'entrées de table si l'ingénieur le demande, les changements récents de câblage et tout nouvel appareil branché le matin même.

### Les VLAN divisent un switch en domaines de diffusion logiques

Un réseau local virtuel (VLAN) partitionne les ports d'un switch en domaines de diffusion distincts à l'intérieur d'un même switch physique. Les trames d'un VLAN ne diffusent pas dans un autre. Les routeurs ou switches de couche 3 assurent le routage entre VLAN. Les ports d'accès (access ports) appartiennent à un seul VLAN non étiqueté destiné aux équipements terminaux. Les ports trunk transportent des trames étiquetées pour plusieurs VLAN entre switches et vers des routeurs, en utilisant les étiquettes 802.1Q par défaut dans les conceptions de type Cisco. Un VLAN natif transporte les trames non étiquetées sur un trunk et doit correspondre aux deux extrémités sous peine de fuites ou d'incohérences.

Une répartition classique attribue un VLAN aux utilisateurs, un VLAN voix aux téléphones, un VLAN dédié aux imprimantes, un VLAN aux serveurs et un VLAN restreint à l'administration. Les avantages incluent des domaines de diffusion plus petits, un positionnement plus clair des pare-feu et une souplesse physique lorsque le personnel change de prise murale reliée aux bons groupes de ports. Les contreparties exigent de la rigueur sur les plans d'adressage, la cohérence des trunks et le placement des passerelles. Un PC raccordé à une prise murale affectée au VLAN des imprimantes reçoit la mauvaise étendue DHCP et peut sembler bien câblé tout en restant inutilisable.

Déplacer un appareil entre deux ports d'un même VLAN est transparent après réapprentissage. Le déplacer entre deux VLAN change de passerelle, d'étendue DHCP, de chemin pare-feu et souvent d'accessibilité applicative. La documentation doit donc consigner le VLAN par port à côté des libellés de switch et de prise. Les commandes `show` vérifiant l'appartenance aux VLAN et les tables MAC, demandées à l'ingénieur, confirment les hypothèses tirées des symptômes. Le personnel de premier niveau relève les étiquettes et les états. Les ingénieurs modifient les modes de port et les trunks.

## Comment cela fonctionne en pratique

Lisez le cache de voisinage actif sur un PC, puis interprétez ce que le switch voisin a nécessairement appris du trafic qu'il transfère.

```
Vue des voisins Windows
arp -a

Vue des voisins Linux
ip neighbor show

Principe de la table du commutateur
MAC aa:bb:cc:11:22:33 appris sur Gi1/0/8 VLAN 20
La trame destinée à cette MAC sort uniquement par Gi1/0/8 dans VLAN 20
La trame unicast inconnue est diffusée dans VLAN 20
```

Le cache du PC prouve quelle adresse MAC de passerelle il utilise pour les trames distantes. Le principe de la table du switch explique la remise une fois ce cache résolu : l'apprentissage source associe chaque émetteur à un port et un VLAN, les destinations connues sortent par un seul port et les destinations inconnues sont inondées dans les limites du VLAN. Déplacez le PC et sa prochaine trame sortante réapprend son port. Déplacez-le vers un port d'un autre VLAN et son adressage change parce que le domaine de diffusion a changé. L'observation sur l'hôte associée à la logique de table du switch explique tout l'ensemble des symptômes.

| Mécanisme | Portée | Effet sur le trafic | Indice de support |
| --- | --- | --- | --- |
| Apprentissage source | Port et VLAN | Unicast connu sort par un port | Un appareil déplacé est réappris vite |
| Inondation (flooding) | Domaine de diffusion VLAN | Inconnu et broadcast atteignent tous ports | Appareils silencieux parfois à solliciter |
| Sécurité de port | Port d'accès unique | Limite le nombre de MAC, action de violation | Liaison active mais données muettes |
| Port d'accès | Un seul VLAN non étiqueté | Raccordement des terminaux | Mauvais VLAN donne mauvaise étendue DHCP |
| Port trunk | Plusieurs VLAN étiquetés | Liaison switch à switch ou routeur | Le VLAN natif doit concorder aux deux bouts |

:::predict Un PC déplacé apparaît maintenant sur un nouveau port de commutateur, mais son adresse et sa passerelle ont changé après le déplacement. Que doit vérifier le technicien ?
Comparez l'affectation VLAN du nouveau port au plan documenté des ports, car un domaine de diffusion différent peut fournir une autre plage DHCP et une autre passerelle.
:::

:::warning Pièges courants
- Attendre d'un switch qu'il route entre les VLAN sans équipement de couche 3.
- Considérer une adresse IP de gestion comme une entrée de table de transfert pour les hôtes.
- Débrancher des appareils en s'attendant à voir les entrées apprises disparaître instantanément : ce sont les temporisateurs d'expiration qui gouvernent leur suppression.
- Traiter le filtrage MAC comme une authentification robuste contre l'usurpation.
- Brancher un PC sur un port du VLAN imprimantes puis accuser les serveurs DHCP.
:::

:::exam-lens Points clés de l'examen
- Les switches apprennent les adresses MAC source par port et par VLAN.
- L'unicast connu sort par un seul port. L'unicast inconnu inonde le VLAN.
- Le broadcast reste confiné dans le domaine de diffusion du VLAN.
- Les VLAN exigent des routeurs ou des switches de couche 3 pour communiquer entre eux.
- Les ports d'accès transportent un seul VLAN. Les trunks transportent plusieurs VLAN étiquetés.
:::

## Résumé

- L'apprentissage explique le rétablissement automatique après un déplacement.
- L'expiration des entrées explique les nouvelles inondations pour les équipements silencieux.
- La sécurité de port explique une liaison active avec absence de trafic utile.
- Les plans de VLAN doivent figurer à côté des plans de ports dans la documentation.
- Les commandes `show` demandées à l'ingénieur confirment l'état des tables et des VLAN.
