---
id: ccst-l-1.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.4
lang: fr
title: Services cloud et sur site
summary: Comparer les applications et services cloud et sur site, incluant le cloud public, privé et hybride ainsi que SaaS, PaaS et IaaS.
origin: ai-draft
sources:
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc8446.txt
  title: Transport Layer Security Protocol Version 1.3 (RFC 8446)
  checked: 2026-12-09
  expect:
  - Transport Layer Security
  - TLS 1.3
- url: https://www.rfc-editor.org/rfc/rfc4251.txt
  title: SSH Protocol Architecture (RFC 4251)
  checked: 2026-12-09
  expect:
  - Secure Shell
  - transport layer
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
Une école gère sa messagerie via un fournisseur, conserve les dossiers des élèves sur un serveur dans une armoire technique et permet aux enseignants de travailler depuis chez eux via un VPN. Pendant une tempête, la ligne haut débit tombe en panne. Les courriels continuent d'arriver sur les téléphones via les données cellulaires, le serveur de l'armoire fonctionne pour le personnel présent dans le bâtiment, mais les enseignants à domicile perdent l'accès aux dossiers. Un technicien qui ne connaît que le mot réseau ne peut pas expliquer cette coupure sélective. Le modèle de déploiement l'explique. La responsabilité du matériel, des systèmes d'exploitation, des mises à jour et des sauvegardes se répartit entre l'école et les fournisseurs selon qu'un service est sur site (on premises), SaaS, PaaS ou IaaS.
:::

## Ce qu'il faut savoir

### Cloud public, privé et hybride

Les services de cloud public s'exécutent dans les centres de données d'un fournisseur et sont partagés par de nombreux clients via un réseau. Le fournisseur possède les bâtiments, l'alimentation, le matériel et une grande partie de la plateforme. Le client loue de la capacité et configure les locataires (tenants), les identités et les applications. Le cloud privé est dédié à une seule organisation. Il peut se trouver dans le centre de données de l'organisation ou dans un établissement hébergé, mais l'occupation reste exclusive. Le cloud hybride associe des éléments publics et privés sous une conception opérationnelle unique, en les reliant afin que les données et les identités circulent entre eux de manière planifiée.

Sur site (on premises) désigne des équipements situés dans les locaux de l'organisation et exploités par elle-même. Le serveur dans l'armoire de l'école est sur site même si sa licence logicielle provient d'un éditeur. Le contrôle est maximal et la responsabilité est également maximale. Le personnel doit appliquer les correctifs, sauvegarder, sécuriser et remplacer le matériel. Le cloud public transfère de nombreuses tâches physiques au fournisseur, mais le client reste propriétaire de la classification des données, des identifiants de compte, des règles de pare-feu et de la configuration des applications. La responsabilité partagée (shared responsibility) est l'expression clé à retenir pour l'examen : le fournisseur sécurise le cloud lui-même, le client sécurise ce qu'il place dans le cloud.

Le travail hybride (hybrid work) est une organisation du travail, et non un modèle de cloud. Le personnel partage son temps entre bureau, domicile et déplacements. Le cloud hybride décrit une combinaison d'infrastructures. Les énoncés d'examen jouent sur la similarité des noms. Une question sur des employés travaillant à domicile et au bureau selon les jours décrit le travail hybride. Une question sur des machines virtuelles dans un centre de données de fournisseur connectées à un centre de données privé via une liaison privée décrit le cloud hybride.

### Lignes de responsabilité SaaS, PaaS et IaaS

Le logiciel en tant que service, ou SaaS (Software as a Service), fournit une application prête à l'emploi sur le réseau, comme une messagerie hébergée ou un système de réservation. Le fournisseur exécute l'application, la met à jour et exploite sa base de données. Le client gère les utilisateurs, les autorisations et la saisie des données. La plateforme en tant que service, ou PaaS (Platform as a Service), fournit un environnement d'exécution géré pour le code du client, tel qu'un hébergeur d'applications incluant des services de base de données. Le client écrit et déploie son code et ses données. Le fournisseur met à jour l'environnement d'exécution, la couche de système d'exploitation sous-jacente et la plateforme physique.

