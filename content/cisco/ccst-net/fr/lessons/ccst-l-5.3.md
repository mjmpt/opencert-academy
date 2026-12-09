---
id: ccst-l-5.3
exam: ccst-net
lang: fr
title: "Commandes de diagnostic et interprétation des résultats"
summary: "Exécuter ping, ipconfig ou ip, tracert ou traceroute et nslookup, et interpréter les résultats en tenant compte de l'influence des pare-feu sur ICMP."
---

## Scénario

Un ticket signale que l'intranet est inaccessible depuis un bureau. Le navigateur affiche une erreur de nom, un collègue assure que le serveur répondait bien au ping la veille, et personne n'a noté quelle adresse avait été testée. Quatre petites commandes mettent fin à la confusion en quelques minutes lorsqu'elles sont exécutées dans l'ordre. `ipconfig` ou `ip` révèle l'adressage local. `ping` teste l'accessibilité par écho en cercles concentriques. `tracert` révèle les sauts routés. `nslookup` interroge directement le DNS. La politique de pare-feu se cache derrière chaque silence, car l'écho ICMP peut être filtré alors que les services réels passent. La rigueur d'interprétation décide si le résultat d'une commande éclaire ou induit en erreur.

## Ce qu'il faut savoir

### Commandes d'adressage en premier : ipconfig et ip

Sous Windows, `ipconfig` sans commutateur affiche les adresses IPv4 et IPv6, les masques de sous-réseau et les passerelles par défaut de chaque adaptateur. `ipconfig /all` ajoute l'état DHCP, l'acquisition et l'expiration du bail, les serveurs DNS, l'adresse MAC et les détails du suffixe propre à la connexion. Sous Linux, `ip address show` liste les interfaces avec l'état du lien, les adresses, les longueurs de préfixe et les indicateurs. `ip route show` révèle les routes connectées et la route par défaut avec sa passerelle et sa métrique. Les vues `route` et `ifconfig` du Terminal macOS reflètent les mêmes informations. Les preuves d'adressage doivent précéder toute hypothèse d'accessibilité, car la plupart des cercles de la séquence de test en dépendent.

Lisez attentivement les mentions d'état de liaison. Un état d'interface `down` ou `dormant` invalide tout test supérieur sur cet adaptateur. Un indicateur `DOWN` sur Linux suggère une défaillance du câble ou de l'association radio. Le libellé `Media disconnected` sous Windows porte exactement la même signification. Une adresse en `169.254` prouve une association sans obtention DHCP. Les avertissements d'adresse dupliquée dans les journaux d'événements expliquent les adresses qui disparaissent selon les règles de conflit. Corrigez les faits locaux de l'adaptateur avant d'imputer la panne aux serveurs ou aux opérateurs.

Les adaptateurs multiples multiplient les pièges. Un ordinateur portable disposant du Wi-Fi, de l'Ethernet, de l'Ethernet d'une station d'accueil et d'adaptateurs virtuels VPN détient plusieurs adresses et parfois plusieurs routes par défaut avec des métriques différentes. Le trafic suit la route ayant la meilleure métrique, qui peut emprunter le VPN de manière inattendue. Consigner les données par adaptateur et les routes actives évite de raisonner à partir de la sortie de la mauvaise interface. La session de commande appartient mot pour mot au ticket lorsque la panne est subtile.

### Commandes d'écho et de chemin : ping et tracert

`ping` envoie des requêtes d'écho ICMP et rapporte les réponses, le temps en millisecondes, les valeurs de durée de vie (TTL) et les statistiques de perte. Windows `ping` envoie par défaut quatre requêtes avec une charge utile de 32 octets. Linux `ping` s'exécute jusqu'à interruption manuelle sauf si un compteur le limite, et la forme `-c` apparaît dans les exemples de tickets car une sortie bornée se colle proprement. Testez en cercles concentriques : d'abord la passerelle, puis un hôte du même sous-réseau, ensuite une adresse distante en chiffres, puis un hôte distant par son nom. Chaque réussite valide une portée plus large. Chaque échec localise la coupure sur le segment situé entre la dernière réussite et le premier échec.

`tracert` sous Windows et `traceroute` sous Linux découvrent les sauts routés en envoyant des sondes avec des valeurs TTL croissantes. Chaque routeur qui fait expirer une sonde renvoie un message ICMP Time Exceeded révélant son adresse. Les astérisques signifient qu'aucune réponse n'est arrivée avant l'expiration du délai, ce qui peut traduire un filtrage, une limitation de débit, des chemins de retour asymétriques ou une perte réelle. Le dernier saut répondant avant le silence marque l'emplacement approximatif de la coupure. Les routes peuvent différer selon le sens, si bien qu'un `traceroute` depuis le côté distant raconte souvent une histoire plus claire. Les cœurs de réseau MPLS des opérateurs peuvent masquer entièrement les sauts.

L'influence des pare-feu affecte ces deux outils. De nombreux pare-feu suppriment ou limitent les messages ICMP Echo et Time Exceeded tout en autorisant les services TCP. Un ping muet alors qu'une page HTTPS fonctionne indique généralement un filtrage des échos, et non une coupure du réseau. À l'inverse, un ping parfait accompagné d'une application en panne pointe vers un problème de port, de service, de DNS, de certificat ou d'authentification au-dessus de la couche écho. Le ping prouve le traitement ICMP ainsi que la joignabilité IP pour ce protocole. Il ne prouve jamais à lui seul la bonne santé d'une application.

