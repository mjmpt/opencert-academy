---
id: clf-l-3.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.1]
lang: fr
title: "Modes de déploiement et d'exploitation sur AWS : console, CLI, SDK, CloudFormation et connectivité"
summary: "Comment les personnes et les programmes accèdent à AWS, pourquoi l'infrastructure as code remplace les clics ponctuels, les modèles de déploiement cloud, hybride et sur site, et les options pour relier un site à AWS."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/Welcome.html
    title: "What is CloudFormation? (AWS documentation)"
    checked: 2026-11-24
    expect: ["you create a template that describes all the aws resources that you want"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli-chap-welcome.html
    title: "What is the AWS CLI? (AWS documentation)"
    checked: 2026-11-24
    expect: ["command line"]
  - url: https://docs.aws.amazon.com/whitepapers/latest/aws-overview/types-of-cloud-computing.html
    title: "Types of cloud computing (Overview of Amazon Web Services whitepaper)"
    checked: 2026-11-24
    expect: ["hybrid deployment", "private cloud"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/Welcome.html
    title: "What is AWS Direct Connect? (AWS documentation)"
    checked: 2026-11-24
    expect: ["dedicated"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPC_VPN.html
    title: "What is AWS Site-to-Site VPN? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Site-to-Site VPN"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html
    title: "AWS::EC2::Subnet resource reference and IPv4 subnet sample"
    checked: 2026-12-23
    expect: ["subnet with an ipv4 cidr", "vpcid", "availabilityzone"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-vpc.html
    title: "AWS::EC2::VPC resource reference"
    checked: 2026-12-23
    expect: ["aws::ec2::vpc", "cidrblock"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html
    title: "AWS CLI command reference: cloudformation deploy"
    checked: 2026-12-23
    expect: ["change set", "--no-execute-changeset"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cloudshell/latest/userguide/working-with-aws-cloudshell.html
    title: "AWS CloudShell concepts (AWS documentation)"
    checked: 2026-12-24
    expect: ["Working in AWS Regions", "AWS_REGION", "persistent storage"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html
    title: "describe-instances (AWS CLI v2 command reference)"
    checked: 2026-12-24
    expect: ["--filters", "--query", "--region"]
  - url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/cfn-lint.html
    title: "Validate templates with cfn-lint (AWS documentation)"
    checked: 2026-12-24
    expect: ["resource provider schemas", "before you send a template"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Priorités du sprint : environnements reproductibles et connectivité des entrepôts
Une entreprise de logistique a construit son premier environnement AWS manuellement dans la console. Six mois plus tard, personne ne sait pourquoi un troisième subnet existe, et reconstruire l’environnement de test après une erreur a pris deux semaines. Les entrepôts ont également besoin d’une liaison privée stable vers le système d’inventaire AWS, car les coupures Internet perturbent la préparation des commandes aux heures de pointe. Les deux tickets exigent Infrastructure as Code avec AWS CloudFormation et un choix clair entre AWS Site-to-Site VPN et AWS Direct Connect.
:::

## Ce qu'il faut savoir

### Les modes d'accès à AWS

Toutes les façons de travailler avec AWS aboutissent au même endroit : des appels aux API AWS. Les outils diffèrent par leurs utilisateurs et par le degré de reproductibilité du résultat.

| Méthode | Ce que c'est | Idéal pour |
|---|---|---|
| **AWS Management Console** | Interface web dans un navigateur | Apprentissage, tâches ponctuelles, tableaux de bord, vérifications visuelles |
| **AWS Console Mobile Application** | Application pour téléphone | Consulter les alarmes et les ressources en déplacement |
| **AWS CLI** | Outil en ligne de commande pour Windows, macOS et Linux | Scripts et commandes reproductibles depuis un terminal |
| **AWS CloudShell** | Shell dans le navigateur, avec la CLI déjà connectée | Commandes rapides sans rien installer |
| **AWS SDK** | Bibliothèques pour Python, Java, JavaScript, .NET, Go et d'autres | Applications qui appellent AWS depuis du code |
| **Infrastructure as code** | Modèles ou code qui décrivent les ressources | Environnements reproductibles, versionnés |

### Opérations ponctuelles ou processus reproductibles

L'examen vous demande de les distinguer. Une tâche ponctuelle, comme consulter une facture ou vérifier une alarme, convient à la console. Tout ce que vous referez, comme construire un environnement ou appliquer un correctif sur 50 serveurs, doit être scripté ou décrit sous forme de code. Les processus reproductibles réduisent les erreurs humaines, rendent les changements vérifiables et permettent de reconstruire rapidement.

### L'infrastructure as code avec AWS CloudFormation

**AWS CloudFormation** vous permet de créer un **modèle**, en YAML ou en JSON, qui décrit les ressources AWS souhaitées. CloudFormation les crée sous forme de **pile**, dans le bon ordre, et détermine les dépendances. Mettre à jour le modèle et la pile modifie les ressources ; supprimer la pile les retire. Le même modèle construit à l'identique les environnements de test et de production, et les changements passent par une revue de code. Les **ensembles de modifications** (change sets) montrent ce qu'une mise à jour va changer avant de l'appliquer. Le **AWS Cloud Development Kit (AWS CDK)** permet aux développeurs d'écrire la même infrastructure dans un langage de programmation, et il produit des modèles CloudFormation.

### Modèles de déploiement

Le livre blanc de présentation d'AWS décrit trois modèles de déploiement dans le cloud :

| Modèle | Signification | Exemple |
|---|---|---|
| **Cloud** | Toutes les parties de l'application fonctionnent dans le cloud | Une nouvelle application de startup construite uniquement sur les services AWS |
| **Hybride** | Des ressources cloud reliées aux systèmes existants sur site | Entrepôts sur site, application d'inventaire sur AWS |
| **Sur site (cloud privé)** | Ressources dans votre propre centre de données, avec virtualisation et outils de gestion | Un cloud privé pour un régulateur qui interdit le cloud public |

L'hybride est le modèle le plus courant pour les entreprises établies, car peu d'entre elles migrent tout en même temps. Ne confondez pas ces modèles avec les modèles de service IaaS, PaaS et SaaS, qui décrivent la part de gestion assurée par le fournisseur.

### Options de connectivité

| Option | Ce que c'est | Quand la choisir |
|---|---|---|
| **AWS Site-to-Site VPN** | Tunnels IPsec chiffrés sur internet, entre votre réseau et AWS | Mise en place rapide, coût plus faible, performance dépendant d'internet |
| **AWS Direct Connect** | Une connexion réseau privée et dédiée entre votre site ou un centre de colocation et AWS | Bande passante et latence constantes, gros volumes de données, trafic hors de l'internet public |
| **AWS Client VPN** | Un VPN géré pour les utilisateurs individuels, sur ordinateurs portables | Personnel en télétravail qui a besoin des ressources privées |

De nombreuses entreprises combinent ces options : Direct Connect comme voie principale et Site-to-Site VPN comme secours. Direct Connect prend plus de temps à mettre en place, car il faut provisionner une connexion physique.

## Lire l’identité et un inventaire délimité dans AWS CloudShell

CloudShell s’ouvre depuis la console AWS avec les identifiants de la session connectée. Le rôle attendu est `TrainingReadOnly` dans le compte `111122223333`. Si l’identité ne correspond pas, arrêtez-vous au lieu d’essayer un autre rôle ou profil. Après confirmation seulement, l’inventaire explicite le filtre `Environment=training` et la Région `eu-west-1`. Un résultat vide pour production ou dans une autre Région ne justifie pas d’élargir le périmètre. Le résultat `stopped` ne signifie pas que les volumes EBS conservés sont gratuits.

```oca-lab
{
  "id": "clf-l-3-1-awscli-terminal",
  "type": "terminal",
  "title": "Inspecter un compte de formation en lecture seule dans AWS CloudShell",
  "prompt": "Vérifiez d’abord le compte et le rôle de formation. Ensuite seulement, consultez les instances marquées training dans eu-west-1. Arrêtez-vous si l’identité ne correspond pas.",
  "trademark": "Illustrative local AWS CLI fixture based on AWS documentation. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "promptText": "cloudshell$",
  "hostTitle": "Vérification en lecture seule dans AWS CloudShell",
  "envBadge": "Données AWS CLI simulées localement",
  "welcome": "Bac à sable de formation : compte attendu 111122223333 et rôle TrainingReadOnly. La fixture s’exécute localement et n’envoie aucune requête AWS.",
  "helpText": "La tâche 1 vérifie l’identité. La tâche 2 consulte l’inventaire et n’affiche son résultat simulé qu’après validation de la commande exacte et du périmètre. La commande portant le tag production est un contrôle négatif facultatif, pas une tâche obligatoire.",
  "commands": {
    "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]",
    "aws ec2 describe-instances --region eu-west-2 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json": "[]"
  },
  "tasks": [
    {
      "id": "identity",
      "prompt": "Tâche 1 : exécutez la requête d’identité exacte. Vérifiez le compte 111122223333 et la présence de assumed-role/TrainingReadOnly/ dans l’ARN. Arrêtez-vous si l’un des contrôles échoue.",
      "hint": "aws sts get-caller-identity --query '{Account:Account,Arn:Arn}' --output json",
      "accept": [
        "^aws sts get-caller-identity --query '\\{Account:Account,Arn:Arn\\}' --output json$"
      ],
      "output": "{\n  \"Account\": \"111122223333\",\n  \"Arn\": \"arn:aws:sts::111122223333:assumed-role/TrainingReadOnly/student\"\n}",
      "success": "L’identité correspond au compte de formation et au rôle en lecture seule. La tâche d’inventaire est maintenant disponible.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances",
          "why": "Exécutez et vérifiez l’identité STS avant de demander un inventaire EC2."
        },
        {
          "match": "^aws sts get-caller-identity",
          "why": "Conservez la requête exacte Account/Arn et la sortie JSON afin de vérifier les deux champs d’identité."
        }
      ]
    },
    {
      "id": "inventory",
      "prompt": "Tâche 2 : après confirmation de l’identité, listez uniquement les instances marquées training dans eu-west-1 et renvoyez les trois champs demandés.",
      "hint": "aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations[].Instances[].{InstanceId:InstanceId,State:State.Name,AZ:Placement.AvailabilityZone}' --output json",
      "accept": [
        "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=training' --query 'Reservations\\[\\]\\.Instances\\[\\]\\.\\{InstanceId:InstanceId,State:State\\.Name,AZ:Placement\\.AvailabilityZone\\}' --output json$"
      ],
      "output": "[\n  {\n    \"InstanceId\": \"i-0123456789abcdef0\",\n    \"State\": \"stopped\",\n    \"AZ\": \"eu-west-1a\"\n  }\n]",
      "success": "Cette lecture exactement délimitée renvoie une instance de formation arrêtée dans eu-west-1a. Les opérations describe lisent l’état ; elles ne démarrent ni ne modifient une instance.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-instances --region eu-west-2",
          "why": "Le ticket est limité à eu-west-1. La réponse vide de eu-west-2 est un contrôle négatif intentionnel, pas la fin de la tâche."
        },
        {
          "match": "^aws ec2 describe-instances --region eu-west-1 --filters 'Name=tag:Environment,Values=production'",
          "why": "Ce contrôle négatif facultatif du tag production renvoie une liste vide. Il ne remplace pas l’inventaire de formation."
        },
        {
          "match": "^aws ec2 describe-instances",
          "why": "Conservez la Région exacte, le filtre Environment=training, la requête à trois champs et la sortie JSON indiqués dans la tâche."
        }
      ]
    }
  ]
}
```

## Lab interactif : compléter un modèle YAML CloudFormation déclaratif

Le lab adapte l’exemple officiel de [subnet IPv4 CloudFormation](https://docs.aws.amazon.com/AWSCloudFormation/latest/TemplateReference/aws-resource-ec2-subnet.html#aws-resource-ec2-subnet--examples). Le ticket réseau exige un VPC `10.20.0.0/16`, un subnet `10.20.1.0/24` et `eu-west-1a`. `!Ref Vpc` doit pointer vers l’ID logique déclaré dans le même fichier. Le contrôle reste local : il ne déploie rien.

```oca-lab
{
  "id": "clf-l-3-1-cfn-yaml",
  "type": "code",
  "lang": "yaml",
  "file": "network.yaml",
  "title": "Compléter et valider un VPC et un subnet CloudFormation",
  "prompt": "Complétez network.yaml afin que Resources contienne une ressource Vpc et une ressource AppSubnetA. Le subnet doit utiliser Type AWS::EC2::Subnet, un bloc Properties, VpcId: !Ref Vpc, CidrBlock 10.20.1.0/24 et AvailabilityZone eu-west-1a. Ne remplacez pas des propriétés YAML par des commentaires.",
  "trademark": "Simulated AWS CloudFormation Infrastructure-as-Code exercise. Amazon Web Services and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with or endorsed by Amazon Web Services.",
  "starter": "AWSTemplateFormatVersion: \"2010-09-09\"\nDescription: Repeatable inventory network\nResources:\n  Vpc:\n    Type: AWS::EC2::VPC\n    Properties:\n      CidrBlock: 10.20.0.0/16\n  AppSubnetA:\n    Type: AWS::EC2::Subnet\n    Properties:\n      VpcId: TODO\n      CidrBlock: TODO\n      AvailabilityZone: TODO\n",
  "hint": "Dans Resources > AppSubnetA, gardez Type: AWS::EC2::Subnet et indentez Properties avec VpcId: !Ref Vpc, CidrBlock: 10.20.1.0/24 et AvailabilityZone: eu-west-1a.",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Remplacez chaque valeur de remplacement par une propriété YAML réelle dans le mapping concerné."
    }
  ],
  "tests": [
    {
      "name": "Déclare AppSubnetA comme subnet EC2 sous Resources",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*$",
      "okMsg": "AppSubnetA est un mapping de ressource réel avec le type requis.",
      "failMsg": "Placez AppSubnetA sous Resources et définissez Type sur AWS::EC2::Subnet."
    },
    {
      "name": "Déclare Vpc comme VPC EC2 avec le CIDR requis",
      "mustMatch": "^Resources:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*  Vpc:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::VPC[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*10\\.20\\.0\\.0/16[ \\t]*$",
      "okMsg": "La ressource Vpc déclarée a le type et le CIDR parent attendus.",
      "failMsg": "Sous Resources, déclarez Vpc comme AWS::EC2::VPC avec CidrBlock 10.20.0.0/16 avant de la référencer."
    },
    {
      "name": "Place les propriétés requises dans AppSubnetA.Properties",
      "mustMatch": "^  AppSubnetA:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Type:[ \\t]*AWS::EC2::Subnet[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*    Properties:[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      VpcId:[ \\t]*!Ref[ \\t]+Vpc[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      CidrBlock:[ \\t]*(?:10\\.20\\.1\\.0/24|\"10\\.20\\.1\\.0/24\"|'10\\.20\\.1\\.0/24')[ \\t]*\\n(?:[ \\t]*(?:#[^\\n]*)?\\n)*      AvailabilityZone:[ \\t]*(?:eu-west-1a|\"eu-west-1a\"|'eu-west-1a')[ \\t]*$",
      "okMsg": "Les trois valeurs se trouvent dans le mapping Properties du subnet.",
      "failMsg": "Gardez les trois valeurs indentées sous AppSubnetA > Properties, dans la structure demandée."
    },
    {
      "name": "Référence le VPC déclaré au lieu de copier un identifiant physique",
      "mustMatch": "^      VpcId:\\s*!Ref\\s+Vpc\\s*$",
      "okMsg": "!Ref relie le subnet à l’ID logique du VPC et déclare la dépendance.",
      "failMsg": "Utilisez VpcId: !Ref Vpc dans le mapping Properties réel."
    },
    {
      "name": "Utilise le CIDR demandé dans la plage du VPC",
      "mustMatch": "^      CidrBlock:\\s*[\\\"\\']?10\\.20\\.1\\.0/24[\\\"\\']?\\s*$",
      "okMsg": "10.20.1.0/24 appartient à la plage VPC 10.20.0.0/16.",
      "failMsg": "Définissez la propriété CidrBlock réelle sur 10.20.1.0/24."
    },
    {
      "name": "Place le subnet exemple dans eu-west-1a",
      "mustMatch": "^      AvailabilityZone:\\s*[\\\"\\']?eu-west-1a[\\\"\\']?\\s*$",
      "okMsg": "L’exemple est explicitement placé dans eu-west-1a.",
      "failMsg": "Définissez la propriété AvailabilityZone réelle sur eu-west-1a."
    }
  ]
}
```

## Validation locale et référence connue comme valide

Le guide officiel [cfn-lint](https://docs.aws.amazon.com/cli/latest/reference/cloudformation/deploy.html) décrit la validation contre les schémas CloudFormation et des règles supplémentaires. Ce contrôle local ne constitue pas un déploiement. La référence valide suivante peut produire un seul avis W3010 parce que cet exemple pédagogique fixe explicitement une AZ ; en production, une architecture indépendante d’une AZ peut être préférable.

```yaml
AWSTemplateFormatVersion: "2010-09-09"
Description: Repeatable inventory network
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Un document YAML valide peut encore être un template CloudFormation invalide. `VpcId` doit être imbriqué dans `AppSubnetA.Properties`, le `!Ref` doit nommer l’ID logique exact, et le CIDR du subnet doit appartenir à celui du VPC. Un commentaire ne remplace pas une propriété. Après validation locale, créez un change set dans le compte et la Région autorisés et examinez ajouts, remplacements et suppressions. `--no-execute-changeset` arrête la commande avant l’application des ressources.

```bash
aws cloudformation deploy --template-file network.yaml \
  --stack-name inventory-test --region eu-west-1 --no-execute-changeset
```

Une validation locale ne vérifie ni les permissions du compte, ni les quotas, ni la disponibilité réelle d’un service. Si le change set prévoit le remplacement d’un subnet utilisé, arrêtez-vous et planifiez une migration. En cas d’échec, lisez les stack events et réconciliez tout changement manuel avec le template afin que le prochain déploiement reproduise l’état voulu.

## Revue hebdomadaire du changement et preuve de portée

Le ticket `NET-204` revient chaque lundi avant la fenêtre de maintenance. L’opérateur ouvre le dépôt de modèles approuvé et vérifie le commit, le propriétaire du service, le compte `111122223333` et la Région `eu-west-1`. Dans CloudShell, le contrôle STS doit renvoyer ce compte et un ARN contenant `assumed-role/TrainingReadOnly/`. Si le compte ou le rôle diffère, il arrête la revue et demande au propriétaire du bac à sable de vérifier l’accès. Il ne cherche pas un profil plus permissif.

L’équipe valide ensuite `network.yaml` localement. `cfn-lint` ne contacte pas AWS ; l’avis W3010 est attendu parce que l’exemple pédagogique fixe `eu-west-1a`. Le changement approuvé ajoute `AppSubnetA` au stack `inventory-test` existant, qui contient déjà `Vpc`. La propriété `VpcId: !Ref Vpc` conserve la référence logique et CloudFormation détermine l’ordre de création. Le change set créé avec `--no-execute-changeset` doit montrer l’ajout de ce subnet, aucune modification du VPC et aucune suppression. S’il annonce un remplacement, une suppression, un autre compte ou une autre Région, le réviseur refuse le changement et corrige le périmètre avant l’application. Après l’exécution autorisée, l’équipe relit les événements du stack et vérifie que le subnet apparaît dans `eu-west-1a` avec le CIDR attendu. La création du subnet ne crée ni route publique ni accès Internet.

## Modèles de déploiement et connectivité hybride

Séparez les modèles de déploiement Cloud, Hybrid et On-premises/Private Cloud des modèles de service IaaS, PaaS et SaaS. Site-to-Site VPN utilise un tunnel IPsec chiffré sur Internet et convient souvent à une connexion rapide ou à un chemin de secours. Direct Connect exige une liaison physique dédiée, un point de remise et un délai de provisionnement ; ce n’est pas automatiquement chiffré. Client VPN relie les ordinateurs portables d’utilisateurs, pas un réseau d’entrepôt entier. Testez les routes aller-retour, le dernier kilomètre, les ports applicatifs et le basculement avant d’accepter la solution.

## Pièges courants

- **Construire la production à la main dans la console.** Cela fonctionne une fois, mais personne ne peut le reconstruire à l'identique. Utilisez CloudFormation pour tout ce dont vous aurez encore besoin.
- **Mélanger modèles de déploiement et modèles de service.** Cloud, hybride et sur site sont des modèles de déploiement. IaaS, PaaS et SaaS sont des modèles de service.
- **Croire que Direct Connect est chiffré par défaut.** C'est une liaison privée et dédiée ; les équipes ajoutent du chiffrement, par exemple un VPN par-dessus, lorsqu'elles en ont besoin.
- **Choisir Direct Connect alors que l'échéance est dans une semaine.** Il nécessite un circuit physique ; le VPN se déploie plus vite.
- **Oublier que la console, la CLI et les SDK utilisent les mêmes API.** Les permissions s'appliquent de la même façon quel que soit l'outil.

## Points clés de l'examen

- Choisir la console, la CLI, le SDK ou l'infrastructure as code pour une tâche décrite.
- Distinguer les opérations ponctuelles des processus reproductibles, et privilégier l'automatisation pour ces derniers.
- Identifier les modèles de déploiement cloud, hybride et sur site.
- Comparer Site-to-Site VPN, Direct Connect et Client VPN selon la rapidité de mise en place, la constance et le cas d'usage.
- Reconnaître les modèles et les piles CloudFormation comme le service AWS pour l'infrastructure as code.

## Résumé

- La console, la CLI, CloudShell et les SDK appellent tous les mêmes API AWS.
- Le travail reproductible relève de scripts ou de l'infrastructure as code, pas de clics manuels.
- CloudFormation construit des piles à partir de modèles ; supprimer la pile supprime les ressources.
- Cloud, hybride et sur site sont les trois modèles de déploiement ; l'hybride est courant chez les entreprises établies.
- Site-to-Site VPN est rapide et passe par l'internet ; Direct Connect est une liaison privée dédiée.

:::predict Avant de vérifier : un entrepôt doit se connecter en privé à AWS sous 48 heures et exige une bande passante dédiée hors Internet dans six mois. Quel chemin mettre en service cette semaine et lequel commander pour plus tard ?
Mettez en service AWS Site-to-Site VPN cette semaine : le tunnel IPsec sur Internet se déploie rapidement. Commandez AWS Direct Connect pour l’échéance à six mois, car il faut provisionner une liaison physique dédiée. Gardez le VPN comme chemin de secours.
:::
:::warning Pièges de déploiement et de connectivité
- Direct Connect est une liaison privée dédiée, mais le trafic n’est pas chiffré automatiquement. Ajoutez VPN ou MACsec si le chiffrement est requis.
- Cloud/Hybrid/On-premises sont des modèles de déploiement ; IaaS/PaaS/SaaS sont des modèles de service.
- Avant de supprimer une pile, vérifiez `DeletionPolicy` et les contraintes propres au service.
:::
:::exam-lens CLF-C02 Domaine 3 (clf-3.1), repères d’examen
La console convient aux vérifications visuelles ponctuelles, CLI/CloudShell aux tâches terminal, SDK au code applicatif et CloudFormation/CDK aux templates et stacks reproductibles avec change sets. Site-to-Site VPN est rapide sur IPsec, Direct Connect est une liaison dédiée à provisionner, et Client VPN sert les utilisateurs distants individuels.
:::
