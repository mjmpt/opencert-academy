---
id: cisa-l-1B3
exam: cisa
lang: fr
title: Recueillir des preuves à l’appui d’une conclusion d’audit
summary: Une entreprise de détail fournit des captures d’écran et un tableur de revue des accès. Les preuves peuvent être
  incomplètes, modifiées ou tirées d’une population filtrée.
---
:::brief Scénario opérationnel
Une entreprise de détail fournit des captures d’écran et un tableur de revue des accès. Les preuves peuvent être incomplètes, modifiées ou tirées d’une population filtrée.
:::

## Les preuves doivent répondre à une question définie

Les preuves d’audit sont des informations utilisées pour évaluer une situation selon des critères. Un gros fichier n’est pas nécessairement une preuve solide. Un bref événement système peut être plus utile s’il est authentique, complet, pertinent et lié à l’objectif. Avant de demander des dossiers, définir la question à laquelle ils doivent répondre. Cela évite de recueillir un grand volume inutile à la conclusion.

L’entreprise fournit des captures montrant qu’un gestionnaire a revu les accès. Elles peuvent afficher une page terminée, mais l’auditeur doit encore savoir quelle population et date sont concernées, si le gestionnaire était autorisé et comment les exceptions ont été réglées. La demande vise population, paramètres du rapport, identité du réviseur, date, décisions et corrections.

Les procédures produisent des preuves différentes. Un entretien explique un processus. L’observation montre ce qui s’est passé pendant la période observée. L’inspection examine dossiers ou configurations. La réexécution répète indépendamment un calcul ou une étape. Une confirmation demande une preuve externe. L’analyse peut repérer des tendances inhabituelles dans une population. Un audit solide combine souvent les procédures, aucune ne répondant seule à toutes les questions.

:::brief Une capture sans sa population
Le responsable envoie une capture au statut vert « terminé ». Elle n’indique ni date, ni filtres, ni nombre de comptes examinés. L’auditeur obtient le rapport source et ses paramètres, rapproche la population à une source fiable et suit des exceptions jusqu’à leur clôture. La capture donne du contexte, mais ne prouve pas seule l’exhaustivité.
:::

## Évaluer la fiabilité à la source

La fiabilité dépend de la source et de la production. Un journal système peut être utile, mais il faut comprendre qui peut modifier sa configuration, la fiabilité de l’horloge et la possibilité de supprimer des dossiers. Un rapport fourni par un responsable peut être exact, mais vérifier son exhaustivité et sa précision si elles influent sur la conclusion.

La corroboration renforce les preuves. Comparer un rapport d’accès aux événements d’identité, un ticket de soutien et l’avis de départ RH. En cas de divergence, enquêter. Un dossier peut être en retard, filtré ou associé à un identifiant différent. Ne pas choisir sans explication la source qui soutient le résultat souhaité.

Une preuve fournisseur est utile, mais examiner le rôle, périmètre, période, méthode et exceptions du rapport. Un rapport d’assurance peut couvrir les contrôles du fournisseur sans traiter une configuration propre au client. L’organisation peut avoir des contrôles complémentaires. Déterminer ce que le rapport établit et ce qui reste sous responsabilité client.

## Préserver l’intégrité et la chaîne de possession

Conserver les originaux intacts. Consigner source, méthode et date de collecte, responsable, périmètre et transformations d’analyse. Pour un export de base, préserver la requête ou définition du rapport. Pour une image, noter sa provenance et tout recadrage ou annotation. Si un spécialiste crée une copie de travail, conserver l’original et établir le lien.

Limiter l’accès aux personnes autorisées. Les dossiers d’accès, paie, incidents et configurations peuvent contenir des renseignements personnels ou opérationnels sensibles. Les conserver dans un dépôt approuvé, pas dans un courriel personnel ou un partage non géré. Garder seulement les éléments nécessaires et suivre les règles de conservation.

Lorsque les preuves peuvent servir à une enquête, suivre les procédures de préservation. Ne pas modifier les heures, exécuter des commandes sans autorisation ou demander une reproduction qui change la trace. Faire appel aux spécialistes d’incident ou au juridique si nécessaire. Documenter les actions d’audit sans perturber l’exploitation.

## Vérifier exhaustivité, exactitude et pertinence

L’exhaustivité indique si la preuve couvre la population ou période nécessaire. L’exactitude montre si les valeurs reflètent les événements. La pertinence relie la preuve au critère évalué. Un rapport exact d’une mauvaise période ne répond pas à une question actuelle. Une liste complète de comptes ne prouve pas les approbations.

