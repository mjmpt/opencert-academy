---
id: cisa-l-4B3
exam: cisa
lang: fr
title: Auditer la sauvegarde, le stockage et la restauration
summary: Le tableau de sauvegarde d’une clinique indique une réussite, mais le dernier test de restauration n’incluait pas
  les responsables applicatifs et ne vérifiait pas la recherche de dossiers patients.
---
:::brief Scénario opérationnel
Le tableau de sauvegarde d’une clinique indique une réussite. Le dernier test de restauration n’incluait pas les responsables applicatifs et ne vérifiait pas la recherche de dossiers patients. L’équipe d’infrastructure déclare le stockage sain, mais personne ne peut montrer que le service clinique utilisable peut être rétabli.
:::

## Partir des exigences de reprise

Les contrôles de sauvegarde et de restauration préservent les informations et soutiennent la reprise après perte, corruption, erreur ou perturbation. L’audit commence par les données et services que la direction doit retrouver. Identifier responsables, classification, dépendances, conservation, priorités et objectifs approuvés. La réussite d’un traitement n’a de sens qu’en lien avec le résultat attendu.

Cartographier les données importantes dans les systèmes de production, répliques, dépôts de sauvegarde, archives, terminaux et services tiers. Confirmer quelles copies font autorité et comment les changements circulent. Inclure configuration, clés de chiffrement, dépendances d’identité, code applicatif et documentation nécessaires à la restauration. Un inventaire limité aux fichiers de base peut omettre les éléments nécessaires à leur usage.

La clinique a un signal technique de réussite, sans validation applicative. Déterminer les dossiers et flux patients essentiels, le point de reprise acceptable et les systèmes à restaurer selon leur séquence. Le personnel clinique définit l’utilisabilité. La recherche d’un dossier, la revue de son historique et une modification d’essai peuvent être requises, sous des contrôles de test sûrs.

## Évaluer la conception et la protection des sauvegardes

Vérifier l’alignement de la fréquence et de la couverture avec le point de reprise et les changements de données. Identifier les méthodes complètes, incrémentielles ou autres, mais juger le résultat de reprise plutôt que l’étiquette. Examiner horaires, périmètre, exclusions, échecs, capacité et surveillance. Vérifier que les responsables reçoivent les erreurs et les règlent rapidement.

Évaluer la protection contre suppression accidentelle, modification non autorisée, rançongiciel et sinistre. Examiner séparation des privilèges, identifiants, réseaux, emplacements et outils de reprise. Une sauvegarde sous la même identité compromise ou modifiable depuis la production peut subir le même incident. Vérifier les accès réels et la surveillance des exceptions.

Le chiffrement protège la confidentialité, mais la restauration dépend des clés et configurations valides. Confirmer les détenteurs des clés, procédures et séparations de tâches. Ne pas traiter le chiffrement comme substitut à la gouvernance des accès. Une copie géographiquement distante peut encore partager fournisseur, compte, plan de contrôle ou identifiant administratif, créant un risque corrélé.

La conservation et la destruction suivent les besoins et obligations approuvés. Conserver davantage n’est pas automatiquement plus sûr : coûts et exposition augmentent. Déterminer quelles copies sont gardées, pourquoi, qui les récupère et comment les données échues sont supprimées. Les gels juridiques et préservations d’incident ont un responsable et un processus de levée documenté.

## Vérifier la surveillance et le traitement des exceptions

Un tableau de sauvegarde est une interface opérationnelle, pas une piste d’audit complète. Comparer son état aux journaux de traitement, dossiers de stockage, alertes et échantillons de données protégées. Vérifier la détection des fichiers manquants, exécutions partielles, volumes anormalement faibles, retards et limites de capacité. Déterminer comment distinguer une sauvegarde vide valide d’un échec de collecte.

Examiner la gestion d’une exception de sa détection à sa résolution. Un échec a un responsable, une priorité, une mesure temporaire et une preuve de clôture. Les échecs répétés peuvent révéler une faiblesse de conception. Vérifier dans les rapports si les écarts non résolus sont visibles aux responsables métier et décideurs de risque.

