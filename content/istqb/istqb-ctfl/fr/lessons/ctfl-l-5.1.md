---
id: ctfl-l-5.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: fr
title: "Planification des tests, contributions aux itérations et critères d’entrée ou de sortie"
summary: "Structurer un plan de test autour du périmètre, du calendrier, des risques et de l’approche ; expliquer la contribution des testeurs aux planifications de version et d’itération ; distinguer les critères d’entrée (Definition of Ready) des critères de sortie (Definition of Done)."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: [Certified Tester Foundation Level (CTFL) v4.0, Managing The Test Activities]
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide"
    checked: '2026-12-30'
    expect: [Definition of Done, Product Backlog, Increment]
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Désaccord sur la préparation au lancement chez un exploitant régional de transport
Un opérateur ferroviaire prépare une mise à jour trimestrielle de son application mobile de billetterie, avec plafonnement tarifaire sans contact et validation hors ligne. Trois semaines avant la bascule prévue, la responsable du développement annonce la fin du gel des fonctionnalités et demande à QA de valider la mise en production. La responsable des tests refuse : le matériel de validation des tarifs pour la préproduction n’est arrivé que deux jours plus tôt, trois stories API essentielles n’ont pas encore de critères d’acceptation approuvés et l’automatisation de régression de la synchronisation hors ligne n’a pas été exécutée. Les deux équipes ont travaillé dur, mais aucune ne partageait de plan écrit définissant les conditions de démarrage et de fin des tests.
:::

## Pourquoi rédiger un plan de test avant l’exécution

Un **plan de test** consigne les objectifs de test, les ressources disponibles, le calendrier, les risques et l’approche générale d’un projet ou d’une version. Le rédiger oblige l’équipe à examiner tôt des questions pratiques délicates, tant qu’il reste du temps pour recruter des spécialistes, approvisionner le matériel, négocier le périmètre ou déplacer des jalons.

Dans ISTQB CTFL v4.0 (objectif FL-5.1.1, K2), le plan de test remplit quatre fonctions essentielles :

1. **Consigner les moyens et le calendrier nécessaires aux objectifs de test.** Au lieu de dépendre d’accords verbaux de couloir, l’équipe documente les activités de chaque phase, leurs responsables et les dates auxquelles environnements et données doivent être prêts.
2. **Montrer l’alignement des tests avec la politique et la stratégie.** Les organisations disposent souvent d’une politique de test générale et d’une stratégie commune à plusieurs produits. Le plan du projet montre comment l’initiative suit ces normes ou justifie explicitement une dérogation, par exemple l’absence de matrice formelle de compatibilité si l’application vise une seule version du matériel kiosque.
3. **Coordonner les attentes des parties prenantes.** Responsables produit, développeurs, conformité, exploitation et fournisseurs interprètent différemment le mot « testé » tant que le plan ne traduit pas les objectifs en livrables, jalons et rythmes de compte rendu concrets.
4. **Vérifier que les activités planifiées peuvent satisfaire aux critères convenus.** En reliant niveaux de test, objectifs de couverture et effectifs aux critères d’entrée et de sortie, le plan vérifie de façon réaliste que le calendrier permet d’atteindre le niveau de qualité attendu.

Le processus de planification apporte souvent autant de valeur que le document final. Dans un programme en cascade, le plan peut être un document unique, établi selon un modèle aligné sur ISO/IEC/IEEE 29119-3. Dans une équipe Agile, la planification est plus légère et continue : certains éléments résident dans un wiki partagé, un tableau de version ou la configuration du pipeline CI et évoluent avec les connaissances sur le produit et ses risques. Dans les deux cas, la réflexion ne peut être omise.

## Anatomie d’un plan de test complet

Les équipes adaptent le niveau de détail et le format au contexte, mais un plan complet couvre généralement sept domaines. Cette liste évite les oublis, par exemple prévoir des heures d’exécution sans budgéter l’anonymisation des données de test ou l’actualisation de l’environnement.

