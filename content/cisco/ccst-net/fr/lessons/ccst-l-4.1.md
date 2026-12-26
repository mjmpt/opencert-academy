---
id: ccst-l-4.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.1
lang: fr
title: Interprétation des voyants d'état des équipements Cisco
summary: Identifier les couleurs et schémas des voyants d'état sur les équipements Cisco et expliquer quand chaque indication doit être signalée
  à un ingénieur.
origin: ai-draft
sources:
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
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
Un ingénieur appelle un correspondant sur site et pose une question simple : décrivez les voyants du switch sans ouvrir l'armoire. Le correspondant signale un voyant vert, un voyant ambre qui clignote et un port éteint à côté d'un PC actif. En une minute, les hypothèses se réduisent à un équipement sain présentant un défaut de port, un équipement en cours de démarrage ou une pile en panne. Les voyants d'état constituent le langage de façade du matériel réseau. Le personnel de premier niveau ne transmet des indices utiles que lorsque la couleur, le rythme et la durée sont décrits avec précision. Des rapports vagues gaspillent l'intervention que des voyants précis auraient ciblée.
:::

## Ce qu'il faut savoir

### Voyants système, d'alimentation et de pile (stack)

Les switches et routeurs Cisco utilisent des diodes électroluminescentes (LED) dont la signification dépend de la gamme de modèles. Les libellés courants incluent `PWR` pour l'alimentation, `SYS` ou `SYSTEM` pour la santé du système, `MODE` pour la sélection du mode d'affichage des ports, `STACK` pour l'appartenance à une pile et `MASTER` pour le rôle de maître de pile. Un voyant système vert fixe signifie généralement que l'équipement a réussi l'autotest au démarrage (POST) et exécute son système d'exploitation. La couleur ambre pendant le démarrage est normale le temps des tests. Un voyant ambre fixe prolongé, rouge sur certaines gammes, ou éteint après mise sous tension signale une anomalie à escalader en nommant le libellé exact.

Les indications d'alimentation séparent le matériel inerte de la configuration défaillante. L'absence de voyant d'alimentation impose de vérifier l'arrivée électrique, la prise, l'enfichage du bloc d'alimentation et le disjoncteur avant de toucher aux réglages. Un voyant d'alimentation allumé avec un voyant système éteint oriente vers l'intérieur de l'équipement, au niveau du démarrage ou du matériel. Les modèles à alimentations redondantes éclairent chaque bloc séparément. Les blocs d'alimentation modulaires ne doivent être réenfichés par du personnel formé que lorsque la procédure du constructeur l'autorise. Les photographies des libellés valent mieux que la mémoire des couleurs dans les tickets, car les gammes réutilisent les mêmes couleurs avec des sens différents.

Les voyants de pile comptent dans les installations de switches empilés. Les membres d'une pile s'interconnectent via des câbles de stack, élisent un maître et fonctionnent comme un seul switch logique. Un schéma de voyant de pile montrant un membre isolé de l'anneau avertit d'un câble de stack rompu ou d'une unité retirée. Câbler une pile en anneau physique préserve le service lorsqu'un câble tombe en panne. Le personnel de support ne doit jamais débrancher les câbles de stack pour ranger une baie sans le dossier de changement décrivant la topologie.

### Voyants de liaison et d'activité des ports

Les voyants de port signalent l'état de liaison, l'activité, la vitesse, le duplex ou la fourniture PoE selon le bouton `MODE` ou la conception du modèle. Un vert fixe indique couramment une liaison active. Un vert clignotant indique du trafic. Un ambre fixe sur un port signale souvent un défaut tel qu'un état err-disabled, une négociation échouée ou un port arrêté administrativement sur certains modèles. Un ambre clignotant peut indiquer une liaison présentant des erreurs ou un port dans un état d'apprentissage ou de blocage Spanning Tree sur des ports d'accès. Aucun voyant sur un port occupé signifie l'absence de liaison physique, un câble défectueux, un port désactivé ou un équipement distant éteint.

