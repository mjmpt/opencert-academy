---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: fr
title: "Réseaux en périphérie et hybrides : CloudFront, Global Accelerator, choix de l'équilibreur de charge, VPN et Direct Connect"
summary: "Choisissez des chemins réseau distincts pour la périphérie et l'hybride, puis vérifiez le trafic, la disponibilité et le basculement de chacun."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois chemins de trafic, trois échéances différentes
Un fournisseur de pièces publie son catalogue Web à l'échelle mondiale, fournit aux distributeurs une intégration TCP et transfère chaque jour cinq téraoctets décimaux de données d'entrepôt vers AWS. Les clients attendent des images réactives. Les distributeurs autorisent des adresses d'entrée fixes et veulent se reconnecter si une région tombe en panne. L'équipe de l'entrepôt doit recevoir les données avant le traitement du matin, même en cas d'incident réseau.
:::

## Choisir le service en périphérie selon le protocole et le point d'entrée

| Besoin | Option | Vérification |
|---|---|---|
| Distribuer des objets HTTP réutilisables près des visiteurs | Amazon CloudFront | Comportement de cache, requêtes à l'origine et temps de réponse client |
| Présenter des adresses IP globales fixes aux applications compatibles | AWS Global Accelerator | Adresses d'entrée, état des points de terminaison et réussite d'une nouvelle connexion après basculement |
| Router des requêtes HTTP par nom d'hôte ou chemin dans une région | Application Load Balancer | Règle d'écouteur et état des cibles pour chaque chemin |
| Acheminer un flux TCP vers une cible régionale qui exige une adresse fixe | Network Load Balancer | Protocole d'écouteur, adresses et connexion client réelle |
| Exposer un service privé à un autre VPC | Point de terminaison AWS PrivateLink adapté | Résolution DNS, stratégie de point de terminaison si elle est prise en charge et requêtes de service autorisées |

CloudFront met en cache les réponses HTTP admissibles près des visiteurs. Une image produit dont l'URL contient une version peut utiliser une durée de cache plus longue. Une réponse de suivi de commande après authentification exige un comportement et une autorisation adaptés. Mesurez séparément les accès au cache et la charge de l'origine. Une faible latence pour un objet en cache ne décrit pas le comportement d'une requête sans cache. Placez un ALB derrière la périphérie si l'application doit router le trafic HTTP vers plusieurs groupes cibles.

Un accélérateur standard Global Accelerator fournit des adresses d'entrée anycast statiques. Le réseau AWS achemine le trafic concerné vers un point de terminaison régional selon l'état de santé du point de terminaison, l'emplacement du client et la configuration de l'accélérateur. Cette option peut répondre au besoin d'adresse fixe des distributeurs pour TCP. Elle ne met pas en cache les réponses HTTP. Testez les deux adresses statiques et une nouvelle connexion client depuis un réseau représentatif des distributeurs. Un client qui conserve longtemps une connexion TCP peut encore devoir se reconnecter après l'indisponibilité d'un point de terminaison. Incluez le comportement du client dans la mesure du délai.

Un cadran de trafic règle le pourcentage du trafic qui serait déjà dirigé vers un groupe de points de terminaison régional. Il ne représente pas un pourcentage de toutes les requêtes reçues par l'accélérateur. Après une modification, le réglage s'applique aux nouvelles connexions. Les connexions existantes ne sont pas interrompues pour les déplacer. Dans un environnement de test, comparez la destination d'une nouvelle connexion à celle d'une connexion déjà établie. Vérifiez que l'état du point de terminaison et le chemin applicatif concordent. La modification du cadran ne corrige pas un point de terminaison qui ne met pas en œuvre le protocole requis.

## Dimensionner la liaison hybride selon le débit réellement disponible

À raison de cinq téraoctets décimaux par jour, le trafic réseau moyen pour la charge utile seule est d'environ 463 mégabits par seconde s'il est réparti sur 24 heures. Si les transferts ne sont autorisés que pendant une fenêtre de six heures, la moyenne atteint environ 1,85 gigabit par seconde, avant les surcharges. C'est ce second chiffre qui fixe le minimum pertinent pour l'échéance de l'entrepôt. Observez le disque source, la surcharge du protocole et les nouvelles tentatives. D'autres applications peuvent utiliser une partie de la bande passante pendant la même fenêtre. Prévoyez la reprise des transferts après interruption et testez la capacité de secours avec le jeu de données réel.

