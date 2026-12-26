---
id: ccst-l-3.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.1
lang: fr
title: Câbles et connecteurs LAN
summary: Identifier la fibre optique, le câble à paires torsadées en cuivre et le câble coaxial ainsi que les connecteurs RJ-45, RJ-11 et les
  types courants de connecteurs fibre utilisés dans les réseaux locaux.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Le réaménagement d'une salle de classe laisse un carton de cordons mélangés sur le bureau. Certaines extrémités s'enclenchent dans les ports d'ordinateurs portables dotés de huit contacts à ressort. Des fiches plus fines ne s'insèrent que dans les anciennes prises téléphoniques murales. De gros câbles munis de colliers à baïonnette côtoient des jarretières fibre jaunes terminées par de petits connecteurs carrés. Les étudiants doivent trier à vue le cuivre Ethernet, le câblage téléphonique, le câblage coaxial de télévision et la fibre optique avant de commencer tout dépannage. L'identification des câbles est une compétence physique essentielle. Un mauvais cordon dans la bonne main provoque des pannes qui ressemblent exactement à des défaillances réseau, de la perte de liaison au trafic unidirectionnel.
:::

## Ce qu'il faut savoir

### Paire torsadée en cuivre et RJ-45

La paire torsadée non blindée (UTP) domine l'Ethernet de bureau. Quatre paires torsadées transportent des signaux différentiels qui annulent les interférences. Les catégories telles que Cat5e, Cat6 et Cat6A impliquent une bande passante croissante et une meilleure immunité à la diaphonie : le Cat5e prend couramment en charge le Gigabit Ethernet, tandis que les catégories supérieures supportent des liaisons courtes plus rapides. La paire torsadée blindée (STP) ajoute un blindage par feuille ou par tresse pour les environnements électriquement bruyants, à un coût plus élevé et avec des exigences de mise à la terre plus strictes. Les cordons de brassage utilisent des conducteurs multibrins pour plus de souplesse. Les conducteurs monobrins sont réservés au câblage horizontal permanent raccordé aux prises murales et aux panneaux de brassage.

Le connecteur d'un cordon de brassage Ethernet est couramment appelé RJ-45, une fiche modulaire à huit positions et huit contacts. L'Ethernet Gigabit moderne et les débits supérieurs utilisent les quatre paires. Les anciens signaux à 10 et 100 Mbit/s n'utilisaient que deux paires, ce qui explique pourquoi une paire endommagée peut parfois laisser passer une liaison à débit réduit au lieu de la couper totalement. Les prises sont câblées selon la norme de brochage T568A ou T568B. La cohérence de l'ordre des couleurs importe plus que le choix entre ces deux normes, à condition que toute la liaison suive le même schéma de bout en bout pour un câble droit.

Le choix du câble dépend de la distance et de l'environnement. L'Ethernet normalisé sur paire torsadée prend en charge 100 mètres de canal pour les débits courants, cordons de brassage aux deux extrémités compris. Les parcours dépassant cette distance nécessitent des switches, de la fibre optique ou des liaisons sans fil. Le rayon de courbure, la traction et les terminaisons affectent les performances de façon invisible. Un câble plié ou écrasé peut négocier un débit inférieur ou couper de manière intermittente sous charge. Remplacer tôt un cordon de brassage suspect est un diagnostic économique comparé à des heures d'analyse protocolaire.

### Câblage téléphonique, coaxial et fibre dans les mêmes bâtiments

Le RJ-11 est un connecteur modulaire plus petit utilisé pour les combinés téléphoniques et les lignes analogiques, généralement à quatre ou six positions. Une fiche RJ-11 peut s'insérer physiquement dans une prise de style RJ-45 sur certains équipements, ce qui crée un piège classique : la fiche s'enfonce, les broches ne s'alignent pas avec les paires attendues et la liaison échoue ou la ligne téléphonique fausse les hypothèses sur le port. L'étiquetage des ports et les vérifications au testeur évitent cette erreur. Ne forcez jamais une fiche téléphonique dans une prise de données pour vérifier une intuition.

Le câble coaxial transporte le signal sur un conducteur central entouré d'un diélectrique, d'un blindage et d'une gaine. L'Ethernet Thicknet et Thinnet appartient à l'histoire, tandis que le coaxial reste courant pour la télévision par câble, certaines infrastructures haut débit et les liaisons radio avec des connecteurs F à visser. Les familles d'impédance coaxiale telles que 50 ohms et 75 ohms servent des systèmes différents. Un câble coaxial de télévision ne remplace pas un cordon Ethernet malgré sa forme ronde similaire.

