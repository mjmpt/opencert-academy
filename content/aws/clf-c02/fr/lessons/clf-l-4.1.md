---
id: clf-l-4.1
exam: clf-c02
lang: fr
title: "Modèles de tarification AWS : On-Demand, Savings Plans, réservés, Spot et options dédiées"
summary: "Quelle option d'achat de calcul convient à quelle charge de travail, comment fonctionnent le paiement anticipé et le partage dans AWS Organizations, comment le transfert de données est facturé et comment les niveaux de stockage modifient le prix."
---

## Scénario

Une start-up d'analyse vidéo utilise quatre types de calcul, et sa facture a augmenté plus vite que son chiffre d'affaires. Une API web tourne toute l'année à charge stable. Un traitement par lots nocturne analyse des séquences, peut redémarrer en cas d'interruption et se termine quand il se termine. Une base de données sous licence a besoin d'un serveur physique, car la licence compte les sockets. Deux fois par an, l'entreprise organise une grande démonstration client et doit être certaine que la capacité existe dans une zone de disponibilité ce jour-là. Le responsable financier ouvre un ticket : « Pour chaque charge de travail, quelle est l'option la moins chère qui fonctionne encore, et à quoi nous engageons-nous ? »

## Ce qu'il faut savoir

### Options d'achat de calcul

| Option | Fonctionnement | Engagement | Convient pour |
|---|---|---|---|
| **Instances On-Demand** | Paiement à la seconde ou à l'heure pour ce qui s'exécute | Aucun | Charges courtes, imprévisibles ou nouvelles, tests |
| **Savings Plans** | Engagement sur un montant en dollars d'utilisation de calcul par heure, pour un ou trois ans, en échange d'un tarif plus bas | 1 ou 3 ans | Usage stable qui peut changer de type d'instance ou de service |
| **Instances réservées (RI)** | Engagement sur une configuration d'instance précise dans une Région ou une AZ pour un ou trois ans | 1 ou 3 ans | Usage stable d'un type d'instance connu ; proposées aussi pour RDS et d'autres services |
| **Instances Spot** | Utilisation de la capacité EC2 disponible avec une forte remise ; AWS peut la reprendre avec un préavis de deux minutes | Aucun | Tâches flexibles et tolérantes aux pannes : traitement par lots, builds CI, rendu, analyse |
| **Hôtes dédiés** | Un serveur physique entièrement réservé à votre usage, avec visibilité sur les sockets et les cœurs | On-Demand ou réservé | Licences par socket ou par cœur, conformité |
| **Instances dédiées** | Vos instances sur un matériel non partagé avec d'autres clients, sans contrôle au niveau de l'hôte | On-Demand ou réservé | Exigences d'isolation sans besoin de licence |
| **Réservations de capacité On-Demand** | Réservation de capacité dans une AZ précise pour la durée souhaitée, facturée au tarif On-Demand | Aucun ; annulable à tout moment | Capacité garantie pour des événements ou des plans de reprise |

### Savings Plans en détail

Il existe plusieurs types de Savings Plans. Deux comptent le plus pour cet examen :

- **Compute Savings Plans** s'appliquent à l'usage EC2 quelle que soit la famille d'instance, la taille, l'AZ, la Région ou le système d'exploitation, ainsi qu'à AWS Fargate et AWS Lambda. Ce sont les plus souples.
- **EC2 Instance Savings Plans** s'appliquent à une famille d'instances dans une Région, avec une remise plus élevée en échange d'une moindre souplesse.

Vous vous engagez sur une dépense par heure, par exemple 10 dollars de calcul par heure. Un usage jusqu'à ce montant bénéficie du tarif réduit ; un usage au-delà est facturé en On-Demand.

### Choix du paiement anticipé

Les Savings Plans et les instances réservées proposent un paiement **intégral à l'avance**, **partiel à l'avance** ou **sans paiement à l'avance**. Plus le paiement anticipé est élevé, plus la remise est importante. Les engagements sur trois ans offrent des remises plus fortes que ceux sur un an.

### Partage des remises dans AWS Organizations

Avec la facturation consolidée dans AWS Organizations, la remise des instances réservées et des Savings Plans achetés dans un compte peut s'appliquer à l'usage correspondant dans d'autres comptes de la même organisation. Le compte de gestion peut désactiver le partage pour certains comptes. Une équipe centrale peut ainsi acheter des engagements pour toute l'entreprise.

### Tarification du transfert de données

