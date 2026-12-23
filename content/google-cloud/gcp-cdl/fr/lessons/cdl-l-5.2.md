---
id: cdl-l-5.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-5.2]
lang: fr
title: "Google dans votre équipe de sécurité : défense en profondeur, renseignement sur les menaces et sécurité de l'IA"
summary: "Comment Google Cloud sécurise chaque couche de la pile d'IA, ce qu'apportent Google Threat Intelligence, Security Command Center et Google Security Operations, la valeur d'une infrastructure sécurisée dès la conception, et les outils de sécurité de l'IA comme Gemini dans Google Security Operations, AI Protection et Model Armor."
origin: ai-draft
sources:
  - url: https://cloud.google.com/security/products/threat-intelligence
    title: "Google Threat Intelligence (Google Cloud)"
    checked: 2026-11-24
    expect: ["Mandiant", "VirusTotal"]
  - url: https://cloud.google.com/security-command-center/docs/security-command-center-overview
    title: "Security Command Center overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Security Command Center"]
  - url: https://cloud.google.com/chronicle/docs/secops/secops-overview
    title: "Google Security Operations overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Google Security Operations"]
  - url: https://cloud.google.com/security-command-center/docs/model-armor-overview
    title: "Model Armor overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Model Armor", "prompt injection"]
  - url: https://cloud.google.com/docs/security/infrastructure/design
    title: "Google infrastructure security design overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["infrastructure", "Titan"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Trois ingénieurs sécurité pour protéger une jeune entreprise IA de santé
Une jeune entreprise de santé en forte croissance n'a que trois ingénieurs sécurité, mais exploite des dossiers cliniques sensibles et un nouveau chatbot Gemini destiné aux patients. La file d'alertes hebdomadaire dépasse 4 000 éléments et un bucket de test Cloud Storage est resté public pendant vingt-quatre heures. La RSSI demande au conseil : « Nous ne pouvons pas recruter trente analystes SOC du jour au lendemain. Comment les couches et plateformes intégrées de Google Cloud peuvent-elles multiplier l'efficacité de notre équipe ? »
:::

## Défense en profondeur dans l'infrastructure et la pile IA de Google

La **défense en profondeur** superpose des couches indépendantes afin qu'une défaillance unique n'expose pas les ressources essentielles. Google construit une infrastructure **sécurisée dès la conception** : centres physiques renforcés, serveurs et équipements réseau conçus sur mesure, et puces comme **Titan** qui vérifient l'intégrité cryptographique au démarrage. Le client hérite automatiquement de cette fondation.

Google étend cette approche à **cinq couches de la pile IA** :

- **Infrastructure** : matériel vérifié par Titan, grappes TPU et GPU, réseaux isolés.
- **Données** : chiffrement par défaut, moindre privilège IAM et masquage DLP **Sensitive Data Protection**.
- **Modèles** : protection contre altération, extraction et réglage non autorisé.
- **Plateforme** : IAM, journaux et garde-fous VPC dans **Gemini Enterprise Agent Platform**.
- **Agents** : autorisations d'outils strictes et inspection en direct des invites et sorties avec **Model Armor**.

