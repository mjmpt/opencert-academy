---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: fr
title: Modèles de circuit ExpressRoute, dimensionnement et résilience
summary: Associer un besoin de connectivité privée à un modèle ExpressRoute, à un niveau de circuit et à une conception résiliente.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scénario
Un hôpital régional migre ses systèmes de planification des soins des patients vers Azure. L’équipe réseau a besoin d’une connectivité privée prévisible depuis deux centres de données, d’un accès à Azure dans une autre région géopolitique pour la reprise après sinistre, ainsi que d’une conception capable de résister à une panne de fournisseur ou de point de peering. L’équipe des achats a reçu des offres pour ExpressRoute Local, Standard, Premium et ExpressRoute Direct, mais ces noms correspondent à des décisions différentes.
:::

## Ce que vous devez savoir

### Les modèles de connectivité décrivent le raccordement du fournisseur

Un circuit ExpressRoute est une connexion logique de couche 3 entre un réseau client et Microsoft, via un fournisseur de connectivité ou un modèle direct pris en charge. Le circuit n’est pas un câble physique installé par Azure dans votre centre de données. Vous choisissez un modèle de connectivité selon l’endroit où la périphérie du client rejoint le réseau Microsoft et selon la partie qui fournit le raccordement croisé.

Les configurations courantes avec un fournisseur comprennent un VPN IP any-to-any, une liaison Ethernet point à point et une interconnexion virtuelle via un échange dans un centre de colocation. Dans chaque cas, le fournisseur doit prendre en charge l’emplacement ExpressRoute demandé et la bande passante du circuit. Le fournisseur configure son côté, tandis qu’Azure expose la ressource de circuit et sa clé de service. Une clé de service identifie le circuit pour le provisionnement. Ce n’est pas un mot de passe et elle ne doit pas être traitée comme un identifiant de sécurité.

ExpressRoute Direct est un modèle de raccordement différent. Le client se connecte à Microsoft dans un emplacement de peering pris en charge à l’aide de ports dédiés. Direct peut prendre en charge une capacité agrégée supérieure et donne au client davantage de contrôle sur la création des circuits sur le port. Cela transfère aussi plus de responsabilités opérationnelles au client, notamment pour la connectivité physique, l’utilisation des ports et la planification de la redondance. Un port Direct ne dispense pas de vérifier la disponibilité régionale ni les options de bande passante exactes dans la documentation actuelle.

### Distinguer le niveau du circuit de sa bande passante

La bande passante du circuit est la capacité configurée partagée par les peerings activés sur ce circuit. Cela ne signifie pas que chaque peering reçoit indépendamment toute cette capacité. Le débit des applications peut être inférieur en raison de la surcharge des protocoles, de la capacité de la passerelle, des limites sur site, de la limitation du fournisseur ou d’un circuit partagé fortement sollicité.

Le niveau de SKU détermine la portée géographique et les fonctionnalités associées. Local est destiné à la connectivité vers une région Azure associée à l’emplacement ExpressRoute proche. Standard fournit une connectivité au sein de la région géopolitique associée à l’emplacement de peering. Premium étend la portée au-delà des frontières géopolitiques et prend en charge une limite de routes supérieure. Ces choix ne créent pas de circuit physique supplémentaire. Si une conception nécessite une portée interrégionale, sélectionnez le niveau approprié et vérifiez la prise en charge de la région de destination et du service avant la mise en œuvre.

ExpressRoute Direct n’est pas simplement un niveau supérieur. Direct décrit le modèle de connexion physique. Local, Standard et Premium décrivent la portée du circuit. Ne sélectionnez pas Direct simplement parce qu’une charge de travail nécessite une connectivité entre zones géographiques, et ne supposez pas que Premium fournit une diversité physique.

### Distinguer la redondance intégrée de la résilience du site

Un circuit ExpressRoute dispose de connexions redondantes vers les routeurs de périphérie Microsoft à son emplacement de peering. Cela protège contre la défaillance d’un seul équipement de périphérie Microsoft. Cela ne protège pas contre une panne du fournisseur, la perte du routeur client, un problème dans un bâtiment ou la perte de l’emplacement de peering. Un circuit unique n’équivaut donc pas à une conception complète de reprise après sinistre.

Pour les charges de travail ayant des exigences élevées de disponibilité, évaluez un deuxième circuit dans un autre emplacement ExpressRoute, un chemin via un autre fournisseur, des équipements de périphérie client diversifiés et des chemins d’alimentation électrique ou de bâtiments indépendants. Microsoft recommande deux circuits dans deux emplacements de peering pour une résilience maximale. Un chemin VPN distinct peut également fournir une route de secours, mais sa capacité et son comportement de routage doivent être intégrés au plan de reprise. Un circuit redondant qui partage le même conduit ou le même point d’agrégation du fournisseur peut ne pas offrir l’indépendance physique attendue.

