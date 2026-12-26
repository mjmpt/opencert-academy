---
id: ccst-l-5.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.4
lang: fr
title: Méthodes d'accès aux équipements réseau
summary: Différencier RDP, SSH, telnet, VPN, console, NMS, gestion cloud et accès scripté pour collecter les données des équipements.
origin: ai-draft
sources:
- url: https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9200/software/release/17-15/command_reference/b_1715_9200_cr/interface_and_hardware_commands.html
  title: "Interface and Hardware Commands (Catalyst 9200, IOS XE 17.15)"
  checked: 2026-12-26
  expect: ["show ip interface brief", "IP-Address"]
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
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
L'écran de supervision affiche un routeur de succursale en rouge. Le technicien sur place dispose d'un ordinateur portable, d'un câble console bleu, d'un téléphone avec une application de gestion et d'identifiants pour plusieurs voies d'accès. Quelle porte ouvrir en premier, et quelle porte ne doit jamais s'ouvrir sur un réseau joignable ? Le choix de la méthode d'accès est une décision de sécurité et de fiabilité prise en quelques secondes. Secure Shell chiffre l'administration. Telnet transmet la même conversation en clair. La console fonctionne lorsque le réseau ne fonctionne pas. Les VPN transportent des chemins privés à travers des réseaux publics. Les plateformes de gestion collectent les preuves sans frapper à la porte de chaque équipement un par un.
:::

## Ce qu'il faut savoir

### Accès interactif : SSH, telnet, RDP et console

Secure Shell (SSH) fournit un accès distant chiffré en ligne de commande sur le port TCP 22. L'authentification utilise des mots de passe ou des clés publiques, les clés d'hôte prouvent l'identité du serveur et la session transporte les commandes et les sous-systèmes de transfert de fichiers sous chiffrement. SSH est la voie d'administration par défaut pour les routeurs, commutateurs, serveurs et systèmes Linux. Les avertissements relatifs à la clé d'hôte doivent être vérifiés via un canal de confiance, car ils protègent contre l'usurpation d'identité. Les algorithmes désactivés ou faibles doivent figurer sur la liste de remédiation lors des audits d'équipements.

Telnet a précédé SSH avec un service de terminal distant sur le port TCP 23 et sans chiffrement. Les identifiants et les commandes traversent le réseau en clair, lisibles par tout observateur à l'écoute. Telnet survit dans des recoins d'équipements hérités et des exercices de laboratoire. Les recommandations de production imposent de désactiver telnet partout où SSH existe. Les questions d'examen traitent la disponibilité de telnet comme un constat à corriger, et non comme une option neutre. Remote Desktop Protocol (RDP) transporte des sessions graphiques de bureau vers des systèmes Windows généralement sur le port TCP 3389. RDP convient aux consoles de serveurs et aux postes de travail, consomme plus de bande passante qu'un shell et exige l'authentification au niveau du réseau (NLA) ainsi qu'une passerelle dédiée lorsqu'il est exposé.

L'accès console est local et hors bande. Une connexion console série ou USB atteint la ligne de commande indépendamment de l'état IP, du routage ou des pannes voisines. Le travail en console permet de récupérer des équipements injoignables par tout chemin réseau. La présence physique ou un serveur de terminal dans les centres de données permet cet accès à distance. Les câbles console ont donc toute leur place dans la trousse de baie. Cette voie est lente et manuelle, et c'est précisément pour cela qu'elle reste la dernière porte fiable lorsque toutes les portes réseau sont fermées.

### Chemins réseau : VPN, hôtes de rebond et réseaux de gestion

Un réseau privé virtuel (VPN) étend un chemin réseau privé à travers un réseau partagé au moyen de l'encapsulation et du chiffrement. Les VPN site à site relient les LAN de succursales comme une liaison privée. Les VPN d'accès à distance offrent aux utilisateurs individuels un chemin géré vers les ressources de l'organisation depuis des réseaux non fiables. Les conceptions basées sur IPsec et TLS dominent, avec IKEv2 et les variantes modernes de TLS répandues dans les produits actuels. Le tunnel fractionné (split tunnelling) envoie uniquement le trafic sélectionné dans le tunnel tandis que le reste sort localement. Le tunnel complet (full tunnelling) envoie presque tout le trafic dans le tunnel. Les questions sur les méthodes d'accès doivent préciser quelle portée de tunnel s'applique.

