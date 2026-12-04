---
id: saa-l-2.2
exam: saa-c03
lang: fr
title: "Fondamentaux de la haute disponibilité : Régions, zones de disponibilité, Route 53 et suppression des points de défaillance uniques"
summary: "Concevez des architectures qui résistent aux pannes de composants et de zones de disponibilité grâce au multi-AZ, à l'équilibrage de charge, aux contrôles d'intégrité et au routage Route 53."
---

## Scénario

Un assureur régional exploite son portail de gestion des sinistres sur une seule instance EC2 avec une base de données MySQL locale dans une seule zone de disponibilité. Le mois dernier, la zone de disponibilité a subi une panne électrique et le portail est resté indisponible pendant cinq heures. L'entreprise fixe désormais un objectif de disponibilité de 99,95 % pour le portail et vous demande d'inventorier chaque point de défaillance unique et de les éliminer par conception, sans passer sur un deuxième cloud.

## Ce qu'il faut savoir

### Disponibilité et tolérance aux pannes

La **disponibilité** est la proportion du temps pendant laquelle un système fonctionne. Elle s'exprime souvent en pourcentage : 99,9 % autorise environ 8,8 heures d'indisponibilité par an, 99,95 % environ 4,4 heures et 99,99 % environ 53 minutes. La **haute disponibilité (HA)** signifie que le système continue de fonctionner, éventuellement avec une brève interruption, lorsqu'un composant tombe en panne. La **tolérance aux pannes** va plus loin : le système poursuit sans interruption et sans perte de données, généralement à un coût plus élevé. La **résilience** inclut la capacité à se remettre d'une panne et d'un sinistre. La disponibilité attendue d'un système composé d'éléments en série est le produit de leurs disponibilités, de sorte que chaque dépendance supplémentaire sur le chemin de requête l'abaisse. Les composants redondants en parallèle l'augmentent.

### Infrastructure mondiale d'AWS

Une **Région** est une zone géographique dotée de plusieurs **zones de disponibilité (AZ)** isolées. Une AZ correspond à un ou plusieurs centres de données disposant d'une alimentation électrique, d'un refroidissement et d'un réseau indépendants, reliés aux autres AZ de la Région par des liaisons à faible latence. La plupart des conceptions répartissent une charge sur au moins deux AZ d'une même Région, et entre Régions uniquement lorsque l'activité exige une reprise après sinistre régionale ou une latence mondiale réduite. Les **Local Zones** et **Wavelength Zones** étendent l'infrastructure vers des villes et des réseaux télécoms. Certains services sont zonaux (une instance EC2, un volume EBS, un sous-réseau, une passerelle NAT), certains sont régionaux par conception et s'étendent sur plusieurs AZ pour vous (S3, DynamoDB, SQS, Lambda, ELB), et d'autres sont mondiaux (IAM, Route 53, CloudFront).

### Points de défaillance uniques à rechercher

| Composant | Conception fragile | Conception résiliente |
|---|---|---|
| Calcul | Une instance | ASG sur 2 AZ ou plus derrière un équilibreur de charge |
| Base de données | Instance Mono-AZ | RDS Multi-AZ, Aurora avec réplicas, DynamoDB |
| Équilibreur de charge | Proxy unique autogéré | ELB (géré, multi-AZ) |
| Chemin sortant | Une passerelle NAT | Une passerelle NAT par AZ |
| DNS | Serveur DNS unique | Route 53 |
| Stockage | Stockage d'instance ou un volume EBS | S3, EFS (multi-AZ) ou données bloc répliquées |
| Connectivité | Un seul lien VPN ou Direct Connect | Deux liens, idéalement dans des emplacements distincts |
| Personnes et processus | Étapes de reprise manuelles | Procédures automatisées et testées |

### Elastic Load Balancing et contrôles d'intégrité

Un équilibreur de charge n'envoie du trafic qu'aux cibles saines dans les AZ activées. Si une AZ tombe en panne, l'équilibreur de charge cesse d'utiliser ses cibles et le groupe Auto Scaling lance des remplacements dans les AZ restantes. Assurez-vous que les AZ restantes disposent de la capacité suffisante pour absorber la charge : avec deux AZ, chacune doit pouvoir supporter 100 % du pic, ou utilisez trois AZ et exploitez chacune à environ 67 %. Les contrôles d'intégrité doivent tester les dépendances de manière légère : un contrôle qui interroge la base de données peut provoquer une panne en cascade si la base ralentit, tandis qu'un contrôle qui vérifie seulement que le processus tourne peut continuer à envoyer du trafic vers une instance défaillante. Choisissez avec soin.

### Amazon Route 53

Route 53 est un service DNS hautement disponible doté de contrôles d'intégrité. Politiques de routage :

| Politique | Comportement | Usage |
|---|---|---|
| Simple | Un enregistrement, une ou plusieurs valeurs | Ressource unique |
| Pondéré (Weighted) | Répartit le trafic par proportion | Migrations progressives, bleu/vert, tests A/B |
| Latence (Latency) | Route vers la Région offrant la latence la plus faible | Applications mondiales avec piles régionales |
| Basculement (Failover) | Actif-passif. Primaire tant qu'il est sain, sinon secondaire | Reprise après sinistre, site statique de secours |
| Géolocalisation (Geolocation) | Selon l'emplacement de l'utilisateur | Localisation de contenu, conformité |
| Géoproximité (Geoproximity) | Selon la distance, avec biais | Déplacement de charge entre Régions |
| Réponse à valeurs multiples (Multivalue answer) | Jusqu'à huit enregistrements sains | Distribution simple côté client |
| Basé sur l'IP (IP-based) | Selon le CIDR client | Routage par FAI ou réseau d'entreprise |

