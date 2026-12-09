---
id: ccst-l-6.3
exam: ccst-net
lang: fr
title: "Sécurité sans fil sur un routeur domestique"
summary: "Configurer la sécurité sans fil de base sur un routeur domestique en comparant WPA, WPA2 et WPA3 dans les modes Personal et Enterprise."
---

## Scénario

Une famille installe un nouveau routeur, conserve le nom de réseau d'usine et partage un seul mot de passe court inscrit sur l'autocollant depuis des années. Les voisins voient le réseau à chaque scan. Une tablette d'invité et un ordinateur portable professionnel se disputent le même identifiant. Les écrans d'un routeur domestique paraissent simples pour le grand public, mais chaque choix porte un poids protocolaire : faiblesses de l'ancien WPA, secrets partagés de WPA2 Personal, Simultaneous Authentication of Equals de WPA3 Personal et variantes Enterprise adossées à des serveurs d'authentification. Des réglages de base effectués méthodiquement mettent fin à la plupart des incidents Wi-Fi domestiques avant même qu'ils ne surviennent, de la friction du partage de mot de passe à l'intrus sur le LAN.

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
Windows wireless audit
netsh wlan show interfaces
netsh wlan show profiles

Router setup checklist
Firmware current
WPA3 Personal or WPA3 transition mode
Long unique passphrase recorded in manager
WPS PIN disabled
Administration password changed
Guest network enabled for visitors
```

La vue d'interface prouve que l'ordinateur portable s'est connecté avec la sécurité et le débit prévus. La liste des profils expose les réseaux voisins enregistrés qu'une connexion automatique pourrait privilégier lors des déplacements. La liste de contrôle transforme la recherche dans les menus en résultats de politique : firmware à jour, mode personnel moderne, gestion rigoureuse du secret partagé et séparation des invités. Tout point non coché devient une action datée dans les notes du foyer plutôt qu'une vague intention.

| Mode | Identifiant | Idées clés | Usage typique |
| --- | --- | --- | --- |
| WPA | Phrase secrète partagée héritée | Amélioration transitoire sur WEP | À éviter pour les nouvelles installations |
| WPA2 Personal | Phrase secrète partagée PSK | Standard courant AES CCMP | Repli pour appareils anciens |
| WPA3 Personal | Phrase secrète partagée SAE | Résistance hors ligne, forward secrecy | Défaut domestique moderne |
| WPA2 ou WPA3 Enterprise | 802.1X par utilisateur et RADIUS | Révocation et traçabilité individuelles | Écoles et organisations |
| Réseau invité | Phrase secrète distincte | Isolation client hors du LAN principal | Visiteurs et séparation IoT |

## Pièges courants

- Laisser le PIN WPS activé sur un routeur domestique exposé à Internet.
- Partager une seule phrase secrète courte entre invités, locataires et anciens occupants pendant des années.
- Conserver indéfiniment le mode de transition WPA3 sans plan de migration.
- Considérer le mode Enterprise comme un simple réglage de phrase secrète domestique renforcée.
- Coller le mot de passe d'administration sur le routeur au lieu d'utiliser un gestionnaire.

## Points clés de l'examen

- WPA2 Personal utilise un secret partagé PSK avec AES CCMP.
- WPA3 Personal utilise l'échange de clés SAE.
- Le mode Enterprise utilise l'authentification 802.1X par utilisateur.
- Les réseaux invités isolent l'accès des visiteurs.
- L'hygiène du firmware, de la phrase secrète et de l'identifiant d'administration complète les fondamentaux.

## Résumé

- Le choix du mode dépend de la prise en charge des appareils et du modèle d'identifiants.
- Personal convient aux foyers. Enterprise convient aux organisations équipées de RADIUS.
- La rotation suit les événements de divulgation, et non uniquement le calendrier.
- Les détails côté client vérifient le mode négocié après la configuration.
- Segmentez délibérément les invités et les appareils IoT fragiles.