| Partie du plan | Questions traitées | Exemple concret (application mobile de billetterie) |
|---|---|---|
| **Contexte des tests** | Quel est le périmètre inclus et exclu, quels sont les objectifs et quelle est la base de test ? | Inclus : plafonnement sans contact et validation QR hors ligne ; exclu : micrologiciel des tourniquets ; base : spécification tarifaire v3.2 et notes PCI DSS. |
| **Hypothèses et contraintes** | Quelles conditions doivent être vraies et quelles limites strictes encadrent l’exécution ? | Hypothèse : les terminaux de validation de préproduction reflètent le micrologiciel de production ; contrainte : six semaines avant le changement d’horaire d’automne. |
| **Parties prenantes** | Qui participe, avec quels rôles, et faut-il former ou recruter ? | Responsable QA, ingénieurs iOS/Android, architecte sécurité transport et deux spécialistes contractuels en accessibilité à former aux lecteurs d’écran. |
| **Communication** | À quel rythme, par quels canaux et avec quels modèles les statuts sont-ils communiqués ? | Triage quotidien des défauts à 09:30 dans la messagerie, tableau de bord CI automatisé pour les tests de fumée, rapport hebdomadaire aux responsables exploitation. |
| **Registre des risques** | Quels risques produit ou projet menacent qualité, calendrier ou conformité ? | Risque produit : double facturation après perte du réseau cellulaire ; risque projet : retard des cartes NFC de test certifiées du fournisseur. |
| **Approche de test** | Quels niveaux, types, techniques, livrables, degrés d’indépendance, critères, métriques, données et environnements faut-il ? | Vérifications de contrat API en CI, partitionnement en classes d’équivalence et analyse des valeurs limites sur les plafonds, test d’intrusion indépendant, profils de voyageurs synthétiques. |
| **Budget et calendrier** | Quels efforts et montants sont alloués, et quand sont les jalons ? | 480 heures de test, quota de ferme d’appareils cloud de `$14,000`, fenêtre UAT du 12 au 19 octobre. |

La section **approche de test** constitue le cœur opérationnel du plan. Elle relie la stratégie organisationnelle (directives générales d’automatisation, d’indépendance et d’outillage) aux risques propres à la version. C’est aussi là qu’il faut indiquer les **dérogations** à la politique ou à la stratégie de test et préciser qui les a approuvées.

:::predict Une équipe choisit une courte page Confluence évolutive plutôt qu’un PDF signé de 40 pages pour son plan de test. Est-ce toujours un plan valide au sens CTFL v4.0 ?
Oui. La validité dépend du contenu et de l’objectif, pas du format ni du nombre de pages. Tant qu’il consigne objectifs, périmètre, approche, risques, critères, rôles, communication et calendrier, un document évolutif léger ou un tableau structuré lié à la CI convient aux contextes itératifs et DevOps.
:::

## Contribution des testeurs aux planifications de version et d’itération

Dans un cycle de développement itératif ou Agile, la planification s’effectue à deux horizons imbriqués (FL-5.1.2, K1). La **planification de version** regarde plusieurs itérations à l’avance vers un incrément livrable ou un jalon important. La **planification d’itération** se concentre sur le travail auquel l’équipe s’engage pour le prochain sprint ou la prochaine itération.

Les testeurs ne devraient pas attendre la fin de la planification pour recevoir une liste de tickets. Cela transforme les tests en goulot d’étranglement et laisse les ambiguïtés se cacher jusqu’à l’existence du code. Leur participation directe aux deux horizons déplace la prévention des défauts vers l’amont :

- **Pendant la planification de version**, les testeurs aident à rendre le backlog produit clair et testable, avec des critères concrets. Avec les responsables produit et architectes, ils font émerger tôt les risques produit et projet, estiment le travail de test associé aux éléments à venir, contribuent à l’approche de test globale et planifient les travaux transversaux, comme les références de performance, les examens de sécurité et les approbations réglementaires.
- **Pendant la planification d’itération**, ils examinent les stories candidates plus finement. Ils analysent les risques de chacune, contestent les formulations impossibles à tester (« paiement rapide », « messages d’erreur intuitifs »), décomposent les stories en tâches de développement et de test (préparation des données, contrôles automatisés, chartes exploratoires, audits d’accessibilité), estiment ces tâches et clarifient les exigences fonctionnelles et non fonctionnelles avant le codage.

Pour la story de plafonnement tarifaire de l’application ferroviaire, le testeur demande pendant la planification de version si le plafond quotidien se réinitialise à minuit local ou au changement de journée de service à 03:00. Répondre maintenant évite une reprise d’architecture trois sprints plus tard. En planification d’itération, il décompose la story en tâches : tests unitaires et limites autour de 02:59:59 et 03:00:00, séquences synthétiques de validations traversant les changements d’heure, puis vérification de la réconciliation hors ligne lorsque deux validations arrivent dans le désordre.

## Critères d’entrée et de sortie : encadrer la qualité aux deux extrémités

Chaque niveau et activité de test fonctionne mieux avec des **critères d’entrée** et de **sortie** explicites (FL-5.1.3, K2). Les critères d’entrée précisent les conditions nécessaires pour démarrer correctement une activité. Les critères de sortie définissent les conditions à satisfaire pour déclarer l’activité terminée.

