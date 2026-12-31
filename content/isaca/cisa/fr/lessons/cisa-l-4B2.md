---
id: cisa-l-4B2
exam: cisa
lang: fr
title: Évaluer la résilience des services métier
summary: Un portail client reste accessible pendant une panne de région infonuagique, mais ses services d’identité et de paiement
  sont indisponibles. Les utilisateurs ouvrent la page sans pouvoir effectuer leurs transactions.
---
:::brief Scénario opérationnel
Un portail client reste accessible pendant une panne de région infonuagique, mais ses services d’identité et de paiement sont indisponibles. Les utilisateurs ouvrent la page sans pouvoir effectuer leurs transactions. La direction qualifie l’architecture de résiliente parce que la couche Web comporte plusieurs instances.
:::

## Définir la résilience en termes de service

La résilience est la capacité d’un système ou service à fournir des résultats acceptables malgré une perturbation, à rétablir ses capacités et à s’adapter à l’expérience. L’organisation définit sa signification exacte et ses cibles. L’audit examine le service métier et ses dépendances, pas le nombre de serveurs redondants.

Le portail montre la différence entre disponibilité d’un composant et résilience du service. Les pages sont accessibles, mais les clients ne peuvent ni s’authentifier ni payer. Définir « disponible » selon le point de vue utilisateur et métier. Repérer les transactions critiques, modes dégradés acceptables, limites de service et preuves permettant de déterminer si les clients effectuent les tâches essentielles.

La résilience comprend préparation, réponse, reprise et apprentissage. Elle peut mobiliser architecture technique, procédures, personnel, fournisseurs, communications, intégrité des données et autorité décisionnelle. Une conception prévient certaines défaillances, en tolère d’autres et rétablit les services qu’elle ne peut protéger. Aucun contrôle n’élimine toute perturbation; la direction comprend les hypothèses et risques résiduels.

## Cartographier les modes de défaillance et dépendances

Établir la carte depuis l’action utilisateur jusqu’à l’identité, l’application, le réseau, les données, le paiement, la surveillance et les fournisseurs. Repérer les dépendances partagées entre composants supposés distincts. Deux instances d’application dans des zones différentes peuvent partager un répertoire, plan de contrôle, chemin réseau, version logicielle ou équipe privilégiée. La redondance n’aide que si la voie alternative est indépendante du scénario considéré.

Employer des scénarios réalistes de menace et de danger : panne de matériel, défaut logiciel, erreur de configuration, activité malveillante, perte d’installation, panne fournisseur, capacité épuisée ou absence de personnel clé. Évaluer les combinaisons où une panne touche aussi la reprise. Le but est de révéler les hypothèses, pas de prédire chaque événement.

Pour chaque scénario, demander ce qui échoue, ce qui le détecte, ce qui continue, qui décide et quelles preuves confirment la reprise. Vérifier si la dégradation est visible à la surveillance et aux utilisateurs. Des mesures d’infrastructure saines peuvent coexister avec l’échec des transactions métier. La surveillance couvre les résultats et dépendances importants, et attribue l’enquête des alertes.

## Évaluer les protections d’architecture et d’exploitation

Examiner les choix de conception favorisant la continuité : distribution des composants essentiels, marge de capacité, isolement des pannes, connectivité alternative, réplication, contrôle de configuration et reprise. Évaluer la conception selon les scénarios. Une fonction technologique ne prouve pas automatiquement la résilience; inspecter configuration, périmètre, limites et comportement testé.

Les pratiques opérationnelles comptent autant que l’architecture. La maîtrise des changements réduit le risque qu’un déploiement désactive les composants redondants. La gestion de capacité peut prévenir la surcharge lors d’une bascule. Les références de configuration facilitent la restauration d’un état connu. Les procédures identifient les décideurs et communications. Le personnel doit exploiter un mode dégradé sans créer de dossiers dangereux ou incohérents.

Une bascule peut ajouter un risque. Le basculement automatique peut diriger le trafic vers une réplique défaillante, ou un identifiant partagé permettre à un attaquant de toucher les environnements principal et alternatif. Une procédure manuelle évite peut-être une bascule dangereuse, mais sera trop lente si l’autorité est floue. Tester le chemin réel de décision et d’exécution plutôt que supposer l’automatisation ou l’intervention humaine plus sûre.