AWS Site-to-Site VPN peut servir de chemin principal ou de secours selon les objectifs de capacité et de latence. Chaque connexion comprend deux tunnels. Testez-les séparément et vérifiez l'indépendance du matériel ou de la connectivité si l'exigence prévoit la perte d'un équipement sur site. Le [guide des tunnels VPN AWS](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html) décrit un débit maximal de 1,25 Gbit/s pour un tunnel standard et de 5 Gbit/s pour un Large Bandwidth Tunnel admissible rattaché à Transit Gateway ou Cloud WAN. Les maxima publiés peuvent différer du débit réellement utilisable. La topologie de rattachement, la bande passante disponible et la stratégie de routage déterminent quel secours respecte la fenêtre de six heures.

AWS Direct Connect peut fournir une connectivité dédiée dont la capacité est choisie pour la charge. Utilisez le [Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html) pour comparer les modèles de redondance et répéter le basculement. Deux circuits peuvent tomber en panne ensemble s'ils partagent un site, un équipement ou un chemin fournisseur. Inspectez le chemin physique, l'interface virtuelle et l'état du routage, puis testez la route redondante depuis un client de l'entrepôt. Lorsque Direct Connect remplace un VPN sur Internet comme chemin normal des données, vérifiez séparément les exigences de protection du trafic de l'organisation par rapport à la capacité physique.

## Inspecter les métadonnées de connexion pendant la fenêtre de changement

La [référence AWS CLI describe-connections](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html) décrit l'état de connexion, la bande passante du port et l'emplacement renvoyés pour chaque connexion. Cette variante en lecture seule sélectionne une connexion de test. Remplacez l'identifiant illustratif et utilisez la région qui possède la connexion.

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

Cette projection simulée affiche l'état de la connexion et une bande passante nominale de port. L'emplacement est un code illustratif. Le résultat ne mesure pas la bande passante utilisable pour un transfert de l'entrepôt ni l'état d'une interface virtuelle.

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

Comparez les deux circuits avant un exercice de basculement approuvé. Pour le chemin physique, la métrique CloudWatch `ConnectionState` vaut un lorsque la connexion est active et zéro lorsqu'elle est interrompue. Vérifiez l'état de l'interface virtuelle et les routes BGP que le routeur sur site envoie et reçoit pour la destination AWS. Transférez ensuite un lot connu de données d'entrepôt et mesurez le nombre d'octets, la durée et la réussite vérifiée. Répétez le transfert sur le chemin redondant ou mesurez un échantillon représentatif pour estimer le temps de rattrapage. Consignez la route choisie et le moment où l'application redevient utilisable.

Supposons que la route de secours soit utilisable après deux minutes, mais ne fournisse que 700 mégabits par seconde. Le transfert de toute la charge quotidienne prendrait plus de quinze heures à ce débit. Une reconnexion rapide pourrait respecter un objectif de disponibilité réseau court tout en manquant l'échéance du matin de l'entrepôt. Testez une solution de repli qui transfère d'abord les enregistrements prioritaires et envoie le reste quand la capacité le permet. Consignez séparément le délai vérifié de chaque groupe dans le plan de continuité.

## Utiliser un accès privé à un service quand un routage plus large est inutile

Si une charge dans un autre VPC n'a besoin que du service de validation des distributeurs, un point de terminaison d'interface configuré avec AWS PrivateLink peut donner accès au service sans ouvrir une connectivité VPC à VPC complète. Créez des interfaces réseau de point de terminaison dans les sous-réseaux nécessaires et vérifiez les noms DNS résolus par l'application dans chaque réseau. Contrôlez qui peut utiliser le point de terminaison et comment le service identifie les appelants autorisés. Distinguez une réponse réussie via le point de terminaison privé d'une réponse acheminée sur une connexion plus large, comme un rattachement Transit Gateway.

Les chemins de périphérie et d'entrepôt peuvent tomber en panne indépendamment. Simulez l'indisponibilité d'un point de terminaison, vérifiez qu'une nouvelle connexion de distributeur atteint la région de reprise et comparez le délai à l'exigence du partenaire. Pendant l'exercice hybride, testez le transport de secours avec le volume attendu. Clôturez le ticket avec le comportement observé de l'application et des mesures distinctes pour le routage, la reconnexion et le transfert.

:::exam-lens Associer le goulot d'étranglement au chemin
CloudFront met en cache le contenu HTTP. Global Accelerator fournit des points d'entrée statiques et dirige les nouvelles connexions vers des points de terminaison régionaux. Site-to-Site VPN et Direct Connect connectent des réseaux, tandis que PrivateLink donne accès à un service sélectionné. Vérifiez le débit réel et la diversité des chemins avant de confier une échéance à une liaison de secours.
:::
