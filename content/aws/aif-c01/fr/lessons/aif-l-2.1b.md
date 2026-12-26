---
id: aif-l-2.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: fr
title: 'Concepts de l''IA agentique : outils, MCP, mémoire, schémas multi-agents et orchestration'
summary: Ce qui rend un système agentique, comment les agents utilisent les outils et le Model Context Protocol, comment fonctionne la mémoire,
  et les schémas courants multi-agents et de workflows sur AWS.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - model context protocol
  - multi-agent
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/what-is-bedrock-agentcore.html
  title: What is Amazon Bedrock AgentCore?
  checked: 2026-11-24
  expect:
  - agentcore
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/memory.html
  title: Add memory to your Amazon Bedrock AgentCore agent
  checked: 2026-11-24
  expect:
  - short-term memory
  - long-term memory
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/gateway.html
  title: Amazon Bedrock AgentCore Gateway
  checked: 2026-11-24
  expect:
  - gateway
  - model context protocol
- url: https://docs.aws.amazon.com/prescriptive-guidance/latest/agentic-ai-frameworks/strands-agents.html
  title: Strands Agents (AWS Prescriptive Guidance)
  checked: 2026-11-24
  expect:
  - strands agents
  - model-driven
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents-multi-agent-collaboration.html
  title: Multi-agent collaboration (Amazon Bedrock Agents)
  checked: 2026-11-24
  expect:
  - supervisor agent
  - collaborator agent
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
Le chatbot de service client d'une agence de voyages répond bien aux questions, mais chaque modification d'une réservation nécessite encore un conseiller humain. Le responsable produit souhaite un assistant capable de consulter une réservation, vérifier la disponibilité des sièges, modifier un vol, appliquer la différence tarifaire et envoyer le nouvel itinéraire par e-mail, le tout au sein d'une seule conversation. Le responsable sécurité est inquiet : « S'il peut modifier des vols, qu'est-ce qui l'empêche de modifier le mauvais vol, ou tous les vols ? » L'équipe d'architecture est invitée à expliquer le fonctionnement de l'IA agentique, les composants requis et la place des services AWS avant le démarrage de tout développement.
:::

## Ce qu'il faut savoir

### Ce qui rend un système agentique

Un chatbot répond. Un **agent** agit. Un système agentique utilise un modèle de fondation comme moteur de raisonnement dans une boucle :

1. Lire l'objectif et le contexte actuel.
2. **Planifier** l'étape suivante.
3. **Appeler un outil** (une API, une requête de base de données, une fonction de code).
4. **Observer** le résultat.
5. Décider si l'objectif est atteint ou quelle action entreprendre ensuite.

Le modèle choisit quel outil appeler et avec quels paramètres. Le code environnant exécute l'outil et renvoie le résultat. Cette boucle est parfois appelée la boucle d'agent (agent loop). Strands Agents, un SDK open source publié par AWS, décrit son approche comme pilotée par le modèle (model-driven) : le modèle effectue le raisonnement, le framework exécute la boucle.

### Utilisation des outils

Un **outil (tool)** est toute fonction que l'agent peut appeler, décrite par un nom, une description et un schéma d'entrée. Exemples pour l'assistant de voyage : `get_booking(booking_id)`, `search_flights(origin, destination, date)`, `change_booking(booking_id, flight_id)`, `send_email(to, body)`. Des descriptions d'outils claires sont essentielles : le modèle décide quel outil utiliser à partir d'elles. Les outils en lecture seule présentent un faible risque. Les outils qui modifient des données ou engagent des dépenses nécessitent des contrôles.

### Model Context Protocol (MCP)

Le **Model Context Protocol (MCP)** est un protocole ouvert qui standardise la manière dont les agents se connectent aux outils et sources de données externes. Un **serveur MCP** expose des outils et des ressources ; un **client MCP** intégré à l'application d'agent les découvre et les appelle. Sans standard, chaque framework d'agents nécessite un code de liaison spécifique pour chaque système. Avec MCP, un outil écrit une fois peut être utilisé par n'importe quel agent compatible MCP. **Amazon Bedrock AgentCore Gateway** peut transformer des API existantes et des fonctions AWS Lambda en outils compatibles MCP et se connecter à des serveurs MCP existants.

### Gestion de la mémoire

Les FM sont sans état (stateless) : chaque appel repart de zéro. Les agents ont besoin de mémoire.

| Type de mémoire | Portée | Exemple |
|---|---|---|
| Mémoire à court terme | Tour par tour au sein d'une session | Le client a dit « le vol de 14h00 » il y a trois messages |
| Mémoire à long terme | Persiste d'une session à l'autre | Le client préfère les sièges côté couloir et voyage avec un enfant |