Les hôtes de rebond (jump hosts) et bastions concentrent l'administration via un unique système durci doté d'une authentification forte, de journalisation et de règles de pare-feu. Les ingénieurs se connectent vers l'extérieur depuis l'hôte de rebond vers les équipements, de sorte que les ports d'administration des équipements ne font jamais face directement aux réseaux utilisateurs. Les réseaux de gestion hors bande acheminent les interfaces d'administration des équipements sur une infrastructure séparée qui survit aux pannes de trafic. Les listes de contrôle d'accès restreignent en outre quelles sources peuvent ouvrir SSH ou les interfaces web de gestion. La défense en profondeur pour la gestion reflète les bonnes pratiques appliquées ailleurs.

Les plateformes de gestion cloud telles que les contrôleurs basés sur tableau de bord enregistrent les équipements de manière sortante vers les clouds des fournisseurs. Les techniciens obtiennent un accès par navigateur à la configuration, à la supervision et à la topologie sans ouvrir de ports entrants dans le pare-feu. Les architectures de type Meraki ont popularisé ce modèle. Les compromis incluent la dépendance à l'abonnement, la disponibilité du cloud et les questions de résidence des données. L'enregistrement sortant résout de nombreux problèmes de traversée NAT pour les sites. L'accès console local reste le secours lorsque les chemins cloud échouent. Nommer le plan de gestion dans les dossiers de changement évite toute confusion lors des pannes.

### Collecte automatisée : NMS, scripts et télémétrie

Les systèmes de gestion réseau (NMS) interrogent les équipements pour connaître l'état des interfaces, les données de routage, les valeurs environnementales et les alarmes à l'aide de protocoles tels que SNMP, les traps ou informs poussant les notifications d'événements. La collecte produit des preuves de tendance : pics d'utilisation, taux d'erreurs et historiques de battements de ports (flaps) qu'une visite ponctuelle manque. Le transfert Syslog diffuse les journaux des équipements vers des collecteurs pour corrélation. La télémétrie de flux exporte des enregistrements de trafic pour l'analyse des conversations. Les preuves NMS répondent aux questions de chronologie là où les sessions interactives ne répondent qu'au présent.

Les scripts automatisent la collecte répétitive et les vérifications de configuration. Des scripts SSH recueillant les sorties de commandes `show` sur un parc remplacent un week-end de connexions manuelles. Les systèmes de gestion de configuration appliquent les états approuvés et signalent les dérives. Les contrôleurs pilotés par API exposent un accès programmatique que les scripts consomment. La qualité de l'automatisation dépend de la gestion des identifiants, de la revue des changements et des plans de retour arrière. Un script qui se connecte avec des mots de passe partagés sur un site propage une fuite d'identifiants aussi efficacement qu'il automatise le travail. Coffres-forts et identifiants par équipement ont toute leur place dans l'architecture.

Le choix d'une méthode dépend de la joignabilité, de la sensibilité et de l'échelle. Console lorsque le réseau est hors service ou que l'identité n'est pas prouvée. SSH via un hôte de rebond pour le travail interactif en production. VPN ou courtage zero trust pour l'accès humain à distance sur des chemins non fiables. Interrogation NMS pour une preuve continue. Scripts pour la répétition à l'échelle du parc avec revue. Pratiquement jamais telnet sur des réseaux de production joignables. L'examen récompense cette hiérarchie dans les mises en situation.

## Comment cela fonctionne en pratique

Collectez le même état d'équipement par deux chemins : la console d'abord lorsque l'accès d'administration est suspect, puis SSH pour une sortie scriptée reproductible.

```
Procédure de récupération par console
Connecter le câble console USB
Ouvrir le terminal avec les paramètres série de l’appareil
Récupérer ou vérifier l’adresse de gestion

Procédure de collecte reproductible
ssh admin@192.168.20.1 "show ip interface brief"

Vérification scriptée sous Linux
ssh -o BatchMode=yes ops@192.168.20.1 hostname
```

Le chemin console fonctionne sans aucune joignabilité IP et prouve l'état local de l'équipement. Secure Shell fournit ensuite une collecte chiffrée et reproductible pour les tickets et les scripts. Telnet n'apparaît jamais car l'administration en clair constitue une non-conformité. La vérification scriptée du nom d'hôte prouve que l'authentification non interactive fonctionne pour la collecte planifiée de preuves. Chaque chemin répond à une question de joignabilité différente, et le ticket précise quelles portes ont été essayées et dans quel ordre.

