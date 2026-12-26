---
id: az700-l-connectivity-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: fr
title: 'Dépanner les routes et les stratégies VPN de site à site  '
summary: Isoler les problèmes de négociation des tunnels de site à site, de stratégie IPsec, de routage, de chemin de retour et de conception
  Azure Extended Network.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create and configure an IPsec/Internet Key Exchange (IKE) policy
  - Diagnose and resolve virtual network gateway connectivity issues
  - Implement Azure Extended Network Design, implement, and manage
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: VPN Gateway configuration settings (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - The gateway VMs contain routing tables and run specific gateway services
  - Route-based VPN gateways are built on a different platform
  - The gateway type determines how the virtual network gateway is used
- url: https://learn.microsoft.com/en-us/windows-server/manage/windows-admin-center/azure/azure-extended-network
  title: Extend your on-premises subnets into Azure using extended network for Azure (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - stretch an on-premises subnet into Azure
  - keep their original on-premises private IP addresses
  - a bidirectional VXLAN tunnel between two Windows Server 2019 VMs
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
Un fabricant dispose d’un tunnel VPN Azure stable, mais les utilisateurs signalent qu’un sous-réseau ne peut pas accéder à une nouvelle application dans le centre de données. Une capture de paquets montre que le trafic entre dans le tunnel sans recevoir de réponse. L’équipe réseau prévoit également de remplacer le pare-feu et doit maintenir le service pendant l’intervention. Vous devez isoler la panne par couche, confirmer la stratégie IPsec et rendre le plan de basculement mesurable.
:::

## Ce qu’il faut savoir

### Vérifier le tunnel comme une séquence d’états

Une connexion VPN comporte plusieurs conditions indépendantes. La passerelle doit être provisionnée, le point de terminaison du pair doit être joignable, la négociation IKE doit aboutir, les associations de sécurité IPsec doivent être installées et le trafic doit correspondre aux sélecteurs ou aux routes négociés. Un état du plan de contrôle ne prouve pas à lui seul que le chemin de la charge de travail fonctionne. Consignez l’état et l’heure de chaque test afin de distinguer un échec temporaire de négociation d’un défaut de route persistant.

Commencez par vérifier l’état de la connexion Azure et les événements de diagnostic. Vérifiez l’état correspondant des associations de sécurité IKE et IPsec sur l’appareil du client. Si le côté Azure indique une déconnexion, comparez les adresses des pairs, les clés partagées, la version IKE, les propositions et les dates de rotation de la clé prépartagée. S’il indique une connexion établie, vérifiez les routes et les compteurs de paquets avant de modifier la cryptographie. Vérifiez que l’adresse publique de l’appareil du client n’a pas changé et que les pare-feu intermédiaires autorisent le trafic IPsec requis.

Pour les vérifications du plan de données, testez une destination connue depuis une source connue et consignez l’adresse source, l’adresse de destination, le protocole et l’heure. Inspectez les routes effectives de la machine virtuelle pour confirmer que le préfixe du centre de données sélectionne la passerelle du réseau virtuel. Inspectez la table de routage de l’appareil distant pour confirmer que le préfixe Azure sélectionne le VPN. Vérifiez ensuite les NSG, Azure Firewall, les règles du pare-feu client et le pare-feu de l’hôte de destination. Le trafic de retour doit suivre une route valide. Un routage asymétrique peut perturber l’inspection avec état, même si le chemin aller est correct.

### Faire correspondre les paramètres IPsec et IKE

Internet Key Exchange (IKE) négocie l’association sécurisée utilisée par IPsec. Les deux pairs doivent disposer de paramètres compatibles pour la version IKE, les algorithmes de chiffrement et d’intégrité, le groupe Diffie-Hellman et les valeurs de durée de vie. Les valeurs exactes prises en charge dépendent de la référence et de la configuration de la passerelle. Consultez le tableau actuel des stratégies prises en charge par Azure et les instructions du fournisseur de l’appareil client. Ne copiez pas une stratégie cryptographique d’un tunnel sans rapport en supposant qu’elle est prise en charge.

Une stratégie IPsec/IKE personnalisée est utile lorsqu’un partenaire exige un ensemble précis d’algorithmes ou de temporisations. Elle doit être appliquée de façon cohérente à la connexion Azure et à l’appareil client. Une incompatibilité peut empêcher toute négociation. Si aucune stratégie personnalisée n’est nécessaire, la stratégie par défaut réduit les écarts de configuration. Lorsqu’une stratégie change, coordonnez les deux extrémités et consignez une configuration de restauration avant de l’appliquer.

Les sélecteurs de trafic fondés sur des stratégies sont une autre source de confusion. Ils définissent les plages d’adresses locales et distantes protégées par le tunnel. Une passerelle basée sur les routes détermine généralement le traitement du trafic à partir des routes, tandis qu’une conception basée sur les stratégies utilise des paires de sélecteurs explicites. Si seul un sous-ensemble de préfixes échoue, comparez les sélecteurs ainsi que les routes annoncées ou configurées avec le plan d’adressage réel. Si tout le trafic échoue pendant la négociation, examinez d’abord IKE et la joignabilité du pair.

### Dépanner les routes et les préfixes

Un préfixe obsolète dans la passerelle du réseau local peut acheminer incorrectement le trafic Azure. Comparez-le à la table de routage du client et à la liste officielle des préfixes de site approuvés. Recherchez les chevauchements avec les plages du réseau virtuel Azure, les réseaux appairés et les autres sites VPN. Sur la machine virtuelle Azure, inspectez les routes effectives plutôt que la seule ressource de table de routage du sous-réseau. Une route plus spécifique ou une route apprise via BGP peut avoir priorité sur une route générale attendue.

Si BGP est utilisé, inspectez l’état du pair, les préfixes annoncés et les routes sélectionnées aux deux extrémités. L’établissement de BGP ne garantit pas que les bons réseaux sont annoncés. Vérifiez si un appareil client filtre les préfixes Azure ou si une route est retirée lors du basculement. Si BGP n’est pas utilisé, mettez à jour la passerelle du réseau local et les routes du client en suivant le processus de gestion des changements. Validez les deux directions après chaque changement.

### Planifier Azure Extended Network comme une extension définie

Azure Extended Network est une sous-compétence de l’objectif du guide d’étude, mais il s’agit d’une solution distincte avec des prérequis et des modèles de déploiement pris en charge. Ne la considérez pas comme une fonctionnalité générique de chaque connexion VPN et ne l’utilisez pas pour justifier un chevauchement imprévu de plages d’adresses. Consultez la documentation Azure Extended Network actuelle pour connaître les scénarios, les composants et les limites opérationnelles pris en charge avant de la proposer. Indiquez le besoin précis auquel elle répond, par exemple l’extension d’une conception réseau existante, puis vérifiez que la topologie et le plan de changement de l’organisation sont pris en charge.

Documentez les limites de responsabilité. La passerelle VPN Azure et le point de terminaison VPN du client nécessitent toujours une surveillance indépendante. La conception décrite dans Microsoft Learn étend un sous-réseau local à Azure afin que certaines machines virtuelles puissent conserver leurs adresses privées d’origine pendant la migration. Elle utilise une paire d’appliances virtuelles Windows Server, l’une sur site et l’autre dans Azure, connectées par un tunnel VXLAN bidirectionnel. Chaque sous-réseau étendu nécessite sa propre paire d’appliances. Microsoft indique une limite maximale de 250 adresses IP et un débit global d’environ 700 Mbps, le débit réel variant selon le processeur des appliances. La même page Learn indique que l’extension Windows Admin Center n’est actuellement pas disponible dans le flux d’extensions de la version 2410. Vérifiez la disponibilité actuelle de l’extension avant de planifier un déploiement et considérez cette solution comme une passerelle de migration limitée plutôt que comme une conception réseau générale. Vérifiez le comportement des routes, de la résolution de noms et de la reprise après défaillance dans l’architecture choisie. Préparez un test pour la maintenance planifiée et pour la perte du point de terminaison distant. Une étiquette de conception ne remplace pas un schéma de chemin testé.

## Fonctionnement en pratique

Un sous-réseau d’entrepôt `10.51.12.0/24` ne peut pas accéder au service du centre de données `10.20.44.18`. L’état du VPN indique une connexion établie. L’ingénieur capture d’abord la route effective de la machine virtuelle pour `10.20.44.18`. Elle pointe vers la passerelle du réseau virtuel. L’administrateur distant confirme que `10.51.0.0/16` est absent de la table de routage du centre de données. La correction consiste à annoncer ou à ajouter le préfixe Azure sur l’appareil client, puis à vérifier le chemin de retour. Aucun changement de stratégie IKE n’est nécessaire.

Pour un deuxième problème intermittent, les deux pairs affichent des échecs répétés de négociation IKE après un changement de pare-feu. Le dossier de changement montre que le point de terminaison public distant a été mis à jour, mais que la passerelle du réseau local contient toujours l’ancienne adresse. Mettez à jour ce point de terminaison dans le cadre d’un changement approuvé, confirmez sa joignabilité et comparez les valeurs de stratégie IKE aux deux extrémités. Consignez l’état de la connexion et les tests du plan de données après la réussite de la négociation.

Pendant une fenêtre de maintenance, un compte rendu de test pratique peut être conservé sous forme de texte structuré :

```text
Test : entrepôt et inventaire
Source : 10.51.12.25
Destination : 10.20.44.18:443
Route effective Azure : passerelle de réseau virtuel
Route client vers 10.51.0.0/16 : interface VPN
État IKE/IPsec : établi
Résultat applicatif : la négociation TCP réussit
Chemin retour : symétrique via VPN
```

Ce compte rendu transforme « le VPN est opérationnel » en affirmation vérifiable. Si le service échoue plus tard, comparez la route effective, l’état du pair et les compteurs de paquets à cette référence. Évitez d’inclure des secrets ou des charges utiles complètes de paquets dans le ticket. Limitez une capture de paquets aux métadonnées nécessaires et protégez-la conformément aux règles de traitement des données de l’organisation.

Pour le remplacement d’un pare-feu, configurez le nouvel appareil en parallèle lorsque la conception le permet, validez son point de terminaison public et sa stratégie IPsec correspondante, puis coordonnez les changements de tunnel avec la configuration Azure. Si le nouvel appareil modifie son adresse IP publique ou les propositions prises en charge, mettez à jour la passerelle du réseau local Azure ou la stratégie de connexion pendant la fenêtre prévue. Gardez l’ancienne configuration disponible jusqu’à la réussite des tests applicatifs entrants et sortants. Vérifiez que les alertes de surveillance se déclenchent lorsque le chemin principal est volontairement désactivé lors d’un test contrôlé.

### Comparer les symptômes et les couches probables

| Symptôme | Première preuve à recueillir | Zone probable |
| --- | --- | --- |
| Connexion déconnectée | Joignabilité du pair et journaux IKE | Point de terminaison, clé ou négociation IKE |
| Connexion établie, aucun sous-réseau ne fonctionne | Routes effectives et tables de routage des deux côtés | Préfixe ou chemin de retour |
| Un préfixe échoue | Sélecteurs, annonces BGP, routes spécifiques | Filtrage de préfixe ou configuration obsolète |
| Un port d’application échoue | Règles NSG, pare-feu et hôte | Stratégie de sécurité ou écoute du service |
| Le trafic échoue pendant le basculement | État des deux tunnels et convergence des routes | Configuration de redondance ou périphérie distante |

:::predict Le tunnel est actif et le trafic y entre, mais un nouveau sous-réseau du centre de données ne reçoit aucune réponse ; le remplacement d'un pare-feu est également prévu. Que doit inspecter et démontrer l'ingénieur ?
Vérifiez les préfixes annoncés et appris, les routes effectives et le chemin de retour du nouveau sous-réseau, puis confirmez la correspondance des paramètres IKE/IPsec et de la stratégie du pare-feu. Consignez la joignabilité de référence et testez les deux chemins de tunnel pendant le remplacement afin de mesurer le basculement au lieu de le supposer.
:::
```oca-lab
{
  "id": "az700-connectivity-1b-route-failover",
  "type": "branch",
  "title": "Tracer le sous-réseau du centre de données inaccessible et répéter la maintenance du pare-feu",
  "start": "route",
  "nodes": {
    "route": {
      "prompt": "Le VPN est établi et les paquets y entrent, mais le nouveau sous-réseau du centre de données ne répond pas. Que doit vérifier l'ingénieur en premier ?",
      "choices": [
        {
          "label": "Comparez le nouveau préfixe aux routes apprises dans Azure et à l'annonce de retour du centre de données, puis inspectez les routes effectives.",
          "verdict": "best",
          "outcome": "L'analyse vérifie qu'une route valide existe dans les deux sens pour ce sous-réseau précis.",
          "explain": "Un tunnel actif prouve la connectivité du plan de contrôle, pas que chaque nouveau préfixe est annoncé ni qu'il dispose d'un chemin de retour. Vérifiez les preuves de routage aux deux extrémités.",
          "next": "maintenance"
        },
        {
          "label": "Reconstruire immédiatement la passerelle VPN puisque le tunnel est déjà établi.",
          "verdict": "avoid",
          "outcome": "Une modification générale de la passerelle risque d'interrompre un tunnel fonctionnel sans identifier le chemin manquant vers le sous-réseau.",
          "explain": "Le symptôme concerne un seul préfixe alors que le tunnel est actif. Suivez les annonces et les routes effectives avant de remplacer une passerelle."
        }
      ]
    },
    "maintenance": {
      "prompt": "La route fonctionne après correction et un pare-feu de périphérie va être remplacé. Que doit exiger le dossier de modification ?",
      "choices": [
        {
          "label": "Supposer que le tunnel de secours fonctionne parce qu'il apparaît dans la configuration, puis clôturer la modification.",
          "verdict": "avoid",
          "outcome": "Le plan ne contient aucune preuve observée que le trafic circule quand le pare-feu principal est indisponible.",
          "explain": "La présence dans la configuration ne démontre ni la convergence des routes ni la joignabilité de l'application. Mesurez le chemin pendant la maintenance prévue."
        },
        {
          "label": "Consignez la joignabilité de référence et testez le tunnel de secours, les routes de retour et le chemin applicatif pendant la fenêtre de maintenance approuvée.",
          "verdict": "best",
          "outcome": "L'équipe vérifie le comportement réel du basculement et peut rétablir le service si le chemin de secours est incomplet.",
          "explain": "La configuration d'un second chemin ne prouve pas que le basculement fonctionne. Testez les routes dans les deux sens et l'application via le pare-feu restant, dans le cadre d'une modification contrôlée."
        }
      ]
    }
  }
}
```

:::warning Pièges fréquents
- **Considérer l’état connecté comme une preuve d’accessibilité de l’application.** Vérifiez une source réelle, une destination, un port et le chemin inverse.
- **Modifier les paramètres de chiffrement avant de vérifier les routes.** Déterminez d’abord si IKE est établi et si la bonne route est sélectionnée.
- **Ne mettre à jour que le côté Azure.** Les points de terminaison des pairs, les paramètres de stratégie et les routes doivent être coordonnés dans les plans de changement des deux administrateurs.
- **Ignorer les routes de retour.** Les pare-feu avec état peuvent abandonner le trafic asymétrique même si la requête atteint le réseau distant.
- **Supposer qu’Azure Extended Network est une solution universelle aux chevauchements.** Confirmez le scénario précis pris en charge et les limites de conception dans la documentation Learn actuelle.
- **Ne pas tester les chemins de secours.** Un schéma redondant ne prouve pas que le basculement, la convergence des routes et la reprise de l’application fonctionnent.
:::

:::exam-lens Points clés de l’examen
- Procédez de la négociation du tunnel à la sélection des routes, au filtrage de sécurité et à la réponse de l’application.
- Reconnaissez les cas où une incompatibilité de stratégie IPsec/IKE est plausible et ceux où les éléments sur les routes orientent vers une autre cause.
- Distinguez les préfixes obsolètes, les problèmes de sélecteurs et les défaillances du chemin de retour.
- Considérez Azure Extended Network comme une sous-compétence au périmètre précis qui nécessite de consulter sa documentation actuelle.
- Choisissez des diagnostics permettant de distinguer l’état de connexion du plan de contrôle de l’état réel du plan de données.
:::

## Résumé

- Le dépannage S2S distingue la joignabilité du pair, la négociation IKE/IPsec, le routage, le filtrage et l’état de l’application.
- Un tunnel connecté peut tout de même échouer à cause des annonces de routes ou de routes de retour manquantes.
- Les valeurs personnalisées de stratégie IPsec/IKE doivent être prises en charge et correspondre à la configuration du pair.
- Comparez les routes effectives et les tables de routage distantes avant de modifier les paramètres cryptographiques.
- Vérifiez les prérequis et la topologie d’Azure Extended Network dans la documentation officielle actuelle.
- Un test de basculement planifié doit prouver le fonctionnement du chemin applicatif, pas seulement l’état d’un second tunnel.