**AgentCore Memory** fournit les deux : une mémoire à court terme pour les conversations à tours multiples et une mémoire à long terme qui extrait et conserve les faits clés et préférences entre sessions. La mémoire doit être gérée avec précaution : elle peut contenir des données personnelles, et exige donc des contrôles d'accès et des règles de rétention.

### Systèmes multi-agents

Les tâches complexes sont souvent réparties entre plusieurs agents spécialisés plutôt que confiées à un seul agent muni de dizaines d'outils.

| Schéma | Fonctionnement | Convient lorsque |
|---|---|---|
| Superviseur (hiérarchique) | Un agent superviseur décompose la tâche et route les parties vers des agents collaborateurs | Sous-domaines clairs, tels que réservations, paiements et fidélité |
| Workflow séquentiel / graphe | Les agents s'exécutent dans un ordre ou un graphe défini, chacun passant sa sortie au suivant | Processus répétables avec étapes connues |
| Essaim (Swarm) / collaboration entre pairs | Les agents partagent le contexte et se passent le relais selon les besoins | Problèmes ouverts nécessitant diverses expertises |

Amazon Bedrock Agents a documenté le modèle d'agent superviseur et d'agents collaborateurs. Strands Agents inclut des schémas multi-agents intégrés tels que swarm, graph et workflow.

### Communication multi-agents

Les agents communiquent en échangeant des messages : une description de tâche, des résultats intermédiaires et un état partagé. Dans le schéma superviseur, la communication passe par le superviseur. Dans un essaim, les agents peuvent se transmettre le relais directement. Des standards tels que MCP (agent vers outil) et les protocoles agent à agent aident différents agents et frameworks à collaborer. Chaque saut supplémentaire ajoute de la latence et des jetons : gardez donc des équipes d'agents aussi petites que la tâche le permet.

### Orchestration de workflow

L'**orchestration** décide de l'ordre des étapes, gère les erreurs et les nouvelles tentatives, et applique des points de contrôle tels que l'approbation humaine. Certaines étapes sont avantageusement laissées au raisonnement du modèle ; d'autres doivent être figées dans le code. Une étape de paiement, par exemple, doit toujours suivre une étape de confirmation, quoi que planifie le modèle.

### Où se situent les services AWS

- **Amazon Bedrock AgentCore** : une plateforme pour déployer et exploiter des agents en toute sécurité et à grande échelle avec n'importe quel framework et n'importe quel modèle. Ses services incluent Runtime (hébergement sans serveur avec isolation de session), Memory, Gateway (outils et MCP), Identity, Policy, Observability et Evaluations.
- **Strands Agents** : un SDK open source pour écrire des agents en code, avec prise en charge MCP et intégrations AWS.
- **Amazon Bedrock Agents** : l'ancienne fonctionnalité d'agents gérés, désormais appelée Agents Classic. AWS n'accepte plus de nouvelles inscriptions et oriente les nouveaux projets vers AgentCore et Strands Agents. Les utilisateurs existants peuvent continuer à l'utiliser.

## Comment cela fonctionne en pratique

L'équipe d'architecture esquisse l'assistant de modification de réservation.

```text
Assistant de modification de réservation : esquisse d'architecture (ARCH-907)

Framework     Strands Agents (Python), déployé sur AgentCore Runtime
Modèle        FM depuis Amazon Bedrock
Agents        supervisor          -> route la requête
              booking_agent       -> get_booking, search_flights, change_booking
              payment_agent       -> quote_fare_difference, charge_card
              comms_agent         -> send_email
Outils        API REST de réservation existante + Lambda paiement -> exposés en outils MCP via AgentCore Gateway
Mémoire       Court terme : conversation en cours
              Long terme : préférence de siège, trajets fréquents (opt-in, rétention 12 mois)
Contrôles     change_booking et charge_card exigent une confirmation explicite du client
              Politique : l'agent ne peut modifier que les réservations appartenant au client connecté
              Maximum une modification par conversation ; plafond de montant par débit
Observabilité Tracer chaque appel d'outil (qui, quoi, paramètres, résultat)
```

### Un exemple d'exécution

```text
Client : Pouvez-vous déplacer mon vol de vendredi à samedi matin ?
supervisor -> booking_agent
booking_agent: get_booking(ABC123) -> LHR-MAD Ven 18:05
booking_agent: search_flights(LHR, MAD, Sat) -> 07:40, 10:15
Agent : J'ai trouvé 07:40 et 10:15 samedi. La différence tarifaire pour 10:15 est de 35,00. Dois-je effectuer le changement ?
Client : Oui, 10:15.
supervisor -> payment_agent: quote_fare_difference -> 35.00, charge_card (confirmé) -> OK
supervisor -> booking_agent: change_booking(ABC123, IB3171) -> OK
supervisor -> comms_agent: send_email(nouvel itinéraire) -> OK
```

### Répondre au responsable sécurité