L'infrastructure en tant que service, ou IaaS (Infrastructure as a Service), loue du matériel virtualisé : machines virtuelles, réseaux et stockage. Le client choisit et met à jour le système d'exploitation invité et les applications. Le fournisseur exploite les installations, les hyperviseurs et le réseau physique. La ligne de responsabilité descend à mesure que les services deviennent plus fondamentaux. Pour le dépannage, cette ligne indique quelle console détient les preuves. Les pannes SaaS relèvent généralement de l'état du fournisseur et des paramètres du locataire. Les pannes IaaS peuvent se situer dans la machine virtuelle du client, son groupe de sécurité ou sa table de routage.

Des exemples fixent les couches. Une messagerie web dans un navigateur est du SaaS. Une base de données gérée proposée aux développeurs est du PaaS. Un serveur virtuel loué sur lequel le personnel installe le système d'exploitation est de l'IaaS. Un serveur physique loué, hébergé dans le bâtiment d'un fournisseur mais entièrement administré par le client, ressemble à l'IaaS en termes de responsabilité même sans hyperviseur. Les questions d'examen associent la tâche décrite à la couche de service plutôt qu'aux noms commerciaux.

### Connectivité, identité et comportement en cas de panne

Les applications sur site tombent en panne avec l'alimentation électrique du bâtiment, le réseau local ou le serveur lui-même. Un utilisateur sur le LAN atteint les équipements voisins sans Internet, à condition que la commutation et l'adressage fonctionnent toujours. Un service SaaS fourni via Internet échoue pour un site lorsque la ligne haut débit ou le DNS tombe en panne, bien que les utilisateurs sur téléphone en données cellulaires puissent continuer à travailler. L'IaaS et le PaaS dépendent des plans de contrôle du fournisseur pour le provisionnement et souvent du chemin de données à travers les réseaux du fournisseur. Les pages d'état et les vérifications d'intégrité du locataire font partie des preuves du centre d'assistance pour les pannes cloud.

L'identité suit le service. Les locataires SaaS s'authentifient auprès du magasin d'identités du fournisseur. Les architectures hybrides peuvent fédérer la connexion afin qu'un seul annuaire serve les systèmes de bureau et du cloud. Le cloud privé réutilise souvent le même annuaire d'entreprise. Des mots de passe perdus, un enrôlement multifacteur expiré et des règles d'accès conditionnel peuvent ressembler à des pannes réseau. Avant de débrancher des câbles, vérifiez les journaux de connexion et l'état du service. La compétence du support réside dans le contrôle de la portée : séparer les tests d'accessibilité réseau des tests d'identité et de santé applicative.

Le travail à distance et hybride ajoute de la diversité aux terminaux. Les routeurs domestiques effectuent du NAT. Le Wi-Fi domestique varie. Un VPN d'entreprise ou des courtiers d'accès Zero Trust assurent la médiation des chemins vers les ressources privées. Les questions de support doivent relever le lieu, le type de connexion et si d'autres collègues sur le même site rencontrent le même défaut. Une panne qui suit un seul utilisateur à domicile relève probablement du terminal ou du réseau domestique. Une panne qui touche tous les utilisateurs d'un bureau pointe vers le LAN du site, le WAN ou l'identité partagée.

## Comment cela fonctionne en pratique

Consignez le parc de l'école avec des notes d'accessibilité de style téléphonique. Chaque ligne indique où s'exécute le service et qui met à jour chaque couche.

```
E-mail SaaS : le webmail fonctionne avec les données mobiles, mais pas à l’école pendant une panne du haut débit
Serveur de dossiers sur site : fonctionne dans le bâtiment, chemin VPN depuis le domicile indisponible pendant la panne
Serveur virtuel loué IaaS : console du fournisseur accessible, correctifs du système invité à la charge de l’école
Plateforme applicative gérée PaaS : environnement d’exécution corrigé par le fournisseur, code de l’école géré par l’école
```

