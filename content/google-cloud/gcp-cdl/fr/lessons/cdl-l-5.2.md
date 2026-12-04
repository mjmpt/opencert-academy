---
id: cdl-l-5.2
exam: gcp-cdl
lang: fr
title: "Google dans votre équipe de sécurité : défense en profondeur, renseignement sur les menaces et sécurité de l'IA"
summary: "Comment Google Cloud sécurise chaque couche de la pile d'IA, ce qu'apportent Google Threat Intelligence, Security Command Center et Google Security Operations, la valeur d'une infrastructure sécurisée dès la conception, et les outils de sécurité de l'IA comme Gemini dans Google Security Operations, AI Protection et Model Armor."
---

## Scénario

Une start-up du secteur de la santé compte trois ingénieurs en sécurité et un parc Google Cloud qui croît vite. Elle lance un chatbot pour les patients construit sur Gemini, conserve des dossiers de santé qu'elle ne doit pas laisser fuir, et reçoit chaque semaine des milliers d'alertes de sécurité que personne n'a le temps de lire. Après un incident évité de justesse, lorsqu'un bucket de test contenant des données de patients fictives est resté public pendant une journée, le RSSI écrit au conseil : « Nous ne pouvons pas recruter une équipe de sécurité de 30 personnes. Quelles parties de Google peuvent agir comme une partie de la nôtre ? »

## Ce qu'il faut savoir

### Défense en profondeur

La **défense en profondeur** consiste à empiler plusieurs couches de protection, de sorte que la défaillance d'un contrôle n'expose pas tout. Google l'applique du matériel jusqu'aux applications, et le guide de l'examen insiste sur le fait qu'elle s'étend à **chaque couche de la pile d'IA** :

- **Infrastructure** : les centres de données, les puces et les réseaux qui entraînent et servent les modèles.
- **Données** : données d'entraînement, prompts et sorties, protégés par le chiffrement, le contrôle d'accès et la prévention de la perte de données (DLP).
- **Modèles** : protection contre la falsification, le vol et l'usage détourné.
- **Plateforme** : les services utilisés pour construire et exécuter l'IA, comme Gemini Enterprise Agent Platform, avec IAM et la journalisation.
- **Agents** : contrôles sur ce que les agents peuvent atteindre et faire, et filtrage de leurs entrées et de leurs sorties.

### Sécurité dès la conception

Google construit et exploite sa propre **infrastructure de base** : des centres de données propriétaires dotés d'une sécurité physique à plusieurs niveaux, des **serveurs et équipements réseau conçus sur mesure**, et du **matériel et des logiciels de sécurité spécifiques**, comme la puce de sécurité Titan qui permet de vérifier que les machines ne démarrent que du code de confiance. Les clients héritent de cette base. Ils n'ont pas à concevoir eux-mêmes la sécurité de la chaîne d'approvisionnement matérielle, le contrôle des accès physiques ou l'intégrité du démarrage.

### Google Threat Intelligence

**Google Threat Intelligence** donne aux organisations une vision proactive de qui attaque, comment et avec quels outils. Son analyse repose sur trois sources uniques :

- **La visibilité mondiale de Google** sur ses produits et son réseau.
- **L'expertise de réponse aux incidents de Mandiant** issue de l'investigation de violations réelles.
- **Les données de détection de menaces participatives de VirusTotal** sur les fichiers, URL et domaines malveillants.

La valeur métier est d'agir avant qu'une attaque ne frappe, par exemple en bloquant l'infrastructure liée à un groupe connu pour cibler le secteur de la santé.

### Security Command Center

**Security Command Center** aide les organisations à découvrir, prioriser et corriger de façon proactive les risques de sécurité et les mauvaises configurations dans leur environnement Google Cloud. Il repère des problèmes comme les buckets publics, les attributions IAM trop larges, les logiciels vulnérables et les activités suspectes, puis les classe pour qu'une petite équipe corrige d'abord le plus important. Le bucket de test public aurait figuré parmi les constats à priorité élevée.

### Google Security Operations

**Google Security Operations** est une plateforme unifiée d'opérations de sécurité. Elle ingère de gros volumes de télémétrie de sécurité (journaux du cloud, des postes de travail, du réseau et des systèmes d'identité), détecte les menaces et accélère l'investigation et la réponse grâce aux capacités SIEM et SOAR. Au lieu de milliers d'alertes déconnectées, les analystes travaillent sur des dossiers dont les événements associés sont déjà corrélés.

### Offres de sécurité assistées par l'IA et dédiées à l'IA

- **Gemini dans Google Security Operations** : aide à l'IA pour les analystes, comme la recherche dans les données de sécurité en langage naturel, le résumé des dossiers et la suggestion des étapes suivantes. Une petite équipe travaille plus vite.
- **AI Protection** : aide les organisations à découvrir leurs actifs d'IA, à évaluer les risques qui les concernent et à protéger les charges de travail d'IA tout au long de leur cycle de vie.
- **Model Armor** : filtre les prompts envoyés aux modèles et les réponses qui reviennent, pour détecter l'injection de prompt, les tentatives de contournement (jailbreak), les contenus nuisibles et les fuites de données sensibles.

