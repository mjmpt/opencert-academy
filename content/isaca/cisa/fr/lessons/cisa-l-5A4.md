---
id: cisa-l-5A4
exam: cisa
lang: fr
title: Évaluer la sécurité du réseau et des terminaux
summary: Un ordinateur distant dispose d’une protection à jour, mais son utilisateur peut accéder à des serveurs sensibles
  depuis un réseau non géré. Les équipes ne peuvent confirmer la conformité des paramètres ni le suivi des alertes.
---
:::brief Scénario opérationnel
Un ordinateur distant dispose d’une protection à jour, mais son utilisateur peut accéder à des serveurs sensibles depuis un réseau non géré. Les équipes de sécurité ne peuvent confirmer la conformité des paramètres ni l’enquête sur les alertes. La direction cite l’agent installé comme preuve de protection.
:::

## Évaluer tout le parcours de communication

La sécurité réseau et des terminaux protège systèmes et données à travers appareils, connexions et frontières. Cartographier actifs importants, utilisateurs, segments, accès distants, connexions externes et systèmes de gestion. Un schéma de périmètre omet souvent des chemins. Inclure Wi-Fi, accès distant, services infonuagiques, partenaires, canaux administratifs et échanges entre terminaux pertinents.

Pour un serveur sensible, suivre l’accès d’un utilisateur autorisé : état de l’appareil, identité, chemin réseau, passerelle applicative, droits serveur et surveillance. Identifier les contrôles à chaque étape et le traitement des échecs. Un réseau sûr ne compense pas des droits serveur excessifs, et un logiciel de protection ne prouve pas une configuration ou surveillance efficace.

Vérifier l’alignement des frontières réseau sur les hypothèses de confiance. La segmentation peut limiter les chemins, mais un schéma ou nom de VLAN ne prouve pas le filtrage. Examiner règles, routage, exceptions et tests de connectivité représentatifs. Les communications permises reposent sur des exigences documentées; les chemins inutiles sont retirés ou approuvés.

## Examiner le cycle de vie et la configuration des terminaux

Identifier les terminaux par type, responsable, lieu, environnement et état de gestion. Inclure ordinateurs portables, serveurs, postes mobiles, postes virtuels et appareils spécialisés. Comparer les inventaires d’actifs, d’identités, d’observations réseau et d’outils de gestion. Les appareils inconnus échappent aux correctifs, à la surveillance et à la réponse.

Les références de configuration correspondent à l’usage et au risque. Examiner démarrage sécurisé si pertinent, comptes locaux, droits admin, pare-feu, protection du stockage, journaux, logiciels et administration distante. Comparer l’état observé aux exigences approuvées. Les exceptions ont un responsable, un motif, des mesures compensatoires et une date de revue.

Les outils de protection peuvent prévenir, détecter ou répondre aux menaces, mais leur efficacité dépend de la couverture, configuration, mises à jour, politiques et réponse. Échantillonner des appareils pour vérifier état de l’agent, attribution de politique, télémétrie et traitement des alertes. Repérer appareils hors ligne, exclus, périmés ou incomplets. Un pourcentage sain en console peut masquer les terminaux les plus importants.

## Évaluer le réseau et l’accès distant

Évaluer les connexions des utilisateurs et administrateurs distants. Examiner vérification d’identité, état du terminal, portée, sessions, journaux et révocation. Déterminer si des utilisateurs contournent les passerelles pour accéder directement aux services sensibles. Évaluer l’autorisation des appareils non gérés et les données ou fonctions disponibles.

Les appareils réseau et services de sécurité ont une configuration et des changements maîtrisés. Examiner accès admin, sauvegardes de configuration, maintenance logicielle, surveillance et urgences. Comparer des changements aux approbations et à la configuration réelle. Des secrets partagés ou changements de règles non suivis compliquent prévention et enquête.

Inspecter le filtrage et la détection aux frontières pertinentes. Comprendre l’objectif et tester des règles représentatives; un pare-feu présent ne prouve pas la sûreté du trafic. Examiner règles trop permissives, exceptions temporaires, objets périmés, interfaces d’administration exposées et responsabilité de recertification. Les alertes parviennent à des personnes autorisées et informées.

