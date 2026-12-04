---
id: cdl-l-1.2b
exam: gcp-cdl
lang: fr
title: "Le réseau mondial de Google : adresses IP, DNS, latence, bande passante, régions, zones et points de présence en périphérie"
summary: "Les termes réseau que l'examen utilise, et la façon dont les régions, les zones et les points de présence en périphérie de Google Cloud travaillent ensemble pour offrir rapidité et disponibilité."
---

## Scénario

Un détaillant en ligne basé au Brésil commence à vendre au Portugal et en Espagne. Les clients européens se plaignent que les pages produits mettent quatre secondes à charger. Pendant une promotion de fêtes, la file de tickets d'assistance se remplit, et le responsable des opérations ouvre un incident : « Site lent pour les clients européens. Et que se passe-t-il si le centre de données qui héberge notre boutique tombe pendant la promotion ? »

Pour répondre, le responsable a besoin des termes réseau de base et d'une image claire de la façon dont le réseau de Google Cloud est construit : régions, zones et points de présence en périphérie.

## Ce qu'il faut savoir

### Adresses IP

Une **adresse IP** est une étiquette numérique qui identifie un appareil ou un service sur un réseau, pour que le trafic sache où aller. Les adresses IPv4 ressemblent à `203.0.113.10`. Les adresses IPv6 sont plus longues et offrent beaucoup plus d'adresses.

Dans Google Cloud, il existe deux types qui intéressent l'examen :

- **Adresses IP internes (privées)** : utilisées à l'intérieur d'un réseau VPC. Les ressources communiquent entre elles avec ces adresses sans passer par Internet.
- **Adresses IP externes (publiques)** : accessibles depuis Internet. Un équilibreur de charge web en reçoit une pour que les clients puissent atteindre la boutique.

Les adresses peuvent être **éphémères** (attribuées pour la durée de vie d'une ressource) ou **statiques** (réservées et conservées jusqu'à leur libération).

### DNS

Le **Domain Name System (DNS, système de noms de domaine)** traduit des noms faciles à retenir, comme `shop.example.com`, en adresses IP. Sans DNS, les clients devraient taper des chiffres. **Cloud DNS** est le service DNS géré et faisant autorité de Google Cloud. Vous créez des **zones gérées** qui contiennent les enregistrements de vos domaines, et Google répond aux requêtes DNS pour eux depuis son réseau mondial.

### Latence et bande passante

- **Latence** : le temps que met une requête pour aller de la source à la destination et revenir, généralement mesuré en millisecondes. La distance est un facteur majeur. Une requête de Lisbonne vers un serveur à São Paulo traverse un océan à l'aller comme au retour.
- **Bande passante** : quantité de données qu'une liaison peut transporter par seconde, par exemple 1 Gbit/s. Un tuyau large ne sert pas à grand-chose si chaque requête doit parcourir une longue distance. C'est pourquoi la plainte européenne relève surtout d'un problème de latence.

Une comparaison simple : la bande passante correspond au nombre de voies d'une autoroute ; la latence correspond à la durée du trajet.

### Régions et zones

Google Cloud regroupe ses centres de données en **régions** et en **zones**.

- Une **région** est un lieu géographique précis, par exemple `europe-southwest1` (Madrid) ou `southamerica-east1` (São Paulo).
- Une **zone** est un espace de déploiement à l'intérieur d'une région, par exemple `europe-southwest1-a`. Les zones d'une région sont isolées les unes des autres, de sorte que la panne d'une zone ne devrait pas affecter les autres, et elles sont reliées par des liaisons rapides.

Les ressources ont une portée. Une VM et son disque sont **zonaux**. Certaines ressources sont **régionales**, réparties entre plusieurs zones, comme un groupe d'instances géré régional. D'autres sont **multirégionales** ou **globales**, comme les buckets Cloud Storage dans un emplacement multirégional ou un équilibreur de charge externe global.

La documentation de Google donne la règle de conception : pour survivre à la perte d'une zone, utilisez des ressources régionales ou répartissez-vous entre les zones ; pour survivre à la perte d'une région entière, répliquez les données vers une autre région ou utilisez des services multirégionaux, et soyez capable de relancer l'application ailleurs.

### Points de présence en périphérie et réseau mondial

