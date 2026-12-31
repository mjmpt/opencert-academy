---
id: cisa-l-4A6
exam: cisa
lang: fr
title: Mesurer la disponibilité et planifier la capacité du service
summary: Un service fiscal en ligne respecte sa cible mensuelle de disponibilité, mais ralentit pendant les échéances de déclaration
  et n’a pas de solution alternative testée pour une dépendance régionale.
---
:::brief Scénario opérationnel
Un service fiscal en ligne respecte sa cible mensuelle de disponibilité, mais ralentit pendant les échéances de déclaration et n’a pas de solution alternative testée pour une dépendance régionale.
:::

## La disponibilité est un résultat métier

La disponibilité signifie qu’un service peut exécuter la fonction requise quand les utilisateurs en ont besoin. La réponse d’un serveur à un contrôle technique ne prouve pas qu’un client peut effectuer sa transaction. L’auditeur identifie les limites du service, les heures ouvrables, les fonctions critiques et les interruptions acceptables avant d’évaluer la disponibilité.

Le service fiscal respecte sa cible mensuelle, mais ralentit aux échéances. La dépendance régionale n’a pas de solution alternative testée. L’audit détermine si les mesures représentent l’expérience utilisateur, si la planification prévoit les pointes et si la continuité répond aux attentes métier.

:::brief Le portail est disponible, mais les dépôts sont impossibles
La surveillance indique que les serveurs Web répondent. Les clients reçoivent des erreurs lorsque la file de base de données grossit, et les demandes au soutien augmentent. La mesure de disponibilité exclut la fonction de dépôt. Il faut une mesure de bout en bout et un responsable capable d’enquêter sur la dégradation avant une panne complète.
:::

## Définir les cibles et leur mesure

Les cibles de service reflètent les exigences métier et dépendances. Définir une panne, une dégradation, une maintenance et une reprise. Identifier le point de mesure, la source de données, l’intervalle, les exclusions et le responsable. Si les cibles figurent dans un accord de niveau de service, vérifier que le contrat mesure le résultat attendu par l’activité.

Employer plusieurs indicateurs au besoin. Associer la disponibilité à la réussite des transactions, aux délais de réponse, à la longueur des files, au taux d’erreur ou au temps de restauration d’une fonction critique. Une moyenne mensuelle peut masquer une panne courte mais grave pendant une pointe. Ventiler par service, région, fonction ou clientèle si cela aide à comprendre.

Valider la mesure. Rapprocher les valeurs rapportées aux données de surveillance, dossiers d’incident et preuves de transaction. Vérifier l’approbation des exclusions de maintenance et le comptage des pannes partielles. Un tableau de bord ne doit pas passer au vert lorsque le service répond techniquement mais ne remplit plus sa fonction principale.

## Prévoir la capacité selon la demande

La gestion de capacité permet aux systèmes et services de répondre à la demande actuelle et prévue. Les prévisions considèrent croissance des transactions, pointes saisonnières, nouvelles fonctions, expansion des données, dépendances et limites de ressources. L’utilisation moyenne ne suffit pas. Le processeur peut être peu sollicité alors que les connexions à la base manquent pendant un pic.

Examiner les tendances de débit, latence, stockage, réseau, longueur des files, connexions simultanées et saturation. Déterminer quelles mesures correspondent à l’objectif de service. Définir les seuils et escalades avant d’épuiser la capacité. Un seuil sans responsable ou réponse ne protège pas le service.

La planification inclut les limites fournisseur et dépendances. Un service infonuagique peut faire évoluer un composant pendant qu’une base de données en aval reste fixe. Un transporteur peut imposer une limite contractuelle. Un service d’identité tiers peut limiter les connexions. Cartographier les goulots et tester le parcours sous charge prévue et maximale.

