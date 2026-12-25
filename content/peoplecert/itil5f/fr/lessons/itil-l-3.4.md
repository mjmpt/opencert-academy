---
id: itil-l-3.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: fr
title: "Activités de transition"
summary: "Expliquez le travail de transition qui fait passer les offres en production en toute sécurité."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Échec de bascule estivale du service de planification des examens
Un réseau scolaire migre sa plateforme de planification d'examens pendant la coupure d'été. Les tests fonctionnels du logiciel ont réussi en mai, les webinaires enseignants ont eu lieu en juin et le fournisseur a tamponné « Prêt » en juillet. Le matin des inscriptions d'août, des dizaines de salles manquent dans les données migrées, l'accessibilité par lecteur d'écran échoue pour les candidats et le centre de services lit encore des procédures rédigées pour l'ancien outil. La **Transition** a échoué parce que la réussite des tests fonctionnels ne représente qu'une fraction du passage sûr d'un service complet en production.
:::

## La Transition prépare les quatre dimensions pour l'usage en production

Les activités de **Transition** comblent l'écart entre une réalisation testée et une exploitation quotidienne sûre et maîtrisée. Vérifier uniquement que le code tourne laisse personnes, données migrées, procédures d'assistance et fournisseurs externes vulnérables le matin du lancement.

| Dimension de préparation | Preuve de Transition exigée avant mise en ligne | Défaillance d'août qui aurait été évitée |
|---|---|---|
| **Information et Technologie** | Données salles/examens rapprochées et signées par les secrétariats ; charge pointe et accessibilité assistée testées | Salles manquantes et échecs d'accessibilité |
| **Organisations et Personnes** | Analystes support formés et entraînés sur de vrais incidents ; établissements informés des contacts jour J | Agents du support désorientés lisant d'anciennes fiches |
| **Flux de valeur et Processus** | Procédures actualisées, avis limpides et **plan de retour arrière répété** avec seuil de décision et propriétaire | Panique improvisée et retour aux feuilles papier |
| **Partenaires et Fournisseurs** | Permanence pic fournisseur confirmée, contacts d'escalade et délais de réponse contractualisés | Escalades fournisseurs lentes en pleine matinée d'inscription |

## Les jalons de préparation l'emportent sur la pression du calendrier

Un **jalon de préparation (readiness gate)** confronte des preuves objectives à des critères de go/no-go convenus avant la bascule en production. Ces jalons ne sont pas de la bureaucratie dès lors que chaque critère correspond directement à un mode de défaillance réel (données rapprochées, seuil d'anomalies, couverture support formée, retour arrière testé, permanence fournisseur confirmée).

Voyez comment chaque contrôle révèle une faille cachée avant l'arrivée des élèves :
1. **Preuve de réconciliation des données** : Un simple comptage automatique de lignes ne suffit pas ; les secrétariats scolaires doivent rapprocher capacité des salles, aménagements d'examen et listes de candidats avec les sources et valider zéro salle manquante.
2. **Vérification accessibilité assistée et charge de pointe** : Tester en mai avec dix comptes pilotes rate la concurrence du matin d'août et les pièges de focus pour lecteurs d'écran. La Transition valide le double de la charge prévue avec outils d'assistance actifs.
3. **Contrôle des guides et exercices du centre de services** : Plutôt que de miser sur les webinaires enseignants de juin, la Transition vérifie que les analystes résolvent dix pannes réalistes avec les nouveaux guides opératoires.
4. **Seuil et autorité de retour arrière répétés** : Fixez des critères précis de repli (par exemple, échec d'import ou blocage critique d'accessibilité non résolu sous 45 minutes) et prouvez que le Propriétaire de service peut revenir en arrière proprement sans corrompre les réservations actives.

Lorsqu'une date figée au calendrier entre en collision avec des preuves de préparation manquantes, foncer malgré tout transforme l'optimisme en risque direct pour les usagers. Comblez l'écart bloquant, restreignez le périmètre initial (en basculant d'abord un groupement régional) ou exécutez explicitement le plan de repli sous le propriétaire responsable.

## Le Support de vie précoce (ELS) boucle l'apprentissage en production

Même les transitions les mieux répétées rencontrent des imprévus en production : pics réels, questions inédites et latences inter-équipes diffèrent du laboratoire. Le **Support de vie précoce (ELS / hypercare)** fournit une protection renforcée temporaire durant la première fenêtre active :

- Renfort d'effectif support dédié et escalade directe rapide vers ingénieurs de construction et spécialistes fournisseur.
- Revue quotidienne des thèmes d'incidents, anomalies de données et résultats usagers dans les établissements.
- Routage structuré des constats terrain vers **Concevoir**, **Construire** et **Amélioration continue** avant que des accrocs précoces ne se figent en défiance durable.
- Critères explicites de sortie précisant quand l'hypercare redevient exploitation courante (par exemple cinq jours d'inscription consécutifs sans anomalie critique de données ni d'accessibilité).

