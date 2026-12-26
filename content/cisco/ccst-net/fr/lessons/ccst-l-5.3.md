---
id: ccst-l-5.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.3
lang: fr
title: Commandes de diagnostic et interprétation des résultats
summary: Exécuter ping, ipconfig ou ip, tracert ou traceroute et nslookup, et interpréter les résultats en tenant compte de l'influence des pare-feu
  sur ICMP.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
  title: ping (Windows Commands)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - ping
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
  title: tracert (Windows Commands)
  checked: 2026-12-09
  expect:
  - tracert
  - Internet Control Message Protocol (ICMP) Echo Request
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
  title: nslookup (Windows Commands)
  checked: 2026-12-09
  expect:
  - Domain Name System (DNS)
  - nslookup
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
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
Un ticket signale que l'intranet est inaccessible depuis un bureau. Le navigateur affiche une erreur de nom, un collègue assure que le serveur répondait bien au ping la veille, et personne n'a noté quelle adresse avait été testée. Quatre petites commandes mettent fin à la confusion en quelques minutes lorsqu'elles sont exécutées dans l'ordre. `ipconfig` ou `ip` révèle l'adressage local. `ping` teste l'accessibilité par écho en cercles concentriques. `tracert` révèle les sauts routés. `nslookup` interroge directement le DNS. La politique de pare-feu se cache derrière chaque silence, car l'écho ICMP peut être filtré alors que les services réels passent. La rigueur d'interprétation décide si le résultat d'une commande éclaire ou induit en erreur.
:::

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
Séquence de vérification Windows
ipconfig /all
ping 192.168.20.1
ping 192.168.20.25
ping 10.30.5.25
ping biancafiles
nslookup biancafiles
tracert 10.30.5.25

Séquence de vérification d’adresse Linux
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

### Diagnostiquer une panne DNS dans un bureau

Commencez par relever dans le ticket le poste exact, l’adaptateur concerné et le nom demandé. Une commande d’adresse peut indiquer si le poste dispose d’une adresse, d’un préfixe, d’une passerelle par défaut et d’un serveur DNS sur l’interface utilisée. Si plusieurs adaptateurs sont actifs, consignez-les séparément et examinez la sélection de route. Une adresse correcte sur un adaptateur de station d’accueil inutilisé n’explique pas le trafic qui passe par le Wi-Fi ou un VPN. Corriger l’adresse à partir de la sortie du mauvais adaptateur peut créer une deuxième panne.

La réponse de la passerelle précise le diagnostic : l’adressage local et une partie du chemin local fonctionnent. Elle ne montre pas que le résolveur est joignable ni qu’il renvoie l’enregistrement correct. La réponse inattendue de `nslookup` constitue un indice plus direct. Notez l’en-tête du serveur et la réponse, comparez le résolveur configuré à un serveur de référence approuvé, puis examinez les réponses en cache et les substitutions locales. Vider le cache peut servir de test contrôlé, mais ne constitue pas une correction durable si le résolveur continue de renvoyer des données incorrectes. Ne modifiez pas les fichiers hosts ni les paramètres DNS avant d’avoir identifié l’origine de l’écart.

Une fois la résolution de noms corrigée, testez le service réel avec le nom et le port attendus. Une réponse ping ne remplace pas une connexion à l’application, car le trafic echo et le service utilisent des protocoles et des règles différents. Si l’adresse fonctionne mais pas le nom, poursuivez le diagnostic DNS. Si le nom renvoie la bonne adresse mais que l’application échoue toujours, consignez le résultat du service et transmettez le ticket au responsable de la limite suivante. Cette séquence fournit à chaque équipe des éléments concrets au lieu d’une affirmation générale selon laquelle le réseau est en panne.

