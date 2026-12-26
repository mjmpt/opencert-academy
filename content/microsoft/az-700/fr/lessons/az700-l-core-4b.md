---
id: az700-l-core-4b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-4
lang: fr
title: Appliquer la protection DDoS et évaluer les constats de sécurité réseau
summary: Vérifier le périmètre de la protection DDoS et distinguer la télémétrie des attaques des recommandations de posture de Defender for Cloud
  et des chemins d’attaque modélisés.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/ddos-protection/ddos-protection-overview
  title: Azure DDoS Protection overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - provides enhanced DDoS mitigation features to defend against DDoS attacks
- url: https://learn.microsoft.com/en-us/azure/defender-for-cloud/secure-score-security-controls
  title: Secure score and security controls (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - The secure score aggregates security findings into a single score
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
Un service de billetterie public subit un volume important de trafic entrant pendant un événement programmé. L’équipe réseau doit confirmer si la protection DDoS est configurée, où consulter la télémétrie des attaques et comment hiérarchiser des constats distincts de Defender for Cloud concernant des ressources réseau exposées. Le responsable de la sécurité veut des éléments probants permettant de distinguer l’atténuation des attaques des recommandations de posture.
:::

## Ce qu’il faut savoir

### La protection DDoS est un contrôle de disponibilité

Azure DDoS Protection aide à protéger les ressources accessibles au public dans les réseaux virtuels contre les attaques par déni de service distribué. DDoS Network Protection est associé à un réseau virtuel et protège les ressources d’adresses IP publiques admissibles de ce réseau. Le plan de protection et l’association au réseau doivent faire partie de la conception. La seule existence d’un point de terminaison public ne démontre pas que la protection prévue est active.

La protection DDoS vise la disponibilité pendant les attaques de la couche réseau. Elle ne constitue ni un pare-feu d’applications, ni un contrôle d’identité, ni un substitut à une conception sécurisée des applications. Un pare-feu d’applications web traite les menaces de la couche applicative HTTP au moyen de ses propres stratégies et règles. Les groupes de sécurité réseau filtrent le trafic selon les règles configurées. Ces services couvrent différentes couches de menace et peuvent être utilisés ensemble.

Lorsque la protection est activée, Azure surveille les profils de trafic et applique des mesures d’atténuation lorsqu’une attaque est détectée. Les opérateurs doivent savoir quel réseau virtuel et quelles ressources d’adresses IP publiques sont concernés, comment consulter la télémétrie des attaques et les rapports d’atténuation, et qui reçoit les alertes. Un exercice sur table doit valider les contacts d’incident et les étapes de réponse de l’équipe applicative. Ne confondez pas un plan configuré avec un processus de gestion des incidents testé.

### Interpréter les constats de Defender for Cloud comme des preuves de posture

Microsoft Defender for Cloud fournit des recommandations et un contexte de posture de sécurité pour les ressources cloud. Secure Score résume la posture par rapport aux recommandations et aux contrôles de sécurité. Une recommandation liée au réseau indique une lacune de configuration ou une possibilité d’amélioration. Elle ne signifie pas qu’une attaque DDoS est en cours. Hiérarchisez une recommandation selon l’exposition, la criticité métier, l’exploitabilité et les conséquences de la correction, puis désignez un responsable et une échéance.

L’analyse des chemins d’attaque identifie les itinéraires qui pourraient permettre à un attaquant d’atteindre une ressource de grande valeur en combinant des conditions de sécurité pertinentes. Le chemin aide les équipes à comprendre comment un problème de configuration contribue au risque. Examinez les nœuds et les arêtes, vérifiez que les ressources et les relations sont à jour, puis identifiez la correction précise qui rompt le chemin. Un chemin d’attaque est le résultat d’une analyse des risques, pas la preuve qu’un attaquant l’a parcouru.

Cloud Security Explorer permet aux équipes de sécurité d’interroger et d’examiner la posture de sécurité cloud et les relations entre les ressources. Utilisez-le pour repérer les ressources correspondant à une question de risque, par exemple des ressources exposées publiquement et reliées à des données sensibles. Il complète les recommandations et les chemins d’attaque en facilitant la découverte et l’investigation des ressources. Vérifiez le périmètre, la sélection des abonnements et les autorisations avant d’interpréter un résultat vide comme la preuve qu’aucune ressource n’est exposée.

### Distinguer les signaux opérationnels

La télémétrie DDoS indique si la protection a détecté ou atténué une attaque et comment la ressource protégée s’est comportée. Les recommandations de Defender indiquent si la configuration d’une ressource respecte un contrôle de sécurité ou une bonne pratique. Les chemins d’attaque montrent un itinéraire modélisé à travers des conditions susceptibles d’accroître le risque. Cloud Security Explorer permet d’interroger les relations de posture. Ces vues de sécurité sont liées, mais leurs éléments probants et les mesures de réponse diffèrent.

Un processus opérationnel solide associe chaque constat à un responsable du contrôle. L’exploitation réseau est responsable du périmètre de protection, de la télémétrie et de la réponse aux problèmes de disponibilité. L’équipe de sécurité cloud est responsable du triage de la posture et de la hiérarchisation des risques. Le propriétaire de l’application valide l’impact sur les utilisateurs et le rétablissement du service. Chaque équipe doit utiliser les horodatages, les identifiants de ressources et les références d’incident pour corréler les éléments probants sans traiter une variation de score comme une alerte de panne.

## Fonctionnement en pratique

Avant le lancement de la billetterie, l’entreprise inventorie les ressources d’adresses IP publiques qui exposent son application. L’ingénieur réseau vérifie que le VNet concerné est associé à la configuration DDoS Network Protection prévue et que les ressources d’adresses IP publiques sont dans le périmètre. L’équipe confirme l’accès aux vues de surveillance et teste le circuit d’alerte avec une notification hors production. Le manuel d’intervention de l’événement désigne les personnes qui examineront la télémétrie des attaques et communiqueront avec l’équipe applicative.

Pendant un événement de trafic, l’opérateur consulte les données de surveillance DDoS et les signaux d’intégrité du service pour les ressources protégées. Si une atténuation est signalée, le dossier d’incident consigne l’adresse IP publique concernée, les heures de début et de fin, l’impact observé et les détails de l’atténuation. Les journaux de l’application et la télémétrie propre au WAF aident à déterminer si les requêtes légitimes sont également affectées. La protection DDoS réseau n’explique pas chaque réponse 5xx ni chaque ralentissement de l’application.

Lors d’un examen distinct de la posture, Defender for Cloud affiche une recommandation réseau concernant un point de terminaison de gestion exposé plus largement que nécessaire. L’examinateur vérifie son périmètre, son propriétaire et la procédure de correction. Un chemin d’attaque relie ce point de terminaison à une charge de travail sensible par une relation d’identité ou de réseau. L’équipe supprime l’exposition inutile, vérifie que le chemin n’apparaît plus et consigne le statut de la recommandation. La correction doit être testée pour évaluer son impact opérationnel avant son déploiement en production.

Pour effectuer une recherche plus large, un analyste de sécurité interroge Cloud Security Explorer afin de trouver les ressources correspondant à une condition d’exposition définie. L’analyste consigne les critères de requête et le périmètre des abonnements, puis vérifie des résultats représentatifs par rapport à la configuration des ressources. Cela évite de tirer des conclusions excessives à partir d’une requête qui omettait un abonnement ou utilisait une condition trop restrictive.

| Source des éléments probants | Ce qu’elle permet d’établir | Responsable de la réponse |
| --- | --- | --- |
| Rapports de surveillance et d’atténuation DDoS | Activité de protection et ressource publique affectée pendant un événement | Exploitation réseau |
| Secure Score de Defender for Cloud | Recommandations de posture et statut des contrôles de sécurité | Sécurité cloud et propriétaire de la ressource |
| Analyse des chemins d’attaque | Chemin modélisé qui accroît le risque pour une ressource | Architecture de sécurité et responsables des ressources situées sur le chemin |
| Cloud Security Explorer | Ressources et relations correspondant à une requête d’investigation | Analyste de sécurité cloud |
| Journaux du WAF | Inspection des requêtes de la couche applicative et résultats des règles | Sécurité applicative |

:::predict Une adresse IP publique d’application appartient à un VNet associé à DDoS Network Protection, mais Defender for Cloud affiche aussi une recommandation et un chemin d’attaque vers une charge sensible. Cela prouve-t-il une attaque en cours et que doit vérifier chaque équipe ?
Non. La télémétrie de surveillance et d’atténuation DDoS constitue la preuve d’un événement réseau actif. La recommandation décrit une lacune de posture, tandis que le chemin d’attaque modélise des conditions liées qui pourraient accroître le risque. Les opérations réseau doivent vérifier le VNet protégé et le périmètre de la ressource publique, puis examiner la télémétrie de l’intervalle de l’incident. La sécurité cloud doit valider la recommandation, les nœuds du chemin, les relations entre ressources et le périmètre de l’abonnement, puis attribuer une correction ciblée. Le propriétaire de l’application doit corréler l’impact sur le service avec les journaux applicatifs et WAF. Un constat de posture peut exiger une correction rapide sans attaque active, mais ne doit pas être présenté comme une preuve de compromission. Après un changement de configuration contrôlé, vérifiez si le chemin modélisé a disparu et si le service reste sain.
:::
```oca-lab
{
  "id": "az700-core4b-risk-triage-v1",
  "type": "branch",
  "title": "Trier les éléments de risque réseau",
  "start": "scope",
  "nodes": {
    "scope": {
      "prompt": "Un chemin d’attaque Defender for Cloud nomme un point de terminaison de gestion public et une charge sensible. Que faut-il vérifier avant de parler d’incident ?",
      "choices": [
        {
          "label": "Déclarer une compromission sur la seule base du résultat du chemin.",
          "verdict": "avoid",
          "outcome": "L’affirmation d’incident n’est étayée par aucune preuve d’exécution.",
          "explain": "Une relation modélisée ne prouve pas qu’un attaquant l’a utilisée."
        },
        {
          "label": "Valider les ressources actuelles, leurs relations et le périmètre de l’abonnement.",
          "verdict": "best",
          "outcome": "L’équipe sait si le chemin modélisé s’applique toujours.",
          "explain": "L’analyse des chemins d’attaque modélise des conditions de risque et ne prouve pas un parcours réel.",
          "next": "signal"
        }
      ]
    },
    "signal": {
      "prompt": "Le chemin est confirmé et le service signale un pic de trafic. Quels éléments les opérations réseau doivent-elles utiliser pour évaluer l’activité d’atténuation DDoS ?",
      "choices": [
        {
          "label": "Examiner la télémétrie de surveillance et d’atténuation DDoS pour l’adresse IP publique protégée et l’intervalle concerné.",
          "verdict": "best",
          "outcome": "L’équipe peut évaluer l’activité de protection et l’impact sur la ressource.",
          "explain": "La télémétrie DDoS signale la détection et l’atténuation réseau pour les ressources dans le périmètre."
        },
        {
          "label": "Utiliser Secure Score comme signal d’attaque en direct.",
          "verdict": "avoid",
          "outcome": "Une preuve de posture est confondue avec la télémétrie d’exécution.",
          "explain": "Secure Score résume les recommandations et l’état des contrôles."
        }
      ]
    }
  }
}
```

:::warning Pièges fréquents
- Considérer la protection DDoS comme un pare-feu d’applications web. Ces outils couvrent différentes couches de trafic et produisent des signaux différents.
- Supposer que chaque adresse IP publique de l’abonnement est protégée. Vérifiez l’association au VNet et le périmètre des ressources.
- Interpréter une recommandation de Defender comme la preuve d’une attaque active. Elle signale l’état de la posture, pas du trafic d’attaque en temps réel.
- Considérer un chemin d’attaque comme une preuve de compromission. Il modélise des relations de risque et appelle à une validation et à une correction.
- Interpréter un Secure Score plus élevé comme la preuve qu’un service est sain. La posture et la disponibilité à l’exécution sont des mesures différentes.
- Faire confiance à un résultat vide de Cloud Security Explorer sans vérifier le périmètre de la requête et les autorisations.
:::

:::exam-lens Points clés pour l’examen
- Choisir DDoS Network Protection pour protéger la disponibilité au niveau réseau des ressources publiques incluses dans le périmètre.
- Distinguer l’atténuation DDoS de l’inspection du WAF et du filtrage des NSG.
- Interpréter Secure Score et les recommandations comme des éléments probants de posture.
- Utiliser l’analyse des chemins d’attaque pour comprendre les conditions de risque liées, et non pour affirmer qu’il y a eu compromission.
- Utiliser Cloud Security Explorer pour interroger les relations entre les ressources et vérifier le périmètre de recherche.
:::

## Résumé

- La protection DDoS cible les attaques contre la disponibilité au niveau réseau pour les ressources incluses dans le périmètre.
- Les WAF, les NSG et la protection DDoS couvrent des contrôles et des éléments probants différents.
- Les recommandations de Defender for Cloud et Secure Score décrivent la posture de sécurité.
- Les chemins d’attaque modélisent les relations de risque et orientent les corrections ciblées.
- Cloud Security Explorer permet d’effectuer des investigations ciblées sur les ressources et leurs relations.
