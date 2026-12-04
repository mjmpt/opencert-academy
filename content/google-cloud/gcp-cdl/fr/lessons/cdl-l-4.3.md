---
id: cdl-l-4.3
exam: gcp-cdl
lang: fr
title: "La valeur métier des API et la gestion d'API avec Apigee"
summary: "Ce qu'est une API, comment une organisation crée de nouvelles activités en exposant et en monétisant des API publiques, et ce qu'Apigee API Management apporte en sécurité, contrôle et analyse."
---

## Scénario

Une entreprise nationale de services météorologiques vend des prévisions à des chaînes de télévision en leur envoyant chaque matin des fichiers par courriel. Des compagnies aériennes, des exploitations agricoles et des applications de livraison demandent sans cesse des données de prévision en direct, intégrées dans leurs propres systèmes. Le directeur commercial veut facturer à l'usage, l'équipe sécurité craint les robots de collecte et les abus, et l'ingénierie redoute que les partenaires ne sollicitent directement la base de données de prévisions et ne la ralentissent. Le responsable produit formule l'objectif : « Faire des prévisions un produit que les partenaires branchent, en toute sécurité, et qui rapporte de l'argent à chaque appel. »

## Ce qu'il faut savoir

### Ce qu'est une API

Une **interface de programmation (API, application programming interface)** est une façon définie pour un logiciel de demander des données ou des actions à un autre. L'API précise ce que l'on peut demander, comment le demander et ce qui revient. Une application de livraison peut envoyer `GET /forecast?lat=..&lon=..` et recevoir les prévisions météo des 24 heures suivantes au format JSON.

L'API masque les systèmes internes. Les partenaires n'ont pas besoin de savoir quelle base de données ou quel service produit la prévision. Cette séparation permet au fournisseur de modifier son back end sans casser les partenaires, tant que le contrat de l'API reste le même.

### Pourquoi les API créent de la valeur métier

Les API transforment des capacités internes en produits et en connexions :

- **Nouveaux revenus** : faire payer les partenaires pour l'accès, par appel ou par abonnement. C'est la **monétisation d'API**.
- **Nouveaux canaux et partenaires** : d'autres entreprises intègrent votre service dans leurs applications, et atteignent des clients que vous n'auriez pas pu atteindre seul.
- **Livraison interne plus rapide** : les équipes réutilisent les API existantes au lieu de reconstruire la même intégration.
- **Écosystèmes** : une API publique peut attirer des développeurs qui construisent des produits sur votre plateforme.
- **Modernisation** : les API peuvent envelopper des systèmes hérités, afin que les nouvelles applications les utilisent sans modifier l'ancien code.

Les banques exposent des API de paiement, les détaillants proposent leurs catalogues de produits aux marketplaces, et les entreprises de logistique exposent le suivi des colis. Dans chaque cas, l'API est la façon dont l'entreprise se branche sur d'autres.

### Pourquoi les API ont besoin d'être gérées

Ouvrir une API au monde pose des questions. Qui l'appelle ? Combien d'appels peut-il effectuer ? Que se passe-t-il si un partenaire envoie un trafic excessif ? Comment facturer ? Comment les développeurs apprennent-ils à l'utiliser ? Une **plateforme de gestion d'API** répond à ces questions en un seul endroit.

### Apigee API Management

**Apigee** est la plateforme de gestion d'API de Google Cloud. Elle se place entre les consommateurs d'API et vos services back end, sous forme de **proxy d'API**, afin d'ajouter du contrôle sans modifier le back end. Capacités clés :

- **Sécurité** : authentifier les appelants avec des clés API ou des jetons OAuth, bloquer les menaces et protéger les back ends.
- **Gestion du trafic** : limites de débit, quotas et écrêtage des pics pour qu'un seul partenaire ne puisse pas saturer le système ; mise en cache pour réduire la charge du back end.
- **Analytique** : voir qui appelle quelles API, à quelle fréquence, à quelle vitesse et avec quelles erreurs.
- **Portail développeurs** : un site où les partenaires découvrent les API, lisent la documentation, obtiennent des clés et testent les appels.
- **Monétisation** : définir des plans tarifaires et facturer les développeurs pour l'usage de l'API.
- **Médiation et versionnement** : transformer les requêtes et les réponses, et faire coexister plusieurs versions d'API.

| Sans gestion d'API | Avec Apigee |
|---|---|
| Les partenaires se connectent directement aux back ends | Les partenaires appellent un proxy d'API géré |
| Aucune limite par partenaire | Quotas et limites de débit par application ou par plan |
| Inscription manuelle par courriel | Portail développeurs en libre-service |
| Facturation faite à la main | Plans tarifaires de monétisation |
| Peu de visibilité sur l'usage | Tableaux de bord analytiques sur le trafic et les erreurs |

