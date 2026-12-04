---
id: clf-l-3.5
exam: clf-c02
lang: fr
title: "Réseau sur AWS : VPC, sous-réseaux, groupes de sécurité, ACL réseau et Route 53"
summary: "Comment un VPC est organisé, comment le trafic atteint les sous-réseaux publics et privés, la différence entre les groupes de sécurité avec état et les ACL réseau sans état, et comment le DNS et les services de périphérie orientent les utilisateurs."
---

## Scénario

Une entreprise SaaS migre son portail clients sur AWS. Les serveurs web doivent être accessibles depuis internet par l'intermédiaire d'un équilibreur de charge. La base de données ne doit jamais être accessible depuis internet. Les serveurs de base de données doivent tout de même télécharger les correctifs du système d'exploitation. L'équipe sécurité veut aussi bloquer une plage d'adresses IP hostile pour l'ensemble du sous-réseau web, après une attaque le mois dernier, et l'équipe produit veut que les clients accèdent au portail à l'adresse `portal.example.com`, avec un basculement automatique si le site principal est en panne. L'ingénieur réseau dessine la conception avant que le ticket de construction ne commence.

## Ce qu'il faut savoir

### Amazon VPC

Un **cloud privé virtuel (VPC)** est un réseau virtuel isolé logiquement dans une Région, avec une plage d'adresses IP que vous choisissez, par exemple `10.0.0.0/16`. À l'intérieur, vous créez des **sous-réseaux**, chacun avec une partie de la plage. **Chaque sous-réseau se trouve dans une seule zone de disponibilité**. Une conception hautement disponible utilise donc des sous-réseaux dans au moins deux AZ.

| Composant | Rôle |
|---|---|
| **Sous-réseau** | Une plage d'adresses IP dans une AZ, où vous placez les ressources |
| **Table de routage** | Règles qui décident où va le trafic d'un sous-réseau |
| **Passerelle internet** | Relie le VPC à internet dans les deux sens |
| **Passerelle NAT** | Permet aux instances des sous-réseaux privés d'ouvrir des connexions sortantes vers internet, tout en bloquant les connexions initiées depuis l'extérieur |
| **Point de terminaison VPC** | Connexion privée entre le VPC et des services AWS comme S3, sans passer par internet |

### Sous-réseaux publics et privés

- Un **sous-réseau public** possède une route vers une passerelle internet. Les équilibreurs de charge et les serveurs bastion y sont placés.
- Un **sous-réseau privé** n'a aucune route vers une passerelle internet. Les serveurs d'application et les bases de données y sont placés. S'ils ont besoin d'un accès sortant, par exemple pour télécharger des correctifs, leur table de routage envoie le trafic internet vers une passerelle NAT placée dans un sous-réseau public.

### Groupes de sécurité et ACL réseau

| | Groupe de sécurité | ACL réseau |
|---|---|---|
| S'applique à | Instance ou interface réseau | Sous-réseau |
| État | **Avec état** : le trafic de retour est autorisé automatiquement | **Sans état** : le trafic de retour nécessite sa propre règle |
| Règles | Règles d'autorisation uniquement | Règles d'autorisation et de refus |
| Évaluation | Toutes les règles évaluées ensemble | Règles évaluées dans l'ordre des numéros, la première correspondance l'emporte |
| Par défaut | Nouveau groupe : aucun entrant autorisé, tout le sortant autorisé | L'ACL par défaut autorise tout le trafic entrant et sortant |
| Usage typique | « La base accepte le port 5432 uniquement depuis le groupe de sécurité web » | « Refuser 203.0.113.0/24 pour tout le sous-réseau » |

Les groupes de sécurité sont le contrôle principal. Les ACL réseau ajoutent une couche à l'échelle du sous-réseau, par exemple pour refuser une plage d'adresses, ce que les groupes de sécurité ne peuvent pas faire, car ils n'ont pas de règles de refus.

### Relier des réseaux

- **Le peering VPC** relie deux VPC de manière privée. Le peering n'est pas transitif : si A est en peering avec B et B avec C, A ne peut pas atteindre C en passant par B.
- **AWS Transit Gateway** agit comme un concentrateur qui relie de nombreux VPC et des réseaux sur site.
- **AWS Site-to-Site VPN** et **AWS Direct Connect** relient un centre de données ou un bureau à AWS, comme vu dans la leçon sur le déploiement.
- **AWS PrivateLink** expose un service de façon privée à d'autres VPC.

### DNS et réseau de périphérie

- **Amazon Route 53** est un service DNS hautement disponible. Il enregistre les noms de domaine, répond aux requêtes DNS et exécute des **contrôles de santé**. Les politiques de routage incluent simple, pondéré, basé sur la latence, basculement et géolocalisation.
- **Amazon CloudFront** est le réseau de diffusion de contenu qui met les contenus en cache sur les emplacements périphériques.
- **AWS Global Accelerator** donne à votre application deux **adresses IP statiques** et envoie le trafic des utilisateurs sur le réseau mondial d'AWS jusqu'au point de terminaison sain le plus proche. Il aide les applications non HTTP et les utilisateurs qui ont besoin d'adresses IP fixes.

