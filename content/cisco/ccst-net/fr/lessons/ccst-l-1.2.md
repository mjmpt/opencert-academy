---
id: ccst-l-1.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.2
lang: fr
title: Bande passante, débit utile, latence et délai
summary: Distinguer la bande passante du débit utile et expliquer la latence, le délai, la gigue, les tests de vitesse et les résultats Iperf.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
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
Une clinique signale que son test de vitesse Internet affiche 300 Mbit/s en téléchargement, mais le personnel indique que l'application de planification semble lente pendant les périodes de forte activité. Les fichiers finissent par arriver, mais les écrans se figent pendant deux secondes par moments. Le ticket ne contient aucune erreur et aucun avertissement de perte de paquets. Le technicien doit expliquer pourquoi un excellent résultat de test de vitesse peut coexister avec une mauvaise expérience utilisateur. La réponse consiste à séparer la capacité du débit effectivement atteint, et le débit de la réactivité. La bande passante décrit un plafond. Le débit utile (throughput) décrit la vitesse réellement fournie. La latence et le délai décrivent le temps. La gigue (jitter) décrit la variation de ce temps. Un chemin rapide mais instable peut néanmoins paraître défaillant.
:::

## Ce qu'il faut savoir

### La bande passante est une capacité, le débit utile est un résultat

La bande passante (bandwidth) est le débit maximal qu'un lien ou un chemin peut transporter, généralement mesuré en bits par seconde avec des préfixes tels que kbit/s, Mbit/s ou Gbit/s. Un lien Ethernet à 1 Gbit/s possède une bande passante d'un milliard de bits par seconde avant prise en compte des en-têtes et de la contention. Le débit utile (throughput) est la vitesse réellement atteinte pour un transfert spécifique sur un intervalle donné. Le débit utile est toujours inférieur ou égal à la plus petite bande passante le long du chemin, et les en-têtes, les retransmissions, les limites des serveurs, la vitesse des disques et le trafic concurrent le font baisser. Lorsqu'une question donne une vitesse de lien et un taux de transfert observé, le taux observé correspond au débit utile.

Le débit applicatif utile (goodput) est un terme plus strict désignant uniquement les données applicatives utiles, à l'exclusion des en-têtes de protocole et des retransmissions. Les questions de niveau débutant utilisent parfois throughput de manière large, mais la distinction compte lorsqu'un gros transfert remplit un lien rapide alors qu'un administrateur constate un taux utile inférieur. Les en-têtes consomment de la capacité. Les retransmissions TCP consomment de la capacité sans rien livrer de nouveau. Un chemin peut être très occupé tout en offrant un goodput modeste. Nommer précisément la métrique évite de tirer de fausses conclusions à partir d'un voyant de liaison ou d'une vitesse d'interface négociée.

La confusion entre bits et octets provoque des erreurs évitables. Les débits réseau utilisent des bits par seconde. Les tailles de fichiers sur disque utilisent souvent des octets (bytes, notés B en anglais). Un octet équivaut à huit bits. Un lien à 100 Mbit/s ne peut pas transférer un fichier de 100 Mo en une seconde. Il transporte au maximum 12,5 Mo par seconde avant surcharge protocolaire. Les gestionnaires de téléchargement affichant des Mo/s face à un abonnement spécifié en Mbit/s décrivent le même transfert dans des unités différentes. Convertissez toujours avant de comparer un test de vitesse avec le temps de copie d'un fichier.

### Latence, délai, temps d'aller-retour et gigue

La latence est le temps nécessaire aux données pour voyager de la source à la destination. Le terme délai est souvent utilisé comme synonyme dans les supports d'introduction, bien que les ingénieurs décomposent parfois le délai en temps de traitement, de mise en file d'attente, de transmission et de propagation. Le temps d'aller-retour (RTT, Round Trip Time) mesuré par `ping` inclut le trajet de retour : il vaut donc approximativement deux fois le trajet aller plus le traitement aux deux extrémités. Un `ping` vers une passerelle locale revient souvent en moins de quelques millisecondes. Un `ping` à travers un continent peut prendre des dizaines ou des centaines de millisecondes. La voix et le bureau à distance interactif souffrent lorsque la latence augmente, même si le débit utile reste élevé.