## Corriger, surveiller et répondre

Les correctifs réduisent l’exposition aux faiblesses connues, mais dépendent de la découverte, priorité, tests, déploiement et vérification des actifs. Examiner les mises à jour applicables, appareils non soutenus et retards. Comparer les rapports aux inventaires indépendants et vulnérabilités. L’état « envoyé » ne prouve pas l’installation.

La surveillance corrèle si possible les données de terminaux et réseaux aux identités, applications et menaces. Déterminer les événements collectés, la priorité et la capacité d’enquête chronologique. Tester des alertes depuis leur création jusqu’au triage, confinement, escalade et clôture. Un arriéré ou de nombreux faux positifs affaiblissent la détection réelle.

Les procédures couvrent appareils perdus, logiciels malveillants, comptes compromis, activité réseau suspecte et systèmes vulnérables. Vérifier la capacité à isoler, préserver les preuves, rétablir le service et informer les responsables. L’isolement peut interrompre les activités; l’autorité et les solutions sûres doivent être claires.

| Affirmation de contrôle | Preuves à comparer | Préoccupation d’audit |
| --- | --- | --- |
| Les appareils sont gérés | Inventaire, console, observations réseau | Terminaux inconnus ou périmés exclus |
| Les références sont appliquées | Politique et configurations échantillonnées | Exceptions sans revue |
| L’accès distant est contrôlé | Journaux de passerelle et règles | Chemins directs contournant les contrôles |
| Les correctifs sont installés | Déploiement et vérification | « Envoyé » pris pour « installé » |
| Les alertes sont traitées | Dossiers et chronologies | Événements non attribués |

## Analyser l’ordinateur distant

Sélectionner le portable et suivre son utilisateur, état de gestion, configuration, télémétrie, route réseau et droits serveur. Déterminer sa conformité et si une non-conformité bloque ou limite l’accès. Examiner le chemin vers le serveur plutôt qu’une affirmation générale sur la sécurité distante.

Si l’appareil n’est pas géré, évaluer les données accessibles et l’acceptation du risque. S’il est géré mais que sa télémétrie est périmée, déterminer si la politique détecte l’écart. Si des alertes existent, examiner leur traitement. Distinguer contrôles techniques manquants de preuves manquantes et préciser l’effet sur l’assurance.

Une conclusion solide relie les contrôles de terminal et réseau à un objectif précis. Les recommandations peuvent améliorer rapprochement d’inventaire, conditions d’accès distant, vérification de configuration ou responsabilité d’alerte. Le suivi s’appuie sur les appareils et connexions réels, pas uniquement sur une politique révisée.

## Rapprocher l’état du terminal et l’accès réseau

Comparer l’état de gestion des terminaux aux décisions d’accès réseau. Sélectionner des appareils conformes, non conformes et inconnus. Vérifier politique, dernière communication, mises à jour et ressources accessibles. Tester si un appareil qui cesse de signaler son état est restreint ou reste fiable sur la base d’un statut ancien. Examiner l’approbation et l’isolement des exceptions d’équipement spécialisé.

Les règles réseau ont un responsable, motif, source, destination, service et date de revue selon le processus. Échantillonner les règles temporaires après leur échéance. Pour les chemins critiques, comparer les configurations aux schémas approuvés et dépendances applicatives. Repérer une règle permissive ajoutée pour dépannage et jamais revue.

## Revoir les changements de frontière après un incident

Après incident de sécurité ou refonte réseau, vérifier le retrait ou le renouvellement autorisé des routes et exceptions temporaires. Comparer les règles actuelles au dossier de changement et demander au responsable leur usage métier. Cela révèle une exposition créée par une réponse d’urgence valable qui a dépassé son but.

:::exam-lens Suivre le terminal jusqu’à la ressource protégée
Évaluer inventaire, configuration, routes réseau, accès distant, correctifs, surveillance et réponse. Examiner les contrôles combinés et vérifier leur fonctionnement à partir des preuves d’appareil et de connexion.
:::
