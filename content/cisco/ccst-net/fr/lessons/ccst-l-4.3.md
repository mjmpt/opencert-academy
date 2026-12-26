---
id: ccst-l-4.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.3
lang: fr
title: Ports des équipements réseau
summary: Identifier les ports console, série, fibre, Ethernet, USB, SFP et PoE sur les équipements réseau et expliquer leurs rôles de gestion
  et de trafic.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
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
Un switch de remplacement arrive dans un carton neutre. La façade présente des rangées de prises identiques, deux emplacements plus petits déjà équipés de modules optiques, un port console bleu, une prise USB et une mention PoE. L'ingénieur demande au nouveau technicien de raccorder l'ordinateur portable, la fibre de liaison montante et un téléphone de bureau sans ouvrir le manuel. L'identification des ports relève du coup d'œil professionnel. Les ports de gestion diffèrent des ports de trafic. Les modules amovibles diffèrent des ports électriques fixes. La fourniture électrique change ce qu'un câble peut transporter. Une erreur va du téléphone muet au blocage de l'accès d'administration pendant une fenêtre de changement.
:::

## Ce qu'il faut savoir

### Ports de trafic : Ethernet, fibre et cages SFP

Les ports Ethernet fixes transportent le trafic sur cuivre via des prises RJ-45. Les débits vont du Fast Ethernet au Gigabit, au Multi-Gigabit et au 10 Gigabit cuivre sur le matériel adapté. Les ports à double usage (combo) associent une prise cuivre et un emplacement fibre de sorte qu'un seul chemin soit actif à la fois, une conception qui piège les intervenants qui raccordent les deux en espérant une agrégation. Les groupements en façade partagent parfois des libellés entre ports adjacents. Lisez les numéros imprimés plutôt que de compter les prises à l'œil.

SFP est une norme de module enfichable compact (Small Form-factor Pluggable). Une cage SFP accepte un module remplaçable à chaud par liaison afin qu'un même modèle de switch desserve du cuivre, de la fibre multimode, de la fibre monomode ou des optiques longue portée selon le module inséré. Le SFP+ couvre les classes 10 Gigabit, et les familles QSFP couvrent des débits agrégés supérieurs via des liaisons parallèles ou éclatées. Le module inséré dans la cage détermine le support et la distance. Le cuivre Cat6 via un module électrique SFP obéit aux limites de distance du cuivre. La fibre dans la même cage obéit aux règles de la fibre. La cage est interchangeable. Le module définit la spécification.

Les liaisons montantes demandent une attention particulière car elles relient les switches entre eux ou assurent la remise opérateur. Les modules SFP fibre assurent souvent les liaisons inter-bâtiments où l'isolation électrique et la distance importent. Les liaisons montantes cuivre assurent les courtes liaisons internes en baie entre un switch et un routeur. Notez le type de module et le mode fibre dans le plan de ports. Un SFP de secours du mauvais mode inséré dans la cage produit une liaison éteinte qui ressemble à une panne de câble tant que l'étiquette du module n'est pas lue.

### Ports de gestion : console, série, USB et accès auxiliaires

Le port console offre un accès local hors bande à l'interface en ligne de commande (CLI), indépendamment de l'adressage IP et de l'état du réseau. Les ports console Cisco utilisent historiquement un connecteur de style série avec un cordon plat bleu spécifique (rollover), désormais complété par des ports console USB sur de nombreux modèles. L'accès console permet de récupérer des mots de passe oubliés, de réparer des configurations corrompues et d'administrer les équipements pendant une coupure réseau. La sécurité physique protège donc l'accès console. Toute personne pouvant se brancher sur la console contrôle la configuration de l'équipement.

Les ports série apparaissent comme interfaces héritées, vestiges d'accès WAN série ou variantes de console série selon l'époque et le modèle. Les ports AUX prenaient historiquement en charge la gestion par modem. L'administration moderne privilégie des interfaces Ethernet de gestion, SSH sur le réseau et les plateformes de gestion cloud. Les ports USB sur les switches et routeurs servent au transfert de fichiers pour les images système, les sauvegardes de configuration, la récupération au démarrage et parfois le stockage externe ou les modems cellulaires USB pour des chemins hors bande. Les clés USB contiennent des configurations non chiffrées dans de nombreux cas, d'où l'application de règles strictes de manipulation.

