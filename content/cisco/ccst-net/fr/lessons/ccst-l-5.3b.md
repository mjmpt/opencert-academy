---
id: ccst-l-5.3b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-5.3
lang: fr
title: Lire les sorties ping et traceroute comme des preuves
summary: Interpréter les statistiques ping, les valeurs de durée de vie (TTL), les astérisques traceroute et le comportement des sauts pour localiser
  les pannes et distinguer le filtrage d'une défaillance.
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
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
- url: https://www.rfc-editor.org/rfc/rfc792.txt
  title: Internet Control Message Protocol (RFC 792)
  checked: 2026-12-09
  expect:
  - Internet Control Message Protocol
  - Echo Request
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
Deux techniciens examinent le même `traceroute`. L'un déclare le troisième saut hors service parce que des astérisques le suivent. L'autre ouvre avec succès l'application de destination une heure plus tard. Les deux sont sûrs d'eux. La lecture des sorties tranche le débat : les sondes `traceroute` ont expiré sur des routeurs intermédiaires susceptibles d'ignorer les messages de diagnostic tout en acheminant le trafic réel plus loin. Les statistiques `ping` donnent la même leçon sous l'angle opposé. Les temps aller-retour, les pourcentages de perte et les valeurs de durée de vie (TTL) forment des phrases probantes. La crédibilité diagnostique au niveau débutant vient de la lecture précise de ces phrases plutôt que d'une réaction à une seule ligne spectaculaire.
:::

## Ce qu'il faut savoir

### Anatomie d'une sortie ping

Sous Windows, chaque ligne de réponse indique les octets, le temps et le TTL. Les octets représentent la taille de la charge utile d'écho, 32 octets par défaut. Le temps est la durée aller-retour en millisecondes, les réponses locales inférieures à la milliseconde étant parfois affichées comme inférieures à 1 ms. Le TTL est la valeur restante du compteur de sauts transportée dans le paquet de réponse. Une valeur TTL proche de 255 suggère une source sur le même sous-réseau ou très proche après peu de décréments. Une valeur TTL proche de 64 suggère un hôte dont la valeur initiale est 64 et qui a traversé plusieurs routeurs. Les valeurs initiales de TTL se regroupent couramment autour de 64, 128 et 255 selon les traditions des systèmes d'exploitation, si bien que le TTL de réponse donne un indice sur la distance et la famille du pair sans prouver l'un ni l'autre.

La sortie `ping` sous Linux ajoute des numéros de séquence par réponse, des identifiants de séquence ICMP et des statistiques finales couvrant les paquets transmis, reçus, le pourcentage de perte et les valeurs minimum, moyenne, maximum et d'écart-type (variance de gigue) dans les versions modernes d'iputils. Des réponses dupliquées peuvent apparaître lors d'anomalies sur des médias partagés lorsque les numéros de séquence se répètent. Les messages d'expiration de TTL dans les sorties de chemin révèlent des boucles de routage lorsque les mêmes sauts se répètent en cycle. Des comptages bornés avec l'option de nombre de requêtes gardent les extraits de tickets courts et comparables d'une exécution à l'autre.

Le pourcentage de perte exige une rigueur d'échantillonnage. Une perte de 100 % sur quatre sondes sous une politique de filtrage est une preuve faible. Une perte intermittente de 25 % sur cent sondes lors d'une plainte concernant la voix est une preuve forte. Consignez le nombre de sondes, la taille de charge utile, l'intervalle, la cible et la fenêtre temporelle à côté de chaque statistique. De grandes charges utiles testent la fragmentation et la gestion de la MTU du chemin, ce que les valeurs par défaut réduites n'atteignent jamais. Les tests `ping` avec tailles variables relèvent de recherches de MTU pilotées par un ingénieur plutôt que des routines de premier niveau.

### Mécanisme de traceroute et astérisques

`traceroute` envoie des sondes avec des valeurs croissantes de TTL ou de limite de sauts. Le premier routeur décrémente le TTL à zéro, rejette la sonde et renvoie un message ICMP Time Exceeded portant son adresse. `tracert` sous Windows envoie par défaut des sondes de type ICMP Echo. `traceroute` sous Linux utilise par défaut des sondes UDP vers des ports élevés et accepte les modes ICMP Echo par option. Chaque passe enregistre jusqu'à trois temps de sonde par saut. La destination répond par un Echo Reply ou un Port Unreachable selon le type de sonde, mettant fin au tracé. Les adresses des sauts sont des interfaces de routeur qui ont choisi de répondre, souvent l'interface entrante tournée vers la source de la sonde.