| Trafic | Facturation habituelle |
|---|---|
| **Entrant** depuis Internet vers AWS | Généralement gratuit |
| **Sortant** d'AWS vers Internet | Facturé au Go, avec un prix au Go plus bas pour les gros volumes |
| **Entre Régions** | Facturé au Go |
| **Entre zones de disponibilité** d'une même Région | Facturé pour de nombreux services |
| **Dans une même AZ** avec des adresses IP privées | Souvent gratuit |

Le transfert sortant est l'un des trois principaux postes de coût, avec le calcul et le stockage. Amazon CloudFront peut réduire le coût de diffusion du contenu aux utilisateurs.

### Tarification du stockage

Le stockage est facturé principalement au Go-mois. Les classes moins chères échangent un prix de stockage plus bas contre des frais de récupération, des durées minimales de stockage ou un accès plus lent. S3 Standard coûte plus cher par Go que S3 Glacier Deep Archive, mais ne facture pas de frais de récupération. Les types de volumes EBS diffèrent par leur prix selon leurs performances, et les IOPS provisionnées ajoutent un coût. Les requêtes, comme les appels S3 PUT et GET, sont également facturées.

## Comment cela fonctionne en pratique

Le responsable financier et l'architecte passent les charges de travail en revue.

```text
Workload                 Pattern                       Choice
Web API                  24x7, steady, may move to     Compute Savings Plan, 1 year,
                         containers next year          no upfront, sized to the baseline
Nightly batch            Interruptible, flexible       Spot Instances, several instance
                         start and finish              types, job checkpoints progress
Licensed database        Per-socket license            Dedicated Host
Demo days                Must have capacity in one AZ  On-Demand Capacity Reservation for
                         two days a year               the demo window, then cancel
Anything above baseline  Peaks, tests                  On-Demand
```

### Dimensionner le Savings Plan

L'architecte ouvre les recommandations Savings Plans dans la console Billing and Cost Management. Sur la base des 30 derniers jours, elle propose un engagement horaire et affiche l'économie estimée. L'équipe s'engage sur un montant légèrement inférieur à la base stable, afin que chaque dollar engagé soit utilisé, et laisse les pics fonctionner en On-Demand.

### Rendre Spot sûr

Le traitement par lots sauvegarde sa progression après chaque fichier vidéo. Si AWS reprend une instance Spot, le préavis de deux minutes permet au traitement de terminer le fichier en cours, et la prochaine instance reprend au dernier point de contrôle. Utiliser plusieurs types d'instances augmente la chance qu'une capacité disponible existe.

### Comparer la facture

```text
Monthly compute, planning units
                     Before (all On-Demand)   After
Web API                      100                 72   (Savings Plan)
Nightly batch                 60                 18   (Spot)
Licensed database             40                 40   (Dedicated Host, needed)
Demo capacity                  0                  3   (reservation, 2 days)
Total                        200                133
```

## Pièges courants

- **Exécuter des traitements par lots interruptibles en On-Demand.** Spot est conçu pour eux, avec une forte remise.
- **Placer une base de données de production qui ne peut pas s'arrêter sur Spot.** La capacité Spot peut être reprise avec deux minutes de préavis.
- **Acheter un engagement supérieur à l'usage stable.** Un engagement non utilisé reste payé ; dimensionnez-le sur la base.
- **Confondre hôtes dédiés et instances dédiées.** Seuls les hôtes dédiés donnent la visibilité sur les sockets et les cœurs pour les licences.
- **Croire qu'une réservation de capacité est une remise.** Elle garantit la capacité au tarif On-Demand ; combinez-la avec un Savings Plan pour obtenir une remise.

## Points clés de l'examen

- Choisir On-Demand, Savings Plans, instances réservées, Spot, hôtes dédiés, instances dédiées ou réservations de capacité pour une charge de travail décrite.
- Connaître les durées d'un et trois ans et les options de paiement anticipé.
- Expliquer comment les remises sont partagées entre les comptes dans AWS Organizations.
- Décrire les frais de transfert de données : entrant généralement gratuit, sortant et inter-Régions facturés.
- Comprendre que les classes de stockage échangent le prix du stockage contre le coût et la vitesse de récupération.

## Résumé

- On-Demand n'a aucun engagement ; les Savings Plans et les instances réservées échangent un engagement d'un ou trois ans contre des tarifs plus bas.
- Les Compute Savings Plans sont les plus souples et couvrent aussi Fargate et Lambda.
- Spot est le moins cher pour les travaux interruptibles ; AWS prévient deux minutes avant de le reprendre.
- Les hôtes dédiés prennent en charge les licences par socket ; les réservations de capacité garantissent la capacité dans une AZ.
- Les données entrantes sont généralement gratuites, les transferts sortants et inter-Régions sont facturés, et le prix du stockage varie selon la classe.
