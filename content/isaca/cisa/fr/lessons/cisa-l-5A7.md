---
id: cisa-l-5A7
exam: cisa
lang: fr
title: Évaluer la gouvernance de l’infrastructure à clé publique
summary: Le certificat d’un portail client expire lors d’un transfert de renouvellement. Un certificat interne distinct a
  été délivré au mauvais service, car le demandeur et l’approbateur étaient la même personne.
---
:::brief Scénario opérationnel
Le certificat d’un portail client expire pendant un transfert de renouvellement. Un certificat interne est délivré au mauvais service, car le demandeur l’a aussi approuvé. Les clients voient des erreurs de connexion et l’exploitation ne sait pas quels systèmes sont touchés.
:::

## Comprendre les rôles et la confiance de la PKI

L’infrastructure à clé publique (PKI) soutient le cycle de vie et l’usage des certificats à clé publique et éléments cryptographiques connexes. Selon la conception et l’usage, elle peut établir une identité, protéger les communications ou soutenir des signatures. Un certificat lie une clé publique à une identité ou des attributs selon des règles définies. La confiance dépend de l’émetteur, de la validation, de l’état du certificat, de la protection de la clé et du comportement du système qui s’y fie.

Cartographier l’écosystème de certificats : autorités internes et externes, inscription, inventaires, applications, appareils, utilisateurs et systèmes dépendants. Inclure services automatisés et certificats gérés par fournisseurs. Identifier les types servant aux clients, à l’authentification, à la signature de code, au courriel, aux appareils ou aux communications internes.

La panne du portail montre la nécessité de relier chaque certificat à un responsable et au renouvellement. Une liste de numéros sans système, propriétaire, fonction ni expiration n’assure pas la continuité. Le certificat erroné soulève une autre question : les contrôles d’identité et d’approbation ont-ils empêché la mauvaise association?

## Examiner l’émission et la validation d’identité

Les demandes sont authentifiées et autorisées. Vérifier comment l’organisation valide le demandeur, confirme l’identité du sujet ou service, approuve l’usage et limite les attributs. Déterminer si l’émetteur respecte les politiques et si une personne indépendante examine les demandes sensibles.

Échantillonner des certificats depuis la demande jusqu’à l’approbation et au déploiement. Comparer sujet, fonction, usage de clé, validité et système cible aux exigences. Examiner demandes refusées, réémises, révoquées et exceptionnelles. Un certificat valide techniquement peut être inapproprié s’il identifie le mauvais service ou accorde une confiance involontaire.

Examiner interfaces d’inscription et automatisation. Celle-ci réduit les erreurs manuelles, mais ses identités et modèles peuvent autoriser des émissions trop larges. Vérifier modifications de modèles, droits d’inscription, journaux et protections contre les demandes non autorisées. Protéger les dossiers d’émission et permettre leur recherche.

## Gouverner les clés, certificats et révocations

Les clés privées sont protégées selon leur usage. Identifier où elles sont générées, stockées, utilisées, copiées, sauvegardées et détruites. Examiner l’adéquation des protections matérielles ou logicielles et la possibilité pour les administrateurs d’exporter les clés. Séparer administration des clés et approbation des certificats peut réduire les abus.

Les processus d’expiration et de renouvellement ont responsables, alertes, escalades et procédures testées. Vérifier la réception des avis par responsables et exploitation. Examiner le traitement des certificats perdus, compromis, mal émis ou inutiles. Les décisions de révocation sont transmises aux systèmes dépendants afin de permettre une réponse rapide.

Évaluer la validation des certificats et de leur état par les applications. L’autorité peut publier l’état, mais le client peut ne pas le récupérer ou l’appliquer. Examiner configuration et preuves des systèmes critiques. Considérer état mis en cache, service de validation indisponible et comportement en panne réseau. Une inscription « révoqué » ne prouve pas l’efficacité du blocage.

## Tester les dépendances et le cycle de service

