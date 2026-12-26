---
id: clf-l-3.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.2]
lang: fr
title: "Infrastructure mondiale d'AWS : Régions, zones de disponibilité et emplacements périphériques"
summary: "Comment AWS est réparti dans le monde, comment choisir une Région, comment les zones de disponibilité assurent la haute disponibilité, et quand les emplacements périphériques, Local Zones, Wavelength ou Outposts sont pertinents."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-regions-availability-zones.html
    title: "Regions and Zones (Amazon EC2 User Guide)"
    checked: 2026-11-24
    expect: ["Availability Zones", "Local Zones", "Wavelength"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/aws-regions.html
    title: "AWS Regions (AWS documentation)"
    checked: 2026-11-24
    expect: ["Region"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront? (AWS documentation)"
    checked: 2026-11-24
    expect: ["edge locations"]
  - url: https://docs.aws.amazon.com/global-infrastructure/latest/regions/az-ids.html
    title: "AZ IDs (AWS Regions and Availability Zones documentation)"
    checked: 2026-12-24
    expect: ["accounts created before November 2025", "All other Regions use a uniform mapping", "use1-az1"]
  - url: https://docs.aws.amazon.com/local-zones/latest/ug/how-local-zones-work.html
    title: "How AWS Local Zones work (AWS documentation)"
    checked: 2026-12-24
    expect: ["extension of an AWS Region in geographic proximity to your users", "Local Zones"]
  - url: https://docs.aws.amazon.com/outposts/latest/userguide/what-is-outposts.html
    title: "What is AWS Outposts? (AWS documentation)"
    checked: 2026-12-24
    expect: ["on premises", "Availability Zone"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Décision d’infrastructure d’une banque en ligne allemande
Une banque numérique allemande déploie son portail client sur AWS. Les données clients doivent rester dans l’Union européenne, le portail doit résister sans intervention manuelle à une panne importante et les clients au Brésil doivent charger plus vite les images publiques. Le choix de la Région, de la conception Multi-AZ et de la distribution en périphérie doit répondre à ces trois exigences sans déplacer les données hors de l’UE.
:::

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

Dans les Régions à mappage historique indépendant, les comptes créés avant novembre 2025 peuvent associer un nom comme `us-east-1a` à une zone physique différente selon le compte. Dans ces mêmes Régions, les comptes créés à partir de novembre 2025 reçoivent le même mappage ; toutes les autres Régions utilisent un mappage uniforme. L’AZ ID stable, par exemple `use1-az1`, désigne la même zone physique entre comptes. `eu-central-1a` ne prouve donc pas que la Région bancaire utilise un mappage indépendant.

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

## Transformer une demande de localisation en éléments de preuve

Commencez par la contrainte de résidence des données : demandez au propriétaire juridique d’approuver les Régions candidates. Vérifiez ensuite que chaque Région dispose des familles EC2, bases de données, services de sécurité et fonctions nécessaires. Comparez la latence mesurée depuis les populations réelles uniquement parmi les Régions admissibles. Le prix vient en dernier et ne peut pas écarter une règle de résidence. Notez le code exact, par exemple `eu-central-1`, et contrôlez aussi la destination des sauvegardes, journaux et réplicas inter-Région.

Les AZ fournissent une possibilité de conception, pas une haute disponibilité automatique. Une application doit fonctionner sur des capacités indépendantes dans plusieurs zones, sa couche de données doit supporter le mode de panne prévu et les health checks doivent retirer une cible indisponible. Une instance unique dans un subnet reste une dépendance d’une seule AZ. Multi-AZ pour la base et Auto Scaling pour EC2 répondent à des couches différentes et exigent un test de reprise.

Pour le portail, CloudFront peut mettre en cache des images publiques près des utilisateurs brésiliens tandis que l’origine reste dans une Région approuvée. Ne copiez pas des dossiers sensibles dans un cache périphérique pour accélérer une page. Si un traitement doit s’exécuter près d’une ville, examinez Local Zones et la disponibilité des services. Pour une application mobile qui exige une très faible latence au sein du réseau 5G d’un opérateur, Wavelength peut convenir. Outposts vise les charges qui nécessitent du matériel AWS géré dans les locaux du client.

## Utiliser les AZ IDs lorsque plusieurs comptes doivent partager une zone physique

Le nom `us-east-1a` peut désigner des zones physiques différentes entre comptes uniquement dans les Régions à mappage historique indépendant et selon la date de création du compte. Dans ces Régions, les comptes créés avant novembre 2025 peuvent avoir un mappage différent ; les comptes créés à partir de novembre 2025 reçoivent le même mappage. Toutes les autres Régions utilisent un mappage uniforme. L’exemple bancaire `eu-central-1a` ne prouve donc pas que cette Région utilise un mappage par compte. Pour garantir une même zone physique entre comptes, consignez l’AZ ID stable, par exemple `use1-az1`, plutôt que de déduire la zone à partir de la lettre.

```bash
aws ec2 describe-availability-zones \
  --region eu-central-1 \
  --query "AvailabilityZones[].[ZoneName,ZoneId]" \
  --output table
```

La décision d’architecture doit enregistrer la frontière de résidence approuvée, la disponibilité des services, la latence mesurée, le placement AZ et le résultat du test de reprise. Si une panne de zone survient, vérifiez que l’application reste joignable et que la couche de données accepte les écritures. Pour un lien de site, testez le chemin de secours et le trafic applicatif dans les deux sens.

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

:::predict Avant de vérifier : un hôpital doit garder la télémétrie patient sensible physiquement dans son propre bâtiment tout en provisionnant EC2 et EBS avec les API AWS standard. Une jeune entreprise télécom demande une latence très faible dans le réseau 5G d’un opérateur. Quelles extensions d’infrastructure répondent aux deux besoins ?
AWS Outposts fournit du matériel AWS géré dans le centre de données de l’hôpital. AWS Wavelength place calcul et stockage dans les réseaux 5G des opérateurs.
:::
:::warning Pièges sur l’infrastructure mondiale
- Vérifiez d’abord conformité et résidence des données, avant le prix d’une Région.
- Les workloads s’exécutent dans les AZ d’une Région ; les Edge Locations mettent en cache et accélèrent le trafic via CloudFront, Route 53 et Global Accelerator.
- Local Zones désigne les grandes agglomérations, Wavelength le réseau périphérique 5G et Outposts les racks dans le centre du client.
:::
:::exam-lens CLF-C02 Domaine 3 (clf-3.2), repères d’examen
Ordre de sélection d’une Région : conformité/résidence, latence, disponibilité des services, prix. Multi-AZ est un modèle standard de haute disponibilité dans une Région. CloudFront utilise des Edge Locations ; Local Zones rapprochent le calcul des métropoles ; Wavelength vise le réseau 5G ; Outposts installe des racks AWS dans le centre du client.
:::