| Question | Raison | Preuve |
| --- | --- | --- |
| Quelle fonction doit rester disponible? | Définit le résultat de service | Définition du service, processus utilisateur |
| Quand la demande est-elle maximale? | Révèle pointes et saisonnalité | Historique, calendrier métier |
| Quel composant limite le service? | Identifie la dépendance contrainte | Mesures, files et erreurs |
| Qu’est-ce qui déclenche une action? | Permet une réponse précoce | Seuils, alertes, responsable, guide |
| Que se passe-t-il si une région ou un fournisseur échoue? | Teste les hypothèses de résilience | Carte des dépendances, exercice de bascule |
| La reprise a-t-elle respecté la cible? | Compare le résultat aux besoins métier | Chronologie d’incident, dossiers de reprise |

## Distinguer redondance et résilience

La redondance fournit des composants ou voies alternatifs. Elle ne garantit pas la reprise du service. Les solutions peuvent partager alimentation, région, identité, erreur de configuration ou fournisseur réseau. La bascule peut aussi créer des incohérences de données ou dépasser la capacité disponible.

L’auditeur examine conception et tests. Déterminer ce qui bascule, le déclencheur, les données répliquées et le responsable du retour. Les résultats identifient le périmètre, la durée, les erreurs et corrections. Deux régions sur un schéma ne prouvent pas qu’une seule peut traiter la charge complète.

Examiner les solutions manuelles. Elles peuvent maintenir une fonction critique pendant une panne, mais créer des risques de dossiers ou de confidentialité. Définir qui peut les utiliser, quelles transactions consigner et comment les rapprocher après la reprise.

## Revoir la réponse aux incidents et la capacité

Lors d’une dégradation, la surveillance alerte la bonne équipe et fournit des éléments de diagnostic. Les procédures précisent gravité, communications, escalade, reprise et revue. L’exploitation conserve les chronologies et cherche les causes. Des incidents répétés peuvent indiquer un problème de capacité, configuration ou gestion de dépendances.

Vérifier si l’incident est clôturé après la restauration du service ou seulement après résolution de la cause. Un redémarrage peut rétablir temporairement le service. Le responsable suit les corrections et confirme les évolutions de capacité, architecture ou surveillance nécessaires.

Examiner les changements planifiés touchant la capacité, tels que nouvelles fonctions, migrations et transitions fournisseur. Le projet estime la demande et teste la performance avant livraison. Si le changement provoque un pic, le responsable doit pouvoir accroître la capacité ou limiter le déploiement.

## Examiner l’échéance fiscale

L’auditeur compare les résultats de transactions clients aux mesures du portail pendant les pointes. Il examine les délais, la croissance des files, la capacité de base, incidents et dépendances régionales. Le rapport de disponibilité exclut les dépôts échoués et la région alternative n’a jamais été testée sous charge de production.

Le rapport relève la lacune de mesure et l’hypothèse de reprise non testée. L’auditeur ne prétend pas qu’une panne régionale se produira sûrement. Il recommande une mesure fondée sur les dépôts réussis, des seuils de capacité attribués à un responsable et un test réaliste de bascule. Le suivi vérifie l’inclusion du parcours complet.

## Évaluer les hypothèses fournisseur et régionales

Une option de reprise s’évalue selon le service métier et ses dépendances. Vérifier si la capacité alternative est prévue au contrat, si les identifiants et données peuvent être utilisés ailleurs et si le soutien peut exécuter le processus. Un plan peut supposer l’indépendance d’une région alors que l’identité, le DNS ou le réseau sont partagés. Valider ces hypothèses par un test et consigner les conditions empêchant un exercice complet.

## Ce que cet objectif évalue

Rechercher des mesures alignées sur l’activité, des données de performance validées, des prévisions de demande, des seuils surveillés et des dépendances de continuité testées. La disponibilité d’un composant ou une conception redondante ne prouve pas celle du service métier.

:::exam-lens Mesurer la fonction utilisateur à travers ses dépendances
Choisir l’action qui définit le service métier, valide les mesures de bout en bout et teste capacité et bascule dans des conditions pertinentes. La disponibilité concerne le résultat du service, pas l’état d’un composant.
:::