Les indications de vitesse varient. Certains équipements éclairent une seule diode par port pour la liaison et l'activité, d'autres codent les débits 10, 100, 1000 ou supérieurs par la couleur ou le rythme de clignotement, et les modèles administrables exposent la vitesse via le bouton `MODE` ou l'interface de gestion. Ne mémorisez pas l'image d'un seul modèle comme une règle universelle. Lisez la légende imprimée à côté des voyants ou dans la documentation du modèle. Les questions d'examen s'appuient sur les schémas courants : vert fixe liaison active, vert clignotant activité, ambre défaut et éteint absence de liaison. Les réponses qui inventent des significations de couleurs hors légende perdent des points.

Les voyants PoE sur les ports alimentés indiquent si un téléphone, une caméra ou un point d'accès reçoit du courant. Un voyant PoE éteint à côté d'un téléphone inerte et d'un voyant de liaison éteint concentre les vérifications sur les paires du câble, le budget PoE du switch et l'état d'alimentation du port. Un voyant PoE allumé sans liaison déplace le soupçon vers le câble du téléphone au-delà des premiers mètres ou vers le téléphone lui-même. Les preuves en façade ordonnent l'intervention : alimentation, liaison, activité, puis demandes de configuration auprès de l'ingénieur distant.

### Signaler les voyants pour qu'un ingénieur puisse agir

Un rapport de voyants utile précise l'équipement, le libellé, la couleur et le motif en mots clairs : fixe, clignotement lent, clignotement rapide ou éteint. Ajoutez la temporalité. Le voyant ambre était-il présent à la mise sous tension et a-t-il disparu en deux minutes comme l'exige le démarrage, ou persiste-t-il vingt minutes plus tard ? Ajoutez le contexte voisin : quels ports adjacents semblent normaux, si l'équipement de bureau relié au port est alimenté et si le câble est bien enclenché aux deux extrémités. Une photographie prise bien de face, avec des libellés lisibles, surpasse toute description verbale et doit figurer dans le ticket.

Les limites de sécurité passent avant la curiosité. Les voyants d'état peuvent être lus à travers les grilles et vitres de porte sans ouvrir un équipement sous tension. Il ne faut jamais regarder directement dans les ports fibre laser. Des ventilateurs endommagés, des odeurs de brûlé, des condensateurs gonflés et des déclenchements répétés de disjoncteur imposent d'arrêter l'intervention et d'escalader immédiatement. Les missions de premier niveau couvrent l'observation et le compte rendu, pas la réparation sur carte électronique. L'expression d'examen désignant une action sur instruction d'un ingénieur reflète cette limite : observer avec précision, relayer fidèlement et ne rien modifier sans directive.

La logique de scénario relie chaque voyant aux couches réseau. Un voyant de liaison allumé avec activité clignotante alors qu'un utilisateur reste hors ligne place la panne au-dessus de la couche physique. Un voyant de liaison éteint côté switch et côté poste exclut les réglages IP tant que le chemin physique n'est pas rétabli. Un voyant système ambre persistant après la fin du démarrage entraîne une escalade matérielle. Un voyant de port ambre après une commande d'arrêt de l'ingénieur confirme un état administratif plutôt qu'une détérioration du câble. Chaque motif répond à une première question différente, ce qui explique pourquoi la lecture des voyants rapporte des points en scénario.

## Comment cela fonctionne en pratique

Un correspondant sur site photographie la façade du switch. Les utilisateurs signalent un poste hors service. L'ingénieur demande dans l'ordre l'état de `PWR`, de `SYS` et des libellés des ports concernés.

```
Exemple de lecture du panneau avant
PWR vert fixe : alimentation présente
SYS vert fixe : démarrage terminé, système sain
Port 12 vert fixe : liaison active vers le PC de bureau
Port 13 éteint : aucune liaison au commutateur
Le PC de bureau sur le port 13 indique qu’aucun câble n’est connecté
Action : vérifier d’abord le branchement du cordon, puis la prise murale, puis le câblage dans le mur
```

L'alimentation et le système au vert mettent l'équipement lui-même hors de cause. Le port 12 vert prouve le bon fonctionnement du switch pour un voisin. Le port 13 éteint aux deux extrémités localise la panne sur le chemin du port : cordon, prise murale, câblage horizontal ou brassage sur panneau. Aucune commande IP ne peut réparer une liaison éteinte. Un essai avec un cordon de brassage de remplacement suit. Si la liaison revient, l'ancien cordon est ensaché et étiqueté. S'il reste éteint, le parcours fixe est testé et la configuration du port du switch est vérifiée avec l'ingénieur.

