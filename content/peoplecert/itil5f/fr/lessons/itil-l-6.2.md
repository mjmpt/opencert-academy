---
id: itil-l-6.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-6.2]
lang: fr
title: "Gouvernance et capacité de l'IA"
summary: "Expliquez la gouvernance de l'IA et utilisez l'évaluation de capacité pour développer son usage de façon responsable dans le système de valeur."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "FAQ ITIL (PeopleCert)"
    checked: 2026-12-11
    expect: ["AI governance does not operate in isolation", "Complexity-Ready ITIL (Version 5)", "automate work, enhance decision-making", "designing, delivering, managing, and improving"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (ITIL)"
    checked: 2026-12-12
    expect: ["product and service lifecycle"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revue des risques liés à l'IA dans une banque de détail
Trois divisions d'une banque régionale adoptent rapidement des assistants d'IA, sans contrôle commun. En trois mois, le service client envoie des lettres de prêt rédigées par l'IA sans les vérifier, les achats collent des contrats fournisseurs confidentiels dans un outil public non approuvé et le marketing annonce d'importants gains de temps sans aucune trace d'audit. Le directeur des risques refuse à la fois l'interdiction générale et le libre accès. Il intègre la **gouvernance de l'IA** et l'**évaluation de la capacité IA selon ITIL** au système de valeur ITIL existant.
:::

## La gouvernance de l'IA s'intègre au système de valeur

La **gouvernance de l'IA** regroupe les responsabilités, politiques, niveaux de risque, règles de données et preuves de vérification qui encadrent la sélection, le déploiement, la surveillance et le retrait de l'IA dans les produits et services. Elle ne fonctionne pas isolément :

| Partie du système de valeur | Rôle dans la gouvernance de l'IA | Exemple pour la banque |
|---|---|---|
| **Principes directeurs** | Maintenir l'alignement sur la valeur, la visibilité, la simplicité et l'appétit pour le risque | Rechercher des résultats clients vérifiés plutôt que du battage médiatique |
| **Gouvernance** | Définir les niveaux de risque, les limites de confidentialité, les seuils d'approbation et les responsabilités | Laisser avancer les résumés internes peu risqués ; exiger une approbation pour les contenus clients ou réglementés |
| **Chaîne de valeur et pratiques** | Intégrer les contrôles aux flux de travail, contrats fournisseurs, revues de sécurité et journaux d'incident | La gestion des fournisseurs examine les conditions du modèle ; la sécurité de l'information contrôle les flux ; la gestion des incidents consigne les erreurs d'IA |
| **Amélioration continue** | Échantillonner la qualité réelle, financer les lacunes de capacité et retirer les usages insuffisants | Revoir le registre des cas d'usage chaque trimestre, élargir ceux qui sont prouvés et arrêter ceux qui sont inexacts |

Répartir les contrôles dans la gouvernance et les pratiques existantes évite de créer un comité central surchargé que les équipes contourneraient avec des outils parallèles. Trois pratiques ITIL peuvent traiter immédiatement les risques rencontrés par la banque :

- **Gestion de la sécurité de l'information** : définir les points d'accès d'entreprise approuvés et les règles de masquage, pour empêcher les achats d'envoyer des contrats confidentiels à des chatbots publics.
- **Gestion des fournisseurs** : examiner la conservation des données, l'exclusion de l'entraînement, le chiffrement et les conditions de sortie avant qu'une équipe ne s'abonne avec sa carte de paiement.
- **Gestion des incidents et des problèmes** : traiter une lettre client inventée ou une notation biaisée comme un défaut de service avec un responsable de cause racine, pas comme une bizarrerie du modèle.

Quand les contrôles de l'IA sont intégrés aux pratiques de service normales, les équipes suivent un chemin de gouvernance connu, de la proposition au retrait.

## Atelier de décision : développer l'IA en s'appuyant sur des preuves de capacité

Prenez deux décisions successives pour aider le directeur des risques de la banque à remplacer les essais non contrôlés par une capacité fiable et graduée.

```oca-lab
{
  "id": "itil-l-6-2-aigov-branch",
  "type": "branch",
  "title": "Mettre en place une gouvernance de l'IA graduée et vérifier la capacité",
  "prompt": "Prenez deux décisions de gouvernance successives pour maîtriser le risque IA sans bloquer une valeur commerciale légitime.",
  "trademark": "Exercice de gouvernance illustratif. ITIL est une marque déposée de PeopleCert. OpenCert Academy n'est ni affilié à PeopleCert ni approuvé par PeopleCert.",
  "start": "g1",
  "nodes": {
    "g1": {
      "prompt": "Étape 1 : une équipe a collé des contrats fournisseurs dans un outil public non approuvé et une autre a envoyé des lettres client rédigées par l'IA sans revue. Quel modèle de gouvernance le directeur des risques doit-il instaurer ?",
      "choices": [
        {
          "label": "Créer un registre central des cas d'usage avec des niveaux de risque explicites, des règles de données approuvées, des responsables nommés et des revues de qualité échantillonnées dans les pratiques du système de valeur existant",
          "outcome": "Gouvernance équilibrée qui permet l'usage",
          "verdict": "best",
          "explain": "Les niveaux de risque protègent les données réglementées et les clients tout en laissant avancer les assistances internes à faible risque. Ils évitent l'exposition irréfléchie et les contournements par des outils parallèles.",
          "next": "g2"
        },
        {
          "label": "Interdire tous les outils d'IA sans échéance jusqu'à la création d'un service autonome qui approuvera manuellement chaque invite",
          "outcome": "Crée des usages parallèles et bloque la valeur",
          "verdict": "avoid",
          "explain": "Une interdiction générale et des approbations centrales au cas par cas poussent les équipes vers des outils personnels non approuvés et empêchent les gains sûrs et vérifiables."
        }
      ]
    },
    "g2": {
      "prompt": "Étape 2 : une unité veut étendre son assistant au conseil hypothécaire réglementé dès le mois prochain. L'évaluation de capacité IA selon ITIL montre de bons outils et un leadership engagé, mais des données de faible qualité et aucun échantillonnage de l'exactitude. Que faut-il faire ?",
      "choices": [
        {
          "label": "Autoriser immédiatement l'extension, car les tests du fournisseur annoncent 96 % d'exactitude et la direction soutient le projet",
          "outcome": "Ignore le maillon de capacité le plus faible",
          "verdict": "avoid",
          "explain": "Les chiffres du fournisseur ne remplacent ni la qualité de vos données ni l'échantillonnage de vos résultats. Passer outre des données faibles multiplie les risques réglementaires."
        },
        {
          "label": "Suspendre l'extension au conseil réglementé, financer d'abord l'amélioration des données et l'échantillonnage, puis élargir le périmètre seulement lorsque les preuves en exploitation confirment un fonctionnement sûr",
          "outcome": "Progression de capacité guidée par les preuves",
          "verdict": "best",
          "explain": "Le modèle de capacité IA selon ITIL fait progresser l'adoption en renforçant le maillon évalué le plus faible, qu'il s'agisse des responsabilités, des données, des outils, des compétences ou des mesures, avant d'élargir à des usages plus risqués."
        }
      ]
    }
  }
}
```

## Utiliser le modèle de capacité IA selon ITIL pour guider l'investissement

Le **modèle de capacité IA selon ITIL** évalue si une unité peut exploiter l'IA de façon sûre dans les flux de valeur réels. Il couvre cinq piliers pratiques :

1. **Leadership et responsabilité** : chaque cas d'usage a-t-il un responsable métier, un niveau de risque et une autorité claire pour le suspendre ou le retirer ?
2. **Qualité et accès aux données** : les sources d'entraînement et de recherche sont-elles fiables, actuelles, protégées par des contrôles d'accès et exemptes de fuites de données sensibles ?
3. **Outils contrôlés** : les modèles approuvés sont-ils examinés par la sécurité de l'information et la gestion des fournisseurs, avec journalisation des invites et des réponses ?
4. **Compétences du personnel** : les équipes savent-elles vérifier un brouillon, repérer une hallucination et signaler un comportement inattendu ?
5. **Mesure des résultats et du risque** : l'équipe échantillonne-t-elle l'exactitude réelle, le coût des erreurs et l'impact client plutôt que de reprendre les chiffres publicitaires du fournisseur ?

Règle de progression : **le pilier de capacité le plus faible détermine la vitesse d'expansion sûre**, jamais la meilleure démonstration d'outil. Tenez un **registre des cas d'usage IA** vérifiable et revu chaque trimestre. Les responsables élargissent les usages lorsque les preuves tiennent et retirent les assistances dont la qualité ne se maintient pas.

### Revoir chaque trimestre le registre des cas d'usage IA de la banque

```text
Registre des cas d'usage IA de la banque régionale (revue du T2) :
- UC-01 Résumé des opérations internes : Faible | Resp. opérations | Exactitude 96 % -> Élargir l'accès
- UC-02 Vérification des clauses achats : Moyen | Resp. juridique | Point d'accès approuvé -> Surveiller
- UC-03 Lettres de prêt client : Élevé | Resp. crédit | Approbation humaine obligatoire active
- UC-04 Conseil hypothécaire : Suspendu | Données faibles, aucun échantillonnage -> Corriger avant extension
```

Chaque revue trimestrielle vérifie l'exactitude échantillonnée, le nombre d'incidents et la conformité des données. Les outils peu risqués et performants peuvent s'étendre progressivement. Les propositions à risque élevé, comme UC-04, restent bloquées tant que la qualité des données et les contrôles d'échantillonnage ne sont pas vérifiés.

### Associer les niveaux de risque à des contrôles précis

- **Niveau faible :** brouillons internes, recherche et résumés. Préautorisation sur des points d'accès d'entreprise approuvés, journalisation des invites et échantillonnage mensuel de l'exactitude. Le personnel suit une courte formation de 20 minutes sur le traitement des données.
- **Niveau moyen :** aide à la décision interne et revue de contrats fournisseurs. La sécurité de l'information vérifie les limites de données, la gestion des fournisseurs examine le contrat et une personne valide le résultat avant son inscription dans un enregistrement officiel.
- **Niveau élevé :** lettres clients, admissibilité au crédit et conseils hypothécaires réglementés. Exiger l'accord formel du responsable de service, des tests documentés sur les biais et les hallucinations, une approbation humaine avant chaque communication et un retour de secours immédiat si la qualité baisse.

La gradation évite les deux extrêmes. Une interdiction générale pousse des équipes pressées vers des outils personnels non évalués. Le libre-service uniforme peut envoyer des lettres de prêt non vérifiées dans les boîtes de réception des clients.

### Transformer les lacunes de capacité en travaux financés

Lorsque l'évaluation révèle un leadership motivé, mais des données de faible qualité et aucun échantillonnage, la banque finance des travaux d'amélioration continue au lieu d'autoriser un déploiement prématuré. Les responsables de données nettoient et étiquettent les règles hypothécaires. L'équipe Risque définit un jeu de 50 cas de référence. Le support enregistre les erreurs d'assistance IA dans la gestion des incidents. Ce n'est que lorsque l'exactitude interne et la conformité tiennent lors de deux cycles de test que le comité autorise un pilote limité.

### Retirer proprement un cas d'usage IA insuffisant

La gouvernance couvre aussi le retrait ordonné d'une assistance qui n'apporte plus de valeur nette. Si l'échantillonnage hebdomadaire révèle des hallucinations fréquentes, ou si la revue humaine prend plus de temps que l'outil n'en économise, le responsable consigne la décision de retrait dans le registre. Il révoque l'accès au point de terminaison avec la sécurité de l'information, informe les équipes et archive les journaux d'invites selon les règles de conservation. Traiter le retrait comme une étape normale du cycle de vie évite que des essais abandonnés créent des risques silencieux.

### Distinguer les réponses d'examen proches pour itil-6.2

- Rejetez les options qui isolent la gouvernance de l'IA dans un silo ou imposent une interdiction permanente qui encourage les usages parallèles.
- Préférez une gouvernance intégrée aux pratiques du système de valeur ITIL : gouvernance, gestion des fournisseurs, sécurité de l'information, incidents et problèmes, amélioration continue. Utilisez des niveaux de risque et un registre des cas d'usage.
- Lors d'une extension, renforcez le pilier évalué le plus faible à partir de preuves internes réelles, et non de chiffres avancés par le fournisseur.

:::predict Prédisez avant de vérifier : pourquoi faut-il encadrer les fournisseurs de modèles d'IA par les pratiques existantes de **gestion des fournisseurs** et de **sécurité de l'information**, plutôt que par des abonnements informels payés par les équipes ?
Les fournisseurs traitent des données de l'organisation, fixent des engagements de disponibilité et de prix et imposent des obligations de conservation et de conformité. Les pratiques ITIL existantes rendent exécutoires les contrats, les limites de données et les voies de traitement des incidents avant que des informations sensibles n'entrent dans l'outil.
:::

:::exam-lens Repères pour l'objectif itil-6.2 d'ITIL Foundation (Version 5)
- La gouvernance de l'IA s'intègre au système de valeur ITIL : politiques dans la gouvernance, exécution dans la chaîne de valeur et les pratiques, revues de qualité dans l'amélioration continue.
- Utilisez des niveaux de risque et un registre indiquant responsable, données, risque, exactitude échantillonnée et critères de retrait. Évitez l'interdiction générale et les permissions sans contrôle.
- Évaluez la capacité IA avant l'extension. Repérez et renforcez l'élément le plus faible à partir de preuves internes, jamais à partir d'une démonstration fournisseur seule.
:::
