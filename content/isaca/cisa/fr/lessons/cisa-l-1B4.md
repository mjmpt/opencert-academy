---
id: cisa-l-1B4
exam: cisa
lang: fr
title: Utiliser l’analyse d’audit sans croire aveuglément ses résultats
summary: Une équipe reçoit un grand export de transactions pour chercher des paiements fournisseurs en double et des actions
  administrateur inhabituelles. Les données proviennent de deux systèmes aux identifiants différents.
---
:::brief Scénario opérationnel
Une équipe d’audit reçoit un grand export et cherche les paiements fournisseurs en double et les actions administrateur inhabituelles. Les données viennent de deux systèmes dont les identifiants diffèrent.
:::

## L’analyse élargit la population inspectée

L’analyse d’audit exploite les données pour repérer motifs, relations, exceptions et changements pouvant orienter les travaux. Un script compare les dossiers plus vite qu’un examen manuel. Le résultat ne se valide pas seul. Avant de s’y fier, l’auditeur comprend la source, la population, les champs, transformations et règles.

L’équipe recherche les paiements en double. Le système financier identifie les fournisseurs par ID fournisseur. Les achats utilisent un ID de partenaire. Si la correspondance est incohérente, une jointure peut omettre des correspondances légitimes ou réunir des fournisseurs différents. Avant le test, il faut une table de correspondance fiable, une définition du doublon et une vérification d’exhaustivité des sources.

L’analyse soutient planification, tests de contrôle, procédures de fond, surveillance et suivi. Elle peut indiquer où approfondir. Elle ne prouve automatiquement ni fraude, ni défaillance, ni impact métier. Une valeur aberrante est un signal à enquêter.

:::brief Des paiements qui semblent doublés
La requête trouve deux paiements du même montant et de la même date de facture. L’un concerne une autre entité juridique et un autre numéro de facture. Un autre semble être un paiement fractionné saisi par deux unités. Le résultat oriente l’examen, mais l’auditeur vérifie les dossiers source et le processus avant de conclure à un doublon.
:::

## Relier l’analyse à un objectif d’audit

Commencer par la question. « Repérer l’activité inhabituelle » est trop large. « Identifier les factures du même fournisseur, référence, devise et montant payées plus d’une fois au trimestre » définit un motif testable. Déterminer si crédits, annulations, change et factures fractionnées modifient la logique.

Pour l’activité administrateur, définir les actions et comptes importants. Un compte de service peut réaliser des milliers de changements ordinaires; un administrateur humain peut n’utiliser un compte d’urgence que deux fois. Une requête classant les volumes peut faire ressortir l’automatisation et manquer une action rare et grave. Objectif, menace et processus guident les attributs à analyser.

Le plan précise systèmes source, propriétaire, période, champs, extraction, logique, résultat attendu et validation. Il indique aussi le traitement des exceptions afin qu’une requête ponctuelle soit reproductible.

## Valider les données avant transformation

Vérifier l’exhaustivité du périmètre. Comparer nombres, limites de dates, identifiants et totaux à une source ou un rapport fiable. Examiner filtres d’extraction et droits. Déterminer si des dossiers peuvent être modifiés ou supprimés et si l’historique est inclus. L’état courant seul ne suffit pas pour tester une activité passée.

Évaluer sens et qualité des champs. Une date peut être locale dans un système et UTC dans l’autre. Un ID utilisateur vide peut signifier automatisation, omission ou jointure échouée. Un code peut changer de sens après une mise à jour. Consulter les dictionnaires, valider auprès des responsables et comparer les champs importants aux dossiers source.

Documenter la préparation : normalisation, dédoublonnage, jointures, exclusions, valeurs vides, conversion monétaire et fuseaux. Conserver source et transformations. Un tableur qui change le format de date ou enlève les zéros en tête peut réunir silencieusement des dossiers distincts.

## Concevoir et tester la logique

Traduire la question en règles précises. Un test de paiement en double peut regrouper fournisseur normalisé, numéro de facture, devise, montant et état. Un test de quasi-doublon peut comparer des références selon un seuil. Un spécialiste valide la logique et des exemples connus avant l’application à toute la population.

Tester faux positifs et négatifs. Un fractionnement légitime connu révèle une règle trop large. Un doublon antérieur vérifie la détection. Examiner les dossiers proches du seuil. Aucune exception peut signifier résultat exact, mais aussi mauvais champ, période, jointure ou filtre.

Pour une analyse importante, recalculer indépendamment ou employer une autre méthode. Comparer un échantillon de montants aux données source. Tester les lignes sans correspondance et les correspondances multiples. Pour un score de risque, examiner caractéristiques, pondérations et limites. Un tableau soigné peut cacher de mauvaises entrées.

