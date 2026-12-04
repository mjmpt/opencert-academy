---
id: cdl-l-1.2
exam: gcp-cdl
lang: fr
title: "Modèles de cloud et modèles de service : privé, hybride, multicloud, IaaS, PaaS et SaaS"
summary: "Quand une organisation choisit un cloud privé, hybride ou multicloud, et comment IaaS, PaaS et SaaS répartissent le travail entre le client et le fournisseur."
---

## Scénario

Un groupe hospitalier a trois problèmes sur le bureau du directeur informatique. Premièrement, les dossiers des patients doivent rester dans son propre centre de données pour l'instant, car un contrôle du régulateur est toujours ouvert. Deuxièmement, l'équipe d'analyse veut utiliser BigQuery et les modèles d'IA de Google. Troisièmement, le groupe vient de racheter une petite chaîne de cliniques qui fonctionne entièrement chez un autre fournisseur de cloud. Une demande du DSI pose la question suivante : « Quel modèle de cloud utilisons-nous réellement, et quel modèle de service chaque nouveau système doit-il adopter ? »

Pour répondre, il faut deux séries de termes. Les **modèles de cloud** (aussi appelés modèles de déploiement ou architectures) décrivent *où* les charges de travail s'exécutent. Les **modèles de service** décrivent *quelle part* de la pile le fournisseur gère.

## Ce qu'il faut savoir

### Cloud privé

Un **cloud privé** est une infrastructure de type cloud utilisée par une seule organisation. Elle peut fonctionner dans le centre de données de l'organisation ou être hébergée par un fournisseur. Elle offre le libre-service et l'automatisation, mais l'organisation gère elle-même la planification des capacités et, souvent, le matériel.

Cas d'usage : exigences réglementaires strictes ou résidence des données, charges de travail très prévisibles, ou systèmes qui ne peuvent pas encore être déplacés. Le compromis porte sur le coût et la rapidité : vous achetez toujours pour le pic de charge, et vous ne bénéficiez pas de l'étendue des services gérés du fournisseur.

### Cloud hybride

Un **cloud hybride** combine une infrastructure sur site ou privée avec le cloud public, et relie les deux pour que les charges de travail et les données puissent fonctionner ensemble. Les dossiers de l'hôpital restent sur site, tandis que l'analyse s'exécute dans Google Cloud. C'est de l'hybride.

Avantages : avancer à son rythme, garder localement les systèmes sensibles, absorber les pics vers le cloud, et utiliser l'analyse et l'IA du cloud sur des données en partie sur site. Le compromis est la complexité : deux environnements à sécuriser, à relier et à exploiter.

### Multicloud

Le **multicloud** consiste à utiliser des services de plusieurs fournisseurs de cloud public. La chaîne de cliniques chez un autre fournisseur, plus les projets Google Cloud du groupe, font de l'hôpital une organisation multicloud.

Les organisations le choisissent pour utiliser le meilleur service de chaque fournisseur, répondre à des besoins régionaux ou réglementaires, éviter de dépendre d'un seul éditeur, ou simplement à cause de fusions. Le compromis là encore est la complexité. Les standards ouverts et les outils portables comme Kubernetes la réduisent.

| Modèle | Où s'exécutent les charges de travail | Raison typique | Principal compromis |
|---|---|---|---|
| Cloud privé | Dédié à une seule organisation | Contrôle, réglementation, charge prévisible | Capacité et coût du matériel restent à votre charge |
| Cloud hybride | Sur site plus cloud public, reliés | Migration progressive, données devant rester locales | Deux environnements à exploiter et à relier |
| Multicloud | Deux clouds publics ou plus | Meilleur de chaque fournisseur, fusions, éviter l'enfermement | Plus de compétences et d'outils, gouvernance plus difficile |

L'hybride et le multicloud ne s'excluent pas. De nombreuses grandes organisations sont les deux à la fois.

### Les modèles de service

Les modèles de service décrivent qui gère chaque couche de la pile : réseau, stockage, serveurs, virtualisation, système d'exploitation, environnement d'exécution, données et l'application elle-même.

- **Infrastructure as a service (IaaS, infrastructure en tant que service)** : le fournisseur exploite l'infrastructure physique et la virtualisation. Vous gérez le système d'exploitation, l'environnement d'exécution, l'application et les données. Les machines virtuelles Compute Engine sont de l'IaaS. Avantage : contrôle maximal et compatibilité avec les logiciels existants. Compromis : vous appliquez davantage de correctifs et exploitez davantage.
- **Platform as a service (PaaS, plateforme en tant que service)** : le fournisseur gère aussi le système d'exploitation et l'environnement d'exécution. Vous apportez votre code et vos données. Cloud Run et App Engine en sont des exemples. Avantage : les développeurs se concentrent sur le code, et la mise à l'échelle est prise en charge pour eux. Compromis : moins de contrôle sur la plateforme sous-jacente.
- **Software as a service (SaaS, logiciel en tant que service)** : le fournisseur livre une application complète. Vous la configurez et gérez vos données et vos utilisateurs. Google Workspace et Looker sont des exemples de logiciels livrés comme service. Avantage : adoption la plus rapide, aucun travail d'infrastructure. Compromis : personnalisation minimale.

