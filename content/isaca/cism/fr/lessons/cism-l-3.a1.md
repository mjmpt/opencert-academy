---
id: cism-l-3.a1
exam: cism
lang: fr
title: Concevoir une architecture de sécurité fondée sur la confiance et les flux d’information
summary: Traduire les risques de service en décisions d’architecture pour les identités, les données, les frontières et la reprise.
---

## Concevoir à partir du service et de ses informations

L’architecture de sécurité exprime la façon dont l’organisation protège les systèmes et les informations dans l’ensemble des technologies qui soutiennent les services métier. Elle traduit les objectifs de sécurité en modèles de conception, frontières et emplacements de contrôles. Une bonne architecture s’aligne sur l’architecture d’entreprise et les risques du service. Un ensemble de produits ou de zones ne suffit pas si la conception n’explique pas les identités, l’utilisation des données, les responsabilités et le comportement en cas de panne.

La plateforme universitaire réunit des informations ayant des finalités différentes. Les dossiers étudiants servent à l’administration. Les données d’études de santé servent à la recherche. Les fichiers de partenaires proviennent d’organisations externes. L’architecture indique quels utilisateurs et quelles charges de travail accèdent à chaque ensemble, comment les données circulent et ce qui empêche un processus de recherche d’exposer des dossiers étudiants à un service sans rapport.

Commencez par les résultats du service et ses contraintes. Identifiez le propriétaire métier, les groupes d’utilisateurs, les actifs informationnels, les obligations, les dépendances technologiques et les besoins de disponibilité. Cartographiez ensuite l’état actuel et l’état cible. Pour un nouveau système, décrivez le cycle de vie prévu de l’information et les hypothèses. Ne choisissez pas les contrôles avant d’avoir compris les parcours concernés.

## Cartographier les identités et les frontières de confiance

Une frontière de confiance est un endroit où la conception doit réévaluer l’identité, l’autorisation, la protection des données ou la responsabilité. Les frontières peuvent séparer Internet et un service, différentes équipes de recherche, l’université et un partenaire, ou une charge de travail et un plan d’administration. La frontière doit apparaître dans l’architecture et avoir un propriétaire.

Pour chaque frontière, demandez qui ou quoi peut lancer un accès, comment l’identité est vérifiée, quelles permissions sont requises et comment l’action est consignée. Les identités des utilisateurs et celles des charges de travail peuvent nécessiter des contrôles différents. Un traitement de données ne doit pas utiliser des identifiants humains de longue durée par simple commodité. Un partenaire externe ne doit pas hériter des hypothèses de confiance internes de l’université.

La segmentation réseau peut limiter des parcours, mais la position réseau ne prouve pas à elle seule une autorisation. Examinez les rôles applicatifs, les identités de service, les accès administratifs et les permissions sur les données. La conception explique comment l’activité privilégiée est limitée et comment les changements d’accès sont approuvés. Si les partenaires ont besoin d’un parcours de dépôt, définissez précisément les données qu’ils peuvent transmettre et leur destination après validation.

## Protéger l’information pendant tout son cycle de vie

La protection de l’information tient compte de sa classification, de sa finalité, de sa sensibilité et de son usage. Examinez la collecte, le transfert, le stockage, le traitement, le partage, l’archivage et la suppression. Un contrôle de stockage ne protège pas forcément un export ou une copie temporaire d’analyse. Les revues d’architecture suivent les copies et données dérivées, notamment les journaux, fichiers de test et sauvegardes.

La plateforme de recherche distingue les jeux de données d’étude approuvés des dossiers administratifs étudiants. Elle précise si un jeu de données est désidentifié, qui peut rétablir les identités et comment les données du partenaire sont validées. Ces décisions exigent l’avis compétent des responsables métier et de la vie privée. L’architecte de sécurité conçoit les accès et la surveillance selon les règles approuvées, mais ne s’invente pas une autorité d’utilisation des données.

Concevez les contrôles selon les menaces et les conséquences. L’authentification, l’autorisation, le chiffrement, la gestion des clés, la journalisation, la validation des données et la reprise peuvent compter. Choisissez chaque contrôle pour répondre à un objectif précis. Si la conception utilise le chiffrement, identifiez le propriétaire des clés et les dépendances de reprise. Si elle utilise la journalisation, définissez les actions à consigner, les personnes qui examineront les dossiers et la durée de conservation selon les exigences approuvées.

## Intégrer le comportement en cas de panne

Les systèmes tombent en panne. Une architecture sûre prévoit le comportement des services lorsque l’identité, le réseau, la journalisation ou les dépendances externes sont indisponibles. Un fonctionnement ouvert en cas de panne peut préserver le flux de travail, mais exposer l’information. Un fonctionnement fermé peut protéger les données, mais interrompre un processus critique. Le bon choix dépend du résultat du service et de la décision du propriétaire du risque.

