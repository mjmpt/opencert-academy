---
id: aif-l-5.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-5.2
lang: fr
title: 'Gouvernance et conformité pour l''IA : services AWS, gouvernance des données et processus de gouvernance'
summary: Les services AWS qui soutiennent la gouvernance et la conformité (AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail, AWS Trusted
  Advisor), les stratégies de gouvernance des données pour l'IA et la conduite de revues de gouvernance avec des cadres tels que la Generative
  AI Security Scoping Matrix.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
  title: What is AWS Config?
  checked: 2026-11-24
  expect:
  - aws config
- url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
  title: What is Amazon Inspector?
  checked: 2026-11-24
  expect:
  - inspector
  - vulnerability
- url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
  title: What is AWS Artifact?
  checked: 2026-11-24
  expect:
  - artifact
  - compliance
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
  title: What is AWS CloudTrail?
  checked: 2026-11-24
  expect:
  - cloudtrail
- url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
  title: AWS Trusted Advisor
  checked: 2026-11-24
  expect:
  - trusted advisor
- url: https://aws.amazon.com/ai/generative-ai/security/scoping-matrix/
  title: Generative AI Security Scoping Matrix (AWS)
  checked: 2026-11-24
  expect:
  - scoping matrix
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
  title: AIF-C01 exam guide, Domain 5 (AWS)
  checked: 2026-11-24
  expect:
  - generative ai security scoping matrix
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
Un assureur européen mène onze projets d'IA en parallèle, allant d'un chatbot utilisé par les employés sur une application d'IA générative publique à un modèle de fraude personnalisé et un outil de synthèse de sinistres affiné sur Amazon Bedrock. La nouvelle directrice de la conformité ne trouve aucune liste centralisée de ces systèmes, aucun processus de revue commun et aucune preuve cohérente pour les auditeurs. Le conseil d'administration lui demande un programme de gouvernance de l'IA sous un trimestre : quels projets portent quels risques, ce que chacun doit démontrer, à quelle fréquence ils sont revus et quels services AWS produiront les preuves.
:::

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

### Analyse guidée de la gouvernance d’un système d’IA en évolution

Un inventaire de gouvernance est un registre de contrôle actif, pas un catalogue de noms de projets. Attribuez à chaque système d’IA un identifiant stable, un responsable comptable, une finalité opérationnelle, un modèle et un fournisseur, des catégories de données, une population d’utilisateurs, un compte de déploiement et une Région, ainsi qu’un niveau de cadrage actuel. Consignez si le système utilise un outil grand public, une application tierce, une API de modèle existante, un modèle ajusté ou un modèle entraîné par l’organisation. L’inventaire doit aussi indiquer quels systèmes ont une incidence sur les clients, lesquels utilisent des données personnelles ou réglementées et lesquels dépendent d’une vérification humaine. Un changement de périmètre d’un projet impose une nouvelle évaluation. L’ancien accord ne s’applique pas simplement parce que le nom du point de terminaison n’a pas changé.

Associez les sources de preuve aux questions auxquelles elles répondent. AWS Config peut consigner la configuration et évaluer des règles telles que le chiffrement du stockage et l’accès public. Inspector signale les vulnérabilités logicielles des ressources de calcul et des images prises en charge. CloudTrail consigne l’activité des API du compte, y compris les modifications de modèles et de garde-fous lorsque ces appels sont journalisés. Artifact fournit des rapports de conformité et des accords AWS à examiner par l’auditeur ; ce n’est pas le registre de l’activité API propre au client. Trusted Advisor met en évidence certains problèmes liés aux pratiques recommandées, comme les accès et les ressources inactives. Audit Manager peut aider à recueillir des preuves en continu et à les associer à un cadre de référence. Ces services ne remplacent pas un responsable chargé de décider si une constatation est pertinente et de la clôturer avec des justificatifs.

La gouvernance des données s’applique à l’ensemble de leur cycle de vie. Déterminez quelles données sources, requêtes, sorties, représentations vectorielles et journaux sont créés, qui peut les utiliser, où ils sont stockés et quand ils doivent être archivés ou supprimés. Définissez la durée de conservation avant de recueillir plus de données que nécessaire à l’activité. Vérifiez que les emplacements d’inférence et de stockage respectent les exigences contractuelles et légales. Limitez l’accès à chaque catégorie et conservez les journaux dans un emplacement protégé. Une règle de conservation doit pouvoir être vérifiée : documentez le processus de suppression, vérifiez qu’il couvre les copies ou les données dérivées, le cas échéant, et conservez la preuve de son exécution. Ne conservez pas les requêtes indéfiniment au seul motif qu’elles pourraient servir à une future évaluation de modèle.

L’effort de vérification doit tenir compte du risque et des changements. Un système à fort impact qui concerne les clients ou utilise des renseignements sensibles nécessite un responsable comptable, une vérification planifiée et une vérification après tout changement important, comme de nouvelles données, le réentraînement du modèle, un nouvel outil ou un nouveau groupe d’utilisateurs. La vérification technique peut porter sur les configurations, les accès, les évaluations, les vulnérabilités et les incidents. La vérification opérationnelle détermine si le système sert toujours sa finalité approuvée. La vérification juridique et éthique porte sur l’équité, la vie privée, les licences et les avis ou recours proposés aux personnes concernées. Les dossiers de formation montrent si le personnel connaît les usages autorisés et sait comment signaler un problème.