Les astérisques signifient qu'aucune réponse n'est arrivée dans le délai imparti pour cette passe de sonde. Les causes incluent un filtrage ou une limitation de débit ICMP sur un routeur, des chemins de retour asymétriques dont les réponses se perdent ailleurs, des tunnels masquant les sauts internes, l'anycast et l'équilibrage de charge répartissant les sondes sur des chemins parallèles, ainsi qu'une réelle panne d'acheminement. Des astérisques sur des sauts intermédiaires suivis de sauts répondants au-delà prouvent que l'acheminement continue au-delà du saut silencieux pour ces sondes. Un silence commençant à un saut et persistant jusqu'à la fin localise une coupure près de cette frontière, sous réserve d'un filtrage côté destination pouvant imiter ce motif.

Les cœurs MPLS et d'opérateurs masquent souvent les sauts internes parce que les routeurs du cœur acheminent le trafic commuté par labels sans exposer de comportement ICMP saut par saut aux sondes clients. Le tracé saute alors de la périphérie client à la périphérie distante en une seule étape apparente. Les chemins parallèles à équilibrage de charge peuvent entrelacer différentes adresses au même numéro de saut entre les passes de sonde. Les techniques de type Paris traceroute maintiennent constants les identifiants de flux afin de garder les sondes sur un seul chemin. L'interprétation au niveau débutant note la variabilité du chemin au lieu de se fier à un seul tracé mélangé.

### Localiser les pannes et respecter les filtres

Combinez les cercles de ping avec les tracés. Un échec du ping vers la passerelle associé à un tracé qui s'arrête au saut 1 met en cause l'accès local. Un échec du ping distant avec un tracé répondant jusqu'à un saut de périphérie opérateur met en cause le chemin au-delà de cette périphérie ou un filtrage côté distant. Une destination qui répond au tracé alors que le ping par nom échoue met en cause le DNS après réussite du routage. Une panne applicative alors que le tracé s'achève complètement met en cause les ports, les services, les certificats ou l'identité, une fois la joignabilité IP prouvée pour l'écho et les messages de saut. Chaque combinaison restreint la liste des responsables à des frontières d'équipements nommées.

La doctrine des pare-feu impose de la prudence. L'écho ICMP reçoit souvent une priorité basse ou une règle de rejet aux frontières parce que les scans en abusent. Les messages Time Exceeded peuvent être limités en débit pour protéger les plans de contrôle. Un tracé traversant un cœur silencieux vers une destination qui répond est un comportement normal sur Internet. À l'inverse, un tracé parfait vers un hôte dont le port applicatif est fermé prouve le routage alors que le service reste en panne. Le succès de la couche écho et le succès de l'application sont deux affirmations distinctes exigeant des tests distincts, idéalement une vraie connexion vers le vrai port.

La rédaction du ticket doit citer les preuves en phrases claires. Le tracé a atteint la périphérie opérateur au saut 6, puis silence jusqu'au délai dépassé. Les réponses d'écho de la passerelle ont affiché une moyenne de 2 ms sans perte sur 50 sondes. Le nom de destination s'est résolu vers l'adresse attendue depuis le résolveur du bureau. Le port applicatif est resté sans réponse depuis deux hôtes de test. De telles phrases permettent à l'ingénieur suivant d'agir sans refaire le travail de la matinée. Les affirmations spectaculaires en une ligne font perdre des déplacements. Les résumés mesurés inspirent confiance entre équipes.

## Comment cela fonctionne en pratique

Exécutez des cercles de ping bornés et un tracé Windows vers un serveur distant. Lisez ligne par ligne les indices TTL et le comportement des sauts.

```
Tests limités sous Windows
ping -n 20 192.168.20.1
ping -n 20 10.30.5.25
tracert -d 10.30.5.25

Tests limités sous Linux
ping -c 20 192.168.20.1
traceroute 10.30.5.25
```

Des échantillons de vingt sondes donnent un contexte de perte que quatre sondes ne peuvent offrir. Des valeurs TTL de passerelle proches de la famille initiale suggèrent une origine locale. Les réponses distantes arrivent avec des valeurs TTL décrémentées, ce qui prouve des chemins de retour routés. Les sauts du tracé listent les routeurs répondants jusqu'à la destination ou une frontière silencieuse. Des astérisques avant une destination qui répond sont consignés comme un comportement de saut filtré plutôt que comme une panne. La phrase du ticket mentionne le dernier saut répondant, la taille des échantillons et le test applicatif qui suit.

