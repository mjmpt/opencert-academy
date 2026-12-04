---
id: cdl-l-2.1
exam: gcp-cdl
lang: fr
title: "Le rôle des données : bases de données, entrepôts, lacs, types de données, chaîne d'approvisionnement des données et gouvernance"
summary: "Pourquoi les données comptent, en quoi les bases de données, les entrepôts de données et les lacs de données diffèrent, quels types de données existent, comment les données vont de leur création à l'action, et pourquoi la gouvernance et l'ouverture évitent les silos."
---

## Scénario

Une chaîne de supermarchés comptant 300 magasins dispose de données partout. Les systèmes de caisse conservent les ventes dans une base. L'application de fidélité stocke les profils clients dans une autre. Le marketing achète des données météo et démographiques auprès de fournisseurs externes. Les camions de livraison envoient des positions GPS. Chaque équipe possède sa propre version du « total des ventes » dans un tableur, et les chiffres ne concordent pas. Le nouveau directeur des données ouvre un ticket de projet : « Construire une vision fiable et unique de l'activité pour prévoir la demande et entraîner des modèles d'IA. »

Cet objectif porte sur la raison pour laquelle les données ont de la valeur, et sur la façon dont une organisation les organise, les déplace et les gouverne.

## Ce qu'il faut savoir

### Pourquoi les données ont de la valeur

Le guide de l'examen cite quatre raisons. Les données vous permettent :

- **D'obtenir des informations métier en temps réel**, par exemple de voir quels magasins manquent de pain en ce moment.
- **De repérer des tendances**, comme la hausse de la demande pour les produits végétaux.
- **D'éclairer les décisions stratégiques**, comme le lieu d'ouverture du prochain magasin.
- **D'alimenter l'IA**, car les modèles d'apprentissage automatique apprennent à partir des données. Des données pauvres ou dispersées donnent de mauvais modèles.

### Bases de données, entrepôts de données et lacs de données

Ces trois types de stockage répondent à des besoins différents.

- Une **base de données** (opérationnelle ou transactionnelle) stocke les données courantes d'une application et gère de nombreuses petites lectures et écritures. Le système de caisse enregistre chaque vente dans une base de données.
- Un **entrepôt de données** (data warehouse) stocke des données nettoyées et structurées provenant de nombreuses sources, organisées pour l'analyse et le reporting. Il répond à des questions comme « ventes par région et par semaine sur trois ans ». BigQuery est l'entrepôt de données de Google Cloud.
- Un **lac de données** (data lake) stocke de grands volumes de données brutes dans leur format d'origine, structurées ou non, à faible coût. Les data scientists l'explorent et choisissent ce qu'ils affinent. Sur Google Cloud, les lacs de données reposent en général sur Cloud Storage.

| Stockage | Contient | Optimisé pour | Utilisateur type |
|---|---|---|---|
| Base de données | Enregistrements courants et structurés | Transactions rapides pour une application | Application |
| Entrepôt de données | Historique nettoyé et structuré | Analyse, rapports, tableaux de bord | Analyste, utilisateur BI |
| Lac de données | Données brutes de tout type | Stockage bon marché, exploration, ML | Ingénieur données, data scientist |

Beaucoup d'organisations combinent aujourd'hui les idées du lac et de l'entrepôt dans un « lakehouse », une plateforme unique capable d'interroger à la fois les données brutes et les données organisées.

### Types de données

**Selon la source :**

- **Données de première partie** : collectées directement par l'organisation auprès de ses propres clients et systèmes. Activité de l'application de fidélité et registres de ventes.
- **Données de deuxième partie** : les données de première partie d'une autre organisation, partagées directement avec vous dans le cadre d'un accord. Un fournisseur qui partage ses données de livraison.
- **Données de troisième partie** : collectées par un tiers qui n'est pas le collecteur d'origine, et vendues ou diffusées largement. Données démographiques achetées.

**Selon la structure :**

- **Structurées** : s'insèrent dans des lignes et des colonnes avec un schéma fixe. Transactions de vente.
- **Semi-structurées** : ont une certaine organisation, comme des balises ou des clés, mais pas de schéma de table fixe. JSON issu de l'application de fidélité, fichiers journaux.
- **Non structurées** : pas de modèle prédéfini. Images, audio, vidéo, texte libre comme les avis clients.

La plupart des données d'une organisation typique sont non structurées, et c'est l'IA qui permet de les exploiter à grande échelle.

### La chaîne d'approvisionnement des données

Le guide décrit des données qui traversent plusieurs étapes :