| Méthode | Chiffrement | Meilleur moment | Point de vigilance |
| --- | --- | --- | --- |
| Console | Lien physique uniquement | Récupération réseau hors service | Présence ou serveur de terminal requis |
| SSH | Oui, port 22 | Administration interactive et scripts | Vérifier les clés d'hôte |
| Telnet | Aucun, port 23 | Laboratoires hérités uniquement | Identifiants lisibles sur le chemin |
| RDP | Sessions chiffrées, port 3389 | Administration graphique Windows | Discipline de passerelle et d'exposition |
| Tunnel VPN | Chiffrement du tunnel | Accès privé à distance | Portée fractionnée contre complète |
| Interrogation NMS | Dépend de la version du protocole | Preuve continue | Identifiants et lacunes de couverture |

### Choisir un chemin approuvé pour gérer les équipements

Commencez par identifier l’équipement, les éléments de preuve demandés, le réseau d’administration approuvé et la personne qui a autorisé la modification ou la collecte en lecture seule. La méthode d’accès doit correspondre aux capacités de l’équipement et au chemin de contrôle de l’organisation. SSH protège la session d’administration interactive pendant son transport ; cela ne prouve pas à lui seul que l’opérateur se trouve sur le bon équipement ou dispose des autorisations nécessaires. Vérifiez le nom et l’adresse de l’équipement dans le ticket ou l’inventaire avant d’exécuter des commandes, et utilisez le compte attribué plutôt qu’un identifiant partagé.

Le VPN et l’hôte de rebond établissent un itinéraire contrôlé entre l’agence et le segment d’administration. Une connexion directe depuis n’importe quel poste peut contourner la surveillance, les contrôles d’accès ou les restrictions de source. Telnet ne protège pas le contenu de la session ; une ancienne note ne justifie donc pas son utilisation. Si SSH n’est pas disponible, arrêtez-vous et suivez la procédure d’exception ou de console approuvée au lieu de changer de protocole sans le signaler. Une console hors bande peut convenir lors d’une panne réseau si le technicien est autorisé à l’utiliser, mais consignez-la comme un chemin d’accès distinct.

Ne collectez que les éléments de preuve demandés. Les commandes en lecture seule réduisent le risque de modification accidentelle de la configuration, tandis qu’un NMS ou des scripts approuvés peuvent mieux convenir à l’inventaire répété de nombreux équipements. Stockez la sortie dans le ticket ou l’emplacement approuvé pour les éléments de preuve. Évitez de copier des mots de passe, des clés privées ou des données client sans rapport. Un relevé d’accès utile indique le demandeur, l’approbateur, l’opérateur, l’équipement, la méthode, le chemin source, la fenêtre horaire et les éléments collectés. Ces renseignements aident à distinguer un véritable problème d’équipement d’une panne du chemin d’accès et facilitent un examen ultérieur sans exposer d’identifiants.

:::predict Il faut vérifier un commutateur administré depuis une agence, mais le chemin approuvé passe par un VPN et un hôte de rebond. L’équipement prend en charge SSH, tandis qu’une ancienne note suggère Telnet depuis n’importe quel poste. Quelle méthode d’accès le technicien doit-il utiliser ?
Utilisez le chemin approuvé par le VPN et l’hôte de rebond, puis connectez-vous en SSH depuis le poste administré avec le compte attribué et les autorisations minimales nécessaires. Confirmez l’identité de la cible avant de collecter des données, puis consignez l’heure et l’équipement. N’utilisez pas le raccourci Telnet non approuvé, qui expose la session et contourne la limite d’administration prévue.
:::

