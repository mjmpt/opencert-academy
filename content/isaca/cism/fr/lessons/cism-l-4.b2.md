---
id: cism-l-4.b2
exam: cism
lang: fr
title: Enquêter sur les incidents en préservant les preuves et en limitant les affirmations
summary: Établir le périmètre et la chronologie à partir de sources fiables, protéger les preuves et consigner l’incertitude.
---

## Établir ce qui est connu

L’enquête d’incident recueille et évalue l’information pour comprendre ce qui s’est produit, son périmètre, sa cause et son effet métier. L’équipe distingue les observations confirmées des hypothèses. Désactiver un compte est une mesure de confinement utile, mais ne révèle pas quels dossiers ont été consultés ni si l’attaquant a utilisé une autre identité.

Le compte de soutien a peut-être accédé au système de dossiers par plusieurs applications. Commencez par le compte, ses privilèges, l’historique d’authentification, les sessions, les terminaux et les dossiers applicatifs pertinents. Identifiez les propriétaires du service et des données. Le juridique et la vie privée peuvent devoir évaluer les obligations de notification à partir des faits et délais.

Définissez les questions d’enquête. Quand l’activité inhabituelle a-t-elle commencé ? Quels services ont été atteints ? Quelles actions ont eu lieu ? Quelles informations ont pu être consultées ou modifiées ? L’activité continue-t-elle ? Quel contrôle ou processus a permis l’accès ? Les questions priorisent la collecte de preuves et évitent une recherche sans objectif.

## Préserver les preuves pertinentes

Les preuves peuvent inclure les journaux d’identité et d’application, artefacts de terminaux, télémétrie réseau, signalements d’utilisateurs, données fournisseur et historique de configuration. Préservez les sources qui répondent aux questions d’enquête. Consignez leur origine, leur collecteur, l’heure, le mode de protection et les transformations effectuées.

Évitez de modifier un appareil ou dossier sans considérer les besoins de preuve. Certaines actions peuvent supprimer des informations volatiles ou changer les horodatages. Cela ne signifie pas retarder un confinement urgent. Le responsable d’incident coordonne l’équilibre entre preuves et préjudice avec les spécialistes techniques et juridiques. Préservez ce qui est possible et consignez les actions.

| Source de preuve | Question possible | Limite à vérifier |
| --- | --- | --- |
| Journaux d’identité | Comment le compte s’est-il authentifié ? | Conservation et précision de l’horloge |
| Trace d’audit applicative | Quels dossiers ou actions ont été consultés ? | Couverture et changements d’autorisation |
| Artefacts de terminal | Un appareil ou une session a-t-il été compromis ? | Méthode de collecte et risque d’altération |
| Dossiers fournisseur | Un parcours de soutien externe a-t-il participé ? | Accès contractuel et délai |
| Témoignage utilisateur | Quelle activité a été observée ? | Souvenir et incertitude sur l’heure exacte |

Ne recueillez pas plus d’information que nécessaire. Protégez le contenu personnel et sensible. Utilisez un dépôt de preuves et des contrôles d’accès approuvés. Si un fournisseur détient des dossiers pertinents, suivez rapidement le contrat et le parcours de contact d’incident.

## Établir une chronologie et un périmètre

Normalisez les heures et notez leurs sources. Les systèmes peuvent utiliser plusieurs fuseaux, dériver ou ingérer les données en retard. Si l’heure exacte est incertaine, indiquez une plage et expliquez pourquoi. Une chronologie fiable peut révéler la séquence des usages de compte, changements de privilèges et accès aux données.

Déterminez le périmètre en corrélant des sources indépendantes. Un journal de connexion peut montrer une session et une trace applicative ses actions. Comparez les deux. Vérifiez que les journaux étaient activés pendant la période concernée et si les permissions ont changé pendant l’événement. Si des données manquent, consignez la lacune au lieu de supposer qu’aucune activité n’a eu lieu.

Pour le compte de soutien, l’équipe recherche l’activité, les sessions associées, jetons et actions privilégiées. Elle compare les dossiers consultés aux tâches normales du compte. Elle repère l’activité similaire d’identités associées. N’attribuez pas un acte à une personne uniquement parce que son compte a servi ; les identifiants peuvent être partagés ou compromis.

## Évaluer la cause sans chercher un coupable trop tôt

L’analyse des causes demande quelles conditions ont permis ou prolongé l’incident. Elles peuvent inclure une faiblesse de contrôle, une erreur de configuration, une lacune de processus, un problème fournisseur ou la combinaison de facteurs. Ne traitez pas la dernière action visible comme cause unique.

Le compte de soutien peut avoir des privilèges excessifs, une authentification faible, une surveillance déficiente ou une lacune de cycle de vie. Validez chaque piste. Si son propriétaire n’est pas à l’origine de l’activité, examinez la compromission du parcours d’accès et la défaillance des contrôles de prévention ou de détection.