| Service | Fonctionne au niveau | Idéal pour |
|---|---|---|
| Route 53 | DNS | Noms, basculement selon la santé, routage par latence |
| CloudFront | Mise en cache HTTP en périphérie | Contenus web statiques et dynamiques proches des utilisateurs |
| Global Accelerator | Couche réseau, adresses IP anycast statiques | Basculement rapide entre Régions, applications TCP ou UDP |

## Comment cela fonctionne en pratique

L'ingénieur réseau documente la disposition.

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Subnet            AZ          CIDR          Route 0.0.0.0/0 to   Holds
public-a          eu-west-1a  10.0.0.0/24   internet gateway     ALB, NAT gateway
public-b          eu-west-1b  10.0.1.0/24   internet gateway     ALB
app-a             eu-west-1a  10.0.10.0/24  NAT gateway          web servers
app-b             eu-west-1b  10.0.11.0/24  NAT gateway          web servers
db-a              eu-west-1a  10.0.20.0/24  none                 database primary
db-b              eu-west-1b  10.0.21.0/24  none                 database standby

Security groups
  sg-alb   inbound 443 from 0.0.0.0/0
  sg-web   inbound 8080 from sg-alb only
  sg-db    inbound 5432 from sg-web only
Network ACL on public subnets
  rule 90  deny all from 203.0.113.0/24
  rule 100 allow all (default behavior kept)
```

### Pourquoi la base de données est protégée

Les sous-réseaux de la base n'ont aucune route vers internet, donc rien sur internet ne peut les atteindre. Même à l'intérieur du VPC, le groupe de sécurité de la base n'accepte le port 5432 que depuis les instances du groupe de sécurité web. Deux couches indépendantes la protègent. Les serveurs web des sous-réseaux d'application téléchargent leurs correctifs via la passerelle NAT, mais personne à l'extérieur ne peut ouvrir une connexion vers eux.

### Bloquer la plage hostile

Les groupes de sécurité ne peuvent pas refuser, l'ingénieur ajoute donc la règle 90 à l'ACL réseau des sous-réseaux publics. Comme les règles des ACL sont évaluées dans l'ordre, le refus en 90 s'applique avant l'autorisation en 100.

### DNS avec basculement

Dans Route 53, l'ingénieur crée un enregistrement de basculement pour `portal.example.com`. L'enregistrement principal pointe vers l'équilibreur de charge situé en eu-west-1, avec un contrôle de santé ; l'enregistrement secondaire pointe vers une page de maintenance statique située dans une autre Région. Si le contrôle de santé échoue, Route 53 répond avec l'enregistrement secondaire.

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

L'ingénieur exécute cette commande après la construction pour confirmer que seuls les sous-réseaux publics routent vers la passerelle internet.

## Pièges courants

- **Placer une base de données dans un sous-réseau public « par commodité ».** Utilisez des sous-réseaux privés et des références à des groupes de sécurité.
- **Attendre d'un groupe de sécurité qu'il refuse une plage IP.** Les groupes de sécurité autorisent uniquement ; utilisez une ACL réseau pour refuser.
- **Oublier le trafic de retour dans une ACL réseau.** Les ACL sont sans état ; autorisez la plage de ports éphémères pour les réponses.
- **Croire qu'une passerelle NAT permet à internet d'atteindre des instances privées.** Elle n'autorise que les connexions sortantes.
- **Supposer que le peering VPC est transitif.** Utilisez Transit Gateway pour les connexions en étoile entre de nombreux VPC.

## Points clés de l'examen

- Décrire un VPC, les sous-réseaux, les tables de routage, les passerelles internet et les passerelles NAT.
- Distinguer les groupes de sécurité (avec état, au niveau de l'instance, autorisation uniquement) des ACL réseau (sans état, au niveau du sous-réseau, autorisation et refus).
- Placer correctement les ressources dans des sous-réseaux publics ou privés.
- Savoir que Route 53 gère le DNS, l'enregistrement de noms de domaine et le routage selon la santé.
- Choisir CloudFront ou Global Accelerator pour la diffusion en périphérie et le routage mondial rapide.

## Résumé

- Un VPC est votre réseau isolé dans une Région ; chaque sous-réseau se trouve dans une seule zone de disponibilité.
- Les sous-réseaux publics routent vers une passerelle internet ; les sous-réseaux privés utilisent une passerelle NAT pour les accès sortants uniquement.
- Les groupes de sécurité sont des pare-feux avec état, qui n'autorisent que, placés sur les instances ; les ACL réseau sont des règles de sous-réseau sans état, qui peuvent refuser.
- Le peering VPC relie deux VPC ; Transit Gateway relie de nombreux réseaux par un concentrateur.
- Route 53 gère le DNS et le basculement ; CloudFront met en cache en périphérie ; Global Accelerator fournit des adresses IP statiques via le réseau AWS.