:::predict Un bureau signale que `files.example.test` ne fonctionne pas dans un navigateur. `ipconfig /all` affiche une adresse et une passerelle, la passerelle répond et `nslookup` auprès du résolveur configuré renvoie une adresse inattendue. Que doit vérifier le technicien ensuite ?
Comparez la réponse du résolveur configuré à celle d’un résolveur faisant autorité approuvé ou d’un résolveur de référence fiable. Consignez le serveur qui a répondu et le résultat exact, puis vérifiez le cache de résolution de l’hôte et les substitutions du fichier hosts avant de modifier les paramètres. Une réponse de la passerelle confirme la joignabilité IP locale, pas l’exactitude des données DNS. Ne testez le service réel qu’une fois le résultat de résolution compris.
:::

```oca-lab
{
  "id": "ccst-net-dns-diagnostic-sequence",
  "type": "branch",
  "title": "Résoudre le problème de nom avant de tester le service",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Le poste du bureau atteint sa passerelle, mais `nslookup` pour `files.example.test` renvoie une adresse inattendue du résolveur configuré. Que doit vérifier le technicien avant de modifier l’hôte ?",
      "choices": [
        {
          "label": "Vider le cache et modifier immédiatement l’adresse sur le poste.",
          "verdict": "avoid",
          "outcome": "La modification peut masquer brièvement le symptôme tout en laissant en place une réponse incorrecte du résolveur.",
          "explain": "Vider le cache est un test contrôlé, pas un diagnostic. Confirmez les éléments concernant le résolveur, le cache et le fichier hosts avant de modifier l’adressage ou les paramètres de nom."
        },
        {
          "label": "Comparez le résolveur configuré à une réponse de référence fiable approuvée, puis examinez le cache local et les substitutions du fichier hosts.",
          "verdict": "best",
          "outcome": "Le technicien peut déterminer si le résultat inattendu vient des données DNS ou d’une substitution locale avant de modifier les paramètres.",
          "explain": "La joignabilité de la passerelle ne prouve pas que le DNS est correct. Consignez le serveur qui a répondu et le résultat, puis comparez l’enregistrement et les couches locales de résolution avant d’appliquer une modification.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Le nom renvoie maintenant l’adresse approuvée, mais le navigateur ne peut toujours pas ouvrir le site. Quel contrôle permet le mieux d’isoler la couche restante ?",
      "choices": [
        {
          "label": "Testez la connexion au service réel avec le nom et le port attendus, puis consignez l’erreur et l’heure.",
          "verdict": "best",
          "outcome": "Le technicien peut transmettre un résultat concernant la couche service après avoir confirmé la résolution du nom.",
          "explain": "Une fois l’adresse approuvée obtenue par résolution, les prochains éléments de preuve doivent tester le chemin de l’application plutôt que répéter la vérification du nom ou de la réponse echo."
        },
        {
          "label": "Répétez ping jusqu’à ce que le serveur renvoie une réponse echo.",
          "verdict": "avoid",
          "outcome": "L’équipe ne sait toujours pas si le service applicatif accepte la connexion requise.",
          "explain": "ICMP echo est distinct du service Web. Testez le service réel avec le nom et le port attendus, puis consignez le résultat de l’application et l’heure."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Faire un ping sur un nom en premier et accuser le DNS alors que l'association n'a jamais fonctionné.
- Considérer un silence ICMP filtré comme la preuve que le serveur est hors service.
- Ignorer quel adaptateur et quelle route par défaut l'hôte a réellement utilisés.
- Lire un seul saut de `tracert` comme toute la vérité du routage.
- Vider les caches en guise de correctif sans interroger directement le serveur.
:::

:::exam-lens Points clés de l'examen
- Les commandes d'adressage établissent la portée avant les tests de joignabilité.
- Le ping en cercles concentriques localise les coupures entre réussites.
- `tracert` révèle les sauts et les points de coupure approximatifs.
- `nslookup` contourne le cache et nomme le serveur qui répond.
- Les pare-feu filtrent ICMP alors que les services peuvent toujours passer.
:::

## Résumé

- L'ordre des commandes prime sur leur nombre dans le diagnostic.
- Les échecs sur un cercle local restent locaux dans leur interprétation.
- Un silence distant nécessite un test réel du service en plus des tests d'écho.
- Les preuves DNS doivent mentionner le serveur et le type d'enregistrement.
- Collez des sorties de commandes bornées dans les tickets.