## Évaluer la reprise et la cohérence des données

Déterminer comment l’organisation restaure services et données. Identifier les dépendances, séquence, personnel, ressources alternatives et validations. Un système n’est pas rétabli dès qu’un processus démarre. Confirmer que les utilisateurs effectuent les transactions prioritaires et que les dossiers sont complets et cohérents.

Réplication et sauvegarde traitent des scénarios différents. La réplication peut soutenir la disponibilité, mais copier une modification erronée ou malveillante. Une sauvegarde peut préserver un état antérieur, mais la restauration demande du temps et peut nécessiter d’autres identifiants ou infrastructures. Comprendre ces différences et tester le chemin adapté.

Pour le portail, évaluer les solutions alternatives des fournisseurs d’identité et de paiement, le comportement des sessions après bascule et la sûreté des nouvelles tentatives. Une nouvelle tentative dupliquant un paiement constitue un échec métier même si l’API indique réussite. Le rapprochement et le traitement idempotent peuvent faire partie des preuves de résilience. Vérifier les affirmations par tests et dossiers d’incident.

## Exercer les hypothèses et tirer des enseignements

Les exercices testent un objectif défini et révèlent la coordination des personnes, processus, technologies et fournisseurs. Un exercice de discussion valide les rôles et décisions. Un test technique vérifie un composant dans des conditions particulières. Aucun ne prouve seul la reprise complète du service. Comprendre périmètre, exclusions, protections de production et ressemblance avec une perturbation crédible.

Examiner plans, scénarios, participants, délais observés, défauts et corrections. Vérifier les dépendances et résultats métier testés. Un test confirmant la présence d’un fichier de sauvegarde est plus limité qu’une restauration validée par l’application. Une bascule dans un environnement isolé ne prouve pas la coordination fournisseur ou les communications clients.

Examiner les incidents réels pour les alertes tardives, contournements prolongés, problèmes de rapprochement ou autorité floue. Comparer l’expérience à l’analyse de risque et à la carte de service. Les enseignements mettent à jour conception, procédures, formation, ententes fournisseur et priorités de reprise. Attribuer les corrections et vérifier plus tard leur efficacité.

## Utiliser les mesures avec leur contexte

Les indicateurs peuvent mesurer réussite de transactions, détection, reprise, résultats de tests, couverture des dépendances, défauts d’exercice et incidents répétés. Définir calcul et décision appuyée par chacun. Un délai moyen de reprise peut masquer un cas extrême ou exclure la validation métier. Présenter distributions et exceptions lorsqu’une moyenne cache un risque important.

| Preuve | Ce qu’elle peut établir | Ce qu’elle n’établit pas à elle seule |
| --- | --- | --- |
| Inventaire de composants redondants | Une certaine capacité en double existe | Domaines de défaillance indépendants ou continuité |
| Test de bascule réussi | Une voie précise a fonctionné au test | Reprise de toute perturbation ou intégrité des données |
| Dossier de sauvegarde terminée | Le processus de sauvegarde a signalé sa fin | Restauration utilisable et validation métier |
| Tableau de disponibilité | Les tests techniques définis ont réussi | Transactions client de bout en bout réussies |
| Revue d’incident | La réponse et les leçons ont été documentées | Efficacité durable des corrections |

## Formuler une conclusion d’assurance

L’auditeur relie objectifs de résilience, besoins du service, architecture, contrôles opérationnels, exercices et incidents. Recueillir des preuves à travers ces couches. Les entretiens expliquent la conception, mais les corroborer par configuration, surveillance, résultats de tests et validation des transactions. Pour une dépendance fournisseur, examiner les assurances disponibles et les propres mesures et solutions de l’organisation.

Pour le portail, indiquer que la redondance Web ne maintient pas la transaction client lorsque les dépendances d’identité et de paiement échouent. Déterminer si l’activité accepte cette exposition et si des solutions ont été testées. Une recommandation peut améliorer la carte de dépendances, valider la reprise complète ou établir un mode dégradé maîtrisé. Le choix dépend de l’impact et de la faisabilité.

:::exam-lens Tester le service complet pendant une perturbation
Évaluer indépendance des dépendances, détection, continuité, reprise, intégrité, qualité des exercices et suivi. Les preuves de résilience montrent des résultats métier acceptables, pas seulement des composants redondants.
:::
