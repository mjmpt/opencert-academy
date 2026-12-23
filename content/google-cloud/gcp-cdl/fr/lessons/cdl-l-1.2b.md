---
id: cdl-l-1.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-1.2]
lang: fr
title: "Le réseau mondial de Google : adresses IP, DNS, latence, bande passante, régions, zones et points de présence en périphérie"
summary: "Les termes réseau que l'examen utilise, et la façon dont les régions, les zones et les points de présence en périphérie de Google Cloud travaillent ensemble pour offrir rapidité et disponibilité."
origin: ai-draft
sources:
  - url: https://cloud.google.com/docs/geography-and-regions
    title: "Geography and regions (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones", "edge"]
  - url: https://cloud.google.com/compute/docs/regions-zones
    title: "Regions and zones (Compute Engine documentation)"
    checked: 2026-11-24
    expect: ["regions", "zones"]
  - url: https://cloud.google.com/dns/docs/overview
    title: "Cloud DNS overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["DNS", "domain"]
  - url: https://cloud.google.com/vpc/docs/ip-addresses
    title: "IP addresses (VPC documentation)"
    checked: 2026-11-24
    expect: ["IP address", "external"]
  - url: https://cloud.google.com/cdn/docs/overview
    title: "Cloud CDN overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud CDN", "cache"]
  - url: https://docs.cloud.google.com/load-balancing/docs/application-load-balancer
    title: "Application Load Balancer overview (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["healthy backend", "capacity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket de soldes : pages européennes lentes et risque lié au centre de données unique
Un détaillant en ligne basé au Brésil se développe au Portugal et en Espagne. Les clients européens se plaignent que les pages produits prennent plus de quatre secondes à charger et abandonnent leur panier avant les promotions des fêtes. Le responsable des opérations ouvre un ticket urgent : « Pourquoi les pages européennes sont-elles lentes avec notre liaison de 10 Gbit/s, et que devient une commande en cours si le centre de données unique hébergeant la boutique tombe en panne pendant les soldes ? »
:::

## Les principaux termes réseau pour un responsable cloud

Pour expliquer les performances géographiques, commencez par quatre notions réseau :

- **Adresses IP** : identifiants numériques uniques qui permettent aux paquets réseau d'atteindre leur destination (`203.0.113.10` en IPv4 ; IPv6 offre un espace d'adressage bien plus grand). Dans un réseau **Virtual Private Cloud (VPC)** Google Cloud, les adresses **internes (privées)** permettent aux VM et services de communiquer sans passer par Internet. Les adresses **externes (publiques)** exposent des points de terminaison comme les équilibreurs de charge. Une adresse peut être **éphémère** (temporaire) ou **statique** (réservée durablement).
- **Domain Name System (DNS)** : traduit un nom lisible comme `shop.example.com` en adresse IP. **Cloud DNS** fournit le service DNS faisant autorité de Google Cloud, distribué mondialement et à faible latence. Les **zones gérées** permettent aux clients du monde entier de résoudre des domaines sans exploiter leurs propres serveurs bind.
- **Latence** : délai aller-retour entre un utilisateur et un serveur, mesuré en millisecondes. La distance physique compte beaucoup. Un paquet qui traverse l'Atlantique entre Lisbonne et São Paulo puis revient subit un délai incompressible lié à la vitesse de la lumière.
- **Bande passante** : volume maximal de données transporté par seconde, par exemple 1 ou 10 Gbit/s. Pensez à une autoroute : la bande passante correspond au nombre de voies, la latence à la durée du trajet. Passer de 1 à 10 Gbit/s élargit la route, sans rapprocher le Brésil de l'Europe.

## Régions, zones, portées des ressources et points de présence

Google Cloud organise son infrastructure physique mondiale selon plusieurs limites de fiabilité imbriquées :

| Composant réseau | Définition | Objectif métier principal |
|---|---|---|
| **Région** | Zone géographique distincte qui contient plusieurs zones, comme `europe-southwest1` ou `southamerica-east1` | Faible latence près des clients et conformité de résidence des données |
| **Zone** | Emplacement de déploiement isolé dans une région, comme `europe-southwest1-a` | Isoler les pannes grâce à une alimentation, un refroidissement et un réseau indépendants |
| **Point de présence en périphérie (PoP)** | Point d'entrée reliant la fibre privée de Google aux fournisseurs d'accès locaux | Entrée réseau à faible latence et mise en cache par Cloud CDN |
| **Réseau privé mondial** | Réseau dédié de fibre terrestre et sous-marine de Google | Éviter les sauts encombrés de l'Internet public |

Les ressources cloud ont différentes **portées** :

- **Ressources zonales** : existent dans une seule zone, par exemple une VM Compute Engine autonome et son disque persistant. Si la zone tombe, la VM s'arrête.
- **Ressources régionales** : couvrent plusieurs zones d'une région, par exemple un groupe d'instances géré régional ou un bucket Cloud Storage régional. Elles peuvent automatiquement survivre à la panne d'une zone.
- **Ressources multirégionales et mondiales** : sont réparties sur de grandes zones géographiques ou aux points de présence du monde entier, par exemple les buckets Cloud Storage multirégionaux, les bases Spanner multirégionales, Cloud DNS et les équilibreurs de charge d'application externes mondiaux.

La règle d'architecture est simple : **répartir sur plusieurs zones** d'une région pour survivre aux pannes de matériel zonales ; **répliquer dans plusieurs régions** pour survivre à la perte d'une région entière.