Suivre un échantillon de données critiques : source, sélection de sauvegarde, preuve d’achèvement, dépôt, conservation et restauration. Confirmer l’association au système et à la période attendus. Pour une immutabilité ou un verrou de conservation annoncé, examiner la configuration ou une preuve indépendante plutôt qu’une description commerciale.

## Tester la restauration, pas seulement la création de sauvegarde

Un test de restauration précise objectif, périmètre, données, environnement, dépendances, résultat attendu, participants et critères de réussite. Selon le risque, tester un fichier, une base, une application ou un service plus large. Lire l’en-tête d’une sauvegarde prouve moins qu’une restauration validée pour intégrité et usage métier.

Observer l’exhaustivité, la cohérence et le respect du point de reprise. Vérifier heures, nombres de dossiers, sommes de contrôle au besoin, comportement applicatif, accès et interfaces aval. Inclure les dépendances réalistes tout en protégeant la production. Documenter les limites, telles qu’un service tiers indisponible ou des données simplifiées.

Les procédures doivent être utilisables par les personnes qui les exécutent. Examiner guides, contacts, identifiants, ordre des opérations et escalades. Une procédure techniquement correcte peut échouer si le personnel clé manque ou si l’accès dépend du système à restaurer. Les exercices révèlent ces lacunes et déclenchent des améliorations suivies.

| Preuve | Indication | Test de suivi |
| --- | --- | --- |
| Dossier de fin de traitement | Une tâche configurée a signalé sa fin | Couvrait-elle la source et période prévues? |
| Inventaire du dépôt | Des objets de sauvegarde semblent présents | Le personnel autorisé peut-il les récupérer directement? |
| Journal de restauration | Une opération de restauration a eu lieu | Le propriétaire ou l’application a-t-il validé les données? |
| Rapport d’exercice | Un test prévu a été réalisé | Limites et corrections sont-elles suivies? |
| Paramètres de conservation | Une durée est configurée | Copies protégées, expirées et éliminées comme prévu? |

## Évaluer les dépendances et le cycle de vie du stockage

La gestion du stockage comprend capacité, intégrité, disponibilité, accès, emplacement, cycle de vie et dépendances fournisseur. Vérifier que les prévisions incluent les données de production et copies conservées. Déterminer si les alertes laissent assez de temps pour agir et si un échec peut interrompre collecte ou reprise.

Pour le stockage infonuagique ou externalisé, identifier la frontière, responsabilités client, moyens d’export, preuves d’accès et aide à la reprise. Un contrat ou rapport d’assurance informe l’audit sans prouver que la clinique récupérera ses données dans un format utilisable. Évaluer portabilité, identifiants, capacité réseau et dépendance aux outils du fournisseur.

Examiner la gestion des supports amovibles ou transportés. Vérifier étiquetage, suivi, protection, transport, stockage, réemploi et destruction. La chaîne de possession peut être essentielle pour les dossiers sensibles ou probants. Confirmer la couverture des protections physiques et logiques du flux réel.

## Formuler une conclusion pour la clinique

Comparer exigences approuvées, couverture, protection, surveillance, preuves de restauration et validation métier. Le test actuel est incomplet, car aucun responsable clinique n’a confirmé l’utilisabilité des dossiers restaurés. Cela ne prouve pas l’inutilité des sauvegardes, mais laisse une lacune d’assurance importante.

Recommander un exercice proportionné au risque incluant responsables cliniques et applicatifs, critères explicites, dépendances et corrections suivies. Échantillonner les échecs et vérifier que la direction voit les lacunes de couverture. Le suivi examine une restauration ultérieure et confirme l’usage du service, pas seulement la copie des données.

:::exam-lens Suivre une copie jusqu’à sa reprise
Évaluer périmètre, fréquence, protection, surveillance, conservation, restauration et validation métier. L’état de sauvegarde ne constitue qu’une partie des preuves de récupération sûre.
:::
