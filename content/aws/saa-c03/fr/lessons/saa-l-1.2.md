---
id: saa-l-1.2
exam: saa-c03
lang: fr
title: "Conception VPC sécurisée: sous-réseaux, groupes de sécurité, ACL réseau, NAT et points de terminaison"
summary: "Concevez des architectures VPC avec des sous-réseaux publics et privés, des groupes de sécurité, des ACL réseau, des passerelles NAT et des points de terminaison VPC."
---

## Scénario

Une jeune pousse du secteur de la santé exécute une application Web à trois niveaux: un site Web public, une couche applicative et une base de données PostgreSQL. Un test d'intrusion a révélé que le sous-réseau de la base de données dispose d'une route vers la passerelle Internet, que les serveurs applicatifs possèdent des adresses IP publiques et que les instances atteignent S3 via l'Internet public. Vous devez repenser le réseau afin que seul l'équilibreur de charge soit joignable depuis Internet et que le trafic vers les services AWS reste sur le réseau AWS.

## Ce qu'il faut savoir

### Composants de base d'un VPC

Un **VPC** est un réseau privé dans une Région doté d'une plage CIDR. Un **sous-réseau** réside dans une seule zone de disponibilité (AZ). Un sous-réseau est **public** lorsque sa table de routage possède une route vers une **passerelle Internet** et que les instances ont des adresses publiques. Un sous-réseau est **privé** lorsqu'il ne possède pas une telle route. Une **table de routage** décide où va le trafic pour chaque destination: `local` pour la plage du VPC, `0.0.0.0/0` vers la passerelle Internet ou vers une passerelle NAT, ainsi que des routes vers un appairage (peering), Transit Gateway ou un VPN. La route la plus spécifique l'emporte.

Un modèle courant comporte trois niveaux dans au moins deux AZ: des sous-réseaux publics pour les équilibreurs de charge et les passerelles NAT, des sous-réseaux applicatifs privés et des sous-réseaux de données privés sans aucune route vers Internet.

### Groupes de sécurité

Un groupe de sécurité est un pare-feu virtuel attaché à une interface réseau (donc à une instance, un équilibreur de charge, une base de données RDS ou une fonction Lambda dans un VPC). Propriétés à connaître:

- Il est **avec état (stateful)**: si la requête est autorisée en entrée, la réponse est autorisée en sortie quelles que soient les règles sortantes.
- Il ne comporte que des règles d'**autorisation**. Il n'existe aucune règle de refus.
- Configuration par défaut d'un nouveau groupe: aucune règle entrante, tout le trafic sortant autorisé.
- Les règles peuvent référencer un autre groupe de sécurité comme source. C'est la méthode privilégiée pour enchaîner les niveaux: le groupe de la base de données autorise le port 5432 depuis le groupe applicatif, et non depuis une plage IP.
- Toutes les règles sont évaluées ensemble, et les modifications s'appliquent immédiatement.

### ACL réseau

Une ACL réseau (NACL) est un filtre sans état (stateless) à la frontière du sous-réseau. Elle comporte des règles numérotées d'**autorisation et de refus** évaluées dans l'ordre, du plus petit numéro au plus grand, et la première correspondance l'emporte. Comme elle est sans état, le trafic de retour doit être explicitement autorisé, y compris les ports éphémères (1024 à 65535 pour de nombreux clients). L'ACL réseau par défaut autorise tout le trafic. Utilisez les NACL comme couche supplémentaire grossière, par exemple pour refuser une plage CIDR malveillante connue, et appuyez-vous sur les groupes de sécurité pour un contrôle fin.

| Caractéristique | Groupe de sécurité | ACL réseau |
|---|---|---|
| Niveau | Interface réseau (instance) | Sous-réseau |
| État | Avec état (stateful) | Sans état (stateless) |
| Règles | Autorisation uniquement | Autorisation et refus |
| Évaluation | Toutes les règles ensemble | Dans l'ordre numérique, première correspondance |
| S'applique à | Uniquement aux ressources auxquelles il est attaché | Toutes les ressources du sous-réseau |

### Passerelles NAT

Les instances dans des sous-réseaux privés ont parfois besoin d'un accès sortant vers Internet pour des correctifs ou des API. Une **passerelle NAT** dans un sous-réseau public leur permet d'initier des connexions sortantes tout en bloquant les connexions entrantes depuis Internet. C'est une ressource gérée, zonale, qui évolue automatiquement. Pour la résilience, créez-en une par AZ et routez chaque sous-réseau privé vers la passerelle NAT de sa propre AZ. Une passerelle NAT peut être publique (avec une adresse Elastic IP) ou privée (pour traduire entre réseaux privés). Pour IPv6, une **passerelle Internet de sortie uniquement** (egress-only internet gateway) fournit un accès sortant uniquement.

### Points de terminaison VPC

Un point de terminaison (endpoint) permet aux ressources d'un VPC d'atteindre un service AWS sans traverser Internet, une passerelle NAT ou un VPN.

