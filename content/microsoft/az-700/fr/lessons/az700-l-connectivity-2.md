---
id: az700-l-connectivity-2
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-2
lang: fr
title: Planifier l’accès VPN point à site
summary: Choisir des options compatibles de tunnel point à site et d’authentification, puis valider les pools d’adresses, les profils clients,
  les routes et le DNS.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Select an appropriate virtual network gateway SKU for point-to-site VPN requirements
  - Select and configure a tunnel type
  - Select an appropriate authentication method
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/point-to-site-about
  title: About point-to-site VPN (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - lets you create a secure connection to your virtual network
  - A P2S connection is established by starting it from the client computer
  - Install the client certificate on each connecting client computer
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Scénario
Une société de conseil doit permettre à ses ingénieurs d’accéder à des sous-réseaux Azure privés depuis des ordinateurs portables gérés pendant leurs déplacements. L’équipe de sécurité exige une authentification individuelle, une configuration contrôlée des clients et une procédure claire de renouvellement des certificats. Un pilote se connecte correctement depuis un ordinateur, mais échoue depuis un autre, car le système d’exploitation du client diffère et l’option de tunnel est incompatible. Vous devez choisir une conception point à site et mettre en place un déploiement reproductible des clients.
:::

## Ce que vous devez savoir

### Comprendre le parcours point à site

Un VPN point à site (P2S) crée une connexion chiffrée entre un client individuel et une passerelle de réseau virtuel Azure. Le client reçoit une adresse VPN issue du pool d’adresses configuré. Azure achemine le trafic de ce client vers le réseau virtuel sélectionné et les réseaux connectés, selon les routes de la passerelle et du réseau. Le pool ne doit chevaucher ni le réseau virtuel, ni les réseaux locaux, ni les autres pools clients participant au même environnement routé.

L’accès P2S est utile aux utilisateurs mobiles ou distants qui ont besoin d’une connectivité réseau privée sans équipement dédié en périphérie pour un VPN site à site. Il ne remplace pas automatiquement les contrôles d’accès au niveau de l’application. Un client connecté a toujours besoin de routes, de résolution DNS et d’autorisations pour accéder au service prévu. Limitez les plages d’adresses et les règles réseau aux besoins métier, et surveillez les événements de connexion de la passerelle et des clients.

La référence SKU et la configuration de la passerelle limitent les types de tunnels et les fonctionnalités qui peuvent être activés. Consultez la matrice de prise en charge actuelle d’Azure VPN Gateway pour la référence SKU choisie, les systèmes d’exploitation et le type d’authentification. Ne déduisez pas la prise en charge à partir de la seule application cliente. Un package client généré pour un type de tunnel peut ne pas contenir la configuration adaptée à un autre.

### Choisir ensemble le type de tunnel et l’authentification

Azure P2S prend en charge plusieurs protocoles de tunnel, dont la prise en charge varie selon la plateforme et la configuration de la passerelle. OpenVPN utilise TLS et convient souvent lorsque les clients doivent être largement compatibles avec différentes plateformes ou utiliser l’authentification Microsoft Entra ID. IKEv2 est une option basée sur IPsec qui impose des exigences de prise en charge du système d’exploitation. SSTP a ses propres contraintes de client et de plateforme. Choisissez en fonction des clients requis, de la méthode d’authentification, de la stratégie réseau et des capacités de la passerelle, puis vérifiez la table de prise en charge actuelle.

L’authentification détermine comment Azure valide l’utilisateur ou l’appareil qui se connecte. L’authentification par certificat utilise un certificat racine approuvé configuré sur la passerelle et un certificat client installé sur chaque appareil. Le certificat client doit se rattacher à la chaîne du certificat racine approuvé et être valide. Cette méthode nécessite des processus sécurisés d’émission, de distribution, de renouvellement et de révocation. Un profil client copié sans certificat valide ne suffit pas.

L’authentification Microsoft Entra ID permet une connexion fondée sur l’identité pour les configurations OpenVPN prises en charge. Elle nécessite la configuration appropriée de la passerelle, les paramètres du locataire et un client VPN compatible. Les administrateurs doivent vérifier les exigences documentées concernant l’audience et le client, au lieu de supposer que tout appareil joint à Entra peut se connecter. L’accès conditionnel et l’affectation des utilisateurs doivent être conçus en cohérence avec la configuration d’identité, mais ils ne remplacent pas la segmentation au niveau réseau.

L’authentification RADIUS délègue l’authentification des utilisateurs à un serveur RADIUS. La passerelle Azure doit être configurée pour joindre le point de terminaison RADIUS, et les paramètres du client et du serveur doivent correspondre. Cette méthode peut s’intégrer à une plateforme d’authentification existante, mais ajoute une dépendance à la disponibilité du serveur et à l’accessibilité réseau. Prévoyez un service RADIUS redondant et testez toute la chaîne, y compris la gestion du secret partagé, avant le déploiement.

### Configuration et routage des clients

Après avoir configuré P2S, téléchargez ou générez le profil du client VPN à l’aide du portail, de PowerShell ou de l’interface CLI prise en charge. Le package peut inclure une configuration pour les systèmes d’exploitation clients et les types de tunnels pris en charge. Distribuez uniquement le profil pertinent. Protégez les clés privées et les certificats clients, et fournissez des instructions d’installation adaptées à la plateforme des appareils gérés.

Les routes du client déterminent quelles destinations utilisent le VPN. Selon la conception, le client peut acheminer le trafic destiné aux préfixes Azure dans le tunnel, tout en laissant le trafic Internet ordinaire sur le réseau local, ou acheminer un ensemble plus large de trafic via Azure. Examinez délibérément le fonctionnement du tunnel fractionné. Si les noms DNS ne se résolvent pas alors que la connectivité IP fonctionne, vérifiez la configuration DNS du client et les serveurs DNS accessibles par le tunnel. Un tunnel fonctionnel ne garantit pas que le client a reçu le suffixe DNS ou le résolveur attendu.

Lorsqu’un préfixe de réseau virtuel ou de réseau connecté change, mettez à jour la passerelle et régénérez ou redistribuez la configuration client si le processus documenté l’exige. Les anciens profils peuvent ne pas inclure les nouvelles routes ou orienter les utilisateurs vers une configuration de passerelle obsolète. Attribuez une version aux packages clients et consignez la date, le tunnel pris en charge et la stratégie d’expiration des certificats. N’envoyez pas de clés privées par courriel et ne les stockez pas dans un dossier public partagé.

### Décider à l’aide d’une matrice des exigences

| Exigence | Question de conception | Éléments à vérifier avant le déploiement |
| --- | --- | --- |
| Clients Windows et macOS gérés | Quels protocoles de tunnel chaque système d’exploitation prend-il en charge ? | Matrice actuelle de prise en charge des clients et des passerelles Azure |
| Identité individuelle et stratégie centralisée | L’authentification Entra est-elle prise en charge pour le tunnel sélectionné ? | Exigences de configuration du locataire, du client et de la passerelle |
| Infrastructure d’authentification existante | La passerelle peut-elle joindre le serveur RADIUS de manière fiable ? | Accessibilité, redondance et processus de gestion du secret partagé |
| Confiance propre à chaque appareil | Les certificats peuvent-ils être émis et révoqués en toute sécurité ? | Procédures de confiance racine, de renouvellement et de révocation |
| Accès limité à Azure | Quels préfixes de réseau virtuel et paramètres DNS les clients doivent-ils recevoir ? | Profil généré et test de résolution de noms de bout en bout |
| Inspection du trafic étendue | Le trafic client destiné à Internet doit-il transiter par Azure ? | Conception des routes, capacité du pare-feu et responsabilités opérationnelles |

## Fonctionnement en pratique

La société de conseil prend en charge des ordinateurs portables Windows et une flotte macOS plus réduite. L’équipe consigne d’abord les sous-réseaux Azure requis, les préfixes locaux, le pool d’adresses client et les serveurs DNS. Elle vérifie que `172.30.240.0/24` n’est utilisé dans aucun environnement connecté. L’administrateur confirme que la référence SKU de la passerelle VPN sélectionnée prend en charge la configuration OpenVPN et l’authentification Entra choisies dans la région cible. L’équipe active ensuite P2S et configure le pool d’adresses et les paramètres d’authentification.

Dans le portail, la procédure est la suivante : ouvrir la passerelle de réseau virtuel, sélectionner Point-to-site configuration, configurer le pool d’adresses, choisir un type de tunnel et une méthode d’authentification pris en charge, enregistrer, puis télécharger le profil client. Les libellés exacts peuvent changer. Suivez donc la procédure Learn actuelle lors d’un changement en production. Le profil généré est testé sur un appareil géré de chaque système d’exploitation avant son déploiement par la gestion des points de terminaison.

Une liste de contrôle du pilote distingue la connexion de l’accès au service :

```text
1. Installer le client VPN approuvé et le profil actuel.
2. S’authentifier avec l’identité attribuée ou le certificat émis.
3. Confirmer que le client reçoit une adresse de 172.30.240.0/24.
4. Confirmer que la route privée Azure prévue utilise l’interface VPN.
5. Résoudre le nom du service interne avec le résolveur prévu.
6. Se connecter au port applicatif approuvé.
7. Se déconnecter et confirmer la suppression de la route client.
```

Si l’authentification de l’utilisateur réussit, mais que le nom de l’application ne se résout pas, vérifiez les paramètres du serveur DNS et la route vers ce résolveur. Si le DNS résout le nom, mais que la connexion expire, inspectez les groupes de sécurité réseau (NSG), les règles de pare-feu, les routes effectives et le processus d’écoute de l’application. Si un appareil ne peut pas établir de tunnel, comparez la version du système d’exploitation, la version du client, le tunnel sélectionné, la validité du certificat et l’horodatage du profil généré avec ceux de l’appareil qui fonctionne.

Pour l’authentification par certificat, émettez un certificat client individuel depuis l’autorité de certification approuvée de l’organisation. Installez le certificat racine émetteur dans la configuration de la passerelle, téléversez la chaîne du certificat client public comme l’exige le processus pris en charge, puis installez le certificat client avec sa clé privée sur l’appareil géré. Conservez les registres d’émission et de révocation. Pour l’authentification Entra, accordez l’accès uniquement aux utilisateurs nécessaires et validez la connexion à l’aide du client officiel et de la configuration du locataire. Pour RADIUS, testez l’accessibilité entre la passerelle et le serveur ainsi que les journaux d’authentification avant d’élargir le pilote.

Lorsque l’équipe met à jour un préfixe d’adresses, elle crée une nouvelle version du profil, la teste sur les appareils pilotes, puis la déploie sur l’ensemble de la flotte. Elle annonce la date de retrait de l’ancien profil et supprime les packages obsolètes des canaux de distribution. Le guide opérationnel comprend une procédure de retour arrière et un contact d’assistance, mais ne publie ni identifiants partagés ni clés privées.

:::predict Un ordinateur portable géré se connecte en P2S, tandis qu'un second système d'exploitation échoue avec une option de tunnel incompatible ; que faut-il normaliser dans le déploiement ?
Choisissez un type de tunnel pris en charge par chaque plateforme cliente et associez-le à la méthode d'authentification requise. Publiez un profil testé avec le pool d'adresses approuvé, les routes, le DNS et les instructions de renouvellement, puis validez-le sur chaque système d'exploitation pendant le pilote.
:::

:::warning Pièges courants
- **Choisir un tunnel uniquement selon ses préférences.** Confirmez la prise en charge par la référence SKU de la passerelle, l’option d’authentification et chaque système d’exploitation client.
- **Faire chevaucher le pool client avec d’autres plages.** Vérifiez-le par rapport à Azure, au centre de données, aux succursales et aux autres plages d’accès distant.
- **Assimiler une connexion réussie à une autorisation réseau.** Testez séparément les routes, le DNS, les NSG, les pare-feu et les autorisations de l’application.
- **Distribuer des profils obsolètes.** Attribuez une version à la configuration générée et réémettez-la lorsque les paramètres de la passerelle ou les exigences de routage changent.
- **Utiliser des certificats sans contrôle de leur cycle de vie.** Définissez les procédures d’émission, de protection, d’expiration, de renouvellement et de révocation avant un déploiement étendu.
- **Supposer que l’authentification Entra fonctionne avec n’importe quel protocole client.** Vérifiez le tunnel précis et le processus client pris en charge dans la documentation Microsoft actuelle.
:::

:::exam-lens Points clés pour l’examen
- Sélectionner un type de tunnel P2S en fonction de la plateforme cliente et des fonctionnalités requises.
- Comparer l’authentification par certificat, Microsoft Entra ID et RADIUS, ainsi que leurs dépendances.
- Identifier la référence SKU de la passerelle et la compatibilité des systèmes d’exploitation comme contraintes de conception.
- Comprendre le pool d’adresses client, les routes, le DNS et le profil de configuration généré.
- Diagnostiquer séparément les défaillances côté client, d’authentification, de passerelle et de chemin d’accès à l’application.
:::

## Résumé

- P2S fournit aux clients distants individuels un chemin chiffré vers une passerelle VPN Azure.
- Le pool d’adresses client doit être planifié en tenant compte de tous les réseaux routés.
- Le type de tunnel, la référence SKU de la passerelle, l’authentification et le système d’exploitation client doivent être compatibles.
- L’authentification par certificat, Entra ID et RADIUS nécessite des configurations et des opérations différentes.
- Les profils générés, les routes, le DNS et les stratégies d’application influent tous sur l’expérience utilisateur finale.
- Testez chaque plateforme cliente et le chemin complet jusqu’au service avant un déploiement étendu.
