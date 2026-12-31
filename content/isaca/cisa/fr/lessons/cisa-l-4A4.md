---
id: cisa-l-4A4
exam: cisa
lang: fr
title: Auditer les interfaces de la source à la destination
summary: La plateforme de commandes d’un détaillant transmet les ventes, paiements et expéditions à plusieurs services. Le
  soutien client constate des états incohérents, mais chaque responsable système affirme que son application fonctionne bien.
---
:::brief Scénario opérationnel
La plateforme de commandes d’un détaillant transmet les ventes, paiements et expéditions à plusieurs services. Le soutien client constate des états incohérents, mais chaque responsable système affirme que son application fonctionne bien.
:::

## Une interface est une frontière de contrôle

Les interfaces système transfèrent de l’information ou des demandes entre applications, bases de données, appareils, organisations et fournisseurs. Il peut s’agir de fichiers par lots, d’API, de files de messages, de liens de bases de données ou d’échanges manuels. Un service peut échouer à l’interface alors que chaque extrémité semble fonctionner.

La plateforme transmet les ventes, paiements et expéditions à plusieurs services. Le soutien client observe des états incohérents. L’audit cartographie les flux, identifie les responsables source et destination et détermine comment les dossiers sont validés, transmis, reçus et rapprochés.

:::brief Une commande est acceptée, mais l’état du paiement n’arrive pas
Le fournisseur de paiement a traité une transaction, mais le rappel vers la plateforme a expiré. Le fournisseur indique un paiement terminé, alors que la commande reste en attente. L’interface doit détecter cet écart, l’attribuer à un responsable et rapprocher la transaction avant toute nouvelle demande de paiement.
:::

## Documenter l’interface et sa fonction

Pour les interfaces importantes, consigner source, destination, responsable, éléments de données, direction, fréquence, méthode, authentification, gestion des erreurs et fonction métier. Préciser si l’échange est synchrone ou planifié et s’il passe par un fournisseur ou intermédiaire. La documentation doit refléter l’exploitation réelle, pas seulement la conception d’origine.

Comparer les inventaires d’interfaces aux schémas d’architecture, contrats, paramètres d’application et journaux. Repérer extractions non documentées, accès de soutien et scripts d’intégration locaux. Un transfert de fichier peut avoir commencé comme solution provisoire puis être devenu essentiel sans responsable officiel.

Déterminer les sources faisant autorité pour chaque champ. Un code d’état peut avoir des sens différents selon l’application. Une table de correspondance définit les traductions et doit être maîtrisée lors des modifications. Si les données sont transformées, documenter la logique et tester la préservation du sens.

## Protéger les données en transit et aux extrémités

Les interfaces utilisent des identités, accès et protections de transmission approuvés, proportionnés aux données et aux risques. La source n’envoie que l’information nécessaire. La destination valide l’expéditeur et les données. Le stockage, renouvellement et retrait des identifiants et clés sont contrôlés. Plusieurs équipes pouvant partager ces mesures, leurs responsabilités doivent être explicites.

Examiner qui peut créer ou modifier une interface, destination, correspondance et horaire. Un développeur capable de rediriger un flux peut exposer l’information ou modifier des dossiers métier. Les changements doivent être autorisés, testés et consignés. Les modifications fournisseur peuvent toucher les interfaces client et exigent avis et analyse d’impact.

Inspecter les journaux de connexions, échecs, nouvelles tentatives et changements administratifs. Les journaux doivent permettre l’enquête sans exposer de données sensibles inutiles. Si le fournisseur garde les journaux source, préciser comment l’organisation les demande et pendant combien de temps ils sont conservés.

## Valider l’exhaustivité et l’exactitude

Les contrôles d’interface doivent détecter les dossiers manquants, dupliqués, altérés ou reçus dans le désordre. Les moyens incluent totaux de contrôle, nombres de dossiers, sommes de contrôle, accusés de réception, numéros de séquence, règles de validation et rapprochements. La conception dépend des transactions et systèmes. Un décompte peut révéler des omissions, mais pas des valeurs incorrectes.

Rapprocher source et destination au moyen d’identifiants et d’attributs essentiels. Pour une extraction de 500 commandes, confirmer que la destination en a reçu 500 et que les champs clés correspondent. Examiner les rejets et chargements partiels. Un fichier livré peut encore contenir des dossiers invalides exclus par la destination.