### Interrogation des noms : nslookup et logique de résolution

`nslookup` interroge directement un serveur DNS et indique le serveur qui répond ainsi que les enregistrements renvoyés. Il contourne le comportement du cache local du résolveur, ce qui le rend décisif lorsque les caches mentent. Demandez des enregistrements `A` pour IPv4, `AAAA` pour IPv6, `MX` pour le routage de messagerie et les requêtes inverses de type `PTR` disponibles dans chaque implémentation. Comparez le serveur DNS utilisé par défaut par `nslookup` avec le serveur configuré dans la sortie de `ipconfig /all`. Une réponse provenant d'un résolveur erroné ou obsolète explique les échecs du navigateur alors que les requêtes directes vers le bon serveur réussissent.

Les caches du résolveur du système d'exploitation ajoutent une seconde couche. Windows `ipconfig /displaydns` montre les réponses mises en cache avec leurs valeurs TTL. Vider le cache est un test, jamais un remède permanent, car des données faisant autorité erronées reviennent dès la requête suivante. Les fichiers `hosts` outrepassent le DNS sur chaque plateforme et restent une source fréquente d'erreurs héritées ou de mauvaises surprises. Les règles de suffixe de recherche peuvent réécrire de manière inattendue des noms courts en noms pleinement qualifiés. Chaque couche se teste en interrogeant directement la couche suivante.

Les types d'enregistrements ciblent les symptômes. L'échec répété de résolution pour un seul hôte alors que les autres noms se résolvent pointe vers cet enregistrement ou les données de sa zone. L'échec de tous les noms pointe vers la configuration du résolveur, la joignabilité DNS locale ou le chemin réseau vers le résolveur. Des réponses d'adresse incorrectes pointent vers des problèmes de cache, des modifications du fichier `hosts` ou des erreurs de données sur le serveur. Le ticket doit coller la session `nslookup` exacte, y compris l'en-tête du serveur. L'analyse ultérieure dépend du fait de savoir quel serveur a répondu.

## Comment cela fonctionne en pratique

Exécutez la séquence en cercles concentriques depuis un poste Windows vers un serveur de succursale, puis répétez la vue d'adressage sous Linux à titre de comparaison.

```
Windows ring sequence
ipconfig /all
ping 192.168.20.1
ping 192.168.20.25
ping 10.30.5.25
ping biancafiles
nslookup biancafiles
tracert 10.30.5.25

Linux address ring
ip address show
ping -c 4 192.168.20.1
```

Les cercles réussissent vers l'extérieur jusqu'à ce qu'une frontière échoue. La vue d'adressage valide l'adressage local. Les réponses de la passerelle et du même sous-réseau valident la remise locale. Le silence d'une adresse distante combiné à un `tracert` s'arrêtant à un saut identifié localise le routage. Un échec de nom après réussite de l'adresse isole le DNS, confirmé par l'en-tête serveur de `nslookup`. Le filtrage d'écho par pare-feu reste l'autre explication possible d'un silence distant, donc le test final consiste en une connexion réelle au service par adresse ou par nom dans le navigateur. L'ordre des commandes transforme quatre outils en un arbre de décision unique.

| Commande | Couche ou service testé | Réussite décisive | Erreur d'interprétation classique |
| --- | --- | --- | --- |
| ipconfig ou ip address | Attribution d'adresse | Adresse, masque et passerelle cohérents | Accepter 169.254 comme normal |
| ping passerelle | Lien local et premier saut | Réponses en millisecondes | Prendre le succès local pour une preuve Internet |
| ping par adresse | Joignabilité IP | Réponses de bout en bout | Confondre écho filtré et panne |
| tracert | Sauts du chemin routé | Liste des sauts jusqu'à la destination | Prendre des astérisques pour un routeur mort |
| nslookup | Données du serveur DNS | Réponse avec en-tête serveur | Supposer que le cache reflète le serveur |

## Pièges courants

- Faire un ping sur un nom en premier et accuser le DNS alors que l'association n'a jamais fonctionné.
- Considérer un silence ICMP filtré comme la preuve que le serveur est hors service.
- Ignorer quel adaptateur et quelle route par défaut l'hôte a réellement utilisés.
- Lire un seul saut de `tracert` comme toute la vérité du routage.
- Vider les caches en guise de correctif sans interroger directement le serveur.

## Points clés de l'examen

- Les commandes d'adressage établissent la portée avant les tests de joignabilité.
- Le ping en cercles concentriques localise les coupures entre réussites.
- `tracert` révèle les sauts et les points de coupure approximatifs.
- `nslookup` contourne le cache et nomme le serveur qui répond.
- Les pare-feu filtrent ICMP alors que les services peuvent toujours passer.

## Résumé

- L'ordre des commandes prime sur leur nombre dans le diagnostic.
- Les échecs sur un cercle local restent locaux dans leur interprétation.
- Un silence distant nécessite un test réel du service en plus des tests d'écho.
- Les preuves DNS doivent mentionner le serveur et le type d'enregistrement.
- Collez des sorties de commandes bornées dans les tickets.