- Les **points de terminaison de passerelle** (Gateway endpoints) prennent en charge Amazon S3 et DynamoDB. Ce sont des cibles dans les tables de routage, ils sont gratuits et vous pouvez les restreindre avec une politique de point de terminaison.
- Les **points de terminaison d'interface** (AWS PrivateLink) créent des interfaces réseau élastiques avec des adresses IP privées dans vos sous-réseaux pour de nombreux services ainsi que pour des services publiés par d'autres comptes ou fournisseurs. Ils engendrent des frais horaires et de transfert de données, et sont protégés par des groupes de sécurité.

Une politique de compartiment peut exiger que les requêtes arrivent via un point de terminaison précis grâce à la condition `aws:SourceVpce`, ce qui ferme l'accès depuis toute autre origine.

### Stratégie de segmentation

Placez uniquement ce qui doit être public dans les sous-réseaux publics, ce qui correspond normalement aux équilibreurs de charge, aux passerelles NAT et aux alternatives aux bastions. Privilégiez AWS Systems Manager Session Manager au SSH entrant, car il ne nécessite aucun port ouvert et journalise les sessions. Placez les bases de données dans des sous-réseaux sans aucune route vers Internet. Utilisez des VPC ou des comptes distincts pour la production et la hors-production.

## Comment cela fonctionne en pratique

Conception pour l'application de santé, deux AZ, VPC `10.0.0.0/16`:

| Niveau de sous-réseau | Plages CIDR | Route vers Internet |
|---|---|---|
| Public (ALB, NAT) | 10.0.0.0/24, 10.0.1.0/24 | Passerelle Internet |
| App (privé) | 10.0.10.0/24, 10.0.11.0/24 | Passerelle NAT dans la même AZ |
| Données (privé) | 10.0.20.0/24, 10.0.21.0/24 | Aucune |

Chaîne de groupes de sécurité:

1. `sg-alb`: entrant 443 depuis `0.0.0.0/0`.
2. `sg-app`: entrant 8080 depuis `sg-alb` uniquement.
3. `sg-db`: entrant 5432 depuis `sg-app` uniquement.

Créez un point de terminaison de passerelle pour S3 afin que les instances cessent d'utiliser la passerelle NAT pour S3:

```bash
aws ec2 create-vpc-endpoint \
  --vpc-id vpc-0abc1234 \
  --service-name com.amazonaws.eu-west-1.s3 \
  --route-table-ids rtb-0app1 rtb-0app2
```

Vérifiez ensuite dans la table de routage qu'une route par liste de préfixes vers `vpce-...` existe. Supprimez les adresses IP publiques de la couche applicative, supprimez la route Internet des sous-réseaux de données et testez l'application à nouveau. VPC Reachability Analyzer peut confirmer qu'aucun chemin depuis Internet vers la base de données n'existe.

## Pièges courants

- **Ouvrir la base de données à un CIDR plutôt qu'à un groupe de sécurité.** Les adresses IP changent, les références de groupe non.
- **Placer une passerelle NAT dans un sous-réseau privé.** Elle doit se trouver dans un sous-réseau public disposant d'une route vers la passerelle Internet.
- **Une seule passerelle NAT pour toutes les AZ.** Une panne d'AZ coupe alors l'accès sortant pour les autres. C'est moins cher mais plus fragile.
- **Oublier les ports éphémères dans une NACL.** Les règles sans état nécessitent des règles pour le trafic de retour.
- **Utiliser des points de terminaison d'interface pour S3 alors qu'un point de terminaison de passerelle suffit.** Le point de terminaison de passerelle est gratuit.
- **Adresses IP publiques sur les instances de couche privée.** Elles sont exposées dès qu'une route ou une règle change.

## Points clés de l'examen

- Choisissez entre sous-réseaux publics et privés, et déterminez où appartient chaque composant.
- Choisissez entre groupe de sécurité et NACL selon l'exigence (refuser une plage IP spécifique oriente vers une NACL).
- Choisissez une passerelle NAT pour l'accès sortant uniquement et des points de terminaison pour garder privé le trafic des services AWS.
- Choisissez des points de terminaison de passerelle pour S3 et DynamoDB, des points de terminaison d'interface pour les autres services et PrivateLink.
- Enchaînez les groupes de sécurité par référence entre les niveaux.

## Résumé

- Les sous-réseaux ne sont publics que lorsqu'ils sont routés vers une passerelle Internet. Les couches de données ne doivent avoir aucune route Internet.
- Les groupes de sécurité sont des listes d'autorisation avec état attachées aux interfaces. Les NACL sont des listes d'autorisation et de refus sans état sur les sous-réseaux.
- Les passerelles NAT offrent un accès sortant aux sous-réseaux privés, une par AZ pour la résilience.
- Les points de terminaison de passerelle (S3, DynamoDB) sont gratuits. Les points de terminaison d'interface utilisent PrivateLink.
- Référencez les groupes de sécurité les uns depuis les autres pour modéliser les niveaux.
- Utilisez Session Manager plutôt que des ports d'administration ouverts.