La fibre optique transporte des impulsions lumineuses à travers des brins de verre ou de plastique et ignore les interférences électriques ainsi que les boucles de masse. La fibre multimode utilise un cœur plus large, généralement avec plusieurs sources lumineuses de type LED, et convient aux liaisons courtes à l'intérieur des bâtiments. La fibre monomode utilise un cœur étroit avec des sources laser et dessert les longues liaisons de campus et d'opérateur. Les connecteurs fibre comprennent les fiches compactes LC courantes sur les équipements modernes, les fiches carrées SC, les fiches à baïonnette ST sur d'anciennes installations multimodes et les connecteurs multifibres MPO pour les systèmes parallèles. Des extrémités fibre sales causent une atténuation qu'aucun réglage ne peut corriger.

### Câble droit, câble croisé et tests

Les câbles droits relient la broche 1 à la broche 1 jusqu'à la broche 8 à la broche 8 et conviennent aux liaisons hôte vers switch. Les câbles croisés inversent les paires d'émission et de réception et reliaient historiquement deux équipements similaires directement. Les interfaces modernes dotées de l'auto-MDIX détectent le type de câble raccordé et s'adaptent, de sorte qu'un seul cordon droit convient généralement à tous les cas. Les questions d'examen formulées de façon plus traditionnelle attendent toujours la règle classique : les équipements de même type nécessitaient autrefois un câble croisé, tandis que les équipements de types différents utilisaient un câble droit. Répondez selon la règle suggérée par le contexte du scénario et mentionnez l'auto-MDIX dans les environnements modernes.

La polarité compte sur les paires fibre. L'émission doit rejoindre la réception à l'extrémité distante. Les cordons fibre duplex sont repérés et souvent maintenus par un clip afin que toute inversion soit délibérée. Une liaison éteinte aux deux extrémités peut simplement avoir des brins d'émission et de réception inversés sur un tiroir optique. Les liaisons cuivre affichent la négociation de vitesse et de duplex comme premier indice. Les liaisons fibre nécessitent des mesures de puissance optique avec des testeurs adaptés maniés par du personnel formé. Le nettoyage et l'inspection avant mesure évitent de poursuivre une perte fantôme due à du sébum de doigt sur une férule.

L'étiquetage des câbles est une compétence de support déguisée en rangement. Étiquetez les deux extrémités, notez les numéros de panneau de brassage et de port de switch, et photographiez les baies encombrées avant d'y toucher. De nombreuses pannes en salle proviennent d'un cordon déplacé pendant le ménage. Une vérification d'étiquette de cinq minutes vaut mieux qu'une chasse à la configuration de cinq heures. Lorsqu'un cordon de remplacement corrige une panne, conservez le cordon suspect dans un sachet étiqueté afin d'étudier le défaut plutôt que de le laisser disparaître dans un tiroir.

## Comment cela fonctionne en pratique

Triez les cordons par connecteur et testez la liaison Ethernet par la vitesse négociée. La vitesse de l'interface chute de gigabit à 100 Mbit/s lorsqu'une paire est endommagée sur une signalisation plus ancienne, un indice expliqué sous les commandes.

```
Vérification de la vitesse négociée sous Windows
netsh interface show interface

Vérification du lien sous Linux
ip link show
cat /sys/class/net/eth0/speed

Repères d’identification des câbles
RJ-45 : huit contacts, fiche plus large
RJ-11 : quatre ou six contacts, fiche plus étroite
Fibre LC : petit connecteur carré à clip
Fibre SC : connecteur carré plus grand
```

La sortie `ip link` inclut l'état du lien et souvent des détails négociés sur la ligne de terminal. Le fichier de vitesse sysfs indique directement le débit négocié sur les systèmes Linux qui l'exposent. Une chute de 1000 à 100 sur un port gigabit connu oriente vers une paire endommagée, une mauvaise terminaison ou un cordon limité à d'anciennes catégories. Les jarretières fibre se trient par forme de connecteur avant toute décision d'appariement. Le verdict de couche physique vient en premier car chaque couche supérieure hérite de ses défauts.