Les **contrôles d'intégrité** surveillent des points de terminaison, d'autres contrôles d'intégrité ou des alarmes CloudWatch. Les **enregistrements Alias** pointent vers des ressources AWS (ELB, CloudFront, site web S3, API Gateway) sans frais de requête et fonctionnent à l'apex de la zone. Un TTL bas accélère le basculement, car les résolveurs mettent en cache les réponses pendant la durée du TTL. Route 53 Application Recovery Controller ajoute des contrôles de routage et des vérifications de préparation pour les basculements complexes.

### Concevoir pour l'échec

Partez du principe que les composants tombent en panne. Utilisez des délais d'expiration, des nouvelles tentatives avec backoff exponentiel et gigue (jitter), des disjoncteurs (circuit breakers) et une dégradation gracieuse (servir du contenu en cache ou réduit). Appliquez la **stabilité statique** : un système qui continue de fonctionner sans avoir besoin d'appeler les API du plan de contrôle pendant une panne, par exemple en disposant déjà de la capacité en cours d'exécution dans chaque AZ plutôt que de dépendre du lancement de nouvelles instances en urgence. Entraînez-vous avec des game days et, lorsque c'est pertinent, avec AWS Fault Injection Service.

## Comment cela fonctionne en pratique

Refonte du portail de sinistres :

1. Créez deux sous-réseaux privés supplémentaires dans deux autres AZ et un modèle de lancement pour l'application.
2. Placez un ASG sur trois AZ (min 3, max 9), enregistré auprès d'un groupe cible ALB. Réglez le contrôle d'intégrité de l'équilibreur de charge sur un chemin léger `/health`.
3. Remplacez le MySQL local par RDS Multi-AZ (leçon suivante). Stockez les documents téléversés dans S3.
4. Créez une passerelle NAT dans chaque AZ et une table de routage par AZ pointant vers sa propre passerelle NAT.
5. Créez un enregistrement Alias dans Route 53 vers l'ALB. Créez un second jeu d'enregistrements pour un site statique de maintenance sur S3 en tant que secondaire de basculement, lié à un contrôle d'intégrité Route 53 sur l'ALB.
6. Organisez un game day : arrêtez toutes les instances dans une AZ et confirmez que le portail reste disponible et que l'ASG se rééquilibre.

Un contrôle d'intégrité de basculement Route 53 depuis la CLI :

```bash
aws route53 create-health-check --caller-reference portal-2026-11 \
  --health-check-config Type=HTTPS,FullyQualifiedDomainName=portal.example.com,ResourcePath=/health,RequestInterval=30,FailureThreshold=3
```

Estimation de la disponibilité : si la couche web (trois AZ) atteint 99,99 %, la couche base de données (Multi-AZ) 99,95 %, et qu'elles sont en série, la disponibilité combinée est d'environ 99,94 %. C'est pourquoi la couche base de données détermine ici le résultat.

## Pièges courants

- **Deux AZ dimensionnées à 60 % chacune.** Si l'une tombe en panne, l'autre doit absorber 120 %. Planifiez la capacité pour la perte d'une AZ.
- **Une dépendance partagée cachée sur le chemin des requêtes.** Une seule passerelle NAT, un seul serveur de licences ou un seul redirecteur DNS annule la redondance.
- **Des contrôles d'intégrité trop profonds ou trop superficiels.** Ajustez-les pour détecter les pannes réelles sans provoquer de cascades.
- **Un TTL DNS élevé sur les enregistrements de basculement.** Les clients conservent l'ancienne réponse pendant des minutes ou des heures.
- **Multi-Région par défaut.** Cela ajoute du coût et de la complexité. Utilisez-le lorsque les exigences l'imposent.
- **Ne jamais tester le basculement.** Les plans de reprise non testés échouent généralement.

## Points clés de l'examen

- Identifiez les points de défaillance uniques et proposez le remplacement géré et multi-AZ.
- Choisissez une politique de routage Route 53 adaptée aux besoins de basculement, latence, pondération ou géographiques.
- Arbitrez entre multi-AZ (disponibilité) et multi-Région (reprise après sinistre ou latence).
- Reliez les objectifs de disponibilité à l'architecture.
- Dimensionnez la capacité pour survivre à la perte d'une AZ.

## Résumé

- La disponibilité est la proportion de temps pendant laquelle un système fonctionne. Les dépendances en série l'abaissent, la redondance l'augmente.
- Les Régions contiennent des AZ isolées. Répartissez les couches sur au moins deux, de préférence trois.
- ELB avec des contrôles d'intégrité et un groupe Auto Scaling remplace automatiquement les cibles défaillantes.
- Route 53 fournit un routage avec basculement contrôlé, pondéré, par latence et géographique.
- Créez une passerelle NAT par AZ et supprimez les autres points de défaillance uniques cachés.
- Testez les pannes régulièrement.
