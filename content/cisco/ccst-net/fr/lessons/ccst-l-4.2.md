---
id: ccst-l-4.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.2
lang: fr
title: Câblage à partir d'un schéma réseau
summary: Utiliser un schéma réseau fourni pour raccorder les cordons de brassage entre switches et routeurs dans de petites topologies, incluant
  l'alimentation et l'organisation en baie.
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
Un ingénieur glisse un schéma d'une page sur le bureau. Deux switches d'accès, un routeur, deux panneaux de brassage et une rangée de prises murales étiquetées doivent former un petit réseau fonctionnel avant l'arrivée du personnel. Chaque cordon possède un point de départ et un point d'arrivée nommés. Les bandeaux d'alimentation se trouvent du bon côté de la baie. Rien n'est improvisé. La lecture de schéma transforme un enchevêtrement de cordons bleus en une séquence ordonnée : alimentation en dernier, brassage cuivre selon l'étiquette, fibre par paire repérée, liaisons au panneau de brassage selon le plan de ports. L'examen appelle cela raccorder les câbles appropriés d'après un schéma d'ingénieur, et les points récompensent l'ordre et l'étiquetage autant que la rapidité.
:::

## Ce qu'il faut savoir

### Lire le schéma avant de toucher un cordon

Un schéma de petite topologie montre les équipements, les interfaces, les types de câbles et les terminaux. Lisez d'abord les noms d'équipements, tels que `SW1`, `SW2` et `R1`, puis les libellés d'interfaces comme `Gi1/0/1` ou la liste d'interfaces WAN nommées du routeur fournie par l'ingénieur. Suivez chaque trait d'un bloc d'équipement au suivant et notez le support indiqué sur la ligne : cordon cuivre, paire fibre, console ou alimentation. Repérez les ports devant rester libres pour une extension future. Repérez les numéros de panneau de brassage et les libellés de prises murales. Un schéma sans libellés d'interface impose tout de même l'appariement d'équipement à équipement, et le ticket doit consigner les ports retenus.

L'implantation physique en baie suit la logique de circulation d'air et de maintenance. Les espaces de ventilation restent dégagés. Les switches lourds se placent en bas là où les rails et étagères les soutiennent. Les panneaux de brassage se montent près des switches qu'ils desservent pour garder des cordons courts. La distribution fibre reste séparée des cordons de brassage cuivre lorsque l'espace le permet. La distribution électrique rejoint des bandeaux protégés avec du mou pour les boucles de service. Les guides-câbles maintiennent les faisceaux sans écraser la fermeture des portes. Photographiez la face avant terminée avant de refermer les portes afin que la visite suivante s'appuie sur des preuves plutôt que sur la mémoire.

La planification électrique précède le câblage des données. Vérifiez la tension, le nombre de prises, la capacité des disjoncteurs et la couverture par onduleur (UPS) pour les équipements réseau dont dépendent téléphones et points d'accès. Les switches PoE alimentent téléphones et points d'accès via les cordons de données, si bien que ces câbles transportent à la fois l'énergie et le trafic. Étiquetez les bandeaux d'alimentation et notez quels équipements partagent chaque circuit. Une baie soignée branchée sur un seul circuit surchargé tombe en panne d'un bloc lors d'un incident que des bandeaux étiquetés auraient localisé en quelques secondes.

### Raccorder correctement le cuivre, la fibre et la console

Les cordons de brassage cuivre relient les ports de switch aux panneaux de brassage, les panneaux de brassage via le câblage horizontal aux prises murales, puis les prises murales aux équipements. Des cordons courts et étiquetés réduisent l'encombrement et le risque de diaphonie. Formez les câbles avec des boucles de service souples au lieu de coudes serrés. Éloignez les cordons des arêtes métalliques vives. Testez la vitesse négociée de chaque nouvelle liaison après enclenchement. Un voyant de liaison sans la vitesse attendue suggère une limite de catégorie, des paires endommagées ou un cordon prévu pour une signalisation plus ancienne. Remplacez et retestez avant d'escalader des hypothèses de configuration.

Le brassage fibre utilise des types de connecteurs et des modes identiques aux deux extrémités, respecte la polarité et garde les bouchons de protection sur les embouts inutilisés. Les jarretières multimodes raccordent des optiques multimodes. Les jarretières monomodes raccordent des optiques monomodes. Mélanger les modes ou les connecteurs crée de l'atténuation. Les limites de rayon de courbure empêchent les micro-courbures de faire sortir le signal lumineux de la fibre. L'intervention fibre pour le personnel de premier niveau s'arrête au nettoyage, à l'insertion et au contrôle visuel. Les mesures optiques et le soudage reviennent aux techniciens fibre formés et équipés d'instruments adaptés.

Les câbles console fournissent une administration hors bande lorsque l'accès réseau échoue. Un câble console étiqueté reliant un ordinateur portable au port console du switch permet la récupération sans perturber les liaisons de production. Les adaptateurs série et les cordons console USB sont courants dans les trousses d'intervention. Conservez un kit console testé dans l'armoire avec un profil d'ordinateur portable éprouvé. Le schéma peut omettre les liaisons console car elles sont temporaires. Le dossier doit néanmoins préciser quel port appartient à quel équipement afin que la reprise démarre en quelques minutes.

### Petites topologies et ordre de vérification