Les ports Ethernet de gestion dédiés sur certains équipements restent séparés du transfert de trafic utilisateur et ne répondent que sur les sous-réseaux d'administration. Les réseaux de gestion hors bande maintiennent les switches joignables pendant les incidents de production. Nommer le chemin de gestion dans les tickets évite l'erreur classique consistant à modifier une adresse IP de trafic puis à perdre les hypothèses d'accès d'administration. Sauvegardez les configurations avant toute expérimentation. La console reste le filet de sécurité qui rend le dépannage audacieux réversible.

### Ports d'alimentation et fourniture PoE

La technologie Power over Ethernet (PoE) délivre l'alimentation électrique et les données sur le même câblage à paires torsadées. Les générations de normes augmentent la puissance disponible par port pour des points d'accès plus exigeants, des caméras motorisées et des téléphones à écran. Un port de switch PoE n'alimente un équipement raccordé qu'après négociation par détection et classification, sauf intervention d'anciens modes forcés. Le budget PoE total du switch limite le nombre d'équipements gourmands pouvant fonctionner simultanément à pleine charge. Un téléphone qui démarre puis redémarre sous charge peut dépasser le budget disponible après l'ajout de voisins sur le switch.

Les voyants PoE de port et les compteurs d'administration appartiennent aux tickets de téléphonie et de points d'accès. Vérifiez la catégorie du câble et l'état des paires car des paires abîmées qui laissent passer des données à bas débit peuvent échouer à délivrer l'alimentation. Vérifiez la consommation de l'équipement face au budget. Vérifiez l'état d'alimentation du port dans l'interface de gestion avec les indications de l'ingénieur. Les injecteurs PoE (midspan) ajoutent du PoE à des switches non PoE pour des équipements isolés. Les séparateurs (splitters) extraient l'alimentation pour des terminaux non PoE, avec des précautions d'adaptation de tension indiquées dans les manuels.

Les ports d'alimentation secteur ou continue complètent l'ensemble. L'embase secteur et les cordons amovibles alimentent le bloc interne. Les modèles alimentés en courant continu servent les environnements télécoms et embarqués. Les alimentations redondantes partagent la charge ou restent en attente selon l'architecture. La séquence de remise sous tension après coupure peut surcharger les circuits lorsque tous les blocs appellent le courant d'appel en même temps. Le rétablissement échelonné dans les grandes baies relève des installations électriques coordonnées avec les plans réseau. La maîtrise des alimentations en façade inclut de savoir quel cordon correspond à quel libellé de bloc.

## Comment cela fonctionne en pratique

Connectez un ordinateur portable en console pour la reprise pendant que le réseau de trafic est hors service, puis raccordez une liaison montante après avoir identifié le type de module SFP installé.

```
Exemple de session console dans Terminal
screen /dev/ttyUSB0 9600

Liste des périphériques série sous Linux
ls /dev/ttyUSB*
Les dernières lignes de dmesg ne figurent pas dans les notes du ticket

Entrée du plan de ports
Module multimode SFP LC installé sur Gi1/1/1
Gi1/0/48 RJ-45 PoE phone drop
```

L'accès terminal via le périphérique série USB atteint la console sans aucun chemin IP. L'entrée du plan de ports consigne que `Gi1/1/1` attend de la fibre puisque le module monté est optique, tandis que `Gi1/0/48` attend du cuivre alimenté. Les décisions de brassage s'appuient sur la preuve du module et du libellé plutôt que sur la forme de l'ouverture. Une liaison montante fibre éteinte commence alors par la vérification du mode, de la polarité et du connecteur. Un téléphone inerte commence par la vérification du budget PoE et des paires du câble. Chaque classe de port possède sa première question.

| Classe de port | Transporte | Connecteur typique | Première question |
| --- | --- | --- | --- |
| Console | Session d'administration | Série ou USB | Puis-je joindre la CLI si le réseau est coupé |
| Trafic Ethernet | Trames sur cuivre | RJ-45 | La liaison est-elle active au débit prévu |
| Cage SFP | Trafic selon module | Module avec face LC, SC ou RJ-45 | Quel module est installé |
| Port USB | Fichiers, images, récupération | Embase type USB | Qu'autorise la politique ici |
| Ethernet PoE | Trafic et alimentation | RJ-45 avec état d'alimentation | Le budget et la fourniture sont-ils suffisants |