| Support ou connecteur | Élément d'identification | Usage courant | Point de vigilance |
| --- | --- | --- | --- |
| Cordon UTP avec RJ-45 | Fiche large, huit contacts | Ethernet hôte vers switch | Une paire endommagée réduit le débit |
| Fiche RJ-11 | Fiche modulaire plus étroite | Lignes de combiné téléphonique | S'insère à tort dans certaines prises de données |
| Coaxial avec connecteur F | Câble rond, collier à visser | Infrastructure télévision par câble | Familles d'impédance différentes |
| Fibre multimode LC ou SC | Gaine souvent claire ou turquoise | Dorsale interne au bâtiment | Correspondance mode et connecteur |
| Fibre monomode | Cœur étroit, gaine souvent jaune | Liaisons campus et opérateur | Équipement laser requis |

:::predict Constat : le câble de la salle de classe s’insère dans une prise de données, mais le terminal signale une liaison inactive ; le câble a une petite fiche modulaire de type téléphonique. Quelle est la première vérification la plus sûre ?
Lisez les étiquettes du port et du câble, puis utilisez un testeur de câble adapté ou un cordon Ethernet dont le bon fonctionnement est connu. Le fait qu’une fiche s’insère ne prouve pas que ses contacts correspondent aux paires Ethernet. Ne forcez pas le câble téléphonique dans le port de données et ne le réutilisez pas à cette fin. Si un câble dont le bon fonctionnement est connu rétablit la liaison, consignez le problème et retirez le câble incompatible. Sinon, poursuivez avec l’état du port et le reste du chemin physique.
:::
```oca-lab
{
  "id": "ccst-31-cable-triage-v1",
  "type": "branch",
  "title": "Rechercher la cause du défaut de liaison dans la salle de classe",
  "start": "inspect",
  "nodes": {
    "inspect": {
      "prompt": "Un terminal de la salle de classe n’a pas de liaison active et le câble installé a une fiche de type téléphonique. Quelle est la première action sûre ?",
      "choices": [
        {
          "label": "Vérifier les étiquettes et tester avec le câble Ethernet adapté.",
          "verdict": "best",
          "outcome": "Le technicien peut identifier sans risque un câble incompatible.",
          "explain": "Une fiche qui s’insère ne garantit pas un câblage Ethernet correct.",
          "next": "result"
        },
        {
          "label": "Enfoncer la fiche plus fort jusqu’à ce qu’elle se verrouille dans la prise.",
          "verdict": "avoid",
          "outcome": "Le port ou le connecteur risque d’être endommagé.",
          "explain": "Forcer ne corrige pas l’incompatibilité du connecteur."
        }
      ]
    },
    "result": {
      "prompt": "Un cordon Ethernet dont le bon fonctionnement est connu rétablit la liaison. Que doit consigner le ticket ?",
      "choices": [
        {
          "label": "Consigner le câble incompatible et le remplacer par le câble adapté.",
          "verdict": "best",
          "outcome": "La cause physique est consignée et corrigée.",
          "explain": "La substitution réussie relie le symptôme au câble d’origine."
        },
        {
          "label": "Remplacer le commutateur, puisque la liaison était inactive.",
          "verdict": "avoid",
          "outcome": "Un commutateur en bon état risque d’être remplacé sans raison.",
          "explain": "Le câble dont le bon fonctionnement est connu a rétabli la liaison, ce qui désigne le câble d’origine comme la cause."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Forcer une fiche téléphonique RJ-11 dans une prise de données simplement parce qu'elle entre.
- Supposer qu'une liaison gigabit à quatre paires fonctionne à plein débit avec une paire endommagée.
- Dépasser 100 mètres de paire torsadée sans équipement actif ni fibre optique.
- Mélanger de la fibre monomode avec des équipements multimodes à l'une des extrémités.
- Manipuler les faces des connecteurs fibre puis accuser l'équipement distant pour l'atténuation.
:::

:::exam-lens Points clés de l'examen
- Le RJ-45 équipe les cordons de brassage Ethernet avec huit contacts.
- Le RJ-11 équipe les lignes téléphoniques et doit rester hors des prises de données.
- Le câble coaxial dessert les infrastructures de télévision et radio, pas les prises Ethernet modernes.
- Le multimode dessert les courtes distances. Le monomode dessert les longues distances.
- Le câble droit convient pour hôte vers switch. L'auto-MDIX gère les anciens cas de câble croisé.
:::

## Résumé

- Identifiez le support par son connecteur avant de déboguer les protocoles.
- La catégorie et la longueur déterminent les capacités de la paire torsadée.
- La polarité et la propreté de la fibre déterminent l'état d'une liaison optique.
- Les étiquettes et les relevés de ports transforment les pannes de câblage en interventions rapides.
- La vitesse négociée constitue une preuve de couche physique.
