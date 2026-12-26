---
id: ccst-l-6.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-6.3
lang: fr
title: Sécurité sans fil sur un routeur domestique
summary: Configurer la sécurité sans fil de base sur un routeur domestique en comparant WPA, WPA2 et WPA3 dans les modes Personal et Enterprise.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.rfc-editor.org/rfc/rfc2131.txt
  title: Dynamic Host Configuration Protocol (RFC 2131)
  checked: 2026-12-09
  expect:
  - Dynamic Host Configuration Protocol
  - subnet mask
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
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
Une famille installe un nouveau routeur, conserve le nom de réseau d'usine et partage un seul mot de passe court inscrit sur l'autocollant depuis des années. Les voisins voient le réseau à chaque scan. Une tablette d'invité et un ordinateur portable professionnel se disputent le même identifiant. Les écrans d'un routeur domestique paraissent simples pour le grand public, mais chaque choix porte un poids protocolaire : faiblesses de l'ancien WPA, secrets partagés de WPA2 Personal, Simultaneous Authentication of Equals de WPA3 Personal et variantes Enterprise adossées à des serveurs d'authentification. Des réglages de base effectués méthodiquement mettent fin à la plupart des incidents Wi-Fi domestiques avant même qu'ils ne surviennent, de la friction du partage de mot de passe à l'intrus sur le LAN.
:::

## Ce qu'il faut savoir

### Les générations WPA en termes clairs

WPA est arrivé comme un correctif de sécurité transitoire sur les contraintes du matériel sans fil ancien, améliorant le protocole défaillant Wired Equivalent Privacy (WEP) grâce à une gestion des clés et des contrôles d'intégrité renforcés. WPA2 a apporté la conception complète IEEE 802.11i fondée sur le chiffrement AES avec le protocole CCMP (Counter Mode with Cipher Block Chaining Message Authentication Code). WPA2 Personal, également appelé PSK, dérive ses clés à partir d'une phrase secrète partagée et du nom du réseau. Toute personne connaissant la phrase secrète peut se connecter, et chacun partage un identifiant unique, ce qui rend la révocation pénible dans les foyers animés et les petits bureaux.

WPA3 Personal utilise Simultaneous Authentication of Equals (SAE), un échange de clés authentifié par mot de passe qui résiste aux attaques par dictionnaire hors ligne contre des captures de négociation et fournit la confidentialité persistante (forward secrecy) pour les clés de session. Les modes de transition WPA3 permettent à des clients plus anciens de rejoindre les segments WPA2 du même réseau pendant une migration, au prix d'une réduction de protection à la frontière pour assurer la compatibilité. Les trames de gestion protégées (Protected Management Frames, PMF) sont obligatoires dans les conceptions WPA3 et constituent un durcissement optionnel dans les paramètres WPA2. Les questions d'examen attendent ces contrastes : WPA hérité, WPA2 AES courant, WPA3 SAE mode personnel moderne.

Les fondamentaux de configuration s'appliquent à toutes les générations. Définissez une phrase secrète longue et unique, idéalement une phrase aléatoire de plusieurs mots enregistrée dans un gestionnaire de mots de passe. Désactivez les modes hérités dont le foyer n'a plus besoin. Désactivez l'enrôlement par code PIN WPS sur les routeurs domestiques exposés à Internet car sa conception a été attaquée à maintes reprises. Mettez à jour le firmware du routeur via le canal du fournisseur. Modifiez le mot de passe d'administration par défaut du routeur et limitez l'administration au côté LAN. Chaque étape supprime une catégorie documentée de défaillance sur réseau domestique.

### Authentification Personal contre Enterprise

Le mode Personal authentifie tout un réseau à l'aide d'un seul secret partagé. La simplicité convient aux foyers. La faiblesse apparaît lorsque le secret circule entre invités, locataires, anciens collaborateurs et étiquettes imprimées qui n'expirent jamais. La compromission de la phrase secrète compromet l'accès jusqu'à sa rotation, et cette rotation oblige à reconfigurer chaque appareil. La traçabilité par utilisateur n'existe pas en mode Personal. Les compromissions de petits bureaux commencent souvent des années après qu'une phrase secrète a été collée sous un bureau.

Le mode Enterprise remplace le secret partagé par une authentification IEEE 802.1X auprès d'un serveur RADIUS, généralement adossé à un annuaire. Chaque utilisateur ou appareil présente des identifiants individuels ou des certificats, reçoit des clés de session uniques et peut être révoqué sans affecter personne d'autre. Écoles, entreprises et hôpitaux utilisent le mode Enterprise pour cette granularité. La charge de mise en place augmente : serveur d'authentification, certificats, profils clients et dépannage des paramètres de supplicant. Un routeur domestique ne prend en charge le mode Enterprise que lorsque le foyer exploite l'infrastructure d'identité correspondante.

