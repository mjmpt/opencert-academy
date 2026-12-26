---
id: ccst-l-3.2b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.2
lang: fr
title: Dépannage sans fil par bande, canal et emplacement
summary: Dépanner le Wi-Fi selon la bande, le canal, l'emplacement et les capacités du client, incluant les interférences, l'itinérance et les
  tests comparatifs filaires.
origin: ai-draft
sources:
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
Une aile de clinique signale un Wi-Fi parfait le matin et des débits qui s'effondrent l'après-midi. Les points d'accès ne redémarrent jamais. Les mots de passe ne changent jamais. Les barres de signal semblent identiques aux deux heures. L'emplacement et les interférences expliquent l'histoire : le four à micro-ondes de la salle du personnel s'allume à côté d'une cellule 2,4 GHz, les occupants voisins démarrent du streaming en fin de journée sur des canaux qui se chevauchent, et un ancien lecteur code-barres ramène sa cellule au débit le plus lent pour tous ceux qui partagent le temps d'antenne. Le dépannage sans fil est un travail d'enquête environnementale. La bande, le canal, l'emplacement, l'heure et la diversité des clients forment l'ensemble de preuves qui sépare les pannes radio des pannes applicatives.
:::

## Ce qu'il faut savoir

### Preuves de bande et de canal en premier

Identifiez la bande et le canal utilisés avant de débattre des performances. Sous Windows, `netsh wlan show interfaces` indique le réseau connecté, la bande, le canal, le pourcentage de signal et les débits actuels. Sous Linux, la sortie de `iw dev` avec `link` affiche le signal en dBm, le débit d'émission et les informations de fréquence. Sous macOS, l'ouverture du menu Wi-Fi en maintenant la touche Option révèle le canal et la bande sur les versions prises en charge. Un client bloqué en 2,4 GHz dans un local bi-bande nécessite souvent une vérification de préférence de bande ou de pilotage de bande du point d'accès, car la bande plus lente a remporté l'association depuis une mauvaise position dans la pièce.

La largeur des canaux arbitre entre débit maximal et congestion. Des canaux larges de 40 MHz en 2,4 GHz garantissent des collisions par chevauchement dans les zones denses. La sélection automatique de canal sur les points d'accès peut basculer aux heures de pointe et brouiller la chronologie des incidents. Des plans fixes utilisant les canaux 2,4 GHz sans chevauchement 1, 6 et 11 dans de nombreux domaines réglementaires offrent un comportement prévisible. Les plans à 5 GHz exploitent plus de canaux avec moins de chevauchement voisin et une portée plus courte. La bande des 6 GHz apporte un spectre propre aux clients compatibles à courte portée. Relevez le plan utilisé plutôt que d'admirer un seul test de débit effectué juste à côté du point d'accès.

La puissance du signal en dBm demande du contexte. Des valeurs autour de -50 dBm sont fortes à courte distance. Des valeurs proches de -70 dBm sont exploitables pour de nombreux usages avec adaptation de débit. Des valeurs au-delà de -80 dBm entraînent de faibles débits et des retransmissions. Le plancher de bruit et le rapport signal sur bruit déterminent l'exploitabilité autant que la force brute. Un signal fort sur un canal saturé donne malgré tout un mauvais débit. Les preuves sans fil associent donc le signal à l'utilisation du canal, au nombre de retransmissions et au débit client lorsque les outils les exposent.

### Emplacement, interférences et schémas horaires

Parcourez la géographie de la plainte. Testez le même appareil à côté du point d'accès, au bureau en défaut et à des points intermédiaires. Une panne qui suit l'emplacement met en cause la couverture, les murs ou une interférence locale. Une panne qui suit l'appareil quel que soit l'emplacement met en cause la radio du client, ses pilotes, ses profils ou la gestion d'économie d'énergie. Une panne qui suit l'heure met en cause la congestion, la charge voisine, les cycles d'appareils électroménagers ou des tâches planifiées. Les fours à micro-ondes fuient de l'énergie dans la bande des 2,4 GHz pendant leur fonctionnement. L'audio Bluetooth et d'anciens téléphones sans fil partagent le même voisinage. Les rayonnages métalliques, les miroirs, les aquariums et les murs armés atténuent les signaux selon des schémas spécifiques.