Le comportement différencié correspond à la portée du déploiement. Les téléphones cellulaires contournent la ligne haut débit défaillante de l'école et joignent directement le fournisseur SaaS : la continuité de la messagerie en dit donc peu sur le LAN de l'école. Le serveur de dossiers sur site fonctionne localement car la commutation et l'adressage LAN survivent à une coupure Internet. Les enseignants à domicile échouent car leur chemin traverse la ligne haut débit de l'école et le VPN. Les preuves restent claires lorsque chaque test nomme le chemin : cellulaire vers SaaS, LAN vers serveur local et Internet domestique via haut débit vers VPN.

| Modèle | Qui exécute l'application | Qui met à jour l'OS invité | Exemple typique |
| --- | --- | --- | --- |
| SaaS | Fournisseur | Fournisseur | Messagerie hébergée |
| PaaS | Environnement d'exécution du fournisseur, code du client | Couche plateforme du fournisseur | Hébergeur d'applications géré |
| IaaS | Client sur ressources louées | Client | Serveur virtuel loué |
| Sur site (on premises) | Client | Client | Serveur dans l'armoire |
| Cloud hybride | Mélange sous une conception unique | Dépend de chaque partie | Serveur privé plus sauvegarde publique |

### Analyse guidée d’un ticket : associer chaque service à sa dépendance en panne

La tempête n’a pas provoqué une panne uniforme du réseau. Le courrier électronique sur un téléphone utilisant les données cellulaires dépend du service hébergé par le fournisseur et d’un autre réseau d’accès. Le serveur du placard reste accessible au personnel dans le bâtiment, car son chemin local ne dépend pas de la ligne haut débit en panne. Les enseignants à domicile perdent l’accès parce que leur point d’entrée VPN ou son chemin Internet dépend de la connexion en panne. Classez chaque composant selon son mode de déploiement et les responsabilités associées : le fournisseur de courrier électronique exploite le service hébergé, tandis que l’école reste responsable de son serveur sur site ainsi que de sa sauvegarde locale et de son processus de mise à jour. Un VPN fournit un chemin lorsque ses points de terminaison et la connectivité sont disponibles ; il ne crée pas une autre liaison Internet. Si l’école adopte une plateforme hébergée pour les dossiers, examinez l’identité, les accès, le traitement des données et les responsabilités du fournisseur. Ne supposez pas que le transfert d’un serveur transfère toutes les obligations opérationnelles. Consignez la dépendance et la portée exactes de chaque panne, puis testez un chemin d’accès de remplacement approuvé, s’il en existe un. Cette analyse explique pourquoi le service local a persisté alors que l’accès distant a échoué. Elle aide la direction à déterminer si une connectivité redondante ou une autre formule de service répond au besoin réel.

