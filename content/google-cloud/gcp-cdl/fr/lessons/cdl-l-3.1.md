---
id: cdl-l-3.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.1]
lang: fr
title: "Fondamentaux de l'IA et du ML : définitions, IA agentique, valeur métier, qualité des données et IA responsable"
summary: "En quoi l'IA, le ML, l'IA générative, l'analytique de données et la business intelligence diffèrent, où l'IA agentique transforme le travail, quels problèmes le ML résout, pourquoi la qualité des données décide de la réussite, et pourquoi une IA explicable et responsable compte."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-artificial-intelligence
    title: "What is artificial intelligence (AI)? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning", "generative"]
  - url: https://cloud.google.com/learn/what-is-machine-learning
    title: "What is machine learning? (Google Cloud)"
    checked: 2026-11-24
    expect: ["machine learning"]
  - url: https://cloud.google.com/discover/what-is-agentic-ai
    title: "What is agentic AI? (Google Cloud)"
    checked: 2026-11-24
    expect: ["agentic AI"]
  - url: https://cloud.google.com/responsible-ai
    title: "Responsible AI (Google Cloud)"
    checked: 2026-11-24
    expect: ["responsible"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue du comité : remplacer 400 règles fragiles de prêt
Une banque commerciale de taille moyenne accorde des prêts aux petites entreprises avec un ancien moteur de 400 règles `if/then` écrites à la main. Ces règles ratent de nouvelles formes de fraude, refusent des jeunes entreprises qualifiées qui ne franchissent pas des seuils rigides et frustrent les analystes incapables d'expliquer des interactions contradictoires. La direction demande d'« ajouter de l'IA », mais la conformité craint des décisions injustes et l'équipe de données indique que la moitié des dossiers historiques n'a pas de chiffre d'affaires. Avant d'investir, le comité demande des règles claires sur les problèmes que l'IA peut résoudre et les conditions de confiance.
:::

## Distinguer cinq notions évaluées à l'examen

Un vocabulaire précis évite d'acheter la mauvaise solution ou de présenter un tableau BI comme de l'IA :

- **Intelligence artificielle (IA)** : discipline générale de création de logiciels capables de tâches qui demandent une intelligence proche de celle des humains, comme comprendre une langue, interpréter une image ou raisonner entre plusieurs options.
- **Machine learning (ML, apprentissage automatique)** : sous-domaine de l'IA où des algorithmes apprennent des tendances prédictives à partir de données historiques au lieu de suivre des règles codées à la main. En leur montrant cinq ans de demandes de prêt et de remboursements, un modèle peut apprendre des liens subtils avec le risque.
- **IA générative** : IA qui crée du nouveau contenu, comme du texte, des résumés, des images, du son ou du code, à partir de motifs appris sur de grands corpus. La famille Gemini de Google en est un exemple.
- **Analyse des données** : étude de jeux historiques ou en direct pour trouver des tendances et répondre à des questions, comme « quelles régions voient augmenter les retards de paiement ? »
- **Informatique décisionnelle (BI)** : plateformes et pratiques qui transforment des données préparées en rapports périodiques, indicateurs et tableaux interactifs pour les décideurs, par exemple avec Looker.

Test opérationnel rapide : **rédiger un résumé = IA générative** ; **prédire une probabilité ou une catégorie à partir de données apprises = ML** ; **visualiser des tendances dans un tableau de bord = analyse ou BI**.

## Comment l'IA agentique transforme le travail quotidien

L'**IA agentique** va au-delà d'une réponse à une seule invite. Elle poursuit des objectifs en plusieurs étapes avec une autonomie encadrée : planifier, appeler des outils et API approuvés, évaluer les résultats et transmettre les exceptions à des personnes. Son impact touche six fonctions métier :

- **Productivité des équipes** : rédiger des propositions, résumer des réunions et organiser des formulaires.
- **Assistance client** : vérifier une commande, diagnostiquer un problème courant et confier un litige complexe à un agent humain.
- **Expérience commerciale** : rechercher des comptes potentiels et adapter le contexte d'une prise de contact.
- **Innovation produit** : accélérer le prototypage, les simulations et les tests de code.
- **Opérations** : trier des alertes de supervision, ouvrir des tickets structurés et exécuter des procédures approuvées.
- **Recherche** : synthétiser de grands corpus de documents internes et de dossiers réglementaires.

Google Cloud regroupe cinq atouts derrière ces capacités : **AI Hypercomputer** avec GPU et TPU, un **cloud de données prêt pour l'IA** comme BigQuery, les modèles de pointe de Google (**Gemini**), la plateforme unifiée **Gemini Enterprise Agent Platform**, ainsi que des applications et agents IA préconstruits.

## Quand le ML crée de la valeur et les six dimensions de qualité

Le machine learning est pertinent pour **remplacer des règles fragiles**, **extraire des tendances de très grands jeux structurés ou non structurés** ou **appliquer de façon cohérente des décisions répétées** à des milliers de requêtes par heure.

Même le meilleur algorithme répète les défauts de ses données d'entraînement. Évaluez six **dimensions de qualité** :

| Dimension | Question de contrôle | Exemple de prêt |
|---|---|---|
| **Complétude** | Tous les champs obligatoires sont-ils remplis ? | La moitié des demandes n'indique pas le revenu annuel |
| **Unicité** | Chaque entité est-elle enregistrée une seule fois ? | Un demandeur apparaît dans trois dossiers |
| **Actualité** | Les données sont-elles assez récentes pour la décision ? | Le score du bureau de crédit date de 12 mois |
| **Validité** | Les valeurs respectent-elles les formats et règles attendus ? | Dates au format variable ou montant négatif |
| **Exactitude** | La valeur enregistrée correspond-elle à la réalité ? | Code sectoriel saisi incorrectement |
| **Cohérence** | Les systèmes s'accordent-ils sur la valeur ? | CRM et grand livre indiquent des adresses différentes |

Corriger la qualité prend souvent plus de temps que l'entraînement initial et apporte une meilleure valeur métier.

## IA explicable et responsable dans les secteurs réglementés

- **IA explicable** : indique *quelles caractéristiques d'entrée* ont guidé une prédiction. Elle peut faire ressortir le ratio dette-revenu et l'historique de retards à l'origine d'un score, pour que l'analyste, l'auditeur et le demandeur puissent vérifier le raisonnement.
- **IA responsable** : gouverne l'équité, la sécurité, la confidentialité, la transparence et la responsabilité pendant la conception, les essais et la surveillance en production.

Omettre l'explicabilité ou les tests de biais crée des conséquences concrètes : amendes, procès pour discrimination, atteinte à la réputation et perte de confiance. Les déploiements responsables testent les groupes protégés quand la loi le permet, gardent un **humain dans la boucle** pour les décisions défavorables avec voie d'appel claire, documentent la provenance des données et suivent la **dérive du modèle** quand l'économie change.

:::predict Une analyste crée dans Looker un tableau qui calcule le taux de défaut mensuel par région et l'appelle « notre nouveau modèle IA de crédit ». En quoi cela diffère-t-il du vrai ML ?
Un tableau résume des faits passés selon des formules déterministes : c'est de **l'analyse ou de la BI**. Le **machine learning** entraîne un algorithme sur des résultats antérieurs pour prédire automatiquement les probabilités de remboursement de nouveaux demandeurs.
:::

## Liste de préparation IA de la banque avant l'entraînement

```text
Initiative : aide à la décision pour les prêts aux petites entreprises
Portée : score de risque ML (remboursement ou défaut) et résumé gen AI du dossier
Données : 5 ans de demandes associées à des résultats de remboursement vérifiés

Qualité des données avant entraînement :
  Complétude  -> compléter le revenu depuis les déclarations fiscales ou exclure le champ
  Unicité     -> dédupliquer les demandeurs par identifiant fiscal
  Actualité   -> actualiser le bureau de crédit lors de la demande
  Validité    -> normaliser les dates ISO et rejeter les montants négatifs
  Cohérence   -> désigner le CRM comme source de référence pour les adresses

Garde-fous d'IA responsable :
  Tester l'équité par région et ancienneté d'entreprise
  Afficher les facteurs principaux avec chaque score d'analyste
  Un agent humain approuve ou refuse chaque demande, voie d'appel documentée
  Suivi mensuel de la dérive de précision et des réclamations
```

Les analystes reçoivent plus vite un score cohérent et un résumé concis, tout en gardant la responsabilité de la décision de crédit finale.

## Relier directement la qualité des données au retour et à la conformité

Les dirigeants sous-estiment souvent l'effet cumulatif des défauts de données en production. Les revenus manquants (**complétude**) biaisent les scores contre de jeunes entreprises. Les lignes en double (**unicité**) faussent les taux de défaut. Les relevés de crédit anciens (**actualité**) cachent une difficulté récente. Les adresses différentes (**cohérence**) déclenchent de faux signaux de fraude. Corriger les six dimensions aide déjà les tableaux BI et rapports réglementaires, avant même l'entraînement ML.

Un **comité de revue IA responsable** réunissant responsables produit, conformité, sécurité et données rend la gouvernance pratique. Avant le lancement, chaque modèle à fort impact ou flux **d'IA agentique** passe quatre contrôles : objectif et limites documentés, qualité et provenance des données vérifiées, équité et explicabilité évaluées, surveillance en direct de la dérive, des escalades et des appels.

Enfin, investissez dans la **gestion du changement**. Les analystes de crédit, agents de support et cliniciens font confiance aux recommandations seulement s'ils comprennent pourquoi un score est signalé et gardent un moyen simple de le remplacer par leur jugement métier. Le retour sur chaque prédiction remplacée aide à repérer biais cachés, règles périmées et évolution des profils clients. Une documentation claire sur les entrées, limites et voies d'escalade rassure direction et régulateurs lors d'un déploiement progressif.

:::warning Ne vous précipitez pas vers l'entraînement sur des données incorrectes ou l'automatisation de décisions défavorables
Un entraînement sur des dossiers incomplets, dupliqués ou périmés inscrit les erreurs historiques dans le logiciel de production. Gardez une **supervision humaine** pour les approbations ou refus importants, le recrutement et les recommandations médicales.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-3.1
Distinguez **IA**, **ML**, **IA générative**, **analyse des données** et **BI**. Reconnaissez les domaines où l'**IA agentique** transforme productivité, assistance, vente, innovation, opérations et recherche. Mémorisez les six dimensions de qualité (**complétude, unicité, actualité, validité, exactitude, cohérence**) et expliquez les enjeux métier de l'**IA explicable et responsable**.
:::