Les réseaux invités séparent les visiteurs des ressources du propriétaire au niveau du routeur avec des réglages d'isolation client lorsqu'ils sont pris en charge. Les bandes et appareils d'objets connectés (IoT) dotés d'interfaces d'administration fragiles nécessitent souvent des réseaux séparés selon les recommandations du fabricant. Le placement en segments suit la même logique de pare-feu que les LAN filaires. Les libellés des menus varient selon le fabricant du routeur. Les questions de politique restent constantes : qui peut se connecter, avec quel identifiant, dans quel segment et pour combien de temps.

### Une séquence sûre de configuration domestique

L'ordre compte lors de la configuration. Connectez-vous par câble lorsque c'est possible. Authentifiez-vous avec l'identifiant d'administration modifié. Mettez à jour le firmware avant les réglages sans fil. Choisissez WPA3 Personal lorsque tous les clients le prennent en charge, ou le mode de transition WPA3 durant une migration planifiée, en ne revenant à WPA2 AES que pour un appareil ancien documenté. Définissez la longue phrase secrète. Confirmez les trames de gestion protégées là où l'option est proposée. Désactivez le PIN WPS. Renommez le réseau pour éviter les noms par défaut liés au modèle ou à l'adresse qui annoncent le matériel. Consignez les réglages dans le gestionnaire de mots de passe du foyer plutôt que sur un papier collé au routeur.

La vérification suit client par client. Connectez chaque appareil du foyer. Confirmez le mode de sécurité négocié dans les détails du client lorsque celui-ci est affiché. Testez l'accès à Internet. Testez l'accès à une imprimante locale ou à un lecteur multimédia. Connectez un appareil d'invité au réseau invité et confirmez que les appareils du propriétaire restent invisibles comme prévu. Redémarrez le routeur une fois et confirmez que les paramètres persistent. Notez le contact de support et la version du firmware dans la documentation du foyer. La séquence prend quelques minutes et évite la lente dérive vers la sécurité sur post-it partagé.

Les déclencheurs de rotation méritent des critères précis plutôt que des habitudes calendaires arbitraires. Changez la phrase secrète après une divulgation suspectée, le départ d'un membre du foyer qui doit perdre l'accès, la perte d'un appareil contenant le secret enregistré ou toute réinitialisation du routeur aux paramètres d'usine. Le mode Enterprise révoque plutôt des comptes individuels. Les mises à jour de firmware corrigent les failles de la pile sans fil sans modifier les identifiants d'accès. Les sauvegardes de configuration du routeur contiennent des secrets dans de nombreux modèles, leur stockage exige donc le même soin que les mots de passe.

## Comment cela fonctionne en pratique

Auditez la posture d'un routeur domestique depuis un ordinateur portable Windows en lisant les détails sans fil actifs, puis appliquez la séquence de configuration via les pages d'administration du routeur.

```
Audit sans fil Windows
netsh wlan show interfaces
netsh wlan show profiles

Liste de contrôle de configuration du routeur
Micrologiciel à jour
WPA3 Personal ou mode de transition WPA3
Phrase secrète longue et unique enregistrée dans le gestionnaire
Code PIN WPS désactivé
Mot de passe d’administration modifié
Réseau invité activé pour les visiteurs
```

La vue d'interface prouve que l'ordinateur portable s'est connecté avec la sécurité et le débit prévus. La liste des profils expose les réseaux voisins enregistrés qu'une connexion automatique pourrait privilégier lors des déplacements. La liste de contrôle transforme la recherche dans les menus en résultats de politique : firmware à jour, mode personnel moderne, gestion rigoureuse du secret partagé et séparation des invités. Tout point non coché devient une action datée dans les notes du foyer plutôt qu'une vague intention.

| Mode | Identifiant | Idées clés | Usage typique |
| --- | --- | --- | --- |
| WPA | Phrase secrète partagée héritée | Amélioration transitoire sur WEP | À éviter pour les nouvelles installations |
| WPA2 Personal | Phrase secrète partagée PSK | Standard courant AES CCMP | Repli pour appareils anciens |
| WPA3 Personal | Phrase secrète partagée SAE | Résistance hors ligne, forward secrecy | Défaut domestique moderne |
| WPA2 ou WPA3 Enterprise | 802.1X par utilisateur et RADIUS | Révocation et traçabilité individuelles | Écoles et organisations |
| Réseau invité | Phrase secrète distincte | Isolation client hors du LAN principal | Visiteurs et séparation IoT |

### Connecter d’anciens appareils au réseau domestique

Effectuez la modification depuis une connexion locale de confiance et commencez par mettre à jour le micrologiciel du routeur en suivant la procédure prise en charge par le fabricant. Remplacez le mot de passe d’administration d’usine et vérifiez que l’administration à distance est limitée au chemin local prévu. Sélectionnez ensuite le mode sans fil le plus robuste pris en charge par les appareils du foyer. WPA3 Personal utilise SAE et résiste mieux aux tentatives de devinette hors ligne que les anciens modes personnels. Un mode de transition peut prendre en charge un appareil ancien pendant la migration, mais il maintient une limite de compatibilité qui doit avoir un responsable et une échéance.

