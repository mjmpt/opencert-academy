---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: fr
title: "Conception d'architecture réseau : structure VPC, adressage IP, routage, appairage et Transit Gateway"
summary: "Planifiez l'espace d'adressage et suivez le trafic dans les deux sens via un appairage VPC ou Transit Gateway."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-12-23
    expect: ["cidr block", "overlap"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html
    title: "Subnet CIDR blocks"
    checked: 2026-12-23
    expect: ["first four ip addresses", "last ip address"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html
    title: "How VPC route priority works"
    checked: 2026-12-23
    expect: ["longest prefix match", "static routes"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/vpc-peering-basics.html
    title: "How VPC peering connections work"
    checked: 2026-12-23
    expect: ["transitive peering", "limitations"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-transit-gateways.html
    title: "Transit gateways in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["route table", "route propagation"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-vpc-attachments.html
    title: "Amazon VPC attachments in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["availability zone", "attachment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["--filters", "destinationcidrblock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un service partagé fonctionne depuis un VPC, mais échoue depuis un autre
Un détaillant ajoute des VPC pour une nouvelle application et un environnement de test. Les deux doivent accéder à un service de facturation interne existant, tout en restant isolés l'un de l'autre. Quand l'application de test passe dans un nouveau sous-réseau, le DNS résout toujours le point de terminaison de facturation, mais le client ne termine pas sa requête. Le ticket de changement demande une conception de connexion évolutive et la preuve que le trafic de retour atteint l'application.
:::

## Réserver l'espace d'adressage avant de créer des rattachements

Choisissez des blocs CIDR qui ne se chevauchent pas entre les VPC connectés et les réseaux sur site vers lesquels vous comptez router le trafic. Utilisez Amazon VPC IP Address Manager ou un plan centralisé tenu à jour pour suivre les allocations et la croissance. Un sous-réseau appartient à une seule AZ. Répartissez chaque niveau sur plusieurs AZ s'il doit survivre à la panne d'une AZ, puis prévoyez de l'espace pour la montée en charge, les interfaces des équilibreurs de charge, les points de terminaison VPC et les déploiements qui exécutent temporairement deux versions. Consignez les sous-réseaux privés nécessaires à chaque niveau et indiquez explicitement la table de routage attendue.

Un sous-réseau public possède une route vers une passerelle Internet pour le trafic Internet. Une instance a également besoin d'une adresse adaptée et de contrôles réseau appropriés pour communiquer avec un pair externe. Un sous-réseau privé peut joindre des destinations IPv4 externes autorisées via une passerelle NAT si la route et la conception de sortie l'exigent. Un sous-réseau de base de données peut utiliser une table de routage distincte, limitée aux réseaux nécessaires. Pour l'allocation standard d'un sous-réseau IPv4 AWS, AWS réserve les quatre premières adresses et la dernière de chaque sous-réseau. Un sous-réseau IPv4 /26 contient 64 adresses, dont 59 peuvent être attribuées. Le nombre d'adresses d'interface disponibles peut bloquer un déploiement même si le quota d'instances est suffisant.

Pour le détaillant, choisissez `10.40.0.0/16` pour le VPC applicatif et `10.60.0.0/16` pour la facturation. Réservez un bloc distinct pour les tests. Découpez les sous-réseaux applicatifs en gardant de la place pour les futurs niveaux. Documentez le propriétaire de chaque plage d'adresses et les plages qui peuvent être annoncées dans le concentrateur de routage partagé. Une plage chevauchante peut être sans conséquence tant que deux VPC sont isolés. Une fois connectés, une route ne peut pas identifier de façon fiable le propriétaire de la destination. Prévoyez une renumérotation ou un accès au niveau du service avant de compter sur des CIDR qui se chevauchent dans un rattachement au concentrateur.

Cet exercice adapte la règle d'adresses réservées du [guide AWS de dimensionnement des sous-réseaux](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html). Le sous-réseau privé et le plan de mise en production sont illustratifs. Aucune ressource AWS n'est créée.

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "Vérifier la capacité d'adressage d'un sous-réseau AWS",
  "prompt": "La mise en production utilise 10.40.10.0/26 comme sous-réseau IPv4 AWS standard. Calculez le nombre d'adresses attribuables et leur plage.",
  "trademark": "Amazon VPC and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "cidr": "10.40.10.0/26",
  "questions": [
    {"field":"usable","label":"Adresses IPv4 attribuables","answer":"59","explain":"Le /26 contient 64 adresses. AWS en réserve les quatre premières et la dernière, soit 59 adresses disponibles."},
    {"field":"first","label":"Première adresse IPv4 attribuable","answer":"10.40.10.4","explain":"Les adresses se terminant par .0, .1, .2 et .3 sont réservées dans ce sous-réseau."},
    {"field":"last","label":"Dernière adresse IPv4 attribuable","answer":"10.40.10.62","explain":"Le sous-réseau se termine à 10.40.10.63. AWS réserve cette dernière adresse. .62 est donc la dernière adresse attribuable."}
  ]
}
```

Si le sous-réseau d'une AZ compte actuellement 44 interfaces utilisant des adresses, les 15 adresses restantes doivent couvrir le nouveau parc et toute création d'interface simultanée. Un changement qui ajoute 18 interfaces avant de supprimer les anciennes dépasse de trois adresses la capacité du sous-réseau. Modifiez le placement ou l'ordre du déploiement avant la fenêtre de changement. Utilisez la disponibilité réelle du sous-réseau et la séquence de déploiement dans le rapport de vérification.

## Choisir un modèle de connexion adapté à la topologie

| Besoin | Conception | Vérification |
|---|---|---|
| Deux VPC ont besoin de trafic privé direct | Appairage VPC | Appairage accepté et entrées de route réciproques |
| De nombreux VPC ont besoin d'un concentrateur de routage régional | AWS Transit Gateway | Routes de sous-réseau vers le concentrateur, tables de routage et rattachements corrects |
| Les équipes applicatives ont besoin d'un service partagé tout en conservant des réseaux distincts | Envisager AWS PrivateLink | Configuration du point de terminaison et du service sans router les CIDR complets des VPC applicatifs entre eux |
| Un VPC doit atteindre deux pairs | Deux appairages distincts ou conception de transit adaptée | Chemins réellement présents, en particulier lorsqu'un pair servirait d'intermédiaire |

L'appairage VPC est une connexion un à un. Si le VPC applicatif est appairé avec le VPC de facturation et que celui-ci est appairé au VPC de test, aucune route ne relie le VPC applicatif au VPC de test via la facturation. Avec un concentrateur, un rattachement est associé à une table de routage Transit Gateway. Cette table d'association détermine le transfert du trafic reçu depuis le rattachement. La propagation contrôle les tables Transit Gateway vers lesquelles les routes de ce rattachement sont annoncées. Ces deux réglages peuvent différer. Utilisez des tables distinctes lorsque la production et les tests partagent certains services, mais ne doivent pas avoir de routes générales l'un vers l'autre.

Pour un rattachement VPC, sélectionnez des sous-réseaux d'attachement dans les AZ qui nécessitent une connectivité Transit Gateway. Vérifiez les routes des sous-réseaux du VPC source, la table de routage Transit Gateway associée au rattachement source, puis les routes nécessaires au trafic de retour dans les sous-réseaux du VPC de destination. Une route de destination correspondante dans le sous-réseau d'origine ne constitue qu'une étape. Si le trafic de retour utilise une autre table Transit Gateway, celle-ci doit contenir la destination inverse. Testez depuis chaque sous-réseau concerné. Une route de la table principale du VPC ne correspond pas nécessairement à la table associée à un sous-réseau donné.

## Inspecter les routes du sous-réseau sans les modifier

L'[exemple AWS CLI de table de routage](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples) utilise `describe-route-tables` pour consulter les métadonnées des routes. Cette adaptation en lecture seule sélectionne une table existante d'un environnement de test et affiche les routes et associations de sous-réseaux. Remplacez l'identifiant illustratif de la table et la région.

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

Pour la simulation, supposons que la table du sous-réseau applicatif contient une route vers `10.60.0.0/16` via Transit Gateway et une autre vers `0.0.0.0/0` pour la sortie générale. Un paquet destiné à `10.60.20.15` correspond à la route spécifique /16. AWS sélectionne normalement la correspondance au préfixe le plus long. Une route encore plus spécifique vers `10.60.20.0/24` serait prioritaire et pourrait rediriger le trafic du service. Vérifiez l'état et la cible de la route. Si aucun sous-réseau n'a d'association explicite, examinez aussi la table de routage principale du VPC. Une table associée à un autre sous-réseau peut sembler correcte alors que le point de terminaison de test en utilise une autre.

Si le sous-réseau source peut router vers la facturation, mais que le sous-réseau de facturation n'a pas de route de retour vers `10.40.0.0/16`, la liste des routes dans un seul sens peut sembler correcte alors que la connexion expire. Inspectez la table du VPC de facturation et la table Transit Gateway associée à son rattachement. Dessinez le chemin dans les deux sens et indiquez quelle association s'applique à l'arrivée dans le concentrateur. Vérifiez les règles de sécurité seulement après avoir confirmé le chemin réellement emprunté par le client. Gardez une seconde liste de contrôle pour l'accessibilité du service si le nom renvoie plusieurs adresses.

Lancez le test d'acceptation depuis un client dans chaque sous-réseau applicatif prévu. Résolvez le nom du service, comparez l'adresse de destination à la route et vérifiez une requête de facturation attendue. Si seul le sous-réseau de test échoue, comparez son association de routes effective et sa route retour à celles du sous-réseau applicatif fonctionnel. Examinez ensuite les règles du groupe de sécurité et les ACL réseau du sous-réseau pour le trafic applicatif prévu. Notez le sous-réseau source, l'adresse de destination, l'interface ou le rattachement et la réponse applicative réussie. Vérifiez que seules les communications approuvées sont accessibles avant de clôturer le changement.

:::exam-lens Suivre le choix des routes dans les deux sens
Le plan d'adressage détermine quels réseaux peuvent être connectés. L'appairage relie deux VPC, tandis que Transit Gateway peut fournir un concentrateur de routage segmenté. Suivez l'association du sous-réseau source à travers chaque recherche de destination, puis le chemin de retour vers le client. Vérifiez la capacité du sous-réseau séparément de l'accessibilité d'une route réseau.
:::