:::predict Pendant une panne du haut débit, le courrier électronique continue d’arriver sur les téléphones via le réseau cellulaire, le serveur du placard fonctionne sur place et les enseignants à domicile perdent l’accès VPN. Quelle dépendance explique cette différence ?
Les services utilisent des chemins différents : le courrier hébergé est accessible via le réseau cellulaire, le serveur sur site reste local et le VPN dépend du chemin haut débit en panne ou de son point de terminaison. Distinguez les responsabilités du fournisseur et de l’école ; un VPN ne fournit pas une autre liaison.
:::
```oca-lab
{
  "id": "ccst-14-school-service-boundaries",
  "type": "branch",
  "title": "Analyser la panne de l’école service par service et chemin d’accès par chemin d’accès",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Le haut débit est en panne. Le courrier hébergé arrive toujours via le réseau cellulaire, le serveur du placard fonctionne dans l’école et les enseignants à domicile ne peuvent pas accéder aux dossiers par VPN. Que faut-il cartographier en premier ?",
      "choices": [
        {
          "label": "Associer chaque service à ses dépendances de connectivité auprès du fournisseur, en local et à distance avant de proposer un changement.",
          "verdict": "best",
          "outcome": "L’incident est réparti entre le chemin d’un service hébergé, celui d’un serveur local et celui d’un VPN distant.",
          "explain": "Les symptômes montrent que les services dépendent de réseaux d’accès et de responsabilités de déploiement différents. Classez ces dépendances avant de déclarer une panne générale.",
          "next": "response"
        },
        {
          "label": "Déclarer que le réseau de l’école est entièrement disponible parce que le courrier électronique fonctionne encore sur les téléphones.",
          "verdict": "avoid",
          "outcome": "Le chemin cellulaire du courrier électronique ne dit rien sur le VPN à domicile en panne ni sur le service haut débit local.",
          "explain": "Le bon fonctionnement d’un service sur un autre réseau ne prouve pas que les autres chemins sont sains. Consignez le chemin utilisé par chaque utilisateur et les dépendances de chaque service."
        }
      ]
    },
    "response": {
      "prompt": "L’école veut que les enseignants à domicile puissent continuer à accéder aux dossiers lors d’une future panne du haut débit. Quelle proposition répond directement aux éléments recueillis ?",
      "choices": [
        {
          "label": "Conserver la même liaison haut débit unique et compter sur le VPN pour créer un deuxième chemin Internet.",
          "verdict": "avoid",
          "outcome": "L’accès distant dépend toujours de la liaison en panne, car un VPN est un tunnel qui passe par un réseau disponible.",
          "explain": "Un VPN ne crée pas une autre liaison. La continuité exige un chemin d’accès disponible séparément et une route vérifiée vers le service de dossiers."
        },
        {
          "label": "Évaluer un chemin de connectivité indépendant et approuvé, puis tester l’accès VPN par ce chemin tout en consignant les responsabilités de l’école et du fournisseur.",
          "verdict": "best",
          "outcome": "La mesure de continuité proposée répond à la dépendance au haut débit qui bloque actuellement l’accès à domicile.",
          "explain": "Un VPN dépend de la connectivité à son point de terminaison. Il faut évaluer et tester un chemin indépendant ; changer simplement les étiquettes de déploiement ne fournit pas de connectivité."
        }
      ]
    }
  }
}
```

:::warning Pièges courants
- Supposer que le client met à jour les serveurs d'applications SaaS parce qu'il détient un compte administrateur.
- Confondre les habitudes de travail hybride avec l'infrastructure de cloud hybride.
- Déclarer le LAN hors service parce qu'un site SaaS est injoignable lors d'une panne haut débit.
- Oublier les pannes d'identité qui imitent des pannes réseau lors de la connexion au cloud.
- Accuser le fournisseur pour un système d'exploitation invité non mis à jour en IaaS.
:::

:::exam-lens Points clés de l'examen
- Le cloud public est un hébergement mutualisé chez un fournisseur, le cloud privé est dédié et le cloud hybride combine les deux.
- Le SaaS transfère la charge applicative au fournisseur, le PaaS transfère l'environnement d'exécution et l'IaaS laisse la gestion de l'invité au client.
- La responsabilité partagée sépare la sécurité de la plateforme de la sécurité des données et de la configuration.
- Les tests de chemin cloud doivent nommer séparément les portées haut débit, cellulaire, VPN et LAN.
- Le travail hybride décrit les personnes, le cloud hybride décrit l'infrastructure.
:::

## Résumé

- Les lignes de responsabilité constituent le cœur des comparaisons entre SaaS, PaaS et IaaS.
- Le contrôle sur site implique la responsabilité des correctifs, des sauvegardes et du matériel.
- La portée d'une panne suit le déploiement : LAN, chemin haut débit, fournisseur ou magasin d'identités.
- Les pages d'état et les journaux de connexion sont des preuves de support réseau pour les services cloud.
