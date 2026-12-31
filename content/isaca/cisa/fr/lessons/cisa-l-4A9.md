---
id: cisa-l-4A9
exam: cisa
lang: fr
title: Évaluer la gestion des journaux opérationnels de bout en bout
summary: Une banque conserve les journaux de serveurs, mais les enregistrements applicatifs et d’identité utilisent des heures
  et responsables différents. Une enquête ne peut attribuer la modification d’une limite client.
---
:::brief Scénario opérationnel
Une banque conserve les journaux de serveurs, mais les enregistrements applicatifs et d’identité utilisent des heures et responsables différents. Une enquête ne peut attribuer la modification d’une limite client.
:::

## Les journaux appuient l’exploitation, la sécurité et l’audit

Les journaux opérationnels consignent les événements des systèmes, applications, services d’identité, réseaux, bases de données, traitements et fournisseurs. Ils aident à diagnostiquer, détecter les abus, vérifier les changements et reconstituer les activités. Le programme définit quoi consigner, où, qui y accède, combien de temps et comment les alertes sont étudiées.

La banque conserve les journaux de serveurs, mais les enregistrements applicatifs et d’identité ont des heures et responsables différents. L’enquête ne peut relier la modification de limite client. L’audit évalue la couverture, les horodatages, identifiants, intégrité, conservation, accès et réponse opérationnelle à travers le service.

:::brief Un changement a un acteur sans événement d’identité correspondant
Le journal applicatif montre que le compte 781 a changé une limite à 09:14. Le fournisseur d’identité enregistre la connexion du compte à 09:22. Les équipes utilisent des horloges différentes et le compte applicatif est partagé. Les preuves ne révèlent pas sûrement l’auteur. La conception doit assurer une heure cohérente et des identités attribuables.
:::

## Définir les événements pertinents

La journalisation suit les risques et les processus métier. Les événements peuvent inclure authentification, changements de privilège ou configuration, accès aux dossiers sensibles, approbations de transactions, échecs de traitement, alertes de sécurité et activité administrative. L’organisation identifie ceux qui appuient ses objectifs et obligations.

Une journalisation insuffisante crée des angles morts. Tout enregistrer sans but entraîne coûts, exposition de confidentialité et bruit. Définir événements, champs, sources et usages attendus. Pour une modification de limite client, le dossier peut inclure acteur, cible, anciennes et nouvelles valeurs, heure, approbation, système source et résultat.

Vérifier que les sources couvrent tout le processus. Si un fournisseur infonuagique enregistre l’accès administratif sans permettre à l’organisation de consulter les traces, la responsabilité partagée est incomplète. Si un traitement modifie des valeurs client, ses événements doivent se relier à la demande initiale et aux dossiers résultants.

## Protéger l’intégrité et l’accès aux journaux

Les journaux contiennent parfois des données sensibles et des preuves de défaillance de contrôle. Limiter leur consultation et modification. Séparer l’exploitation courante de l’administration des journaux lorsque possible. Les protéger de la suppression ou altération. Consigner qui accède à la configuration de journalisation ou la modifie.

Vérifier le stockage et le transfert. Un dépôt central améliore la corrélation, mais devient un service critique et une cible d’accès. Déterminer si les journaux sont chiffrés au besoin, si la conservation est appliquée et si les échecs de collecte déclenchent une alerte.

Éviter d’enregistrer des secrets ou données personnelles inutiles. Examiner les champs et la rédaction. L’équipe de sécurité peut avoir besoin d’identifiants, pas du contenu complet du dossier sensible. Accès et conservation correspondent à la fonction et aux exigences applicables.