```oca-walkthrough
{
  "id": "cdl-5-2-defense-in-depth-flow",
  "mode": "flow",
  "title": "Défense en profondeur Google Cloud et couches de protection IA",
  "caption": "Suivez les protections indépendantes depuis le matériel vérifié par Titan jusqu'à la posture, Model Armor et la détection SecOps corrélée.",
  "trademark": "Architecture de sécurité illustrative pour Google Cloud Digital Leader. Google Cloud, Titan, Security Command Center, Model Armor et Google Security Operations sont des marques de Google LLC. OpenCert Academy n'est pas affiliée à Google.",
  "nodes": [
    { "id": "infra", "label": "Matériel et infrastructure Titan" },
    { "id": "posture", "label": "Security Command Center" },
    { "id": "ai", "label": "Model Armor et protection IA" },
    { "id": "secops", "label": "Google SecOps et Gemini" }
  ],
  "steps": [
    {
      "label": "1. Fondation sécurisée dès la conception",
      "note": "Centres propriétaires, réseau personnalisé et puces Titan vérifient automatiquement l'intégrité cryptographique avant le démarrage des VM client.",
      "activeNodes": ["infra"],
      "badge": "Fondation héritée"
    },
    {
      "label": "2. Gestion proactive de la posture",
      "note": "Security Command Center repère en continu les mauvaises configurations, comme les buckets publics ou rôles IAM trop larges, et classe les risques.",
      "activeNodes": ["infra", "posture"],
      "activeEdge": "infra->posture",
      "badge": "Posture SCC"
    },
    {
      "label": "3. Garde-fous IA à l'exécution",
      "note": "AI Protection inventorie les ressources IA tandis que Model Armor inspecte les invites et réponses du chatbot pour bloquer injection et fuite de données personnelles.",
      "activeNodes": ["posture", "ai"],
      "activeEdge": "posture->ai",
      "badge": "Sécurité IA"
    },
    {
      "label": "4. Détection et réponse unifiées",
      "note": "Google SecOps corrèle les journaux cloud, identité et terminaux avec Google Threat Intelligence. Gemini accélère le tri et les résumés d'incident.",
      "activeNodes": ["ai", "secops"],
      "activeEdge": "ai->secops",
      "badge": "SIEM et SOAR"
    }
  ]
}
```

## Google Threat Intelligence, SCC, SecOps et outils de sécurité IA

| Besoin métier | Offre Google Cloud | Valeur principale |
|---|---|---|
| Connaître les attaquants avant leur action | **Google Threat Intelligence** | Réunit visibilité **Google**, réponse aux incidents **Mandiant** et données communautaires **VirusTotal** |
| Découvrir et classer les erreurs cloud | **Security Command Center (SCC)** | Signale buckets publics, IAM trop large, failles et chemins de risque |
| Corréler la télémétrie et automatiser la réponse | **Google Security Operations** | SIEM et SOAR unifiés pour journaux cloud, identité, terminaux et réseau |
| Accélérer une petite équipe sécurité | **Gemini dans Google SecOps** | Recherche en langage naturel, résumés de dossiers et étapes guidées |
| Découvrir et gouverner les charges IA | **AI Protection** | Inventorie modèles et jeux de données, expose les risques de posture IA |
| Bloquer l'injection et les fuites | **Model Armor** | Inspecte entrées et sorties LLM contre jailbreaks, injections et données personnelles |

Relier les constats de posture, les renseignements sur les menaces et les journaux dans moins de consoles réduit le temps perdu entre outils isolés et accélère les décisions des petites équipes.

## La base matérielle et opérationnelle sécurisée de Google

Contrairement aux entreprises qui assemblent des serveurs standards dans des salles louées, Google conçoit et exploite sa pile informatique :

- **Sécurité physique** : clôtures périmétriques en couches, contrôles biométriques, surveillance continue, détection laser d'intrusion et escorte stricte des visiteurs.
- **Silicium personnalisé et démarrage Titan** : les puces de sécurité **Titan** établissent une racine de confiance cryptographique. Elles vérifient que serveurs, routeurs et microprogrammes démarrent un code signé par Google et non altéré.
- **Réseau privé et chiffrement interservices** : le trafic entre centres Google passe par une fibre privée dédiée protégée par plusieurs couches de chiffrement et la vérification d'identité cryptographique des services.
- **Correctifs automatisés et reprise rapide** : l'automatisation déploie continuellement les correctifs de noyau et hyperviseur avec peu d'effet sur les charges client.

Dès le premier jour, le client hérite de ces investissements sans engager des gardes, vérifier chaque fournisseur matériel ou écrire ses propres contrôles de microprogramme.

## Comment Mandiant, VirusTotal et Google contribuent au renseignement

Le **renseignement sur les menaces** répond à trois questions métier avant une intrusion : qui cible notre secteur, quelles tactiques et quels indicateurs se répètent, et sommes-nous exposés ? **Google Threat Intelligence** combine trois perspectives :

- **Visibilité mondiale de Google** : signaux de DNS, navigation sécurisée, hameçonnage Gmail et surveillance d'abus cloud.
- **Expertise terrain de Mandiant** : tactiques d'attaquants, profils d'acteurs étatiques et recherche de vulnérabilités inconnues, tirés de milliers d'enquêtes d'intrusion.
- **Données communautaires VirusTotal** : vaste dépôt de condensats de fichiers, URL, domaines suspects et analyses de comportements malveillants.

