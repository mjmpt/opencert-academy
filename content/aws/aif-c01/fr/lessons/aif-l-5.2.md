---
id: aif-l-5.2
exam: aif-c01
lang: fr
title: "Gouvernance et conformité pour l'IA : services AWS, gouvernance des données et processus de gouvernance"
summary: "Les services AWS qui soutiennent la gouvernance et la conformité (AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail, AWS Trusted Advisor), les stratégies de gouvernance des données pour l'IA et la conduite de revues de gouvernance avec des cadres tels que la Generative AI Security Scoping Matrix."
---

## Scénario

Un assureur européen mène onze projets d'IA en parallèle, allant d'un chatbot utilisé par les employés sur une application d'IA générative publique à un modèle de fraude personnalisé et un outil de synthèse de sinistres affiné sur Amazon Bedrock. La nouvelle directrice de la conformité ne trouve aucune liste centralisée de ces systèmes, aucun processus de revue commun et aucune preuve cohérente pour les auditeurs. Le conseil d'administration lui demande un programme de gouvernance de l'IA sous un trimestre : quels projets portent quels risques, ce que chacun doit démontrer, à quelle fréquence ils sont revus et quels services AWS produiront les preuves.

## Ce qu'il faut savoir

### Services AWS pour la gouvernance et la conformité

| Service | Ce qu'il fait | Usage pour la gouvernance IA |
|---|---|---|
| AWS Config | Enregistre les configurations des ressources et leurs changements, les évalue par rapport à des règles | Prouver que les buckets contenant des données d'entraînement restent chiffrés et privés ; détecter toute dérive par rapport aux paramètres approuvés |
| Amazon Inspector | Gestion automatisée des vulnérabilités pour EC2, les images de conteneurs et les fonctions Lambda | Identifier les paquets vulnérables dans les conteneurs et fonctions qui exécutent les applications d'IA |
| AWS Artifact | Portail en libre-service pour les rapports et accords de conformité AWS | Télécharger les rapports d'audit AWS (tels que les rapports SOC et ISO) pour vos auditeurs |
| AWS CloudTrail | Enregistre l'activité des API dans vos comptes | Qui a invoqué quel modèle, modifié un garde-fou ou lancé une tâche d'entraînement |
| AWS Trusted Advisor | Contrôle vos comptes selon les bonnes pratiques en matière de sécurité, coût, performance et tolérance aux pannes | Signaler les accès ouverts, l'absence de MFA, les ressources inactives |

AWS Audit Manager peut également collecter des preuves en continu et les relier à des cadres de conformité.

### Stratégies de gouvernance des données

- **Cycle de vie des données** : définir comment les données sont créées, utilisées, archivées et supprimées, y compris les données d'entraînement, les prompts, les sorties et les embeddings.
- **Journalisation** : enregistrer les accès et les interactions avec les modèles (CloudTrail, journalisation des invocations de modèle) dans un stockage protégé.
- **Résidence des données** : conserver les données dans les Régions exigées par la loi ou le contrat ; vérifier où l'inférence peut être acheminée.
- **Surveillance (monitoring)** : surveiller en continu les configurations, les accès et le comportement des modèles.
- **Observation** : examiner les tendances d'utilisation, les sorties et les incidents pour repérer de nouveaux risques.
- **Conservation (retention)** : conserver les données et journaux uniquement pendant la durée nécessaire et requise, puis les supprimer.

### Processus de gouvernance

