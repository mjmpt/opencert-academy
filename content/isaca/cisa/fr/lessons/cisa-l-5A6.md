---
id: cisa-l-5A6
exam: cisa
lang: fr
title: Auditer les contrôles de chiffrement de l’information
summary: Une entreprise chiffre les dossiers clients stockés, mais la même équipe administrative peut modifier les données
  et accéder aux clés. La récupération des clés n’a pas été testée.
---
:::brief Scénario opérationnel
Une entreprise chiffre les dossiers clients stockés. La même équipe administrative peut modifier les données et accéder aux clés, et personne n’a testé la récupération. La direction considère le paramètre de chiffrement comme preuve de protection pendant tout le cycle de vie.
:::

## Comprendre ce que protège le chiffrement

Le chiffrement transforme l’information afin qu’elle soit illisible sans clés ou mécanismes cryptographiques appropriés. Il peut protéger la confidentialité au stockage et en transit, mais sa valeur dépend d’une mise en œuvre correcte, de la protection des clés, de la sécurité des terminaux, des accès et des procédures. Il ne garantit pas seul l’intégrité, n’empêche pas un abus autorisé et ne prouve pas qu’un destinataire doit recevoir l’information.

Identifier l’information, la menace, le lieu et l’étape du cycle de vie. Les données peuvent circuler entre systèmes, être stockées sur serveurs et appareils ou conservées en sauvegarde et archive. Déterminer ce que le chiffrement doit protéger. Le chiffrement intégral d’un disque aide en cas de perte, mais ne protège pas forcément contre un utilisateur autorisé ou processus malveillant après connexion.

L’affirmation de chiffrement au repos soulève des questions. Les copies et exports sont-ils couverts? Qui peut déchiffrer? Un administrateur peut-il lire les données? Comment les fichiers sont-ils protégés en transfert et traitement? L’auditeur définit les frontières et teste un échantillon plutôt que d’accepter une étiquette produit.

## Examiner la conception et l’usage cryptographiques

Examiner algorithmes, protocoles, configurations et critères de sélection approuvés. L’organisation utilise des mécanismes actuels adaptés au risque et aux exigences applicables. Ne pas inventer de norme technique ni supposer qu’un paramètre fournisseur convient. Comparer les configurations réelles à l’architecture approuvée et aux recommandations faisant autorité.

Vérifier où s’applique le chiffrement et où se trouve du texte clair. Une application peut chiffrer des champs, le stockage des volumes et le transport les connexions réseau. Chaque méthode a des expositions et compromis différents. Déterminer si les données peuvent apparaître dans fichiers temporaires, journaux, caches, exports, mémoire ou systèmes aval.

Évaluer séparément les besoins d’intégrité. Le chiffrement peut être accompagné de mécanismes détectant les modifications, mais vérifier les garanties réelles de la méthode et la validation applicative. Un fichier confidentiel mais modifié silencieusement peut créer un risque métier grave.

## Gouverner la responsabilité et le cycle des clés

La gestion des clés couvre leur création, distribution, stockage, accès, usage, sauvegarde, rotation ou remplacement, révocation, récupération et destruction. Identifier gardiens, responsables système, administrateurs et autorités d’approbation. Attribuer les responsabilités et conserver des traces des actions sensibles.

Limiter et surveiller l’accès aux clés. Examiner leur séparation des données chiffrées lorsque pertinent, la séparation des rôles et la capacité d’une personne à modifier les données et les déchiffrer sans supervision. Certains systèmes nécessitent un accès automatisé; les restrictions d’identité de service et la surveillance peuvent alors protéger.

Évaluer perte de clé et récupération. Sans clés disponibles, les données peuvent être irrécupérables. Des copies largement accessibles affaiblissent la protection. Examiner lieu, accès, chiffrement, tests et autorité de récupération des sauvegardes. Vérifier le fonctionnement en cas d’indisponibilité du service normal d’identité ou gestion.

La rotation suit un motif et une procédure définis. Considérer le traitement des anciennes données, sauvegardes, répliques et services dépendants. Les applications peuvent encore dépendre d’anciennes clés ou les archives ne pas avoir de voie de récupération. Examiner les changements réalisés et exceptions.

## Tester la mise en œuvre et les preuves opérationnelles

Sélectionner des systèmes et suivre l’information de la source au stockage, transfert, sauvegarde et accès autorisé. Examiner configuration, politique de clés, accès, approbations et surveillance. Si le test est autorisé, vérifier l’activation du chiffrement et la restriction des accès. Ne pas exposer ou modifier les données de production.

Comparer les systèmes devant être chiffrés aux configurations réelles. Repérer exceptions non chiffrées, applications anciennes, terminaux, exports, supports amovibles et copies fournisseur. Une exception documente données, motif, durée, protections, approbation et acceptation du risque.

Examiner alertes et incidents sur échec de chiffrement, accès aux clés, expiration de certificat, déchiffrement ou activité administrative inhabituelle. Vérifier les enquêtes et la reprise. Le chiffrement peut aussi menacer la disponibilité si un certificat expiré ou une clé inaccessible interrompt l’activité. Les responsables surveillent confidentialité et continuité.

| Question d’audit | Preuve | Risque si elle reste sans réponse |
| --- | --- | --- |
| Quelles données sont couvertes? | Classification et inventaire | Des copies importantes restent hors périmètre |
| Qui peut déchiffrer? | Politique et journaux de clés | Privilèges sans responsabilité |
| La récupération est-elle possible? | Test de clés et sauvegardes | Perte de clé rendant les dossiers inutilisables |
| Les exceptions sont-elles maîtrisées? | Approbation, motif, revue | Lacunes temporaires devenant permanentes |
| La configuration correspond-elle à la politique? | Paramètres et changements | Protection déclarée mais non mise en œuvre |

## Analyser l’exemple de l’entreprise

Cartographier les capacités de l’équipe administrative. Peut-elle modifier les données, accéder aux clés ou désactiver la journalisation? Examiner approbations et surveillance de ces actions. La combinaison peut être justifiée par l’exploitation, mais le risque doit être compris et réduit par revue indépendante, rôles restreints ou contrôles adaptés.

Un exercice de récupération associe responsables applicatifs et métier. Confirmer que l’organisation rétablit l’accès à des dossiers choisis avec responsabilité. Documenter la représentativité de l’environnement et les clés ou données exclues. Une procédure jamais testée ne démontre pas la capacité de reprise.

La conclusion précise les données et systèmes échantillonnés, les protections du chiffrement et les dépendances à la gouvernance des clés. Les recommandations portent sur couverture, séparation, revue des accès, surveillance, tests de reprise ou exceptions. Le suivi vérifie configuration et fonctionnement du processus.

## Évaluer les compromis de reprise opérationnelle

Les exercices démontrent à la fois la confidentialité et la continuité. Le responsable choisit un jeu chiffré représentatif, récupère la clé par le parcours approuvé, restaure dans un environnement contrôlé et vérifie que seuls les rôles autorisés y accèdent. Consigner l’approbation et la correspondance des données récupérées aux dossiers attendus.

Examiner la réponse à une suspicion de compromission de clé. Elle peut exiger la restriction d’usage, le remplacement, le rechiffrement, la mise à jour des systèmes dépendants et l’accès aux archives. Clarifier responsabilités et séquence. Un plan de rotation ignorant les archives peut rendre les anciens dossiers inaccessibles.

:::exam-lens Suivre la gestion des clés avec le texte chiffré
Évaluer couverture, configuration, cycle des clés, privilèges, récupération, surveillance et exceptions. Le chiffrement protège lorsque les clés et dépendances opérationnelles sont maîtrisées.
:::