L'itinérance (roaming) complique les récits centrés sur une seule pièce. Les clients modernes passent d'un point d'accès à l'autre à mesure que le paysage radio évolue, en restant parfois accrochés à une cellule qui s'affaiblit au-delà de sa portée utile jusqu'à ce que les conditions forcent une transition. Les clients vocaux subissent des coupures lors de ces basculements. Le pilotage de bande peut orienter les clients compatibles vers les cellules 5 GHz ou 6 GHz. Les réglages de débit minimal et les fonctions d'équité de temps d'antenne (airtime fairness) protègent les cellules contre les clients lointains et lents, au prix d'une couverture en bordure plus stricte. Les notes de ticket doivent indiquer l'emplacement du point d'accès lorsqu'il est connu, la bande du client et si le déplacement a modifié le symptôme.

Les relevés de voisinage ont leur place dans les dossiers chroniques. Les analyses d'occupation des canaux depuis un ordinateur portable montrent les réseaux concurrents et la charge par canal. Des relevés répétés le matin et l'après-midi transforment des anecdotes en horaires précis. Placer les points d'accès près du centre du plafond, à l'écart des gaines métalliques et des coins de pièce, vaut mieux que d'augmenter la puissance en exportant des interférences chez les voisins. Les antennes directionnelles résolvent les formes de couloirs et d'allées d'entrepôt où les cellules omnidirectionnelles gaspillent de l'énergie à travers les murs. La planification radio physique relève de l'aménagement guidé par des preuves réseau.

### Références filaires et vérifications de capacité client

Toute investigation sans fil mérite une référence filaire. Branchez le même appareil en Ethernet lorsque c'est possible et répétez la tâche en échec. Si le test réussit, le chemin sans fil détient la panne. S'il échoue à l'identique, l'application, le serveur, le DNS ou l'authentification prend le relais de l'enquête. Les tests sur point d'accès cellulaire fournissent une seconde référence indépendante pour le personnel mobile. Ces références évitent aux équipes sans fil d'hériter de pannes serveur déguisées en plaintes Wi-Fi, un grand classique du support.

Les capacités du client plafonnent chaque résultat. Une ancienne tablette mono-bande ne peut pas utiliser les canaux 5 GHz, aussi propre que soit le plan. Un appareil doté d'un seul flux spatial négocie des débits inférieurs à ceux d'un pair à trois flux placé juste à côté. Les modes d'économie d'énergie sur les téléphones peuvent retarder le trafic en arrière-plan jusqu'au réveil de l'écran. Des certificats expirés sur un réseau sans fil d'entreprise imitent des pannes de couverture alors que les tentatives d'association échouent à l'authentification. Les vues de profil listant les réseaux enregistrés révèlent des connexions automatiques vers un mauvais réseau après un déplacement. Chaque fait de capacité coûte peu à consigner et cher à redécouvrir par rumeur.

Les critères de clôture reflètent ceux du filaire. Répétez la tâche d'origine à l'emplacement et dans la plage horaire qui posaient problème. Consignez la bande, le canal, le signal, le débit et l'identité du point d'accès dans les notes. Confirmez l'itinérance le long du trajet concerné lorsque le déplacement importe. Documentez les changements de plan de canaux, les réglages de pilotage et les corrections de profil client à côté du ticket. Les environnements sans fil évoluent à mesure que des voisins s'installent et que des appareils changent de place : des preuves datées évitent aux futures équipes de rouvrir des problèmes physiques déjà résolus.

## Comment cela fonctionne en pratique

Auditez l'état sans fil de la tablette de la clinique en défaut dans la salle du personnel, puis répétez la tâche en filaire dans la même salle.

```
Commandes d’audit Windows
netsh wlan show interfaces
netsh wlan show profiles

Commandes d’audit Linux
iw dev wlan0 link
ip address show

Scénario de référence
Tâche Wi-Fi au bureau en panne pendant la pause déjeuner
Tâche filaire au même bureau quelques minutes plus tard
Tâche Wi-Fi près du point d’accès
```

La sortie d'interface indique la bande, le canal, le signal et les débits négociés pour l'association en défaut. L'historique des profils révèle les réseaux candidats que le client pourrait préférer de façon inattendue. Le succès en filaire au même bureau isole les conditions radio de la santé applicative. Le succès juste à côté du point d'accès combiné à l'échec au bureau localise un problème de couverture ou d'interférence. L'horaire de la pause déjeuner associé au 2,4 GHz pointe vers des schémas d'électroménager et de congestion justifiant une revue du plan de canaux. Les preuves d'emplacement, d'heure et de bande convergent désormais vers une seule branche de l'arbre de panne.