La gigue (jitter) est la variation de la latence entre des paquets successifs. Un délai stable de 50 ms peut être plus facile à gérer qu'un délai oscillant entre 5 ms et 120 ms, car les tampons de gigue et la synchronisation conversationnelle attendent une arrivée prévisible. La perte de paquets (packet loss) est une métrique distincte. La lecture audio/vidéo en direct, les appels vocaux et la visioconférence se dégradent d'abord sous l'effet de la gigue et des pertes, tandis qu'un transfert de fichier massif souffre principalement d'un débit réduit et du temps de retransmission. Les questions d'examen évoquant une voix hachée malgré un test de vitesse rapide pointent généralement vers la gigue ou la perte de paquets plutôt que vers la bande passante.

Le délai a également un plancher physique. Les signaux voyagent dans la fibre optique à environ deux tiers de la vitesse de la lumière dans le vide, et les équipements électroniques ajoutent du temps de traitement. Le délai de mise en file d'attente augmente lorsqu'une mémoire tampon de sortie d'un routeur se remplit plus vite que le lien ne la vide. Le phénomène de bufferbloat décrit de grandes files d'attente qui maintiennent un débit utile élevé tandis que la latence explose sous charge. Un test de vitesse exécuté sur un chemin inactif peut afficher une latence faible. Le même test lancé pendant que des téléversements saturent le lien peut afficher une latence bien plus élevée. Les conditions de test comptent autant que les chiffres.

### Les tests de vitesse et Iperf répondent à des questions différentes

Un test de vitesse par navigateur mesure généralement le débit utile vers un serveur de test d'un fournisseur, souvent sur plusieurs connexions TCP parallèles, et indique le téléchargement, le téléversement et une valeur de latence basée sur le ping. Il répond à une question grand public sur le lien d'accès dans des conditions de test précises. Il ne prouve pas qu'un serveur de bureau particulier, un tunnel VPN ou une application fonctionne bien. Les résultats varient selon le serveur de test choisi, l'heure de la journée, la qualité Wi-Fi, les capacités de l'appareil et l'utilisation d'un flux unique ou de plusieurs flux parallèles.

Iperf mesure le débit utile entre deux terminaux dans des conditions contrôlées. Un serveur exécute `iperf3` en mode serveur et un client lance des tests en choisissant la durée, le sens, les flux parallèles et parfois des datagrammes UDP avec un débit cible. Exécuter Iperf sur le LAN permet de déterminer si un transfert lent provient du réseau local ou du chemin Internet. Exécuter Iperf vers une succursale permet de comparer les deux sens séparément. Les tests UDP peuvent signaler directement la gigue et la perte de paquets, ce que les tests TCP masquent par les retransmissions et le contrôle de congestion.

L'interprétation exige de la rigueur. Exécutez le même test depuis le même terminal, vers le même homologue, à une charge similaire, et consignez le nombre de flux et la durée. Un flux TCP unique peut être limité par le temps d'aller-retour et la taille de fenêtre sur un long chemin même s'il reste de la capacité disponible. Plusieurs flux parallèles peuvent remplir le chemin et révéler la capacité plus clairement. Comparez le filaire au Wi-Fi depuis le même client. Comparez les tests LAN aux tests Internet. Ne modifiez qu'une variable à la fois et notez le résultat dans le ticket afin que le technicien suivant puisse le reproduire.

## Comment cela fonctionne en pratique

Vous soupçonnez le lien d'accès de la clinique. Exécutez un test Iperf filaire entre le PC de la clinique et un serveur local, puis répétez vers un homologue d'une succursale.