Les topologies en étoile raccordent chaque équipement d'accès à un switch ou une pile centrale. Les conceptions en étoile étendue cascadent les switches d'accès depuis des switches de distribution dans les sites plus vastes. Les schémas en anneau apparaissent dans le câblage de stack et certaines architectures résilientes. Les schémas maillés apparaissent entre équipements cœur lorsque plusieurs chemins protègent le service. Lire la forme permet de prédire l'étendue d'une panne. Un switch central en panne coupe toute l'étoile. Un switch d'accès en panne coupe une seule armoire. Un câble d'anneau de stack rompu dégrade la redondance avant d'interrompre le service.

La vérification suit l'ordre de mise sous tension. Alimentez d'abord les équipements cœur, attendez que les voyants système valident le démarrage, puis raccordez les liaisons montantes (uplinks), ensuite les liaisons d'accès et enfin les terminaux. Confirmez les voyants de liaison ligne par ligne face au schéma. Confirmez les vitesses négociées sur les liaisons vers les hôtes. Demandez à l'ingénieur la sortie des commandes `show` sur les liaisons montantes lorsqu'un accès d'administration existe. Testez un terminal par switch et un terminal par groupe de prises murales. Notez les ports réellement utilisés à côté des libellés du schéma pour que la documentation vieillisse proprement.

La rigueur de modification protège l'intervention suivante. Étiquetez les deux extrémités de chaque nouveau cordon. Mettez à jour le plan de ports. Ensachez les cordons retirés avec une note plutôt que de perdre une preuve de panne dans un bac de pièces. Photographiez l'avant et l'arrière de la baie lorsque cela est pertinent. Relevez les ports disponibles et les cordons de réserve. Le schéma cesse alors d'être un simple livrable de projet pour devenir la mémoire du site que les équipes de support consultent des années plus tard.

## Comment cela fonctionne en pratique

Raccordez le port 24 du switch `SW1` au port 24 du panneau de brassage `PP1` pour la prise murale `W24`, puis vérifiez la liaison et la vitesse négociée depuis le PC de bureau.

```
Liaisons du schéma
SW1 depuis Gi1/0/24 vers PP1, port 24
PP1, port 24, vers la prise murale W24 par le câblage horizontal fixe
W24 vers le PC de bureau par un cordon court

Session de vérification
ip link show
ping -c 4 192.168.20.1
```

La liaison côté switch associée à la liaison côté PC prouve l'enclenchement des cordons et la continuité du parcours fixe. La vitesse négociée dans le détail de `ip link` ou dans les paramètres d'interface doit correspondre à celle prévue pour cette catégorie de PC. Un résultat à 100 Mbit/s là où du gigabit était conçu renvoie le technicien vers la catégorie du cordon et l'état des paires. Le ping de la passerelle prouve ensuite les chemins de couche 2 et de couche 3 sur cette nouvelle liaison. Schéma, voyants, vitesse, ping : chaque verdict conditionne l'étape suivante.

| Élément du schéma | Signification en pratique | Action de câblage | Vérification |
| --- | --- | --- | --- |
| Bloc d'équipement avec libellé d'interface | Point de départ ou d'arrivée nommé | Raccorder exactement ce port | Voyant de liaison sur le port nommé |
| Ligne cuivre entre blocs | Chemin de brassage Ethernet | Cordon droit étiqueté | Contrôle de vitesse négociée |
| Ligne fibre avec repères de paire | Liaison optique | Jarretières de même mode, polarité respectée | État de liaison, test qualifié si éteint |
| Numéro de panneau de brassage | Interconnexion sur câblage fixe | Cordon court selon plan de ports | Test de liaison prise murale vers PC |
| Libellé de bandeau électrique | Alimentation et portée de circuit | Répartir selon plan, étiqueter les sorties | Voyants de démarrage validés |

:::predict Le schéma relie SW1 Gi1/0/24 en passant par PP1, au port 24, puis à la prise murale W24. Le PC de bureau indique une liaison à 100 Mbit/s alors qu'un débit gigabit est attendu. Quels éléments faut-il vérifier en premier ?
Confirmez la catégorie du cordon de brassage et l'état des paires, puis comparez les deux extrémités au schéma avant d'examiner la configuration.
:::

:::warning Pièges courants
- Brasser selon la proximité physique au lieu de suivre les libellés du schéma.
- Plier les jarretières fibre au-delà de leur rayon de courbure minimal.
- Tout mettre sous tension en même temps avant de vérifier le démarrage.
- Laisser d'anciens cordons branchés sans trace documentée de leur rôle.
- Oublier le kit console jusqu'au moment où un accès d'administration devient indispensable.
:::

:::exam-lens Points clés de l'examen
- Les schémas nomment équipements, interfaces, supports et terminaux.
- L'organisation en baie protège la ventilation, le maintien mécanique et les boucles de service.
- Les cordons cuivre suivent les plans de ports des panneaux. La fibre suit le mode et la polarité.
- L'ordre de mise en service est le cœur d'abord, les liaisons montantes ensuite et l'accès en dernier.
- Les deux extrémités de chaque cordon doivent être étiquetées.
:::

## Résumé

- La séquence prime sur la précipitation lors des travaux de câblage physique.
- Les contrôles de liaison et de vitesse conditionnent les tests aux couches supérieures.
- Les photographies et plans de ports préservent la qualité du montage.
- Les ports disponibles et cordons de secours font partie de l'architecture.
- L'accès console se prépare avant d'en avoir besoin.