| Besoin | Offre Google | Valeur métier |
|---|---|---|
| Connaître les attaquants avant qu'ils frappent | Google Threat Intelligence | Défense proactive |
| Trouver et corriger les mauvaises configurations | Security Command Center | Moins de violations dues aux erreurs |
| Détecter et répondre sur tous les journaux | Google Security Operations | Réponse plus rapide, moins d'attaques manquées |
| Accélérer les analystes | Gemini dans Google Security Operations | Plus de travail accompli avec une petite équipe |
| Protéger les charges de travail d'IA | AI Protection | Visibilité et contrôle sur le risque lié à l'IA |
| Filtrer les entrées et sorties des modèles | Model Armor | Chatbots et agents plus sûrs |

### Pourquoi moins d'outils, mais connectés, aident une petite équipe

Une petite équipe de sécurité perd du temps à passer d'une console à l'autre, chacune avec ses propres alertes. Lorsque les constats de posture, le renseignement sur les menaces et les données de détection sont réunis, un constat peut être comparé à l'activité d'attaquants connue et aux événements de journaux associés, en un seul endroit. Cela raccourcit le délai entre l'alerte et la décision, la mesure la plus importante lorsqu'il n'y a que trois personnes d'astreinte.

## Comment cela fonctionne en pratique

Le RSSI présente un plan en couches au conseil.

```text
Couche         Contrôle                                   Outil
Infrastructure plateforme sécurisée dès la conception héritée  Google Cloud
Posture        constats continus de mauvaise configuration,  Security Command Center
               « bucket public » = critique, correction en 4 h
Données        données des patients classées et masquées     Sensitive Data Protection
               dans les environnements de test
Modèle / agent prompts et réponses du chatbot filtrés        Model Armor
               actifs d'IA inventoriés et évalués            AI Protection
Détection      journaux cloud, postes et identités            Google Security Operations
               corrélés en dossiers
Analystes      recherche en langage naturel, résumés de dossiers Gemini dans Google SecOps
Renseignement  indicateurs liés aux attaquants du secteur santé Google Threat Intelligence
```

### Une semaine plus tard

Security Command Center signale un nouveau bucket public en quelques minutes, et le propriétaire le corrige le jour même. Un testeur tente de faire révéler au chatbot les données d'un autre patient ; Model Armor bloque le prompt. Google Security Operations regroupe 4 000 alertes en douze dossiers, et Gemini résume chacun d'eux, si bien que les trois ingénieurs examinent les dossiers importants avant le déjeuner.

### Ce que fait Google, et ce qu'il ne fait pas

Google fournit la plateforme, le renseignement et les outils. La start-up décide toujours des politiques, corrige les constats et reste propriétaire de ses données et de ses accès. Faire de Google une partie de l'équipe signifie utiliser son échelle et son expertise, et non transférer la responsabilité.

## Pièges courants

- **Croire qu'un seul contrôle suffit.** La défense en profondeur part du principe qu'une couche finira par défaillir.
- **Confondre Security Command Center et Google Security Operations.** Le premier gère la posture et les risques dans Google Cloud ; le second détecte et répond aux menaces sur de nombreuses sources de journaux.
- **Oublier les risques propres à l'IA.** Les chatbots et les agents nécessitent un filtrage des entrées et des sorties, ainsi qu'une visibilité sur les actifs.
- **Négliger la valeur du renseignement.** Connaître les méthodes des attaquants permet de les bloquer plus tôt.
- **Supposer que l'IA remplace les analystes.** Gemini accélère les analystes ; ce sont toujours les personnes qui décident.

## Points clés de l'examen

- Reconnaître comment Google sécurise chaque couche de la pile d'IA : infrastructure, données, modèles, plateforme et agents.
- Nommer les sources de Google Threat Intelligence : visibilité de Google, Mandiant et VirusTotal.
- Expliquer la valeur de Security Command Center et d'une plateforme SecOps unifiée comme Google Security Operations.
- Décrire l'infrastructure sécurisée dès la conception et les offres de sécurité de l'IA : Gemini dans Google Security Operations, AI Protection et Model Armor.

## Résumé

- La défense en profondeur superpose les contrôles, du matériel jusqu'aux agents.
- Les centres de données, serveurs, réseau et puces Titan propres à Google forment une base sécurisée dès la conception.
- Google Threat Intelligence s'appuie sur Google, Mandiant et VirusTotal.
- Security Command Center découvre et priorise les risques et les mauvaises configurations.
- Google Security Operations ingère la télémétrie et accélère la détection et la réponse.
- Model Armor et AI Protection sécurisent les charges de travail d'IA ; Gemini aide les analystes.