Pour la revue d’accès, comparer les premières et dernières dates de l’export au trimestre. Rapprocher nombres et identifiants à une autre source. Examiner les filtres excluant comptes inactifs, identités de service ou rôles privilégiés. Vérifier les champs requis : compte, responsable, permissions, décision et exception. Si la population source n’est pas fiable, consigner la limite et chercher une autre source.

Les preuves doivent être assez précises. Une politique dit ce qui devrait arriver. Un journal montre un événement. Un entretien explique une exception. Ensemble, ils peuvent appuyer une conclusion de conception et de fonctionnement. Une politique ne prouve pas son application; un journal ne prouve pas une autorisation. Faire correspondre la preuve à l’affirmation testée.

| Assertion d’audit | Preuve utile | Question de fiabilité |
| --- | --- | --- |
| Toute la population a été revue | Rapport source et rapprochement d’identité | Les filtres ou omissions sont-ils détectables? |
| Un gestionnaire autorisé a effectué la revue | Identité, rôle et événement de fin | Pouvait-il approuver son propre accès? |
| Les exceptions ont été enquêtées | Tickets, dossiers, décision | La preuve montre-t-elle une enquête, pas une simple clôture? |
| L’accès a été retiré | Événement d’identité, état système, heure | Le retrait réel couvre-t-il les systèmes liés? |

## Choisir une procédure pour combler la lacune

Si la capture n’a pas les paramètres, examiner la définition du rapport ou le relancer sous contrôle. Si la population est incertaine, la rapprocher aux sources. Si le réviseur affirme avoir enquêté, examiner les dossiers et suivre un échantillon jusqu’aux preuves. Si le retrait est contesté, comparer l’identité aux événements et à l’état actuel du système cible.

La procédure est proportionnée. Réexécuter toute la revue est peut-être inutile si un rapport fiable et un retest ciblé répondent à la question. Une explication orale ne suffit pas lorsqu’il faut établir une approbation. Documenter le lien entre procédure, preuve et risque.

## Traiter directement les preuves contradictoires

Une contradiction exige une enquête, pas une moyenne ni l’abandon d’une source gênante. Si RH indique un départ lundi, mais le journal un retrait jeudi, établir l’exigence et déterminer si un accès a eu lieu pendant l’écart. Si le ticket dit « terminé » alors que le compte reste actif, chercher une clôture prématurée ou un affichage périmé.

Consigner la divergence et sa résolution. Le responsable peut fournir d’autres preuves; évaluer leur source et cohérence. Si la contradiction reste, rapporter la limite et son effet. Ne pas déclarer le contrôle conforme uniquement parce que la direction affirme qu’il fonctionne normalement.

## Exemple de demande de preuves

Le responsable d’audit peut adresser une demande ciblée pour la revue trimestrielle :

1. Demander le rapport, ses paramètres enregistrés et sa date de génération.
2. Obtenir la population source et rapprocher identifiants et nombres au système d’identité.
3. Identifier le réviseur et vérifier son rôle pendant la période.
4. Sélectionner des décisions normales et exceptionnelles selon la méthode prévue.
5. Suivre les exceptions jusqu’aux notes, approbations et changements d’accès.
6. Comparer les retraits aux preuves des systèmes cibles pour des comptes de personnes parties.
7. Consigner source, date, transformations et divergences ouvertes dans le dossier.

Chaque élément soutient une partie distincte de la conclusion et évite les données sans lien. Si un fournisseur détient une partie des preuves, établir l’accès et le périmètre tôt.

## Protéger les preuves tout en les gardant utilisables

Les réviseurs doivent pouvoir interpréter ou reproduire le test. Employer des noms de fichier et références clairs, expliquer abréviations et relier constats aux dossiers. Garder le contexte utile des captures. Conserver dictionnaires de données et définitions de champs. Consigner formules et filtres. Retirer les champs sensibles inutiles des copies de travail si cela ne compromet pas le test.

Ne pas confondre conservation et collecte indiscriminée. Recueillir uniquement les éléments nécessaires à l’objectif. Les protéger dans le dépôt approuvé avec accès minimal. Les supprimer selon les règles de conservation lorsque leur usage prend fin.

## Ce que cet objectif évalue

Déterminer si la preuve est pertinente, fiable à la source, complète pour la période et la population et protégée pendant son traitement. Lorsqu’un élément est faible, employer une procédure qui comble la lacune. En cas de contradiction, enquêter et documenter. Une conclusion ne dépasse pas les preuves qui la soutiennent.

:::exam-lens Demander ce que prouve la pièce
Choisir l’option qui obtient ou corrobore la preuve requise, en vérifie l’exhaustivité et l’intégrité et protège la confidentialité. Une capture ou un entretien peut contribuer sans répondre à toutes les parties du contrôle.
:::