:::predict Un téléphone de bureau connecté à Gi1/0/48 redémarre sans cesse alors que sa liaison est active et que le port est marqué PoE. Que faut-il vérifier avec l'ingénieur ?
Examinez l'état d'alimentation du port, l'état des paires du câble et la puissance PoE disponible sur le commutateur, car une liaison de données active ne prouve pas que l'alimentation est stable.
:::
```oca-lab
{
  "id": "ccst-43-port-review",
  "type": "branch",
  "title": "Repérer le chemin du port",
  "start": "phone",
  "nodes": {
    "phone": {
      "prompt": "Un téléphone redémarre sous charge sur un port RJ-45 marqué PoE. La liaison reste active. Quelle est la prochaine vérification utile avec l'ingénieur ?",
      "choices": [
        {
          "label": "Déplacez le câble vers un port sans étiquette et laissez-le branché.",
          "verdict": "avoid",
          "outcome": "Le plan des ports et les éléments sur l'alimentation sont perdus, et le service risque d'être déplacé vers le mauvais port.",
          "explain": "Consignez le port étiqueté et vérifiez son alimentation configurée avant tout changement approuvé."
        },
        {
          "label": "Examinez l'état d'alimentation du port, l'état du câble et la puissance PoE disponible sur le commutateur.",
          "verdict": "best",
          "outcome": "Ces éléments permettent de vérifier si l'alimentation du téléphone est stable.",
          "explain": "Une liaison de données fonctionnelle ne prouve pas que l'appareil reçoit une alimentation suffisante et stable.",
          "next": "uplink"
        }
      ]
    },
    "uplink": {
      "prompt": "Une liaison montante par fibre reste éteinte après avoir rebranché le câble. Le plan des ports indique une cage SFP, mais l'étiquette du module installé n'a pas été lue. Que faut-il vérifier ?",
      "choices": [
        {
          "label": "Lisez le type de module et confirmez le mode fibre, le connecteur et la polarité par rapport à l'autre extrémité.",
          "verdict": "best",
          "outcome": "La liaison physique est vérifiée par rapport aux caractéristiques optiques du module installé.",
          "explain": "La cage ne définit pas le support. Ce sont le module installé et le chemin fibre correspondant qui le déterminent."
        },
        {
          "label": "Supposez que chaque cage SFP accepte le même chemin fibre.",
          "verdict": "avoid",
          "outcome": "Une incompatibilité de mode ou de module peut maintenir la liaison montante interrompue.",
          "explain": "Le module installé détermine le support, le mode et la distance."
        }
      ]
    }
  }
}
```

### Exemple détaillé : choisir un chemin d'accès console sûr

Pendant une panne sur le site, aucune adresse de gestion du commutateur n'est joignable. Le plan des ports indique un port console USB et le technicien dispose du kit console approuvé. La session console fournit un accès local à la gestion sans dépendre du réseau de trafic en panne. Avant le branchement, le technicien confirme le libellé de l'appareil et utilise les paramètres série documentés. Il consigne l'heure de la session et les consignes de l'ingénieur dans le ticket. Le câble console reste branché uniquement pendant l'intervention de rétablissement approuvée, puis il est débranché et remis dans un lieu de stockage contrôlé. Cette procédure préserve les éléments de preuve, assure la traçabilité du chemin de gestion physique et évite de confondre une prise console avec un port Ethernet de trafic.

:::warning Pièges courants
- Raccorder les deux moitiés d'une paire de ports combo en attendant deux liaisons actives.
- Lire la cage SFP sans vérifier le type de module effectivement inséré.
- Laisser l'accès console physiquement exposé dans des zones publiques.
- Accuser un téléphone avant de vérifier le budget et l'alimentation PoE.
- Transporter des fichiers de configuration sur des clés USB sans encadrement de sécurité.
:::

:::exam-lens Points clés de l'examen
- Les ports console offrent un accès CLI hors bande.
- L'Ethernet fixe utilise le cuivre. Les cages SFP acceptent des modules interchangeables.
- Le module installé détermine le support, le mode et la portée.
- L'USB sert aux images système, à la récupération et aux fichiers selon la politique du modèle.
- Le PoE ajoute une alimentation négociée dans la limite du budget du switch.
:::

## Résumé

- Les chemins d'administration restent séparés des chemins de trafic dès la conception.
- Les libellés des modules doivent figurer dans les plans de ports.
- Les ports combo à double usage n'activent qu'un seul chemin.
- Les kits console sont une infrastructure de reprise, pas du matériel superflu.
- Les preuves d'alimentation ont leur place dans les tickets des terminaux.
