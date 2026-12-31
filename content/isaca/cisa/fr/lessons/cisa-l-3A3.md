---
id: cisa-l-3A3
exam: cisa
lang: fr
title: Évaluer l’adéquation de la méthode de développement au système
summary: Un organisme de services publics développe un système de gestion de dossiers. L’équipe livre de petits changements
  toutes les deux semaines, tandis que les équipes juridiques et opérationnelles attendent une approbation formelle avant
  la modification des exigences et des dossiers.
---
:::brief Scénario opérationnel
Un organisme de services publics développe un système de gestion de dossiers. L’équipe livre de petits changements toutes les deux semaines, tandis que les équipes juridiques et opérationnelles attendent une approbation formelle avant la modification des exigences et des dossiers.
:::

## La méthode de développement détermine l’emplacement des contrôles

La méthodologie de développement organise le travail depuis le besoin jusqu’à la conception, la réalisation, les tests, la mise en œuvre et l’exploitation. Elle influence le moment où les exigences sont approuvées, la maîtrise des changements, la revue par les parties prenantes et les preuves disponibles. L’auditeur doit comprendre la méthode réellement appliquée, sans supposer que l’équipe suit un cadre nommé simplement parce que le plan de projet l’indique.

L’organisme livre fréquemment, alors que les équipes juridiques et opérationnelles attendent une approbation formelle. Ces besoins peuvent coexister si la méthode précise les décisions fixes, celles qui peuvent évoluer et la manière dont chaque changement est testé et approuvé. La question d’audit est de savoir si le processus maîtrise les risques et produit un système conforme aux exigences, pas si le projet porte une étiquette itérative ou séquentielle.

:::brief Livraison rapide sans approbation claire
L’équipe déploie des mises à jour toutes les deux semaines. Les récits utilisateurs sont acceptés dans un outil de suivi de développement, mais les exigences juridiques sont conservées dans un tableur séparé et les opérations n’examinent les changements qu’après leur mise en production. L’auditeur suit une exigence juridique depuis la conception jusqu’à la mise en œuvre, aux tests, à l’approbation de mise en production et aux preuves d’exploitation. La cadence de livraison ne supprime pas le besoin de traçabilité.
:::

## Comparer les approches du cycle de vie selon leurs contrôles

Une approche séquentielle définit les grandes phases et des revues avant leur enchaînement. Elle peut produire une documentation claire et des décisions par étape lorsque les exigences sont stables. Elle peut aussi ne détecter que tardivement des problèmes d’utilisation ou d’intégration si les utilisateurs ne voient le système qu’après une grande partie de la conception et de la réalisation.

Une approche itérative développe et examine de petits incréments. Elle peut recueillir plus tôt les commentaires et s’adapter à l’évolution des besoins. Elle exige une gestion rigoureuse du backlog, du contrôle de version, des tests automatisés et de la gouvernance des mises en production. « Agile » ne signifie pas que la documentation, les approbations ou l’examen de sécurité sont inutiles. Le travail est organisé différemment, et les contrôles doivent s’insérer dans ce flux.

Le prototypage peut aider à préciser les exigences avant de construire le système final. Un prototype peut ne pas avoir la sécurité, les performances ou le traitement des données requis en production. Les utilisateurs et décideurs doivent comprendre ce qu’il démontre et ce qui n’a pas été testé. Un prototype ne doit pas devenir discrètement un service réel sans revue appropriée.

L’auditeur évalue l’adéquation de la méthode en examinant la stabilité des exigences, les obligations de sécurité ou de réglementation, la complexité d’intégration, les besoins de retour utilisateur, les risques de livraison et la capacité de soutien. La méthode convient si ses points de contrôle répondent à ces conditions. Un choix motivé uniquement par la rapidité peut créer des risques cachés.

## Suivre les exigences tout au long du cycle de vie

Les exigences doivent être assez précises pour orienter la conception et les tests. Elles couvrent les fonctions métier, les données, les accès, la disponibilité, la confidentialité, les journaux d’audit, les performances et le soutien. Leur attribuer des responsables et régler les conflits. Si une exigence précise la durée de conservation d’un dossier, déterminer quel système, quel type de dossier et quel événement déclenchent cette durée.

Suivre des exigences représentatives jusqu’aux décisions de conception, au code ou à la configuration, aux cas de test, aux défauts et à l’acceptation. Cela montre si l’exigence a été mise en œuvre et si le test l’évalue. En cas de changement, conserver les versions précédentes, indiquer qui l’a approuvé et montrer comment les tests concernés ont été mis à jour.

La traçabilité aide aussi à analyser les impacts. Une modification de l’état d’un dossier peut toucher les rapports, la conservation, les accès et les intégrations en aval. Avant une mise en production, le projet doit repérer les exigences et contrôles concernés. Un changement urgent doit suivre une voie d’urgence approuvée, puis faire l’objet des revues de suivi requises.

## Intégrer les pratiques de sécurité et de confidentialité

