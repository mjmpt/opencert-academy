---
id: cdl-l-2.2
exam: gcp-cdl
lang: fr
title: "Choisir un produit de données Google Cloud : Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery et Cloud Storage"
summary: "Données relationnelles et non relationnelles, SQL et NoSQL, stockage d'objets, et le produit de données Google Cloud qui convient à chaque cas d'usage métier."
---

## Scénario

Une entreprise de voyages refond sa plateforme. Le comité d'architecture a cinq nouveaux systèmes à l'ordre du jour, et pour chacun une seule question : quelle base de données ? Les systèmes sont un moteur de réservation utilisé dans le monde entier, une application mobile qui doit synchroniser les détails des voyages hors connexion, un flux de données de capteurs de vol provenant de compagnies partenaires, un système financier qui fonctionne aujourd'hui sous PostgreSQL, et une plateforme de reporting pour dix ans de réservations. Le président du comité écrit dans le compte rendu : « Fini la base unique pour tout. Choisissez le bon stockage pour chaque tâche, et expliquez-le au métier. »

L'examen Cloud Digital Leader ne demande pas de concevoir des schémas. Il demande de relier un besoin métier au bon produit de données Google Cloud, et d'utiliser correctement les termes de base.

## Ce qu'il faut savoir

### Termes clés

- **Base de données relationnelle** : stocke les données dans des tables faites de lignes et de colonnes, reliées par des clés. Elle impose un schéma et prend en charge les transactions, si bien qu'un paiement et une réservation sont mis à jour ensemble, ou pas du tout.
- **SQL (Structured Query Language, langage de requête structuré)** : le langage standard pour interroger et modifier des données relationnelles. Comme c'est un standard ouvert, les compétences et les outils se transposent d'un produit à l'autre.
- **Base de données non relationnelle (NoSQL)** : stocke les données selon d'autres modèles, comme des documents, des paires clé-valeur ou des colonnes larges. Elle sacrifie certaines fonctions relationnelles pour des schémas flexibles et une très grande échelle.
- **Stockage d'objets** : stocke les fichiers sous forme d'objets dans des buckets, chacun avec ses données, ses métadonnées et un nom unique. Il convient aux images, aux vidéos, aux sauvegardes et aux fichiers d'un lac de données. Ce n'est pas une base que l'on interroge ligne par ligne.

### Les choix relationnels

**Cloud SQL** est un service de base de données relationnelle entièrement géré pour **MySQL, PostgreSQL et SQL Server**. Google gère les correctifs, les sauvegardes, la réplication et la bascule. Il convient à la plupart des applications métier standard, comme un CRM, un site de commerce électronique ou le back end d'un ERP, surtout lorsqu'elles utilisent déjà l'un de ces moteurs. La migration demande peu de modifications.

**AlloyDB pour PostgreSQL** est une base de données entièrement gérée, compatible PostgreSQL, conçue pour des charges exigeantes. Elle vise des performances supérieures pour les transactions et ajoute des requêtes analytiques rapides sur les mêmes données. Elle convient à un système PostgreSQL qui a dépassé l'hébergement standard, ou à une application qui a besoin à la fois de transactions et d'analyses en temps réel.

**Spanner** est une base de données relationnelle entièrement gérée qui passe à l'échelle **horizontalement** sur de nombreux serveurs et régions, tout en gardant une forte cohérence et le SQL. Elle convient aux applications mondiales qui ont besoin de transactions relationnelles à très grande échelle et d'une disponibilité très élevée, comme un moteur de réservation mondial, un registre de paiements ou l'inventaire d'un détaillant international.

### Les choix non relationnels

**Bigtable** est une base NoSQL entièrement gérée, à colonnes larges, pour de très grands volumes de données avec une latence faible et constante. Elle convient aux séries temporelles, aux données de capteurs IoT, aux données de marchés financiers, à la personnalisation et à l'ad tech, lorsque l'on écrit et lit des quantités énormes de lignes par clé.

**Firestore** est une base de données NoSQL **orientée document**, sans serveur. Les données vivent dans des documents regroupés en collections. Elle convient aux applications mobiles et web qui ont besoin de données flexibles, de mises à jour en temps réel et d'une synchronisation hors connexion, comme un itinéraire de voyage qui continue de fonctionner dans un avion.

### Le choix analytique

**BigQuery** est l'**entrepôt de données** sans serveur et entièrement géré de Google Cloud. Vous chargez ou connectez des données, et exécutez du SQL sur de très grands jeux de données sans gérer de serveurs. Il est conçu pour l'analyse, et non pour les nombreuses petites transactions d'une application. Il convient aux rapports, aux tableaux de bord, à l'analyse ad hoc et au machine learning en SQL.

### Stockage d'objets