### Global Reach, FastPath et Direct répondent à des besoins différents

Global Reach connecte les sites du client via des circuits ExpressRoute afin que le trafic puisse circuler entre les sites sur site par le réseau Microsoft. Cela ne signifie pas que chaque réseau virtuel Azure est automatiquement connecté, et cela n’augmente pas la bande passante du circuit.

FastPath est une option pour certaines connexions de passerelle ExpressRoute. Elle permet au trafic admissible d’atteindre les ressources du réseau virtuel sans traverser le chemin de données de la passerelle du réseau virtuel. Vérifiez les SKU de passerelle pris en charge, la configuration du circuit et les limites de la fonctionnalité avant de vous y fier. Elle ne supprime pas le besoin d’une connexion de passerelle et ne rend pas toutes les routes admissibles.

ExpressRoute Direct fournit au client des ports dédiés vers Microsoft. Ce n’est pas la fonctionnalité qui relie deux réseaux sur site. Ce cas d’usage correspond à Global Reach. Premium est le niveau à examiner pour une portée entre zones géographiques, tandis que des circuits redondants dans des emplacements distincts répondent au besoin de résilience face à la perte d’un emplacement.

| Besoin | Choix de conception à évaluer | Ce que cela ne garantit pas |
| --- | --- | --- |
| Région Azure proche et modèle de transfert de données local | Niveau de circuit Local dans un emplacement pris en charge | Résilience en cas de perte de l’emplacement |
| Portée entre régions d’une même zone géopolitique | Niveau Standard | Portée au-delà des frontières géopolitiques |
| Portée au-delà des frontières géopolitiques | Niveau Premium et besoins liés à la limite de routes | Diversité supplémentaire des chemins physiques |
| Relier deux sites client via Microsoft | Global Reach sur des circuits admissibles | Connectivité au réseau virtuel Azure à lui seul |
| Contourner un chemin de données de passerelle admissible | Prise en charge et prérequis de FastPath | Connectivité universelle sans passerelle |
| Raccordement dédié à haut débit par port | ExpressRoute Direct | Reprise après sinistre automatique |
| Résister à la perte d’un emplacement de peering | Circuits indépendants dans des emplacements distincts | Indépendance si les chemins du fournisseur convergent |

### Planifier le routage et la portée des services

ExpressRoute utilise le protocole BGP pour échanger des routes de manière dynamique. Le chemin de peering privé sert aux espaces d’adresses des réseaux virtuels Azure. Le peering Microsoft est destiné aux services publics Microsoft pris en charge et nécessite son propre plan de routage et d’adressage. Choisissez uniquement les peerings correspondant au besoin. L’activation du peering Microsoft ne rend pas une route de réseau virtuel privé accessible via ce peering.

Le fournisseur, le niveau de circuit et l’emplacement de peering déterminent les destinations possibles du trafic. L’architecture doit répertorier les préfixes source, les préfixes de destination, les annonces de routes et les chemins de basculement attendus. Vérifiez que les espaces d’adresses ne chevauchent pas ceux des réseaux connectés. BGP ne peut pas rendre sûrs des préfixes qui se chevauchent de manière ambiguë. Pour une conception de reprise, documentez la route retirée en cas de défaillance d’un circuit et le chemin alternatif censé prendre le relais.

## Fonctionnement en pratique

L’hôpital dispose d’un centre de données principal proche d’un emplacement ExpressRoute pris en charge et d’un centre de données de reprise dans une autre région métropolitaine. Les charges de travail Azure s’exécutent dans deux régions. L’examen commence par les besoins, et non par une supposition de SKU.

1. Répertoriez les régions Azure et les services Microsoft auxquels chaque site doit accéder. Indiquez si le trafic doit franchir une frontière géopolitique.
2. Demandez aux fournisseurs quels emplacements de peering et quels chemins physiques ils peuvent fournir depuis chaque site. Demandez des preuves de diversité des chemins, pas seulement deux sessions BGP.
3. Estimez le trafic de pointe dans les deux sens. Incluez les pics de réplication, les sauvegardes, la charge de basculement et la croissance. Comparez cette estimation à la capacité du circuit et au débit de la passerelle.
4. Sélectionnez Local, Standard ou Premium selon le besoin de portée géographique. Évaluez Direct uniquement si le raccordement et le modèle opérationnel nécessitent des ports dédiés.
5. Placez deux circuits dans des emplacements de peering distincts pour le chemin critique. Utilisez des chemins distincts côté fournisseur et périphérie client lorsque c’est possible.
6. Définissez le peering privé, les annonces BGP, l’authentification et les filtres de routes avec les deux équipes réseau. Vérifiez que chaque côté n’annonce que les préfixes prévus.
7. Testez le retrait d’un circuit pendant une fenêtre de changement planifiée. Consignez la convergence, l’impact sur les applications et la route qui transporte le trafic après le basculement.

