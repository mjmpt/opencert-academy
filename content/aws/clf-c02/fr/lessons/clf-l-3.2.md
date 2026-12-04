---
id: clf-l-3.2
exam: clf-c02
lang: fr
title: "Infrastructure mondiale d'AWS : Régions, zones de disponibilité et emplacements périphériques"
summary: "Comment AWS est réparti dans le monde, comment choisir une Région, comment les zones de disponibilité assurent la haute disponibilité, et quand les emplacements périphériques, Local Zones, Wavelength ou Outposts sont pertinents."
---

## Scénario

Une banque en ligne allemande prépare un nouveau portail client sur AWS. L'équipe juridique indique que les données clients doivent rester dans l'Union européenne. Le conseil d'administration veut que le portail reste disponible si un centre de données subit un incendie ou une panne électrique. L'équipe marketing signale que les clients du Brésil, où la banque a une petite activité, attendent plusieurs secondes le chargement des images et des relevés. L'architecte doit rédiger trois décisions avant la revue de conception : quelle Région, combien de zones de disponibilité et comment accélérer les contenus pour les utilisateurs éloignés sans sortir les données de l'UE.

## Ce qu'il faut savoir

### Les Régions

Une **Région** est un lieu géographique où AWS dispose d'un ensemble de centres de données, par exemple Europe (Francfort), code `eu-central-1`. Chaque Région est conçue pour être isolée des autres, ce qui limite l'effet d'une panne. Les données que vous stockez dans une Région y restent, sauf si vous choisissez de les copier ou de les déplacer. La plupart des services sont régionaux : une instance EC2, une base RDS ou un VPC existe dans une seule Région.

### Comment choisir une Région

Les recommandations d'AWS retiennent quatre facteurs principaux. Examinez-les dans cet ordre :

1. **Conformité et résidence des données.** Les lois, les régulateurs ou les contrats peuvent imposer que les données restent dans un pays ou une zone. Ce filtre passe en premier, car il élimine des options.
2. **Latence.** Choisissez une Région proche de la plupart des utilisateurs.
3. **Disponibilité des services et des fonctions.** Les nouveaux services et fonctions n'arrivent pas dans toutes les Régions en même temps. Vérifiez que ce dont vous avez besoin y existe.
4. **Tarifs.** Le même service peut coûter des montants différents selon les Régions.

### Les zones de disponibilité

Une **zone de disponibilité (AZ)** est un ou plusieurs centres de données distincts, disposant d'une alimentation électrique, d'un réseau et d'une connectivité redondants, à l'intérieur d'une Région. Chaque Région compte plusieurs AZ. Elles sont physiquement séparées, souvent de plusieurs dizaines de kilomètres, si bien qu'un incendie, une inondation ou une coupure électrique dans l'une n'affecte pas les autres. Les AZ d'une Région sont reliées par un réseau à haut débit et à faible latence, ce qui permet à une application de fonctionner sur plusieurs AZ comme un seul système. Placer des copies d'une application dans **au moins deux AZ** est la méthode standard pour obtenir une haute disponibilité.

Les noms d'AZ, comme `eu-central-1a`, correspondent à des zones physiques différentes selon les comptes. AWS publie aussi des **identifiants d'AZ**, comme `euc1-az1`, qui sont identiques pour tout le monde.

### Emplacements périphériques et Amazon CloudFront

Les **emplacements périphériques** (edge locations) sont des sites AWS situés dans beaucoup plus de villes que de Régions. **Amazon CloudFront**, le réseau de diffusion de contenu (CDN), met en cache les images, les vidéos, les fichiers et les pages web sur ces emplacements, afin que les utilisateurs les obtiennent depuis un site proche. Les requêtes absentes du cache remontent vers l'**origine**, comme un bucket S3 ou un équilibreur de charge situé dans la Région de la banque. Le DNS Route 53 et AWS Global Accelerator utilisent également ce réseau périphérique.

### Infrastructure plus proche des utilisateurs ou sur site

| Option | Ce que c'est | Cas d'usage |
|---|---|---|
| **AWS Local Zones** | Calcul, stockage et autres services AWS placés dans une grande zone urbaine proche des utilisateurs | Latence de l'ordre de quelques millisecondes pour les médias, le jeu ou les applications temps réel dans cette ville |
| **AWS Wavelength** | Infrastructure AWS à l'intérieur des réseaux 5G des opérateurs télécoms | Latence ultra-faible pour les mobiles et les objets connectés |
| **AWS Outposts** | Baies ou serveurs gérés par AWS, installés dans votre propre centre de données | Charges de travail qui doivent rester sur site, tout en utilisant les API et services AWS |