| Contrôle des journaux | Question d’audit | Preuve |
| --- | --- | --- |
| Choix des événements | Les dossiers appuient-ils les objectifs métier et sécurité? | Norme, analyse de risque, échantillons |
| Heure et identité | Les événements se relient-ils à une personne et une séquence? | Configuration horaire, correspondance d’identité, comptes |
| Collecte | Les sources importantes sont-elles reçues de façon fiable? | État des agents, mesures d’ingestion, rapprochement |
| Intégrité | Les dossiers peuvent-ils être modifiés ou supprimés sans détection? | Rôles d’accès, stockage immuable, journaux d’admin |
| Conservation | Les journaux sont-ils gardés selon les durées et buts prévus? | Paramètres, suppressions, dérogations |
| Surveillance | Les alertes parviennent-elles aux responsables et entraînent-elles une action? | Règles, tickets, résultats d’enquête |

## Corréler les dossiers entre systèmes

La corrélation dépend d’heures, identifiants et contextes cohérents. Les systèmes peuvent utiliser des fuseaux, précisions ou sources horaires différents. Définir la synchronisation et la représentation. Conserver l’heure originale et toute normalisation effectuée pour l’analyse.

L’identité varie aussi selon les systèmes. Une personne peut utiliser une identité fédérée, un compte local, de service ou fournisseur. Maintenir les correspondances qui préservent l’attribution. Les comptes partagés l’affaiblissent. Si un compte partagé est inévitable, employer d’autres traces et une revue compensatoire.

Tester un événement réel entre sources. Suivre la connexion, l’autorisation, l’action applicative, la mise à jour de base et la notification. Comparer les heures et identifiants. Si un lien manque, déterminer si une autre source fiable le fournit. Une collection de journaux ne devient pas une chronologie sans lien entre événements.

## Surveiller, alerter et enquêter

La gestion inclut revue et réponse, pas seulement stockage. Définir les conditions d’alerte, destinataires, gravité, délais et escalades. Les seuils équilibrent détection et volume. Une file d’alertes non examinées n’est pas une surveillance efficace.

Échantillonner des alertes et vérifier leur triage, attribution, résolution et lien avec incidents ou changements. Vérifier si les faux positifs servent à améliorer les règles et si les événements manqués sont examinés après incident. Les mesures couvrent sources, échecs d’ingestion, arriéré, réponse et problèmes répétés.

Les équipes d’exploitation utilisent les journaux pour l’état des services. La sécurité peut nécessiter d’autres sources et durées. La gouvernance coordonne les besoins sans accès excessifs. Le responsable de service sait comment obtenir les dossiers pendant un incident.

## Évaluer la conservation et la capacité

La conservation répond aux besoins métier, opérationnels, de sécurité et juridiques. Définir les durées par type de dossier. Supprimer à l’échéance approuvée sauf obligation justifiée de conservation. Une règle générale d’un an peut être trop longue pour certaines données et insuffisante pour d’autres preuves.

Planifier la capacité selon le volume, les pointes, nouveaux systèmes et durées de conservation. Si le stockage est plein, des dossiers peuvent être perdus ou la collecte arrêtée. Surveiller l’ingestion et la croissance. Tester les alertes avant que la capacité compromette la couverture.

## Examiner la modification de limite client

L’auditeur suit une modification à travers les événements d’identité, d’application, de base de données et d’approbation. Il vérifie l’horloge, les correspondances de comptes, l’exhaustivité et la possibilité pour les administrateurs de modifier les dossiers. Il confirme l’enregistrement des anciennes et nouvelles valeurs et le lien avec l’approbation.

Les journaux ont des heures différentes et un compte partagé. Le rapport indique que l’attribution et la séquence ne sont pas fiables pour ce processus. Il ne désigne pas un employé sans preuve. Les recommandations peuvent porter sur la synchronisation, les comptes individuels, les champs d’événement et des tests de corrélation.

## Ce que cet objectif évalue

Rechercher une couverture fondée sur le risque, une collecte fiable, l’intégrité protégée, des heures et identités cohérentes, une conservation adaptée et le suivi des alertes. Les journaux n’appuient une conclusion que s’ils sont fiables et corrélables.

:::exam-lens Suivre un événement dans ses sources
Choisir la réponse qui vérifie couverture, identité, heure, intégrité et enquête. La durée de stockage seule ne démontre pas un programme efficace de gestion des journaux.
:::