Google exploite un réseau privé mondial de fibre optique qui relie ses régions. Les **points de présence en périphérie** (edge locations, points of presence) sont les lieux où le réseau de Google rencontre les fournisseurs d'accès Internet, au plus près des utilisateurs. Le trafic entre dans le réseau de Google près de l'utilisateur et parcourt l'essentiel du chemin sur le réseau dorsal de Google, au lieu de passer par l'Internet public.

**Cloud CDN** utilise ces points de présence en périphérie pour mettre en cache des contenus, comme les images de produits et les feuilles de style, à proximité des utilisateurs. Un client de Lisbonne reçoit les images en cache depuis un cache de périphérie proche, au lieu de les recevoir depuis São Paulo.

| Composant | Ce que c'est | Ce qu'il apporte |
|---|---|---|
| Région | Zone géographique comprenant plusieurs zones | Choix de l'emplacement des données, proximité des utilisateurs |
| Zone | Espace de déploiement isolé dans une région | Isolation des pannes au sein d'une région |
| Point de présence en périphérie | Point d'entrée du réseau proche des utilisateurs | Latence réduite, mise en cache avec Cloud CDN |
| Réseau mondial | Réseau dorsal privé de Google | Chemins rapides et cohérents entre régions |

## Comment cela fonctionne en pratique

L'équipe d'exploitation repense la boutique en quatre étapes.

```text
1. DNS
   shop.example.com  A  ->  IP de l'équilibreur de charge externe global (statique)
2. Équilibrage de charge
   Équilibreur de charge applicatif externe global
     backend : groupe d'instances géré, southamerica-east1 (zones a, b, c)
     backend : groupe d'instances géré, europe-southwest1  (zones a, b, c)
   Les utilisateurs sont dirigés vers le backend sain le plus proche
3. Mise en cache
   Cloud CDN activé : images de produits, CSS, JS mis en cache aux points de présence en périphérie
4. Données
   Catalogue produits répliqué dans les deux régions ; commandes dans une base multirégionale
```

### Vérifier le résultat

Un client de Madrid résout désormais le nom de la boutique en une seule adresse IP globale. Son trafic entre dans le réseau de Google à proximité, et l'équilibreur de charge l'envoie vers le backend de Madrid. Les images viennent du cache de périphérie. Le temps de chargement des pages baisse, car le long aller-retour par l'océan disparaît.

### Vérifier la résilience

Si une zone de Madrid tombe en panne, le groupe d'instances régional continue de fonctionner dans les deux autres zones. Si toute la région de Madrid a un problème, l'équilibreur de charge global envoie les utilisateurs européens vers São Paulo. Les pages seront plus lentes, mais la vente continue.

### Pourquoi c'est important pour l'entreprise

Le détaillant n'a pas acheté de centres de données en Europe. Il a choisi une région en quelques minutes. C'est la valeur métier que l'examen veut relier au réseau : portée mondiale et haute disponibilité, sans construire de sites physiques.

## Pièges courants

- **Traiter la bande passante comme remède à la lenteur.** Si les utilisateurs sont loin, c'est la latence qui domine. Rapprochez le calcul ou mettez en cache en périphérie.
- **Exécuter la production dans une seule zone.** Une panne zonale arrête alors le service. Répartissez-vous entre les zones pour la disponibilité.
- **Confondre une zone et une région.** Une région contient des zones ; une zone n'est pas une géographie distincte.
- **Oublier les règles de localisation des données.** Choisir une région décide aussi où les données sont stockées, ce qui compte pour la résidence et la conformité.
- **Penser que les points de présence en périphérie exécutent toute votre application.** Ils mettent en cache et acheminent le trafic ; votre application s'exécute toujours dans les régions.

## Points clés de l'examen

- Définir adresse IP, DNS, latence et bande passante en termes métier.
- Expliquer les régions, les zones et les points de présence en périphérie, et comment ils travaillent ensemble.
- Choisir plusieurs zones pour une panne zonale et plusieurs régions pour un sinistre régional.
- Relier le réseau mondial de Google et la mise en cache en périphérie à une latence plus faible et à une portée mondiale.

## Résumé

- Une adresse IP identifie une ressource ; le DNS associe des noms à des adresses IP.
- La latence est le délai ; la bande passante est la capacité. La distance détermine la latence.
- Une région est une zone géographique ; les zones sont des espaces isolés à l'intérieur de celle-ci.
- Répartissez-vous entre les zones pour la haute disponibilité ; répliquez entre les régions pour la reprise après sinistre.
- Les points de présence en périphérie rapprochent le réseau et les caches de Google des utilisateurs.