Relier ces flux à **Google Security Operations** aide une petite équipe SOC à comparer automatiquement les campagnes émergentes à l'historique cloud, terminaux et identités, sans copier manuellement des tableurs d'indicateurs entre systèmes.

## Sécuriser de bout en bout l'IA générative et les agents

Les chatbots client et agents autonomes ajoutent des risques nouveaux. **AI Protection** inventorie les modèles, jeux de données, notebooks et pipelines et signale les erreurs, comme un point de terminaison public ou un compte trop privilégié. **Model Armor** agit comme pare-feu d'exécution : il inspecte les **invites entrantes** pour repérer injection, jailbreak et URL malveillantes, puis les **réponses sortantes** pour bloquer fuite de données personnelles, secrets ou hallucinations nuisibles. Avec **Gemini dans Google Security Operations**, qui traduit des questions simples en requêtes de chasse et résumés d'incident, une équipe de trois personnes garde la visibilité sur le cloud et les applications IA.

## Mesurer le retour du regroupement des plateformes sécurité

Réunir posture, renseignement, SIEM/SOAR et sécurité IA dans Google Cloud apporte des gains mesurables : délai moyen de détection plus court, délai de réponse réduit, moins de licences fournisseurs en double et moins d'épuisement des analystes. Une petite équipe quitte les dix tableaux isolés pour corriger les vrais risques et répéter les procédures d'incident.

## Feuille de route pour une petite équipe sécurité

Commencez par activer **Security Command Center** à la racine de l'organisation et corrigez le premier mois les erreurs critiques : buckets publics, absence de 2SV et comptes trop privilégiés. Ensuite, envoyez les journaux cloud, identité et terminaux dans **Google Security Operations**, enrichis automatiquement de **Google Threat Intelligence**. Enfin, placez **Model Armor** et **AI Protection** devant chaque chatbot Gemini ou agent en production. L'IA peut alors croître selon les standards d'entreprise sans attendre de tripler les effectifs sécurité.

Organisez chaque trimestre une revue guidée par les menaces qui compare les avis **Google Threat Intelligence** aux constats actifs **Security Command Center**. Corriger les erreurs très probables avant que les attaquants ne les sondent transforme la visibilité mondiale, l'expérience Mandiant et les données VirusTotal en réduction concrète des risques.

## Une semaine après le déploiement du plan de santé

```text
Lundi    SCC repère un nouveau bucket de test public en quelques minutes ; son propriétaire le corrige le jour même
Mardi    Une invite rouge demande au chatbot les dossiers d'autres patients ; Model Armor la bloque
Vendredi Google SecOps ramène 4 000 alertes à 12 dossiers corrélés ;
         Gemini résume chaque dossier pour que les 3 ingénieurs les examinent avant midi
```

Faire de Google un partenaire sécurité apporte **échelle, renseignement et outils**, sans transférer la responsabilité client des règles, revues IAM et corrections.

:::predict Un dirigeant demande la différence entre Security Command Center et Google Security Operations. Quelle réponse donner en une phrase ?
**Security Command Center** découvre et classe en continu les **risques de posture et erreurs cloud** dans Google Cloud. **Google Security Operations** fournit détection et réponse **SIEM/SOAR** unifiées sur journaux cloud, terminaux, identité et réseau.
:::

:::warning Les assistants IA accélèrent l'analyse, mais ne remplacent pas le jugement humain
**Gemini dans Google SecOps** résume rapidement les alertes et rédige des requêtes. Les ingénieurs sécurité restent responsables de valider les décisions de confinement et escalades à fort impact.
:::

:::exam-lens Ce que l'examen Cloud Digital Leader évalue sur cdl-5.2
Mémorisez les trois piliers de **Google Threat Intelligence** (visibilité Google, **Mandiant**, **VirusTotal**), les **cinq couches** de sécurité IA, le matériel **Titan** sécurisé dès la conception et les différences exactes entre **Security Command Center**, **Google Security Operations**, **Gemini dans SecOps**, **AI Protection** et **Model Armor**.
:::