Choisissez une phrase de passe longue et unique, puis enregistrez-la dans le gestionnaire de mots de passe du foyer. Désactivez le code PIN WPS, qui constitue une voie d’association inutile dans cette configuration. Placez les visiteurs sur le réseau invité et vérifiez que l’isolation des invités fonctionne comme prévu. Un nom de réseau distinct ne prouve pas la séparation ; utilisez les paramètres invités du routeur et testez depuis un appareil invité si les appareils des occupants sont joignables. Maintenez les appareils professionnels et les équipements IoT dans les segments recommandés par le fabricant du routeur et les règles du foyer.

Vérifiez le résultat sur chaque appareil. Lorsque le client l’indique, contrôlez le mode de sécurité de la connexion, confirmez l’accès à Internet et testez les services locaux requis, comme une imprimante depuis le segment approprié. Redémarrez pendant une période planifiée et confirmez que les paramètres sont conservés. Consignez la version du micrologiciel, le mode réseau, les paramètres invités et l’exception accordée à l’ancien appareil. Si celui-ci ne prend pas en charge le mode choisi, remplacez-le ou appliquez un plan de compatibilité limité dans le temps au lieu d’affaiblir indéfiniment tout le réseau. Renouvelez la phrase de passe partagée après sa divulgation ou un changement dans le foyer qui exige de supprimer un accès.

### Vérifier le réseau après la modification du routeur

L’écran du routeur peut afficher un mode sélectionné sans prouver que chaque client a négocié ce mode. Lorsque les détails sont disponibles, vérifiez les informations de connexion de chaque appareil et signalez ceux qui restent en mode de compatibilité. Depuis le réseau invité, testez un appareil invité pour confirmer qu’il ne peut pas joindre les appareils des occupants lorsque l’isolation est prévue. Testez les services requis, comme l’impression, depuis le segment prévu pour les occupants afin qu’une modification de sécurité ne perturbe pas silencieusement les besoins du foyer. Si le routeur ne peut pas assurer l’isolation demandée, consignez cette limite et choisissez une solution de remplacement prise en charge.

Gérez la phrase de passe sans fil partagée comme un identifiant ayant un cycle de vie. Enregistrez-la dans un gestionnaire de mots de passe, partagez-la selon une méthode approuvée par le foyer et renouvelez-la après une divulgation présumée ou un changement de membres qui exige la suppression d’un accès. Dans le mode Personal, le renouvellement concerne tous les clients ; planifiez donc la mise à jour et vérifiez leur reconnexion au lieu de laisser d’anciens appareils utiliser une solution de repli non sécurisée. Le mode Enterprise permet de révoquer séparément l’accès d’une personne, mais il requiert une infrastructure d’identité et une configuration que beaucoup de routeurs domestiques ne fournissent pas. Choisissez une méthode selon les capacités réelles plutôt que de sélectionner dans un menu un mode non pris en charge.

:::predict Un routeur domestique propose WPA3 Personal, WPA2 et un code PIN WPS activé. Les appareils récents du foyer prennent en charge WPA3, mais un ancien appareil doit migrer par étapes. Que doit d’abord configurer le responsable du foyer ?
Utilisez WPA3 Personal là où il est pris en charge, ou le mode de transition WPA3 du routeur pendant la migration planifiée. Définissez une phrase de passe longue et unique, puis désactivez le code PIN WPS. Vérifiez que chaque client se connecte avec le mode prévu et placez les visiteurs sur le réseau invité isolé. Consignez l’exception de l’ancien appareil et retirez le mode de compatibilité dès son remplacement.
:::

:::warning Pièges courants
- Laisser le PIN WPS activé sur un routeur domestique exposé à Internet.
- Partager une seule phrase secrète courte entre invités, locataires et anciens occupants pendant des années.
- Conserver indéfiniment le mode de transition WPA3 sans plan de migration.
- Considérer le mode Enterprise comme un simple réglage de phrase secrète domestique renforcée.
- Coller le mot de passe d'administration sur le routeur au lieu d'utiliser un gestionnaire.
:::

:::exam-lens Points clés de l'examen
- WPA2 Personal utilise un secret partagé PSK avec AES CCMP.
- WPA3 Personal utilise l'échange de clés SAE.
- Le mode Enterprise utilise l'authentification 802.1X par utilisateur.
- Les réseaux invités isolent l'accès des visiteurs.
- L'hygiène du firmware, de la phrase secrète et de l'identifiant d'administration complète les fondamentaux.
:::

## Résumé

- Le choix du mode dépend de la prise en charge des appareils et du modèle d'identifiants.
- Personal convient aux foyers. Enterprise convient aux organisations équipées de RADIUS.
- La rotation suit les événements de divulgation, et non uniquement le calendrier.
- Les détails côté client vérifient le mode négocié après la configuration.
- Segmentez délibérément les invités et les appareils IoT fragiles.