Suivre le certificat du portail à travers l’inventaire, le responsable, l’autorité, le renouvellement, le déploiement, la surveillance et la connexion utilisateur. Identifier DNS, répartiteurs, API, applications mobiles et magasins de confiance externes. Vérifier que l’identité correspond aux points d’accès réels.

Un transfert de renouvellement peut échouer si l’alerte est ignorée, si la clé est créée au mauvais endroit, si l’approbation tarde ou si le déploiement est incomplet. Examiner la chronologie et le contrôle défaillant. Vérifier la configuration après déploiement et tester le parcours utilisateur. Ne pas attribuer une panne à une seule personne si les preuves montrent une lacune de processus.

Évaluer les changements planifiés et d’urgence. Remplacer un certificat peut être nécessaire après évolution applicative, soupçon de compromission ou restructuration. Vérifier le retrait des certificats obsolètes et l’identification des dépendances avant révocation. Le retrait sans analyse peut provoquer une panne; le maintien d’une clé compromise crée une exposition.

| Contrôle PKI | Preuve à examiner | Préoccupation d’audit |
| --- | --- | --- |
| Validation d’identité | Demande et approbation | Le demandeur approuve sa propre identité de service |
| Inventaire | Responsable, usage, système, expiration | Dépendances inconnues au renouvellement |
| Protection des clés | Stockage, accès, sauvegardes | Clé privée exportable par trop de personnes |
| État et révocation | Comportement des systèmes dépendants | Le système ignore un échec de validation |
| Surveillance de renouvellement | Alertes et escalades | Aucun responsable ne traite l’avis d’expiration |

## Évaluer l’assurance et la gouvernance

Examiner politiques, pratiques de certification, procédures, ententes fournisseur et assurance périodique. Vérifier que la direction comprend le modèle de confiance et l’effet d’une compromission d’autorité. Évaluer la réponse au soupçon de compromission ou mauvaise émission : confinement, communications, remplacement et analyse après incident.

Employer plusieurs types de preuves. L’inventaire fixe le périmètre documenté; les contrôles de configuration montrent les déploiements; les journaux montrent les émissions; les incidents révèlent des faiblesses d’exploitation. Comparer les sources pour repérer les dossiers manquants ou périmés. Échantillonner services publics critiques et usages internes de responsables différents.

Pour le scénario, établir la cause de l’expiration, l’étendue de l’émission erronée et l’efficacité des approbations. Distinguer une erreur isolée d’une faiblesse du cycle de vie. Les recommandations peuvent clarifier les responsabilités, séparer les approbations sensibles, tester les alertes et rapprocher l’inventaire des services déployés.

## Vérifier la responsabilité et les alertes de renouvellement

La surveillance relie une alerte technique à un responsable et à une action. Suivre des certificats proches de l’expiration : avis, accusé de réception, demande, approbation, déploiement et vérification. Vérifier que les délais permettent les processus fournisseur et changement. Un avis envoyé à une boîte inactive n’est pas un contrôle efficace.

Pour les certificats gérés par un tiers, examiner le partage des tâches. Qui valide l’identité, contrôle la clé, renouvelle, déploie et répond à une compromission? Vérifier les contacts contractuels et escalades techniques. Comparer un certificat inventorié à un point de terminaison réel pour repérer dossiers périmés ou déploiements inconnus.

## Enquêter sur l’effet d’une révocation

Sélectionner un certificat révoqué ou retiré et déterminer comment les systèmes dépendants ont appris qu’il ne fallait plus lui faire confiance. Vérifier la récupération de l’état, l’effet des caches et les preuves de surveillance. Confirmer que les services n’acceptent plus l’ancien identifiant après la date de blocage prévue.

:::exam-lens Suivre la confiance de la demande au système dépendant
Évaluer validation, émission, garde des clés, inventaire, renouvellement, révocation, surveillance et réponse. L’assurance PKI dépend de l’association correcte et d’une gestion continue du certificat.
:::