Un dossier de conception concis pourrait ressembler à ceci :

```text
Principal : circuit ER au site A, Premium, peering privé
Récupération : circuit ER au site B, Premium, peering privé
Chemins fournisseur : physiquement distincts, vérifiés par le fournisseur
Régions Azure : West Europe et East US
Préfixes sur site : 10.40.0.0/16, 10.52.0.0/16
Test de basculement : retirer la session BGP client principale et observer la route de récupération
```

La liste de préfixes est illustrative. Remplacez-la par des préfixes sans chevauchement approuvés dans le plan d’adressage IP de l’entreprise. La conception est incomplète tant que les responsables ne se sont pas accordés sur les annonces de routes, la capacité du circuit, le choix de la passerelle, les responsabilités du fournisseur et les critères d’acceptation du basculement.

### Examiner l’inventaire des circuits avec Azure CLI

Utilisez l’opération CLI de liste en lecture seule pour comparer les circuits planifiés à l’inventaire de l’abonnement. La commande ne crée ni ne modifie de ressources.

```bash
az network express-route list --resource-group rg-network --output table
```

Remplacez le groupe de ressources par l’environnement approuvé. Comparez les noms des circuits, les emplacements, les niveaux et les états du fournisseur au dossier de conception. Cette vérification est un élément de l’examen, mais ne prouve pas que les chemins du fournisseur sont physiquement diversifiés.

:::predict L'hôpital a besoin d'une connectivité privée depuis deux centres de données, d'un accès à Azure dans une autre région géopolitique et d'une résilience à la panne d'un fournisseur ou d'un emplacement de peering ; quelles décisions ExpressRoute faut-il distinguer ?
Choisissez le niveau de circuit et la bande passante selon la portée de service et la capacité, évaluez ExpressRoute Direct seulement si son modèle de ports dédiés convient, et concevez séparément la résilience aux pannes de circuit et de site. Confirmez les besoins d'accès interrégional et testez le routage ; la redondance d'un circuit unique ne protège pas de tous les sites du fournisseur.
:::

:::warning Pièges courants
- Traiter les deux connexions vers la périphérie Microsoft d’un même circuit comme une protection contre une panne du fournisseur ou du site. Utilisez des emplacements et des chemins diversifiés si le besoin couvre ces défaillances.
- Confondre Premium et ExpressRoute Direct. Premium est un niveau de portée, Direct est un modèle de connectivité physique.
- Supposer que la bande passante du circuit est disponible indépendamment pour chaque peering. Elle est partagée, et le débit de bout en bout dépend d’autres contraintes.
- Choisir un niveau à partir du seul nom d’une région. Vérifiez l’emplacement de peering, les régions Azure associées et les frontières géographiques dans la documentation actuelle.
- Activer Global Reach alors que le besoin réel concerne l’accès au réseau virtuel. Global Reach relie les sites du client. L’accès au réseau virtuel utilise le peering du circuit et une connexion de passerelle.
- Déclarer un circuit résilient parce qu’il dispose de sessions BGP redondantes. Validez l’indépendance des chemins du fournisseur, de la périphérie client et des sites.
:::

:::exam-lens Points clés pour l’examen
- Choisir entre les modèles de connectivité via un fournisseur et ExpressRoute Direct en fonction du besoin de raccordement.
- Distinguer la portée de Local, Standard et Premium.
- Associer Global Reach et FastPath à leurs cas d’usage prévus.
- Concevoir la résilience avec des circuits et des emplacements de peering distincts.
- Tenir compte de la bande passante partagée du circuit, du routage BGP et de la planification des préfixes.
:::

## Résumé

- ExpressRoute est une connexion privée de couche 3 fournie via un fournisseur ou un raccordement Direct.
- Le niveau du circuit définit la portée. Sa bande passante définit la capacité partagée.
- La redondance intégrée des équipements de périphérie ne couvre pas tous les domaines de défaillance.
- Des emplacements distincts et des chemins indépendants sont essentiels à une résilience maximale.
- Global Reach, FastPath et Direct répondent à des besoins architecturaux distincts.
- Documentez les préfixes annoncés et testez le basculement dans des conditions contrôlées.