```oca-lab
{
  "id": "ccst-net-approved-device-access",
  "type": "branch",
  "title": "Utiliser le chemin d’administration autorisé pour recueillir des éléments sur l’équipement",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Le commutateur de l’agence doit être vérifié par le VPN et l’hôte de rebond approuvés. SSH est pris en charge, tandis qu’une ancienne note suggère Telnet depuis n’importe quel poste. Quelle méthode le technicien doit-il choisir ?",
      "choices": [
        {
          "label": "Utilisez le poste administré via le VPN et l’hôte de rebond, vérifiez l’identité de l’équipement, puis connectez-vous en SSH avec le compte attribué.",
          "verdict": "best",
          "outcome": "L’opérateur suit le chemin contrôlé et ouvre une session d’administration qui lui est attribuable.",
          "explain": "SSH protège la session pendant son transport, tandis que le VPN et l’hôte de rebond imposent le chemin d’administration attendu. Vérifiez la cible et utilisez le compte attribué doté des autorisations minimales nécessaires.",
          "next": "second"
        },
        {
          "label": "Connectez-vous directement en Telnet depuis le poste le plus proche pour éviter le délai dû à l’hôte de rebond.",
          "verdict": "avoid",
          "outcome": "La session contourne la limite d’administration prévue et expose son contenu pendant le transport.",
          "explain": "Une ancienne note n’autorise pas un raccourci non sécurisé. Suivez le chemin approuvé et utilisez un protocole pris en charge qui protège la session. Si SSH n’est pas disponible, arrêtez-vous et demandez une exception approuvée."
        }
      ]
    },
    "second": {
      "prompt": "L’hôte de rebond ne parvient pas à joindre le commutateur à l’adresse indiquée dans le ticket. Que doit vérifier l’opérateur avant de collecter ou de modifier des données sur l’équipement ?",
      "choices": [
        {
          "label": "Essayez l’adresse d’usine et un mot de passe administrateur partagé depuis un autre ordinateur portable.",
          "verdict": "avoid",
          "outcome": "Cette tentative risque d’atteindre le mauvais équipement et d’utiliser un identifiant impossible à attribuer à une personne.",
          "explain": "Des adresses non vérifiées et des identifiants partagés compromettent la certitude sur la cible et la traçabilité des accès. Respectez l’identité et le chemin d’administration approuvés."
        },
        {
          "label": "Confirmez l’adresse cible et l’identité de l’équipement dans l’inventaire, vérifiez ensuite le chemin approuvé et transmettez le problème d’accès.",
          "verdict": "best",
          "outcome": "L’équipe peut distinguer un problème de routage ou d’autorisation d’un problème d’équipement sans contourner la limite d’accès.",
          "explain": "Vérifiez d’abord la cible prévue et le chemin d’administration. Consignez la source, la destination, l’heure et l’erreur pour le responsable du réseau ou des accès. Ne passez pas silencieusement par un autre chemin."
        }
      ]
    }
  }
}
```

### Éléments de preuve à la limite d’accès

Si la session SSH échoue, conservez le message d’erreur exact et déterminez si l’échec survient avant ou après que l’hôte de rebond a atteint le segment d’administration. Un délai d’attente, un refus d’authentification et un avertissement de clé d’hôte correspondent à des limites différentes. Confirmez l’adresse et le nom de destination dans l’inventaire, puis comparez le chemin source autorisé au service d’administration attendu de l’équipement. Ne réessayez pas les identifiants si la cible n’est pas certaine. Si l’identité de la clé d’hôte change de façon inattendue, arrêtez-vous et demandez au responsable de l’équipement de valider la modification par un canal de confiance. Cette observation peut correspondre à un remplacement normal ou à un problème de sécurité ; le technicien ne doit pas en deviner la cause.

Une connexion réussie doit également respecter le périmètre prévu. Le ticket doit préciser si l’opérateur collecte un état en lecture seule, applique une modification approuvée ou intervient lors d’une panne. Limitez les privilèges de commande à cette tâche et consignez la sortie dans un dossier protégé. Si un NMS collecte déjà l’état demandé, utilisez le chemin de collecte approuvé au lieu d’ouvrir une nouvelle session interactive. Pour une session console ponctuelle, consignez qui a eu accès à la console physique ou distante et quand cet accès a pris fin. Ces détails rendent la méthode d’accès vérifiable sans exposer d’identifiants ni élargir les autorisations.

:::warning Pièges courants
- Utiliser telnet sur un réseau de production joignable par commodité.
- Considérer les câbles console comme superflus et découvrir leur absence lors d'une panne.
- Exposer RDP directement sur Internet sans passerelle.
- Exécuter des scripts de parc avec un seul mot de passe partagé intégré.
- Confondre la portée du tunnel fractionné avec la protection complète du tunnel.
:::

:::exam-lens Points clés de l'examen
- SSH chiffre et authentifie l'administration sur le port 22.
- Telnet est en clair et n'a sa place qu'en laboratoire.
- La console fonctionne hors bande lorsque les réseaux tombent en panne.
- Les VPN étendent des chemins privés à travers des réseaux partagés.
- Les NMS et les scripts mettent à l'échelle la collecte de preuves en toute sécurité.
:::

## Résumé

- L'accès d'administration est une conception de sécurité, pas un menu de commodité.
- Les hôtes de rebond concentrent et journalisent l'administration.
- Les contrôleurs cloud échangent les portes locales contre un enregistrement sortant.
- L'automatisation démultiplie à la fois la valeur et le risque lié aux identifiants.
- Nommez le chemin et la portée du tunnel dans chaque dossier.