| Élément de preuve | Signe favorable | Signe de panne | Action suivante |
| --- | --- | --- | --- |
| Bande et canal | Canal 5 GHz propre utilisé | Chevauchement saturé en 2,4 GHz | Planifier les canaux ou piloter la bande |
| Signal et débit | Signal fort au débit attendu | Signal faible à bas débit | Revoir le placement ou l'itinérance |
| Schéma spatial | Fonctionne à plusieurs bureaux | Échoue à un seul bureau | Interférence locale ou masque physique |
| Schéma horaire | Stable au fil des heures | S'effondre à l'heure du déjeuner | Congestion ou cycle d'appareil |
| Référence filaire | Même tâche réussie en filaire | Même tâche échoue en filaire | Quitter le sans-fil, tester le service |

:::predict Constat : le Wi-Fi de la clinique s’effondre à l’heure du déjeuner à un bureau, la tablette indique 2.4 GHz et la même tâche réussit sur Ethernet à ce bureau. Quels éléments le technicien doit-il recueillir lors de sa prochaine visite ?
Relevez la bande, le canal, le signal et le débit négocié du client, l’identité du point d’accès si elle est disponible, ainsi que l’emplacement précis du bureau et l’heure. Répétez la même tâche au bureau et près du point d’accès pendant la pause déjeuner. La réussite sur le réseau filaire isole le service du chemin sans fil, tandis que les tendances liées à l’emplacement et à l’heure peuvent distinguer une couverture faible d’une congestion locale ou d’interférences. Gardez les mesures ensemble avant de modifier le plan de canaux.
:::
```oca-lab
{
  "id": "ccst-32b-wireless-evidence-v1",
  "type": "branch",
  "title": "Comparer le chemin sans fil de la clinique",
  "start": "baseline",
  "nodes": {
    "baseline": {
      "prompt": "Une tablette de la clinique échoue à la même tâche en Wi-Fi à l’heure du déjeuner, mais réussit en Ethernet au bureau. Quelle première conclusion le technicien doit-il tirer ?",
      "choices": [
        {
          "label": "Le serveur d’applications est confirmé comme cause.",
          "verdict": "avoid",
          "outcome": "Les éléments recueillis écartent plutôt une panne générale du service.",
          "explain": "La même tâche réussit sur la connexion filaire."
        },
        {
          "label": "Le chemin sans fil est la principale piste de panne ; consigner les éléments radio et l’emplacement.",
          "verdict": "best",
          "outcome": "Les prochaines vérifications portent sur le chemin d’accès concerné.",
          "explain": "Le résultat filaire montre que la tâche peut réussir à ce moment-là.",
          "next": "measure"
        }
      ]
    },
    "measure": {
      "prompt": "La tablette utilise la bande 2.4 GHz à un bureau et le défaut survient à l’heure du déjeuner. Quelle comparaison apporterait le plus d’éléments utiles ?",
      "choices": [
        {
          "label": "Consigner la bande, le canal, le signal, le débit, l’emplacement et l’heure, puis répéter la mesure à proximité.",
          "verdict": "best",
          "outcome": "Les notes permettront de distinguer les effets de l’emplacement des tendances horaires.",
          "explain": "Une comparaison contrôlée donne du contexte aux mesures radio."
        },
        {
          "label": "Changer immédiatement de canal et se fier au nombre de plaintes suivantes.",
          "verdict": "avoid",
          "outcome": "La cause et l’effet restent indéterminés.",
          "explain": "Sans mesure de référence consignée, une modification ne permet pas d’expliquer la tendance."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Juger le Wi-Fi uniquement d'après les barres de signal.
- Tester uniquement à côté du point d'accès et déclarer la cellule saine.
- Ignorer les limites de bande des clients et les capacités mono-flux.
- Changer les canaux tous les jours sans preuves datées.
- Accuser les applications avant de disposer d'une référence filaire.
:::

:::exam-lens Points clés de l'examen
- La bande, le canal, le signal, le débit, l'emplacement et l'heure forment les preuves sans fil.
- Le 2,4 GHz offre la portée mais reste exposé au chevauchement et aux interférences.
- Les bandes 5 GHz et 6 GHz offrent la capacité à plus courte portée.
- Les clients changent de borne ou restent accrochés d'une manière qui façonne les symptômes.
- Les références filaires isolent les pannes radio de façon décisive.
:::

## Résumé

- Parcourez la géographie et les horaires lors des interventions sans fil.
- Les canaux voisins chargés expliquent les schémas horaires.
- La vérification des capacités fixe les attentes réalistes par appareil.
- La clôture répète la tâche au lieu et à l'heure de la panne.
- Les relevés datés protègent les investigations futures.
