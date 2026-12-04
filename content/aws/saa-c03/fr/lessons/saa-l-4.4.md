---
id: saa-l-4.4
exam: saa-c03
lang: fr
title: "Réseaux optimisés pour les coûts : passerelles NAT, points de terminaison VPC, transfert de données et CloudFront"
summary: "Comment le transfert de données et les services réseau génèrent des coûts AWS, et comment les réduire grâce aux points de terminaison VPC de passerelle et d'interface, à la conception des passerelles NAT, à la mise en cache CloudFront, au maintien du trafic dans une même AZ ou région et à la bonne connexion hybride."
---

## Scénario

Une entreprise d'analytique de données constate une ligne importante intitulée « EC2-Other » sur sa facture. Cost Explorer montre qu'il s'agit principalement du traitement des données par passerelle NAT et du transfert de données. Des sous-réseaux privés dans trois AZ envoient chaque jour des téraoctets de données vers S3 via des passerelles NAT, des serveurs dans une AZ communiquent intensivement avec une base de données dans une autre AZ, et les clients téléchargent des rapports directement depuis un compartiment S3 dans une seule région. L'architecte doit réduire les frais réseau sans exposer les instances privées à Internet.

## Ce qu'il faut savoir

### Où part le budget réseau

- Le **transfert de données sortant vers Internet** est facturé au Go, par paliers.
- Le **transfert de données inter-AZ** au sein d'une région est facturé dans les deux sens pour de nombreux services.
- Le **transfert interrégional** est facturé lorsque les données franchissent les limites d'une région.
- Une **passerelle NAT** facture un tarif horaire par passerelle plus des frais de **traitement de données par Go** pour tout le trafic qui la traverse.
- Les **points de terminaison VPC d'interface** (PrivateLink) facturent à l'heure par AZ plus par Go.
- Le **VPN** et **Direct Connect** comportent des frais de port ou de connexion plus des frais de transfert de données.
- Le transfert de données **entrant** vers AWS depuis Internet est généralement gratuit.

### Réduire les coûts

Les **points de terminaison VPC de passerelle** pour **Amazon S3** et **DynamoDB** acheminent le trafic des sous-réseaux privés directement vers ces services sans passerelle NAT et n'entraînent **aucun coût supplémentaire**. C'est souvent la plus grande source d'économies pour les charges privées manipulant beaucoup de données.

Les **points de terminaison d'interface** atteignent en privé de nombreux autres services AWS. Ils ont un coût, mais peuvent être moins chers que le traitement NAT pour de gros volumes tout en renforçant la sécurité.

**Conception des passerelles NAT** : une passerelle NAT par AZ évite les frais inter-AZ et offre une résilience par AZ ; faire passer toutes les AZ par une seule passerelle NAT économise les frais horaires mais ajoute des frais inter-AZ et un point de défaillance unique. Choisissez selon le volume de trafic et les exigences de disponibilité.

**Garder le trafic local** : placez les composants très bavards dans la même AZ lorsque la conception de disponibilité le permet, utilisez un équilibrage de charge tenant compte des AZ et évitez les appels interrégionaux sur les chemins critiques.

**Amazon CloudFront** met en cache le contenu dans des emplacements périphériques proches des utilisateurs. Le transfert de données des origines AWS vers CloudFront n'est pas facturé, et le tarif de transfert sortant de CloudFront est souvent inférieur à une diffusion directe depuis S3 ou EC2, tandis que la mise en cache réduit la charge de l'origine. Les **classes de prix CloudFront** limitent les emplacements périphériques utilisés afin de réduire les coûts.

La **compression** et les formats efficaces réduisent les octets transférés. **S3 Transfer Acceleration** accélère les téléversements mais ajoute un coût ; ne l'utilisez que lorsque c'est nécessaire.

**Connectivité hybride** : Site-to-Site VPN coûte peu au démarrage ; **Direct Connect** propose un tarif de transfert sortant par Go plus faible et des performances constantes pour les grands volumes réguliers.

### Comparaison

| Chemin | Comportement de coût | Alternative moins chère |
|---|---|---|
| EC2 privé vers S3 via passerelle NAT | Horaire NAT + traitement par Go | Point de terminaison de passerelle S3 (sans frais supplémentaires) |
| EC2 privé vers d'autres API AWS via NAT | NAT par Go | Points de terminaison d'interface pour fort volume |
| Application dans AZ-a vers BD dans AZ-b | Inter-AZ par Go dans les deux sens | Placement dans la même AZ pour le trafic en lecture si possible |
| Utilisateurs téléchargeant directement depuis S3 | Transfert de données sortant Internet | CloudFront devant S3 |
| Grand transfert régulier sur site via VPN | Tarifs de transfert Internet | Direct Connect |

### Identifier les frais

