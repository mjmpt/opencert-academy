---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: fr
title: "Réseau sur AWS : VPC, sous-réseaux, groupes de sécurité, ACL réseau et Route 53"
summary: "Suivre un chemin réseau VPC, distinguer groupes de sécurité et ACL sans état, et vérifier DNS, routage public ou privé et services de périphérie à partir de faits mesurables."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Architecture VPC du portail SaaS
Une entreprise SaaS prépare son VPC de production dans `eu-west-1`. Les clients doivent atteindre `portal.example.com` avec un basculement DNS automatique. Une plage hostile (`203.0.113.0/24`) doit être bloquée à la limite du sous-réseau. Les serveurs web restent privés tout en téléchargeant les correctifs, et PostgreSQL ne doit jamais être exposé à Internet. Le plan ci-dessous place chaque contrôle au bon niveau et prévoit une vérification par chemin avant toute modification.
:::

## Suivre le trafic dans une architecture Amazon VPC

Un VPC couvre une Région et utilise une plage CIDR choisie, ici `10.30.0.0/16`. Chaque subnet se trouve dans une seule Availability Zone. Pour limiter le risque d’une panne de zone, le portail répartit les ressources entre deux AZ. Le flux ci-dessous distingue la résolution DNS, l’entrée publique, l’accès applicatif privé et la base isolée.

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Comment Route 53, IGW, ACL réseau, groupes de sécurité et NAT Gateway protègent une application à trois niveaux",
  "caption": "Route 53 résout le nom vers l’ALB public configuré. Le trafic public passe par l’Internet Gateway. Les Network ACL filtrent à la limite du sous-réseau et les Security Groups avec état contrôlent les accès de l’ALB vers l’application, puis vers la base. Les serveurs privés peuvent initier des connexions sortantes par NAT Gateway.",
  "trademark": "Original OpenCert Academy architectural diagram based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "nodes": [
    {
      "id": "r53",
      "role": "DNS mondial",
      "label": "Route 53 + IGW"
    },
    {
      "id": "pub",
      "role": "Sous-réseau public",
      "label": "NACL + ALB + NAT GW"
    },
    {
      "id": "app",
      "role": "Sous-réseau privé",
      "label": "Niveau application (SG autorise ALB)"
    },
    {
      "id": "db",
      "role": "Sous-réseau isolé",
      "label": "Niveau base (port 5432 uniquement)"
    }
  ],
  "edges": [
    {
      "from": "r53",
      "to": "pub",
      "label": "HTTPS 443"
    },
    {
      "from": "pub",
      "to": "app",
      "label": "SG-to-SG 8080"
    },
    {
      "from": "app",
      "to": "db",
      "label": "SG-to-SG 5432"
    }
  ],
  "steps": [
    {
      "label": "1. Résoudre portal.example.com avec basculement contrôlé (Route 53 + IGW)",
      "note": "Route 53 renvoie la réponse DNS de l’ALB configuré. Si la cible principale échoue au contrôle d’état configuré, le routage de basculement peut renvoyer l’enregistrement secondaire. Les clients atteignent l’ALB public par l’Internet Gateway (IGW).",
      "activeNodes": [
        "r53"
      ],
      "states": {
        "r53": "Contrôle de santé = sain"
      },
      "badge": "La table de routage des sous-réseaux publics envoie 0.0.0.0/0 -> IGW"
    },
    {
      "label": "2. Refuser explicitement un CIDR hostile à la limite du sous-réseau (Network ACL)",
      "note": "Les Security Groups n’acceptent que des règles Allow. Ajoutez donc la règle 90 (Deny 203.0.113.0/24) avant la règle 100 (Allow all) dans les ACL sans état des sous-réseaux publics de l’ALB et de NAT Gateway.",
      "activeNodes": [
        "r53",
        "pub"
      ],
      "activeEdge": "r53->pub",
      "states": {
        "pub": "La règle 90 bloque la source"
      },
      "badge": "Les NACL sont sans état, numérotées, attachées aux sous-réseaux et acceptent Deny"
    },
    {
      "label": "3. Relier les Security Groups avec état et acheminer les correctifs via NAT Gateway",
      "note": "Le sous-réseau privé de l’application n’a pas de route directe vers l’IGW. Sa route 0.0.0.0/0 pointe vers NAT Gateway pour permettre les connexions sortantes, par exemple pour télécharger les correctifs. NAT Gateway ne filtre pas selon l’usage du trafic. sg-web autorise le port entrant 8080 uniquement depuis sg-alb.",
      "activeNodes": [
        "pub",
        "app"
      ],
      "activeEdge": "pub->app",
      "states": {
        "app": "Sortie uniquement via NAT GW"
      },
      "badge": "Les Security Groups sont avec état (retour autorisé automatiquement)"
    },
    {
      "label": "4. Isoler la base de données dans des sous-réseaux privés",
      "note": "Les sous-réseaux de base n’ont aucune route Internet ; sg-db accepte le port 5432 uniquement depuis sg-web. Utilisez des VPC Endpoints si les sous-réseaux privés doivent accéder à S3 ou DynamoDB sans passer par Internet.",
      "activeNodes": [
        "app",
        "db"
      ],
      "activeEdge": "app->db",
      "states": {
        "db": "Aucune route Internet"
      },
      "badge": "Défense en profondeur : routage privé et Security Groups liés"
    }
  ]
}
```

La flèche d’entrée ne signifie pas que chaque service est public. L’Internet Gateway est une attache au VPC ; une route de subnet et une adresse publique adaptée sont aussi nécessaires. Le NAT Gateway sert aux connexions initiées depuis un subnet privé, par exemple pour télécharger des paquets. Il ne rend pas les serveurs privés accessibles aux connexions entrantes depuis Internet.

## Security Groups et Network ACL : deux contrôles différents

| Propriété | Security Group | Network ACL (NACL) |
|---|---|---|
| **Association** | Instance ou interface réseau (ENI) | Subnet |
| **État** | Avec état : le trafic de réponse d’une connexion autorisée est suivi automatiquement | Sans état : les règles entrantes et sortantes doivent permettre les deux sens |
| **Règles** | Allow seulement ; aucun refus explicite d’une adresse | Allow et Deny |
| **Ordre** | Toutes les règles applicables sont combinées | Numéros croissants, première correspondance gagnante |
| **Usage ici** | sg-web accepte 8080 de sg-alb ; sg-db accepte 5432 de sg-web | La règle 90 bloque `203.0.113.0/24` avant l’Allow 100 |

Le groupe de sécurité de la base doit rester la protection principale : il réduit les sources pouvant atteindre PostgreSQL. Une NACL ajoute un filtre au niveau du subnet, utile pour refuser une plage entière. Une règle de refus NACL ne remplace pas un groupe de sécurité de base trop large. Les NACL sont sans état : si une règle entrante autorise une requête mais que la règle sortante bloque le port éphémère de retour, le client verra toujours un délai d’expiration.

## VPC, DNS et services de périphérie

| Service | Portée | Rôle pratique |
|---|---|---|
| **VPC Peering** | Liaison privée entre deux VPC | Connexion non transitive : A-B et B-C ne relient pas A-C |
| **AWS Transit Gateway** | Concentrateur régional | Relie de nombreux VPC et réseaux sur site sans maillage complet |
| **VPC Endpoints / AWS PrivateLink** | Réseau privé AWS | Accès privé à S3, DynamoDB ou à un service partenaire sans IGW ni NAT Gateway |
| **Amazon Route 53** | DNS mondial | Enregistrements DNS, stratégies de routage et contrôles de santé |
| **Amazon CloudFront** | Cache HTTP/HTTPS en périphérie | Rapproche le contenu web des utilisateurs |
| **AWS Global Accelerator** | Couche réseau TCP/UDP | Deux adresses IP statiques anycast et acheminement sur le réseau AWS |

Pour le portail, Route 53 répond au nom public et peut sélectionner un enregistrement de basculement en fonction d’un contrôle configuré. CloudFront convient si l’objectif est de mettre du contenu HTTP en cache près des utilisateurs. Global Accelerator répond à un besoin d’adresses IP fixes et d’acheminement TCP/UDP sur le réseau AWS ; il ne remplace pas une configuration DNS ou une règle de pare-feu.

## Vérifier le chemin complet avant de changer une règle

Cette lecture ciblée confirme l’identité, le CIDR principal et l’état d’un seul VPC dans la Région attendue. Elle est en lecture seule et ne prouve pas qu’une route, une ACL ou une application est correctement configurée.

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

Un VPC `available` peut encore contenir une base injoignable. Pour un délai d’attente, consignez d’abord l’heure et la source du test, puis vérifiez que `portal.example.com` se résout vers la cible voulue. Inspectez ensuite la table de routage associée au subnet de l’ALB, son chemin vers l’Internet Gateway, et les associations de subnet. Pour le chemin vers l’application, confirmez que le port 8080 est permis depuis le groupe de l’ALB. Pour le chemin vers PostgreSQL, contrôlez le port 5432 depuis sg-web, les règles NACL dans les deux sens et l’état du listener de la base.

Un test TCP réussi prouve uniquement que la connexion a pu être établie depuis cet emplacement. Il ne prouve ni l’authentification applicative ni le succès d’une requête SQL. Si le DNS renvoie une mauvaise adresse, élargir une règle réseau ne corrige pas la cause. Si le SYN atteint la cible mais qu’aucune réponse ne revient, vérifiez l’ACL sortante et les ports éphémères. Faites un seul changement approuvé à la fois, répétez le même test depuis le même client et gardez les associations et numéros de règles précédents pour le retour arrière.

Pour le ticket, joignez l’ID du VPC, les IDs des route tables et security groups concernés, la source et la destination, le port, l’AZ et les numéros NACL. Définissez une condition d’arrêt, par exemple aucun handshake réussi après cinq minutes de test. N’utilisez pas `0.0.0.0/0` comme dépannage pour PostgreSQL. Une ouverture globale peut masquer une erreur de route tout en exposant la base à des sources non prévues. Après correction, répétez le contrôle depuis un second subnet afin d’éviter de confondre une réparation limitée à une AZ avec une disponibilité complète.

:::predict Avant de vérifier : l’équipe sécurité doit bloquer explicitement tous les paquets entrants de `203.0.113.0/24` sur un subnet public entier. Faut-il ajouter Deny au Security Group ou à la Network ACL ?
À la Network ACL. Les Security Groups n’acceptent que des règles Allow. Les NACL sont appliquées au subnet et évaluent les règles numérotées par ordre croissant ; la règle 90 doit donc précéder l’autorisation 100.
:::

:::warning Pièges d’examen sur VPC et réseau de périphérie
- Une NAT Gateway autorise les connexions initiées depuis un subnet privé, pas les connexions Internet entrantes vers les instances privées.
- Une NACL est sans état. Vérifiez les règles de retour, y compris les ports éphémères nécessaires.
- CloudFront met en cache du contenu HTTP ; Global Accelerator fournit deux adresses IP statiques et achemine TCP/UDP sur le réseau AWS.
- Le peering VPC n’est pas transitif ; utilisez Transit Gateway si le besoin est un concentrateur entre plusieurs réseaux.
:::

:::exam-lens CLF-C02 Domaine 3 (clf-3.5)
Sachez qu’un VPC s’étend sur une Région et qu’un subnet appartient à une AZ. Distinguez Internet Gateway, NAT Gateway et VPC Endpoint. Retenez les Security Groups avec état au niveau de l’instance, Allow uniquement, face aux NACL sans état au niveau du subnet, avec Allow et Deny numérotés. Séparez Route 53 (DNS et contrôles de santé), CloudFront (cache HTTP), Global Accelerator (IP statiques et TCP/UDP), VPC Peering non transitif et Transit Gateway.
:::