- **Politiques** : règles écrites sur l'utilisation acceptable de l'IA, les modèles et fournisseurs approuvés, les classes de données autorisées, les exigences de supervision humaine.
- **Cadence de revue** : fréquence d'examen de chaque système, fondée sur le risque, par exemple trimestrielle pour un risque élevé, annuelle pour un risque faible, et à chaque changement majeur.
- **Stratégies de revue** : revue technique (sécurité, résultats d'évaluation), revue métier (atteinte toujours effective des objectifs), revue juridique et éthique (équité, propriété intellectuelle, confidentialité).
- **Cadres de gouvernance** : méthodes structurées pour classifier et évaluer les systèmes d'IA. L'examen cite la **Generative AI Security Scoping Matrix** d'AWS.
- **Normes de transparence** : Model Cards, mentions informant les utilisateurs que l'IA est utilisée, politiques publiées.
- **Exigences de formation des équipes** : le personnel qui développe ou utilise l'IA doit être formé aux politiques, aux risques et à ses responsabilités.

### La Generative AI Security Scoping Matrix

La matrice classe l'usage de l'IA générative selon la part de la solution que vous détenez, depuis l'utilisation de l'application d'un tiers jusqu'à la construction de votre propre modèle. Plus vous possédez d'éléments, plus vous assumez de travail de sécurité et de gouvernance.

| Périmètre (Scope) | Description | Exemple |
|---|---|---|
| 1 Application grand public | Utiliser un service d'IA générative public | Des collaborateurs utilisent un chatbot public |
| 2 Application d'entreprise | Utiliser une application métier tierce intégrant des fonctions d'IA générative | Outil SaaS avec IA intégrée |
| 3 Modèles pré-entraînés | Construire votre application sur un FM existant via une API | Application appelant un FM dans Amazon Bedrock |
| 4 Modèles affinés (fine-tuned) | Personnaliser un FM avec vos données | Outil de synthèse de sinistres affiné |
| 5 Modèles auto-entraînés | Entraîner votre propre modèle de zéro | Modèle entraîné uniquement sur vos propres données |

Pour les périmètres 1 et 2, la gouvernance porte sur la politique d'utilisation, les données partagées et les conditions du fournisseur. Pour les périmètres 3 à 5, vous assumez aussi la sécurité applicative, la protection des données, la personnalisation du modèle, l'évaluation et une plus grande part de l'exploitation.

## Comment cela fonctionne en pratique

La directrice de la conformité élabore le programme de gouvernance de l'IA.

```text
Programme de gouvernance IA (note au conseil GOV-2026-04)

1. Inventaire (les 11 systèmes) avec niveau Scoping Matrix, propriétaire, classes de données, risque
   ID   Système                       Périmètre  Risque  Cadence de revue
   A01  Chatbot public collaborateurs 1          Moyen   6 mois + politique d'usage
   A04  CRM avec brouillons e-mail IA 2          Moyen   6 mois + revue fournisseur
   A06  Q&R sinistres sur Bedrock     3          Élevé   Trimestrielle
   A07  Outil synthèse affiné         4          Élevé   Trimestrielle + au réentraînement
   A09  Modèle fraude (SageMaker)     5          Élevé   Trimestrielle + au réentraînement

2. Politiques : usage acceptable, liste de modèles approuvés, aucune donnée client dans
   les outils de périmètre 1, revue humaine pour les décisions affectant les clients

3. Preuves (par compte AWS)
   Règles AWS Config : chiffrement S3, aucun bucket public, CloudTrail activé
   Trail d'organisation CloudTrail -> compte central d'archivage des journaux
   Journalisation des invocations de modèle Bedrock pour A06, A07 (chiffrée, conservation 1 an)
   Inspector sur tous les conteneurs et fonctions Lambda des apps IA
   Vérifications de sécurité Trusted Advisor passées en revue chaque mois
   Rapports AWS Artifact fournis aux auditeurs externes

4. Gouvernance des données : Régions UE uniquement ; conservation : prompts 1 an, données
   d'entraînement selon contrat ; procédure de suppression testée deux fois par an

5. Formation : tout le personnel des projets IA suit le cours politique IA chaque année
```

### Une revue trimestrielle pour A07

Le dossier de revue contient : la Model Card et les derniers résultats d'évaluation, la conformité Config du bucket de données d'entraînement, les enregistrements CloudTrail indiquant qui a modifié le modèle personnalisé ou le garde-fou, les constats Inspector pour les conteneurs applicatifs (aucun critique ouvert), un échantillon de sorties examinées par des experts sinistres et les incidents depuis la dernière revue. Le comité approuve, approuve sous réserve d'actions ou suspend.

## Pièges courants

- **Absence d'inventaire.** Vous ne pouvez pas gouverner des systèmes d'IA que vous ignorez, y compris l'usage d'outils publics par le personnel.
- **Un seul processus de revue pour tous.** Adaptez l'effort au risque et au niveau de périmètre.
- **Confondre Artifact et CloudTrail.** Artifact fournit les rapports de conformité d'AWS ; CloudTrail journalise votre propre activité API.
- **Confondre Config et Inspector.** Config suit la conformité de configuration des ressources ; Inspector détecte les vulnérabilités logicielles.
- **Journaux sans règles de conservation.** Conservez ce que la politique et la loi exigent, protégez-le et supprimez-le selon le calendrier prévu.

## Points clés de l'examen

- Associer AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail et AWS Trusted Advisor aux besoins de gouvernance.
- Décrire les stratégies de gouvernance des données : cycle de vie, journalisation, résidence, surveillance, observation et conservation.
- Décrire les processus de gouvernance : politiques, cadence de revue, stratégies de revue, cadres, normes de transparence et formation.
- Utiliser la Generative AI Security Scoping Matrix pour situer une solution et ses responsabilités.

## Résumé

- Config prouve la conformité de configuration, Inspector détecte les vulnérabilités, Artifact fournit les rapports AWS, CloudTrail enregistre l'activité et Trusted Advisor vérifie les bonnes pratiques.
- La gouvernance des données couvre le cycle de vie, la journalisation, la résidence, la surveillance et la conservation.
- Un programme de gouvernance nécessite un inventaire, des politiques, une cadence de revue fondée sur les risques et du personnel formé.
- La Scoping Matrix s'étend des applications grand public aux modèles auto-entraînés ; posséder davantage implique davantage de responsabilités.
- Les preuves issues des services AWS rendent les revues et les audits reproductibles.