```
Sur le serveur de test
iperf3 -s

Depuis le PC de la clinique vers le serveur local pendant 10 secondes
iperf3 -c 192.168.10.25 -t 10

Test dans le sens inverse
iperf3 -c 192.168.10.25 -t 10 -R
```

Un résultat proche de 940 Mbit/s vers le serveur local prouve que le chemin LAN filaire peut acheminer du trafic gigabit après déduction de la surcharge normale. Un résultat de 60 Mbit/s vers l'homologue de succursale avec un test inverse proche de 300 Mbit/s indique un chemin asymétrique ou un segment contraint dans une direction. Un test de vitesse dans le navigateur ne peut pas fournir cette preuve directionnelle et spécifique à un pair. Si Iperf sur le LAN est rapide mais que les tests Internet sont lents, escaladez l'incident avec des preuves sur le chemin du fournisseur. Si les deux sont lents depuis un PC mais rapides depuis un autre, examinez ce terminal, son câble, la vitesse négociée sur son interface et le trafic local en arrière-plan.

| Métrique | Ce qu'elle décrit | Unité | Outil typique |
| --- | --- | --- | --- |
| Bande passante | Capacité maximale d'un lien | bit/s | Spécification d'interface |
| Débit utile (throughput) | Taux de transfert atteint | bit/s | Iperf, chronomètre de copie |
| Latence | Temps de trajet aller simple ou aller-retour | ms | Ping |
| Gigue (jitter) | Variation du délai | ms | Iperf UDP, outils voix |
| Perte de paquets | Part des paquets non livrés | pourcentage | Ping, Iperf UDP |

### Analyse guidée d’un ticket : considérer le test de débit comme une mesure parmi d’autres

Le résultat de 300 Mbit/s indique le débit atteint par ce test à cet instant. Il ne montre pas si les requêtes individuelles de l’application de planification ont des temps aller-retour courts ou stables pendant la période de forte activité. Les blocages de deux secondes indiquent que le technicien doit comparer la réactivité et ses variations en reproduisant l’action de l’utilisateur. Notez quand le délai survient, la connexion du client, la destination et si d’autres utilisateurs sont touchés. Un test de latence peut révéler des changements du temps de réponse ; la gigue décrit l’ampleur des variations de délai entre les mesures. Un outil de débit comme Iperf peut mesurer un chemin contrôlé entre des points de terminaison, mais son résultat ne correspond pas à une transaction applicative et ne doit pas être présenté comme tel. Comparez une période calme à la plage chargée signalée, en gardant les mêmes points de terminaison et la même durée de test. Si le débit reste élevé tandis que la latence ou la gigue augmente, les mesures expliquent pourquoi un fichier peut finir par arriver alors que les écrans interactifs se figent. Si les deux mesures semblent normales, mais que la requête de planification reste lente, recueillez les durées mesurées côté application et transmettez le ticket au responsable du service. N’assimilez pas le résultat d’un seul téléchargement à l’expérience de l’utilisateur de bout en bout.