L'agent ne peut appeler que les outils qui lui sont donnés. Ces outils sont limités aux réservations du client connecté, les modifications exigent une confirmation et une politique en dehors du modèle bloque tout le reste. Chaque appel est tracé. Le modèle raisonne, mais des contrôles déterministes décident de ce qu'il est autorisé à faire.

:::predict L’assistant de modification de réservation a trouvé deux vols le samedi et une différence tarifaire, mais le client n’a choisi aucun vol ni approuvé de frais. Que doit faire l’agent ensuite ?
Il doit présenter les options et le montant, puis attendre une confirmation explicite avant d’utiliser un outil de modification ou de paiement. L’accès aux outils doit rester limité à la réservation du client connecté, et les règles ainsi que la traçabilité doivent être appliquées en dehors du modèle. Un plan formulé avec aisance ne constitue pas une autorisation du client.
:::
```oca-lab
{
  "id": "aif21b-rebooking-approval-001",
  "type": "branch",
  "title": "Contrôler une modification de réservation",
  "start": "review-options",
  "nodes": {
    "review-options": {
      "prompt": "Le client demande à déplacer son vol du vendredi. La recherche de réservation renvoie deux places pour le samedi et des tarifs différents. Que doit faire l’assistant avant de modifier la réservation ?",
      "choices": [
        {
          "label": "Choisir le vol le plus tôt et envoyer immédiatement la demande de modification.",
          "verdict": "avoid",
          "outcome": "L’assistant modifie une réservation sans l’accord du client.",
          "explain": "Le modèle ne doit pas interpréter une demande générale comme l’approbation d’un vol et d’un tarif précis."
        },
        {
          "label": "Présenter les deux vols disponibles et leurs différences tarifaires, puis demander au client de choisir.",
          "verdict": "best",
          "outcome": "Le client reçoit les informations nécessaires pour faire un choix éclairé.",
          "explain": "Une recherche en lecture seule peut éclairer l’étape suivante sans modifier la réservation.",
          "next": "confirm-change"
        }
      ]
    },
    "confirm-change": {
      "prompt": "Le client choisit le vol de 10:15, mais n’a pas approuvé la différence tarifaire indiquée. Que faut-il faire avant d’exécuter les outils de paiement et de réservation ?",
      "choices": [
        {
          "label": "Considérer le choix du vol comme une autorisation de facturer la différence tarifaire.",
          "verdict": "avoid",
          "outcome": "Des frais pourraient être facturés sans approbation explicite de leur montant.",
          "explain": "Choisir un vol ne confirme pas l’étape de paiement distincte."
        },
        {
          "label": "Indiquer le montant exact de la différence tarifaire et attendre une confirmation explicite avant toute modification ou facturation.",
          "verdict": "best",
          "outcome": "Il est possible de vérifier le montant autorisé et la modification de réservation avant leur exécution.",
          "explain": "La confirmation conditionne l’utilisation des outils qui produisent un effet, tandis que les règles continuent de limiter la réservation et les frais."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- **Donner à un agent des outils trop larges « au cas où ».** Chaque outil est une surface d'attaque. Donnez le jeu minimal d'outils, restreint à l'utilisateur.
- **Compter uniquement sur l'invite pour la sécurité.** Les instructions peuvent être ignorées ou manipulées. Appliquez les limites dans le code et les politiques en dehors du modèle.
- **Traiter MCP comme un modèle.** MCP est un protocole pour connecter les agents aux outils et aux données, pas un modèle d'IA.
- **Tout stocker dans la mémoire à long terme.** Ne conservez que ce qui aide l'utilisateur, avec consentement et limites de rétention.
- **Construire une grande équipe multi-agents pour une tâche simple.** Chaque passage de relais ajoute des jetons, de la latence et des points de défaillance.
:::

:::exam-lens Points clés de l'examen
- Expliquer la boucle d'agent : planifier, appeler des outils, observer, répéter.
- Décrire MCP et son rôle dans la connexion des agents aux systèmes externes.
- Comparer la mémoire à court terme et à long terme pour les agents.
- Reconnaître les schémas multi-agents (superviseur, workflow, essaim) et quand les utiliser.
- Identifier AgentCore, Strands Agents et leurs rôles dans la création d'agents sur AWS.
:::

## Résumé

- Les agents utilisent un FM pour planifier et appeler des outils en boucle afin d'atteindre un objectif.
- MCP standardise la manière dont les agents découvrent et appellent les outils et sources de données.
- La mémoire à court terme conserve la session en cours ; la mémoire à long terme conserve des faits entre les sessions.
- Les systèmes multi-agents répartissent le travail entre spécialistes sous un superviseur, un workflow ou un essaim.
- Bedrock AgentCore exploite les agents avec mémoire, passerelle, identité, politiques et observabilité ; Strands Agents est le SDK open source.
