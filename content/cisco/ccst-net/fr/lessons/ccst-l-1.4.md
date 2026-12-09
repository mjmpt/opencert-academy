---
id: ccst-l-1.4
exam: ccst-net
lang: fr
title: "Services cloud et sur site"
summary: "Comparer les applications et services cloud et sur site, incluant le cloud public, privé et hybride ainsi que SaaS, PaaS et IaaS."
---

## Scénario

Une école gère sa messagerie via un fournisseur, conserve les dossiers des élèves sur un serveur dans une armoire technique et permet aux enseignants de travailler depuis chez eux via un VPN. Pendant une tempête, la ligne haut débit tombe en panne. Les courriels continuent d'arriver sur les téléphones via les données cellulaires, le serveur de l'armoire fonctionne pour le personnel présent dans le bâtiment, mais les enseignants à domicile perdent l'accès aux dossiers. Un technicien qui ne connaît que le mot réseau ne peut pas expliquer cette coupure sélective. Le modèle de déploiement l'explique. La responsabilité du matériel, des systèmes d'exploitation, des mises à jour et des sauvegardes se répartit entre l'école et les fournisseurs selon qu'un service est sur site (on premises), SaaS, PaaS ou IaaS.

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
Email SaaS: browser mail works on cellular data, fails in school during broadband outage
Records server on premises: works in building, home VPN path down during outage
Rented virtual server IaaS: provider console reachable, guest patching owned by school
Managed app platform PaaS: runtime patched by provider, school code owned by school
```

Le comportement différencié correspond à la portée du déploiement. Les téléphones cellulaires contournent la ligne haut débit défaillante de l'école et joignent directement le fournisseur SaaS : la continuité de la messagerie en dit donc peu sur le LAN de l'école. Le serveur de dossiers sur site fonctionne localement car la commutation et l'adressage LAN survivent à une coupure Internet. Les enseignants à domicile échouent car leur chemin traverse la ligne haut débit de l'école et le VPN. Les preuves restent claires lorsque chaque test nomme le chemin : cellulaire vers SaaS, LAN vers serveur local et Internet domestique via haut débit vers VPN.

| Modèle | Qui exécute l'application | Qui met à jour l'OS invité | Exemple typique |
| --- | --- | --- | --- |
| SaaS | Fournisseur | Fournisseur | Messagerie hébergée |
| PaaS | Environnement d'exécution du fournisseur, code du client | Couche plateforme du fournisseur | Hébergeur d'applications géré |
| IaaS | Client sur ressources louées | Client | Serveur virtuel loué |
| Sur site (on premises) | Client | Client | Serveur dans l'armoire |
| Cloud hybride | Mélange sous une conception unique | Dépend de chaque partie | Serveur privé plus sauvegarde publique |

## Pièges courants

- Supposer que le client met à jour les serveurs d'applications SaaS parce qu'il détient un compte administrateur.
- Confondre les habitudes de travail hybride avec l'infrastructure de cloud hybride.
- Déclarer le LAN hors service parce qu'un site SaaS est injoignable lors d'une panne haut débit.
- Oublier les pannes d'identité qui imitent des pannes réseau lors de la connexion au cloud.
- Accuser le fournisseur pour un système d'exploitation invité non mis à jour en IaaS.

## Points clés de l'examen

- Le cloud public est un hébergement mutualisé chez un fournisseur, le cloud privé est dédié et le cloud hybride combine les deux.
- Le SaaS transfère la charge applicative au fournisseur, le PaaS transfère l'environnement d'exécution et l'IaaS laisse la gestion de l'invité au client.
- La responsabilité partagée sépare la sécurité de la plateforme de la sécurité des données et de la configuration.
- Les tests de chemin cloud doivent nommer séparément les portées haut débit, cellulaire, VPN et LAN.
- Le travail hybride décrit les personnes, le cloud hybride décrit l'infrastructure.

## Résumé

- Les lignes de responsabilité constituent le cœur des comparaisons entre SaaS, PaaS et IaaS.
- Le contrôle sur site implique la responsabilité des correctifs, des sauvegardes et du matériel.
- La portée d'une panne suit le déploiement : LAN, chemin haut débit, fournisseur ou magasin d'identités.
- Les pages d'état et les journaux de connexion sont des preuves de support réseau pour les services cloud.