## Accélérer le trafic mondial avec Cloud CDN et l'équilibrage de charge

Les requêtes d’un acheteur à Madrid arrivent sur le réseau de Google par un point de présence proche, via son fournisseur d’accès. **Cloud CDN** peut servir depuis le cache une photo ou une feuille de styles. Un cache miss ou une demande de paiement dynamique peut atteindre l’origine. Dans cet exemple, le **global external Application Load Balancer** utilise Premium Tier. Il peut sélectionner un backend proche, sain et disposant de capacité, y compris dans une autre région configurée si le backend le plus proche ne peut pas traiter la requête.

## Choisir une région selon le coût, la durabilité et la conformité

Le choix d'une région équilibre quatre dimensions métier, pas seulement la proximité :

1. **Latence pour les utilisateurs visés** : héberger la boutique près des principaux groupes d'acheteurs.
2. **Résidence et souveraineté des données** : des lois de confidentialité ou régulateurs imposent parfois que les dossiers personnels restent dans certains pays ou zones économiques, par exemple dans une région de l'UE.
3. **Disponibilité des services et prix** : les tarifs varient selon l'énergie, les taxes et l'immobilier local. Certains GPU ou nouveaux produits apparaissent d'abord dans les régions principales.
4. **Empreinte carbone** : Google publie des mesures d'intensité carbone par région. Quand la latence le permet, une équipe soucieuse de durabilité peut placer des travaux d'analyse par lots dans une région moins carbonée.

:::predict L'équipe produit signale des paiements lents pour les clients européens et demande de passer la liaison réseau du serveur de São Paulo de 1 à 10 Gbit/s. Cela réglera-t-il le problème ?
**Non.** Une liaison plus rapide augmente la **bande passante**, pas la **latence**. Les requêtes européennes font toujours un aller-retour au Brésil. Déployez un backend régional en Europe, par exemple dans `europe-southwest1`, derrière un équilibreur de charge mondial et mettez les ressources statiques en cache avec **Cloud CDN**.
:::

## Reconcevoir la boutique du détaillant sur deux régions

```text
1. DNS (Cloud DNS) :
   shop.example.com  A  ->  une seule adresse IP externe statique mondiale

2. Routage (équilibreur de charge d'application externe mondial) :
   Backend 1 : southamerica-east1 (groupe d'instances géré dans les zones a, b et c)
   Backend 2 : europe-southwest1 (groupe d'instances géré dans les zones a, b et c)
   Règle : privilégier les backends régionaux proches, sains et disposant de capacité

3. Cache en périphérie (Cloud CDN) :
   Mettre les images, CSS, JS et polices en cache près des utilisateurs

4. Couche données :
   Catalogue répliqué dans les deux régions ; commandes globales dans une base multirégionale
```

En fonctionnement normal, les clients de Madrid utilisent les caches périphériques locaux et les serveurs madrilènes en quelques millisecondes. Si la zone `europe-southwest1-a` tombe pendant les soldes, les zones `b` et `c` absorbent le trafic. Si toute la région madrilène subit une panne majeure, l'équilibreur mondial bascule vers São Paulo pour garder le paiement en ligne. L'entreprise gagne une portée mondiale et une haute disponibilité en quelques minutes, sans acheter de centre de données à l'étranger.

## Éviter la fragilité d'une zone unique et les surprises DNS

De nombreuses pannes cloud viennent de choix de topologie évitables, et non de la défaillance d'une région. Une base de production dans une seule zone sans réplica de secours crée un **point de défaillance unique**. De même, si une VM reçoit une adresse IP externe **éphémère** et que le DNS la cible directement, sa reconstruction rompt l'accès client jusqu'au rafraîchissement des caches DNS. Une **adresse IP externe statique** attachée à un équilibreur géré, avec des vérifications d'état dans plusieurs zones, rend le routage automatique et prévisible.

## Relier les réseaux de bureau aux VPC mondiaux

Les détaillants hybrides et les entreprises relient les magasins ou les sièges aux VPC Google Cloud avec **Cloud VPN** (tunnels IPsec chiffrés sur Internet pour un débit modéré) ou **Cloud Interconnect** (fibre privée dédiée qui évite Internet pour une bande passante élevée et prévisible). Une fois le trafic arrivé au point de présence le plus proche, la fibre privée mondiale de Google l'achemine rapidement vers la région cible. Testez les chemins de bascule chaque trimestre en retirant proprement une zone backend pendant une période calme, afin de vérifier les contrôles d'état et les enregistrements Cloud DNS avant les promotions.

:::warning Les points de présence ne font pas tourner toute l'application
Les points de présence terminent les connexions, aident à se défendre contre le trafic DDoS et mettent les ressources statiques en cache avec **Cloud CDN**. Le calcul applicatif dynamique, les API et les bases relationnelles s'exécutent toujours dans les **régions et zones** Google Cloud. Choisissez les régions avec soin, car le lieu de stockage détermine la **résidence réglementaire des données**.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-1.2b
Expliquez les **adresses IP (internes ou externes, statiques ou éphémères)**, **Cloud DNS**, la différence entre **latence et bande passante**, ainsi que le rôle combiné des **régions**, **zones** et **points de présence** pour la performance et la tolérance aux pannes. Retenez : **plusieurs zones = haute disponibilité zonale**, **plusieurs régions = reprise régionale**, et **Cloud CDN** réduit la latence des ressources statiques près des utilisateurs.
:::