### Schémas de haute disponibilité

| Schéma | Protège contre | Coût et effort |
|---|---|---|
| **Une seule AZ** | Rien au-delà de la panne d'une instance | Le plus faible ; acceptable pour les tests |
| **Multi-AZ** | La panne d'un centre de données ou d'une zone | Modéré ; la norme pour la production |
| **Multi-Région** | Un événement touchant toute une Région ; sert aussi les utilisateurs d'autres continents | Le plus élevé ; réplication des données et conception du basculement nécessaires |

## Comment cela fonctionne en pratique

L'architecte rédige l'enregistrement de décision d'infrastructure.

```text
Enregistrement de décision : infrastructure du portail client

Région :           eu-central-1 (Francfort)
  Raison :         résidence des données dans l'UE (juridique), proche de la plupart des clients,
                   tous les services requis disponibles
Disponibilité :    Multi-AZ, trois zones de disponibilité
  Niveau web :     groupe Auto Scaling sur eu-central-1a, 1b, 1c
  Base de données : Amazon RDS Multi-AZ, veille dans une seconde zone
Diffusion :        Amazon CloudFront devant le portail
  Mis en cache :   images, scripts, PDF publics
  Non mis en cache : données de compte (servies depuis Francfort, chiffrées)
Non retenu :       Multi-Région (coût, à réexaminer si le régulateur l'exige)
```

### Vérifier les zones de la Région

```text
aws ec2 describe-availability-zones --region eu-central-1 --query "AvailabilityZones[].[ZoneName,ZoneId]" --output table
```

Le tableau liste le nom et l'identifiant de chaque zone. L'architecte utilise les identifiants dans la conception, afin que les autres équipes puissent faire correspondre les mêmes zones physiques.

### Tester la conception face à la question du conseil

Si un centre de données d'une AZ tombe en panne, l'équilibreur de charge cesse d'envoyer du trafic vers les instances de cette zone, Auto Scaling lance des remplaçants dans les AZ restantes, et RDS bascule vers le réplica en veille. Les clients peuvent remarquer une courte pause pendant le basculement de la base, puis le portail continue de fonctionner.

### Corriger la lenteur des images au Brésil

CloudFront sert les images en cache depuis un emplacement périphérique en Amérique du Sud. La première requête d'une ville va vers Francfort ; les requêtes suivantes sont servies par l'emplacement périphérique. Les données clients ne sont pas mises en cache et restent dans l'UE, donc l'exigence légale est respectée pendant que le problème de lenteur disparaît.

## Pièges courants

- **Choisir une Région sur la latence avant la conformité.** Les règles de résidence des données passent en premier ; elles éliminent des options.
- **Confondre zones de disponibilité et emplacements périphériques.** Les AZ font tourner vos charges de travail dans une Région. Les emplacements périphériques mettent en cache les contenus et exécutent les services de périphérie.
- **Croire qu'une seule AZ suffit pour la production.** Une seule AZ constitue un point de défaillance unique au niveau du centre de données.
- **Supposer que chaque service existe dans chaque Région.** Vérifiez la disponibilité avant de vous engager.
- **Choisir Outposts pour une faible latence dans une ville.** Outposts installe AWS dans votre centre de données ; Local Zones installe AWS près d'une agglomération.

## Points clés de l'examen

- Décrire les Régions, les zones de disponibilité et les emplacements périphériques, et leurs relations.
- Choisir une Région en tenant compte de la conformité, de la latence, de la disponibilité des services et du prix.
- Expliquer comment plusieurs AZ assurent la haute disponibilité et quand le multi-Région se justifie.
- Savoir que CloudFront utilise les emplacements périphériques pour mettre les contenus en cache près des utilisateurs.
- Associer Local Zones, Wavelength et Outposts à leurs cas d'usage.

## Résumé

- Une Région est une zone géographique isolée qui comprend plusieurs zones de disponibilité.
- Les zones de disponibilité sont des groupes de centres de données distincts, avec leur propre alimentation et leur propre réseau, reliés par des réseaux rapides.
- Choisissez une Région d'abord selon la conformité, puis selon la latence, la disponibilité des services et le prix.
- Faites tourner la production sur au moins deux AZ ; utilisez le multi-Région contre les événements touchant une Région entière ou pour les utilisateurs du monde entier.
- Les emplacements périphériques de CloudFront mettent les contenus en cache près des utilisateurs ; Local Zones, Wavelength et Outposts rapprochent AWS des lieux où il est nécessaire.