| Couche | Sur site | IaaS | PaaS | SaaS |
|---|---|---|---|---|
| Application et données | Vous | Vous | Vous | Le fournisseur exécute l'application ; vous possédez les données et les paramètres |
| Environnement d'exécution et OS | Vous | Vous | Fournisseur | Fournisseur |
| Virtualisation et serveurs | Vous | Fournisseur | Fournisseur | Fournisseur |
| Installations et réseau | Vous | Fournisseur | Fournisseur | Fournisseur |

La règle générale : à mesure que l'on passe de l'IaaS vers le SaaS, on abandonne du contrôle et on gagne en rapidité et en travail d'exploitation réduit.

### La responsabilité partagée suit le modèle

Les obligations de sécurité suivent le même partage. Dans tous les modèles, le client reste responsable de ses données, de ses utilisateurs et de qui a accès. En IaaS, le client applique aussi les correctifs du système d'exploitation invité. En SaaS, le fournisseur prend presque tout le reste en charge.

## Comment cela fonctionne en pratique

Le directeur informatique associe chaque nouveau système à un modèle de cloud et à un modèle de service.

```text
Système                      Modèle cloud  Modèle service  Pourquoi
Dossiers patients (DPI)      privé/sur site aucun (reste)  contrôle du régulateur ouvert
Analyse des dossiers         hybride       PaaS (BigQuery) interroge des copies des données dans le cloud
Application de réservation  multicloud    SaaS (éditeur)  reprise avec le rachat
de la chaîne de cliniques
Nouveau portail patients     cloud public  PaaS (Cloud Run) petite équipe, besoin de monter en charge
Serveur d'imagerie hérité    cloud public  IaaS (VM)       l'éditeur ne supporte que sa propre image d'OS
Messagerie et documents      cloud public  SaaS            aucune raison de l'exploiter nous-mêmes
du personnel
```

### Lire le résultat

L'hôpital est à la fois hybride (sur site plus Google Cloud) et multicloud (Google Cloud plus un autre fournisseur). Chaque nouveau système reçoit le modèle de service le plus géré qui répond encore à ses besoins. Le serveur d'imagerie hérité a besoin d'IaaS, car son éditeur ne certifie qu'une image d'OS précise. Le portail patients reçoit du PaaS, afin que les deux développeurs n'aient pas à appliquer des correctifs aux serveurs.

### Quand réexaminer

Le choix n'est pas définitif. Quand le contrôle du régulateur sera clos, le système de dossiers pourra migrer vers Google Cloud. Une VM réhébergée pourra plus tard être reconstruite comme service PaaS conteneurisé. Les dirigeants doivent s'attendre à ce que le mélange évolue dans le temps.

## Pièges courants

- **Appeler multicloud toute utilisation de deux environnements.** Sur site plus un seul cloud public est de l'hybride. Le multicloud désigne deux clouds publics ou plus.
- **Choisir l'IaaS par habitude.** Les équipes habituées aux serveurs choisissent souvent des VM alors qu'une plateforme gérée supprimerait le travail de correctifs et de mise à l'échelle.
- **Supposer que le SaaS supprime toute responsabilité du client.** Vous gérez toujours les utilisateurs, les accès et vos données.
- **Ignorer les coûts de connexion et de gouvernance.** L'hybride et le multicloud exigent un réseau, une identité et une supervision qui couvrent plusieurs environnements.
- **Considérer le cloud privé comme automatiquement plus sûr.** La sécurité dépend des contrôles et de l'exploitation, et non du seul emplacement.

## Points clés de l'examen

- Associer une situation métier à un cloud privé, hybride ou multicloud, et en donner l'avantage et le compromis.
- Expliquer qui gère quoi en IaaS, PaaS et SaaS.
- Choisir le modèle de service qui équilibre contrôle et rapidité, ainsi que l'effort d'exploitation.
- Reconnaître que la responsabilité des données et des accès reste au client, quel que soit le modèle.

## Résumé

- Cloud privé : dédié à une seule organisation, plus de contrôle, plus de coût.
- Cloud hybride : sur site plus cloud public, reliés.
- Multicloud : deux fournisseurs de cloud public ou plus.
- L'IaaS donne le plus de contrôle ; le SaaS demande le moins de travail ; le PaaS se situe entre les deux.
- Aller vers le SaaS échange du contrôle contre de la rapidité et moins d'exploitation.
- Le client possède toujours ses données, ses utilisateurs et ses décisions d'accès.