| Étape | Question de contrôle | Preuve à conserver |
| --- | --- | --- |
| Extraction | La période et les sources sont-elles couvertes? | Requête, paramètres, nombres, responsable |
| Préparation | Quelles données ont été transformées ou exclues? | Script et historique |
| Analyse | La règle représente-t-elle l’objectif? | Définition, tests, version |
| Validation | Les cas connus donnent-ils le résultat attendu? | Recalcul, rapprochement, exemples |
| Enquête | Quel est le sens métier des exceptions? | Sources, réponse, décision |
| Conclusion | Quelle population et quel risque sont établis? | Limites et conclusion liée aux preuves |

## Interpréter avec scepticisme professionnel

Une liste d’exceptions fournit des pistes. Enquêter pour déterminer si chaque dossier correspond au test et enfreint le critère. Un montant identique peut être un paiement récurrent. Une action administrateur inhabituelle peut être une maintenance approuvée. Un événement normal en apparence peut être non autorisé si le compte est compromis.

Regrouper par unité, acteur, heure, service et type. Les tendances peuvent révéler une faiblesse invisible sur des cas isolés, mais l’agrégation masque aussi les valeurs aberrantes. Examiner les résumés et dossiers sous-jacents. Une moyenne ne suffit pas si quelques événements graves déterminent le risque.

Choisir une unité adaptée. Un total quotidien peut cacher des doublons le même jour. Un décompte utilisateur peut réunir plusieurs identités. Une agrégation fournisseur peut masquer une filiale. L’unité correspond au critère et au risque; sinon, affiner le test ou limiter la conclusion.

## Protéger les données et maîtriser l’outil

Les données d’audit peuvent contenir renseignements personnels, identifiants, montants et comportements sensibles. Utiliser outils et dépôts approuvés, limiter accès et champs, appliquer la conservation. Une analyse infonuagique peut ajouter un fournisseur et un nouvel emplacement; vérifier son autorisation et les exigences de partage.

Les scripts sont également maîtrisés. Conserver la version d’audit, limiter les changements et examiner les modifications importantes. Une requête écrite par le propriétaire du processus peut servir, mais l’auditeur en valide la logique. Examiner un script externe avant usage. Stocker les secrets de façon sûre, sans les intégrer au code ou dossier.

L’automatisation amplifie une erreur. Une jointure erronée appliquée partout produit une erreur cohérente à grande échelle. Le réviseur inspecte la logique et des échantillons, sans déduire l’exactitude du volume ou de l’apparence. Consigner analyste et revue.

## Exemple de revue de paiements

Rapprocher d’abord l’export financier aux totaux de période et vérifier l’inclusion des paiements annulés et inversés. Valider la correspondance fournisseurs aux achats. La requête regroupe fournisseur, référence, devise, montant et statut; elle signale séparément des références proches pour repérer les erreurs de saisie.

Tester la requête avec paiements fractionnés légitimes et doublons connus. Examiner les sorties avec images de facture, approbations, confirmation bancaire et notes de crédit. Un dossier est confirmé en double, un autre est un versement valide et un troisième reste indécidable faute de correspondance à l’entité juridique. Rapporter le doublon confirmé et la limite, pas chaque résultat comme constat.

Pour les activités d’administrateur, une analyse distincte regroupe actions par compte et opération. Vérifier fuseau, exclure l’activité planifiée seulement après validation du registre de service et examiner les actions privilégiées autour de la mise en production. Un volume inhabituel oriente l’enquête sans établir l’intention.

## Garder l’analyse reproductible

Un autre réviseur doit pouvoir relancer ou examiner le travail. Conserver requête, fichiers ou références source, définitions, paramètres, transformations, résultats, validations et décisions. Étiqueter les analyses exploratoires jusqu’à validation. Noter version et date d’extraction.

Si la requête change après l’audit, conserver la version qui appuyait la conclusion. Si un système change le sens des données, réévaluer l’analyse. On peut réutiliser les méthodes seulement si population, définitions et hypothèses de risque restent valides.

## Ce que cet objectif évalue

Définir objectif et population, valider entrées et logique, tester des cas connus, enquêter avec des preuves source et limiter la conclusion aux résultats établis. Une sortie de requête seule ne prouve ni faute ni contrôle défaillant.

:::exam-lens Traiter la sortie comme une piste à valider
Choisir une réponse qui valide données et logique puis corrobore les exceptions indépendamment. Un résultat analytique seul ne prouve pas une faute ou un contrôle défaillant.
:::
