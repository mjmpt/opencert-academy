---
id: ctfl-l-2.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.3]
lang: fr
title: "Tests de maintenance : déclencheurs, portée et analyse d’impact"
summary: "Résumer quand et pourquoi les tests de maintenance sont exécutés sur des systèmes en production, distinguer les déclencheurs de modification, migration et retrait, et appliquer l’analyse d’impact pour définir prudemment l’effort de régression."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Testing Throughout the Software Development Lifecycle
      - Waterfall, Agile, DevOps
  - url: https://dora.dev/capabilities/version-control/
    title: "Version Control (DORA)"
    checked: '2026-12-30'
    expect:
      - version control
      - configuration
      - traceability
  - url: https://dora.dev/capabilities/deployment-automation/
    title: "Deployment Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - deployment automation
      - automated
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Migration et retrait d’une base de données historique chez MetroTransit
MetroTransit maintient son système de cartes de transport en service 24 h sur 24 dans 180 stations. Au cours des six prochains mois, l’équipe doit gérer trois événements opérationnels différents : déployer un correctif d’urgence pour un certificat TLS expiré, migrer la base centrale de fréquentation d’un ancien cluster sur site vers une base cloud gérée, puis retirer un portail de rapports de bornes vieux de dix ans dont les données historiques doivent rester lisibles pendant sept ans pour les audits publics. Aucun événement ne correspond à la création d’un nouveau produit, mais omettre des tests de maintenance ciblés risque de bloquer les portiques des voyageurs du matin.
:::

## Portée des tests de maintenance et différences

Après la mise en production du logiciel, le travail d’ingénierie passe du développement initial à la **maintenance** des systèmes en service : corriger des défauts, s’adapter à un nouvel environnement ou à de nouvelles règles, améliorer les performances ou la maintenabilité, ou retirer sans risque les services en fin de vie. Les **tests de maintenance** évaluent :

1. **Les modifications elles-mêmes**, pour vérifier qu’un correctif, une mise à niveau, un script de migration ou une procédure de retrait fonctionne correctement.
2. **Les parties inchangées du système** qui pourraient subir des effets secondaires involontaires, grâce aux tests de régression.

Contrairement à la création d’un système neuf, la maintenance doit souvent composer avec une documentation historique incomplète ou obsolète, peu d’environnements reproduisant le volume des données de production, de fortes contraintes de disponibilité et des clients qui dépendent du comportement existant. Pour choisir **la quantité** de tests, il faut équilibrer le **risque de la modification**, la **taille du système existant** et la **taille du changement**.

## Trois déclencheurs de tests de maintenance

CTFL v4.0.1 regroupe les événements qui déclenchent les tests de maintenance en **trois catégories** : **modifications**, **migrations** et **retraits**.

### 1. Modifications

Les modifications comprennent les **améliorations planifiées**, les **corrections de défauts planifiées**, les **changements d’urgence** comme les correctifs immédiats pour une panne grave ou une vulnérabilité exploitée, et les **changements de l’environnement opérationnel**, par exemple des correctifs de sécurité du système d’exploitation, des mises à niveau de bibliothèques ou la rotation de certificats TLS.

La portée s’adapte à l’urgence. Une amélioration trimestrielle planifiée peut suivre des cycles complets d’analyse, de conception et de régression. À 2 heures du matin, un correctif d’urgence du système de paiement se concentre d’abord sur la reproduction et la confirmation de la correction, puis sur des tests de fumée et de régression à haut risque. Une validation plus large suit ensuite si le temps était limité.

### 2. Migrations

Une migration déplace un système, une base ou un ensemble de données **d’une plateforme, d’un environnement ou d’une version opérationnelle vers un autre**. Par exemple, la base de fréquentation de MetroTransit peut passer d’Oracle sur site à PostgreSQL dans le cloud. On peut aussi déplacer un client de bureau vers Linux ou mettre à niveau le runtime des portiques.

Les tests de migration vérifient **les deux environnements et le lien entre eux** :
- **Tests opérationnels du nouvel environnement** : configuration, connectivité, latence, contrôles d’accès et basculement.
- **Tests du logiciel migré sur la nouvelle plateforme** : régression fonctionnelle et non fonctionnelle.
- **Tests de conversion et d’intégrité des données** : nombres de lignes, sommes de contrôle, encodages de caractères, décalages de fuseau horaire, règles d’arrondi, intégrité des clés étrangères et répétitions de retour arrière lors du transfert des données historiques.

### 3. Retraits

Quand une application ou un composant arrive en **fin de vie**, sa mise hors service exige des tests attentifs, et pas simplement l’arrêt d’un serveur. Les tests de retrait vérifient :
- **Migration ou archivage des données** : les données historiques, comme les journaux d’audit de MetroTransit conservés sept ans, sont transférées dans un stockage d’archives et restent récupérables et lisibles si un régulateur ou un auditeur les demande.
- **Procédures de restauration et de récupération** : l’équipe vérifie réellement la récupération des archives au lieu de supposer que les sauvegardes fonctionnent.
- **Coexistence et sécurité de bascule** : lorsque les anciens et nouveaux systèmes tournent côte à côte, vérifier qu’aucune tâche d’arrière-plan, webhook ou alimentation de facturation orpheline n’écrit encore dans le service retiré et ne casse une intégration.