Utilisez **Cost Explorer** avec un regroupement par type d'utilisation (recherchez `NatGateway-Bytes`, `DataTransfer-Regional-Bytes`, `DataTransfer-Out-Bytes`), **VPC Flow Logs** pour identifier les sources et destinations génératrices de trafic, et le **Cost and Usage Report** pour les détails.

## Comment cela fonctionne en pratique

```text
1. Cost Explorer : regrouper "EC2-Other" par type d'utilisation
   -> NatGateway-Bytes 62 %, DataTransfer-Regional-Bytes 21 %
2. VPC Flow Logs + analyse : la plupart des octets NAT partent vers les listes de préfixes S3
3. Créer un point de terminaison de passerelle S3 ; ajouter les routes aux tables de routage privées
   -> Le traitement NAT chute fortement ; le trafic S3 n'est plus facturé via NAT
4. Conserver une passerelle NAT par AZ pour le reste du trafic Internet (résilience, sans inter-AZ)
5. Serveurs de reporting intensifs en lecture : déplacer le trafic de lecture vers un lecteur Aurora dans la même AZ
6. Téléchargements clients : distribution CloudFront avec origine S3 (origin access control),
   compression activée, classe de prix correspondant aux régions des clients
7. Revérifier les coûts après 30 jours
```

Création du point de terminaison de passerelle S3 avec la CLI :

```text
aws ec2 create-vpc-endpoint --vpc-id vpc-0abc --service-name com.amazonaws.eu-west-1.s3 \
  --vpc-endpoint-type Gateway --route-table-ids rtb-0a1 rtb-0b2 rtb-0c3
```

Les politiques de point de terminaison peuvent restreindre les compartiments accessibles, ce qui renforce également la sécurité.

### Concevoir pour les coûts dès le départ

Les coûts réseau sont plus faciles à éviter qu'à supprimer. Dans les nouvelles architectures, ajoutez par défaut des points de terminaison de passerelle pour S3 et DynamoDB, décidez tôt quel trafic doit traverser les AZ pour la résilience et lequel peut rester local, placez CloudFront devant les contenus publics et estimez le transfert de données dans l'AWS Pricing Calculator en parallèle du calcul et du stockage. Balisez les passerelles NAT et les points de terminaison par équipe pour rendre leurs coûts visibles.

### Équilibreurs de charge et adresses IP

Elastic Load Balancing facture à l'heure plus des unités de capacité selon le trafic, les connexions et les règles. Regrouper plusieurs petites applications derrière un seul Application Load Balancer avec des règles basées sur l'hôte ou le chemin peut coûter moins cher qu'un équilibreur de charge par application. Les adresses IPv4 publiques entraînent également des frais horaires, y compris les adresses IP Elastic associées ou inutilisées ; libérez donc celles qui ne servent pas et envisagez IPv6 lorsque les clients le prennent en charge.

### Réexaminer régulièrement les coûts réseau

Les frais réseau évoluent à mesure que les applications changent. Ajoutez une vérification mensuelle des principaux types d'utilisation de transfert de données dans Cost Explorer, et configurez une alerte AWS Budgets sur les coûts de passerelle NAT et de transfert de données afin de repérer rapidement toute hausse soudaine. Lorsqu'un nouveau service commence à envoyer d'importants volumes entre AZ, entre régions ou vers Internet, l'alerte déclenche une revue d'architecture avant que le coût ne devienne une habitude.

## Pièges courants

- **Envoyer le trafic S3 et DynamoDB via des passerelles NAT** au lieu de points de terminaison de passerelle gratuits.
- **Une seule passerelle NAT pour toutes les AZ**, ce qui crée des frais inter-AZ et un point de défaillance unique.
- **Ignorer le transfert inter-AZ** pour les services très bavards.
- **Servir de gros téléchargements directement depuis S3 ou EC2** plutôt que via CloudFront.
- **Ne pas utiliser les Flow Logs** pour trouver qui génère le trafic.

## Points clés de l'examen

- Identifiez les principaux facteurs de coût réseau : sortie Internet, inter-AZ, interrégional, traitement NAT.
- Utilisez des points de terminaison de passerelle pour S3 et DynamoDB et des points de terminaison d'interface pour les autres services.
- Concevez des passerelles NAT par AZ et gardez le trafic bavard local.
- Utilisez CloudFront et Direct Connect pour réduire les coûts de transfert lorsque c'est pertinent.

## Résumé

- Les passerelles NAT facturent par Go traité ; évitez d'y faire transiter le trafic S3 et DynamoDB.
- Les points de terminaison de passerelle pour S3 et DynamoDB n'entraînent aucun frais supplémentaire.
- Les transferts inter-AZ et interrégionaux s'accumulent ; gardez les chemins critiques locaux.
- CloudFront réduit les coûts de sortie et la charge de l'origine.
- Utilisez les types d'utilisation de Cost Explorer et les Flow Logs pour identifier le trafic.