1. **Genèse des données** : la donnée est créée, par une vente, un capteur ou une action du client.
2. **Collecte des données** : elle est capturée et intégrée, par exemple diffusée en continu depuis les magasins.
3. **Traitement des données** : elle est nettoyée, transformée et jointe.
4. **Stockage des données** : elle est conservée dans le bon espace, comme un lac ou un entrepôt.
5. **Analyse des données** : des personnes et des modèles l'interrogent pour en tirer des informations.
6. **Activation des données** : les informations déclenchent une action, comme un réapprovisionnement automatique ou une offre personnalisée dans l'application.

L'activation est le moment où la valeur apparaît. Des données stockées et analysées mais jamais utilisées représentent un coût, pas un actif.

### Gouvernance des données

La **gouvernance des données** désigne l'ensemble des politiques, des rôles et des processus qui rendent les données fiables, sécurisées et correctement utilisées. Elle couvre qui possède chaque jeu de données, qui peut y accéder, comment la qualité est mesurée, combien de temps les données sont conservées et comment les règles de confidentialité sont respectées. Une bonne gouvernance permet enfin à la chaîne d'avoir une seule définition du « total des ventes ». Sur Google Cloud, Dataplex Universal Catalog aide à découvrir, cataloguer et gouverner les données à travers les lacs et les entrepôts.

### Ouverture et interopérabilité

Des **silos** de données se forment lorsque chaque équipe stocke ses données dans son propre outil, incapable de dialoguer avec les autres. L'**enfermement propriétaire** (vendor lock-in) survient lorsque les données sont dans un format propriétaire coûteux à déplacer. Les formats ouverts et les plateformes interopérables, comme les formats de tables ouverts et le SQL standard, permettent aux données de circuler entre outils et clouds. Cela supprime les silos et préserve les options futures.

## Comment cela fonctionne en pratique

Le directeur des données projette les données de la chaîne sur la chaîne d'approvisionnement.

```text
Étape        Exemple chaîne de supermarchés         Magasin / outil
Genèse       vente en caisse, clic dans l'appli,    caisses, appli, capteurs
             position GPS du camion
Collecte     événements diffusés toutes les quelques secondes  ingestion en flux
Traitement   supprimer les doublons, convertir les devises      jobs de pipeline
Stockage     événements bruts -> lac de données (Cloud Storage)
             ventes organisées -> entrepôt (BigQuery)
Analyse      tableaux de bord, modèle de prévision de la demande   outil BI, ML
Activation   réapprovisionnement auto du pain ; coupon dans l'appli  systèmes magasin, appli
Gouvernance  un responsable par jeu de données, accès par rôle, contrôles de qualité, conservation
```

### Résoudre le problème du « total des ventes »

L'équipe s'accorde sur un seul responsable pour le jeu de données des ventes et sur une seule définition. Les ventes organisées arrivent dans l'entrepôt. Le tableau de bord de chaque équipe lit cette table unique. Les tableurs cessent d'être la source de vérité.

### Mesurer la qualité

Le groupe de gouvernance publie des contrôles de qualité : aucun identifiant de magasin manquant, aucun reçu en double, des données qui ont au plus quinze minutes. Ces contrôles comptent encore davantage quand des modèles d'IA s'entraînent sur ces données, car les modèles reproduisent les erreurs dont ils apprennent.

## Pièges courants

- **Appeler lac de données un entrepôt.** Un lac contient des données brutes de tout type ; un entrepôt contient des données structurées et nettoyées pour l'analyse.
- **Confondre données de deuxième et de troisième partie.** Les données de deuxième partie sont partagées directement par l'organisation qui les a collectées ; les données de troisième partie viennent d'un agrégateur externe.
- **S'arrêter avant l'activation.** Une information que personne n'utilise n'apporte aucune valeur.
- **Réduire la gouvernance à la sécurité.** Elle couvre aussi la propriété, la qualité, les définitions et la conservation.
- **Choisir des formats fermés par commodité.** Cela crée des silos et un enfermement qui coûtent plus cher plus tard.

## Points clés de l'examen

- Expliquer pourquoi les données ont de la valeur : informations, tendances, décisions et IA.
- Distinguer bases de données, entrepôts de données et lacs de données par leur finalité et leur utilisateur.
- Classer les données en première, deuxième ou troisième partie, et en structurées, semi-structurées ou non structurées.
- Remettre les étapes de la chaîne d'approvisionnement des données dans l'ordre et expliquer l'activation.
- Expliquer pourquoi la gouvernance et l'ouverture empêchent les silos et l'enfermement.

## Résumé

- Les données alimentent les informations, la détection de tendances, la stratégie et l'IA.
- Base de données : données courantes d'application. Entrepôt : analyse organisée. Lac : données brutes de tout type.
- Les données viennent de première, deuxième ou troisième partie et peuvent être structurées, semi-structurées ou non structurées.
- La chaîne d'approvisionnement va de la genèse à l'activation.
- La gouvernance rend les données fiables ; l'ouverture empêche les silos et l'enfermement.
