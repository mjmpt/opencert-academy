---
id: cdl-l-3.1
exam: gcp-cdl
lang: fr
title: "Fondamentaux de l'IA et du ML : définitions, IA agentique, valeur métier, qualité des données et IA responsable"
summary: "En quoi l'IA, le ML, l'IA générative, l'analytique de données et la business intelligence diffèrent, où l'IA agentique transforme le travail, quels problèmes le ML résout, pourquoi la qualité des données décide de la réussite, et pourquoi une IA explicable et responsable compte."
---

## Scénario

Une banque de taille moyenne accorde des prêts aux petites entreprises à l'aide d'un recueil de 400 règles écrites à la main. Les règles ne détectent pas les nouvelles formes de fraude, rejettent de bons clients qui ne rentrent pas dans les anciennes catégories, et personne ne comprend vraiment comment elles interagissent. Le responsable des prêts veut « utiliser l'IA », le responsable de la conformité craint des décisions injustes, et l'équipe data indique que la moitié des dossiers de demande ont des champs manquants. Un comité de pilotage se réunit avec un seul point à l'ordre du jour : « Que peut réellement faire l'IA pour les prêts, et que faut-il qu'il soit vrai avant de lui faire confiance ? »

Cet objectif couvre le vocabulaire, les cas d'usage métier, la qualité des données et l'IA responsable. Il porte sur le jugement, pas sur les mathématiques.

## Ce qu'il faut savoir

### Cinq termes que l'examen distingue

- **Intelligence artificielle (IA)** : le vaste domaine qui consiste à construire des systèmes capables d'accomplir des tâches qui exigent normalement l'intelligence humaine, comme comprendre le langage, reconnaître des images ou prendre des décisions.
- **Apprentissage automatique (machine learning, ML)** : un sous-ensemble de l'IA dans lequel les systèmes apprennent des régularités à partir des données, au lieu de suivre des règles écrites par une personne. Vous montrez au système des milliers de prêts passés et leurs issues, et il apprend quelles régularités prédisent le remboursement.
- **IA générative (gen AI)** : IA qui crée de nouveaux contenus, comme du texte, des images, du code ou de l'audio, à partir de régularités apprises sur de grandes quantités de données. Les grands modèles de langage comme Gemini sont génératifs.
- **Analytique de données** : examiner des données pour trouver des régularités et répondre à des questions, comme « quelles régions ont le plus de retards de paiement ? ». Elle décrit et explique ; elle n'apprend pas forcément et ne prédit pas nécessairement.
- **Business intelligence (BI)** : les outils et pratiques qui transforment les données en rapports et tableaux de bord pour les décideurs, comme un tableau de bord hebdomadaire des prêts dans Looker.

Un test rapide : si un système rédige un résumé, c'est de l'IA générative. S'il prédit un nombre ou une catégorie à partir de régularités apprises, c'est du ML. Si une personne construit un graphique pour répondre à une question, c'est de l'analytique et de la BI.

### Comment l'IA agentique transforme le travail

Les systèmes d'**IA agentique** poursuivent des objectifs avec une certaine autonomie : ils planifient des étapes, utilisent des outils et des données, et agissent, sous la supervision d'humains. Le guide de l'examen cite les domaines où les agents changent le travail :

- **Productivité des équipes** : les agents rédigent des documents, résument des réunions et remplissent des formulaires.
- **Support client** : les agents répondent aux questions, vérifient l'état d'un compte et transmettent les cas complexes à des personnes.
- **Expériences de vente** : les agents recherchent des prospects et personnalisent les offres.
- **Innovation produit** : les agents aident les équipes à prototyper et tester des idées plus vite.
- **Opérations** : les agents surveillent les systèmes, ouvrent des tickets et exécutent les corrections de routine.
- **Recherche** : les agents cherchent, lisent et comparent de grands volumes d'informations.

À la banque, un agent de prise en charge des demandes de prêt pourrait collecter les documents auprès du demandeur, vérifier qu'ils sont complets, et préparer un dossier pour l'analyste de risque.

### Avantages des offres d'IA de Google Cloud

Le guide énumère les atouts que Google revendique : la meilleure infrastructure pour l'IA (AI Hypercomputer, avec GPU et TPU), un cloud de données prêt pour l'IA (BigQuery et services associés), des modèles de première partie (1P) évolués comme Gemini, une plateforme de développement d'IA tout-en-un (Gemini Enterprise Agent Platform), et des agents et applications d'IA préconstruits.

### Problèmes que le ML peut résoudre

Le ML apporte de la valeur lorsque les règles sont difficiles à écrire ou lorsque les données sont trop volumineuses pour des personnes :

- **Remplacer ou simplifier les systèmes à base de règles** : les 400 règles de prêt deviennent un seul modèle qui apprend des issues et est réentraîné quand les régularités changent.
- **Tirer des informations de grands jeux de données**, structurés (transactions) et non structurés (courriels, documents numérisés, images).
- **Passer à l'échelle des décisions métier** : un modèle peut évaluer des milliers de demandes par heure avec une logique constante.

De bons candidats au ML ont un objectif clair, assez de données historiques pertinentes, et une décision qui se répète souvent.

### La qualité des données fait la réussite

Un modèle apprend ce que montrent les données, y compris leurs erreurs. Le guide cite six dimensions de la qualité des données :