| Dimension | Critères d’entrée | Critères de sortie |
|---|---|---|
| **Question principale** | Sommes-nous prêts à commencer sans gaspiller l’effort ? | Avons-nous assez d’éléments probants pour terminer correctement ? |
| **Équivalent Agile** | **Definition of Ready (DoR)** pour les stories entrant en développement ou test | **Definition of Done (DoD)** qui fixe le niveau de qualité d’un incrément livrable |
| **Objet** | État des entrées, personnes, outils, données, environnements et stabilité de la version de référence | Exhaustivité des tests, risque résiduel, état des défauts et livrables terminés |
| **Exemples fréquents** | Exigences ou stories testables et approuvées ; environnement disponible ; données anonymisées chargées ; tests de fumée réussis ; cas de test revus | Couverture cible atteinte ; aucun défaut critique ouvert ; revues statiques prévues terminées ; régression automatisée réussie ; défauts consignés |
| **Conséquence d’un oubli** | Blocages répétés, reprises, hausse du coût et dérive imprévisible du calendrier | Risque non vérifié reporté au prochain niveau ou aux clients, avec correctifs urgents ou pannes coûteuses |

Les équipes définissent souvent les critères de sortie selon deux styles complémentaires :

- Les **mesures d’exhaustivité** suivent des seuils numériques : couverture d’instructions ou de branches, densité des défauts sous un plafond, nombre maximal de défauts non résolus par gravité ou proportion de tests en échec résolus.
- Les **critères binaires (oui/non)** vérifient des jalons sans ambiguïté : exécution de chaque cas prévu, réalisation des revues statiques, consignation de toutes les anomalies, réussite des contrôles de régression automatisés dans la CI.

Le syllabus CTFL souligne un point subtil : **l’épuisement du temps ou du budget peut aussi constituer un critère de sortie valide**. Il est rarement souhaitable d’arrêter tôt parce qu’une date réglementaire arrive ou que le financement prend fin. C’est toutefois acceptable sur le plan professionnel uniquement si les parties prenantes examinent les lacunes de couverture et les défauts restants, comprennent le risque résiduel et acceptent formellement de poursuivre sans tests supplémentaires.

:::warning Ne pas faire de la Definition of Ready une barrière bureaucratique
Dans Scrum et les cadres itératifs similaires, la **Definition of Done** protège formellement la qualité de l’incrément. La **Definition of Ready** est une liste de contrôle utile partagée pendant le raffinement du backlog. Refuser toute collaboration sur une story urgente parce qu’une case reste vide nuit au flux. Utilisez les critères d’entrée pour exposer le risque et provoquer rapidement une discussion, pas pour vous retrancher derrière le processus.
:::

## Appliquer ces critères au désaccord de l’équipe ferroviaire

Le désaccord sur le lancement montre l’intérêt pratique de planifier les tests. Si les deux équipes avaient convenu six semaines plus tôt d’un plan léger, trois constats seraient apparus :

1. **Les critères d’entrée des tests système n’étaient pas satisfaits.** Sans critères d’acceptation pour trois stories API, la base de test était incomplète. Le matériel NFC manquant rendait également l’environnement indisponible. L’équipe aurait signalé immédiatement un risque projet au lieu de déclarer les tests « dans les temps ».
2. **Les critères de sortie distinguaient la fin des tests du gel du code.** Le gel du code par le développement satisfait une condition d’**entrée** pour la régression système, pas une condition de **sortie** autorisant la mise en production.
3. **La décision sur le risque revient aux parties prenantes.** Si la direction maintient la date malgré l’absence de régression complète de la synchronisation hors ligne, la responsable des tests consigne les critères de sortie non satisfaits, quantifie le risque de double facturation et demande au responsable produit et à la direction exploitation de reporter la version ou d’accepter explicitement le risque résiduel.

:::exam-lens Ce que CTFL v4.0 demande sur les sections 5.1.1 à 5.1.3
Les questions en situation demandent souvent quelle partie du plan contient un élément : les dérogations à la stratégie organisationnelle relèvent de l’**approche de test**, tandis que le retard du matériel fournisseur relève du **registre des risques** ou des **hypothèses et contraintes**. Attendez-vous aussi à comparer la **planification de version** (horizon long, backlog produit, approche globale) et la **planification d’itération** (un sprint, testabilité des stories, décomposition en tâches), puis la **Definition of Ready** (critères d’entrée) et la **Definition of Done** (critères de sortie). Si l’arrêt des tests avant satisfaction de tous les critères est évoqué, cherchez la réponse indiquant que le manque de temps ou de budget peut imposer l’arrêt si les parties prenantes examinent et acceptent le risque.
:::