:::predict Le test de débit de la clinique indique 300 Mbit/s, mais les écrans de planification se figent pendant deux secondes aux heures chargées. Quelles mesures faut-il comparer avant d’accuser le manque de bande passante ?
Reproduisez la même transaction applicative pendant une période calme et une période chargée, en consignant la latence et ses variations. Lancez ensuite un test Iperf contrôlé entre des points de terminaison fixes pour vérifier le débit du chemin. Le résultat du téléchargement indique un débit atteint dans un cas donné, pas la réactivité de chaque requête applicative.
:::
```oca-lab
{
  "id": "ccst-12-clinic-throughput-latency",
  "type": "branch",
  "title": "Distinguer le débit de la clinique du délai des interactions",
  "start": "symptom",
  "nodes": {
    "symptom": {
      "prompt": "Le test de débit de la clinique indique 300 Mbit/s, mais les écrans de planification se figent pendant deux secondes à l’heure du déjeuner. Que doit d’abord établir le technicien ?",
      "choices": [
        {
          "label": "Répéter une transaction de planification définie aux heures chargées et calmes, puis consigner le délai de réponse et ses variations.",
          "verdict": "best",
          "outcome": "Le ticket contient des éléments comparables sur le délai réellement subi par les utilisateurs.",
          "explain": "Un téléchargement de test de débit fournit une mesure de débit pour ce test. Reproduire la même transaction applicative à différentes périodes permet d’examiner le symptôme de latence et de gigue.",
          "next": "compare"
        },
        {
          "label": "Considérer le résultat de 300 Mbit/s comme une preuve que l’application et le réseau fonctionnent correctement.",
          "verdict": "avoid",
          "outcome": "Le blocage signalé par l’utilisateur reste inexpliqué malgré la mesure d’un seul transfert volumineux.",
          "explain": "Le débit ne précise pas la rapidité ni la régularité d’exécution d’une requête interactive. Mesurez directement le symptôme."
        }
      ]
    },
    "compare": {
      "prompt": "La transaction applicative est lente à l’heure du déjeuner. Quelle vérification complémentaire peut aider à distinguer le débit du chemin de la réactivité de l’application ?",
      "choices": [
        {
          "label": "Exécuter Iperf entre les mêmes points de terminaison contrôlés et comparer le débit, sans présenter cette mesure comme une durée d’exécution applicative.",
          "verdict": "best",
          "outcome": "L’équipe peut comparer une mesure du débit du chemin avec le délai applicatif consigné séparément.",
          "explain": "Iperf mesure le débit entre des points de terminaison. Distinguer ce résultat de la latence applicative évite de confondre un test de transfert volumineux avec l’expérience de l’utilisateur."
        },
        {
          "label": "Lancer un autre test de téléchargement depuis un autre emplacement et utiliser son débit maximal comme temps de réponse de l’application.",
          "verdict": "avoid",
          "outcome": "Des points de terminaison différents et un transfert volumineux ne permettent pas d’expliquer la durée de la requête de planification.",
          "explain": "Une comparaison utile conserve des points de terminaison et des conditions contrôlés. Le temps de réponse applicatif et le débit sont deux mesures distinctes."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Signaler la vitesse du lien comme vitesse atteinte alors qu'un transfert s'exécute nettement plus lentement.
- Comparer des Mo/s (MB/s) avec des Mbit/s sans appliquer le facteur de conversion par huit.
- Accuser la bande passante pour une voix hachée alors que la gigue et la perte de paquets sont les véritables défauts.
- Se fier à un seul test de vitesse navigateur vers un serveur distant comme preuve concernant une application locale.
- Changer en même temps de serveur de test, de nombre de flux et d'appareil, ce qui rend les résultats incomparables.
:::

:::exam-lens Points clés de l'examen
- La bande passante est la capacité, le débit utile (throughput) est le taux atteint et le goodput ne compte que les données utiles.
- La latence est le temps, la gigue est la variation de ce temps et la perte correspond aux paquets manquants.
- Le temps d'aller-retour (RTT) du `ping` n'est pas la latence aller simple.
- Iperf teste un homologue et un sens choisis, contrairement à un test de vitesse navigateur générique.
- Le nombre de flux parallèles et la durée du test doivent être consignés pour une comparaison équitable.
:::

## Résumé

- La capacité fixe un plafond, le taux atteint se situe en dessous et la réactivité se mesure en temps.
- Convertissez les octets en bits en multipliant par huit avant de comparer des débits.
- La gigue et la perte nuisent à la voix et au travail interactif même lorsque le débit utile semble élevé.
- Iperf permet d'isoler les chemins LAN, succursale et Internet avec des paramètres reproductibles.
- Notez l'homologue testé, le sens, le nombre de flux et la durée dans le ticket.
