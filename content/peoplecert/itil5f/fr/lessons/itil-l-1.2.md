---
id: itil-l-1.2
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-1.2]
lang: fr
title: "Termes d'expérience, de stratégie et de transformation"
summary: "Expliquez l'expérience, la stratégie et la transformation et la manière dont chaque terme oriente une décision de gestion."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["Digital product and service management concepts", "value creation"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cas de gouvernance du comité de programme
Le comité de programme d'un espace de travail numérique examine un portail employés récemment lancé. La disponibilité système atteint 99,9 %, mais la participation aux formations a chuté et deux services financiers ont discrètement conservé leurs anciens tableurs parce que les clôtures de fin de mois semblaient plus lentes et moins claires. Autour de la table, un dirigeant qualifie toute mise à niveau logicielle de « transformation », un autre assimile la feuille budgétaire annuelle à une « stratégie » et le support souligne la frustration des utilisateurs. Avant d'approuver le financement de la phase deux, le comité a besoin de définitions opérationnelles nettes qui gouvernent réellement les choix d'investissement et de retrait.
:::

## Définir expérience, stratégie et transformation par des tests observables

Dans ITIL Foundation (Version 5), le vocabulaire n'a d'utilité que lorsqu'il change la manière dont les responsables évaluent les preuves et engagent les ressources. Chacun de ces trois termes porte un test concret de gouvernance :

| Terme de gouvernance | Définition opérationnelle | Test concret de preuve | Imitation faible à rejeter |
|---|---|---|---|
| **Expérience** | Manière dont un consommateur perçoit et juge une offre en accomplissant des tâches réelles | Tâches menées sans contournements parallèles, clarté du guidage et confiance lors d'une reprise | Disponibilité technique ou millisecondes d'affichage seules |
| **Stratégie** | Ensemble délibéré de choix orientant des ressources finies vers des résultats définis sur une période donnée | Résultat prioritaire nommé, réallocation budgétaire ET **exclusions explicites** (ce qui ne sera pas poursuivi) | Tableau budgétaire annuel ou liste de souhaits approuvant chaque demande |
| **Transformation** | Évolution durable de la façon de créer et délivrer la valeur touchant ensemble structure, compétences, technologie, partenaires et mesures | Mois de comportements quotidiens modifiés, retrait des anciens contournements et résultats durablement améliorés | Remplacement d'un outil le jour J alors que habitudes, incitations et métriques restent inchangées |

## L'expérience se juge au point d'usage

La disponibilité technique et la rapidité de réponse des serveurs comptent, mais ne suffisent jamais à créer une bonne expérience. Un portail qui charge en 200 millisecondes avec des libellés ambigus et des erreurs silencieuses produit une mauvaise expérience sous la pression d'une clôture mensuelle. À l'inverse, un parcours légèrement plus lent peut inspirer une réelle confiance si les statuts sont limpides, si les contrôles expliquent comment corriger la saisie et si le support reste joignable pendant la semaine de clôture.

L'expérience recouvre trois moments clés dans le parcours du consommateur :
- **Clarté avant l'action** : Un comptable distingue-t-il d'un coup d'oeil quels champs sont obligatoires, quelle heure limite s'applique et où part le chiffre soumis ?
- **Confiance durant l'exécution** : Le portail confirme-t-il la réception sans ambiguïté avec horodatage et identifiant de référence, au lieu de tourner à vide ou de perdre des lignes non enregistrées ?
- **Appui lors de la reprise** : Lorsqu'une erreur survient le 28 du mois, l'utilisateur obtient-il une aide compétente avant l'expiration du délai de clôture ?

Considérez les **contournements** comme une preuve objective d'expérience. Lorsque des équipes conservent des tableurs parallèles à côté d'un outil officiel, elles démontrent que le parcours officiel leur coûte trop de temps, de clarté ou de certitude. Rejeter ces contournements comme de l'entêtement ou imposer l'usage par note interne empêche la direction de voir des défauts réels de conception et de support.

## La stratégie exige des arbitrages et des exclusions explicites

Un budget permet d'exécuter une stratégie, mais un budget seul n'est pas une stratégie. De même, un support listant douze priorités ambitieuses sans aucun arbitrage ne guide aucune décision quotidienne dès que l'ingénierie et le support atteignent leurs limites de capacité. Une véritable stratégie énonce :
1. **Le résultat choisi** sur un horizon défini, exprimé en termes métier mesurables plutôt qu'en noms d'outils.
2. **Les priorités financées** qui reçoivent en premier effectifs rares, capacité fournisseur et attention managériale.
3. **Les exclusions délibérées** : ce que l'organisation choisit de différer, dé-financer ou retirer lorsque les objectifs entrent en concurrence.

Testez tout document stratégique en demandant ce qui s'arrête. Si rien n'a été exclu ni repriorisé, le texte forme un catalogue d'activités et non un choix stratégique. Dans la revue du portail, reporter de deux trimestres les portails départementaux sur mesure libère de la capacité d'ingénierie pour corriger la validation guidée et renforcer l'astreinte de fin de mois. Sans cette exclusion, l'ingénierie disperse ses heures sur cinq portails spécifiques pendant que le processus central de clôture reste cassé.

## La transformation modifie le modèle opératoire, pas seulement le logiciel

Remplacer un portail vieillissant par une solution SaaS moderne en conservant les mêmes chaînes d'approbation, silos départementaux et métriques d'activité constitue une **mise à niveau technique**, non une **transformation**. Une véritable transformation fait évoluer ensemble rôles, compétences, flux de travail, règles partenaires, incitations et indicateurs de performance afin que les vieilles habitudes ne reconstruisent pas l'ancien goulot d'étranglement dans le nouvel outil.

Examinez ce qui doit bouger simultanément pour que le déploiement du portail devienne une transformation authentique :
- **Structure et rôles** : Passer de files d'aide cloisonnées par service à un propriétaire transverse du service portail responsable de l'aboutissement des clôtures mensuelles.
- **Compétences et comportements** : Former les comptables au parcours guidé et accompagner les analystes support pour résoudre les blocages de clôture plutôt que de se limiter aux réinitialisations de mots de passe.
- **Processus et flux de travail** : Remplacer des validations multi-niveaux par e-mail par des contrôles automatisés de cohérence et un état unique auditable de soumission.
- **Mesures et incitations** : Abandonner le volume brut de tickets fermés comme KPI principal et piloter le service par la réussite de clôture du premier coup et la suppression des tableurs parallèles.

Ce n'est que lorsque ces changements interconnectés tiennent sur plusieurs cycles opérationnels, démontrés ici par trois clôtures mensuelles consécutives sans tableur parallèle, que le comité peut confirmer qu'une transformation a réellement eu lieu.

```text
Compte rendu de décision du comité (revue du lieu de travail, T2) :
- Constat sur l’expérience : 2 services utilisent toujours des feuilles de calcul parallèles en fin de mois malgré une disponibilité de 99,9 %
- Résultat stratégique : un parcours portail fiable pour la clôture mensuelle sous 2 trimestres
- Priorité financée : validation guidée des tâches et rotation de support active en fin de mois
- Exclusion explicite : portails de départ personnalisés par service reportés jusqu’à ce que le parcours principal soit fiable
- Preuve de transformation : feuilles parallèles retirées et aucun abandon en fin de mois pendant 3 cycles consécutifs
```

### Vérifier le financement de la phase deux face aux trois tests de gouvernance

Avant de débloquer les crédits de la phase deux, le propriétaire du service conduit trois vérifications pratiques reliées directement au relevé de décision du deuxième trimestre :

1. **Test d'expérience** : Observez cinq soumissions réelles de fin de mois avec du personnel des deux départements en retrait. Vérifiez si les contrôles guidés empêchent les erreurs de saisie sans retour aux feuilles de calcul privées.
2. **Test de stratégie** : Confirmez que les demandes de portails départementaux spécifiques restent clairement gelées sous la règle d'exclusion explicite afin que l'ingénierie reste concentrée sur la validation guidée et le support de clôture.
3. **Test de transformation** : Suivez le retrait des tableurs parallèles, l'achèvement des formations et les taux de soumission exacte dès le premier essai sur trois cycles mensuels consécutifs avant de revendiquer un changement durable de modèle opératoire.

Si la disponibilité atteint 99,9 % alors que des tableurs parallèles subsistent, le comité considère cet écart comme une transformation inachevée et retient l'extension de la phase deux au lieu de crier victoire sur les chiffres de lancement.

### Différencier des options d'examen proches sur itil-1.2

Les questions évaluant ces trois termes associent souvent une métrique de surface flatteuse à une défaillance profonde de gouvernance :
- Retenez les réponses qui mesurent l'**expérience** par l'accomplissement réel des tâches, la clarté, la confiance et l'absence de contournements plutôt que par la seule disponibilité serveur.
- Retenez les réponses qui définissent la **stratégie** par des arbitrages délibérés, la concentration des ressources et des **exclusions explicites**, et non par l'acceptation de toutes les demandes dans un budget.
- Retenez les réponses qui traitent la **transformation** comme une évolution durable sur plusieurs cycles touchant personnes, structure, flux, technologie, partenaires et mesures, plutôt que comme une bascule logicielle en une journée.

:::predict Anticipez avant de vérifier : une organisation remplace son ancien outil ITSM par une plateforme cloud moderne en six semaines, tout en conservant exactement les mêmes goulots d'approbation, transferts entre équipes et KPI de volume de tickets. Le sponsor annonce « transformation numérique terminée » le jour du lancement. Cela répond-il à la définition ITIL de la transformation ?
**Non.** Changer un outil sans modifier la structure opératoire, les compétences, les flux de travail, les incitations et les mesures est un changement ou une mise à niveau technologique. La transformation n'est prouvée que lorsque le modèle sous-jacent de création de valeur change et se maintient dans la durée.
:::

:::warning Pièges fréquents en comité avec ces trois termes
- **Assimiler disponibilité technique et expérience** : la disponibilité mesure un extrant système, tandis que l'expérience saisit la confiance réelle dans la tâche, la clarté et la reprise.
- **Confondre liste budgétaire et stratégie** : financer sans priorité ni exclusion laisse les équipes se disputer les mêmes ressources limitées.
- **Proclamer la transformation le jour du lancement** : la mise en production prouve l'exécution d'un changement ; l'évolution durable des pratiques et l'abandon des contournements prouvent la transformation.
- **Minimiser les tableurs parallèles** : les contournements informels signalent directement que l'expérience officielle échoue sous pression.
:::

:::exam-lens Points de contrôle de l'objectif itil-1.2 d'ITIL Foundation (Version 5)
- Vérifiez toute affirmation d'**expérience** par la réalisation réelle des tâches, le jugement des utilisateurs et la présence ou l'absence de contournements.
- Reconnaissez la **stratégie** par une priorité explicite, l'orientation des ressources et l'**exclusion délibérée** des demandes concurrentes.
- Distinguez un remplacement ponctuel d'outil de la **transformation**, qui fait évoluer durablement structure, compétences, technologie, partenaires et mesures.
:::
