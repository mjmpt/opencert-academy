---
id: clf-l-3.1
exam: clf-c02
lang: fr
title: "Modes de déploiement et d'exploitation sur AWS : console, CLI, SDK, CloudFormation et connectivité"
summary: "Comment les personnes et les programmes accèdent à AWS, pourquoi l'infrastructure as code remplace les clics ponctuels, les modèles de déploiement cloud, hybride et sur site, et les options pour relier un site à AWS."
---

## Scénario

Une entreprise de logistique a construit son premier environnement AWS en cliquant dans la console. Six mois plus tard, personne ne sait pourquoi un troisième sous-réseau existe, et reconstruire l'environnement de test après une erreur a pris deux semaines. Les entrepôts ont aussi besoin d'une liaison privée et stable vers AWS pour le système d'inventaire, qui passe aujourd'hui par l'internet public et coupe aux heures de forte activité. Le responsable de l'équipe reçoit deux tickets dans le même sprint : « Rendre les environnements reproductibles » et « Décider comment les entrepôts se connectent à AWS ».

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

## Comment cela fonctionne en pratique

Le responsable de l'équipe répond au premier ticket par un modèle CloudFormation pour le réseau. Une version raccourcie :

```text
AWSTemplateFormatVersion: "2010-09-09"
Description: Test network for the inventory app
Parameters:
  EnvName:
    Type: String
Resources:
  Vpc:
    Type: AWS::EC2::VPC
    Properties:
      CidrBlock: 10.20.0.0/16
      Tags:
        - Key: env
          Value: !Ref EnvName
  AppSubnetA:
    Type: AWS::EC2::Subnet
    Properties:
      VpcId: !Ref Vpc
      CidrBlock: 10.20.1.0/24
      AvailabilityZone: eu-west-1a
```

Chaque sous-réseau existe désormais pour une raison écrite noir sur blanc. Le déployer se fait en une seule commande :

```text
aws cloudformation deploy --template-file network.yaml --stack-name inventory-test --parameter-overrides EnvName=test
```

La même commande, avec un autre nom de pile et un autre paramètre, construit un second environnement identique. La reconstruction de deux semaines devient une affaire de quelques minutes.

### Choisir la connexion des entrepôts

```text
Exigence                            VPN     Direct Connect
En service en deux semaines         oui     non (délai de livraison du circuit)
Latence stable aux heures de pointe non     oui
Trafic hors de l'internet public    non     oui
Coût                                plus bas plus élevé
```

La décision : commencer dès maintenant par Site-to-Site VPN pour que les entrepôts progressent immédiatement, commander Direct Connect pour l'entrepôt principal, et garder le VPN comme secours une fois le circuit en service.

### Garder les opérations reproductibles

L'équipe sort aussi les tâches courantes de la console. Les correctifs sont appliqués depuis AWS Systems Manager selon un calendrier, et le journal des changements est l'historique des modèles dans git.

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