Dimensionnez l'ELS selon le **risque et la pointe d'usage** : une plateforme d'examens fortement sollicitée pendant les inscriptions d'août réclame une couverture renforcée cette semaine-là puis un régime normal plus léger ensuite.

### Prendre une décision disciplinée de bascule quand les preuves sont incomplètes

Voyez comment le réseau scolaire traite un dilemme fréquent deux jours avant l'ouverture d'août : 98 % des salles sont réconciliées, mais trois tables d'aménagements spécifiques affichent encore des capacités discordantes et le vendeur externe n'a pas confirmé ses numéros d'astreinte week-end. Passer en force garantit le désordre à l'ouverture. À la place, le Propriétaire de service mène une revue structurée go/no-go :
1. **Distinguer blocages critiques et défauts mineurs** : Des capacités manquantes pour candidats à besoins spécifiques menacent directement la conformité légale et l'accès ; un léger décalage de police sur un rapport interne d'administration ne bloque rien.
2. **Exiger correction sous délai strict ou isolement de périmètre** : Imposez aux secrétariats et ingénieurs de corriger les trois tables et d'effectuer un appel de test d'astreinte avec le vendeur sous 24 heures, ou maintenez ces trois établissements sur la procédure de secours pendant que basculent les sites vérifiés.
3. **Consigner les points de surveillance ELS** : Tout défaut esthétique mineur accepté entre dans le suivi quotidien ELS avec responsable et date cible afin de ne rien oublier au démarrage.

Rendre explicites les critères de décision empêche l'agenda de primer sur la sécurité des usagers et protège la confiance des chefs d'établissement.

```text
Liste reconstruite de préparation à la transition (planification des examens) :
- Contrôle des données : rapprochement de 100 % des tables de salles et de candidats, avec validation des secrétariats scolaires
- Pointe et accès : test de charge à 2x le pic d’inscription et validation avec lecteur d’écran
- Contrôle du support : nouveaux scripts du service desk en production ; exercices sur les 10 incidents principaux répétés
- Contrôle du retour arrière : déclencheur de repli répété et autorité go/no-go attribuée à un responsable de service nommé
- Début d’exploitation : point ELS quotidien pendant la semaine d’inscription ; réduire la cadence après 5 jours stables
```

### Différencier des options d'examen proches sur itil-3.4

Les scénarios sur la Transition vérifient si vous confondez **fin de recette QA fournisseur** et **préparation globale d'un service pour la production**. Appliquez trois vérifications :
- Rejetez les options déclarant une mise en ligne prête au seul motif que les tests fonctionnels logiciels ont réussi ou que des webinaires utilisateurs ont eu lieu.
- Préférez les options exigeant des **preuves sur les quatre dimensions** (données migrées rapprochées, support formé avec guides à jour, seuils de repli répétés et permanence pointe fournisseur confirmée) avant de franchir le jalon.
- Choisissez les réponses intégrant un **Support de vie précoce (ELS)** calibré sur le risque, doté de critères de sortie et d'un retour structuré vers Concevoir et Améliorer au lieu de relâcher le suivi le jour du lancement.

:::predict Anticipez avant de vérifier : un sponsor projet soutient que, comme la suite QA fournisseur a validé 100 % des cas fonctionnels, le centre de services n'a besoin ni de scripts actualisés ni d'exercices de repli avant la mise en ligne. Quels deux domaines de préparation manquent ?
**La préparation Personnes/Processus (procédures de support à jour et exercices équipe répétés) et la maîtrise du risque de Transition (seuil et propriétaire de retour arrière répétés).** Les tests fonctionnels prouvent le comportement isolé du logiciel ; ils ne prouvent jamais que le support saura dépanner les usagers en direct ni revenir en arrière proprement si l'ouverture échoue.
:::

:::warning Antipatrons de Transition qui brisent la semaine de lancement
- **Assimiler recette logicielle et préparation du service** : données non rapprochées, scripts dépassés et astreintes fournisseurs non confirmées font chuter des versions techniquement saines.
- **Laisser la date du calendrier écraser un jalon rouge** : une échéance sans preuves transforme l'espoir en incident public.
- **Former les utilisateurs finaux en oubliant le centre de services** : des agents armés des procédures d'hier perdent la confiance dès la première heure.
- **Rédiger un plan de repli sans répéter les déclencheurs** : un retour arrière non testé devient improvisation sous forte pression.
- **Relâcher l'attention dès l'ouverture** : supprimer l'ELS laisse les frictions précoces pousser les équipes vers d'anciens tableurs.
:::

:::exam-lens Points de contrôle Transition de l'objectif itil-3.4 d'ITIL Foundation (Version 5)
- Distinguez **tests de construction/fonctions** et **préparation à la Transition** sur personnes, processus, données migrées, technologie et partenaires.
- Subordonnez la mise en production à des **preuves objectives de préparation** plutôt qu'à la pression du calendrier, incluant un **plan de retour arrière répété** avec seuil et propriétaire nommés.
- Déployez un **Support de vie précoce (ELS)** proportionné au risque et aux pointes pour stabiliser le service et réinjecter les constats réels vers la conception et l'amélioration continue.
:::