| Voyant | Signification fixe courante | Signification clignotante courante | Première action |
| --- | --- | --- | --- |
| PWR | Alimentation électrique présente | Variable selon modèle | Vérifier l'arrivée électrique si éteint |
| SYS vert | Démarrage réussi, système sain | Démarrage en cours sur certains modèles | Attendre la fin du démarrage si récent |
| Port vert | Liaison active | Trafic en cours | Tester au-dessus de la couche 1 si hors ligne |
| Port ambre | Défaut ou état bloqué | Erreurs ou état d'apprentissage | Signaler libellé et motif |
| Port éteint | Aucune liaison | Sans objet | Vérifier le cordon et l'alimentation du pair |

:::predict Les voyants PWR et SYS du commutateur sont verts fixes, le port 12 clignote en vert, mais l'application de l'utilisateur expire toujours. Sur quoi faut-il concentrer la prochaine vérification ?
Le port a une liaison et une activité. Consignez l'erreur de l'application et testez le chemin au-dessus de la liaison physique.
:::
```oca-lab
{
  "id": "ccst-41-light-review",
  "type": "branch",
  "title": "Lire les voyants du commutateur",
  "start": "power",
  "nodes": {
    "power": {
      "prompt": "Après le démarrage, PWR est vert, SYS est vert et un port de bureau reste éteint sur le commutateur comme sur le PC. Que doit signaler d'abord la personne contact sur le site ?",
      "choices": [
        {
          "label": "Signalez le libellé du port et vérifiez que le cordon de brassage est bien inséré aux deux extrémités.",
          "verdict": "best",
          "outcome": "L'appareil semble fonctionner correctement et le chemin de liaison éteint est isolé pour vérification.",
          "explain": "Un port éteint indique l'absence de liaison. Le libellé exact et l'état du cordon orientent la prochaine vérification physique.",
          "next": "timing"
        },
        {
          "label": "Modifiez l'adresse et la passerelle du PC.",
          "verdict": "avoid",
          "outcome": "La liaison reste interrompue et le changement d'adresse ajoute des variables sans rapport.",
          "explain": "Les paramètres d'adresse ne peuvent pas rétablir une liaison physique éteinte aux deux extrémités."
        }
      ]
    },
    "timing": {
      "prompt": "Un voyant SYS était orange pendant le démarrage et est maintenant vert fixe. Que doit indiquer le ticket ?",
      "choices": [
        {
          "label": "Signalez une panne système persistante en vous fondant uniquement sur la couleur au démarrage.",
          "verdict": "avoid",
          "outcome": "Le signalement décrit un état qui n'est plus présent.",
          "explain": "L'état vert fixe actuel et le moment de l'observation changent l'interprétation."
        },
        {
          "label": "Consignez l'état orange au démarrage, l'état vert actuel et le temps écoulé.",
          "verdict": "best",
          "outcome": "L'ingénieur peut distinguer une transition normale au démarrage d'un signal persistant.",
          "explain": "La couleur, le libellé, le motif et le moment rendent l'observation exploitable sur différents modèles."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Signaler une couleur sans indiquer le libellé placé à côté du voyant.
- Supposer que l'ambre signifie toujours une panne durant les premières minutes de démarrage.
- Ouvrir un équipement sous tension pour inspecter les cartes.
- Débrancher des câbles de stack lors d'un rangement esthétique.
- Poursuivre des réglages IP alors que le port du switch n'affiche aucune liaison.
:::

:::exam-lens Points clés de l'examen
- Un vert fixe indique généralement une liaison ou un système sain.
- Un vert clignotant indique généralement de l'activité.
- L'ambre signale un défaut, un blocage ou une erreur selon la légende du modèle.
- Un port éteint signifie aucune liaison jusqu'à preuve du contraire.
- Signalez l'équipement, le libellé, la couleur, le motif et la temporalité.
:::

## Résumé

- Les façades condensent la couche 1 et l'état de démarrage en preuves directes.
- Les photographies préservent les légendes et motifs pour les ingénieurs.
- La preuve d'une liaison éteinte arrête les spéculations aux couches supérieures.
- Les voyants de stack et de PoE prolongent cette même compétence de lecture.
- L'observation reste strictement dans les limites de sécurité.
