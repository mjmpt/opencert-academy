---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: fr
title: "Réseaux optimisés pour les coûts : passerelles NAT, points de terminaison VPC, transfert de données et CloudFront"
summary: "Suivez les chemins de données facturés, choisissez les points de terminaison et la sortie réseau, puis vérifiez les économies sans perdre la disponibilité requise."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/vpc/pricing/
    title: "Amazon VPC pricing"
    checked: 2026-12-23
    expect: ["regional nat gateway pricing", "data processing"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["no additional charge", "dynamodb"]
  - url: https://aws.amazon.com/privatelink/pricing/
    title: "AWS PrivateLink pricing"
    checked: 2026-12-23
    expect: ["interface endpoint pricing", "data processing"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html
    title: "AWS CLI reference: describe-vpc-endpoints"
    checked: 2026-12-23
    expect: ["vpcendpointtype", "routetableids"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["destinationprefixlistid", "natgatewayid", "state"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html
    title: "Gateway endpoints for Amazon S3"
    checked: 2026-12-23
    expect: ["route tables", "prefix list", "gateway endpoint"]
  - url: https://aws.amazon.com/cloudfront/pricing/
    title: "Amazon CloudFront pricing"
    checked: 2026-12-23
    expect: ["pay-as-you-go", "flat-rate"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing costs with AWS Cost Explorer"
    checked: 2026-12-23
    expect: ["cost explorer", "usage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Les mouvements internes de données apparaissent sur la facture réseau
Un éditeur exécute des travailleurs de rendu dans trois AZ. Les travailleurs lisent la plupart de leurs entrées vidéo dans S3, dans la même région, et envoient les résultats à un service tiers. Le rapport réseau montre des frais de traitement NAT et de transfert inter-AZ. Le ticket de changement demande à l’équipe de supprimer les trajets inutiles, de maintenir la sortie pendant une panne d’AZ et de vérifier que les changements réduisent l’utilisation effectivement facturée.
:::

## Suivez les octets avant de modifier la topologie

Identifiez la source du trafic, sa destination et le prochain saut. Les mêmes octets peuvent entraîner des frais de traitement sur un service réseau et des frais de transfert à travers une limite. Par exemple, un envoi vers S3 depuis un travailleur privé qui passe par une passerelle NAT peut entraîner des frais de traitement NAT même si le transfert ordinaire dans la même région n’est pas facturé. Un routage inter-AZ vers une passerelle NAT zonale peut ajouter des frais distincts. Attribuez des balises aux ressources et ventilez les données de Cost Explorer par service, région, type d’utilisation et période. Comparez la facturation aux observations de trafic et au volume des tâches de copie : une hausse de la taille des fichiers d’entrée ou une relecture par lots peut ressembler à une régression de topologie.

| Trafic | Option à évaluer | Point de coût ou de disponibilité |
|---|---|---|
| Travailleur EC2 vers un endpoint S3 ou DynamoDB pris en charge dans la région | Point de terminaison de passerelle VPC | Achemine le trafic admissible sans traitement NAT et sans frais supplémentaires de point de terminaison de passerelle |
| Accès privé à un autre service AWS pris en charge | Point de terminaison d’interface VPC | Vérifier les heures par AZ, les octets traités et le transfert de données |
| Sortie IPv4 vers le service public d’un partenaire | Passerelle NAT adaptée ou sortie existante autorisée | Vérifier les heures NAT, le traitement, le transfert et la redondance |
| Distribution de ressources publiques réutilisables | CloudFront avec une politique de cache adaptée | Comparer les requêtes, le transfert, le comportement du cache et le forfait applicable |
| Trafic en volume entre le site et AWS | Direct Connect, VPN ou autre option adaptée | Comparer le coût de connexion, les volumes transférés, la capacité redondante et le délai de livraison |

Une route vers un point de terminaison de passerelle S3 s’applique aux tables de routage qui lui sont associées. La route de liste de préfixes gérée par AWS peut acheminer le trafic du service pris en charge dans la région. Les requêtes vers d’autres destinations peuvent continuer à utiliser leur route existante. Vérifiez la politique du point de terminaison et les autorisations du compartiment pour les actions nécessaires au travailleur de rendu. Un point de terminaison de passerelle convient aux sources VPC prises en charge. Évaluez un autre type si l’accès doit venir d’un réseau sur site ou d’une connexion où les points de terminaison de passerelle ne prennent pas en charge ce chemin.

Les points de terminaison d’interface peuvent éviter le passage par NAT pour les API prises en charge et répondre à un besoin d’accès privé, indépendamment du coût. Le [guide de tarification AWS PrivateLink](https://aws.amazon.com/privatelink/pricing/) décrit les heures de point de terminaison par AZ et le traitement des données. Déployer des points de terminaison séparés pour de nombreux services dans de nombreux VPC peut coûter plus cher que prévu. Comparez leur nombre, leur placement dans les AZ, les octets traités et les frais de transfert supplémentaires à la configuration de référence. Prenez en compte l’accès aux dépendances et le comportement des politiques. Ne choisissez pas un point de terminaison uniquement selon son coût nominal.

## Inspectez le point de terminaison réellement utilisé par les travailleurs de rendu

L’[exemple AWS CLI de point de terminaison](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples) utilise `describe-vpc-endpoints` pour afficher les points de terminaison d’un VPC. La [référence CLI des tables de routage](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html) documente `describe-route-tables` ainsi que les champs de destination, de cible, d’état et d’association. Le [guide des points de terminaison de passerelle S3](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html) explique que les tables de routage associées reçoivent une route de liste de préfixes de service qui cible le point de terminaison de passerelle. Cet exercice terminal en lecture seule adapte ces commandes documentées au point de terminaison existant du sandbox et à deux travailleurs de rendu simulés. Les ID, associations et sorties de l’exercice sont illustratifs, pas des ressources actives.

Le premier jalon confirme `VpcEndpointType`, l’état et `RouteTableIds`. Le deuxième inspecte les tables de routage réellement associées au sous-réseau de chaque travailleur. La projection des routes conserve `DestinationPrefixListId` et `DestinationCidrBlock`, ainsi que `GatewayId`, `NatGatewayId` et `State`. On voit ainsi la route de service S3 et la route de sortie par défaut dans la même table.

```oca-lab
{
  "id": "saa-l-4-4-s3-route-path-audit",
  "type": "terminal",
  "title": "Suivre la route d’un travailleur de rendu vers S3",
  "prompt": "Inspectez le point de terminaison de passerelle S3 et les routes réellement utilisées par les deux sous-réseaux de rendu. Déterminez pourquoi un travailleur envoie encore son trafic via NAT. Toutes les commandes sont en lecture seule ; les ressources et les sorties sont simulées.",
  "promptText": "aws-readonly$",
  "hostTitle": "AWS CLI v2 | Audit des routes VPC",
  "envBadge": "Simulation en lecture seule | eu-west-1",
  "welcome": "AWS CLI simulée. Les identifiants et réponses sont des données de formation, pas des ressources actives. Les commandes indiquées sont en lecture seule.",
  "helpText": "Utilisez Indice pour afficher la commande exacte de l’étape actuelle. Ce laboratoire simule uniquement describe-vpc-endpoints et describe-route-tables.",
  "trademark": "Amazon VPC, Amazon S3 et AWS sont des marques commerciales d’Amazon.com, Inc. ou de ses filiales. OpenCert Academy n’est pas affiliée à AWS.",
  "commands": {
    "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json": "{\n  \"Endpoint\": \"vpce-0123456789abcdef0\",\n  \"Service\": \"com.amazonaws.eu-west-1.s3\",\n  \"Type\": \"Gateway\",\n  \"State\": \"available\",\n  \"RouteTables\": [\n    \"rtb-0123456789abcdef0\",\n    \"rtb-0fedcba9876543210\"\n  ]\n}",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  },\n  {\n    \"RouteTable\": \"rtb-0abc1234def567890\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0bbb2222ccc333ddd\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]"
  },
  "tasks": [
    {
      "id": "inspect-s3-gateway-endpoint",
      "prompt": "Étape 1 : confirmez le type et l’état du point de terminaison S3, puis relevez ses RouteTables associées. Cela prouve-t-il que les deux sous-réseaux utilisent le point de terminaison ?",
      "hint": "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json",
      "accept": [
        "^aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints\\[0\\]\\.\\{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds\\}' --output json$"
      ],
      "success": "Le point de terminaison est disponible et de type Gateway. RouteTables indique les tables associées au point de terminaison. Vous devez encore déterminer quelle table est réellement associée à chaque sous-réseau de travailleur.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables",
          "why": "Commencez par confirmer le type du point de terminaison et ses RouteTables associées. Utilisez describe-vpc-endpoints avant d’inspecter chaque sous-réseau."
        }
      ]
    },
    {
      "id": "trace-worker-route-tables",
      "prompt": "Étape 2 : comparez les tables de routage associées à render-a et render-b. Repérez la route active de liste de préfixes S3 et expliquez pourquoi render-b sort encore via NAT.",
      "hint": "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json",
      "accept": [
        "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$"
      ],
      "success": "render-a est associé à une table qui contient une route S3 active par liste de préfixes avec GatewayId vpce-0123456789abcdef0. render-b est associé à une autre table de routage : elle n’a pas cette route et sa destination 0.0.0.0/0 utilise la passerelle NAT. Étape suivante possible : associer la table de render-b au point de terminaison dans le cadre d’un changement approuvé, puis refaire ces contrôles en lecture seule. Ne modifiez pas les ressources dans ce laboratoire.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$",
          "why": "Ce résultat est valide, mais ne couvre que la table de routage de render-a. Il ne dit rien sur le sous-réseau de render-b. Incluez les deux identifiants de table et comparez Associations.Subnet avec la destination de chaque Routes."
        },
        {
          "match": "^aws ec2 describe-vpc-endpoints",
          "why": "Le point de terminaison indique quelles tables de routage lui sont associées, pas quelle table de routage utilise chaque travailleur. Inspectez maintenant les deux tables des sous-réseaux."
        }
      ]
    }
  ]
}
```



Dans le résultat simulé, `render-a` est associé à une table qui contient la route S3 active par liste de préfixes vers `vpce-0123456789abcdef0`. `render-b` utilise une autre table explicite. Sa seule route autre que locale est `0.0.0.0/0` vers une passerelle NAT ; les requêtes vers l’endpoint public S3 suivent donc cette route par défaut. L’état `available` du point de terminaison n’ajoute pas sa route à toutes les tables du VPC. Pour qu’un travailleur utilise le point de terminaison de passerelle, la liste `RouteTables` de la commande de point de terminaison doit contenir la table de routage qu’il utilise.

La configuration simulée montre des associations explicites aux sous-réseaux. Si un sous-réseau n’a pas d’association explicite, il utilise implicitement la table principale du VPC ; `describe-route-tables` ne renvoie pas l’ID de ce sous-réseau pour l’association implicite. Vérifiez l’association `Main` et inspectez la table principale avant de conclure qu’une route manque. Dans un changement réel, l’action candidate consiste à associer la table du travailleur au point de terminaison de passerelle S3, puis à vérifier la route de liste de préfixes ajoutée et à tester une lecture d’objet autorisée. Ce laboratoire ne modifie rien. Pour le trafic S3 correspondant dans la même région, la route du point de terminaison est prioritaire ; en son absence, la route par défaut active envoie le trafic vers NAT. Comptabilisez séparément l’usage NAT restant pour les destinations qui exigent encore une sortie publique.

## Intégrez l’exigence de reprise par AZ au modèle de coût

Une passerelle NAT zonale peut être déployée dans chaque AZ, avec des routes de sous-réseaux privés vers la passerelle locale. Cette configuration évite de dépendre d’une autre AZ pour la sortie et peut supprimer le transfert inter-AZ vers la passerelle NAT. Une passerelle NAT régionale peut utiliser un seul identifiant et s’étendre automatiquement aux AZ qui hébergent des charges. AWS facture le tarif horaire pour chaque AZ dans laquelle la passerelle NAT régionale est configurée, ainsi que le traitement des données et les frais de transfert applicables. Un identifiant ne signifie pas une seule heure facturée pour trois AZ prises en charge.

Supposons que le studio estime qu’un point de terminaison de passerelle S3 peut détourner 8 000 Go par mois du traitement NAT actuel. Modélisez séparément le traitement NAT évité pour ces octets et le trafic inter-AZ ou Internet restant. Si le service partenaire exige encore NAT, les heures de passerelle NAT restent dans le coût. Comparez avec une configuration qui laisse chaque AZ fonctionner indépendamment, puis testez un travailleur dans chaque AZ depuis les chemins S3 et partenaire. Une estimation qui regroupe toute la sortie sur une seule passerelle peut compromettre l’objectif de reprise.

Une distribution CloudFront peut réduire le nombre de demandes publiques de prévisualisation vidéo qui atteignent l’origine. Analysez le volume de demandes, les octets servis, les accès au cache, la charge de l’origine et le forfait CloudFront choisi. Désignez clairement les responsables des transferts interrégionaux et du trafic privé entre AZ. Avant de regrouper un flux, déterminez s’il répond à un besoin de résilience, de latence ou de déplacement des données. Évaluez la nouvelle topologie par rapport au délai de livraison initial et au nouveau rapport de coûts.

:::exam-lens Repérer le saut facturé et la limite de panne requise
Utilisez des points de terminaison de passerelle pour le trafic S3 et DynamoDB admissible depuis le VPC. Comparez les coûts des points de terminaison d’interface aux besoins de NAT et de connectivité privée. Une passerelle NAT régionale simplifie la configuration des routes et facture les heures par AZ prise en charge. Vérifiez le chemin complet et sa disponibilité avant d’annoncer des économies globales.
:::

## Examinez la facture après le changement de routage

Avant le déploiement, sélectionnez deux périodes comparables pendant le rendu. Notez le nombre de travaux terminés, les octets lus depuis S3, les octets NAT et les octets envoyés aux API externes. Modifiez la route d’un sous-réseau de travailleurs, puis répétez la même charge. Vérifiez que le rôle peut toujours lire les ressources approuvées et écrire les résultats attendus. Un plus grand nombre de travaux terminés peut augmenter les frais de transfert totaux, même si le coût réseau par travail baisse.

Vérifiez l’accès au point de terminaison privé depuis une deuxième AZ. Pendant un exercice de panne, exécutez les mêmes tests de lecture et d’écriture avec un travailleur dans le sous-réseau de secours. En cas d’échec, examinez l’association de la table de routage et la politique du point de terminaison avant de déplacer le reste des charges. Après le changement, consultez les frais horaires et le trafic, puis calculez le montant mensuel attendu à partir de la demande observée. Si la facture montre encore du traitement NAT, identifiez les flux vers des API externes ou des dépôts de paquets qui suivent la route par défaut et comptabilisez-les séparément.