| Élément de sortie | Ce qu'il prouve | Ce qu'il ne prouve pas | Formulation sûre dans le ticket |
| --- | --- | --- | --- |
| Valeur TTL de réponse | Retour routé avec sauts restants | Famille exacte d'équipement seule | TTL 117 en réponse suggère un retour routé |
| Pourcentage de perte | Taux d'échec d'écho dans l'échantillon | Taux d'échec de l'application | 20 sondes, 0 réponse dans la fenêtre horaire |
| Saut en astérisques puis réponses | Silence diagnostique sur ce saut | Arrêt d'acheminement sur ce saut | Saut silencieux, chemin poursuivi au-delà |
| Silence du tracé jusqu'à la fin | Coupure ou filtrage au-delà du dernier saut | Identité d'un unique routeur fautif | Dernier saut répondant numéro 6 |
| Achèvement complet du tracé | Le chemin IP vers la destination existe | Port du service ouvert | Routage prouvé, test de service distinct |

### Interpréter le silence d’un saut intermédiaire

Les astérisques signalent l’absence de réponse aux sondes. Ils ne démontrent pas directement que le routeur a cessé de transférer le trafic des clients. Lorsqu’un saut ultérieur répond, ces sondes ont franchi le point silencieux et atteint cet autre équipement. Il n’est donc pas justifié de conclure que le saut est hors service. La réponse peut revenir par un autre chemin, et un fournisseur peut également supprimer les messages de diagnostic tout en transférant le trafic normal. La trace exacte renseigne sur les sondes et leurs réponses, pas sur l’itinéraire complet de chaque paquet.

Comparez le résultat à une trace de durée limitée provenant d’un emplacement réputé fiable ou d’un moment ultérieur, si le ticket fait état d’une modification. Indiquez clairement la cible, le mode de sonde et la fenêtre horaire. Si la destination répond et que le service réel fonctionne, les astérisques intermédiaires peuvent correspondre à un comportement normal des règles. Si la destination et le service échouent tous deux après une limite constante, transmettez au responsable de ce chemin les sources, destinations, protocoles et horaires concernés. N’attribuez pas la cause à un routeur précis, sauf si des journaux ou un test contrôlé étayent cette conclusion.

Les statistiques ping doivent aussi être accompagnées du contexte de l’échantillon. Quatre sondes dont une expire donnent une indication approximative ; elles ne démontrent pas une perte persistante. Pour un problème signalé sur une session vocale ou interactive, effectuez un test de durée limitée sur une période utile et consignez le nombre de paquets, la cible, l’heure et la perte. Distinguez les observations sur la joignabilité echo, le comportement des sondes de route et la disponibilité de l’application. Le technicien suivant pourra ainsi tester la couche qui reste incertaine au lieu de répéter une trace spectaculaire mais ambiguë.

:::predict Une trace du bureau montre des réponses jusqu’au saut 4, trois astérisques au saut 5, puis une réponse au saut 6. Les utilisateurs peuvent toujours ouvrir le service de destination. Qu’établit la trace ?
Elle établit que les sondes ont atteint un saut qui répond au-delà du saut silencieux. Le saut 5 n’est donc pas démontré comme étant à l’origine d’une panne de transfert. Le routeur peut filtrer ou limiter les réponses « time-exceeded », ou les sondes peuvent emprunter des chemins différents. Consignez la séquence des sauts et vérifiez séparément le service réel avant d’attribuer une panne.
:::

:::warning Pièges courants
- Déclarer mort un saut intermédiaire en astérisques alors que les sauts suivants répondent.
- Citer une perte sur trois sondes comme un taux de panne mesuré.
- Traiter le TTL de réponse comme un compteur exact de sauts sans connaître la valeur initiale.
- Affirmer la bonne santé d'une application à partir du seul succès de l'écho.
- Accuser un seul routeur d'opérateur pour un silence final sans tests depuis le côté distant.
:::

:::exam-lens Points clés de l'examen
- Les réponses `ping` portent la taille, le temps et le TTL par écho.
- Les statistiques exigent un contexte de nombre de sondes et de fenêtre temporelle.
- `traceroute` incrémente le TTL pour exposer les sauts.
- Les astérisques signifient des sondes sans réponse, et non une panne prouvée.
- Les cœurs MPLS et les filtres masquent légitimement les réponses de diagnostic.
:::

## Résumé

- Combinez cercles de ping, tracés et tests de service en une seule démonstration.
- Le dernier saut répondant constitue l'unité de localisation.
- La preuve par écho et la preuve applicative restent distinctes.
- La taille d'échantillon transforme des impressions en taux mesurés.
- Les phrases probantes remplacent les affirmations spectaculaires.
