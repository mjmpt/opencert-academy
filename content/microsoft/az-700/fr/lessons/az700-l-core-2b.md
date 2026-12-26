---
id: az700-l-core-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: fr
title: Concevoir Azure DNS Private Resolver pour la résolution de noms hybride
summary: Utilisez des points de terminaison entrants et sortants, des ensembles de règles de transfert et des liens de réseau virtuel pour résoudre
  les espaces de noms Azure et locaux sur un réseau hybride.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
  title: Azure DNS Private Resolver overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure DNS Private Resolver is a fully managed, highly available service
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
  title: Create an Azure DNS Private Resolver (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - walks you through the steps to create an Azure DNS Private Resolver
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
Un fabricant connecte son hub Azure à deux centres de données via ExpressRoute. L’équipe applicative Azure utilise des zones DNS privées, tandis que les centres de données hébergent les zones de fabrication et d’annuaire. Les administrateurs gèrent des machines virtuelles de transfert DNS dans chaque région, et une mise à jour serveur a provoqué des échecs de résolution intermittents. L’équipe réseau souhaite un transfert DNS géré avec des chemins clairement définis dans les deux sens.
:::

## Ce que vous devez savoir

### Les deux directions du DNS hybride

La résolution de noms hybride comporte deux directions de requête distinctes. Les clients Azure peuvent avoir besoin de résoudre des noms hébergés localement. Les clients locaux peuvent avoir besoin de résoudre des noms hébergés dans des zones Azure Private DNS. Un seul point de terminaison ne résout pas automatiquement les deux besoins. Azure DNS Private Resolver fournit des points de terminaison et des ensembles de règles gérés afin que les requêtes DNS puissent franchir la frontière entre Azure et le réseau local sans déployer de machines virtuelles de transfert DNS.

Un point de terminaison entrant fournit aux clients DNS situés hors de son réseau virtuel une adresse accessible à laquelle ils peuvent envoyer des requêtes pour la résolution DNS Azure. Les résolveurs locaux peuvent transférer les requêtes concernant certains espaces de noms privés Azure vers ce point de terminaison. Celui-ci se trouve dans un sous-réseau délégué au service de résolution et possède une adresse IP issue de ce sous-réseau. Les clients ont toujours besoin d’une connectivité réseau et de règles de pare-feu autorisant le trafic DNS vers le point de terminaison.

Un point de terminaison sortant fournit une source pour les requêtes qu’Azure envoie à des serveurs DNS externes selon les règles de transfert. Un ensemble de règles de transfert DNS contient des règles propres aux domaines et les adresses IP des serveurs DNS cibles. L’ensemble de règles est associé à des réseaux virtuels afin que leurs charges de travail puissent utiliser le comportement de transfert. C’est le chemin utilisé par les clients Azure qui doivent résoudre des zones d’entreprise hébergées par le DNS local.

### Réseau virtuel du résolveur et emplacement des points de terminaison

Le résolveur est associé à un réseau virtuel, et ses points de terminaison sont déployés dans des sous-réseaux délégués. Prévoyez des sous-réseaux dédiés aux points de terminaison entrants et sortants, conformément aux exigences de déploiement en vigueur. Ne réutilisez pas un sous-réseau qui héberge des charges de travail sans rapport. Avant le déploiement, vérifiez dans la documentation actuelle d’Azure DNS Private Resolver la délégation requise, la disponibilité des adresses et les contraintes relatives aux sous-réseaux.

Le réseau virtuel du résolveur doit disposer d’un chemin réseau vers les serveurs DNS cibles et vers les réseaux clients qui utilisent ses points de terminaison. Ce chemin peut utiliser le peering de réseaux virtuels, un VPN, ExpressRoute ou une architecture hub prise en charge. Un ensemble de règles peut spécifier des cibles DNS, mais il ne crée ni routes ni autorisations de pare-feu. Vérifiez l’accessibilité des adresses et la prise en charge du DNS sur UDP et TCP tout au long du chemin réel.

L’adresse du point de terminaison entrant du résolveur doit être considérée comme une cible DNS gérée pour les clients. Évitez de la configurer en dur dans un grand nombre de machines virtuelles individuelles lorsqu’un résolveur local central peut transférer les zones pertinentes. Le transfert centralisé simplifie la configuration des clients et facilite l’audit du chemin des requêtes.

### Règles et liens des ensembles de règles

Une règle de transfert associe un suffixe de domaine à une ou plusieurs adresses IP de serveurs DNS. Par exemple, une règle pour `corp.example` peut envoyer les requêtes concernant les noms de ce suffixe aux serveurs DNS locaux de l’organisation. La règle fait partie d’un ensemble de règles de transfert associé à un point de terminaison sortant. L’ensemble de règles est ensuite lié à un ou plusieurs réseaux virtuels dans lesquels le comportement de transfert doit s’appliquer.

Les règles sont fondées sur les suffixes. La règle correspondante la plus précise doit représenter le chemin d’espace de noms prévu. Évitez les règles qui se chevauchent et envoient les mêmes noms vers des destinations différentes, sauf si le comportement de priorité est clairement compris et testé. Consignez le domaine, les résolveurs cibles, l’équipe responsable et les réseaux virtuels liés. Si les serveurs cibles changent pendant une migration de centre de données, cette documentation rend visible l’impact d’une modification de l’ensemble de règles.

Le lien de l’ensemble de règles a une portée limitée. Un réseau virtuel qui n’est pas associé à l’ensemble de règles ne l’utilise pas simplement parce qu’il est appairé avec un réseau virtuel lié. Liez l’ensemble de règles à chaque réseau virtuel dont les clients DNS Azure ont besoin du comportement de transfert configuré, sous réserve des contraintes du service. Vérifiez le fonctionnement depuis une machine virtuelle de chaque réseau virtuel lié.

### Connecter la résolution entrante aux zones privées

Pour que les clients locaux puissent résoudre les enregistrements privés Azure, leurs serveurs DNS transfèrent le suffixe pertinent vers l’adresse IP du point de terminaison entrant du résolveur. Le résolveur peut alors résoudre les noms avec Azure DNS, y compris les enregistrements des zones Private DNS visibles par son réseau virtuel selon la conception des liens de zone. La zone Private DNS doit toujours contenir les enregistrements appropriés et être liée aux réseaux virtuels adéquats. Le point de terminaison entrant ne crée pas de zone privée et ne renseigne pas les enregistrements manquants.

Pour que les clients Azure puissent résoudre les enregistrements locaux, associez l’ensemble de règles de transfert au réseau virtuel et configurez une règle pour le suffixe d’entreprise qui cible des serveurs DNS locaux accessibles. Ces chemins de requête sont complémentaires. Une architecture courante utilise un point de terminaison entrant dans le hub pour les requêtes du réseau local vers Azure, et un point de terminaison sortant avec un ensemble de règles pour les requêtes d’Azure vers le réseau local.

### Résilience et exploitation

Le DNS est souvent une dépendance pour le démarrage des applications, la découverte de services et l’identité. Déployez le résolveur avec la capacité de points de terminaison requise et une connectivité résiliente. Si plusieurs centres de données sont concernés, ciblez des serveurs DNS accessibles via la topologie réseau prévue. Évitez de créer une dépendance unique à une adresse de résolveur accessible uniquement par un circuit ou un chemin de pare-feu susceptible de tomber en panne.

Les contrôles opérationnels doivent distinguer les types de panne. Si le client ne peut pas atteindre l’adresse IP du point de terminaison, vérifiez le routage et les règles de pare-feu. S’il atteint le point de terminaison mais reçoit une réponse indiquant que le nom n’a pas été résolu, vérifiez le lien de zone, l’enregistrement, le suffixe de la règle et la cible DNS. Si une seule spoke échoue, comparez son association à l’ensemble de règles et son chemin de routage avec ceux d’une spoke fonctionnelle. Utilisez `nslookup` ou `dig` depuis des clients représentatifs et examinez l’adresse du serveur affichée dans la sortie.

Azure DNS Private Resolver est un service géré, mais les dépendances suivantes restent sous la responsabilité de l’équipe réseau : sous-réseaux des points de terminaison, liens de réseaux virtuels, propagation des routes, peerings, connectivité vers les cibles DNS et état des serveurs cibles. La supervision doit inclure les résultats des requêtes et l’état du chemin réseau sous-jacent.

### Comparer les approches de transfert

| Modèle | Direction de la requête | Point de configuration | Utilisation habituelle |
| --- | --- | --- | --- |
| Point de terminaison entrant | Du réseau local vers Azure DNS | Le redirecteur conditionnel local cible l’adresse IP entrante | Résoudre les zones privées Azure depuis des clients de succursales ou de centres de données |
| Point de terminaison sortant et ensemble de règles | D’Azure vers le DNS local | La règle de domaine de l’ensemble de règles cible les serveurs DNS d’entreprise ; les liens de réseaux virtuels associent l’ensemble de règles | Résoudre les noms d’annuaire ou de centre de données depuis des charges de travail Azure |
| Machine virtuelle de transfert DNS | Dépend de la configuration de la machine virtuelle | Système d’exploitation et logiciel DNS | Conception de résolveur personnalisé existante ou fonctionnalités non prises en charge par le service géré |

## Fonctionnement en pratique

Le fabricant déploie un DNS Private Resolver dans le réseau virtuel hub. Il réserve un sous-réseau entrant délégué et un sous-réseau sortant délégué distinct après avoir vérifié les exigences minimales en vigueur. Le hub dispose déjà de routes ExpressRoute vers deux serveurs DNS de centres de données. La stratégie de sécurité réseau autorise le DNS du point de terminaison sortant vers ces serveurs cibles, ainsi que du réseau des centres de données vers le point de terminaison entrant.

L’équipe crée un point de terminaison sortant, puis un ensemble de règles de transfert qui lui est associé. Elle ajoute une règle pour `corp.example` qui cible les deux adresses des serveurs DNS des centres de données. L’ensemble de règles est lié au réseau virtuel spoke de l’application. Ce lien est indispensable : le peering seul n’appliquerait pas les règles de transfert DNS aux clients DNS Azure de la spoke.

Un flux de travail représentatif avec Azure CLI utilise des commandes propres aux ressources. L’ensemble exact des paramètres peut évoluer avec Azure CLI. Les opérateurs consultent donc d’abord `az dns-resolver --help` pour la version installée et utilisent les commandes de création documentées. Voici une forme simplifiée de création d’un ensemble de règles :

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

L’équipe crée ensuite une règle de transfert pour le suffixe d’entreprise, associe l’ensemble de règles au réseau virtuel spoke et vérifie l’état de provisionnement de chaque ressource. Comme ce service comporte plusieurs ressources liées, le succès du seul déploiement du résolveur ne prouve pas que le chemin complet des requêtes fonctionne.

Pour le chemin inverse, l’administrateur DNS local configure un redirecteur conditionnel pour le suffixe de la zone privée Azure, pointant vers l’adresse IP du point de terminaison entrant. La zone Azure Private DNS est liée au réseau virtuel du résolveur conformément à la conception retenue. L’administrateur teste un enregistrement privé depuis un client local. L’ingénieur applicatif Azure teste séparément un enregistrement d’entreprise depuis une machine virtuelle de la spoke liée. Les deux tests vérifient l’adresse renvoyée et le serveur qui a répondu.

Pendant une fenêtre de changement contrôlée, l’équipe compare les résultats d’une requête connue comme fonctionnelle et d’un nom volontairement inexistant. La réponse négative attendue aide à distinguer un échec de transfert d’un enregistrement manquant. L’équipe consigne la latence, le serveur cible et le réseau virtuel. Lorsque le serveur DNS secondaire du centre de données est indisponible lors d’un test planifié, l’équipe confirme que le résolveur peut utiliser l’autre cible accessible et que les recherches de noms de l’application continuent de fonctionner.

:::predict Des VM de transfert DNS régionales provoquent des échecs de résolution intermittents, tandis que des charges Azure et deux datacenters ont besoin de noms privés dans les deux sens. Quelle conception gérée l'équipe réseau doit-elle valider ?

Validez Azure DNS Private Resolver dans le hub avec des sous-réseaux entrants et sortants délégués distincts, un point de terminaison sortant et un jeu de règles de transfert pour `corp.example` ciblant les deux serveurs DNS des datacenters. Liez le jeu de règles au spoke applicatif et confirmez que les routes et les règles de sécurité DNS autorisent les flux prévus. Le peering seul n'applique pas le jeu de règles de transfert au spoke.
:::

:::warning Erreurs courantes
- Utiliser un point de terminaison entrant pour le transfert d’Azure vers le réseau local. Les clients Azure ont besoin d’un point de terminaison sortant et d’un ensemble de règles de transfert.
- Créer une règle sortante sans lier son ensemble de règles au réseau virtuel client. Une relation de peering ne constitue pas une association à un ensemble de règles.
- Transférer un suffixe d’entreprise vers un point de terminaison entrant Azure alors que les enregistrements faisant autorité existent uniquement sur le réseau local. Choisissez des serveurs cibles qui hébergent la zone.
- Supposer que le point de terminaison entrant crée ou expose tous les enregistrements Private DNS. Les liens de zone et les enregistrements doivent toujours être corrects.
- Oublier les routes ou les règles de pare-feu vers les serveurs DNS cibles. La configuration du résolveur ne fournit pas la connectivité réseau.
- Tester uniquement depuis le hub. Vérifiez la résolution depuis chaque réseau virtuel et chaque population de clients qui utilise l’ensemble de règles.
:::

:::exam-lens Points clés pour l’examen
- Choisir des points de terminaison entrants ou sortants selon la direction de la requête.
- Retracer la relation entre le point de terminaison, l’ensemble de règles de transfert, la règle, l’association au réseau virtuel et la cible DNS.
- Distinguer l’association à un ensemble de règles du peering de réseaux virtuels et de la liaison de zone privée.
- Diagnostiquer les échecs de résolution et d’accessibilité en examinant le client, le point de terminaison, la route, l’ensemble de règles et le serveur cible.
- Concevoir les chemins de requête d’Azure vers le réseau local et du réseau local vers Azure lorsque les exigences imposent une résolution bidirectionnelle.
:::

## Résumé

- Le DNS hybride nécessite de planifier séparément chaque direction de requête.
- Les points de terminaison entrants reçoivent les requêtes de clients externes pour la résolution DNS Azure.
- Les points de terminaison sortants et les règles de transfert envoient certaines requêtes Azure vers des serveurs DNS externes.
- Un ensemble de règles de transfert doit être associé à chaque réseau virtuel qui a besoin de son comportement.
- Les liens de zones Private DNS et leurs enregistrements restent nécessaires pour les noms privés Azure.
- Les points de terminaison du résolveur dépendent de réseaux accessibles, de serveurs DNS cibles et d’un trafic DNS autorisé.