La sécurité et la confidentialité doivent être prises en compte pendant tout le développement. Le Secure Software Development Framework de NIST peut intégré à différentes implémentations du cycle de vie. C’est important, car une méthodologie ne décrit pas nécessairement toutes les pratiques de sécurité. L’organisation doit définir comment son processus traite les exigences de sécurité, la revue du code, les dépendances, les tests, la protection des mises en production, les vulnérabilités et les enseignements tirés des défauts.

L’audit détermine si les équipes connaissent les pratiques requises et si les preuves du projet les démontrent. Examiner l’accès au code source, l’approbation des changements, les résultats des tests de sécurité, les registres de dépendances et le traitement des défauts. Un résultat d’analyse ne prouve pas que le système est sécurisé. Il indique ce qu’un outil donné a détecté avec une configuration donnée à un moment donné.

Examiner la gestion des tests échoués et des vulnérabilités non résolues. L’autorité de mise en production doit connaître la gravité, les composants touchés, les mesures compensatoires et le responsable du risque. Une dérogation doit approuvée par une personne ayant l’autorité requise et être assortie d’une condition de réexamen. Les développeurs ne doivent pas écarter discrètement un contrôle échoué pour respecter la date de livraison.

| Activité du cycle de vie | Question de contrôle | Preuves |
| --- | --- | --- |
| Exigences | Les besoins métier et de contrôle sont-ils approuvés et traçables? | Versions, responsables, critères d’acceptation |
| Conception | L’architecture, les données et les frontières de confiance sont-elles examinées? | Décisions de conception, analyse de menace, approbations |
| Réalisation | Les changements sont-ils contrôlés et attribuables? | Accès au dépôt, revues, registres de dépendances |
| Tests | Les cas couvrent-ils les exigences et les risques? | Résultats, défauts, nouveaux tests, justification de couverture |
| Mise en production | La préparation est-elle approuvée selon des critères définis? | Dossier de livraison, dérogations de risque, plan de retour arrière |
| Exploitation | Les incidents et défauts améliorent-ils le développement? | Surveillance, traitement des vulnérabilités, leçons apprises |

## Évaluer le contrôle du code source et l’intégrité des compilations

L’environnement de développement nécessite des accès attribuables, une séparation des tâches lorsque cela convient et des enregistrements fiables. Vérifier qui peut modifier le code, approuver les intégrations, changer les paramètres de compilation et déployer. Les comptes partagés affaiblissent l’attribution. Un développeur capable de modifier le code, de contourner la revue et de déployer directement peut neutraliser les contrôles indépendants.

Les processus de compilation et de déploiement doivent préserver le lien entre le code source approuvé, l’artefact testé et la version de production. L’auditeur peut sélectionner une version et suivre sa source, ses approbations, ses tests, son paquet et son déploiement. Si la compilation se fait manuellement sur le poste d’un ingénieur, examiner si l’artefact est reproductible et si des changements non autorisés peuvent s’y glisser.

## Évaluer l’approche de test

La planification des tests doit liée aux exigences et aux risques. Les tests fonctionnels vérifient le comportement spécifié. Les tests de sécurité examinent des risques tels que l’accès non autorisé et le traitement dangereux des entrées. Les tests d’intégration contrôlent les interfaces et les échanges de données. Les tests de performance et de reprise couvrent les exigences de service. L’acceptation utilisateur confirme l’adéquation métier, mais ne remplace pas les tests de contrôle technique.

Examiner le choix des données de test. Les données de production peuvent contenir des renseignements personnels ou confidentiels. Déterminer si leur usage est approuvé et protégé, ou si des données synthétiques représentatives suffisent. Examiner la gravité des défauts, les preuves de nouveaux tests et les décisions de mise en production. Un défaut marqué « fermé » doit appuyé par la preuve que sa correction a été testée.

## Examiner la livraison de l’organisme

L’auditeur sélectionne un changement récent touchant la conservation des dossiers. L’équipe suit le récit jusqu’à l’exigence juridique et à l’approbation du responsable. L’auditeur examine la conception, la revue du code, le cas de test, l’échec, la correction et l’approbation de livraison. L’outil montre l’acceptation par un responsable produit, mais pas la revue juridique ni la préparation opérationnelle. L’auditeur vérifie ensuite si la méthode attribue ces approbations ailleurs.

Si l’exigence n’a jamais été suivie, déterminer par d’autres preuves si le système y répond malgré tout. Sinon, signaler l’écart et son effet. Ne pas conclure que toute la méthode itérative est déficiente à partir d’une seule étape manquée. La recommandation doit porter sur la responsabilité des exigences et les preuves de livraison tout en respectant l’approche de l’organisme.

## Ce que cet objectif évalue

Déterminer si la méthodologie choisie intègre les exigences, la sécurité, les tests, les approbations et les retours pendant tout le cycle de vie. La meilleure réponse évalue les preuves du travail réel et ne suppose pas qu’un nom de méthode garantit le contrôle.

:::exam-lens Évaluer la méthode telle qu’elle est appliquée
Choisir la réponse qui suit une exigence ou un risque à travers la conception, la réalisation, les tests, la mise en production et l’exploitation. La méthode est efficace lorsque ses contrôles produisent des preuves et des décisions éclairées aux bons moments.
:::