Pour un pipeline de données de recherche, décidez quoi faire si la vérification d’identité du partenaire est indisponible. Le système peut mettre les fichiers en attente de validation au lieu de les déposer dans un espace partagé. Cette conception maintient une frontière d’intégrité et évite la perte de données. Documentez qui peut libérer les fichiers en attente et quelles preuves sont requises.

La reprise dépend également de l’architecture. Identifiez les dépendances du service et leur ordre de reprise. Vérifiez la protection des sauvegardes et si la restauration réintroduit des autorisations obsolètes ou des configurations compromises. Un test de reprise valide le service métier, pas seulement le démarrage des composants.

| Vue de conception | Questions à résoudre | Exemple de preuve |
| --- | --- | --- |
| Identité | Quels utilisateurs et quelles charges de travail accèdent à chaque service ? | Flux d’identité et modèle de rôles |
| Données | Quelles informations traversent chaque frontière et pourquoi ? | Flux de données et dossier de classification |
| Exploitation | Qui modifie, surveille et prend en charge le service ? | Matrice des responsabilités et parcours d’accès privilégié |
| Défaillance | Quel est le comportement sûr lorsqu’une dépendance échoue ? | Scénario de panne et test de reprise |
| Fournisseur | Quelle partie exploite chaque composant et contrôle ? | Frontière du service et correspondance contractuelle |

## Créer des décisions d’architecture utilisables

Un schéma aide les équipes à raisonner uniquement si ses libellés et son périmètre sont clairs. Indiquez les propriétaires, la version, la date, la frontière du service, les flux de données, les dépendances externes et les hypothèses importantes. Utilisez des vues différentes pour les dirigeants, les architectes et les opérateurs. La vue exécutive met l’accent sur les résultats métier et les risques importants. La vue technique montre les identités, interfaces, contrôles et parcours de défaillance.

Consignez séparément les décisions importantes. Un dossier de décision indique le contexte, les options, les contraintes, les conséquences et l’autorité d’approbation. Si la conception déroge à un modèle d’entreprise, documentez le motif et transmettez l’exception. Si la dérogation est temporaire, fixez un déclencheur de revue et une condition de fin. Ne laissez pas une solution de contournement d’urgence devenir une conception permanente non documentée.

Les choix de conception peuvent déplacer le risque. La centralisation des identités peut améliorer la cohérence, mais créer une dépendance commune. La séparation des environnements de recherche et d’administration peut réduire l’exposition, mais augmenter la complexité d’exploitation. L’analyse hébergée par un partenaire peut réduire la charge d’infrastructure locale tout en augmentant les besoins de surveillance fournisseur. Présentez les compromis au propriétaire métier au lieu de qualifier une topologie de sûre dans tous les cas.

## Tester l’architecture sur les parcours réels

Examinez de bout en bout un flux de travail représentatif. Par exemple, suivez le dépôt d’un partenaire externe à travers la vérification d’identité, la quarantaine, la validation, le stockage de recherche approuvé, l’analyse, l’export et la suppression. À chaque étape, comparez la vue d’architecture à la mise en œuvre et identifiez les propriétaires des contrôles. Cela peut révéler des frontières manquantes qu’un schéma statique cache.

Utilisez des scénarios de menace pour vérifier les hypothèses. Que se passe-t-il si le compte d’un partenaire est compromis ? Si un chercheur exporte des dossiers vers un appareil personnel ? Si un service d’identité tombe en panne à l’approche d’une échéance de projet ? Si le service de journalisation est indisponible ? La conception indique quelles mesures continuent de fonctionner et quelles décisions exigent une escalade humaine.

Avant le lancement, testez les contrôles importants pour le service. Validez les parcours d’accès, vérifiez l’acheminement des données vers des emplacements approuvés, confirmez la surveillance et exercez un scénario de reprise. Après le lancement, examinez les changements importants. De nouvelles données, de nouveaux partenaires ou flux de travail peuvent invalider les hypothèses.

## Appliquer la perspective de l’examen

Pour une question sur l’architecture de sécurité, identifiez les objectifs du service, les actifs, les flux de données, les identités, les frontières de confiance, les dépendances et le comportement en cas de panne. L’architecture s’aligne sur les capacités de l’entreprise et les obligations approuvées. Un contrôle technique compte lorsque son emplacement et son propriétaire répondent à un risque défini.

La meilleure réponse clarifie les hypothèses de conception et valide le flux de travail réel. Elle ne confond pas zones réseau et contrôle d’accès complet, ni schéma et preuve opérationnelle. Si un compromis de conception touche le risque métier, présentez les options au propriétaire autorisé et consignez la décision.

:::brief Revue de la plateforme de recherche
L’université sépare les identités d’administration et de recherche, valide les fichiers partenaires avant l’analyse et limite les exports à un parcours de revue approuvé. Un exercice de reprise teste le pipeline de données et les règles d’autorisation. Le dossier d’architecture nomme les propriétaires de chaque frontière et les conditions qui exigent une refonte.
:::