### API publiques, partenaires et privées

Toutes les API ne sont pas ouvertes au monde. Les organisations exploitent en général trois types :

- **API privées (internes)** : relient les systèmes et les équipes de l'organisation. Elles accélèrent la réutilisation.
- **API partenaires** : partagées avec des partenaires commerciaux choisis, dans le cadre d'un accord, comme un fournisseur qui vérifie les niveaux de stock.
- **API publiques** : ouvertes à des développeurs extérieurs, souvent avec une inscription en libre-service, et peuvent être monétisées.

La même plateforme de gestion peut gouverner les trois, avec une sécurité et des limites différentes pour chaque public.

### Modèles de monétisation

Les façons courantes de gagner de l'argent avec les API sont : paiement par appel, plans d'abonnement à paliers avec un quota d'appels par mois, partage de revenus avec les partenaires qui vendent via l'API, et plans freemium qui offrent un petit quota gratuit pour attirer les développeurs. Le bon modèle dépend de la valeur que les partenaires tirent des données. Un palier gratuit abaisse la barrière d'entrée pour essayer l'API ; les paliers payants captent la valeur des gros utilisateurs.

### API et agents d'IA

Les agents d'IA agissent en appelant des outils, et la plupart de ces outils sont des API. Une organisation dont les API sont bien documentées, sécurisées et gérées peut permettre à ses propres agents, et à ceux de ses partenaires, d'utiliser ses services en toute sécurité. Gérer ces API avec les mêmes contrôles (clés, quotas, analytique) compte encore davantage lorsque l'appelant est un agent automatisé.

## Comment cela fonctionne en pratique

Le responsable produit conçoit le produit API de prévisions dans Apigee.

```text
Produit API : forecast-api
  Chemin de base du proxy : /v1/forecast  -> back end : service de prévision (interne)
  Sécurité : clé API par application partenaire ; OAuth pour le plan premium
  Trafic :
    plan gratuit    1 000 appels/jour, écrêtage des pics 10/s
    plan pro        100 000 appels/jour
    plan premium    sur mesure, réponses mises en cache 5 min
  Monétisation : plans pro et premium facturés par tranche de 1 000 appels
  Portail développeurs : documentation, exemples de code, inscription, clés
  Analytique : appels par partenaire, latence, taux d'erreur, principaux points d'accès
```

### Semaine de lancement

Une application agricole s'inscrit sur le portail développeurs, obtient une clé gratuite et teste l'API en un après-midi. Une grande compagnie aérienne passe au plan premium. Quand un robot de collecte commence à appeler 500 fois par seconde avec une clé gratuite, l'écrêtage des pics le bloque, et la base de prévisions ne s'en aperçoit même pas. L'analytique montre quels points d'accès les partenaires utilisent le plus, si bien que l'équipe sait où investir.

### Le résultat métier

Les prévisions qui étaient autrefois des fichiers envoyés par courriel sont désormais un produit qui génère des revenus à l'usage. Les nouveaux partenaires s'inscrivent seuls. Le back end est protégé, et l'entreprise sait exactement comment ses données sont utilisées.

## Pièges courants

- **Exposer les back ends directement aux partenaires.** Placez une couche de gestion d'API devant pour la sécurité et les limites.
- **Considérer les API comme une préoccupation purement technique.** Les API sont des produits avec des clients, une tarification et une feuille de route.
- **Absence de quotas par consommateur.** Le pic d'un partenaire peut ralentir tout le monde.
- **Négliger l'expérience développeur.** Sans bonne documentation ni portail, les partenaires n'adoptent pas l'API.
- **Casser le contrat.** Modifiez les API par versionnement pour que les partenaires existants continuent de fonctionner.

## Points clés de l'examen

- Définir une API et expliquer comment elle sépare les consommateurs des systèmes back end.
- Décrire comment exposer et monétiser des API publiques crée de nouvelles opportunités d'affaires.
- Décrire la valeur métier d'Apigee : sécurité, contrôle du trafic, analytique, portail développeurs et monétisation.

## Résumé

- Une API est un contrat qui décrit la façon dont un logiciel demande des données ou des actions à un autre système.
- Les API ouvrent de nouveaux revenus, partenaires et écosystèmes, et accélèrent la réutilisation interne.
- La gestion d'API ajoute sécurité, limites, analytique, inscription et facturation.
- Apigee est la plateforme de gestion d'API de Google Cloud, qui agit comme proxy devant les back ends.
- La monétisation transforme l'usage des API en revenus grâce aux plans tarifaires.