La matrice de cadrage de sécurité de l’IA générative aide les équipes à déterminer l’étendue de leur responsabilité dans une solution. Le profil de responsabilité d’un robot conversationnel public peut différer de celui d’une application utilisant l’API d’un modèle préentraîné. L’ajustement fin accroît le contrôle sur les données d’entraînement et la personnalisation du modèle ; entraîner un modèle à partir de zéro accroît encore la responsabilité. Le niveau de cadrage doit conduire à une liste de contrôles et de preuves, et ne doit pas devenir à lui seul un score de risque. Consignez quelle partie contrôle chaque couche et où le client doit appliquer des mesures de protection. Pour les applications externes, examinez les conditions du fournisseur et les données que les employés peuvent partager. Pour un système personnalisé, incluez la protection des données, la sécurité de l’application, l’évaluation, la surveillance et la responsabilité opérationnelle dans le plan de vérification.

Un comité de gouvernance doit pouvoir suivre une constatation depuis sa découverte jusqu’à sa clôture. Joignez l’identifiant du système, l’exigence, les éléments observés, le responsable, la date d’échéance, la décision, les mesures correctives et le résultat de la vérification. Pour toute constatation encore ouverte, indiquez pourquoi elle est temporairement acceptée et quand cette exception expire. Un état récapitulatif peut aider la direction à établir les priorités, mais le nombre affiché dans un tableau de bord ne prouve pas qu’une mesure corrective a été prise. Échantillonnez les fiches sous-jacentes et vérifiez que les preuves sont à jour, associées au bon compte et au bon système, et protégées contre les modifications non autorisées. Le programme de gouvernance reste ainsi utile entre les audits officiels au lieu de devenir un exercice documentaire trimestriel.

Les éléments examinés doivent être utiles au fonctionnement et proportionnés. Définissez quel signal déclenche une enquête, qui peut approuver une exception temporaire et comment l’équipe confirme qu’une modification a fonctionné. Une constatation critique d’Inspector peut exiger une intervention plus rapide qu’un paquet de faible gravité dans une image hors production, mais chacune doit tout de même avoir un responsable et une décision documentée. La conformité Config peut montrer qu’un compartiment reste privé, tandis qu’une vérification distincte des accès détermine si les entités autorisées sont appropriées. CloudTrail fournit le contexte de l’activité, mais le personnel doit savoir comment le rapprocher de l’inventaire des systèmes et du ticket de modification. Préparez un dossier de vérification à partir de preuves actuelles, contrôlez manuellement les mesures importantes et consignez les hypothèses non résolues. Si une catégorie de données, un fournisseur ou un groupe d’utilisateurs change, réexaminez la décision de gouvernance sans attendre la prochaine vérification prévue au calendrier.

:::predict Un outil de synthèse des demandes de remboursement a été approuvé comme application utilisant l’API d’un modèle préentraîné. L’équipe l’ajuste maintenant à partir des dossiers de demandes des clients et le réentraîne chaque mois, mais l’inventaire indique toujours le périmètre antérieur et une vérification annuelle. Que doit modifier le responsable de la conformité avant d’approuver la prochaine version ?
Mettez à jour l’inventaire et l’évaluation du cadrage pour tenir compte du modèle ajusté, des données client et du processus de réentraînement. Réévaluez les accès, le cycle de vie des données, la résidence, la conservation, les évaluations et les responsables de l’entraînement et du déploiement. Établissez une fréquence de vérification fondée sur le risque, qui inclut chaque réentraînement ou changement important, et recueillez les preuves actuelles des contrôles AWS concernés. Ne considérez pas que l’approbation antérieure de l’application couvre les nouvelles données et la personnalisation.
:::

:::warning Pièges courants
- **Absence d'inventaire.** Vous ne pouvez pas gouverner des systèmes d'IA que vous ignorez, y compris l'usage d'outils publics par le personnel.
- **Un seul processus de revue pour tous.** Adaptez l'effort au risque et au niveau de périmètre.
- **Confondre Artifact et CloudTrail.** Artifact fournit les rapports de conformité d'AWS ; CloudTrail journalise votre propre activité API.
- **Confondre Config et Inspector.** Config suit la conformité de configuration des ressources ; Inspector détecte les vulnérabilités logicielles.
- **Journaux sans règles de conservation.** Conservez ce que la politique et la loi exigent, protégez-le et supprimez-le selon le calendrier prévu.
:::

:::exam-lens Points clés de l'examen
- Associer AWS Config, Amazon Inspector, AWS Artifact, AWS CloudTrail et AWS Trusted Advisor aux besoins de gouvernance.
- Décrire les stratégies de gouvernance des données : cycle de vie, journalisation, résidence, surveillance, observation et conservation.
- Décrire les processus de gouvernance : politiques, cadence de revue, stratégies de revue, cadres, normes de transparence et formation.
- Utiliser la Generative AI Security Scoping Matrix pour situer une solution et ses responsabilités.
:::

## Résumé

- Config prouve la conformité de configuration, Inspector détecte les vulnérabilités, Artifact fournit les rapports AWS, CloudTrail enregistre l'activité et Trusted Advisor vérifie les bonnes pratiques.
- La gouvernance des données couvre le cycle de vie, la journalisation, la résidence, la surveillance et la conservation.
- Un programme de gouvernance nécessite un inventaire, des politiques, une cadence de revue fondée sur les risques et du personnel formé.
- La Scoping Matrix s'étend des applications grand public aux modèles auto-entraînés ; posséder davantage implique davantage de responsabilités.
- Les preuves issues des services AWS rendent les revues et les audits reproductibles.