**Cloud Storage** conserve des objets non structurés de toute taille : images, vidéos, documents, sauvegardes et fichiers bruts d'un lac de données. Les données sont réparties pour une durabilité élevée, et vous choisissez un emplacement (région, double région ou multirégion) ainsi qu'une classe de stockage. Les classes de stockage sont traitées dans la leçon suivante.

### Comparaison

| Produit | Type | Idéal pour | Exemple |
|---|---|---|---|
| Cloud SQL | Relationnelle, MySQL/PostgreSQL/SQL Server gérés | Applications métier standard | CRM régional |
| AlloyDB | Relationnelle, compatible PostgreSQL, haute performance | PostgreSQL exigeant, transactions et analyses combinées | Système financier avec rapports en direct |
| Spanner | Relationnelle, passage à l'échelle horizontal, mondiale | Transactions mondiales à grande échelle | Moteur de réservation mondial |
| Bigtable | NoSQL à colonnes larges | Très gros volumes, faible latence par clé | Séries temporelles des capteurs de vol |
| Firestore | NoSQL orientée document, sans serveur | Applications mobiles et web, synchronisation hors connexion | Application d'itinéraires de voyage |
| BigQuery | Entrepôt de données, sans serveur | Analyse de grands volumes de données | Dix ans de réservations |
| Cloud Storage | Stockage d'objets | Fichiers, médias, sauvegardes, lacs de données | Scans de passeports, images |

## Comment cela fonctionne en pratique

Le comité d'architecture remplit un tableau de décision, une ligne par système, et consigne les raisons.

```text
Système              Besoin                                     Choix
Moteur de réservation relationnel, mondial, toujours disponible  Spanner
Appli voyage         documents flexibles, hors ligne, temps réel Firestore
Capteurs de vol      des milliards de lignes, lectures ms par clé Bigtable
Finance (Postgres)   garder Postgres, plus rapide, rapports live AlloyDB pour PostgreSQL
CRM back-office      appli MySQL, régionale, standard           Cloud SQL pour MySQL
Reporting            10 ans, analyse SQL, tableaux de bord      BigQuery
Documents, images    fichiers de toute taille, bon marché, durables Cloud Storage
```

### Lire les décisions

Trois questions guident la plupart des choix :

1. **Les données sont-elles relationnelles avec des transactions ?** Si oui, choisissez Cloud SQL, AlloyDB ou Spanner. Choisissez selon l'échelle et le moteur : Cloud SQL pour les besoins standard, AlloyDB pour PostgreSQL exigeant, Spanner pour une montée en charge horizontale mondiale.
2. **S'agit-il d'un très gros volume de lectures et d'écritures par clé, ou de documents d'application flexibles ?** Bigtable pour le premier cas, Firestore pour le second.
3. **Est-ce pour l'analyse plutôt que pour faire tourner une application ?** BigQuery.

Les fichiers et les médias vont dans Cloud Storage, souvent avec une référence stockée dans la base de données.

### L'explication métier

Le président du comité présente le résultat à l'équipe de direction en une ligne par choix. Spanner permet aux réservations de passer à l'échelle mondiale sans découper la base par pays. Firestore garde l'application fonctionnelle hors connexion. BigQuery offre à la finance et au marketing un seul endroit où poser leurs questions. Chaque choix est entièrement géré, si bien que l'équipe ne passe pas de temps à appliquer des correctifs aux serveurs de base de données.

## Pièges courants

- **Utiliser BigQuery comme base de données applicative.** Il est conçu pour l'analyse, et non pour de nombreuses petites transactions.
- **Choisir Spanner pour une petite application régionale.** Cloud SQL est plus simple et moins cher lorsque l'échelle mondiale n'est pas nécessaire.
- **Stocker de gros fichiers dans une base de données.** Gardez les médias dans Cloud Storage et stockez le lien.
- **Croire que NoSQL signifie absence de structure.** Firestore et Bigtable ont des modèles de données ; ce ne sont simplement pas des tables à schéma fixe.
- **Oublier qu'AlloyDB est compatible PostgreSQL.** C'est l'étape naturelle pour une charge PostgreSQL qui a besoin de plus de performances.

## Points clés de l'examen

- Définir relationnel, non relationnel, SQL, NoSQL et stockage d'objets.
- Associer un cas d'usage métier à Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery ou Cloud Storage.
- Distinguer les stockages transactionnels de l'entrepôt de données analytique.
- Expliquer la valeur métier des services de données entièrement gérés.

## Résumé

- Relationnel : Cloud SQL (standard), AlloyDB (PostgreSQL haute performance), Spanner (échelle mondiale).
- NoSQL : Bigtable (très gros volumes, faible latence par clé), Firestore (documents pour les applications).
- BigQuery est l'entrepôt de données sans serveur dédié à l'analyse.
- Cloud Storage conserve des objets comme des fichiers, des médias et les données d'un lac.
- Choisissez selon la forme des données, l'échelle et le fait que l'objectif soit de faire tourner une application ou d'analyser.