| Dimension | Question posée | Exemple de problème dans les prêts |
|---|---|---|
| Complétude | Toutes les données requises sont-elles présentes ? | La moitié des demandes n'ont pas de chiffre d'affaires annuel |
| Unicité | Chaque enregistrement est-il consigné une seule fois ? | Le même demandeur apparaît trois fois |
| Actualité | Les données sont-elles assez récentes ? | Les scores de crédit ont un an |
| Validité | Les données suivent-elles le format et les règles attendus ? | Dates dans trois formats, montants de prêt négatifs |
| Exactitude | Les données reflètent-elles la réalité ? | Codes sectoriels erronés saisis à la main |
| Cohérence | Les données concordent-elles entre les systèmes ? | Le CRM et le système de prêt affichent des adresses différentes |

Une mauvaise qualité conduit à de mauvaises prédictions, à des résultats injustes et à une perte de confiance. Corriger les données prend souvent plus de temps que construire le modèle, et cela en vaut la peine.

### IA explicable et IA responsable

- **IA explicable** : les personnes peuvent comprendre pourquoi un modèle est arrivé à un résultat, comme les facteurs qui ont fait monter ou baisser un score de prêt. Les régulateurs, les clients et le personnel ont souvent besoin de cette explication.
- **IA responsable** : concevoir et utiliser une IA équitable, sûre, responsable, respectueuse de la vie privée et transparente. Google publie des principes d'IA et des pratiques d'IA responsable à cet effet.

Les conséquences pour l'entreprise sont concrètes. Un modèle injuste ou inexplicable peut entraîner des amendes réglementaires, des procès, une atteinte à la réputation et une perte de confiance des clients. Une démarche responsable comprend des tests de biais, la présence d'humains dans la boucle pour les décisions à fort impact, la documentation des données et des modèles, et le suivi des résultats après la mise en production.

## Comment cela fonctionne en pratique

Le comité de pilotage rédige une liste de contrôle de préparation avant de construire un modèle.

```text
Préparation à l'IA : prêts aux petites entreprises
Objectif    Prédire le risque de non-remboursement pour aider (sans remplacer) les analystes de risque
Type        Classification ML (remboursé / défaut) ; IA générative pour les résumés de dossiers
Données     5 ans de demandes + issues
Corrections de qualité avant l'entraînement
  complétude    reconstituer le chiffre d'affaires à partir des documents fiscaux, ou exclure le champ
  unicité       fusionner les demandeurs en double par numéro fiscal
  actualité     rafraîchir les données de crédit au moment de la demande
  validité      imposer un seul format de date, rejeter les montants négatifs
  cohérence     le CRM fait référence pour les adresses
IA responsable
  test de biais par région, ancienneté de l'entreprise, profil des dirigeants (lorsque la loi le permet)
  explication des principaux facteurs présentée à l'analyste pour chaque score
  décision humaine pour tous les refus ; voie de recours pour les demandeurs
  suivi mensuel de la dérive
Réussite    moins de défauts, décisions plus rapides, pas de hausse des réclamations
```

### Ce qui change pour la banque

Les analystes de risque reçoivent un score de risque avec les principales raisons, ainsi qu'un résumé généré de chaque dossier. Ils prennent toujours la décision. Les approbations des cas clairs se font plus vite ; les cas limites reçoivent davantage d'attention humaine. La conformité peut montrer aux régulateurs comment les décisions sont prises.

### Pourquoi la liste de contrôle vient en premier

Le comité résiste à la pression de « simplement essayer un modèle ». Si les données ont des lacunes, le modèle les apprendra. Si personne ne peut expliquer un refus, la banque ne peut pas le défendre. Faire ce travail d'abord est ce qui distingue un projet d'IA utile d'une expérience coûteuse.

## Pièges courants

- **Utiliser IA et ML comme synonymes.** Le ML est une partie de l'IA ; l'IA générative en est un type.
- **Appeler IA un tableau de bord.** Les rapports et les graphiques relèvent de l'analytique et de la BI, sauf si un modèle apprend ou génère.
- **Entraîner un modèle sur des données sales.** Des enregistrements manquants, dupliqués ou périmés produisent des résultats faux et injustes.
- **Sauter l'explication pour les décisions à fort impact.** Prêts, recrutement et santé exigent des décisions que les personnes peuvent expliquer.
- **Laisser des agents agir sans supervision.** Gardez des humains dans la boucle là où les erreurs coûtent cher.

## Points clés de l'examen

- Distinguer IA, ML, IA générative, analytique de données et business intelligence.
- Reconnaître comment l'IA agentique transforme la productivité, le support, la vente, l'innovation, les opérations et la recherche.
- Identifier de bons cas d'usage du ML : remplacer des règles, tirer des informations de grands volumes de données, passer à l'échelle des décisions.
- Citer les six dimensions de la qualité des données et expliquer pourquoi elles comptent.
- Expliquer le risque métier d'une IA qui n'est ni explicable ni responsable.

## Résumé

- L'IA est le vaste domaine ; le ML apprend à partir des données ; l'IA générative crée du contenu.
- L'analytique et la BI décrivent et rapportent ; elles n'ont pas besoin d'apprendre.
- L'IA agentique planifie et agit vers des objectifs, sous supervision humaine.
- Le ML remplace des règles complexes, trouve des informations dans de grandes données et passe à l'échelle des décisions.
- Qualité des données : complétude, unicité, actualité, validité, exactitude, cohérence.
- Une IA responsable et explicable protège les clients, la confiance et la conformité.