| Déclencheur | Exemple MetroTransit | Objectif principal des tests | Risque caché en cas d’omission |
|---|---|---|---|
| **Modification** | Certificat TLS ou correctif de sécurité d’urgence, ou mise à jour planifiée des zones tarifaires | Comportement modifié et régression des parcours liés | Le correctif casse les nouvelles tentatives de lecture de carte ou l’authentification API sans alerte |
| **Migration** | Déplacement de la base de fréquentation du cluster sur site vers le cloud | Fonctionnement de la nouvelle plateforme, intégrité des conversions, régression | Tarifs décimaux tronqués, décalages de fuseau horaire ou plans de requête lents |
| **Retrait** | Arrêt du portail historique de rapports des bornes | Archivage, récupération et restauration d’audit, bascule propre des dépendances | Archives de conformité illisibles ou tâches de facturation en aval en panne |

:::exam-lens Classer rapidement les déclencheurs de maintenance
Associez le déclencheur au **verbe** du scénario :
- « Corriger, mettre à niveau, appliquer un correctif urgent ou actualiser un système d’exploitation ou une bibliothèque » correspond à une **modification**.
- « Déplacer de la plateforme A à la plateforme B ou convertir les données vers un nouveau système » correspond à une **migration**.
- « Décommissionner, mettre fin au service, arrêter ou archiver une application en fin de vie » correspond à un **retrait**.
:::

## Analyse d’impact : décider prudemment quoi tester

Les changements de maintenance touchent des systèmes en service et leurs dépendances accumulées. Tout retester depuis zéro est rarement réaliste, mais ne tester que les lignes modifiées manque les impacts possibles sur les composants appelants. L’**analyse d’impact** évalue quelles parties du logiciel, des données, des tests et des systèmes connectés pourraient être affectées, *avant* de fixer la portée et le calendrier des tests.

En pratique, elle répond à quatre questions :
1. **Quels composants, API, bases de données et systèmes externes dépendent de l’élément modifié ?** Les graphes de dépendance, l’historique de contrôle de versions et les liens de traçabilité dans les deux sens révèlent les impacts directs et indirects.
2. **Quels cas de test et quelles données restent valides, doivent être mis à jour ou retirés ?**
3. **Quels nouveaux tests faut-il rédiger pour le comportement modifié ou le script de migration ?**
4. **Quelle part de la suite de régression faut-il exécuter pour maintenir le risque résiduel à un niveau acceptable ?**

### Difficultés de l’analyse d’impact

Même des équipes expérimentées rencontrent des obstacles dans les systèmes anciens. CTFL signale plusieurs difficultés classiques :
- Spécifications et documentation absentes, obsolètes ou inexactes, avec des connaissances tacites perdues au départ des auteurs d’origine.
- Traçabilité insuffisante ou rompue entre exigences, modules de code, schémas de base et cas de test.
- Cas de test non maintenus ou mal documentés, dont personne ne comprend ni ne garantit la validité.
- Connaissances métier ou outils limités, sans cartographie des dépendances, tests de contrat automatisés, ou avec un couplage désordonné.
- Peu d’attention portée à la maintenabilité lors de la conception initiale, si bien qu’une petite modification se propage de façon imprévisible dans des modules sans rapport.

:::predict MetroTransit retire le mois prochain son ancien portail de rapports de bornes. Un responsable dit : « Il n’y a pas besoin de tests, puisque nous supprimons le logiciel et n’ajoutons pas de fonctionnalités. » Que répondez-vous selon les principes CTFL des tests de maintenance ?
**Le retrait est un déclencheur explicite de tests de maintenance.** Même lors de l’arrêt d’une application, l’équipe doit tester la précision de l’archivage ou de la migration des données, vérifier que les archives peuvent être restaurées et lues pendant la période d’audit de sept ans, et confirmer que les tâches en aval ou intégrations partenaires sont arrêtées proprement ou transférées au service de remplacement.
:::

:::warning Les correctifs d’urgence nécessitent aussi une analyse d’impact
Lorsqu’une panne critique survient, les ingénieurs peuvent ressentir une forte pression pour expédier immédiatement un correctif d’une ligne. Même une **vérification d’impact de cinq minutes**, couvrant les appelants directs, migrations de base et tests de fumée et de confirmation critiques, réduit nettement le risque de transformer un incident en panne en cascade plus grave.
:::

## Liste de préparation avant une modification de maintenance

Avant une fenêtre de modification, migration ou retrait, MetroTransit s’accorde sur une courte vérification de préparation :
- **Identifier le déclencheur** : modification, migration ou retrait, et son urgence, planifiée ou immédiate.
- **Effectuer l’analyse d’impact** avec les différences du contrôle de versions, les liens de traçabilité et les cartes de dépendances pour définir les zones modifiées et les cibles de régression.
- **Mettre à jour les produits de test** : actualiser les données de test obsolètes, ajuster les assertions touchées et ajouter des tests de migration ou de restauration des archives.
- **Répéter le retour arrière et vérifier l’observabilité** via des pipelines de déploiement automatisés afin de pouvoir annuler proprement une régression inattendue.
- **Consigner le risque résiduel** pour les parties prenantes si les délais imposent une fenêtre de régression d’urgence plus restreinte, puis planifier les contrôles complémentaires après stabilisation.

Traiter modifications, migrations et retraits avec la même rigueur structurée que les nouvelles fonctionnalités, en s’appuyant sur l’analyse d’impact et une traçabilité fiable, protège la disponibilité sans paralyser les opérations.