Tester la gestion des erreurs. Déterminer si les messages invalides sont rejetés, mis en file, répétés ou supprimés sans trace. Vérifier la responsabilité et le seuil de file. Des nouvelles tentatives répétées peuvent créer des doublons si la destination ne reconnaît pas une demande déjà traitée. Lorsque nécessaire, le système distingue une nouvelle transaction d’une répétition.

| Contrôle d’interface | Risque traité | Preuve à examiner |
| --- | --- | --- |
| Authentification | Réception ou envoi par une partie non fiable | Identité de service, configuration, journaux |
| Validation | Entrée de données invalides ou incomplètes | Règles, rejets, résultats de tests |
| Rapprochement | Dossiers perdus, dupliqués ou modifiés | Décomptes, totaux, identifiants, résolution |
| File d’erreurs | Échecs non détectés | Mesures, alertes, responsable, tickets |
| Gestion des changements | Modification non autorisée d’une correspondance ou destination | Demande, revue, tests, dossier de livraison |
| Surveillance | Dégradation ayant un effet métier | Mesures de service, alertes, incidents |

## Surveiller la disponibilité et les délais

La disponibilité d’une interface inclut le transfert et le traitement à temps, pas uniquement la connexion réseau. Un traitement par lots terminé après l’échéance métier peut être indisponible en pratique. Définir les attentes de service, surveiller latence et ancienneté des files et alerter quand les seuils sont dépassés.

La synchronisation horaire influe sur l’ordre des événements et l’analyse d’incident. Vérifier la cohérence des fuseaux horaires source et destination et la distinction entre heure de survenue et de réception. Selon les règles métier, un message retardé peut être valide ou périmé.

La capacité compte lorsque les volumes augmentent. Une file peut absorber l’activité courante mais échouer au pic saisonnier. Examiner tendances, seuils, arriéré et plans de ressources. Pour un fournisseur limitant le débit, vérifier que les engagements et la surveillance reflètent les besoins de l’organisation.

## Évaluer les interfaces manuelles

Un transfert manuel constitue aussi une interface. Un employé peut exporter un fichier, modifier des colonnes et le charger dans un autre système. Les risques incluent sélection incorrecte, changements non autorisés, stockage non sécurisé et chargement oublié. La procédure définit les rôles, vérifie les totaux, conserve des preuves et protège les copies temporaires.

Observer un échange manuel et suivre des dossiers échantillonnés. Comparer les sorties source, transformations, importations et rapprochements. Déterminer si un employé peut modifier les données sans revue indépendante. Si un tableur sert d’outil d’intégration, identifier responsable, version, formules, accès et contrôles de changement.

## Examiner le rappel de paiement

L’audit suit un paiement échantillonné dans la plateforme, chez le fournisseur, au rappel et jusqu’à l’état final de commande. Il compare identifiants, heures, messages, nouvelles tentatives et rapprochements. Il découvre qu’un délai laisse la commande en attente et qu’un rappel tardif n’est pas rapproché parce que son format de référence diffère.

L’auditeur détermine le nombre de transactions concernées, si des clients ont été facturés deux fois et si le personnel a repéré et résolu les écarts. Il examine les changements de correspondance et teste la correction. Le constat porte sur le rapprochement de l’interface et les exceptions, sans prétendre qu’une extrémité était indisponible.

## Revoir la gouvernance des interfaces dans le temps

Les processus métier et fournisseurs font évoluer les interfaces. Vérifier que les responsables réévaluent correspondances, destinations, identifiants, volumes et erreurs après les changements importants. Retirer les connexions obsolètes et supprimer leurs identifiants. Lors du remplacement d’une interface, rapprocher les dossiers de la transition pour éviter omissions et doublons. Documenter les revues et attribuer les corrections à un responsable de service nommé.

## Ce que cet objectif évalue

Rechercher des responsables cartographiés, un transfert protégé, une configuration maîtrisée, la validation, le rapprochement, la gestion d’erreur et la surveillance. La meilleure réponse suit un dossier à travers l’interface et vérifie que les exceptions atteignent un responsable.

:::exam-lens Tester les extrémités et le transfert
Choisir la réponse qui valide les données source et destination, vérifie les erreurs et nouvelles tentatives et confirme le rapprochement. Une connexion réussie ne prouve pas l’arrivée de dossiers complets et exacts.
:::