Consignez le niveau de confiance et les autres explications possibles. L’enquête peut conclure que les preuves étayent un constat sans prétendre à une certitude supérieure aux données. Faites appel à des spécialistes qualifiés pour les questions judiciaires et juridiques. Gardez le périmètre conforme à l’autorité et aux obligations.

## Rapporter les constats et limites

Un rapport utile décrit le périmètre, la chronologie, les services et informations touchés, les sources de preuves, les constats, l’incertitude, le confinement et les actions en cours. Séparez les faits de leur interprétation. Ne dites pas que des dossiers ont été « exfiltrés » si les journaux indiquent seulement qu’ils ont été consultés, sauf preuve d’un transfert.

Partagez les constats avec ceux qui doivent agir. Les propriétaires de service ont besoin des corrections. Le juridique et la vie privée ont besoin des faits pour évaluer les obligations. Les dirigeants ont besoin de l’impact et des décisions. Protégez les détails d’enquête et données personnelles selon les règles de traitement approuvées.

Si les preuves sont incomplètes, indiquez la limite et son effet sur le risque ou la notification. Attribuez des actions pour obtenir les dossiers manquants ou améliorer la collecte future. Conservez les preuves d’origine et l’analyse afin qu’un autre réviseur puisse reproduire les principales conclusions.

## Appliquer la perspective de l’examen

Pendant l’enquête, préservez les preuves pertinentes, établissez le périmètre et la chronologie et utilisez si possible plusieurs sources. Validez les hypothèses et déclarez l’incertitude. Le confinement peut être rapide, mais ne termine pas l’enquête.

La meilleure réponse protège les preuves et réduit le préjudice. Elle évite les conclusions précipitées, les attributions non étayées et les affirmations plus larges que les dossiers disponibles. Un propriétaire et un plan de suivi traitent les lacunes de preuve.

:::brief Revue de compte
L’équipe corrèle les dossiers d’identité et d’application, confirme une période d’accès inhabituel et identifie les dossiers accessibles au compte. Elle signale la lacune due à l’expiration d’une source de journaux et charge le propriétaire du service d’améliorer la conservation et la surveillance des accès.
:::

## Définir les limites d’enquête et préserver l’équité

Une enquête a une finalité et une autorisation définies. Identifiez les systèmes, comptes et périodes dans le périmètre, l’approbateur et les conditions exigeant une autre décision d’élargissement. Si les preuves mènent à une autre unité métier ou à un fournisseur, transmettez le constat au responsable d’incident au lieu d’entreprendre une recherche sans limites.

Protégez les personnes aussi bien que les systèmes. Limitez l’accès aux renseignements personnels, évitez les attributions non étayées et conservez les dossiers susceptibles d’expliquer une activité légitime. Les employés et prestataires peuvent utiliser des appareils ou comptes de service partagés. Confirmez l’identité et le contexte avant d’indiquer l’auteur d’une action. Respectez les processus juridiques et internes d’entretien et de traitement des preuves.

Une revue indépendante peut renforcer les conclusions sensibles. Un second analyste valide la chronologie ou reproduit une requête importante. Consignez la méthode et les désaccords. Si les preuves ne résolvent pas une question, déclarez la limite et précisez quelle autre source pourrait aider.

## Exemple guidé : enquête équitable sur un accès

Une analyste de paie signale qu’un gestionnaire a consulté une exportation salariale protégée sans raison professionnelle. Le gestionnaire affirme avoir ouvert le fichier dans le cadre d’un contrôle courant. L’enquêteur consigne l’allégation comme non confirmée, préserve les journaux d’accès et l’historique d’exportation, puis limite le dossier aux personnes qui ont besoin des faits.

L’enquêteur compare l’heure d’accès aux fonctions attribuées au gestionnaire, au ticket de demande et à la liste des destinataires. Une seconde personne vérifie que le périmètre est proportionné et que les dossiers d’autres salariés ne sont pas inclus sans nécessité. Le gestionnaire et la personne ayant signalé le fait sont interrogés séparément. Aucun souvenir n’est traité comme une preuve à lui seul.

Les journaux confirment l’ouverture de l’exportation, mais celle-ci a été produite par une tâche planifiée et ses destinataires ne sont pas encore connus. L’équipe ne qualifie pas l’acte de faute et ne le clôt pas comme inoffensif. Elle demande au propriétaire des données de confirmer la finalité autorisée et au propriétaire du système des preuves sur le chemin d’exportation.

Les conclusions distinguent l’accès confirmé de la finalité et de la diffusion encore incertaines. La suite consiste à examiner la liste des destinataires dans un périmètre défini et à consigner la décision du propriétaire des données. Cette méthode préserve l’équité tout en protégeant l’enquête et les salariés concernés.
